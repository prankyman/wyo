package wildberries

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/wildberries/wbapi/finances"
)

// The part money.read (Plan 11, section B): Wildberries' weekly realization reports, read from finance-api.wildberries.ru
// (13-finances.yaml, read 2026-12-02). Two methods, one request a minute for both: the list of the reports and the rows of one report.
// Every fact below is from that file or from .agents/research/wildberries-sales-and-money-check-2026-12-02.md (section C, «WSM»);
// what neither says is marked «not documented (gap N)», N being the number in WSM's list «Not documented».

const (
	// moneyHistory is how far back the history of reports is listed: a year.
	moneyHistory = 365 * 24 * time.Hour
	// recentReports is how far back the reports read again each day are listed: five weeks, because whether Wildberries changes a
	// report after it appears is not documented (gap 2), so the last five are asked again.
	recentReports = 35 * 24 * time.Hour
	// maxReports is the most reports one request of the list holds, and maxReportRows the most rows one request of a report's details
	// holds: «Количество отчётов в ответе … максимум 1000», «limit … по умолчанию 100 000 строк».
	maxReports    = 1000
	maxReportRows = 100000
	// maxReportPages bounds the pages of one report and of the list: a hundred pages of 100 000 rows are ten million rows, more than
	// a report of one week of any seller holds, so a report that goes on longer is a defect of the answer, not a long report.
	maxReportPages = 100
	// periodWeekly asks for the weekly reports: «weekly — еженедельные, daily — ежедневные» (the default is weekly).
	periodWeekly = finances.SalesReportListReqPeriod("weekly")
)

// firstReportDay is «Данные доступны с 29 января 2024 года» (13-finances.yaml), the first day of Wildberries' reports in Moscow time.
var firstReportDay = time.Date(2024, 1, 29, 0, 0, 0, 0, moscow)

// The errors of an answer that cannot be read on from: a page that does not move forward, a report or a list with no end.
var (
	errReportStuck = errors.New("a page of the report does not go on from the row it was asked from")
	errReportEnds  = errors.New("the report has more pages than any report holds")
	errReportList  = errors.New("the list of reports has more pages than any list holds")
)

// unreadable says the key reads no money: a test key has no sandbox for these methods, and a key without «Финансы» is not allowed
// them (the account's card says what is not shown).
func unreadable(conn marketplace.Conn) bool { return conn.Test || conn.Lacks(categoryFinance) }

// RecentMoney implements marketplace.MoneyReader: the reports of the last five weeks, as Wildberries lists them.
func (a *Adapter) RecentMoney(ctx context.Context, conn marketplace.Conn, now time.Time) ([]marketplace.MoneyDocumentRef, error) {
	return a.reports(ctx, conn, now.Add(-recentReports), now)
}

// MoneyHistory implements marketplace.MoneyReader: the reports of the days from from to to, the newest first, never of the days
// before Wildberries' first report.
func (a *Adapter) MoneyHistory(ctx context.Context, conn marketplace.Conn, from, to time.Time) ([]marketplace.MoneyDocumentRef, error) {
	if from.Before(firstReportDay) {
		from = firstReportDay
	}

	refs, err := a.reports(ctx, conn, from, to)
	if err != nil {
		return nil, err
	}

	slices.SortStableFunc(refs, func(x, y marketplace.MoneyDocumentRef) int { return strings.Compare(y.To, x.To) })

	return refs, nil
}

// reports lists the reports of the days, page by page: a page shorter than the one asked is the last, and so is no data (204), as
// the file says of the details, «пока не получите ответ 204» — one more request would cost a minute of the budget for nothing.
func (a *Adapter) reports(ctx context.Context, conn marketplace.Conn, from, to time.Time) ([]marketplace.MoneyDocumentRef, error) {
	if unreadable(conn) || !to.After(from) {
		return nil, nil
	}

	client, err := financesClient(conn, a.origin(hostFinance))
	if err != nil {
		return nil, err
	}

	var refs []marketplace.MoneyDocumentRef

	for page := range maxReportPages {
		limit, offset, period := a.reportListPage, page*a.reportListPage, periodWeekly

		res, err := client.PostV1SalesReportsListWithResponse(ctx, finances.PostV1SalesReportsListJSONRequestBody{
			DateFrom: from.In(moscow).Format(feedLayout), DateTo: to.In(moscow).Format(feedLayout), Limit: &limit, Offset: &offset, Period: &period,
		})
		if err != nil {
			return nil, err
		}

		if res.StatusCode() == http.StatusNoContent {
			return refs, nil
		}

		if res.StatusCode() != http.StatusOK || res.JSON200 == nil {
			return nil, RefusalWithWords(res.StatusCode(), res.Body, categoryFinance)
		}

		for _, row := range *res.JSON200 {
			refs = append(refs, refOf(row))
		}

		if len(*res.JSON200) < limit {
			return refs, nil
		}
	}

	return nil, errReportList
}

