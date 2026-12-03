// Package yandex is the Яндекс Маркет adapter: the one package that knows Яндекс Маркет (rule R6). It reads the Api-Key
// token, checks it with Яндекс Маркет's list of its access levels, reads the cabinet's shops and warehouses, the FBS, Express
// and FBY orders of every shop changed since a moment or named by a notification, real and test ones, the cabinet's products
// (the catalogue, and the barcodes of an order's lines) and the stock of its warehouses (the seller's, in a group of warehouses
// or not, and Яндекс Маркет's own) and its supply requests (the goods on their way to its own warehouses, supplies.go), only read,
// and turns Яндекс Маркет's answers and notifications into the connector's own words. It writes to
// Яндекс Маркет only what Plan 8 says (writing.go and its neighbours). It never makes a request itself:
// every request goes through the marketplace.Conn the engine gives it, and its generated client (yandexapi/) is always built
// on that Conn (an architecture test).
//
// Every fact about Яндекс Маркет here comes from its description files (api/yandex/, commit 9be9f98 of 2026-11-10) or from
// the research file .agents/research/yandex-market-official-partner-api-check-2026-11-19.md («YMC»); a gap is marked "not
// sourced".
package yandex

import (
	"bytes"
	"encoding/json"
	"net/http"
	"slices"
	stdsync "sync"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/yandex/yandexapi"
	"github.com/prankyman/wyo/internal/schedule"
)

// Code is the adapter's code (the registry takes lower-case letters only).
const Code = "yandex"

// host is Яндекс Маркет's API host (api/yandex/openapi.yaml, servers). There is no sandbox: test orders are made in the
// cabinet and marked fake (YMC §9).
const host = "api.partner.market.yandex.ru"

// fieldAPIKey is the one field of the key form: the Api-Key token, sent in the header Api-Key (YMC §2).
const fieldAPIKey = "api_key"

// programHeader is Яндекс Маркет's header that names an integration: «X-Market-Integration: название интеграции/версия»,
// ASCII, at most 100 characters (YMC §3).
const programHeader = "X-Market-Integration"

// maxInFlight is Яндекс Маркет's «не более четырёх одновременных запросов» (YMC §4).
const maxInFlight = 4

// The categories of the connector's data: what a key may call, by the access levels a seller ticks when making it (YMC §2).
const (
	// categoryOrders is reading the orders and the warehouses: «Просмотр информации о заказах» or more.
	categoryOrders = "orders"
	// categoryProducts is reading the products (their barcodes, the catalogue) and the stock: «Просмотр товаров и карточек» or more.
	categoryProducts = "products"
	// categoryOrdersWrite is changing orders, which Plan 8 needs: «Обработка заказов и учёт товаров» or all methods. A key
	// without it is accepted and marked as one that only reads.
	categoryOrdersWrite = "orders_write"
	// categorySupplies is reading the supply requests (the goods on their way to Яндекс Маркет's own warehouses, Plan 14):
	// «supplies-management:read-only», or all methods. A key without it is accepted: the units on the way are not shown.
	categorySupplies = "supplies"
)

