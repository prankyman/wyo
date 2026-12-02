package yandex

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/prankyman/wyo/internal/marketplace/yandex/yandexapi"
)

// The three methods of Plan 10, all reading (api/yandex/paths/v2_campaigns_campaignId_stats_orders.yaml,
// v2_campaigns_campaignId_returns.yaml and v2_campaigns_campaignId_orders_orderId_returns_returnId.yaml; research
// .agents/research/yandex-market-sales-and-money-check-2026-12-02.md, cited as YSM):
//
//   - getOrdersStats (POST /v2/campaigns/{campaignId}/stats/orders): the orders of a shop with their prices and fees, by the days
//     they were made (dateFrom, dateTo) or changed (updateFrom, updateTo), 200 a page, 10 000 requests an hour (YSM A2);
//   - getReturns (GET /v2/campaigns/{campaignId}/returns): the returns and refusals before receipt of a shop by the day of their
//     update (fromDate, toDate), 100 a page, 5 000 requests an hour (YSM C1);
//   - getReturn (GET /v2/campaigns/{campaignId}/orders/{orderId}/returns/{returnId}): one of them, 7 000 requests an hour (YSM C1).
//
// The money of these answers is written as the exact decimal text a test gave («1500.50»), never through a floating-point number,
// so that what the adapter reads is what the test put in. Where Яндекс Маркет's documents are silent the fake chose, and says so:
// «the fake's choice, not Яндекс Маркет's».

// The levels of the three methods, read from their description files (a test compares them): «all-methods» and
// «inventory-and-order-processing», each with its read-only twin.
var scopesSales = scopesWarehouses

var (
	limitStats   = limitSpec{amount: 10000, period: time.Hour} // getOrdersStats
	limitReturns = limitSpec{amount: 5000, period: time.Hour}  // getReturns
	limitReturn  = limitSpec{amount: 7000, period: time.Hour}  // getReturn
)

// limitsStats is PageLimit200 of getOrdersStats: «default 100, max 200»; a larger value is refused (the file has no truncation).
var limitsStats = pageLimits{def: 100, largest: 200}

// limitsReturns is PageLimit100Truncate of getReturns: default 50, a larger value cut to 100.
var limitsReturns = pageLimits{def: 50, largest: 100, truncate: true}

// salesTable is the three methods.
func salesTable() map[string]route {
	return map[string]route{
		"/v2/campaigns/{campaignId}/stats/orders": {
			name: "getOrdersStats", method: http.MethodPost, scopes: scopesSales, limit: limitStats, campaign: true, handle: (*call).ordersStats,
		},
		"/v2/campaigns/{campaignId}/returns": {
			name: "getReturns", method: http.MethodGet, scopes: scopesSales, limit: limitReturns, campaign: true, handle: (*call).returnsList,
		},
		"/v2/campaigns/{campaignId}/orders/{orderId}/returns/{returnId}": {
			name: "getReturn", method: http.MethodGet, scopes: scopesSales, limit: limitReturn, campaign: true, handle: (*call).returnOne,
		},
	}
}

// currencyRUR is Яндекс Маркет's code of the rouble (the schema CurrencyType); every amount of the fake is in it.
const currencyRUR = "RUR"

// deliveryItemName is the name of the pseudo-item that carries the delivery in the items of an order: «Информация о доставке заказа
// добавляется отдельным элементом в массиве items — параметр offerName со значением Доставка» (the schema OrdersStatsOrderDTO).
const deliveryItemName = "Доставка"

// The statuses of the stats the fake sets itself (the schema OrderStatsStatusType).
const (
	statsDelivered          = "DELIVERED"
	statsPartlyDelivered    = "PARTIALLY_DELIVERED"
	statsCancelledInProcess = "CANCELLED_IN_PROCESSING"
	itemReturned            = "RETURNED"
)

// linePrices is what the buyer paid for all the units of a line of a delivered order, in kopecks: the money of the buyer, the Plus
// points and the coupons (the three types of the schema OrdersStatsPriceType). A nil is a kind the order has no price of.
type linePrices struct {
	buyer, cashback, marketplace *int64
}

