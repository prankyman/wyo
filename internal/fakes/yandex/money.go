package yandex

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
)

// The report «Отчет по стоимости услуг» of Plan 11 (api/yandex/paths/v2_reports_united-marketplace-services_generate.yaml and
// v2_reports_info_reportId.yaml; research .agents/research/yandex-market-sales-and-money-check-2026-12-02.md, cited as YSM, B0
// and B1): generateUnitedMarketplaceServicesReport (POST /v2/reports/united-marketplace-services/generate) asks for a report for a
// business and a span of days, getReportInfo (GET /v2/reports/info/{reportId}) tells how far it is and, when it is done, where
// its file is, and the file is a ZIP of JSON files, one for each sheet (format JSON), fetched from a signed link.
//
// What the fake keeps of Яндекс Маркет's behaviour: the levels and the limits of both methods (one report in two minutes for a
// business without the subscription «Медиум», 100 answers about a report in a minute); a span of at most three months; the refusal of
// a report that reaches back more than 90 days when the cabinet has no subscription, in Яндекс Маркет's own words (YSM B0.6); the
// states PENDING, PROCESSING, DONE and FAILED (with the sub-states NO_DATA and TOO_LARGE); a link that is signed and is asked for
// without the key; and sheets that carry the names of the columns of the description (YSM B1). Where the documents are silent the
// fake chose, and says so: «the fake's choice, not Яндекс Маркет's».

const (
	pathReportGenerate = "/v2/reports/united-marketplace-services/generate"
	pathReportInfo     = "/v2/reports/info/{reportId}"

	// reportFilesPath is where the fake serves the files of its reports, on the host of the Partner API. The real host of the
	// link is not documented (YSM, «Not documented» 1): this is the fake's choice, not Яндекс Маркет's.
	reportFilesPath = "/report-files/"

	// processingDefault is how many answers of getReportInfo say PROCESSING before the one that says the report is done.
	processingDefault = 1

	// estimatedMillis is the time the fake says generating a report takes: the fake's choice.
	estimatedMillis = 5000

	// oldestDays is how far back a cabinet without the subscription may ask: «Without subscription, you cannot request data older
	// than 90 days» (YSM B0.6).
	oldestDays = 90

	// wordsTooOld is Яндекс Маркет's own error text of a report that asks for data older than a cabinet without the subscription
	// may (the error table, «Встречается в методах генерации отчетов»; YSM B0.6). The code that goes with it is the fake's choice.
	wordsTooOld = "Without subscription, you cannot request data older than 90 days. The dateFrom ('dateFrom') is too far in the past."
)

// The levels and limits of the two methods, read from their description files (a test compares the levels): generating a report
// is opened by «all-methods», «all-methods:read-only» and «finance-and-accounting»; reading its state by the fourteen levels of
// scopesAny.
var (
	scopesReportGenerate = []string{"ALL_METHODS", "ALL_METHODS_READ_ONLY", "FINANCE_AND_ACCOUNTING"}

	limitReportGenerate = limitSpec{amount: 1, period: 2 * time.Minute} // «1 запрос в 2 минуты», without «Медиум»
	limitReportInfo     = limitSpec{amount: 100, period: time.Minute}
)

// moneyTable is the two methods.
func moneyTable() map[string]route {
	return map[string]route{
		pathReportGenerate: {
			name: "generateUnitedMarketplaceServicesReport", method: http.MethodPost, scopes: scopesReportGenerate,
			limit: limitReportGenerate, handle: (*call).generateReport,
		},
		pathReportInfo: {name: "getReportInfo", method: http.MethodGet, scopes: scopesAny, limit: limitReportInfo, handle: (*call).reportInfo},
	}
}

// reportPlan is what a test commanded for the reports generated after it: how many answers say PROCESSING first, how the report
// ends, a host outside the list for the link, what the file is, whether the amounts are written as text, and whether the sheets
// carry a column and a sheet the description does not know.
type reportPlan struct {
	Processing  *int   `json:"processing"`
	Outcome     string `json:"outcome"`
	ForeignHost string `json:"foreign_host"`
	File        string `json:"file"`
	Amounts     string `json:"amounts"`
	NewColumn   bool   `json:"new_column"`
}

// The outcomes and the files a plan may name.
const (
	outcomeFailed = "failed"
	outcomeNoData = "no_data"
	outcomeTooBig = "too_large"
	fileNotAZip   = "not_a_zip"
	fileGone      = "gone"
	fileBadAmount = "bad_amount"
	amountsAsText = "text"
	newSheetName  = "brand_new_sheet"
	newColumnName = "newColumn"
)

func (p reportPlan) processing() int {
	if p.Processing == nil {
		return processingDefault
	}

	return *p.Processing
}

// report is one report the key asked for.
type report struct {
	id        string
	kind      string // "" for the services report; else the statistics report (advertising.go)
	from, to  string
	requested time.Time
	reads     int
	plan      reportPlan
}

