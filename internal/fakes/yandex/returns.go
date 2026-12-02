package yandex

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/prankyman/wyo/internal/marketplace/yandex/yandexapi"
)

// The kinds of a record of getReturns (the schema ReturnType): a return after receipt, and a refusal before it («невыкуп»).
const (
	returnKind     = "RETURN"
	unredeemedKind = "UNREDEEMED"

	refundStarted  = "STARTED_BY_USER"
	refundDone     = "REFUNDED"
	shipmentNew    = "CREATED"
	notifyReturned = "ORDER_RETURN_CREATED"
	notifyReturnUp = "ORDER_RETURN_STATUS_UPDATED"
)

// returnLine is a line of a return: the article and the units.
type returnLine struct {
	offerID string
	count   int
}

// returnRecord is a return, or a refusal before receipt, of an order of a shop. An unredeemed one has no refund status: «актуален
// только для returnType=RETURN».
type returnRecord struct {
	seq        int
	id         int64
	orderID    int64
	campaignID int64
	kind       string
	refund     string
	shipment   string
	amount     int64
	created    time.Time
	updated    time.Time
	items      []returnLine
}

type returnItemWire struct {
	ShopSku   string `json:"shopSku"`
	MarketSku int64  `json:"marketSku,omitempty"`
	Count     int    `json:"count"`
}

type returnAmountWire struct {
	CurrencyID string      `json:"currencyId"`
	Value      json.Number `json:"value"`
}

type returnWire struct {
	ID             int64            `json:"id"`
	OrderID        int64            `json:"orderId"`
	CreationDate   string           `json:"creationDate"`
	UpdateDate     string           `json:"updateDate"`
	RefundStatus   string           `json:"refundStatus,omitempty"`
	ShipmentStatus string           `json:"shipmentStatus"`
	ReturnType     string           `json:"returnType"`
	Amount         returnAmountWire `json:"amount"`
	Items          []returnItemWire `json:"items"`
}

type returnsResultWire struct {
	Returns []returnWire                                 `json:"returns"`
	Paging  *yandexapi.PackagingForwardScrollingPagerDTO `json:"paging,omitempty"`
}

type returnsAnswerWire struct {
	Status string            `json:"status"`
	Result returnsResultWire `json:"result"`
}

type returnAnswerWire struct {
	Status string     `json:"status"`
	Result returnWire `json:"result"`
}

func (st *state) returnWire(x *returnRecord) returnWire {
	items := make([]returnItemWire, len(x.items))

	for i, it := range x.items {
		items[i] = returnItemWire{ShopSku: it.offerID, Count: it.count}

		if p := st.offerOf(it.offerID); p != nil && p.MarketSku > 0 {
			items[i].MarketSku = p.MarketSku
		}
	}

	return returnWire{
		ID: x.id, OrderID: x.orderID, CreationDate: x.created.In(msk).Format(time.RFC3339), UpdateDate: x.updated.In(msk).Format(time.RFC3339),
		RefundStatus: x.refund, ShipmentStatus: x.shipment, ReturnType: x.kind,
		Amount: returnAmountWire{CurrencyID: currencyRUR, Value: decimal(x.amount)}, Items: items,
	}
}

// returnsFilter is what a request of getReturns asks.
type returnsFilter struct {
	updated                   dayRange
	kind                      string
	refund, shipment, orderID map[string]bool
}

func (f returnsFilter) matches(x *returnRecord) bool {
	return f.updated.has(x.updated.In(msk).Format(dateLayout)) && (f.kind == "" || f.kind == x.kind) &&
		(f.refund == nil || f.refund[x.refund]) && (f.shipment == nil || f.shipment[x.shipment]) &&
		(f.orderID == nil || f.orderID[strconv.FormatInt(x.orderID, 10)])
}

// returnsFilter reads the query of getReturns and answers 400 itself when it cannot be used. The old «from_date» and «to_date» were
// switched off on 12.10.2026 (the description file: «устарел … будет отключен 12.10.2026»), so the fake refuses them.
func (c *call) returnsFilter() (returnsFilter, bool) {
	var f returnsFilter

	query := c.r.URL.Query()

	fail := func(reason string) (returnsFilter, bool) {
		badRequest(c.w, reason)

		return returnsFilter{}, false
	}

	if query.Has("from_date") || query.Has("to_date") {
		return fail("from_date and to_date are switched off: use fromDate and toDate")
	}

	var from, to *string

	if query.Has("fromDate") {
		from = ptr(query.Get("fromDate"))
	}

	if query.Has("toDate") {
		to = ptr(query.Get("toDate"))
	}

	var reason string

	if f.updated, reason = rangeOf("fromDate", "toDate", from, to, c.st.statsWindow); reason != "" {
		return fail(reason)
	}

	if kind := query.Get("type"); kind != "" {
		if !yandexapi.ReturnType(kind).Valid() {
			return fail("type is not RETURN or UNREDEEMED")
		}

		f.kind = kind
	}

	for _, check := range []struct {
		name string
		dst  *map[string]bool
		ok   func(string) bool
		what string
	}{
		{"statuses", &f.refund, func(s string) bool { return yandexapi.RefundStatusType(s).Valid() }, "a refund status"},
		{"shipmentStatuses", &f.shipment, func(s string) bool { return yandexapi.ReturnShipmentStatusType(s).Valid() }, "a shipment status"},
		{"orderIds", &f.orderID, func(s string) bool { _, err := strconv.ParseInt(s, 10, 64); return err == nil }, "an order number"},
	} {
		for _, v := range listOf(c, check.name) {
			if !check.ok(v) {
				return fail(check.name + " holds " + v + ", which is not " + check.what)
			}

			if *check.dst == nil {
				*check.dst = map[string]bool{}
			}

			(*check.dst)[v] = true
		}
	}

	return f, true
}

// returnsList is getReturns: the returns and refusals before receipt of the shop that match the query, in the order they were
// made, a page of at most 100.
func (c *call) returnsList() {
	shop, ok := c.shop()
	if !ok {
		return
	}

	token, size, ok := c.paging(limitsReturns)
	if !ok {
		return
	}

	f, ok := c.returnsFilter()
	if !ok {
		return
	}

	var matching []*returnRecord

	for _, x := range c.st.returns {
		if x.campaignID == shop && f.matches(x) {
			matching = append(matching, x)
		}
	}

	listed, nextToken, ok := page(c, matching, func(x *returnRecord) int { return x.seq }, token, size)
	if !ok {
		return
	}

	out := make([]returnWire, len(listed))
	for i, x := range listed {
		out[i] = c.st.returnWire(x)
	}

	c.json(http.StatusOK, returnsAnswerWire{Status: "OK", Result: returnsResultWire{Returns: out, Paging: next(nextToken)}})
}

// returnOne is getReturn: one return of an order of the shop. A number that is not the shop's, the order's or any is 404, in the
// fake's words.
func (c *call) returnOne() {
	shop, ok := c.shop()
	if !ok {
		return
	}

	order, _ := strconv.ParseInt(c.r.PathValue("orderId"), 10, 64)
	id, err := strconv.ParseInt(c.r.PathValue("returnId"), 10, 64)

	if err == nil {
		for _, x := range c.st.returns {
			if x.id == id && x.orderID == order && x.campaignID == shop {
				c.json(http.StatusOK, returnAnswerWire{Status: "OK", Result: c.st.returnWire(x)})

				return
			}
		}
	}

	writeRefusal(c.w, refusal{http.StatusNotFound, "NOT_FOUND", "Failed to find return with id '" + c.r.PathValue("returnId") + "'"})
}
