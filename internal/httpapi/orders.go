package httpapi

import (
	"net/http"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/prankyman/wyo/internal/httpapi/gen"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/sales"
	"github.com/prankyman/wyo/internal/store"
)

// period turns a filter's dates — days of the time zone the owner chose, both included — into the first moment and the
// moment after the last; an absent date does not narrow.
func (a *api) period(from, to *openapi_types.Date) (time.Time, time.Time) {
	day := func(d openapi_types.Date, after int) time.Time {
		return time.Date(d.Year(), d.Month(), d.Day()+after, 0, 0, 0, 0, a.deps.Zone.Location())
	}

	var first, after time.Time

	if from != nil {
		first = day(*from, 0)
	}

	if to != nil {
		after = day(*to, 1)
	}

	return first, after
}

// pageOf reads a page number: absent is the first, below 1 is a bad request.
func pageOf(page *int) (int, bool) {
	if page == nil {
		return 1, true
	}

	return *page, *page >= 1
}

// valueOf is the value a pointer points at, or the zero value.
func valueOf[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}

	return *p
}

func statusBody(seller, marketplaceWords string) gen.MarketplaceStatus {
	return gen.MarketplaceStatus{Seller: text(seller), Marketplace: text(marketplaceWords)}
}

// cancelledBy is who cancelled an order, or nil when nobody did.
func cancelledBy(who string) *gen.CancelledBy {
	if who == "" {
		return nil
	}

	by := gen.CancelledBy(who)

	return &by
}

func orderBody(v store.OrderView) gen.Order {
	return gen.Order{
		Id: v.ID, AccountId: v.AccountID, AccountName: v.AccountName, Marketplace: v.Marketplace, Scheme: schemeOf(v),
		Number: v.Number, Basket: text(v.Basket), Warehouse: text(v.Warehouse), Lines: linesBody(v.Lines), CreatedAt: v.CreatedAt,
		DeadlineAt: moment(v.DeadlineAt), ShipBy: moment(v.ShipBy), ParentNumber: text(v.Parent), State: gen.OrderState(v.State),
		CancelledBy: cancelledBy(v.CancelledBy), MarketplaceStatus: statusBody(v.SellerStatus, v.MarketplaceStatus),
		UpdatedAt: moment(v.UpdatedAt), Parts: optionalWords(v.Parts), Test: v.Test, WarehouseText: text(v.WarehouseText),
	}
}

// schemeOf is the scheme the API shows: the marketplace's own name of it when it has one, otherwise the connector's.
func schemeOf(v store.OrderView) gen.OrderScheme {
	if v.SchemeName != "" {
		return gen.OrderScheme(v.SchemeName)
	}

	return gen.OrderScheme(v.Scheme)
}

// optionalWords is a list the API leaves out when it is empty.
func optionalWords(list []string) *[]string {
	if len(list) == 0 {
		return nil
	}

	return &list
}

// linesBody is an order's products as the API gives them.
func linesBody(lines []store.OrderLine) []gen.OrderLine {
	out := make([]gen.OrderLine, 0, len(lines))
	for _, l := range lines {
		out = append(out, gen.OrderLine{
			ProductId: text(l.ProductID), Article: text(l.Article), Name: text(l.Name), Barcodes: words(l.Barcodes), Kind: text(l.Kind),
			Brand: text(l.Brand), Size: text(l.Size), Quantity: l.Quantity, BuyerPrice: l.BuyerPrice, SellerPrice: l.SellerPrice,
			Currency: text(l.Currency),
		})
	}

	return out
}

// ListOrders answers GET /api/v1/orders.
func (a *api) ListOrders(w http.ResponseWriter, r *http.Request, params gen.ListOrdersParams) {
	page, ok := pageOf(params.Page)
	if !ok || (params.Scheme != nil && !params.Scheme.Valid()) || (params.State != nil && !params.State.Valid()) ||
		(params.Test != nil && !params.Test.Valid()) {
		BadRequest(w, r, nil)

		return
	}

	from, before := a.period(params.From, params.To)
	filter := store.OrderFilter{
		AccountID: valueOf(params.Account), Scheme: string(valueOf(params.Scheme)), State: string(valueOf(params.State)),
		CreatedFrom: from, CreatedBefore: before, Search: valueOf(params.Q), Page: page, Test: string(valueOf(params.Test)),
	}

	if valueOf(params.Attention) {
		filter.AttentionAt = a.deps.Clock.Now()
	}

	q := a.deps.Store.Read()

	list, err := q.OrderViews(r.Context(), filter)
	if err != nil {
		a.fail(w, r, err)

		return
	}

	total, err := q.CountOrderViews(r.Context(), filter)
	if err != nil {
		a.fail(w, r, err)

		return
	}

	views, err := a.deps.Exchange.Views(r.Context(), list)
	if err != nil {
		a.fail(w, r, err)

		return
	}

	products, err := q.AllProducts(r.Context())
	if err != nil {
		a.fail(w, r, err)

		return
	}

	c := sales.NewCatalogue(products)
	body := gen.OrderList{Orders: make([]gen.Order, 0, len(list)), Total: int(total), Page: page, PageSize: store.DefaultPageSize}

	for _, v := range list {
		order := orderBody(v)
		if view, ok := views[v.ID]; ok {
			order.Exchange = exchangeBody(view)
		}

		if order.Payout, err = a.orderPayout(r.Context(), v, c); err != nil {
			a.fail(w, r, err)

			return
		}

		body.Orders = append(body.Orders, order)
	}

	writeJSON(w, http.StatusOK, body)
}

