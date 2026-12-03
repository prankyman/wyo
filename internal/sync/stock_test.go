package sync_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/journal"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/sync"
	"github.com/prankyman/wyo/internal/testkit/memadapter"
)

type stockRig struct {
	*memoryRig

	stocking *memadapter.Stocking
}

func newStockRig(t *testing.T, changes bool) *stockRig {
	t.Helper()

	stocking := memadapter.NewStocking(2, changes)
	r := newMemoryRigOf(t, stocking.Adapter, stocking)

	return &stockRig{memoryRig: r, stocking: stocking}
}

func (r *stockRig) products(t *testing.T) []string {
	t.Helper()

	list, err := r.kit.Store.Read().Products(t.Context(), r.account.ID)
	if err != nil {
		t.Fatalf("Products: %v", err)
	}

	var numbers []string
	for _, p := range list {
		numbers = append(numbers, p.Number)
	}

	slices.Sort(numbers)

	return numbers
}

func one(n int64) *int64 { return &n }

func TestACatalogueReadByChangesIsReadWholeOnceADayAndDropsWhatTheWholeReadingDoesNotName(t *testing.T) {
	t.Parallel()

	r := newStockRig(t, true)
	ctx := t.Context()

	for _, n := range []string{"a", "b", "c"} {
		r.stocking.PutProduct(marketplace.Product{Number: n, Article: "ART-" + n, Barcodes: []string{"460" + n}})
	}

	if err := r.engine.RunProducts(ctx); err != nil || !slices.Equal(r.products(t), []string{"a", "b", "c"}) {
		t.Fatalf("the first reading, every page: %v, %v", r.products(t), err)
	}

	r.stocking.PutProduct(marketplace.Product{Number: "d", Article: "ART-d"})
	r.stocking.RemoveProduct("a")
	r.kit.Clock.Advance(time.Hour)

	if err := r.engine.RunProducts(ctx); err != nil || !slices.Equal(r.products(t), []string{"a", "b", "c", "d"}) {
		t.Fatalf("an hour later, by changes: the new product added and nothing dropped: %v, %v", r.products(t), err)
	}

	r.kit.Clock.Advance(24 * time.Hour)

	if err := r.engine.RunProducts(ctx); err != nil || !slices.Equal(r.products(t), []string{"b", "c", "d"}) {
		t.Fatalf("a day later, whole: the removed product dropped: %v, %v", r.products(t), err)
	}

	marks := r.stocking.Marks()
	if marks[0] != "" || marks[2] == "" || marks[len(marks)-2] != "" {
		t.Fatalf("the marks read from %q: whole, by changes, whole again", marks)
	}
}

func TestACatalogueWithoutChangesIsReadWholeEachTimeAndAnOrderLineWithoutANameIsNamedFromIt(t *testing.T) {
	t.Parallel()

	r := newStockRig(t, false)
	ctx := t.Context()

	r.stocking.AddOrder(r.kit.Clock.Now())

	if err := r.engine.RunOrders(ctx); err != nil {
		t.Fatalf("RunOrders: %v", err)
	}

	r.stocking.PutProduct(marketplace.Product{Number: "x", Card: "mem-product", Name: "Кружка"})
	r.stocking.PutProduct(marketplace.Product{Number: "y", Name: "Ложка"})

	if err := r.engine.RunProducts(ctx); err != nil {
		t.Fatalf("RunProducts: %v", err)
	}

	r.stocking.RemoveProduct("y")

	if err := r.engine.RunProducts(ctx); err != nil || !slices.Equal(r.products(t), []string{"x"}) {
		t.Fatalf("the whole list again drops the product no longer listed: %v, %v", r.products(t), err)
	}

	views, err := r.kit.Store.Read().OrderViews(ctx, store.OrderFilter{})
	if err != nil || len(views) != 1 || views[0].Lines[0].Name != "Кружка" {
		t.Fatalf("the order's line is named from the catalogue by its card: %+v, %v", views, err)
	}

	for _, m := range r.stocking.Marks() {
		if m != "" {
			t.Fatalf("a catalogue without changes is read from the beginning every time, not from %q", m)
		}
	}
}

