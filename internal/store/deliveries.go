package store

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strconv"
	"time"

	"github.com/prankyman/wyo/internal/store/db"
)

// The stages of a delivery (Plan 14), the column deliveries.counts: the adapter's reading of the marketplace's state.
const (
	// StageOnTheWay: the goods have left the seller and the marketplace has not accepted them all.
	StageOnTheWay = "on_the_way"
	// StagePlanned: not sent yet — shown, never counted.
	StagePlanned = "planned"
	// StageNothing: counts nothing.
	StageNothing = "nothing"
	// StageKept is given by a reading, never kept: the delivery keeps the stage it had, and one seen first so counts nothing.
	StageKept = "kept"
)

// deliveriesMark is the mark (sync_marks) that records when an account's deliveries were last read, in Unix seconds.
const deliveriesMark = "supplies.read"

// DeliveryUnits are a delivery's units of one product, as Plan 14's part supplies.read gives them.
type DeliveryUnits struct {
	Product   string
	Card      string
	Size      string
	Barcode   string
	Article   string
	Planned   int64
	Remaining int64
}

// Delivery is one of an account's deliveries to a warehouse of the marketplace's own, as the last reading gave it. Since is when a
// reading first found it on its way (zero while none did) and ReadAt when its row last changed. Unchanged is given by a reading
// only: the delivery was not read again, so its warehouse and units are the ones kept.
type Delivery struct {
	AccountID     int64
	Number        string
	Cabinet       string
	State         string
	Stage         string
	Warehouse     string
	WarehouseName string
	Day           string
	Updated       string
	Since         time.Time
	ReadAt        time.Time
	Unchanged     bool
	Units         []DeliveryUnits
}

// sameDelivery says a reading gives a delivery as it is kept: its state, its stage, its warehouse, its day, its mark and its units.
func sameDelivery(a, b Delivery) bool {
	return a.Cabinet == b.Cabinet && a.State == b.State && a.Stage == b.Stage && a.Warehouse == b.Warehouse &&
		a.WarehouseName == b.WarehouseName && a.Day == b.Day && a.Updated == b.Updated && slices.Equal(a.Units, b.Units)
}

// ReplaceDeliveries keeps an account's deliveries as a reading gave them — every delivery that is planned or on its way: one
// whose state, stage, warehouse, day, mark or units changed is written; one given Unchanged keeps its warehouse, day and units;
// one given in StageKept keeps the stage it had (StageNothing when it is new); the moment a delivery was first found on its way is
// kept; a delivery the reading did not give is deleted with its units. The reading's time is recorded whatever it changed, and the
// answer says whether a row changed.
func (q *Queries) ReplaceDeliveries(ctx context.Context, accountID int64, list []Delivery, at time.Time) (bool, error) {
	kept, err := q.deliveriesOf(ctx, accountID)
	if err != nil {
		return false, err
	}

	before := make(map[string]keptDelivery, len(kept))
	for _, d := range kept {
		before[d.Number] = d
	}

	changed := false
	named := make(map[string]bool, len(list))

	for _, d := range list {
		named[d.Number] = true
		row, known := before[d.Number]
		old := row.Delivery
		d = merged(d, old, known, at)

		if known && sameDelivery(old, d) && old.Since.Equal(d.Since) {
			continue
		}

		if err := q.putDelivery(ctx, accountID, d, at); err != nil {
			return false, err
		}

		changed = true
	}

	for number, d := range before {
		if named[number] {
			continue
		}

		if err := q.q.DeleteDelivery(ctx, d.id); err != nil {
			return false, kind(err)
		}

		changed = true
	}

	return changed, q.PutMark(ctx, accountID, deliveriesMark, strconv.FormatInt(seconds(at), 10), at)
}

// merged is a delivery as a reading gave it, completed from the row kept: an unchanged one's warehouse, day and units; a kept
// stage; and the moment it was first found on its way.
func merged(d, old Delivery, known bool, at time.Time) Delivery {
	if d.Unchanged && known {
		d.Warehouse, d.WarehouseName, d.Day, d.Units = old.Warehouse, old.WarehouseName, old.Day, old.Units
	}

	if d.Stage == StageKept {
		d.Stage = StageNothing
		if known {
			d.Stage = old.Stage
		}
	}

	switch {
	case known && !old.Since.IsZero():
		d.Since = old.Since
	case d.Stage == StageOnTheWay:
		d.Since = at.UTC()
	}

	return d
}

