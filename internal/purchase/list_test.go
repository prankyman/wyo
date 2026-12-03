package purchase_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/purchase"
	"github.com/prankyman/wyo/internal/settings"
	"github.com/prankyman/wyo/internal/stock"
	"github.com/prankyman/wyo/internal/store"
)

var (
	moscow   = time.FixedZone("MSK", 3*60*60)
	defaults = settings.PurchaseDefaults{Window: 30, Lead: 14, Cover: 30, Safety: 7, Pack: 1}
)

// at is a moment of a day in Moscow.
func at(day string, hour int) time.Time {
	d, err := time.ParseInLocation(time.DateOnly, day, moscow)
	if err != nil {
		panic(err)
	}

	return d.Add(time.Duration(hour) * time.Hour)
}

func flag(b bool) *bool { return &b }

// TestADayIsWithoutStockOnlyWhenEveryProductOfItWasNamedAndHadNothingAvailable: a matched product's day is without stock only when
// every marketplace product of it was named by a reading of the day and had 0 available; a product of it not named, or without a
// record of the day, makes the day not known, and a day not known counts as a day with stock.
func TestADayIsWithoutStockOnlyWhenEveryProductOfItWasNamedAndHadNothingAvailable(t *testing.T) {
	t.Parallel()

	members := []store.Product{{AccountID: 1, Number: "a"}, {AccountID: 2, Number: "b"}}
	days := []store.StockDay{
		// Both named with nothing: without stock.
		{AccountID: 1, Product: "a", Day: "2026-11-10", Named: true},
		{AccountID: 2, Product: "b", Day: "2026-11-10", Named: true},
		// One has 2: with stock.
		{AccountID: 1, Product: "a", Day: "2026-11-11", Named: true},
		{AccountID: 2, Product: "b", Day: "2026-11-11", Available: 2, Named: true},
		// One not named that day: not known.
		{AccountID: 1, Product: "a", Day: "2026-11-12", Named: true},
		{AccountID: 2, Product: "b", Day: "2026-11-12"},
		// One has no record of the day: not known.
		{AccountID: 1, Product: "a", Day: "2026-11-13", Named: true},
		// Another product's record changes nothing.
		{AccountID: 1, Product: "z", Day: "2026-11-14", Named: true},
	}

	if got := purchase.NoStockDays(members, days); !reflect.DeepEqual(got, map[string]bool{"2026-11-10": true}) {
		t.Fatalf("the days without stock: %v, want only 2026-11-10", got)
	}
}

// shirt is the stock of one shirt sold at Wildberries and at Ozon: 3 units at Коледино, Wildberries' own warehouse; 10 at the
// seller's warehouse of Wildberries; 8 at the seller's warehouse of Ozon.
func shirt() stock.Data {
	return stock.Data{
		Accounts: []store.Account{{ID: 1, Name: "Мой WB", Marketplace: "wb"}, {ID: 2, Name: "Мой Ozon", Marketplace: "ozon"}},
		Warehouses: map[int64][]store.Warehouse{
			1: {{Number: "W1", Name: "Склад WB"}},
			2: {{Number: "O1", Name: "Склад Ozon"}},
		},
		Own: []store.OwnWarehouse{{AccountID: 1, Number: "507", Name: "Коледино"}},
		Products: []store.Product{
			{AccountID: 1, Number: "c1", Card: "100", Size: "M", Article: "SHIRT", Name: "Рубашка", Barcodes: []string{"4601"}},
			{AccountID: 2, Number: "p1", Card: "sku1", Article: "SHIRT", Barcodes: []string{"4601"}},
		},
		Stock: []store.StockRow{
			{AccountID: 1, Own: true, Warehouse: "507", Product: "c1", Available: units(3)},
			{AccountID: 1, Warehouse: "W1", Product: "c1", Available: units(10)},
			{AccountID: 2, Warehouse: "O1", Product: "p1", Available: units(8)},
		},
	}
}

func line(account int64, scheme, number, name, product string, quantity int, day string) store.OrderedLine {
	return store.OrderedLine{
		AccountID: account, Scheme: scheme, State: "received", WarehouseNumber: number, WarehouseName: name, CreatedAt: at(day, 12),
		ProductID: product, Article: "SHIRT", Barcodes: []string{"4601"}, Size: "M", Quantity: quantity,
	}
}

