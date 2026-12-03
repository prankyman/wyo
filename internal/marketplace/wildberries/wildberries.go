// Package wildberries is the Wildberries adapter: the one package that knows Wildberries (rule R6). It reads a token's
// own fields, checks the token with /ping and the seller's information, reads the seller's warehouses, the new
// assembly orders, their states and the orders feed, and turns Wildberries' answers into the connector's own words.
// It never makes a request itself: every request goes through the marketplace.Conn the engine gives it, and its
// generated clients (wbapi/) are always built on that Conn (an architecture test).
//
// Every fact about Wildberries here comes from its description files under api/wildberries/ (read 2026-11-17) or from
// the research files .agents/research/wildberries-official-description-files-check-2026-11-17.md («WBC») and
// .agents/research/wildberries-token-check-2026-11-18.md («WBT»); a gap is marked "not sourced".
package wildberries

import (
	"bytes"
	"cmp"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
)

// Code is the adapter's code.
const Code = "wildberries"

// The hosts the adapter calls (WBC §2). The seller-warehouse methods have a sandbox host, which a test token talks to;
// the seller's information and the orders feed have none.
const (
	hostMarketplace        = "marketplace-api.wildberries.ru"
	hostMarketplaceSandbox = "marketplace-api-sandbox.wildberries.ru"
	hostCommon             = "common-api.wildberries.ru"
	hostStatistics         = "statistics-api.wildberries.ru"
	hostContent            = "content-api.wildberries.ru"
	hostContentSandbox     = "content-api-sandbox.wildberries.ru"
	hostAnalytics          = "seller-analytics-api.wildberries.ru"
	// hostFinance is the host of the realization reports (13-finances.yaml), which has no sandbox.
	hostFinance = "finance-api.wildberries.ru"
	// hostPromotion is the host of the advertising methods (08-promotion.yaml), which has no sandbox.
	hostPromotion = "advert-api.wildberries.ru"
	// hostSupplies is the host of the deliveries to Wildberries' own warehouses (07-orders-fbw.yaml), which has no sandbox.
	hostSupplies = "supplies-api.wildberries.ru"
)

// The token categories the adapter needs (WBT §2.2), by their codes in the connector's data.
const (
	categoryMarketplace = "marketplace"
	categoryStatistics  = "statistics"
	categoryContent     = "content"
	categoryAnalytics   = "analytics"
	// categoryFinance is «Финансы» (bit 13 of the token's mask): «Баланс, Финансовые отчёты».
	categoryFinance = "finance"
	// categoryPromotion is «Продвижение» (bit 6): «Для доступа к методам используйте токен для категории Продвижение» (08-promotion.yaml).
	categoryPromotion = "promotion"
	// categorySupplies is «Поставки» (bit 10): «токен для категории Поставки» (07-orders-fbw.yaml).
	categorySupplies = "supplies"
)

// The limit groups (WBC §2). A group is counted per host by the engine.
const (
	groupMarketplace = "marketplace"
	groupPing        = "ping"
	groupSellerInfo  = "seller_info"
	groupStatistics  = "statistics"
	// groupSales is the sales list, which has a limit of its own.
	groupSales = "statistics_sales"
	// groupContent is the catalogue's list of cards; groupOwnStock the report of Wildberries' own warehouses.
	groupContent  = "content"
	groupOwnStock = "analytics_stock"
	// groupFinance is the list of the realization reports and their details, which share one budget.
	groupFinance = "finance"
	// The three methods of advertising, each with a limit of its own (08-promotion.yaml): the list of campaigns, the list of what was
	// billed, and the statistics.
	groupPromotionCount     = "promotion_count"
	groupPromotionUpd       = "promotion_upd"
	groupPromotionFullstats = "promotion_fullstats"
	// groupDeliveries is the list of deliveries, one delivery and its goods, counted as one budget (07-orders-fbw.yaml gives each the same
	// limit; whether they share a pool is not documented, so the cautious reading: SOW W§3).
	groupDeliveries = "supplies"
)

