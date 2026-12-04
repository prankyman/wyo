package megamarket_test

import (
	"bytes"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/adapterkit"
)

// The three methods of the Report file and their answers in Мегамаркет's words (the examples of docs_report_openapi.yaml).
const (
	pathReportCreate = "/api/merchantIntegration/report/v1/ads/create"
	pathReportStatus = "/api/merchantIntegration/report/v1/status/get"
	pathReportFile   = "/api/merchantIntegration/report/v1/file/get"

	bodyTooManyReports = `{"errors":[{"code":"tooManyRequests","message":"Превышено допустимое количество активных запросов на формирование отчетов"}]}`
	bodyFileGone       = `{"errors":[{"code":"notFound","message":"Файл не найден или был удален, срок хранения файла после его создания составляет 30 дней."}]}`
	bodyReportUnknown  = `{"errors":[{"code":"notFound","message":"Отчет с указанным reportId не найден"}]}`
	bodyNotReady       = `{"errors":[{"code":"reportIsNotReady","message":"Файл с отчётом ещё не сформирован"}]}`
	bodyReportFailed   = `{"errors":[{"code":"reportGenerationError","message":"Ошибка при формировании отчёта, повторите запрос на формирование отчёта"}]}`
)

// reportDay is a day of the report the tests ask for: after 1 August 2024, so the file holds the three kinds of payment.
const reportDay = "2026-09-30"

// The columns of the file, as «Состав отчета» of the description lists them (MMC F3): the new layout, and the old one that has
// «Расход» in place of the three payments.
var (
	columnsFrom2024 = []string{
		"Название кампании", "Тип объявления", "Название товара", "Название категории", "Поисковый запрос", "Показы", "Клики", "CTR, %",
		"Добавление в корзину", "Продажи", "Продажи (шт)", "ДРР", "CR, %", "CPM", "CPC", "CR Корзина, %", "Оплата бонусами, ₽",
		"Предоплата, ₽", "Оплата по взаимозачету, ₽", "Текущий статус объявления", "ID товара из объявления", "ID категории",
		"ID объявления", "ID кампании", "Период от", "Период до",
	}
	columnsBefore2024 = slices.Concat(columnsFrom2024[:16], []string{"Расход"}, columnsFrom2024[17+3-1:])
)

// adRow is one row of the control call /__control/campaigns: what one search phrase of one advertisement did on one day.
func adRow(day, query string, more map[string]any) map[string]any {
	row := map[string]any{
		"day": day, "campaignId": "5001", "campaignName": "Весенняя", "adId": "7001", "adKind": "Поиск", "productId": "600000000001",
		"productName": "Чайник", "categoryId": "301", "categoryName": "Посуда", "query": query, "shows": 1000, "clicks": 50, "toCart": 10,
		"salesCount": 4, "salesSum": "6000.00", "bonus": "10.50", "prepaid": "100.00", "offset": "20.25", "spend": "130.75",
		"status": "Активно",
	}

	for name, value := range more {
		row[name] = value
	}

	return row
}

// campaigns gives the fake the rows the next reports are made of.
func (r *rig) campaigns(rows ...map[string]any) {
	r.t.Helper()

	r.control("campaigns", map[string]any{"rows": rows}, nil)
}