// TestAPlacesSpeedCountsTheOrdersShippedFromItAndAnOrderOfNoPlaceOnlyInTheTotal: an order is tied to a place by its warehouse's
// number at the account, else by the warehouse's name; a place's speed counts the orders shipped from it, an order tied to no
// place counts in the product's total only, and «Раньше всего кончится» names the place with the fewest days.
func TestAPlacesSpeedCountsTheOrdersShippedFromItAndAnOrderOfNoPlaceOnlyInTheTotal(t *testing.T) {
	t.Parallel()

	in := purchase.Input{
		Today: "2026-12-05", Zone: moscow, Defaults: defaults, Stock: shirt(),
		Lines: []store.OrderedLine{
			line(1, "fbo", "", "Коледино", "100", 30, "2026-11-20"),   // by the name: Wildberries' FBO orders give only a name
			line(1, "fbs", "W1", "", "100", 60, "2026-11-21"),         // by the number
			line(2, "fbs", "O1", "", "sku1", 30, "2026-11-22"),        // by the number
			line(2, "fbo", "", "Хоругвино", "sku1", 30, "2026-11-23"), // no place of the account has this name
		},
	}

	list := purchase.List(in)
	if len(list) != 1 {
		t.Fatalf("one matched product: %+v", list)
	}

	p := list[0]
	if p.ID != "b:4601" || p.Sales.Units() != 150 || p.Sales.Counted() != 30 || p.Position.Marketplaces == nil ||
		*p.Position.Marketplaces != 21 || *p.Lasts != 4 || p.Unplaced.Units() != 30 {
		t.Fatalf("the shirt: %+v", p)
	}

	type place struct {
		name            string
		available, sold int64
		lasts           int64
	}

	var got []place
	for _, pl := range p.Places {
		got = append(got, place{name: pl.Name, available: *pl.Available, sold: pl.Sales.Units(), lasts: *pl.Lasts})
	}

	want := []place{{"Коледино", 3, 30, 3}, {"Склад WB", 10, 60, 5}, {"Склад Ozon", 8, 30, 8}}
	if !reflect.DeepEqual(got, want) || p.Earliest == nil || p.Earliest.Name != "Коледино" {
		t.Fatalf("the places %+v, want %+v; the earliest %+v, want Коледино", got, want, p.Earliest)
	}
}

// TestAProductNotBoughtIsInNoListNoNoticeAndNoCard: a product the owner marked «Не закупаю», and one its marketplaces archived,
// leave the list, the bell's notice and the card of «Обзор», and are found under «Не закупаю»; an archived product the owner buys
// again is counted.
func TestAProductNotBoughtIsInNoListNoNoticeAndNoCard(t *testing.T) {
	t.Parallel()

	d := stock.Data{
		Accounts: []store.Account{{ID: 1, Name: "Мой WB", Marketplace: "wb"}},
		Products: []store.Product{
			{AccountID: 1, Number: "1", Article: "SHIRT", Barcodes: []string{"4601"}},
			{AccountID: 1, Number: "2", Article: "HAT", Barcodes: []string{"4602"}, Archived: true},
			{AccountID: 1, Number: "3", Article: "SOCKS", Barcodes: []string{"4603"}, Archived: true},
		},
	}

	var lines []store.OrderedLine
	for _, number := range []string{"1", "2", "3"} {
		l := line(1, "fbs", "", "", number, 120, "2026-11-20")
		l.Barcodes, l.Article = nil, ""
		lines = append(lines, l)
	}

	in := purchase.Input{
		Today: "2026-12-05", Zone: moscow, Defaults: defaults, Stock: d, Lines: lines,
		Settings: []store.PurchaseSetting{
			{KeyKind: "barcode", Key: "4601", NotBought: flag(true), Source: "typed"},
			{KeyKind: "barcode", Key: "4603", NotBought: flag(false), Source: "typed"},
		},
	}

	list := purchase.List(in)
	shown, counts := purchase.Select(list, purchase.Filter{})

	if len(shown) != 1 || shown[0].Article != "SOCKS" || shown[0].State != purchase.StateDue || counts[purchase.StateDue] != 1 ||
		counts[purchase.StateNotBought] != 2 {
		t.Fatalf("the list shows only the socks, due: %+v, counts %v", shown, counts)
	}

	notBought, _ := purchase.Select(list, purchase.Filter{State: purchase.StateNotBought})
	if len(notBought) != 2 || notBought[0].Article != "HAT" || notBought[0].NotBoughtBy != purchase.ByArchive ||
		notBought[1].Article != "SHIRT" || notBought[1].NotBoughtBy != purchase.ByOwner {
		t.Fatalf("under «Не закупаю»: %+v", notBought)
	}

	o := purchase.OverviewOf(list, in.Today)
	if o.Due != 1 || o.Urgent != 1 {
		t.Fatalf("the card counts the socks alone: %+v", o)
	}

	notes := purchase.NoticesOf(o)
	if len(notes) != 1 || notes[0].Params["count"] != 1 {
		t.Fatalf("the bell counts the socks alone: %+v", notes)
	}
}

// TestTheNoticesSayHowManyProductsAreDueAndHowManyEntriesAreLate: the bell says how many products it is time to order — red when
// one of them runs out before a delivery ordered today arrives — and how many entries ordered from a supplier are past their day;
// nothing when neither.
func TestTheNoticesSayHowManyProductsAreDueAndHowManyEntriesAreLate(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		o     purchase.Overview
		codes []string
		tones []string
	}{
		{name: "nothing", o: purchase.Overview{Soon: 3}},
		{name: "due, only the reserve used", o: purchase.Overview{Due: 5}, codes: []string{"purchase.due"}, tones: []string{"warn"}},
		{name: "due, one runs out first", o: purchase.Overview{Due: 5, Urgent: 1}, codes: []string{"purchase.due"}, tones: []string{"stop"}},
		{name: "late entries", o: purchase.Overview{Late: 2}, codes: []string{"purchase.late"}, tones: []string{"info"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var codes, tones []string
			for _, n := range purchase.NoticesOf(tc.o) {
				if n.Source != "purchase" || n.ID != n.Code {
					t.Fatalf("a notice of «Закупка» whose id lasts with its cause: %+v", n)
				}

				codes, tones = append(codes, n.Code), append(tones, n.Tone)
			}

			if !reflect.DeepEqual(codes, tc.codes) || !reflect.DeepEqual(tones, tc.tones) {
				t.Fatalf("codes %v tones %v, want %v %v", codes, tones, tc.codes, tc.tones)
			}
		})
	}
}
