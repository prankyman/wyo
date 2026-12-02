package wildberries_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/fakes/wildberries"
)

// listedReport is a row of the list of realization reports (13-finances.yaml, SalesReportListRes) as the test reads it: the sums as
// the text Wildberries wrote them.
type listedReport struct {
	ReportID                    int64  `json:"reportId"`
	DateFrom                    string `json:"dateFrom"`
	DateTo                      string `json:"dateTo"`
	CreateDate                  string `json:"createDate"`
	Currency                    string `json:"currency"`
	ReportType                  int    `json:"reportType"`
	RetailAmountSum             string `json:"retailAmountSum"`
	ForPaySum                   string `json:"forPaySum"`
	DeliveryServiceSum          string `json:"deliveryServiceSum"`
	PaidStorageSum              string `json:"paidStorageSum"`
	PaidAcceptanceSum           string `json:"paidAcceptanceSum"`
	DeductionSum                string `json:"deductionSum"`
	PenaltySum                  string `json:"penaltySum"`
	AdditionalPaymentSum        string `json:"additionalPaymentSum"`
	CashbackAmountSum           string `json:"cashbackAmountSum"`
	CashbackDiscountSum         string `json:"cashbackDiscountSum"`
	CashbackCommissionChangeSum string `json:"cashbackCommissionChangeSum"`
	BankPaymentSum              string `json:"bankPaymentSum"`
}

// reportLine is a row of a report's details (SalesReportsDetailedRes): the amounts as text, forPay absent when the row leaves it out.
type reportLine struct {
	RrdID                    int     `json:"rrdId"`
	ReportID                 int64   `json:"reportId"`
	DocTypeName              string  `json:"docTypeName"`
	Quantity                 int     `json:"quantity"`
	Srid                     string  `json:"srid"`
	Sku                      string  `json:"sku"`
	NmID                     int     `json:"nmId"`
	VendorCode               string  `json:"vendorCode"`
	TechSize                 string  `json:"techSize"`
	SaleDt                   string  `json:"saleDt"`
	RrDate                   string  `json:"rrDate"`
	Currency                 string  `json:"currency"`
	RetailAmount             string  `json:"retailAmount"`
	ForPay                   *string `json:"forPay"`
	Vw                       string  `json:"vw"`
	VwNds                    string  `json:"vwNds"`
	AcquiringFee             string  `json:"acquiringFee"`
	PpvzSalesCommission      string  `json:"ppvzSalesCommission"`
	DeliveryService          string  `json:"deliveryService"`
	RebillLogisticCost       string  `json:"rebillLogisticCost"`
	PaidStorage              string  `json:"paidStorage"`
	PaidAcceptance           string  `json:"paidAcceptance"`
	Penalty                  string  `json:"penalty"`
	Deduction                string  `json:"deduction"`
	AdditionalPayment        string  `json:"additionalPayment"`
	CashbackAmount           string  `json:"cashbackAmount"`
	CashbackDiscount         string  `json:"cashbackDiscount"`
	CashbackCommissionChange string  `json:"cashbackCommissionChange"`
}

const (
	pathReportList   = "/finance-api.wildberries.ru/api/finance/v1/sales-reports/list"
	pathReportDetail = "/finance-api.wildberries.ru/api/finance/v1/sales-reports/detailed/"
)

// report makes a report of the days at the fake and gives its number.
func (r *rig) report(spec map[string]any) int64 {
	r.t.Helper()

	var out struct {
		ReportID int64 `json:"report_id"`
	}

	r.control(http.MethodPost, "/__control/finance/reports", spec, &out)

	return out.ReportID
}

// reportRow adds a row to a report and gives its number.
func (r *rig) reportRow(report int64, spec map[string]any) int {
	r.t.Helper()

	var out struct {
		RrdID int `json:"rrd_id"`
	}

	r.control(http.MethodPost, fmt.Sprintf("/__control/finance/%d/rows", report), spec, &out)

	return out.RrdID
}

// reportList asks the list and gives its rows.
func (r *rig) reportList(body string) []listedReport {
	r.t.Helper()

	status, _, text := r.raw(http.MethodPost, pathReportList, body)
	if status == http.StatusNoContent {
		return nil
	}

	if status != http.StatusOK {
		r.t.Fatalf("the list answered %d %s", status, text)
	}

	var rows []listedReport
	if err := json.Unmarshal([]byte(text), &rows); err != nil {
		r.t.Fatalf("decode %q: %v", text, err)
	}

	return rows
}

