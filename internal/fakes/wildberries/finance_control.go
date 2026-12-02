package wildberries

import (
	"cmp"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
)

// The control calls of the realization reports (all amounts are whole kopecks and may be below nothing; the report writes them as
// roubles):
//
//	POST /__control/finance/reports                a report of days (date_from, date_to as YYYY-MM-DD; report_type 1 or 2; period
//	                                               "weekly" or "daily"; report_id, which is otherwise the next number); answers
//	                                               {"report_id": ...}
//	POST /__control/finance/{reportId}/rows        a row of a report: doc_type_name, quantity, srid, sku, nm_id, vendor_code,
//	                                               tech_size, sale_date (a moment), row_date (a day, the report's first day when not
//	                                               named), and the amounts retail_amount, for_pay (0 when not named), vw, vw_nds,
//	                                               acquiring_fee, ppvz_sales_commission, delivery_service, rebill_logistic_cost,
//	                                               paid_storage, paid_acceptance, penalty, deduction, additional_payment,
//	                                               cashback_amount, cashback_discount, cashback_commission_change; answers
//	                                               {"rrd_id": ...}
//	POST /__control/finance/{reportId}/bank-payment  «Итого к оплате» of the report, in kopecks, instead of the one its rows make
//	                                               ("kopecks" left out takes the rows' again): a total that does not agree
//	POST /__control/finance/settle                 the sale of a sold unit (srid of POST /__control/sales) goes into the report of the
//	                                               week the clock stands in (Monday to Sunday, Moscow days; made when it is not there):
//	                                               a row «Продажа» with its payout, its commissions and a delivery, and a row of a fine
//	                                               without a product; answers {"report_id": ...}
//	POST /__control/finance/correct                Wildberries corrects the report that holds the sale: one more row, a storage charge
//	                                               of the sale's product; the sums of the list change
//	POST /__control/finance/omit-payout            the row of the sale leaves its payout (forPay) out
func (s *Server) financeControlRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /__control/finance/reports", s.controlReport)
	mux.HandleFunc("POST /__control/finance/{reportId}/rows", s.controlReportRow)
	mux.HandleFunc("POST /__control/finance/{reportId}/bank-payment", s.controlBankPayment)
	mux.HandleFunc("POST /__control/finance/settle", s.controlSettle)
	mux.HandleFunc("POST /__control/finance/correct", s.controlCorrect)
	mux.HandleFunc("POST /__control/finance/omit-payout", s.controlOmitPayout)
}

// The amounts of the sale a settlement makes (kopecks): the delivery on its row, the fine of the row beside it, the storage a
// correction adds.
const (
	settledDelivery = 8000
	settledPenalty  = 15000
	correctedStore  = 2500
)

func (s *Server) controlReport(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ReportID   int64  `json:"report_id"`
		DateFrom   string `json:"date_from"`
		DateTo     string `json:"date_to"`
		ReportType int    `json:"report_type"`
		Period     string `json:"period"`
	}

	if !fakekit.ControlBody(w, r, &in) {
		return
	}

	from, errFrom := time.Parse(dayLayout, in.DateFrom)
	to, errTo := time.Parse(dayLayout, in.DateTo)

	switch {
	case errFrom != nil || errTo != nil:
		fakekit.ControlError(w, http.StatusBadRequest, "date_from and date_to are days written YYYY-MM-DD")

		return
	case to.Before(from):
		fakekit.ControlError(w, http.StatusBadRequest, "a report ends on or after the day it starts")

		return
	case in.ReportType != 0 && in.ReportType != reportMain && in.ReportType != reportBuyouts:
		fakekit.ControlError(w, http.StatusBadRequest, "report_type is 1 (основной) or 2 (по выкупам)")

		return
	case in.Period != "" && in.Period != "weekly" && in.Period != "daily":
		fakekit.ControlError(w, http.StatusBadRequest, "period is weekly or daily")

		return
	}

	if in.ReportType == 0 {
		in.ReportType = reportMain
	}

	var made *financeReport

	s.use(r, func(st *state) {
		made = st.addReport(in.ReportID, in.DateFrom, in.DateTo, in.ReportType, in.Period == "daily")
	})

	fakekit.JSON(w, http.StatusCreated, map[string]int64{"report_id": made.id})
}

