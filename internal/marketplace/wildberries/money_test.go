package wildberries_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	fakewb "github.com/prankyman/wyo/internal/fakes/wildberries"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/contracttest"
	"github.com/prankyman/wyo/internal/marketplace/wildberries"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// The fake's control calls of the realization reports (the part money.read), as the contract's cases name them. The contract names a
// sale by the order's number the sales list gives: Wildberries' srid.
//
// The contract's cases ask for a key again by f.Key(t) where they mean the key they made (moneyCorrected, moneyOmitted), so a key
// is made once for each case here: the money cases then find the report of the key they settled in.
func moneyFixture(r *rig) contracttest.MoneyFixture {
	return contracttest.MoneyFixture{
		Settle: func(t *testing.T, key map[string]string, order string) {
			r.control(t, key["token"], http.MethodPost, "/__control/finance/settle", map[string]any{"srid": order}, nil)
		},
		Correct: func(t *testing.T, key map[string]string, order string) {
			r.control(t, key["token"], http.MethodPost, "/__control/finance/correct", map[string]any{"srid": order}, nil)
		},
		OmitPayout: func(t *testing.T, key map[string]string, order string) {
			r.control(t, key["token"], http.MethodPost, "/__control/finance/omit-payout", map[string]any{"srid": order}, nil)
		},
	}
}

// report makes a report of the days at the fake and gives its number.
func (r *rig) report(t *testing.T, token string, spec map[string]any) int64 {
	t.Helper()

	var made struct {
		ReportID int64 `json:"report_id"`
	}

	r.control(t, token, http.MethodPost, "/__control/finance/reports", spec, &made)

	return made.ReportID
}

// reportRow adds a row to the report and gives its number.
func (r *rig) reportRow(t *testing.T, token string, report int64, spec map[string]any) int {
	t.Helper()

	var made struct {
		RrdID int `json:"rrd_id"`
	}

	r.control(t, token, http.MethodPost, fmt.Sprintf("/__control/finance/%d/rows", report), spec, &made)

	return made.RrdID
}

// moneyBodies are the bodies of the calls the fake received of one method of the finance reports, as the maps they were written as.
func (r *rig) moneyBodies(t *testing.T, token, suffix string) []map[string]any {
	t.Helper()

	var bodies []map[string]any

	for _, c := range r.callsTo(t, token, http.MethodPost, suffix) {
		var body map[string]any
		if err := json.Unmarshal([]byte(c.Body), &body); err != nil {
			t.Fatalf("the body of the call %q: %v", c.Body, err)
		}

		bodies = append(bodies, body)
	}

	return bodies
}

func docRef(report int64, from, to string) marketplace.MoneyDocumentRef {
	return marketplace.MoneyDocumentRef{Number: strconv.FormatInt(report, 10), From: from, To: to}
}

func TestTheAdapterClaimsMoneyReadWithAFinanceGroupAtOneRequestAMinuteAndAHostOfItsOwn(t *testing.T) {
	t.Parallel()

	a := wildberries.New(wildberries.Options{})
	desc := a.Describe()

	if !desc.Supports(marketplace.MoneyRead) || desc.MoneyHistory != 365*24*time.Hour || desc.MoneyPerReading != 1 || desc.MoneyByDays {
		t.Fatalf("the description %+v: money.read, a history of 365 days, one report a reading, and a report that replaces its own rows only", desc)
	}

	if a.Capable(marketplace.MoneyRead, true) || !a.Capable(marketplace.MoneyRead, false) {
		t.Fatal("a test key reads no money (its methods have no sandbox), a real one does")
	}

	limit, ok := a.Limit("finance", false)
	if !ok || limit.Interval != time.Minute || limit.Burst != 1 || limit.ErrorCost != 1 || limit.RemainingHeader != "X-Ratelimit-Remaining" || limit.RetryHeader != "X-Ratelimit-Retry" {
		t.Fatalf("the finance group %+v, %v; want one request a minute with Wildberries' headers", limit, ok)
	}

	if !slices.Contains(a.Hosts(), "finance-api.wildberries.ru") {
		t.Fatalf("the hosts %v lack finance-api.wildberries.ru", a.Hosts())
	}

	found := 0

	for _, route := range a.Routes() {
		if route.Group != "finance" {
			continue
		}

		found++

		if route.Method != http.MethodPost || route.Category != "finance" || route.Write || !strings.HasPrefix(route.Template, "/api/finance/v1/sales-reports/") {
			t.Errorf("the route %+v", route)
		}
	}

	if found != 2 {
		t.Fatalf("%d routes of the finance group, want the list and the details", found)
	}
}