// reportPage asks one page of a report's details; the rows are nil for the 204 that ends the report.
func (r *rig) reportPage(report int64, body string) (int, []reportLine) {
	r.t.Helper()

	status, _, text := r.raw(http.MethodPost, fmt.Sprintf("%s%d", pathReportDetail, report), body)
	if status != http.StatusOK {
		return status, nil
	}

	var rows []reportLine
	if err := json.Unmarshal([]byte(text), &rows); err != nil {
		r.t.Fatalf("decode %q: %v", text, err)
	}

	return status, rows
}

func TestAReportIsListedWithItsSumsAsTextAndItsRowsComePageByPageUntilTheEnd(t *testing.T) {
	t.Parallel()

	r := newRigWith(t, func(o *wildberries.Options) { o.ReportRowsPage = 2 }).oneRequestAMinute()
	id := r.report(map[string]any{"date_from": "2026-11-09", "date_to": "2026-11-15"})
	r.reportRow(id, map[string]any{
		"doc_type_name": "Продажа", "quantity": 1, "srid": "srid-1", "sku": "4600000000001", "nm_id": 555, "vendor_code": "ART-7", "tech_size": "42",
		"retail_amount": 90000, "for_pay": 70001, "vw": 9000, "vw_nds": 1800, "acquiring_fee": 1800, "ppvz_sales_commission": 9000,
		"delivery_service": 8000,
	})
	r.reportRow(id, map[string]any{"penalty": 15000})
	r.reportRow(id, map[string]any{"paid_storage": 1234, "deduction": 5, "additional_payment": -250})

	listed := r.reportList(`{"dateFrom":"2026-11-01","dateTo":"2026-11-30","limit":1000,"offset":0,"period":"weekly"}`)
	if len(listed) != 1 {
		t.Fatalf("one report listed, got %+v", listed)
	}

	want := listedReport{
		ReportID: id, DateFrom: "2026-11-09", DateTo: "2026-11-15", CreateDate: "2026-11-16", Currency: "RUB", ReportType: 1,
		RetailAmountSum: "900", ForPaySum: "700.01", DeliveryServiceSum: "80", PaidStorageSum: "12.34", PaidAcceptanceSum: "0", DeductionSum: "0.05",
		PenaltySum: "150", AdditionalPaymentSum: "-2.5", CashbackAmountSum: "0", CashbackDiscountSum: "0", CashbackCommissionChangeSum: "0",
		// 700.01 - 80 - 12.34 - 150 - 0.05 + (-2.50) = 455.12
		BankPaymentSum: "455.12",
	}

	if listed[0] != want {
		t.Fatalf("the list:\n got  %+v\n want %+v", listed[0], want)
	}

	status, first := r.reportPage(id, `{"rrdId":0}`)
	if status != http.StatusOK || len(first) != 2 || first[0].Srid != "srid-1" || first[1].Penalty != "150" || first[0].ReportID != id {
		t.Fatalf("the first page (two rows): %d %+v", status, first)
	}

	line := first[0]
	if line.DocTypeName != "Продажа" || line.Quantity != 1 || line.Sku != "4600000000001" || line.NmID != 555 || line.VendorCode != "ART-7" ||
		line.TechSize != "42" || line.RetailAmount != "900" || line.ForPay == nil || *line.ForPay != "700.01" || line.Vw != "90" || line.VwNds != "18" ||
		line.AcquiringFee != "18" || line.PpvzSalesCommission != "90" || line.DeliveryService != "80" || line.Currency != "RUB" {
		t.Fatalf("the first row: %+v", line)
	}

	status, second := r.reportPage(id, fmt.Sprintf(`{"rrdId":%d}`, first[1].RrdID))
	if status != http.StatusOK || len(second) != 1 || second[0].PaidStorage != "12.34" || second[0].AdditionalPayment != "-2.5" || second[0].Deduction != "0.05" {
		t.Fatalf("the second page: %d %+v", status, second)
	}

	if status, rows := r.reportPage(id, fmt.Sprintf(`{"rrdId":%d}`, second[0].RrdID)); status != http.StatusNoContent || rows != nil {
		t.Fatalf("after the last row: %d %+v, want 204", status, rows)
	}

	// A page of fewer rows than the caller asks for: the limit of the request counts too.
	if _, one := r.reportPage(id, `{"rrdId":0,"limit":1}`); len(one) != 1 {
		t.Fatalf("limit 1 gave %d rows", len(one))
	}
}

