// Package megamarket is the Мегамаркет adapter: the one package that knows Мегамаркет (rule R6). It reads the token, checks it,
// reads the seller's shops (C&C), the orders the seller delivers itself (DBS) and the orders buyers collect from its shops (C&C),
// the products and the stock of every place an order named, only read, and turns Мегамаркет's answers into the connector's own
// words. It writes nothing to Мегамаркет. It never makes a request itself: every request goes through the marketplace.Conn the
// engine gives it, and its generated clients (mmapi/) are always built on that Conn (an architecture test).
//
// Every fact about Мегамаркет here comes from its description files (api/megamarket/, read again on 2026-12-04) or from the
// research file .agents/research/megamarket-official-documents-check-2026-12-04.md («MMC»); a gap is marked "not sourced", and a cautious
// choice of the adapter's own is said to be one.
package megamarket

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/megamarket/mmapi/assortment"
	"github.com/prankyman/wyo/internal/marketplace/megamarket/mmapi/orders"
	"github.com/prankyman/wyo/internal/marketplace/megamarket/mmapi/stores"
	"github.com/prankyman/wyo/internal/schedule"
)

// Code is the adapter's code (the registry takes lower-case letters only).
const Code = "megamarket"

// host is Мегамаркет's API host (the servers of its three description files).
const host = "api.megamarket.tech"

// fieldToken is the one field of the key form: the token of the seller's cabinet (MMC A2).
const fieldToken = "token"

// headerToken is the header the Assortment and C&C methods take the token in; the two order methods take it in the body's
// data.token (keyField) instead (MMC A2).
const (
	headerToken = "X-Merchant-Token"
	keyField    = "data.token"
)

// categoryShops is reading the seller's shops (store/find). A token Мегамаркет refuses them to is accepted: the shops are not
// listed, and everything else is read as usual.
const categoryShops = "shops"

// The paths of the six methods, all reading, as Мегамаркет's description files write them (MMC B, C, D).
const (
	pathSearch     = "/api/market/v1/orderService/order/search"
	pathGet        = "/api/market/v2/orderService/order/get"
	pathStores     = "/api/merchantIntegration/cc/v1/store/find"
	pathCards      = "/api/merchantIntegration/assortment/v1/card/get"
	pathAttributes = "/api/merchantIntegration/assortment/v1/card/getAttributes"
	pathStock      = "/api/merchantIntegration/assortment/v1/stock/get"
)

// groupAccount is the one limit group of every method: the limits of the reading methods are not written (MMC J21, J22), so
// the adapter's cautious choice is one request a second for an account, well under store/find's written ten a second (MMC B9).
// 429 is Мегамаркет's limit status, with no header that says when to come back.
const groupAccount = "account"

// maxInFlight is at most one request of an account at a time: «Запросы должны отправляться последовательно», written for the
// writing methods (MMC H1), taken for every method (the adapter's cautious choice).
const maxInFlight = 1

// readingPeriod is how often the new orders and the states of the open ones are read while «Внешний API» is filled (section D
// of Plan 15): every 30 minutes, as at every other time.
const readingPeriod = 30 * time.Minute

// Options builds an Adapter.
type Options struct {
	// TestBase is the address of the fake Мегамаркет in a test build; empty means Мегамаркет itself.
	TestBase string
	// Clock gives the moment the first reading of new orders asks from; nil means the real clock.
	Clock clock.Clock
	// Wait waits before each look at an advertising report that is being made (status/get); nil is a timer that ends with the
	// context.
	Wait schedule.Waiter
}

// Adapter is the Мегамаркет adapter.
type Adapter struct {
	opts Options
}

// New returns the Мегамаркет adapter.
func New(o Options) *Adapter {
	if o.Clock == nil {
		o.Clock = clock.Real{}
	}

	if o.Wait == nil {
		o.Wait = schedule.TimerWaiter
	}

	return &Adapter{opts: o}
}

// Describe implements marketplace.Adapter. The parts of Plan 16 describe themselves in their own files: the sales (sales.go), the
// advertising (advertising.go) and the money in a file (moneyfile.go).
func (a *Adapter) Describe() marketplace.Description {
	d := marketplace.Description{
		Code: Code, Mark: "rose",
		KeyFields: []marketplace.KeyField{{Name: fieldToken, Secret: true}},
		Capabilities: []marketplace.Capability{
			marketplace.KeyCheck, marketplace.WarehousesRead, marketplace.OrdersNew, marketplace.OrdersStates,
			marketplace.ProductsRead, marketplace.StockRead,
		},
		GivesDeadline:        true,
		WarehousesFromOrders: true,
		OrdersPeriod:         readingPeriod,
		StatesPeriod:         readingPeriod,
		MaxInFlight:          maxInFlight,
	}

	describeSales(&d)
	describeAdvertising(&d)
	describeMoney(&d)

	return d
}

