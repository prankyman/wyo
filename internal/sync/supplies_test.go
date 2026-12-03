package sync_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/memadapter"
)

type suppliesRig struct {
	*memoryRig

	supplying *memadapter.Supplying
}

func newSuppliesRig(t *testing.T) *suppliesRig {
	t.Helper()

	supplying := memadapter.NewSupplying()
	r := newMemoryRigOf(t, supplying.Adapter, supplying)

	return &suppliesRig{memoryRig: r, supplying: supplying}
}

func (r *suppliesRig) deliveries(t *testing.T) []store.Delivery {
	t.Helper()

	list, err := r.kit.Store.Read().Deliveries(t.Context())
	if err != nil {
		t.Fatalf("Deliveries: %v", err)
	}

	return list
}

func shirtDelivery(number, stage string, remaining int64) marketplace.Delivery {
	return marketplace.Delivery{
		Number: number, Cabinet: "WB-" + number, State: "3", Stage: stage, Warehouse: "507", WarehouseName: "Коледино", Day: "2026-11-20",
		Units: []marketplace.DeliveryUnits{{Product: "x", Barcode: "4601", Planned: 10, Remaining: remaining}},
	}
}

// TestTheSuppliesJobKeepsTheDeliveriesAsReadAndReadsWholeOnlyTheChangedOnes: the job keeps every delivery the marketplace gives
// with its units, tells the next reading the marks it keeps so that only a changed delivery is read whole, and drops a delivery
// the marketplace no longer gives.
func TestTheSuppliesJobKeepsTheDeliveriesAsReadAndReadsWholeOnlyTheChangedOnes(t *testing.T) {
	t.Parallel()

	r := newSuppliesRig(t)
	ctx := t.Context()

	r.supplying.PutDelivery(shirtDelivery("1", marketplace.StageOnTheWay, 10))
	r.supplying.PutDelivery(shirtDelivery("2", marketplace.StagePlanned, 10))

	if err := r.engine.RunSupplies(ctx); err != nil || len(r.deliveries(t)) != 2 {
		t.Fatalf("the first reading: %+v, %v", r.deliveries(t), err)
	}

	r.supplying.PutDelivery(shirtDelivery("1", marketplace.StageOnTheWay, 4))
	r.kit.Clock.Advance(30 * time.Minute)

	if err := r.engine.RunSupplies(ctx); err != nil {
		t.Fatalf("the second reading: %v", err)
	}

	list := r.deliveries(t)
	if len(list) != 2 || list[0].Units[0].Remaining != 4 || list[1].Stage != store.StagePlanned || len(list[1].Units) != 1 ||
		!slices.Equal(r.supplying.Whole(), []int{2, 1}) {
		t.Fatalf("after 6 of delivery 1 were accepted: %+v, read whole %v; want 4 left and only delivery 1 read again", list, r.supplying.Whole())
	}

	r.supplying.RemoveDelivery("2")

	if err := r.engine.RunSupplies(ctx); err != nil || len(r.deliveries(t)) != 1 || r.deliveries(t)[0].Number != "1" {
		t.Fatalf("after the marketplace stopped giving delivery 2: %+v, %v", r.deliveries(t), err)
	}
}

// TestADeliveryInAStateTheAdapterDoesNotKnowCountsNothingAndIsNotedInTheJournal: an unknown state is kept in the marketplace's
// words, counts nothing, and the journal holds a row that names the state, under the job of the deliveries.
func TestADeliveryInAStateTheAdapterDoesNotKnowCountsNothingAndIsNotedInTheJournal(t *testing.T) {
	t.Parallel()

	r := newSuppliesRig(t)
	ctx := t.Context()

	odd := shirtDelivery("9", marketplace.StageUnknown, 10)
	odd.State = "TELEPORTED"
	r.supplying.PutDelivery(odd)

	if err := r.engine.RunSupplies(ctx); err != nil {
		t.Fatalf("RunSupplies: %v", err)
	}

	list := r.deliveries(t)
	if len(list) != 1 || list[0].Stage != store.StageNothing || list[0].State != "TELEPORTED" {
		t.Fatalf("deliveries %+v, want the unknown one counting nothing in the marketplace's words", list)
	}

	rows, err := r.kit.Store.Read().JournalEntries(ctx, store.JournalFilter{AccountID: r.account.ID})
	if err != nil {
		t.Fatalf("the journal: %v", err)
	}

	noted := slices.ContainsFunc(rows, func(e store.JournalEntry) bool {
		return e.Job == string(marketplace.SuppliesRead) && e.ErrorCode == "unknown_state" && strings.Contains(e.ErrorText, "TELEPORTED")
	})
	if !noted {
		t.Fatalf("the journal %+v holds no note of the state TELEPORTED", rows)
	}
}

// TestTheStocksRefreshReadsTheDeliveriesToo: «Обновить» on «Остатки» reads the units on the way with the stock.
func TestTheStocksRefreshReadsTheDeliveriesToo(t *testing.T) {
	t.Parallel()

	r := newSuppliesRig(t)
	r.supplying.PutDelivery(shirtDelivery("1", marketplace.StageOnTheWay, 10))

	if _, err := r.engine.RefreshStock(t.Context()); err != nil {
		t.Fatalf("RefreshStock: %v", err)
	}

	r.engine.Wait()

	if len(r.deliveries(t)) != 1 {
		t.Fatalf("after «Обновить» on «Остатки»: %+v, want the delivery read", r.deliveries(t))
	}
}

// TestTheUnitsOnTheWayAMarketplaceGivesInItsStockAreKeptInTheStockRow: a marketplace that gives the units on the way as numbers
// of its stock has them kept in its own warehouse's row.
func TestTheUnitsOnTheWayAMarketplaceGivesInItsStockAreKeptInTheStockRow(t *testing.T) {
	t.Parallel()

	r := newStockRig(t, false)
	ctx := t.Context()

	r.stocking.PutProduct(marketplace.Product{Number: "x", Article: "X"})
	r.stocking.SetOwnStock([]marketplace.StockRow{
		{Product: "x", Warehouse: "507", WarehouseName: "Коледино", Amounts: marketplace.Amounts{Available: one(3), OnTheWay: one(50), Planned: one(20)}},
	}, nil)

	if err := r.engine.RunStock(ctx); err != nil {
		t.Fatalf("RunStock: %v", err)
	}

	rows, err := r.kit.Store.Read().PlaceStock(ctx, r.account.ID, true, "507")
	if err != nil || len(rows) != 1 || rows[0].OnTheWay == nil || *rows[0].OnTheWay != 50 || rows[0].Planned == nil || *rows[0].Planned != 20 {
		t.Fatalf("the own warehouse's row %+v, want 50 on the way and 20 planned: %v", rows, err)
	}
}
