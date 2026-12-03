package yandex_test

import (
	"errors"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
)

// The statistics of the advertising (Plan 13, section I). The fake's clock stands at 2026-11-18 12:00 Moscow time, so yesterday is
// 2026-11-17 (today is in money_test.go).
const (
	yesterday = "2026-11-17"
	weekBack  = "2026-11-11"

	showsPath = "/v2/reports/shows-boost/generate"
	salesPath = "/v2/reports/boost-consolidated/generate"
	shelfPath = "/v2/reports/shelf-statistics/generate"
)

func (r *rig) statsRow(t *testing.T, key marketplace.Key, row map[string]any) {
	t.Helper()

	r.control(t, key, "/__control/advertising/stats", row)
}

// advertisingOfRig reads a window.
func (r *rig) advertisingOf(t *testing.T, conn marketplace.Conn, from, to string) (marketplace.AdvertisingWindow, error) {
	t.Helper()

	return r.adapter.Advertising(t.Context(), conn, from, to)
}

// fillStatistics puts a row into every sheet of the three reports.
func (r *rig) fillStatistics(t *testing.T, key marketplace.Key) {
	t.Helper()

	r.statsRow(t, key, map[string]any{"report": "shows_boost", "day": "2026-11-16", "campaign": "9001", "name": "Буст А", "shows": 1000, "clicks": 50, "orders": 3, "order_sum": 450050})
	r.statsRow(t, key, map[string]any{"report": "shows_boost", "day": yesterday, "campaign": "9001", "name": "Буст А", "shows": 800, "clicks": 20, "orders": 1, "order_sum": 100000})
	r.statsRow(t, key, map[string]any{"report": "shows_boost", "day": "2026-11-05", "campaign": "9001", "name": "Буст А", "shows": 77, "clicks": 7, "orders": 7, "order_sum": 7700})
	r.statsRow(t, key, map[string]any{"report": "shows_boost", "day": yesterday, "offer": "SHIRT", "shows": 400, "clicks": 20, "to_cart": 6, "orders": 2, "order_sum": 150000})
	r.statsRow(t, key, map[string]any{"report": "boost_sales", "day": yesterday, "offer": "SHIRT", "shows": 700, "clicks": 30, "orders": 5})
	r.statsRow(t, key, map[string]any{
		"report": "shelves", "day": "2026-11-16", "campaign": "S1", "name": "Полка", "shows": 5000, "clicks": 100, "to_cart": 20, "orders": 7, "order_sum": 900000,
	})
}

