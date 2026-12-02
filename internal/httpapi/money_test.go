package httpapi_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/httpapi"
	"github.com/prankyman/wyo/internal/httpapi/gen"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/apikit"
	"github.com/prankyman/wyo/internal/testkit/storekit"
)

// moneyOf writes, beside salesOf's records, a weekly report that makes the shirt's sale final with a delivery charge of the
// shirt and a fine without a product, its control total that differs by 1 000 kopecks, a day of another document that
// agrees, a control total of a period whose days were not all read, the name of a kind of charge, and the marks of the
// account's money reading.
func moneyOf(t *testing.T, o owner, id int64) {
	t.Helper()

	ctx := t.Context()
	at := apikit.Noon()

	err := o.f.Store.Do(ctx, func(q *store.Queries) error {
		control, agreed := int64(200000-9000-1000+1000), int64(-500)

		if err := q.PutMoneyDocument(ctx, id, store.MoneyRows{
			MoneyDocument: store.MoneyDocument{Number: "501", From: "2026-11-09", To: "2026-11-15", Version: "v1", Control: &control},
			Sales: []store.MoneySale{{Sale: store.Sale{
				Number: "S1", Kind: "sale", Order: "o1", Product: "a", Barcode: "4601", Units: 2, Revenue: kopecks(240000), Payout: kopecks(200000),
				Currency: "RUB", Charges: []store.SaleAmount{{Kind: "vw", Amount: 40000, Group: "commission"}},
			}}},
			Charges: []store.Charge{
				{Kind: "deliveryService", Group: "delivery", Amount: 9000, Day: "2026-11-15", Order: "o1", Barcode: "4601", Currency: "RUB"},
				{Kind: "42", Group: "other", Amount: 1000, Day: "2026-11-15", Currency: "RUB"},
			},
		}, at, at.Location()); err != nil {
			return err
		}

		if err := q.PutMoneyDocument(ctx, id, store.MoneyRows{
			MoneyDocument: store.MoneyDocument{Number: "2026-11-16", From: "2026-11-16", To: "2026-11-16", Control: &agreed},
			Charges:       []store.Charge{{Kind: "42", Group: "other", Amount: 500, Day: "2026-11-16", Currency: "RUB"}},
		}, at, at.Location()); err != nil {
			return err
		}

		if err := q.PutMoneyControl(ctx, store.MoneyControl{AccountID: id, From: "2026-11-01", To: "2026-11-30", Control: 5, ReadAt: at}); err != nil {
			return err
		}

		if err := q.PutMarketplaceNames(ctx, id, []store.MarketplaceName{{Number: "42", Name: "Подписка", Description: "Плата за подписку"}}, at); err != nil {
			return err
		}

		if err := q.PutMark(ctx, id, "money.daily", "1763370000", at); err != nil {
			return err
		}

		return q.PutMark(ctx, id, "money.history", `{"queue":[],"stopped":{"code":"money.too_old","text":"Данные старше 90 дней недоступны"}}`, at)
	})
	if err != nil {
		t.Fatalf("write: %v", err)
	}
}

func TestAMoneyDocumentMakesTheProfitFinalAndItsChargesBeyondThePayoutsCountWithTheirKinds(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	id := salesOf(t, o)
	moneyOf(t, o, id)

	answer := decodeAs[gen.ProfitAnswer](t, o.call(t, http.MethodGet, "/api/v1/profit?from=2026-11-10&to=2026-11-17", "").Body)
	b := answer.Business

	if !b.Final || !b.Preliminary || b.BeyondTotal != 10500 || b.WithoutProduct != 1500 || len(b.Beyond) != 2 ||
		b.Beyond[0].Group == nil || *b.Beyond[0].Group != gen.Delivery || b.Charges[0].Group == nil || *b.Charges[0].Group != gen.Commission {
		t.Fatalf("the business: %+v", b)
	}

	if len(answer.ChargeNames) != 1 || answer.ChargeNames[0].Marketplace != "memory" || answer.ChargeNames[0].Name != "Подписка" {
		t.Fatalf("the names of the kinds: %+v", answer.ChargeNames)
	}

	if len(answer.MoneyReadings) != 1 {
		t.Fatalf("the money readings: %+v", answer.MoneyReadings)
	}

	m := answer.MoneyReadings[0]
	if m.AccountId != id || m.Reads || m.ReadAt == nil || !m.ReadAt.Equal(time.Unix(1763370000, 0)) || !m.HistoryBegun || !m.HistoryDone ||
		m.HistoryStoppedText == nil || *m.HistoryStoppedText != "Данные старше 90 дней недоступны" {
		t.Fatalf("the money reading: %+v", m)
	}

	products := decodeAs[gen.ProfitProductList](t, o.call(t, http.MethodGet, "/api/v1/profit/products?from=2026-11-10&to=2026-11-17", "").Body)
	if len(products.ChargeNames) != 1 || products.Products[1].Product.Id != "b:4601" || products.Products[1].Totals.BeyondTotal != 9000 {
		t.Fatalf("the products: %+v", products)
	}

	sales := decodeAs[gen.SaleList](t, o.call(t, http.MethodGet, "/api/v1/sales?from=2026-11-10&to=2026-11-17&q=o1", "").Body)
	for _, s := range sales.Sales {
		if s.Number == "S1" && (!s.Final || s.Charges[0].Group == nil || *s.Charges[0].Group != gen.Commission) {
			t.Fatalf("the final sale: %+v", s)
		}
	}

	accounts := decodeAs[gen.AccountList](t, o.call(t, http.MethodGet, "/api/v1/accounts", "").Body)
	if accounts.Accounts[0].Money == nil || !accounts.Accounts[0].Money.HistoryDone {
		t.Fatalf("the account's money reading: %+v", accounts.Accounts[0].Money)
	}
}