func TestTheStockOfTheSellersWarehousesAndOfTheMarketplacesOwnIsKeptAsReadWithTheirNames(t *testing.T) {
	t.Parallel()

	r := newStockRig(t, false)
	ctx := t.Context()

	r.stocking.PutProduct(marketplace.Product{Number: "x", Article: "X"})
	r.stocking.SetSellerStock("1", []marketplace.StockRow{{Product: "x", Amounts: marketplace.Amounts{Available: one(4)}}})
	r.stocking.SetOwnStock(
		[]marketplace.StockRow{
			{Product: "x", Warehouse: "507", Amounts: marketplace.Amounts{Total: one(9)}},
			{Product: "x", Warehouse: "117", WarehouseName: "Электросталь", Amounts: marketplace.Amounts{Available: one(2)}},
		},
		[]marketplace.Warehouse{{Number: "507", Name: "Коледино"}},
	)

	if err := r.engine.RunWarehouses(ctx); err != nil {
		t.Fatalf("RunWarehouses: %v", err)
	}

	if err := r.engine.RunStock(ctx); err != nil {
		t.Fatalf("RunStock: %v", err)
	}

	q := r.kit.Store.Read()
	seller, _ := q.PlaceStock(ctx, r.account.ID, false, "1")
	koledino, _ := q.PlaceStock(ctx, r.account.ID, true, "507")
	own, _ := q.OwnWarehouses(ctx)
	reads, err := q.StockReads(ctx)

	names := map[string]string{}
	for _, w := range own {
		names[w.Number] = w.Name
	}

	if err != nil || len(seller) != 1 || *seller[0].Available != 4 || len(koledino) != 1 || *koledino[0].Total != 9 ||
		koledino[0].Available != nil || names["507"] != "Коледино" || names["117"] != "Электросталь" || len(reads) != 3 {
		t.Fatalf("seller %+v, own %+v, names %v, reads %+v: %v", seller, koledino, names, reads, err)
	}
}

func TestTheStockIsRefreshedAtMostOnceInFiveMinutesApartFromTheOrders(t *testing.T) {
	t.Parallel()

	r := newStockRig(t, false)
	ctx := t.Context()

	if _, err := r.engine.Refresh(ctx); err != nil {
		t.Fatalf("the orders' refresh: %v", err)
	}

	first, err := r.engine.RefreshStock(ctx)
	if err != nil || first.LastAt.IsZero() {
		t.Fatalf("the stock's refresh after the orders' one: %+v, %v", first, err)
	}

	r.kit.Clock.Advance(4 * time.Minute)

	again, err := r.engine.RefreshStock(ctx)
	if !errors.Is(err, sync.ErrTooSoon) || !again.NextAllowedAt.Equal(first.LastAt.Add(sync.RefreshEvery)) ||
		!r.engine.StockRefreshState().NextAllowedAt.Equal(again.NextAllowedAt) {
		t.Fatalf("pressed again within five minutes: %+v, %v", again, err)
	}

	r.engine.Wait()
}

