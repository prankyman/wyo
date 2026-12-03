package yandex

import (
	"time"

	"github.com/prankyman/wyo/internal/clock"
)

// The states of a key that make Яндекс Маркет refuse every call, set by /__control/setup. An empty state is a key that works.
const (
	keyInvalid = "invalid"
	keyRevoked = "revoked"
)

var keyStates = []string{"", keyInvalid, keyRevoked}

// business is the cabinet of the key (Яндекс Маркет's «кабинет», which holds the shops).
type business struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// campaign is a shop (Яндекс Маркет's «кампания»). seq is its place in the list, which is what a page token remembers.
type campaign struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	PlacementType string `json:"placement_type"`
	APIOff        bool   `json:"api_off"`

	seq int
}

// warehouseModel is one model a warehouse works in, and the shop it serves.
type warehouseModel struct {
	PlacementType string `json:"placement_type"`
	CampaignID    int64  `json:"campaign_id"`
}

// warehouse is a warehouse of the cabinet. A warehouse in a group of warehouses (GroupID) is not in the list of getPartnerWarehouses
// (YMC section 6: «не возвращает группы складов») but in the list of getPagedWarehouses, which names its shop (CampaignID).
// A warehouse of no group is in the paged list only when InPagedList says so, because the documents do not say whether
// getPagedWarehouses lists it; its shop is then the shop of its first model.
type warehouse struct {
	ID     int64            `json:"id"`
	Name   string           `json:"name"`
	Models []warehouseModel `json:"models"`

	CampaignID  int64  `json:"campaign_id"`
	GroupID     int64  `json:"group_id"`
	GroupName   string `json:"group_name"`
	Express     bool   `json:"express"`
	InPagedList bool   `json:"in_paged_list"`

	seq int
}

// shop is the shop the paged list gives the warehouse: its own, or its first model's.
func (w warehouse) shop() int64 {
	if w.CampaignID > 0 {
		return w.CampaignID
	}

	for _, m := range w.Models {
		if m.CampaignID > 0 {
			return m.CampaignID
		}
	}

	return 0
}

// offer is a product of the catalogue (Яндекс Маркет's «предложение»): its article, name, barcodes and the card's number
// (marketSku, none when 0), and whether it is in the archive.
type offer struct {
	OfferID   string   `json:"offer_id"`
	Name      string   `json:"name"`
	Barcodes  []string `json:"barcodes"`
	MarketSku int64    `json:"market_sku"`
	Archived  bool     `json:"archived"`

	seq int
}

// orderItem is a line of an order.
type orderItem struct {
	OfferID               string   `json:"offer_id"`
	OfferName             string   `json:"offer_name"`
	Count                 int      `json:"count"`
	RequiredInstanceTypes []string `json:"required_instance_types"`
}

// order is an order of the key. seq is its place in the order the orders came, which is what a page token remembers. The moments
// are kept in UTC; the answers write them in Moscow time.
type order struct {
	seq         int
	id          int64
	campaignID  int64
	program     string
	fake        bool
	status      string
	substatus   string
	created     time.Time
	updated     time.Time
	items       []orderItem
	warehouseID string

	// The shipment: empty date means the order has none.
	shipmentDate string
	shipmentTime string
	shipmentID   int64

	// What the writing methods keep (writing.go): the boxes of the last layout, the verdict a test chose for the marking codes
	// (verdict.go) and how many times the verdicts were read, and the courier code the order expects (courier.go).
	boxes        []placedBox
	verdict      verdictChoice
	verdictReads int
	eac          *eacCheck

	// sale is what the order's delivery made of it for the stats (sales.go); nil until a test delivers the order.
	sale *sale
}

// notifier is where the fake sends its notifications, and what a test commanded for the next ones.
type notifier struct {
	address       string
	loseNext      int
	duplicateNext int
	nextChat      int64
}