// bytesOf makes a POST like post does and gives the answer's status and its body as it came.
func (r *rig) bytesOf(path string, body any) (int, []byte) {
	r.t.Helper()

	r.tick()

	headers, text := r.withToken(path, body)

	req, err := http.NewRequestWithContext(r.t.Context(), http.MethodPost, r.srv.URL+path, strings.NewReader(text))
	if err != nil {
		r.t.Fatalf("request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")

	for name, value := range headers {
		req.Header.Set(name, value)
	}

	res, err := r.srv.Client().Do(req)
	if err != nil {
		r.t.Fatalf("POST %s: %v", path, err)
	}

	defer func() { _ = res.Body.Close() }()

	raw, err := io.ReadAll(res.Body)
	if err != nil {
		r.t.Fatalf("read: %v", err)
	}

	if res.StatusCode == http.StatusOK && res.Header.Get("Content-Type") != "application/octet-stream" && strings.HasSuffix(path, "/file/get") {
		r.t.Fatalf("the file came as %q, want application/octet-stream", res.Header.Get("Content-Type"))
	}

	return res.StatusCode, raw
}

// create asks for the report of the days from to to and gives its number.
func (r *rig) create(from, to string) string {
	r.t.Helper()

	var out struct {
		Data struct {
			ReportID string `json:"reportId"`
		} `json:"data"`
	}

	r.answer(pathReportCreate, map[string]any{"data": map[string]any{"dateFrom": from, "dateTo": to}}, &out)

	if len(out.Data.ReportID) != 36 {
		r.t.Fatalf("the report's number is %q, want a UUID", out.Data.ReportID)
	}

	return out.Data.ReportID
}

// status reads the state of a report: its status, the time it was asked and the time it finished (empty before), and its words when
// it failed.
func (r *rig) status(id string) (status, finished, failed string) {
	r.t.Helper()

	var out struct {
		Data struct {
			Status        string `json:"status"`
			RequestAt     string `json:"requestAt"`
			FinishedAt    string `json:"finishedAt"`
			FailedMessage string `json:"failedMessage"`
		} `json:"data"`
	}

	r.answer(pathReportStatus, map[string]any{"data": map[string]any{"reportId": id}}, &out)

	if _, err := time.Parse(time.RFC3339, out.Data.RequestAt); err != nil {
		r.t.Fatalf("requestAt is %q: %v", out.Data.RequestAt, err)
	}

	return out.Data.Status, out.Data.FinishedAt, out.Data.FailedMessage
}

// sheet reads the first sheet of a report file with the one Excel reader of the wyo server.
func sheetOf(t *testing.T, file []byte) [][]string {
	t.Helper()

	var rows [][]string

	err := adapterkit.Sheet(file, func(_ int, cells []string) error {
		rows = append(rows, cells)

		return nil
	})
	if err != nil {
		t.Fatalf("the file is no workbook: %v", err)
	}

	return rows
}

// column gives the value of a row under a title of the file's header.
func column(t *testing.T, header, row []string, title string) string {
	t.Helper()

	at := slices.Index(header, title)
	if at < 0 {
		t.Fatalf("the file has no column %q: %q", title, header)
	}

	if at >= len(row) {
		return ""
	}

	return row[at]
}

func TestAReportMovesFromNewThroughProcessingToDoneOnTheClock(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.campaigns(adRow(reportDay, "чайник", nil))

	id := r.create(reportDay, reportDay)

	asked := r.clock.Now()

	if status, finished, _ := r.status(id); status != "NEW" || finished != "" {
		t.Fatalf("a second after it was asked, the report is %s finished at %q, want NEW and not finished", status, finished)
	}

	r.clock.Advance(3 * time.Second)

	if status, _, _ := r.status(id); status != "PROCESSING" {
		t.Fatalf("five seconds after it was asked, the report is %s, want PROCESSING", status)
	}

	r.clock.Advance(10 * time.Second)

	status, finished, failed := r.status(id)
	if status != "DONE" || failed != "" {
		t.Fatalf("sixteen seconds after it was asked, the report is %s (%q), want DONE", status, failed)
	}

	// It finished ten seconds after it was asked, the fake's choice (Мегамаркет does not say how long a report takes).
	at, err := time.Parse(time.RFC3339, finished)
	if err != nil || !at.Equal(asked.Add(10*time.Second)) {
		t.Fatalf("finishedAt is %q (%v), want ten seconds after the report was asked", finished, err)
	}
}

func TestAReportThatTakesAsLongAsTheTestSaysIsNotDoneBefore(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.campaigns(adRow(reportDay, "чайник", nil))
	r.control("campaigns", map[string]any{"seconds": 60}, nil)

	id := r.create(reportDay, reportDay)
	r.clock.Advance(40 * time.Second)

	if status, _, _ := r.status(id); status != "PROCESSING" {
		t.Fatalf("forty seconds into a report of sixty, the status is %s, want PROCESSING", status)
	}

	r.clock.Advance(20 * time.Second)

	if status, _, _ := r.status(id); status != "DONE" {
		t.Fatalf("sixty seconds into a report of sixty, the status is %s, want DONE", status)
	}
}

func TestASixthActiveReportIsRefusedAs429AndAFinishedOneFreesItsPlace(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.campaigns(adRow(reportDay, "чайник", nil))

	for range 5 {
		r.create(reportDay, reportDay)
	}

	refused(t, r.post(pathReportCreate, map[string]any{"data": map[string]any{"dateFrom": reportDay, "dateTo": reportDay}}),
		http.StatusTooManyRequests, bodyTooManyReports)

	r.clock.Advance(time.Minute)
	r.create(reportDay, reportDay)
}

func TestAFileIsGivenWhenTheReportIsDoneAndIsGoneAfterThirtyDays(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.campaigns(adRow(reportDay, "чайник", nil))

	id := r.create(reportDay, reportDay)
	ask := map[string]any{"data": map[string]any{"reportId": id}}

	status, raw := r.bytesOf(pathReportFile, ask)
	if status != http.StatusUnprocessableEntity || strings.TrimSpace(string(raw)) != bodyNotReady {
		t.Fatalf("the file of a report not done answered %d %s, want 422 %s", status, raw, bodyNotReady)
	}

	r.clock.Advance(time.Minute)

	status, raw = r.bytesOf(pathReportFile, ask)
	if status != http.StatusOK || !bytes.HasPrefix(raw, []byte("PK")) {
		t.Fatalf("the file of a report done answered %d (%d bytes), want 200 and a workbook", status, len(raw))
	}

	r.clock.Advance(29 * 24 * time.Hour)

	if status, _ = r.bytesOf(pathReportFile, ask); status != http.StatusOK {
		t.Fatalf("the file of a report 29 days old answered %d, want 200", status)
	}

	r.clock.Advance(2 * 24 * time.Hour)

	status, raw = r.bytesOf(pathReportFile, ask)
	if status != http.StatusNotFound || strings.TrimSpace(string(raw)) != bodyFileGone {
		t.Fatalf("the file of a report 31 days old answered %d %s, want 404 %s", status, raw, bodyFileGone)
	}
}

func TestAReportThatFailsSaysSoAndGivesNoFile(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.campaigns(adRow(reportDay, "чайник", nil))
	r.control("campaigns", map[string]any{"failed": []string{reportDay}}, nil)

	id := r.create(reportDay, reportDay)
	r.clock.Advance(time.Minute)

	status, finished, failed := r.status(id)
	if status != "FAILED" || finished == "" || failed != "Ошибка при формировании отчёта, повторите запрос на формирование отчёта" {
		t.Fatalf("the report is %s finished at %q with %q, want FAILED with Мегамаркет's words", status, finished, failed)
	}

	code, raw := r.bytesOf(pathReportFile, map[string]any{"data": map[string]any{"reportId": id}})
	if code != http.StatusUnprocessableEntity || strings.TrimSpace(string(raw)) != bodyReportFailed {
		t.Fatalf("the file of a report that failed answered %d %s, want 422 %s", code, raw, bodyReportFailed)
	}
}

func TestARequestThatCannotBeUsedIsRefusedInMegamarketsWords(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.campaigns(adRow(reportDay, "чайник", nil))
	r.control("campaigns", map[string]any{"oldest": "2026-01-01"}, nil)

	cases := []struct {
		name   string
		path   string
		body   any
		status int
		want   string
	}{
		{
			name: "a date that is not a date", path: pathReportCreate, status: http.StatusUnprocessableEntity,
			body: map[string]any{"data": map[string]any{"dateFrom": "30.09.2026", "dateTo": reportDay}},
			want: `{"errors":[{"code":"validationError","message":"Указан некорректный формат дат dateTo или/и dateFrom"}]}`,
		},
		{
			name: "the end before the start", path: pathReportCreate, status: http.StatusUnprocessableEntity,
			body: map[string]any{"data": map[string]any{"dateFrom": reportDay, "dateTo": "2026-09-29"}},
			want: `{"errors":[{"code":"validationError","message":"Указан некорректный интервал дат: dateTo не может быть раньше dateFrom"}]}`,
		},
		{
			name: "a day before the oldest the fake gives", path: pathReportCreate, status: http.StatusUnprocessableEntity,
			body: map[string]any{"data": map[string]any{"dateFrom": "2025-12-31", "dateTo": "2025-12-31"}},
			want: `{"errors":[{"code":"validationError","message":"Указан некорректный интервал дат: отчёт за этот период недоступен"}]}`,
		},
		{
			name: "no end date", path: pathReportCreate, status: http.StatusBadRequest,
			body: map[string]any{"data": map[string]any{"dateFrom": reportDay}},
			want: `{"errors":[{"code":"badRequest","message":"Некорректная структура запроса: dateTo (field required)"}]}`,
		},
		{
			name: "a number that is no UUID", path: pathReportStatus, status: http.StatusBadRequest,
			body: map[string]any{"data": map[string]any{"reportId": "not-a-uuid"}},
			want: `{"errors":[{"code":"badRequest","message":"Некорректная структура запроса: reportId (invalid UUID length: 10)"}]}`,
		},
		{
			name: "a report that was never asked", path: pathReportStatus, status: http.StatusNotFound,
			body: map[string]any{"data": map[string]any{"reportId": "3fa85f64-5717-4562-b3fc-2c963f66afa6"}}, want: bodyReportUnknown,
		},
		{
			name: "the file of a report that was never asked", path: pathReportFile, status: http.StatusNotFound,
			body: map[string]any{"data": map[string]any{"reportId": "3fa85f64-5717-4562-b3fc-2c963f66afa6"}}, want: bodyReportUnknown,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, raw := r.bytesOf(tc.path, tc.body)
			if status != tc.status || strings.TrimSpace(string(raw)) != tc.want {
				t.Fatalf("answered %d %s, want %d %s", status, raw, tc.status, tc.want)
			}
		})
	}
}

