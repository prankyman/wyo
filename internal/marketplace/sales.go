package marketplace

import (
	"context"
	"time"
)

// SaleKind says what a record of a marketplace's sales is.
type SaleKind string

// The kinds of a sales record.
const (
	// SaleSold: units that reached the buyer.
	SaleSold SaleKind = "sale"
	// SaleReturned: units a buyer gave back after receiving them; it takes back its units and its amounts.
	SaleReturned SaleKind = "return"
	// SaleRefused: an order the buyer refused before receiving it. It never was a sale, so it takes nothing back; it is
	// listed in the marketplace's words.
	SaleRefused SaleKind = "refusal"
)

// Rouble is the currency code of the rouble, the one currency the totals count (ISO 4217).
const Rouble = "RUB"

// Amount is one amount of money in the marketplace's own words: Kind names it as the marketplace does, Kopecks is the
// amount in whole kopecks (hundredths of the currency's unit), never a floating-point number. Group is the wyo server's kind
// of a charge (Plan 11), under which the screens split what a marketplace keeps; empty for an amount that is only shown, and
// read as GroupOther for a charge.
type Amount struct {
	Kind    string
	Kopecks int64
	Group   ChargeGroup
}

// Sale is one record of a marketplace's sales (the part sales.read): a sale, a return or a refusal before receipt.
//
// Number is the marketplace's own number of the record, unique in the account; Order the number of the order it belongs to
// when the marketplace gives it. The product is given by the numbers the marketplace gives: Product the number its
// catalogue keeps the product by (marketplace.Product.Number) when the record gives it, Card the marketplace's other
// number (marketplace.Product.Card), Size, Barcode, Article and Name — each empty when not given.
//
// At is the moment of the record; zero when the marketplace gives none, and the moment the wyo server first read the
// record stands for it. DayOnly says the marketplace gave only the record's day, and At is midday UTC of that day, a moment
// the adapter made of it: the record keeps that day in every time zone the owner chooses (Plan 12, section J). Revenue is
// the price of the units as the marketplace gives it to the seller («выручка»), Payout what the marketplace says it will
// pay for them («выплата»), Charges what it keeps, each kind in its words, all three for the record's units and each
// given only when the marketplace gives it, never worked out from the others — except a payout the adapter works out
// (PayoutWorkedOut), which the screens mark as the wyo server's. BuyerPrice is what the buyer paid for the units when the
// marketplace gives it. Shown are further amounts the marketplace gives (a return's refunded sum), shown in its words and
// counted nowhere.
//
// The amounts of a return are what it takes back, as positive numbers; a return without its own Revenue or Payout takes
// back its units at the amounts of its sale. Waiting marks a record the marketplace has not finished (a return whose money
// has not gone back yet): it is listed and counted nowhere. Status is the marketplace's own words of the record; Test marks
// a record of a test order, counted in no total.
type Sale struct {
	Number   string
	Kind     SaleKind
	Order    string
	Product  string
	Card     string
	Size     string
	Barcode  string
	Article  string
	Name     string
	Units    int
	At       time.Time
	Revenue  *int64
	Payout   *int64
	Charges  []Amount
	Currency string
	Status   string
	Test     bool
	Waiting  bool

	PayoutWorkedOut bool
	BuyerPrice      *int64
	Shown           []Amount
	DayOnly         bool
}

// SalesPage is one reading of an account's sales: the records, and the mark the next reading goes on from. Done says the
// marketplace had nothing later than Mark. Orders are the orders the reading saw whole (an adapter whose daily reading
// gives orders' states besides their sales): the engine writes them as a reading of the orders feed would.
type SalesPage struct {
	Sales  []Sale
	Orders []FeedRow
	Mark   string
	Done   bool
}

// SalesReader is the part sales.read: the records changed since a mark, one page a call; an empty mark starts at since.
// A key that lacks what a reading needs reads an empty last page, and the account's card names what is not shown.
type SalesReader interface {
	Sales(ctx context.Context, conn Conn, mark string, since time.Time) (SalesPage, error)
}

// SalesWindowReader is read for the history by an adapter whose marketplace lists its sales by the days they were made:
// the records of the window [from, to). An adapter without it reads its history by Sales, from the start of its history.
type SalesWindowReader interface {
	SalesWindow(ctx context.Context, conn Conn, from, to time.Time) (SalesPage, error)
}

// DailySalesReader is read once a day by an adapter whose quick reading cannot see far enough back: its records and the
// orders it saw whole (Description.OwnOrdersWindow says how far back that is).
type DailySalesReader interface {
	DailySales(ctx context.Context, conn Conn) (SalesPage, error)
}

// NamedSalesReader is the part sales.named: the records a notification names (Notification.Sales), at most MaxNamedSales a
// call; a number of no record is left out.
type NamedSalesReader interface {
	NamedSales(ctx context.Context, conn Conn, numbers []string) ([]Sale, error)
	MaxNamedSales() int
}
