package sync_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
	fakeozon "github.com/prankyman/wyo/internal/fakes/ozon"
	"github.com/prankyman/wyo/internal/fakes/ozonperformance"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/ozon"
	"github.com/prankyman/wyo/internal/marketplace/ozon/performance"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// The limits of Ozon's advertising cabinet (OPA 3; Plan 12, section C): «Общий лимит на количество запросов в сутки — 100 000», and
// 2 000 exports in 24 hours. One export at a time, at most 10 campaigns and 62 days an export are the fake's own refusals (a 429 and
// a 400), so a day with neither proves them.
const (
	ozonCabinetRequestsADay = 100000
	ozonCabinetExportsADay  = 2000
)

// ozonCabinetCampaigns is how many campaigns the made-up cabinet has: more than one export holds, so the readings must split them.
const ozonCabinetCampaigns = 25

// TestADayOfOzonAdvertisingReadingsNeverExceedsItsLimits is rule R5's budget test for Ozon's advertising cabinet (Plan 12, section
// F): the advertising job wakes every 10 minutes for a whole day — the recent days once, after 10:00 of Moscow's day, and the history
// of a year a window at a time — for an account with the second key and 25 campaigns that spent on days across the year. No reading
// fails; no export overlaps another and none is refused for its campaigns or its days; the exports stay within 2 000 and the
// requests within 100 000.
func TestADayOfOzonAdvertisingReadingsNeverExceedsItsLimits(t *testing.T) {
	t.Parallel()

	kit := synckit.NewInProcess(t, func(clk *clock.Fixed) http.Handler {
		cabinet := ozonperformance.New(ozonperformance.Options{Clock: clk, Delay: fakekit.ClockDelayer{Clock: clk}})

		return fakekit.HostRouter(fakeozon.New(fakeozon.Options{Clock: clk, Delay: fakekit.ClockDelayer{Clock: clk}}).Handler(), cabinet)
	})

	adapter := ozon.New(ozon.Options{TestBase: kit.URL, Clock: kit.Clock, Wait: func(_ context.Context, d time.Duration) error {
		kit.Clock.Advance(d)

		return nil
	}})
	engine, _ := kit.Engine(t, adapter)
	account, _ := ozonAccount(t, kit, adapter, "advertising")
	second := ozonCabinet(t, kit, account)

	end := kit.Clock.Now().Add(24 * time.Hour)
	wakes := 0

	for kit.Clock.Now().Before(end) {
		if err := engine.RunAdvertising(t.Context()); err != nil {
			t.Fatalf("RunAdvertising at %v: %v", kit.Clock.Now(), err)
		}

		wakes++

		kit.Clock.Advance(10 * time.Minute)
	}

	cabinet := fakekit.NewControl(kit.URL+"/"+performance.Host, second, kit.HTTP)

	var exports struct {
		Started  int `json:"started"`
		Overlaps int `json:"overlaps"`
	}

	if err := cabinet.Do(t.Context(), http.MethodGet, "/__control/exports", nil, &exports); err != nil {
		t.Fatalf("exports: %v", err)
	}

	calls, err := cabinet.Calls(t.Context())
	if err != nil {
		t.Fatalf("Calls: %v", err)
	}

	refused := 0

	for _, c := range calls {
		if c.Status >= http.StatusBadRequest {
			refused++

			t.Errorf("%s %s?%s was answered %d", c.Method, c.Path, c.Query, c.Status)
		}
	}

	state, err := engine.AdvertisingOf(t.Context(), account.ID)
	if err != nil {
		t.Fatalf("AdvertisingOf: %v", err)
	}

	t.Logf("%d wakes, %d requests, %d exports, %d overlaps, %d refused; the history done: %v", wakes, len(calls),
		exports.Started, exports.Overlaps, refused, state.Done)

	if exports.Overlaps != 0 {
		t.Errorf("%d exports started while another was going, want none: one at a time", exports.Overlaps)
	}

	if exports.Started == 0 || exports.Started > ozonCabinetExportsADay {
		t.Errorf("%d exports in a day, want some and at most %d", exports.Started, ozonCabinetExportsADay)
	}

	if len(calls) > ozonCabinetRequestsADay {
		t.Errorf("%d requests in a day, want at most %d", len(calls), ozonCabinetRequestsADay)
	}

	if !state.Done || state.Stopped != nil || state.ReadAt.IsZero() {
		t.Errorf("after a day the advertising state is %+v, want the recent days read and the history of a year done", state)
	}
}

// ozonCabinet sets the account's advertising cabinet up at the fake — its client with a secret, 25 campaigns, each of which spent
// on 12 days across the year — and keeps the account's second key the way the accounts service does. It returns the client ID.
func ozonCabinet(t *testing.T, kit *synckit.Kit, account store.Account) string {
	t.Helper()

	key := marketplace.Key{"client_id": "1-advertising@advertising.performance.ozon.ru", "client_secret": "a-secret-of-the-cabinet"}
	control := fakekit.NewControl(kit.URL+"/"+performance.Host, key["client_id"], kit.HTTP)

	if err := control.Do(t.Context(), http.MethodPost, "/__control/setup", map[string]any{"client_secret": key["client_secret"]}, nil); err != nil {
		t.Fatalf("setup: %v", err)
	}

	for n := range ozonCabinetCampaigns {
		id := fmt.Sprint(9000 + n)
		if err := control.Do(t.Context(), http.MethodPost, "/__control/campaigns", map[string]any{
			"id": id, "title": "Кампания " + id, "adv_object_type": "SKU", "payment_type": "CPC", "state": "CAMPAIGN_STATE_RUNNING",
		}, nil); err != nil {
			t.Fatalf("campaign %s: %v", id, err)
		}

		for month := range 12 {
			day := kit.Clock.Now().AddDate(0, -month, -1-n).Format(time.DateOnly)
			if err := control.Do(t.Context(), http.MethodPost, "/__control/advertise", map[string]any{"day": day, "campaign": id}, nil); err != nil {
				t.Fatalf("advertise %s on %s: %v", id, day, err)
			}
		}
	}

	if err := kit.Vault.Put(t.Context(), "account.advertising.second", marketplace.PackKey(performance.KeyFields(), key)); err != nil {
		t.Fatalf("Vault.Put: %v", err)
	}

	if err := kit.Store.Do(t.Context(), func(q *store.Queries) error {
		return q.PutSecondKey(t.Context(), store.SecondKeyRow{
			AccountID: account.ID, SecretName: "account.advertising.second", Shown: key["client_id"], Last4: "inet",
			State: store.SecondKeyChecked, LastCheckAt: kit.Clock.Now(), SavedAt: kit.Clock.Now(),
		})
	}); err != nil {
		t.Fatalf("PutSecondKey: %v", err)
	}

	return key["client_id"]
}
