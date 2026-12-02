package ozon

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/prankyman/wyo/internal/marketplace/ozon/ozonapi"
)

// The money of the postings (Plan 10; OSM C of .agents/research/ozon-sales-and-money-check-2026-12-02.md). Three answers carry it
// when the request says «with.financial_data: true», each in its own shape (the description file):
//   - the lists of FBS postings (/v4/posting/fbs/list and /v4/posting/fbs/unfulfilled/list): per product `product_id` (the SKU),
//     `quantity`, `price`, `old_price`, `payout`, `customer_price` {amount (a text), currency} and `commission` {amount, currency,
//     percent};
//   - /v3/posting/fbs/get: the same with flat names — `customer_price` a number, `commission_amount`, `commission_percent`,
//     `commissions_currency_code`, `currency_code`, `customer_currency_code`;
//   - /v3/posting/fbo/list: `product_id`, `price`, `old_price`, `payout` and `commission` — no `quantity` and no `customer_price`.
//
// Whether `price`, `old_price` and `payout` are per unit or per line is not documented (OSM gap 9): the fake writes the numbers a
// control call gave it and calls them nothing. An amount a control call leaves out is left out of the answer, as Ozon does when it
// has not filled it in (the fake's choice, not Ozon's: when it fills `payout` in is not documented either).

// financeLine is the money of one product of a posting as a control call gives it. Each amount is a decimal number or its text
// ("1234.50"); an amount that is not given is left out of every answer. Currency is the seller's currency (RUB when left out) and
// CustomerCurrency the buyer's (the seller's when left out).
type financeLine struct {
	SKU               int64        `json:"sku"`
	Price             *json.Number `json:"price"`
	OldPrice          *json.Number `json:"old_price"`
	CustomerPrice     *json.Number `json:"customer_price"`
	Commission        *json.Number `json:"commission"`
	CommissionPercent int64        `json:"commission_percent"`
	Payout            *json.Number `json:"payout"`
	Currency          string       `json:"currency"`
	CustomerCurrency  string       `json:"customer_currency"`
}

// defaultCurrency is the currency of a line that names none: Ozon's cabinet works in roubles unless it is set otherwise
// (`currency_code`: «Совпадает с валютой, которая установлена в настройках личного кабинета»).
const defaultCurrency = "RUB"

// currencies are the seller's currency and the buyer's of a line.
func (f financeLine) currencies() (seller, customer string) {
	seller = f.Currency
	if seller == "" {
		seller = defaultCurrency
	}

	customer = f.CustomerCurrency
	if customer == "" {
		customer = seller
	}

	return seller, customer
}

// financeOf is the money a posting has for a product: the control call's line, or a line that gives the product and no amount.
func financeOf(lines []financeLine, sku int64) financeLine {
	for _, l := range lines {
		if l.SKU == sku {
			return l
		}
	}

	return financeLine{SKU: sku}
}

// checkFinance refuses the money of a product the posting does not have, of one product twice, and an amount that is not a number.
func checkFinance(lines []financeLine, items []lineItem) error {
	seen := map[int64]bool{}

	for _, l := range lines {
		switch {
		case !slices.ContainsFunc(items, func(it lineItem) bool { return it.SKU == l.SKU }):
			return fmt.Errorf("the posting does not have the SKU %d of the money given", l.SKU)
		case seen[l.SKU]:
			return fmt.Errorf("the money of the SKU %d is given twice", l.SKU)
		}

		seen[l.SKU] = true

		for _, amount := range []*json.Number{l.Price, l.OldPrice, l.CustomerPrice, l.Commission, l.Payout} {
			if amount == nil {
				continue
			}

			if _, err := amount.Float64(); err != nil {
				return fmt.Errorf("the amount %q is not a number", amount.String())
			}
		}
	}

	return nil
}

