//go:build wyotest

package server_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
	"github.com/prankyman/wyo/internal/server"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/apikit"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// cabinetHost is the host of Ozon's advertising cabinet, the first part of a path at the fake (Plan 12).
const cabinetHost = "api-performance.ozon.ru"

// fakeTokenPrefix is how every token the fake cabinet gives begins («fake-token-1», «fake-token-2» …).
const fakeTokenPrefix = "fake-token-"

// The canary of rule R4 for an account's second key and the token got from it (Plan 12, section F): a distinctive secret of
// Ozon's advertising cabinet is saved through PUT /api/v1/accounts/{id}/second-key; the advertising is read with it, the cabinet
// refuses it and accepts it again, every token is ended so that a new one is asked, the key is replaced, refused on saving and
// removed; the owner's calls about the account, the profit, the campaigns and the journal are made. The secret must be in no log
// line, no journal row, no answer of the wyo server's own API, no error text and not in the database outside the secret store's
// sealed entry; the cabinet's tokens must be nowhere at all — a token lives in the wyo server's memory only. The fake's call log
// proves the secret was sent only in the body of the request for a token, and a token only in the Authorization header.
func TestAnOzonSecondKeyAndItsTokenStayWhereRuleR4PutsThem(t *testing.T) {
	t.Parallel()

	clk := clock.NewFixed(synckit.Noon())
	fake := fakeMarketplaces(t, clk)

	var logs synckit.Buffer

	cfg := server.Options{
		Clock: clk, Log: logTo(&logs), Random: synckit.Middle{}, Location: synckit.Noon().Location(),
		Wait: func(ctx context.Context, d time.Duration) error { clk.Advance(d); return ctx.Err() },
	}
	cfg.Config.Test.MarketplaceURL = fake.URL

	app := openApp(t, cfg)
	ctx := t.Context()

	id, _ := addOzonAccount(t, app, fake.URL, "Канарейка", clk.Now())

	const clientID = "77001-canary@advertising.performance.ozon.ru"

	canary := "CANARY-cabinet-9d4e2a7f1b3c5068"
	cabinet := fakekit.NewControl(fake.URL+"/"+cabinetHost, clientID, fake.Client())
	do := func(path string, in any) {
		if err := cabinet.Do(ctx, http.MethodPost, path, in, nil); err != nil {
			t.Fatalf("control %s: %v", path, err)
		}
	}

	do("/__control/setup", map[string]any{"client_secret": canary})
	do("/__control/advertise", map[string]any{"day": clk.Now().AddDate(0, 0, -1).Format(time.DateOnly)})

	if err := app.Auth.CreateOwner(ctx, "anna", "a long enough password"); err != nil {
		t.Fatalf("CreateOwner: %v", err)
	}

	answers := &answerLog{h: app.Handler()}
	cookie := signInThrough(t, answers)
	call := func(method, path, body string) apikit.Response {
		return answers.call(t, apikit.Request{Method: method, Path: path, Body: body, Cookie: cookie})
	}
	secondKey := fmt.Sprintf(`{"key":{"client_id":%q,"client_secret":%q}}`, clientID, canary)
	account := fmt.Sprintf("/api/v1/accounts/%d", id)

	saved := call(http.MethodPut, account+"/second-key", secondKey)
	if saved.Status != http.StatusOK || !strings.Contains(saved.Body, `"last4":"`+canary[len(canary)-4:]+`"`) {
		t.Fatalf("save the second key: %d %s", saved.Status, saved.Body)
	}

	var errorTexts strings.Builder

	read := func() {
		if err := app.Engine.ReadAdvertisingNow(ctx); err != nil {
			errorTexts.WriteString(err.Error() + "\n")
		}
	}

	read() // a token asked, the advertising read with it

	do("/__control/expire-tokens", map[string]any{})
	read() // the token refused: a new one asked, the reading repeated

	do("/__control/refuse-secret", map[string]any{})
	read()                                                 // the second key refused: kept on the key, with Ozon's words
	call(http.MethodPut, account+"/second-key", secondKey) // refused on saving

	do("/__control/setup", map[string]any{"client_secret": canary})
	call(http.MethodPut, account+"/second-key", secondKey) // replaced
	read()

	for _, path := range []string{
		"/api/v1/accounts", account, "/api/v1/profit", "/api/v1/advertising/campaigns", "/api/v1/journal", "/api/v1/marketplaces",
		"/api/v1/notices",
	} {
		call(http.MethodGet, path, "")
	}

	if removed := call(http.MethodDelete, account+"/second-key", ""); removed.Status != http.StatusOK {
		t.Fatalf("remove the second key: %d %s", removed.Status, removed.Body)
	}

	app.Engine.Wait()

	rows, err := app.Store.Read().JournalEntries(ctx, store.JournalFilter{PageSize: 100000})
	if err != nil {
		t.Fatalf("JournalEntries: %v", err)
	}

	var journalText strings.Builder
	for _, row := range rows {
		_, _ = fmt.Fprintf(&journalText, "%+v\n", row)
	}

	if !strings.Contains(journalText.String(), "/api/client/token") || !strings.Contains(journalText.String(), "key_refused") {
		t.Fatalf("the journal holds no request for a token or no refused key, so the canary proves less than it says:\n%s",
			journalText.String())
	}

	places := map[string]string{
		"a log line": logs.String(), "a journal row": journalText.String(), "an answer": answers.String(), "an error text": errorTexts.String(),
		"the database": databaseText(t, app.Store.Path()),
	}

	for place, text := range places {
		if strings.Contains(text, canary) {
			t.Errorf("the second key's secret is in %s", place)
		}

		if strings.Contains(text, fakeTokenPrefix) {
			t.Errorf("a token of the advertising cabinet is in %s", place)
		}
	}

	onlyInTheTokenRequest(t, cabinet, canary)
}

// onlyInTheTokenRequest reads the fake cabinet's call log: the secret travels in no path, query or header (the fake keeps the body of
// a request for a token with the secret blanked), and a token in no path, query, body or header the log keeps. The log never keeps
// the Authorization header (fakekit), so a token's place there is proven by the cabinet's answers: a reading is answered only with a
// token in that header.
func onlyInTheTokenRequest(t *testing.T, cabinet *fakekit.Control, canary string) {
	t.Helper()

	calls, err := cabinet.Calls(t.Context())
	if err != nil {
		t.Fatalf("Calls: %v", err)
	}

	tokens, answered := 0, 0

	for _, c := range calls {
		switch {
		case strings.HasSuffix(c.Path, "/api/client/token"):
			tokens++
		case c.Status == http.StatusOK:
			answered++
		}

		if strings.Contains(c.Path+c.Query+c.Body, canary) || strings.Contains(c.Path+c.Query+c.Body, fakeTokenPrefix) {
			t.Errorf("the secret or a token is in the path, the query or the body of %s %s", c.Method, c.Path)
		}

		for name, values := range c.Header {
			for _, value := range values {
				if strings.Contains(value, canary) {
					t.Errorf("the secret is in the header %s of %s %s", name, c.Method, c.Path)
				}

				if strings.Contains(value, fakeTokenPrefix) {
					t.Errorf("a token is in the header %s of %s %s", name, c.Method, c.Path)
				}
			}
		}
	}

	if tokens < 3 || answered == 0 {
		t.Fatalf("%d requests for a token and %d readings answered with one, so the canary proves less than it says", tokens, answered)
	}
}