// refOf is a listed report as the money document it names. Its number is the report's, read as a 64-bit number («ID отчёта»: a
// daily report's is too large for a floating-point one, gap in WSM C), written in decimal. Its version is every sum of the list with
// the type and the day the report was made, so that a report whose sum changes is read again; the control total is «Итого к
// оплате», nil when the list gives none or gives one that cannot be read exactly.
func refOf(row finances.SalesReportListRes) marketplace.MoneyDocumentRef {
	ref := marketplace.MoneyDocumentRef{
		Number: strconv.FormatInt(row.ReportId, 10), From: row.DateFrom.Format(dayLayout), To: row.DateTo.Format(dayLayout),
		Version: strings.Join([]string{
			strconv.Itoa(int(row.ReportType)), row.CreateDate.Format(dayLayout), row.RetailAmountSum, row.ForPaySum, row.DeliveryServiceSum,
			row.PaidStorageSum, row.PaidAcceptanceSum, row.DeductionSum, row.PenaltySum, row.AdditionalPaymentSum, row.CashbackAmountSum,
			row.CashbackDiscountSum, row.CashbackCommissionChangeSum, row.BankPaymentSum,
		}, "|"),
	}

	if total, err := adapterkit.Kopecks(row.BankPaymentSum); err == nil {
		ref.Control = &total
	}

	return ref
}

// ReadMoney implements marketplace.MoneyReader: the rows of one report, page by page. The first request names "rrdId":0, each next
// one the rrdId of the last row of the page before; the end is the answer 204, or a page shorter than the one asked, because the
// finance methods allow one request a minute and a request only to hear 204 would wait a minute for nothing.
func (a *Adapter) ReadMoney(ctx context.Context, conn marketplace.Conn, ref marketplace.MoneyDocumentRef) (marketplace.MoneyDocument, error) {
	doc := marketplace.MoneyDocument{MoneyDocumentRef: ref}

	id, err := strconv.ParseInt(ref.Number, 10, 64)
	if err != nil {
		return marketplace.MoneyDocument{}, errors.New("the report's number is not a whole number")
	}

	if unreadable(conn) {
		return doc, nil
	}

	client, err := financesClient(conn, a.origin(hostFinance))
	if err != nil {
		return marketplace.MoneyDocument{}, err
	}

	rows := &reportRows{ref: ref}
	after, limit := 0, a.reportRowsPage

	for range maxReportPages {
		res, err := client.PostV1SalesReportsDetailedReportIdWithResponse(ctx, id, finances.PostV1SalesReportsDetailedReportIdJSONRequestBody{
			RrdId: &after, Limit: &limit,
		})
		if err != nil {
			return marketplace.MoneyDocument{}, err
		}

		if res.StatusCode() == http.StatusNoContent {
			return rows.document(doc), nil
		}

		if res.StatusCode() != http.StatusOK || res.JSON200 == nil {
			return marketplace.MoneyDocument{}, RefusalWithWords(res.StatusCode(), res.Body, categoryFinance)
		}

		page := *res.JSON200
		if len(page) == 0 {
			return rows.document(doc), nil
		}

		for _, row := range page {
			if err := rows.add(row); err != nil {
				return marketplace.MoneyDocument{}, err
			}
		}

		if last := page[len(page)-1].RrdId; last > after {
			after = last
		} else {
			return marketplace.MoneyDocument{}, errReportStuck
		}

		if len(page) < limit {
			return rows.document(doc), nil
		}
	}

	return marketplace.MoneyDocument{}, errReportEnds
}
