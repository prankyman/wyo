package performance_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/ozon/performance"
)

const (
	expensePath   = "/api/client/statistics/expense"
	productsPath  = "/api/client/statistics/products/sku"
	selectedPath  = "/api/client/statistic/orders/generate"
	allPath       = "/api/client/statistics/all_sku_promo/orders/generate"
	downloadPath  = "/api/client/statistics/report"
	statusPrefix  = "/api/client/statistics/0"
	statusMethod  = "/api/client/statistics/{UUID}"
	pollWait      = 5 * time.Second
	looksOfReport = 3
)

func billed(campaign, day string, kopecks, bonus int64) marketplace.Spend {
	return marketplace.Spend{Role: marketplace.SpendBilled, Campaign: campaign, Day: day, Kopecks: kopecks, Bonus: bonus, Currency: "RUB"}
}

func TestAWindowGivesTheBilledSpendOfEveryCampaignWithItsBonusTheCampaignsAndTheSpansOfDaysItGivesWhole(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.client(t, nil)
	conn := r.conn(t, key)

	first := r.advertise(t, key, yesterday, map[string]any{"kopecks": 12345, "bonus": 345, "clicked": 4550, "sku": "7007"})
	second := r.advertise(t, key, "2026-11-15", map[string]any{"kopecks": 500, "bonus": 0, "clicked": 0})
	r.control(t, key, http.MethodPost, "campaigns", map[string]any{"id": "9001", "title": "Баннер", "adv_object_type": "BANNER", "payment_type": "CPM"}, nil)

	window, err := r.cab.Advertising(t.Context(), conn, weekAgo, yesterday)
	if err != nil {
		t.Fatalf("Advertising: %v", err)
	}

	wantCampaigns := []marketplace.Campaign{
		{Number: first, Name: "Кампания " + first, Kind: "SKU"},
		{Number: second, Name: "Кампания " + second, Kind: "SKU"},
		{Number: "9001", Name: "Баннер", Kind: "BANNER"},
	}
	if !slices.Equal(window.Campaigns, wantCampaigns) {
		t.Fatalf("the campaigns are %+v, want %+v", window.Campaigns, wantCampaigns)
	}

	// The campaigns' spend in the order the campaigns are listed; the banner had none. The spend of the campaign that was billed on
	// the 15th is its own, and the part tied to a product is the click spend of yesterday alone.
	wantSpend := []marketplace.Spend{
		billed(first, yesterday, 12345, 345),
		billed(second, "2026-11-15", 500, 0),
		{Role: marketplace.SpendAttributed, Part: "click", Campaign: first, Day: yesterday, Card: "7007", Kopecks: 4550, Currency: "RUB"},
	}
	if !slices.Equal(window.Spend, wantSpend) {
		t.Fatalf("the spend is %+v, want %+v", window.Spend, wantSpend)
	}

	wantSpans := []marketplace.SpendSpan{
		{DaySpan: marketplace.DaySpan{From: weekAgo, To: yesterday}, Role: marketplace.SpendBilled},
		{DaySpan: marketplace.DaySpan{From: yesterday, To: yesterday}, Role: marketplace.SpendAttributed, Part: "click"},
		{DaySpan: marketplace.DaySpan{From: weekAgo, To: yesterday}, Role: marketplace.SpendAttributed, Part: "order"},
	}
	if !slices.Equal(window.Spans, wantSpans) {
		t.Fatalf("the spans are %+v, want %+v", window.Spans, wantSpans)
	}
}

func TestAnAccountWithoutTheSecondKeyReadsAnEmptyWindowAndAsksNobody(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.client(t, nil)
	conn := r.conn(t, key)
	conn.Second = ""

	window, err := r.cab.Advertising(t.Context(), conn, weekAgo, yesterday)
	if err != nil || len(window.Campaigns) != 0 || len(window.Spend) != 0 || len(window.Spans) != 0 {
		t.Fatalf("the window is %+v, %v, want an empty one", window, err)
	}

	if calls := r.callsOf(t, key); len(calls) != 0 {
		t.Fatalf("the cabinet was asked %d times, want none", len(calls))
	}
}

