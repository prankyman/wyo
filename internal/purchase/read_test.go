package purchase_test

import (
	"testing"

	"github.com/prankyman/wyo/internal/purchase"
	"github.com/prankyman/wyo/internal/sales"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/storekit"
)

func text(s string) *string { return &s }

// TestTheListCountsAProductFromItsOrdersStockAndTheOwnersNumbers: the whole path from the database — the orders of the period less
// the cancelled, test, today's and days-without-stock ones, the stock the engine read, the owner's settings, «На моём складе», the
// open entries ordered from a supplier and the cost price of today — counted into one product of «Закупка».
func TestTheListCountsAProductFromItsOrdersStockAndTheOwnersNumbers(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	now := at("2026-12-04", 12)
	keys := []sales.Key{{Kind: sales.ByBarcode, Value: "4601"}}

	err := s.Do(ctx, func(q *store.Queries) error {
		acc, err := q.InsertAccount(ctx, store.Account{
			Marketplace: "wildberries", Name: "Мой WB", State: "working", SecretName: "p.key", KeyLast4: "…1234", DeadlineHours: 48, CreatedAt: now,
		})
		if err != nil {
			return err
		}

		if err := q.ReplaceWarehouses(ctx, acc.ID, []store.Warehouse{{Number: "W1", Name: "Склад"}}, now); err != nil {
			return err
		}

		shirt := store.Product{AccountID: acc.ID, Number: "c1", Card: "100", Size: "M", Article: "SHIRT", Name: "Рубашка", Barcodes: []string{"4601"}}
		if _, err := q.PutProducts(ctx, acc.ID, []store.Product{shirt}, now); err != nil {
			return err
		}

		if err := q.ReplacePlaceStock(ctx, acc.ID, false, "W1", []store.StockRow{{Product: "c1", Available: units(30)}}, now); err != nil {
			return err
		}

		lines := []store.OrderLine{{ProductID: "100", Article: "SHIRT", Barcodes: []string{"4601"}, Size: "M"}}
		for i, o := range []struct {
			day, state string
			quantity   int
			test       bool
		}{
			{day: "2026-11-10", state: "received", quantity: 100},
			{day: "2026-11-11", state: "cancelled", quantity: 10},
			{day: "2026-11-12", state: "received", quantity: 500, test: true}, // a test order is counted in no total
			{day: "2026-11-20", state: "received", quantity: 40},              // a day without stock
			{day: "2026-12-05", state: "new", quantity: 7},                    // today is not over
		} {
			lines[0].Quantity = o.quantity
			order := store.Order{
				AccountID: acc.ID, Number: string(rune('a' + i)), Scheme: "fbs", State: o.state, WarehouseNumber: "W1",
				CreatedAt: at(o.day, 12), UpdatedAt: at(o.day, 12), Test: o.test, Lines: lines,
			}
			if _, _, err := q.InsertOrder(ctx, order); err != nil {
				return err
			}
		}

		for _, day := range []string{"2026-11-20", "2026-11-21", "2026-11-22"} {
			if _, err := q.PutStockDays(ctx, acc.ID, day, []store.StockDay{{Product: "c1", Named: true}}); err != nil {
				return err
			}
		}

		set := store.PurchaseSetting{KeyKind: "barcode", Key: "4601", LeadDays: units(10), Pack: units(12), Supplier: text("Текстиль"), Source: "typed"}
		if err := q.PutPurchaseSetting(ctx, set, now); err != nil {
			return err
		}

		if err := q.PutMyStock(ctx, store.MyStock{KeyKind: "barcode", Key: "4601", Units: 20, SetOn: "2026-12-04", Source: "typed"}, now); err != nil {
			return err
		}

		if _, err := q.AddSupplierOrder(ctx, store.SupplierOrder{KeyKind: "barcode", Key: "4601", Units: 30, ExpectedOn: "2026-12-10"}, now); err != nil {
			return err
		}

		arrived, err := q.AddSupplierOrder(ctx, store.SupplierOrder{KeyKind: "barcode", Key: "4601", Units: 50, ExpectedOn: "2026-12-01"}, now)
		if err != nil {
			return err
		}

		if err := q.MarkSupplierOrderArrived(ctx, arrived.ID, now); err != nil {
			return err
		}

		_, err = sales.SavePrice(ctx, q, keys, sales.Price{Price: 25000, From: "2026-11-01", Source: sales.Typed}, now)

		return err
	})
	if err != nil {
		t.Fatalf("write: %v", err)
	}

	in, err := purchase.Read(ctx, s.Read(), "2026-12-05", moscow, defaults)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}

	list := purchase.List(in)
	if len(list) != 1 {
		t.Fatalf("one product: %+v", list)
	}

	p := list[0]

	// 100 + 10 units ordered, 10 of them cancelled, over 30 days less 3 without stock: 100 ÷ 27 a day.
	if p.Sales != (purchase.Sales{Days: 30, NoStock: 3, Ordered: 110, Cancelled: 10}) {
		t.Fatalf("the speed: %+v", p.Sales)
	}

	// 30 at the marketplace, 20 in the owner's warehouse, 30 ordered and not arrived: 50 now, 80 with the ordered.
	if p.Position.Have() != 50 || p.Position.Total() != 80 || p.Mine == nil || p.Mine.Units != 20 || len(p.Orders) != 2 {
		t.Fatalf("the position: %+v, mine %+v, entries %+v", p.Position, p.Mine, p.Orders)
	}

	// Delivery 10 and pack 12 are the product's own; cover 30 and reserve 7 the defaults.
	if p.Settings != (purchase.Settings{Lead: 10, Cover: 30, Safety: 7, Pack: 12}) || !p.Own.Lead || !p.Own.Pack || p.Own.Cover ||
		p.Own.Safety || p.Supplier != "Текстиль" {
		t.Fatalf("the settings: %+v, own %+v, supplier %q", p.Settings, p.Own, p.Supplier)
	}

	// 50 × 27 ÷ 100 = 13,5 days; 80 × 27 ÷ 100 = 21,6 days, 4 beyond 10 + 7: «Скоро», by 09.12; 100 × 47 ÷ 27 − 80 = 94,07, 95, then 96
	// by the pack of 12, at 250 ₽ each.
	if *p.Lasts != 13 || p.State != purchase.StateSoon || p.OrderBy != "2026-12-09" || p.Buy != 96 || *p.Price != 25000 ||
		*p.Sum != 96*25000 {
		t.Fatalf("the counting: %+v, price %v, sum %v", p.Result, p.Price, p.Sum)
	}
}
