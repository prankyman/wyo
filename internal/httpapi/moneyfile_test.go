package httpapi_test

import (
	"encoding/base64"
	"maps"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/prankyman/wyo/internal/httpapi/gen"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/apikit"
	"github.com/prankyman/wyo/internal/testkit/memadapter"
)

// fileReport is the number of the report the filing marketplace in memory reads from the bytes "REPORT".
const fileReport = "Договор №001 от 2026-11-16"

// filingOwner is a signed-in owner of a wyo server whose marketplace in memory gives its money in a file, with an account of it
// holding a sale of the shirt on order o1 two days before noon, no payout yet, and the shirt's cost price. It returns the account.
func filingOwner(t *testing.T) (owner, *memadapter.Filing, int64) {
	t.Helper()

	f, filing := apikit.NewFiling(t)
	o := owner{f: f.WithOwner(t), cookie: f.SignIn(t)}

	ctx := t.Context()
	at := apikit.Noon()

	var id int64

	err := o.f.Store.Do(ctx, func(q *store.Queries) error {
		a, err := q.InsertAccount(ctx, store.Account{
			Marketplace: "memory", Name: "Магазин", State: "working", SecretName: "filing.key", KeyLast4: "…abcd", DeadlineHours: 48,
			CreatedAt: at,
		})
		if err != nil {
			return err
		}

		id = a.ID

		if _, err := q.PutProducts(ctx, id, []store.Product{{Number: "a", Article: "SHIRT", Name: "Рубашка", Barcodes: []string{"4601"}}}, at); err != nil {
			return err
		}

		_, err = q.PutSales(ctx, id, []store.Sale{{
			Number: "o1/a", Kind: "sale", Order: "o1", Product: "a", Barcode: "4601", Article: "SHIRT", Units: 1, At: at.AddDate(0, 0, -2),
			Revenue: kopecks(150000), Currency: "RUB", Status: "DELIVERED",
		}}, at, at.Location())

		return err
	})
	if err != nil {
		t.Fatalf("write: %v", err)
	}

	if got := o.call(t, http.MethodPut, "/api/v1/cost-prices", `{"product":"b:4601","price":50000,"from":"2026-11-01"}`); got.Status != http.StatusOK {
		t.Fatalf("the cost price: %d %s", got.Status, got.Body)
	}

	control := int64(150000 - 30000 - 5000 + 10000)
	filing.PutFile("REPORT", marketplace.MoneyDocument{
		MoneyDocumentRef: marketplace.MoneyDocumentRef{Number: fileReport, From: "2026-11-16", To: "2026-11-16", Control: &control},
		Contract:         "Договор", Title: "001", Issued: "2026-11-16", Sum: &control, Unknown: []string{"Новая услуга"},
		Sales: []marketplace.MoneySale{
			{ByOrder: true, PayoutFrom: kopecks(150000), Words: "Товары продавцов", Sale: marketplace.Sale{
				Kind: marketplace.SaleSold, Order: "o1", Currency: marketplace.Rouble,
				Charges: []marketplace.Amount{{Kind: "Комиссия", Kopecks: 30000, Group: marketplace.GroupCommission}},
			}},
			{ByOrder: true, PayoutFrom: kopecks(10000), Words: "Товары продавцов", Sale: marketplace.Sale{
				Kind: marketplace.SaleSold, Order: "o9", Currency: marketplace.Rouble,
			}},
		},
		Charges: []marketplace.MoneyCharge{
			{Kind: "Претензия", Group: marketplace.GroupDeductions, Kopecks: 5000, Day: "2026-11-16", Currency: marketplace.Rouble},
		},
	})

	return o, filing, id
}

// loadFile sends a file's bytes to the account's route of files.
func (o owner) loadFile(t *testing.T, id int64, file string) apikit.Response {
	t.Helper()

	body := `{"name":"report.xlsx","content":"` + base64.StdEncoding.EncodeToString([]byte(file)) + `"}`

	return o.call(t, http.MethodPost, "/api/v1/accounts/"+strconv.FormatInt(id, 10)+"/money/file", body)
}

