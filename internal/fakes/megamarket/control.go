package megamarket

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
)

// The control calls of this fake, besides the ones of fakekit (health, reset, calls, faults). Each takes a POST with a JSON body,
// refuses a field it does not know, and answers {"status": "ok"} or 400 with the reason. The token is the Authorization header, as
// fakekit.Control sends it.
//
//	POST /__control/setup             makes the token known (until a setup is made, every call of it is refused as unauthorized) and
//	                                  replaces the parts it names: cards [{offerId, goodsId, name, brand, barcodes, status (ACTIVE when
//	                                  left out)}], shops [{id (the seller's own), caption, address, timezone, isActive}], shopsClosed
//	                                  (true: store/find answers 403), stockRefused [location, ...] (each answers 403 at stock/get;
//	                                  a location is a text or a number), getLimit (the most shipments one order/get may name; 0 is no
//	                                  limit), searchDepthDays (how many days back dateFrom of order/search may reach, older is refused
//	                                  with 400; 0 is no limit)
//	POST /__control/shipments         (answers shipmentId) a new shipment, numbered by the fake: serviceScheme
//	                                  (DELIVERY_BY_MERCHANT, COLLECT_BY_CUSTOMER or DELIVERY_BY_GOODS), deliveryOperator ("" or CDEK),
//	                                  status (NEW when left out), creationDate (the clock's now when left out), location {locationId
//	                                  (Мегамаркет's number), name, address, externalId (the seller's own id)}, confirmedTimeLimit,
//	                                  packingTimeLimit, shippingTimeLimit, deliveryDate, deliveryDateFrom, deliveryDateTo,
//	                                  reserveExpirationDate (each optional, RFC 3339), items [{offerId, goodsId, name,
//	                                  isDigitalMarkRequired, price, finalPrice (the price when left out), status (the shipment's when
//	                                  left out), statusDate (RFC 3339; the shipment's making when left out), discounts
//	                                  [{discountType, discountDescription, discountAmount}], priceAdjustments [{priceAdjustmentType,
//	                                  priceAdjustmentDescription, priceAdjustmentAmount}]}] (one lot of quantity 1 each),
//	                                  deliveryPrice (when above 0, one more lot «Доставка» with isDelivery true)
//	POST /__control/shipments/status  shipmentId, status, itemIndex: with itemIndex, that lot's own status; without, the shipment's,
//	                                  and its statusDate moves to the clock's now
//	POST /__control/stock             locationId (a text or a number), offerId, remainQuantity, sourceQuantity: sets one product's
//	                                  numbers at one location, and makes the location known
func (s *Server) controlRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/__control/setup", fakekit.ControlCall(s.kit, (*state).setUp))
	mux.HandleFunc("/__control/shipments", fakekit.ControlCall(s.kit, (*state).addShipment))
	mux.HandleFunc("/__control/shipments/status", fakekit.ControlCall(s.kit, (*state).setShipmentStatus))
	mux.HandleFunc("/__control/stock", fakekit.ControlCall(s.kit, (*state).setStock))
	mux.HandleFunc("/__control/financial-report", fakekit.ControlCall(s.kit, reportFile))
	s.advertisingControlRoutes(mux)
	mux.HandleFunc("/__control/", func(w http.ResponseWriter, _ *http.Request) {
		fakekit.ControlError(w, http.StatusNotFound, "no such control call")
	})
}

type setupRequest struct {
	Cards        *[]cardSetup   `json:"cards"`
	Shops        *[]shopSetup   `json:"shops"`
	ShopsClosed  *bool          `json:"shopsClosed"`
	StockRefused *[]locationRef `json:"stockRefused"`
	GetLimit     *int           `json:"getLimit"`

	SearchDepthDays *int `json:"searchDepthDays"`
}

type cardSetup struct {
	OfferID  string      `json:"offerId"`
	GoodsID  json.Number `json:"goodsId"`
	Name     string      `json:"name"`
	Brand    string      `json:"brand"`
	Barcodes []string    `json:"barcodes"`
	Status   string      `json:"status"`
}

type shopSetup struct {
	ID       string `json:"id"`
	Caption  string `json:"caption"`
	Address  string `json:"address"`
	Timezone string `json:"timezone"`
	IsActive bool   `json:"isActive"`
}

