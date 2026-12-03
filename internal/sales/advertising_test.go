package sales_test

import (
	"testing"

	"github.com/prankyman/wyo/internal/profit"
	"github.com/prankyman/wyo/internal/sales"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/storekit"
)

// The rules of two made-up marketplaces: «docs» holds its advertising in its money documents, under the kind «boost» read
// before as «Прочее»; «apart» reads it apart from them.
var adRules = map[string]sales.AdvertisingRule{"docs": {InMoneyDocument: true, Kinds: []string{"boost"}}, "apart": {}}

func TestAPeriodCountsTheAdvertisingByEachMarketplacesRuleAndNamesItsProducts(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	docs, apart := account(t, s, "docs", "a.key"), account(t, s, "apart", "b.key")

	err := s.Do(ctx, func(q *store.Queries) error {
		if _, err := q.PutProducts(ctx, apart, []store.Product{{AccountID: apart, Number: "c1", Card: "100", Article: "SHIRT", Barcodes: []string{"4601"}}}, noon); err != nil {
			return err
		}

		if err := q.PutMoneyDocument(ctx, docs, store.MoneyRows{
			MoneyDocument: store.MoneyDocument{Number: "D1", From: "2026-11-20", To: "2026-11-20"},
			Charges: []store.Charge{
				{Kind: "boost", Group: "other", Amount: 3000, Bonus: 1000, Day: "2026-11-20", Currency: "RUB"},
				{Kind: "Штраф", Group: "fines", Amount: 500, Day: "2026-11-20", Currency: "RUB"},
			},
		}, noon, moscow); err != nil {
			return err
		}

		for _, rows := range []struct {
			account int64
			role    string
			amount  int64
			card    string
		}{{docs, "billed", 3000, ""}, {apart, "billed", 10000, ""}, {apart, "attributed", 6000, "100"}} {
			if err := q.PutAdvertising(ctx, rows.account, store.AdvertisingRows{Spend: []store.AdvertisingSpend{{
				Role: rows.role, Source: store.SpendOfAccount, Day: "2026-11-20", Card: rows.card, Amount: rows.amount, Currency: "RUB",
			}}}, noon); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	d, err := sales.Read(ctx, s.Read(), "2026-11-01", "2026-11-30", profit.Tax{}, adRules)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}

	r := sales.Count(d).Result

	if got := r.Marketplaces["docs"].Advertising; got != (profit.AdvertisingTotals{Spent: 3000, WithoutProduct: 3000, Bonus: 1000, Cabinet: 3000}) {
		t.Errorf("the marketplace whose documents hold its advertising: %+v", got)
	}

	if got := r.Marketplaces["apart"].Advertising; got != (profit.AdvertisingTotals{Spent: 10000, WithoutProduct: 4000}) {
		t.Errorf("the marketplace whose advertising is read apart: %+v", got)
	}

	c := sales.NewCatalogue(d.Products)
	if len(c.Products()) != 1 {
		t.Fatalf("the catalogue: %+v", c.Products())
	}

	if got := r.Products[c.Products()[0].ID].Advertising.Spent; got != 6000 {
		t.Errorf("the shirt's advertising %d, want the 60 ₽ tied to it", got)
	}
}

// aCardOfThreeSizes is a dress of one Wildberries card, 300, in the sizes 42, 44 and 46 — three products — with the spend of
// campaign 501 tied to the card alone (Wildberries' statistics name no size), 1 001 kopecks, and a charge of advertising of a money
// document on the card alone, 400 kopecks. sold is how many of each size the period sold, by barcode.
func aCardOfThreeSizes(sold map[string]int) sales.Data {
	d := sales.Data{
		Accounts: []store.Account{{ID: 1, Marketplace: "apart"}},
		Products: []store.Product{
			{AccountID: 1, Number: "d42", Card: "300", Size: "42", Barcodes: []string{"4642"}},
			{AccountID: 1, Number: "d44", Card: "300", Size: "44", Barcodes: []string{"4644"}},
			{AccountID: 1, Number: "d46", Card: "300", Size: "46", Barcodes: []string{"4646"}},
		},
		Advertising: []store.AdvertisingSpend{
			{AccountID: 1, Role: profit.Billed, Campaign: "501", Day: "2026-11-20", Amount: 1001, Currency: "RUB"},
			{AccountID: 1, Role: profit.Attributed, Campaign: "501", Day: "2026-11-20", Amount: 1001, Card: "300", Currency: "RUB"},
		},
		Charges: []store.Charge{
			{AccountID: 1, Kind: "promotion", Group: profit.AdvertisingGroup, Amount: 400, Day: "2026-11-20", Card: "300", Currency: "RUB"},
		},
		Rules: adRules,
	}

	for _, size := range []string{"42", "44", "46"} {
		if units := sold["46"+size]; units > 0 {
			d.Records = append(d.Records, store.Sale{
				AccountID: 1, Kind: profit.Sold, Order: "o" + size, Card: "300", Size: size, Barcode: "46" + size, Units: units,
				Day: "2026-11-20", Currency: "RUB",
			})
		}
	}

	return d
}

// TestTheAdvertisingOfACardOfSeveralSizesIsSplitByTheUnitsEachSizeSold is the maintainer's answer of 2026-12-03: the advertising
// a marketplace ties to a card, not to a size, is split between the card's sizes by the units each sold in the period — 3 of size
// 42 and 1 of size 44 take three quarters and one quarter, size 46 nothing; a kopeck left by the rounding goes to the larger part.
// The campaigns of a size show its part only.
func TestTheAdvertisingOfACardOfSeveralSizesIsSplitByTheUnitsEachSizeSold(t *testing.T) {
	t.Parallel()

	d := aCardOfThreeSizes(map[string]int{"4642": 3, "4644": 1})
	r := sales.Count(d).Result

	// 1 001 × 3/4 = 750.75 → 751 and 1 001 × 1/4 = 250.25 → 250; 400 → 300 and 100.
	for id, want := range map[string]int64{"b:4642": 751 + 300, "b:4644": 250 + 100} {
		if got := r.Products[id].Advertising.Spent; got != want {
			t.Errorf("the advertising of %s is %d, want %d", id, got, want)
		}
	}

	if spent := r.Products["b:4646"].Advertising.Spent; spent != 0 {
		t.Errorf("size 46 sold nothing and carries %d of advertising", spent)
	}

	if m := r.Marketplaces["apart"]; m.Advertising.Spent != 1001+400 || m.Advertising.WithoutProduct != 0 {
		t.Errorf("the marketplace's advertising %+v, want 1 401 spent, all of it a product's", m.Advertising)
	}

	for id, want := range map[string]int64{"b:4642": 751 + 300, "b:4644": 250 + 100} {
		attributed := int64(0)
		for _, row := range sales.Campaigns(d, nil, 0, id) {
			attributed += row.Attributed
		}

		if attributed != want {
			t.Errorf("the campaigns of %s tie %d to it, want %d", id, attributed, want)
		}
	}

	if rows := sales.Campaigns(d, nil, 0, "b:4646"); len(rows) != 0 {
		t.Errorf("the campaigns of size 46, which sold nothing: %+v, want none", rows)
	}
}

// TestTheAdvertisingOfACardNoSizeOfWhichSoldIsNoProducts: with no unit of the card sold in the period there is nothing to split by,
// so the card's advertising stays on the marketplace, «из неё не относится к товару».
func TestTheAdvertisingOfACardNoSizeOfWhichSoldIsNoProducts(t *testing.T) {
	t.Parallel()

	r := sales.Count(aCardOfThreeSizes(nil)).Result

	if m := r.Marketplaces["apart"]; m.Advertising.Spent != 1401 || m.Advertising.WithoutProduct != 1401 {
		t.Errorf("the marketplace's advertising %+v, want 1 401 spent, none of it a product's", m.Advertising)
	}

	for id, p := range r.Products {
		if p.Advertising.Spent != 0 {
			t.Errorf("%s carries %d of advertising", id, p.Advertising.Spent)
		}
	}
}

// TestARefundOfACardsAdvertisingIsSplitTheSameWay: an amount below zero (spend given back) is split by the same units, its sign
// kept, so the parts add up to it.
func TestARefundOfACardsAdvertisingIsSplitTheSameWay(t *testing.T) {
	t.Parallel()

	d := aCardOfThreeSizes(map[string]int{"4642": 3, "4644": 1})
	d.Advertising = []store.AdvertisingSpend{
		{AccountID: 1, Role: profit.Attributed, Campaign: "501", Day: "2026-11-20", Amount: -1001, Card: "300", Currency: "RUB"},
	}
	d.Charges = nil

	r := sales.Count(d).Result
	for id, want := range map[string]int64{"b:4642": -751, "b:4644": -250} {
		if got := r.Products[id].Advertising.Spent; got != want {
			t.Errorf("the advertising of %s is %d, want %d", id, got, want)
		}
	}
}
