package ozon

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/prankyman/wyo/internal/marketplace/ozon/ozonapi"
)

// The returns of Ozon (Plan 10; OSM E): /v1/returns/list, «Информация о возвратах FBO и FBS». Each return is of one product; its
// `type` says what it is: «Cancellation — отмена (до вручения); FullReturn — полный отказ при вручении; PartialReturn — частичный
// отказ при вручении; ClientReturn — клиентский возврат (после вручения); Unknown — технический возврат».

// The types of a return, as the description file lists them.
var returnTypes = []string{"Cancellation", "FullReturn", "PartialReturn", "ClientReturn", "Unknown"}

// The schemes of a return, «FBS или FBO»; a control call that names none makes an FBS return.
var returnSchemes = []string{"FBS", "FBO"}

// largestReturnsPage is «Максимальное значение — 500» of the field `limit`.
const largestReturnsPage = 500

// returnNumberBase is where the fake's numbering of the returns begins when a control call gives none: the first is 7000001.
const returnNumberBase = 7_000_000

// The status of a return when a control call names none: the description file lists «ReturnMoneyApproved — одобрен возврат денег»
// among the statuses a request may filter by; its number and its display name are the fake's, not Ozon's.
const (
	defaultReturnStatusID   = 1
	defaultReturnStatusSys  = "ReturnMoneyApproved"
	defaultReturnStatusName = "одобрен возврат денег"
)

// returnStatus is the status of a return as Ozon's `visual.status`.
type returnStatus struct {
	ID          int    `json:"id"`
	DisplayName string `json:"display_name"`
	SysName     string `json:"sys_name"`
}

// returnProduct is the one product of a return and its amounts, which a control call gives as decimal numbers or their texts and
// the answer writes as numbers, as the description file types them.
type returnProduct struct {
	lineItem

	Price             *json.Number `json:"price"`
	PriceNoCommission *json.Number `json:"price_without_commission"`
	Commission        *json.Number `json:"commission"`
}

// clientReturn is a return of a posting.
type clientReturn struct {
	id            int64
	postingNumber string
	orderNumber   string
	schema        string
	kind          string
	reason        string
	product       returnProduct
	currency      string
	status        returnStatus
	changedAt     time.Time
	returnedAt    time.Time
}

type returnRequest struct {
	ID            int64         `json:"id"`
	PostingNumber string        `json:"posting_number"`
	OrderNumber   string        `json:"order_number"`
	Schema        string        `json:"schema"`
	Type          string        `json:"type"`
	Reason        string        `json:"reason"`
	Product       returnProduct `json:"product"`
	Currency      string        `json:"currency"`
	Status        *returnStatus `json:"status"`
	ChangeMoment  *time.Time    `json:"change_moment"`
	ReturnDate    *time.Time    `json:"return_date"`
}

// addReturn makes a return of a posting's product. What the call leaves out: the number (the next one), the order number (the
// posting's number without its last part), the scheme (FBS), the currency (RUB), the status (defaultReturnStatus*) and the moments
// (now). The posting need not exist at the fake: a return stands by itself in Ozon's list.
func (st *state) addReturn(in returnRequest) error {
	switch {
	case in.PostingNumber == "":
		return errors.New("posting_number is required")
	case !slices.Contains(returnTypes, in.Type):
		return fmt.Errorf("the type %q is not one of %q", in.Type, returnTypes)
	case in.Schema != "" && !slices.Contains(returnSchemes, in.Schema):
		return fmt.Errorf("the scheme %q is not one of %q", in.Schema, returnSchemes)
	case in.Product.SKU <= 0 || in.Product.Quantity < 1:
		return fmt.Errorf("a return needs a product with a SKU and at least 1 unit, got the SKU %d and the quantity %d", in.Product.SKU, in.Product.Quantity)
	case slices.ContainsFunc(st.returns, func(r *clientReturn) bool { return r.id == in.ID && in.ID != 0 }):
		return fmt.Errorf("the return %d exists", in.ID)
	}

	for _, amount := range []*json.Number{in.Product.Price, in.Product.PriceNoCommission, in.Product.Commission} {
		if amount == nil {
			continue
		}

		if _, err := amount.Float64(); err != nil {
			return fmt.Errorf("the amount %q is not a number", amount.String())
		}
	}

	r := &clientReturn{
		id: in.ID, postingNumber: in.PostingNumber, orderNumber: in.OrderNumber, schema: in.Schema, kind: in.Type, reason: in.Reason,
		product: in.Product, currency: in.Currency, changedAt: st.now(), returnedAt: st.now(),
		status: returnStatus{ID: defaultReturnStatusID, DisplayName: defaultReturnStatusName, SysName: defaultReturnStatusSys},
	}

	if r.id == 0 {
		r.id = returnNumberBase + int64(len(st.returns)) + 1
	}

	if r.orderNumber == "" {
		r.orderNumber, _, _ = strings.Cut(in.PostingNumber, "-")
	}

	if r.schema == "" {
		r.schema = "FBS"
	}

	if r.currency == "" {
		r.currency = defaultCurrency
	}

	if in.Status != nil {
		r.status = *in.Status
	}

	if in.ChangeMoment != nil {
		r.changedAt = in.ChangeMoment.UTC()
	}

	if in.ReturnDate != nil {
		r.returnedAt = in.ReturnDate.UTC()
	}

	st.returns = append(st.returns, r)

	return nil
}

