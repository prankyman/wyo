package ozonperformance_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/fakes/ozonperformance"
)

func TestTheFakeStandsForTheHostOfTheCabinetAndAcceptsAPathWithItOrWithout(t *testing.T) {
	t.Parallel()

	if got := ozonperformance.New(ozonperformance.Options{}).Hosts(); len(got) != 1 || got[0] != "api-performance.ozon.ru" {
		t.Fatalf("the hosts are %v", got)
	}

	r := ready(t, nil)
	token := r.token()

	for _, prefix := range []string{"", "/api-performance.ozon.ru"} {
		if got := r.send(http.MethodGet, prefix+"/api/client/campaign", token, ""); got.status != http.StatusOK {
			t.Errorf("GET %s/api/client/campaign answered %d %s", prefix, got.status, got.body)
		}
	}
}

func TestTheTokenIsGivenWithItsEndAndEveryOtherMethodNeedsIt(t *testing.T) {
	t.Parallel()

	r := ready(t, map[string]any{"token_seconds": 600})

	got := r.send(http.MethodPost, "/api/client/token", "",
		`{"client_id":"`+r.clientID+`","client_secret":"`+secret+`","grant_type":"client_credentials"}`)
	if got.status != http.StatusOK || !strings.Contains(got.body, `"expires_in":600`) || !strings.Contains(got.body, `"token_type":"Bearer"`) ||
		!strings.Contains(got.body, `"access_token":"fake-token-`) {
		t.Fatalf("the token answer is %d %s, want a bearer token that ends in 600 seconds", got.status, got.body)
	}

	// A call without a token, with a token nobody gave, and with a token whose time has passed are refused alike.
	token := r.token()

	for name, tok := range map[string]string{"without a token": "", "with a token nobody gave": "made-up"} {
		if got := r.send(http.MethodGet, "/api/client/campaign", tok, ""); got.status != http.StatusUnauthorized || !strings.Contains(got.body, `"error"`) {
			t.Errorf("%s: %d %s, want 401 with Ozon's body {\"error\": …}", name, got.status, got.body)
		}
	}

	r.clock.Advance(601 * time.Second)

	if got := r.send(http.MethodGet, "/api/client/campaign", token, ""); got.status != http.StatusUnauthorized {
		t.Fatalf("with a token past its end: %d %s, want 401", got.status, got.body)
	}
}

func TestATokenIsRefusedForTheWrongSecretAnUnknownClientAGrantOfAnotherKindAndASecretATestRefused(t *testing.T) {
	t.Parallel()

	r := ready(t, nil)

	cases := []struct {
		name   string
		client string
		body   string
		status int
	}{
		{name: "the wrong secret", client: r.clientID, body: `{"client_id":"` + r.clientID + `","client_secret":"nope","grant_type":"client_credentials"}`, status: http.StatusUnauthorized},
		{name: "a client that was never set up", client: "stranger", body: `{"client_id":"stranger","client_secret":"` + secret + `","grant_type":"client_credentials"}`, status: http.StatusUnauthorized},
		{name: "another grant", client: r.clientID, body: `{"client_id":"` + r.clientID + `","client_secret":"` + secret + `","grant_type":"password"}`, status: http.StatusBadRequest},
		{name: "a body that is not JSON, which names no client", client: "", body: `client_id=1`, status: http.StatusUnauthorized},
		{name: "no client", client: "", body: `{}`, status: http.StatusUnauthorized},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := r.send(http.MethodPost, "/api/client/token", "", tc.body); got.status != tc.status {
				t.Fatalf("%s: %d %s, want %d", tc.name, got.status, got.body, tc.status)
			}
		})
	}

	r.control("refuse-secret", map[string]any{}, nil)

	if got := r.send(http.MethodPost, "/api/client/token", "",
		`{"client_id":"`+r.clientID+`","client_secret":"`+secret+`","grant_type":"client_credentials"}`); got.status != http.StatusUnauthorized {
		t.Fatalf("a secret the cabinet was told to refuse: %d %s, want 401", got.status, got.body)
	}
}

func TestExpiringTheTokensRefusesTheNextCallAndANewTokenWorks(t *testing.T) {
	t.Parallel()

	r := ready(t, nil)
	token := r.token()

	r.control("expire-tokens", map[string]any{}, nil)

	if got := r.send(http.MethodGet, "/api/client/campaign", token, ""); got.status != http.StatusUnauthorized {
		t.Fatalf("the token that was expired: %d %s, want 401", got.status, got.body)
	}

	if got := r.send(http.MethodGet, "/api/client/campaign", r.token(), ""); got.status != http.StatusOK {
		t.Fatalf("a new token: %d %s, want 200", got.status, got.body)
	}
}

func TestACallLogNeverHoldsTheSecretOrATokenAndNoMethodThatWritesIsEverAnswered(t *testing.T) {
	t.Parallel()

	r := ready(t, nil)
	token := r.token()

	r.send(http.MethodGet, "/api/client/campaign", token, "")
	r.send(http.MethodPost, "/api/client/statistics/products/sku", token, `{"campaignIds":["1"],"dateFrom":"`+yesterday+`","dateTo":"`+yesterday+`"}`)

	// The calls a cabinet would be changed by: no method for them is answered, whichever HTTP method is used.
	for _, change := range []struct{ method, path string }{
		{http.MethodPost, "/api/client/campaign/cpc/product"},
		{http.MethodPut, "/api/client/campaign/1/products"},
		{http.MethodPatch, "/api/client/campaign/1"},
		{http.MethodPost, "/api/client/campaign/1/activate"},
		{http.MethodPost, "/api/client/campaign/1/deactivate"},
		{http.MethodDelete, "/api/client/campaign/1/products"},
	} {
		if got := r.send(change.method, change.path, token, `{}`); got.status != http.StatusNotFound {
			t.Errorf("%s %s answered %d: the fake answers no method that changes a cabinet", change.method, change.path, got.status)
		}
	}

	var log struct {
		Calls []struct {
			Method string `json:"method"`
			Path   string `json:"path"`
			Body   string `json:"body"`
			Header map[string][]string
		} `json:"calls"`
	}

	r.control("calls", nil, &log)

	if len(log.Calls) < 4 {
		t.Fatalf("the call log holds %d calls, want the ones this test made", len(log.Calls))
	}

	for _, c := range log.Calls {
		all := c.Method + c.Path + c.Body + strings.Join(c.Header["Authorization"], "")
		if strings.Contains(all, secret) || strings.Contains(all, token) {
			t.Errorf("the call log holds the secret or the token: %+v", c)
		}
	}
}

func TestAPathThatIsNotAMethodIsNotFoundAndAMethodCalledTheWrongWayIsNotAllowed(t *testing.T) {
	t.Parallel()

	r := ready(t, nil)
	token := r.token()

	if got := r.send(http.MethodGet, "/api/client/nothing/here", token, ""); got.status != http.StatusNotFound {
		t.Errorf("a path that is no method: %d %s, want 404", got.status, got.body)
	}

	if got := r.send(http.MethodPost, "/api/client/campaign", token, ""); got.status != http.StatusMethodNotAllowed || got.header.Get("Allow") != http.MethodGet {
		t.Errorf("the list of campaigns called with POST: %d, allow %q, want 405 and GET", got.status, got.header.Get("Allow"))
	}
}