func TestTheListIsKeptToTheDaysThePeriodAndThePageOfTheRequest(t *testing.T) {
	t.Parallel()

	r := newRigWith(t, func(o *wildberries.Options) { o.ReportsPage = 2 }).oneRequestAMinute()
	march := r.report(map[string]any{"date_from": "2026-03-16", "date_to": "2026-03-22"})
	october := r.report(map[string]any{"date_from": "2026-10-19", "date_to": "2026-10-25"})
	november := r.report(map[string]any{"date_from": "2026-11-09", "date_to": "2026-11-15", "report_type": 2})
	r.report(map[string]any{"date_from": "2026-11-16", "date_to": "2026-11-16", "period": "daily", "report_id": 9007199254740993})

	numbers := func(rows []listedReport) []int64 {
		out := make([]int64, len(rows))
		for i, row := range rows {
			out[i] = row.ReportID
		}

		return out
	}

	cases := []struct {
		name string
		body string
		want []int64
	}{
		{name: "the days of two of them", body: `{"dateFrom":"2026-10-20","dateTo":"2026-11-10"}`, want: []int64{october, november}},
		{name: "a report that only touches the days", body: `{"dateFrom":"2026-03-22","dateTo":"2026-03-30T10:00:00"}`, want: []int64{march}},
		{name: "the daily reports when asked", body: `{"dateFrom":"2026-11-01","dateTo":"2026-11-30","period":"daily"}`, want: []int64{9007199254740993}},
		{name: "the weekly ones by default, the page cut at two", body: `{"dateFrom":"2026-01-01","dateTo":"2026-12-31"}`, want: []int64{march, october}},
		{name: "the next page", body: `{"dateFrom":"2026-01-01","dateTo":"2026-12-31","offset":2}`, want: []int64{november}},
		{name: "a limit under the page", body: `{"dateFrom":"2026-01-01","dateTo":"2026-12-31","limit":1,"offset":1}`, want: []int64{october}},
		{name: "no day of any report", body: `{"dateFrom":"2025-01-01","dateTo":"2025-01-31"}`, want: nil},
	}

	for _, tc := range cases {
		got := numbers(r.reportList(tc.body))
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}

	byType := r.reportList(`{"dateFrom":"2026-11-01","dateTo":"2026-11-30"}`)
	if len(byType) != 1 || byType[0].ReportType != 2 {
		t.Errorf("the report of the type «по выкупам» is listed with its type: %+v", byType)
	}

	// A report number past what a floating-point number keeps exactly is written and read whole.
	status, _, text := r.raw(http.MethodPost, pathReportList, `{"dateFrom":"2026-11-01","dateTo":"2026-11-30","period":"daily"}`)
	if status != http.StatusOK || !strings.Contains(text, `"reportId":9007199254740993`) {
		t.Errorf("the large number: %d %s", status, text)
	}

	if status, rows := r.reportPage(9007199254740993, `{"rrdId":0}`); status != http.StatusNoContent || rows != nil {
		t.Errorf("a report without rows: %d %+v", status, rows)
	}
}

