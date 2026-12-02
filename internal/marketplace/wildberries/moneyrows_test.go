package wildberries_test

import (
	"errors"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	fakewb "github.com/prankyman/wyo/internal/fakes/wildberries"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/wildberries"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// beyond is a charge of a row of the report of the days 2026-11-09 to 2026-11-15 that names the product of the sale of the tests below,
// on the day 2026-11-12, in roubles.
func beyond(kind string, group marketplace.ChargeGroup, kopecks int64) marketplace.MoneyCharge {
	return marketplace.MoneyCharge{
		Kind: kind, Group: group, Kopecks: kopecks, Day: "2026-11-12", Order: "srid-1", Card: "555", Size: "42", Barcode: "4600000000001",
		Article: "ART-7", Currency: "RUB",
	}
}

func TestEachColumnOfARowIsCountedAsTheTableOfThePlanSaysAndTheSaleKeepsItsOwnAmounts(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	conn := r.connEveryMinute(t, token)
	report := r.report(t, token, map[string]any{"date_from": "2026-11-09", "date_to": "2026-11-15"})
	r.reportRow(t, token, report, map[string]any{
		"doc_type_name": "Продажа", "quantity": 1, "srid": "srid-1", "sku": "4600000000001", "nm_id": 555, "vendor_code": "ART-7", "tech_size": "42",
		"sale_date": "2026-11-11T10:00:00+03:00", "row_date": "2026-11-12", "retail_amount": 90000, "for_pay": 70001,
		"vw": 9000, "vw_nds": 1800, "acquiring_fee": 1800, "ppvz_sales_commission": 9000,
		"delivery_service": 8000, "rebill_logistic_cost": 300, "paid_storage": 1234, "paid_acceptance": 400, "penalty": 15000, "deduction": 5,
		"cashback_amount": 70, "cashback_commission_change": 20, "additional_payment": 250, "cashback_discount": 19,
	})

	doc, err := r.adapter.ReadMoney(t.Context(), conn, docRef(report, "2026-11-09", "2026-11-15"))
	if err != nil {
		t.Fatalf("ReadMoney: %v", err)
	}

	wantSale := marketplace.MoneySale{
		Sale: marketplace.Sale{
			Number: "srid/srid-1", Kind: marketplace.SaleSold, Order: "srid-1", Card: "555", Size: "42", Barcode: "4600000000001", Article: "ART-7",
			Units: 1, At: time.Date(2026, 11, 11, 7, 0, 0, 0, time.UTC), Revenue: count(90000), Payout: count(70001), Currency: "RUB",
			// Inside the payout already: Wildberries' own commission, its VAT and the payment services.
			Charges: []marketplace.Amount{
				{Kind: "vw", Kopecks: 9000, Group: marketplace.GroupCommission},
				{Kind: "vwNds", Kopecks: 1800, Group: marketplace.GroupCommission},
				{Kind: "acquiringFee", Kopecks: 1800, Group: marketplace.GroupCommission},
			},
			// Shown in the sale's details and counted nowhere.
			Shown: []marketplace.Amount{{Kind: "ppvzSalesCommission", Kopecks: 9000}},
		},
		ByOrder: true,
	}

	if len(doc.Sales) != 1 || !reflect.DeepEqual(doc.Sales[0], wantSale) {
		t.Fatalf("the sale\n got  %+v\n want %+v", doc.Sales, wantSale)
	}

	// Beyond the payout, each non-zero column of the row: what Wildberries keeps is positive, what it adds is below nothing.
	wantCharges := []marketplace.MoneyCharge{
		beyond("deliveryService", marketplace.GroupDelivery, 8000),
		beyond("rebillLogisticCost", marketplace.GroupDelivery, 300),
		beyond("paidStorage", marketplace.GroupStorage, 1234),
		beyond("paidAcceptance", marketplace.GroupAcceptance, 400),
		beyond("penalty", marketplace.GroupFines, 15000),
		beyond("deduction", marketplace.GroupDeductions, 5),
		beyond("cashbackAmount", marketplace.GroupLoyalty, 70),
		beyond("cashbackCommissionChange", marketplace.GroupLoyalty, 20),
		beyond("additionalPayment", marketplace.GroupCommission, -250),
		beyond("cashbackDiscount", marketplace.GroupLoyalty, -19),
	}

	if !reflect.DeepEqual(doc.Charges, wantCharges) {
		t.Fatalf("the charges\n got  %+v\n want %+v", doc.Charges, wantCharges)
	}

	if doc.Number != strconv.FormatInt(report, 10) || doc.From != "2026-11-09" || doc.To != "2026-11-15" {
		t.Fatalf("the document names %+v", doc.MoneyDocumentRef)
	}
}

func TestARowOfAnotherKindOrWithoutAProductIsListedInWildberriesWordsAndCountedNowhere(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	conn := r.connEveryMinute(t, token)
	report := r.report(t, token, map[string]any{"date_from": "2026-11-09", "date_to": "2026-11-15"})

	back := r.reportRow(t, token, report, map[string]any{
		"doc_type_name": "Возврат", "quantity": 1, "srid": "srid-9", "sku": "4600000000009", "nm_id": 9, "for_pay": -50000, "delivery_service": 100,
		"row_date": "2026-11-12",
	})
	noProduct := r.reportRow(t, token, report, map[string]any{"doc_type_name": "Продажа", "quantity": 1, "for_pay": 100, "retail_amount": 200})
	r.reportRow(t, token, report, map[string]any{
		"doc_type_name": "продажа", "quantity": 2, "srid": "srid-3", "sku": "4600000000003", "nm_id": 3, "retail_amount": 100000, "for_pay": 80000,
	})
	noOrder := r.reportRow(t, token, report, map[string]any{
		"doc_type_name": "Продажа", "quantity": 1, "sku": "4600000000004", "nm_id": 4, "retail_amount": 5000, "for_pay": 4000, "vw": 500,
	})
	r.reportRow(t, token, report, map[string]any{"doc_type_name": "Штраф", "penalty": 5000, "row_date": "2026-11-13"})
	r.reportRow(t, token, report, map[string]any{"doc_type_name": "Хранение"})

	doc, err := r.adapter.ReadMoney(t.Context(), conn, docRef(report, "2026-11-09", "2026-11-15"))
	if err != nil {
		t.Fatalf("ReadMoney: %v", err)
	}

	prefix := "report/" + strconv.FormatInt(report, 10) + "/"
	want := []marketplace.MoneySale{
		{
			Sale: marketplace.Sale{
				Number: prefix + strconv.Itoa(back), Kind: marketplace.SaleSold, Order: "srid-9", Card: "9", Barcode: "4600000000009", Units: 1,
				Payout: count(-50000), Currency: "RUB", Waiting: true,
			},
			RowKind: "Возврат",
		},
		{
			Sale: marketplace.Sale{
				Number: prefix + strconv.Itoa(noProduct), Kind: marketplace.SaleSold, Units: 1, Revenue: count(200), Payout: count(100), Currency: "RUB", Waiting: true,
			},
			RowKind: "Продажа",
		},
		{
			// The word of the documented example in any case of letters is the documented kind.
			Sale: marketplace.Sale{
				Number: "srid/srid-3", Kind: marketplace.SaleSold, Order: "srid-3", Card: "3", Barcode: "4600000000003", Units: 2,
				Revenue: count(100000), Payout: count(80000), Currency: "RUB",
			},
			ByOrder: true,
		},
		{
			// A sale without its order cannot be matched by it: it keeps the number made of the report and the row, and is counted.
			Sale: marketplace.Sale{
				Number: prefix + strconv.Itoa(noOrder), Kind: marketplace.SaleSold, Card: "4", Barcode: "4600000000004", Units: 1,
				Revenue: count(5000), Payout: count(4000), Currency: "RUB",
				Charges: []marketplace.Amount{{Kind: "vw", Kopecks: 500, Group: marketplace.GroupCommission}},
			},
		},
	}

	if !reflect.DeepEqual(doc.Sales, want) {
		t.Fatalf("the sales\n got  %+v\n want %+v", doc.Sales, want)
	}

	// The charges of a row are counted on whatever row they stand: the delivery of the return, the fine of the row of its own.
	wantCharges := []marketplace.MoneyCharge{
		{Kind: "deliveryService", Group: marketplace.GroupDelivery, Kopecks: 100, Day: "2026-11-12", Order: "srid-9", Card: "9", Barcode: "4600000000009", Currency: "RUB"},
		{Kind: "penalty", Group: marketplace.GroupFines, Kopecks: 5000, Day: "2026-11-13", Currency: "RUB"},
	}

	if !reflect.DeepEqual(doc.Charges, wantCharges) {
		t.Fatalf("the charges\n got  %+v\n want %+v", doc.Charges, wantCharges)
	}
}

func TestAReportIsReadPageByPageUntilAShortPageOrNoData(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		rows  int
		pages int // the requests made, the last of which meets the end
	}{
		{name: "a short last page", rows: 5, pages: 3},
		{name: "a last page as long as the page, then no data", rows: 4, pages: 3},
		{name: "a report of one short page", rows: 1, pages: 1},
		{name: "a report without rows", rows: 0, pages: 1},
	}

	r := newRigWith(t, func(o *fakewb.Options) { o.ReportRowsPage = 2 })
	r.adapter = wildberries.New(wildberries.Options{TestBase: r.kit.URL, ReportRowsPage: 2})

	for _, tc := range cases {
		// A token of its own for each case: the fake keeps a state for each token.
		token := r.token(t)
		conn := r.connEveryMinute(t, token)
		report := r.report(t, token, map[string]any{"date_from": "2026-11-09", "date_to": "2026-11-15"})

		rrd := make([]int, tc.rows)
		for i := range rrd {
			rrd[i] = r.reportRow(t, token, report, map[string]any{"penalty": 100 + i})
		}

		doc, err := r.adapter.ReadMoney(t.Context(), conn, docRef(report, "2026-11-09", "2026-11-15"))
		if err != nil || len(doc.Charges) != tc.rows {
			t.Errorf("%s: ReadMoney = %d charges, %v; want %d", tc.name, len(doc.Charges), err, tc.rows)

			continue
		}

		for i, c := range doc.Charges {
			if c.Kopecks != int64(100+i) {
				t.Errorf("%s: the charge %d is %d kopecks: the rows come in the order of the report", tc.name, i, c.Kopecks)
			}
		}

		// The first request names rrdId 0, each next one the rrdId of the last row of the page before; two rows are asked at a time.
		wantAfter := []float64{0}
		for i := 1; i < tc.pages; i++ {
			wantAfter = append(wantAfter, float64(rrd[2*i-1]))
		}

		var after []float64

		for _, body := range r.moneyBodies(t, token, "/detailed/"+strconv.FormatInt(report, 10)) {
			rrdID, _ := body["rrdId"].(float64)
			after = append(after, rrdID)

			if body["limit"] != float64(2) {
				t.Errorf("%s: a request asks %v rows, want the page of 2", tc.name, body["limit"])
			}
		}

		if !slices.Equal(after, wantAfter) {
			t.Errorf("%s: the rrdId of each request %v, want %v", tc.name, after, wantAfter)
		}
	}
}

