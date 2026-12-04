package megamarket

import (
	"context"
	"errors"
	"io"
	"net/http"
	"slices"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/megamarket/mmapi/report"
)

// The part advertising.read of Мегамаркет (Plan 16, section D; MMC = .agents/research/megamarket-official-documents-check-2026-12-04.md,
// F, I and J15 to J18): the advertising report «Отчет по продвижению», the only report Мегамаркет's API gives. Three methods of the
// Report file make and give it: report/v1/ads/create asks for it (the one method that asks Мегамаркет to make something: a file of
// the seller's own data, nothing of the seller's changes, MMC I), report/v1/status/get says how far it is (NEW, PENDING, PROCESSING,
// FAILED or DONE), and report/v1/file/get gives its Excel file, which is read by the one Excel reader of the wyo server
// (adapterkit.Sheet), in advertising_read.go.
//
// One report is made for one day, because a row of the file has no day of its own (MMC F3, J17: «за выбранный период»), and one
// report of an account at a time is asked, well under the five active ones Мегамаркет allows (MMC F2): a window of days is read one
// day after another, each report asked, looked at until it is done and fetched before the next is asked. The engine reads the recent
// seven days again once a day and the 12 months before them once (Description.Advertising).
//
// Not sourced, and the adapter's cautious choice: how far back a report may start (MMC J16), so that a refusal of ads/create for its
// dates ends the history in Мегамаркет's words and a window whose older days are refused is given with the newer ones; whether a past
// day's numbers change (MMC J17), so the recent seven days are read again every day; which number «ID товара из объявления» is (MMC
// J18), so it is given as both the card's number and the article.

// The paths of the three methods, as the Report file writes them.
const (
	pathReportCreate = "/api/merchantIntegration/report/v1/ads/create"
	pathReportStatus = "/api/merchantIntegration/report/v1/status/get"
	pathReportFile   = "/api/merchantIntegration/report/v1/file/get"
)

const (
	// adsLookWait is the wait before each look at a report that is being made. The three methods spend the account's one budget
	// (groupAccount, Plan 16 section F), so a call of the report never comes closer to a call of the orders than that budget allows;
	// the looks are spaced further by this wait, given to the adapter as Options.Wait so that a test's made-up clock moves with it.
	// Мегамаркет writes no limit for the three methods but the five active reports (MMC F2, H1), so the wait is the adapter's choice.
	adsLookWait = 5 * time.Second

	// adsMaxLooks is how many looks at one report the adapter makes before it gives up and the reading comes back at its next moment:
	// 120 looks, five seconds apart, are ten minutes.
	adsMaxLooks = 120

	// adsWindowDays and adsRecentDays are how many days one reading of the engine asks for and how many of the latest are read again
	// every day: a window is a week of reports, one after another. A report of seven days could not be made, because a row of the
	// file gives no day of its own.
	adsWindowDays = 7
	adsRecentDays = 7

	// adsMostDays is the most days a call is made to read, as every reading of advertising of the wyo server is limited (the
	// contract suite asks for 31): the engine asks no more than adsWindowDays.
	adsMostDays = 62

	// adsHistory is how far back the history is read, a year.
	adsHistory = 365 * 24 * time.Hour

	// adsCurrency is the currency of every amount of the report: its columns are in roubles («Оплата бонусами, ₽»).
	adsCurrency = "RUB"
)

// The refusal codes of the advertising report. The text of each is marketplace.megamarket.refusal.<code> of messages/ru.json.
const (
	// codeReportFailed is a report whose status is FAILED: params text, Мегамаркет's words (failedMessage).
	codeReportFailed = "report_failed"

	// codeReportNotReady is a report that is not done after adsMaxLooks looks: params looks.
	codeReportNotReady = "report_not_ready"

	// codeReportUnreadable is a file the adapter cannot read: params row, the number of the row at fault, and reason, the reader's
	// code, each when there is one. It never holds a value of the file.
	codeReportUnreadable = "report_unreadable"
)

// advertisingKinds are the words of «Классификатор» of the financial report for the money of advertising: «Услуги рекламодателю
// (ЛКР)» and, from the picture of the cabinet's page, «технические услуги по продвижению карточки товара» (MMC G3, which writes the
// second one in lower case and gives no explanation of either; the second is an inference). The financial report holds the billed
// advertising, so the report's spend is shown beside it and never counted again (Description.Advertising.InMoneyDocument).
var advertisingKinds = []string{"Услуги рекламодателю (ЛКР)", "Технические услуги по продвижению карточки товара"}

