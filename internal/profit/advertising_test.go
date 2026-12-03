package profit_test

import (
	"testing"

	"github.com/prankyman/wyo/internal/profit"
)

// soldAt is one sale of a product at a marketplace's account for 1 000 ₽ that pays out 800 ₽.
func soldAt(account int64, market, product string) profit.Record {
	return profit.Record{
		Account: account, Marketplace: market, Kind: profit.Sold, Order: "o-" + product, Product: product, Units: 1, Day: "2026-11-10",
		Revenue: ptr(100000), Payout: ptr(80000), Currency: profit.Rouble, Final: true,
	}
}

func ad(account int64, market, product, role string, counted bool, amount, bonus int64) profit.Advertising {
	return profit.Advertising{
		Account: account, Marketplace: market, Product: product, Role: role, Counted: counted, Amount: amount, Bonus: bonus,
		Currency: profit.Rouble,
	}
}

// A made-up month of the three marketplaces, each with one product sold at a cost of 300 ₽:
//
//   - wb: its money documents hold no advertising, so the advertising account's billed spend is counted — 100 ₽, 20 ₽ of it
//     paid by bonuses —, and 60 ₽ of it the marketplace ties to product A;
//   - oz: its money document's accruals hold the advertising (200 ₽, under «Прочее», since which accruals are advertising is
//     not documented), so the advertising cabinet's billed 200 ₽ is only shown beside, and 150 ₽ of it is tied to product B;
//   - ym: its money document's advertising sheets — 30 ₽ of product C and 70 ₽ of a campaign with no product, 10 ₽ of it paid
//     by bonuses — are charges of the group advertising.
func aMonthOfAdvertising() profit.Input {
	cost := map[string]profit.CostPrice{
		"A": {Prices: []profit.DayPrice{{From: "2026-01-01", Price: 30000}}},
		"B": {Prices: []profit.DayPrice{{From: "2026-01-01", Price: 30000}}},
		"C": {Prices: []profit.DayPrice{{From: "2026-01-01", Price: 30000}}},
	}

	return profit.Input{
		Records: []profit.Record{soldAt(1, "wb", "A"), soldAt(2, "oz", "B"), soldAt(3, "ym", "C")},
		Beyond: []profit.Beyond{
			{Account: 2, Marketplace: "oz", Kind: "Оплата рекламы", Group: "other", Amount: 20000, Currency: profit.Rouble},
			{Account: 3, Marketplace: "ym", Product: "C", Kind: "boost", Group: profit.AdvertisingGroup, Amount: 3000, Currency: profit.Rouble},
			{Account: 3, Marketplace: "ym", Kind: "shelf", Group: profit.AdvertisingGroup, Amount: 7000, Bonus: 1000, Currency: profit.Rouble},
		},
		Advertising: []profit.Advertising{
			ad(1, "wb", "", profit.Billed, true, 10000, 2000), ad(1, "wb", "A", profit.Attributed, true, 6000, 0),
			ad(2, "oz", "", profit.Billed, false, 20000, 0), ad(2, "oz", "B", profit.Attributed, false, 15000, 0),
		},
		Prices: cost,
	}
}

func TestAdvertisingIsCountedOnceForEveryMarketplace(t *testing.T) {
	t.Parallel()

	r := profit.Count(aMonthOfAdvertising())

	// Each marketplace: payout 800 ₽, cost 300 ₽, less its advertising counted once.
	for market, want := range map[string]struct {
		profit int64
		ads    profit.AdvertisingTotals
	}{
		"wb": {profit: 80000 - 30000 - 10000, ads: profit.AdvertisingTotals{Spent: 10000, WithoutProduct: 4000, Bonus: 2000}},
		"oz": {profit: 80000 - 30000 - 20000, ads: profit.AdvertisingTotals{Cabinet: 20000}},
		"ym": {profit: 80000 - 30000 - 10000, ads: profit.AdvertisingTotals{Spent: 10000, WithoutProduct: 7000, Bonus: 1000}},
	} {
		got := r.Marketplaces[market]
		if got.Profit == nil || *got.Profit != want.profit || got.Advertising != want.ads {
			t.Errorf("%s: profit %v, advertising %+v; want %d, %+v", market, deref(got.Profit), got.Advertising, want.profit, want.ads)
		}
	}

	// Each product carries the spend its marketplace ties to it, and only that.
	for product, want := range map[string]int64{"A": 80000 - 30000 - 6000, "B": 80000 - 30000 - 15000, "C": 80000 - 30000 - 3000} {
		got := r.Products[product]
		if got.Profit == nil || *got.Profit != want {
			t.Errorf("product %s: profit %v, want %d (advertising %+v)", product, deref(got.Profit), want, got.Advertising)
		}
	}

	if spent := r.Products["B"].Advertising.Spent; spent != 15000 {
		t.Errorf("product B's advertising %d, want the cabinet's 150 ₽ tied to it", spent)
	}

	business := r.Business
	if business.Profit == nil || *business.Profit != 3*80000-3*30000-10000-20000-10000 ||
		business.Advertising != (profit.AdvertisingTotals{Spent: 20000, WithoutProduct: 11000, Bonus: 3000, Cabinet: 20000}) {
		t.Fatalf("the business: profit %v, advertising %+v", deref(business.Profit), business.Advertising)
	}
}

func TestTheTaxOfProfitIsCountedAfterAdvertising(t *testing.T) {
	t.Parallel()

	in := aMonthOfAdvertising()
	in.Tax = profit.Tax{Rate: 1000, Base: profit.OfProfit}

	// The business's profit after advertising is 1 100 ₽; 10 % of it is 110 ₽.
	if tax := profit.Count(in).Business.Tax; tax == nil || *tax != 11000 {
		t.Fatalf("the tax %v, want 10 %% of the profit after advertising", deref(tax))
	}
}

func TestAdvertisingInAnotherCurrencyIsCountedOnlyByItsCurrency(t *testing.T) {
	t.Parallel()

	spend := ad(1, "wb", "", profit.Billed, true, 10000, 0)
	spend.Currency = "KZT"

	r := profit.Count(profit.Input{Advertising: []profit.Advertising{spend}})
	if got := r.Marketplaces["wb"]; got.Advertising != (profit.AdvertisingTotals{}) || got.OtherCurrency["KZT"] != 1 {
		t.Fatalf("the marketplace: %+v", got)
	}
}

func deref(p *int64) any {
	if p == nil {
		return nil
	}

	return *p
}

func TestAnAdvertisingChargeKeptInsideAPayoutIsShownUnderAdvertisingAndNotSubtractedAgain(t *testing.T) {
	t.Parallel()

	// Яндекс Маркет keeps the boost of a sale inside the sale's payout: 25 ₽ of the 1 000 ₽.
	sale := soldAt(3, "ym", "C")
	sale.Charges = []profit.Charge{{Kind: "AUCTION_PROMOTION", Group: profit.AdvertisingGroup, Amount: 2500}}

	r := profit.Count(profit.Input{
		Records: []profit.Record{sale},
		Prices:  map[string]profit.CostPrice{"C": {Prices: []profit.DayPrice{{From: "2026-01-01", Price: 30000}}}},
	})

	for name, got := range map[string]profit.Totals{"the marketplace": r.Marketplaces["ym"], "the product": r.Products["C"]} {
		if got.Profit == nil || *got.Profit != 80000-30000 || got.Advertising != (profit.AdvertisingTotals{Spent: 2500}) {
			t.Errorf("%s: profit %v, advertising %+v; want the payout less the cost, 25 ₽ of advertising inside it", name,
				deref(got.Profit), got.Advertising)
		}
	}
}
