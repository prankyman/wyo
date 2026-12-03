// Package performance is the Ozon adapter's reading of Ozon's advertising cabinet (Performance API, host api-performance.ozon.ru),
// through an account's optional second key (Plan 12, section C; the research is
// .agents/research/ozon-performance-advertising-check-2026-12-02.md, cited here as OPA). It reads and never writes: no campaign is
// created, changed or stopped, and no bid is set.
//
// The cabinet is not asked with the account's own key. A second key (a client's number and its secret) is exchanged for a token that
// lives 1800 seconds (OPA 2); the token is kept in the memory of this program and nowhere else. The one request that is not made with
// the generated client is the request for that token: the description file describes it in words only (constitution VI's one
// exception), so it is written by hand in token.go. Every other request is the generated client's, sent through the engine's caller.
package performance

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/schedule"
)

// Host is the cabinet's host (OPA 1).
const Host = "api-performance.ozon.ru"

// The cabinet's methods, as the description file writes them (api/ozon/performance-api.json). The refusals name them in their
// Params["method"].
const (
	pathToken     = "/api/client/token" //nolint:gosec // G101: the path of the request for a token, not a credential
	pathCampaigns = "/api/client/campaign"
	pathExpense   = "/api/client/statistics/expense"
	pathProducts  = "/api/client/statistics/products/sku"
	pathSelected  = "/api/client/statistic/orders/generate"
	pathAll       = "/api/client/statistics/all_sku_promo/orders/generate"
	pathDownload  = "/api/client/statistics/report"
	pathStatus    = "/api/client/statistics/{UUID}"
)

// The refusal codes of the cabinet. A code's text is marketplace.ozon.second_key.* or marketplace.ozon.refusal.* of messages/ru.json.
const (
	CodeRequired            = "required"
	CodeSecondKeyUnreadable = "second_key_unreadable"
	CodeSecondKeyRefused    = "second_key_refused"
	CodeTokenUnreadable     = "second_key_token_unreadable"
	CodeRequestRefused      = "request_refused"
	CodeAnswerUnreadable    = "answer_unreadable"
	CodeHeader              = "report_header"
	CodeReportUnreadable    = "report_unreadable"
	CodeReportFailed        = "report_failed"
	CodeReportNotReady      = "report_not_ready"
)

// The fields of the second key, and where a refusal of each lies (api/wyo.yaml: `second.<field>`).
const (
	fieldClientID     = "client_id"
	fieldClientSecret = "client_secret"
	pathClientID      = "second." + fieldClientID
	pathClientSecret  = "second." + fieldClientSecret
)

// The numbers of the readings.
const (
	// campaignPage is the page size asked of the list of campaigns; Ozon's own is not documented (OPA gap 8), so the list is read
	// until a page brings no campaign not seen before.
	campaignPage = 100
	// clickCampaigns is how many campaigns one request of the products' spend names (the export rule of 10 campaigns, OPA 3).
	clickCampaigns = 10
	// pollWait is the wait before every look at a report (not sourced: OPA gap 12 gives no time for a report).
	pollWait = 5 * time.Second
	// maxLooks is how many looks at one report are made before the reading gives up: 5 minutes (not sourced, the cautious choice).
	maxLooks = 60
	// maxAnswer is the longest answer read of any request.
	maxAnswer = 64 << 20
	// currency is the cabinet's one currency: its amounts are roubles («Расход в рублях», OPA 4.3).
	currency = "RUB"
)

// Options are what the cabinet needs of the program around it.
type Options struct {
	// TestBase is the fake's address of a test build; the host's name is put after it. Empty means the real host.
	TestBase string
	// Clock gives the moment tokens and days are counted from.
	Clock clock.Clock
	// Wait waits between two looks at a report; the default waits for real.
	Wait schedule.Waiter
}

// Cabinet reads the advertising cabinet of Ozon.
type Cabinet struct {
	opts Options

	// fetchMu lets one request for a token go at a time: two readings that need a token ask one.
	fetchMu sync.Mutex

	mu     sync.RWMutex
	tokens map[string]token // by the client's number
}