// orderWire is the line's prices as getBusinessOrders gives them (the schema ItemPriceDTO): «payment» for what the buyer paid,
// «cashback» for the Plus points and «subsidy» for the coupons, each for all the units of the line, in the currency of the shop;
// nil when the line has no price. The amounts are the generated type's own floating-point numbers, which is the fake's limit
// (the adapter reads the answer's text, not the number).
func (p linePrices) orderWire() *yandexapi.ItemPriceDTO {
	if p.buyer == nil && p.cashback == nil && p.marketplace == nil {
		return nil
	}

	value := func(kopecks *int64) *yandexapi.CurrencyValueDTO {
		if kopecks == nil {
			return nil
		}

		return &yandexapi.CurrencyValueDTO{CurrencyId: yandexapi.CurrencyType(currencyRUR), Value: float32(*kopecks) / 100}
	}

	return &yandexapi.ItemPriceDTO{Payment: value(p.buyer), Cashback: value(p.cashback), Subsidy: value(p.marketplace)}
}

// fee is one element of an order's commissions: Яндекс Маркет's kind and the amount in kopecks, which may be negative.
type fee struct {
	kind    string
	kopecks int64
}

// sale is what the delivery of an order leaves of it for the stats: the moment its status was set, what each line was paid, the
// delivery, the fees, and how many units of a line were delivered when not all of them were.
type sale struct {
	at        time.Time
	prices    map[string]linePrices
	delivery  *int64
	fees      []fee
	delivered map[string]int
}

// partly says some line was delivered in fewer units than it was ordered.
func (s *sale) partly() bool { return len(s.delivered) > 0 }

// decimal writes kopecks as the decimal text of Яндекс Маркет's amounts, two places («1500.50», «-12.30»).
func decimal(kopecks int64) json.Number {
	sign := ""
	if kopecks < 0 {
		sign, kopecks = "-", -kopecks
	}

	return json.Number(fmt.Sprintf("%s%d.%02d", sign, kopecks/100, kopecks%100))
}

// each of the items of the answer, with the money as exact text.
type statsPriceWire struct {
	Type        string      `json:"type"`
	CostPerItem json.Number `json:"costPerItem"`
	Total       json.Number `json:"total"`
}

type statsDetailWire struct {
	ItemStatus string `json:"itemStatus"`
	ItemCount  int    `json:"itemCount"`
}

type statsItemWire struct {
	OfferName string            `json:"offerName"`
	ShopSku   string            `json:"shopSku,omitempty"`
	MarketSku int64             `json:"marketSku,omitempty"`
	Count     int               `json:"count"`
	Prices    []statsPriceWire  `json:"prices"`
	Details   []statsDetailWire `json:"details,omitempty"`
}

type statsPaymentWire struct {
	ID     string      `json:"id"`
	Date   string      `json:"date"`
	Type   string      `json:"type"`
	Source string      `json:"source"`
	Total  json.Number `json:"total"`
}

type statsCommissionWire struct {
	Type   string      `json:"type"`
	Actual json.Number `json:"actual"`
}

type statsOrderWire struct {
	ID               int64                 `json:"id"`
	CreationDate     string                `json:"creationDate"`
	StatusUpdateDate string                `json:"statusUpdateDate"`
	Status           string                `json:"status"`
	PaymentType      string                `json:"paymentType"`
	Fake             bool                  `json:"fake"`
	Currency         string                `json:"currency"`
	Items            []statsItemWire       `json:"items"`
	Payments         []statsPaymentWire    `json:"payments"`
	Commissions      []statsCommissionWire `json:"commissions"`
}

type statsResultWire struct {
	Orders []statsOrderWire                             `json:"orders"`
	Paging *yandexapi.PackagingForwardScrollingPagerDTO `json:"paging,omitempty"`
}

type statsAnswerWire struct {
	Status string          `json:"status"`
	Result statsResultWire `json:"result"`
}

// statsRequest is the body of getOrdersStats (the schema GetOrdersStatsRequest), the dates as the text of the day.
type statsRequest struct {
	DateFrom   *string   `json:"dateFrom"`
	DateTo     *string   `json:"dateTo"`
	UpdateFrom *string   `json:"updateFrom"`
	UpdateTo   *string   `json:"updateTo"`
	Orders     *[]int64  `json:"orders"`
	Statuses   *[]string `json:"statuses"`
	HasCis     *bool     `json:"hasCis"`
}

// dayRange is a period of days written YYYY-MM-DD, both ends in it; an end that is "" is no bound.
type dayRange struct{ from, to string }

func (d dayRange) has(day string) bool {
	return (d.from == "" || day >= d.from) && (d.to == "" || day <= d.to)
}