// answers is a handler that answers the list and the details of a report as the test last set: each answer is written as the
// status, a space and the body. The details come one answer at a time, the last one again and again.
type answers struct {
	mu      sync.Mutex
	list    string
	details []string
	asked   int
}

// use sets the answers of the next reading; the count of the details asked starts again from 0.
func (a *answers) use(list string, details ...string) *answers {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.list, a.details, a.asked = list, details, 0

	return a
}

// detailsAsked is how many requests of the details the handler has answered since the last use.
func (a *answers) detailsAsked() int {
	a.mu.Lock()
	defer a.mu.Unlock()

	return a.asked
}

func (a *answers) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	answer := a.list

	if strings.Contains(r.URL.Path, "/detailed/") {
		answer = a.details[min(a.asked, len(a.details)-1)]
		a.asked++
	}

	a.mu.Unlock()

	status, body, _ := strings.Cut(answer, " ")
	code, _ := strconv.Atoi(status)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, _ = w.Write([]byte(body))
}

// readReport reads the report 1 of the days 2026-11-09 to 2026-11-15; recent lists the reports of the last five weeks.
func readReport(t *testing.T, r *rig) (marketplace.MoneyDocument, error) {
	t.Helper()

	return r.adapter.ReadMoney(t.Context(), r.connEveryMinute(t, "a-token"), docRef(1, "2026-11-09", "2026-11-15"))
}