// accountTotals are the account's numbers of the profit of the days of November.
func (o owner) accountTotals(t *testing.T, id int64) gen.ProfitTotals {
	t.Helper()

	answer := decodeAs[gen.ProfitAnswer](t, o.call(t, http.MethodGet, "/api/v1/profit?from=2026-11-01&to=2026-11-30", "").Body)

	for _, m := range answer.Marketplaces {
		for _, a := range m.Accounts {
			if a.AccountId == id {
				return a.Totals
			}
		}
	}

	t.Fatalf("the profit has no account %d: %+v", id, answer)

	return gen.ProfitTotals{}
}

func TestAReportLoadedFromAFileIsAnsweredListedCountedAndRemoved(t *testing.T) {
	t.Parallel()

	o, _, id := filingOwner(t)

	before := o.accountTotals(t, id)
	if before.Profit != nil || before.Coverage == nil || before.Coverage.Counted != 0 || before.Coverage.Uncovered != 1 ||
		before.Coverage.Since == nil || before.Coverage.Since.String() != "2026-11-15" {
		t.Fatalf("a sale no report covers: profit %v, coverage %+v", before.Profit, before.Coverage)
	}

	// The card of «Обзор» says the same, so it can say why its profit is not counted.
	card := decodeAs[gen.SalesOverview](t, o.call(t, http.MethodGet, "/api/v1/overview/sales", "").Body)
	if card.Profit != nil || card.Coverage == nil || card.Coverage.Counted != 0 || card.Coverage.Uncovered != 1 {
		t.Fatalf("the card of «Обзор» before a report: profit %v, coverage %+v", card.Profit, card.Coverage)
	}

	got := o.loadFile(t, id, "REPORT")
	if got.Status != http.StatusOK {
		t.Fatalf("the loading: %d %s", got.Status, got.Body)
	}

	loaded := decodeAs[gen.MoneyFileLoaded](t, got.Body)
	d := loaded.Document

	if d.Number != fileReport || d.Source == nil || *d.Source != gen.MoneyDocumentRowSourceFile || d.Title == nil || *d.Title != "001" ||
		d.Issued == nil || d.Issued.String() != "2026-11-16" || d.Contract == nil || *d.Contract != "Договор" ||
		d.Mark.State != gen.ControlMarkStateAgrees || loaded.Orders != 2 || len(loaded.Unknown) != 1 || loaded.Unknown[0] != "Новая услуга" ||
		d.Unmatched == nil || len(*d.Unmatched) != 1 || (*d.Unmatched)[0].Order != "o9" || (*d.Unmatched)[0].How != gen.NoAccount {
		t.Fatalf("the answer of the loading: %s", got.Body)
	}

	list := decodeAs[gen.MoneyDocumentList](t, o.call(t, http.MethodGet, "/api/v1/money/documents?from=2026-11-01&to=2026-11-30", "").Body)
	if len(list.Accounts) != 1 || len(list.Accounts[0].Documents) != 1 || list.Accounts[0].Documents[0].Source == nil ||
		*list.Accounts[0].Documents[0].Source != gen.MoneyDocumentRowSourceFile {
		t.Fatalf("the list of documents: %+v", list)
	}

	after := o.accountTotals(t, id)
	if after.Payout != 120000 || after.Profit == nil || *after.Profit != 120000-50000-5000+10000 ||
		after.Coverage == nil || after.Coverage.Counted != 1 || after.Coverage.Uncovered != 0 || !after.Final {
		t.Fatalf("the sale the report covers: payout %d, profit %v, coverage %+v, %+v", after.Payout, after.Profit, after.Coverage, after)
	}

	money := decodeAs[gen.ProfitAnswer](t, o.call(t, http.MethodGet, "/api/v1/profit", "").Body).MoneyReadings
	if len(money) != 1 || money[0].LoadsFile == nil || !*money[0].LoadsFile || money[0].FilesLoaded == nil || *money[0].FilesLoaded != 1 ||
		money[0].LastFilePaid == nil || money[0].LastFilePaid.String() != "2026-11-16" {
		t.Fatalf("the account's money reading: %+v", money)
	}

	path := "/api/v1/accounts/" + strconv.FormatInt(id, 10) + "/money/documents/" + url.PathEscape(fileReport)
	if got := o.call(t, http.MethodDelete, path, ""); got.Status != http.StatusNoContent {
		t.Fatalf("the removal: %d %s", got.Status, got.Body)
	}

	removed := o.accountTotals(t, id)
	if removed.Profit != nil || removed.Coverage == nil || removed.Coverage.Uncovered != 1 || removed.Final {
		t.Fatalf("the sale after the report is removed: profit %v, coverage %+v", removed.Profit, removed.Coverage)
	}

	if got := o.call(t, http.MethodDelete, path, ""); got.Status != http.StatusNotFound {
		t.Fatalf("a removed report removed again: %d %s", got.Status, got.Body)
	}
}

