package megamarket

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/megamarket/mmapi/orders"
)

const (
	// searchPage is the most shipment numbers one order/search page gives: «не больше 100» (MMC B2).
	searchPage = 100
	// getPart is how many shipments one order/get names. The largest number is not written (MMC J6): the adapter's cautious
	// choice.
	getPart = 50
	// firstWindow is how far back a reading with no moment of its own asks: Мегамаркет's own default, «все отправления за
	// последние 30 дней» (MMC B2).
	firstWindow = 30 * 24 * time.Hour
)

// The schemes order/search is asked for (processSchemes, MMC B1): the orders the seller delivers itself and the orders buyers
// collect from its shops.
var searchedSchemes = []string{"DBS", "CC"}

// The serviceScheme of a shipment (MMC B1, B9, S2): the one the scheme of the wyo order comes from.
const (
	serviceDelivery = "DELIVERY_BY_MERCHANT"
	serviceCollect  = "COLLECT_BY_CUSTOMER"
)

// codeSchemeDropped is the code of the journal's note of a shipment whose serviceScheme the connector does not read
// (DELIVERY_BY_GOODS among them, the scheme Мегамаркет no longer runs; whether the search lets one through is MMC J5).
const codeSchemeDropped = "scheme_dropped"

// The lot statuses that cancel a unit (MMC B5; a lot's own statuses are not listed, J8: any other word keeps the unit).
const (
	statusMerchantCanceled = "MERCHANT_CANCELED"
	statusCustomerCanceled = "CUSTOMER_CANCELED"
)

// text is a value Мегамаркет writes as a string in one answer and as a number in another (a location's number, a product's).
type text string

// UnmarshalJSON reads a string, a number or null.
func (t *text) UnmarshalJSON(raw []byte) error {
	*t = text(codeText(raw))
	if string(bytes.TrimSpace(raw)) == "null" {
		*t = ""
	}

	return nil
}

// shipment is the part of order/get's shipment the adapter reads (MMC B3, B4, B9, B10). It has no field of the buyer:
// customerFullName, customerAddress, customer and access are never read, so nothing about the buyer goes past this edge.
type shipment struct {
	ShipmentID            text   `json:"shipmentId"`
	Status                string `json:"status"`
	StatusDate            string `json:"statusDate"`
	CreationDate          string `json:"creationDate"`
	ServiceScheme         string `json:"serviceScheme"`
	ConfirmedTimeLimit    string `json:"confirmedTimeLimit"`
	PackingTimeLimit      string `json:"packingTimeLimit"`
	DeliveryDate          string `json:"deliveryDate"`
	DeliveryDateTo        string `json:"deliveryDateTo"`
	ReserveExpirationDate string `json:"reserveExpirationDate"`
	ShippingPoint         text   `json:"shippingPoint"`
	ShippingPointInfo     struct {
		Name       string `json:"name"`
		LocationID text   `json:"locationId"`
		ExternalID text   `json:"externalId"`
	} `json:"shippingPointInfo"`
	Items []lot `json:"items"`
}

// lot is one unit of a shipment: «В поле quantity всегда указывается единица. Количество лотов передается по факту
// количеством элементов items» (MMC B4).
//
// The prices are read as the text Мегамаркет wrote and turned into kopecks by adapterkit.Kopecks, never through a floating-point
// number: price is «Цена лота без учета лояльности» and finalPrice «Цена лота с учетом лояльности» (MMC B4), roubles by the
// inference of MMC J7. discounts are the loyalty the buyer used, from Мегамаркет, and priceAdjustments the seller's own discounts
// of its advertising cabinet.
type lot struct {
	Status     string `json:"status"`
	StatusDate string `json:"statusDate"`
	OfferID    string `json:"offerId"`
	GoodsID    text   `json:"goodsId"`
	Price      text   `json:"price"`
	FinalPrice text   `json:"finalPrice"`
	Discounts  []struct {
		Type        string `json:"discountType"`
		Description string `json:"discountDescription"`
		Amount      text   `json:"discountAmount"`
	} `json:"discounts"`
	PriceAdjustments []struct {
		Type        string `json:"priceAdjustmentType"`
		Description string `json:"priceAdjustmentDescription"`
		Amount      text   `json:"priceAdjustmentAmount"`
	} `json:"priceAdjustments"`
	GoodsData struct {
		Name                  string `json:"name"`
		IsDelivery            bool   `json:"isDelivery"`
		IsDigitalMarkRequired bool   `json:"isDigitalMarkRequired"`
	} `json:"goodsData"`
}