// GetOrder answers GET /api/v1/orders/{id}.
func (a *api) GetOrder(w http.ResponseWriter, r *http.Request, id int64) {
	a.writeOrder(w, r, id, http.StatusOK)
}

// writeOrder answers with one order, the history of its states and its exchange.
func (a *api) writeOrder(w http.ResponseWriter, r *http.Request, id int64, status int) {
	q := a.deps.Store.Read()

	v, err := q.OrderView(r.Context(), id)
	if err != nil {
		a.fail(w, r, err)

		return
	}

	events, err := q.OrderEvents(r.Context(), id)
	if err != nil {
		a.fail(w, r, err)

		return
	}

	details, has, err := a.deps.Exchange.Details(r.Context(), v)
	if err != nil {
		a.fail(w, r, err)

		return
	}

	body := gen.OrderDetails{Order: orderBody(v), Events: make([]gen.OrderEvent, 0, len(events)), Parts: words(v.Parts)}
	if has {
		parcels, err := q.ParcelsOf(r.Context(), id)
		if err != nil {
			a.fail(w, r, err)

			return
		}

		body.Order.Exchange = exchangeBody(details.View)
		body.Exchange = exchangeDetailsBody(details, parcels)
	}
	products, err := q.AllProducts(r.Context())
	if err != nil {
		a.fail(w, r, err)

		return
	}

	if body.Order.Payout, err = a.orderPayout(r.Context(), v, sales.NewCatalogue(products)); err != nil {
		a.fail(w, r, err)

		return
	}

	body.OwnWindowDays = a.ownWindowDays(v)

	for _, e := range events {
		body.Events = append(body.Events, gen.OrderEvent{
			At: e.At, State: gen.OrderState(e.State), CancelledBy: cancelledBy(e.CancelledBy),
			MarketplaceStatus: statusBody(e.SellerStatus, e.MarketplaceStatus), Source: e.Source,
		})
	}

	writeJSON(w, status, body)
}

// ownWindowDays is how many days back the marketplace's daily reading of its own warehouse reaches, when this order of
// that warehouse is older and its state is not final: the marketplace no longer tells the wyo server its state.
func (a *api) ownWindowDays(v store.OrderView) *int {
	adapter, ok := a.deps.Marketplaces.Get(v.Marketplace)
	if !ok || v.Scheme != string(marketplace.SchemeFBO) {
		return nil
	}

	window := adapter.Describe().OwnOrdersWindow
	final := v.State == string(marketplace.StateReceived) || v.State == string(marketplace.StateCancelled)

	if window <= 0 || final || !v.CreatedAt.Before(a.deps.Clock.Now().Add(-window)) {
		return nil
	}

	days := int(window / (24 * time.Hour))

	return &days
}

// GetMarketplacesOverview answers GET /api/v1/overview/marketplaces: the accounts that are not switched off, those of
// them that need the owner (a state other than «Работает»), their last successful reading, and the counts of orders.
func (a *api) GetMarketplacesOverview(w http.ResponseWriter, r *http.Request) {
	q := a.deps.Store.Read()

	rows, err := q.Accounts(r.Context())
	if err != nil {
		a.fail(w, r, err)

		return
	}

	counts, err := q.OrderCounts(r.Context(), a.deps.Clock.Now())
	if err != nil {
		a.fail(w, r, err)

		return
	}

	var (
		body = gen.MarketplacesOverview{
			NewOrders:     int(counts.ByState[string(marketplace.StateNew)]),
			Assembling:    int(counts.ByState[string(marketplace.StateAssembling)]),
			UnknownStates: int(counts.ByState[string(marketplace.StateUnknown)]),
			Overdue:       int(counts.Overdue),
			TestOrders:    int(counts.Tests),
		}
		last time.Time
	)

	for _, row := range rows {
		if row.State == string(marketplace.AccountDisabled) {
			continue
		}

		body.Accounts++

		if row.State != string(marketplace.AccountWorking) {
			body.Attention++
		}

		if row.LastSuccessAt.After(last) {
			last = row.LastSuccessAt
		}
	}

	body.LastSuccessAt = moment(last)

	writeJSON(w, http.StatusOK, body)
}
