package profit_test

import (
	"reflect"
	"testing"

	"github.com/prankyman/wyo/internal/profit"
)

// fileSale is a sale of product P at a marketplace whose money comes only in a file the owner loads (Мегамаркет, Plan 16): its
// revenue, and no payout until a loaded report covers it.
func fileSale(order, day string, revenue int64) profit.Record {
	return profit.Record{
		Account: 2, Marketplace: "megamarket", Kind: profit.Sold, Order: order, Product: "P", Units: 1, Day: day, Revenue: ptr(revenue),
		Currency: profit.Rouble, NeedsFile: true,
	}
}

// covered is that sale after a loaded report covered it: final, its payout worked out from the report's money for the goods.
func covered(r profit.Record, payout int64) profit.Record {
	r.Final, r.Payout, r.PayoutWorkedOut = true, ptr(payout), true
	r.Charges = []profit.Charge{{Kind: "Комиссия за товарную категорию", Group: "commission", Amount: *r.Revenue - payout}}

	return r
}

func TestAMegamarketSaleIsPreliminaryAndWithoutProfitUntilAReportCoversIt(t *testing.T) {
	t.Parallel()

	price := prices(profit.DayPrice{From: "2026-11-01", Price: 50000})
	sold := fileSale("804211150", "2026-11-20", 150000)

	before := profit.Count(profit.Input{Records: []profit.Record{sold}, Prices: price}).Marketplaces["megamarket"]

	want := profit.Totals{
		Sold: 1, Revenue: 150000, Preliminary: true, Coverage: &profit.Coverage{Uncovered: 1, Since: "2026-11-20"},
	}
	if !reflect.DeepEqual(before, want) {
		t.Fatalf("a sale no report covers:\n%+v\nwant\n%+v", before, want)
	}

	after := profit.Count(profit.Input{Records: []profit.Record{covered(sold, 120000)}, Prices: price}).Marketplaces["megamarket"]

	want = profit.Totals{
		Sold: 1, Revenue: 150000, Payout: 120000, Charges: []profit.Charge{{Kind: "Комиссия за товарную категорию", Group: "commission", Amount: 30000}},
		Cost: 50000, Profit: ptr(70000), AfterTax: ptr(70000), Final: true, PayoutWorkedOut: true, Coverage: &profit.Coverage{Counted: 1},
	}
	if !reflect.DeepEqual(after, want) {
		t.Fatalf("the sale a report covers:\n%+v\nwant\n%+v", after, want)
	}
}

func TestAPeriodCountsTheProfitOfTheCoveredSalesAndSaysHowManyAreNot(t *testing.T) {
	t.Parallel()

	in := profit.Input{
		Records: []profit.Record{
			covered(fileSale("1", "2026-11-05", 100000), 80000),
			covered(fileSale("2", "2026-11-10", 100000), 80000),
			fileSale("3", "2026-11-22", 100000),
			fileSale("4", "2026-11-20", 100000),
			sale("w1", "2026-11-12", 1, 150000, 120000),
		},
		Prices: prices(profit.DayPrice{From: "2026-11-01", Price: 50000}),
	}

	got := profit.Count(in)

	market := got.Marketplaces["megamarket"]
	if market.Revenue != 400000 || market.Payout != 160000 || market.Cost != 100000 || market.Profit == nil || *market.Profit != 60000 ||
		!reflect.DeepEqual(market.Coverage, &profit.Coverage{Counted: 2, Uncovered: 2, Since: "2026-11-20"}) || market.NoPayout != 0 {
		t.Fatalf("Мегамаркет's part of a period of both: %+v, coverage %+v", market, market.Coverage)
	}

	business := got.Business
	if business.Profit == nil || *business.Profit != 60000+70000 ||
		!reflect.DeepEqual(business.Coverage, &profit.Coverage{Counted: 3, Uncovered: 2, Since: "2026-11-20"}) {
		t.Fatalf("the business of a period of both: %+v, coverage %+v", business, business.Coverage)
	}

	if wb := got.Marketplaces["wb"]; wb.Coverage != nil {
		t.Fatalf("a marketplace whose money is read has no coverage: %+v", wb.Coverage)
	}

	if product := got.ProductMarketplaces["P"]["megamarket"]; product.Profit == nil || *product.Profit != 60000 {
		t.Fatalf("the product at Мегамаркет counts the covered sales: %+v", product)
	}
}
