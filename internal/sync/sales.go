package sync

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/store"
)

// The marks of the sales in sync_marks (Plan 10, section H): where the quick reading goes on from (the adapter's own
// text), how far back the history read by windows has come (salesHistory, JSON), and when the daily reading of the
// marketplace's own warehouse was last read (Unix seconds).
const (
	salesMark        = "sales"
	salesHistoryMark = "sales.history"
	salesDailyMark   = "sales.daily"
)

const (
	// salesPeriod is how often the sales are read: the slowest list of sales is refreshed every 30 minutes (Plan 10, section H).
	salesPeriod = 30 * time.Minute
	// dailySalesPeriod is how often the daily reading of the marketplace's own warehouse is read.
	dailySalesPeriod = 24 * time.Hour
	// maxSalesReadings bounds the pages of one quick reading: a list that never ends is a defect.
	maxSalesReadings = 1000
)

// HistoryStop is the refusal that ended a history read by windows: its code and the marketplace's own words.
type HistoryStop struct {
	Code string `json:"code"`
	Text string `json:"text,omitempty"`
}

// salesHistory is the history of an account read by windows, kept as JSON in its mark: the moment the first reading began
// (Anchor: the quick reading reads the changes from it, the windows what was made before it), the end of the next window
// (To) and the start of the history (Floor). Stopped is the refusal that ended it before its start.
type salesHistory struct {
	Anchor  int64        `json:"anchor"`
	To      int64        `json:"to"`
	Floor   int64        `json:"floor"`
	Stopped *HistoryStop `json:"stopped,omitempty"`
}

func (h salesHistory) done() bool { return h.Stopped != nil || h.To <= h.Floor }

// SalesHistoryState is how far an account's history read by windows has come: read back to ReadBackTo, ended (Done) at its
// start or by a refusal (Stopped). The zero value is a history not begun, or an account read without windows.
type SalesHistoryState struct {
	ReadBackTo time.Time
	Done       bool
	Stopped    *HistoryStop
}

// RunSales reads the sales of every running account (sales.read), each account under its own lock: the records changed
// since the mark, one window of the history for a marketplace that lists its history by days, and once a day the
// daily reading of the marketplace's own warehouse. A test key of a marketplace without a test mode reads nothing.
func (e *Engine) RunSales(ctx context.Context) error {
	return e.forEachLocked(ctx, []part{{capability: marketplace.SalesRead, run: e.takeSales}}, nil)
}

// RefreshSales is «Обновить» on «Прибыль»: the sales of every running account, read at once in the background, at most
// once in RefreshEvery, apart from the other «Обновить»; earlier it answers ErrTooSoon.
func (e *Engine) RefreshSales(ctx context.Context) (RefreshState, error) {
	return e.startRefresh(ctx, &e.sales, e.RunSales, "the refresh of the sales failed")
}

// SalesRefreshState says when «Обновить» on «Прибыль» was last answered and, while it may not be pressed, when it may.
func (e *Engine) SalesRefreshState() RefreshState { return e.sales.state(e.opts.Clock.Now()) }

// SalesHistory says how far the history of an account read by windows has come.
func (e *Engine) SalesHistory(ctx context.Context, accountID int64) (SalesHistoryState, error) {
	h, found, err := e.historyOf(ctx, accountID)
	if err != nil || !found {
		return SalesHistoryState{}, err
	}

	return SalesHistoryState{ReadBackTo: time.Unix(h.To, 0), Done: h.done(), Stopped: h.Stopped}, nil
}

func (e *Engine) historyOf(ctx context.Context, accountID int64) (salesHistory, bool, error) {
	text, err := e.opts.Store.Read().Mark(ctx, accountID, salesHistoryMark)
	if errors.Is(err, store.ErrNotFound) {
		return salesHistory{}, false, nil
	}

	if err != nil {
		return salesHistory{}, false, err
	}

	var h salesHistory
	if err := json.Unmarshal([]byte(text), &h); err != nil {
		return salesHistory{}, false, nil //nolint:nilerr // a mark of another shape is read as never written: the history is read again
	}

	return h, true, nil
}

