package marketplace

import "context"

// The part supplies.read (Plan 14, the plan of the goods on the way in .agents/plans/): the seller's deliveries to the
// marketplace's own warehouses — the goods the seller sends there to be stored and sold from there — with the units of each, only
// read. Nothing is ever written: no delivery is created, changed or cancelled.

// The stages of a delivery: the adapter's reading of the marketplace's state, by which the one rule (stock.OnTheWay) counts it.
const (
	// StagePlanned: the delivery has not left the seller yet, so its units are still in the seller's own stock — shown, never
	// counted again.
	StagePlanned = "planned"
	// StageOnTheWay: the goods have left the seller and the marketplace has not accepted them all yet.
	StageOnTheWay = "on_the_way"
	// StageNothing: accepted, cancelled or refused — the delivery counts nothing.
	StageNothing = "nothing"
	// StageUnknown: a state the adapter does not know — the delivery is shown in the marketplace's words and counts nothing, and
	// the engine writes a note of the state, so that the adapter learns it.
	StageUnknown = "unknown"
	// StageKept: the marketplace's state says the delivery keeps the stage it had (a cancellation asked and not decided yet):
	// the stage kept counts, and a delivery seen first in such a state counts nothing.
	StageKept = "kept"
)

// DeliveryUnits are a delivery's units of one product: the marketplace's numbers of the product as its answer gives them
// (Product — the catalogue's number of it, when the adapter found the product in the catalogue —, Card, Size, Barcode, Article,
// each empty when not given), the units planned, and the units the marketplace has not accepted yet.
type DeliveryUnits struct {
	Product   string
	Card      string
	Size      string
	Barcode   string
	Article   string
	Planned   int64
	Remaining int64
}

// Delivery is one of the seller's deliveries to a warehouse of the marketplace's own: its number in the marketplace's API
// (Number, by which it is read again), its number as the cabinet shows it (Cabinet), its state in the marketplace's own words,
// its stage, the warehouse it goes to (its number, empty when not given, and its name), its planned day (YYYY-MM-DD, empty when
// not given), the marketplace's mark of its last change (Updated, as given) and its units. Unchanged says the mark is the one
// the reading was told is known: the delivery was not read again, and its warehouse and units are the ones kept.
type Delivery struct {
	Number        string
	Cabinet       string
	State         string
	Stage         string
	Warehouse     string
	WarehouseName string
	Day           string
	Updated       string
	Unchanged     bool
	Units         []DeliveryUnits
}

// SuppliesReader is the part supplies.read: every delivery of the account that is planned or on its way, and one whose state
// the adapter does not know; a delivery the reading no longer gives counts nothing. known are the marks of the deliveries kept,
// by number: a delivery whose mark is the one known is given Unchanged, without being read again. products is the account's
// catalogue, in which a delivery's products are found. A key that lacks what the reading needs (Description.OnTheWayCategory)
// reads nothing and no error.
type SuppliesReader interface {
	Deliveries(ctx context.Context, conn Conn, products []Product, known map[string]string) ([]Delivery, error)
}
