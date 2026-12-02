package httpapi_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/httpapi"
	"github.com/prankyman/wyo/internal/httpapi/gen"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/apikit"
	"github.com/prankyman/wyo/internal/testkit/storekit"
)

func kopecks(n int64) *int64 { return &n }

// salesOf writes an account of the marketplace in memory with a shirt and a cap, an order of the shirt with its prices,
// and three records of the week before noon: the shirt sold twice (on order "o1"), one of them returned, and the cap sold.
func salesOf(t *testing.T, o owner) int64 {
	t.Helper()

	ctx := t.Context()

	var id int64

	err := o.f.Store.Do(ctx, func(q *store.Queries) error {
		a, err := q.InsertAccount(ctx, store.Account{
			Marketplace: "memory", Name: "Продажи в памяти", State: "working", SecretName: "sales.key", KeyLast4: "…abcd",
			DeadlineHours: 48, CreatedAt: apikit.Noon(),
		})
		if err != nil {
			return err
		}

		id = a.ID
		at := apikit.Noon()

		if _, err := q.PutProducts(ctx, id, []store.Product{
			{Number: "a", Article: "SHIRT", Name: "Рубашка", Barcodes: []string{"4601"}},
			{Number: "b", Article: "CAP", Name: "Кепка", Barcodes: []string{"4700"}},
		}, at); err != nil {
			return err
		}

		if _, _, err := q.InsertOrder(ctx, store.Order{
			AccountID: id, Number: "o1", Scheme: "fbs", State: "received", CreatedAt: at.Add(-72 * time.Hour), UpdatedAt: at,
			Lines: []store.OrderLine{{ProductID: "a", Article: "SHIRT", Barcodes: []string{"4601"}, Quantity: 2, BuyerPrice: kopecks(99000), SellerPrice: kopecks(120000), Currency: "RUB"}},
		}); err != nil {
			return err
		}

		day := at.Add(-48 * time.Hour)
		_, err = q.PutSales(ctx, id, []store.Sale{
			{Number: "S1", Kind: "sale", Order: "o1", Product: "a", Barcode: "4601", Article: "SHIRT", Name: "Рубашка", Units: 2, At: day, Revenue: kopecks(240000), Payout: kopecks(200000), Currency: "RUB", Status: "Продажа", Charges: []store.SaleAmount{{Kind: "Комиссия", Amount: 40000}}},
			{Number: "R1", Kind: "return", Order: "o1", Product: "a", Barcode: "4601", Units: 1, At: day.Add(time.Hour), Currency: "RUB", Status: "Возврат"},
			{Number: "S2", Kind: "sale", Order: "o2", Product: "b", Barcode: "4700", Article: "CAP", Units: 1, At: day, Revenue: kopecks(50000), Payout: kopecks(40000), Currency: "RUB", Status: "Продажа"},
			{Number: "T1", Kind: "sale", Order: "o3", Product: "b", Units: 1, At: day, Revenue: kopecks(1), Payout: kopecks(1), Currency: "RUB", Test: true},
		}, at, at.Location())

		return err
	})
	if err != nil {
		t.Fatalf("write: %v", err)
	}

	return id
}

func TestProfitIsNotCountedWithoutACostPriceAndSaysWhyAndATypedPriceCountsIt(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	salesOf(t, o)

	before := decodeAs[gen.ProfitAnswer](t, o.call(t, http.MethodGet, "/api/v1/profit?from=2026-11-10&to=2026-11-17", "").Body)
	if b := before.Business; b.Profit != nil || b.WithoutCost != 2 || b.Sold != 3 || b.Returned != 1 || b.Payout != 140000 ||
		!b.Preliminary || before.From.String() != "2026-11-10" || len(before.Marketplaces) != 1 || before.Marketplaces[0].Accounts[0].AccountName != "Продажи в памяти" ||
		before.TaxRate != 0 || before.TaxBase != gen.Revenue || len(before.Readings) != 1 || before.Readings[0].Reads || !before.Readings[0].Read {
		t.Fatalf("before any cost price: %+v", before)
	}

	for _, body := range []string{`{"product":"b:4601","price":30000,"from":"2026-11-01"}`, `{"product":"b:4700","price":10000,"from":"2026-11-01"}`} {
		if got := o.call(t, http.MethodPut, "/api/v1/cost-prices", body); got.Status != http.StatusOK {
			t.Fatalf("a price: %d %s", got.Status, got.Body)
		}
	}

	if _, err := o.f.Settings.Save(t.Context(), "tax", map[string]any{"tax.rate": float64(600), "tax.base": "revenue"}); err != nil {
		t.Fatalf("the tax: %v", err)
	}

	after := decodeAs[gen.ProfitAnswer](t, o.call(t, http.MethodGet, "/api/v1/profit?from=2026-11-10&to=2026-11-17", "").Body)
	// The shirt: 200 000 for two, one returned (100 000 back), cost 30 000; the cap 40 000, cost 10 000: profit 100 000.
	if b := after.Business; b.Profit == nil || *b.Profit != 100000 || b.Tax == nil || *b.Tax != 10200 || *b.AfterTax != 89800 {
		t.Fatalf("after the prices: %+v", after.Business)
	}
}