func TestTheRecentReportsAreTheLastFiveWeeksWithTheirSumsAsTheVersionAndTheTotalToPayAsTheControl(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	conn := r.connEveryMinute(t, token)
	old := r.report(t, token, map[string]any{"date_from": "2026-09-14", "date_to": "2026-09-20"})
	week := r.report(t, token, map[string]any{"date_from": "2026-11-09", "date_to": "2026-11-15"})
	r.reportRow(t, token, week, map[string]any{"doc_type_name": "Продажа", "quantity": 1, "for_pay": 70001, "retail_amount": 90000, "delivery_service": 8000})

	refs, err := r.adapter.RecentMoney(t.Context(), conn, synckit.Noon())
	if err != nil || len(refs) != 1 {
		t.Fatalf("RecentMoney = %+v, %v; want the one report of the last five weeks, not the one of September (%d)", refs, err, old)
	}

	// 2026-11-18 less 35 days is 2026-10-14; the days are Moscow's, written as the statistics do.
	bodies := r.moneyBodies(t, token, "/api/finance/v1/sales-reports/list")
	if len(bodies) != 1 || bodies[0]["dateFrom"] != "2026-10-14T12:00:00" || bodies[0]["dateTo"] != "2026-11-18T12:00:00" ||
		bodies[0]["limit"] != float64(1000) || bodies[0]["offset"] != float64(0) || bodies[0]["period"] != "weekly" {
		t.Fatalf("the request %v", bodies)
	}

	control := int64(62001)
	want := marketplace.MoneyDocumentRef{
		Number: strconv.FormatInt(week, 10), From: "2026-11-09", To: "2026-11-15", Control: &control,
		// The report's own words: its type and the day it was made, then its sums as Wildberries writes them.
		Version: "1|2026-11-16|900|700.01|80|0|0|0|0|0|0|0|0|620.01",
	}

	if got := refs[0]; got.Number != want.Number || got.From != want.From || got.To != want.To || got.Version != want.Version || got.Control == nil || *got.Control != control {
		t.Fatalf("the listed report\n got  %+v\n want %+v", got, want)
	}

	// A sum that changes makes another version.
	r.reportRow(t, token, week, map[string]any{"paid_storage": 2500})

	changed, err := r.adapter.RecentMoney(t.Context(), conn, synckit.Noon())
	if err != nil || len(changed) != 1 || changed[0].Version == want.Version || *changed[0].Control != 59501 {
		t.Fatalf("after a storage charge: %+v, %v; want another version and the total less 25 roubles", changed, err)
	}
}

func TestTheHistoryStartsNoEarlierThanTheFirstDayWildberriesGivesAndListsTheNewestFirst(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	conn := r.connEveryMinute(t, token)
	early := r.report(t, token, map[string]any{"date_from": "2024-01-22", "date_to": "2024-01-28"})
	first := r.report(t, token, map[string]any{"date_from": "2024-01-29", "date_to": "2024-02-04"})
	march := r.report(t, token, map[string]any{"date_from": "2026-03-16", "date_to": "2026-03-22"})
	october := r.report(t, token, map[string]any{"date_from": "2026-10-19", "date_to": "2026-10-25"})

	to := synckit.Noon()

	refs, err := r.adapter.MoneyHistory(t.Context(), conn, to.AddDate(-3, 0, 0), to)
	if err != nil {
		t.Fatalf("MoneyHistory: %v", err)
	}

	got := make([]string, len(refs))
	for i, ref := range refs {
		got[i] = ref.Number
	}

	want := []string{strconv.FormatInt(october, 10), strconv.FormatInt(march, 10), strconv.FormatInt(first, 10)}
	if !slices.Equal(got, want) {
		t.Fatalf("the history %v, want the newest first and not the report of %d before the first day: %v", got, early, want)
	}

	bodies := r.moneyBodies(t, token, "/api/finance/v1/sales-reports/list")
	if len(bodies) != 1 || bodies[0]["dateFrom"] != "2024-01-29T00:00:00" || bodies[0]["dateTo"] != "2026-11-18T12:00:00" {
		t.Fatalf("the request %v: «Данные доступны с 29 января 2024 года»", bodies)
	}

	// A window that ends before the first day asks nobody.
	before := len(r.callsTo(t, token, http.MethodPost, "/list"))

	none, err := r.adapter.MoneyHistory(t.Context(), conn, time.Date(2023, 1, 1, 12, 0, 0, 0, moscow), time.Date(2024, 1, 29, 0, 0, 0, 0, moscow))
	if err != nil || len(none) != 0 || len(r.callsTo(t, token, http.MethodPost, "/list")) != before {
		t.Fatalf("a window before 2024-01-29: %+v, %v, and %d calls more", none, err, len(r.callsTo(t, token, http.MethodPost, "/list"))-before)
	}
}

