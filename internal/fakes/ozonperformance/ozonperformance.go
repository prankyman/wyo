// Package ozonperformance is the fake of Ozon's advertising cabinet (Performance API): a program in the test's own process that
// answers the methods wyo reads advertising spend with, in the shapes of Ozon's own description file
// (api/ozon/performance-api.json), so that the code which talks to the cabinet is tested against something that behaves like it
// and never calls the real one (rule R3). The cabinet has no test environment: this is the only cabinet a test or a development run
// ever meets.
//
// What it keeps of the cabinet's behaviour, each read from the description file or from the research file
// .agents/research/ozon-performance-advertising-check-2026-12-02.md («OPA»):
//
//   - the token: POST /api/client/token with client_id, client_secret and grant_type client_credentials answers access_token,
//     expires_in and token_type (OPA 2); every other method needs «Authorization: Bearer <token>»; a token that has reached the
//     end of its time is refused;
//
//   - the list of campaigns page by page, «Пагинация начинается с единицы» (OPA 6);
//
//   - the spend of campaigns per day as a CSV with its six columns (OPA 4.1), the spend of the products of pay-per-click
//     campaigns per day as JSON, whose dateFrom must not be earlier than the previous day (OPA 4.3), and the two asynchronous
//     reports of pay-per-order spend per order (OPA 4.6 and 5): generated, looked at until their state is OK or ERROR, then
//     downloaded as a CSV;
//
//   - the one limit it models: one export at a time for one client (OPA 3). The daily 100 000 requests it does not count.
//
// The cabinet's documents do not say which HTTP status goes with each of its refusals (OPA 9, «Not documented»). The fake chooses
// them, and says so in a comment at each place: «the fake's choice, not Ozon's». A test that depends on a status depends on the
// fake, not on Ozon. Every refusal has Ozon's own body, {"error": "<words>"} (the schema rpcStatus of the file).
//
// A test build of the wyo server calls <the fake's address>/api-performance.ozon.ru/<method> (marketplace.Origin): the fake takes
// that first part of the path off, so a call may carry it or not, and so may a control call. The call log therefore records the
// path without it, and never a client secret or a token.
//
// The state is per client ID: give every test a client ID of its own, and set it up with /__control/setup before it can ask for a
// token. A control call carries the client ID as its key (fakekit.Control).
package ozonperformance

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
)

// Host is the host the real cabinet lives on. A test build of the wyo server puts it as the first part of a path.
const Host = "api-performance.ozon.ru"

// The methods the fake answers (OPA 1).
const (
	pathToken         = "/api/client/token" //nolint:gosec // G101: the path of the request for a token, not a credential
	pathCampaign      = "/api/client/campaign"
	pathExpense       = "/api/client/statistics/expense"
	pathProductsSKU   = "/api/client/statistics/products/sku"
	pathOrdersReport  = "/api/client/statistic/orders/generate"
	pathAllOrders     = "/api/client/statistics/all_sku_promo/orders/generate"
	pathDownload      = "/api/client/statistics/report"
	pathStatusPrefix  = "/api/client/statistics/"
	secretPlaceholder = "[redacted]"
)

// msk is the zone the cabinet counts its days in: «Даты в отчётах рекламного кабинета группируются по московскому времени» (OPA 4).
var msk = time.FixedZone("MSK", 3*60*60)

// Options builds a Server.
type Options struct {
	// Clock gives every moment the fake reports and counts the end of a token by.
	Clock clock.Clock
	// Delay waits for a queued "slow" fault. Nil means a real timer.
	Delay fakekit.Delayer
}

// route is one method of the cabinet: the HTTP method it is called with, whether it needs a token, and its answer.
type route struct {
	method     string
	needsToken bool
	handle     func(*call)
}

// Server is one fake Ozon advertising cabinet.
type Server struct {
	opts    Options
	kit     *fakekit.Kit[state]
	routes  map[string]route
	handler http.Handler

	// mu guards the tokens given so far, by the client ID each belongs to: a token is asked of the fake before the state of its
	// client is known, so this one is the server's, not a state's.
	mu     sync.Mutex
	owners map[string]string
	tokens int
}

// New returns a fake cabinet.
func New(o Options) *Server {
	s := &Server{opts: o, owners: map[string]string{}}

	s.kit = fakekit.New(fakekit.Options[state]{
		Clock:      o.Clock,
		Delay:      o.Delay,
		NewState:   func() *state { return newState(o.Clock) },
		Key:        s.keyOf,
		RedactBody: redactBody,
		Dialect: fakekit.Dialect{
			Unauthorized:    func(w http.ResponseWriter) { writeError(w, http.StatusUnauthorized, wordsToken) },
			TooManyRequests: tooManyRequests,
			ServerError:     func(w http.ResponseWriter) { writeError(w, http.StatusInternalServerError, "Internal error") },
		},
	})

	s.routes = map[string]route{
		pathToken:        {http.MethodPost, false, (*call).token},
		pathCampaign:     {http.MethodGet, true, (*call).campaigns},
		pathExpense:      {http.MethodGet, true, (*call).expense},
		pathProductsSKU:  {http.MethodPost, true, (*call).productsSKU},
		pathOrdersReport: {http.MethodPost, true, (*call).generateSelected},
		pathAllOrders:    {http.MethodGet, true, (*call).generateAll},
		pathDownload:     {http.MethodGet, true, (*call).download},
	}

	control := http.NewServeMux()
	s.controlRoutes(control)

	s.handler = withoutHost(s.kit.Wrap(control, http.HandlerFunc(s.serveAPI)))

	return s
}

// Handler is the whole fake: the cabinet's methods and the control calls under /__control/.
func (s *Server) Handler() http.Handler { return s.handler }

