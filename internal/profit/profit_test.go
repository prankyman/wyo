package profit_test

import (
	"reflect"
	"testing"

	"github.com/prankyman/wyo/internal/profit"
)

func ptr(n int64) *int64 { return &n }

// sale is a record of a sale of product P at the marketplace "wb", account 1, in roubles.
func sale(order, day string, units int, revenue, payout int64) profit.Record {
	return profit.Record{
		Account: 1, Marketplace: "wb", Kind: profit.Sold, Order: order, Product: "P", Units: units, Day: day, Revenue: ptr(revenue),
		Payout: ptr(payout), Charges: []profit.Charge{{Kind: "Комиссия", Amount: revenue - payout}}, Currency: profit.Rouble,
	}
}

func back(order, day string, units int) profit.Record {
	return profit.Record{Account: 1, Marketplace: "wb", Kind: profit.Returned, Order: order, Product: "P", Units: units, Day: day, Currency: profit.Rouble}
}

func prices(list ...profit.DayPrice) map[string]profit.CostPrice {
	return map[string]profit.CostPrice{"P": {Prices: list}}
}

func TestTheOneProfitFunctionCountsEachNumberOfAPeriod(t *testing.T) {
	t.Parallel()

	twoPrices := prices(profit.DayPrice{From: "2026-11-01", Price: 30000}, profit.DayPrice{From: "2026-11-15", Price: 32000})

	cases := []struct {
		name string
		in   profit.Input
		want profit.Totals
	}{
		{
			name: "sales and a return across a price change: the return takes back its sale's amounts and its sale day's price",
			in: profit.Input{
				Records: []profit.Record{sale("o1", "2026-11-10", 2, 300000, 240000), sale("o2", "2026-11-20", 1, 150000, 120000), back("o1", "2026-11-21", 1)},
				Sales:   []profit.Record{sale("o1", "2026-11-10", 2, 300000, 240000)},
				Prices:  twoPrices,
			},
			want: profit.Totals{
				Sold: 3, Returned: 1, Revenue: 300000, Payout: 240000, Charges: []profit.Charge{{Kind: "Комиссия", Amount: 60000}}, Cost: 62000,
				Profit: ptr(178000), AfterTax: ptr(178000), Preliminary: true,
			},
		},
		{
			name: "the first price counts for every sale before its day",
			in:   profit.Input{Records: []profit.Record{sale("o1", "2026-10-20", 1, 150000, 120000)}, Prices: twoPrices},
			want: profit.Totals{
				Sold: 1, Revenue: 150000, Payout: 120000, Charges: []profit.Charge{{Kind: "Комиссия", Amount: 30000}}, Cost: 30000,
				Profit: ptr(90000), AfterTax: ptr(90000), Preliminary: true,
			},
		},
		{
			name: "a product without a cost price: payout counted, profit not",
			in:   profit.Input{Records: []profit.Record{sale("o1", "2026-11-10", 1, 150000, 120000)}},
			want: profit.Totals{
				Sold: 1, Revenue: 150000, Payout: 120000, Charges: []profit.Charge{{Kind: "Комиссия", Amount: 30000}}, WithoutCost: 1,
				Preliminary: true,
			},
		},
		{
			name: "merged products with different prices count as without a cost price",
			in: profit.Input{
				Records: []profit.Record{sale("o1", "2026-11-10", 1, 150000, 120000)},
				Prices:  map[string]profit.CostPrice{"P": {Different: []int64{30000, 32000}}},
			},
			want: profit.Totals{
				Sold: 1, Revenue: 150000, Payout: 120000, Charges: []profit.Charge{{Kind: "Комиссия", Amount: 30000}}, Different: 1,
				Preliminary: true,
			},
		},
		{
			name: "a test record, a waiting one and a refusal are counted in no total",
			in: profit.Input{
				Records: []profit.Record{
					func() profit.Record { r := sale("t", "2026-11-10", 1, 150000, 120000); r.Test = true; return r }(),
					func() profit.Record { r := back("o1", "2026-11-10", 1); r.Waiting = true; return r }(),
					{Account: 1, Marketplace: "wb", Kind: profit.Refused, Order: "o3", Product: "P", Units: 1, Day: "2026-11-10", Currency: profit.Rouble},
				},
				Prices: twoPrices,
			},
			want: profit.Totals{Refused: 1, Profit: ptr(0), AfterTax: ptr(0)},
		},
		{
			name: "an amount in another currency is left out of every total and counted by its currency",
			in: profit.Input{
				Records: []profit.Record{func() profit.Record { r := sale("o1", "2026-11-10", 1, 150000, 120000); r.Currency = "KZT"; return r }()},
				Prices:  twoPrices,
			},
			want: profit.Totals{OtherCurrency: map[string]int{"KZT": 1}, Profit: ptr(0), AfterTax: ptr(0)},
		},
		{
			name: "a sale whose amounts are not given is left out of the revenue, the payout and the profit, and counted",
			in: profit.Input{
				Records: []profit.Record{
					func() profit.Record {
						r := sale("o1", "2026-11-10", 1, 150000, 0)
						r.Revenue, r.Payout, r.Charges = nil, nil, nil

						return r
					}(),
					sale("o2", "2026-11-10", 1, 150000, 120000),
				},
				Prices: twoPrices,
			},
			want: profit.Totals{
				Sold: 2, Revenue: 150000, Payout: 120000, Charges: []profit.Charge{{Kind: "Комиссия", Amount: 30000}}, Cost: 30000,
				NoRevenue: 1, NoPayout: 1, Profit: ptr(90000), AfterTax: ptr(90000), Preliminary: true,
			},
		},
		{
			name: "a return whose sale was not read cannot be counted and is counted as such",
			in:   profit.Input{Records: []profit.Record{back("o9", "2026-11-10", 1)}, Prices: twoPrices},
			want: profit.Totals{Returned: 1, NoSale: 1, Profit: ptr(0), AfterTax: ptr(0), Preliminary: true},
		},
		{
			name: "a return with its own amounts and charges takes them back",
			in: profit.Input{
				Records: []profit.Record{
					sale("o1", "2026-11-10", 2, 300000, 240000),
					func() profit.Record {
						r := back("o1", "2026-11-12", 1)
						r.Revenue, r.Payout, r.Charges, r.PayoutWorkedOut = ptr(150000), ptr(120000), []profit.Charge{{Kind: "Комиссия", Amount: 30000}}, true

						return r
					}(),
				},
				Prices: twoPrices,
			},
			want: profit.Totals{
				Sold: 2, Returned: 1, Revenue: 150000, Payout: 120000, Charges: []profit.Charge{{Kind: "Комиссия", Amount: 30000}}, Cost: 30000,
				Profit: ptr(90000), AfterTax: ptr(90000), Preliminary: true, PayoutWorkedOut: true,
			},
		},
		{
			name: "a final sale and the charges beyond the payouts: profit is payout less those charges less cost, and the period is final",
			in: profit.Input{
				Records: []profit.Record{func() profit.Record {
					r := sale("o1", "2026-11-10", 1, 150000, 118000)
					r.Final, r.Charges = true, []profit.Charge{{Kind: "vw", Group: "commission", Amount: 32000}}

					return r
				}()},
				Beyond: []profit.Beyond{
					{Account: 1, Marketplace: "wb", Product: "P", Kind: "deliveryService", Group: "delivery", Amount: 9000, Currency: profit.Rouble},
					{Account: 1, Marketplace: "wb", Product: "P", Kind: "deliveryService", Group: "delivery", Amount: 1000, Currency: profit.Rouble},
					{Account: 1, Marketplace: "wb", Kind: "penalty", Group: "fines", Amount: 1000, Currency: profit.Rouble},
					{Account: 1, Marketplace: "wb", Kind: "additionalPayment", Group: "commission", Amount: -500, Currency: profit.Rouble},
				},
				Prices: twoPrices,
			},
			want: profit.Totals{
				Sold: 1, Revenue: 150000, Payout: 118000, Charges: []profit.Charge{{Kind: "vw", Group: "commission", Amount: 32000}},
				Beyond: []profit.Charge{
					{Kind: "deliveryService", Group: "delivery", Amount: 10000},
					{Kind: "penalty", Group: "fines", Amount: 1000},
					{Kind: "additionalPayment", Group: "commission", Amount: -500},
				},
				BeyondTotal: 10500, WithoutProduct: 500, Cost: 30000, Profit: ptr(118000 - 10500 - 30000), AfterTax: ptr(118000 - 10500 - 30000),
				Final: true,
			},
		},
		{
			name: "a period half final says both, and a charge in another currency is counted by its currency",
			in: profit.Input{
				Records: []profit.Record{
					func() profit.Record { r := sale("o1", "2026-11-10", 1, 150000, 120000); r.Final = true; return r }(),
					sale("o2", "2026-11-11", 1, 150000, 120000),
				},
				Beyond: []profit.Beyond{{Account: 1, Marketplace: "wb", Kind: "storage", Group: "storage", Amount: 700, Currency: "KZT"}},
				Prices: twoPrices,
			},
			want: profit.Totals{
				Sold: 2, Revenue: 300000, Payout: 240000, Charges: []profit.Charge{{Kind: "Комиссия", Amount: 60000}}, Cost: 60000,
				OtherCurrency: map[string]int{"KZT": 1}, Profit: ptr(180000), AfterTax: ptr(180000), Preliminary: true, Final: true,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := profit.Count(tc.in).Business; !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got  %+v\nwant %+v", got, tc.want)
			}
		})
	}
}

