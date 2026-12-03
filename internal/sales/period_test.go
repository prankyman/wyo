package sales_test

import (
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/profit"
	"github.com/prankyman/wyo/internal/sales"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/storekit"
)

var moscow = time.FixedZone("MSK", 3*60*60)

func amount(n int64) *int64 { return &n }

// account adds an account of a marketplace and gives its id.
func account(t *testing.T, s *store.Store, code, secret string) int64 {
	t.Helper()

	var added store.Account

	err := s.Do(t.Context(), func(q *store.Queries) (err error) {
		added, err = q.InsertAccount(t.Context(), store.Account{
			Marketplace: code, Name: code, State: "working", SecretName: secret, KeyLast4: "…1234", DeadlineHours: 48, CreatedAt: noon,
		})

		return err
	})
	if err != nil {
		t.Fatalf("InsertAccount: %v", err)
	}

	return added.ID
}

func TestAPeriodIsCountedFromItsRecordsTheirMatchedProductsTheCostPricesAndTheTax(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	wb, oz := account(t, s, "wildberries", "a.key"), account(t, s, "ozon", "b.key")

	shirt := []sales.Key{{Kind: sales.ByBarcode, Value: "4601"}}
	save(t, s, shirt, 30000, "2026-11-01")

	err := s.Do(ctx, func(q *store.Queries) error {
		if _, err := q.PutProducts(ctx, wb, []store.Product{{AccountID: wb, Number: "c1", Card: "100", Article: "SHIRT", Barcodes: []string{"4601"}}}, noon); err != nil {
			return err
		}

		list := []struct {
			account int64
			sale    store.Sale
		}{
			// Sold on 10 November, before the period; its return on 20 November takes back its amounts.
			{wb, store.Sale{Number: "S1", Kind: "sale", Order: "o1", Card: "100", Barcode: "4601", Units: 1, At: time.Date(2026, 11, 10, 9, 0, 0, 0, moscow), Revenue: amount(150000), Payout: amount(120000), Currency: "RUB"}},
			{wb, store.Sale{Number: "R1", Kind: "return", Order: "o1", Card: "100", Barcode: "4601", Units: 1, At: time.Date(2026, 11, 20, 9, 0, 0, 0, moscow), Currency: "RUB"}},
			{wb, store.Sale{Number: "S2", Kind: "sale", Order: "o2", Barcode: "4601", Units: 2, At: time.Date(2026, 11, 21, 9, 0, 0, 0, moscow), Revenue: amount(300000), Payout: amount(240000), Currency: "RUB"}},
			{oz, store.Sale{Number: "777/1", Kind: "sale", Order: "p1", Product: "777", Barcode: "4700", Units: 1, At: time.Date(2026, 11, 21, 9, 0, 0, 0, moscow), Revenue: amount(100000), Payout: amount(80000), Currency: "RUB"}},
			{oz, store.Sale{Number: "T/1", Kind: "sale", Order: "t", Barcode: "4601", Units: 5, At: time.Date(2026, 11, 21, 9, 0, 0, 0, moscow), Revenue: amount(1), Payout: amount(1), Currency: "RUB", Test: true}},
		}

		for _, r := range list {
			if _, err := q.PutSales(ctx, r.account, []store.Sale{r.sale}, noon, moscow); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	d, err := sales.Read(ctx, s.Read(), "2026-11-15", "2026-11-30", profit.Tax{Rate: 600, Base: profit.OfRevenue}, nil)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}

	r := sales.Count(d)
	shirtTotals, scarf := r.Result.Products["b:4601"], r.Result.Products["b:4700"]

	// The shirt: two sold for 240 000 at 300 each, one returned taking back 120 000 and its cost: payout 120 000, cost 30 000.
	if shirtTotals.Sold != 2 || shirtTotals.Returned != 1 || shirtTotals.Payout != 120000 || shirtTotals.Cost != 30000 ||
		*shirtTotals.Profit != 90000 || scarf.WithoutCost != 1 || scarf.Profit != nil || r.Result.Business.Profit != nil {
		t.Fatalf("shirt %+v, scarf %+v, business %+v", shirtTotals, scarf, r.Result.Business)
	}

	if wbTotals := r.Result.Marketplaces["wildberries"]; *wbTotals.Profit != 90000 || *r.Result.Business.Tax != 6*(150000+100000)/100 {
		t.Fatalf("wildberries %+v, business %+v", wbTotals, r.Result.Business)
	}

	if _, ok := r.Catalogue.Product("b:4601"); !ok || len(r.Prices["b:4601"].Prices) != 1 {
		t.Fatalf("the catalogue and the prices of the shirt: %+v", r.Prices)
	}
}

func TestAPeriodCountsTheChargesBeyondThePayoutsOfItsDaysEachNamedByItsMatchedProduct(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	wb := account(t, s, "wildberries", "a.key")
	save(t, s, []sales.Key{{Kind: sales.ByBarcode, Value: "4601"}}, 30000, "2026-11-01")

	err := s.Do(ctx, func(q *store.Queries) error {
		if _, err := q.PutProducts(ctx, wb, []store.Product{{AccountID: wb, Number: "c1", Card: "100", Size: "M", Article: "SHIRT", Barcodes: []string{"4601"}}}, noon); err != nil {
			return err
		}

		return q.PutMoneyDocument(ctx, wb, store.MoneyRows{
			MoneyDocument: store.MoneyDocument{Number: "501", From: "2026-11-16", To: "2026-11-22"},
			Sales: []store.MoneySale{{ByOrder: true, Sale: store.Sale{
				Number: "srid/o1", Kind: "sale", Order: "o1", Card: "100", Size: "M", Barcode: "4601", Units: 1, Revenue: amount(150000),
				Payout: amount(118000), Currency: "RUB", At: time.Date(2026, 11, 18, 9, 0, 0, 0, moscow),
				Charges: []store.SaleAmount{{Kind: "vw", Amount: 32000, Group: "commission"}},
			}}},
			Charges: []store.Charge{
				// By the card and the size alone: the shirt's.
				{Kind: "paidStorage", Group: "storage", Amount: 2000, Day: "2026-11-19", Card: "100", Size: "M", Currency: "RUB"},
				{Kind: "penalty", Group: "fines", Amount: 1000, Day: "2026-11-20", Currency: "RUB"},
				// Outside the period.
				{Kind: "penalty", Group: "fines", Amount: 7000, Day: "2026-11-16", Currency: "RUB"},
			},
		}, noon, moscow)
	})
	if err != nil {
		t.Fatal(err)
	}

	d, err := sales.Read(ctx, s.Read(), "2026-11-17", "2026-11-30", profit.Tax{}, nil)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}

	r := sales.Count(d).Result
	shirt, wbTotals := r.Products["b:4601"], r.Marketplaces["wildberries"]

	if shirt.BeyondTotal != 2000 || *shirt.Profit != 118000-2000-30000 || !shirt.Final || shirt.Preliminary ||
		shirt.Charges[0].Group != "commission" {
		t.Fatalf("the shirt %+v", shirt)
	}

	if wbTotals.BeyondTotal != 3000 || wbTotals.WithoutProduct != 1000 || *wbTotals.Profit != 118000-3000-30000 {
		t.Fatalf("wildberries %+v", wbTotals)
	}
}

// TestAChargeThatNamesOnlyACardIsTheProductTheSalesOfThatCardAreCountedFor: Ozon's accruals name a product's fee by its SKU
// alone, and a sale of it gives the SKU and the article. With no catalogue read, the fee is still the product the sales of that
// SKU are counted for; a fee of a SKU that neither the catalogue nor a sale names is no product's.
func TestAChargeThatNamesOnlyACardIsTheProductTheSalesOfThatCardAreCountedFor(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	oz := account(t, s, "ozon", "o.key")

	err := s.Do(ctx, func(q *store.Queries) error {
		return q.PutMoneyDocument(ctx, oz, store.MoneyRows{
			MoneyDocument: store.MoneyDocument{Number: "2026-11", From: "2026-11-01", To: "2026-11-30"},
			Sales: []store.MoneySale{{ByOrder: true, Sale: store.Sale{
				Number: "9001-0001-1/2001", Kind: "sale", Order: "9001-0001-1", Card: "2001", Article: "SHIRT-OZ", Units: 1,
				Revenue: amount(120000), Payout: amount(96000), Currency: "RUB", At: time.Date(2026, 11, 18, 9, 0, 0, 0, moscow),
			}}},
			Charges: []store.Charge{
				{Kind: "item fee", Group: "other", Amount: 1500, Day: "2026-11-18", Card: "2001", Currency: "RUB"},
				{Kind: "item fee", Group: "other", Amount: 700, Day: "2026-11-18", Card: "9999", Currency: "RUB"},
			},
		}, noon, moscow)
	})
	if err != nil {
		t.Fatal(err)
	}

	d, err := sales.Read(ctx, s.Read(), "2026-11-17", "2026-11-30", profit.Tax{}, nil)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}

	r := sales.Count(d).Result

	if shirt := r.Products["a:shirt-oz"]; shirt.BeyondTotal != 1500 {
		t.Fatalf("the shirt %+v, want the fee of its SKU, 1 500", shirt)
	}

	if ozon := r.Marketplaces["ozon"]; ozon.BeyondTotal != 2200 || ozon.WithoutProduct != 700 {
		t.Fatalf("ozon %+v, want 2 200 beyond the payouts, 700 of them no product's", ozon)
	}

	if len(r.Products) != 1 {
		t.Fatalf("the products %v, want the shirt only", r.Products)
	}
}
