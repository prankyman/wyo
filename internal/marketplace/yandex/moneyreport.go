package yandex

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/yandex/yandexapi"
)

// The report of a span: generateUnitedMarketplaceServicesReport asks for it (one at a time, and one in two minutes without the
// subscription «Медиум», YSM B0.6), getReportInfo says how far it is until its status is DONE or FAILED (YSM B0), and the file
// is fetched from the link the answer carries. The generated client is the one that makes the first two calls; the file is a
// link, fetched by fetchReport.

const (
	// minPoll and maxPoll bound the wait before each look at a report: it waits as long as the report says it takes
	// (estimatedGenerationTime, in milliseconds), but never less than two seconds, so that a report that says «0» is not asked
	// about in a hurry, and never more than a minute, so that one that says «an hour» is looked at.
	minPoll = 2 * time.Second
	maxPoll = time.Minute

	// maxPolls is how many looks at a report the adapter makes before it gives up and the reading comes back at its next moment:
	// a report that is not done after that long is not coming soon.
	maxPolls = 30

	// maxReportBytes is the largest file the adapter takes: the ZIP of a report of three months of a large seller.
	maxReportBytes = 128 << 20

	// reportOlderWords is what Яндекс Маркет's error of a report that asks for data older than it gives holds, in the words of its
	// error table: «Without subscription, you cannot request data older than 90 days. The dateFrom ('dateFrom') is too far in the
	// past» and «You cannot request data older than 400 days» (YSM B0.6).
	reportOlderWords = "older than"
)

// reportStart is what Яндекс Маркет answered to the request that starts a report: the status and the body, and the answer decoded.
type reportStart struct {
	status int
	body   []byte
	made   *yandexapi.GenerateReportResponse
}

// startReport asks for one report: the call of the generated client of one method, for the business the key's account belongs to.
// Every report of the adapter is made through reportOf, so that one report machinery — the request, the looks at its state, the
// file from the declared host — serves the services report of the money and the statistics reports of the advertising alike, and the
// one budget (the group «report») counts them all.
type startReport func(ctx context.Context, client *yandexapi.ClientWithResponses, business int64) (reportStart, error)

// reportFile gives the file of the report «Отчет по стоимости услуг» of the days from to to (both in it): its bytes, or nil when
// Яндекс Маркет has no data for them (the sub-status NO_DATA).
func (a *Adapter) reportFile(ctx context.Context, conn marketplace.Conn, from, to time.Time) ([]byte, error) {
	format, first, last := yandexapi.JSON, dayOf(from), dayOf(to)

	return a.reportOf(ctx, conn, "generateUnitedMarketplaceServicesReport",
		func(ctx context.Context, client *yandexapi.ClientWithResponses, business int64) (reportStart, error) {
			asked, err := client.GenerateUnitedMarketplaceServicesReportWithResponse(ctx,
				&yandexapi.GenerateUnitedMarketplaceServicesReportParams{Format: &format},
				yandexapi.GenerateUnitedMarketplaceServicesReportRequest{BusinessId: business, DateFrom: &first, DateTo: &last})
			if err != nil {
				return reportStart{}, err
			}

			return reportStart{status: asked.StatusCode(), body: asked.Body, made: asked.JSON200}, nil
		})
}

// reportOf makes one report: it is started by start (the method's name is the one named in a refusal that says the answer cannot be
// read), looked at until it is done, and its file is fetched, by the one loop of every report a marketplace makes on request
// (adapterkit.Report). It gives the file's bytes, or nil when Яндекс Маркет has no data.
func (a *Adapter) reportOf(ctx context.Context, conn marketplace.Conn, method string, start startReport) ([]byte, error) {
	business, err := a.business(ctx, conn)
	if err != nil {
		return nil, err
	}

	client, err := a.client(conn)
	if err != nil {
		return nil, err
	}

	return adapterkit.Report(ctx, adapterkit.ReportCalls{
		Start: func(ctx context.Context) (string, time.Duration, error) {
			return a.startedReport(ctx, client, business, method, start)
		},
		Look: func(ctx context.Context, id string) (adapterkit.ReportLook, error) {
			return lookAtReport(ctx, client, id)
		},
		Fetch:    func(ctx context.Context, link string) ([]byte, error) { return a.fetchReport(ctx, conn, link) },
		Wait:     a.opts.Wait,
		Looks:    maxPolls,
		MinWait:  minPoll,
		MaxWait:  maxPoll,
		NotReady: ownRefusal(codeReportNotReady, nil),
	})
}