// setUp checks the whole setup before it changes anything, so that a setup that is refused changes nothing.
func (st *state) setUp(in setupRequest) (any, error) {
	var (
		cards []card
		err   error
	)

	if in.Cards != nil {
		if cards, err = st.cardsOf(*in.Cards); err != nil {
			return nil, err
		}
	}

	if in.Shops != nil {
		if err := checkShops(*in.Shops); err != nil {
			return nil, err
		}
	}

	if in.StockRefused != nil && slices.Contains(*in.StockRefused, "") {
		return nil, errors.New("stockRefused cannot hold an empty location")
	}

	if in.GetLimit != nil && *in.GetLimit < 0 {
		return nil, errors.New("getLimit cannot be negative")
	}

	if in.SearchDepthDays != nil && *in.SearchDepthDays < 0 {
		return nil, errors.New("searchDepthDays cannot be negative")
	}

	st.ready = true

	if in.Cards != nil {
		st.cards = cards
	}

	if in.Shops != nil {
		st.shops = shopsOf(*in.Shops)
	}

	if in.ShopsClosed != nil {
		st.shopsClosed = *in.ShopsClosed
	}

	if in.StockRefused != nil {
		st.stockRefused = st.stockRefused[:0]
		for _, ref := range *in.StockRefused {
			st.stockRefused = append(st.stockRefused, string(ref))
		}
	}

	if in.GetLimit != nil {
		st.getLimit = *in.GetLimit
	}

	if in.SearchDepthDays != nil {
		st.searchDepth = *in.SearchDepthDays
	}

	return nil, nil
}

func (st *state) cardsOf(in []cardSetup) ([]card, error) {
	out := make([]card, 0, len(in))
	seenOffer, seenGoods := map[string]bool{}, map[int64]bool{}

	for _, c := range in {
		goods, err := c.GoodsID.Int64()

		switch {
		case c.OfferID == "":
			return nil, errors.New("a card needs an offerId")
		case err != nil || goods < 1:
			return nil, fmt.Errorf("the card %s needs a goodsId, a whole number above 0", c.OfferID)
		case seenOffer[c.OfferID]:
			return nil, fmt.Errorf("the offerId %s is used twice", c.OfferID)
		case seenGoods[goods]:
			return nil, fmt.Errorf("the goodsId %d is used twice", goods)
		}

		seenOffer[c.OfferID], seenGoods[goods] = true, true

		status := strings.ToUpper(strings.TrimSpace(c.Status))
		if status == "" {
			status = "ACTIVE"
		}

		out = append(out, card{
			offerID: c.OfferID, goodsID: goods, name: c.Name, brand: c.Brand, barcodes: slices.Clone(c.Barcodes),
			status: status, created: st.clock.Now(),
		})
	}

	return out, nil
}

func checkShops(in []shopSetup) error {
	seen := map[string]bool{}

	for _, s := range in {
		switch {
		case s.ID == "":
			return errors.New("a shop needs an id")
		case seen[s.ID]:
			return fmt.Errorf("the shop id %s is used twice", s.ID)
		}

		seen[s.ID] = true
	}

	return nil
}

func shopsOf(in []shopSetup) []shop {
	out := make([]shop, len(in))
	for i, s := range in {
		out[i] = shop{id: s.ID, caption: s.Caption, address: s.Address, timezone: s.Timezone, active: s.IsActive}
	}

	return out
}

type shipmentRequest struct {
	ServiceScheme    string `json:"serviceScheme"`
	DeliveryOperator string `json:"deliveryOperator"`
	Status           string `json:"status"`
	CreationDate     string `json:"creationDate"`
	Location         struct {
		LocationID int    `json:"locationId"`
		Name       string `json:"name"`
		Address    string `json:"address"`
		ExternalID string `json:"externalId"`
	} `json:"location"`
	ConfirmedTimeLimit    string       `json:"confirmedTimeLimit"`
	PackingTimeLimit      string       `json:"packingTimeLimit"`
	ShippingTimeLimit     string       `json:"shippingTimeLimit"`
	DeliveryDate          string       `json:"deliveryDate"`
	DeliveryDateFrom      string       `json:"deliveryDateFrom"`
	DeliveryDateTo        string       `json:"deliveryDateTo"`
	ReserveExpirationDate string       `json:"reserveExpirationDate"`
	Items                 []lotRequest `json:"items"`
	DeliveryPrice         int          `json:"deliveryPrice"`
}