// twoMarketplaces is a period of the products P (at "wb", revenue 100 000, profit 50 000) and Q (at "oz", revenue
// 300 000, profit −20 000), both with a cost price.
func twoMarketplaces(tax profit.Tax) profit.Result {
	p := sale("o1", "2026-11-10", 1, 100000, 80000)
	q := profit.Record{
		Account: 2, Marketplace: "oz", Kind: profit.Sold, Order: "o2", Product: "Q", Units: 1, Day: "2026-11-10", Revenue: ptr(300000),
		Payout: ptr(250000), Currency: profit.Rouble,
	}

	return profit.Count(profit.Input{
		Records: []profit.Record{p, q},
		Prices: map[string]profit.CostPrice{
			"P": {Prices: []profit.DayPrice{{From: "2026-01-01", Price: 30000}}}, "Q": {Prices: []profit.DayPrice{{From: "2026-01-01", Price: 270000}}},
		},
		Tax: tax,
	})
}

func TestTheTaxIsCountedOnceForTheBusinessAndItsSharesAddUpToIt(t *testing.T) {
	t.Parallel()

	revenue := twoMarketplaces(profit.Tax{Rate: 700, Base: profit.OfRevenue}) // 7.00 % of 400 000 = 28 000
	wb, oz, all := revenue.Marketplaces["wb"], revenue.Marketplaces["oz"], revenue.Business

	if q := revenue.ProductMarketplaces["Q"]["oz"]; q.Sold != 1 || *q.Profit != -20000 || *q.Tax != 21000 || len(revenue.ProductMarketplaces["Q"]) != 1 {
		t.Fatalf("the product Q at oz: %+v", revenue.ProductMarketplaces["Q"])
	}

	if *all.Tax != 28000 || *wb.Tax != 7000 || *oz.Tax != 21000 || *all.Profit != 30000 || *all.AfterTax != 2000 ||
		*wb.AfterTax != 43000 || *oz.AfterTax != -41000 || *revenue.Products["P"].Tax != 7000 || *revenue.Accounts[2].Tax != 21000 {
		t.Fatalf("the tax of revenue: business %+v, wb %+v, oz %+v", all, wb, oz)
	}

	ofProfit := twoMarketplaces(profit.Tax{Rate: 1500, Base: profit.OfProfit}) // 15 % of 30 000 = 4 500, all on wb's profit
	wb, oz, all = ofProfit.Marketplaces["wb"], ofProfit.Marketplaces["oz"], ofProfit.Business

	if *all.Tax != 4500 || *wb.Tax != 4500 || *oz.Tax != 0 || *all.AfterTax != 25500 {
		t.Fatalf("the tax of profit: business %+v, wb %+v, oz %+v", all, wb, oz)
	}

	loss := profit.Count(profit.Input{
		Records: []profit.Record{sale("o1", "2026-11-10", 1, 100000, 80000)},
		Prices:  prices(profit.DayPrice{From: "2026-01-01", Price: 90000}),
		Tax:     profit.Tax{Rate: 1500, Base: profit.OfProfit},
	}).Business

	if *loss.Profit != -10000 || *loss.Tax != 0 || *loss.AfterTax != -10000 {
		t.Fatalf("a loss: %+v; want the tax 0", loss)
	}

	none := twoMarketplaces(profit.Tax{})
	if none.Business.Tax != nil || *none.Business.AfterTax != 30000 {
		t.Fatalf("no rate: %+v; want no tax and the profit after tax the profit", none.Business)
	}
}