// rowIn is a row a control call describes: the amounts named, each nil when it did not.
type rowIn struct {
	DocTypeName        string     `json:"doc_type_name"`
	Quantity           int        `json:"quantity"`
	Srid               string     `json:"srid"`
	Sku                string     `json:"sku"`
	NmID               int        `json:"nm_id"`
	VendorCode         string     `json:"vendor_code"`
	TechSize           string     `json:"tech_size"`
	SaleDate           *time.Time `json:"sale_date"`
	RowDate            string     `json:"row_date"`
	RetailAmount       int64      `json:"retail_amount"`
	ForPay             int64      `json:"for_pay"`
	Vw                 int64      `json:"vw"`
	VwNds              int64      `json:"vw_nds"`
	AcquiringFee       int64      `json:"acquiring_fee"`
	PpvzSalesCommision int64      `json:"ppvz_sales_commission"`
	DeliveryService    int64      `json:"delivery_service"`
	RebillLogistic     int64      `json:"rebill_logistic_cost"`
	PaidStorage        int64      `json:"paid_storage"`
	PaidAcceptance     int64      `json:"paid_acceptance"`
	Penalty            int64      `json:"penalty"`
	Deduction          int64      `json:"deduction"`
	AdditionalPayment  int64      `json:"additional_payment"`
	CashbackAmount     int64      `json:"cashback_amount"`
	CashbackDiscount   int64      `json:"cashback_discount"`
	CashbackCommission int64      `json:"cashback_commission_change"`
}

// row makes the row the call describes, in a report that starts on the day given.
func (in rowIn) row(firstDay string) *financeRow {
	row := &financeRow{
		docType: in.DocTypeName, quantity: in.Quantity, srid: in.Srid, sku: in.Sku, nmID: in.NmID, vendorCode: in.VendorCode,
		techSize: in.TechSize, rrDate: firstDay, retail: in.RetailAmount, forPay: &in.ForPay, vw: in.Vw, vwNds: in.VwNds,
		acquiring: in.AcquiringFee, ppvzCommission: in.PpvzSalesCommision, delivery: in.DeliveryService, rebill: in.RebillLogistic,
		storage: in.PaidStorage, acceptance: in.PaidAcceptance, penalty: in.Penalty, deduction: in.Deduction, additional: in.AdditionalPayment,
		cashback: in.CashbackAmount, cashbackDiscount: in.CashbackDiscount, cashbackCommission: in.CashbackCommission,
	}

	if in.RowDate != "" {
		row.rrDate = in.RowDate
	}

	if in.SaleDate != nil {
		row.saleDt = *in.SaleDate
	}

	return row
}

func (s *Server) controlReportRow(w http.ResponseWriter, r *http.Request) {
	var in rowIn

	if !fakekit.ControlBody(w, r, &in) {
		return
	}

	if _, err := time.Parse(dayLayout, cmp.Or(in.RowDate, "2000-01-01")); err != nil {
		fakekit.ControlError(w, http.StatusBadRequest, "row_date is a day written YYYY-MM-DD")

		return
	}

	s.use(r, func(st *state) {
		rep := reportOfPath(st, w, r)
		if rep == nil {
			return
		}

		added := st.addRow(rep, in.row(rep.from))
		fakekit.JSON(w, http.StatusCreated, map[string]int{"rrd_id": added.rrdID})
	})
}

// reportOfPath finds the report the address names; it answers 404 itself and gives nil when there is none.
func reportOfPath(st *state, w http.ResponseWriter, r *http.Request) *financeReport {
	if id, err := strconv.ParseInt(r.PathValue("reportId"), 10, 64); err == nil {
		if rep := st.reportOf(id); rep != nil {
			return rep
		}
	}

	fakekit.ControlError(w, http.StatusNotFound, "no such report")

	return nil
}

func (s *Server) controlBankPayment(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Kopecks *int64 `json:"kopecks"`
	}

	if !fakekit.ControlBody(w, r, &in) {
		return
	}

	s.use(r, func(st *state) {
		rep := reportOfPath(st, w, r)
		if rep == nil {
			return
		}

		rep.bank = in.Kopecks
		fakekit.ControlOK(w)
	})
}

// weekOf is the Monday and the Sunday of the Moscow week a moment stands in.
func weekOf(moment time.Time) (string, string) {
	day := moment.In(moscow)
	monday := day.AddDate(0, 0, -((int(day.Weekday()) + 6) % 7))

	return monday.Format(dayLayout), monday.AddDate(0, 0, 6).Format(dayLayout)
}

