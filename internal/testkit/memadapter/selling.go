package memadapter

import (
	"context"
	"slices"
	gosync "sync"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
)

// SalesBook is the sales of a marketplace in memory (Plan 10): records kept by their numbers, each with the tick of its
// last change, read on from a mark a page at a time as a marketplace that lists its sales by changes does. Selling,
// WindowSelling and NotifyingSelling read it.
type SalesBook struct {
	fail func() error

	mu        gosync.Mutex
	pageSize  int
	records   []marketplace.Sale
	changed   map[string]int
	tick      int
	marks     []string
	since     []time.Time
	windows   [][2]time.Time
	refuse    time.Time
	daily     marketplace.SalesPage
	dailyRead int
	named     [][]string
}

func newSalesBook(fail func() error, pageSize int) *SalesBook {
	return &SalesBook{fail: fail, pageSize: pageSize, changed: map[string]int{}}
}

// PutSale adds a record or changes the record of its number.
func (b *SalesBook) PutSale(s marketplace.Sale) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.tick++
	b.changed[s.Number] = b.tick
	b.records = slices.DeleteFunc(b.records, func(old marketplace.Sale) bool { return old.Number == s.Number })
	b.records = append(b.records, s)
}

// Marks lists the marks the sales were read from, in order.
func (b *SalesBook) Marks() []string {
	b.mu.Lock()
	defer b.mu.Unlock()

	return slices.Clone(b.marks)
}

// Since lists the moments a reading from an empty mark started at, in order.
func (b *SalesBook) Since() []time.Time {
	b.mu.Lock()
	defer b.mu.Unlock()

	return slices.Clone(b.since)
}

