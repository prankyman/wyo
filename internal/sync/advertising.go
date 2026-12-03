package sync

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	stdsync "sync"
	"time"

	"github.com/prankyman/wyo/internal/journal"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/zone"
)

// Advertising (Plan 12, sections A and G): what a marketplace charged for advertising, read once a day for the recent days it
// may still change, and for the 12 months before them once, a window at a time. An account whose readings need its second key
// is read only once the key is saved.

// The marks of advertising in sync_marks: when the recent days were last read (Unix seconds), and the history still to read
// (advertisingHistory, JSON).
const (
	advertisingDailyMark   = "advertising.daily"
	advertisingHistoryMark = "advertising.history"
)

// gapCode is the error code of the journal's row of a column a report lacked.
const gapCode = "column_missing"

const (
	// advertisingPeriod is how often the job wakes: each time it reads one window of the history, within the budget, until the
	// history is read; the recent days are read once in advertisingDailyPeriod.
	advertisingPeriod = 10 * time.Minute
	// advertisingDailyPeriod is how often the recent days are read again.
	advertisingDailyPeriod = 24 * time.Hour
	// advertisingMaxWait is how long a request of advertising waits in place for its budget: a marketplace may allow three
	// requests a minute, or one report at a time. The job waits under a lock of its own (advertisingLockOf), so its waits hold
	// up no other reading of the account.
	advertisingMaxWait = 3 * time.Minute
)

// advertisingHistory is what is left of an account's history of advertising, kept as JSON in its mark: its first day (From),
// the last day of the next window still to read (Next, going back), and Stopped, the refusal that ended it before From.
type advertisingHistory struct {
	From    string       `json:"from"`
	Next    string       `json:"next"`
	Stopped *HistoryStop `json:"stopped,omitempty"`
}

func (h advertisingHistory) done() bool { return h.Stopped != nil || h.Next < h.From }

// AdvertisingState is how far an account's advertising has come: when the recent days were last read (ReadAt, zero before
// the first reading), and the history — begun, ended (Done) or ended early by a refusal (Stopped).
type AdvertisingState struct {
	ReadAt  time.Time
	Begun   bool
	Done    bool
	Stopped *HistoryStop
}

func (e *Engine) advertisingLockOf(accountID int64) stdsync.Locker {
	return e.lockIn(e.advertisingLocks, accountID)
}

// RunAdvertising reads the advertising of every running account (advertising.read), each account under its own lock: once a
// day the recent days; each time one window of the history.
func (e *Engine) RunAdvertising(ctx context.Context) error {
	return e.forEachLockedBy(ctx, []part{{capability: marketplace.AdvertisingRead, run: func(ctx context.Context, a account) error {
		return e.takeAdvertising(ctx, a, false)
	}}}, nil, e.advertisingLockOf)
}

// ReadAdvertisingNow is RunAdvertising that reads the recent days whatever the day's mark says: only a build for development
// and tests asks it, so that a browser test sees at once what it changed in a fake marketplace.
func (e *Engine) ReadAdvertisingNow(ctx context.Context) error {
	return e.forEachLockedBy(ctx, []part{{capability: marketplace.AdvertisingRead, run: func(ctx context.Context, a account) error {
		return e.takeAdvertising(ctx, a, true)
	}}}, nil, e.advertisingLockOf)
}

// AdvertisingOf says how far the advertising of an account has come.
func (e *Engine) AdvertisingOf(ctx context.Context, accountID int64) (AdvertisingState, error) {
	readAt, err := e.timeMark(ctx, accountID, advertisingDailyMark)
	if err != nil {
		return AdvertisingState{}, err
	}

	h, found, err := e.advertisingHistoryOf(ctx, accountID)
	if err != nil || !found {
		return AdvertisingState{ReadAt: readAt}, err
	}

	return AdvertisingState{ReadAt: readAt, Begun: true, Done: h.done(), Stopped: h.Stopped}, nil
}

func (e *Engine) advertisingHistoryOf(ctx context.Context, accountID int64) (advertisingHistory, bool, error) {
	text, err := e.opts.Store.Read().Mark(ctx, accountID, advertisingHistoryMark)
	if errors.Is(err, store.ErrNotFound) {
		return advertisingHistory{}, false, nil
	}

	if err != nil {
		return advertisingHistory{}, false, err
	}

	var h advertisingHistory
	if err := json.Unmarshal([]byte(text), &h); err != nil {
		return advertisingHistory{}, false, nil //nolint:nilerr // a mark of another shape is read as never written: the history begins again
	}

	return h, true, nil
}

// advertisingReading is one account's reading of advertising: its reader, its Conn, its description's part, which key reads it
// and, for a second key, the key's row.
type advertisingReading struct {
	reader marketplace.AdvertisingReader
	conn   marketplace.Conn
	of     marketplace.AdvertisingOf
	source string
	second store.SecondKeyRow
}