func TestTheProductsOfAPeriodTheirFiltersAndTheirCostPricesAreAnswered(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	salesOf(t, o)
	o.call(t, http.MethodPut, "/api/v1/cost-prices", `{"product":"b:4700","price":10000,"from":"2026-11-01"}`)

	list := decodeAs[gen.ProfitProductList](t, o.call(t, http.MethodGet, "/api/v1/profit/products?from=2026-11-10&to=2026-11-17", "").Body)
	if list.Total != 2 || list.Products[0].Product.Article != "CAP" || list.Products[1].Product.Id != "b:4601" ||
		list.Products[1].Totals.Profit != nil || len(list.Products[1].Marketplaces) != 1 || list.Products[0].Product.History[0].Price != 10000 ||
		list.Products[1].Products[0].Number != "a" {
		t.Fatalf("the products: %+v", list)
	}

	without := decodeAs[gen.ProfitProductList](t, o.call(t, http.MethodGet, "/api/v1/profit/products?from=2026-11-10&to=2026-11-17&filter=withoutCost", "").Body)
	found := decodeAs[gen.ProfitProductList](t, o.call(t, http.MethodGet, "/api/v1/profit/products?filter=all&q=4700", "").Body)

	if without.Total != 1 || without.Products[0].Product.Id != "b:4601" || found.Total != 1 || found.Products[0].Product.Id != "b:4700" {
		t.Fatalf("without a cost price %+v; found %+v", without, found)
	}

	prices := decodeAs[gen.CostPriceList](t, o.call(t, http.MethodGet, "/api/v1/cost-prices", "").Body)
	if len(prices.Products) != 2 || prices.Products[0].Id != "b:4700" || len(prices.Products[0].History) != 1 || !prices.Products[1].CanKeep ||
		prices.Products[1].Marketplaces[0] != "memory" || len(prices.Products[1].History) != 0 {
		t.Fatalf("the cost prices: %+v", prices)
	}

	cases := []struct {
		body   string
		status int
	}{
		{`{"product":"b:4601","price":-1,"from":"2026-11-01"}`, http.StatusUnprocessableEntity},
		{`{"product":"n:1/x","price":1,"from":"2026-11-01"}`, http.StatusNotFound},
		{`{"product":"b:4601","price":1}`, http.StatusBadRequest},
	}

	for _, tc := range cases {
		if got := o.call(t, http.MethodPut, "/api/v1/cost-prices", tc.body); got.Status != tc.status {
			t.Fatalf("a wrong price %s: %d %s", tc.body, got.Status, got.Body)
		}
	}
}

func TestTheRowsOfACostPriceFileAreSavedAndTheRefusedOnesAnswered(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	salesOf(t, o)

	body := `{"rows":[{"line":2,"barcodes":["4601"],"article":"","price":"300","from":""},{"line":3,"barcodes":["0000"],"article":"","price":"1","from":""}]}`
	got := o.call(t, http.MethodPost, "/api/v1/cost-prices/import", body)

	answer := decodeAs[gen.CostPriceImportAnswer](t, got.Body)
	if got.Status != http.StatusOK || answer.Saved != 1 || answer.Changed != 1 || len(answer.Refused) != 1 || answer.Refused[0].Line != 3 ||
		answer.Refused[0].Code != "costPrice.row.notFound" || *answer.Refused[0].Barcode != "0000" {
		t.Fatalf("the import: %d %s", got.Status, got.Body)
	}
}

func TestTheSalesOfAPeriodAreListedNewestFirstAndFoundByAWord(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	salesOf(t, o)

	all := decodeAs[gen.SaleList](t, o.call(t, http.MethodGet, "/api/v1/sales?from=2026-11-10&to=2026-11-17", "").Body)
	if all.Total != 4 || all.Sales[0].Number != "R1" || all.Sales[0].OrderId == nil || all.Sales[0].ProductId != "b:4601" {
		t.Fatalf("the records: %+v", all)
	}

	returns := decodeAs[gen.SaleList](t, o.call(t, http.MethodGet, "/api/v1/sales?from=2026-11-10&to=2026-11-17&kind=return", "").Body)
	found := decodeAs[gen.SaleList](t, o.call(t, http.MethodGet, "/api/v1/sales?from=2026-11-10&to=2026-11-17&q=cap", "").Body)
	byOrder := decodeAs[gen.SaleList](t, o.call(t, http.MethodGet, "/api/v1/sales?from=2026-11-10&to=2026-11-17&q=o2", "").Body)

	// The test record T1 names the cap only by its number: it is found by the matched product's article too, and marked.
	if returns.Total != 1 || found.Total != 2 || byOrder.Total != 1 || byOrder.Sales[0].Number != "S2" || all.Sales[1].Number != "T1" || !all.Sales[1].Test {
		t.Fatalf("returns %+v, found %+v, by order %+v", returns, found, byOrder)
	}
}