// state is everything one key (one Api-Key) has at the fake.
type state struct {
	now func() time.Time

	// ready is true once a setup has been made: a key without one is not known and every call of it is refused as invalid.
	ready      bool
	keyState   string
	business   business
	scopes     []string
	tokenName  string
	campaigns  []*campaign
	warehouses []warehouse
	offers     []offer
	orders     []*order

	// sellerStock, ownStock and fulfilment are the stock the control calls of stock.go set: the numbers of the seller's warehouses
	// (a group of warehouses shares one), the numbers of Яндекс Маркет's own warehouses at each shop of FBY, and the names of
	// those warehouses.
	sellerStock map[sellerKey]stockKinds
	ownStock    []*ownStockRow
	fulfilment  []fulfilmentWarehouse

	// offerAt finds an offer's place in offers by its article (offerOf) and ownAt a row of ownStock by its place (ownRowOf), so that a
	// catalogue of 10 000 offers is not searched through for each of them. offerAt is checked at each use and made again when it is
	// stale; ownAt is made again (set to nil) wherever a row leaves ownStock.
	offerAt map[string]int
	ownAt   map[ownKey]*ownStockRow

	nextSeq   int
	shipments map[string]int64
	nextShip  int64
	nextBox   int64

	// firstMile are the daily shipments a test made (shipments.go), in the order they were made.
	firstMile []*shipment
	windows   map[string]*window
	notify    notifier

	// returns are the returns and refusals before receipt a test made (returns.go), in the order they were made, and statsWindow is
	// the longest period in days the stats and the returns answer, 0 for no limit (the control call sales/window).
	returns     []*returnRecord
	nextReturn  int64
	statsWindow int

	// money is what the key keeps of the services report (money.go).
	money moneyState

	// stats is what the key keeps of the statistics reports of the advertising (advertising.go).
	stats statsState

	// supplies are the requests for a supply, a withdrawal or a disposal the control calls of supplies_control.go made, in the order
	// they were made (Plan 14).
	supplies   []*supplyRequest
	nextSupply int
}

// The numbering of what the fake numbers itself. The first order of a key is 1000000001, and the first shipment 4000001.
const (
	orderNumberBase    = 1_000_000_000
	shipmentNumberBase = 4_000_000
	chatNumberBase     = 9_000_000
	// boxNumberBase is where the numbers of the boxes begin: the fake numbers each box a layout makes.
	boxNumberBase = 8_000_000
	// returnNumberBase is where the numbers of the returns begin: the fake numbers each return itself.
	returnNumberBase = 6_000_000
)

// newState is the state of a key nobody has set up: every call of it is refused as invalid until a setup is made. What a setup
// leaves out stays as it is here: the key may call everything (ALL_METHODS) and its cabinet is 1000001, with no shops,
// warehouses, offers or orders.
func newState(c clock.Clock) *state {
	return &state{
		now:         func() time.Time { return c.Now().UTC() },
		business:    business{ID: 1_000_001, Name: "Test business"},
		scopes:      []string{"ALL_METHODS"},
		tokenName:   "Test token",
		shipments:   map[string]int64{},
		sellerStock: map[sellerKey]stockKinds{},
		windows:     map[string]*window{},
		notify:      notifier{nextChat: chatNumberBase},
	}
}

func (st *state) newSeq() int {
	st.nextSeq++

	return st.nextSeq
}

func (st *state) campaignOf(id int64) *campaign {
	for _, c := range st.campaigns {
		if c.ID == id {
			return c
		}
	}

	return nil
}

func (st *state) orderOf(id int64) *order {
	for _, o := range st.orders {
		if o.id == id {
			return o
		}
	}

	return nil
}

// shipmentFor is the number of the shipment of a warehouse and a day. Яндекс Маркет makes one shipment per warehouse and day
// (YMC section 11), so two orders of one warehouse and day share a number. The fake numbers them itself, and a day with no
// warehouse named is one shipment of its own (the fake's choice, not Яндекс Маркет's).
func (st *state) shipmentFor(warehouseID, date string) int64 {
	key := warehouseID + "|" + date

	if id, found := st.shipments[key]; found {
		return id
	}

	st.nextShip++
	st.shipments[key] = shipmentNumberBase + st.nextShip

	return st.shipments[key]
}