// serviceRow is one row of one sheet of the services report: the sheet's file name, the day it is dated by, and its cells under
// the names of the JSON columns.
type serviceRow struct {
	sheet string
	day   string
	cells map[string]any
}

// moneyState is what a key keeps of the services report.
type moneyState struct {
	rows       []serviceRow
	settled    map[int64]bool
	reports    map[string]*report
	nextReport int
	plan       reportPlan
	// earliest is the first day a cabinet without the subscription may ask for; empty for one with it.
	earliest string
	// fetches are the requests for the files of the key's reports.
	fetches []fileFetch
}

// fileFetch is one request for a report's file, and whether it carried a key.
type fileFetch struct {
	path    string
	withKey bool
}

type generateRequest struct {
	BusinessID      *int64  `json:"businessId"`
	DateFrom        *string `json:"dateFrom"`
	DateTo          *string `json:"dateTo"`
	AttributionType *string `json:"attributionType"`
}

// generateReport is generateUnitedMarketplaceServicesReport: the report is asked for; the answer names it and says how long it
// takes. The format must be JSON (the fake gives no other).
func (c *call) generateReport() { c.makeReport("", false) }

// makeReport is every method that generates a report: the services report (kind "") and the statistics reports of the advertising
// (advertising.go). They share the format, the business, the period, the age of the data and the report's number; the two that
// are asked with an attribution type (needsAttribution) refuse a request without one.
func (c *call) makeReport(kind string, needsAttribution bool) {
	var req generateRequest
	if !c.requireBody(&req) {
		return
	}

	if c.r.URL.Query().Get("format") != "JSON" {
		badRequest(c.w, "the fake gives the reports in the format JSON only")

		return
	}

	switch {
	case req.BusinessID == nil || *req.BusinessID <= 0:
		badRequest(c.w, "businessId must be a positive number")

		return
	case *req.BusinessID != c.st.business.ID:
		writeRefusal(c.w, refusalOtherBusiness(*req.BusinessID))

		return
	case req.DateFrom == nil || req.DateTo == nil:
		badRequest(c.w, "dateFrom and dateTo are required: the fake gives the report by the date of the service only")

		return
	case needsAttribution && (req.AttributionType == nil || (*req.AttributionType != "CLICKS" && *req.AttributionType != "SHOWS")):
		badRequest(c.w, "attributionType is required and is CLICKS or SHOWS")

		return
	}

	span, why := rangeOf("dateFrom", "dateTo", req.DateFrom, req.DateTo, 0)
	if why != "" {
		badRequest(c.w, why)

		return
	}

	// «Максимальный период — 3 месяца»: the fake takes both ends of a period of three calendar months as in it.
	start, _ := time.Parse(dateLayout, span.from)
	end, _ := time.Parse(dateLayout, span.to)

	if start.Before(end.AddDate(0, -3, 0)) {
		badRequest(c.w, "The period is longer than 3 months")

		return
	}

	if e := c.st.money.earliest; e != "" && span.from < e {
		writeRefusal(c.w, refusal{http.StatusBadRequest, "BAD_REQUEST", wordsTooOld})

		return
	}

	c.st.money.nextReport++
	rep := &report{
		id: fmt.Sprintf("report-%d", c.st.money.nextReport), kind: kind, from: span.from, to: span.to, requested: c.st.now(), plan: c.st.money.plan,
	}

	if c.st.money.reports == nil {
		c.st.money.reports = map[string]*report{}
	}

	c.st.money.reports[rep.id] = rep

	c.json(http.StatusOK, map[string]any{
		"status": statusOK, "result": map[string]any{"reportId": rep.id, "estimatedGenerationTime": estimatedMillis},
	})
}

// reportInfo is getReportInfo: PROCESSING for as many answers as the plan says, then DONE with the link to the file, or FAILED with
// its sub-state. Every answer that says DONE carries a new link («При каждом запросе … генерируется новая ссылка», YSM B0.4).
func (c *call) reportInfo() {
	rep := c.st.money.reports[c.r.PathValue("reportId")]
	if rep == nil {
		writeRefusal(c.w, refusal{http.StatusNotFound, "NOT_FOUND", "Report not found"})

		return
	}

	rep.reads++

	result := map[string]any{
		"generationRequestedAt": rep.requested.Format(time.RFC3339), "estimatedGenerationTime": estimatedMillis,
	}

	switch {
	case rep.reads <= rep.plan.processing():
		result["status"] = "PROCESSING"
	case rep.plan.Outcome == outcomeFailed:
		result["status"], result["generationFinishedAt"] = "FAILED", c.st.now().Format(time.RFC3339)
	case rep.plan.Outcome == outcomeNoData:
		result["status"], result["subStatus"], result["generationFinishedAt"] = "FAILED", "NO_DATA", c.st.now().Format(time.RFC3339)
	case rep.plan.Outcome == outcomeTooBig:
		result["status"], result["subStatus"], result["generationFinishedAt"] = "FAILED", "TOO_LARGE", c.st.now().Format(time.RFC3339)
	default:
		result["status"], result["generationFinishedAt"] = "DONE", c.st.now().Format(time.RFC3339)
		result["file"] = c.srv.publishReport(c.srv.kit.KeyOf(c.r), rep, c.st.reportFile(rep))
	}

	c.json(http.StatusOK, map[string]any{"status": statusOK, "result": result})
}

