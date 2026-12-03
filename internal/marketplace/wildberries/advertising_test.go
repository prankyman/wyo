package wildberries_test

import (
	"errors"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/contracttest"
	"github.com/prankyman/wyo/internal/marketplace/wildberries"
)

// advertisingFixture is the control calls of the fake Wildberries for the case of advertising.read. A key that lacks «Продвижение»
// is a key of a fresh seller whose account the key's own check found to lack the category: the Conn of the contract's cases reads that
// from the key's field "lacking".
func advertisingFixture(r *rig) contracttest.AdvertisingFixture {
	return contracttest.AdvertisingFixture{
		Advertise: func(t *testing.T, key map[string]string, day string) string {
			var made struct {
				AdvertID int `json:"advert_id"`
			}

			r.control(t, key["token"], http.MethodPost, "/__control/advertising/run", map[string]any{"day": day, "name": "лук"}, &made)

			return strconv.Itoa(made.AdvertID)
		},
		Lacking: func(t *testing.T) map[string]string {
			return map[string]string{"token": r.token(t), "lacking": "promotion"}
		},
		RefuseOld: func(t *testing.T, key map[string]string) time.Time {
			before := time.Date(2026, 6, 1, 0, 0, 0, 0, moscow)
			r.control(t, key["token"], http.MethodPost, "/__control/advertising/refuse-before", map[string]any{"day": before.Format(time.DateOnly)}, nil)

			return before
		},
	}
}

// campaign makes a campaign at the fake and gives its number.
func (r *rig) campaign(t *testing.T, token string, spec map[string]any) int {
	t.Helper()

	var made struct {
		AdvertID int `json:"advert_id"`
	}

	r.control(t, token, http.MethodPost, "/__control/advertising/campaigns", spec, &made)

	return made.AdvertID
}

func (r *rig) billed(t *testing.T, token string, spec map[string]any) {
	t.Helper()

	r.control(t, token, http.MethodPost, "/__control/advertising/charges", spec, nil)
}

func (r *rig) statistics(t *testing.T, token string, spec map[string]any) {
	t.Helper()

	r.control(t, token, http.MethodPost, "/__control/advertising/stats", spec, nil)
}

func advertisingOf(t *testing.T, r *rig, conn marketplace.Conn, from, to string) (marketplace.AdvertisingWindow, error) {
	t.Helper()

	return r.adapter.Advertising(t.Context(), conn, from, to)
}

func TestTheAdapterClaimsAdvertisingReadForAMonthAWeekAgainAndAYearBackWithoutASandbox(t *testing.T) {
	t.Parallel()

	a := wildberries.New(wildberries.Options{})
	desc := a.Describe()

	// The advertising needs the category «Продвижение» of the token (Plan 13: the interface says so when the token lacks it).
	want := marketplace.AdvertisingOf{WindowDays: 31, History: 365 * 24 * time.Hour, RecentDays: 7, Categories: []string{"promotion"}}
	if !desc.Supports(marketplace.AdvertisingRead) || !reflect.DeepEqual(desc.Advertising, want) {
		t.Fatalf("the description %+v; want advertising.read with %+v: no billed spend in the weekly report, no second key, the category of the promotion",
			desc.Advertising, want)
	}

	if a.Capable(marketplace.AdvertisingRead, true) || !a.Capable(marketplace.AdvertisingRead, false) {
		t.Fatal("a test key reads no advertising (its methods have no sandbox), a real one does")
	}

	if !slices.Contains(a.Hosts(), "advert-api.wildberries.ru") {
		t.Fatalf("the hosts %v lack advert-api.wildberries.ru", a.Hosts())
	}

	groups := map[string]struct {
		interval time.Duration
		burst    int
	}{
		"promotion_count":     {200 * time.Millisecond, 5}, // «1 сек | 5 запросов | 200 мс | 5 запросов»
		"promotion_upd":       {time.Second, 5},            // «1 сек | 1 запрос | 1 сек | 5 запросов»
		"promotion_fullstats": {20 * time.Second, 1},       // «1 мин | 3 запроса | 20 сек | 1 запрос»
	}

	for name, g := range groups {
		limit, ok := a.Limit(name, false)
		if !ok || limit.Interval != g.interval || limit.Burst != g.burst || limit.ErrorCost != 1 ||
			limit.RemainingHeader != "X-Ratelimit-Remaining" || limit.RetryHeader != "X-Ratelimit-Retry" {
			t.Errorf("the group %s: %+v, %v; want %v, a burst of %d and Wildberries' headers", name, limit, ok, g.interval, g.burst)
		}

		if sandbox, _ := a.Limit(name, true); sandbox.Interval != g.interval {
			t.Errorf("the group %s has a sandbox limit %+v; Wildberries gives these methods no sandbox", name, sandbox)
		}
	}

	found := map[string]string{}

	for _, route := range a.Routes() {
		if route.Category == "promotion" {
			found[route.Template] = route.Group

			if route.Method != http.MethodGet || route.Write {
				t.Errorf("the route %+v; the advertising methods only read", route)
			}
		}
	}

	wantRoutes := map[string]string{
		"/adv/v1/promotion/count": "promotion_count", "/adv/v1/upd": "promotion_upd", "/api/advert/v4/fullstats": "promotion_fullstats",
	}
	if !reflect.DeepEqual(found, wantRoutes) {
		t.Fatalf("the routes of the category «Продвижение» %v, want %v", found, wantRoutes)
	}
}