func recent(t *testing.T, r *rig) ([]marketplace.MoneyDocumentRef, error) {
	t.Helper()

	return r.adapter.RecentMoney(t.Context(), r.connEveryMinute(t, "a-token"), synckit.Noon())
}

func TestTheDayOfARowFallsBackToTheDayOfTheSaleAndThenToTheLastDayOfTheReport(t *testing.T) {
	t.Parallel()

	r := newStubRig(t, (&answers{}).use("200 []", `200 [
		{"rrdId":1,"rrDate":"2026-11-12","penalty":"5.00"},
		{"rrdId":2,"saleDt":"2026-11-10T21:30:00Z","penalty":"6"},
		{"rrdId":3,"penalty":"7.5","saleDt":"0001-01-01T00:00:00Z"}
	]`))

	doc, err := readReport(t, r)
	if err != nil || len(doc.Charges) != 3 {
		t.Fatalf("ReadMoney = %+v, %v", doc, err)
	}

	// 21:30 UTC is the half past midnight of the next day in Moscow, where Wildberries' days are counted.
	days := []string{doc.Charges[0].Day, doc.Charges[1].Day, doc.Charges[2].Day}
	if !slices.Equal(days, []string{"2026-11-12", "2026-11-11", "2026-11-15"}) {
		t.Fatalf("the days %v", days)
	}

	if doc.Charges[2].Kopecks != 750 || doc.Charges[0].Kopecks != 500 {
		t.Fatalf("the amounts %+v", doc.Charges)
	}
}