func TestEveryCampaignIsAskedForItsOwnExpenseOneAtATimeWithTheDaysOfTheWindow(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.client(t, nil)
	conn := r.conn(t, key)

	one, two := r.advertise(t, key, yesterday, nil), r.advertise(t, key, yesterday, nil)

	if _, err := r.cab.Advertising(t.Context(), conn, weekAgo, yesterday); err != nil {
		t.Fatalf("Advertising: %v", err)
	}

	var queries []string

	for _, c := range r.callsOf(t, key) {
		if c.Path == expensePath {
			queries = append(queries, c.Query)
		}
	}

	want := []string{
		"campaignIds=" + one + "&dateFrom=" + weekAgo + "&dateTo=" + yesterday,
		"campaignIds=" + two + "&dateFrom=" + weekAgo + "&dateTo=" + yesterday,
	}
	if !slices.Equal(queries, want) {
		t.Fatalf("the expense was asked by %v, want %v: one campaign a request", queries, want)
	}

	assertNoOverlap(t, r, key)
}

// assertNoOverlap says no export of the client started while another was going.
func assertNoOverlap(t *testing.T, r *rig, key marketplace.Key) {
	t.Helper()

	var out struct{ Started, Overlaps int }

	r.control(t, key, http.MethodGet, "exports", nil, &out)

	if out.Started == 0 || out.Overlaps != 0 {
		t.Fatalf("the cabinet counted %+v, want exports started and none overlapping: Ozon allows one at a time", out)
	}
}

func TestTheSpendOfProductsIsAskedForYesterdayOnlyAndOnlyWhenTheWindowHoldsYesterday(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.client(t, nil)
	conn := r.conn(t, key)

	click := r.advertise(t, key, yesterday, nil)
	r.control(t, key, http.MethodPost, "campaigns", map[string]any{"id": "9001", "adv_object_type": "BANNER"}, nil)
	r.control(t, key, http.MethodPost, "campaigns", map[string]any{"id": "9002", "adv_object_type": "SEARCH_PROMO", "payment_type": "CPO"}, nil)

	if _, err := r.cab.Advertising(t.Context(), conn, weekAgo, yesterday); err != nil {
		t.Fatalf("Advertising: %v", err)
	}

	var bodies []string

	for _, c := range r.callsOf(t, key) {
		if c.Path == productsPath {
			bodies = append(bodies, c.Body)
		}
	}

	if len(bodies) != 1 || !strings.Contains(bodies[0], `"campaignIds":["`+click+`"]`) || !strings.Contains(bodies[0], `"dateFrom":"`+yesterday+`"`) ||
		!strings.Contains(bodies[0], `"dateTo":"`+yesterday+`"`) {
		t.Fatalf("the products were asked by %v, want one request for the pay-per-click campaign alone, for yesterday", bodies)
	}

	// A window that ends before yesterday gives no part of that reading: no request, no span.
	window, err := r.cab.Advertising(t.Context(), conn, "2026-11-01", "2026-11-10")
	if err != nil {
		t.Fatalf("Advertising: %v", err)
	}

	if r.callsTo(t, key, productsPath) != 1 {
		t.Fatalf("the products were asked for a window that holds no yesterday")
	}

	for _, s := range window.Spans {
		if s.Part == "click" {
			t.Fatalf("the window gives the span %+v of a reading it did not make", s)
		}
	}
}

func TestTheCampaignsOfPayPerClickAreAskedForTheirProductsTenAtATime(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.client(t, nil)
	conn := r.conn(t, key)

	for range 12 {
		r.advertise(t, key, yesterday, nil)
	}

	window, err := r.cab.Advertising(t.Context(), conn, yesterday, yesterday)
	if err != nil {
		t.Fatalf("Advertising: %v", err)
	}

	if n := r.callsTo(t, key, productsPath); n != 2 {
		t.Fatalf("the products were asked %d times for 12 campaigns, want 2: ten, then two", n)
	}

	clicks := 0

	for _, s := range window.Spend {
		if s.Part == "click" {
			clicks++
		}
	}

	if clicks != 12 {
		t.Fatalf("%d click rows, want 12: one for each campaign", clicks)
	}
}

