package ozon

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/ozon/ozonapi"
)

// The money documents of an account (Plan 11, section C of
// .agents/plans/wyo-money-the-marketplaces-financial-reports-final-numbers-delivery-storage-fines-and-every-other-charge.md; OSM A2 and
// B of .agents/research/ozon-sales-and-money-check-2026-12-02.md). A document is the accruals of one calendar day,
// /v1/finance/accrual/by-day: it is numbered by its day, and Ozon gives no version of it, so it is read again whenever it is listed.
// The names of the accrual types come from /v1/finance/accrual/types, and the control totals from /v1/finance/balance. The two
// beta methods of the accruals are one category of the key (accruals) and the balance another (balance), each decided by the
// key's own list of methods. Nothing is written, and /v1/finance/accrual/postings, the third method of the same family, is never
// read: how its list overlaps that of a day is not documented, and reading both could count an accrual twice.
const (
	dayLayout = "2006-01-02"

	// moneyHistory is how far back the days are listed: 12 months (the maintainer, 2026-12-02), and «Самая ранняя — 1 января 2022
	// года» is the earliest day Ozon gives.
	moneyHistory = 365 * 24 * time.Hour
	earliestDay  = "2022-01-01"
	// recentDays is how many of the last days (today included) are read again once a day, because a day Ozon wrote earlier may
	// still change («состав ответа может меняться»), and for how long is not documented (OSM gap 4).
	recentDays = 14
	// maxAccrualPages bounds the pages of one day: a day that never ends is an error, never a loop.
	maxAccrualPages = 1000
	// balanceDays is «Максимальный период между date_from и date_to — 30 дней», read as at most 30 days with both ends counted, the
	// stricter of the two readings.
	balanceDays = 30
)

// RecentMoney implements marketplace.MoneyReader: the last 14 days, today included, newest first, with no request. A key without
// the accrual methods lists none.
func (a *Adapter) RecentMoney(_ context.Context, conn marketplace.Conn, now time.Time) ([]marketplace.MoneyDocumentRef, error) {
	if conn.Lacks(categoryAccruals) {
		return nil, nil
	}

	today := dayOf(now)
	days := make([]marketplace.MoneyDocumentRef, 0, recentDays)

	for i := range recentDays {
		days = append(days, dayRef(today.AddDate(0, 0, -i)))
	}

	return days, nil
}

// MoneyHistory implements marketplace.MoneyReader: every day of the window, newest first, none before 2022-01-01. The days that begin
// inside [from, to) are listed, so a window that ends in the middle of a day holds that day.
func (a *Adapter) MoneyHistory(_ context.Context, conn marketplace.Conn, from, to time.Time) ([]marketplace.MoneyDocumentRef, error) {
	if conn.Lacks(categoryAccruals) {
		return nil, nil
	}

	first, _ := time.Parse(dayLayout, earliestDay)
	first = laterOf(dayOf(from), first)

	var days []marketplace.MoneyDocumentRef

	for day := first; day.Before(to.UTC()); day = day.AddDate(0, 0, 1) {
		days = append(days, dayRef(day))
	}

	for i, j := 0, len(days)-1; i < j; i, j = i+1, j-1 {
		days[i], days[j] = days[j], days[i]
	}

	return days, nil
}

func laterOf(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}

	return b
}

// dayOf is the day (UTC; Ozon does not say which zone its days are in, OSM gap 20) the moment falls in, as its midnight.
func dayOf(moment time.Time) time.Time {
	moment = moment.UTC()

	return time.Date(moment.Year(), moment.Month(), moment.Day(), 0, 0, 0, 0, time.UTC)
}

// dayRef is the document of a day: its number is the day, and Ozon gives it no version or control total of its own.
func dayRef(day time.Time) marketplace.MoneyDocumentRef {
	text := day.Format(dayLayout)

	return marketplace.MoneyDocumentRef{Number: text, From: text, To: text}
}

// ReadMoney implements marketplace.MoneyReader: every page of the accruals of the day, `date` the same on each page («передайте
// значение date из предыдущего запроса, иначе вернётся ошибка 400 Bad Request»), until Ozon's `last_id` is empty. A `last_id` that
// comes back unchanged, or more pages than a day can hold, end the reading with an error.
func (a *Adapter) ReadMoney(ctx context.Context, conn marketplace.Conn, ref marketplace.MoneyDocumentRef) (marketplace.MoneyDocument, error) {
	client, err := a.client(conn)
	if err != nil {
		return marketplace.MoneyDocument{}, err
	}

	builder := moneyBuilder{document: ref.Number}
	lastID := ""

	for range maxAccrualPages {
		res, err := client.GetFinanceAccrualByDayWithResponse(ctx, &ozonapi.GetFinanceAccrualByDayParams{}, ozonapi.FinanceV1GetFinanceAccrualByDayRequest{
			Date: ref.Number, LastId: lastID,
		})
		if err != nil {
			return marketplace.MoneyDocument{}, err
		}

		if res.StatusCode() != http.StatusOK || res.JSON200 == nil {
			return marketplace.MoneyDocument{}, wordRefusal(res.StatusCode(), res.Body, categoryAccruals)
		}

		var page rawAccruals
		if err := json.Unmarshal(res.Body, &page); err != nil {
			return marketplace.MoneyDocument{}, fmt.Errorf("ozon: the accruals of %s cannot be read: %w", ref.Number, err)
		}

		for _, accrual := range page.Accruals {
			builder.add(accrual)
		}

		switch page.LastID {
		case "":
			return marketplace.MoneyDocument{MoneyDocumentRef: ref, Sales: builder.sales, Charges: builder.charges}, nil
		case lastID:
			return marketplace.MoneyDocument{}, fmt.Errorf("ozon: the accruals of %s do not end: the last_id came back the same", ref.Number)
		}

		lastID = page.LastID
	}

	return marketplace.MoneyDocument{}, fmt.Errorf("ozon: the accruals of %s do not end: %d pages and more", ref.Number, maxAccrualPages)
}

