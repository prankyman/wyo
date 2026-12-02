package wildberries

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"time"
)

// The weekly realization reports (13-finances.yaml, host finance-api.wildberries.ru): the list of reports
// (POST /api/finance/v1/sales-reports/list) and the details of one report (POST /api/finance/v1/sales-reports/detailed/{reportId}),
// both at one request a minute. The details come in pages: the first request names "rrdId":0, each next one the rrdId of the last
// row of the page before, and the answer 204 ends the report. The amounts are text of roubles («376.99»), the sums of the list
// are the sums of the rows, and «Итого к оплате» (bankPaymentSum) agrees with the rows unless a test says otherwise.

const (
	// dayLayout writes a day as the description file does («2026-03-16»).
	dayLayout = "2006-01-02"
	// maxDetailRows and maxReports are what one answer holds: «limit … по умолчанию 100 000 строк» of the details and 1 000 reports
	// of the list.
	maxDetailRows = 100000
	maxReports    = 1000
	// The types of a report, «Тип отчёта: 1 — основной, 2 — по выкупам».
	reportMain    = 1
	reportBuyouts = 2
)

// financeReport is one report at the fake: its days, its type and its rows.
type financeReport struct {
	id         int64
	from, to   string
	reportType int
	daily      bool
	// bank is the «Итого к оплате» a test set; nil means the one the rows make.
	bank *int64
	rows []*financeRow
}

// financeRow is one row of a report's details; its amounts are whole kopecks.
type financeRow struct {
	rrdID      int
	docType    string
	quantity   int
	srid       string
	sku        string
	nmID       int
	vendorCode string
	techSize   string
	saleDt     time.Time
	rrDate     string

	retail int64
	// forPay is nil when the row leaves the payout out.
	forPay         *int64
	vw             int64
	vwNds          int64
	acquiring      int64
	ppvzCommission int64

	delivery           int64
	rebill             int64
	storage            int64
	acceptance         int64
	penalty            int64
	deduction          int64
	additional         int64
	cashback           int64
	cashbackDiscount   int64
	cashbackCommission int64
}

// charged is what the row takes from the seller beyond the payout, and added what it gives besides.
func (row *financeRow) charged() int64 {
	return row.delivery + row.rebill + row.storage + row.acceptance + row.penalty + row.deduction + row.cashback + row.cashbackCommission
}

func (row *financeRow) added() int64 { return row.additional + row.cashbackDiscount }

func (row *financeRow) payout() int64 {
	if row.forPay == nil {
		return 0
	}

	return *row.forPay
}

// sums are the report's sums as the list gives them.
type sums struct {
	retail, forPay, delivery, storage, acceptance, deduction, penalty, additional, cashback, cashbackDiscount, cashbackCommission, bank int64
}

func (rep *financeReport) sums() sums {
	var total sums

	var paid int64

	for _, row := range rep.rows {
		total.retail += row.retail
		total.forPay += row.payout()
		total.delivery += row.delivery
		total.storage += row.storage
		total.acceptance += row.acceptance
		total.deduction += row.deduction
		total.penalty += row.penalty
		total.additional += row.additional
		total.cashback += row.cashback
		total.cashbackDiscount += row.cashbackDiscount
		total.cashbackCommission += row.cashbackCommission
		paid += row.payout() - row.charged() + row.added()
	}

	total.bank = paid
	if rep.bank != nil {
		total.bank = *rep.bank
	}

	return total
}

// createDate is the day after the report's last day: «createDate 2026-03-23» of a report that ends on the Sunday 2026-03-22.
func (rep *financeReport) createDate() string {
	to, err := time.Parse(dayLayout, rep.to)
	if err != nil {
		return rep.to
	}

	return to.AddDate(0, 0, 1).Format(dayLayout)
}

func (rep *financeReport) listJSON() map[string]any {
	total := rep.sums()

	return map[string]any{
		"reportId": rep.id, "sellerFinanceName": "Test seller", "dateFrom": rep.from, "dateTo": rep.to, "createDate": rep.createDate(),
		"currency": "RUB", "reportType": rep.reportType, "avgSalePercent": 0, "paymentSchedule": "0",
		"retailAmountSum": string(rubles(total.retail)), "forPaySum": string(rubles(total.forPay)),
		"deliveryServiceSum": string(rubles(total.delivery)), "paidStorageSum": string(rubles(total.storage)),
		"paidAcceptanceSum": string(rubles(total.acceptance)), "deductionSum": string(rubles(total.deduction)),
		"penaltySum": string(rubles(total.penalty)), "additionalPaymentSum": string(rubles(total.additional)),
		"cashbackAmountSum": string(rubles(total.cashback)), "cashbackDiscountSum": string(rubles(total.cashbackDiscount)),
		"cashbackCommissionChangeSum": string(rubles(total.cashbackCommission)), "bankPaymentSum": string(rubles(total.bank)),
	}
}

