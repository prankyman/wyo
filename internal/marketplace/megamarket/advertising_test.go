package megamarket_test

import (
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
)

// adsDay is the day of the reports of the tests: after 1 August 2024, so the report holds the three kinds of payment.
const adsDay = "2026-11-17"

// adsRow is one row of the control call /__control/campaigns of the fake: what one search phrase of one advertisement did on one
// day, in roubles. more changes what the row says.
func adsRow(day, campaign, ad, product, query string, more map[string]any) map[string]any {
	row := map[string]any{
		"day": day, "campaignId": campaign, "campaignName": "Кампания " + campaign, "adId": ad, "adKind": "Поиск", "productId": product,
		"productName": "Товар " + product, "categoryId": "301", "categoryName": "Посуда", "query": query, "status": "Активно",
		"shows": 1000, "clicks": 50, "toCart": 10, "salesCount": 4, "salesSum": "6000.00", "bonus": "10.50", "prepaid": "100.00",
		"offset": "20.25", "spend": "130.75",
	}

	for name, value := range more {
		row[name] = value
	}

	return row
}

// campaigns gives the fake of the token the rows its next reports are made of, and what else a test says about the reports.
func (r *rig) campaigns(t *testing.T, key marketplace.Key, in map[string]any) {
	t.Helper()

	r.control(t, key, "/__control/campaigns", in)
}

// advertisingOf reads the advertising of the days from to to of the token, as the engine does.
func (r *rig) advertisingOf(t *testing.T, key marketplace.Key, from, to string) (marketplace.AdvertisingWindow, error) {
	t.Helper()

	return r.adapter.Advertising(t.Context(), r.conn(t, key), from, to)
}

func adsCount(n int64) *int64 { return &n }

// adsRows are the rows of the day of most tests: a campaign of two advertisements, the first of two phrases of the product of
// goodsId 1001, the second of the product of offerId ART-2, and a campaign whose advertisement is tied to no product.
func adsRows() []map[string]any {
	return []map[string]any{
		adsRow(adsDay, "5001", "7001", "1001", "чайник", nil),
		adsRow(adsDay, "5001", "7001", "1001", "чайник электрический", map[string]any{
			"shows": 200, "clicks": 20, "toCart": 2, "salesCount": 1, "salesSum": "1500.00", "bonus": "0", "prepaid": "50.00", "offset": "0",
		}),
		adsRow(adsDay, "5001", "7002", "ART-2", "тарелка", map[string]any{
			"adKind": "Каталог", "shows": 300, "clicks": 30, "toCart": 3, "salesCount": 2, "salesSum": "900.50", "bonus": "5.00", "prepaid": "0", "offset": "0",
		}),
		adsRow(adsDay, "5002", "7003", "", "", map[string]any{
			"adKind": "Баннер", "shows": 100, "clicks": 5, "toCart": 0, "salesCount": 0, "salesSum": "0", "bonus": "0", "prepaid": "40.00", "offset": "0",
		}),
	}
}