// lotRequest is one lot of a shipment a control call makes.
type lotRequest struct {
	OfferID               string      `json:"offerId"`
	GoodsID               json.Number `json:"goodsId"`
	Name                  string      `json:"name"`
	IsDigitalMarkRequired bool        `json:"isDigitalMarkRequired"`
	Price                 int         `json:"price"`
	FinalPrice            *int        `json:"finalPrice"`
	Status                string      `json:"status"`
	StatusDate            string      `json:"statusDate"`

	Discounts        []discountRequest   `json:"discounts"`
	PriceAdjustments []adjustmentRequest `json:"priceAdjustments"`
}

// discountRequest is one loyalty of a lot (discounts of the DBS file), adjustmentRequest one discount of the seller's own
// (priceAdjustments), each under the names of the description file.
type discountRequest struct {
	Type        string `json:"discountType"`
	Description string `json:"discountDescription"`
	Amount      int    `json:"discountAmount"`
}

type adjustmentRequest struct {
	Type        string `json:"priceAdjustmentType"`
	Description string `json:"priceAdjustmentDescription"`
	Amount      int    `json:"priceAdjustmentAmount"`
}

type shipmentNumber struct {
	ShipmentID string `json:"shipmentId"`
}

// addShipment makes a shipment and numbers it: the numbers are ten digits, from 1000000001, so that sorting them as text sorts them
// as numbers.
func (st *state) addShipment(in shipmentRequest) (any, error) {
	now := st.clock.Now()

	s := &shipment{
		id: strconv.Itoa(1_000_000_000 + len(st.shipments) + 1), scheme: in.ServiceScheme, operator: in.DeliveryOperator,
		status: in.Status, statusAt: now, created: now,
		location: location{number: in.Location.LocationID, externalID: in.Location.ExternalID, name: in.Location.Name, address: in.Location.Address},
	}

	if s.status == "" {
		s.status = statusNew
	}

	if err := s.check(in); err != nil {
		return nil, err
	}

	for _, field := range []struct {
		name string
		text string
		into *time.Time
	}{
		{"creationDate", in.CreationDate, &s.created},
		{"confirmedTimeLimit", in.ConfirmedTimeLimit, &s.confirmedLimit},
		{"packingTimeLimit", in.PackingTimeLimit, &s.packingLimit},
		{"shippingTimeLimit", in.ShippingTimeLimit, &s.shippingLimit},
		{"deliveryDate", in.DeliveryDate, &s.deliveryDate},
		{"deliveryDateFrom", in.DeliveryDateFrom, &s.deliveryFrom},
		{"deliveryDateTo", in.DeliveryDateTo, &s.deliveryTo},
		{"reserveExpirationDate", in.ReserveExpirationDate, &s.reserveUntil},
	} {
		if field.text == "" {
			continue
		}

		moment, err := time.Parse(time.RFC3339, field.text)
		if err != nil {
			return nil, fmt.Errorf("%s %q is not a date in RFC 3339", field.name, field.text)
		}

		*field.into = moment
	}

	for _, item := range in.Items {
		goods, _ := item.GoodsID.Int64()

		l := &lot{
			index: strconv.Itoa(len(s.lots) + 1), offerID: item.OfferID, goodsID: goods, name: item.Name,
			markRequired: item.IsDigitalMarkRequired, price: item.Price, finalPrice: item.Price, status: cmpOr(item.Status, s.status),
			statusAt: now,
		}

		if item.FinalPrice != nil {
			l.finalPrice = *item.FinalPrice
		}

		if item.StatusDate != "" {
			l.statusAt, _ = time.Parse(time.RFC3339, item.StatusDate) // check has read it already
		}

		for _, d := range item.Discounts {
			l.discounts = append(l.discounts, reduction{kind: d.Type, description: d.Description, amount: d.Amount})
		}

		for _, a := range item.PriceAdjustments {
			l.adjustments = append(l.adjustments, reduction{kind: a.Type, description: a.Description, amount: a.Amount})
		}

		s.lots = append(s.lots, l)
	}

	if in.DeliveryPrice > 0 {
		s.lots = append(s.lots, &lot{
			index: strconv.Itoa(len(s.lots) + 1), name: "Доставка", price: in.DeliveryPrice, finalPrice: in.DeliveryPrice,
			status: s.status, statusAt: now, delivery: true,
		})
	}

	st.learn(s.location)
	st.shipments = append(st.shipments, s)

	return shipmentNumber{ShipmentID: s.id}, nil
}