// cancelled says the lot's unit was cancelled, by the seller or by the buyer: it is no unit of the order and no sale.
func (l lot) cancelled() bool {
	return l.Status == statusMerchantCanceled || l.Status == statusCustomerCanceled
}

// kopecks is an amount of roubles as Мегамаркет wrote it, in whole kopecks; nil when it is not written or not an exact amount.
func (t text) kopecks() *int64 {
	k, err := adapterkit.Kopecks(string(t))
	if err != nil {
		return nil
	}

	return &k
}

// sum adds the amounts of the lots, each read by amountOf; nil when there is no lot or one of the amounts cannot be read, because
// half a sum is a wrong one.
func sum(lots []lot, amountOf func(lot) text) *int64 {
	if len(lots) == 0 {
		return nil
	}

	var total int64

	for _, l := range lots {
		k := amountOf(l).kopecks()
		if k == nil {
			return nil
		}

		total += *k
	}

	return &total
}

// priceOf is the lot's price without the loyalty, for sum.
func priceOf(l lot) text { return l.Price }

// finalPriceOf is the lot's price with the loyalty, what the buyer paid, for sum.
func finalPriceOf(l lot) text { return l.FinalPrice }

// gotShipments is order/get's answer as the adapter reads it.
type gotShipments struct {
	Success *int `json:"success"`
	Data    struct {
		Shipments []shipment `json:"shipments"`
	} `json:"data"`
}

// NewOrders implements marketplace.NewOrderReader: the shipments made in the last 30 days. The engine reads the adapter by
// NewOrdersSince.
func (a *Adapter) NewOrders(ctx context.Context, conn marketplace.Conn) ([]marketplace.Order, error) {
	return a.NewOrdersSince(ctx, conn, a.opts.Clock.Now().Add(-firstWindow))
}

// NewOrdersSince implements marketplace.NewOrderSinceReader: order/search for the shipments of DBS and C&C made from since to
// now, page by page, then order/get for them, getPart at a time. A shipment of a scheme the connector does not read is left out,
// with a note in the journal for each word.
func (a *Adapter) NewOrdersSince(ctx context.Context, conn marketplace.Conn, since time.Time) ([]marketplace.Order, error) {
	client, err := a.ordersClient(conn)
	if err != nil {
		return nil, err
	}

	numbers, err := search(ctx, client, since, a.opts.Clock.Now())
	if err != nil {
		return nil, err
	}

	shipments, err := get(ctx, client, numbers)
	if err != nil {
		return nil, err
	}

	list := make([]marketplace.Order, 0, len(shipments))
	dropped := map[string]bool{}

	for _, s := range shipments {
		o, ok := orderOf(s)
		if !ok {
			if !dropped[s.ServiceScheme] {
				dropped[s.ServiceScheme] = true
				conn.Noted(ctx, http.MethodPost, pathGet, codeSchemeDropped, adapterkit.Cut(s.ServiceScheme))
			}

			continue
		}

		list = append(list, o)
	}

	return list, nil
}

