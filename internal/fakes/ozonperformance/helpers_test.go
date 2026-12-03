package ozonperformance_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
	"github.com/prankyman/wyo/internal/fakes/ozonperformance"
)

// moscow is the zone the tests' moments are written in.
var moscow = time.FixedZone("MSK", 3*60*60)

// midday is the moment the fake's clock stands at when a test starts: 2026-10-01, so that yesterday is 2026-09-30.
var midday = time.Date(2026, 10, 1, 12, 0, 0, 0, moscow)

const (
	today     = "2026-10-01"
	yesterday = "2026-09-30"
	secret    = "a-distinctive-client-secret-of-the-test-4711"
)

// answer is what a call returned.
type answer struct {
	status int
	body   string
	header http.Header
}

// rig is one fake cabinet started in the test's own process. The client ID is the test's own, so tests running side by side never
// share a state.
type rig struct {
	t        *testing.T
	clock    *clock.Fixed
	srv      *httptest.Server
	clientID string
	ctl      *fakekit.Control
}

func newRig(t *testing.T) *rig {
	t.Helper()

	fixed := clock.NewFixed(midday)
	srv := httptest.NewServer(ozonperformance.New(ozonperformance.Options{Clock: fixed, Delay: fakekit.ClockDelayer{Clock: fixed}}).Handler())
	t.Cleanup(srv.Close)

	id := strings.ReplaceAll(t.Name(), "/", "-") + "@advertising.performance.ozon.ru"

	return &rig{t: t, clock: fixed, srv: srv, clientID: id, ctl: fakekit.NewControl(srv.URL, id, srv.Client())}
}

// ready is newRig with the client set up, as a seller's second key is.
func ready(t *testing.T, extra map[string]any) *rig {
	t.Helper()

	r := newRig(t)
	r.control("setup", with(map[string]any{"client_secret": secret}, extra), nil)

	return r
}

func with(base, extra map[string]any) map[string]any {
	for k, v := range extra {
		base[k] = v
	}

	return base
}

// send calls the fake with a token (empty: none) and a JSON body (empty: none).
func (r *rig) send(method, path, token, body string) answer {
	r.t.Helper()

	req, err := http.NewRequestWithContext(r.t.Context(), method, r.srv.URL+path, strings.NewReader(body))
	if err != nil {
		r.t.Fatalf("request: %v", err)
	}

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	res, err := r.srv.Client().Do(req)
	if err != nil {
		r.t.Fatalf("%s %s: %v", method, path, err)
	}

	defer func() { _ = res.Body.Close() }()

	raw, err := io.ReadAll(res.Body)
	if err != nil {
		r.t.Fatalf("read the answer: %v", err)
	}

	return answer{status: res.StatusCode, body: string(raw), header: res.Header}
}

// token asks for a token the way the wyo server does and returns it.
func (r *rig) token() string {
	r.t.Helper()

	got := r.send(http.MethodPost, "/api/client/token", "",
		`{"client_id":"`+r.clientID+`","client_secret":"`+secret+`","grant_type":"client_credentials"}`)
	if got.status != http.StatusOK {
		r.t.Fatalf("the token was refused: %d %s", got.status, got.body)
	}

	var out struct {
		AccessToken string `json:"access_token"`
	}

	if err := json.Unmarshal([]byte(got.body), &out); err != nil || out.AccessToken == "" {
		r.t.Fatalf("the token answer is %s: %v", got.body, err)
	}

	return out.AccessToken
}

// control drives the fake for the client.
func (r *rig) control(path string, in, out any) {
	r.t.Helper()

	method := http.MethodPost
	if path == "exports" || path == "calls" {
		method = http.MethodGet
	}

	if err := r.ctl.Do(r.t.Context(), method, "/__control/"+path, in, out); err != nil {
		r.t.Fatalf("control %s: %v", path, err)
	}
}

// controlRefused sends a control call that must be refused, and returns its status and words.
func (r *rig) controlRefused(path string, in any) (int, string) {
	r.t.Helper()

	err := r.ctl.Do(r.t.Context(), http.MethodPost, "/__control/"+path, in, nil)
	if err == nil {
		r.t.Fatalf("control %s was taken, want it refused", path)
	}

	return 0, err.Error()
}

// advertise makes a campaign run on a day and returns its number.
func (r *rig) advertise(day string, extra map[string]any) string {
	r.t.Helper()

	var out struct {
		Campaign string `json:"campaign"`
	}

	r.control("advertise", with(map[string]any{"day": day}, extra), &out)

	return out.Campaign
}
