package store_test

import (
	"errors"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/storekit"
)

// TestTheDayRecordKeepsTheLargestNumberOfTheDayWritesOnlyWhatChangedAndIsPrunedTo61Days: the record of a product's day keeps the
// largest «Доступно» any reading of the day found and whether any reading named it; a reading that found less, or the same,
// writes nothing; the prune deletes the days before the one given.
func TestTheDayRecordKeepsTheLargestNumberOfTheDayWritesOnlyWhatChangedAndIsPrunedTo61Days(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	account := insertAccount(t, s, anAccount("days.1.key")).ID

	var written [4]int

	pruned := 0
	err := s.Do(ctx, func(q *store.Queries) error {
		var err error
		if written[0], err = q.PutStockDays(ctx, account, "2026-10-01", []store.StockDay{{Product: "p1", Available: 0, Named: true}}); err != nil {
			return err
		}

		morning := []store.StockDay{{Product: "p1", Available: 4, Named: true}, {Product: "p2", Available: 0, Named: false}}
		if written[1], err = q.PutStockDays(ctx, account, "2026-12-01", morning); err != nil {
			return err
		}

		evening := []store.StockDay{{Product: "p1", Available: 2, Named: true}, {Product: "p2", Available: 0, Named: false}}
		if written[2], err = q.PutStockDays(ctx, account, "2026-12-01", evening); err != nil {
			return err
		}

		night := []store.StockDay{{Product: "p1", Available: 7, Named: true}, {Product: "p2", Available: 0, Named: true}}
		if written[3], err = q.PutStockDays(ctx, account, "2026-12-01", night); err != nil {
			return err
		}

		pruned, err = q.PruneStockDays(ctx, "2026-10-02")

		return err
	})
	if err != nil || written != [4]int{1, 2, 0, 2} || pruned != 1 {
		t.Fatalf("written %v, want one, two new, none smaller, two larger; pruned %d, want 1: %v", written, pruned, err)
	}

	days, err := s.Read().StockDaysSince(ctx, "2026-11-01")
	want := []store.StockDay{
		{AccountID: account, Product: "p1", Day: "2026-12-01", Available: 7, Named: true},
		{AccountID: account, Product: "p2", Day: "2026-12-01", Available: 0, Named: true},
	}

	if err != nil || len(days) != 2 || days[0] != want[0] || days[1] != want[1] {
		t.Fatalf("the days: %+v, want %+v: %v", days, want, err)
	}

	if first, err := s.Read().FirstStockDay(ctx); err != nil || first != "2026-12-01" {
		t.Fatalf("the first day kept: %q, %v", first, err)
	}
}

// TestARealWarehouseKeepsItsPlacesAPlaceIsInAtMostOneAndAPlaceNoLongerListedLeavesIt: a real warehouse is saved with its name and
// places, renamed with its places replaced, deleted; a place already in another real warehouse is refused; a place its account no
// longer lists leaves the real warehouse by itself, which keeps its other places.
func TestARealWarehouseKeepsItsPlacesAPlaceIsInAtMostOneAndAPlaceNoLongerListedLeavesIt(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	wb := insertAccount(t, s, anAccount("real.1.key")).ID
	ozon := insertAccount(t, s, anAccount("real.2.key")).ID

	var first, second int64

	err := s.Do(ctx, func(q *store.Queries) error {
		if err := q.ReplaceWarehouses(ctx, wb, []store.Warehouse{{Number: "W1", Name: "Склад"}, {Number: "W2", Name: "Второй"}}, noon()); err != nil {
			return err
		}

		if err := q.ReplaceWarehouses(ctx, ozon, []store.Warehouse{{Number: "O1", Name: "Склад"}}, noon()); err != nil {
			return err
		}

		var err error
		if first, err = q.PutRealWarehouse(ctx, store.RealWarehouse{
			Name: "Склад на Лесной", Places: []store.RealPlace{{AccountID: wb, Warehouse: "W1"}, {AccountID: ozon, Warehouse: "O1"}},
		}, noon()); err != nil {
			return err
		}

		if second, err = q.PutRealWarehouse(ctx, store.RealWarehouse{
			Name: "Второй", Places: []store.RealPlace{{AccountID: wb, Warehouse: "W2"}},
		}, noon()); err != nil {
			return err
		}

		_, err = q.PutRealWarehouse(ctx, store.RealWarehouse{ID: first, Name: "Склад на Лесной, 5", Places: []store.RealPlace{
			{AccountID: wb, Warehouse: "W1"}, {AccountID: ozon, Warehouse: "O1"},
		}}, noon())

		return err
	})
	if err != nil {
		t.Fatalf("save: %v", err)
	}

	taken := s.Do(ctx, func(q *store.Queries) error {
		_, err := q.PutRealWarehouse(ctx, store.RealWarehouse{Name: "Третий", Places: []store.RealPlace{{AccountID: wb, Warehouse: "W2"}}}, noon())

		return err
	})
	missing := s.Do(ctx, func(q *store.Queries) error {
		_, err := q.PutRealWarehouse(ctx, store.RealWarehouse{ID: 999, Name: "Нет такого"}, noon())

		return err
	})

	if !errors.Is(taken, store.ErrExists) || !errors.Is(missing, store.ErrNotFound) {
		t.Fatalf("a place of another real warehouse: %v, want ErrExists; a real warehouse that does not exist: %v, want ErrNotFound", taken, missing)
	}

	err = s.Do(ctx, func(q *store.Queries) error {
		if err := q.ReplaceWarehouses(ctx, ozon, []store.Warehouse{{Number: "O2", Name: "Новый"}}, noon()); err != nil {
			return err
		}

		return q.DeleteRealWarehouse(ctx, second)
	})
	if err != nil {
		t.Fatalf("a reading without O1, then the second deleted: %v", err)
	}

	list, err := s.Read().RealWarehouses(ctx)
	if err != nil || len(list) != 1 || list[0].ID != first || list[0].Name != "Склад на Лесной, 5" ||
		len(list[0].Places) != 1 || list[0].Places[0] != (store.RealPlace{AccountID: wb, Warehouse: "W1"}) {
		t.Fatalf("the real warehouses: %+v, want the first renamed with W1 alone: %v", list, err)
	}

	if err := s.Do(ctx, func(q *store.Queries) error { return q.DeleteRealWarehouse(ctx, second) }); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("delete a deleted real warehouse: %v, want ErrNotFound", err)
	}
}

