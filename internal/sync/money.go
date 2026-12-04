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

// The money documents (Plan 11, section E): a marketplace's own account of money, read once a day for the recent days it may
// still add to or change, and for the 12 months before them once, a few documents at a time.

// The marks of the money documents in sync_marks: when the recent documents were last read (Unix seconds), and the history
// still to read (moneyHistory, JSON).
const (
	moneyDailyMark   = "money.daily"
	moneyHistoryMark = "money.history"
)

const (
	// moneyPeriod is how often the job wakes: each time it reads a few documents of the history, within the budget, until the
	// history is read; the recent documents are read once in moneyDailyPeriod.
	moneyPeriod = 10 * time.Minute
	// moneyDailyPeriod is how often the recent documents, the control totals and the names of the kinds of charge are read.
	moneyDailyPeriod = 24 * time.Hour
	// moneyMaxWait is how long a request of the money documents waits in place for its budget: a marketplace may allow one a
	// minute, or one report in two minutes, so a document of two requests is read in one go. The job waits
	// under a lock of its own (moneyLockOf), so its waits hold up no other reading of the account.
	moneyMaxWait = 3 * time.Minute
)

// moneyHistory is what is left of an account's history of money documents, kept as JSON in its mark: the documents still to
// read (Queue, the newest first), listed once when the history began; Stopped is the refusal that ended it before its start.
type moneyHistory struct {
	Queue   []marketplace.MoneyDocumentRef `json:"queue"`
	Stopped *HistoryStop                   `json:"stopped,omitempty"`
}

func (h moneyHistory) done() bool { return h.Stopped != nil || len(h.Queue) == 0 }

// MoneyHistoryState is how far an account's money documents have come: when the recent ones were last read (ReadAt, zero
// before the first reading), and the history — begun, the documents still to read (Left), ended (Done) or ended early by a
// refusal (Stopped).
type MoneyHistoryState struct {
	ReadAt  time.Time
	Begun   bool
	Left    int
	Done    bool
	Stopped *HistoryStop
}

// RunMoney reads the money documents of every running account (money.read), each account under its own lock: once a day the
// recent documents, the control totals and the names of the kinds of charge; each time a few documents of the history.
func (e *Engine) RunMoney(ctx context.Context) error {
	return e.forEachLockedBy(ctx, []part{{capability: marketplace.MoneyRead, run: func(ctx context.Context, a account) error {
		return e.takeMoney(ctx, a, false)
	}}}, nil, e.moneyLockOf)
}

// ReadMoneyNow is RunMoney that reads the recent documents whatever the day's mark says: only a build for development and
// tests asks it, so that a browser test sees at once what it changed in a fake marketplace.
func (e *Engine) ReadMoneyNow(ctx context.Context) error {
	return e.forEachLockedBy(ctx, []part{{capability: marketplace.MoneyRead, run: func(ctx context.Context, a account) error {
		return e.takeMoney(ctx, a, true)
	}}}, nil, e.moneyLockOf)
}

// MoneyHistory says how far the money documents of an account have come.
func (e *Engine) MoneyHistory(ctx context.Context, accountID int64) (MoneyHistoryState, error) {
	readAt, err := e.timeMark(ctx, accountID, moneyDailyMark)
	if err != nil {
		return MoneyHistoryState{}, err
	}

	h, found, err := e.moneyHistoryOf(ctx, accountID)
	if err != nil || !found {
		return MoneyHistoryState{ReadAt: readAt}, err
	}

	return MoneyHistoryState{ReadAt: readAt, Begun: true, Left: len(h.Queue), Done: h.done(), Stopped: h.Stopped}, nil
}

func (e *Engine) moneyHistoryOf(ctx context.Context, accountID int64) (moneyHistory, bool, error) {
	text, err := e.opts.Store.Read().Mark(ctx, accountID, moneyHistoryMark)
	if errors.Is(err, store.ErrNotFound) {
		return moneyHistory{}, false, nil
	}

	if err != nil {
		return moneyHistory{}, false, err
	}

	var h moneyHistory
	if err := json.Unmarshal([]byte(text), &h); err != nil {
		return moneyHistory{}, false, nil //nolint:nilerr // a mark of another shape is read as never written: the history is listed again
	}

	return h, true, nil
}

