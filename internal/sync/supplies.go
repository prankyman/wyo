package sync

import (
	"context"
	"net/http"

	"github.com/prankyman/wyo/internal/journal"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/store"
)

// unknownStateCode is the error code of the journal's note of a delivery in a state its adapter does not know.
const unknownStateCode = "unknown_state"

// RunSupplies reads the deliveries of every running account whose marketplace gives them (supplies.read, Plan 14): every one
// planned or on its way to the marketplace's own warehouses, each read whole only when it changed since the last reading. A
// marketplace that gives the units on the way as numbers of its stock reads them with the stock (RunStock) and has no reader here.
func (e *Engine) RunSupplies(ctx context.Context) error {
	return e.forEachLocked(ctx, []part{{capability: marketplace.SuppliesRead, run: e.takeSupplies}}, nil)
}

func (e *Engine) takeSupplies(ctx context.Context, a account) error {
	reader, ok := a.adapter.(marketplace.SuppliesReader)
	if !ok {
		return nil
	}

	q := e.opts.Store.Read()

	catalogue, err := q.Products(ctx, a.row.ID)
	if err != nil {
		return err
	}

	known, err := q.DeliveryMarks(ctx, a.row.ID)
	if err != nil {
		return err
	}

	list, err := reader.Deliveries(ctx, a.conn(string(marketplace.SuppliesRead)), marketplaceProducts(catalogue), known)
	if err != nil {
		return err
	}

	e.noteUnknownStates(ctx, a, list)

	return e.opts.Store.Do(ctx, func(q *store.Queries) error {
		_, err := q.ReplaceDeliveries(ctx, a.row.ID, storeDeliveries(list), e.opts.Clock.Now())

		return err
	})
}

// noteUnknownStates writes the journal's row of each delivery in a state its adapter does not know: the delivery counts nothing,
// and a person who looks at the journal sees that the marketplace has a state the wyo server must learn. It names the state, a
// word of the marketplace, and never a key.
func (e *Engine) noteUnknownStates(ctx context.Context, a account, list []marketplace.Delivery) {
	if e.opts.Journal == nil {
		return
	}

	for _, d := range list {
		if d.Stage != marketplace.StageUnknown {
			continue
		}

		e.opts.Journal.Record(ctx, journal.Entry{
			AccountID: a.row.ID, Marketplace: a.adapter.Describe().Code, Method: http.MethodGet, Status: http.StatusOK,
			Outcome: journal.Done, ErrorCode: unknownStateCode,
			ErrorText: "a delivery is in the state " + d.State + ", which the adapter does not know: it counts nothing",
			Job:       string(marketplace.SuppliesRead),
		})
	}
}

// storeDeliveries turns a reading's deliveries into the rows the store keeps: an unknown state counts nothing.
func storeDeliveries(list []marketplace.Delivery) []store.Delivery {
	out := make([]store.Delivery, 0, len(list))

	for _, d := range list {
		stage := d.Stage
		if stage == marketplace.StageUnknown {
			stage = marketplace.StageNothing
		}

		units := make([]store.DeliveryUnits, 0, len(d.Units))
		for _, u := range d.Units {
			units = append(units, store.DeliveryUnits(u))
		}

		out = append(out, store.Delivery{
			Number: d.Number, Cabinet: d.Cabinet, State: d.State, Stage: stage, Warehouse: d.Warehouse, WarehouseName: d.WarehouseName,
			Day: d.Day, Updated: d.Updated, Unchanged: d.Unchanged, Units: units,
		})
	}

	return out
}