func (e *Engine) takeSales(ctx context.Context, a account) error {
	reader, ok := a.adapter.(marketplace.SalesReader)
	if !ok {
		return nil
	}

	conn := a.conn(string(marketplace.SalesRead))
	now := e.opts.Clock.Now()
	since := now.Add(-a.adapter.Describe().SalesHistory)

	windows, byWindows := a.adapter.(marketplace.SalesWindowReader)
	if byWindows {
		h, err := e.beginHistory(ctx, a, now)
		if err != nil {
			return err
		}

		since = time.Unix(h.Anchor, 0)
	}

	if err := e.quickSales(ctx, a, reader, conn, since); err != nil {
		return err
	}

	if byWindows {
		if err := e.historyWindow(ctx, a, windows, conn); err != nil {
			return err
		}
	}

	if daily, ok := a.adapter.(marketplace.DailySalesReader); ok {
		return e.dailySales(ctx, a, daily, conn)
	}

	return nil
}

// beginHistory gives the account's history read by windows, and writes it first when it was never begun: from now back
// to the start of the marketplace's history.
func (e *Engine) beginHistory(ctx context.Context, a account, now time.Time) (salesHistory, error) {
	h, found, err := e.historyOf(ctx, a.row.ID)
	if err != nil || found {
		return h, err
	}

	h = salesHistory{Anchor: now.Unix(), To: now.Unix(), Floor: now.Add(-a.adapter.Describe().SalesHistory).Unix()}

	return h, e.keepSales(ctx, a.row.ID, marketplace.SalesPage{}, map[string]string{salesHistoryMark: historyText(h)}, now)
}

func historyText(h salesHistory) string {
	raw, _ := json.Marshal(h) // numbers and texts always encode

	return string(raw)
}

// quickSales reads the records changed since the mark, a page at a time; each page is kept with its mark, so a reading
// that fails leaves the mark where the last kept page put it.
func (e *Engine) quickSales(ctx context.Context, a account, reader marketplace.SalesReader, conn marketplace.Conn, since time.Time) error {
	mark, err := e.opts.Store.Read().Mark(ctx, a.row.ID, salesMark)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}

	for range maxSalesReadings {
		page, err := reader.Sales(ctx, conn, mark, since)
		if err != nil {
			return err
		}

		marks := map[string]string{}
		if page.Mark != mark {
			marks[salesMark] = page.Mark
		}

		if err := e.keepSales(ctx, a.row.ID, page, marks, e.opts.Clock.Now()); err != nil || page.Done || page.Mark == mark {
			return err
		}

		mark = page.Mark
	}

	return nil
}

// historyWindow reads the next window of the history, one calendar month of the installation's time zone back from where
// the history has come (the first window ends at the moment the history began, the last starts at its start). A window
// the marketplace refuses ends the history and keeps the refusal's words for the account's card; the account is not
// refused for it.
func (e *Engine) historyWindow(ctx context.Context, a account, reader marketplace.SalesWindowReader, conn marketplace.Conn) error {
	h, _, err := e.historyOf(ctx, a.row.ID)
	if err != nil || h.done() {
		return err
	}

	to := time.Unix(h.To, 0).In(e.opts.Zone.Location())
	last := to.Add(-time.Nanosecond)
	from := time.Date(last.Year(), last.Month(), 1, 0, 0, 0, 0, e.opts.Zone.Location())
	from = later(from, time.Unix(h.Floor, 0))

	page, err := reader.SalesWindow(ctx, conn, from, to)

	var refusal *marketplace.Refusal

	switch {
	case errors.As(err, &refusal):
		text, _ := refusal.Params["text"].(string)
		h.Stopped = &HistoryStop{Code: refusal.Code, Text: text}
		page = marketplace.SalesPage{}
	case err != nil:
		return err
	default:
		h.To = from.Unix()
	}

	return e.keepSales(ctx, a.row.ID, page, map[string]string{salesHistoryMark: historyText(h)}, e.opts.Clock.Now())
}

func later(a, b time.Time) time.Time {
	if a.Before(b) {
		return b
	}

	return a
}