// weekReport is the report of the week the clock stands in (the weekly one of the main type); made when it is not there.
func (st *state) weekReport() *financeReport {
	from, to := weekOf(st.now())

	for _, rep := range st.reports {
		if rep.from == from && rep.to == to && rep.reportType == reportMain && !rep.daily {
			return rep
		}
	}

	return st.addReport(0, from, to, reportMain, false)
}

// soldRow finds the sale of an order in the sales list: the row whose saleID starts with S.
func (st *state) soldRow(srid string) *saleRow {
	for _, row := range st.sales {
		if row.srid == srid && strings.HasPrefix(row.saleID, "S") {
			return row
		}
	}

	return nil
}

// settledRow is the row «Продажа» of a sold unit: its revenue and payout are the sale's, its commissions are shares of the revenue
// (a tenth, a fifth of that for the VAT, a fiftieth for the payment services), and the delivery is on its row.
func (st *state) settledRow(sale *saleRow) *financeRow {
	payout := sale.forPay
	retail := sale.priceWithDisc

	return &financeRow{
		docType: "Продажа", quantity: 1, srid: sale.srid, sku: sale.barcode, nmID: sale.nmID, vendorCode: sale.article, techSize: sale.techSize,
		saleDt: sale.date, rrDate: st.now().In(moscow).Format(dayLayout), retail: retail, forPay: &payout, vw: retail / 10, vwNds: retail / 50,
		acquiring: retail / 50, ppvzCommission: retail / 10, delivery: settledDelivery,
	}
}

func (s *Server) controlSettle(w http.ResponseWriter, r *http.Request) {
	srid, ok := sridIn(w, r)
	if !ok {
		return
	}

	s.use(r, func(st *state) {
		sale := st.soldRow(srid)
		if sale == nil {
			fakekit.ControlError(w, http.StatusNotFound, "no such sale")

			return
		}

		rep := st.weekReport()
		st.addRow(rep, st.settledRow(sale))
		st.addRow(rep, &financeRow{rrDate: st.now().In(moscow).Format(dayLayout), forPay: new(int64), penalty: settledPenalty})

		fakekit.JSON(w, http.StatusCreated, map[string]int64{"report_id": rep.id})
	})
}

// sridIn reads the srid of a control call that names a sale; it answers 400 itself when the body cannot be read.
func sridIn(w http.ResponseWriter, r *http.Request) (string, bool) {
	var in struct {
		Srid string `json:"srid"`
	}

	if !fakekit.ControlBody(w, r, &in) {
		return "", false
	}

	if in.Srid == "" {
		fakekit.ControlError(w, http.StatusBadRequest, "srid names the sale")

		return "", false
	}

	return in.Srid, true
}

// settledOf finds the report and the row «Продажа» of a sale; it answers 404 itself when no report holds it.
func (st *state) settledOf(w http.ResponseWriter, srid string) (*financeReport, *financeRow) {
	for _, rep := range st.reports {
		if i := slices.IndexFunc(rep.rows, func(row *financeRow) bool { return row.srid == srid && row.quantity > 0 }); i >= 0 {
			return rep, rep.rows[i]
		}
	}

	fakekit.ControlError(w, http.StatusNotFound, "no report holds the sale")

	return nil, nil
}

func (s *Server) controlCorrect(w http.ResponseWriter, r *http.Request) {
	srid, ok := sridIn(w, r)
	if !ok {
		return
	}

	s.use(r, func(st *state) {
		rep, sale := st.settledOf(w, srid)
		if rep == nil {
			return
		}

		st.addRow(rep, &financeRow{
			sku: sale.sku, nmID: sale.nmID, vendorCode: sale.vendorCode, techSize: sale.techSize, rrDate: st.now().In(moscow).Format(dayLayout),
			forPay: new(int64), storage: correctedStore,
		})

		fakekit.ControlOK(w)
	})
}

func (s *Server) controlOmitPayout(w http.ResponseWriter, r *http.Request) {
	srid, ok := sridIn(w, r)
	if !ok {
		return
	}

	s.use(r, func(st *state) {
		rep, sale := st.settledOf(w, srid)
		if rep == nil {
			return
		}

		sale.forPay = nil

		fakekit.ControlOK(w)
	})
}