func TestTheListIsReadPageByPageUntilAShortPageOrNoData(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name        string
		reports     int
		wantOffsets []float64
	}{
		{name: "a short last page", reports: 3, wantOffsets: []float64{0, 2}},
		{name: "a last page as long as the page, then no data", reports: 4, wantOffsets: []float64{0, 2, 4}},
		{name: "no report at all", reports: 0, wantOffsets: []float64{0}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newRigWith(t, func(o *fakewb.Options) { o.ReportsPage = 2 })
			r.adapter = wildberries.New(wildberries.Options{TestBase: r.kit.URL, ReportListPage: 2})

			token := r.token(t)
			conn := r.connEveryMinute(t, token)

			for i := range tc.reports {
				r.report(t, token, map[string]any{"date_from": fmt.Sprintf("2026-11-%02d", 2+i), "date_to": fmt.Sprintf("2026-11-%02d", 2+i)})
			}

			refs, err := r.adapter.RecentMoney(t.Context(), conn, synckit.Noon())
			if err != nil || len(refs) != tc.reports {
				t.Fatalf("RecentMoney = %d reports, %v; want %d", len(refs), err, tc.reports)
			}

			var offsets []float64
			for _, body := range r.moneyBodies(t, token, "/list") {
				offset, _ := body["offset"].(float64)
				offsets = append(offsets, offset)

				if body["limit"] != float64(2) {
					t.Errorf("the request asks %v reports, want the page of 2", body["limit"])
				}
			}

			if !slices.Equal(offsets, tc.wantOffsets) {
				t.Fatalf("the offsets asked %v, want %v", offsets, tc.wantOffsets)
			}
		})
	}
}

func TestATestKeyAndAKeyWithoutFinanceListAndReadNothingAndAskNobody(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	report := r.report(t, token, map[string]any{"date_from": "2026-11-09", "date_to": "2026-11-15"})
	r.reportRow(t, token, report, map[string]any{"penalty": 100})

	for name, conn := range map[string]marketplace.Conn{
		"a test key":              r.conn(t, token, true),
		"a key without «Финансы»": r.connLacking(t, token, false, "finance"),
	} {
		recent, err := r.adapter.RecentMoney(t.Context(), conn, synckit.Noon())
		if err != nil || len(recent) != 0 {
			t.Errorf("%s: recent %+v, %v", name, recent, err)
		}

		history, err := r.adapter.MoneyHistory(t.Context(), conn, synckit.Noon().AddDate(-1, 0, 0), synckit.Noon())
		if err != nil || len(history) != 0 {
			t.Errorf("%s: history %+v, %v", name, history, err)
		}

		doc, err := r.adapter.ReadMoney(t.Context(), conn, docRef(report, "2026-11-09", "2026-11-15"))
		if err != nil || len(doc.Sales) != 0 || len(doc.Charges) != 0 || doc.Number != strconv.FormatInt(report, 10) {
			t.Errorf("%s: document %+v, %v", name, doc, err)
		}
	}

	if calls := r.calls(t, token); len(calls) != 0 {
		t.Fatalf("the fake was asked %v; a key that cannot read the reports asks nobody", calls)
	}
}

func TestAKeyThatWildberriesDeniesTheFinanceCategoryIsARefusalWithoutAStop(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	r.control(t, token, http.MethodPost, "/__control/setup", map[string]any{"denied": []string{"finance"}}, nil)

	_, err := r.adapter.RecentMoney(t.Context(), r.connEveryMinute(t, token), synckit.Noon())

	if got := refusalOf(t, err); got.Code != "category_missing" || got.Params["category"] != "finance" || got.StopsJobs || got.State != "" {
		t.Fatalf("the refusal %+v; want «category missing» for «finance», stopping nothing", got)
	}
}

func TestAReportNumberBeyondWhatAFloatKeepsExactlyIsListedAndReadWhole(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	conn := r.connEveryMinute(t, token)
	big := r.report(t, token, map[string]any{"report_id": 9007199254740993, "date_from": "2026-11-16", "date_to": "2026-11-16", "period": "daily"})
	r.reportRow(t, token, big, map[string]any{"penalty": 100})

	if big != 9007199254740993 {
		t.Fatalf("the fake made the report %d", big)
	}

	doc, err := r.adapter.ReadMoney(t.Context(), conn, marketplace.MoneyDocumentRef{Number: "9007199254740993", From: "2026-11-16", To: "2026-11-16"})
	if err != nil || len(doc.Charges) != 1 || doc.Charges[0].Kopecks != 100 {
		t.Fatalf("the report read by its whole number: %+v, %v", doc, err)
	}

	if calls := r.callsTo(t, token, http.MethodPost, "/detailed/9007199254740993"); len(calls) != 1 {
		t.Fatalf("the calls %v", r.calls(t, token))
	}
}
