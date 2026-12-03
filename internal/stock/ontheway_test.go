package stock_test

import (
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/stock"
	"github.com/prankyman/wyo/internal/store"
)

var moscow = time.FixedZone("MSK", 3*60*60)

// TestADeliverysUnitsCountOnlyBetweenLeavingTheSellerAndBeingAccepted: a delivery on its way counts its units not yet accepted;
// one not sent yet is planned — shown, never counted, because its units are still in the seller's own stock —; one that counts
// nothing (accepted, cancelled, refused, a state the adapter does not know) is neither.
func TestADeliverysUnitsCountOnlyBetweenLeavingTheSellerAndBeingAccepted(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		stage string
		want  stock.Counted
	}{
		{name: "on its way", stage: store.StageOnTheWay, want: stock.Counted{Counts: true}},
		{name: "not sent yet", stage: store.StagePlanned, want: stock.Counted{Planned: true}},
		{name: "accepted, cancelled or unknown", stage: store.StageNothing, want: stock.Counted{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			d := store.Delivery{Stage: tc.stage, Day: "2026-12-01"}
			if got := stock.OnTheWay(d, "2026-12-03", moscow); got != tc.want {
				t.Fatalf("OnTheWay(%s) = %+v, want %+v", tc.stage, got, tc.want)
			}
		})
	}
}

// TestADeliveryThirtyDaysPastItsDayStopsCountingAndIsShown: a delivery still on its way LongDays after its planned day — or, when
// the marketplace names no day, after the day a reading first found it on its way in the owner's zone — counts nothing and is
// long on its way; the day before it still counts. A planned delivery is never long on its way.
func TestADeliveryThirtyDaysPastItsDayStopsCountingAndIsShown(t *testing.T) {
	t.Parallel()

	// 21:30 UTC on 2 November is 3 November in Moscow: the day a delivery was first seen is the owner's day.
	seen := time.Date(2026, 11, 2, 21, 30, 0, 0, time.UTC)

	for _, tc := range []struct {
		name  string
		d     store.Delivery
		today string
		want  stock.Counted
	}{
		{"29 days after its day", store.Delivery{Stage: store.StageOnTheWay, Day: "2026-11-03"}, "2026-12-02", stock.Counted{Counts: true}},
		{"30 days after its day", store.Delivery{Stage: store.StageOnTheWay, Day: "2026-11-03"}, "2026-12-03", stock.Counted{Long: true}},
		{"no day, 29 days after it was seen", store.Delivery{Stage: store.StageOnTheWay, Since: seen}, "2026-12-02", stock.Counted{Counts: true}},
		{"no day, 30 days after it was seen", store.Delivery{Stage: store.StageOnTheWay, Since: seen}, "2026-12-03", stock.Counted{Long: true}},
		{"planned long ago", store.Delivery{Stage: store.StagePlanned, Day: "2026-01-01"}, "2026-12-03", stock.Counted{Planned: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := stock.OnTheWay(tc.d, tc.today, moscow); got != tc.want {
				t.Fatalf("OnTheWay(%+v, %s) = %+v, want %+v", tc.d, tc.today, got, tc.want)
			}
		})
	}
}

// TestTheUnitsOfADeliveryOnItsWayAreAddedToItsWarehousesRowOfTheProduct: the stock's view adds the units of each delivery on its
// way, not yet accepted, to the row of its product in the warehouse it goes to — made when the product has none there, its
// warehouse named from the delivery when the marketplace's list lacks it —; a planned delivery, one long on its way, one whose
// product the adapter did not find and one without a warehouse add nothing.
func TestTheUnitsOfADeliveryOnItsWayAreAddedToItsWarehousesRowOfTheProduct(t *testing.T) {
	t.Parallel()

	three := int64(3)
	d := stock.Data{
		Own:   []store.OwnWarehouse{{AccountID: 1, Number: "507", Name: "Коледино"}},
		Stock: []store.StockRow{{AccountID: 1, Own: true, Warehouse: "507", Product: "a", Available: &three}},
	}
	units := func(product string, n int64) []store.DeliveryUnits {
		return []store.DeliveryUnits{{Product: product, Planned: n, Remaining: n}}
	}
	deliveries := []store.Delivery{
		{AccountID: 1, Number: "1", Stage: store.StageOnTheWay, Warehouse: "507", Day: "2026-12-01", Units: units("a", 6)},
		{AccountID: 1, Number: "2", Stage: store.StageOnTheWay, Warehouse: "507", Day: "2026-12-02", Units: units("a", 4)},
		{AccountID: 1, Number: "3", Stage: store.StageOnTheWay, Warehouse: "117", WarehouseName: "Электросталь", Day: "2026-12-01", Units: units("b", 5)},
		{AccountID: 1, Number: "4", Stage: store.StagePlanned, Warehouse: "507", Day: "2026-12-09", Units: units("a", 9)},
		{AccountID: 1, Number: "5", Stage: store.StageOnTheWay, Warehouse: "507", Day: "2026-10-01", Units: units("a", 9)},
		{AccountID: 1, Number: "6", Stage: store.StageOnTheWay, Warehouse: "507", Day: "2026-12-01", Units: units("", 9)},
		{AccountID: 1, Number: "7", Stage: store.StageOnTheWay, Day: "2026-12-01", Units: units("a", 9)},
	}

	got := stock.WithDeliveries(d, deliveries, "2026-12-03", moscow)

	type row struct {
		warehouse, product string
		onTheWay           int64
		available          bool
	}

	var rows []row
	for _, r := range got.Stock {
		if r.OnTheWay != nil {
			rows = append(rows, row{r.Warehouse, r.Product, *r.OnTheWay, r.Available != nil})
		}
	}

	want := []row{{"507", "a", 10, true}, {"117", "b", 5, false}}
	if len(rows) != len(want) || rows[0] != want[0] || rows[1] != want[1] {
		t.Fatalf("the rows on the way %+v, want %+v", rows, want)
	}

	if len(got.Own) != 2 || got.Own[1].Number != "117" || got.Own[1].Name != "Электросталь" {
		t.Fatalf("the own warehouses %+v, want Электросталь named from its delivery", got.Own)
	}

	if d.Stock[0].OnTheWay != nil || len(d.Stock) != 1 {
		t.Fatalf("the data given was changed: %+v", d.Stock)
	}
}