func TestTheTotalToPayAgreesWithTheRowsUnlessATestSaysOtherwiseAndACorrectionChangesTheSums(t *testing.T) {
	t.Parallel()

	r := newRig(t).oneRequestAMinute()
	_, srid := r.sell(map[string]any{"article": "ART-7", "nm_id": 555, "barcode": "4600000000017", "tech_size": "42", "for_pay": 70000, "price_with_disc": 90000})

	var settled struct {
		ReportID int64 `json:"report_id"`
	}

	r.control(http.MethodPost, "/__control/finance/settle", map[string]any{"srid": srid}, &settled)

	// The fake's clock stands at Thursday 2026-10-01, midday in Moscow: the week is 2026-09-28 to 2026-10-04.
	before := r.reportList(`{"dateFrom":"2026-09-01","dateTo":"2026-10-01"}`)
	if len(before) != 1 || before[0].ReportID != settled.ReportID || before[0].DateFrom != "2026-09-28" || before[0].DateTo != "2026-10-04" {
		t.Fatalf("the settled report is the week of the clock: %+v", before)
	}

	// The sale's payout 700 less the delivery 80 on its row and the penalty 150 of the row beside it.
	if before[0].ForPaySum != "700" || before[0].DeliveryServiceSum != "80" || before[0].PenaltySum != "150" || before[0].BankPaymentSum != "470" {
		t.Fatalf("the sums before: %+v", before[0])
	}

	status, rows := r.reportPage(settled.ReportID, `{"rrdId":0}`)
	if status != http.StatusOK || len(rows) != 2 {
		t.Fatalf("the settled report holds the sale and the penalty: %d %+v", status, rows)
	}

	sale, penalty := rows[0], rows[1]
	if sale.DocTypeName != "Продажа" || sale.Srid != srid || sale.NmID != 555 || sale.Sku != "4600000000017" || sale.VendorCode != "ART-7" || sale.TechSize != "42" ||
		sale.Quantity != 1 || sale.RetailAmount != "900" || sale.ForPay == nil || *sale.ForPay != "700" || sale.DeliveryService != "80" ||
		sale.Vw == "0" || sale.VwNds == "0" || sale.AcquiringFee == "0" || sale.SaleDt == "" {
		t.Fatalf("the sale row: %+v", sale)
	}

	if penalty.Penalty != "150" || penalty.Sku != "" || penalty.NmID != 0 || penalty.Srid != "" || penalty.Quantity != 0 {
		t.Fatalf("the penalty row has no product: %+v", penalty)
	}

	// A correction adds a charge of the product and changes the sums.
	r.control(http.MethodPost, "/__control/finance/correct", map[string]any{"srid": srid}, nil)

	after := r.reportList(`{"dateFrom":"2026-09-01","dateTo":"2026-10-01"}`)[0]
	if after.PaidStorageSum == "0" || after.BankPaymentSum == before[0].BankPaymentSum || after.ForPaySum != before[0].ForPaySum {
		t.Fatalf("the sums after the correction: %+v, before %+v", after, before[0])
	}

	_, all := r.reportPage(settled.ReportID, `{"rrdId":0}`)
	if len(all) != 3 || all[2].PaidStorage != "25" || all[2].NmID != 555 || all[2].Sku != "4600000000017" {
		t.Fatalf("the correction is a storage charge of the product: %+v", all)
	}

	// A total that does not agree with the rows.
	r.control(http.MethodPost, fmt.Sprintf("/__control/finance/%d/bank-payment", settled.ReportID), map[string]any{"kopecks": 123456}, nil)

	if got := r.reportList(`{"dateFrom":"2026-09-01","dateTo":"2026-10-01"}`)[0].BankPaymentSum; got != "1234.56" {
		t.Fatalf("the total a test set: %q", got)
	}

	// The payout a row leaves out is absent from the row, not 0.
	r.control(http.MethodPost, "/__control/finance/omit-payout", map[string]any{"srid": srid}, nil)

	_, left := r.reportPage(settled.ReportID, `{"rrdId":0}`)
	if left[0].ForPay != nil {
		t.Fatalf("the payout was left out of the row, got %q", *left[0].ForPay)
	}

	status, _, text := r.raw(http.MethodPost, fmt.Sprintf("%s%d", pathReportDetail, settled.ReportID), `{"rrdId":0}`)

	var written []map[string]json.RawMessage
	if err := json.Unmarshal([]byte(text), &written); err != nil || status != http.StatusOK || len(written) != 3 {
		t.Fatalf("the rows as written: %d %v %s", status, err, text)
	}

	if _, present := written[0]["forPay"]; present {
		t.Fatalf("a row without its payout does not write the field: %s", text)
	}

	if _, present := written[1]["forPay"]; !present {
		t.Fatalf("a row that has a payout of 0 writes it: %s", text)
	}
}