func (e *Engine) takeAdvertising(ctx context.Context, a account, anyway bool) error {
	reader, ok := a.adapter.(marketplace.AdvertisingReader)
	if !ok {
		return nil
	}

	r := advertisingReading{reader: reader, of: a.adapter.Describe().Advertising, source: store.SpendOfAccount}
	target := targetOf(a.row, a.adapter, string(marketplace.AdvertisingRead))
	target.MaxWait = advertisingMaxWait

	if r.of.Second.Has() {
		row, found, err := e.opts.Store.Read().SecondKey(ctx, a.row.ID)
		if err != nil || !found {
			return err // without its second key the account has no advertising to read, and its history is not begun
		}

		r.source, r.second = store.SpendOfSecondKey, row
		target.SecondSecretName, target.Second = row.SecretName, row.Shown
	}

	r.conn = e.opts.Caller.Conn(target)

	err := e.recentAdvertising(ctx, a, r, anyway)
	if err == nil {
		err = e.advertisingHistoryPart(ctx, a, r)
	}

	return e.secondKeyOutcome(ctx, a, r, err)
}

// secondKeyOutcome keeps what a reading said of the second key: a refusal of a reading made with it is the second key's, kept
// on its row with the marketplace's words, and never the account's, whose own key was not asked; a reading that succeeded with
// a key refused before marks it checked again.
func (e *Engine) secondKeyOutcome(ctx context.Context, a account, r advertisingReading, err error) error {
	if !r.of.Second.Has() {
		return err
	}

	row := r.second
	row.LastCheckAt = e.opts.Clock.Now()

	var refusal *marketplace.Refusal

	switch {
	case errors.As(err, &refusal):
		text, _ := refusal.Params["text"].(string)
		row.State, row.RefusalCode, row.RefusalStatus, row.RefusalText = store.SecondKeyRefused, refusal.Code, refusal.Status, text
	case err == nil && r.second.State == store.SecondKeyRefused:
		row.State, row.RefusalCode, row.RefusalStatus, row.RefusalText = store.SecondKeyChecked, "", 0, ""
	default:
		return err
	}

	return e.apply(ctx, []change{func(ctx context.Context, q *store.Queries) error { return q.SetSecondKeyCheck(ctx, row) }})
}

// recentAdvertising reads, once a day — for a marketplace whose figures of a day come later, only after that moment of Moscow's
// day —, the recent days up to yesterday; at once when asked (anyway). The window and the mark are written in one transaction,
// so a reading that fails is made again at the job's next wake.
func (e *Engine) recentAdvertising(ctx context.Context, a account, r advertisingReading, anyway bool) error {
	last, err := e.timeMark(ctx, a.row.ID, advertisingDailyMark)
	if err != nil {
		return err
	}

	now := e.opts.Clock.Now()
	if !anyway && !last.IsZero() && now.Sub(last) < advertisingDailyPeriod-Spread {
		return nil
	}

	midnight := moscowMidnight(now)
	if !anyway && now.Sub(midnight) < r.of.DailyAfter {
		return nil
	}

	from, to := dayAfter(midnight, -max(r.of.RecentDays, 1)), dayAfter(midnight, -1)

	return e.advertisingWindow(ctx, a, r, from, to, advertisingDailyMark, strconv.FormatInt(now.Unix(), 10))
}

// advertisingHistoryPart begins the history once, when it was never begun — the marketplace's History before the recent days —
// and then reads its next window, back from the newest. A window the marketplace refuses for its age ends the history and
// keeps the refusal's words for the account's card; the account is not refused for it.
func (e *Engine) advertisingHistoryPart(ctx context.Context, a account, r advertisingReading) error {
	h, found, err := e.advertisingHistoryOf(ctx, a.row.ID)
	if err != nil {
		return err
	}

	if !found {
		midnight := moscowMidnight(e.opts.Clock.Now())
		h = advertisingHistory{
			From: dayAfter(midnight.Add(-r.of.History), 0), Next: dayAfter(midnight, -max(r.of.RecentDays, 1)-1),
		}
	}

	if h.done() {
		return nil
	}

	end, _ := time.ParseInLocation(time.DateOnly, h.Next, zone.Moscow()) // the job wrote it
	from := max(h.From, dayAfter(end, -max(r.of.WindowDays, 1)+1))
	next := h
	next.Next = dayAfter(mustDay(from), -1)

	err = e.advertisingWindow(ctx, a, r, from, h.Next, advertisingHistoryMark, advertisingHistoryText(next))

	var refusal *marketplace.Refusal
	if errors.As(err, &refusal) && refusal.Code == marketplace.AdvertisingTooOld {
		text, _ := refusal.Params["text"].(string)
		h.Stopped = &HistoryStop{Code: refusal.Code, Text: text}

		return e.apply(ctx, []change{func(ctx context.Context, q *store.Queries) error {
			return q.PutMark(ctx, a.row.ID, advertisingHistoryMark, advertisingHistoryText(h), e.opts.Clock.Now())
		}})
	}

	return err
}