func TestEveryCampaignOfEveryPageIsListedAndTheReadingStopsAtThePageWithNothingNew(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.client(t, map[string]any{"campaign_page": 2})
	conn := r.conn(t, key)

	for range 5 {
		r.advertise(t, key, yesterday, nil)
	}

	window, err := r.cab.Advertising(t.Context(), conn, yesterday, yesterday)
	if err != nil || len(window.Campaigns) != 5 {
		t.Fatalf("%d campaigns, %v, want the 5 of the three pages", len(window.Campaigns), err)
	}

	if n := r.callsTo(t, key, campaignPath); n != 4 {
		t.Fatalf("the list was asked %d times, want 4: three pages and the empty one that ends it", n)
	}

	// A cabinet that ignores the page and answers the same list every time never ends the reading with more calls than one more.
	same := newScripted(t, scripted{"/api/client/campaign": text(http.StatusOK, `{"list":[{"id":"1","title":"Один","advObjectType":"BANNER"}]}`)})

	again, err := same.cab.Advertising(t.Context(), secondOf(same, t), yesterday, yesterday)
	if err != nil || len(again.Campaigns) != 1 {
		t.Fatalf("the cabinet that repeats a page gave %+v, %v, want its one campaign", again, err)
	}
}

func TestTheTwoOrderReportsAreAskedOneAfterTheOtherEachLookedAtUntilDoneAndSpendIsGivenToTheProductThatWasAdvertised(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.client(t, nil)
	conn := r.conn(t, key)

	order := func(day, order, sku, article string, kopecks int, report string) {
		r.control(t, key, http.MethodPost, "order-spend", map[string]any{
			"day": day, "order": order, "sku": sku, "article": article, "kopecks": kopecks, "report": report,
		}, nil)
	}

	order(yesterday, "O-1", "7007", "SHIRT", 1250, "selected")
	order(yesterday, "O-1", "7007", "SHIRT", 250, "selected") // the same order and product again: its lines add up
	order("2026-11-12", "O-3", "7009", "CAP", 700, "both")    // in both reports: told once
	order(yesterday, "O-2", "7008", "SOCKS", 3000, "all")
	order("2026-10-01", "O-0", "7000", "OLD", 100, "selected") // before the window

	window, err := r.cab.Advertising(t.Context(), conn, weekAgo, yesterday)
	if err != nil {
		t.Fatalf("Advertising: %v", err)
	}

	attributed := func(day, order, sku, article string, kopecks int64) marketplace.Spend {
		return marketplace.Spend{
			Role: marketplace.SpendAttributed, Part: "order", Day: day, Order: order, Card: sku, Article: article, Kopecks: kopecks, Currency: "RUB",
		}
	}

	want := []marketplace.Spend{
		attributed("2026-11-12", "O-3", "7009", "CAP", 700),
		attributed(yesterday, "O-1", "7007", "SHIRT", 1500),
		attributed(yesterday, "O-2", "7008", "SOCKS", 3000),
	}
	if !slices.Equal(window.Spend, want) {
		t.Fatalf("the spend is %+v, want %+v: the order O-3 once, O-1's two lines added, and none before the window", window.Spend, want)
	}

	// The calls, in order: a report is generated, looked at three times, downloaded; only then is the next generated.
	var path []string

	for _, c := range r.callsOf(t, key) {
		switch {
		case c.Path == selectedPath, c.Path == allPath, c.Path == downloadPath:
			path = append(path, c.Path)
		case strings.HasPrefix(c.Path, statusPrefix):
			path = append(path, "status")
		}
	}

	wantPath := []string{selectedPath, "status", "status", "status", downloadPath, allPath, "status", "status", "status", downloadPath}
	if !slices.Equal(path, wantPath) {
		t.Fatalf("the reports were asked as %v, want %v", path, wantPath)
	}

	if waits := r.waited(); len(waits) != 2*looksOfReport || slices.ContainsFunc(waits, func(d time.Duration) bool { return d != pollWait }) {
		t.Fatalf("the waits are %v, want %d of %v: one before every look", waits, 2*looksOfReport, pollWait)
	}

	generated := ""

	for _, c := range r.callsOf(t, key) {
		if c.Path == selectedPath {
			generated = c.Body
		}
	}

	if !strings.Contains(generated, `"from":"`+weekAgo+`T00:00:00+03:00"`) || !strings.Contains(generated, `"to":"`+yesterday+`T23:59:59+03:00"`) {
		t.Fatalf("the report was asked for %s, want the days of the window from midnight to the last second in Moscow time", generated)
	}

	assertNoOverlap(t, r, key)
}