// The paths of the routes, as Яндекс Маркет's description writes them (YMC §5).
const (
	pathToken      = "/v2/auth/token" //nolint:gosec // G101: the path of the method that reads a key's levels, not a credential
	pathCampaigns  = "/v2/campaigns"
	pathOrders     = "/v1/businesses/{businessId}/orders"
	pathWarehouses = "/v3/businesses/{businessId}/warehouses"
	pathOffers     = "/v2/businesses/{businessId}/offer-mappings"

	// The three methods of Plan 10, all reading (YSM A2, C1): the orders with their prices and fees of a shop, its returns, and one return.
	pathStats   = "/v2/campaigns/{campaignId}/stats/orders"
	pathReturns = "/v2/campaigns/{campaignId}/returns"
	pathReturn  = "/v2/campaigns/{campaignId}/orders/{orderId}/returns/{returnId}"

	// The four methods of Plan 9, all reading: the stock of a warehouse in no group, the stock of a shop (its groups of warehouses,
	// and Яндекс Маркет's own warehouses at a shop of FBY), the names of Яндекс Маркет's own warehouses and the warehouses of a
	// cabinet with groups. The two methods that update stock are never called.
	pathPartnerStocks = "/v3/businesses/{businessId}/offers/stocks"
	pathShopStocks    = "/v2/campaigns/{campaignId}/offers/stocks"
	pathFulfilment    = "/v2/warehouses"
	pathPaged         = "/v2/businesses/{businessId}/warehouses"

	// The nine methods of Plan 8 (YMC §5, §10, §11, §12).
	pathBoxes    = "/v2/campaigns/{campaignId}/orders/{orderId}/boxes"
	pathVerdicts = "/v2/campaigns/{campaignId}/orders/{orderId}/identifiers/status"
	pathLabel    = "/v2/campaigns/{campaignId}/orders/{orderId}/delivery/shipments/{shipmentId}/boxes/{boxId}/label"
	pathStatus   = "/v2/campaigns/{campaignId}/orders/{orderId}/status"
	pathEac      = "/v2/campaigns/{campaignId}/orders/{orderId}/verifyEac"
	pathSearch   = "/v2/campaigns/{campaignId}/first-mile/shipments"
	pathShipment = "/v2/campaigns/{campaignId}/first-mile/shipments/{shipmentId}"
	pathConfirm  = "/v2/campaigns/{campaignId}/first-mile/shipments/{shipmentId}/confirm"
	pathShipAct  = "/v2/campaigns/{campaignId}/first-mile/shipments/{shipmentId}/act"

	// The two methods of Plan 11, both reading (YSM B1): the report «Отчет по стоимости услуг» is generated for a business and its
	// state is read until its file is ready.
	pathReportGenerate = "/v2/reports/united-marketplace-services/generate"
	pathReportInfo     = "/v2/reports/info/{reportId}"

	// The two methods of Plan 14, both reading (SOW Y2): the supply requests of a shop and the products of one request.
	pathSupplyRequests = "/v2/campaigns/{campaignId}/supply-requests"
	pathSupplyItems    = "/v2/campaigns/{campaignId}/supply-requests/items"

	// pathReportFile is the one extra route: the file of a report, a GET of a link on the host of the API with no key (the link is
	// signed). The link's path has no fixed shape, YSM «Not documented» 1.
	pathReportFile = "/{file...}"
)

// The headers by which Яндекс Маркет tells its limit: «X-RateLimit-Resource-Remaining» on every answer, and with «420
// Enhance Your Calm» «X-RateLimit-Resource-Until», the date (RFC 822) until which the limit holds (YMC §4).
const (
	headerRemaining = "X-RateLimit-Resource-Remaining"
	headerUntil     = "X-RateLimit-Resource-Until"
	statusLimit     = 420
)

// limitOf is one of Яндекс Маркет's per-method limits: a burst that refills so that no window of the method's period holds
// more calls than its amount. A client error uses one call up, a server error none («при ошибках со стороны Маркета (5xx,
// включая 500) ресурсный лимит не уменьшается», YMC §4).
func limitOf(name string, interval time.Duration, burst int) marketplace.LimitGroup {
	return marketplace.LimitGroup{
		Name: name, Interval: interval, Burst: burst, ErrorCost: 1, ServerErrorFree: true, LimitStatus: statusLimit,
		RemainingHeader: headerRemaining, RetryHeader: headerUntil, RetryIsDate: true,
	}
}

