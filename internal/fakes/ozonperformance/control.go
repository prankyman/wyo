package ozonperformance

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
)

// The control calls of the fake (every one is a POST with a JSON body, as the key of fakekit.Control — the client ID — acts for one
// client; the calls the kit gives, /__control/health, /reset, /calls and /faults, are not listed):
//
//	/__control/setup          client_secret, token_seconds (the end of a token, 1800), report_looks (how many looks a report takes
//	                          to be done, 3), campaign_page (the largest page of the list of campaigns, 100): sets the client up,
//	                          so that its token can be asked
//	/__control/campaigns      id, title, adv_object_type (SKU, BANNER, SEARCH_PROMO, VIDEO_BANNER), payment_type (CPC, CPM, CPO),
//	                          state: adds a campaign
//	/__control/advertise      day, campaign (made when empty), kopecks (what was billed, 10000), bonus (the part paid by bonuses,
//	                          2000), clicked (the part tied to a product, 3000), sku (that product, 2001), views (100), clicks (10),
//	                          to_cart (4), orders (2), sales (the sum of the orders, kopecks, 150000): makes a campaign run on a
//	                          day and answers its number; with clicked 0 no part is tied to a product (and it has no statistics of
//	                          one)
//	/__control/order-spend    day, order, sku, article, kopecks, report (selected, all or both): spend of a pay-per-order campaign
//	                          on an order, which the report or the reports named list
//	/__control/refuse-secret  makes the cabinet refuse the client's secret from now on, as a key that was deleted would be
//	/__control/expire-tokens  ends every token the client has: the next call with one is refused
//	/__control/report-error   text: the reports made from now on end in ERROR with those words (empty: they end in OK)
//	/__control/exports        (GET) how many exports were started and how many of them started while another was going
//
// The amounts of the made-up day are the fake's choice, not Ozon's.
const (
	defaultBilled  = 10000
	defaultBonus   = 2000
	defaultClicked = 3000
	defaultSKU     = "2001"

	// The statistics of a product a campaign made run has (OPA 4.3): the fake's choice, not Ozon's.
	defaultViews  = 100
	defaultClicks = 10
	defaultToCart = 4
	defaultOrders = 2
	defaultSales  = 150000
)

func (s *Server) controlRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/__control/setup", fakekit.ControlCall(s.kit, (*state).setUp))
	mux.HandleFunc("/__control/campaigns", fakekit.ControlCall(s.kit, (*state).addCampaign))
	mux.HandleFunc("/__control/advertise", fakekit.ControlCall(s.kit, (*state).advertise))
	mux.HandleFunc("/__control/order-spend", fakekit.ControlCall(s.kit, (*state).addOrderSpend))
	mux.HandleFunc("/__control/refuse-secret", fakekit.ControlCall(s.kit, (*state).refuseSecret))
	mux.HandleFunc("/__control/expire-tokens", fakekit.ControlCall(s.kit, (*state).expireTokens))
	mux.HandleFunc("/__control/report-error", fakekit.ControlCall(s.kit, (*state).failReports))
	mux.HandleFunc("/__control/exports", s.controlExports)
	mux.HandleFunc("/__control/", func(w http.ResponseWriter, _ *http.Request) {
		fakekit.ControlError(w, http.StatusNotFound, "no such control call")
	})
}

type setupRequest struct {
	ClientSecret  string `json:"client_secret"`
	TokenSeconds  int    `json:"token_seconds"`
	ReportLooks   int    `json:"report_looks"`
	CampaignsPage int    `json:"campaign_page"`
}

// setUp sets the client up: its secret, which a token is asked with, and the numbers the fake chooses.
func (st *state) setUp(in setupRequest) (any, error) {
	if in.ClientSecret == "" {
		return nil, errors.New("client_secret is required: a client without a secret can ask for no token")
	}

	if in.TokenSeconds < 0 || in.ReportLooks < 0 || in.CampaignsPage < 0 {
		return nil, errors.New("token_seconds, report_looks and campaign_page are not below zero")
	}

	st.secret, st.refused = in.ClientSecret, false

	if in.TokenSeconds > 0 {
		st.tokenSeconds = in.TokenSeconds
	}

	if in.ReportLooks > 0 {
		st.looks = in.ReportLooks
	}

	if in.CampaignsPage > 0 {
		st.campaignPage = in.CampaignsPage
	}

	return nil, nil //nolint:nilnil // a control call that gives no answer
}

type campaignRequest struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	AdvObjectType string `json:"adv_object_type"`
	PaymentType   string `json:"payment_type"`
	State         string `json:"state"`
}

// addCampaign adds a campaign; a campaign of a number the client has is refused.
func (st *state) addCampaign(in campaignRequest) (any, error) {
	id := in.ID
	if id == "" {
		id = st.nextCampaignID()
	}

	if st.campaignOf(id) != nil {
		return nil, fmt.Errorf("the campaign %s exists", id)
	}

	camp := &campaign{id: id, title: in.Title, objectType: in.AdvObjectType, paymentType: in.PaymentType, state: in.State}

	if camp.title == "" {
		camp.title = "Кампания " + id
	}

	if camp.objectType == "" {
		camp.objectType = "SKU"
	}

	if camp.paymentType == "" {
		camp.paymentType = "CPC"
	}

	if camp.state == "" {
		camp.state = "CAMPAIGN_STATE_RUNNING"
	}

	st.campaigns = append(st.campaigns, camp)

	return map[string]string{"campaign": id}, nil
}

