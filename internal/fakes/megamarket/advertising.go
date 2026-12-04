package megamarket

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

// The three methods of Мегамаркет's Report file (docs_report_openapi.yaml, «Отчет по продвижению», MMC F), all POST with a JSON body
// and the token in the header X-Merchant-Token: report/v1/ads/create asks for a report of the advertising of a span of days,
// report/v1/status/get says how far it is, and report/v1/file/get gives its Excel file. A report moves from NEW through PROCESSING
// to DONE (or FAILED) on the injected clock; no more than five reports are active at once; a file is kept for 30 days.
//
// Where the description files say nothing, the fake had to choose, and says so: «the fake's choice, not Мегамаркет's». Мегамаркет
// does not say how long a report takes (a test gives it, ten seconds when it does not), how long it is NEW, which day a report may
// not reach back to (MMC J16: a test gives it) or what the file's sheet is called (MMC J15).
const (
	pathReportCreate = "/api/merchantIntegration/report/v1/ads/create"
	pathReportStatus = "/api/merchantIntegration/report/v1/status/get"
	pathReportFile   = "/api/merchantIntegration/report/v1/file/get"
)

const (
	// maxActiveReports is how many reports may be NEW, PENDING or PROCESSING at once: «Допустимое количество активных запросов … 5» (MMC F2).
	maxActiveReports = 5

	// reportKept is how long a report's file is kept: «срок хранения файла после его создания составляет 30 дней».
	reportKept = 30 * 24 * time.Hour

	// reportNewFor is how long a report is NEW before it is PROCESSING: the fake's choice, not Мегамаркет's.
	reportNewFor = 2 * time.Second

	// defaultReportSeconds is how long a report takes when a test does not say: the fake's choice, not Мегамаркет's.
	defaultReportSeconds = 10
)

// The words of a report's refusals, from the examples of the description file.
var (
	refusalTooManyReports = refusal{http.StatusTooManyRequests, "tooManyRequests", "Превышено допустимое количество активных запросов на формирование отчетов"}
	refusalFileGone       = refusal{http.StatusNotFound, "notFound", "Файл не найден или был удален, срок хранения файла после его создания составляет 30 дней."}
	refusalReportUnknown  = refusal{http.StatusNotFound, "notFound", "Отчет с указанным reportId не найден"}
	refusalNotReady       = refusal{http.StatusUnprocessableEntity, "reportIsNotReady", "Файл с отчётом ещё не сформирован"}
	refusalGeneration     = refusal{http.StatusUnprocessableEntity, "reportGenerationError", "Ошибка при формировании отчёта, повторите запрос на формирование отчёта"}
	refusalDateFormat     = refusal{http.StatusUnprocessableEntity, "validationError", "Указан некорректный формат дат dateTo или/и dateFrom"}
	refusalDateOrder      = refusal{http.StatusUnprocessableEntity, "validationError", "Указан некорректный интервал дат: dateTo не может быть раньше dateFrom"}

	// refusalTooOld is the fake's choice, not Мегамаркет's: the documents do not say how far back a report reaches (MMC J16), so a
	// test gives the oldest day and a report that starts before it is refused as a validation error.
	refusalTooOld = refusal{http.StatusUnprocessableEntity, "validationError", "Указан некорректный интервал дат: отчёт за этот период недоступен"}
)

// advertisingState is the state of the advertising report's methods of one token: the rows the next reports are made of, the reports
// asked so far, and what a test set about them.
type advertisingState struct {
	rows    []adRow
	reports []*report

	// seconds is how long a report takes (0: defaultReportSeconds), failed the days whose reports fail, oldest the first day a
	// report may start at (empty: any), omit the titles of the columns the file leaves out.
	seconds int
	failed  map[string]bool
	oldest  string
	omit    map[string]bool

	// most is the most reports that were active together, and refused how many asks the limit of active reports refused.
	most    int
	refused int
}

// report is one report asked for: its number, its days, when it was asked, how long it takes, whether it fails, and the rows and
// the columns it is made of, kept as they were when it was asked.
type report struct {
	id      string
	from    string
	to      string
	asked   time.Time
	seconds int
	fails   bool
	rows    []adRow
	omit    map[string]bool
}

// The statuses of a report, the enum of the description file (PENDING is never given: the fake's choice).
const (
	reportNew        = "NEW"
	reportProcessing = "PROCESSING"
	reportFailed     = "FAILED"
	reportDone       = "DONE"
)

// statusAt is the status of the report at a moment: DONE or FAILED once the time it takes has passed, else NEW for its first
// moments and PROCESSING after.
func (r *report) statusAt(now time.Time) string {
	elapsed := now.Sub(r.asked)

	switch {
	case elapsed >= time.Duration(r.seconds)*time.Second && r.fails:
		return reportFailed
	case elapsed >= time.Duration(r.seconds)*time.Second:
		return reportDone
	case elapsed < reportNewFor:
		return reportNew
	default:
		return reportProcessing
	}
}

// finishedAt is the moment the report finished.
func (r *report) finishedAt() time.Time { return r.asked.Add(time.Duration(r.seconds) * time.Second) }

// advertisingMethods are the methods of the advertising report, by path.
func advertisingMethods() map[string]func(*call) {
	return map[string]func(*call){
		pathReportCreate: (*call).reportCreate,
		pathReportStatus: (*call).reportStatus,
		pathReportFile:   (*call).reportFile,
	}
}

// active counts the reports that are not finished at a moment.
func (a *advertisingState) active(now time.Time) int {
	n := 0

	for _, r := range a.reports {
		if status := r.statusAt(now); status == reportNew || status == reportProcessing {
			n++
		}
	}

	return n
}