// groups are the limits of the methods (YMC §5): getAuthTokenInfo and getPartnerWarehouses 100 an hour (10 + 3 600 s / 40 s =
// 100), getCampaigns 1 000 an hour (50 + 947 = 997), getBusinessOrders 10 000 an hour (100 + 9 890 = 9 990) and
// getOfferMappings 100 a minute (10 + 89 = 99). The nine methods of Plan 8 each have a limit of their own
// (x-resource-limit-config of each description file in api/yandex/paths/): setOrderBoxLayout, generateOrderLabel,
// updateOrderStatus and verifyOrderEac 10 000 an hour (100 + 9 890 = 9 990), getOrderIdentifiersStatus 1 000 an hour
// (50 + 947 = 997), and searchShipments, getShipment, confirmShipment and downloadShipmentAct 200 an hour (10 + 189 = 199).
var groups = map[string]marketplace.LimitGroup{
	"token":      limitOf("token", 40*time.Second, 10),
	"campaigns":  limitOf("campaigns", 3800*time.Millisecond, 50),
	"orders":     limitOf("orders", 364*time.Millisecond, 100),
	"warehouses": limitOf("warehouses", 40*time.Second, 10),
	"offers":     limitOf("offers", 667*time.Millisecond, 10),

	// The three methods of Plan 10 (x-resource-limit-config of their description files): getOrdersStats 10 000 an hour (100 + 9 890 =
	// 9 990), getReturns 5 000 an hour (50 + 4 931 = 4 981) and getReturn 7 000 an hour (70 + 6 923 = 6 993).
	"stats":   limitOf("stats", 364*time.Millisecond, 100),
	"returns": limitOf("returns", 730*time.Millisecond, 50),
	"return":  limitOf("return", 520*time.Millisecond, 70),

	"partnerStocks": limitOf("partnerStocks", 123*time.Millisecond, 10),
	"shopStocks":    limitOf("shopStocks", 61*time.Millisecond, 10),
	"fulfilment":    limitOf("fulfilment", 40*time.Second, 10),
	"paged":         limitOf("paged", 40*time.Second, 10),

	"boxes":    limitOf("boxes", 364*time.Millisecond, 100),
	"verdicts": limitOf("verdicts", 3800*time.Millisecond, 50),
	"label":    limitOf("label", 364*time.Millisecond, 100),
	"status":   limitOf("status", 364*time.Millisecond, 100),
	"eac":      limitOf("eac", 364*time.Millisecond, 100),
	"search":   limitOf("search", 19*time.Second, 10),
	"shipment": limitOf("shipment", 19*time.Second, 10),
	"confirm":  limitOf("confirm", 19*time.Second, 10),
	"act":      limitOf("act", 19*time.Second, 10),

	// The two methods of Plan 11 (x-resource-limit-config of their description files): generateUnitedMarketplaceServicesReport one
	// request in two minutes (without the subscription «Медиум», one in a minute with it: the adapter cannot tell which, and takes the
	// slower; the three statistics reports of Plan 13 have the same limit, each by its own file, and share this group, so that all
	// the reports of a cabinet are one budget: one generation in two minutes), getReportInfo 100 a minute (10 + 89 = 99), and the file of a report, whose limit is not documented (YSM «Not
	// documented» 1): one a second with a burst of ten, which is far above the one file a report is.
	"report":     limitOf("report", 2*time.Minute, 1),
	"reportInfo": limitOf("reportInfo", 667*time.Millisecond, 10),
	"reportFile": limitOf("reportFile", time.Second, 10),

	// The two methods of Plan 14 (x-resource-limit-config of their description files; SOW Y5): getSupplyRequests and
	// getSupplyRequestItems 1 000 an hour each (50 + 947 = 997), the same without and with the subscription «Медиум». The files do not
	// say whether the limit is a shop's or a cabinet's (SOW gap 7): it is counted for the account, the cabinet's, which is the stricter.
	"supplyRequests": limitOf("supplyRequests", 3800*time.Millisecond, 50),
	"supplyItems":    limitOf("supplyItems", 3800*time.Millisecond, 50),
}

// Options builds the adapter.
type Options struct {
	// TestBase is the fake Яндекс Маркет's address of a test build (outbound.Gate.MarketplaceURL); the host's name is put
	// after it. Empty means the real host.
	TestBase string
	// Clock gives the moments the warehouses' memory and the first reading's window are counted from.
	Clock clock.Clock
	// Wait waits between two looks at a report that is being made (getReportInfo); nil is a timer that ends with the context.
	Wait schedule.Waiter
}

// Adapter is the Яндекс Маркет adapter.
type Adapter struct {
	opts Options

	mu stdsync.Mutex
	// barcodes are the products' barcodes read so far, by cabinet and article: each article's barcodes are read once.
	barcodes map[string][]string
	// warehouses are each cabinet's warehouses as last read, to find an order's warehouse; read again after an hour.
	warehouses map[int64]cachedWarehouses
}

type cachedWarehouses struct {
	at   time.Time
	list []cabinetWarehouse
}

