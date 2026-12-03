package sync_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/journal"
	"github.com/prankyman/wyo/internal/logging"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/sync"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// secondAdapter is an adapter with a second key (Plan 12): the request for a token carries the second key in its body, and the
// readings carry only the token the adapter keeps for the key.
type secondAdapter struct{ adapter }

var secondFields = []marketplace.KeyField{{Name: "client_id"}, {Name: "client_secret", Secret: true}}

func (secondAdapter) Describe() marketplace.Description {
	d := adapter{}.Describe()
	d.Advertising.Second = marketplace.SecondKey{Fields: secondFields}

	return d
}

func (secondAdapter) Routes() []marketplace.Route {
	return append(adapter{}.Routes(),
		marketplace.Route{Method: http.MethodPost, Template: "/api/client/token", Group: "orders", Key: marketplace.KeySecond, KeyBody: true},
		marketplace.Route{Method: http.MethodGet, Template: "/api/client/campaign", Group: "orders", Key: marketplace.KeySecond},
	)
}

func (secondAdapter) ReadSecondKey(key marketplace.Key) (marketplace.Key, error) { return key, nil }

func (secondAdapter) CheckSecondKey(_ context.Context, _ marketplace.Conn) error { return nil }

func (secondAdapter) AuthorizeSecond(h http.Header, key marketplace.Key) {
	h.Set("Authorization", "Bearer token-of-"+key["client_id"])
}

func (secondAdapter) SecondKeyBody(key marketplace.Key) ([]byte, error) {
	return json.Marshal(map[string]string{"client_id": key["client_id"], "client_secret": key["client_secret"]})
}

const secondSecret = "a-distinctive-second-secret-of-the-cabinet-987"

func secondTarget(t *testing.T, k *synckit.Kit) sync.Target {
	t.Helper()

	target := savedTarget(t, k)
	target.Adapter = secondAdapter{}

	packed := marketplace.PackKey(secondFields, marketplace.Key{"client_id": "cabinet-1", "client_secret": secondSecret})
	if err := k.Vault.Put(t.Context(), "account.7.second", packed); err != nil {
		t.Fatalf("Vault.Put: %v", err)
	}

	target.SecondSecretName, target.Second = "account.7.second", "cabinet-1"

	return target
}

func TestASecondKeyRouteCarriesOnlyWhatTheSecondKeyGivesAndNeverTheAccountsKey(t *testing.T) {
	t.Parallel()

	marketplaceSide := &script{}
	k := synckit.New(t, marketplaceSide)
	target := secondTarget(t, k)

	if conn := k.Caller.Conn(target); conn.Second != "cabinet-1" {
		t.Fatalf("Conn.Second = %q, want the second key's shown field", conn.Second)
	}

	if res, err := send(t, k, target, http.MethodPost, "/api/client/token", "anything the adapter sent"); err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("the token: %v, %v", res, err)
	}

	if res, err := send(t, k, target, http.MethodGet, "/api/client/campaign", ""); err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("the campaigns: %v, %v", res, err)
	}

	var body map[string]string
	if err := json.Unmarshal([]byte(marketplaceSide.bodies[0]), &body); err != nil || body["client_secret"] != secondSecret {
		t.Fatalf("the token's body %q, want the second key made into it by the adapter", marketplaceSide.bodies[0])
	}

	if marketplaceSide.auth[0] != "" || marketplaceSide.auth[1] != "Bearer token-of-cabinet-1" {
		t.Fatalf("Authorization %q, want none on the token's request and only the token on the reading", marketplaceSide.auth)
	}

	for _, h := range marketplaceSide.headers {
		for _, values := range h {
			if strings.Contains(strings.Join(values, " "), secretKey) {
				t.Fatalf("the account's own key reached the second key's host: %v", h)
			}
		}
	}

	for _, row := range k.Rows(t) {
		if row.Outcome != journal.Done || strings.Contains(row.ErrorText+row.Path, secondSecret) {
			t.Fatalf("row %+v", row)
		}
	}

	if strings.Contains(k.Logs.String(), secondSecret) {
		t.Fatal("the second key reached a log")
	}
}

func TestASecondKeyRouteOfAnAccountWithoutASecondKeyIsRefusedBeforeItLeaves(t *testing.T) {
	t.Parallel()

	marketplaceSide := &script{}
	k := synckit.New(t, marketplaceSide)
	target := savedTarget(t, k)
	target.Adapter = secondAdapter{}

	_, err := send(t, k, target, http.MethodGet, "/api/client/campaign", "")
	if !errors.Is(err, sync.ErrNoSecondKey) || marketplaceSide.calls() != 0 {
		t.Fatalf("err %v, %d calls; want refused before anything left", err, marketplaceSide.calls())
	}
}