// The paths of the routes, as the description files write them.
const (
	pathPing        = "/ping"
	pathSellerInfo  = "/api/v1/seller-info"
	pathWarehouses  = "/api/v3/warehouses"
	pathOrdersNew   = "/api/v3/orders/new"
	pathOrderStates = "/api/v3/orders/status"
	pathFeed        = "/api/v1/supplier/orders"
	pathSales       = "/api/v1/supplier/sales"
	pathCards       = "/content/v2/get/cards/list"
	pathStock       = "/api/v3/stocks/{warehouseId}"
	pathOwnStock    = "/api/analytics/v1/stocks-report/wb-warehouses"
	// The realization reports: the list, and the rows of one report.
	pathReports      = "/api/finance/v1/sales-reports/list"
	pathReportDetail = "/api/finance/v1/sales-reports/detailed/{reportId}"
	// The advertising: the campaigns grouped by type and status, what each was billed, the statistics per product and day.
	pathPromotionCount = "/adv/v1/promotion/count"
	pathPromotionUpd   = "/adv/v1/upd"
	pathFullstats      = "/api/advert/v4/fullstats"
	// The deliveries to Wildberries' own warehouses: the list, one delivery, and its goods.
	pathDeliveries    = "/api/v1/supplies"
	pathDelivery      = "/api/v1/supplies/{ID}"
	pathDeliveryGoods = "/api/v1/supplies/{ID}/goods"
)

// Options builds the adapter.
type Options struct {
	// TestBase is the fake Wildberries' address of a test build (outbound.Gate.MarketplaceURL); each host's name is put
	// after it. Empty means the real hosts.
	TestBase string
	// OwnStockPage is how many rows of the report of Wildberries' own warehouses one request asks for. Empty means the most
	// Wildberries gives (250 000); a test sets less to read a second page without making a quarter of a million rows.
	OwnStockPage int
	// ReportListPage is how many reports one request of the list of realization reports asks for. Empty means the most
	// Wildberries gives (1 000); a test sets less to read a second page without making a thousand reports.
	ReportListPage int
	// ReportRowsPage is how many rows one request of a report's details asks for. Empty means the most Wildberries gives
	// (100 000); a test sets less to read a report in pages.
	ReportRowsPage int
	// DeliveriesPage is how many deliveries one request of the list asks for. Empty means the most Wildberries gives (1 000); a test
	// sets less to read a second page without making a thousand deliveries.
	DeliveriesPage int
	// DeliveryGoodsPage is how many goods one request of a delivery's goods asks for. Empty means the most Wildberries gives (1 000).
	DeliveryGoodsPage int
}

// Adapter is the Wildberries adapter.
type Adapter struct {
	testBase       string
	ownStockPage   int
	reportListPage int
	reportRowsPage int
	deliveriesPage int
	goodsPage      int
}

// New returns the adapter.
func New(o Options) *Adapter {
	return &Adapter{
		testBase: o.TestBase, ownStockPage: cmp.Or(o.OwnStockPage, maxOwnStockRows),
		reportListPage: cmp.Or(o.ReportListPage, maxReports), reportRowsPage: cmp.Or(o.ReportRowsPage, maxReportRows),
		deliveriesPage: cmp.Or(o.DeliveriesPage, maxDeliveries), goodsPage: cmp.Or(o.DeliveryGoodsPage, maxDeliveryGoods),
	}
}

// Describe implements marketplace.Adapter. The key form has one field, the token; the colour mark is the theme's
// "plum".
func (a *Adapter) Describe() marketplace.Description {
	return marketplace.Description{
		Code: Code, Mark: "plum", KeyFields: []marketplace.KeyField{{Name: fieldToken, Secret: true}},
		Capabilities: []marketplace.Capability{
			marketplace.KeyCheck, marketplace.WarehousesRead, marketplace.OrdersNew, marketplace.OrdersStates, marketplace.OrdersFeed,
			marketplace.OrdersConfirm, marketplace.LabelsFetch, marketplace.CodesReport, marketplace.CodesVerdict,
			marketplace.HandoverGroup, marketplace.HandoverClose, marketplace.HandoverDocuments, marketplace.ProductsRead, marketplace.StockRead, marketplace.SalesRead,
			marketplace.MoneyRead, marketplace.AdvertisingRead, marketplace.SuppliesRead,
		},
		HandoverSettings: handoverSettings(),
		// A supply takes the orders put into it, is given its boxes and its shipping, is closed and then has its documents:
		// all six steps. A new order is read every minute and the states of the open ones every five (as before Plan 6).
		HandoverSteps: slices.Clone(marketplace.HandoverStepsAll),
		OrdersPeriod:  time.Minute,
		StatesPeriod:  5 * time.Minute,
		// The list of cards is read on from the cursor of its last answer: only the cards changed since (STK W§3).
		ProductChanges: true,
		// «Информация о заказе хранится 90 дней с момента оформления» (12-reports.yaml, getV1SupplierSales).
		SalesHistory: salesHistory,
		// The realization reports: «Данные доступны с 29 января 2024 года», so a year is listed once; one report is read in a
		// reading, because the finance methods allow one request a minute (the list takes one, so does each report's page).
		MoneyHistory: moneyHistory, MoneyPerReading: 1,
		// The advertising: a window of at most 31 days («Минимальный интервал 1 день, максимальный 31», «Максимальный период в запросе —
		// 31 день»), a year back like the money, the last week read again; the weekly report holds no advertising (WSM F), so the
		// billed spend is the one of the advertising's own list of charges and no money document holds it.
		Advertising: marketplace.AdvertisingOf{
			WindowDays: advertWindowDays, History: moneyHistory, RecentDays: advertRecentDays, Categories: []string{categoryPromotion},
		},
		// The deliveries to Wildberries' own warehouses are read one by one; the key's category «Поставки» opens them.
		OnTheWayCategory: categorySupplies,
	}
}

