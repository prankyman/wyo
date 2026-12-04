package sync_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/memadapter"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// learning is the memory marketplace as one that gives no list of the seller's warehouses (Plan 15, section A.2): its orders name
// their warehouse, its reading of warehouses gives none, and it does not give the stock of the place refused.
type learning struct {
	*memadapter.Stocking

	refused string
}

func (l *learning) Describe() marketplace.Description {
	d := l.Stocking.Describe()
	d.WarehousesFromOrders = true

	return d
}

func (l *learning) Capable(c marketplace.Capability, _ bool) bool { return l.Describe().Supports(c) }

func (l *learning) Warehouses(context.Context, marketplace.Conn) ([]marketplace.Warehouse, error) {
	return []marketplace.Warehouse{}, nil
}

func (l *learning) SellerStock(ctx context.Context, conn marketplace.Conn, w marketplace.Warehouse, products []marketplace.Product) ([]marketplace.StockRow, error) {
	if w.Number == l.refused {
		return nil, marketplace.ErrPlaceNotGiven
	}

	return l.Stocking.SellerStock(ctx, conn, w, products)
}

func TestAWarehouseAnOrderNamesIsLearnedKeptThroughTheDailyReadingAndItsStockRead(t *testing.T) {
	t.Parallel()

	stocking := memadapter.NewStocking(10, false)
	adapter := &learning{Stocking: stocking, refused: "9"}
	r := newMemoryRigOf(t, stocking.Adapter, adapter)
	ctx := t.Context()
	first := synckit.Noon().Add(-2 * time.Hour)
	line := []marketplace.Line{{ProductID: "p1", Article: "ART-1", Quantity: 1}}

	stocking.AddOrderOf(marketplace.Order{WarehouseNumber: "7", WarehouseName: "Север", CreatedAt: first.Add(time.Hour), Lines: line})
	stocking.AddOrderOf(marketplace.Order{WarehouseNumber: "7", WarehouseName: "Север", CreatedAt: first, Lines: line})
	stocking.AddOrderOf(marketplace.Order{WarehouseNumber: "9", WarehouseName: "Магазин на Ленина", Shop: "STORE-1", CreatedAt: first, Lines: line})
	stocking.PutProduct(marketplace.Product{Number: "p1", Article: "ART-1"})
	stocking.SetSellerStock("7", []marketplace.StockRow{{Product: "p1", Warehouse: "7", Amounts: marketplace.Amounts{Available: one(4)}}})

	if err := r.engine.RunNewOrders(ctx); err != nil {
		t.Fatalf("RunNewOrders: %v", err)
	}

	if err := r.engine.RunWarehouses(ctx); err != nil {
		t.Fatalf("RunWarehouses: %v", err)
	}

	warehouses, err := r.kit.Store.Read().Warehouses(ctx, r.account.ID)
	byNumber := map[string]store.Warehouse{}

	for _, w := range warehouses {
		byNumber[w.Number] = w
	}

	if err != nil || len(warehouses) != 2 || byNumber["7"].Name != "Север" || !byNumber["7"].FromOrder.Equal(first) ||
		byNumber["9"].Shop != "STORE-1" || !byNumber["9"].FromOrder.Equal(first) {
		t.Fatalf("the warehouses the orders named, each at its first order, kept through the daily reading: %+v, %v", warehouses, err)
	}

	// The stock of each learned warehouse is read; the place the marketplace does not give stays not read, and the
	// reading goes on and ends well.
	if err := r.engine.RunStock(ctx); err != nil {
		t.Fatalf("RunStock: %v", err)
	}

	reads, err := r.kit.Store.Read().StockReads(ctx)
	read, notGiven := map[string]bool{}, map[string]bool{}

	for _, x := range reads {
		if x.AccountID == r.account.ID && !x.Own {
			read[x.Warehouse], notGiven[x.Warehouse] = !x.NotGiven, x.NotGiven
		}
	}

	if err != nil || !read["7"] || read["9"] || !notGiven["9"] || notGiven["7"] {
		t.Fatalf("the places read %v, not given %v (%v); want 7 read and 9 marked not given", read, notGiven, err)
	}

	if rows, err := r.kit.Store.Read().PlaceStock(ctx, r.account.ID, false, "9"); err != nil || len(rows) != 0 {
		t.Fatalf("the place not given holds %+v (%v), want no row", rows, err)
	}

	if row, err := r.kit.Store.Read().Account(ctx, r.account.ID); err != nil || row.State != "working" {
		t.Fatalf("the account after a place not given: %+v, %v", row, err)
	}
}