// TestTheOwnersNumbersAreKeptByKeyAndAnEntryOrderedFromASupplierIsOpenUntilItArrives: the purchase settings and «На моём складе»
// are kept against a key, a nil value being «по умолчанию»; an entry ordered from a supplier is open until it is marked arrived,
// listed after that only when it arrived since the moment asked, and a deleted entry is gone.
func TestTheOwnersNumbersAreKeptByKeyAndAnEntryOrderedFromASupplierIsOpenUntilItArrives(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	lead, supplier, notBought := int64(21), "ООО Ромашка", true

	var arrived, deleted store.SupplierOrder

	err := s.Do(ctx, func(q *store.Queries) error {
		if err := q.PutPurchaseSetting(ctx, store.PurchaseSetting{
			KeyKind: "barcode", Key: "4601", LeadDays: &lead, Supplier: &supplier, NotBought: &notBought, Source: "typed",
		}, noon()); err != nil {
			return err
		}

		if err := q.PutMyStock(ctx, store.MyStock{KeyKind: "barcode", Key: "4601", Units: 30, SetOn: "2026-11-17", Source: "file"}, noon()); err != nil {
			return err
		}

		if err := q.PutMyStock(ctx, store.MyStock{KeyKind: "article", Key: "cap", Units: 5, SetOn: "2026-11-17", Source: "typed"}, noon()); err != nil {
			return err
		}

		if err := q.DropMyStock(ctx, "article", "cap"); err != nil {
			return err
		}

		var err error
		if arrived, err = q.AddSupplierOrder(ctx, store.SupplierOrder{KeyKind: "barcode", Key: "4601", Units: 144, ExpectedOn: "2026-12-01", Note: "счёт 15"}, noon()); err != nil {
			return err
		}

		if deleted, err = q.AddSupplierOrder(ctx, store.SupplierOrder{KeyKind: "barcode", Key: "4601", Units: 12, ExpectedOn: "2026-12-05"}, noon()); err != nil {
			return err
		}

		if err := q.MarkSupplierOrderArrived(ctx, arrived.ID, noon().Add(time.Hour)); err != nil {
			return err
		}

		return q.DeleteSupplierOrder(ctx, deleted.ID)
	})
	if err != nil || arrived.State != store.SupplierOrderOpen || arrived.Units != 144 || arrived.Note != "счёт 15" {
		t.Fatalf("save: %+v, %v", arrived, err)
	}

	settings, err := s.Read().PurchaseSettings(ctx)
	if err != nil || len(settings) != 1 || *settings[0].LeadDays != 21 || settings[0].CoverDays != nil || *settings[0].Supplier != supplier ||
		!*settings[0].NotBought || settings[0].Source != "typed" || !settings[0].ChangedAt.Equal(noon()) {
		t.Fatalf("the settings: %+v, %v", settings, err)
	}

	mine, err := s.Read().MyStock(ctx)
	if err != nil || len(mine) != 1 || mine[0].Units != 30 || mine[0].SetOn != "2026-11-17" || mine[0].Source != "file" {
		t.Fatalf("«На моём складе»: %+v, %v", mine, err)
	}

	recent, _ := s.Read().SupplierOrders(ctx, noon())
	later, _ := s.Read().SupplierOrders(ctx, noon().Add(2*time.Hour))
	again := s.Do(ctx, func(q *store.Queries) error { return q.MarkSupplierOrderArrived(ctx, arrived.ID, noon()) })

	if len(recent) != 1 || recent[0].State != store.SupplierOrderArrived || !recent[0].ClosedAt.Equal(noon().Add(time.Hour)) ||
		len(later) != 0 || !errors.Is(again, store.ErrNotFound) {
		t.Fatalf("arrived since noon %+v, since two hours later %+v, marked again %v", recent, later, again)
	}
}