func TestTheFileHoldsTheColumnsOfTheDescriptionAndOneRowForEachAdvertisementAndPhrase(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.campaigns(
		adRow(reportDay, "чайник", nil),
		adRow(reportDay, "чайник электрический", map[string]any{"shows": 200, "clicks": 20, "toCart": 2, "salesCount": 1, "salesSum": "1500.00"}),
		adRow(reportDay, "кружка", map[string]any{"adId": "7002", "productId": "600000000002", "productName": "Кружка"}),
		adRow(reportDay, "", map[string]any{"campaignId": "5002", "campaignName": "Без товара", "adId": "7003", "productId": "", "productName": ""}),
		adRow("2026-09-29", "чайник", nil),
	)

	id := r.create(reportDay, reportDay)
	r.clock.Advance(time.Minute)

	status, raw := r.bytesOf(pathReportFile, map[string]any{"data": map[string]any{"reportId": id}})
	if status != http.StatusOK {
		t.Fatalf("the file answered %d %s", status, raw)
	}

	rows := sheetOf(t, raw)
	if len(rows) != 5 || !slices.Equal(rows[0], columnsFrom2024) {
		t.Fatalf("the file holds %d rows under %q, want a header of the description's columns and four rows of the day asked", len(rows), rows[0])
	}

	header := rows[0]

	type phrase struct{ campaign, ad, query, shows, spendBonus, prepaid, offset, period string }

	var got []phrase

	for _, row := range rows[1:] {
		got = append(got, phrase{
			campaign: column(t, header, row, "ID кампании"), ad: column(t, header, row, "ID объявления"),
			query: column(t, header, row, "Поисковый запрос"), shows: column(t, header, row, "Показы"),
			spendBonus: column(t, header, row, "Оплата бонусами, ₽"), prepaid: column(t, header, row, "Предоплата, ₽"),
			offset: column(t, header, row, "Оплата по взаимозачету, ₽"),
			period: column(t, header, row, "Период от") + ".." + column(t, header, row, "Период до"),
		})
	}

	// The rows are in the order of the campaign, the advertisement and the phrase; the row of 29 September is not in a report of the 30th.
	want := []phrase{
		{"5001", "7001", "чайник", "1000", "10.5", "100", "20.25", reportDay + ".." + reportDay},
		{"5001", "7001", "чайник электрический", "200", "10.5", "100", "20.25", reportDay + ".." + reportDay},
		{"5001", "7002", "кружка", "1000", "10.5", "100", "20.25", reportDay + ".." + reportDay},
		{"5002", "7003", "", "1000", "10.5", "100", "20.25", reportDay + ".." + reportDay},
	}

	if !slices.Equal(got, want) {
		t.Fatalf("the rows are\n%v\nwant\n%v", got, want)
	}

	first := rows[1]
	for title, value := range map[string]string{
		"Название кампании": "Весенняя", "Тип объявления": "Поиск", "Название товара": "Чайник", "Название категории": "Посуда",
		"Клики": "50", "Добавление в корзину": "10", "Продажи": "6000", "Продажи (шт)": "4", "ID товара из объявления": "600000000001",
		"ID категории": "301", "Текущий статус объявления": "Активно",
		// The numbers the description says wyo never reads, counted from the row's own numbers: 50 of 1000 is 5 %.
		"CTR, %": "5", "CR, %": "8",
	} {
		if got := column(t, header, first, title); got != value {
			t.Errorf("%s of the first row is %q, want %q", title, got, value)
		}
	}
}