func TestAFileTheAdapterCannotReadIsRefusedByItsCodeAndALargeFileIsTaken(t *testing.T) {
	t.Parallel()

	o, filing, id := filingOwner(t)

	refused := o.loadFile(t, id, "NOT A REPORT")
	if refused.Status != http.StatusUnprocessableEntity || !strings.Contains(refused.Body, `"code":"`+memadapter.CodeNotAReport+`"`) {
		t.Fatalf("a file the adapter cannot read: %d %s", refused.Status, refused.Body)
	}

	large := strings.Repeat("x", 3<<20)
	filing.PutFile(large, marketplace.MoneyDocument{
		MoneyDocumentRef: marketplace.MoneyDocumentRef{Number: "Договор №002 от 2026-11-16", From: "2026-11-16", To: "2026-11-16"},
		Contract:         "Договор", Title: "002", Issued: "2026-11-16", Sum: kopecks(0),
	})

	if got := o.loadFile(t, id, large); got.Status != http.StatusOK {
		t.Fatalf("a file of 3 MB: %d %s", got.Status, got.Body)
	}

	tooLarge := `{"name":"report.xlsx","content":"` + strings.Repeat("A", 41<<20) + `"}`
	if got := o.call(t, http.MethodPost, "/api/v1/accounts/"+strconv.FormatInt(id, 10)+"/money/file", tooLarge); got.Status != http.StatusBadRequest {
		t.Fatalf("a body above 40 MB: %d", got.Status)
	}

	if got := o.call(t, http.MethodPost, "/api/v1/accounts/"+strconv.FormatInt(id, 10)+"/money/file", `{"name":"a","content":"не base64"}`); got.Status != http.StatusBadRequest {
		t.Fatalf("a body whose content is not base64: %d %s", got.Status, got.Body)
	}

	if got := o.loadFile(t, id+100, "REPORT"); got.Status != http.StatusNotFound {
		t.Fatalf("an account that does not exist: %d %s", got.Status, got.Body)
	}
}

func TestAnAccountWhoseMarketplaceGivesNoFileRefusesOneAndNoDocumentReadIsRemoved(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	id := salesOf(t, o)
	moneyOf(t, o, id)

	if got := o.loadFile(t, id, "REPORT"); got.Status != http.StatusUnprocessableEntity || !strings.Contains(got.Body, `"code":"money_file_not_supported"`) {
		t.Fatalf("a file loaded into an account of a marketplace that gives none: %d %s", got.Status, got.Body)
	}

	if got := o.call(t, http.MethodDelete, "/api/v1/accounts/"+strconv.FormatInt(id, 10)+"/money/documents/501", ""); got.Status != http.StatusUnprocessableEntity {
		t.Fatalf("a document read from the marketplace removed: %d %s", got.Status, got.Body)
	}
}

