package yandex_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
	"github.com/prankyman/wyo/internal/journal"
	"github.com/prankyman/wyo/internal/marketplace"
)

// The fake's clock stands at 2026-11-18 12:00 Moscow time, so the last 40 days are the days from 2026-10-10 to 2026-11-18.
const (
	today        = "2026-11-18"
	recentNumber = "2026-10-10..2026-11-18"
)

func (r *rig) settle(t *testing.T, key marketplace.Key, order string) {
	t.Helper()

	r.control(t, key, "/__control/money/settle", map[string]any{"order_id": orderID(t, order)})
}

func (r *rig) plan(t *testing.T, key marketplace.Key, plan map[string]any) {
	t.Helper()

	r.control(t, key, "/__control/money/report", plan)
}

// recent lists the recent documents and demands exactly one.
func (r *rig) recent(t *testing.T, conn marketplace.Conn) marketplace.MoneyDocumentRef {
	t.Helper()

	refs, err := r.adapter.RecentMoney(t.Context(), conn, r.kit.Clock.Now())
	if err != nil || len(refs) != 1 {
		t.Fatalf("RecentMoney = %+v, %v; want one document", refs, err)
	}

	return refs[0]
}

func refusalOfMoney(t *testing.T, err error, code string) *marketplace.Refusal {
	t.Helper()

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != code {
		t.Fatalf("the error is %v, want the refusal %s", err, code)
	}

	return refusal
}

func TestTheRecentDocumentIsOneReportOfTheLast40DaysAndTheKeyWithoutTheFinanceLevelListsNone(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)

	ref := r.recent(t, r.conn(t, key))
	if want := (marketplace.MoneyDocumentRef{Number: recentNumber, From: "2026-10-10", To: today}); !reflect.DeepEqual(ref, want) {
		t.Fatalf("the recent document is %+v, want %+v: read again whenever listed, no control total", ref, want)
	}

	refs, err := r.adapter.RecentMoney(t.Context(), r.conn(t, key, "finance"), r.kit.Clock.Now())
	if err != nil || len(refs) != 0 {
		t.Fatalf("a key without the level lists %+v, %v; want nothing and no error", refs, err)
	}

	history, err := r.adapter.MoneyHistory(t.Context(), r.conn(t, key, "finance"), r.kit.Clock.Now().AddDate(-1, 0, 0), r.kit.Clock.Now())
	if err != nil || len(history) != 0 {
		t.Fatalf("a key without the level lists a history %+v, %v; want nothing and no error", history, err)
	}

	if _, err := r.adapter.ReadMoney(t.Context(), r.conn(t, key, "finance"), ref); err == nil {
		t.Fatal("a document was read with a key that lacks the level")
	} else if refusal := refusalOfMoney(t, err, "access_level_missing"); refusal.Params["level"] != "Просмотр финансовой информации и отчётности" {
		t.Fatalf("the refusal names the level %v", refusal.Params["level"])
	}
}

func TestTheHistoryGoesBackInSpansOf90DaysAndTheNewestEndsAtTheLast90DaysWithoutTheSubscription(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	conn := r.conn(t, r.key(t))
	now := r.kit.Clock.Now()

	cases := []struct {
		name     string
		from, to time.Time
		want     []string
	}{
		{
			name: "a year back from now",
			from: now.AddDate(0, 0, -365), to: now,
			want: []string{"2026-08-21..2026-11-18", "2026-05-23..2026-08-20", "2026-02-22..2026-05-22", "2025-11-24..2026-02-21", "2025-11-18..2025-11-23"},
		},
		{
			name: "a window wholly older than 90 days",
			from: time.Date(2025, 1, 1, 12, 0, 0, 0, now.Location()), to: time.Date(2025, 4, 1, 0, 0, 0, 0, now.Location()),
			want: []string{"2025-01-01..2025-03-31"},
		},
		{
			name: "a window inside the last 90 days",
			from: time.Date(2026, 9, 1, 0, 0, 0, 0, now.Location()), to: time.Date(2026, 10, 1, 0, 0, 0, 0, now.Location()),
			want: []string{"2026-09-01..2026-09-30"},
		},
		{name: "a window of no days", from: now, to: now, want: nil},
		{name: "a window that ends before it begins", from: now, to: now.Add(-48 * time.Hour), want: nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			refs, err := r.adapter.MoneyHistory(t.Context(), conn, tc.from, tc.to)
			if err != nil {
				t.Fatalf("MoneyHistory: %v", err)
			}

			var got []string

			for _, ref := range refs {
				got = append(got, ref.Number)

				if ref.Number != ref.From+".."+ref.To || ref.Version != "" || ref.Control != nil {
					t.Errorf("the document %+v: its number is its span, it is read again whenever listed and has no control total", ref)
				}
			}

			if !slices.Equal(got, tc.want) {
				t.Fatalf("the history is %v, want %v", got, tc.want)
			}
		})
	}
}