// The shapes of the answer.
type (
	wireReturnMoney struct {
		CurrencyCode string       `json:"currency_code"`
		Price        *json.Number `json:"price,omitempty"`
	}
	wireReturnProduct struct {
		SKU               int64            `json:"sku"`
		OfferID           string           `json:"offer_id"`
		Name              string           `json:"name"`
		Quantity          int              `json:"quantity"`
		Price             *wireReturnMoney `json:"price,omitempty"`
		PriceNoCommission *wireReturnMoney `json:"price_without_commission,omitempty"`
		Commission        *wireReturnMoney `json:"commission,omitempty"`
	}
	wireReturn struct {
		ID            int64             `json:"id"`
		PostingNumber string            `json:"posting_number"`
		OrderNumber   string            `json:"order_number"`
		Schema        string            `json:"schema"`
		Type          string            `json:"type"`
		Reason        string            `json:"return_reason_name"`
		Product       wireReturnProduct `json:"product"`
		Logistic      struct {
			ReturnDate time.Time `json:"return_date"`
		} `json:"logistic"`
		Visual struct {
			ChangeMoment time.Time    `json:"change_moment"`
			Status       returnStatus `json:"status"`
		} `json:"visual"`
	}
	wireReturns struct {
		Returns []wireReturn `json:"returns"`
		HasNext bool         `json:"has_next"`
	}
)

// moneyOf writes an amount of a return in the currency of the return; an amount not given is left out.
func moneyOf(amount *json.Number, currency string) *wireReturnMoney {
	if amount == nil {
		return nil
	}

	return &wireReturnMoney{CurrencyCode: currency, Price: amount}
}

func (r *clientReturn) wire() wireReturn {
	out := wireReturn{
		ID: r.id, PostingNumber: r.postingNumber, OrderNumber: r.orderNumber, Schema: r.schema, Type: r.kind, Reason: r.reason,
		Product: wireReturnProduct{
			SKU: r.product.SKU, OfferID: r.product.OfferID, Name: r.product.Name, Quantity: r.product.Quantity,
			Price: moneyOf(r.product.Price, r.currency), PriceNoCommission: moneyOf(r.product.PriceNoCommission, r.currency),
			Commission: moneyOf(r.product.Commission, r.currency),
		},
	}

	out.Logistic.ReturnDate = r.returnedAt
	out.Visual.ChangeMoment, out.Visual.Status = r.changedAt, r.status

	return out
}

// returnsPeriod reads the period of one of the three date filters: both ends are needed; no longest period is documented
// (OSM E: «A longest period and how far back: not documented»), so the fake allows any.
func returnsPeriod(from, to *time.Time) (period, error) {
	switch {
	case from == nil || to == nil:
		return period{}, errPeriodIncomplete
	case to.Before(*from):
		return period{}, errPeriodBackwards
	}

	return period{from: *from, to: *to}, nil
}

// /v1/returns/list (ReturnsList): returns filtered by exactly one of the three date filters — «Используйте только один фильтр в
// запросе: logistic_return_date, storage_tariffication_start_date или visual_status_change_moment, иначе вернётся ошибка» — the
// fake also refuses a request with none, as it does a list that does not say which period it means. `limit` is required, up to
// 500; `last_id` is the number of the last return of the page before: the returns come in the order of their numbers.
//
// The fake keeps no start of the storage tariff, so a request filtered by it holds nothing.
func (c *call) returnsList() {
	var req ozonapi.V1GetReturnsListRequest
	if !c.body(&req) {
		return
	}

	filter := deref(req.Filter)

	var (
		given int
		holds func(*clientReturn) bool
		err   error
		span  period
	)

	if f := filter.LogisticReturnDate; f != nil {
		given++

		if span, err = returnsPeriod(f.TimeFrom, f.TimeTo); err == nil {
			holds = func(r *clientReturn) bool { return span.holds(r.returnedAt) }
		}
	}

	if f := filter.VisualStatusChangeMoment; f != nil {
		given++

		if span, err = returnsPeriod(f.TimeFrom, f.TimeTo); err == nil {
			holds = func(r *clientReturn) bool { return span.holds(r.changedAt) }
		}
	}

	if f := filter.StorageTarifficationStartDate; f != nil {
		given++

		if _, err = returnsPeriod(f.TimeFrom, f.TimeTo); err == nil {
			holds = func(*clientReturn) bool { return false }
		}
	}

	switch {
	case given != 1:
		badRequest(c.w, "use only one of the date filters: logistic_return_date, storage_tariffication_start_date or visual_status_change_moment")

		return
	case err != nil:
		badRequest(c.w, "the period: "+err.Error())

		return
	case deref(req.LastId) < 0:
		badRequest(c.w, "last_id cannot be negative")

		return
	}

	size, ok := c.pageSize(int64(req.Limit), largestReturnsPage, true)
	if !ok {
		return
	}

	var rest []*clientReturn

	for _, r := range c.st.sortedReturns() {
		if r.id > deref(req.LastId) && holds(r) {
			rest = append(rest, r)
		}
	}

	out := wireReturns{Returns: []wireReturn{}, HasNext: len(rest) > size}
	if out.HasNext {
		rest = rest[:size]
	}

	for _, r := range rest {
		out.Returns = append(out.Returns, r.wire())
	}

	c.json(http.StatusOK, out)
}

// sortedReturns are the returns in the order of their numbers.
func (st *state) sortedReturns() []*clientReturn {
	list := slices.Clone(st.returns)
	slices.SortFunc(list, func(a, b *clientReturn) int { return cmp.Compare(a.id, b.id) })

	return list
}