func TestAnOrderShowsItsLinesPricesAndThePayoutOfItsSales(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	id := salesOf(t, o)

	order, err := o.f.Store.Read().OrderByNumber(t.Context(), id, "o1")
	if err != nil {
		t.Fatal(err)
	}

	got := decodeAs[gen.OrderDetails](t, o.call(t, http.MethodGet, fmt.Sprintf("/api/v1/orders/%d", order.ID), "").Body)
	line, payout := got.Order.Lines[0], got.Order.Payout

	// Two sold for 200 000, one returned: 100 000 back; the order's payout is 100 000.
	if *line.BuyerPrice != 99000 || *line.SellerPrice != 120000 || *line.Currency != "RUB" || payout == nil || *payout.Amount != 100000 ||
		!payout.Preliminary || payout.Waiting {
		t.Fatalf("the order: %+v, payout %+v", line, payout)
	}

	// The list shows the same payout on the order's row (the maintainer: «in the list and in its details»).
	list := decodeAs[gen.OrderList](t, o.call(t, http.MethodGet, "/api/v1/orders?q=o1", "").Body)
	if len(list.Orders) != 1 || list.Orders[0].Payout == nil || *list.Orders[0].Payout.Amount != 100000 || *list.Orders[0].Lines[0].BuyerPrice != 99000 {
		t.Fatalf("the list: %+v", list.Orders)
	}
}

func TestEachAccountSaysHowFarItsSalesAreRead(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	id := salesOf(t, o)

	err := o.f.Store.Do(t.Context(), func(q *store.Queries) error {
		stopped := `{"anchor":1763370000,"to":1760000000,"floor":1730000000,"stopped":{"code":"memory.window.refused","text":"Период слишком большой"}}`

		return q.PutMark(t.Context(), id, "sales.history", stopped, apikit.Noon())
	})
	if err != nil {
		t.Fatal(err)
	}

	list := decodeAs[gen.AccountList](t, o.call(t, http.MethodGet, "/api/v1/accounts", "").Body)
	if len(list.Accounts) != 1 || list.Accounts[0].Sales == nil {
		t.Fatalf("accounts %+v", list.Accounts)
	}

	sales := list.Accounts[0].Sales
	if sales.AccountId != id || !sales.Read || sales.HistoryStoppedText == nil || *sales.HistoryStoppedText != "Период слишком большой" {
		t.Fatalf("the account's sales: %+v", sales)
	}
}

func TestTheOverviewCardCountsTheLast30DaysAndRefreshIsAnsweredOnceInFiveMinutes(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	salesOf(t, o)

	card := decodeAs[gen.SalesOverview](t, o.call(t, http.MethodGet, "/api/v1/overview/sales", "").Body)
	if card.Sold != 3 || card.Revenue != 170000 || card.Profit != nil || card.WithoutCost != 2 || !card.Read || card.Reads ||
		card.To.String() != "2026-11-17" || card.From.String() != "2026-10-19" {
		t.Fatalf("the card: %+v", card)
	}

	first := o.call(t, http.MethodPost, "/api/v1/sales/refresh", "")
	second := o.call(t, http.MethodPost, "/api/v1/sales/refresh", "")

	if first.Status != http.StatusAccepted || second.Status != http.StatusTooManyRequests || !strings.Contains(second.Body, "too_soon") {
		t.Fatalf("refresh: %d %s; again %d %s", first.Status, first.Body, second.Status, second.Body)
	}
}