func (e *Engine) takeMoney(ctx context.Context, a account, now bool) error {
	reader, ok := a.adapter.(marketplace.MoneyReader)
	if !ok {
		return nil
	}

	target := targetOf(a.row, a.adapter, string(marketplace.MoneyRead))
	target.MaxWait = moneyMaxWait
	conn := e.opts.Caller.Conn(target)

	if err := e.recentMoney(ctx, a, reader, conn, now); err != nil {
		return err
	}

	return e.moneyHistoryPart(ctx, a, reader, conn)
}

// recentMoney reads, once a day, the documents of the recent days that are new or changed, then the control totals and the
// names of the kinds of charge of an adapter that gives them; at once when asked (anyway). The mark is written last, so a
// reading that fails is made again at the job's next wake.
func (e *Engine) recentMoney(ctx context.Context, a account, reader marketplace.MoneyReader, conn marketplace.Conn, anyway bool) error {
	last, err := e.timeMark(ctx, a.row.ID, moneyDailyMark)
	if err != nil {
		return err
	}

	now := e.opts.Clock.Now()
	if !anyway && !last.IsZero() && now.Sub(last) < moneyDailyPeriod-Spread {
		return nil
	}

	refs, err := reader.RecentMoney(ctx, conn, now)
	if err != nil {
		return err
	}

	for _, ref := range refs {
		if err := e.moneyDocument(ctx, a, reader, conn, ref, true, nil); err != nil {
			return err
		}
	}

	if err := e.moneyControls(ctx, a, conn, now); err != nil {
		return err
	}

	if err := e.moneyNames(ctx, a, conn); err != nil {
		return err
	}

	return e.apply(ctx, []change{func(ctx context.Context, q *store.Queries) error {
		return q.PutMark(ctx, a.row.ID, moneyDailyMark, strconv.FormatInt(now.Unix(), 10), now)
	}})
}

// moneyDocument reads one document, unless onlyChanged and the document kept has the Version the list gives, and writes it
// with the marks given, in one transaction.
func (e *Engine) moneyDocument(
	ctx context.Context, a account, reader marketplace.MoneyReader, conn marketplace.Conn, ref marketplace.MoneyDocumentRef, onlyChanged bool,
	marks map[string]string,
) error {
	if onlyChanged && ref.Version != "" {
		kept, found, err := e.opts.Store.Read().MoneyDocumentByNumber(ctx, a.row.ID, ref.Number)
		if err != nil {
			return err
		}

		if found && kept.Version == ref.Version {
			return nil
		}
	}

	doc, err := reader.ReadMoney(ctx, conn, ref)
	if err != nil {
		return err
	}

	rows := storedMoney(doc, a.adapter.Describe().MoneyByDays)
	now := e.opts.Clock.Now()
	changes := []change{func(ctx context.Context, q *store.Queries) error {
		return q.PutMoneyDocument(ctx, a.row.ID, rows, now, e.opts.Zone.Location())
	}}

	for feed, mark := range marks {
		changes = append(changes, func(ctx context.Context, q *store.Queries) error { return q.PutMark(ctx, a.row.ID, feed, mark, now) })
	}

	return e.apply(ctx, changes)
}

// moneyHistoryPart lists the history once, when it was never begun — the documents of the marketplace's history before now
// — and then reads the next documents of it, as many as the adapter reads at a time. A document the marketplace refuses for
// its age ends the history and keeps the refusal's words for the account's card; the account is not refused for it.
func (e *Engine) moneyHistoryPart(ctx context.Context, a account, reader marketplace.MoneyReader, conn marketplace.Conn) error {
	h, found, err := e.moneyHistoryOf(ctx, a.row.ID)
	if err != nil {
		return err
	}

	if !found {
		now := e.opts.Clock.Now()

		refs, err := reader.MoneyHistory(ctx, conn, now.Add(-a.adapter.Describe().MoneyHistory), now)
		if err != nil {
			return err
		}

		h = moneyHistory{Queue: refs}
		if err := e.apply(ctx, []change{func(ctx context.Context, q *store.Queries) error {
			return q.PutMark(ctx, a.row.ID, moneyHistoryMark, moneyHistoryText(h), now)
		}}); err != nil {
			return err
		}
	}

	for range max(a.adapter.Describe().MoneyPerReading, 1) {
		if h.done() {
			return nil
		}

		ref := h.Queue[0]
		h.Queue = h.Queue[1:]

		err := e.moneyDocument(ctx, a, reader, conn, ref, false, map[string]string{moneyHistoryMark: moneyHistoryText(h)})

		var refusal *marketplace.Refusal

		switch {
		case errors.As(err, &refusal) && refusal.Code == marketplace.MoneyTooOld:
			text, _ := refusal.Params["text"].(string)
			h = moneyHistory{Stopped: &HistoryStop{Code: refusal.Code, Text: text}}

			return e.apply(ctx, []change{func(ctx context.Context, q *store.Queries) error {
				return q.PutMark(ctx, a.row.ID, moneyHistoryMark, moneyHistoryText(h), e.opts.Clock.Now())
			}})
		case err != nil:
			return err
		}
	}

	return nil
}