func TestAReportOfSeveralDaysGivesOneRowForEachAdvertisementAndPhraseOfThemAll(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.campaigns(adRow("2026-09-29", "чайник", nil), adRow(reportDay, "чайник", map[string]any{"shows": 500, "bonus": "1.00"}))

	id := r.create("2026-09-29", reportDay)
	r.clock.Advance(time.Minute)

	_, raw := r.bytesOf(pathReportFile, map[string]any{"data": map[string]any{"reportId": id}})
	rows := sheetOf(t, raw)

	if len(rows) != 2 {
		t.Fatalf("the file holds %d rows, want a header and one row", len(rows))
	}

	for title, want := range map[string]string{
		"Показы": "1500", "Оплата бонусами, ₽": "11.5", "Предоплата, ₽": "200", "Период от": "2026-09-29", "Период до": reportDay,
	} {
		if got := column(t, rows[0], rows[1], title); got != want {
			t.Errorf("%s is %q, want %q", title, got, want)
		}
	}
}

func TestAReportBeforeAugust2024HoldsTheSpendInOneColumnAndNoPaymentsAndTheOtherWayAfter(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.campaigns(adRow("2024-07-31", "чайник", nil), adRow("2024-08-01", "чайник", nil))

	cases := []struct {
		name    string
		day     string
		columns []string
		spend   map[string]string
	}{
		{
			name: "the day before the change", day: "2024-07-31", columns: columnsBefore2024,
			spend: map[string]string{"Расход": "130.75"},
		},
		{
			name: "the day of the change", day: "2024-08-01", columns: columnsFrom2024,
			spend: map[string]string{"Оплата бонусами, ₽": "10.5", "Предоплата, ₽": "100", "Оплата по взаимозачету, ₽": "20.25"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			id := r.create(tc.day, tc.day)
			r.clock.Advance(time.Minute)

			_, raw := r.bytesOf(pathReportFile, map[string]any{"data": map[string]any{"reportId": id}})
			rows := sheetOf(t, raw)

			if !slices.Equal(rows[0], tc.columns) || len(rows) != 2 {
				t.Fatalf("the file holds %d rows under %q, want %q", len(rows), rows[0], tc.columns)
			}

			for title, want := range tc.spend {
				if got := column(t, rows[0], rows[1], title); got != want {
					t.Errorf("%s is %q, want %q", title, got, want)
				}
			}
		})
	}
}