func TestAMarketplaceThatListsItsWarehousesLearnsNoneFromItsOrders(t *testing.T) {
	t.Parallel()

	r := newMemoryRig(t, 10)
	ctx := t.Context()

	r.adapter.AddOrderOf(marketplace.Order{
		WarehouseNumber: "77", WarehouseName: "Не из списка", CreatedAt: synckit.Noon(), Lines: []marketplace.Line{{ProductID: "p", Quantity: 1}},
	})

	if err := r.engine.RunNewOrders(ctx); err != nil {
		t.Fatalf("RunNewOrders: %v", err)
	}

	if list, err := r.kit.Store.Read().Warehouses(ctx, r.account.ID); err != nil || len(list) != 0 {
		t.Fatalf("an order of a marketplace that lists its warehouses added %+v (%v)", list, err)
	}
}

// sinceReading is the memory marketplace as one whose list of new orders is asked by the moment an order was made (Plan 15,
// Мегамаркет's order/search): it records each moment it was asked from, and fails when told to.
type sinceReading struct {
	*memadapter.Adapter

	asked []time.Time
	fail  bool
}

func (s *sinceReading) NewOrdersSince(ctx context.Context, conn marketplace.Conn, since time.Time) ([]marketplace.Order, error) {
	s.asked = append(s.asked, since)
	if s.fail {
		return nil, errors.New("the marketplace is down")
	}

	return s.NewOrders(ctx, conn)
}

func TestNewOrdersAreAskedFromTenMinutesBeforeTheLastGoodReadingAndThirtyDaysBackTheFirstTime(t *testing.T) {
	t.Parallel()

	memory := memadapter.New(10)
	adapter := &sinceReading{Adapter: memory}
	r := newMemoryRigOf(t, memory, adapter)
	ctx := t.Context()
	first := r.kit.Clock.Now()

	memory.AddOrder(first)

	if err := r.engine.RunNewOrders(ctx); err != nil {
		t.Fatalf("RunNewOrders: %v", err)
	}

	// A failed reading (the engine logs an account's failure and goes on) keeps the moment of the last good one.
	r.kit.Clock.Advance(30 * time.Minute)
	adapter.fail = true

	if err := r.engine.RunNewOrders(ctx); err != nil {
		t.Fatalf("RunNewOrders: %v", err)
	}

	r.kit.Clock.Advance(30 * time.Minute)
	adapter.fail = false

	if err := r.engine.RunNewOrders(ctx); err != nil {
		t.Fatalf("RunNewOrders: %v", err)
	}

	r.kit.Clock.Advance(30 * time.Minute)

	if err := r.engine.RunNewOrders(ctx); err != nil {
		t.Fatalf("RunNewOrders: %v", err)
	}

	want := []time.Time{
		first.Add(-30 * 24 * time.Hour), first.Add(-10 * time.Minute), first.Add(-10 * time.Minute), first.Add(50 * time.Minute),
	}
	if len(adapter.asked) != len(want) {
		t.Fatalf("asked from %v, want %v", adapter.asked, want)
	}

	for i := range want {
		if !adapter.asked[i].Equal(want[i]) {
			t.Fatalf("reading %d asked from %v, want %v (all: %v)", i, adapter.asked[i], want[i], adapter.asked)
		}
	}

	if orders, err := r.kit.Store.Read().OrdersOfNumbers(ctx, r.account.ID, []string{"1"}); err != nil || len(orders) != 1 {
		t.Fatalf("the order read by the moment: %v, %v", orders, err)
	}
}