// TestTheOrderedLinesLeaveOutTestOrdersAndKeepCancelledOnes: the lines the speed of sales counts are those of the orders made since
// the moment given, a test order's left out and a cancelled order's kept with its state.
func TestTheOrderedLinesLeaveOutTestOrdersAndKeepCancelledOnes(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	account := insertAccount(t, s, anAccount("lines.1.key")).ID
	line := []store.OrderLine{{ProductID: "100", Article: "SHIRT", Barcodes: []string{"4601"}, Size: "M", Quantity: 2}}

	err := s.Do(ctx, func(q *store.Queries) error {
		for _, o := range []store.Order{
			{Number: "old", Scheme: "fbs", State: "received", CreatedAt: noon().Add(-48 * time.Hour)},
			{Number: "sold", Scheme: "fbo", State: "received", CreatedAt: noon(), WarehouseName: "Коледино"},
			{Number: "cancelled", Scheme: "fbs", State: "cancelled", CreatedAt: noon(), WarehouseNumber: "W1"},
			{Number: "test", Scheme: "fbs", State: "new", CreatedAt: noon(), Test: true},
		} {
			o.AccountID, o.UpdatedAt, o.Lines = account, noon(), line
			if _, _, err := q.InsertOrder(ctx, o); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		t.Fatalf("insert: %v", err)
	}

	lines, err := s.Read().OrderedLinesSince(ctx, noon().Add(-time.Hour))
	if err != nil || len(lines) != 2 {
		t.Fatalf("the lines: %+v, %v", lines, err)
	}

	sold, cancelled := lines[0], lines[1]
	if sold.Scheme != "fbo" || sold.WarehouseName != "Коледино" || sold.State != "received" || sold.Quantity != 2 ||
		sold.ProductID != "100" || sold.Size != "M" || len(sold.Barcodes) != 1 || !sold.CreatedAt.Equal(noon()) ||
		cancelled.State != "cancelled" || cancelled.WarehouseNumber != "W1" || cancelled.AccountID != account {
		t.Fatalf("the lines: %+v", lines)
	}
}

// TestAWindowOfAdvertisingStatisticsReplacesTheRowsOfItsReadingAndDaysOnly: a window's statistics replace the rows kept of its
// reading and its days, keep every other row, and a number the marketplace does not give stays empty.
func TestAWindowOfAdvertisingStatisticsReplacesTheRowsOfItsReadingAndDaysOnly(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	account := insertAccount(t, s, anAccount("stats.1.key")).ID
	stat := func(part, day string, shows int64) store.AdvertisingStat {
		return store.AdvertisingStat{
			Part: part, Source: store.SpendOfAccount, Campaign: "501", Day: day, DayTo: day, Product: "100", Shows: &shows,
			Clicks: ptr(shows / 10), Currency: "RUB",
		}
	}

	err := s.Do(ctx, func(q *store.Queries) error {
		if err := q.PutAdvertising(ctx, account, store.AdvertisingRows{
			Stats:     []store.AdvertisingStat{stat("direct", "2026-11-15", 100), stat("direct", "2026-11-16", 200), stat("shelf", "2026-11-16", 50)},
			StatSpans: []store.StatSpan{{Part: "direct", From: "2026-11-15", To: "2026-11-16"}, {Part: "shelf", From: "2026-11-16", To: "2026-11-16"}},
		}, noon()); err != nil {
			return err
		}

		return q.PutAdvertising(ctx, account, store.AdvertisingRows{
			Stats:     []store.AdvertisingStat{stat("direct", "2026-11-16", 300)},
			StatSpans: []store.StatSpan{{Part: "direct", From: "2026-11-16", To: "2026-11-16"}},
		}, noon().Add(time.Hour))
	})
	if err != nil {
		t.Fatalf("put: %v", err)
	}

	stats, err := s.Read().AdvertisingStatsOfDays(ctx, "2026-11-15", "2026-11-16")
	shows := map[string]int64{}

	for _, st := range stats {
		shows[st.Part+" "+st.Day] = *st.Shows
		if st.ToCart != nil || st.Orders != nil || st.OrderSum != nil {
			t.Fatalf("a number not given is empty: %+v", st)
		}
	}

	if err != nil || len(stats) != 3 || shows["direct 2026-11-15"] != 100 || shows["direct 2026-11-16"] != 300 || shows["shelf 2026-11-16"] != 50 {
		t.Fatalf("the statistics: %v (%d rows), %v", shows, len(stats), err)
	}
}
