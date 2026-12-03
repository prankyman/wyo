package performance_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	stdsync "sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
	"github.com/prankyman/wyo/internal/fakes/ozonperformance"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/ozon/performance"
	"github.com/prankyman/wyo/internal/sync"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// The days of the tests: the kit's clock stands at midday of 2026-11-18 in Moscow.
const (
	yesterday = "2026-11-17"
	weekAgo   = "2026-11-11"
)

// cabinetAdapter is the cabinet as an adapter the engine's caller can drive: its routes, its limits, its host and its second key,
// and nothing else. The Ozon adapter does the same by delegating (internal/marketplace/ozon).
type cabinetAdapter struct{ cab *performance.Cabinet }

func (a cabinetAdapter) Describe() marketplace.Description {
	return marketplace.Description{
		Code: "ozon", Mark: "azure", KeyFields: []marketplace.KeyField{{Name: "api"}},
		Capabilities: []marketplace.Capability{marketplace.AdvertisingRead},
		Advertising:  marketplace.AdvertisingOf{WindowDays: 62, History: 365 * 24 * time.Hour, RecentDays: 7, Second: marketplace.SecondKey{Fields: performance.KeyFields()}},
	}
}

func (a cabinetAdapter) Routes() []marketplace.Route { return a.cab.Routes() }

func (a cabinetAdapter) Limit(name string, _ bool) (marketplace.LimitGroup, bool) {
	return performance.Limit(name)
}

func (a cabinetAdapter) Capable(marketplace.Capability, bool) bool { return true }

func (a cabinetAdapter) Authorize(http.Header, marketplace.Key) {}

func (a cabinetAdapter) Hosts() []string { return []string{performance.Host} }

func (a cabinetAdapter) ErrorOf(_ int, body []byte) (string, string) {
	return "", performance.ErrorWords(body)
}

func (a cabinetAdapter) ReadSecondKey(key marketplace.Key) (marketplace.Key, error) {
	return a.cab.ReadSecondKey(key)
}

func (a cabinetAdapter) CheckSecondKey(ctx context.Context, conn marketplace.Conn) error {
	return a.cab.CheckSecondKey(ctx, conn)
}

func (a cabinetAdapter) AuthorizeSecond(h http.Header, key marketplace.Key) {
	a.cab.AuthorizeSecond(h, key)
}

func (a cabinetAdapter) SecondKeyBody(key marketplace.Key) ([]byte, error) {
	return a.cab.SecondKeyBody(key)
}

// rig is the cabinet in front of a handler, behind the engine's caller.
type rig struct {
	kit      *synckit.Kit
	cab      *performance.Cabinet
	adapter  cabinetAdapter
	accounts atomic.Int64
	clients  atomic.Int64

	mu    stdsync.Mutex
	waits []time.Duration
}

// wait is the cabinet's wait between two looks at a report: it records the wait and moves the kit's clock by it, so that no test
// waits for real.
func (r *rig) wait(ctx context.Context, d time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	r.waits = append(r.waits, d)
	r.mu.Unlock()

	r.kit.Clock.Advance(d)

	return nil
}

func (r *rig) waited() []time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()

	return append([]time.Duration(nil), r.waits...)
}

func newRigOn(t *testing.T, build func(clk *clock.Fixed) http.Handler) *rig {
	t.Helper()

	r := &rig{}
	r.kit = synckit.NewFor(t, build)
	r.cab = performance.New(performance.Options{TestBase: r.kit.URL, Clock: r.kit.Clock, Wait: r.wait})
	r.adapter = cabinetAdapter{cab: r.cab}

	return r
}

// newRig is the cabinet in front of the fake advertising cabinet.
func newRig(t *testing.T) *rig {
	t.Helper()

	return newRigOn(t, func(clk *clock.Fixed) http.Handler {
		return ozonperformance.New(ozonperformance.Options{Clock: clk, Delay: fakekit.ClockDelayer{Clock: clk}}).Handler()
	})
}

// secretOf is the secret of every client the rig makes: distinctive, so that a canary test finds it.
const secretOf = "a-distinctive-client-secret-of-the-cabinet-4711"

// client makes a client of its own at the fake (the fake keeps a state per client ID), set up with extra, and returns its second key.
func (r *rig) client(t *testing.T, extra map[string]any) marketplace.Key {
	t.Helper()

	id := fmt.Sprintf("%s-%d@advertising.performance.ozon.ru", strings.ReplaceAll(t.Name(), "/", "-"), r.clients.Add(1))
	key := marketplace.Key{"client_id": id, "client_secret": secretOf}

	in := map[string]any{"client_secret": secretOf}
	for k, v := range extra {
		in[k] = v
	}

	r.control(t, key, http.MethodPost, "setup", in, nil)

	return key
}