// Routes implements marketplace.Adapter: the six reading methods, and the methods of the advertising report (advertising.go). The two
// order methods carry the token in their body.
func (a *Adapter) Routes() []marketplace.Route {
	routes := []marketplace.Route{
		{Method: http.MethodPost, Template: pathSearch, Group: groupAccount, KeyField: keyField},
		{Method: http.MethodPost, Template: pathGet, Group: groupAccount, KeyField: keyField},
		{Method: http.MethodPost, Template: pathStores, Group: groupAccount, Category: categoryShops},
		{Method: http.MethodPost, Template: pathCards, Group: groupAccount},
		{Method: http.MethodPost, Template: pathAttributes, Group: groupAccount},
		{Method: http.MethodPost, Template: pathStock, Group: groupAccount},
	}

	routes = append(routes, advertisingRoutes()...)

	for i := range routes {
		routes[i].Host = host
	}

	return routes
}

// Limit implements marketplace.Adapter: one request a second (groupAccount), for all nine methods; a refused request uses its
// second up.
func (a *Adapter) Limit(name string, _ bool) (marketplace.LimitGroup, bool) {
	if name != groupAccount {
		return marketplace.LimitGroup{}, false
	}

	return marketplace.LimitGroup{
		Name: groupAccount, Interval: time.Second, Burst: 1, ErrorCost: 1, LimitStatus: http.StatusTooManyRequests,
	}, true
}

// Capable implements marketplace.Adapter: a test token reads as a real one (Мегамаркет marks no test orders, MMC J10).
func (a *Adapter) Capable(c marketplace.Capability, _ bool) bool { return a.Describe().Supports(c) }

// Authorize implements marketplace.Adapter: the token in X-Merchant-Token. The caller does not call it for the two order
// routes, whose token goes into data.token (Route.KeyField).
func (a *Adapter) Authorize(h http.Header, key marketplace.Key) { h.Set(headerToken, key[fieldToken]) }

// Hosts implements marketplace.Adapter.
func (a *Adapter) Hosts() []string { return []string{host} }

// ErrorOf implements marketplace.Adapter: the code and the words of Мегамаркет's error, from either of its two bodies —
// {errors: [{code, message}]} of the Assortment and C&C methods and {success: 0, error: {code, message}} of the order methods
// (MMC A3).
func (a *Adapter) ErrorOf(_ int, body []byte) (string, string) {
	var shape struct {
		Errors []struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"errors"`
		Error *struct {
			Code        json.RawMessage `json:"code"`
			Message     string          `json:"message"`
			Description string          `json:"description"`
		} `json:"error"`
	}

	trimmed := bytes.TrimSpace(body)
	if err := json.Unmarshal(trimmed, &shape); err != nil {
		return "", string(trimmed)
	}

	if len(shape.Errors) > 0 {
		return shape.Errors[0].Code, shape.Errors[0].Message
	}

	if shape.Error != nil {
		message := shape.Error.Message
		if message == "" {
			message = shape.Error.Description
		}

		return codeText(shape.Error.Code), message
	}

	return "", string(trimmed)
}

// codeText is an error's code as text: Мегамаркет writes it as a number in some answers and as a word in others.
func codeText(raw json.RawMessage) string {
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		return text
	}

	return string(bytes.TrimSpace(raw))
}

// The clients of the three generated packages, each on the engine's Conn.
func (a *Adapter) ordersClient(conn marketplace.Conn) (*orders.ClientWithResponses, error) {
	return orders.NewClientWithResponses(marketplace.Origin(a.opts.TestBase, host), orders.WithHTTPClient(conn.Doer))
}

func (a *Adapter) storesClient(conn marketplace.Conn) (*stores.ClientWithResponses, error) {
	return stores.NewClientWithResponses(marketplace.Origin(a.opts.TestBase, host), stores.WithHTTPClient(conn.Doer))
}

func (a *Adapter) assortmentClient(conn marketplace.Conn) (*assortment.ClientWithResponses, error) {
	return assortment.NewClientWithResponses(marketplace.Origin(a.opts.TestBase, host), assortment.WithHTTPClient(conn.Doer))
}