func TestAReportThatEndsInErrorIsARefusalWithOzonsWordsAndNoSpendIsGiven(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.client(t, nil)
	conn := r.conn(t, key)

	r.advertise(t, key, yesterday, nil)
	r.control(t, key, http.MethodPost, "report-error", map[string]any{"text": "internal error while counting"}, nil)

	window, err := r.cab.Advertising(t.Context(), conn, weekAgo, yesterday)

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != performance.CodeReportFailed || refusal.Params["text"] != "internal error while counting" ||
		refusal.StopsJobs || len(window.Spend) != 0 {
		t.Fatalf("the reading is %+v, %+v (%v), want the refusal report_failed with Ozon's words and no spend", window, refusal, err)
	}
}

func TestAReportThatIsNeverDoneEndsTheReadingAfterTheLooksAndNeverLoopsForEver(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.client(t, map[string]any{"report_looks": 1000})
	conn := r.conn(t, key)

	_, err := r.cab.Advertising(t.Context(), conn, weekAgo, yesterday)

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != performance.CodeReportNotReady {
		t.Fatalf("the refusal is %+v (%v), want report_not_ready", refusal, err)
	}

	if looks := len(r.waited()); looks != performance.MaxLooks {
		t.Fatalf("the report was looked at %d times, want %d", looks, performance.MaxLooks)
	}
}

func TestAnAnswerOfAnotherShapeThanTheDescriptionFileGivesIsARefusalNamingTheMethod(t *testing.T) {
	t.Parallel()

	r := newScripted(t, scripted{productsPath: text(http.StatusOK, `{"rows":`)})

	_, err := r.cab.Advertising(t.Context(), secondOf(r, t), yesterday, yesterday)

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != performance.CodeAnswerUnreadable || refusal.Params["method"] != productsPath {
		t.Fatalf("the refusal is %+v (%v), want answer_unreadable of the products' method", refusal, err)
	}
}

// reading is what one reading of a scripted cabinet gives: the window or the refusal.
func reading(t *testing.T, s scripted, from, to string) (marketplace.AdvertisingWindow, *marketplace.Refusal, error) {
	t.Helper()

	r := newScripted(t, s)
	window, err := r.cab.Advertising(t.Context(), secondOf(r, t), from, to)

	var refusal *marketplace.Refusal

	_ = errors.As(err, &refusal)

	return window, refusal, err
}

func TestTheExpenseFileIsReadWhateverTheDelimiterTheDateFormTheByteOrderMarkOrTheEmptyLinesAre(t *testing.T) {
	t.Parallel()

	const header = "ID кампании;Дата;Название;Расход, ₽;Расход с абонентского счёта, ₽;Расход бонусов, ₽"

	cases := []struct {
		name string
		body string
	}{
		{name: "semicolons and ISO dates", body: header + "\n77;2026-11-17;Кампания 77;12.50;10.00;2.50\n"},
		{name: "commas", body: strings.ReplaceAll(header, ";", ",") + "\n77,2026-11-17,Кампания 77,12.50,10.00,2.50\n"},
		{name: "dates of day, month and year", body: header + "\n77;17.11.2026;Кампания 77;12.50;10.00;2.50\n"},
		{name: "dates with a time", body: header + "\n77;2026-11-17T00:00:00+03:00;Кампания 77;12.50;10.00;2.50\n"},
		{name: "a byte order mark and empty lines", body: "\ufeff" + header + "\n\n77;2026-11-17;Кампания 77;12.50;10.00;2.50\n\n"},
		{name: "windows line ends", body: strings.ReplaceAll(header+"\n77;2026-11-17;Кампания 77;12.50;10.00;2.50\n", "\n", "\r\n")},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			window, refusal, err := reading(t, scripted{expensePath: text(http.StatusOK, tc.body)}, yesterday, yesterday)
			if err != nil || len(window.Spend) != 1 || window.Spend[0] != billed("77", yesterday, 1250, 250) {
				t.Fatalf("the spend is %+v, want 12.50 roubles, 2.50 of it bonuses: %v %v", window.Spend, err, refusal)
			}
		})
	}
}