// New returns the adapter.
func New(o Options) *Adapter {
	if o.Clock == nil {
		o.Clock = clock.Real{}
	}

	if o.Wait == nil {
		o.Wait = schedule.TimerWaiter
	}

	return &Adapter{opts: o, barcodes: map[string][]string{}, warehouses: map[int64]cachedWarehouses{}}
}

// Describe implements marketplace.Adapter. One secret key field; the colour mark is the theme's "yellow"; Яндекс Маркет gives
// each order the day and time it must be shipped by (delivery.shipment, YMC §7). It is read by changes and by the orders its
// notifications name, in place of a list of new orders and a list of states.
func (a *Adapter) Describe() marketplace.Description {
	return marketplace.Description{
		Code: Code, Mark: "yellow",
		KeyFields: []marketplace.KeyField{{Name: fieldAPIKey, Secret: true}},
		Capabilities: []marketplace.Capability{
			marketplace.KeyCheck, marketplace.WarehousesRead, marketplace.OrdersChanges, marketplace.OrdersNamed,
			marketplace.NotificationsReceive, marketplace.ProductsRead, marketplace.StockRead, marketplace.SalesRead, marketplace.SalesNamed,
			marketplace.OrdersPack, marketplace.OrdersReady, marketplace.LabelsFetch, marketplace.CodesVerdict, marketplace.OrdersCourierCode,
			marketplace.HandoverGroup, marketplace.HandoverClose, marketplace.HandoverDocuments, marketplace.MoneyRead,
			marketplace.AdvertisingRead, marketplace.SuppliesRead,
		},
		// The boxes go with their marking codes in one report, and a later report replaces the earlier (YMC §10).
		CodesInPack: true, CodesReplace: true,
		// Яндекс Маркет makes the day's shipment itself; the hand-over finds it, compares it, confirms it and takes its act, and
		// never puts an order into it or takes one out (YMC §11). There are no transport boxes and no shipping to set.
		BatchFound:    true,
		HandoverSteps: []string{marketplace.StepBatch, marketplace.StepMove, marketplace.StepClose, marketplace.StepDocuments},
		// An Express order leaves with a courier whose code is checked, and joins no hand-over (YMC §12).
		CourierSchemes: []marketplace.Scheme{marketplace.SchemeExpress},
		// «UNPAID» and «PENDING» are orders that are new and must not be worked on yet: they wait (plan section B, YMC §7).
		WaitStatuses:  []string{"UNPAID", "PENDING"},
		GivesDeadline: true,
		MaxInFlight:   maxInFlight,
		ProgramHeader: programHeader,
		// «Обработка заказов и учёт товаров» is the level only the writing half needs: a key without it reads all the same.
		WriteCategories: []string{categoryOrdersWrite},
		// The goods on their way to Яндекс Маркет's own warehouses are read from its supply requests, so that a key without the level of
		// supplies shows none of them (Plan 14, section D).
		OnTheWayCategory: categorySupplies,
		// The history of sales is read 12 months back, a month a window (the maintainer, 2026-12-02); Яндекс Маркет writes no limit of
		// how far back (YSM, «Not documented» 3), so a window it refuses ends the history.
		SalesHistory: salesHistory,
		// The report of a span of days is read once a day for the last 40 days, 12 months back for the history, in spans of 90 days
		// and one at a time (one in two minutes), and replaces every row of the days it covers: Яндекс Маркет gives the same days anew in
		// each report (Plan 11, section D).
		MoneyHistory: moneyHistory, MoneyPerReading: 1, MoneyByDays: true,
		// Advertising: the money is the services report's alone (Plan 12, section D): it already holds it, on its twelve sheets of
		// advertising, and so does a sale's boost (AUCTION_PROMOTION); the wyo server counts both under «Реклама». What is read apart
		// (Plan 13, section I) is the statistics of the advertising — the shows, clicks, additions to the cart and orders — from
		// three reports of their own (advertising.go), after 10:00 of Moscow's day, 7 days again every day and 90 days back (the data
		// «Without subscription» goes no further, YSM E1), a window of 31 days at a time; no spend is ever read there.
		Advertising: marketplace.AdvertisingOf{
			WindowDays: advertisingWindow, History: advertisingHistory, RecentDays: advertisingRecent, DailyAfter: advertisingAfter,
			InMoneyDocument: true, Kinds: append(advertisingKinds(), string(yandexapi.OrdersStatsCommissionTypeAUCTIONPROMOTION)),
			// The three reports open to the financial level alone (YSM E1, E3, E4).
			Categories: []string{categoryFinance},
		},
	}
}

