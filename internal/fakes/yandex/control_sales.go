package yandex

import (
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace/yandex/yandexapi"
)

// The control calls of the sales and the returns (see the list in control.go). Amounts are written as decimal text with at most
// two places («1500.50»), the way Яндекс Маркет writes them, and read into kopecks by the one function adapterkit.Kopecks.

func (s *Server) salesControlRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/__control/sales/deliver", controlCall(s, true, (*state).deliverOrder))
	mux.HandleFunc("/__control/sales/fees", controlCall(s, false, (*state).changeFees))
	mux.HandleFunc("/__control/sales/window", controlCall(s, false, (*state).setStatsWindow))
	mux.HandleFunc("/__control/returns/make", controlCall(s, true, (*state).makeReturn))
	mux.HandleFunc("/__control/returns/status", controlCall(s, true, (*state).moveReturn))
}

// amountOf reads an amount of a control call: nil when the text is empty, an error naming the field when it is not an amount.
func amountOf(field, text string) (*int64, error) {
	if text == "" {
		return nil, nil
	}

	kopecks, err := adapterkit.Kopecks(text)
	if err != nil {
		return nil, fmt.Errorf("%s %q is not an amount with at most two decimal places", field, text)
	}

	return &kopecks, nil
}

type priceRequest struct {
	OfferID     string `json:"offer_id"`
	Buyer       string `json:"buyer"`
	Cashback    string `json:"cashback"`
	Marketplace string `json:"marketplace"`
}

type feeRequest struct {
	Type   string `json:"type"`
	Actual string `json:"actual"`
}

type deliveredRequest struct {
	OfferID string `json:"offer_id"`
	Count   int    `json:"count"`
}

type deliverRequest struct {
	OrderID   int64              `json:"order_id"`
	Prices    []priceRequest     `json:"prices"`
	Delivery  string             `json:"delivery"`
	Fees      []feeRequest       `json:"fees"`
	Delivered []deliveredRequest `json:"delivered"`
}

// holds says the order has a line of the article, and gives it.
func (o *order) holds(offerID string) (orderItem, bool) {
	at := slices.IndexFunc(o.items, func(it orderItem) bool { return it.OfferID == offerID })
	if at < 0 {
		return orderItem{}, false
	}

	return o.items[at], true
}

// feesOf reads the fees of a control call.
func feesOf(in []feeRequest) ([]fee, error) {
	out := make([]fee, 0, len(in))

	for _, f := range in {
		if !yandexapi.OrdersStatsCommissionType(f.Type).Valid() {
			return nil, fmt.Errorf("the fee %q is not a kind of Яндекс Маркет's schema OrdersStatsCommissionType", f.Type)
		}

		kopecks, err := amountOf("the amount of the fee "+f.Type, f.Actual)
		if err != nil {
			return nil, err
		}

		if kopecks == nil {
			return nil, fmt.Errorf("the fee %s needs its actual amount", f.Type)
		}

		out = append(out, fee{kind: f.Type, kopecks: *kopecks})
	}

	return out, nil
}

// pricesOf reads the prices of the lines of a delivery.
func (o *order) pricesOf(in []priceRequest) (map[string]linePrices, error) {
	out := map[string]linePrices{}

	for _, p := range in {
		if _, ok := o.holds(p.OfferID); !ok {
			return nil, fmt.Errorf("the order %d has no line %q to price", o.id, p.OfferID)
		}

		if _, twice := out[p.OfferID]; twice {
			return nil, fmt.Errorf("the line %q is priced twice", p.OfferID)
		}

		var line linePrices

		for _, part := range []struct {
			field string
			text  string
			into  **int64
		}{{"buyer", p.Buyer, &line.buyer}, {"cashback", p.Cashback, &line.cashback}, {"marketplace", p.Marketplace, &line.marketplace}} {
			amount, err := amountOf(part.field+" of "+p.OfferID, part.text)
			if err != nil {
				return nil, err
			}

			*part.into = amount
		}

		out[p.OfferID] = line
	}

	return out, nil
}

// deliveredOf reads how many units of the lines were delivered: a line that is not named was delivered whole, a line named with
// fewer units than it holds was delivered in part.
func (o *order) deliveredOf(in []deliveredRequest) (map[string]int, error) {
	out := map[string]int{}

	for _, d := range in {
		it, ok := o.holds(d.OfferID)

		switch {
		case !ok:
			return nil, fmt.Errorf("the order %d has no line %q", o.id, d.OfferID)
		case d.Count < 1 || d.Count > it.Count:
			return nil, fmt.Errorf("the line %q was ordered in %d units: delivered units are from 1 to %d", d.OfferID, it.Count, it.Count)
		}

		if _, twice := out[d.OfferID]; twice {
			return nil, fmt.Errorf("the line %q is named twice", d.OfferID)
		}

		if d.Count < it.Count {
			out[d.OfferID] = d.Count
		} else {
			out[d.OfferID] = it.Count
		}
	}

	for id, n := range out {
		if it, _ := o.holds(id); n == it.Count {
			delete(out, id)
		}
	}

	return out, nil
}