func TestADaysReportIsReadAsTheBilledSpendOfEachCampaignTheAttributedSpendOfEachProductAndTheStatistics(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.campaigns(t, key, map[string]any{"rows": adsRows()})

	window, err := r.advertisingOf(t, key, adsDay, adsDay)
	if err != nil {
		t.Fatalf("Advertising: %v", err)
	}

	span := marketplace.DaySpan{From: adsDay, To: adsDay}

	want := marketplace.AdvertisingWindow{
		Campaigns: []marketplace.Campaign{
			{Number: "5001", Name: "Кампания 5001", Kind: "Каталог, Поиск"},
			{Number: "5002", Name: "Кампания 5002", Kind: "Баннер"},
		},
		// What each campaign was billed on the day, all its rows: 130.75 + 50 + 5 and 40 roubles, of which 10.50 + 0 + 5 were paid by bonuses.
		Spend: []marketplace.Spend{
			{Role: marketplace.SpendBilled, Campaign: "5001", Day: adsDay, Kopecks: 18575, Bonus: 1550, Currency: "RUB"},
			{Role: marketplace.SpendBilled, Campaign: "5002", Day: adsDay, Kopecks: 4000, Currency: "RUB"},
			// What is tied to a product: the product of goodsId 1001 and the one whose number is the seller's article ART-2, named by
			// the one number Мегамаркет gives, as the card and as the article, for the catalogue to find it by either.
			{Role: marketplace.SpendAttributed, Campaign: "5001", Day: adsDay, Card: "1001", Article: "1001", Kopecks: 18075, Bonus: 1050, Currency: "RUB"},
			{Role: marketplace.SpendAttributed, Campaign: "5001", Day: adsDay, Card: "ART-2", Article: "ART-2", Kopecks: 500, Bonus: 500, Currency: "RUB"},
		},
		Spans: []marketplace.SpendSpan{
			{DaySpan: span, Role: marketplace.SpendBilled}, {DaySpan: span, Role: marketplace.SpendAttributed},
		},
		Stats: []marketplace.Stat{
			{
				Part: "report", Campaign: "5001", Day: adsDay, Card: "1001", Article: "1001", Shows: adsCount(1200), Clicks: adsCount(70),
				ToCart: adsCount(12), Orders: adsCount(5), OrderSum: adsCount(750000), Currency: "RUB",
			},
			{
				Part: "report", Campaign: "5001", Day: adsDay, Card: "ART-2", Article: "ART-2", Shows: adsCount(300), Clicks: adsCount(30),
				ToCart: adsCount(3), Orders: adsCount(2), OrderSum: adsCount(90050), Currency: "RUB",
			},
			{
				Part: "report", Campaign: "5002", Day: adsDay, Shows: adsCount(100), Clicks: adsCount(5), ToCart: adsCount(0), Orders: adsCount(0),
				OrderSum: adsCount(0), Currency: "RUB",
			},
		},
		StatSpans: []marketplace.StatSpan{{DaySpan: span, Part: "report"}},
	}

	if !reflect.DeepEqual(window, want) {
		t.Fatalf("the window is\n%+v\nwant\n%+v", window, want)
	}
}

func TestTheSpendBeforeAugust2024IsTheColumnRashodAndAfterItTheThreePayments(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		day   string
		spend int64
		bonus int64
	}{
		// «Расход» of the report of a day before 1 August 2024 holds the spend and says nothing of bonuses.
		{name: "the day before the change", day: "2024-07-31", spend: 13075},
		// From that day the spend is the three payments, and the bonuses are the first of them.
		{name: "the day of the change", day: "2024-08-01", spend: 13075, bonus: 1050},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newRig(t)
			key := r.key(t)
			r.campaigns(t, key, map[string]any{"rows": []map[string]any{adsRow(tc.day, "5001", "7001", "1001", "чайник", nil)}})

			window, err := r.advertisingOf(t, key, tc.day, tc.day)
			if err != nil || len(window.Spend) != 2 {
				t.Fatalf("Advertising: %d amounts, %v; want a billed and an attributed amount", len(window.Spend), err)
			}

			for _, s := range window.Spend {
				if s.Kopecks != tc.spend || s.Bonus != tc.bonus {
					t.Errorf("the %s amount is %d kopecks, %d of them bonuses; want %d and %d", s.Role, s.Kopecks, s.Bonus, tc.spend, tc.bonus)
				}
			}
		})
	}
}

func TestAWindowOfSeveralDaysIsOneReportADayAndOneReportAtATime(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.campaigns(t, key, map[string]any{"rows": []map[string]any{
		adsRow("2026-11-15", "5001", "7001", "1001", "чайник", nil), adsRow("2026-11-17", "5001", "7001", "1001", "чайник", nil),
	}})

	window, err := r.advertisingOf(t, key, "2026-11-15", "2026-11-17")
	if err != nil {
		t.Fatalf("Advertising: %v", err)
	}

	// The newest day first; each day is covered whole, the day without a row as well; the days have their own rows, never a sum.
	var days, covered []string

	for _, s := range window.Spend {
		if s.Role == marketplace.SpendBilled {
			days = append(days, s.Day)
		}
	}

	for _, s := range window.Spans {
		if s.Role == marketplace.SpendBilled {
			covered = append(covered, s.From+".."+s.To)
		}
	}

	if !reflect.DeepEqual(days, []string{"2026-11-17", "2026-11-15"}) ||
		!reflect.DeepEqual(covered, []string{"2026-11-17..2026-11-17", "2026-11-16..2026-11-16", "2026-11-15..2026-11-15"}) {
		t.Fatalf("the billed spend is of the days %v, the days given whole are %v", days, covered)
	}

	// Three reports, each asked, looked at until it is done and fetched before the next is asked.
	var order []string

	for _, c := range r.calls(t, key, "") {
		if i := strings.LastIndex(c.Path, "/report/v1/"); i >= 0 {
			order = append(order, c.Path[i+len("/report/v1/"):])
		}
	}

	var shape []string

	for _, step := range order {
		if len(shape) == 0 || shape[len(shape)-1] != step || step != "status/get" {
			shape = append(shape, step)
		}
	}

	wantShape := []string{"ads/create", "status/get", "file/get", "ads/create", "status/get", "file/get", "ads/create", "status/get", "file/get"}
	if !reflect.DeepEqual(shape, wantShape) {
		t.Fatalf("the calls were %v, want %v", shape, wantShape)
	}
}

