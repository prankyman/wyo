package performance_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	stdsync "sync"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/ozon/performance"
)

const (
	tokenPath    = "/api/client/token" //nolint:gosec // G101: the path of the request for a token, not a credential
	campaignPath = "/api/client/campaign"
)

func TestTheSecondKeyBodyIsTheOneRequestForATokenWithTheTwoFieldsAndTheGrant(t *testing.T) {
	t.Parallel()

	cab := performance.New(performance.Options{})

	body, err := cab.SecondKeyBody(marketplace.Key{"client_id": "ID@advertising.performance.ozon.ru", "client_secret": "S3CR3T"})
	if err != nil {
		t.Fatalf("SecondKeyBody: %v", err)
	}

	var got map[string]string
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("the body %s: %v", body, err)
	}

	want := map[string]string{"client_id": "ID@advertising.performance.ozon.ru", "client_secret": "S3CR3T", "grant_type": "client_credentials"}
	if len(got) != 3 || got["client_id"] != want["client_id"] || got["client_secret"] != want["client_secret"] || got["grant_type"] != want["grant_type"] {
		t.Fatalf("the body is %v, want %v", got, want)
	}
}

func TestTheSecondKeyIsReadWithoutCallingAnybodyAndAFieldThatIsMissingOrBrokenIsRefusedOnItsOwnField(t *testing.T) {
	t.Parallel()

	cab := performance.New(performance.Options{})

	good, err := cab.ReadSecondKey(marketplace.Key{"client_id": "  ID@advertising.performance.ozon.ru\n", "client_secret": " S3CR3T "})
	if err != nil || good["client_id"] != "ID@advertising.performance.ozon.ru" || good["client_secret"] != "S3CR3T" || len(good) != 2 {
		t.Fatalf("a working key with spaces around it is read as %v, %v", good, err)
	}

	cases := []struct {
		name  string
		key   marketplace.Key
		field string
		code  string
	}{
		{name: "no client ID", key: marketplace.Key{"client_secret": "S"}, field: "second.client_id", code: performance.CodeRequired},
		{name: "no secret", key: marketplace.Key{"client_id": "I"}, field: "second.client_secret", code: performance.CodeRequired},
		{name: "spaces inside the client ID", key: marketplace.Key{"client_id": "I D", "client_secret": "S"}, field: "second.client_id", code: performance.CodeSecondKeyUnreadable},
		{name: "a line break inside the secret", key: marketplace.Key{"client_id": "I", "client_secret": "S\nS"}, field: "second.client_secret", code: performance.CodeSecondKeyUnreadable},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := cab.ReadSecondKey(tc.key)

			var refusal *marketplace.Refusal
			if !errors.As(err, &refusal) || refusal.Field != tc.field || refusal.Code != tc.code {
				t.Fatalf("the refusal is %+v (%v), want %s on %s", refusal, err, tc.code, tc.field)
			}
		})
	}
}

func TestTheTokenIsAskedOnceAndKeptForEveryCallAfterIt(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.client(t, nil)
	conn := r.conn(t, key)

	for range 3 {
		if _, err := r.cab.Advertising(t.Context(), conn, weekAgo, yesterday); err != nil {
			t.Fatalf("Advertising: %v", err)
		}
	}

	if n := r.callsTo(t, key, tokenPath); n != 1 {
		t.Fatalf("the token was asked %d times for three readings, want once", n)
	}

	// What the cabinet puts in a request is the token only.
	h := http.Header{}
	r.cab.AuthorizeSecond(h, key)

	if got := h.Get("Authorization"); !strings.HasPrefix(got, "Bearer fake-token-") || strings.Contains(got, secretOf) {
		t.Fatalf("Authorization is %q, want the bearer token and never the secret", got)
	}

	other := http.Header{}
	r.cab.AuthorizeSecond(other, marketplace.Key{"client_id": "somebody-else", "client_secret": "x"})

	if len(other) != 0 {
		t.Fatalf("a key that never asked for a token gets the headers %v, want none", other)
	}
}