// describeAdvertising adds the part of the advertising (Plan 16, section D) to the description: windows of a week, a history of 12
// months, the recent week read again every day, and the billed spend in the money document, which the owner loads.
func describeAdvertising(d *marketplace.Description) {
	d.Capabilities = append(d.Capabilities, marketplace.AdvertisingRead)
	d.Advertising = marketplace.AdvertisingOf{
		WindowDays: adsWindowDays, History: adsHistory, RecentDays: adsRecentDays, InMoneyDocument: true, Kinds: slices.Clone(advertisingKinds),
	}
}

// advertisingRoutes are the methods of the advertising report: three POSTs, the token in the header. None writes anything of the
// seller's; ads/create only asks for a report file to be made.
func advertisingRoutes() []marketplace.Route {
	return []marketplace.Route{
		{Method: http.MethodPost, Template: pathReportCreate, Group: groupAccount},
		{Method: http.MethodPost, Template: pathReportStatus, Group: groupAccount},
		{Method: http.MethodPost, Template: pathReportFile, Group: groupAccount},
	}
}

// reportClient is the client of the generated Report package, on the engine's Conn.
func (a *Adapter) reportClient(conn marketplace.Conn) (*report.ClientWithResponses, error) {
	return report.NewClientWithResponses(marketplace.Origin(a.opts.TestBase, host), report.WithHTTPClient(conn.Doer))
}

var errAdsWindow = errors.New("the days of a window of advertising are two days, the first not after the last, at most 62 apart")

// Advertising implements marketplace.AdvertisingReader: the report of each day from to to (both included, at most a week), the
// newest first, each report asked, looked at until it is done and fetched before the next is asked, so that one report of the account
// is made at a time. A day Мегамаркет refuses for its age ends the window: the days read before it are given and the next window,
// which starts at that day, is the refusal that ends the history; a window whose first day is refused is that refusal.
func (a *Adapter) Advertising(ctx context.Context, conn marketplace.Conn, from, to string) (marketplace.AdvertisingWindow, error) {
	days, err := adsDaysOf(from, to)
	if err != nil {
		return marketplace.AdvertisingWindow{}, err
	}

	client, err := a.reportClient(conn)
	if err != nil {
		return marketplace.AdvertisingWindow{}, err
	}

	var window adsWindow

	for _, day := range days {
		file, err := a.dayReport(ctx, client, day)

		var refusal *marketplace.Refusal
		if errors.As(err, &refusal) && refusal.Code == marketplace.AdvertisingTooOld && len(window.days) > 0 {
			break
		}

		if err != nil {
			return marketplace.AdvertisingWindow{}, err
		}

		read, err := readAdsDay(file, day)
		if err != nil {
			return marketplace.AdvertisingWindow{}, err
		}

		window.add(read)
	}

	return window.result(), nil
}

// adsDaysOf lists the days from to to, the newest first.
func adsDaysOf(from, to string) ([]string, error) {
	first, errFrom := time.Parse(time.DateOnly, from)
	last, errTo := time.Parse(time.DateOnly, to)

	if errFrom != nil || errTo != nil || last.Before(first) || last.Sub(first) >= adsMostDays*24*time.Hour {
		return nil, errAdsWindow
	}

	var days []string

	for day := last; !day.Before(first); day = day.AddDate(0, 0, -1) {
		days = append(days, day.Format(time.DateOnly))
	}

	return days, nil
}

// dayReport makes the report of one day by the one loop of every report a marketplace makes on request (adapterkit.Report): it asks
// for it, looks at it until it is done and fetches its file, waiting adsLookWait before each look.
func (a *Adapter) dayReport(ctx context.Context, client *report.ClientWithResponses, day string) ([]byte, error) {
	return adapterkit.Report(ctx, adapterkit.ReportCalls{
		Start: func(ctx context.Context) (string, time.Duration, error) {
			id, err := a.askForReport(ctx, client, day)

			return id, 0, err
		},
		Look: func(ctx context.Context, id string) (adapterkit.ReportLook, error) {
			return a.lookAtReport(ctx, client, id)
		},
		Fetch: func(ctx context.Context, id string) ([]byte, error) {
			return a.fetchReport(ctx, client, id)
		},
		Wait:     a.opts.Wait,
		MinWait:  adsLookWait,
		MaxWait:  adsLookWait,
		Looks:    adsMaxLooks,
		NotReady: &marketplace.Refusal{Code: codeReportNotReady, Params: map[string]any{"looks": adsMaxLooks}},
	})
}

// reportNumber reads a report's number, as the generated client wants it.
func reportNumber(id string) (openapi_types.UUID, error) {
	var number openapi_types.UUID

	return number, number.UnmarshalText([]byte(id))
}