func TestAReportThatFailsIsARefusalInMegamarketsWordsAndGivesNoWindow(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.campaigns(t, key, map[string]any{"rows": adsRows(), "failed": []string{adsDay}})

	window, err := r.advertisingOf(t, key, adsDay, adsDay)

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != "report_failed" ||
		refusal.Params["text"] != "Ошибка при формировании отчёта, повторите запрос на формирование отчёта" {
		t.Fatalf("Advertising: %+v, %v; want the refusal report_failed with Мегамаркет's words", window, err)
	}

	if !reflect.DeepEqual(window, marketplace.AdvertisingWindow{}) {
		t.Fatalf("a report that failed gave the window %+v", window)
	}
}

func TestAReportThatIsNeverDoneIsARefusalAfterItsLooks(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.campaigns(t, key, map[string]any{"rows": adsRows(), "seconds": 1 << 30})

	_, err := r.advertisingOf(t, key, adsDay, adsDay)

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != "report_not_ready" || refusal.Params["looks"] != 120 {
		t.Fatalf("Advertising: %v, want the refusal report_not_ready after 120 looks", err)
	}

	if looks := len(r.calls(t, key, "/status/get")); looks != 120 {
		t.Fatalf("%d looks at the report, want 120", looks)
	}
}

func TestAColumnTheReportLacksLeavesItsNumberEmptyAndIsAGapNeverAValue(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		omit  string
		check func(t *testing.T, w marketplace.AdvertisingWindow)
	}{
		{
			name: "the clicks", omit: "Клики",
			check: func(t *testing.T, w marketplace.AdvertisingWindow) {
				t.Helper()

				// The other numbers of the row stay as given; the spend is untouched.
				if len(w.Stats) == 0 || len(w.Spend) == 0 {
					t.Fatalf("the statistics and the spend are %+v and %+v, want both read", w.Stats, w.Spend)
				}

				for _, s := range w.Stats {
					if s.Clicks != nil || s.Shows == nil || s.ToCart == nil {
						t.Errorf("the statistics %+v give clicks without a column, or lose another number", s)
					}
				}
			},
		},
		{
			name: "one of the payments", omit: "Предоплата, ₽",
			check: func(t *testing.T, w marketplace.AdvertisingWindow) {
				t.Helper()

				// A spend that lacks a part of it is no spend: none is given, and no day of it is given whole.
				if len(w.Spend) != 0 || len(w.Spans) != 0 || len(w.Stats) == 0 {
					t.Fatalf("the spend is %+v with the spans %+v and %d statistics, want no spend and no span, and the statistics", w.Spend, w.Spans, len(w.Stats))
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newRig(t)
			key := r.key(t)
			r.campaigns(t, key, map[string]any{"rows": adsRows(), "omit": []string{tc.omit}})

			window, err := r.advertisingOf(t, key, "2026-11-16", adsDay)
			if err != nil {
				t.Fatalf("Advertising: %v", err)
			}

			tc.check(t, window)

			// One gap for the two days of the window, naming the column and the route that made the report.
			want := []marketplace.Gap{{Path: "/api/merchantIntegration/report/v1/file/get", Sheet: "1", Column: tc.omit}}
			if !reflect.DeepEqual(window.Gaps, want) {
				t.Fatalf("the gaps are %+v, want %+v", window.Gaps, want)
			}
		})
	}
}