// Hosts lists the host the fake stands for: the first part of a path that sends a call to it.
func (*Server) Hosts() []string { return []string{Host} }

// keyOf is the key of a request, the client ID the call is for. A control call carries it as its Authorization; the request for a
// token carries it in its body; every other call carries a token, which the fake gave to one client. A token the fake never gave has
// no key, and the kit refuses it as a call with no key.
func (s *Server) keyOf(r *http.Request) string {
	switch {
	case strings.HasPrefix(r.URL.Path, fakekit.ControlPrefix):
		return fakekit.KeyFromAuthorization(r)
	case r.URL.Path == pathToken:
		return clientOfBody(r)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	return s.owners[fakekit.KeyFromAuthorization(r)]
}

// clientOfBody reads the client_id of the request for a token, and puts the body back for the method that answers it.
func clientOfBody(r *http.Request) string {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return ""
	}

	r.Body = io.NopCloser(bytes.NewReader(raw))

	var in struct {
		ClientID string `json:"client_id"`
	}

	_ = json.Unmarshal(raw, &in) // a body that is not JSON has no client: the kit refuses it

	return strings.TrimSpace(in.ClientID)
}

// secretField finds the value of client_secret in the text of a request's body.
var secretField = regexp.MustCompile(`("client_secret"\s*:\s*")[^"]*(")`)

// redactBody keeps the client secret of a request for a token out of the call log.
func redactBody(path, body string) string {
	if path != pathToken {
		return body
	}

	return secretField.ReplaceAllString(body, `${1}`+secretPlaceholder+`${2}`)
}

// withoutHost takes the host off the front of a path, so that a test addresses the fake as the wyo server of a test build does
// (<address>/api-performance.ozon.ru/api/client/token) or as the real host would be (<address>/api/client/token).
func withoutHost(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rest, found := strings.CutPrefix(r.URL.Path, "/"+Host+"/")
		if !found {
			next.ServeHTTP(w, r)

			return
		}

		moved := r.Clone(r.Context())
		moved.URL.Path = "/" + rest
		moved.URL.RawPath = ""

		next.ServeHTTP(w, moved)
	})
}

// call is one call being answered, with the state of its client locked.
type call struct {
	w   http.ResponseWriter
	r   *http.Request
	st  *state
	srv *Server

	// uuid is the identifier a report's call names in its path.
	uuid string
}

func (c *call) json(status int, v any) { fakekit.JSON(c.w, status, v) }

// body reads the JSON body into dst, and answers 400 itself when it cannot be read; an empty body leaves dst as it was. It says
// whether to go on.
func (c *call) body(dst any) bool {
	raw, err := io.ReadAll(c.r.Body)
	if err == nil && len(raw) > 0 {
		err = json.Unmarshal(raw, dst)
	}

	if err != nil {
		writeError(c.w, http.StatusBadRequest, "the request body cannot be read: "+err.Error())

		return false
	}

	return true
}

// serveAPI answers a method of the cabinet. A path that is not a method is refused as «Not Found», and a method called with the
// wrong HTTP method as «method is not allowed» (the fake's choice of both, not Ozon's); then the token is looked at under the
// client's lock. A path of one more segment under /api/client/statistics/ is the state of a report, named by its UUID.
func (s *Server) serveAPI(w http.ResponseWriter, r *http.Request) {
	rt, uuid, known := s.routeOf(r.URL.Path)

	switch {
	case !known:
		writeError(w, http.StatusNotFound, "Not Found")
	case r.Method != rt.method:
		w.Header().Set("Allow", rt.method)
		writeError(w, http.StatusMethodNotAllowed, "method is not allowed")
	default:
		s.kit.Use(s.kit.KeyOf(r), func(st *state) { s.guarded(st, w, r, rt, uuid) })
	}
}

// routeOf finds the method a path is, and the UUID of a report when it names one.
func (s *Server) routeOf(path string) (route, string, bool) {
	if rt, ok := s.routes[path]; ok {
		return rt, "", true
	}

	if uuid, ok := strings.CutPrefix(path, pathStatusPrefix); ok && uuid != "" && !strings.Contains(uuid, "/") {
		return route{http.MethodGet, true, (*call).status}, uuid, true
	}

	return route{}, "", false
}

// guarded is what stands between a call and its method: the token (a method other than the token's own needs one that was given
// and has not reached its end), then the method.
func (s *Server) guarded(st *state, w http.ResponseWriter, r *http.Request, rt route, uuid string) {
	if rt.needsToken && !st.valid(fakekit.KeyFromAuthorization(r)) {
		writeError(w, http.StatusUnauthorized, wordsToken)

		return
	}

	rt.handle(&call{w: w, r: r, st: st, srv: s, uuid: uuid})
}

// The words of the fake's refusals. Ozon's documents give no words for these (OPA 9): the fake's choice, not Ozon's.
const (
	wordsToken       = "the token is missing, unknown or expired"
	wordsCredentials = "invalid client_id or client_secret"
)

// writeError answers a refusal in Ozon's body shape, {"error": "<words>"} (the schema rpcStatus of the description file).
func writeError(w http.ResponseWriter, status int, words string) {
	fakekit.JSON(w, status, map[string]string{"error": words})
}

// tooManyRequests answers a limit met: 429 with the seconds to wait (the fake's choice, not Ozon's: OPA gap 4).
func tooManyRequests(w http.ResponseWriter, retryAfter time.Duration) {
	seconds := max(1, int(retryAfter/time.Second))

	w.Header().Set("Retry-After", strconv.Itoa(seconds))
	writeError(w, http.StatusTooManyRequests, "the limit of requests is reached")
}