// conn keeps the second key as an account's second key and gives the cabinet the engine's Conn for it. The caller may wait as long
// as it takes for the budget: a test reads many exports.
func (r *rig) conn(t *testing.T, key marketplace.Key) marketplace.Conn {
	t.Helper()

	id := r.accounts.Add(1)
	name := fmt.Sprintf("account.%d.second", id)

	if err := r.kit.Vault.Put(t.Context(), name, marketplace.PackKey(performance.KeyFields(), key)); err != nil {
		t.Fatalf("Vault.Put: %v", err)
	}

	return r.kit.Caller.Conn(sync.Target{
		Adapter: r.adapter, AccountID: id, Job: "test", SecondSecretName: name, Second: key["client_id"], MaxWait: 24 * time.Hour,
	})
}

// control drives the fake for the client.
func (r *rig) control(t *testing.T, key marketplace.Key, method, path string, in, out any) {
	t.Helper()

	err := fakekit.NewControl(r.kit.URL+"/"+performance.Host, key["client_id"], r.kit.HTTP).Do(t.Context(), method, "/__control/"+path, in, out)
	if err != nil {
		t.Fatalf("control %s: %v", path, err)
	}
}

// advertise makes a campaign of the client run on a day and returns its number.
func (r *rig) advertise(t *testing.T, key marketplace.Key, day string, extra map[string]any) string {
	t.Helper()

	in := map[string]any{"day": day}
	for k, v := range extra {
		in[k] = v
	}

	var out struct {
		Campaign string `json:"campaign"`
	}

	r.control(t, key, http.MethodPost, "advertise", in, &out)

	return out.Campaign
}

// callsOf lists the calls the fake received for the client.
func (r *rig) callsOf(t *testing.T, key marketplace.Key) []fakekit.Call {
	t.Helper()

	list, err := fakekit.NewControl(r.kit.URL+"/"+performance.Host, key["client_id"], r.kit.HTTP).Calls(t.Context())
	if err != nil {
		t.Fatalf("Calls: %v", err)
	}

	return list
}

// callsTo counts the calls the fake received for the client at a path.
func (r *rig) callsTo(t *testing.T, key marketplace.Key, path string) int {
	t.Helper()

	n := 0

	for _, c := range r.callsOf(t, key) {
		if c.Path == path {
			n++
		}
	}

	return n
}

// scripted is a handler of the test's own: it gives a token to anybody and answers the methods the test names, by path; any other
// path is 404. It stands in for the fake where a test needs an answer the fake would never give (a file of another shape).
type scripted map[string]http.HandlerFunc

func (s scripted) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/"+performance.Host)

	if path == "/api/client/token" {
		_, _ = io.WriteString(w, `{"access_token":"scripted-token","expires_in":1800,"token_type":"Bearer"}`)

		return
	}

	if handle, ok := s[path]; ok {
		handle(w, r)

		return
	}

	http.NotFound(w, r)
}

// text answers a handler with a status and a body.
func text(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

// newScripted is the cabinet in front of a handler of the test's own, with one campaign of the number 77 that is a pay-per-click one.
func newScripted(t *testing.T, s scripted) *rig {
	t.Helper()

	for path, answer := range map[string]http.HandlerFunc{
		expensePath: text(http.StatusOK, ""), productsPath: text(http.StatusOK, `{"rows":[]}`), selectedPath: text(http.StatusOK, `{"UUID":"0-done"}`),
		allPath: text(http.StatusOK, `{"UUID":"0-done"}`), statusPrefix + "-done": text(http.StatusOK, `{"state":"OK"}`), downloadPath: text(http.StatusOK, emptyReport),
	} {
		if _, ok := s[path]; !ok {
			s[path] = answer
		}
	}

	if _, ok := s["/api/client/campaign"]; !ok {
		s["/api/client/campaign"] = func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("page") == "1" || r.URL.Query().Get("page") == "" {
				_, _ = io.WriteString(w, `{"list":[{"id":"77","title":"Кампания 77","advObjectType":"SKU"}]}`)

				return
			}

			_, _ = io.WriteString(w, `{"list":[]}`)
		}
	}

	return newRigOn(t, func(*clock.Fixed) http.Handler { return s })
}

// secondOf is a second key of the scripted handler, which accepts any.
func secondOf(r *rig, t *testing.T) marketplace.Conn {
	t.Helper()

	return r.conn(t, marketplace.Key{"client_id": "scripted@advertising.performance.ozon.ru", "client_secret": secretOf})
}

// newRigOnHandler is the cabinet in front of a handler of the test's own.
func newRigOnHandler(t *testing.T, h http.Handler) *rig {
	t.Helper()

	return newRigOn(t, func(*clock.Fixed) http.Handler { return h })
}

// emptyReport is a report of orders that holds its header and nothing else.
const emptyReport = "Дата;Номер заказа;SKU продвигаемого товара;Расход, ₽\n"

// callLog writes the fake's calls one a line — the order, the method, the path and the status — for a failure's message.
func callLog(calls []fakekit.Call) string {
	var b strings.Builder

	for _, c := range calls {
		fmt.Fprintf(&b, "%d %s %s %s?%s -> %d\n", c.Sequence, c.At.Format(time.TimeOnly), c.Method, c.Path, c.Query, c.Status)
	}

	return b.String()
}
