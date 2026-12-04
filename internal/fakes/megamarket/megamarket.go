// Package megamarket is the fake Мегамаркет: a program in the test's own process that answers the six methods of Мегамаркет's API
// that the wyo server uses, in the shapes of Мегамаркет's own description files (api/megamarket/), so that the code which talks to
// Мегамаркет is tested against something that behaves like it and never calls the real one (rule R3).
//
// The six methods, all POST with a JSON body:
//   - order/search (/api/market/v1/orderService/order/search) and order/get (/api/market/v2/orderService/order/get), the orders
//     of the DBS file: the token is in the body, data.token (orders.go);
//   - store/find (/api/merchantIntegration/cc/v1/store/find), the shops of the C&C file (shops.go);
//   - card/get, card/getAttributes and stock/get (/api/merchantIntegration/assortment/v1/...), the cards and the stock of the
//     Assortment file (cards.go, stock.go);
//
// and the token of the last four is in the header X-Merchant-Token. A call whose token is in the wrong place, never set up or
// missing is refused as 401 in Мегамаркет's words, so a test proves where the wyo server puts the token.
//
// The fake keeps a cautious limit of its own, one request a second for a token on the injected clock and one request in flight
// (limit.go), because Мегамаркет's documents name no limit for these methods. Where the documents say nothing the fake had to
// choose, and its code says so: «the fake's choice, not Мегамаркет's».
//
// The wyo server of a test build calls <the fake's address>/api.megamarket.tech/<method>: the fake takes that first part of the
// path off, so a call may carry it or not, and so may a control call. The call log therefore records the path without it.
//
// Every shipment carries a made-up buyer (buyer.go). The state is per token: give every test a token of its own and set it up
// with /__control/setup (control.go) before the token can call anything.
package megamarket

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
)

// Host is the host the real API lives on. A test build of the wyo server puts it as the first part of a path.
const Host = "api.megamarket.tech"

// headerToken is the header that carries the token of the Assortment and C&C methods.
const headerToken = "X-Merchant-Token"

// The paths of the six methods.
const (
	pathSearch     = "/api/market/v1/orderService/order/search"
	pathGet        = "/api/market/v2/orderService/order/get"
	pathStores     = "/api/merchantIntegration/cc/v1/store/find"
	pathCards      = "/api/merchantIntegration/assortment/v1/card/get"
	pathAttributes = "/api/merchantIntegration/assortment/v1/card/getAttributes"
	pathStock      = "/api/merchantIntegration/assortment/v1/stock/get"
)

// Options builds a Server.
type Options struct {
	// Clock gives every moment the fake reports and counts its limit by.
	Clock clock.Clock
	// Delay waits for a queued "slow" fault. Nil means a real timer.
	Delay fakekit.Delayer
}

// Server is one fake Мегамаркет.
type Server struct {
	opts    Options
	kit     *fakekit.Kit[state]
	handler http.Handler
}

// New returns a fake Мегамаркет.
func New(o Options) *Server {
	s := &Server{opts: o}

	s.kit = fakekit.New(fakekit.Options[state]{
		Clock:    o.Clock,
		Delay:    o.Delay,
		NewState: func() *state { return newState(o.Clock) },
		Key:      keyOf,
		Dialect: fakekit.Dialect{
			Unauthorized: func(w http.ResponseWriter) { writeRefusal(w, refusalUnauthorized) },
			// Мегамаркет tells no time to wait, so the retry time of a queued fault is not told.
			TooManyRequests: func(w http.ResponseWriter, _ time.Duration) { writeRefusal(w, refusalTooMany) },
			ServerError:     func(w http.ResponseWriter) { writeRefusal(w, refusalInternal) },
		},
	})

	api := http.NewServeMux()
	s.routes(api)

	control := http.NewServeMux()
	s.controlRoutes(control)

	s.handler = fakekit.WithoutHost(Host, fakekit.LimitInFlight(1, countedKey, func(w http.ResponseWriter) { writeRefusal(w, refusalTooMany) }, s.kit.Wrap(control, api)))

	return s
}