// Routes implements marketplace.Adapter: the reading requests, then the ones of the writing parts (writing.go).
// POST /api/v3/orders/status reads (x-readonly-method: true in 03-orders-fbs.yaml).
func (a *Adapter) Routes() []marketplace.Route {
	return append([]marketplace.Route{
		{Method: http.MethodGet, Template: pathPing, Group: groupPing},
		{Method: http.MethodGet, Template: pathSellerInfo, Group: groupSellerInfo},
		{Method: http.MethodGet, Template: pathWarehouses, Group: groupMarketplace, Category: categoryMarketplace},
		{Method: http.MethodGet, Template: pathOrdersNew, Group: groupMarketplace, Category: categoryMarketplace},
		{Method: http.MethodPost, Template: pathOrderStates, Group: groupMarketplace, Category: categoryMarketplace},
		{Method: http.MethodGet, Template: pathFeed, Group: groupStatistics, Category: categoryStatistics},
		{Method: http.MethodGet, Template: pathSales, Group: groupSales, Category: categoryStatistics},
		// The catalogue and the stock are only read: the reading methods of the files (x-readonly-method: true). The stock of a
		// seller's warehouse counts in the pool of the category «Маркетплейс», with the orders.
		{Method: http.MethodPost, Template: pathCards, Group: groupContent, Category: categoryContent},
		{Method: http.MethodPost, Template: pathStock, Group: groupMarketplace, Category: categoryMarketplace},
		{Method: http.MethodPost, Template: pathOwnStock, Group: groupOwnStock, Category: categoryAnalytics},
		// The realization reports are only read (x-readonly-method: true in 13-finances.yaml); the list and the rows of a report
		// share one budget.
		{Method: http.MethodPost, Template: pathReports, Group: groupFinance, Category: categoryFinance},
		{Method: http.MethodPost, Template: pathReportDetail, Group: groupFinance, Category: categoryFinance},
		// The advertising is only read (x-readonly-method: true in 08-promotion.yaml), on its own host.
		{Method: http.MethodGet, Template: pathPromotionCount, Group: groupPromotionCount, Category: categoryPromotion},
		{Method: http.MethodGet, Template: pathPromotionUpd, Group: groupPromotionUpd, Category: categoryPromotion},
		{Method: http.MethodGet, Template: pathFullstats, Group: groupPromotionFullstats, Category: categoryPromotion},
		// The deliveries are only read (x-readonly-method: true in 07-orders-fbw.yaml; the list is a POST because its filter is the body),
		// on a host of their own.
		{Method: http.MethodPost, Template: pathDeliveries, Group: groupDeliveries, Category: categorySupplies},
		{Method: http.MethodGet, Template: pathDelivery, Group: groupDeliveries, Category: categorySupplies},
		{Method: http.MethodGet, Template: pathDeliveryGoods, Group: groupDeliveries, Category: categorySupplies},
	}, writingRoutes()...)
}