// MoneyNames implements marketplace.MoneyNamer: the name and description Ozon gives each accrual type, the type's number being the
// kind of the charges of the documents. The list of types is not in Ozon's file (OSM gap 2): every type is shown by Ozon's words.
func (a *Adapter) MoneyNames(ctx context.Context, conn marketplace.Conn) ([]marketplace.MoneyName, error) {
	if conn.Lacks(categoryAccruals) {
		return nil, nil
	}

	client, err := a.client(conn)
	if err != nil {
		return nil, err
	}

	res, err := client.GetFinanceAccrualTypesWithResponse(ctx, &ozonapi.GetFinanceAccrualTypesParams{})
	if err != nil {
		return nil, err
	}

	if res.StatusCode() != http.StatusOK || res.JSON200 == nil {
		if err := wordRefusal(res.StatusCode(), res.Body, categoryAccruals); !levelMissing(err) {
			return nil, err
		}

		return nil, nil
	}

	var names []marketplace.MoneyName

	for _, t := range adapterkit.Value(res.JSON200.AccrualTypes) {
		if t.Id == nil {
			continue // a type without its number names no charge
		}

		names = append(names, marketplace.MoneyName{
			Number: number(int64(*t.Id)), Name: adapterkit.Value(t.Name), Description: adapterkit.Value(t.Description),
		})
	}

	return names, nil
}

// MoneyControls implements marketplace.MoneyControlReader: Ozon's balance («Соответствует разделу Финансы → Баланс») of the last
// full calendar month and of the current month up to today, `total.accrued`. A period longer than 30 days is asked in parts of at most
// 30 days and the parts are added. A period one of whose parts has no readable amount has no control total here.
func (a *Adapter) MoneyControls(ctx context.Context, conn marketplace.Conn, now time.Time) ([]marketplace.MoneyControl, error) {
	if conn.Lacks(categoryBalance) {
		return nil, nil
	}

	today := dayOf(now)
	month := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)

	var controls []marketplace.MoneyControl

	for _, period := range [][2]time.Time{{month.AddDate(0, -1, 0), month.AddDate(0, 0, -1)}, {month, today}} {
		total, found, err := a.balanceOf(ctx, conn, period[0], period[1])

		switch {
		case err != nil && levelMissing(err):
			return nil, nil
		case err != nil:
			return nil, err
		case found:
			controls = append(controls, marketplace.MoneyControl{From: period[0].Format(dayLayout), To: period[1].Format(dayLayout), Kopecks: total})
		}
	}

	return controls, nil
}

// balanceOf is the sum of `total.accrued` of the balances of a period asked in parts of at most 30 days; found is false when a part
// gives no amount that can be read.
func (a *Adapter) balanceOf(ctx context.Context, conn marketplace.Conn, from, to time.Time) (total int64, found bool, err error) {
	client, err := a.client(conn)
	if err != nil {
		return 0, false, err
	}

	for start := from; !start.After(to); start = start.AddDate(0, 0, balanceDays) {
		end := minOf(start.AddDate(0, 0, balanceDays-1), to)

		// The days are written as Ozon's description says, «в формате YYYY-MM-DD»; the generated request would write a moment.
		body, err := json.Marshal(map[string]string{"date_from": start.Format(dayLayout), "date_to": end.Format(dayLayout)})
		if err != nil {
			return 0, false, err
		}

		res, err := client.GetFinanceBalanceV1WithBodyWithResponse(ctx, "application/json", bytes.NewReader(body))
		if err != nil {
			return 0, false, err
		}

		if res.StatusCode() != http.StatusOK || res.JSON200 == nil {
			return 0, false, wordRefusal(res.StatusCode(), res.Body, categoryBalance)
		}

		var answer struct {
			Total *struct {
				Accrued *struct {
					Value *amount `json:"value"`
				} `json:"accrued"`
			} `json:"total"`
		}

		if err := json.Unmarshal(res.Body, &answer); err != nil {
			return 0, false, fmt.Errorf("ozon: the balance cannot be read: %w", err)
		}

		if answer.Total == nil || answer.Total.Accrued == nil {
			return 0, false, nil
		}

		part := answer.Total.Accrued.Value.kopecks()
		if part == nil {
			return 0, false, nil
		}

		total += *part
	}

	return total, true, nil
}

func minOf(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}

	return a
}
