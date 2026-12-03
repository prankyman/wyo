package sync_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
	fakeyandex "github.com/prankyman/wyo/internal/fakes/yandex"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/yandex"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/sync"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// yandexStatisticsPaths are the three reports of Яндекс Маркет's advertising statistics (Plan 13, section I) that the fake counts.
var yandexStatisticsPaths = []string{
	"/v2/reports/shows-boost/generate", "/v2/reports/boost-consolidated/generate", "/v2/reports/shelf-statistics/generate",
}

// yandexAdvertisingRig is an account of the real Яндекс Маркет adapter against its fake, with the statistics the three reports
// give for the days before the fake's own 18 November.
func yandexAdvertisingRig(t *testing.T) (*synckit.Kit, *sync.Engine, store.Account, marketplace.Key, func(path string, in map[string]any)) {
	t.Helper()

	kit := synckit.NewInProcess(t, func(clk *clock.Fixed) http.Handler {
		return fakeyandex.New(fakeyandex.Options{Clock: clk, Delay: fakekit.ClockDelayer{Clock: clk}}).Handler()
	})
	adapter := yandex.New(yandex.Options{TestBase: kit.URL, Clock: kit.Clock, Wait: fakekit.ClockDelayer{Clock: kit.Clock}.Wait})
	engine, _ := kit.Engine(t, adapter)
	account, key := yandexAccount(t, kit, adapter, "statistics")

	control := func(path string, in map[string]any) {
		t.Helper()

		if err := yandexControl(kit, key).Do(t.Context(), http.MethodPost, path, in, nil); err != nil {
			t.Fatalf("control %s: %v", path, err)
		}
	}

	return kit, engine, account, key, control
}

// TestTheStatisticsOfYandexMarketAreKeptWithTheKeyThatReadThemAndAMissingColumnIsInTheJournalOnceAWindow reads the advertising of an
// account through the engine, from the fake: each statistic arrives with Source «account» (the account's own key), a campaign's rows
// of the recent days and a product's row of yesterday are kept, no spend is, and a column the sheet lacks leaves its number empty
// and gives one journal row that names the sheet and the column.
func TestTheStatisticsOfYandexMarketAreKeptWithTheKeyThatReadThemAndAMissingColumnIsInTheJournalOnceAWindow(t *testing.T) {
	t.Parallel()

	kit, engine, account, _, control := yandexAdvertisingRig(t)

	control("/__control/advertising/stats", map[string]any{
		"report": "shows_boost", "day": "2026-11-16", "campaign": "9001", "name": "Буст А", "shows": 1000, "clicks": 50, "orders": 3, "order_sum": 450050,
	})
	control("/__control/advertising/stats", map[string]any{
		"report": "shows_boost", "day": "2026-11-17", "offer": "SHIRT", "shows": 400, "clicks": 20, "to_cart": 6, "orders": 2, "order_sum": 150000,
	})
	control("/__control/advertising/drop-columns", map[string]any{"columns": []string{"orderedCount"}})

	if err := engine.ReadAdvertisingNow(t.Context()); err != nil {
		t.Fatalf("ReadAdvertisingNow: %v", err)
	}

	stats, err := kit.Store.Read().AdvertisingStatsOfDays(t.Context(), "2000-01-01", "2100-01-01")
	if err != nil {
		t.Fatalf("AdvertisingStatsOfDays: %v", err)
	}

	campaigns, products := 0, 0

	for _, s := range stats {
		if s.AccountID != account.ID || s.Source != store.SpendOfAccount {
			t.Errorf("the statistic %+v is kept for another account or with a key that did not read it", s)
		}

		switch s.Part {
		case "shows_boost_campaigns":
			campaigns++

			if s.Day != "2026-11-16" || s.Campaign != "9001" || s.Shows == nil || *s.Shows != 1000 || s.OrderSum == nil || *s.OrderSum != 450050 ||
				s.Orders != nil {
				t.Errorf("the campaign's row is %+v, want the day's 1000 shows and 4500.50 roubles, and no orders (the column was dropped)", s)
			}
		case "shows_boost_products":
			products++

			if s.Day != "2026-11-17" || s.Product != "SHIRT" || s.ToCart == nil || *s.ToCart != 6 || s.Orders != nil {
				t.Errorf("the product's row is %+v, want yesterday's 6 carts and no orders (the column was dropped)", s)
			}
		}
	}

	if campaigns != 1 || products != 1 {
		t.Errorf("%d campaign rows and %d product rows kept (%d statistics in all), want 1 and 1", campaigns, products, len(stats))
	}

	spend, err := kit.Store.Read().AdvertisingSpendOfDays(t.Context(), "2000-01-01", "2100-01-01")
	if err != nil || len(spend) != 0 {
		t.Errorf("%d spend rows kept (%v), want none: the reports' money is never counted", len(spend), err)
	}

	gaps := 0

	for _, row := range kit.Rows(t) {
		if row.ErrorCode == "column_missing" && strings.Contains(strings.ToLower(row.ErrorText), "ordered_count") {
			gaps++
		}
	}

	if gaps == 0 {
		t.Errorf("no journal row names the column ORDERED_COUNT the sheet lacked")
	}
}