// The shapes of the financial data. A pointer left nil is an amount that is left out of the answer.
type (
	wireFinance[P any] struct {
		Products []P `json:"products"`
	}
	wirePostingMoney struct {
		Amount   string `json:"amount"`
		Currency string `json:"currency"`
	}
	wireCommission struct {
		Amount   *json.Number `json:"amount"`
		Currency string       `json:"currency"`
		Percent  int64        `json:"percent"`
	}
	wireProductList struct {
		ProductID     int64             `json:"product_id"`
		Quantity      int               `json:"quantity"`
		Price         *json.Number      `json:"price,omitempty"`
		OldPrice      *json.Number      `json:"old_price,omitempty"`
		Payout        *json.Number      `json:"payout,omitempty"`
		CustomerPrice *wirePostingMoney `json:"customer_price,omitempty"`
		Commission    *wireCommission   `json:"commission,omitempty"`
	}
	wireProductGet struct {
		ProductID               int64        `json:"product_id"`
		Quantity                int          `json:"quantity"`
		Price                   *json.Number `json:"price,omitempty"`
		OldPrice                *json.Number `json:"old_price,omitempty"`
		Payout                  *json.Number `json:"payout,omitempty"`
		CustomerPrice           *json.Number `json:"customer_price,omitempty"`
		CommissionAmount        *json.Number `json:"commission_amount,omitempty"`
		CommissionPercent       int64        `json:"commission_percent,omitempty"`
		CommissionsCurrencyCode string       `json:"commissions_currency_code,omitempty"`
		CurrencyCode            string       `json:"currency_code"`
		CustomerCurrencyCode    string       `json:"customer_currency_code"`
	}
	wireProductFBO struct {
		ProductID  int64           `json:"product_id"`
		Price      *json.Number    `json:"price,omitempty"`
		OldPrice   *json.Number    `json:"old_price,omitempty"`
		Payout     *json.Number    `json:"payout,omitempty"`
		Commission *wireCommission `json:"commission,omitempty"`
	}
)

// commissionOf is the commission of a line as the lists write it: an object, or none when no amount was given.
func (f financeLine) commissionOf() *wireCommission {
	if f.Commission == nil {
		return nil
	}

	seller, _ := f.currencies()

	return &wireCommission{Amount: f.Commission, Currency: seller, Percent: f.CommissionPercent}
}

// financeOfList writes the money of the lists of FBS postings: a product for each of the posting's.
func financeOfList(items []lineItem, lines []financeLine) wireFinance[wireProductList] {
	out := wireFinance[wireProductList]{Products: make([]wireProductList, len(items))}

	for i, it := range items {
		f := financeOf(lines, it.SKU)
		_, customer := f.currencies()

		p := wireProductList{
			ProductID: it.SKU, Quantity: it.Quantity, Price: f.Price, OldPrice: f.OldPrice, Payout: f.Payout, Commission: f.commissionOf(),
		}
		if f.CustomerPrice != nil {
			p.CustomerPrice = &wirePostingMoney{Amount: f.CustomerPrice.String(), Currency: customer}
		}

		out.Products[i] = p
	}

	return out
}

// financeOfGet writes the money of /v3/posting/fbs/get.
func financeOfGet(items []lineItem, lines []financeLine) wireFinance[wireProductGet] {
	out := wireFinance[wireProductGet]{Products: make([]wireProductGet, len(items))}

	for i, it := range items {
		f := financeOf(lines, it.SKU)
		seller, customer := f.currencies()

		p := wireProductGet{
			ProductID: it.SKU, Quantity: it.Quantity, Price: f.Price, OldPrice: f.OldPrice, Payout: f.Payout, CustomerPrice: f.CustomerPrice,
			CommissionAmount: f.Commission, CommissionPercent: f.CommissionPercent, CurrencyCode: seller, CustomerCurrencyCode: customer,
		}
		if f.Commission != nil {
			p.CommissionsCurrencyCode = seller
		}

		out.Products[i] = p
	}

	return out
}

// financeOfFBO writes the money of /v3/posting/fbo/list.
func financeOfFBO(items []lineItem, lines []financeLine) wireFinance[wireProductFBO] {
	out := wireFinance[wireProductFBO]{Products: make([]wireProductFBO, len(items))}

	for i, it := range items {
		f := financeOf(lines, it.SKU)
		out.Products[i] = wireProductFBO{ProductID: it.SKU, Price: f.Price, OldPrice: f.OldPrice, Payout: f.Payout, Commission: f.commissionOf()}
	}

	return out
}

// wirePostingsV4 is the answer of /v4/posting/fbs/list: «postings», «cursor» and «has_next», and no count.
type wirePostingsV4 struct {
	Postings []wirePosting `json:"postings"`
	Cursor   string        `json:"cursor"`
	HasNext  bool          `json:"has_next"`
}

// changed is the moment a posting's status last changed: the moment of the change a control call made, or the moment the posting
// was processed when its status was never changed.
func (p *posting) changed() time.Time {
	if p.changedAt.IsZero() {
		return p.inProcessAt
	}

	return p.changedAt
}