// publishReport keeps a report's file under a new signed link and gives the link. The file is kept by the server, not by the key's
// state, because the wyo server asks for it without a key (the link is signed). The link names the host of the Partner API unless
// the plan says another.
func (s *Server) publishReport(key string, rep *report, file []byte) string {
	s.filesMu.Lock()
	defer s.filesMu.Unlock()

	s.fileSeq++

	name := fmt.Sprintf("%s-%d.zip", rep.id, s.fileSeq)
	signature := fmt.Sprintf("signature-%d-%s", s.fileSeq, rep.id)
	host := Host

	switch {
	case rep.plan.ForeignHost != "":
		host = rep.plan.ForeignHost
	case rep.plan.File == fileGone:
		// The link names the host of the Partner API, and no file is there: the fake's way to make a file that cannot be fetched.
	default:
		s.files[reportFilesPath+name] = reportFileEntry{key: key, signature: signature, body: file}
	}

	return "https://" + host + reportFilesPath + name + "?signature=" + signature
}

type reportFileEntry struct {
	key       string
	signature string
	body      []byte
}

// withReportFiles serves the files of the reports: a request for a path that begins with reportFilesPath. A file is asked for
// without a key, so it never meets the kit, which refuses a call without one.
func (s *Server) withReportFiles(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, reportFilesPath) {
			next.ServeHTTP(w, r)

			return
		}

		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "a file is only read", http.StatusMethodNotAllowed)

			return
		}

		s.filesMu.Lock()
		entry, found := s.files[r.URL.Path]
		s.filesMu.Unlock()

		if !found || r.URL.Query().Get("signature") != entry.signature {
			http.Error(w, "the link is not one the fake signed", http.StatusForbidden)

			return
		}

		withKey := r.Header.Get("Api-Key") != "" || r.Header.Get("Authorization") != ""

		s.kit.Use(entry.key, func(st *state) {
			st.money.fetches = append(st.money.fetches, fileFetch{path: r.URL.Path, withKey: withKey})
		})

		w.Header().Set("Content-Type", "application/zip")
		_, _ = w.Write(entry.body)
	})
}

// reportFile is the file of a report: a ZIP of one JSON file for each sheet that has rows in the span, each an array of rows.
func (st *state) reportFile(rep *report) []byte {
	if rep.plan.File == fileNotAZip {
		return []byte("this is not a ZIP file")
	}

	if rep.kind != "" {
		return zipOfSheets(st.statsSheets(rep), rep.plan)
	}

	sheets := map[string][]map[string]any{}

	for _, row := range st.money.rows {
		if row.day >= rep.from && row.day <= rep.to {
			sheets[row.sheet] = append(sheets[row.sheet], row.cells)
		}
	}

	if rep.plan.File == fileBadAmount {
		sheets["delivery"] = append(sheets["delivery"], map[string]any{"orderId": 1, "shopSku": "X", "servicePrice": "12,5", "serviceDateTime": rep.to + "T12:00:00"})
	}

	if rep.plan.NewColumn {
		sheets[newSheetName] = append(sheets[newSheetName], map[string]any{"serviceDate": rep.to, "servicePrice": json.Number("1.00")})
	}

	return zipOfSheets(sheets, rep.plan)
}

// zipOfSheets is the ZIP of a report: one JSON file for each sheet, each an array of rows, written as the plan wants them.
func zipOfSheets(sheets map[string][]map[string]any, plan reportPlan) []byte {
	names := make([]string, 0, len(sheets))
	for name := range sheets {
		names = append(names, name)
	}

	slices.Sort(names)

	var buf bytes.Buffer

	archive := zip.NewWriter(&buf)

	for _, name := range names {
		w, err := archive.Create(name + ".json")
		if err != nil {
			continue
		}

		_ = json.NewEncoder(w).Encode(plan.shaped(sheets[name]))
	}

	_ = archive.Close()

	return buf.Bytes()
}

// shaped is the rows of a sheet as the plan wants them written: the amounts as text, and a column the description does not know.
func (p reportPlan) shaped(rows []map[string]any) []map[string]any {
	out := make([]map[string]any, len(rows))

	for i, row := range rows {
		cells := make(map[string]any, len(row)+1)

		for name, value := range row {
			if number, isNumber := value.(json.Number); isNumber && p.Amounts == amountsAsText {
				value = number.String()
			}

			cells[name] = value
		}

		if p.NewColumn {
			cells[newColumnName] = "a column the description does not know"
		}

		out[i] = cells
	}

	return out
}
