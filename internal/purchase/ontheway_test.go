package purchase_test

import (
	"testing"

	"github.com/prankyman/wyo/internal/notices"
	"github.com/prankyman/wyo/internal/purchase"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/storekit"
)

// shirtOnTheWay is the shirt of shirt() with goods on their way: at Wildberries a delivery of 50 on its way of which 20 were
// accepted, a delivery of 40 not sent yet, and a delivery of 5 still on its way 30 days after its day; at Ozon 7 units on the way
// and 9 planned by Ozon's own counters at its warehouse 15.
func shirtOnTheWay() purchase.Input {
	d := shirt()
	d.Own = append(d.Own, store.OwnWarehouse{AccountID: 2, Number: "15", Name: "Хоругвино"})
	d.Stock = append(d.Stock, store.StockRow{AccountID: 2, Own: true, Warehouse: "15", Product: "p1", OnTheWay: units(7), Planned: units(9)})

	return purchase.Input{
		Today: "2026-12-05", Zone: moscow, Defaults: defaults, Stock: d,
		Deliveries: []store.Delivery{
			{
				AccountID: 1, Number: "77", Cabinet: "77", State: "Идёт приёмка", Stage: store.StageOnTheWay, Warehouse: "507",
				WarehouseName: "Коледино", Day: "2026-12-01",
				Units: []store.DeliveryUnits{{Barcode: "4601", Planned: 50, Remaining: 30}, {Barcode: "9999", Planned: 3, Remaining: 3}},
			},
			{
				AccountID: 1, Number: "78", Cabinet: "78", State: "Запланировано", Stage: store.StagePlanned, Day: "2026-12-10",
				Units: []store.DeliveryUnits{{Product: "c1", Planned: 40, Remaining: 40}},
			},
			{
				AccountID: 1, Number: "60", Cabinet: "60", State: "Отгрузка разрешена", Stage: store.StageOnTheWay, Day: "2026-11-05",
				Units: []store.DeliveryUnits{{Product: "c1", Planned: 5, Remaining: 5}},
			},
			{AccountID: 1, Number: "50", State: "Принято", Stage: store.StageNothing, Units: []store.DeliveryUnits{{Product: "c1", Planned: 8}}},
		},
		OnTheWayCategories: map[string]string{"wb": "supplies", "ozon": "stock_transit"},
	}
}

// TestTheUnitsOnTheirWayCountInThePositionAndThePlannedOnesAndTheLongOnesAreOnlyShown: «В пути» counts the units of the deliveries
// on their way that are not accepted yet and the units on the way a marketplace gives in its stock; a delivery not sent yet is
// shown as planned and not counted; a delivery 30 days past its day is listed as long on its way and not counted; an accepted
// one is not listed; the units of a product the catalogue does not hold belong to no product.
func TestTheUnitsOnTheirWayCountInThePositionAndThePlannedOnesAndTheLongOnesAreOnlyShown(t *testing.T) {
	t.Parallel()

	list := purchase.List(shirtOnTheWay())
	if len(list) != 1 {
		t.Fatalf("one matched product: %+v", list)
	}

	p := list[0]
	if p.Position.OnTheWay != 30+7 || p.OnTheWay.Planned != 40+9 || p.OnTheWay.Long != 1 || p.Position.Total() != 21+37 {
		t.Fatalf("on the way %d, planned %d, long %d, total %d; want 37 counted (30 at Wildberries, 7 at Ozon), 49 planned, 1 long, 58",
			p.Position.OnTheWay, p.OnTheWay.Planned, p.OnTheWay.Long, p.Position.Total())
	}

	type row struct {
		number, warehouse string
		units, planned    int64
		counts, long      bool
		inStock           bool
	}

	var got []row
	for _, d := range p.OnTheWay.Deliveries {
		got = append(got, row{d.Number, d.Warehouse, d.Units, d.Planned, d.Counted.Counts, d.Counted.Long, d.InStock})
	}

	want := []row{
		{"60", "", 5, 5, false, true, false},
		{"77", "Коледино", 30, 50, true, false, false},
		{"78", "", 40, 40, false, false, false},
		{"", "Хоругвино", 7, 9, true, false, true},
	}
	if len(got) != len(want) {
		t.Fatalf("the deliveries listed %+v, want %+v", got, want)
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("delivery %d: %+v, want %+v (all %+v)", i, got[i], want[i], got)
		}
	}

	if len(p.OnTheWay.Hidden) != 0 {
		t.Fatalf("no key lacks the category: %+v", p.OnTheWay.Hidden)
	}
}