func TestTheTaxOfProfitIsNotCountedWhileTheBusinessesProfitIsNotAndSharesOfOddKopecksAddUp(t *testing.T) {
	t.Parallel()

	r := profit.Count(profit.Input{
		Records: []profit.Record{sale("o1", "2026-11-10", 1, 100000, 80000)},
		Tax:     profit.Tax{Rate: 1500, Base: profit.OfProfit},
	})
	if r.Business.Tax != nil || r.Business.AfterTax != nil {
		t.Fatalf("the tax of a profit not counted: %+v", r.Business)
	}

	// 33.33 % of 300 kopecks is 99.99, rounded to 100; three equal shares of it are 33.33 each, given as 34, 33 and 33.
	records := make([]profit.Record, 0, 3)
	for i, m := range []string{"a", "b", "c"} {
		records = append(records, profit.Record{
			Account: int64(i + 1), Marketplace: m, Kind: profit.Sold, Product: m, Units: 1, Day: "2026-11-10", Revenue: ptr(100), Payout: ptr(100),
			Currency: profit.Rouble,
		})
	}

	odd := profit.Count(profit.Input{Records: records, Tax: profit.Tax{Rate: 3333, Base: profit.OfRevenue}})

	var sum int64
	for _, m := range odd.Marketplaces {
		sum += *m.Tax
	}

	if *odd.Business.Tax != 100 || sum != 100 {
		t.Fatalf("33.33 %% of 300 kopecks is %d, its shares add up to %d", *odd.Business.Tax, sum)
	}
}