func TestADayOfACampaignIsBilledPerRowAndTheDirectRowsOfTheStatisticsAreTheProductsSpend(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	conn := r.connEveryMinute(t, token)
	id := r.campaign(t, token, map[string]any{"name": "лук", "advert_type": 9, "status": 9})
	other := r.campaign(t, token, map[string]any{"name": "чеснок", "status": 11})

	r.billed(t, token, map[string]any{"advert_id": id, "day": "2026-11-10", "sum": 300, "payment_type": "Баланс"})
	r.billed(t, token, map[string]any{"advert_id": id, "day": "2026-11-10", "sum": 100, "payment_type": "Бонусы"})
	r.billed(t, token, map[string]any{"advert_id": id, "day": "2026-11-11", "sum": 7, "payment_type": "Кэшбэк"})
	r.billed(t, token, map[string]any{"advert_id": other, "day": "2026-11-11", "sum": 50, "payment_type": "Счёт"})

	// The direct rows of a day add up over the placements; the rows of the other kinds are not the product's spend, whatever they carry.
	r.statistics(t, token, map[string]any{"advert_id": id, "nm_id": 555, "day": "2026-11-10", "sum": 16510})
	r.statistics(t, token, map[string]any{"advert_id": id, "nm_id": 555, "day": "2026-11-10", "placement": "recommendation", "sum": 5})
	r.statistics(t, token, map[string]any{"advert_id": id, "nm_id": 556, "day": "2026-11-10", "conversion_type": "multicard", "sum": 99900})
	r.statistics(t, token, map[string]any{"advert_id": id, "nm_id": 555, "day": "2026-11-11", "sum": 300})
	r.statistics(t, token, map[string]any{"advert_id": other, "nm_id": 557, "day": "2026-11-11", "sum": 0})

	window, err := advertisingOf(t, r, conn, "2026-11-10", "2026-11-12")
	if err != nil {
		t.Fatalf("Advertising: %v", err)
	}

	campaign := strconv.Itoa(id)
	wantSpend := []marketplace.Spend{
		{Role: "billed", Campaign: campaign, Day: "2026-11-10", Kopecks: 30000, Currency: "RUB"},
		{Role: "billed", Campaign: campaign, Day: "2026-11-10", Kopecks: 10000, Bonus: 10000, Currency: "RUB"},
		{Role: "billed", Campaign: campaign, Day: "2026-11-11", Kopecks: 700, Bonus: 700, Currency: "RUB"},
		{Role: "billed", Campaign: strconv.Itoa(other), Day: "2026-11-11", Kopecks: 5000, Currency: "RUB"},
		{Role: "attributed", Campaign: campaign, Day: "2026-11-10", Card: "555", Kopecks: 16515, Currency: "RUB"},
		{Role: "attributed", Campaign: campaign, Day: "2026-11-11", Card: "555", Kopecks: 300, Currency: "RUB"},
	}

	if !reflect.DeepEqual(window.Spend, wantSpend) {
		t.Fatalf("the spend:\n got  %+v\n want %+v", window.Spend, wantSpend)
	}

	wantSpans := []marketplace.SpendSpan{
		{DaySpan: marketplace.DaySpan{From: "2026-11-10", To: "2026-11-12"}, Role: "billed"},
		{DaySpan: marketplace.DaySpan{From: "2026-11-10", To: "2026-11-12"}, Role: "attributed"},
	}
	if !reflect.DeepEqual(window.Spans, wantSpans) {
		t.Fatalf("the spans %+v, want %+v", window.Spans, wantSpans)
	}

	// A campaign is named as its charges name it; the one only the statistics know has no name; the kind is the campaign's type.
	wantCampaigns := []marketplace.Campaign{{Number: campaign, Name: "лук", Kind: "9"}, {Number: strconv.Itoa(other), Name: "чеснок", Kind: "9"}}
	if !reflect.DeepEqual(window.Campaigns, wantCampaigns) {
		t.Fatalf("the campaigns %+v, want %+v", window.Campaigns, wantCampaigns)
	}
}