func TestTheExpenseFileOfAnotherShapeOrWithAnAmountThatIsNoneIsARefusalWithWhatWasWrong(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		body   string
		code   string
		params map[string]any
	}{
		{
			name: "a header of five columns", body: "ID;Дата;Название;Расход;Бонусы\n77;2026-11-17;K;1.00;0.00\n", code: performance.CodeHeader,
			params: map[string]any{"method": expensePath, "header": "ID;Дата;Название;Расход;Бонусы"},
		},
		{
			name: "an amount with a comma", body: "a;b;c;d;e;f\n77;2026-11-17;K;12,50;0.00;0.00\n", code: performance.CodeReportUnreadable,
			params: map[string]any{"method": expensePath, "row": 2, "text": "12,50"},
		},
		{
			name: "a day that is none", body: "a;b;c;d;e;f\n77;Итого;K;12.50;0.00;0.00\n", code: performance.CodeReportUnreadable,
			params: map[string]any{"method": expensePath, "row": 2, "text": "Итого"},
		},
		{
			name: "a row of three cells", body: "a;b;c;d;e;f\n77;2026-11-17;K\n", code: performance.CodeReportUnreadable,
			params: map[string]any{"method": expensePath, "row": 2, "text": ""},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, refusal, err := reading(t, scripted{expensePath: text(http.StatusOK, tc.body)}, yesterday, yesterday)
			if refusal == nil || refusal.Code != tc.code || fmt.Sprint(refusal.Params) != fmt.Sprint(tc.params) {
				t.Fatalf("the refusal is %+v (%v), want %s with %v", refusal, err, tc.code, tc.params)
			}
		})
	}
}

func TestTheExpenseOfDaysOutsideTheWindowIsLeftOutAndABonusAboveTheAmountIsTheAmount(t *testing.T) {
	t.Parallel()

	body := "a;b;c;d;e;f\n77;2026-11-17;K;10.00;0.00;99.00\n77;2026-11-30;K;50.00;0.00;0.00\n77;2026-11-01;K;50.00;0.00;0.00\n"

	window, refusal, err := reading(t, scripted{expensePath: text(http.StatusOK, body)}, "2026-11-10", yesterday)
	if err != nil || refusal != nil || len(window.Spend) != 1 || window.Spend[0] != billed("77", yesterday, 1000, 1000) {
		t.Fatalf("the spend is %+v (%v), want the one day of the window, its bonus no more than its amount", window.Spend, err)
	}
}

func TestTheProductsOfYesterdayAreReadWithTheirSkuDayAndSpendAndOtherDaysAreLeftOut(t *testing.T) {
	t.Parallel()

	products := `{"rows":[` +
		`{"campaignId":"77","date":"2026-11-17","sku":"7007","expense":"45.50"},` +
		`{"campaignId":"77","date":"2026-11-16","sku":"7007","expense":"9.00"},` +
		`{"campaignId":"77","date":"2026-11-17","sku":"7008","expense":"0.50"}]}`

	window, refusal, err := reading(t, scripted{productsPath: text(http.StatusOK, products)}, weekAgo, yesterday)
	if err != nil || refusal != nil {
		t.Fatalf("Advertising: %v", err)
	}

	want := []marketplace.Spend{
		{Role: marketplace.SpendAttributed, Part: "click", Campaign: "77", Day: yesterday, Card: "7007", Kopecks: 4550, Currency: "RUB"},
		{Role: marketplace.SpendAttributed, Part: "click", Campaign: "77", Day: yesterday, Card: "7008", Kopecks: 50, Currency: "RUB"},
	}
	if !slices.Equal(window.Spend, want) {
		t.Fatalf("the spend is %+v, want %+v", window.Spend, want)
	}

	_, refusal, _ = reading(t, scripted{productsPath: text(http.StatusOK, `{"rows":[{"campaignId":"77","date":"2026-11-17","sku":"7007","expense":"1,5"}]}`)}, yesterday, yesterday)
	if refusal == nil || refusal.Code != performance.CodeReportUnreadable || refusal.Params["method"] != productsPath {
		t.Fatalf("an amount with a comma is %+v, want report_unreadable of the products' method", refusal)
	}
}

func TestTheOrderReportsAreReadByTheNamesOfTheirColumnsWhateverTheirOrderATitleLineOrTheLettersAre(t *testing.T) {
	t.Parallel()

	report := "Отчёт по заказам, период 11.11.2026-17.11.2026\n" +
		"период отчёта;ДАТА;Идентификатор заказа;Номер заказа;SKU;SKU продвигаемого товара;Артикул;Расход, ₽\n" +
		"11.11.2026-17.11.2026;2026-11-17;id1;N-1;100;7007;SHIRT;12.50\n" +
		"11.11.2026-17.11.2026;2026-11-17;id2;N-2;101;7008;;0.00\n"

	window, refusal, err := reading(t, scripted{downloadPath: text(http.StatusOK, report)}, yesterday, yesterday)
	if err != nil || refusal != nil {
		t.Fatalf("Advertising: %v", err)
	}

	// Both reports are the same file here: the second tells nothing new. The order whose spend is nothing is left out.
	want := []marketplace.Spend{{
		Role: marketplace.SpendAttributed, Part: "order", Day: yesterday, Order: "N-1", Card: "7007", Article: "SHIRT", Kopecks: 1250, Currency: "RUB",
	}}
	if !slices.Equal(window.Spend, want) {
		t.Fatalf("the spend is %+v, want %+v: spend to the SKU of the promoted product (not the SKU of the order's line)", window.Spend, want)
	}
}