func (rep *financeReport) rowJSON(row *financeRow) map[string]any {
	out := map[string]any{
		"rrdId": row.rrdID, "reportId": rep.id, "reportType": rep.reportType, "dateFrom": rep.from, "dateTo": rep.to,
		"createDate": rep.createDate(), "currency": "RUB", "docTypeName": row.docType, "sellerOperName": row.docType,
		"quantity": row.quantity, "srid": row.srid, "sku": row.sku, "nmId": row.nmID, "vendorCode": row.vendorCode, "techSize": row.techSize,
		"saleDt": row.saleDt.UTC().Format(time.RFC3339), "orderDt": row.saleDt.UTC().Format(time.RFC3339), "rrDate": row.rrDate,
		"retailAmount": string(rubles(row.retail)), "vw": string(rubles(row.vw)), "vwNds": string(rubles(row.vwNds)),
		"acquiringFee": string(rubles(row.acquiring)), "ppvzSalesCommission": string(rubles(row.ppvzCommission)),
		"deliveryService": string(rubles(row.delivery)), "rebillLogisticCost": string(rubles(row.rebill)),
		"paidStorage": string(rubles(row.storage)), "paidAcceptance": string(rubles(row.acceptance)), "penalty": string(rubles(row.penalty)),
		"deduction": string(rubles(row.deduction)), "additionalPayment": string(rubles(row.additional)),
		"cashbackAmount": string(rubles(row.cashback)), "cashbackDiscount": string(rubles(row.cashbackDiscount)),
		"cashbackCommissionChange": string(rubles(row.cashbackCommission)),
	}

	// A payout the row leaves out is not written at all, as a field Wildberries has not filled in.
	if row.forPay != nil {
		out["forPay"] = string(rubles(*row.forPay))
	}

	return out
}

// reportOf finds a report by its number.
func (st *state) reportOf(id int64) *financeReport {
	for _, rep := range st.reports {
		if rep.id == id {
			return rep
		}
	}

	return nil
}

// addReport makes an empty report of the days; a number of 0 takes the next one.
func (st *state) addReport(id int64, from, to string, reportType int, daily bool) *financeReport {
	if id == 0 {
		st.nextReport++
		id = st.nextReport
	}

	rep := &financeReport{id: id, from: from, to: to, reportType: reportType, daily: daily}
	st.reports = append(st.reports, rep)

	return rep
}

// addRow gives the row its number and puts it into the report.
func (st *state) addRow(rep *financeReport, row *financeRow) *financeRow {
	st.nextRrd++
	row.rrdID = st.nextRrd
	rep.rows = append(rep.rows, row)

	return row
}

// problemBody reads the body of a request, which is JSON or empty; a body that cannot be read is answered 400 here and false is
// given. Wildberries does not refuse fields it does not know.
func (c *call) problemBody(dst any) bool {
	raw, err := io.ReadAll(c.r.Body)
	if err == nil && len(raw) > 0 {
		err = json.Unmarshal(raw, dst)
	}

	if err != nil {
		c.s.problem(c.w, http.StatusBadRequest, "invalid request body")

		return false
	}

	return true
}

// rowsPage and reportsPage are how many rows or reports one answer holds.
func (s *Server) rowsPage() int {
	if s.opts.ReportRowsPage > 0 {
		return s.opts.ReportRowsPage
	}

	return maxDetailRows
}

func (s *Server) reportsPage() int {
	if s.opts.ReportsPage > 0 {
		return s.opts.ReportsPage
	}

	return maxReports
}

// pageSize is the size of the page a request asks for: its limit when it names one, the most the fake holds otherwise.
func pageSize(asked *int, most int) int {
	if asked != nil && *asked > 0 && *asked < most {
		return *asked
	}

	return most
}

// POST /api/finance/v1/sales-reports/list: the reports whose days touch the days asked, of the period asked (weekly unless the
// request says daily), from the offset, at most the page; none is 204 «Нет данных».
func (c *call) reportList() {
	var in struct {
		DateFrom string `json:"dateFrom"`
		DateTo   string `json:"dateTo"`
		Limit    *int   `json:"limit"`
		Offset   *int   `json:"offset"`
		Period   string `json:"period"`
	}

	if !c.problemBody(&in) {
		return
	}

	from, okFrom := dateFrom(in.DateFrom)
	to, okTo := dateFrom(in.DateTo)

	if !okFrom || !okTo || (in.Period != "" && in.Period != "weekly" && in.Period != "daily") {
		c.s.problem(c.w, http.StatusBadRequest, "dateFrom and dateTo are days, period is weekly or daily")

		return
	}

	firstDay, lastDay := from.In(moscow).Format(dayLayout), to.In(moscow).Format(dayLayout)

	var found []*financeReport

	for _, rep := range c.st.reports {
		if rep.daily == (in.Period == "daily") && rep.to >= firstDay && rep.from <= lastDay {
			found = append(found, rep)
		}
	}

	if in.Offset != nil && *in.Offset > 0 {
		found = found[min(*in.Offset, len(found)):]
	}

	found = found[:min(len(found), pageSize(in.Limit, c.s.reportsPage()))]

	if len(found) == 0 {
		c.noContent()

		return
	}

	out := make([]map[string]any, len(found))
	for i, rep := range found {
		out[i] = rep.listJSON()
	}

	c.json(http.StatusOK, out)
}

// POST /api/finance/v1/sales-reports/detailed/{reportId}: the rows of the report after the row named by rrdId, at most the page;
// none is 204.
func (c *call) reportDetails() {
	id, err := strconv.ParseInt(c.r.PathValue("reportId"), 10, 64)
	if err != nil {
		c.s.problem(c.w, http.StatusBadRequest, "reportId is a whole number")

		return
	}

	var in struct {
		RrdID *int `json:"rrdId"`
		Limit *int `json:"limit"`
	}

	if !c.problemBody(&in) {
		return
	}

	rep := c.st.reportOf(id)
	if rep == nil {
		c.s.problem(c.w, http.StatusNotFound, "report not found")

		return
	}

	after := 0
	if in.RrdID != nil {
		after = *in.RrdID
	}

	most := pageSize(in.Limit, c.s.rowsPage())

	var out []map[string]any

	for _, row := range rep.rows {
		if row.rrdID > after && len(out) < most {
			out = append(out, rep.rowJSON(row))
		}
	}

	if len(out) == 0 {
		c.noContent()

		return
	}

	c.json(http.StatusOK, out)
}