func TestAnAmountThatCannotBeReadExactlyIsAnErrorAndAnEmptyOrZeroOneIsNothing(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		row     string
		wantErr bool
		want    int // the charges
	}{
		{name: "a comma for the decimal point", row: `{"rrdId":1,"deliveryService":"1,5"}`, wantErr: true},
		{name: "three decimal places", row: `{"rrdId":1,"penalty":"1.234"}`, wantErr: true},
		{name: "a word", row: `{"rrdId":1,"deduction":"n/a"}`, wantErr: true},
		{name: "a payout that is a word", row: `{"rrdId":1,"docTypeName":"Продажа","quantity":1,"nmId":5,"forPay":"abc"}`, wantErr: true},
		{name: "a revenue that is a word", row: `{"rrdId":1,"docTypeName":"Продажа","quantity":1,"nmId":5,"retailAmount":"abc"}`, wantErr: true},
		{name: "a commission that is a word", row: `{"rrdId":1,"docTypeName":"Продажа","quantity":1,"nmId":5,"vw":"abc"}`, wantErr: true},
		{name: "empty and zero amounts", row: `{"rrdId":1,"deliveryService":"","penalty":"0","deduction":"0.00","paidStorage":"-0"}`},
		{name: "amounts that are not written", row: `{"rrdId":1}`},
		{name: "an amount with a sign", row: `{"rrdId":1,"penalty":"-3.2"}`, want: 1},
	}

	served := &answers{}
	r := newStubRig(t, served)

	for _, tc := range cases {
		doc, err := readReport(t, r.useAnswers(served, "200 []", "200 ["+tc.row+"]"))

		switch {
		case tc.wantErr && (err == nil || len(doc.Charges) != 0 || len(doc.Sales) != 0):
			t.Errorf("%s: %+v, %v; want an error and nothing of the row", tc.name, doc, err)
		case !tc.wantErr && (err != nil || len(doc.Charges) != tc.want):
			t.Errorf("%s: %+v, %v; want %d charges", tc.name, doc, err, tc.want)
		}
	}
}