func TestACampaignOnlyTheStatisticsKnowIsListedWithoutAName(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	id := r.campaign(t, token, map[string]any{"name": "лук"})
	r.statistics(t, token, map[string]any{"advert_id": id, "nm_id": 555, "day": "2026-11-10", "sum": 100})

	window, err := advertisingOf(t, r, r.connEveryMinute(t, token), "2026-11-10", "2026-11-11")
	if want := []marketplace.Campaign{{Number: strconv.Itoa(id)}}; err != nil || !reflect.DeepEqual(window.Campaigns, want) {
		t.Fatalf("the campaigns %+v, %v; want %+v", window.Campaigns, err, want)
	}
}

func TestAChargeIsOnTheMoscowDayOfItsTimeAChargeOutsideTheWindowIsLeftOutAndOneWithoutATimeIsKeptOnTheLastDay(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	id := r.campaign(t, token, map[string]any{"name": "лук"})

	// 22:30 UTC is half past one at night of the next day in Moscow, where Wildberries' days are counted.
	r.billed(t, token, map[string]any{"advert_id": id, "day": "2026-11-10", "at": "2026-11-10T22:30:00+00:00", "sum": 1})
	// A charge whose time is on a day outside the window (the fake lists it by the day the test names) is not a day of the window.
	r.billed(t, token, map[string]any{"advert_id": id, "day": "2026-11-11", "at": "2026-11-14T12:00:00+03:00", "sum": 2})
	// A charge whose time Wildberries writes as null cannot be put on a day; its money is kept, on the window's last day.
	r.billed(t, token, map[string]any{"advert_id": id, "day": "2026-11-10", "no_time": true, "sum": 4})
	// A charge of nothing holds no money to count.
	r.billed(t, token, map[string]any{"advert_id": id, "day": "2026-11-10", "sum": 0})

	window, err := advertisingOf(t, r, r.connEveryMinute(t, token), "2026-11-10", "2026-11-12")
	if err != nil {
		t.Fatalf("Advertising: %v", err)
	}

	got := map[string]int64{}

	for _, s := range window.Spend {
		got[s.Day] += s.Kopecks
	}

	if want := map[string]int64{"2026-11-11": 100, "2026-11-12": 400}; !reflect.DeepEqual(got, want) {
		t.Fatalf("the billed kopecks by day %v, want %v", got, want)
	}
}

