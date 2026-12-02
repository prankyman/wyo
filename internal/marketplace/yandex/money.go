package yandex

import (
	"context"
	"fmt"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
)

// The part money.read (Plan 11; YSM = .agents/research/yandex-market-sales-and-money-check-2026-12-02.md, B0 and B1): the report
// «Отчет по стоимости услуг», which Яндекс Маркет makes on request for a business and a span of days — generated, looked at until it
// is done, and downloaded as a ZIP of JSON files, one for each sheet (moneyreport.go, moneyfile.go). One document is the report of
// one span; its number is the span, «<first day>..<last day>», and it is read again whenever it is listed, because Яндекс Маркет
// books a service late and says no date after which a day is final (YSM, «Not documented» 5).

const (
	// categoryFinance is reading the financial reports: «Просмотр финансовой информации и отчётности» (finance-and-accounting), the
	// level that has no read-only twin (YSM G). The two all-methods levels open it too. A key without it is accepted, and the
	// account's card says what is not shown.
	categoryFinance = "finance"

	// moneyHistory is how far back the history of money documents is listed: 12 months, the maintainer's answer of 2026-12-02.
	moneyHistory = 365 * 24 * time.Hour

	// recentDays is how many days the one report of every day covers, today included: how late Яндекс Маркет books a service is not
	// documented (YSM gap 5), so the last 40 days cover a month's acts and their corrections.
	recentDays = 40

	// spanDays is how long a report of the history is: «Максимальный период — 3 месяца» (YSM B1), and 90 days are inside three months
	// whatever the months are.
	spanDays = 90

	// newestDays is how many days back the newest report of the history begins, today included: «Without subscription, you cannot
	// request data older than 90 days» (YSM B0.6), so a report that begins 89 days before today is the oldest one a cabinet without
	// the subscription «Медиум» is sure to be given (YSM does not say whether the 90th day is).
	newestDays = 89

	dayLayout = "2006-01-02"
)

// RecentMoney implements marketplace.MoneyReader: one report for the last 40 days, today included, in the cabinet's Moscow days.
// A key without the financial level lists nothing.
func (a *Adapter) RecentMoney(_ context.Context, conn marketplace.Conn, now time.Time) ([]marketplace.MoneyDocumentRef, error) {
	if conn.Lacks(categoryFinance) {
		return nil, nil
	}

	last := dayStart(now)

	return []marketplace.MoneyDocumentRef{spanRef(last.AddDate(0, 0, 1-recentDays), last)}, nil
}

// MoneyHistory implements marketplace.MoneyReader: the days from the one that holds from to the last one that begins before to,
// as reports of at most 90 days, the newest first. The newest begins no earlier than 89 days before today, because that is as far
// back as a cabinet without «Медиум» may ask; the older ones follow it back, each ending the day before the one after it begins.
// Whether the cabinet may ask for them, only Яндекс Маркет's refusal tells: it ends the history there.
func (a *Adapter) MoneyHistory(_ context.Context, conn marketplace.Conn, from, to time.Time) ([]marketplace.MoneyDocumentRef, error) {
	if conn.Lacks(categoryFinance) || !to.After(from) {
		return nil, nil
	}

	first, last := dayStart(from), dayStart(to.Add(-time.Nanosecond))
	cut := dayStart(a.opts.Clock.Now()).AddDate(0, 0, -newestDays)

	var refs []marketplace.MoneyDocumentRef

	if !last.Before(cut) {
		refs = append(refs, spanRef(laterDay(first, cut), last))
		last = cut.AddDate(0, 0, -1)
	}

	for !last.Before(first) {
		refs = append(refs, spanRef(laterDay(first, last.AddDate(0, 0, 1-spanDays)), last))
		last = last.AddDate(0, 0, -spanDays)
	}

	return refs, nil
}

// dayStart is the beginning of the Moscow day a moment is in, as a moment in UTC at the same calendar date: a day is only ever
// compared and counted, never read as a moment.
func dayStart(at time.Time) time.Time {
	y, m, d := at.In(moscow).Date()

	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func laterDay(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}

	return b
}

// spanRef is the document of a span of days, both ends in it.
func spanRef(from, to time.Time) marketplace.MoneyDocumentRef {
	first, last := from.Format(dayLayout), to.Format(dayLayout)

	return marketplace.MoneyDocumentRef{Number: first + ".." + last, From: first, To: last}
}

// ReadMoney implements marketplace.MoneyReader: the report of the span is generated, looked at until it is done and downloaded,
// and its sheets become the sales and the charges of the document (moneyfile.go). A report with no data for the days is an empty
// document. A key without the financial level is refused, naming the level. A span Яндекс Маркет will not give for its age is
// refused with marketplace.MoneyTooOld and Яндекс Маркет's own words.
func (a *Adapter) ReadMoney(ctx context.Context, conn marketplace.Conn, ref marketplace.MoneyDocumentRef) (marketplace.MoneyDocument, error) {
	if conn.Lacks(categoryFinance) {
		return marketplace.MoneyDocument{}, financeRefusal()
	}

	from, err := time.Parse(dayLayout, ref.From)
	if err != nil {
		return marketplace.MoneyDocument{}, fmt.Errorf("the document %q begins on %q, which is no day", ref.Number, ref.From)
	}

	to, err := time.Parse(dayLayout, ref.To)
	if err != nil || to.Before(from) {
		return marketplace.MoneyDocument{}, fmt.Errorf("the document %q ends on %q, which is no day after its first", ref.Number, ref.To)
	}

	file, err := a.reportFile(ctx, conn, from, to)
	if err != nil {
		return marketplace.MoneyDocument{}, err
	}

	if file == nil {
		return marketplace.MoneyDocument{MoneyDocumentRef: ref}, nil
	}

	return documentOf(file, ref)
}

// financeRefusal is the refusal of a call that needs the financial level the key lacks.
func financeRefusal() error {
	return &marketplace.Refusal{
		Code: codeAccessLevelMissing, Field: fieldPathAPIKey, Params: map[string]any{"level": levelNames[categoryFinance]},
	}
}
