package ozon_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/contracttest"
	"github.com/prankyman/wyo/internal/marketplace/ozon/performance"
	"github.com/prankyman/wyo/internal/sync"
)

// The tests of what the Ozon adapter adds to the advertising cabinet: that it hands the contract's calls over to it and gives it its
// routes, its hosts and its limits. What the cabinet reads, and how, is tested once, in its own package
// (internal/marketplace/ozon/performance), and not again here.

const cabinetSecret = "a-secret-of-the-advertising-cabinet-in-a-test"

// cabinetControl drives the fake advertising cabinet for a client of its own.
func (r *rig) cabinetControl(t *testing.T, client, method, path string, in, out any) {
	t.Helper()

	err := fakekit.NewControl(r.kit.URL+"/"+performance.Host, client, r.kit.HTTP).Do(t.Context(), method, "/__control/"+path, in, out)
	if err != nil {
		t.Fatalf("cabinet control %s: %v", path, err)
	}
}

// second makes the second key of the seller whose key it is: a client of its own at the fake cabinet. The fake keeps one cabinet for
// each seller, found by the seller's Client ID.
func (r *rig) second(t *testing.T, key marketplace.Key) marketplace.Key {
	t.Helper()

	second := marketplace.Key{"client_id": key["client_id"] + "@advertising.performance.ozon.ru", "client_secret": cabinetSecret}
	r.cabinetControl(t, second["client_id"], http.MethodPost, "setup", map[string]any{"client_secret": cabinetSecret}, nil)

	r.cabinetsMu.Lock()
	r.cabinets[key["client_id"]] = second
	r.cabinetsMu.Unlock()

	return second
}

// cabinetOf is the second key the seller's cabinet was made with.
func (r *rig) cabinetOf(t *testing.T, key marketplace.Key) marketplace.Key {
	t.Helper()

	r.cabinetsMu.Lock()
	defer r.cabinetsMu.Unlock()

	second, ok := r.cabinets[key["client_id"]]
	if !ok {
		t.Fatalf("the seller %s has no cabinet: the second key was never made", key["client_id"])
	}

	return second
}

// connWithSecond keeps both keys as an account's keys and gives the adapter the engine's Conn for it.
func (r *rig) connWithSecond(t *testing.T, key, second marketplace.Key) marketplace.Conn {
	t.Helper()

	id := r.accounts.Add(1)
	name, secondName := fmt.Sprintf("account.%d.key", id), fmt.Sprintf("account.%d.second", id)

	if err := r.kit.Vault.Put(t.Context(), name, marketplace.PackKey(r.adapter.Describe().KeyFields, key)); err != nil {
		t.Fatalf("Vault.Put: %v", err)
	}

	if err := r.kit.Vault.Put(t.Context(), secondName, marketplace.PackKey(performance.KeyFields(), second)); err != nil {
		t.Fatalf("Vault.Put: %v", err)
	}

	return r.kit.Caller.Conn(sync.Target{
		Adapter: r.adapter, AccountID: id, Job: "test", SecretName: name, SecondSecretName: secondName, Second: second["client_id"],
	})
}

// advertisingFixture is the cabinet's part of the contract suite's fixture.
func advertisingFixture(r *rig) contracttest.AdvertisingFixture {
	return contracttest.AdvertisingFixture{
		Advertise: func(t *testing.T, key map[string]string, day string) string {
			var made struct {
				Campaign string `json:"campaign"`
			}

			r.cabinetControl(t, r.cabinetOf(t, key)["client_id"], http.MethodPost, "advertise", map[string]any{"day": day}, &made)

			return made.Campaign
		},
		Second: func(t *testing.T, key map[string]string) map[string]string { return r.second(t, key) },
		Conn: func(t *testing.T, key, second map[string]string) marketplace.Conn {
			return r.connWithSecond(t, key, second)
		},
		RefuseSecond: func(t *testing.T, second map[string]string) {
			r.cabinetControl(t, second["client_id"], http.MethodPost, "refuse-secret", map[string]any{}, nil)
		},
	}
}