func TestAHistoryTheMarketplaceStoppedIsAnsweredWithItsWordsAndARecordOutsideTheCatalogueIsNamedByItsOwn(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	id := salesOf(t, o)
	ctx := t.Context()

	err := o.f.Store.Do(ctx, func(q *store.Queries) error {
		stopped := `{"anchor":1763370000,"to":1760000000,"floor":1730000000,"stopped":{"code":"memory.window.refused","text":"Период слишком старый"}}`
		if err := q.PutMark(ctx, id, "sales.history", stopped, apikit.Noon()); err != nil {
			return err
		}

		_, err := q.PutSales(ctx, id, []store.Sale{
			{Number: "S9", Kind: "sale", Order: "o9", Barcode: "9999", Article: "SCARF", Name: "Шарф", Units: 1, At: apikit.Noon().Add(-time.Hour), Revenue: kopecks(1000), Payout: kopecks(900), Currency: "RUB"},
		}, apikit.Noon(), apikit.Noon().Location())

		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	answer := decodeAs[gen.ProfitAnswer](t, o.call(t, http.MethodGet, "/api/v1/profit", "").Body)
	if r := answer.Readings[0]; !r.HistoryDone || *r.HistoryStoppedCode != "memory.window.refused" || *r.HistoryStoppedText != "Период слишком старый" ||
		r.HistoryReadBackTo == nil {
		t.Fatalf("the reading: %+v", r)
	}

	list := decodeAs[gen.ProfitProductList](t, o.call(t, http.MethodGet, "/api/v1/profit/products?q=scarf", "").Body)
	if list.Total != 1 || list.Products[0].Product.Id != "b:9999" || list.Products[0].Product.Name != "Шарф" ||
		list.Products[0].Product.Barcodes[0] != "9999" || list.Products[0].Product.Marketplaces[0] != "memory" || len(list.Products[0].Products) != 0 {
		t.Fatalf("a product only a record names: %+v", list)
	}

	saved := decodeAs[gen.CostPriceProduct](t, o.call(t, http.MethodPut, "/api/v1/cost-prices", `{"product":"b:9999","price":500,"from":"2026-11-01"}`).Body)
	if saved.Id != "b:9999" || saved.Barcodes[0] != "9999" || saved.History[0].Price != 500 {
		t.Fatalf("its cost price: %+v", saved)
	}
}

func TestTheSalesAddressesRefuseWrongParametersAndAnswerInternalWhenTheDatabaseIsGone(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	salesOf(t, o)

	rows := make([]string, 0, 10001)
	for i := range 10001 {
		rows = append(rows, fmt.Sprintf(`{"line":%d,"barcodes":[],"article":"A","price":"1","from":""}`, i+2))
	}

	for _, c := range []struct{ method, path, body string }{
		{http.MethodGet, "/api/v1/profit/products?filter=some", ""},
		{http.MethodGet, "/api/v1/profit/products?page=0", ""},
		{http.MethodGet, "/api/v1/sales?kind=gift", ""},
		{http.MethodGet, "/api/v1/sales?page=0", ""},
		{http.MethodPut, "/api/v1/cost-prices", `{"product":"","price":1,"from":"2026-11-01"}`},
		{http.MethodPut, "/api/v1/cost-prices", `{"product":"b:4601","price":1,"from":"2026-11-01","extra":1}`},
		{http.MethodPost, "/api/v1/cost-prices/import", `{"rows":[` + strings.Join(rows, ",") + `]}`},
		{http.MethodPost, "/api/v1/cost-prices/import", `{"rows":`},
	} {
		if got := o.call(t, c.method, c.path, c.body); got.Status != http.StatusBadRequest {
			t.Fatalf("%s %s: %d %s", c.method, c.path, got.Status, got.Body[:min(len(got.Body), 200)])
		}
	}

	// The sessions stay in the fixture's database; the API's own reads go to one that is closed.
	closed := storekit.Open(t)
	if err := closed.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	deps := o.f.Deps
	deps.Refresher, deps.Store = failingRefresher{}, closed

	h, err := httpapi.New(deps)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	refresh := apikit.Do(t, h, apikit.Request{Method: http.MethodPost, Path: "/api/v1/sales/refresh", Body: `{}`, Cookie: o.cookie})
	if refresh.Status != http.StatusInternalServerError || refresh.Body != `{"error":{"code":"internal"}}` {
		t.Fatalf("a refresh that cannot start: %d %s", refresh.Status, refresh.Body)
	}

	for _, c := range []struct{ method, path, body string }{
		{http.MethodGet, "/api/v1/profit", ""},
		{http.MethodGet, "/api/v1/profit/products", ""},
		{http.MethodGet, "/api/v1/sales", ""},
		{http.MethodGet, "/api/v1/cost-prices", ""},
		{http.MethodGet, "/api/v1/overview/sales", ""},
		{http.MethodPut, "/api/v1/cost-prices", `{"product":"b:4601","price":1,"from":"2026-11-01"}`},
		{http.MethodPost, "/api/v1/cost-prices/import", `{"rows":[{"line":2,"barcodes":["4601"],"article":"","price":"1","from":""}]}`},
		{http.MethodGet, "/api/v1/orders/1", ""},
	} {
		got := apikit.Do(t, h, apikit.Request{Method: c.method, Path: c.path, Body: c.body, Cookie: o.cookie})
		if got.Status != http.StatusInternalServerError || got.Body != `{"error":{"code":"internal"}}` {
			t.Fatalf("%s %s with the database gone: %d %s", c.method, c.path, got.Status, got.Body)
		}
	}
}
