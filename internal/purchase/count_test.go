package purchase_test

import (
	"testing"

	"github.com/prankyman/wyo/internal/purchase"
)

func units(n int64) *int64 { return &n }

// TestTheSpeedCountsOrderedUnitsLessCancelledAndTestOrdersOverTheDaysWithStock: the one speed function counts the units of the
// period's lines less those of cancelled orders over the period's days less the days without stock; a line of a day without
// stock, and one outside the period, is left out. (A test order never reaches it: the store leaves it out, see
// TestTheOrderedLinesLeaveOutTestOrdersAndKeepCancelledOnes, and TestTheListCountsAProductFromItsOrdersStockAndTheOwnersNumbers
// proves the whole path.)
func TestTheSpeedCountsOrderedUnitsLessCancelledAndTestOrdersOverTheDaysWithStock(t *testing.T) {
	t.Parallel()

	p := purchase.PeriodOf("2026-12-05", 30)
	if p.From != "2026-11-05" || p.To != "2026-12-04" || p.Days != 30 {
		t.Fatalf("the period of 30 days ending yesterday: %+v", p)
	}

	lines := []purchase.Line{
		{Day: "2026-11-04", Units: 50},                 // before the period
		{Day: "2026-11-05", Units: 60},                 // the first day
		{Day: "2026-11-10", Units: 30},                 //
		{Day: "2026-11-11", Units: 6, Cancelled: true}, // cancelled, whoever cancelled
		{Day: "2026-11-20", Units: 40},                 // a day without stock: left out with its day
		{Day: "2026-12-04", Units: 6},                  // yesterday
		{Day: "2026-12-05", Units: 100},                // today is not over
	}
	noStock := map[string]bool{"2026-11-20": true, "2026-11-21": true, "2026-11-22": true, "2026-10-01": true}

	got := purchase.Speed(lines, p, noStock)
	want := purchase.Sales{Days: 30, NoStock: 3, Ordered: 102, Cancelled: 6}

	if got != want || got.Units() != 96 || got.Counted() != 27 {
		t.Fatalf("speed %+v (units %d over %d days), want %+v: 96 units over 27 days", got, got.Units(), got.Counted(), want)
	}
}

// TestHowManyToBuyCoversDeliveryCoverAndReserveLessThePositionRoundedUpToThePack: the worked example of the plan (4 units a day; 30
// at the marketplaces, 10 in the owner's warehouse, 20 ordered; delivery 14, cover 30, reserve 7) and the rounding up to a whole
// unit and to the pack.
func TestHowManyToBuyCoversDeliveryCoverAndReserveLessThePositionRoundedUpToThePack(t *testing.T) {
	t.Parallel()

	fourADay := purchase.Sales{Days: 30, Ordered: 120}
	aFraction := purchase.Sales{Days: 30, NoStock: 3, Ordered: 97, Cancelled: 6} // 91 units over 27 days, 3,37 a day
	position := purchase.Position{Marketplaces: units(30), Mine: 10, Ordered: 20}

	cases := []struct {
		name  string
		sales purchase.Sales
		pack  int64
		buy   int64
		lasts int64
	}{
		{name: "the worked example", sales: fourADay, pack: 1, buy: 144, lasts: 10},
		{name: "already a multiple of the pack of 12", sales: fourADay, pack: 12, buy: 144, lasts: 10},
		{name: "rounded up to the pack of 50", sales: fourADay, pack: 50, buy: 150, lasts: 10},
		{name: "a fraction a day: 111,89 rounded up to a whole unit", sales: aFraction, pack: 1, buy: 112, lasts: 11},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := purchase.Count(tc.sales, position, purchase.Settings{Lead: 14, Cover: 30, Safety: 7, Pack: tc.pack}, "2026-12-05")
			if got.Buy != tc.buy || got.Lasts == nil || *got.Lasts != tc.lasts || got.State != purchase.StateDue {
				t.Fatalf("%+v, want to buy %d, lasting %d days, «Пора заказать»", got, tc.buy, tc.lasts)
			}
		})
	}

	if position.Have() != 40 || position.Total() != 60 {
		t.Fatalf("Есть сейчас %d, want 40; Всего с заказанным %d, want 60", position.Have(), position.Total())
	}
}