func TestATokenIsAskedAgainWhenItsTimeIsNearItsEndAndNotBefore(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.client(t, map[string]any{"token_seconds": 600})
	conn := r.conn(t, key)

	ensure := func() {
		t.Helper()

		if err := r.cab.Ensure(t.Context(), conn); err != nil {
			t.Fatalf("Ensure: %v", err)
		}
	}

	ensure()
	r.kit.Clock.Advance(530 * time.Second) // 70 seconds of 600 are left: the margin is a tenth of the time, 60 seconds
	ensure()

	if n := r.callsTo(t, key, tokenPath); n != 1 {
		t.Fatalf("the token was asked %d times with 70 of 600 seconds left, want once", n)
	}

	r.kit.Clock.Advance(20 * time.Second) // 50 seconds are left, less than the margin
	ensure()

	if n := r.callsTo(t, key, tokenPath); n != 2 {
		t.Fatalf("the token was asked %d times with 50 of 600 seconds left, want a new one", n)
	}
}

func TestACallTheCabinetRefusesAsksOneNewTokenAndIsRepeatedOnce(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.client(t, nil)
	conn := r.conn(t, key)
	r.advertise(t, key, yesterday, nil)

	if _, err := r.cab.Advertising(t.Context(), conn, yesterday, yesterday); err != nil {
		t.Fatalf("Advertising: %v", err)
	}

	r.control(t, key, http.MethodPost, "expire-tokens", map[string]any{}, nil)
	before := r.callsTo(t, key, campaignPath)

	window, err := r.cab.Advertising(t.Context(), conn, yesterday, yesterday)
	if err != nil || len(window.Spend) == 0 {
		t.Fatalf("a reading with an expired token is %+v, %v, want the spend", window, err)
	}

	if n := r.callsTo(t, key, tokenPath); n != 2 {
		t.Fatalf("the token was asked %d times, want 2: the first, and one new after the refusal", n)
	}

	// The first page is refused and repeated with the new token (two calls); the page after it, which ends the list, is one more.
	if n := r.callsTo(t, key, campaignPath) - before; n != 3 {
		t.Fatalf("the list of campaigns was asked %d times, want 3: refused, repeated with the new token, and the page that ends the list", n)
	}
}

func TestACallRefusedAgainWithTheNewTokenIsARefusalWithOzonsWordsAndIsNotRepeatedAgain(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.client(t, nil)
	conn := r.conn(t, key)

	if err := fakekit.NewControl(r.kit.URL+"/"+performance.Host, key["client_id"], r.kit.HTTP).QueueFault(t.Context(), fakekit.Fault{
		Kind: fakekit.FaultRefuse, Count: 5, PathSuffix: "/campaign", Status: http.StatusForbidden, Body: `{"error":"access to the campaigns is closed"}`,
	}); err != nil {
		t.Fatalf("QueueFault: %v", err)
	}

	_, err := r.cab.Advertising(t.Context(), conn, yesterday, yesterday)

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != performance.CodeRequestRefused || refusal.Status != http.StatusForbidden ||
		refusal.Params["text"] != "access to the campaigns is closed" || refusal.Params["method"] != campaignPath || refusal.StopsJobs || refusal.State != "" {
		t.Fatalf("the refusal is %+v (%v), want the request refused with 403, Ozon's words and the method, and nothing stopped", refusal, err)
	}

	if n := r.callsTo(t, key, campaignPath); n != 2 {
		t.Fatalf("the list was asked %d times, want 2: refused, then once more with a new token", n)
	}

	if n := r.callsTo(t, key, tokenPath); n != 2 {
		t.Fatalf("the token was asked %d times, want 2", n)
	}
}

func TestACallThatIsNotFoundIsNeverAnExcuseForANewToken(t *testing.T) {
	t.Parallel()

	r := newScripted(t, scripted{"/api/client/campaign": text(http.StatusNotFound, `{"error":"Not Found"}`)})
	conn := secondOf(r, t)

	_, err := r.cab.Advertising(t.Context(), conn, yesterday, yesterday)

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != performance.CodeRequestRefused || refusal.Status != http.StatusNotFound {
		t.Fatalf("the refusal is %+v (%v), want the request refused with 404", refusal, err)
	}

	// The scripted handler counts nothing, but a second token would have been asked at the same address: the second key's Conn tells.
	if got := r.kit.Rows(t); len(got) != 2 {
		t.Fatalf("the journal holds %d rows, want 2: the token and the one list of campaigns", len(got))
	}
}