// useAnswers sets what the stub of the rig answers next and gives the rig.
func (r *rig) useAnswers(served *answers, list string, details ...string) *rig {
	served.use(list, details...)

	return r
}

func TestAReportThatDoesNotAdvanceOrNeverEndsIsAnError(t *testing.T) {
	t.Parallel()

	t.Run("a page whose last row is not after the one asked from", func(t *testing.T) {
		t.Parallel()

		served := (&answers{}).use("200 []", `200 [{"rrdId":5,"penalty":"1"}]`)
		r := newStubRig(t, served)
		r.adapter = wildberries.New(wildberries.Options{TestBase: r.kit.URL, ReportRowsPage: 1})

		doc, err := readReport(t, r)
		if err == nil || len(doc.Charges) != 0 || served.detailsAsked() != 2 {
			t.Fatalf("%+v, %v after %d requests; want an error at the second page, which repeats the first", doc, err, served.detailsAsked())
		}
	})

	t.Run("a report with no end", func(t *testing.T) {
		t.Parallel()

		// Every request is answered with a full page of one row whose rrdId is one more than the one before: the stub counts, as a
		// report that never ends would.
		var next atomic.Int64

		handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			if strings.Contains(req.URL.Path, "/detailed/") {
				_, _ = w.Write([]byte(`[{"rrdId":` + strconv.FormatInt(next.Add(1), 10) + `,"penalty":"1"}]`))
			}
		})

		r := newStubRig(t, handler)
		r.adapter = wildberries.New(wildberries.Options{TestBase: r.kit.URL, ReportRowsPage: 1})

		_, err := readReport(t, r)

		// 100 pages of 100 000 rows are ten million rows, more than a report of a week of any seller holds.
		if err == nil || next.Load() != 100 {
			t.Fatalf("%v after %d requests; want an error after the 100th page", err, next.Load())
		}
	})
}

func TestTheRefusalsOfTheFinanceMethodsKeepWildberriesWordsAndStopOnlyAKeyNotTaken(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		status int
		body   string
		want   marketplace.Refusal
	}{
		{
			name: "a request that is not valid", status: http.StatusBadRequest, body: `{"title":"Bad Request","detail":"documents count must be less than or equal to 50"}`,
			want: marketplace.Refusal{
				Code: "request_refused", Status: 400,
				Params: map[string]any{"status": 400, "text": "documents count must be less than or equal to 50"},
			},
		},
		{
			name: "a token that has ended", status: http.StatusUnauthorized, body: `{"title":"Unauthorized","detail":"token expired","status":401}`,
			want: marketplace.Refusal{Code: "key_expired", Field: "key.token", Status: 401, State: marketplace.AccountKeyExpired, StopsJobs: true},
		},
		{
			name: "a token without the category", status: http.StatusForbidden, body: `{"title":"Forbidden","detail":"scope is not allowed for this resource","status":403}`,
			want: marketplace.Refusal{Code: "category_missing", Field: "key.token", Status: 403, Params: map[string]any{"category": "finance"}},
		},
		{
			name: "a report that is not there", status: http.StatusNotFound, body: `{"title":"Not Found","detail":"report not found"}`,
			want: marketplace.Refusal{Code: "request_refused", Status: 404, Params: map[string]any{"status": 404, "text": "report not found"}},
		},
	}

	served := &answers{}
	r := newStubRig(t, served)

	for _, tc := range cases {
		answer := strconv.Itoa(tc.status) + " " + tc.body
		served.use(answer, answer)

		_, listErr := recent(t, r)
		_, readErr := readReport(t, r)

		for name, err := range map[string]error{"the list": listErr, "the details": readErr} {
			if got := refusalOf(t, err); !reflect.DeepEqual(*got, tc.want) {
				t.Errorf("%s, %s: the refusal\n got  %+v\n want %+v", tc.name, name, *got, tc.want)
			}
		}
	}
}