func TestEachProductAndEachMarketplaceSaysHowManyProductsLackACostPrice(t *testing.T) {
	t.Parallel()

	r := profit.Count(profit.Input{
		Records: []profit.Record{
			sale("o1", "2026-11-10", 1, 100000, 80000), sale("o2", "2026-11-11", 1, 100000, 80000),
			{Account: 1, Marketplace: "wb", Kind: profit.Sold, Product: "R", Units: 1, Day: "2026-11-10", Revenue: ptr(1), Payout: ptr(1), Currency: profit.Rouble},
		},
		Prices: map[string]profit.CostPrice{"R": {Prices: []profit.DayPrice{{From: "2026-01-01", Price: 0}}}},
	})

	if r.Marketplaces["wb"].WithoutCost != 1 || r.Products["P"].WithoutCost != 1 || r.Products["R"].Profit == nil ||
		!reflect.DeepEqual(r.WithoutCost, []string{"P"}) || r.Business.Profit != nil {
		t.Fatalf("without a cost price: wb %+v, P %+v, R %+v, list %v", r.Marketplaces["wb"], r.Products["P"], r.Products["R"], r.WithoutCost)
	}
}

func TestAChargeWithoutAProductCountsInTheMarketplacesProfitAndInNoProducts(t *testing.T) {
	t.Parallel()

	r := profit.Count(profit.Input{
		Records: []profit.Record{sale("o1", "2026-11-10", 1, 100000, 80000)},
		Beyond: []profit.Beyond{
			{Account: 1, Marketplace: "wb", Kind: "subscription", Group: "other", Amount: 5000, Currency: profit.Rouble},
			{Account: 1, Marketplace: "wb", Product: "S", Kind: "paidStorage", Group: "storage", Amount: 2000, Currency: profit.Rouble},
		},
		Prices: map[string]profit.CostPrice{"P": {Prices: []profit.DayPrice{{From: "2026-01-01", Price: 30000}}}},
	})

	wb, p, s := r.Marketplaces["wb"], r.Products["P"], r.Products["S"]
	if wb.Profit == nil || *wb.Profit != 80000-30000-7000 || wb.WithoutProduct != 5000 || wb.BeyondTotal != 7000 {
		t.Fatalf("the marketplace %+v", wb)
	}

	// The product sold carries no charge; the product only stored carries its storage, has no unit to price and so a profit.
	if p.Profit == nil || *p.Profit != 50000 || p.BeyondTotal != 0 || s.Profit == nil || *s.Profit != -2000 || s.Sold != 0 ||
		r.ProductMarketplaces["S"]["wb"].BeyondTotal != 2000 {
		t.Fatalf("the products P %+v, S %+v", p, s)
	}

	// The products' profits add up to more than the marketplace's: the subscription is in no product's.
	if *p.Profit+*s.Profit-*wb.Profit != 5000 {
		t.Fatalf("the products' profits %d and %d against the marketplace's %d", *p.Profit, *s.Profit, *wb.Profit)
	}
}
