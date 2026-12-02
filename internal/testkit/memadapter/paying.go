package memadapter

import (
	"context"
	"slices"
	stdsync "sync"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
)

// MoneyBook is the money documents of a marketplace in memory (Plan 11): the documents by their numbers, the ones listed as
// recent and as the history, the control totals and the names of the kinds of charge, with a count of each reading.
type MoneyBook struct {
	mu   stdsync.Mutex
	fail func() error

	docs      map[string]marketplace.MoneyDocument
	recent    []string
	history   []string
	refuseOld string
	controls  []marketplace.MoneyControl
	names     []marketplace.MoneyName

	reads       []string
	recentReads int
	histories   [][2]time.Time
}

func newMoneyBook(fail func() error) *MoneyBook {
	return &MoneyBook{fail: fail, docs: map[string]marketplace.MoneyDocument{}}
}

// PutDocument keeps a document; recent lists it among the recent documents, else it is listed in the history.
func (b *MoneyBook) PutDocument(doc marketplace.MoneyDocument, recent bool) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if _, known := b.docs[doc.Number]; !known {
		if recent {
			b.recent = append(b.recent, doc.Number)
		} else {
			b.history = append(b.history, doc.Number)
		}
	}

	b.docs[doc.Number] = doc
}

// RefuseFrom makes the document of the number given, and every one listed after it in the history, refused for its age.
func (b *MoneyBook) RefuseFrom(number string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.refuseOld = number
}

// SetControls sets the control totals the marketplace gives for periods.
func (b *MoneyBook) SetControls(list []marketplace.MoneyControl) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.controls = list
}

// SetNames sets the names of the kinds of charge.
func (b *MoneyBook) SetNames(list []marketplace.MoneyName) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.names = list
}

// Reads lists the numbers of the documents read, in order.
func (b *MoneyBook) Reads() []string {
	b.mu.Lock()
	defer b.mu.Unlock()

	return slices.Clone(b.reads)
}

// RecentReads is how many times the recent documents were listed.
func (b *MoneyBook) RecentReads() int {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.recentReads
}

// Histories lists the windows the history was listed for.
func (b *MoneyBook) Histories() [][2]time.Time {
	b.mu.Lock()
	defer b.mu.Unlock()

	return slices.Clone(b.histories)
}

func (b *MoneyBook) refs(numbers []string) []marketplace.MoneyDocumentRef {
	out := make([]marketplace.MoneyDocumentRef, 0, len(numbers))
	for _, n := range numbers {
		out = append(out, b.docs[n].MoneyDocumentRef)
	}

	return out
}

// RecentMoney implements marketplace.MoneyReader.
func (b *MoneyBook) RecentMoney(context.Context, marketplace.Conn, time.Time) ([]marketplace.MoneyDocumentRef, error) {
	if err := b.fail(); err != nil {
		return nil, err
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	b.recentReads++

	return b.refs(b.recent), nil
}

// MoneyHistory implements marketplace.MoneyReader: the history's documents in the order they were put.
func (b *MoneyBook) MoneyHistory(_ context.Context, _ marketplace.Conn, from, to time.Time) ([]marketplace.MoneyDocumentRef, error) {
	if err := b.fail(); err != nil {
		return nil, err
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	b.histories = append(b.histories, [2]time.Time{from, to})

	return b.refs(b.history), nil
}

// ReadMoney implements marketplace.MoneyReader.
func (b *MoneyBook) ReadMoney(_ context.Context, _ marketplace.Conn, ref marketplace.MoneyDocumentRef) (marketplace.MoneyDocument, error) {
	if err := b.fail(); err != nil {
		return marketplace.MoneyDocument{}, err
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	b.reads = append(b.reads, ref.Number)

	if b.refuseOld != "" {
		if at := slices.Index(b.history, ref.Number); at >= 0 && at >= slices.Index(b.history, b.refuseOld) {
			return marketplace.MoneyDocument{}, &marketplace.Refusal{
				Code: marketplace.MoneyTooOld, Params: map[string]any{"text": "Данные старше 90 дней недоступны"},
			}
		}
	}

	return b.docs[ref.Number], nil
}

// MoneyControls implements marketplace.MoneyControlReader.
func (b *MoneyBook) MoneyControls(context.Context, marketplace.Conn, time.Time) ([]marketplace.MoneyControl, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	return slices.Clone(b.controls), nil
}

// MoneyNames implements marketplace.MoneyNamer.
func (b *MoneyBook) MoneyNames(context.Context, marketplace.Conn) ([]marketplace.MoneyName, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	return slices.Clone(b.names), nil
}

// moneyHistory is how far back the money documents of the marketplace in memory reach.
const moneyHistory = 365 * 24 * time.Hour

// Paying is the selling marketplace in memory that also gives its money documents: it claims money.read beside sales.read,
// and reads perReading documents of its history at a time.
type Paying struct {
	*Selling
	*MoneyBook

	perReading int
}

// NewPaying returns the paying marketplace in memory; it reads perReading documents of its history at a time.
func NewPaying(perReading int) *Paying {
	s := NewSelling(10)

	return &Paying{Selling: s, MoneyBook: newMoneyBook(s.failure), perReading: perReading}
}

// Describe implements marketplace.Adapter.
func (p *Paying) Describe() marketplace.Description {
	d := p.Selling.Describe()
	d.Capabilities = append(d.Capabilities, marketplace.MoneyRead)
	d.MoneyHistory = moneyHistory
	d.MoneyPerReading = p.perReading

	return d
}

// Capable implements marketplace.Adapter: a test key reads no sales and no money, as at a marketplace without a test mode.
func (p *Paying) Capable(c marketplace.Capability, test bool) bool {
	return p.Describe().Supports(c) && ((c != marketplace.SalesRead && c != marketplace.MoneyRead) || !test)
}