// TestTheDayToOrderByIsNeverBeforeTodayAndTheStateFollowsIt: «Заказать до» is today plus the days the position lasts beyond the
// delivery and the reserve, never before today; within 7 days the product is «Скоро», beyond them «Хватает» with nothing urgent.
// «Пора заказать» is red (urgent) when even an order placed today arrives after the stock runs out — the position lasts fewer days
// than the delivery — and orange when only the reserve is used (the maintainer, 2026-12-03).
func TestTheDayToOrderByIsNeverBeforeTodayAndTheStateFollowsIt(t *testing.T) {
	t.Parallel()

	fourADay := purchase.Sales{Days: 30, Ordered: 120}
	cases := []struct {
		name    string
		total   int64
		state   string
		urgent  bool
		orderBy string
	}{
		{name: "lasts 10 days, fewer than the delivery of 14: red", total: 40, state: purchase.StateDue, urgent: true, orderBy: "2026-12-05"},
		{name: "lasts 17 days, within 14 + 7: orange", total: 70, state: purchase.StateDue, orderBy: "2026-12-05"},
		{name: "lasts exactly 21 days: orange, today", total: 84, state: purchase.StateDue, orderBy: "2026-12-05"},
		{name: "lasts 25 days: four days left to order", total: 100, state: purchase.StateSoon, orderBy: "2026-12-09"},
		{name: "lasts 28 days: seven days left", total: 112, state: purchase.StateSoon, orderBy: "2026-12-12"},
		{name: "lasts 29 days: eight days left", total: 116, state: purchase.StateEnough, orderBy: "2026-12-13"},
		{name: "nothing at all", total: 0, state: purchase.StateDue, urgent: true, orderBy: "2026-12-05"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := purchase.Count(fourADay, purchase.Position{Marketplaces: units(tc.total)}, purchase.Settings{Lead: 14, Cover: 30, Safety: 7, Pack: 1}, "2026-12-05")
			if got.State != tc.state || got.Urgent != tc.urgent || got.OrderBy != tc.orderBy {
				t.Fatalf("%+v, want %s, urgent %v, order by %s", got, tc.state, tc.urgent, tc.orderBy)
			}
		})
	}
}

// TestAProductWithNoOrdersOrNoCountedDayHasNoSpeedAndNothingToBuy: with no order in the period, every order cancelled, or every
// day of the period without stock, the speed is empty — never 0 — and the product gets no quantity to buy and no day to order by.
func TestAProductWithNoOrdersOrNoCountedDayHasNoSpeedAndNothingToBuy(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		sales purchase.Sales
		why   string
	}{
		{name: "no order", sales: purchase.Sales{Days: 30}, why: purchase.NoSpeedNoSales},
		{name: "every order cancelled", sales: purchase.Sales{Days: 30, Ordered: 5, Cancelled: 5}, why: purchase.NoSpeedNoSales},
		{name: "no day with stock", sales: purchase.Sales{Days: 30, NoStock: 30}, why: purchase.NoSpeedNoStock},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := purchase.Count(tc.sales, purchase.Position{Marketplaces: units(3)}, purchase.Settings{Lead: 14, Cover: 30, Safety: 7, Pack: 1}, "2026-12-05")
			if got.State != purchase.StateNoSales || got.Buy != 0 || got.OrderBy != "" || got.Lasts != nil || tc.sales.Known() ||
				tc.sales.Why() != tc.why {
				t.Fatalf("%+v (known %v, why %q), want «Нет продаж» with nothing counted because %q", got, tc.sales.Known(), tc.sales.Why(), tc.why)
			}
		})
	}
}

// TestAnEntryOrderedFromTheSupplierCountsUntilItArrives: the units ordered from a supplier count in the position, so a product
// whose marketplaces' stock alone would be due is not, and it is due again once they no longer count.
func TestAnEntryOrderedFromTheSupplierCountsUntilItArrives(t *testing.T) {
	t.Parallel()

	fourADay := purchase.Sales{Days: 30, Ordered: 120}
	set := purchase.Settings{Lead: 14, Cover: 30, Safety: 7, Pack: 1}
	open := purchase.Count(fourADay, purchase.Position{Marketplaces: units(40), Ordered: 144}, set, "2026-12-05")
	arrived := purchase.Count(fourADay, purchase.Position{Marketplaces: units(40)}, set, "2026-12-05")

	if open.State != purchase.StateEnough || open.Buy != 20 || arrived.State != purchase.StateDue || arrived.Buy != 164 {
		t.Fatalf("with 144 ordered %+v, want «Хватает» with 20 to buy; without %+v, want «Пора заказать» with 164", open, arrived)
	}
}

// TestAProductNotBoughtGetsNoQuantityAndNoDay: «Не закупаю» gives no quantity to buy and no day to order by, whatever it sells.
func TestAProductNotBoughtGetsNoQuantityAndNoDay(t *testing.T) {
	t.Parallel()

	got := purchase.Count(purchase.Sales{Days: 30, Ordered: 120}, purchase.Position{}, purchase.Settings{Lead: 14, Cover: 30, Safety: 7, Pack: 1, NotBought: true}, "2026-12-05")
	if got.State != purchase.StateNotBought || got.Buy != 0 || got.OrderBy != "" || got.Urgent {
		t.Fatalf("%+v, want «Не закупаю» with nothing to buy", got)
	}
}