func TestADocumentHoldsTheSaleAndEveryChargeOfTheReportBySheet(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	conn := r.conn(t, key)
	order := r.sold(t, key)
	r.settle(t, key, order)

	doc, err := r.adapter.ReadMoney(t.Context(), conn, r.recent(t, conn))
	if err != nil {
		t.Fatalf("ReadMoney: %v", err)
	}

	revenue := int64(165000)

	want := marketplace.MoneySale{Sale: marketplace.Sale{
		Number: order + "/SHIRT", Kind: marketplace.SaleSold, Order: order, Product: "SHIRT", Article: "SHIRT", Units: 2,
		Revenue: &revenue, PayoutWorkedOut: true, Currency: marketplace.Rouble,
	}}

	if len(doc.Sales) != 1 || !reflect.DeepEqual(doc.Sales[0], want) {
		t.Fatalf("the sales are %+v, want one: %+v (no payout: the wyo server works it out from the order's charges)", doc.Sales, want)
	}

	product := func(kind string, group marketplace.ChargeGroup, kopecks int64) marketplace.MoneyCharge {
		return marketplace.MoneyCharge{
			Kind: kind, Group: group, Kopecks: kopecks, Day: today, Order: order, Product: "SHIRT", Article: "SHIRT", Currency: marketplace.Rouble,
		}
	}

	wantCharges := []marketplace.MoneyCharge{
		{Kind: "business_subscription", Group: marketplace.GroupOther, Kopecks: 99000, Day: today, Currency: marketplace.Rouble},
		product("delivery", marketplace.GroupDelivery, 5000),
		product("placement", marketplace.GroupCommission, 15025),
	}

	if !reflect.DeepEqual(doc.Charges, wantCharges) {
		t.Fatalf("the charges are %+v, want %+v", doc.Charges, wantCharges)
	}

	if !reflect.DeepEqual(doc.MoneyDocumentRef, r.recent(t, conn)) {
		t.Fatalf("the document's own number and span are %+v", doc.MoneyDocumentRef)
	}
}

func TestACorrectedReportIsReadAgainWithTheOneMoreChargeOfTheProduct(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	conn := r.conn(t, key)
	order := r.sold(t, key)
	r.settle(t, key, order)

	before, err := r.adapter.ReadMoney(t.Context(), conn, r.recent(t, conn))
	if err != nil {
		t.Fatalf("ReadMoney: %v", err)
	}

	r.control(t, key, "/__control/money/correct", map[string]any{"order_id": orderID(t, order)})

	after, err := r.adapter.ReadMoney(t.Context(), conn, r.recent(t, conn))
	if err != nil || len(after.Charges) != len(before.Charges)+1 {
		t.Fatalf("the corrected document holds %d charges (%v), want %d", len(after.Charges), err, len(before.Charges)+1)
	}

	i := slices.IndexFunc(after.Charges, func(c marketplace.MoneyCharge) bool { return c.Kind == "paid_storage_after_01-09-26" })
	if i < 0 {
		t.Fatalf("no storage charge in %+v", after.Charges)
	}

	want := marketplace.MoneyCharge{
		Kind: "paid_storage_after_01-09-26", Group: marketplace.GroupStorage, Kopecks: 1230, Day: today, Product: "SHIRT", Article: "SHIRT",
		Currency: marketplace.Rouble,
	}
	if after.Charges[i] != want {
		t.Fatalf("the storage charge is %+v, want %+v: a product's, with no order", after.Charges[i], want)
	}
}