func TestTheBellNamesTheSalesOlderThan21DaysThatNoReportCovers(t *testing.T) {
	t.Parallel()

	o, _, id := filingOwner(t)
	at := apikit.Noon()

	err := o.f.Store.Do(t.Context(), func(q *store.Queries) error {
		_, err := q.PutSales(t.Context(), id, []store.Sale{
			{Number: "o2/a", Kind: "sale", Order: "o2", Product: "a", Units: 1, At: at.AddDate(0, 0, -22), Revenue: kopecks(1000), Currency: "RUB"},
			{Number: "o3/a", Kind: "sale", Order: "o3", Product: "a", Units: 1, At: at.AddDate(0, 0, -30), Revenue: kopecks(1000), Currency: "RUB"},
			{Number: "o4/a", Kind: "sale", Order: "o4", Product: "a", Units: 1, At: at.AddDate(0, 0, -21), Revenue: kopecks(1000), Currency: "RUB"},
		}, at, at.Location())

		return err
	})
	if err != nil {
		t.Fatalf("write: %v", err)
	}

	list := decodeAs[gen.NoticeList](t, o.call(t, http.MethodGet, "/api/v1/notices", "").Body)

	var found []gen.Notice

	for _, n := range list.Notices {
		if n.Source == gen.NoticeSourceMoney {
			found = append(found, n)
		}
	}

	if len(found) != 1 || found[0].Code != "money_file_missing" || found[0].Tone != gen.NoticeToneInfo || found[0].Params == nil ||
		(*found[0].Params)["marketplace"] != "memory" || (*found[0].Params)["sales"] != float64(2) || (*found[0].Params)["since"] != "2026-10-18" ||
		(*found[0].Params)["days"] != float64(21) {
		t.Fatalf("the bell's notices of the money: %+v", found)
	}
}

func TestTheRecordsOfAnOrderOfTwoProductsSayTheirMoneyWasSplitByWyo(t *testing.T) {
	t.Parallel()

	o, filing, id := filingOwner(t)
	ctx := t.Context()
	at := apikit.Noon()

	err := o.f.Store.Do(ctx, func(q *store.Queries) error {
		_, err := q.PutSales(ctx, id, []store.Sale{
			{Number: "o2/a", Kind: "sale", Order: "o2", Product: "a", Units: 1, At: at.AddDate(0, 0, -2), Revenue: kopecks(30000), Currency: "RUB", Status: "DELIVERED"},
			{Number: "o2/b", Kind: "sale", Order: "o2", Product: "b", Units: 1, At: at.AddDate(0, 0, -2), Revenue: kopecks(70000), Currency: "RUB", Status: "DELIVERED"},
		}, at, at.Location())

		return err
	})
	if err != nil {
		t.Fatalf("write: %v", err)
	}

	paid := int64(100001)
	filing.PutFile("SPLIT", marketplace.MoneyDocument{
		MoneyDocumentRef: marketplace.MoneyDocumentRef{Number: "Договор №002 от 2026-11-16", From: "2026-11-16", To: "2026-11-16", Control: &paid},
		Contract:         "Договор", Title: "002", Issued: "2026-11-16", Sum: &paid,
		Sales: []marketplace.MoneySale{{ByOrder: true, PayoutFrom: kopecks(paid), Words: "Товары продавцов", Sale: marketplace.Sale{
			Kind: marketplace.SaleSold, Order: "o2", Currency: marketplace.Rouble,
		}}},
	})

	if got := o.loadFile(t, id, "SPLIT"); got.Status != http.StatusOK {
		t.Fatalf("the loading: %d %s", got.Status, got.Body)
	}

	list := decodeAs[gen.SaleList](t, o.call(t, http.MethodGet, "/api/v1/sales?from=2026-11-01&to=2026-11-30", "").Body)
	split := map[string]bool{}

	for _, s := range list.Sales {
		split[s.Number] = s.Split != nil && *s.Split
	}

	if want := map[string]bool{"o1/a": false, "o2/a": true, "o2/b": true}; !maps.Equal(split, want) {
		t.Fatalf("the records split by wyo: %v, want %v", split, want)
	}
}