// reportOf finds a report by its number.
func (a *advertisingState) reportOf(id string) *report {
	for _, r := range a.reports {
		if r.id == id {
			return r
		}
	}

	return nil
}

// reportCreate answers ads/create: the days are checked (the structure, the format, the order, the oldest day a test gives), then the
// number of active reports, and the report is started.
func (c *call) reportCreate() {
	var in struct {
		Data *struct {
			DateFrom *string `json:"dateFrom"`
			DateTo   *string `json:"dateTo"`
		} `json:"data"`
	}

	if !c.body(&in) {
		return
	}

	switch {
	case in.Data == nil:
		badRequest(c.w, "Некорректная структура запроса: data (field required)")

		return
	case in.Data.DateFrom == nil:
		badRequest(c.w, "Некорректная структура запроса: dateFrom (field required)")

		return
	case in.Data.DateTo == nil:
		badRequest(c.w, "Некорректная структура запроса: dateTo (field required)")

		return
	}

	from, errFrom := time.Parse(time.DateOnly, *in.Data.DateFrom)
	to, errTo := time.Parse(time.DateOnly, *in.Data.DateTo)

	ad := &c.st.advertising

	switch {
	case errFrom != nil || errTo != nil:
		writeRefusal(c.w, refusalDateFormat)

		return
	case to.Before(from):
		writeRefusal(c.w, refusalDateOrder)

		return
	case ad.oldest != "" && *in.Data.DateFrom < ad.oldest:
		writeRefusal(c.w, refusalTooOld)

		return
	}

	now := c.st.clock.Now()
	if ad.active(now) >= maxActiveReports {
		ad.refused++

		writeRefusal(c.w, refusalTooManyReports)

		return
	}

	r := &report{
		id: fmt.Sprintf("00000000-0000-4000-8000-%012d", len(ad.reports)+1), from: *in.Data.DateFrom, to: *in.Data.DateTo, asked: now,
		seconds: defaultReportSeconds, omit: ad.omit,
	}

	if ad.seconds > 0 {
		r.seconds = ad.seconds
	}

	for day := range ad.failed {
		r.fails = r.fails || day >= r.from && day <= r.to
	}

	for _, row := range ad.rows {
		if row.day >= r.from && row.day <= r.to {
			r.rows = append(r.rows, row)
		}
	}

	ad.reports = append(ad.reports, r)
	ad.most = max(ad.most, ad.active(now))

	c.json(http.StatusOK, map[string]any{"data": map[string]any{"reportId": r.id}})
}

// reportNumber reads the report's number of a request: the number, or false after the refusal has been answered (a number that is
// not a UUID is a 400, as the description file's example shows).
func (c *call) reportNumber() (string, bool) {
	var in struct {
		Data *struct {
			ReportID *string `json:"reportId"`
		} `json:"data"`
	}

	if !c.body(&in) {
		return "", false
	}

	if in.Data == nil || in.Data.ReportID == nil {
		badRequest(c.w, "Некорректная структура запроса: reportId (field required)")

		return "", false
	}

	if problem := uuidProblem(*in.Data.ReportID); problem != "" {
		badRequest(c.w, "Некорректная структура запроса: reportId ("+problem+")")

		return "", false
	}

	return *in.Data.ReportID, true
}

// uuidProblem says what is wrong with a text that should be a UUID, in the words of the description file's example, and gives ""
// for a UUID.
func uuidProblem(text string) string {
	if len(text) != 36 {
		return fmt.Sprintf("invalid UUID length: %d", len(text))
	}

	for i, r := range text {
		dash := i == 8 || i == 13 || i == 18 || i == 23
		hex := strings.ContainsRune("0123456789abcdefABCDEF", r)

		if dash == hex {
			return "invalid UUID format"
		}
	}

	return ""
}

// reportStatus answers status/get: the report's status, when it was asked and, when it finished, when, and its words when it failed.
func (c *call) reportStatus() {
	id, ok := c.reportNumber()
	if !ok {
		return
	}

	r := c.st.advertising.reportOf(id)
	if r == nil {
		writeRefusal(c.w, refusalReportUnknown)

		return
	}

	type data struct {
		Status        string `json:"status"`
		RequestAt     string `json:"requestAt"`
		FinishedAt    string `json:"finishedAt,omitempty"`
		FailedMessage string `json:"failedMessage,omitempty"`
	}

	now := c.st.clock.Now()
	out := data{Status: r.statusAt(now), RequestAt: stamp(r.asked)}

	if out.Status == reportDone || out.Status == reportFailed {
		out.FinishedAt = stamp(r.finishedAt())
	}

	if out.Status == reportFailed {
		out.FailedMessage = refusalGeneration.message
	}

	c.json(http.StatusOK, map[string]any{"data": out})
}

// reportFile answers file/get: the Excel file of a finished report, kept 30 days; before it is done, or when it failed, the
// description file's two 422 answers.
func (c *call) reportFile() {
	id, ok := c.reportNumber()
	if !ok {
		return
	}

	r := c.st.advertising.reportOf(id)
	if r == nil {
		writeRefusal(c.w, refusalReportUnknown)

		return
	}

	now := c.st.clock.Now()

	switch {
	case now.Sub(r.asked) > reportKept:
		writeRefusal(c.w, refusalFileGone)
	case r.statusAt(now) == reportFailed:
		writeRefusal(c.w, refusalGeneration)
	case r.statusAt(now) != reportDone:
		writeRefusal(c.w, refusalNotReady)
	default:
		c.w.Header().Set("Content-Type", "application/octet-stream")
		c.w.WriteHeader(http.StatusOK)
		_, _ = c.w.Write(r.file())
	}
}