func TestAFailedReadingOfTheCatalogueOrOfTheStockIsAFailedReadingOfTheAccount(t *testing.T) {
	t.Parallel()

	r := newStockRig(t, true)
	ctx := t.Context()

	r.stocking.PutProduct(marketplace.Product{Number: "a"})

	if err := r.engine.RunWarehouses(ctx); err != nil {
		t.Fatalf("RunWarehouses: %v", err)
	}

	if err := r.engine.RunProducts(ctx); err != nil {
		t.Fatalf("RunProducts: %v", err)
	}

	r.stocking.Fail(&marketplace.CallError{Outcome: journal.NoConnection})

	if err := r.engine.RunProducts(ctx); err != nil {
		t.Fatalf("RunProducts: %v", err)
	}

	if err := r.engine.RunStock(ctx); err != nil {
		t.Fatalf("RunStock: %v", err)
	}

	reads, _ := r.kit.Store.Read().StockReads(ctx)
	if got, _ := r.kit.Store.Read().Account(ctx, r.account.ID); got.FailuresInRow != 2 || !slices.Equal(r.products(t), []string{"a"}) ||
		len(reads) != 0 {
		t.Fatalf("two failed readings in a row keep what was read before and record no stock reading: %d, products %v, reads %+v",
			got.FailuresInRow, r.products(t), reads)
	}
}

func TestAMarkOfTheWholeCatalogueThatCannotBeReadMakesTheNextReadingWhole(t *testing.T) {
	t.Parallel()

	r := newStockRig(t, true)
	ctx := t.Context()

	r.stocking.PutProduct(marketplace.Product{Number: "a"})

	err := r.kit.Store.Do(ctx, func(q *store.Queries) error {
		if err := q.PutMark(ctx, r.account.ID, "products", "3:0", r.kit.Clock.Now()); err != nil {
			return err
		}

		return q.PutMark(ctx, r.account.ID, "products.whole", "not a moment", r.kit.Clock.Now())
	})
	if err != nil {
		t.Fatalf("PutMark: %v", err)
	}

	if err := r.engine.RunProducts(ctx); err != nil || r.stocking.Marks()[0] != "" {
		t.Fatalf("the reading after an unreadable mark starts at the beginning: %q, %v", r.stocking.Marks(), err)
	}
}

func TestTheStocksRefreshReadsTheCatalogueAgainBeforeTheStock(t *testing.T) {
	t.Parallel()

	r := newStockRig(t, false)

	r.stocking.PutProduct(marketplace.Product{Number: "x", Article: "X"})

	if _, err := r.engine.RefreshStock(t.Context()); err != nil {
		t.Fatalf("RefreshStock: %v", err)
	}

	r.engine.Wait()

	r.stocking.PutProduct(marketplace.Product{Number: "y", Article: "Y"})
	r.kit.Clock.Advance(sync.RefreshEvery)

	if _, err := r.engine.RefreshStock(t.Context()); err != nil {
		t.Fatalf("RefreshStock again: %v", err)
	}

	r.engine.Wait()

	if !slices.Equal(r.products(t), []string{"x", "y"}) {
		t.Fatalf("each «Обновить» on «Остатки» reads the catalogue too: %v", r.products(t))
	}
}