func TestTheReportIsAskedForTheBusinessAndItsDaysAndTheAdapterWaitsAsTheReportSaysItTakes(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	conn := r.conn(t, key)

	r.plan(t, key, map[string]any{"processing": 2})

	if _, err := r.adapter.ReadMoney(t.Context(), conn, r.recent(t, conn)); err != nil {
		t.Fatalf("ReadMoney: %v", err)
	}

	calls := r.callsTo(t, key, "/generate")
	if len(calls) != 1 || !strings.Contains(string(calls[0].Body), `"businessId":7001`) ||
		!strings.Contains(string(calls[0].Body), `"dateFrom":"2026-10-10"`) || !strings.Contains(string(calls[0].Body), `"dateTo":"2026-11-18"`) ||
		!strings.Contains(calls[0].Query, "format=JSON") {
		t.Fatalf("the report was asked for by %+v, want the cabinet 7001, the two days and the format JSON", calls)
	}

	// The fake says it takes 5 000 ms: the adapter waits that before each look, and looks until the report is done.
	if want := []time.Duration{5 * time.Second, 5 * time.Second, 5 * time.Second}; !slices.Equal(r.waited(), want) {
		t.Fatalf("the waits are %v, want %v", r.waited(), want)
	}

	if got := r.callsTo(t, key, "/info/report-1"); len(got) != 3 {
		t.Fatalf("the report was looked at %d times, want 3 (twice PROCESSING, then DONE)", len(got))
	}
}

func TestAReportThatEndsWithoutAFileIsAnEmptyDocumentOrARefusal(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		plan    map[string]any
		refusal string
	}{
		{name: "no data for the days", plan: map[string]any{"outcome": "no_data"}},
		{name: "failed", plan: map[string]any{"outcome": "failed"}, refusal: "report_failed"},
		{name: "too large", plan: map[string]any{"outcome": "too_large"}, refusal: "report_too_large"},
		{name: "never ready", plan: map[string]any{"processing": 1000}, refusal: "report_not_ready"},
		{name: "not a ZIP file", plan: map[string]any{"file": "not_a_zip"}, refusal: "report_unreadable"},
		{name: "an amount that is none", plan: map[string]any{"file": "bad_amount"}, refusal: "report_unreadable"},
		{name: "a link the file is not at", plan: map[string]any{"file": "gone"}, refusal: "report_file_unavailable"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newRig(t)
			key := r.key(t)
			conn := r.conn(t, key)
			order := r.sold(t, key)
			r.settle(t, key, order)
			r.plan(t, key, tc.plan)

			ref := r.recent(t, conn)
			doc, err := r.adapter.ReadMoney(t.Context(), conn, ref)

			if tc.refusal == "" {
				if err != nil || len(doc.Sales) != 0 || len(doc.Charges) != 0 || !reflect.DeepEqual(doc.MoneyDocumentRef, ref) {
					t.Fatalf("a report with no data is %+v, %v; want an empty document of the same span", doc, err)
				}

				return
			}

			refusal := refusalOfMoney(t, err, tc.refusal)

			if refusal.State != "" || refusal.StopsJobs {
				t.Errorf("the refusal %+v changes the account's state; a report that cannot be read stops nothing", refusal)
			}
		})
	}
}