// Sales implements marketplace.SalesReader. A mark is "<tick>:<offset>", as the catalogue's of Stocking: the records
// changed after tick, from offset on. A reading that began at an empty mark gives, on every page, only the records whose
// moment is not before since (a record without a moment too).
func (b *SalesBook) Sales(_ context.Context, _ marketplace.Conn, mark string, since time.Time) (marketplace.SalesPage, error) {
	if err := b.fail(); err != nil {
		return marketplace.SalesPage{}, err
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	b.marks = append(b.marks, mark)

	after, offset := 0, 0
	if mark == "" {
		b.since = append(b.since, since)
	} else {
		parseMark(mark, &after, &offset)
	}

	var list []marketplace.Sale

	for _, s := range b.records {
		if b.changed[s.Number] > after && (after > 0 || s.At.IsZero() || !s.At.Before(since)) {
			list = append(list, s)
		}
	}

	end := min(offset+b.pageSize, len(list))
	page := marketplace.SalesPage{Sales: slices.Clone(list[min(offset, len(list)):end])}

	if end < len(list) {
		page.Mark = formatMark(after, end)

		return page, nil
	}

	page.Done, page.Mark = true, formatMark(b.tick, 0)

	return page, nil
}

// RefuseWindowsBefore makes a window of the history that starts before a moment refused, as a marketplace that keeps its
// sales for a shorter time than it says refuses it.
func (b *SalesBook) RefuseWindowsBefore(at time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.refuse = at
}

// Windows lists the windows of the history read, in order.
func (b *SalesBook) Windows() [][2]time.Time {
	b.mu.Lock()
	defer b.mu.Unlock()

	return slices.Clone(b.windows)
}

// CodeWindowRefused is the code of a window of the history the marketplace in memory refuses; its text is in the
// refusal's "text", as an adapter gives a marketplace's own words.
const CodeWindowRefused = "memory.window.refused"

func (b *SalesBook) window(from, to time.Time) (marketplace.SalesPage, error) {
	if err := b.fail(); err != nil {
		return marketplace.SalesPage{}, err
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	b.windows = append(b.windows, [2]time.Time{from, to})

	if from.Before(b.refuse) {
		return marketplace.SalesPage{}, &marketplace.Refusal{
			Code: CodeWindowRefused, Status: 400, Params: map[string]any{"text": "Период слишком старый"},
		}
	}

	var list []marketplace.Sale

	for _, s := range b.records {
		if !s.At.IsZero() && !s.At.Before(from) && s.At.Before(to) {
			list = append(list, s)
		}
	}

	return marketplace.SalesPage{Sales: list, Done: true}, nil
}

// SetDaily sets what the daily reading gives: records and the orders it saw whole.
func (b *SalesBook) SetDaily(sales []marketplace.Sale, orders []marketplace.FeedRow) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.daily = marketplace.SalesPage{Sales: sales, Orders: orders, Done: true}
}

// DailyReads is how many times the daily reading was read.
func (b *SalesBook) DailyReads() int {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.dailyRead
}

func (b *SalesBook) readDaily() (marketplace.SalesPage, error) {
	if err := b.fail(); err != nil {
		return marketplace.SalesPage{}, err
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	b.dailyRead++

	return b.daily, nil
}

// NamedCalls lists the numbers each reading of named records asked for.
func (b *SalesBook) NamedCalls() [][]string {
	b.mu.Lock()
	defer b.mu.Unlock()

	return slices.Clone(b.named)
}

// NamedSales implements marketplace.NamedSalesReader: the records of the numbers given; a number of no record is left out.
func (b *SalesBook) NamedSales(_ context.Context, _ marketplace.Conn, numbers []string) ([]marketplace.Sale, error) {
	if err := b.fail(); err != nil {
		return nil, err
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	b.named = append(b.named, slices.Clone(numbers))

	var list []marketplace.Sale

	for _, s := range b.records {
		if slices.Contains(numbers, s.Number) {
			list = append(list, s)
		}
	}

	return list, nil
}

// MaxNamedSales implements marketplace.NamedSalesReader.
func (b *SalesBook) MaxNamedSales() int { return 2 }

// salesHistory is how far back the history of the marketplace in memory reaches.
const salesHistory = 90 * 24 * time.Hour

// Selling is the marketplace in memory that also sells: it claims sales.read beside every part of Adapter and reads its
// history by Sales, from the start of the history, as a marketplace without windows does.
type Selling struct {
	*Adapter
	*SalesBook
}

// NewSelling returns the selling marketplace in memory; it gives pageSize records a page.
func NewSelling(pageSize int) *Selling {
	a := New(10)

	return &Selling{Adapter: a, SalesBook: newSalesBook(a.failure, pageSize)}
}

// Describe implements marketplace.Adapter.
func (s *Selling) Describe() marketplace.Description {
	d := s.Adapter.Describe()
	d.Capabilities = append(d.Capabilities, marketplace.SalesRead)
	d.SalesHistory = salesHistory

	return d
}

// Capable implements marketplace.Adapter: a test key reads no sales, as at a marketplace without a test mode for them.
func (s *Selling) Capable(c marketplace.Capability, test bool) bool {
	return s.Describe().Supports(c) && (c != marketplace.SalesRead || !test)
}

// WindowSelling is the selling marketplace that lists its history by the days of its records, a window at a time, and
// reads its own warehouse's orders once a day, as a marketplace with windows does.
type WindowSelling struct{ *Selling }

// NewWindowSelling returns the marketplace in memory that reads its history by windows.
func NewWindowSelling(pageSize int) *WindowSelling {
	return &WindowSelling{Selling: NewSelling(pageSize)}
}

// Describe implements marketplace.Adapter.
func (w *WindowSelling) Describe() marketplace.Description {
	d := w.Selling.Describe()
	d.OwnOrdersWindow = 90 * 24 * time.Hour

	return d
}

// SalesWindow implements marketplace.SalesWindowReader.
func (w *WindowSelling) SalesWindow(_ context.Context, _ marketplace.Conn, from, to time.Time) (marketplace.SalesPage, error) {
	return w.window(from, to)
}

// DailySales implements marketplace.DailySalesReader.
func (w *WindowSelling) DailySales(context.Context, marketplace.Conn) (marketplace.SalesPage, error) {
	return w.readDaily()
}

// NotifyingSelling is the marketplace read by changes that sends notifications and sells: a notification names records
// by their numbers (sales.named), as Яндекс Маркет's notifications of returns do.
type NotifyingSelling struct {
	*Notifying
	*SalesBook
}

// NewNotifyingSelling returns the notifying marketplace in memory that sells.
func NewNotifyingSelling(maxNamed int) *NotifyingSelling {
	n := NewNotifying(maxNamed)

	return &NotifyingSelling{Notifying: n, SalesBook: newSalesBook(n.failure, 10)}
}

// Describe implements marketplace.Adapter.
func (n *NotifyingSelling) Describe() marketplace.Description {
	d := n.Notifying.Describe()
	d.Capabilities = append(d.Capabilities, marketplace.SalesRead, marketplace.SalesNamed)
	d.SalesHistory = salesHistory

	return d
}

// Capable implements marketplace.Adapter.
func (n *NotifyingSelling) Capable(c marketplace.Capability, _ bool) bool {
	return n.Describe().Supports(c)
}