// TestADayOfYandexMarketStatisticsAndItsMoneyReportAsksOneGenerationEveryTwoMinutes is rule R5's budget test for the three statistics
// reports (Plan 13, section I) beside the money report: the advertising job and the money job wake every 10 minutes for a whole
// day, and every report of the four — the services report and the three statistics — comes from one budget of the cabinet: no
// generation is asked less than 2 minutes after the one before it, whichever of the four it is, and the fake never answers 420.
// Every statistics report was asked, the history of 90 days ended, and the statistics were kept.
func TestADayOfYandexMarketStatisticsAndItsMoneyReportAsksOneGenerationEveryTwoMinutes(t *testing.T) {
	t.Parallel()

	kit, engine, account, key, control := yandexAdvertisingRig(t)

	for _, row := range []map[string]any{
		{"report": "shows_boost", "day": "2026-11-17", "campaign": "9001", "name": "Буст А", "shows": 800, "clicks": 20},
		{"report": "shows_boost", "day": "2026-11-17", "offer": "SHIRT", "shows": 400, "clicks": 20},
		{"report": "boost_sales", "day": "2026-11-17", "offer": "SHIRT", "shows": 700, "clicks": 30},
		{"report": "shelves", "day": "2026-11-16", "campaign": "S1", "name": "Полка", "shows": 5000, "clicks": 100},
	} {
		control("/__control/advertising/stats", row)
	}

	end := kit.Clock.Now().Add(24 * time.Hour)

	for kit.Clock.Now().Before(end) {
		if err := engine.RunAdvertising(t.Context()); err != nil {
			t.Fatalf("RunAdvertising at %v: %v", kit.Clock.Now(), err)
		}

		if err := engine.RunMoney(t.Context()); err != nil {
			t.Fatalf("RunMoney at %v: %v", kit.Clock.Now(), err)
		}

		kit.Clock.Advance(10 * time.Minute)
	}

	calls, err := yandexControl(kit, key).Calls(t.Context())
	if err != nil {
		t.Fatalf("Calls: %v", err)
	}

	var generated []time.Time

	for _, c := range calls {
		if c.Status == 420 {
			t.Fatalf("the fake answered 420 at %v: a limit of Яндекс Маркет was exceeded", c.At)
		}

		if c.Method == http.MethodPost && strings.HasSuffix(c.Path, "/generate") && strings.Contains(c.Path, "/v2/reports/") {
			generated = append(generated, c.At)
		}
	}

	for i := 1; i < len(generated); i++ {
		if gap := generated[i].Sub(generated[i-1]); gap < 2*time.Minute {
			t.Errorf("a report was generated %v after the one before it, want at least 2 minutes", gap)
		}
	}

	for _, path := range yandexStatisticsPaths {
		if callsTo(calls, path) == 0 {
			t.Errorf("%s was never asked in the day", path)
		}
	}

	state, err := engine.AdvertisingOf(t.Context(), account.ID)
	if err != nil || !state.Done || state.Stopped != nil || state.ReadAt.IsZero() {
		t.Errorf("after a day the advertising state is %+v (%v), want the recent days read and the history done", state, err)
	}

	stats, err := kit.Store.Read().AdvertisingStatsOfDays(t.Context(), "2000-01-01", "2100-01-01")
	if err != nil || len(stats) < 4 {
		t.Errorf("%d statistics kept (%v), want the four rows the reports gave", len(stats), err)
	}

	if !slices.IsSortedFunc(generated, func(a, b time.Time) int { return a.Compare(b) }) {
		t.Errorf("the generations are not in the order made")
	}

	t.Logf("%d reports generated in the day, %d statistics kept", len(generated), len(stats))
}