// startedReport asks for the report and gives its number and how long Яндекс Маркет says it takes.
func (a *Adapter) startedReport(ctx context.Context, client *yandexapi.ClientWithResponses, business int64, method string, start startReport) (string, time.Duration, error) {
	asked, err := start(ctx, client, business)
	if err != nil {
		return "", 0, err
	}

	if asked.status != http.StatusOK {
		return "", 0, refusalOf(asked.status, asked.body, categoryFinance)
	}

	if asked.made == nil || asked.made.Result == nil || asked.made.Result.ReportId == "" {
		return "", 0, ownRefusal(codeAnswerUnreadable, map[string]any{"method": method})
	}

	return asked.made.Result.ReportId, estimated(asked.made.Result.EstimatedGenerationTime), nil
}

// lookAtReport looks at a report: done with the link of its file, done without data, or not yet, with the time Яндекс Маркет now says
// it takes. A report that failed, or is too large, or whose answer cannot be read, is a refusal.
func lookAtReport(ctx context.Context, client *yandexapi.ClientWithResponses, id string) (adapterkit.ReportLook, error) {
	res, err := client.GetReportInfoWithResponse(ctx, id, &yandexapi.GetReportInfoParams{})
	if err != nil {
		return adapterkit.ReportLook{}, err
	}

	if res.StatusCode() != http.StatusOK {
		return adapterkit.ReportLook{}, refusalOf(res.StatusCode(), res.Body, categoryFinance)
	}

	if res.JSON200 == nil || res.JSON200.Result == nil {
		return adapterkit.ReportLook{}, ownRefusal(codeAnswerUnreadable, map[string]any{"method": "getReportInfo"})
	}

	info := res.JSON200.Result

	switch {
	case adapterkit.Value(info.SubStatus) == yandexapi.NODATA:
		return adapterkit.ReportLook{Done: true}, nil
	case adapterkit.Value(info.SubStatus) == yandexapi.TOOLARGE:
		return adapterkit.ReportLook{}, ownRefusal(codeReportTooLarge, nil)
	case info.Status == yandexapi.ReportStatusTypeFAILED:
		return adapterkit.ReportLook{}, ownRefusal(codeReportFailed, nil)
	case info.Status == yandexapi.ReportStatusTypeDONE && adapterkit.Value(info.File) != "":
		return adapterkit.ReportLook{Done: true, File: *info.File}, nil
	case info.Status == yandexapi.ReportStatusTypeDONE:
		return adapterkit.ReportLook{}, ownRefusal(codeAnswerUnreadable, map[string]any{"method": "getReportInfo"})
	}

	var look adapterkit.ReportLook

	if info.EstimatedGenerationTime != nil {
		wait := estimated(*info.EstimatedGenerationTime)
		look.Estimate = &wait
	}

	return look, nil
}

// estimated is the time a report says it takes, which Яндекс Маркет gives in milliseconds.
func estimated(milliseconds int64) time.Duration {
	return time.Duration(milliseconds) * time.Millisecond
}

// pollWait is how long to wait before a look at a report that says it takes estimate milliseconds, within minPoll and maxPoll.
func pollWait(estimate int64) time.Duration {
	return adapterkit.PollWait(estimated(estimate), minPoll, maxPoll)
}

// fetchReport downloads the file of a report from its link, through the same Doer as every other call, and without the key: the
// link is signed («новая подписанная ссылка», YSM B0.4), and a key that is not needed is never sent. The host of the link is not
// documented (YSM «Not documented» 1), so the adapter declares no host of a file: only the Partner API's own host is taken, and a
// link on any other host, or one that is not https or names a port or a user, is refused before anything leaves, with the host it
// named and without the link, whose query holds the signature; the connection journals it by that host alone (Conn.Refused).
// The answer is read to at most maxReportBytes.
func (a *Adapter) fetchReport(ctx context.Context, conn marketplace.Conn, link string) ([]byte, error) {
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || !strings.EqualFold(u.Hostname(), host) {
		named := ""
		if err == nil {
			named = u.Hostname()
		}

		conn.Refused(ctx, http.MethodGet, named)

		return nil, ownRefusal(codeReportHostRefused, map[string]any{"host": named})
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, marketplace.Origin(a.opts.TestBase, host)+u.RequestURI(), http.NoBody)
	if err != nil {
		return nil, err
	}

	res, err := conn.Doer.Do(req)
	if err != nil {
		return nil, err
	}

	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		refusal := ownRefusal(codeReportFileUnavailable, map[string]any{"status": res.StatusCode})
		refusal.Status = res.StatusCode

		return nil, refusal
	}

	// One byte more than the limit is read, so that a file over it is told from one that is exactly at it.
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxReportBytes+1))
	if err != nil {
		return nil, err
	}

	if len(raw) > maxReportBytes {
		return nil, ownRefusal(codeReportTooLarge, nil)
	}

	return raw, nil
}