// rangeOf reads a pair of days and refuses what cannot be used: a day that is not one, an end before the start, and, when the
// test set a longest period, a period longer than it. Both ends are in the period: that is the fake's choice, not Яндекс Маркет's,
// whose documents do not say whether the last day is in.
func rangeOf(fromName, toName string, from, to *string, longest int) (dayRange, string) {
	var (
		d          dayRange
		start, end time.Time
	)

	if from != nil {
		at, err := time.Parse(dateLayout, *from)
		if err != nil {
			return dayRange{}, fromName + " is not a date written YYYY-MM-DD"
		}

		d.from, start = *from, at
	}

	if to != nil {
		at, err := time.Parse(dateLayout, *to)
		if err != nil {
			return dayRange{}, toName + " is not a date written YYYY-MM-DD"
		}

		d.to, end = *to, at
	}

	if d.from != "" && d.to != "" {
		switch {
		case end.Before(start):
			return dayRange{}, toName + " is before " + fromName
		case longest > 0 && int(end.Sub(start)/(24*time.Hour)) > longest:
			return dayRange{}, "The period is longer than " + strconv.Itoa(longest) + " days"
		}
	}

	return d, ""
}

// shop is the shop the path names, which is the key's: it answers 403 itself when the shop's API is off, in Яндекс Маркет's
// words (YMC section 4: «API for campaign … disabled»).
func (c *call) shop() (int64, bool) {
	id, _ := strconv.ParseInt(c.r.PathValue("campaignId"), 10, 64)

	if c.st.apiOff(id) {
		writeRefusal(c.w, refusalCampaignDisabled(id))

		return 0, false
	}

	return id, true
}

// ordersStats is getOrdersStats: the orders of the shop that match the request, in the order they came, one page of at most 200.
// A period by creation and a period by change may not be asked together («Periods "orderDate" and "orderUpdate" can't be
// specified simultaneously!», the error table of Яндекс Маркет).
func (c *call) ordersStats() {
	shop, ok := c.shop()
	if !ok {
		return
	}

	var req statsRequest
	if !c.body(&req) {
		return
	}

	token, size, ok := c.paging(limitsStats)
	if !ok {
		return
	}

	f, ok := c.statsFilter(req)
	if !ok {
		return
	}

	var matching []*order

	for _, o := range c.st.orders {
		if o.campaignID == shop && f.matches(o) {
			matching = append(matching, o)
		}
	}

	listed, nextToken, ok := page(c, matching, func(o *order) int { return o.seq }, token, size)
	if !ok {
		return
	}

	out := make([]statsOrderWire, len(listed))
	for i, o := range listed {
		out[i] = c.st.statsWire(o)
	}

	c.json(http.StatusOK, statsAnswerWire{Status: "OK", Result: statsResultWire{Orders: out, Paging: next(nextToken)}})
}

// statsFilter is what a request of the stats asks.
type statsFilter struct {
	created, changed dayRange
	orders           map[int64]bool
	statuses         map[string]bool
}

func (f statsFilter) matches(o *order) bool {
	return f.created.has(o.created.In(msk).Format(dateLayout)) && f.changed.has(o.updated.In(msk).Format(dateLayout)) &&
		(f.orders == nil || f.orders[o.id]) && (f.statuses == nil || f.statuses[statsStatus(o)])
}

// statsFilter checks the request and says what it asks. It answers 400 itself and says false when the request cannot be used.
func (c *call) statsFilter(req statsRequest) (statsFilter, bool) {
	var f statsFilter

	fail := func(reason string) (statsFilter, bool) {
		badRequest(c.w, reason)

		return statsFilter{}, false
	}

	if (req.DateFrom != nil || req.DateTo != nil) && (req.UpdateFrom != nil || req.UpdateTo != nil) {
		return fail(`Periods "orderDate" and "orderUpdate" can't be specified simultaneously!`)
	}

	var reason string

	if f.created, reason = rangeOf("dateFrom", "dateTo", req.DateFrom, req.DateTo, c.st.statsWindow); reason != "" {
		return fail(reason)
	}

	if f.changed, reason = rangeOf("updateFrom", "updateTo", req.UpdateFrom, req.UpdateTo, c.st.statsWindow); reason != "" {
		return fail(reason)
	}

	if req.HasCis != nil {
		return fail("the fake keeps no marking codes of an order: leave hasCis out")
	}

	if req.Orders != nil {
		if len(*req.Orders) == 0 {
			return fail("orders holds at least one order")
		}

		f.orders = set(*req.Orders)
	}

	if req.Statuses != nil {
		f.statuses = map[string]bool{}

		for _, s := range *req.Statuses {
			if !yandexapi.OrderStatsStatusType(s).Valid() {
				return fail("statuses holds " + s + ", which is not a status")
			}

			f.statuses[s] = true
		}
	}

	return f, true
}