// check refuses a request that cannot make a shipment.
func (s *shipment) check(in shipmentRequest) error {
	switch {
	case !slices.Contains(serviceSchemes, in.ServiceScheme):
		return fmt.Errorf("serviceScheme must be one of %s", strings.Join(serviceSchemes, ", "))
	case in.DeliveryOperator != "" && in.DeliveryOperator != operatorCDEK:
		return fmt.Errorf("deliveryOperator must be empty or %s", operatorCDEK)
	case !slices.Contains(shipmentStatuses, s.status):
		return fmt.Errorf("status must be one of %s", strings.Join(shipmentStatuses, ", "))
	case in.Location.LocationID < 0 || (in.Location.LocationID == 0 && in.Location.ExternalID == ""):
		return errors.New("location needs a locationId or an externalId")
	case len(in.Items) == 0:
		return errors.New("a shipment needs at least one lot in items")
	case in.DeliveryPrice < 0:
		return errors.New("deliveryPrice cannot be negative")
	}

	for _, item := range in.Items {
		if err := item.check(); err != nil {
			return err
		}
	}

	return nil
}

// check refuses a lot that cannot be made.
func (item lotRequest) check() error {
	switch {
	case item.OfferID == "":
		return errors.New("every lot needs an offerId")
	case item.Price < 0:
		return fmt.Errorf("the price of %s cannot be negative", item.OfferID)
	case item.FinalPrice != nil && *item.FinalPrice < 0:
		return fmt.Errorf("the final price of %s cannot be negative", item.OfferID)
	}

	if item.StatusDate != "" {
		if _, err := time.Parse(time.RFC3339, item.StatusDate); err != nil {
			return fmt.Errorf("statusDate %q of %s is not a date in RFC 3339", item.StatusDate, item.OfferID)
		}
	}

	for _, d := range item.Discounts {
		if d.Amount < 0 {
			return fmt.Errorf("a discount of %s cannot be negative", item.OfferID)
		}
	}

	for _, a := range item.PriceAdjustments {
		if a.Amount < 0 {
			return fmt.Errorf("a priceAdjustment of %s cannot be negative", item.OfferID)
		}
	}

	return nil
}

func cmpOr(value, fallback string) string {
	if value == "" {
		return fallback
	}

	return value
}

type shipmentStatusRequest struct {
	ShipmentID string `json:"shipmentId"`
	Status     string `json:"status"`
	ItemIndex  string `json:"itemIndex"`
}

// setShipmentStatus sets the status of one lot (itemIndex given) or of the whole shipment, and moves the date of the status to now.
// The lots are not changed by a status of the shipment: a test says what each lot's status is.
func (st *state) setShipmentStatus(in shipmentStatusRequest) (any, error) {
	s := st.shipment(in.ShipmentID)

	switch {
	case s == nil:
		return nil, fmt.Errorf("no shipment %q", in.ShipmentID)
	case in.Status == "":
		return nil, errors.New("status is required")
	}

	if in.ItemIndex != "" {
		for _, l := range s.lots {
			if l.index == in.ItemIndex {
				l.status, l.statusAt = in.Status, st.clock.Now()

				return nil, nil
			}
		}

		return nil, fmt.Errorf("shipment %s has no lot %q", s.id, in.ItemIndex)
	}

	if !slices.Contains(shipmentStatuses, in.Status) {
		return nil, fmt.Errorf("status must be one of %s", strings.Join(shipmentStatuses, ", "))
	}

	s.status, s.statusAt = in.Status, st.clock.Now()

	return nil, nil
}

type stockSetRequest struct {
	LocationID     locationRef `json:"locationId"`
	OfferID        string      `json:"offerId"`
	RemainQuantity int         `json:"remainQuantity"`
	SourceQuantity int         `json:"sourceQuantity"`
}

// setStock sets one product's numbers at one location and makes the location known.
func (st *state) setStock(in stockSetRequest) (any, error) {
	switch {
	case in.LocationID == "":
		return nil, errors.New("locationId is required")
	case in.OfferID == "":
		return nil, errors.New("offerId is required")
	case in.RemainQuantity < 0 || in.SourceQuantity < 0:
		return nil, errors.New("the quantities cannot be negative")
	}

	name := st.name(string(in.LocationID))

	if _, ok := st.locations[name]; !ok {
		st.locations[name] = map[string]stockRow{}
	}

	st.locations[name][in.OfferID] = stockRow{remain: in.RemainQuantity, source: in.SourceQuantity}

	return nil, nil
}