func TestAWindowOfOneDayAsksForTwoAndKeepsOnlyTheDayItWasAskedFor(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	id := r.campaign(t, token, map[string]any{"name": "лук"})
	r.billed(t, token, map[string]any{"advert_id": id, "day": "2026-11-10", "sum": 3})
	r.billed(t, token, map[string]any{"advert_id": id, "day": "2026-11-11", "sum": 5})

	window, err := advertisingOf(t, r, r.connEveryMinute(t, token), "2026-11-10", "2026-11-10")
	if err != nil || len(window.Spend) != 1 || window.Spend[0].Kopecks != 300 || window.Spend[0].Day != "2026-11-10" {
		t.Fatalf("one day: %+v, %v; want the 3 roubles of that day only", window, err)
	}

	for _, span := range window.Spans {
		if span.From != "2026-11-10" || span.To != "2026-11-10" {
			t.Errorf("the span %+v; the window gives the one day whole and no other", span)
		}
	}

	calls := r.callsTo(t, token, http.MethodGet, "/adv/v1/upd")
	query, _ := url.ParseQuery(calls[0].Query)

	if len(calls) != 1 || query.Get("from") != "2026-11-10" || query.Get("to") != "2026-11-11" {
		t.Fatalf("the charges were asked %+v; want from the day to the day after (the least interval is a day)", calls)
	}
}

func TestTheStatisticsAreAskedOnlyForCampaignsInStatusSevenNineAndElevenFiftyAtATime(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	first := 0

	for i := range 51 {
		if id := r.campaign(t, token, map[string]any{"name": "лук", "status": 9}); i == 0 {
			first = id
		}
	}

	finished := r.campaign(t, token, map[string]any{"name": "чеснок", "status": 7})
	ready := r.campaign(t, token, map[string]any{"name": "перец", "status": 4})
	r.statistics(t, token, map[string]any{"advert_id": first, "nm_id": 555, "day": "2026-11-10", "sum": 100})
	r.statistics(t, token, map[string]any{"advert_id": finished, "nm_id": 556, "day": "2026-11-10", "sum": 200})
	r.statistics(t, token, map[string]any{"advert_id": ready, "nm_id": 557, "day": "2026-11-10", "sum": 300})

	window, err := advertisingOf(t, r, r.connEveryMinute(t, token), "2026-11-10", "2026-11-11")
	if err != nil || len(window.Spend) != 2 {
		t.Fatalf("Advertising = %+v, %v; want the two products of the campaigns whose status allows the statistics", window, err)
	}

	var asked []string

	for _, call := range r.callsTo(t, token, http.MethodGet, "/api/advert/v4/fullstats") {
		query, _ := url.ParseQuery(call.Query)
		asked = append(asked, query.Get("advertIds"))

		if query.Get("beginDate") != "2026-11-10" || query.Get("endDate") != "2026-11-11" {
			t.Errorf("the window of the statistics %v", query)
		}
	}

	if len(asked) != 2 || len(strings.Split(asked[0], ",")) != 50 || len(strings.Split(asked[1], ",")) != 2 || strings.Contains(strings.Join(asked, ","), strconv.Itoa(ready)) {
		t.Fatalf("the campaigns asked %v; want 50 and then 2, and not the one that is ready to start", asked)
	}
}

func TestASellerWithNoCampaignAsksNoStatistics(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)

	window, err := advertisingOf(t, r, r.connEveryMinute(t, token), "2026-11-10", "2026-11-11")
	if err != nil || len(window.Spend) != 0 || len(window.Spans) != 2 {
		t.Fatalf("Advertising = %+v, %v; want an empty window that still gives its days whole", window, err)
	}

	if calls := r.callsTo(t, token, http.MethodGet, "/fullstats"); len(calls) != 0 {
		t.Fatalf("the statistics were asked %+v", calls)
	}
}

func TestATestKeyAndAKeyWithoutPromotionReadNothingAndAskNobody(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	id := r.campaign(t, token, map[string]any{"name": "лук"})
	r.billed(t, token, map[string]any{"advert_id": id, "day": "2026-11-10", "sum": 3})

	for name, conn := range map[string]marketplace.Conn{
		"a test key": r.conn(t, token, true),
		"a key without «Продвижение»": r.connLacking(t, token, false, "promotion"),
	} {
		window, err := advertisingOf(t, r, conn, "2026-11-10", "2026-11-11")
		if err != nil || len(window.Spend) != 0 || len(window.Spans) != 0 || len(window.Campaigns) != 0 {
			t.Errorf("%s: %+v, %v", name, window, err)
		}
	}

	if calls := r.calls(t, token); len(calls) != 0 {
		t.Fatalf("the fake was asked %v; a key that cannot read advertising asks nobody", calls)
	}
}