// Routes implements marketplace.Adapter: the five reading methods of YMC §5, the four of Plan 9, the three of Plan 10, the two of Plan 11, the three statistics reports of Plan 13 and the nine of Plan 8, each in a limit group of its
// own. Four of the nine change something at Яндекс Маркет and are marked as writes: the boxes, the status, the courier's code
// and the confirmation of a shipment; the verdicts, the labels, the search and the reading of a shipment, and the act, only
// read or make a file. The levels are those of x-auth-scopes of each description file: the reading ones need the level for
// reading orders, the others «Обработка заказов и учёт товаров».
func (a *Adapter) Routes() []marketplace.Route {
	routes := []marketplace.Route{
		{Method: http.MethodPost, Template: pathToken, Group: "token"},
		{Method: http.MethodGet, Template: pathCampaigns, Group: "campaigns"},
		{Method: http.MethodPost, Template: pathOrders, Group: "orders", Category: categoryOrders},
		{Method: http.MethodPost, Template: pathWarehouses, Group: "warehouses", Category: categoryOrders},
		{Method: http.MethodPost, Template: pathOffers, Group: "offers", Category: categoryProducts},
		{Method: http.MethodPost, Template: pathPartnerStocks, Group: "partnerStocks", Category: categoryProducts},
		{Method: http.MethodPost, Template: pathShopStocks, Group: "shopStocks", Category: categoryProducts},
		{Method: http.MethodGet, Template: pathFulfilment, Group: "fulfilment", Category: categoryProducts},
		{Method: http.MethodPost, Template: pathPaged, Group: "paged", Category: categoryOrders},
		{Method: http.MethodPost, Template: pathStats, Group: "stats", Category: categoryOrders},
		{Method: http.MethodGet, Template: pathReturns, Group: "returns", Category: categoryOrders},
		{Method: http.MethodGet, Template: pathReturn, Group: "return", Category: categoryOrders},
		{Method: http.MethodPut, Template: pathBoxes, Group: "boxes", Category: categoryOrdersWrite, Write: true},
		{Method: http.MethodPost, Template: pathVerdicts, Group: "verdicts", Category: categoryOrders},
		{Method: http.MethodGet, Template: pathLabel, Group: "label", Category: categoryOrdersWrite},
		{Method: http.MethodPut, Template: pathStatus, Group: "status", Category: categoryOrdersWrite, Write: true},
		{Method: http.MethodPut, Template: pathEac, Group: "eac", Category: categoryOrdersWrite, Write: true},
		{Method: http.MethodPut, Template: pathSearch, Group: "search", Category: categoryOrders},
		{Method: http.MethodGet, Template: pathShipment, Group: "shipment", Category: categoryOrders},
		{Method: http.MethodPost, Template: pathConfirm, Group: "confirm", Category: categoryOrdersWrite, Write: true},
		{Method: http.MethodGet, Template: pathShipAct, Group: "act", Category: categoryOrdersWrite},
		{Method: http.MethodPost, Template: pathReportGenerate, Group: "report", Category: categoryFinance},
		{Method: http.MethodGet, Template: pathReportInfo, Group: "reportInfo", Category: categoryFinance},
		// The three methods of Plan 13 (section I) are three more reports, in the one budget of the group «report».
		{Method: http.MethodPost, Template: pathShowsBoost, Group: "report", Category: categoryFinance},
		{Method: http.MethodPost, Template: pathBoostSales, Group: "report", Category: categoryFinance},
		{Method: http.MethodPost, Template: pathShelves, Group: "report", Category: categoryFinance},
		// The two methods of Plan 14 are two readings of the supply requests, each in a group of its own.
		{Method: http.MethodPost, Template: pathSupplyRequests, Group: "supplyRequests", Category: categorySupplies},
		{Method: http.MethodPost, Template: pathSupplyItems, Group: "supplyItems", Category: categorySupplies},
		// The file of a report goes last, so that no call of the API is ever taken for it: a GET on the host of the API with no key.
		{Method: http.MethodGet, Template: pathReportFile, Group: "reportFile", NoKey: true},
	}

	// Every route names the host of the API. A route that names a host is the only one that may be sent to it (marketplace.Route), and
	// the file of a report is sent to the host of the API too, with no key; so the routes that carry the key name it as well.
	for i := range routes {
		routes[i].Host = host
	}

	return routes
}