func moneyHistoryText(h moneyHistory) string {
	raw, _ := json.Marshal(h) // texts and numbers always encode

	return string(raw)
}

// moneyControls keeps the control totals of the recent periods of an adapter that gives them apart from its documents.
func (e *Engine) moneyControls(ctx context.Context, a account, conn marketplace.Conn, now time.Time) error {
	reader, ok := a.adapter.(marketplace.MoneyControlReader)
	if !ok {
		return nil
	}

	list, err := reader.MoneyControls(ctx, conn, now)
	if err != nil || len(list) == 0 {
		return err
	}

	return e.apply(ctx, []change{func(ctx context.Context, q *store.Queries) error {
		for _, c := range list {
			err := q.PutMoneyControl(ctx, store.MoneyControl{AccountID: a.row.ID, From: c.From, To: c.To, Control: c.Kopecks, ReadAt: now})
			if err != nil {
				return err
			}
		}

		return nil
	}})
}

// moneyNames keeps the names of the kinds of charge of an adapter whose documents name them by numbers.
func (e *Engine) moneyNames(ctx context.Context, a account, conn marketplace.Conn) error {
	namer, ok := a.adapter.(marketplace.MoneyNamer)
	if !ok {
		return nil
	}

	list, err := namer.MoneyNames(ctx, conn)
	if err != nil || len(list) == 0 {
		return err
	}

	names := make([]store.MarketplaceName, 0, len(list))
	for _, n := range list {
		names = append(names, store.MarketplaceName{Number: n.Number, Name: n.Name, Description: n.Description})
	}

	now := e.opts.Clock.Now()

	return e.apply(ctx, []change{func(ctx context.Context, q *store.Queries) error {
		return q.PutMarketplaceNames(ctx, a.row.ID, names, now)
	}})
}

// storedMoney turns a document read, or loaded from a file, into the rows the store keeps; a loaded document's Total is its own
// sum.
func storedMoney(doc marketplace.MoneyDocument, byDays bool) store.MoneyRows {
	rows := store.MoneyRows{
		MoneyDocument: store.MoneyDocument{
			Number: doc.Number, From: doc.From, To: doc.To, Version: doc.Version, Control: doc.Control, Contract: doc.Contract, Title: doc.Title,
			Issued: doc.Issued,
		},
		ByDays: byDays,
	}

	if doc.Sum != nil {
		rows.Total = *doc.Sum
	}

	for _, s := range doc.Sales {
		sale := storedSales([]marketplace.Sale{s.Sale})[0]
		sale.RowKind = s.RowKind
		rows.Sales = append(rows.Sales, store.MoneySale{Sale: sale, ByOrder: s.ByOrder, PayoutFrom: s.PayoutFrom, Words: s.Words})
	}

	for _, c := range doc.Charges {
		rows.Charges = append(rows.Charges, store.Charge{
			Kind: c.Kind, Group: string(c.Group), Amount: c.Kopecks, Day: c.Day, Order: c.Order, Product: c.Product, Card: c.Card,
			Size: c.Size, Barcode: c.Barcode, Article: c.Article, Currency: c.Currency, Bonus: c.Bonus, Campaign: c.Campaign,
			CampaignName: c.CampaignName,
		})
	}

	return rows
}