func TestAKeyThatWildberriesDeniesPromotionIsARefusalWithoutAStop(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	r.control(t, token, http.MethodPost, "/__control/setup", map[string]any{"denied": []string{"promotion"}}, nil)

	_, err := advertisingOf(t, r, r.connEveryMinute(t, token), "2026-11-10", "2026-11-11")

	if got := refusalOf(t, err); got.Code != "category_missing" || got.Params["category"] != "promotion" || got.StopsJobs || got.State != "" {
		t.Fatalf("the refusal %+v; want «category missing» for «promotion», stopping nothing", got)
	}
}

func TestAWindowWildberriesRefusesForItsAgeIsTheRefusalThatEndsTheHistoryInWildberriesOwnWords(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	r.control(t, token, http.MethodPost, "/__control/advertising/refuse-before", map[string]any{"day": "2026-06-01"}, nil)

	_, err := advertisingOf(t, r, r.connEveryMinute(t, token), "2026-05-01", "2026-05-31")

	got := refusalOf(t, err)
	if text, _ := got.Params["text"].(string); got.Code != marketplace.AdvertisingTooOld || strings.TrimSpace(text) == "" || got.StopsJobs || got.Status != http.StatusBadRequest {
		t.Fatalf("the refusal %+v; want advertising.too_old with Wildberries' words and no stop", got)
	}

	// The same window of the statistics, when the charges are not what refuses it.
	stub := newStubRig(t, advertStub{
		count:     `200 {"adverts":[{"type":9,"status":9,"count":1,"advert_list":[{"advertId":7,"changeTime":"2026-05-01T10:00:00+03:00"}]}],"all":1}`,
		upd:       `200 []`,
		fullstats: `400 {"detail":"period is too old","origin":"camp-api","request_id":"x","status":400,"title":"bad request"}`,
	})

	_, err = advertisingOf(t, stub, stub.connEveryMinute(t, "a-token"), "2026-05-01", "2026-05-31")

	if got := refusalOf(t, err); got.Code != marketplace.AdvertisingTooOld || got.Params["text"] != "period is too old" {
		t.Fatalf("the refusal of the statistics %+v; want advertising.too_old in Wildberries' words", got)
	}
}

// advertStub answers the three methods with what a test gives, each as "<status> <body>".
type advertStub struct {
	count, upd, fullstats string
}

// switchableStub is a stub whose answers a test changes between two readings, so that one rig (a database and a caller, the slow part
// of a test) serves every case of a table.
type switchableStub struct {
	mu   sync.Mutex
	then advertStub
}

func (s *switchableStub) use(a advertStub) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.then = a
}

func (s *switchableStub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	then := s.then
	s.mu.Unlock()

	then.ServeHTTP(w, r)
}

func (s advertStub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	answer := s.count

	switch {
	case strings.HasSuffix(r.URL.Path, "/adv/v1/upd"):
		answer = s.upd
	case strings.HasSuffix(r.URL.Path, "/api/advert/v4/fullstats"):
		answer = s.fullstats
	}

	status, body, _ := strings.Cut(answer, " ")
	code, _ := strconv.Atoi(status)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	_, _ = w.Write([]byte(body))
}

const oneCampaign = `200 {"adverts":[{"type":9,"status":9,"count":1,"advert_list":[{"advertId":7,"changeTime":"2026-11-01T10:00:00+03:00"}]}],"all":1}`

