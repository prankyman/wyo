package store_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/storekit"
)

// TestADeliveryReadingWritesWhatChangedKeepsAnUnchangedOnesUnitsAndDropsOneItDidNotName: a reading of an account's deliveries
// writes a delivery whose state or units changed, keeps the warehouse and the units of one the reading gave Unchanged, drops a
// delivery it no longer names, and keeps the moment a delivery was first found on its way; a reading that changed nothing writes
// nothing but the time of the reading.
func TestADeliveryReadingWritesWhatChangedKeepsAnUnchangedOnesUnitsAndDropsOneItDidNotName(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	account := insertAccount(t, s, anAccount("deliveries.1.key")).ID
	shirt := store.DeliveryUnits{Product: "11", Barcode: "4601", Planned: 10, Remaining: 10}
	first := []store.Delivery{
		{
			Number: "77", Cabinet: "77", State: "3", Stage: store.StageOnTheWay, Warehouse: "507", WarehouseName: "Коледино",
			Day: "2026-11-20", Updated: "2026-11-17T12:00:00+03:00", Units: []store.DeliveryUnits{shirt},
		},
		{Number: "78", Cabinet: "78", State: "2", Stage: store.StagePlanned, Updated: "a", Units: []store.DeliveryUnits{{Barcode: "999", Planned: 4}}},
	}
	accepted := shirt
	accepted.Remaining = 6
	second := []store.Delivery{
		{
			Number: "77", Cabinet: "77", State: "4", Stage: store.StageOnTheWay, Warehouse: "507", WarehouseName: "Коледино",
			Day: "2026-11-20", Updated: "2026-11-18T12:00:00+03:00", Units: []store.DeliveryUnits{accepted},
		},
	}

	var changed [3]bool

	err := s.Do(ctx, func(q *store.Queries) error {
		var err error
		if changed[0], err = q.ReplaceDeliveries(ctx, account, first, noon()); err != nil {
			return err
		}

		unchanged := []store.Delivery{
			{Number: "77", Cabinet: "77", State: "3", Stage: store.StageOnTheWay, Updated: first[0].Updated, Unchanged: true},
			{Number: "78", Cabinet: "78", State: "2", Stage: store.StagePlanned, Updated: "a", Unchanged: true},
		}
		if changed[1], err = q.ReplaceDeliveries(ctx, account, unchanged, noon().Add(30*time.Minute)); err != nil {
			return err
		}

		changed[2], err = q.ReplaceDeliveries(ctx, account, second, noon().Add(time.Hour))

		return err
	})
	if err != nil || changed != [3]bool{true, false, true} {
		t.Fatalf("written %v, want the first reading, not the unchanged one, the accepted part: %v", changed, err)
	}

	list, err := s.Read().Deliveries(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("after the second reading named only 77: %+v, %v", list, err)
	}

	d := list[0]
	if d.AccountID != account || d.State != "4" || d.Warehouse != "507" || d.WarehouseName != "Коледино" || d.Day != "2026-11-20" ||
		!d.Since.Equal(noon()) || !d.ReadAt.Equal(noon().Add(time.Hour)) || !reflect.DeepEqual(d.Units, []store.DeliveryUnits{accepted}) {
		t.Fatalf("delivery 77 %+v, want state 4 on its way since the first reading, 6 of 10 not accepted", d)
	}

	if at, err := s.Read().DeliveriesReadAt(ctx, account); err != nil || !at.Equal(noon().Add(time.Hour)) {
		t.Fatalf("the reading's time %v, %v; want the last reading's", at, err)
	}
}

// TestAKeptStageCountsAsTheStageTheDeliveryHadAndADeliveryFirstSeenSoCountsNothing: a marketplace's state that keeps the stage
// (a cancellation asked and not decided) leaves a known delivery in the stage it had, and makes a delivery never seen before count
// nothing; its state in the marketplace's words is kept either way.
func TestAKeptStageCountsAsTheStageTheDeliveryHadAndADeliveryFirstSeenSoCountsNothing(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	account := insertAccount(t, s, anAccount("deliveries.2.key")).ID
	units := []store.DeliveryUnits{{Article: "SHIRT", Planned: 5, Remaining: 5}}

	err := s.Do(ctx, func(q *store.Queries) error {
		if _, err := q.ReplaceDeliveries(ctx, account, []store.Delivery{
			{Number: "1", State: "SHIPPED_TO_SERVICE", Stage: store.StageOnTheWay, Updated: "u1", Units: units},
		}, noon()); err != nil {
			return err
		}

		_, err := q.ReplaceDeliveries(ctx, account, []store.Delivery{
			{Number: "1", State: "CANCELLATION_REQUESTED", Stage: store.StageKept, Updated: "u2", Units: units},
			{Number: "2", State: "CANCELLATION_REQUESTED", Stage: store.StageKept, Updated: "u3", Units: units},
		}, noon().Add(time.Hour))

		return err
	})
	if err != nil {
		t.Fatalf("ReplaceDeliveries: %v", err)
	}

	list, err := s.Read().Deliveries(ctx)
	if err != nil || len(list) != 2 {
		t.Fatalf("deliveries %+v, %v", list, err)
	}

	if list[0].Number != "1" || list[0].Stage != store.StageOnTheWay || list[0].State != "CANCELLATION_REQUESTED" || !list[0].Since.Equal(noon()) {
		t.Fatalf("delivery 1 %+v, want still on its way since the first reading, in the state the marketplace names", list[0])
	}

	if list[1].Number != "2" || list[1].Stage != store.StageNothing || !list[1].Since.IsZero() {
		t.Fatalf("delivery 2 %+v, want counting nothing, never on its way", list[1])
	}
}