func TestATokenTheCabinetRefusesIsTheSecondKeysRefusalWithOzonsWordsAndNeverHoldsTheSecret(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.client(t, nil)
	conn := r.conn(t, key)

	if err := r.cab.CheckSecondKey(t.Context(), conn); err != nil {
		t.Fatalf("a working second key: %v", err)
	}

	r.control(t, key, http.MethodPost, "refuse-secret", map[string]any{}, nil)

	err := r.cab.CheckSecondKey(t.Context(), conn)

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) {
		t.Fatalf("the check of a refused key ended with %v, want a refusal", err)
	}

	words, _ := refusal.Params["text"].(string)
	if refusal.Code != performance.CodeSecondKeyRefused || refusal.Status != http.StatusUnauthorized ||
		refusal.Field != "second.client_secret" || refusal.StopsJobs || refusal.State != "" ||
		!strings.Contains(words, "invalid client_id or client_secret") {
		t.Fatalf("the refusal is %+v (%v), want second_key_refused on the secret with Ozon's words, stopping nothing", refusal, err)
	}

	if strings.Contains(err.Error(), secretOf) || strings.Contains(words, secretOf) {
		t.Fatalf("the refusal holds the secret: %v", err)
	}

	// The key that was refused keeps no token: a reading with it asks for one again, and is refused again.
	h := http.Header{}
	r.cab.AuthorizeSecond(h, key)

	if len(h) != 0 {
		t.Fatalf("a key the cabinet refused still has a token: %v", h)
	}
}

func TestACheckAlwaysAsksANewTokenSoAReplacedSecretIsNeverPassedByAnOldToken(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.client(t, nil)
	conn := r.conn(t, key)

	for range 2 {
		if err := r.cab.CheckSecondKey(t.Context(), conn); err != nil {
			t.Fatalf("CheckSecondKey: %v", err)
		}
	}

	if n := r.callsTo(t, key, tokenPath); n != 2 {
		t.Fatalf("two checks asked %d tokens, want 2", n)
	}

	none := r.conn(t, key)
	none.Second = ""

	var refusal *marketplace.Refusal
	if err := r.cab.CheckSecondKey(t.Context(), none); !errors.As(err, &refusal) || refusal.Code != performance.CodeRequired {
		t.Fatalf("a check of a key with no client ID is %v, want the refusal «required»", err)
	}
}

func TestAnAnswerToTheTokenRequestWithoutATokenIsRefusedAsUnreadable(t *testing.T) {
	t.Parallel()

	cases := map[string]string{ //nolint:gosec // G101: made-up answers of the request for a token, not credentials
		"no token":          `{"expires_in":1800,"token_type":"Bearer"}`,
		"an end of no time": `{"access_token":"t","expires_in":0}`,
		"not JSON":          `<html>`,
	}

	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			// The scripted handler answers the token itself, so this one goes through a handler that does not.
			r := newRigOnHandler(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(body)) }))

			err := r.cab.CheckSecondKey(t.Context(), secondOf(r, t))

			var refusal *marketplace.Refusal
			if !errors.As(err, &refusal) || refusal.Code != performance.CodeTokenUnreadable {
				t.Fatalf("the refusal is %+v (%v), want second_key_token_unreadable", refusal, err)
			}
		})
	}
}

// oneDay is a token's life long enough that no token ends while readings at once wait for the fake's one report at a time: those
// waits move the rig's clock by an hour or more, and a token of the default 30 minutes would then be renewed for its age, which is
// not what these tests are about.
var oneDay = map[string]any{"token_seconds": 24 * 60 * 60}

func TestTwoReadingsAtOnceAskOneToken(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.client(t, oneDay)
	first, second := r.conn(t, key), r.conn(t, key)

	var group stdsync.WaitGroup

	for _, conn := range []marketplace.Conn{first, second, first, second} {
		group.Add(1)

		go func() {
			defer group.Done()

			if _, err := r.cab.Advertising(t.Context(), conn, yesterday, yesterday); err != nil {
				t.Errorf("Advertising: %v", err)
			}
		}()
	}

	group.Wait()

	if n := r.callsTo(t, key, tokenPath); n != 1 {
		t.Fatalf("four readings at once asked %d tokens, want one; the fake's calls:\n%s", n, callLog(r.callsOf(t, key)))
	}
}