func TestAnAnswerThatIsNoAnswerOfTheMethodIsAnErrorAndNotAMoneyAmountWyoGuesses(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		stub advertStub
	}{
		{"a time that is no time", advertStub{count: oneCampaign, upd: `200 [{"updTime":"yesterday","updSum":5,"advertId":7}]`, fullstats: `200 {"rows":[]}`}},
		{"a sum of three decimal places", advertStub{count: oneCampaign, upd: `200 []`, fullstats: `200 {"rows":[{"advertId":7,"nmId":5,"date":"2026-11-10","conversionType":"direct","placement":"search","currency":"RUB","sum":1.005}]}`}},
		{"a sum that is a word", advertStub{count: oneCampaign, upd: `200 []`, fullstats: `200 {"rows":[{"advertId":7,"nmId":5,"date":"2026-11-10","conversionType":"direct","placement":"search","currency":"RUB","sum":"n/a"}]}`}},
		{"a charge of a part of a rouble", advertStub{count: oneCampaign, upd: `200 [{"updTime":"2026-11-10T12:00:00+03:00","updSum":2.5,"advertId":7}]`, fullstats: `200 {"rows":[]}`}},
		{"a charge below nothing", advertStub{count: oneCampaign, upd: `200 [{"updTime":"2026-11-10T12:00:00+03:00","updSum":-5,"advertId":7}]`, fullstats: `200 {"rows":[]}`}},
		{"an answer that is no JSON", advertStub{count: `200 not json`, upd: `200 []`, fullstats: `200 {}`}},
	}

	served := &switchableStub{}
	stub := newStubRig(t, served)

	for _, tc := range cases {
		served.use(tc.stub)

		window, err := advertisingOf(t, stub, stub.connEveryMinute(t, "a-token"), "2026-11-10", "2026-11-11")
		if err == nil || len(window.Spend) != 0 {
			t.Errorf("%s: %+v, %v; want an error and no spend", tc.name, window, err)
		}
	}
}

func TestTheSumsOfTheStatisticsAreKeptToTheKopeckAndItsCurrencyAsWildberriesNamesIt(t *testing.T) {
	t.Parallel()

	rows := `200 {"rows":[
		{"advertId":7,"nmId":5,"date":"2026-11-10","conversionType":"direct","placement":"search","currency":"RUB","sum":0.1},
		{"advertId":7,"nmId":5,"date":"2026-11-10","conversionType":"direct","placement":"recommendation","currency":"","sum":0.2},
		{"advertId":7,"nmId":5,"date":"2026-11-10","conversionType":"associated","placement":"search","currency":"RUB","sum":0},
		{"advertId":7,"nmId":6,"date":"2026-11-10","conversionType":"direct","placement":"search","currency":"KZT","sum":12.3},
		{"advertId":7,"nmId":6,"date":"2026-11-30","conversionType":"direct","placement":"search","currency":"KZT","sum":5}
	]}`

	stub := newStubRig(t, advertStub{count: oneCampaign, upd: `200 []`, fullstats: rows})

	window, err := advertisingOf(t, stub, stub.connEveryMinute(t, "a-token"), "2026-11-10", "2026-11-11")
	if err != nil {
		t.Fatalf("Advertising: %v", err)
	}

	want := []marketplace.Spend{
		{Role: "attributed", Campaign: "7", Day: "2026-11-10", Card: "5", Kopecks: 30, Currency: "RUB"},
		{Role: "attributed", Campaign: "7", Day: "2026-11-10", Card: "6", Kopecks: 1230, Currency: "KZT"},
	}
	if !reflect.DeepEqual(window.Spend, want) {
		t.Fatalf("the spend:\n got  %+v\n want %+v", window.Spend, want)
	}
}

func TestARefusalThatIsNoAgeIsTheMarketplacesRefusalOfThatStatus(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		stub     advertStub
		wantCode string
		stops    bool
	}{
		{"a token that Wildberries does not take", advertStub{upd: `401 {"title":"Unauthorized","detail":"unauthorized"}`}, "key_refused", true},
		{"a token whose life ended", advertStub{upd: `401 {"title":"Unauthorized","detail":"token expired"}`}, "key_expired", true},
		{"a request Wildberries does not take", advertStub{upd: `200 []`, count: `404 {"code":"NotFound","message":"no such thing"}`}, "request_refused", false},
	}

	served := &switchableStub{}
	stub := newStubRig(t, served)

	for _, tc := range cases {
		served.use(tc.stub)

		_, err := advertisingOf(t, stub, stub.connEveryMinute(t, "a-token"), "2026-11-10", "2026-11-11")

		got := refusalOf(t, err)
		if got.Code != tc.wantCode || got.StopsJobs != tc.stops {
			t.Errorf("%s: the refusal %+v; want %s, stopping jobs %v", tc.name, got, tc.wantCode, tc.stops)
		}
	}
}