func TestAColumnTheTestLeavesOutIsNotInTheFile(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.campaigns(adRow(reportDay, "чайник", nil))
	r.control("campaigns", map[string]any{"omit": []string{"Клики", "Расход"}}, nil)

	id := r.create(reportDay, reportDay)
	r.clock.Advance(time.Minute)

	_, raw := r.bytesOf(pathReportFile, map[string]any{"data": map[string]any{"reportId": id}})
	header := sheetOf(t, raw)[0]

	if slices.Contains(header, "Клики") || !slices.Contains(header, "Показы") || len(header) != len(columnsFrom2024)-1 {
		t.Fatalf("the header is %q, want the description's columns without «Клики»", header)
	}
}

func TestACampaignsControlCallThatCannotBeUsedIsRefusedAndChangesNothing(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.campaigns(adRow(reportDay, "чайник", nil))

	cases := []struct {
		name string
		in   map[string]any
	}{
		{name: "a field it does not know", in: map[string]any{"no_such_field": 1}},
		{name: "a day that is no day", in: map[string]any{"rows": []map[string]any{adRow("30.09.2026", "чайник", nil)}}},
		{name: "a row without a campaign", in: map[string]any{"rows": []map[string]any{adRow(reportDay, "чайник", map[string]any{"campaignId": ""})}}},
		{name: "an amount that is not roubles and kopecks", in: map[string]any{"rows": []map[string]any{adRow(reportDay, "чайник", map[string]any{"bonus": "1.234"})}}},
		{name: "a negative number of shows", in: map[string]any{"rows": []map[string]any{adRow(reportDay, "чайник", map[string]any{"shows": -1})}}},
		{name: "a report that takes less than a second", in: map[string]any{"seconds": 0}},
		{name: "a day that fails and is no day", in: map[string]any{"failed": []string{"yesterday"}}},
		{name: "an oldest day that is no day", in: map[string]any{"oldest": "2026"}},
		{name: "a column that is no column of the file", in: map[string]any{"omit": []string{"Цвет"}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r.controlRefused("campaigns", tc.in)
		})
	}

	// None of the refused calls changed the rows: the report still holds the one row of the setup.
	id := r.create(reportDay, reportDay)
	r.clock.Advance(time.Minute)

	_, raw := r.bytesOf(pathReportFile, map[string]any{"data": map[string]any{"reportId": id}})
	if rows := sheetOf(t, raw); len(rows) != 2 {
		t.Fatalf("the file holds %d rows after refused control calls, want the header and the one row", len(rows))
	}
}