// advertisingWindow reads the days from..to and writes what it gave with a mark, in one transaction.
func (e *Engine) advertisingWindow(ctx context.Context, a account, r advertisingReading, from, to, mark, value string) error {
	window, err := r.reader.Advertising(ctx, r.conn, from, to)
	if err != nil {
		return err
	}

	rows := storedAdvertising(window, r.source)
	now := e.opts.Clock.Now()

	e.noteGaps(ctx, a, window.Gaps)

	return e.apply(ctx, []change{
		func(ctx context.Context, q *store.Queries) error { return q.PutAdvertising(ctx, a.row.ID, rows, now) },
		func(ctx context.Context, q *store.Queries) error { return q.PutMark(ctx, a.row.ID, mark, value, now) },
	})
}

// noteGaps writes the journal's row of each column a report lacked (marketplace.Gap): the number stayed empty, and a person who
// looks at the journal sees that the marketplace changed the report. It names the sheet and the column and never a value.
func (e *Engine) noteGaps(ctx context.Context, a account, gaps []marketplace.Gap) {
	if e.opts.Journal == nil {
		return
	}

	for _, g := range gaps {
		e.opts.Journal.Record(ctx, journal.Entry{
			AccountID: a.row.ID, Marketplace: a.adapter.Describe().Code, Method: http.MethodPost, Path: g.Path, Status: http.StatusOK,
			Outcome: journal.Done, ErrorCode: gapCode,
			ErrorText: "the sheet " + g.Sheet + " of the report has no column " + g.Column + ": that number is left empty",
			Job:       string(marketplace.AdvertisingRead),
		})
	}
}

// storedAdvertising turns a window read into the rows the store keeps.
func storedAdvertising(w marketplace.AdvertisingWindow, source string) store.AdvertisingRows {
	var rows store.AdvertisingRows

	for _, c := range w.Campaigns {
		rows.Campaigns = append(rows.Campaigns, store.AdvertisingCampaign{Number: c.Number, Name: c.Name, Kind: c.Kind})
	}

	for _, s := range w.Spend {
		rows.Spend = append(rows.Spend, store.AdvertisingSpend{
			Role: s.Role, Part: s.Part, Source: source, Campaign: s.Campaign, Day: s.Day, Order: s.Order, Product: s.Product, Card: s.Card,
			Size: s.Size, Barcode: s.Barcode, Article: s.Article, Amount: s.Kopecks, Bonus: s.Bonus, Currency: s.Currency,
		})
	}

	for _, s := range w.Spans {
		rows.Spans = append(rows.Spans, store.SpendSpan{Role: s.Role, Part: s.Part, From: s.From, To: s.To})
	}

	// The statistics (Plan 13, section I) come with the key that read them, as the spend does, and are never counted as money.
	for _, s := range w.Stats {
		rows.Stats = append(rows.Stats, store.AdvertisingStat{
			Part: s.Part, Source: source, Campaign: s.Campaign, Day: s.Day, DayTo: s.DayTo, Product: s.Product, Card: s.Card, Size: s.Size,
			Barcode: s.Barcode, Article: s.Article, Shows: s.Shows, Clicks: s.Clicks, ToCart: s.ToCart, Orders: s.Orders, OrderSum: s.OrderSum,
			Currency: s.Currency,
		})
	}

	for _, s := range w.StatSpans {
		rows.StatSpans = append(rows.StatSpans, store.StatSpan{Part: s.Part, From: s.From, To: s.To})
	}

	return rows
}

func advertisingHistoryText(h advertisingHistory) string {
	raw, _ := json.Marshal(h) // texts always encode

	return string(raw)
}

// moscowMidnight is the start of a moment's day in Moscow, the marketplaces' own days.
func moscowMidnight(at time.Time) time.Time {
	m := at.In(zone.Moscow())

	return time.Date(m.Year(), m.Month(), m.Day(), 0, 0, 0, 0, zone.Moscow())
}

// dayAfter is the day so many days after a moment's day (YYYY-MM-DD).
func dayAfter(at time.Time, days int) string { return at.AddDate(0, 0, days).Format(time.DateOnly) }

// mustDay reads a day the job wrote itself.
func mustDay(day string) time.Time {
	t, _ := time.ParseInLocation(time.DateOnly, day, zone.Moscow())

	return t
}