// TestAnAccountWhoseKeyLacksTheCategoryOfTheGoodsOnTheirWayIsNamedNotCountedAsNothing: a product of an account whose key lacks the
// category that opens the goods on the way names the account and its category, so that «В пути» says «не видно» and never 0.
func TestAnAccountWhoseKeyLacksTheCategoryOfTheGoodsOnTheirWayIsNamedNotCountedAsNothing(t *testing.T) {
	t.Parallel()

	in := shirtOnTheWay()
	in.Deliveries = nil
	in.Stock.Accounts[0].MissingCategories = []string{"supplies"}

	p := purchase.List(in)[0]
	if len(p.OnTheWay.Hidden) != 1 || p.OnTheWay.Hidden[0].AccountID != 1 || p.OnTheWay.Hidden[0].Marketplace != "wb" ||
		p.OnTheWay.Hidden[0].Category != "supplies" || p.OnTheWay.Hidden[0].AccountName != "Мой WB" {
		t.Fatalf("hidden %+v, want the Wildberries account and its category", p.OnTheWay.Hidden)
	}
}

// TestTheBellSaysHowManyDeliveriesAreLongOnTheirWayEachOnce: the overview counts each delivery long on its way once, however many
// products it carries, and the bell's notice of it is an information.
func TestTheBellSaysHowManyDeliveriesAreLongOnTheirWayEachOnce(t *testing.T) {
	t.Parallel()

	in := shirtOnTheWay()
	in.Stock.Products = append(in.Stock.Products, store.Product{AccountID: 1, Number: "c2", Article: "CAP", Barcodes: []string{"4700"}})
	in.Deliveries[2].Units = append(in.Deliveries[2].Units, store.DeliveryUnits{Product: "c2", Planned: 2, Remaining: 2})

	o := purchase.OverviewOf(purchase.List(in), in.Today)
	if o.Long != 1 {
		t.Fatalf("deliveries long on their way %d, want 1: the one delivery of two products", o.Long)
	}

	var long *notices.Notice

	for _, n := range purchase.NoticesOf(o) {
		if n.Code == purchase.NoticeLong {
			long = &n
		}
	}

	if long == nil || long.Tone != notices.ToneInfo || long.Params["count"] != 1 {
		t.Fatalf("the notice of the deliveries long on their way: %+v", long)
	}
}

// TestReadGivesTheDeliveriesTheStoreKeeps: Read reads every account's deliveries with their units.
func TestReadGivesTheDeliveriesTheStoreKeeps(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	now := at("2026-12-04", 12)

	err := s.Do(ctx, func(q *store.Queries) error {
		acc, err := q.InsertAccount(ctx, store.Account{
			Marketplace: "wildberries", Name: "Мой WB", State: "working", SecretName: "d.key", KeyLast4: "…1234", DeadlineHours: 48, CreatedAt: now,
		})
		if err != nil {
			return err
		}

		_, err = q.ReplaceDeliveries(ctx, acc.ID, []store.Delivery{{
			Number: "77", State: "3", Stage: store.StageOnTheWay, Updated: "u", Units: []store.DeliveryUnits{{Barcode: "4601", Planned: 5, Remaining: 5}},
		}}, now)

		return err
	})
	if err != nil {
		t.Fatalf("write: %v", err)
	}

	in, err := purchase.Read(ctx, s.Read(), "2026-12-05", moscow, defaults)
	if err != nil || len(in.Deliveries) != 1 || in.Deliveries[0].Number != "77" || len(in.Deliveries[0].Units) != 1 {
		t.Fatalf("the deliveries read %+v: %v", in.Deliveries, err)
	}
}