func TestNeitherTheSecretNorATokenIsEverInTheJournalOrTheLog(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.client(t, nil)
	conn := r.conn(t, key)
	r.advertise(t, key, yesterday, nil)

	if err := r.cab.CheckSecondKey(t.Context(), conn); err != nil {
		t.Fatalf("CheckSecondKey: %v", err)
	}

	if _, err := r.cab.Advertising(t.Context(), conn, weekAgo, yesterday); err != nil {
		t.Fatalf("Advertising: %v", err)
	}

	h := http.Header{}
	r.cab.AuthorizeSecond(h, key)
	token := strings.TrimPrefix(h.Get("Authorization"), "Bearer ")

	if token == "" {
		t.Fatal("the cabinet holds no token after reading")
	}

	var seen strings.Builder

	for _, row := range r.kit.Rows(t) {
		seen.WriteString(row.Path + row.ErrorText + row.ErrorCode)
	}

	seen.WriteString(r.kit.Logs.String())

	if strings.Contains(seen.String(), secretOf) || strings.Contains(seen.String(), token) {
		t.Fatalf("the journal or the log holds the secret or the token: %s", seen.String())
	}
}

func TestAKeyThatLacksAFieldHasNoBodyForTheRequestOfAToken(t *testing.T) {
	t.Parallel()

	cab := performance.New(performance.Options{})

	for _, key := range []marketplace.Key{{}, {"client_id": "I"}, {"client_secret": "S"}} {
		if body, err := cab.SecondKeyBody(key); err == nil {
			t.Errorf("the body of %v is %s, want none", key, body)
		}
	}
}

func TestATokenTheCabinetRefusesWhileAReadingIsGoingIsTheSecondKeysRefusalAndTheReadingStops(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.client(t, nil)
	conn := r.conn(t, key)

	if err := r.cab.Ensure(t.Context(), conn); err != nil {
		t.Fatalf("Ensure: %v", err)
	}

	r.control(t, key, http.MethodPost, "expire-tokens", map[string]any{}, nil)
	r.control(t, key, http.MethodPost, "refuse-secret", map[string]any{}, nil)

	_, err := r.cab.Advertising(t.Context(), conn, yesterday, yesterday)

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != performance.CodeSecondKeyRefused {
		t.Fatalf("the reading ended with %v, want the refusal of the second key", err)
	}

	if n := r.callsTo(t, key, campaignPath); n != 1 {
		t.Fatalf("the list was asked %d times, want once: the new token was refused, so nothing was repeated", n)
	}
}

func TestAnAnswerMarkedAsJSONThatIsNotJSONIsAnUnreadableAnswer(t *testing.T) {
	t.Parallel()

	r := newScripted(t, scripted{"/api/client/campaign": func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"list":[`))
	}})

	_, err := r.cab.Advertising(t.Context(), secondOf(r, t), yesterday, yesterday)

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != performance.CodeAnswerUnreadable || refusal.Params["method"] != campaignPath {
		t.Fatalf("the refusal is %+v (%v), want answer_unreadable of the campaigns' method", refusal, err)
	}
}

func TestAReadingWhoseContextEndedEndsWithTheContextsErrorAndNotWithARefusal(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.client(t, nil)
	conn := r.conn(t, key)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := r.cab.Advertising(ctx, conn, yesterday, yesterday)

	var refusal *marketplace.Refusal
	if err == nil || errors.As(err, &refusal) || !errors.Is(err, context.Canceled) {
		t.Fatalf("the reading ended with %v, want the context's own error", err)
	}
}

func TestSeveralReadingsRefusedAtOnceBecauseTheTokenEndedAskOneNewToken(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.client(t, oneDay)
	conn := r.conn(t, key)

	if err := r.cab.Ensure(t.Context(), conn); err != nil {
		t.Fatalf("Ensure: %v", err)
	}

	r.control(t, key, http.MethodPost, "expire-tokens", map[string]any{}, nil)

	var group stdsync.WaitGroup

	for range 4 {
		group.Add(1)

		go func() {
			defer group.Done()

			if _, err := r.cab.Advertising(t.Context(), conn, yesterday, yesterday); err != nil {
				t.Errorf("Advertising: %v", err)
			}
		}()
	}

	group.Wait()

	if n := r.callsTo(t, key, tokenPath); n != 2 {
		t.Fatalf("the token was asked %d times, want 2: the first, and one new for all four readings; the fake's calls:\n%s", n,
			callLog(r.callsOf(t, key)))
	}
}