func TestADayMegamarketRefusesForItsAgeEndsTheHistoryAndTheDaysAfterItAreStillGiven(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.campaigns(t, key, map[string]any{"rows": adsRows(), "oldest": "2026-11-16"})

	// The oldest day of the window is refused: the newer days are given, and the next window, which starts there, is the refusal.
	window, err := r.advertisingOf(t, key, "2026-11-15", adsDay)
	if err != nil || len(window.Spans) != 4 || window.Spans[0].From != adsDay || window.Spans[3].From != "2026-11-16" {
		t.Fatalf("Advertising: %+v, %v; want the days 17 and 16 November given whole and no refusal", window.Spans, err)
	}

	_, err = r.advertisingOf(t, key, "2026-11-08", "2026-11-14")

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != marketplace.AdvertisingTooOld ||
		refusal.Params["text"] != "Указан некорректный интервал дат: отчёт за этот период недоступен" {
		t.Fatalf("Advertising: %v, want the refusal that ends the history, with Мегамаркет's words", err)
	}
}

func TestAReportOfWhichTheCabinetsAnswerIsNoWorkbookIsARefusalNamingNoContent(t *testing.T) {
	t.Parallel()

	fetched := false
	adapter, conn := scripted(t, func(w http.ResponseWriter, req *http.Request) {
		switch {
		case strings.HasSuffix(req.URL.Path, "/ads/create"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":{"reportId":"00000000-0000-4000-8000-000000000001"}}`))
		case strings.HasSuffix(req.URL.Path, "/status/get"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":{"status":"DONE","requestAt":"2026-11-18T12:00:00+03:00"}}`))
		default:
			fetched = true

			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = w.Write([]byte("секретное;содержимое;файла"))
		}
	})

	_, err := adapter.Advertising(t.Context(), conn, adsDay, adsDay)

	if !fetched {
		t.Fatalf("Advertising: %v before the file was asked; the refusal must be of the file", err)
	}

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != "report_unreadable" || strings.Contains(err.Error()+refusal.Code, "секретное") {
		t.Fatalf("Advertising: %v, want the refusal report_unreadable and none of the file's words", err)
	}

	if _, has := refusal.Params["row"]; has {
		t.Fatalf("the refusal names a row %v of a file that is no workbook", refusal.Params["row"])
	}
}

// TestEveryAnswerOfTheReportThatIsNoSuccessIsARefusalAndGivesNoWindow: a refusal of any of the three methods is Мегамаркет's refusal
// with its words, an answer of status/get the adapter cannot read is report_unreadable, and a window longer than a call reads is
// refused before anything is asked; none of them gives a window.
func TestEveryAnswerOfTheReportThatIsNoSuccessIsARefusalAndGivesNoWindow(t *testing.T) {
	t.Parallel()

	const (
		created  = `{"data":{"reportId":"00000000-0000-4000-8000-000000000001"}}`
		done     = `{"data":{"status":"DONE","requestAt":"2026-11-18T12:00:00+03:00"}}`
		refused  = `{"errors":[{"code":"badRequest","message":"Неверный период"}]}`
		unknown  = `{"data":{"status":"ARCHIVED","requestAt":"2026-11-18T12:00:00+03:00"}}`
		noData   = `{}`
		rejected = "request_refused"
	)

	type answers struct{ create, status, file string }

	for _, tc := range []struct {
		name     string
		answers  answers
		from, to string
		code     string
		text     string
		last     string
	}{
		{name: "ads/create refused", answers: answers{create: refused}, code: rejected, text: "Неверный период", last: "/ads/create"},
		{
			name: "status/get refused", answers: answers{create: created, status: refused}, code: rejected, text: "Неверный период",
			last: "/status/get",
		},
		{name: "status/get without data", answers: answers{create: created, status: noData}, code: "report_unreadable", last: "/status/get"},
		{
			name: "status/get with a state it does not know", answers: answers{create: created, status: unknown}, code: "report_unreadable",
			last: "/status/get",
		},
		{
			name: "file/get refused", answers: answers{create: created, status: done, file: refused}, code: rejected, text: "Неверный период",
			last: "/file/get",
		},
		{name: "a window of more than 62 days", answers: answers{create: created, status: done}, from: "2026-01-01", to: adsDay},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var asked []string
			adapter, conn := scripted(t, func(w http.ResponseWriter, req *http.Request) {
				asked = append(asked, req.URL.Path)

				answer := tc.answers.file

				switch {
				case strings.HasSuffix(req.URL.Path, "/ads/create"):
					answer = tc.answers.create
				case strings.HasSuffix(req.URL.Path, "/status/get"):
					answer = tc.answers.status
				}

				w.Header().Set("Content-Type", "application/json")

				if answer == refused {
					w.WriteHeader(http.StatusBadRequest)
				}

				_, _ = w.Write([]byte(answer))
			})

			from, to := adsDay, adsDay
			if tc.from != "" {
				from, to = tc.from, tc.to
			}

			window, err := adapter.Advertising(t.Context(), conn, from, to)

			if !reflect.DeepEqual(window, marketplace.AdvertisingWindow{}) {
				t.Fatalf("the answer gave the window %+v", window)
			}

			if tc.code == "" {
				if err == nil || len(asked) != 0 {
					t.Fatalf("Advertising of %s…%s: %v after the calls %v, want a refusal before any call", from, to, err, asked)
				}

				return
			}

			var refusal *marketplace.Refusal
			if !errors.As(err, &refusal) || refusal.Code != tc.code || (tc.text != "" && refusal.Params["text"] != tc.text) {
				t.Fatalf("Advertising: %v (%#v), want the refusal %s with the words %q", err, refusal, tc.code, tc.text)
			}

			if len(asked) == 0 || !strings.HasSuffix(asked[len(asked)-1], tc.last) {
				t.Fatalf("the calls %v, want the last one %s: the refusal must come from the call the case answers", asked, tc.last)
			}
		})
	}
}