// deliverOrder delivers an order: its status becomes DELIVERED, and the stats give its prices, its fees and the delivery. Which
// lines were paid, and how much each, is the test's; a delivery that names none is an order whose money Яндекс Маркет has not given.
func (st *state) deliverOrder(in deliverRequest) (outcome, error) {
	o := st.orderOf(in.OrderID)

	switch {
	case o == nil:
		return outcome{}, fmt.Errorf("there is no order %d", in.OrderID)
	case o.status == statusCancelled:
		return outcome{}, fmt.Errorf("the order %d is cancelled and cannot be delivered", in.OrderID)
	}

	prices, err := o.pricesOf(in.Prices)
	if err != nil {
		return outcome{}, err
	}

	delivery, err := amountOf("the delivery", in.Delivery)
	if err != nil {
		return outcome{}, err
	}

	fees, err := feesOf(in.Fees)
	if err != nil {
		return outcome{}, err
	}

	delivered, err := o.deliveredOf(in.Delivered)
	if err != nil {
		return outcome{}, err
	}

	now := st.now()
	o.status, o.substatus, o.updated = "DELIVERED", string(yandexapi.OrderSubstatusTypeDELIVERYSERVICEDELIVERED), now
	o.sale = &sale{at: now, prices: prices, delivery: delivery, fees: fees, delivered: delivered}

	return outcome{notices: st.notice(notifyStatusChanged, statusChanged{
		notification: o.header(notifyStatusChanged), Status: o.status, Substatus: o.substatus, UpdatedAt: stamp(now),
	})}, nil
}

type feesRequest struct {
	OrderID int64        `json:"order_id"`
	Fees    []feeRequest `json:"fees"`
}

// changeFees replaces the fees of a delivered order, as Яндекс Маркет does when it settles its charges later. The order's
// change moves; the moment of its status does not («за который были изменения в заказе (например, статуса или информации о
// платежах)»).
func (st *state) changeFees(in feesRequest) (outcome, error) {
	o := st.orderOf(in.OrderID)

	switch {
	case o == nil:
		return outcome{}, fmt.Errorf("there is no order %d", in.OrderID)
	case o.sale == nil:
		return outcome{}, fmt.Errorf("the order %d was not delivered: it has no fees", in.OrderID)
	}

	fees, err := feesOf(in.Fees)
	if err != nil {
		return outcome{}, err
	}

	o.sale.fees, o.updated = fees, st.now()

	return outcome{}, nil
}

type windowRequest struct {
	MaxDays int `json:"max_days"`
}

// setStatsWindow sets the longest period in days the stats and the returns answer; a longer one is refused with 400. Яндекс
// Маркет's documents write no longest period (YSM, «Not documented» 3), so what a window it refuses looks like is the test's.
func (st *state) setStatsWindow(in windowRequest) (outcome, error) {
	if in.MaxDays < 0 {
		return outcome{}, errors.New("max_days cannot be negative")
	}

	st.statsWindow = in.MaxDays

	return outcome{}, nil
}

type returnLineRequest struct {
	OfferID string `json:"offer_id"`
	Count   int    `json:"count"`
}

type returnRequest struct {
	OrderID int64               `json:"order_id"`
	Type    string              `json:"type"`
	Amount  string              `json:"amount"`
	Items   []returnLineRequest `json:"items"`
}

// returnLinesOf reads the lines of a return: those named, each in 1 to its ordered units, or, when none is named, every line whole.
func (o *order) returnLinesOf(in []returnLineRequest) ([]returnLine, error) {
	if len(in) == 0 {
		out := make([]returnLine, len(o.items))
		for i, it := range o.items {
			out[i] = returnLine{offerID: it.OfferID, count: it.Count}
		}

		return out, nil
	}

	out := make([]returnLine, 0, len(in))

	for _, l := range in {
		it, ok := o.holds(l.OfferID)

		switch {
		case !ok:
			return nil, fmt.Errorf("the order %d has no line %q", o.id, l.OfferID)
		case l.Count < 1 || l.Count > it.Count:
			return nil, fmt.Errorf("the line %q was ordered in %d units: returned units are from 1 to %d", l.OfferID, it.Count, it.Count)
		case slices.ContainsFunc(out, func(x returnLine) bool { return x.offerID == l.OfferID }):
			return nil, fmt.Errorf("the line %q is named twice", l.OfferID)
		}

		out = append(out, returnLine{offerID: l.OfferID, count: l.Count})
	}

	return out, nil
}