func TestAWindowThatIsNoWindowOfDaysIsAnErrorAndAskNobody(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)

	for name, window := range map[string][2]string{
		"to before from":       {"2026-11-11", "2026-11-10"},
		"over 31 days":         {"2026-10-01", "2026-11-01"},
		"a begin that is none": {"yesterday", "2026-11-10"},
		"an end that is none":  {"2026-11-10", "soon"},
	} {
		if _, err := advertisingOf(t, r, r.connEveryMinute(t, token), window[0], window[1]); err == nil {
			t.Errorf("%s: no error", name)
		} else if errors.As(err, new(*marketplace.Refusal)) {
			t.Errorf("%s: %v; a window that was never asked is no refusal of the marketplace", name, err)
		}
	}

	if calls := r.calls(t, token); len(calls) != 0 {
		t.Fatalf("the fake was asked %v", calls)
	}

	if _, err := advertisingOf(t, r, r.connEveryMinute(t, token), "2026-10-11", "2026-11-10"); err != nil {
		t.Fatalf("31 days, both ends included, is a window: %v", err)
	}
}

func TestTwoReadingsInARowGiveEachItsOwnWindow(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	conn := r.connEveryMinute(t, token)
	id := r.campaign(t, token, map[string]any{"name": "лук"})
	r.billed(t, token, map[string]any{"advert_id": id, "day": "2026-11-10", "sum": 3})
	r.billed(t, token, map[string]any{"advert_id": id, "day": "2026-11-20", "sum": 5})

	for _, window := range [][3]string{{"2026-11-10", "2026-11-11", "300"}, {"2026-11-19", "2026-11-21", "500"}} {
		got, err := advertisingOf(t, r, conn, window[0], window[1])
		if err != nil || len(got.Spend) != 1 || strconv.FormatInt(got.Spend[0].Kopecks, 10) != window[2] {
			t.Fatalf("the window %v: %+v, %v", window, got, err)
		}
	}
}

func TestAChargeThatNamesNoCampaignIsKeptAndNamesNone(t *testing.T) {
	t.Parallel()

	stub := newStubRig(t, advertStub{
		count: `200 {"adverts":null,"all":0}`,
		upd:   `200 [{"updTime":"2026-11-10T12:00:00+03:00","updSum":9,"paymentType":"Счёт"}]`,
	})

	window, err := advertisingOf(t, stub, stub.connEveryMinute(t, "a-token"), "2026-11-10", "2026-11-11")

	want := []marketplace.Spend{{Role: "billed", Day: "2026-11-10", Kopecks: 900, Currency: "RUB"}}
	if err != nil || !reflect.DeepEqual(window.Spend, want) || len(window.Campaigns) != 0 {
		t.Fatalf("Advertising = %+v, %v; want the charge of 9 roubles and no campaign", window, err)
	}
}