func (q *Queries) putDelivery(ctx context.Context, accountID int64, d Delivery, at time.Time) error {
	since := sql.NullInt64{}
	if !d.Since.IsZero() {
		since = sql.NullInt64{Int64: seconds(d.Since), Valid: true}
	}

	id, err := q.q.UpsertDelivery(ctx, db.UpsertDeliveryParams{
		AccountID: accountID, Number: d.Number, Cabinet: d.Cabinet, State: d.State, Counts: d.Stage, Warehouse: d.Warehouse,
		WarehouseName: d.WarehouseName, PlannedDay: d.Day, Updated: d.Updated, OnTheWayAt: since, ReadAt: seconds(at),
	})
	if err != nil {
		return kind(err)
	}

	if err := q.q.DeleteDeliveryUnits(ctx, id); err != nil {
		return kind(err)
	}

	for i, u := range d.Units {
		if err := q.q.InsertDeliveryUnits(ctx, db.InsertDeliveryUnitsParams{
			DeliveryID: id, Line: int64(i), Product: u.Product, Card: u.Card, Size: u.Size, Barcode: u.Barcode, Article: u.Article,
			Planned: u.Planned, Remaining: u.Remaining,
		}); err != nil {
			return kind(err)
		}
	}

	return nil
}

// keptDelivery is a delivery as kept, with its row's id.
type keptDelivery struct {
	Delivery

	id int64
}

func deliveryOf(row db.Delivery) keptDelivery {
	d := Delivery{
		AccountID: row.AccountID, Number: row.Number, Cabinet: row.Cabinet, State: row.State, Stage: row.Counts, Warehouse: row.Warehouse,
		WarehouseName: row.WarehouseName, Day: row.PlannedDay, Updated: row.Updated, ReadAt: moment(row.ReadAt),
	}
	if row.OnTheWayAt.Valid {
		d.Since = moment(row.OnTheWayAt.Int64)
	}

	return keptDelivery{Delivery: d, id: row.ID}
}

func unitsOf(rows []db.DeliveryUnit) map[int64][]DeliveryUnits {
	out := map[int64][]DeliveryUnits{}
	for _, u := range rows {
		out[u.DeliveryID] = append(out[u.DeliveryID], DeliveryUnits{
			Product: u.Product, Card: u.Card, Size: u.Size, Barcode: u.Barcode, Article: u.Article, Planned: u.Planned, Remaining: u.Remaining,
		})
	}

	return out
}

// deliveriesOf lists an account's deliveries with their units and ids.
func (q *Queries) deliveriesOf(ctx context.Context, accountID int64) ([]keptDelivery, error) {
	rows, err := q.q.ListDeliveriesOfAccount(ctx, accountID)
	if err != nil {
		return nil, kind(err)
	}

	units, err := q.q.ListDeliveryUnitsOfAccount(ctx, accountID)
	if err != nil {
		return nil, kind(err)
	}

	byID := unitsOf(units)
	out := make([]keptDelivery, 0, len(rows))

	for _, row := range rows {
		d := deliveryOf(row)
		d.Units = byID[d.id]
		out = append(out, d)
	}

	return out, nil
}

// Deliveries lists every account's deliveries with their units, by account, planned day and number.
func (q *Queries) Deliveries(ctx context.Context) ([]Delivery, error) {
	rows, err := q.q.ListAllDeliveries(ctx)
	if err != nil {
		return nil, kind(err)
	}

	units, err := q.q.ListAllDeliveryUnits(ctx)
	if err != nil {
		return nil, kind(err)
	}

	byID := unitsOf(units)
	out := make([]Delivery, 0, len(rows))

	for _, row := range rows {
		d := deliveryOf(row)
		d.Units = byID[d.id]
		out = append(out, d.Delivery)
	}

	return out, nil
}

// DeliveryMarks gives the marks of an account's deliveries by number: what a reading is told is known.
func (q *Queries) DeliveryMarks(ctx context.Context, accountID int64) (map[string]string, error) {
	rows, err := q.q.ListDeliveriesOfAccount(ctx, accountID)
	if err != nil {
		return nil, kind(err)
	}

	marks := make(map[string]string, len(rows))
	for _, row := range rows {
		marks[row.Number] = row.Updated
	}

	return marks, nil
}

// DeliveriesReadAt is when an account's deliveries were last read; zero when never.
func (q *Queries) DeliveriesReadAt(ctx context.Context, accountID int64) (time.Time, error) {
	text, err := q.Mark(ctx, accountID, deliveriesMark)
	if errors.Is(err, ErrNotFound) {
		return time.Time{}, nil
	}

	if err != nil {
		return time.Time{}, err
	}

	unix, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return time.Time{}, nil //nolint:nilerr // a mark of another shape is read as never written: the next reading writes it
	}

	return moment(unix), nil
}