func TestAnOrderReportWithoutTheColumnsItNeedsIsRefusedWithItsFirstLine(t *testing.T) {
	t.Parallel()

	_, refusal, err := reading(t, scripted{downloadPath: text(http.StatusOK, "Дата;Номер заказа;SKU;Стоимость\n2026-11-17;N-1;1;5.00\n")}, yesterday, yesterday)
	if refusal == nil || refusal.Code != performance.CodeHeader || refusal.Params["header"] != "Дата;Номер заказа;SKU;Стоимость" {
		t.Fatalf("the refusal is %+v (%v), want a header of another shape, with the first line", refusal, err)
	}
}

func TestAnOrderReportWithAnAmountThatIsNoneIsRefusedWithItsLine(t *testing.T) {
	t.Parallel()

	_, refusal, err := reading(t, scripted{downloadPath: text(http.StatusOK, emptyReport+"2026-11-17;N-1;7007;много\n")}, yesterday, yesterday)
	if refusal == nil || refusal.Code != performance.CodeReportUnreadable || refusal.Params["row"] != 2 || refusal.Params["text"] != "много" {
		t.Fatalf("the refusal is %+v (%v), want report_unreadable at the line 2 with the cell", refusal, err)
	}
}

func TestAGeneratorThatGivesNoUUIDIsARefusalNamingIt(t *testing.T) {
	t.Parallel()

	r := newScripted(t, scripted{selectedPath: text(http.StatusOK, `{}`)})

	_, err := r.cab.Advertising(t.Context(), secondOf(r, t), yesterday, yesterday)

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != performance.CodeAnswerUnreadable || refusal.Params["method"] != selectedPath {
		t.Fatalf("the refusal is %+v (%v), want answer_unreadable of the generator that gave no UUID", refusal, err)
	}
}

func TestAReportStateThatIsNoneOfTheFourAndADownloadThatIsNotFoundAreRefusals(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		status http.HandlerFunc
		file   http.HandlerFunc
		code   string
		method string
	}{
		{name: "a state of no known word", status: text(http.StatusOK, `{"state":"WEIRD"}`), file: text(http.StatusOK, emptyReport), code: performance.CodeAnswerUnreadable, method: statusMethod},
		{name: "a file that is not found", status: text(http.StatusOK, `{"state":"OK"}`), file: text(http.StatusNotFound, `{"error":"report not found"}`), code: performance.CodeRequestRefused, method: downloadPath},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newScripted(t, scripted{statusPrefix + "-done": tc.status, downloadPath: tc.file})

			_, err := r.cab.Advertising(t.Context(), secondOf(r, t), yesterday, yesterday)

			var refusal *marketplace.Refusal
			if !errors.As(err, &refusal) || refusal.Code != tc.code || refusal.Params["method"] != tc.method {
				t.Fatalf("the refusal is %+v (%v), want %s", refusal, err, tc.code)
			}
		})
	}
}

func TestAFailureOfAnyCallEndsTheReadingWithThatFailureAndNeverWithARefusal(t *testing.T) {
	t.Parallel()

	for _, path := range []string{pathOf(campaignPath), expensePath, productsPath, selectedPath, allPath, statusPrefix + "-done", downloadPath} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()

			// The call at the path ends the context and does not answer until the caller has gone: the reading sees a call that failed.
			failing := func(w http.ResponseWriter, r *http.Request) {
				cancel()

				// The server notices that the caller has gone only once it has read the request's body.
				_, _ = io.Copy(io.Discard, r.Body)

				select {
				case <-r.Context().Done():
				case <-time.After(10 * time.Second):
				}

				w.WriteHeader(http.StatusOK)
			}

			r := newScripted(t, scripted{path: failing})
			conn := secondOf(r, t)

			if err := r.cab.Ensure(ctx, conn); err != nil {
				t.Fatalf("Ensure: %v", err)
			}

			_, err := r.cab.Advertising(ctx, conn, yesterday, yesterday)

			var refusal *marketplace.Refusal
			if err == nil || errors.As(err, &refusal) || !errors.Is(err, context.Canceled) {
				t.Fatalf("the reading ended with %v, want the failure of the call at %s", err, path)
			}
		})
	}
}