// TestTheDirectRowsOfTheStatisticsGiveTheShowsClicksCartsOrdersAndTheirSumOfAProductAndDayAddedOverThePlacements: Plan 13, section I.
// The statistics are the rows of the kind direct — the advertised product itself —, added over the placements as the spend is; the
// orders are Wildberries' `orders` («Количество заказов»), the sum its `sumPrice` («Сумма заказов») to the kopeck; the rows of
// the other kinds are orders of other products and give no statistics; a row of nothing gives no row; the window gives its days whole.
func TestTheDirectRowsOfTheStatisticsGiveTheShowsClicksCartsOrdersAndTheirSumOfAProductAndDayAddedOverThePlacements(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	conn := r.connEveryMinute(t, token)
	id := r.campaign(t, token, map[string]any{"name": "лук"})

	r.statistics(t, token, map[string]any{"advert_id": id, "nm_id": 555, "day": "2026-11-10", "views": 100, "clicks": 10, "to_cart": 4, "orders": 2, "order_sum": 250050})
	r.statistics(t, token, map[string]any{
		"advert_id": id, "nm_id": 555, "day": "2026-11-10", "placement": "recommendation", "views": 50, "clicks": 5, "to_cart": 1, "orders": 1, "order_sum": 50000,
	})
	r.statistics(t, token, map[string]any{"advert_id": id, "nm_id": 556, "day": "2026-11-10", "conversion_type": "multicard", "orders": 1, "order_sum": 99900})
	r.statistics(t, token, map[string]any{"advert_id": id, "nm_id": 555, "day": "2026-11-11", "views": 7})
	r.statistics(t, token, map[string]any{"advert_id": id, "nm_id": 557, "day": "2026-11-11"})

	window, err := advertisingOf(t, r, conn, "2026-11-10", "2026-11-12")
	if err != nil {
		t.Fatalf("Advertising: %v", err)
	}

	campaign := strconv.Itoa(id)
	n := func(v int64) *int64 { return &v }

	want := []marketplace.Stat{
		{
			Campaign: campaign, Day: "2026-11-10", Card: "555", Shows: n(150), Clicks: n(15), ToCart: n(5), Orders: n(3), OrderSum: n(300050), Currency: "RUB",
		},
		{
			Campaign: campaign, Day: "2026-11-11", Card: "555", Shows: n(7), Clicks: n(0), ToCart: n(0), Orders: n(0), OrderSum: n(0), Currency: "RUB",
		},
	}

	if !reflect.DeepEqual(window.Stats, want) {
		t.Fatalf("the statistics:\n got  %+v\n want %+v", window.Stats, want)
	}

	wantSpans := []marketplace.StatSpan{{DaySpan: marketplace.DaySpan{From: "2026-11-10", To: "2026-11-12"}}}
	if !reflect.DeepEqual(window.StatSpans, wantSpans) {
		t.Fatalf("the statistics' spans %+v, want %+v", window.StatSpans, wantSpans)
	}
}

// TestTheSumOfTheOrdersIsReadToTheKopeckFromTheTextWildberriesWroteAndAnUnreadableOneIsAnErrorAndNotAGuess: the sum of the orders is
// money-shaped, so it is read digit by digit as the spend is, never through a floating-point number.
func TestTheSumOfTheOrdersIsReadToTheKopeckFromTheTextWildberriesWroteAndAnUnreadableOneIsAnErrorAndNotAGuess(t *testing.T) {
	t.Parallel()

	rows := `200 {"rows":[
		{"advertId":7,"nmId":5,"date":"2026-11-10","conversionType":"direct","placement":"search","currency":"KZT","views":9,"orders":1,"sumPrice":16777217.01}
	]}`

	stub := newStubRig(t, advertStub{count: oneCampaign, upd: `200 []`, fullstats: rows})

	window, err := advertisingOf(t, stub, stub.connEveryMinute(t, "a-token"), "2026-11-10", "2026-11-11")
	if err != nil || len(window.Stats) != 1 || window.Stats[0].OrderSum == nil || *window.Stats[0].OrderSum != 1677721701 ||
		window.Stats[0].Currency != "KZT" {
		t.Fatalf("Advertising = %+v, %v; want the sum 16777217.01 kept exactly, in the row's currency", window.Stats, err)
	}

	bad := `200 {"rows":[
		{"advertId":7,"nmId":5,"date":"2026-11-10","conversionType":"direct","placement":"search","currency":"RUB","views":9,"sumPrice":1.005}
	]}`

	stub = newStubRig(t, advertStub{count: oneCampaign, upd: `200 []`, fullstats: bad})

	if window, err = advertisingOf(t, stub, stub.connEveryMinute(t, "a-token"), "2026-11-10", "2026-11-11"); err == nil {
		t.Fatalf("Advertising = %+v; want an error for a sum of orders that is no amount of money", window)
	}
}