func TestABrokenAnswerOrANumberThatIsNoNumberIsAnErrorAndNoMoney(t *testing.T) {
	t.Parallel()

	served := &answers{}
	r := newStubRig(t, served)

	for name, body := range map[string]string{"cut short": `[{"reportId":`, "an object": `{"reportId":1}`, "not JSON": "Bad Gateway"} {
		served.use("200 "+body, "200 "+body)

		refs, err := recent(t, r)
		if err == nil || len(refs) != 0 {
			t.Errorf("the list, %s: %+v, %v; want an error and no report", name, refs, err)
		}

		doc, err := readReport(t, r)
		if err == nil || len(doc.Charges) != 0 || len(doc.Sales) != 0 {
			t.Errorf("the details, %s: %+v, %v; want an error and no money", name, doc, err)
		}
	}

	served.use("200 []", "200 []")

	_, err := r.adapter.ReadMoney(t.Context(), r.connEveryMinute(t, "a-token"), marketplace.MoneyDocumentRef{Number: "week-46", From: "2026-11-09", To: "2026-11-15"})
	if err == nil || served.detailsAsked() != 0 {
		t.Fatalf("a number that is no number: %v after %d requests; want an error before any request", err, served.detailsAsked())
	}

	var refusal *marketplace.Refusal
	if errors.As(err, &refusal) {
		t.Fatalf("a number that is no number is the wyo server's own error, not a refusal of Wildberries: %+v", refusal)
	}
}

func TestAControlTotalThatCannotBeReadExactlyOrIsNotGivenIsNoControl(t *testing.T) {
	t.Parallel()

	r := newStubRig(t, (&answers{}).use(`200 [
		{"reportId":11,"dateFrom":"2026-11-09","dateTo":"2026-11-15","createDate":"2026-11-16","bankPaymentSum":"12,5"},
		{"reportId":12,"dateFrom":"2026-11-02","dateTo":"2026-11-08","createDate":"2026-11-09","bankPaymentSum":"-30.5"},
		{"reportId":13,"dateFrom":"2026-10-26","dateTo":"2026-11-01","createDate":"2026-11-02"}
	]`))

	refs, err := recent(t, r)
	if err != nil || len(refs) != 3 {
		t.Fatalf("RecentMoney = %+v, %v", refs, err)
	}

	if refs[0].Control != nil || refs[2].Control != nil || refs[1].Control == nil || *refs[1].Control != -3050 {
		t.Fatalf("the control totals %v %v %v; want none for a total that cannot be read exactly or that is not given", refs[0].Control, refs[1].Control, refs[2].Control)
	}

	// The newest first is for the history only: the recent reports come as Wildberries lists them.
	if refs[0].Number != "11" || refs[1].Number != "12" || refs[2].Number != "13" {
		t.Fatalf("the order %+v", refs)
	}
}

func TestARowInAnotherCurrencyKeepsTheCurrencyItNames(t *testing.T) {
	t.Parallel()

	r := newStubRig(t, (&answers{}).use("200 []", `200 [{"rrdId":1,"rrDate":"2026-11-12","currency":"KZT","penalty":"10"},{"rrdId":2,"rrDate":"2026-11-12","currency":"RUB","penalty":"20"}]`))

	doc, err := readReport(t, r)
	if err != nil || len(doc.Charges) != 2 || doc.Charges[0].Currency != "KZT" || doc.Charges[1].Currency != "RUB" {
		t.Fatalf("ReadMoney = %+v, %v; want the first charge in the currency its row names and the second in roubles", doc, err)
	}
}

func TestARefusedHistoryIsTheMarketplacesRefusal(t *testing.T) {
	t.Parallel()

	r := newStubRig(t, (&answers{}).use(`401 {"title":"Unauthorized","detail":"unauthorized","status":401}`))

	refs, err := r.adapter.MoneyHistory(t.Context(), r.connEveryMinute(t, "a-token"), synckit.Noon().AddDate(-1, 0, 0), synckit.Noon())
	if got := refusalOf(t, err); got.Code != "key_refused" || !got.StopsJobs || len(refs) != 0 {
		t.Fatalf("%+v, %+v; want «key refused» and no report", got, refs)
	}
}