// limits are WBC §2's tables for a Personal token: «1 мин | 300 запросов | 200 мс | 20 запросов» for the
// seller-warehouse methods, «30 сек | 3 запроса | 10 сек | 99 запросов» for /ping, «1 мин | 1 запрос | 1 мин | 10
// запросов» for the seller's information and the orders feed. A 4xx counts as ten requests in the category
// «Маркетплейс» (WBC §5); for the others the files say nothing of it, and one is counted.
var limits = map[string]marketplace.LimitGroup{
	groupMarketplace: withHeaders(marketplace.LimitGroup{Name: groupMarketplace, Interval: 200 * time.Millisecond, Burst: 20, ErrorCost: 10}),
	groupPing:        withHeaders(marketplace.LimitGroup{Name: groupPing, Interval: 10 * time.Second, Burst: 99, ErrorCost: 1}),
	groupSellerInfo:  withHeaders(marketplace.LimitGroup{Name: groupSellerInfo, Interval: time.Minute, Burst: 10, ErrorCost: 1}),
	groupStatistics:  withHeaders(marketplace.LimitGroup{Name: groupStatistics, Interval: time.Minute, Burst: 10, ErrorCost: 1}),
	// «1 мин | 1 запрос | 1 мин | 1 запрос»: the sales list (12-reports.yaml, getV1SupplierSales); the files say nothing of a 4xx
	// counting more, so one is counted.
	groupSales: withHeaders(marketplace.LimitGroup{Name: groupSales, Interval: time.Minute, Burst: 1, ErrorCost: 1}),
	// «1 мин | 80 запросов | 750 мс | 5 запросов» (STK W§3); the files say nothing of a 4xx counting more, so one is counted.
	groupContent: withHeaders(marketplace.LimitGroup{Name: groupContent, Interval: 750 * time.Millisecond, Burst: 5, ErrorCost: 1}),
	// «1 мин | 3 запроса | 20 сек | 1 запрос» (STK W§4.1).
	groupOwnStock: withHeaders(marketplace.LimitGroup{Name: groupOwnStock, Interval: 20 * time.Second, Burst: 1, ErrorCost: 1}),
	// «1 мин | 1 запрос | 1 мин | 1 запрос»: the list of the realization reports and a report's details, one budget for both
	// (13-finances.yaml); the file says nothing of a 4xx counting more, so one is counted.
	groupFinance: withHeaders(marketplace.LimitGroup{Name: groupFinance, Interval: time.Minute, Burst: 1, ErrorCost: 1}),
	// The advertising, a Personal token (08-promotion.yaml): the list of campaigns «1 сек | 5 запросов | 200 мс | 5 запросов», the list of
	// charges «1 сек | 1 запрос | 1 сек | 5 запросов», the statistics «1 мин | 3 запроса | 20 сек | 1 запрос»; the file says nothing of a
	// 4xx counting more, so one is counted.
	groupPromotionCount:     withHeaders(marketplace.LimitGroup{Name: groupPromotionCount, Interval: 200 * time.Millisecond, Burst: 5, ErrorCost: 1}),
	groupPromotionUpd:       withHeaders(marketplace.LimitGroup{Name: groupPromotionUpd, Interval: time.Second, Burst: 5, ErrorCost: 1}),
	groupPromotionFullstats: withHeaders(marketplace.LimitGroup{Name: groupPromotionFullstats, Interval: 20 * time.Second, Burst: 1, ErrorCost: 1}),
	// The deliveries, a Personal token (07-orders-fbw.yaml): «1 мин | 30 запросов | 2 сек | 10 запросов» for each of the three methods; the
	// file says nothing of a 4xx counting more, so one is counted.
	groupDeliveries: withHeaders(marketplace.LimitGroup{Name: groupDeliveries, Interval: 2 * time.Second, Burst: 10, ErrorCost: 1}),
}

// The headers by which Wildberries tells its budget (WBC §5): X-Ratelimit-Remaining on every answer but 429;
// X-Ratelimit-Retry, the seconds until a call may be repeated, on 429.
const (
	headerRemaining = "X-Ratelimit-Remaining"
	headerRetry     = "X-Ratelimit-Retry"
)

// withHeaders names Wildberries' two limit headers in a group.
func withHeaders(l marketplace.LimitGroup) marketplace.LimitGroup {
	l.RemainingHeader, l.RetryHeader = headerRemaining, headerRetry

	return l
}

// sandboxMarketplace is the sandbox's limit: «максимум 1 запрос в секунду суммарно для всех методов Маркетплейса»
// (03-orders-fbs.yaml, every seller-warehouse method). Which of this and the test token's «150 запросов | 200 мс | 10»
// (WBC §5) the sandbox really keeps is a check of the first test token (WBC §7, point 7); the stricter one is kept.
var sandboxMarketplace = withHeaders(marketplace.LimitGroup{Name: groupMarketplace, Interval: time.Second, Burst: 1, ErrorCost: 10})