func TestASecondKeyGivenForACheckIsUsedBeforeItIsSaved(t *testing.T) {
	t.Parallel()

	marketplaceSide := &script{}
	k := synckit.New(t, marketplaceSide)
	target := sync.Target{
		Adapter: secondAdapter{}, Job: "key.check",
		SecondKey: logging.Secret(marketplace.PackKey(secondFields, marketplace.Key{"client_id": "c-2", "client_secret": secondSecret})),
		Second:    "c-2",
	}

	if _, err := send(t, k, target, http.MethodPost, "/api/client/token", ""); err != nil {
		t.Fatalf("the token: %v", err)
	}

	if !strings.Contains(marketplaceSide.bodies[0], secondSecret) {
		t.Fatalf("the body %q, want the key given for the check", marketplaceSide.bodies[0])
	}
}

func TestTwoAccountsOfOneSellerShareTheSellersBudget(t *testing.T) {
	t.Parallel()

	marketplaceSide := &script{}
	k := synckit.New(t, marketplaceSide)
	limited := oneAMinuteAdapter{}

	first := savedTarget(t, k)
	first.Adapter, first.Profile = limited, "seller-1"

	if err := k.Vault.Put(t.Context(), "account.8.key", secretKey); err != nil {
		t.Fatalf("Vault.Put: %v", err)
	}

	second := sync.Target{Adapter: limited, AccountID: 8, Job: "orders.new", SecretName: "account.8.key", Profile: "seller-1"}
	other := sync.Target{Adapter: limited, AccountID: 9, Job: "orders.new", SecretName: "account.8.key", Profile: "seller-2"}

	if _, err := send(t, k, first, http.MethodGet, "/api/orders/new", ""); err != nil {
		t.Fatalf("the first account's call: %v", err)
	}

	var limitedErr *marketplace.CallError
	if _, err := send(t, k, second, http.MethodGet, "/api/orders/new", ""); !errors.As(err, &limitedErr) || limitedErr.Outcome != journal.Limited {
		t.Fatalf("the second account of the same seller: %v, want it to wait for the seller's one budget", err)
	}

	if _, err := send(t, k, other, http.MethodGet, "/api/orders/new", ""); err != nil {
		t.Fatalf("an account of another seller has a budget of its own: %v", err)
	}

	if marketplaceSide.calls() != 2 {
		t.Fatalf("%d calls reached the marketplace, want 2", marketplaceSide.calls())
	}
}

// oneAMinuteAdapter allows one call a minute, so a second call of the same budget waits longer than the caller waits in place.
type oneAMinuteAdapter struct{ adapter }

func (oneAMinuteAdapter) Limit(group string, _ bool) (marketplace.LimitGroup, bool) {
	return marketplace.LimitGroup{Name: "orders", Interval: time.Minute, Burst: 1}, group == "orders"
}

func TestAGlobalGroupIsOneBudgetForEveryAccountOfEverySeller(t *testing.T) {
	t.Parallel()

	marketplaceSide := &script{}
	k := synckit.New(t, marketplaceSide)

	if err := k.Vault.Put(t.Context(), "account.8.key", secretKey); err != nil {
		t.Fatalf("Vault.Put: %v", err)
	}

	first := sync.Target{Adapter: globalAdapter{}, AccountID: 8, Job: "orders.new", SecretName: "account.8.key", Profile: "seller-1"}
	other := sync.Target{Adapter: globalAdapter{}, AccountID: 9, Job: "orders.new", SecretName: "account.8.key", Profile: "seller-2"}

	if _, err := send(t, k, first, http.MethodGet, "/api/orders/new", ""); err != nil {
		t.Fatalf("the first seller's call: %v", err)
	}

	var limitedErr *marketplace.CallError
	if _, err := send(t, k, other, http.MethodGet, "/api/orders/new", ""); !errors.As(err, &limitedErr) || marketplaceSide.calls() != 1 {
		t.Fatalf("another seller's call: %v, %d calls; want it to wait for the one budget of every account", err, marketplaceSide.calls())
	}
}

// globalAdapter's group is one budget for every account (marketplace.LimitGroup.Global), one call a minute.
type globalAdapter struct{ adapter }

func (globalAdapter) Limit(group string, _ bool) (marketplace.LimitGroup, bool) {
	return marketplace.LimitGroup{Global: true, Name: "orders", Interval: time.Minute, Burst: 1}, group == "orders"
}