// The routes of the cabinet are methods of Ozon's description file of the cabinet and of the fake, and none writes.
func TestEveryRouteOfTheCabinetIsAMethodOfItsDescriptionFileAndOfTheFakeAndNoneWrites(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile("../../../api/ozon/performance-api.json")
	if err != nil {
		t.Fatalf("read the cabinet's file: %v", err)
	}

	var file struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}

	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatalf("the cabinet's file: %v", err)
	}

	r := newRig(t)
	cabinet := 0

	for _, route := range r.adapter.Routes() {
		if route.Host != performance.Host {
			continue
		}

		cabinet++

		// The request for a token is described in the file's words only (OPA 2), not as a method: the one request that is written by
		// hand (constitution VI).
		if _, ok := file.Paths[route.Template][strings.ToLower(route.Method)]; !ok && !route.KeyBody {
			t.Errorf("%s %s is not a method of the cabinet's description file", route.Method, route.Template)
		}

		if _, ok := file.Paths[route.Template]; ok && route.KeyBody {
			t.Errorf("the request for a token is a method of the file now: the generated client can make it, not a hand-written call")
		}

		if route.Write || route.Key != marketplace.KeySecond || route.NoKey {
			t.Errorf("the route %s %s is %+v: want a reading with the second key", route.Method, route.Template, route)
		}

		path := strings.ReplaceAll(route.Template, "{UUID}", "00000000-0000-4000-8000-000000000000")
		req, _ := http.NewRequestWithContext(t.Context(), route.Method, r.kit.URL+"/"+performance.Host+path, strings.NewReader("{}"))
		req.Header.Set("Authorization", "Bearer nothing")

		res, err := r.kit.HTTP.Do(req)
		if err != nil {
			t.Fatalf("%s: %v", route.Template, err)
		}

		body, _ := io.ReadAll(res.Body)
		_ = res.Body.Close()

		// A request without a good token is refused by a method the fake has (401); a method it lacks is 404 or 405.
		if res.StatusCode == http.StatusMethodNotAllowed || res.StatusCode == http.StatusNotFound && !strings.Contains(string(body), "report") {
			t.Errorf("the fake cabinet does not answer %s %s: %d %s", route.Method, route.Template, res.StatusCode, body)
		}
	}

	if cabinet != 8 {
		t.Errorf("%d routes of the cabinet, want 8", cabinet)
	}
}

// The account's own key never reaches the cabinet, and the second key's secret never leaves in anything but the request for a token.
func TestTheAccountsOwnKeyNeverReachesTheCabinetAndTheCabinetIsAskedWithATokenAlone(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	second := r.second(t, key)
	conn := r.connWithSecond(t, key, second)

	if _, err := r.adapter.Advertising(t.Context(), conn, "2026-11-11", "2026-11-17"); err != nil {
		t.Fatalf("Advertising: %v", err)
	}

	calls, err := fakekit.NewControl(r.kit.URL+"/"+performance.Host, second["client_id"], r.kit.HTTP).Calls(t.Context())
	if err != nil || len(calls) == 0 {
		t.Fatalf("the cabinet's calls: %d, %v", len(calls), err)
	}

	for _, c := range calls {
		for name, values := range c.Header {
			for _, v := range values {
				if strings.Contains(v, key["api_key"]) || strings.Contains(v, cabinetSecret) {
					t.Errorf("the call %s %s carries a key in its header %s", c.Method, c.Path, name)
				}
			}
		}

		if len(c.Header["Api-Key"]) != 0 || len(c.Header["Client-Id"]) != 0 {
			t.Errorf("the call %s %s carries the account's own key", c.Method, c.Path)
		}
	}
}

func TestTheAdapterClaimsTheAdvertisingAndHasTheSecondKeyOfTheCabinetAndItsHostAndItsLimits(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	desc := r.adapter.Describe()

	if !desc.Supports(marketplace.AdvertisingRead) || !r.adapter.Capable(marketplace.AdvertisingRead, false) || !desc.Advertising.Second.Has() ||
		desc.Advertising.DailyAfter.Hours() != 10 {
		t.Errorf("the description is %+v", desc.Advertising)
	}

	if _, ok := r.adapter.Limit("ozon-performance", false); !ok {
		t.Error("the cabinet's group of requests is unknown to the adapter")
	}

	if _, ok := r.adapter.Limit("ozon", false); !ok {
		t.Error("Ozon's own group is unknown to the adapter")
	}

	if _, ok := r.adapter.Limit("other", false); ok {
		t.Error("a group the adapter does not have is known")
	}

	code, words := r.adapter.ErrorOf(http.StatusUnauthorized, []byte(`{"error":"the token is missing"}`))
	if code != "" || words != "the token is missing" {
		t.Errorf("the cabinet's words are %q %q, want its error text", code, words)
	}

	code, words = r.adapter.ErrorOf(http.StatusForbidden, []byte(`{"code":7,"message":"Api-key is deactivated"}`))
	if code != "7" || words != "Api-key is deactivated" {
		t.Errorf("Ozon's words are %q %q, want its code and message", code, words)
	}
}