func TestTheDocumentsOfAPeriodAreListedWithTheirControlMarks(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	id := salesOf(t, o)
	moneyOf(t, o, id)

	list := decodeAs[gen.MoneyDocumentList](t, o.call(t, http.MethodGet, "/api/v1/money/documents?from=2026-11-10&to=2026-11-17", "").Body)
	if len(list.Accounts) != 1 || list.Accounts[0].AccountId != id || len(list.Accounts[0].Documents) != 2 || len(list.Accounts[0].Periods) != 1 {
		t.Fatalf("the documents: %+v", list)
	}

	day, week := list.Accounts[0].Documents[0], list.Accounts[0].Documents[1]
	if day.Number != "2026-11-16" || day.Mark.State != gen.ControlMarkStateAgrees || week.Number != "501" || week.Mark.State != gen.ControlMarkStateDiffers ||
		week.Mark.Difference != -1000 || week.Total != 200000-10000 || *week.Control != 191000 {
		t.Fatalf("the day %+v and the week %+v", day, week)
	}

	// November's control total: two documents of its days read, 30 days long, so it is not compared yet.
	if p := list.Accounts[0].Periods[0]; p.Mark.State != gen.ControlMarkStatePartial || p.Documents != 2 || p.Total != 190000-500 || p.Control != 5 {
		t.Fatalf("the period: %+v", p)
	}
}

func TestEachAccountListsOnlyItsOwnDocumentsAndPeriods(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	id := salesOf(t, o)
	moneyOf(t, o, id)

	ctx := t.Context()
	at := apikit.Noon()

	var other int64

	err := o.f.Store.Do(ctx, func(q *store.Queries) error {
		a, err := q.InsertAccount(ctx, store.Account{
			Marketplace: "memory", Name: "Второй", State: "working", SecretName: "other.key", KeyLast4: "…wxyz", DeadlineHours: 48, CreatedAt: at,
		})
		if err != nil {
			return err
		}

		other = a.ID

		return q.PutMoneyControl(ctx, store.MoneyControl{AccountID: other, From: "2026-11-01", To: "2026-11-30", Control: 7, ReadAt: at})
	})
	if err != nil {
		t.Fatalf("write: %v", err)
	}

	list := decodeAs[gen.MoneyDocumentList](t, o.call(t, http.MethodGet, "/api/v1/money/documents?from=2026-11-10&to=2026-11-17", "").Body)
	if len(list.Accounts) != 2 {
		t.Fatalf("the accounts: %+v", list.Accounts)
	}

	for _, acc := range list.Accounts {
		switch acc.AccountId {
		case id:
			if len(acc.Documents) != 2 || len(acc.Periods) != 1 || acc.Periods[0].Control != 5 {
				t.Errorf("the first account: %+v", acc)
			}
		case other:
			if len(acc.Documents) != 0 || len(acc.Periods) != 1 || acc.Periods[0].Control != 7 || acc.Periods[0].Documents != 0 ||
				acc.Periods[0].Mark.State != gen.ControlMarkStatePartial {
				t.Errorf("the second account: %+v", acc)
			}
		default:
			t.Errorf("an account of no one: %+v", acc)
		}
	}
}

func TestTheDocumentsAnswerInternalWhenTheDatabaseIsGone(t *testing.T) {
	t.Parallel()

	o := signedIn(t)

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

	got := apikit.Do(t, h, apikit.Request{Method: http.MethodGet, Path: "/api/v1/money/documents", Cookie: o.cookie})
	if got.Status != http.StatusInternalServerError || got.Body != `{"error":{"code":"internal"}}` {
		t.Fatalf("with the database gone: %d %s", got.Status, got.Body)
	}
}