// pathOf is the path as it is; it makes the table above read as the list of the cabinet's methods.
func pathOf(path string) string { return path }

func TestAnAnswerOfTheListOfCampaignsOfAnotherShapeIsAnUnreadableAnswer(t *testing.T) {
	t.Parallel()

	r := newScripted(t, scripted{campaignPath: text(http.StatusOK, `{"list":[`)})

	_, err := r.cab.Advertising(t.Context(), secondOf(r, t), yesterday, yesterday)

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != performance.CodeAnswerUnreadable || refusal.Params["method"] != campaignPath {
		t.Fatalf("the refusal is %+v (%v), want answer_unreadable of the campaigns' method", refusal, err)
	}
}

func TestAProductWithNoSpendIsLeftOutAndAStateOfAnotherShapeIsUnreadable(t *testing.T) {
	t.Parallel()

	window, refusal, err := reading(t, scripted{productsPath: text(http.StatusOK,
		`{"rows":[{"campaignId":"77","date":"2026-11-17","sku":"7007","expense":"0.00"},{"campaignId":"77","date":"2026-11-17","sku":"7008","expense":"1.00"}]}`)}, weekAgo, yesterday)
	if err != nil || refusal != nil || len(window.Spend) != 1 || window.Spend[0].Card != "7008" {
		t.Fatalf("the spend is %+v (%v), want the one product with a spend", window.Spend, err)
	}

	_, refusal, _ = reading(t, scripted{statusPrefix + "-done": text(http.StatusOK, `{"state":`)}, yesterday, yesterday)
	if refusal == nil || refusal.Code != performance.CodeAnswerUnreadable || refusal.Params["method"] != statusMethod {
		t.Fatalf("the refusal is %+v, want answer_unreadable of the state's method", refusal)
	}
}

func TestTheExpenseFileWithABonusThatIsNoAmountIsRefusedWithItsLine(t *testing.T) {
	t.Parallel()

	_, refusal, err := reading(t, scripted{expensePath: text(http.StatusOK, "a;b;c;d;e;f\n77;2026-11-17;K;1.00;0.00;mnogo\n")}, yesterday, yesterday)
	if refusal == nil || refusal.Code != performance.CodeReportUnreadable || refusal.Params["row"] != 2 || refusal.Params["text"] != "mnogo" {
		t.Fatalf("the refusal is %+v (%v), want report_unreadable at the line 2 with the cell", refusal, err)
	}
}

func TestAnOrderReportWithALineShorterThanItsHeaderOrADayThatIsNoneIsRefusedWithItsLine(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		body string
		text string
	}{
		"a short line":       {body: emptyReport + "2026-11-17;N-1\n", text: ""},
		"a day that is none": {body: emptyReport + "вчера;N-1;7007;5.00\n", text: "вчера"},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, refusal, err := reading(t, scripted{downloadPath: text(http.StatusOK, tc.body)}, yesterday, yesterday)
			if refusal == nil || refusal.Code != performance.CodeReportUnreadable || refusal.Params["row"] != 2 || refusal.Params["text"] != tc.text {
				t.Fatalf("the refusal is %+v (%v), want report_unreadable at the line 2 with %q", refusal, err, tc.text)
			}
		})
	}
}