func TestTheStatisticsOfTheCampaignsAreReadForTheWindowAndThoseOfTheProductsForYesterdayAloneFromTheThreeReportsAndNoSpendIsGiven(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.fillStatistics(t, key)

	window, err := r.advertisingOf(t, r.conn(t, key), weekBack, yesterday)
	if err != nil {
		t.Fatalf("Advertising: %v", err)
	}

	want := []marketplace.Stat{
		{Part: "shows_boost_campaigns", Campaign: "9001", Day: "2026-11-16", Shows: n(1000), Clicks: n(50), Orders: n(3), OrderSum: n(450050), Currency: "RUB"},
		{Part: "shows_boost_campaigns", Campaign: "9001", Day: yesterday, Shows: n(800), Clicks: n(20), Orders: n(1), OrderSum: n(100000), Currency: "RUB"},
		{
			Part: "shelves", Campaign: "S1", Day: "2026-11-16", Shows: n(5000), Clicks: n(100), ToCart: n(20), Orders: n(7), OrderSum: n(900000), Currency: "RUB",
		},
		{
			Part: "shows_boost_products", Day: yesterday, Product: "SHIRT", Article: "SHIRT", Shows: n(400), Clicks: n(20), ToCart: n(6), Orders: n(2),
			OrderSum: n(150000), Currency: "RUB",
		},
		{Part: "boost_products", Day: yesterday, Product: "SHIRT", Article: "SHIRT", Shows: n(700), Clicks: n(30), Orders: n(5)},
	}
	if !reflect.DeepEqual(window.Stats, want) {
		t.Fatalf("the statistics:\n got  %+v\n want %+v", window.Stats, want)
	}

	wantSpans := []marketplace.StatSpan{
		{DaySpan: marketplace.DaySpan{From: weekBack, To: yesterday}, Part: "shows_boost_campaigns"},
		{DaySpan: marketplace.DaySpan{From: weekBack, To: yesterday}, Part: "shelves"},
		{DaySpan: marketplace.DaySpan{From: yesterday, To: yesterday}, Part: "shows_boost_products"},
		{DaySpan: marketplace.DaySpan{From: yesterday, To: yesterday}, Part: "boost_products"},
	}
	if !reflect.DeepEqual(window.StatSpans, wantSpans) {
		t.Fatalf("the spans:\n got  %+v\n want %+v", window.StatSpans, wantSpans)
	}

	wantCampaigns := []marketplace.Campaign{{Number: "S1", Name: "Полка", Kind: "shelf"}, {Number: "9001", Name: "Буст А", Kind: "cpm-boost"}}
	if !reflect.DeepEqual(window.Campaigns, wantCampaigns) {
		t.Fatalf("the campaigns %+v, want %+v", window.Campaigns, wantCampaigns)
	}

	// What the reports say of money is never read: the window gives no spend, whatever the cost columns hold.
	if len(window.Spend) != 0 || len(window.Spans) != 0 || len(window.Gaps) != 0 {
		t.Fatalf("the window gives spend %+v, spans %+v and gaps %+v; want none: the money is the services report's alone", window.Spend, window.Spans, window.Gaps)
	}

	// Four reports were asked, the campaigns' sheets for the days of the window and the products' sheets for yesterday alone; the two
	// that require an attribution were asked by the clicks.
	shows, sales, shelf := r.callsTo(t, key, showsPath), r.callsTo(t, key, salesPath), r.callsTo(t, key, shelfPath)
	if len(shows) != 2 || len(sales) != 1 || len(shelf) != 1 {
		t.Fatalf("the reports asked: %d of the shows, %d of the sales, %d of the shelves; want 2, 1 and 1", len(shows), len(sales), len(shelf))
	}

	for _, c := range []struct {
		call     string
		from, to string
		clicks   bool
	}{
		{shows[0].Body, weekBack, yesterday, true},
		{shows[1].Body, yesterday, yesterday, true},
		{sales[0].Body, yesterday, yesterday, false},
		{shelf[0].Body, weekBack, yesterday, true},
	} {
		if !strings.Contains(c.call, `"dateFrom":"`+c.from+`"`) || !strings.Contains(c.call, `"dateTo":"`+c.to+`"`) ||
			strings.Contains(c.call, `"attributionType":"CLICKS"`) != c.clicks {
			t.Errorf("a report was asked as %s, want the days %s to %s and the clicks' attribution %v", c.call, c.from, c.to, c.clicks)
		}
	}

	// Every report's file was fetched once, from the link its state gave and without the key.
	var fetched struct {
		Files []struct {
			WithKey bool `json:"with_key"`
		} `json:"files"`
	}

	if err := r.ctl(key).Do(t.Context(), http.MethodGet, "/__control/report-files", nil, &fetched); err != nil {
		t.Fatalf("report files: %v", err)
	}

	if len(fetched.Files) != 4 || slices.ContainsFunc(fetched.Files, func(f struct {
		WithKey bool `json:"with_key"`
	},
	) bool {
		return f.WithKey
	}) {
		t.Fatalf("the files fetched: %+v; want four, none with the key", fetched.Files)
	}

	assertOneGenerationInTwoMinutes(t, r, key)
}

// assertOneGenerationInTwoMinutes says no two reports of the cabinet, of any of the four methods, were asked within two minutes.
func assertOneGenerationInTwoMinutes(t *testing.T, r *rig, key marketplace.Key) {
	t.Helper()

	var asked []time.Time

	for _, suffix := range []string{showsPath, salesPath, shelfPath, "/united-marketplace-services/generate"} {
		for _, c := range r.callsTo(t, key, suffix) {
			asked = append(asked, c.At)
		}
	}

	slices.SortFunc(asked, func(a, b time.Time) int { return a.Compare(b) })

	for i := 1; i < len(asked); i++ {
		if gap := asked[i].Sub(asked[i-1]); gap < 2*time.Minute {
			t.Errorf("a report was asked %v after the one before it, want at least 2 minutes: one budget for every report of a cabinet", gap)
		}
	}
}

func TestAWindowThatDoesNotHoldYesterdayAsksTwoReportsAndGivesNoStatisticsOfProducts(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.fillStatistics(t, key)

	window, err := r.advertisingOf(t, r.conn(t, key), "2026-11-01", "2026-11-10")
	if err != nil || len(window.Stats) != 1 || window.Stats[0].Day != "2026-11-05" || window.Stats[0].Part != "shows_boost_campaigns" ||
		len(window.StatSpans) != 2 {
		t.Fatalf("Advertising = %+v, %v; want the one campaign row of 2026-11-05 (the fixture's) and the two campaign readings' spans", window, err)
	}

	for _, s := range window.StatSpans {
		if s.Part != "shows_boost_campaigns" && s.Part != "shelves" {
			t.Errorf("the span %+v is of a reading that was not made", s)
		}
	}

	if got := len(r.callsTo(t, key, showsPath)) + len(r.callsTo(t, key, salesPath)) + len(r.callsTo(t, key, shelfPath)); got != 2 {
		t.Fatalf("%d reports were asked, want 2: the products' sheets are for yesterday alone", got)
	}
}

