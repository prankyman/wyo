package megamarket

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
)

// moscow is the zone every date is written in: Мегамаркет's examples carry the offset +03:00.
var moscow = time.FixedZone("MSK", 3*60*60)

// stamp writes a moment as Мегамаркет's examples do, with the offset +03:00; a moment not given is written as an empty text,
// which is what the description file's required text fields hold when there is nothing to say.
func stamp(t time.Time) string {
	if t.IsZero() {
		return ""
	}

	return t.In(moscow).Format("2006-01-02T15:04:05-07:00")
}

// state is everything the fake keeps for one token.
type state struct {
	clock clock.Clock
	ready bool

	cards        []card
	shops        []shop
	shopsClosed  bool
	stockRefused []string
	getLimit     int

	// searchDepth is how many days back a window of order/search may start: 0 is no limit. Мегамаркет's own limit is not documented
	// (the research's gap J5), so a refusal of an old window is the fake's choice, not Мегамаркет's.
	searchDepth int

	shipments []*shipment

	// locations are the warehouses and shops whose stock the fake answers, each by its name (the seller's own id when it has one,
	// else Мегамаркет's number) and the rows of its stock by article. aliases lead the other spelling of a location to its name.
	locations map[string]map[string]stockRow
	aliases   map[string]string

	budget fakekit.Bucket

	// advertising is the state of the advertising report's methods (advertising.go).
	advertising advertisingState
}

func newState(c clock.Clock) *state {
	return &state{clock: c, locations: map[string]map[string]stockRow{}, aliases: map[string]string{}}
}

// card is one product card of the catalogue. goodsID is Мегамаркет's number of the card; created is when setup made it.
type card struct {
	offerID  string
	goodsID  int64
	name     string
	brand    string
	barcodes []string
	status   string
	created  time.Time
}

// shop is one shop of the C&C file's store/find.
type shop struct {
	id       string
	caption  string
	address  string
	timezone string
	active   bool
}

// stockRow is one product's numbers at one location.
type stockRow struct {
	remain int
	source int
}

// The statuses of a shipment, and the three schemes (serviceScheme) and the operator the fake knows. The statuses are those of
// the DBS file's order/search (statuses) and order/get; a lot's own status is free text, because the documents list none (the
// research's gap J8).
const (
	statusNew = "NEW"

	schemeDelivery = "DELIVERY_BY_MERCHANT"
	schemeCollect  = "COLLECT_BY_CUSTOMER"
	schemeGoods    = "DELIVERY_BY_GOODS"

	operatorCDEK = "CDEK"
)

var (
	shipmentStatuses = []string{statusNew, "CONFIRMED", "PACKED", "PACKING_EXPIRED", "SHIPPED", "DELIVERED", "MERCHANT_CANCELED", "CUSTOMER_CANCELED"}
	serviceSchemes   = []string{schemeDelivery, schemeCollect, schemeGoods}
)

// shipment is one shipment (отправление) of order/search and order/get.
type shipment struct {
	id       string
	scheme   string
	operator string
	status   string
	statusAt time.Time
	created  time.Time

	location location

	confirmedLimit time.Time
	packingLimit   time.Time
	shippingLimit  time.Time
	deliveryDate   time.Time
	deliveryFrom   time.Time
	deliveryTo     time.Time
	reserveUntil   time.Time

	lots []*lot
}

// location is the shippingPointInfo of a shipment: Мегамаркет's number of the location, the seller's own id of it, its name and
// address.
type location struct {
	number     int
	externalID string
	name       string
	address    string
}

// lot is one unit of a shipment (лот): a product, or the delivery.
type lot struct {
	index        string
	offerID      string
	goodsID      int64
	name         string
	markRequired bool
	price        int
	finalPrice   int
	status       string
	statusAt     time.Time
	delivery     bool

	discounts   []reduction
	adjustments []reduction
}

// reduction is one line of a lot's discounts (the loyalty the buyer used, from Мегамаркет) or priceAdjustments (the seller's own
// discount from its advertising cabinet): the kind, the words and the amount in roubles, as the description file writes them.
type reduction struct {
	kind        string
	description string
	amount      int
}

// locationRef is a location as a request or a control call writes it: the Assortment file calls the seller's id of a warehouse
// «locationId» and makes it a text, and the orders call Мегамаркет's own number «locationId» and make it an integer. The fake
// reads either, a text or a number, as the text.
type locationRef string

func (l *locationRef) UnmarshalJSON(raw []byte) error {
	var text string
	if json.Unmarshal(raw, &text) == nil {
		*l = locationRef(strings.TrimSpace(text))

		return nil
	}

	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()

	var number json.Number
	if err := decoder.Decode(&number); err != nil {
		return err
	}

	*l = locationRef(number.String())

	return nil
}

// name is the canonical name of a location: the one the fake keeps its stock under. A location a shipment named by both numbers is
// one location, whichever of them is asked for.
func (st *state) name(ref string) string {
	if canonical, ok := st.aliases[ref]; ok {
		return canonical
	}

	return ref
}

// learn makes the location of a shipment known: its seller's id is its name when it has one, and Мегамаркет's number leads to it.
func (st *state) learn(l location) {
	name := l.externalID
	if name == "" {
		name = strconv.Itoa(l.number)
	}

	if _, ok := st.locations[name]; !ok {
		st.locations[name] = map[string]stockRow{}
	}

	if l.externalID != "" && l.number > 0 {
		st.aliases[strconv.Itoa(l.number)] = name
	}
}

// refused says whether setup refused the stock of the location, by whichever of its spellings the refusal was written.
func (st *state) refused(ref string) bool {
	name := st.name(ref)

	for _, listed := range st.stockRefused {
		if st.name(listed) == name {
			return true
		}
	}

	return false
}