// TestTheProductsOfYesterdayGiveTheirShowsClicksCartsOrdersAndTheirSumAsTheCabinetGivesThemAndANumberItLeavesOutIsNone: Plan 13,
// section I (OPA 4.3). The statistics are the products' own rows for yesterday, one for each campaign and product; the sum of the
// orders is Ozon's «sales» to the kopeck; a number the row does not carry is nil and never worked out, and a row with no number at
// all gives no row. The span is yesterday alone, and a window that does not hold yesterday gives no span of it.
func TestTheProductsOfYesterdayGiveTheirShowsClicksCartsOrdersAndTheirSumAsTheCabinetGivesThemAndANumberItLeavesOutIsNone(t *testing.T) {
	t.Parallel()

	products := `{"rows":[` +
		`{"campaignId":"77","date":"2026-11-17","sku":"7007","expense":"45.50","views":"1200","clicks":"31","toCart":"9","orders":"4","sales":"5120.75"},` +
		`{"campaignId":"77","date":"2026-11-17","sku":"7008","expense":"0.50","views":"10"},` +
		`{"campaignId":"77","date":"2026-11-17","sku":"7009","expense":"1.50"},` +
		`{"campaignId":"77","date":"2026-11-16","sku":"7007","views":"5"}]}`

	window, refusal, err := reading(t, scripted{productsPath: text(http.StatusOK, products)}, weekAgo, yesterday)
	if err != nil || refusal != nil {
		t.Fatalf("Advertising: %v, %+v", err, refusal)
	}

	n := func(v int64) *int64 { return &v }

	want := []marketplace.Stat{
		{
			Part: "click", Campaign: "77", Day: yesterday, Card: "7007", Shows: n(1200), Clicks: n(31), ToCart: n(9), Orders: n(4), OrderSum: n(512075),
			Currency: "RUB",
		},
		{Part: "click", Campaign: "77", Day: yesterday, Card: "7008", Shows: n(10), Currency: "RUB"},
	}
	if !reflect.DeepEqual(window.Stats, want) {
		t.Fatalf("the statistics:\n got  %+v\n want %+v", window.Stats, want)
	}

	if !window.CoversStat("click", yesterday) || window.CoversStat("click", weekAgo) {
		t.Fatalf("the statistics' spans %+v; want the products' reading for yesterday alone", window.StatSpans)
	}

	window, refusal, err = reading(t, scripted{productsPath: text(http.StatusOK, products)}, "2026-11-01", "2026-11-10")
	if err != nil || refusal != nil || len(window.Stats) != 0 || slices.ContainsFunc(window.StatSpans, func(s marketplace.StatSpan) bool { return s.Part == "click" }) {
		t.Fatalf("a window that holds no yesterday gave %+v, %+v (%v); want no statistics of the products and no span of them", window.Stats, window.StatSpans, err)
	}
}

// TestEveryOrderTheTwoOrderReportsTellIsOneOrderFromAdvertisingOfTheProductThatWasAdvertisedOnItsDay: the lines of the pay-per-order
// reports count as orders from advertising (OPA 4.6) per day and product, one for each order and product the reports tell (the lines
// of one order and product added up, an order told by both reports once); the reports give no shows, clicks, carts and no sum of the
// orders that wyo reads, so those are nil. The span is the window.
func TestEveryOrderTheTwoOrderReportsTellIsOneOrderFromAdvertisingOfTheProductThatWasAdvertisedOnItsDay(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.client(t, nil)
	conn := r.conn(t, key)

	order := func(day, order, sku, article string, kopecks int, report string) {
		r.control(t, key, http.MethodPost, "order-spend", map[string]any{
			"day": day, "order": order, "sku": sku, "article": article, "kopecks": kopecks, "report": report,
		}, nil)
	}

	order(yesterday, "O-1", "7007", "SHIRT", 1250, "selected")
	order(yesterday, "O-1", "7007", "SHIRT", 250, "selected") // the same order and product again: one order
	order(yesterday, "O-4", "7007", "SHIRT", 900, "all")
	order("2026-11-12", "O-3", "7009", "CAP", 700, "both") // in both reports: one order
	order("2026-10-01", "O-0", "7000", "OLD", 100, "selected")

	window, err := r.cab.Advertising(t.Context(), conn, weekAgo, yesterday)
	if err != nil {
		t.Fatalf("Advertising: %v", err)
	}

	n := func(v int64) *int64 { return &v }

	want := []marketplace.Stat{
		{Part: "order", Day: "2026-11-12", Card: "7009", Article: "CAP", Orders: n(1)},
		{Part: "order", Day: yesterday, Card: "7007", Article: "SHIRT", Orders: n(2)},
	}
	if !reflect.DeepEqual(window.Stats, want) {
		t.Fatalf("the statistics:\n got  %+v\n want %+v", window.Stats, want)
	}

	if !window.CoversStat("order", weekAgo) || !window.CoversStat("order", yesterday) {
		t.Fatalf("the statistics' spans %+v; want the orders' reading for the whole window", window.StatSpans)
	}
}