func TestTheThreeMethodsOfTheReportNeedTheTokenAndAPostAndTheControlCallTakesOnlyAPost(t *testing.T) {
	t.Parallel()

	for _, path := range []string{pathReportCreate, pathReportStatus, pathReportFile} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()

			r := newReadyRig(t)
			r.tick()

			refused(t, r.send(http.MethodPost, path, nil, `{"data":{}}`), http.StatusUnauthorized, bodyUnauthorized)

			r.tick()

			if got := r.send(http.MethodGet, path, map[string]string{headerToken: r.token}, ""); got.status != http.StatusMethodNotAllowed {
				t.Fatalf("GET answered %d, want 405", got.status)
			}
		})
	}

	r := newReadyRig(t)

	for _, path := range []string{"campaigns", "reports"} {
		if got := r.send(http.MethodGet, "/__control/"+path, map[string]string{"Authorization": r.token}, ""); got.status != http.StatusMethodNotAllowed {
			t.Errorf("GET /__control/%s answered %d, want 405", path, got.status)
		}
	}

	r.controlRefused("reports", map[string]any{"no_such_field": 1})
}

func TestTheFakeCountsTheReportsAskedAndTheMostThatWereActiveAtOnceAndTheOnesRefusedForTheirNumber(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.campaigns(adRow(reportDay, "чайник", nil))
	r.control("campaigns", map[string]any{"seconds": 60}, nil)

	var seen struct {
		Asked   int `json:"asked"`
		Most    int `json:"most"`
		Refused int `json:"refused"`
	}

	r.control("reports", map[string]any{}, &seen)

	if seen.Asked != 0 || seen.Most != 0 || seen.Refused != 0 {
		t.Fatalf("before any report the fake says %+v, want nothing", seen)
	}

	for range 3 {
		r.create(reportDay, reportDay)
	}

	r.clock.Advance(2 * time.Minute)

	for range 5 {
		r.create(reportDay, reportDay)
	}

	r.post(pathReportCreate, map[string]any{"data": map[string]any{"dateFrom": reportDay, "dateTo": reportDay}})
	r.control("reports", map[string]any{}, &seen)

	// Eight reports were asked, five of them active together at the most, and the one over the five was refused.
	if seen.Asked != 8 || seen.Most != 5 || seen.Refused != 1 {
		t.Fatalf("the fake says %+v, want 8 asked, at most 5 active and 1 refused", seen)
	}
}