// New returns the cabinet.
func New(o Options) *Cabinet {
	if o.Clock == nil {
		o.Clock = clock.Real{}
	}

	if o.Wait == nil {
		o.Wait = schedule.TimerWaiter
	}

	return &Cabinet{opts: o, tokens: map[string]token{}}
}

// KeyFields are the fields of the second key's form: the client's number, which is shown, and its secret.
func KeyFields() []marketplace.KeyField {
	return []marketplace.KeyField{{Name: fieldClientID}, {Name: fieldClientSecret, Secret: true}}
}

// Advertising is the description of the cabinet's readings (marketplace.Description.Advertising): a window of 62 days (the longest
// span of an export, OPA 3), a history of 12 months, the last 7 days read again every day after 10:00 Moscow time (when a day's figures
// are final is not documented, OPA gap 11), and the second key.
func Advertising() marketplace.AdvertisingOf {
	return marketplace.AdvertisingOf{
		WindowDays: 62, History: 365 * 24 * time.Hour, RecentDays: 7, Second: marketplace.SecondKey{Fields: KeyFields()},
		DailyAfter: 10 * time.Hour,
		// The accruals of Ozon's money document hold the advertising paid from the balance (OSM I3), so the cabinet's billed spend is
		// shown beside them and never counted again (the cautious choice of plan section C, OPA gap 15).
		InMoneyDocument: true,
	}
}

// The groups of the cabinet's limits. Whose the 100 000 requests a day and the 2 000 exports a day are is not documented (OPA gap 5),
// so both are counted for all the accounts together (the cautious choice).
const (
	groupRequests = "ozon-performance"
	groupExports  = "ozon-performance-export"
)

// Limit gives a limit group of the cabinet by name. The requests are spread over the day so that 100 000 are never reached: one every
// 885 ms is 97 600 a day, with a burst of 100. An export every 43.5 s is 1 986 a day, with a burst of 10 (OPA 3).
func Limit(name string) (marketplace.LimitGroup, bool) {
	switch name {
	case groupRequests:
		return marketplace.LimitGroup{Global: true, Name: groupRequests, Interval: 885 * time.Millisecond, Burst: 100}, true
	case groupExports:
		return marketplace.LimitGroup{Global: true, Name: groupExports, Interval: 43500 * time.Millisecond, Burst: 10}, true
	default:
		return marketplace.LimitGroup{}, false
	}
}

// Routes lists every request the cabinet may send. None writes: the token is asked, the reports are only made (a report is a file
// the cabinet makes, not a change of a campaign), and a request of a second-key route carries the second key's token, never the
// account's own key. The order matters: a route is matched first-come, so the fixed paths come before {UUID}.
func (c *Cabinet) Routes() []marketplace.Route {
	second := func(method, path, group string) marketplace.Route {
		return marketplace.Route{Method: method, Template: path, Group: group, Host: Host, Key: marketplace.KeySecond}
	}

	token := second(http.MethodPost, pathToken, groupRequests)
	token.KeyBody = true

	return []marketplace.Route{
		token,
		second(http.MethodGet, pathCampaigns, groupRequests),
		// Every request of an export counts as one export per campaign it names (plan section C, OPA gap 6).
		second(http.MethodGet, pathExpense, groupExports),
		// «Не расходует лимиты Performance API» (OPA 4.3).
		second(http.MethodPost, pathProducts, groupRequests),
		second(http.MethodPost, pathSelected, groupExports),
		second(http.MethodGet, pathAll, groupExports),
		second(http.MethodGet, pathDownload, groupRequests),
		second(http.MethodGet, pathStatus, groupRequests),
	}
}

// ErrorWords reads Ozon's words out of an answer that is not a success: the cabinet's error is «{"error": "text"}» (OPA 5).
func ErrorWords(body []byte) string {
	body = bytes.TrimSpace(body)

	var shape struct {
		Error string `json:"error"`
	}

	if err := json.Unmarshal(body, &shape); err == nil {
		return strings.TrimSpace(shape.Error)
	}

	return adapterkit.Cut(string(body))
}
