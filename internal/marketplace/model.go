package marketplace

import "time"

// AccountState is the state of an account, the same for every marketplace (api/wyo.yaml, AccountState).
type AccountState string

// The states of an account.
const (
	AccountWorking      AccountState = "working"
	AccountKeyExpiring  AccountState = "key_expiring"
	AccountKeyExpired   AccountState = "key_expired"
	AccountKeyRefused   AccountState = "key_refused"
	AccountNoConnection AccountState = "no_connection"
	AccountDisabled     AccountState = "disabled"
)

// State is the connector's own state of an order, the same for every marketplace (api/wyo.yaml, OrderState).
type State string

// The states of an order.
const (
	StateNew        State = "new"
	StateAssembling State = "assembling"
	StateInDelivery State = "in_delivery"
	StateReceived   State = "received"
	StateCancelled  State = "cancelled"
	StateUnknown    State = "unknown"
)

// Scheme says who packs an order (api/wyo.yaml, OrderScheme).
type Scheme string

// The schemes.
const (
	// SchemeFBS: the seller packs the order and hands it to the marketplace.
	SchemeFBS Scheme = "fbs"
	// SchemeFBO: the goods lie in the marketplace's own warehouse; the order is read-only.
	SchemeFBO Scheme = "fbo"
	// SchemeExpress: the seller packs the order and a courier takes it alone within hours; it is read and passed on as
	// an order of SchemeFBS.
	SchemeExpress Scheme = "express"
	// SchemeFBY: the marketplace's own warehouse as Яндекс Маркет names it; read-only as an order of SchemeFBO.
	SchemeFBY Scheme = "fby"
	// SchemeDBS (Plan 15): the seller packs the order and delivers it to the buyer itself, or through a delivery service it
	// chose; read as an order of SchemeFBS.
	SchemeDBS Scheme = "dbs"
	// SchemePickup (Plan 15): the seller packs the order and the buyer collects it from the seller's shop; read as an order
	// of SchemeFBS.
	SchemePickup Scheme = "pickup"
)

// Base is who packs an order of the scheme, the connector's own two schemes: every reading and the exchange go by it. A
// scheme of a marketplace's own name is shown by that name.
func (s Scheme) Base() Scheme {
	switch s {
	case SchemeExpress, SchemeDBS, SchemePickup:
		return SchemeFBS
	case SchemeFBY:
		return SchemeFBO
	case SchemeFBS, SchemeFBO:
	}

	return s
}

// Who cancelled an order.
const (
	CancelledBySeller      = "seller"
	CancelledByBuyer       = "buyer"
	CancelledByMarketplace = "marketplace"
)

// Status is an order's state in the connector's words, with the marketplace's own words beside it, as received.
type Status struct {
	State       State
	CancelledBy string
	Seller      string
	Marketplace string
}

// Line is one product of an order with its quantity: the marketplace's own number of the product, the seller's article,
// the name, the barcodes, the kind, the brand and the size when the marketplace gives them, and how many units (at least
// one). BuyerPrice («Цена для покупателя») and SellerPrice («Ваша цена») are the prices of one unit in kopecks, each nil
// when the reading does not give it, in the currency Currency (empty when no price is given).
type Line struct {
	ProductID string
	Article   string
	Name      string
	Barcodes  []string
	Kind      string
	Brand     string
	Size      string
	Quantity  int

	BuyerPrice  *int64
	SellerPrice *int64
	Currency    string
}