// dailySales reads the marketplace's own warehouse once a day: its records, and the orders it saw whole, written as the
// orders feed writes them.
func (e *Engine) dailySales(ctx context.Context, a account, reader marketplace.DailySalesReader, conn marketplace.Conn) error {
	last, err := e.timeMark(ctx, a.row.ID, salesDailyMark)
	if err != nil {
		return err
	}

	now := e.opts.Clock.Now()
	if !last.IsZero() && now.Sub(last) < dailySalesPeriod-Spread {
		return nil
	}

	page, err := reader.DailySales(ctx, conn)
	if err != nil {
		return err
	}

	return e.keepSales(ctx, a.row.ID, page, map[string]string{salesDailyMark: strconv.FormatInt(now.Unix(), 10)}, now)
}

// keepSales writes a page in one transaction: the orders it saw whole, its records (each only when something of it
// changed) and the marks given.
func (e *Engine) keepSales(ctx context.Context, accountID int64, page marketplace.SalesPage, marks map[string]string, now time.Time) error {
	changes, err := e.feedChanges(ctx, accountID, page.Orders, now)
	if err != nil {
		return err
	}

	if len(page.Sales) > 0 {
		list := storedSales(page.Sales)
		changes = append(changes, func(ctx context.Context, q *store.Queries) error {
			_, err := q.PutSales(ctx, accountID, list, now, e.opts.Zone.Location())

			return err
		})
	}

	for feed, mark := range marks {
		changes = append(changes, func(ctx context.Context, q *store.Queries) error { return q.PutMark(ctx, accountID, feed, mark, now) })
	}

	return e.apply(ctx, changes)
}

// storedSales turns an adapter's records into the store's.
func storedSales(list []marketplace.Sale) []store.Sale {
	out := make([]store.Sale, 0, len(list))

	for _, s := range list {
		out = append(out, store.Sale{
			Number: s.Number, Kind: string(s.Kind), Order: s.Order, Product: s.Product, Card: s.Card, Size: s.Size, Barcode: s.Barcode,
			Article: s.Article, Name: s.Name, Units: s.Units, At: s.At, Revenue: s.Revenue, Payout: s.Payout,
			PayoutWorkedOut: s.PayoutWorkedOut, BuyerPrice: s.BuyerPrice, Currency: s.Currency, Status: s.Status, Waiting: s.Waiting,
			Test: s.Test, Charges: storedAmounts(s.Charges), Shown: storedAmounts(s.Shown), DayOnly: s.DayOnly,
		})
	}

	return out
}

func storedAmounts(list []marketplace.Amount) []store.SaleAmount {
	out := make([]store.SaleAmount, 0, len(list))
	for _, a := range list {
		out = append(out, store.SaleAmount{Kind: a.Kind, Amount: a.Kopecks, Group: string(a.Group)})
	}

	return out
}

// namedSales reads the records the unread notifications of an account name (sales.named), each once, at most
// MaxNamedSales a call; the caller marks the notifications read with the writes.
func (e *Engine) namedSales(ctx context.Context, a account, unread []store.Notification) ([]change, error) {
	reader, ok := a.adapter.(marketplace.NamedSalesReader)
	if !ok || !a.adapter.Describe().Supports(marketplace.SalesNamed) {
		return nil, nil
	}

	var numbers []string

	for _, n := range unread {
		numbers = appendNew(numbers, n.Sales...)
	}

	var list []marketplace.Sale

	for start := 0; start < len(numbers); start += reader.MaxNamedSales() {
		part, err := reader.NamedSales(ctx, a.conn(string(marketplace.SalesNamed)), numbers[start:min(start+reader.MaxNamedSales(), len(numbers))])
		if err != nil {
			return nil, err
		}

		list = append(list, part...)
	}

	if len(list) == 0 {
		return nil, nil
	}

	stored, now := storedSales(list), e.opts.Clock.Now()

	return []change{func(ctx context.Context, q *store.Queries) error {
		_, err := q.PutSales(ctx, a.row.ID, stored, now, e.opts.Zone.Location())

		return err
	}}, nil
}