// TestTheStockJobRecordsEachProductsDayAndTheNightPrunesItTo61Days: after each reading the stock job keeps, for every product of
// the catalogue and the day in the owner's zone, the largest units «Доступно» any reading of the day found at the account's places
// and whether one named the product; the night's prune keeps today and the 60 days before it.
func TestTheStockJobRecordsEachProductsDayAndTheNightPrunesItTo61Days(t *testing.T) {
	t.Parallel()

	r := newStockRig(t, false)
	ctx := t.Context()
	acc := r.account.ID

	r.stocking.PutProduct(marketplace.Product{Number: "x", Article: "X"})
	r.stocking.PutProduct(marketplace.Product{Number: "y", Article: "Y"})
	r.stocking.SetOwnStock([]marketplace.StockRow{
		{Product: "x", Warehouse: "507", Amounts: marketplace.Amounts{Total: one(9)}}, // no «Доступно»: not counted
		{Product: "x", Warehouse: "117", Amounts: marketplace.Amounts{Available: one(2)}},
	}, nil)

	if err := r.engine.RunWarehouses(ctx); err != nil {
		t.Fatalf("RunWarehouses: %v", err)
	}

	read := func(seller int64) []store.StockDay {
		t.Helper()

		r.stocking.SetSellerStock("1", []marketplace.StockRow{{Product: "x", Amounts: marketplace.Amounts{Available: one(seller)}}})

		if err := r.engine.RunStock(ctx); err != nil {
			t.Fatalf("RunStock: %v", err)
		}

		days, err := r.kit.Store.Read().StockDaysSince(ctx, "2000-01-01")
		if err != nil {
			t.Fatalf("StockDaysSince: %v", err)
		}

		return days
	}

	want := []store.StockDay{
		{AccountID: acc, Product: "x", Day: "2026-11-18", Available: 6, Named: true}, {AccountID: acc, Product: "y", Day: "2026-11-18"},
	}

	if got := read(4); !slices.Equal(got, want) {
		t.Fatalf("the first reading: %+v, want %+v", got, want)
	}

	if got := read(1); !slices.Equal(got, want) {
		t.Fatalf("a later reading of the day that found less keeps the day's largest: %+v", got)
	}

	want[0].Available = 12
	if got := read(10); !slices.Equal(got, want) {
		t.Fatalf("a later reading that found more: %+v", got)
	}

	r.kit.Clock.Advance(24 * time.Hour)

	next := append(slices.Clone(want[:1]), store.StockDay{AccountID: acc, Product: "x", Day: "2026-11-19", Available: 12, Named: true})
	if got := read(10); len(got) != 4 || !slices.Contains(got, next[1]) {
		t.Fatalf("the next day has a record of its own: %+v", got)
	}

	r.kit.Clock.Advance(60 * 24 * time.Hour)

	for _, job := range r.engine.Jobs() {
		if job.Name == "stock.days.prune" {
			if err := job.Run(ctx); err != nil {
				t.Fatalf("the prune: %v", err)
			}
		}
	}

	days, err := r.kit.Store.Read().StockDaysSince(ctx, "2000-01-01")
	if err != nil || len(days) != 2 || days[0].Day != "2026-11-19" {
		t.Fatalf("today is 2027-01-18: the days from 2026-11-19 on are kept: %+v, %v", days, err)
	}
}

// TestAWriteOfTheStockTheDatabaseRefusesKeepsNoDayOfTheRecord: when the database refuses the names of the marketplace's own
// warehouses, as a full disk would, the reading of the stock is a failed reading of the account, and neither the stock of the own
// warehouses nor the day of the record is kept, since they are written together; the seller's warehouses, written in a step of
// their own before them, keep their reading.
func TestAWriteOfTheStockTheDatabaseRefusesKeepsNoDayOfTheRecord(t *testing.T) {
	t.Parallel()

	r := newStockRig(t, false)
	ctx := t.Context()

	r.stocking.PutProduct(marketplace.Product{Number: "x", Article: "X"})
	r.stocking.SetOwnStock(
		[]marketplace.StockRow{{Product: "x", Warehouse: "117", Amounts: marketplace.Amounts{Available: one(2)}}},
		[]marketplace.Warehouse{{Number: "117", Name: "Коледино"}},
	)

	if err := r.engine.RunWarehouses(ctx); err != nil {
		t.Fatalf("RunWarehouses: %v", err)
	}

	refuse(t, r.memoryRig, "marketplace_own_warehouses", "INSERT")

	if err := r.engine.RunStock(ctx); err != nil {
		t.Fatalf("a job ends without an error of its own: %v", err)
	}

	days, _ := r.kit.Store.Read().StockDaysSince(ctx, "2000-01-01")
	reads, _ := r.kit.Store.Read().StockReads(ctx)

	got, _ := r.kit.Store.Read().Account(ctx, r.account.ID)
	if got.FailuresInRow != 1 || len(days) != 0 || len(reads) != 1 || reads[0].Own || reads[0].Warehouse != "1" {
		t.Fatalf("a refused write: failures %d, days %+v, readings %+v; want 1 failure, no day and only the seller's warehouse 1 read",
			got.FailuresInRow, days, reads)
	}
}