func TestAColumnTheReportLacksLeavesItsNumberEmptyAndIsNamedAsAGapAndTheOthersAreRead(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.fillStatistics(t, key)
	r.control(t, key, "/__control/advertising/drop-columns", map[string]any{"columns": []string{"clicks"}})

	window, err := r.advertisingOf(t, r.conn(t, key), weekBack, yesterday)
	if err != nil {
		t.Fatalf("Advertising: %v", err)
	}

	for _, s := range window.Stats {
		if s.Clicks != nil || s.Shows == nil {
			t.Errorf("the row %+v: the clicks are not given by the report and stay empty, the shows are read", s)
		}
	}

	want := []marketplace.Gap{
		{Path: showsPath, Sheet: "business_shows_boost_consolidated_campaigns", Column: "CLICKS"},
		{Path: shelfPath, Sheet: "shelfs_statistics_summary", Column: "CLICKS"},
		{Path: showsPath, Sheet: "business_shows_boost_consolidated_offers", Column: "CLICKS"},
		{Path: salesPath, Sheet: "business_boost_consolidated", Column: "CLICKS"},
	}
	if !reflect.DeepEqual(window.Gaps, want) {
		t.Fatalf("the gaps:\n got  %+v\n want %+v", window.Gaps, want)
	}
}

func TestAKeyWithoutTheFinancialLevelReadsAnEmptyWindowAndAsksNobody(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.fillStatistics(t, key)

	window, err := r.advertisingOf(t, r.conn(t, key, "finance"), weekBack, yesterday)
	if err != nil || !reflect.DeepEqual(window, marketplace.AdvertisingWindow{}) {
		t.Fatalf("Advertising = %+v, %v; want an empty window and no error", window, err)
	}

	if got := len(r.callsTo(t, key, "/generate")); got != 0 {
		t.Fatalf("%d reports were asked for a key that lacks the level", got)
	}
}

func TestAWindowThatIsNoWindowOfDaysIsAnErrorAndAsksNobody(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)

	for name, days := range map[string][2]string{
		"32 days": {"2026-10-17", yesterday}, "the first day after the last": {yesterday, weekBack}, "not a day": {"yesterday", yesterday},
	} {
		if window, err := r.advertisingOf(t, r.conn(t, key), days[0], days[1]); err == nil {
			t.Errorf("%s: Advertising = %+v, want an error", name, window)
		}
	}

	if got := len(r.callsTo(t, key, "/generate")); got != 0 {
		t.Fatalf("%d reports were asked for windows that are none", got)
	}
}

func TestAWindowYandexMarketRefusesForItsAgeIsTheRefusalThatEndsTheHistoryInItsOwnWords(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.control(t, key, "/__control/money/old", map[string]any{})

	_, err := r.advertisingOf(t, r.conn(t, key), "2026-07-01", "2026-07-31")

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != marketplace.AdvertisingTooOld || !strings.Contains(refusal.Params["text"].(string), "older than 90 days") { //nolint:forcetypeassert,errcheck // the text is Яндекс Маркет's own
		t.Fatalf("the error is %v, want the refusal %s with Яндекс Маркет's words", err, marketplace.AdvertisingTooOld)
	}
}

func TestAReportWithNoDataGivesNoRowAndItsDaysWhole(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.fillStatistics(t, key)
	r.plan(t, key, map[string]any{"outcome": "no_data"})

	window, err := r.advertisingOf(t, r.conn(t, key), weekBack, yesterday)
	if err != nil || len(window.Stats) != 0 || len(window.StatSpans) != 4 || len(window.Gaps) != 0 {
		t.Fatalf("Advertising = %+v, %v; want no row, no gap and the four readings' days given whole", window, err)
	}
}

func TestAFileThatIsNoZipIsARefusalThatNamesNoValueAndAColumnTheDescriptionDoesNotKnowIsLeftAlone(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.fillStatistics(t, key)
	r.plan(t, key, map[string]any{"file": "not_a_zip"})

	_, err := r.advertisingOf(t, r.conn(t, key), weekBack, yesterday)

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != "report_unreadable" {
		t.Fatalf("the error is %v, want report_unreadable", err)
	}

	r.plan(t, key, map[string]any{"new_column": true})

	window, err := r.advertisingOf(t, r.conn(t, key), weekBack, yesterday)
	if err != nil || len(window.Stats) != 5 {
		t.Fatalf("a column the description does not know: %d rows, %v; want the 5 rows and no error", len(window.Stats), err)
	}
}