// TestTheAdvertisingRoutesAreTheThreeMethodsOfTheReportInTheAccountsOneBudget: the three methods of the report spend the account's
// one budget, as the six reading methods do (Plan 16, section F: «All through Plan 15's one budget of the account»), so a call of
// the report and a call of the orders never come closer than that budget allows.
func TestTheAdvertisingRoutesAreTheThreeMethodsOfTheReportInTheAccountsOneBudget(t *testing.T) {
	t.Parallel()

	r := newRig(t)

	var found []string

	groups := map[string]bool{}

	for _, route := range r.adapter.Routes() {
		groups[route.Group] = true

		if !strings.Contains(route.Template, "/report/v1/") {
			continue
		}

		found = append(found, route.Template)

		if route.Method != http.MethodPost || route.Host != "api.megamarket.tech" || route.Write || route.KeyField != "" {
			t.Errorf("the route %+v is no reading POST on Мегамаркет's host with the token in the header", route)
		}
	}

	if len(groups) != 1 {
		t.Errorf("the routes spend %d budgets %v, want the account's one", len(groups), groups)
	}

	if !reflect.DeepEqual(found, []string{
		"/api/merchantIntegration/report/v1/ads/create", "/api/merchantIntegration/report/v1/status/get", "/api/merchantIntegration/report/v1/file/get",
	}) {
		t.Fatalf("the report routes are %v", found)
	}

	// No budget of its own: a group of the report would let its calls come between the account's.
	for _, test := range []bool{false, true} {
		if g, ok := r.adapter.Limit("report", test); ok {
			t.Errorf("the adapter has a group report (test key %v): %+v", test, g)
		}
	}
}

func TestTheDescriptionSaysHowTheAdvertisingIsRead(t *testing.T) {
	t.Parallel()

	d := newRig(t).adapter.Describe()

	if !d.Supports(marketplace.AdvertisingRead) {
		t.Fatal("the adapter does not claim advertising.read")
	}

	want := marketplace.AdvertisingOf{
		WindowDays: 7, History: 365 * 24 * time.Hour, RecentDays: 7, InMoneyDocument: true,
		Kinds: []string{"Услуги рекламодателю (ЛКР)", "Технические услуги по продвижению карточки товара"},
	}

	if !reflect.DeepEqual(d.Advertising, want) {
		t.Fatalf("the description says %+v, want %+v", d.Advertising, want)
	}
}