// makeReturn makes a return of a delivered order, or a refusal before receipt (UNREDEEMED) of any order. The refund of a return
// starts as STARTED_BY_USER; an unredeemed one has none. The amount is the test's: «Сумма возврата».
func (st *state) makeReturn(in returnRequest) (outcome, error) {
	o := st.orderOf(in.OrderID)

	switch {
	case o == nil:
		return outcome{}, fmt.Errorf("there is no order %d", in.OrderID)
	case !yandexapi.ReturnType(in.Type).Valid():
		return outcome{}, fmt.Errorf("type %q is not RETURN or UNREDEEMED", in.Type)
	case in.Type == returnKind && o.sale == nil:
		return outcome{}, fmt.Errorf("the order %d was not delivered: only a refusal before receipt (UNREDEEMED) can be made of it", in.OrderID)
	case in.Amount == "":
		return outcome{}, errors.New("amount is required")
	}

	amount, err := amountOf("amount", in.Amount)
	if err != nil {
		return outcome{}, err
	}

	lines, err := o.returnLinesOf(in.Items)
	if err != nil {
		return outcome{}, err
	}

	now := st.now()
	st.nextReturn++

	x := &returnRecord{
		seq: st.newSeq(), id: returnNumberBase + st.nextReturn, orderID: o.id, campaignID: o.campaignID, kind: in.Type,
		shipment: shipmentNew, amount: *amount, created: now, updated: now, items: lines,
	}

	if x.kind == returnKind {
		x.refund = refundStarted
	}

	st.returns = append(st.returns, x)

	return outcome{returnID: x.id, notices: st.notice(notifyReturned, returnCreated{
		returnHeader: x.header(notifyReturned), ReturnType: x.kind, Items: x.notified(), CreatedAt: stamp(now),
	})}, nil
}

type returnStatusRequest struct {
	ReturnID       int64  `json:"return_id"`
	RefundStatus   string `json:"refund_status"`
	ShipmentStatus string `json:"shipment_status"`
}

// moveReturn changes the status of a return: its refund status (REFUNDED when neither status is named) and its shipment status.
// The notification says only the statuses that changed, and an unredeemed return has only a shipment status.
func (st *state) moveReturn(in returnStatusRequest) (outcome, error) {
	x := st.returnOf(in.ReturnID)

	switch {
	case x == nil:
		return outcome{}, fmt.Errorf("there is no return %d", in.ReturnID)
	case in.RefundStatus != "" && !yandexapi.RefundStatusType(in.RefundStatus).Valid():
		return outcome{}, fmt.Errorf("refund_status %q is not one of Яндекс Маркет's", in.RefundStatus)
	case in.ShipmentStatus != "" && !yandexapi.ReturnShipmentStatusType(in.ShipmentStatus).Valid():
		return outcome{}, fmt.Errorf("shipment_status %q is not one of Яндекс Маркет's", in.ShipmentStatus)
	case in.RefundStatus != "" && x.kind != returnKind:
		return outcome{}, fmt.Errorf("the return %d is unredeemed: its refund status «актуален только для returnType=RETURN»", x.id)
	case in.RefundStatus == "" && in.ShipmentStatus == "" && x.kind != returnKind:
		return outcome{}, fmt.Errorf("the return %d is unredeemed: name its shipment_status", x.id)
	}

	if in.RefundStatus == "" && in.ShipmentStatus == "" {
		in.RefundStatus = refundDone
	}

	changed := returnStatuses{}

	if in.RefundStatus != "" {
		x.refund, changed.RefundStatus = in.RefundStatus, in.RefundStatus
	}

	if in.ShipmentStatus != "" {
		x.shipment, changed.ShipmentStatus = in.ShipmentStatus, in.ShipmentStatus
	}

	x.updated = st.now()

	return outcome{notices: st.notice(notifyReturnUp, returnStatusUpdated{
		returnHeader: x.header(notifyReturnUp), Statuses: changed, UpdatedAt: stamp(x.updated),
	})}, nil
}

// returnOf is the return with the number, or nil.
func (st *state) returnOf(id int64) *returnRecord {
	at := slices.IndexFunc(st.returns, func(x *returnRecord) bool { return x.id == id })
	if at < 0 {
		return nil
	}

	return st.returns[at]
}