// search is every shipment number order/search gives for the two schemes made from since to until, only those of the statuses when
// any are named: pages of searchPage by offset until a shorter page. The dates carry their offset; Мегамаркет reads a date without one as UTC (MMC B2).
func search(ctx context.Context, client *orders.ClientWithResponses, since, until time.Time, statuses ...string) ([]string, error) {
	var (
		numbers []string
		seen    = map[string]bool{}
	)

	for offset := 0; ; offset += searchPage {
		var body orders.OrderSearchRequest

		from, to, count, at := since.Format(time.RFC3339), until.Format(time.RFC3339), searchPage, offset
		body.Data.DateFrom, body.Data.DateTo, body.Data.Count, body.Data.Offset = &from, &to, &count, &at
		body.Data.ProcessSchemes = processSchemes()

		if len(statuses) > 0 {
			body.Data.Statuses = &statuses
		}

		page, err := searchOnce(ctx, client, body)
		if err != nil {
			return nil, err
		}

		for _, n := range page {
			if !seen[n] {
				seen[n] = true
				numbers = append(numbers, n)
			}
		}

		if len(page) < searchPage {
			return numbers, nil
		}
	}
}

// searchOnce is THE one request of order/search, of the reading and of the key's check: the shipment numbers of one page. Its
// answer is read from the body whatever its Content-Type; an answer that is not its JSON is a failure that never quotes it.
func searchOnce(ctx context.Context, client *orders.ClientWithResponses, body orders.OrderSearchRequest) ([]string, error) {
	res, err := client.PostOrderSearchWithResponse(ctx, body)
	if err != nil {
		return nil, err
	}

	if !adapterkit.Succeeded(res.StatusCode()) {
		return nil, refusalOf(res.StatusCode(), res.Body, pathSearch)
	}

	var answer struct {
		Success *int `json:"success"`
		Data    struct {
			Shipments []string `json:"shipments"`
		} `json:"data"`
	}

	if err := json.Unmarshal(res.Body, &answer); err != nil {
		return nil, fmt.Errorf("order/search answered what is not its JSON: %w", err)
	}

	if !answered(res.StatusCode(), answer.Success) {
		return nil, refusalOf(res.StatusCode(), res.Body, pathSearch)
	}

	return answer.Data.Shipments, nil
}

// processSchemes is the search's filter by the two schemes (the generated request's own type).
func processSchemes() *[]struct {
	DeliveryOperator *string `json:"deliveryOperator,omitempty"`
	Scheme           string  `json:"scheme"`
} {
	list := make([]struct {
		DeliveryOperator *string `json:"deliveryOperator,omitempty"`
		Scheme           string  `json:"scheme"`
	}, 0, len(searchedSchemes))

	for _, s := range searchedSchemes {
		list = append(list, struct {
			DeliveryOperator *string `json:"deliveryOperator,omitempty"`
			Scheme           string  `json:"scheme"`
		}{Scheme: s})
	}

	return &list
}

// get is the shipments order/get gives for the numbers, getPart at a time. A refusal of a part is journaled in Мегамаркет's words
// and ends the reading: the numbers are read again at the next one. An answer that is not its JSON is a failure, whose error never
// quotes the answer (it may name the buyer).
func get(ctx context.Context, client *orders.ClientWithResponses, numbers []string) ([]shipment, error) {
	var list []shipment

	err := adapterkit.EachPart(numbers, getPart, func(part []string) error {
		var body orders.OrderGetRequest

		body.Data.Shipments = part

		res, err := client.PostOrderGetWithResponse(ctx, body)
		if err != nil {
			return err
		}

		if !adapterkit.Succeeded(res.StatusCode()) {
			return refusalOf(res.StatusCode(), res.Body, pathGet)
		}

		var answer gotShipments
		if err := json.Unmarshal(res.Body, &answer); err != nil {
			return fmt.Errorf("order/get answered what is not its JSON: %w", err)
		}

		if !answered(res.StatusCode(), answer.Success) {
			return refusalOf(res.StatusCode(), res.Body, pathGet)
		}

		list = append(list, answer.Data.Shipments...)

		return nil
	})

	return list, err
}

// schemeOf is the wyo scheme of a shipment's serviceScheme: DELIVERY_BY_MERCHANT the seller delivers (whatever its
// deliveryOperator, CDEK among them, MMC S2), COLLECT_BY_CUSTOMER the buyer collects from the seller's shop (MMC B9); any other
// is not read.
func schemeOf(service string) (marketplace.Scheme, bool) {
	switch service {
	case serviceDelivery:
		return marketplace.SchemeDBS, true
	case serviceCollect:
		return marketplace.SchemePickup, true
	default:
		return "", false
	}
}

