package httpapi_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/prankyman/wyo/internal/httpapi"
	"github.com/prankyman/wyo/internal/testkit/apikit"
)

// While the connection to a fulfilment centre is switched off — in every release (internal/fulfilment/fcswitch, Plan 8a) —
// every address of the connection answers as an address that does not exist, signed out and signed in, with every method,
// even with a hand-over in the database; every other address is answered as before. The walk of every path
// (TestWalkEveryPathWithEveryMethod) proves the same addresses work while the connection is on.
func TestTheConnectionsAddressesAnswerNotFoundWhileTheSwitchIsOff(t *testing.T) {
	t.Parallel()

	f := apikit.New(t).WithOwner(t)
	withAccountAndOrder(t, f)

	deps := f.Deps
	deps.Info.FulfilmentCentre = false

	h, err := httpapi.New(deps)
	if err != nil {
		t.Fatalf("httpapi.New: %v", err)
	}

	// The addresses of Plan 8a, section B.2, as a browser or a fulfilment centre would call them: «Внешний API» and its
	// four sub-addresses, the hand-overs, «Передать заново» of an order, the card of «Обзор» and the notifications.
	hidden := []string{
		"/api/v1/external-api",
		"/api/v1/external-api/check",
		"/api/v1/external-api/warehouses",
		"/api/v1/external-api/marketplaces",
		"/api/v1/external-api/events",
		"/api/v1/handovers",
		"/api/v1/handovers/1",
		"/api/v1/handovers/1/retry",
		"/api/v1/handovers/1/shipping-point",
		"/api/v1/orders/1/exchange/retry",
		"/api/v1/overview/external-api",
		"/hooks/fulfilment/some-text",
	}

	cookie := f.SignIn(t)

	for _, path := range hidden {
		for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
			for who, c := range map[string]*http.Cookie{"signed out": nil, "signed in": cookie} {
				got := apikit.Do(t, h, apikit.Request{Method: method, Path: path, Cookie: c})
				if got.Status != http.StatusNotFound || got.Body != `{"error":{"code":"not_found"}}` {
					t.Errorf("%s %s, %s: status %d, body %q; want 404 not_found", method, path, who, got.Status, got.Body)
				}
			}
		}
	}

	routes, err := httpapi.Routes()
	if err != nil {
		t.Fatalf("Routes: %v", err)
	}

	target := strings.NewReplacer("{group}", "updates", "{id}", "1", "{text}", "some-text")
	described := 0

	for _, r := range routes {
		path := target.Replace(r.Path)
		if slices.Contains(hidden, path) {
			described++

			continue
		}

		got := apikit.Do(t, h, apikit.Request{Method: r.Method, Path: path})

		switch r.Access {
		case httpapi.AccessOwner:
			if got.Status != http.StatusUnauthorized || got.Body != `{"error":{"code":"signed_out"}}` {
				t.Errorf("%s %s, signed out: status %d, body %q; an owner's call outside the connection must still be refused 401",
					r.Method, r.Path, got.Status, got.Body)
			}
		case httpapi.AccessPublic:
			if got.Status == http.StatusNotFound {
				t.Errorf("%s %s: a public call outside the connection was answered 404: %s", r.Method, r.Path, got.Body)
			}
		case httpapi.AccessMarketplaceHook:
			// A marketplace's notification to an address text nobody made is 404 whether the connection is on or off;
			// TestAReleasedServerTakesANotificationOnlyFromTheMarketplacesOwnNetworks (internal/server) proves that a
			// released wyo server, whose connection is off, still takes one.
		case httpapi.AccessSigned:
			t.Errorf("%s %s is signed outside the connection: only the fulfilment centre's notification is signed", r.Method, r.Path)
		default:
			t.Errorf("%s %s has the access %q, which this test does not know how to check", r.Method, r.Path, r.Access)
		}
	}

	// Every hidden address is a call of api/wyo.yaml: 18 calls at the 12 addresses.
	if described != 18 {
		t.Errorf("the hidden addresses hold %d calls of api/wyo.yaml, want 18", described)
	}
}