func TestAReportOfDaysTheCabinetMayNotAskForIsRefusedAsTooOldInYandexMarketsWords(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	conn := r.conn(t, key)

	var old struct {
		Earliest string `json:"earliest"`
	}

	if err := r.ctl(key).Do(t.Context(), http.MethodPost, "/__control/money/old", map[string]any{}, &old); err != nil || old.Earliest != "2026-08-20" {
		t.Fatalf("the cabinet's first day is %q, %v", old.Earliest, err)
	}

	refs, err := r.adapter.MoneyHistory(t.Context(), conn, r.kit.Clock.Now().AddDate(0, 0, -365), r.kit.Clock.Now())
	if err != nil || len(refs) != 5 {
		t.Fatalf("MoneyHistory = %+v, %v", refs, err)
	}

	if _, err := r.adapter.ReadMoney(t.Context(), conn, refs[0]); err != nil {
		t.Fatalf("the newest span, which begins at the first day the cabinet may ask for, was refused: %v", err)
	}

	_, err = r.adapter.ReadMoney(t.Context(), conn, refs[1])

	refusal := refusalOfMoney(t, err, marketplace.MoneyTooOld)
	if text, _ := refusal.Params["text"].(string); !strings.Contains(text, "Without subscription, you cannot request data older than 90 days") {
		t.Fatalf("the refusal's words are %q, want Яндекс Маркет's own", text)
	}

	if refusal.State != "" || refusal.StopsJobs {
		t.Errorf("the refusal %+v changes the account's state", refusal)
	}
}

func TestAKeyWithoutTheFinanceLevelIsRefusedWhenAReportIsAskedAnyway(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, scopes("INVENTORY_AND_ORDER_PROCESSING"))
	conn := r.conn(t, key)

	_, err := r.adapter.ReadMoney(t.Context(), conn, marketplace.MoneyDocumentRef{Number: recentNumber, From: "2026-10-10", To: today})

	refusal := refusalOfMoney(t, err, "access_level_missing")
	if refusal.Params["level"] != "Просмотр финансовой информации и отчётности" || refusal.State != "" || refusal.StopsJobs {
		t.Fatalf("the refusal %+v: it names the level and stops nothing else", refusal)
	}
}

// TestAReportFileOnAHostOutsideTheListIsRefusedBeforeAnythingLeavesAndTheRefusalNamesItsHost: Яндекс Маркет's documents name no host
// for the file (YSM, «Not documented» 1), so a link on any host but the API's is not fetched. The refusal carries the host and none
// of the link; the fake saw no request for a file. That the journal names the host is not here: nothing leaves, so the caller
// writes no row (see the report of Plan 11's Яндекс Маркет part).
// TestAReportFileOnAHostOutsideTheListIsRefusedAndItsHostJournaled is rule R3's test of the plan's section G: a link on another
// host than the Partner API's is refused before anything leaves, the refusal names its host, and the journal holds one refused
// row that names the host alone — never the link's path or its signature.
func TestAReportFileOnAHostOutsideTheListIsRefusedAndItsHostJournaled(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	conn := r.conn(t, key)
	r.settle(t, key, r.sold(t, key))
	r.plan(t, key, map[string]any{"foreign_host": "files.example.com"})

	_, err := r.adapter.ReadMoney(t.Context(), conn, r.recent(t, conn))

	refusal := refusalOfMoney(t, err, "report_host_refused")
	if refusal.Params["host"] != "files.example.com" || strings.Contains(fmt.Sprint(refusal.Params), "signature") || strings.Contains(refusal.Error(), "signature") {
		t.Fatalf("the refusal %+v names the host and no part of the link", refusal)
	}

	if files := r.fetched(t, key); len(files) != 0 {
		t.Fatalf("the fake was asked for files %v, want none", files)
	}

	refused := 0

	for _, row := range r.kit.Rows(t) {
		if strings.Contains(row.Path+row.ErrorText, "signature") {
			t.Fatalf("a journal row holds the link: %+v", row)
		}

		if row.Outcome == journal.Refused {
			refused++

			if row.Path != "{label file}" || row.ErrorCode != "host_not_declared" || !strings.Contains(row.ErrorText, "files.example.com") {
				t.Fatalf("the refused row %+v names the host alone", row)
			}
		}
	}

	if refused != 1 {
		t.Fatalf("%d refused rows in the journal, want the one of the file link", refused)
	}
}