// statsStatus is the status of an order in the words of the stats (the schema OrderStatsStatusType): the sale's, once a test
// delivered it, otherwise the order's own with a cancelled one as «cancelled in processing» (the fake's choice, not Яндекс Маркет's).
func statsStatus(o *order) string {
	switch {
	case o.sale != nil && o.sale.partly():
		return statsPartlyDelivered
	case o.sale != nil:
		return statsDelivered
	case o.status == statusCancelled:
		return statsCancelledInProcess
	case yandexapi.OrderStatsStatusType(o.status).Valid():
		return o.status
	default:
		return string(yandexapi.OrderStatsStatusTypeUNKNOWN)
	}
}

// statsWire is the order as getOrdersStats answers it. A delivered order has its prices, its fees and the pseudo-item of the
// delivery; an order that was not delivered has none of them (YSM A2: «Возвращается пустым, если заказ … только начали
// обрабатывать»).
func (st *state) statsWire(o *order) statsOrderWire {
	out := statsOrderWire{
		ID: o.id, CreationDate: o.created.In(msk).Format(dateLayout), StatusUpdateDate: o.updated.In(msk).Format(time.RFC3339),
		Status: statsStatus(o), PaymentType: "PREPAID", Fake: o.fake, Currency: currencyRUR,
		Items: []statsItemWire{}, Payments: []statsPaymentWire{}, Commissions: []statsCommissionWire{},
	}

	if o.sale != nil {
		out.StatusUpdateDate = o.sale.at.In(msk).Format(time.RFC3339)
	}

	for _, it := range o.items {
		line := statsItemWire{OfferName: it.OfferName, ShopSku: it.OfferID, Count: it.Count, Prices: []statsPriceWire{}}

		if p := st.offerOf(it.OfferID); p != nil && p.MarketSku > 0 {
			line.MarketSku = p.MarketSku
		}

		if o.sale != nil {
			line.Prices = pricesWire(o.sale.prices[it.OfferID], it.Count)

			if back := it.Count - o.sale.unitsOf(it); back > 0 {
				line.Details = []statsDetailWire{{ItemStatus: itemReturned, ItemCount: back}}
			}
		}

		out.Items = append(out.Items, line)
	}

	if o.sale != nil {
		st.saleWire(o.sale, &out)
	}

	return out
}

// unitsOf is how many units of a line were delivered.
func (s *sale) unitsOf(it orderItem) int {
	if n, partly := s.delivered[it.OfferID]; partly {
		return n
	}

	return it.Count
}

// saleWire adds to an order's answer what only a delivered order has: the delivery's pseudo-item, the buyer's payment and the fees.
func (st *state) saleWire(s *sale, out *statsOrderWire) {
	var paid int64

	for _, p := range s.prices {
		if p.buyer != nil {
			paid += *p.buyer
		}
	}

	if s.delivery != nil {
		paid += *s.delivery

		out.Items = append(out.Items, statsItemWire{
			OfferName: deliveryItemName, Count: 1, Prices: pricesWire(linePrices{buyer: s.delivery}, 1),
		})
	}

	if paid > 0 {
		out.Payments = append(out.Payments, statsPaymentWire{
			ID: "1", Date: s.at.In(msk).Format(dateLayout), Type: "PAYMENT", Source: "BUYER", Total: decimal(paid),
		})
	}

	for _, f := range s.fees {
		out.Commissions = append(out.Commissions, statsCommissionWire{Type: f.kind, Actual: decimal(f.kopecks)})
	}
}

// pricesWire is the prices of a line: one entry for each kind the line has, in the order of the schema, each with the total of all
// units and the price of one, which is the total shared over the units, a half kopeck up (the fake's choice, not Яндекс Маркет's).
func pricesWire(p linePrices, units int) []statsPriceWire {
	out := []statsPriceWire{}

	for _, k := range []struct {
		kind  string
		total *int64
	}{{"BUYER", p.buyer}, {"CASHBACK", p.cashback}, {"MARKETPLACE", p.marketplace}} {
		if k.total == nil {
			continue
		}

		each := (*k.total + int64(units)/2) / int64(units)
		out = append(out, statsPriceWire{Type: k.kind, CostPerItem: decimal(each), Total: decimal(*k.total)})
	}

	return out
}

// listOf splits a query value that holds a list written with commas, or repeated, into its items.
func listOf(c *call, name string) []string {
	var out []string

	for _, v := range c.r.URL.Query()[name] {
		for _, part := range strings.Split(v, ",") {
			if part = strings.TrimSpace(part); part != "" {
				out = append(out, part)
			}
		}
	}

	return out
}