// askForReport asks for the report of one day (dateFrom and dateTo are that day) and gives its number. An answer of 422 is a refusal
// of the dates: the adapter sends valid ones, so the only dates Мегамаркет can refuse are those further back than it gives, and the
// refusal ends the history (the adapter's cautious choice: how far back a report reaches is not documented, MMC J16).
func (a *Adapter) askForReport(ctx context.Context, client *report.ClientWithResponses, day string) (string, error) {
	date, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return "", err
	}

	var body report.CreateReportRequestJSONRequestBody

	body.Data.DateFrom, body.Data.DateTo = openapi_types.Date{Time: date}, openapi_types.Date{Time: date}

	res, err := client.CreateReportRequestWithResponse(ctx, &report.CreateReportRequestParams{}, body)
	if err != nil {
		return "", err
	}

	switch {
	case res.StatusCode() == http.StatusUnprocessableEntity:
		_, text := a.ErrorOf(res.StatusCode(), res.Body)

		return "", &marketplace.Refusal{
			Code: marketplace.AdvertisingTooOld, Status: res.StatusCode(), Params: map[string]any{"text": adapterkit.Cut(text)},
		}
	case res.StatusCode() != http.StatusOK:
		return "", refusalOf(res.StatusCode(), res.Body, pathReportCreate)
	case res.JSON200 == nil || res.JSON200.Data == nil || res.JSON200.Data.ReportId == nil:
		return "", adsUnreadable(0, "")
	}

	return res.JSON200.Data.ReportId.String(), nil
}

// lookAtReport says how far a report is: done (with its number, which the file is fetched by), not yet, or failed, in Мегамаркет's
// words.
func (a *Adapter) lookAtReport(ctx context.Context, client *report.ClientWithResponses, id string) (adapterkit.ReportLook, error) {
	number, err := reportNumber(id)
	if err != nil {
		return adapterkit.ReportLook{}, err
	}

	var body report.GetReportStatusJSONRequestBody

	body.Data.ReportId = number

	res, err := client.GetReportStatusWithResponse(ctx, &report.GetReportStatusParams{}, body)
	if err != nil {
		return adapterkit.ReportLook{}, err
	}

	if res.StatusCode() != http.StatusOK {
		return adapterkit.ReportLook{}, refusalOf(res.StatusCode(), res.Body, pathReportStatus)
	}

	if res.JSON200 == nil || res.JSON200.Data == nil {
		return adapterkit.ReportLook{}, adsUnreadable(0, "")
	}

	switch data := res.JSON200.Data; data.Status {
	case "DONE":
		return adapterkit.ReportLook{Done: true, File: id}, nil
	case "FAILED":
		return adapterkit.ReportLook{}, &marketplace.Refusal{
			Code: codeReportFailed, Params: map[string]any{"text": adapterkit.Cut(adapterkit.Value(data.FailedMessage))},
		}
	case "NEW", "PENDING", "PROCESSING":
		return adapterkit.ReportLook{}, nil
	default:
		return adapterkit.ReportLook{}, adsUnreadable(0, "")
	}
}

// fetchReport downloads the file of a finished report, through the same caller as every other call. The file is read to one byte
// more than the reader of the Excel files takes, so that one that is too large is refused by that reader and never held whole.
func (a *Adapter) fetchReport(ctx context.Context, client *report.ClientWithResponses, id string) ([]byte, error) {
	number, err := reportNumber(id)
	if err != nil {
		return nil, err
	}

	var body report.GetReportFileJSONRequestBody

	body.Data.ReportId = number

	res, err := client.GetReportFile(ctx, &report.GetReportFileParams{}, body)
	if err != nil {
		return nil, err
	}

	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		answer, _ := io.ReadAll(io.LimitReader(res.Body, adsMaxRefusal))

		return nil, refusalOf(res.StatusCode, answer, pathReportFile)
	}

	return io.ReadAll(io.LimitReader(res.Body, adapterkit.SheetMaxFileBytes+1))
}

// adsMaxRefusal is the most of an error's body the adapter reads.
const adsMaxRefusal = 64 << 10

// adsUnreadable is the refusal of a file or an answer the adapter cannot read: the number of the row at fault (0 when it is not one
// row's) and the reader's code of the fault (empty when it has none), never a value.
func adsUnreadable(row int, reason string) *marketplace.Refusal {
	params := map[string]any{}

	if row > 0 {
		params["row"] = row
	}

	if reason != "" {
		params["reason"] = reason
	}

	return &marketplace.Refusal{Code: codeReportUnreadable, Params: params}
}