// Limit implements marketplace.Adapter.
func (a *Adapter) Limit(name string, _ bool) (marketplace.LimitGroup, bool) {
	g, ok := groups[name]

	return g, ok
}

// Capable implements marketplace.Adapter: test orders come with a real key (YMC §9), so every part can be asked.
func (a *Adapter) Capable(c marketplace.Capability, _ bool) bool { return a.Describe().Supports(c) }

// Authorize implements marketplace.Adapter: «Api-Key: <токен>» (YMC §2).
func (a *Adapter) Authorize(h http.Header, key marketplace.Key) { h.Set("Api-Key", key[fieldAPIKey]) }

// Hosts implements marketplace.Adapter.
func (a *Adapter) Hosts() []string { return []string{host} }

// ErrorOf implements marketplace.Adapter: Яндекс Маркет's error body is {status: "ERROR", errors: [{code, message}]}
// (YMC §4); the first error is read.
func (a *Adapter) ErrorOf(_ int, body []byte) (string, string) {
	var shape struct {
		Errors []struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"errors"`
	}

	trimmed := bytes.TrimSpace(body)
	if err := json.Unmarshal(trimmed, &shape); err != nil || len(shape.Errors) == 0 {
		return "", string(trimmed)
	}

	return shape.Errors[0].Code, shape.Errors[0].Message
}

// client is the generated client, always built on the engine's Conn: the adapter never makes a request any other way.
func (a *Adapter) client(conn marketplace.Conn) (*yandexapi.ClientWithResponses, error) {
	return yandexapi.NewClientWithResponses(marketplace.Origin(a.opts.TestBase, host), yandexapi.WithHTTPClient(conn.Doer))
}

// levels are the access levels a seller ticks (YMC §2), by the categories each opens.
var levels = map[yandexapi.ApiKeyScopeType][]string{
	yandexapi.ALLMETHODS:                          {categoryOrders, categoryProducts, categoryOrdersWrite, categoryFinance, categorySupplies},
	yandexapi.ALLMETHODSREADONLY:                  {categoryOrders, categoryProducts, categoryFinance, categorySupplies},
	yandexapi.FINANCEANDACCOUNTING:                {categoryFinance},
	yandexapi.INVENTORYANDORDERPROCESSING:         {categoryOrders, categoryOrdersWrite},
	yandexapi.INVENTORYANDORDERPROCESSINGREADONLY: {categoryOrders},
	yandexapi.OFFERSANDCARDSMANAGEMENT:            {categoryProducts},
	yandexapi.OFFERSANDCARDSMANAGEMENTREADONLY:    {categoryProducts},
	yandexapi.SUPPLIESMANAGEMENTREADONLY:          {categorySupplies},
}

// levelNames are the names of the level to add, as Яндекс Маркет's cabinet writes them (YMC §2), for each category a key
// may lack: Яндекс Маркет's own words, shown beside wyo's sentence.
var levelNames = map[string]string{
	categoryOrders:      "Просмотр информации о заказах",
	categoryProducts:    "Просмотр товаров и карточек",
	categoryOrdersWrite: "Обработка заказов и учёт товаров",
	categoryFinance:     "Просмотр финансовой информации и отчётности",
	// The cabinet's own name of the level is not documented (SOW gap 8): this is the sentence of the level's description, «получение
	// информации по заявкам на поставку, вывоз и утилизацию».
	categorySupplies: "Получение информации по заявкам на поставку",
}

// opens says whether a key's levels open a category.
func opens(scopes []yandexapi.ApiKeyScopeType, category string) bool {
	return slices.ContainsFunc(scopes, func(s yandexapi.ApiKeyScopeType) bool { return slices.Contains(levels[s], category) })
}