func TestARowOfAnotherKindOfDocumentIsServedAsGiven(t *testing.T) {
	t.Parallel()

	r := newRig(t).oneRequestAMinute()
	id := r.report(map[string]any{"date_from": "2026-09-28", "date_to": "2026-10-04"})
	r.reportRow(id, map[string]any{
		"doc_type_name": "Возврат", "quantity": 1, "srid": "srid-9", "sku": "4600000000009", "nm_id": 9, "for_pay": -50000,
		"sale_date": "2026-09-30T10:00:00+03:00", "row_date": "2026-10-01",
	})

	_, rows := r.reportPage(id, `{"rrdId":0}`)
	if len(rows) != 1 || rows[0].DocTypeName != "Возврат" || rows[0].ForPay == nil || *rows[0].ForPay != "-500" || rows[0].RrDate != "2026-10-01" ||
		rows[0].SaleDt != "2026-09-30T07:00:00Z" {
		t.Fatalf("the row of another kind: %+v", rows)
	}
}

func TestBothMethodsOfTheFinanceReportsShareOneRequestAMinute(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	id := r.report(map[string]any{"date_from": "2026-09-28", "date_to": "2026-10-04"})
	body := `{"dateFrom":"2026-09-01","dateTo":"2026-10-31"}`

	if status, left := r.remaining(http.MethodPost, pathReportList, body); status != http.StatusOK || left != "0" {
		t.Fatalf("the first call: %d, remaining %q", status, left)
	}

	status, header, _ := r.raw(http.MethodPost, fmt.Sprintf("%s%d", pathReportDetail, id), `{"rrdId":0}`)
	if status != http.StatusTooManyRequests || header.Get("X-Ratelimit-Retry") != "60" || header.Get("X-Ratelimit-Limit") != "1" {
		t.Fatalf("the second method in the same minute: %d %v", status, header)
	}

	// The sales list has a budget of its own, and the marketplace's methods too.
	if status, _, _ := r.raw(http.MethodGet, "/api/v1/supplier/sales?dateFrom=2026-01-01", ""); status != http.StatusOK {
		t.Fatalf("the sales list shares nothing with the finance reports: %d", status)
	}

	r.clock.Advance(time.Minute)

	if status, _, _ := r.raw(http.MethodPost, pathReportList, body); status != http.StatusOK {
		t.Fatalf("a minute later: %d", status)
	}
}

func TestABadFinanceRequestIsRefusedAndAKeyWithoutFinanceIsDenied(t *testing.T) {
	t.Parallel()

	r := newRig(t).oneRequestAMinute()
	id := r.report(map[string]any{"date_from": "2026-09-28", "date_to": "2026-10-04"})

	cases := []struct {
		name string
		path string
		body string
		want int
	}{
		{name: "a list without its days", path: pathReportList, body: `{}`, want: http.StatusBadRequest},
		{name: "a list without its last day", path: pathReportList, body: `{"dateFrom":"2026-09-01"}`, want: http.StatusBadRequest},
		{name: "a list of days nobody can read", path: pathReportList, body: `{"dateFrom":"yesterday","dateTo":"today"}`, want: http.StatusBadRequest},
		{name: "a list with a body that is no JSON", path: pathReportList, body: `not json`, want: http.StatusBadRequest},
		{name: "a list of a period that does not exist", path: pathReportList, body: `{"dateFrom":"2026-09-01","dateTo":"2026-10-01","period":"monthly"}`, want: http.StatusBadRequest},
		{name: "a report that is not there", path: pathReportDetail + "12345", body: `{"rrdId":0}`, want: http.StatusNotFound},
		{name: "a report number that is no number", path: pathReportDetail + "abc", body: `{"rrdId":0}`, want: http.StatusBadRequest},
		{name: "details with a body that is no JSON", path: fmt.Sprintf("%s%d", pathReportDetail, id), body: `not json`, want: http.StatusBadRequest},
	}

	for _, tc := range cases {
		status, _, body := r.raw(http.MethodPost, tc.path, tc.body)
		if status != tc.want || !strings.Contains(body, `"detail"`) {
			t.Errorf("%s: %d %s, want %d with a problem", tc.name, status, body, tc.want)
		}
	}

	r.control(http.MethodPost, "/__control/setup", map[string]any{"denied": []string{"finance"}}, nil)

	for _, path := range []string{pathReportList, fmt.Sprintf("%s%d", pathReportDetail, id), "/api/finance/v1/sales-reports/list"} {
		status, header, body := r.raw(http.MethodPost, path, `{"dateFrom":"2026-09-01","dateTo":"2026-10-01"}`)
		if status != http.StatusForbidden || !strings.HasPrefix(header.Get("Content-Type"), "application/problem+json") || !strings.Contains(body, "scope is not allowed for this resource") {
			t.Errorf("a key without «Финансы» at %s: %d %v %s", path, status, header, body)
		}
	}
}