// /v4/posting/fbs/list (PostingFbsList): «Возвращает список отправлений за указанный период времени — он должен быть не больше
// одного года». The request needs `filter.since` and `filter.to` and a `limit` of 1 to 100. Narrowed by `filter.statuses` (every
// status when none is named) and by `filter.last_changed_status_date`, «Период, в который последний раз изменялся статус у
// отправлений», each end of which is optional here. With `with.financial_data` each posting carries its money.
//
// What `since` and `to` compare is not documented (OSM gap 8): the fake compares them with the moment the posting was processed
// (`in_process_at`), as the FBO list is compared with the creation — the fake's choice, not Ozon's. A period longer than a year is
// refused with the word of the FBO list, PERIOD_IS_TOO_LONG: the word of this method is not documented.
func (c *call) fbsList() {
	var req ozonapi.PostingV4PostingFbsListRequest
	if !c.body(&req) {
		return
	}

	filter := req.Filter

	if filter.Since.IsZero() || filter.To.IsZero() {
		badRequest(c.w, "give the period, since and to")

		return
	}

	span, _, err := readPeriod(&filter.Since, &filter.To)

	switch {
	case errors.Is(err, errPeriodTooLong):
		badRequest(c.w, periodTooLong)

		return
	case err != nil:
		badRequest(c.w, "the period: "+err.Error())

		return
	}

	statuses, ok := c.statusFilter(deref(filter.Statuses), fbsStatuses, fbsStatuses)
	if !ok {
		return
	}

	size, ok := c.pageSize(req.Limit, largestPostingsPage, true)
	if !ok {
		return
	}

	var matching []*posting

	for _, p := range c.st.postings {
		if slices.Contains(statuses, p.status) && span.holds(p.inProcessAt) && changedInside(p.changed(), filter.LastChangedStatusDate) {
			matching = append(matching, p)
		}
	}

	page, next, err := paged(matching, func(p *posting) int { return p.seq }, deref(req.Cursor), size)
	if err != nil {
		badRequest(c.w, err.Error())

		return
	}

	withFinance := req.With != nil && deref(req.With.FinancialData)
	out := wirePostingsV4{Postings: make([]wirePosting, len(page)), Cursor: next, HasNext: next != ""}

	for i, p := range page {
		out.Postings[i] = c.st.wire(p, true, withFinance)
	}

	c.json(http.StatusOK, out)
}

// changedInside says whether the moment of a change lies inside the period a request named; a period not named holds every moment,
// and an end not named is no limit.
func changedInside(moment time.Time, period *ozonapi.PostingV4PostingFbsListRequestFilterLastChangedStatusDate) bool {
	if period == nil {
		return true
	}

	return (period.From == nil || !moment.Before(*period.From)) && (period.To == nil || !moment.After(*period.To))
}

// The control calls of the money of the postings, besides the ones of control.go (which also take `finance` and the moment of a
// change where they are named there):
//
//	POST /__control/fbo-postings/status   posting_number, status (one of the FBO statuses), finance [{sku, price, old_price,
//	                                      customer_price, commission, commission_percent, payout, currency, customer_currency}]: the
//	                                      posting's new status, and its money when `finance` is given (kept as it was when it is not)
func (s *Server) salesControlRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /__control/fbo-postings/status", controlCall(s, (*state).setFBOStatus))
	mux.HandleFunc("POST /__control/returns", controlCall(s, (*state).addReturn))
}

type fboStatusRequest struct {
	PostingNumber string        `json:"posting_number"`
	Status        string        `json:"status"`
	Finance       []financeLine `json:"finance"`
}

// setFBOStatus gives an FBO posting a new status and, when the call names any, its money.
func (st *state) setFBOStatus(in fboStatusRequest) error {
	i := slices.IndexFunc(st.fbo, func(p *fboPosting) bool { return p.number == in.PostingNumber })

	switch {
	case i < 0:
		return fmt.Errorf("the FBO posting %q does not exist", in.PostingNumber)
	case !slices.Contains(fboStatuses, in.Status):
		return fmt.Errorf("the FBO status %q does not exist", in.Status)
	}

	if err := checkFinance(in.Finance, st.fbo[i].items); err != nil {
		return err
	}

	st.fbo[i].status = in.Status

	if in.Finance != nil {
		st.fbo[i].finance = in.Finance
	}

	return nil
}