// fetched lists the files the fake was asked for, and whether any request carried a key.
func (r *rig) fetched(t *testing.T, key marketplace.Key) []string {
	t.Helper()

	var got struct {
		Files []struct {
			Path    string `json:"path"`
			WithKey bool   `json:"with_key"`
		} `json:"files"`
	}

	if err := fakekit.NewControl(r.kit.URL, key["api_key"], r.kit.HTTP).Do(t.Context(), http.MethodGet, "/__control/report-files", nil, &got); err != nil {
		t.Fatalf("report-files: %v", err)
	}

	var paths []string

	for _, f := range got.Files {
		if f.WithKey {
			t.Errorf("the file %s was asked for with a key", f.Path)
		}

		paths = append(paths, f.Path)
	}

	return paths
}

func TestTheFileIsFetchedOnceWithoutTheKeyAndNeitherItsLinkNorItsSignatureReachesAnyRecord(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	conn := r.conn(t, key)
	r.settle(t, key, r.sold(t, key))

	if _, err := r.adapter.ReadMoney(t.Context(), conn, r.recent(t, conn)); err != nil {
		t.Fatalf("ReadMoney: %v", err)
	}

	if files := r.fetched(t, key); len(files) != 1 || !strings.HasPrefix(files[0], "/report-files/report-1-") {
		t.Fatalf("the files fetched: %v, want the one of the report", files)
	}

	rows := r.kit.Rows(t)

	var fileRows int

	for _, row := range rows {
		if row.Path == "{label file}" {
			fileRows++
		}

		if strings.Contains(row.Path+row.ErrorText+row.ErrorCode, "signature") || strings.Contains(row.Path+row.ErrorText, "report-files") {
			t.Fatalf("a journal row names the link: %+v", row)
		}
	}

	if fileRows != 1 {
		t.Fatalf("%d journal rows of the file, want 1", fileRows)
	}

	if strings.Contains(r.kit.Logs.String(), "signature") || strings.Contains(r.kit.Logs.String(), key["api_key"]) {
		t.Fatalf("the link or the key reached a log: %q", r.kit.Logs.String())
	}
}

// A look at the report that fails ends the reading with its cause and keeps nothing: Яндекс Маркет refusing the look for the
// key's levels, its server failing every repeat, or the reading stopped before it began.
func TestALookAtTheReportThatFailsEndsTheReadingWithItsCause(t *testing.T) {
	t.Parallel()

	refused := `{"status":"ERROR","errors":[{"code":"FORBIDDEN","message":"Access denied: token scopes do not allow this"}]}`

	cases := []struct {
		name  string
		fault *fakekit.Fault
		stop  bool
		want  func(error) bool
	}{
		{
			name:  "the look refused for the key's levels",
			fault: &fakekit.Fault{Kind: fakekit.FaultRefuse, Status: http.StatusForbidden, PathPrefix: "/v2/reports/info/", Body: refused},
			want: func(err error) bool {
				var refusal *marketplace.Refusal

				return errors.As(err, &refusal) && refusal.Code == "access_level_missing" && refusal.Status == http.StatusForbidden
			},
		},
		{
			name:  "the server fails every repeat of the look",
			fault: &fakekit.Fault{Kind: fakekit.FaultServerError, Count: 10, PathPrefix: "/v2/reports/info/"},
			want: func(err error) bool {
				var callErr *marketplace.CallError

				return errors.As(err, &callErr) && callErr.Outcome == journal.ServerError
			},
		},
		{
			name: "the reading stopped",
			stop: true,
			want: func(err error) bool { return errors.Is(err, context.Canceled) },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newRig(t)
			key := r.key(t)
			conn := r.conn(t, key)
			r.settle(t, key, r.sold(t, key))
			ref := r.recent(t, conn)

			if tc.fault != nil {
				if err := fakekit.NewControl(r.kit.URL, key["api_key"], r.kit.HTTP).QueueFault(t.Context(), *tc.fault); err != nil {
					t.Fatalf("fault: %v", err)
				}
			}

			ctx := t.Context()
			if tc.stop {
				stopped, cancel := context.WithCancel(ctx)
				cancel()

				ctx = stopped
			}

			doc, err := r.adapter.ReadMoney(ctx, conn, ref)
			if !tc.want(err) || len(doc.Sales) != 0 || len(doc.Charges) != 0 {
				t.Fatalf("the reading gave %+v, %v", doc, err)
			}
		})
	}
}