func TestABadFinanceControlCallIsRefused(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		path   string
		body   any
		report bool
	}{
		{name: "a report with an unknown field", path: "/__control/finance/reports", body: map[string]any{"colour": "red"}},
		{name: "a report without its days", path: "/__control/finance/reports", body: map[string]any{}},
		{name: "a report whose last day is before its first", path: "/__control/finance/reports", body: map[string]any{"date_from": "2026-10-04", "date_to": "2026-09-28"}},
		{name: "a report of days nobody can read", path: "/__control/finance/reports", body: map[string]any{"date_from": "yesterday", "date_to": "today"}},
		{name: "a report of a type that does not exist", path: "/__control/finance/reports", body: map[string]any{"date_from": "2026-09-28", "date_to": "2026-10-04", "report_type": 3}},
		{name: "a report of a period that does not exist", path: "/__control/finance/reports", body: map[string]any{"date_from": "2026-09-28", "date_to": "2026-10-04", "period": "monthly"}},
		{name: "a row with an unknown field", path: "/__control/finance/%d/rows", body: map[string]any{"colour": "red"}, report: true},
		{name: "a row of a report that is not there", path: "/__control/finance/999/rows", body: map[string]any{"penalty": 1}},
		{name: "a row with a date nobody can read", path: "/__control/finance/%d/rows", body: map[string]any{"row_date": "yesterday"}, report: true},
		{name: "a row with a moment nobody can read", path: "/__control/finance/%d/rows", body: map[string]any{"sale_date": "yesterday"}, report: true},
		{name: "a total of a report that is not there", path: "/__control/finance/999/bank-payment", body: map[string]any{"kopecks": 1}},
		{name: "a total with an unknown field", path: "/__control/finance/%d/bank-payment", body: map[string]any{"colour": "red"}, report: true},
		{name: "a settlement of a sale that is not there", path: "/__control/finance/settle", body: map[string]any{"srid": "nobody"}},
		{name: "a settlement with an unknown field", path: "/__control/finance/settle", body: map[string]any{"colour": "red"}},
		{name: "a correction of a sale no report holds", path: "/__control/finance/correct", body: map[string]any{"srid": "nobody"}},
		{name: "a payout left out of a sale no report holds", path: "/__control/finance/omit-payout", body: map[string]any{"srid": "nobody"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newRig(t)
			r.sell(map[string]any{})

			path := tc.path
			if tc.report {
				path = fmt.Sprintf(tc.path, r.report(map[string]any{"date_from": "2026-09-28", "date_to": "2026-10-04"}))
			}

			if err := r.ctl.Do(r.ctx(), http.MethodPost, path, tc.body, nil); err == nil {
				t.Fatal("the control call was accepted")
			}
		})
	}
}

func TestASecondSettlementAndAReportWithoutNumberTakeTheNextNumbers(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	_, first := r.sell(map[string]any{})
	_, second := r.sell(map[string]any{})

	var one, two struct {
		ReportID int64 `json:"report_id"`
	}

	r.control(http.MethodPost, "/__control/finance/settle", map[string]any{"srid": first}, &one)
	r.control(http.MethodPost, "/__control/finance/settle", map[string]any{"srid": second}, &two)

	if one.ReportID != two.ReportID {
		t.Fatalf("two sales of one week go into one report: %d, %d", one.ReportID, two.ReportID)
	}

	if other := r.report(map[string]any{"date_from": "2026-01-05", "date_to": "2026-01-11"}); other == one.ReportID || other <= 0 {
		t.Fatalf("a report made apart has a number of its own: %d beside %d", other, one.ReportID)
	}
}
