package sync_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/memadapter"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

func newAdvertisingRig(t *testing.T, second bool) (*memoryRig, *memadapter.Advertiser) {
	t.Helper()

	ads := memadapter.NewAdvertiser(second)

	return newMemoryRigOf(t, ads.Adapter, ads), ads
}

func (r *memoryRig) runAdvertising(t *testing.T) {
	t.Helper()

	if err := r.engine.RunAdvertising(t.Context()); err != nil {
		t.Fatalf("RunAdvertising: %v", err)
	}
}

func (r *memoryRig) spend(t *testing.T) []store.AdvertisingSpend {
	t.Helper()

	list, err := r.kit.Store.Read().AdvertisingSpendOfDays(t.Context(), "2000-01-01", "2100-01-01")
	if err != nil {
		t.Fatalf("AdvertisingSpendOfDays: %v", err)
	}

	return list
}

// saveSecondKey keeps a second key of the rig's account, as the accounts service does.
func (r *memoryRig) saveSecondKey(t *testing.T, state string) {
	t.Helper()

	packed := marketplace.PackKey([]marketplace.KeyField{{Name: "client_id"}, {Name: "client_secret", Secret: true}},
		marketplace.Key{"client_id": "cabinet-7", "client_secret": "a-secret-of-the-cabinet"})
	if err := r.kit.Vault.Put(t.Context(), "account.second", packed); err != nil {
		t.Fatalf("Vault.Put: %v", err)
	}

	err := r.kit.Store.Do(t.Context(), func(q *store.Queries) error {
		return q.PutSecondKey(t.Context(), store.SecondKeyRow{
			AccountID: r.account.ID, SecretName: "account.second", Shown: "cabinet-7", Last4: "inet", State: state,
			LastCheckAt: synckit.Noon(), SavedAt: synckit.Noon(),
		})
	})
	if err != nil {
		t.Fatalf("PutSecondKey: %v", err)
	}
}

func billedOn(day string, kopecks, bonus int64) marketplace.Spend {
	return marketplace.Spend{
		Role: marketplace.SpendBilled, Campaign: "501", Day: day, Kopecks: kopecks, Bonus: bonus, Currency: marketplace.Rouble,
	}
}

func TestTheRecentDaysAreReadOnceADayUpToYesterdayAndTheHistoryAWindowAtATime(t *testing.T) {
	t.Parallel()

	r, ads := newAdvertisingRig(t, false)
	ads.Campaign(marketplace.Campaign{Number: "501", Name: "Осень", Kind: "auction"})
	ads.Spend(billedOn("2026-11-17", 10000, 2000))
	ads.Spend(billedOn("2026-10-01", 5000, 0))

	// Noon of 18 November: the recent days are 11 to 17 November, the history ends on the 10th and begins a year before.
	r.runAdvertising(t)
	r.runAdvertising(t)

	want := [][2]string{{"2026-11-11", "2026-11-17"}, {"2026-10-11", "2026-11-10"}, {"2026-09-10", "2026-10-10"}}
	if got := ads.Windows(); !reflect.DeepEqual(got, want) {
		t.Fatalf("windows %v, want the recent days once and the history a window at a time, back from the newest: %v", got, want)
	}

	spend := r.spend(t)
	if len(spend) != 2 || spend[0].Day != "2026-10-01" || spend[1].Amount != 10000 || spend[1].Bonus != 2000 ||
		spend[1].Source != store.SpendOfAccount {
		t.Fatalf("the spend kept: %+v", spend)
	}

	state, err := r.engine.AdvertisingOf(t.Context(), r.account.ID)
	if err != nil || !state.Begun || state.Done || !state.ReadAt.Equal(synckit.Noon()) {
		t.Fatalf("the state %+v, %v", state, err)
	}

	// A day later the recent days are read again; the history goes on.
	r.kit.Clock.Advance(24 * time.Hour)
	r.runAdvertising(t)

	if got := ads.Windows(); len(got) != 5 || got[3] != [2]string{"2026-11-12", "2026-11-18"} || got[4] != [2]string{"2026-08-10", "2026-09-09"} {
		t.Fatalf("windows %v", got)
	}

	if len(r.spend(t)) != 2 {
		t.Fatalf("the spend read again was kept twice: %+v", r.spend(t))
	}
}