// Handler is the whole fake: Мегамаркет's methods and the control calls under /__control/.
func (s *Server) Handler() http.Handler { return s.handler }

// Hosts lists the hosts the fake stands for: the first part of a path that sends a call to it.
func (*Server) Hosts() []string { return []string{Host} }

// keyOf is the token of a request, read where Мегамаркет puts it: data.token of the body for the two order methods, the header
// X-Merchant-Token for the others. A token in the other place is not found, so the call is refused as unauthorized. A control
// call carries the token in the Authorization header, which is how fakekit.Control sends it.
func keyOf(r *http.Request) string {
	switch {
	case isControl(r):
		return fakekit.KeyFromAuthorization(r)
	case r.URL.Path == pathSearch || r.URL.Path == pathGet:
		return tokenOfBody(r)
	default:
		return strings.TrimSpace(r.Header.Get(headerToken))
	}
}

func isControl(r *http.Request) bool { return strings.HasPrefix(r.URL.Path, fakekit.ControlPrefix) }

// countedKey is the token of a request that the wall of one request in flight counts: a control call and a call without a token are
// not counted.
func countedKey(r *http.Request) string {
	if isControl(r) {
		return ""
	}

	return keyOf(r)
}

// tokenOfBody reads data.token of the body and gives the body back intact, so that the kit and the method can read it after.
func tokenOfBody(r *http.Request) string {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return ""
	}

	r.Body = io.NopCloser(bytes.NewReader(raw))

	var in struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}

	if json.Unmarshal(raw, &in) != nil {
		return ""
	}

	return strings.TrimSpace(in.Data.Token)
}

// call is one call being answered, with the state of its token locked.
type call struct {
	w  http.ResponseWriter
	r  *http.Request
	st *state
}

func (c *call) json(status int, v any) { fakekit.JSON(c.w, status, v) }

// body reads the JSON body into dst and answers 400 itself when it cannot be read; it says whether to go on. Мегамаркет's request
// is read as it is written: a field the fake does not know is left alone. An empty body leaves dst as it was.
func (c *call) body(dst any) bool {
	raw, err := io.ReadAll(c.r.Body)
	if err != nil {
		badRequest(c.w, "the request body cannot be read: "+err.Error())

		return false
	}

	if len(raw) == 0 {
		return true
	}

	if err := json.Unmarshal(raw, dst); err != nil {
		badRequest(c.w, "the request body cannot be read: "+err.Error())

		return false
	}

	return true
}

func (s *Server) routes(mux *http.ServeMux) {
	table := map[string]func(*call){
		pathSearch:     (*call).orderSearch,
		pathGet:        (*call).orderGet,
		pathStores:     (*call).storeFind,
		pathCards:      (*call).cardGet,
		pathAttributes: (*call).cardGetAttributes,
		pathStock:      (*call).stockGet,
	}

	for pattern, handle := range advertisingMethods() {
		table[pattern] = handle
	}

	for pattern, handle := range table {
		mux.HandleFunc(pattern, s.serve(handle))
	}

	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) { writeRefusal(w, refusalNotFound) })
}

// serve makes the handler of a method: a method called with another HTTP method than POST is refused first, then the token is
// looked at under its state's lock.
func (s *Server) serve(handle func(*call)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			writeRefusal(w, refusalMethodNotAllowed)

			return
		}

		s.kit.Use(s.kit.KeyOf(r), func(st *state) {
			// A token that was never set up is unknown. The limit is counted once the token is known, so that a call refused for its
			// token uses nothing.
			if !st.ready {
				writeRefusal(w, refusalUnauthorized)

				return
			}

			if !st.admit(w) {
				return
			}

			handle(&call{w: w, r: r, st: st})
		})
	}
}