// orderOf turns a shipment into a wyo order, or says it is of a scheme the connector does not read. The place is the shipment's
// location (its number in Мегамаркет's system, MMC B3), learned as the seller's warehouse (Description.WarehousesFromOrders); a
// C&C order names the shop of that place by the seller's own number of it (externalId, MMC J24).
func orderOf(s shipment) (marketplace.Order, bool) {
	scheme, ok := schemeOf(s.ServiceScheme)
	if !ok {
		return marketplace.Order{}, false
	}

	o := marketplace.Order{
		Number: string(s.ShipmentID), Scheme: scheme, CreatedAt: moment(s.CreationDate), Status: statusOf(s.Status),
		WarehouseNumber: string(s.ShippingPointInfo.LocationID), WarehouseName: s.ShippingPointInfo.Name,
		ShipBy: deadline(s, scheme),
	}

	if o.WarehouseNumber == "" {
		o.WarehouseNumber = string(s.ShippingPoint)
	}

	if scheme == marketplace.SchemePickup {
		o.Shop = string(s.ShippingPointInfo.ExternalID)
	}

	o.Lines, o.Required = linesOf(s.Items)

	return o, true
}

// linesOf groups the lots by the seller's article (offerId), in the order of their first lot: each line's units are the number
// of its lots. The lot of the delivery is no line, and a cancelled lot is no unit — unless every lot of the shipment is
// cancelled, when the lines keep them all (an order has at least one line). A line whose lot needs a marking code makes the
// order require one. A line's prices are those of one unit, the lots' sums divided by their number (unitPrice).
func linesOf(lots []lot) ([]marketplace.Line, []string) {
	goods := make([]lot, 0, len(lots))
	for _, l := range lots {
		if !l.GoodsData.IsDelivery {
			goods = append(goods, l)
		}
	}

	kept := make([]lot, 0, len(goods))
	for _, l := range goods {
		if !l.cancelled() {
			kept = append(kept, l)
		}
	}

	if len(kept) == 0 {
		kept = goods
	}

	var (
		lines    []marketplace.Line
		groups   [][]lot
		at       = map[string]int{}
		required []string
	)

	for _, l := range kept {
		if i, ok := at[l.OfferID]; ok {
			lines[i].Quantity++
			groups[i] = append(groups[i], l)

			continue
		}

		at[l.OfferID] = len(lines)
		groups = append(groups, []lot{l})
		lines = append(lines, marketplace.Line{ProductID: string(l.GoodsID), Article: l.OfferID, Name: l.GoodsData.Name, Quantity: 1})

		if l.GoodsData.IsDigitalMarkRequired && len(required) == 0 {
			required = []string{marketplace.IdentifierMarking}
		}
	}

	for i := range lines {
		lines[i].SellerPrice = unitPrice(groups[i], priceOf)
		lines[i].BuyerPrice = unitPrice(groups[i], finalPriceOf)

		if lines[i].SellerPrice != nil || lines[i].BuyerPrice != nil {
			lines[i].Currency = marketplace.Rouble
		}
	}

	return lines, required
}

// unitPrice is the price of one unit of the lots: their sum divided by their number, the kopeck that does not divide dropped;
// nil when a price cannot be read.
func unitPrice(lots []lot, amountOf func(lot) text) *int64 {
	total := sum(lots, amountOf)
	if total == nil {
		return nil
	}

	each := *total / int64(len(lots))

	return &each
}

// moment reads Мегамаркет's date: with its offset (RFC 3339), else without one as UTC («Дата без таймзоны приводится в UTC», MMC
// B2); zero when it is empty or unreadable.
func moment(value string) time.Time {
	if at, err := time.Parse(time.RFC3339, value); err == nil {
		return at
	}

	if at, err := time.Parse("2006-01-02T15:04:05", value); err == nil {
		return at.UTC()
	}

	return time.Time{}
}