func TestTheHistoryEndsAtTheFirstWindowRefusedForItsAgeAndTheAccountIsNotRefused(t *testing.T) {
	t.Parallel()

	r, ads := newAdvertisingRig(t, false)
	ads.RefuseBefore("2026-10-01")

	r.runAdvertising(t) // the recent days and the window of 11 October to 10 November
	r.runAdvertising(t) // the window of 10 September refused

	state, err := r.engine.AdvertisingOf(t.Context(), r.account.ID)
	if err != nil || !state.Done || state.Stopped == nil || state.Stopped.Code != marketplace.AdvertisingTooOld ||
		state.Stopped.Text != "Статистика доступна за последние 90 дней" {
		t.Fatalf("the state %+v, %v", state, err)
	}

	r.runAdvertising(t)

	if got := ads.Windows(); len(got) != 3 {
		t.Fatalf("windows %v, want none after the history ended", got)
	}

	account, err := r.kit.Store.Read().Account(t.Context(), r.account.ID)
	if err != nil || account.State != "working" || account.LastRefusal.Code != "" {
		t.Fatalf("the account %+v, %v", account, err)
	}
}

func TestAnAccountWithoutItsSecondKeyReadsNoAdvertisingAndBeginsNoHistory(t *testing.T) {
	t.Parallel()

	r, ads := newAdvertisingRig(t, true)

	r.runAdvertising(t)

	if got := ads.Windows(); len(got) != 0 {
		t.Fatalf("windows %v read without the second key", got)
	}

	if state, err := r.engine.AdvertisingOf(t.Context(), r.account.ID); err != nil || state.Begun || !state.ReadAt.IsZero() {
		t.Fatalf("the state %+v, %v", state, err)
	}
}

func TestTheSecondKeysRefusalIsKeptOnTheKeyAndNotOnTheAccountAndAWorkingReadingClearsIt(t *testing.T) {
	t.Parallel()

	r, ads := newAdvertisingRig(t, true)
	r.saveSecondKey(t, store.SecondKeyChecked)
	ads.RefuseSecond(true)

	r.runAdvertising(t)

	key, _, err := r.kit.Store.Read().SecondKey(t.Context(), r.account.ID)
	if err != nil || key.State != store.SecondKeyRefused || key.RefusalCode != "second_key_refused" || key.RefusalStatus != 401 ||
		key.RefusalText != "invalid_client" {
		t.Fatalf("the second key %+v, %v", key, err)
	}

	account, err := r.kit.Store.Read().Account(t.Context(), r.account.ID)
	if err != nil || account.State != "working" || account.LastRefusal.Code != "" {
		t.Fatalf("the account %+v, %v: its own key was not asked", account, err)
	}

	if seconds := ads.Seconds(); len(seconds) != 1 || seconds[0] != "cabinet-7" {
		t.Fatalf("the readings' second keys %v", seconds)
	}

	ads.RefuseSecond(false)
	r.runAdvertising(t)

	key, _, err = r.kit.Store.Read().SecondKey(t.Context(), r.account.ID)
	if err != nil || key.State != store.SecondKeyChecked || key.RefusalCode != "" || key.RefusalText != "" {
		t.Fatalf("the second key after a working reading %+v, %v", key, err)
	}

	for _, s := range r.spend(t) {
		if s.Source != store.SpendOfSecondKey {
			t.Fatalf("a row read with the second key says %q", s.Source)
		}
	}
}

func TestAMarketplaceWhoseDayIsReadLaterWaitsForThatMomentOfMoscowsDay(t *testing.T) {
	t.Parallel()

	ads := &laterAdvertising{Advertiser: memadapter.NewAdvertiser(false)}
	r := newMemoryRigOf(t, ads.Adapter, ads)

	// Noon in Moscow is after 10:00: the recent days are read. Two days later at 08:00 they are due, yet not before 10:00: only
	// the history goes on. At 10:01 they are read.
	r.runAdvertising(t)
	r.kit.Clock.Advance(44 * time.Hour)
	r.runAdvertising(t)

	if got := ads.Windows(); len(got) != 3 || got[0][1] != "2026-11-17" || got[2][1] == "2026-11-19" {
		t.Fatalf("windows %v, want the recent days once and two windows of history, nothing recent before 10:00", got)
	}

	r.kit.Clock.Advance(2*time.Hour + time.Minute)
	r.runAdvertising(t)

	if got := ads.Windows(); len(got) != 5 || got[3] != [2]string{"2026-11-13", "2026-11-19"} {
		t.Fatalf("windows %v, want the recent days read after 10:00", got)
	}
}

// laterAdvertising reads the figures of a day only after 10:00 of Moscow's next day.
type laterAdvertising struct{ *memadapter.Advertiser }

func (l *laterAdvertising) Describe() marketplace.Description {
	d := l.Advertiser.Describe()
	d.Advertising.DailyAfter = 10 * time.Hour

	return d
}

func (l *laterAdvertising) Capable(c marketplace.Capability, _ bool) bool {
	return l.Describe().Supports(c)
}