// sandboxContent is the sandbox's limit of the list of cards: «максимум 1 запрос в секунду суммарно для всех методов» (02-items.yaml).
var sandboxContent = withHeaders(marketplace.LimitGroup{Name: groupContent, Interval: time.Second, Burst: 1, ErrorCost: 1})

// sandboxLimits are the limits a test key's groups have instead of the real ones.
var sandboxLimits = map[string]marketplace.LimitGroup{groupMarketplace: sandboxMarketplace, groupContent: sandboxContent}

// Limit implements marketplace.Adapter.
func (a *Adapter) Limit(group string, test bool) (marketplace.LimitGroup, bool) {
	if l, ok := sandboxLimits[group]; ok && test {
		return l, true
	}

	l, ok := limits[group]

	return l, ok
}

// sandboxLacks are the parts a test token cannot do. The sandbox has no orders feed, no shipping-point method and no
// shipping-method method (WBC §2, column S is "–" for them), and the sales list has none («Тестовый токен работает только с
// песочницей», 01-general.yaml; WSM H), nor have the realization reports (13-finances.yaml has no sandbox host), nor has the advertising (08-promotion.yaml names no sandbox host;
// WSM E, «No sandbox»), nor have the deliveries (07-orders-fbw.yaml: no sandbox host serves supplies; SOW W§1). A supply is not closed without its shipping («Specify
// shipping point, type and date to close the supply»), so a test token cannot close one, and its code and its boxes'
// stickers exist only for a closed supply: handover.group, handover.close and handover.documents are out with them.
var sandboxLacks = []marketplace.Capability{
	marketplace.OrdersFeed, marketplace.HandoverGroup, marketplace.HandoverClose, marketplace.HandoverDocuments, marketplace.SalesRead,
	marketplace.MoneyRead, marketplace.AdvertisingRead, marketplace.SuppliesRead,
}

// Capable implements marketplace.Adapter: a test token talks only to the sandbox, which lacks the parts of sandboxLacks.
func (a *Adapter) Capable(c marketplace.Capability, test bool) bool {
	if test && slices.Contains(sandboxLacks, c) {
		return false
	}

	return a.Describe().Supports(c)
}

// Authorize implements marketplace.Adapter: «Добавляйте токен в заголовок запроса Authorization» (WBT §1.9), as it is.
func (a *Adapter) Authorize(h http.Header, key marketplace.Key) {
	h.Set("Authorization", key[fieldToken])
}

// Hosts implements marketplace.Adapter: every host the adapter calls; the outbound gate lists them.
func (a *Adapter) Hosts() []string {
	return []string{
		hostMarketplace, hostMarketplaceSandbox, hostCommon, hostStatistics, hostContent, hostContentSandbox, hostAnalytics, hostFinance, hostPromotion, hostSupplies,
	}
}

// origin is the address of a host for this build.
func (a *Adapter) origin(host string) string { return marketplace.Origin(a.testBase, host) }

// marketplaceOrigin is the seller-warehouse methods' host of an account: the sandbox for a test token.
func (a *Adapter) marketplaceOrigin(test bool) string {
	if test {
		return a.origin(hostMarketplaceSandbox)
	}

	return a.origin(hostMarketplace)
}

// ErrorOf implements marketplace.Adapter. Wildberries answers a refusal in one of three shapes: {"code","message"} (the
// Error schema of 03-orders-fbs.yaml), application/problem+json {"title","detail",...} (Response4XX of 01-general.yaml)
// and {"errors": ...} (the statistics' 400).
func (a *Adapter) ErrorOf(_ int, body []byte) (string, string) {
	var shape struct {
		Code    string          `json:"code"`
		Message string          `json:"message"`
		Title   string          `json:"title"`
		Detail  string          `json:"detail"`
		Errors  json.RawMessage `json:"errors"`
	}

	if err := json.Unmarshal(bytes.TrimSpace(body), &shape); err != nil {
		return "", strings.TrimSpace(string(body))
	}

	switch {
	case shape.Code != "":
		return shape.Code, shape.Message
	case shape.Title != "" || shape.Detail != "":
		return shape.Title, shape.Detail
	case len(shape.Errors) > 0:
		return "", string(shape.Errors)
	}

	return "", ""
}