type advertiseRequest struct {
	Day      string `json:"day"`
	Campaign string `json:"campaign"`
	Kopecks  *int64 `json:"kopecks"`
	Bonus    *int64 `json:"bonus"`
	Clicked  *int64 `json:"clicked"`
	SKU      string `json:"sku"`
	Views    *int64 `json:"views"`
	Clicks   *int64 `json:"clicks"`
	ToCart   *int64 `json:"to_cart"`
	Orders   *int64 `json:"orders"`
	Sales    *int64 `json:"sales"`
}

// advertise makes a campaign run on a day: billed for kopecks, bonus of it paid by the bonuses, the rest from the subscriber account,
// and clicked of it tied to the product sku. A day of the future is refused: the cabinet has no spend for it.
func (st *state) advertise(in advertiseRequest) (any, error) {
	if _, err := time.Parse(time.DateOnly, in.Day); err != nil {
		return nil, fmt.Errorf("day %q is not YYYY-MM-DD", in.Day)
	}

	if in.Day > st.today() {
		return nil, fmt.Errorf("the day %s has not come: the cabinet has no spend for it", in.Day)
	}

	id := in.Campaign
	if id == "" {
		made, err := st.addCampaign(campaignRequest{})
		if err != nil {
			return nil, err
		}

		id = made.(map[string]string)["campaign"] //nolint:forcetypeassert,errcheck // addCampaign answers this map
	}

	if st.campaignOf(id) == nil {
		return nil, fmt.Errorf("there is no campaign %s", id)
	}

	billed, bonus, clicked := valueOr(in.Kopecks, defaultBilled), valueOr(in.Bonus, defaultBonus), valueOr(in.Clicked, defaultClicked)

	if bonus > billed || clicked > billed || billed < 0 || bonus < 0 || clicked < 0 {
		return nil, errors.New("the bonus and the clicked part are not below zero and not above what was billed")
	}

	stats := clickRow{
		views: valueOr(in.Views, defaultViews), clicks: valueOr(in.Clicks, defaultClicks), toCart: valueOr(in.ToCart, defaultToCart),
		orders: valueOr(in.Orders, defaultOrders), sales: valueOr(in.Sales, defaultSales),
	}

	if stats.views < 0 || stats.clicks < 0 || stats.toCart < 0 || stats.orders < 0 || stats.sales < 0 {
		return nil, errors.New("views, clicks, to_cart, orders and sales are not below zero")
	}

	st.expenses = append(st.expenses, expenseRow{campaign: id, day: in.Day, kopecks: billed, subscriber: billed - bonus, bonus: bonus})

	if clicked > 0 {
		sku := in.SKU
		if sku == "" {
			sku = defaultSKU
		}

		stats.campaign, stats.day, stats.sku, stats.kopecks = id, in.Day, sku, clicked
		st.clicks = append(st.clicks, stats)
	}

	return map[string]string{"campaign": id}, nil
}

func valueOr(p *int64, fallback int64) int64 {
	if p == nil {
		return fallback
	}

	return *p
}

type orderSpendRequest struct {
	Day     string `json:"day"`
	Order   string `json:"order"`
	SKU     string `json:"sku"`
	Article string `json:"article"`
	Kopecks int64  `json:"kopecks"`
	Report  string `json:"report"`
}

// addOrderSpend adds spend of a pay-per-order campaign on an order to the report or the reports named.
func (st *state) addOrderSpend(in orderSpendRequest) (any, error) {
	if _, err := time.Parse(time.DateOnly, in.Day); err != nil {
		return nil, fmt.Errorf("day %q is not YYYY-MM-DD", in.Day)
	}

	switch in.Report {
	case reportSelected, reportAll, reportBoth:
	default:
		return nil, fmt.Errorf("report %q is not %q, %q or %q", in.Report, reportSelected, reportAll, reportBoth)
	}

	if in.Order == "" || in.SKU == "" || in.Kopecks <= 0 {
		return nil, errors.New("order, sku and kopecks (above zero) are required")
	}

	st.orders = append(st.orders, orderRow{report: in.Report, day: in.Day, order: in.Order, sku: in.SKU, article: in.Article, kopecks: in.Kopecks})

	return nil, nil //nolint:nilnil // a control call that gives no answer
}

type noRequest struct{}

func (st *state) refuseSecret(noRequest) (any, error) {
	st.refused = true

	return nil, nil //nolint:nilnil // a control call that gives no answer
}

func (st *state) expireTokens(noRequest) (any, error) {
	for token := range st.tokens {
		st.tokens[token] = st.now().Add(-time.Second)
	}

	return nil, nil //nolint:nilnil // a control call that gives no answer
}

type reportErrorRequest struct {
	Text string `json:"text"`
}

func (st *state) failReports(in reportErrorRequest) (any, error) {
	st.failure = in.Text

	return nil, nil //nolint:nilnil // a control call that gives no answer
}

// controlExports answers how many exports the client started, and how many of those started while another was going.
func (s *Server) controlExports(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		fakekit.ControlError(w, http.StatusMethodNotAllowed, "method not allowed")

		return
	}

	var started, overlaps int

	s.kit.Use(s.kit.KeyOf(r), func(st *state) { started, overlaps = st.exports, st.overlaps })

	fakekit.JSON(w, http.StatusOK, map[string]int{"started": started, "overlaps": overlaps})
}