// Order is an order as an adapter gives it. It never carries anything about the buyer but the basket's number: no
// name, no phone, no address, no comment, no region. Lines are its products, at least one.
//
// ShipBy is the moment the marketplace says the order must be handed over by (zero when it gives none: the deadline is
// then the creation plus the account's hours). Parent is the number of the order the marketplace split this one from.
//
// Group, ItemID, Required and Optional are given by the list of new orders (orders.new) for the exchange with a
// fulfilment centre: the group of orders that may travel together (a text the engine only compares), the marketplace's
// own number of the goods' size, and the identifiers (Identifier*) the marketplace requires or accepts for the order.
type Order struct {
	Number          string
	Scheme          Scheme
	JoinKey         string
	Basket          string
	WarehouseNumber string
	WarehouseName   string
	Lines           []Line
	CreatedAt       time.Time
	ShipBy          time.Time
	Parent          string
	Status          Status
	Group           string
	ItemID          string
	Required        []string
	Optional        []string
	// Test marks an order the seller made in the marketplace's cabinet to try the connection: no buyer, no money, counted
	// in no total. ChangedAt is when the marketplace last changed the order, when it says (orders.changes).
	Test      bool
	ChangedAt time.Time
	// WarehouseText is the marketplace's own text of the order's warehouse when the warehouse cannot be told by number.
	WarehouseText string
	// Shop is the seller's own number of the shop the buyer collects the order from (SchemePickup), as the order names it;
	// empty for any other order. A warehouse learned from the order (Description.WarehousesFromOrders) keeps it.
	Shop string
}

// OrderStatus is the present state of one known order, and its deadline when the marketplace gives one (zero: unchanged).
type OrderStatus struct {
	Number string
	Status Status
	ShipBy time.Time
}

// FeedRow is one row of a marketplace's orders feed. JoinKey ties it to an order the seller packs; a row of the
// marketplace's own warehouse (Scheme FBO) that ties to none is an order of its own.
type FeedRow struct {
	JoinKey   string
	Scheme    Scheme
	Number    string
	Basket    string
	Warehouse string
	Lines     []Line
	CreatedAt time.Time
	Status    Status
}

// FeedPage is one reading of a feed: its rows and the mark to read on from. Done is true when the feed had nothing
// later than the mark; the mark then stays as it was, and the page may still hold rows of the mark's own moment, which an
// adapter asks again because the marketplace writes its moments coarser than its rows change. Every row is kept.
type FeedPage struct {
	Rows []FeedRow
	Mark string
	Done bool
}

// Warehouse is one of the seller's warehouses on a marketplace. SellerDelivers marks a warehouse whose orders the seller
// delivers to the buyer itself: they need the buyer's address, which the connector never keeps, so they are never read.
//
// LabelType is the kind of label the marketplace makes for the warehouse's orders (empty when it has one kind), and
// AutoAssembly says the marketplace assembles the warehouse's orders by itself.
type Warehouse struct {
	Number         string
	Name           string
	SellerDelivers bool
	LabelType      string
	AutoAssembly   bool
	// Express says a courier takes the warehouse's orders one by one within hours.
	Express bool
	// Group and GroupName are the number and the name of the marketplace's group of warehouses the warehouse belongs to: the
	// warehouses of one group sell from one shared stock. Shop is the number of the shop whose stock reading
	// reads the warehouse when it is in a group. All three are empty for a warehouse in no group.
	Group     string
	GroupName string
	Shop      string
}

// Shop is one shop of an account whose marketplace keeps several shops in one account: the marketplace's own number and
// name, its scheme in the marketplace's words, and whether the marketplace has switched its API off (its orders are not
// read). Inactive says the seller switched the shop off in the marketplace's cabinet, and Address is its address as the
// marketplace gives it (Plan 15: Мегамаркет's shops the buyers collect orders from).
type Shop struct {
	Number   string
	Name     string
	Scheme   string
	APIOff   bool
	Inactive bool
	Address  string
}

// KeyFacts is what a key says about itself: its type in the adapter's words, whether it is a test key, its end of life
// (zero when it names none), the seller profile it belongs to, the categories it opens and the ones it lacks that a
// part of the account needs, and whether it allows only reading.
type KeyFacts struct {
	Type              string
	Test              bool
	ExpiresAt         time.Time
	ProfileID         string
	Categories        []string
	MissingCategories []string
	ReadOnly          bool
}

// CheckedKey is a key that the marketplace accepted, with the seller's name it gave and, for a marketplace that keeps
// several shops in one account, the shops the key opens.
type CheckedKey struct {
	KeyFacts

	SellerName string
	Shops      []Shop
}
