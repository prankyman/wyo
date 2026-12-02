package memadapter

import (
	"context"
	"slices"
	"strconv"
	"strings"
	gosync "sync"

	"github.com/prankyman/wyo/internal/marketplace"
)

// Stocking is the marketplace in memory that also has a catalogue and stock (Plan 9): it claims products.read and
// stock.read beside every part of Adapter, gives its catalogue a page at a time (PageSize products), and, when changes
// is set, reads it on from a last page's mark by changes, as a marketplace that names when a card changed does.
type Stocking struct {
	*Adapter

	smu      gosync.Mutex
	pageSize int
	changes  bool
	products []marketplace.Product
	changed  map[string]int
	tick     int
	seller   map[string][]marketplace.StockRow
	own      []marketplace.StockRow
	names    []marketplace.Warehouse
	marks    []string
}

// NewStocking returns the stock-reading marketplace in memory.
func NewStocking(pageSize int, changes bool) *Stocking {
	return &Stocking{
		Adapter: New(10), pageSize: pageSize, changes: changes, changed: map[string]int{},
		seller: map[string][]marketplace.StockRow{},
	}
}

// Describe implements marketplace.Adapter: the parts of Adapter and the catalogue and the stock.
func (s *Stocking) Describe() marketplace.Description {
	d := s.Adapter.Describe()
	d.Capabilities = append(d.Capabilities, marketplace.ProductsRead, marketplace.StockRead)
	d.ProductChanges = s.changes

	return d
}

// Capable implements marketplace.Adapter.
func (s *Stocking) Capable(c marketplace.Capability, _ bool) bool { return s.Describe().Supports(c) }

// PutProduct adds or changes a product of the catalogue.
func (s *Stocking) PutProduct(p marketplace.Product) {
	s.smu.Lock()
	defer s.smu.Unlock()

	s.tick++
	s.changed[p.Number] = s.tick
	s.products = slices.DeleteFunc(s.products, func(old marketplace.Product) bool { return old.Number == p.Number })
	s.products = append(s.products, p)
}

// RemoveProduct takes a product out of the catalogue.
func (s *Stocking) RemoveProduct(number string) {
	s.smu.Lock()
	defer s.smu.Unlock()

	s.products = slices.DeleteFunc(s.products, func(p marketplace.Product) bool { return p.Number == number })
}

// SetSellerStock sets the rows a seller's warehouse answers.
func (s *Stocking) SetSellerStock(warehouse string, rows []marketplace.StockRow) {
	s.smu.Lock()
	defer s.smu.Unlock()

	s.seller[warehouse] = rows
}

// SetOwnStock sets the rows of the marketplace's own warehouses, and the names OwnWarehouses gives.
func (s *Stocking) SetOwnStock(rows []marketplace.StockRow, names []marketplace.Warehouse) {
	s.smu.Lock()
	defer s.smu.Unlock()

	s.own, s.names = rows, names
}

// Marks lists the marks the catalogue was read from, in order.
func (s *Stocking) Marks() []string {
	s.smu.Lock()
	defer s.smu.Unlock()

	return slices.Clone(s.marks)
}

// Products implements marketplace.ProductReader. A mark is "<tick>:<offset>": the reading gives the products changed after
// tick, from offset on; the last page's mark is the newest tick with offset 0.
func (s *Stocking) Products(_ context.Context, _ marketplace.Conn, mark string) (marketplace.ProductPage, error) {
	if err := s.failure(); err != nil {
		return marketplace.ProductPage{}, err
	}

	s.smu.Lock()
	defer s.smu.Unlock()

	s.marks = append(s.marks, mark)

	since, offset := 0, 0
	if mark != "" {
		parseMark(mark, &since, &offset)
	}

	var list []marketplace.Product

	for _, p := range s.products {
		if !s.changes || s.changed[p.Number] > since {
			list = append(list, p)
		}
	}

	end := min(offset+s.pageSize, len(list))
	page := marketplace.ProductPage{Products: slices.Clone(list[min(offset, len(list)):end])}

	if end < len(list) {
		page.Mark = formatMark(since, end)

		return page, nil
	}

	page.Done, page.Mark = true, formatMark(s.tick, 0)

	return page, nil
}

// SellerStock implements marketplace.StockReader.
func (s *Stocking) SellerStock(_ context.Context, _ marketplace.Conn, w marketplace.Warehouse, _ []marketplace.Product) ([]marketplace.StockRow, error) {
	if err := s.failure(); err != nil {
		return nil, err
	}

	s.smu.Lock()
	defer s.smu.Unlock()

	return slices.Clone(s.seller[w.Number]), nil
}

// OwnStock implements marketplace.StockReader.
func (s *Stocking) OwnStock(context.Context, marketplace.Conn, []marketplace.Product) ([]marketplace.StockRow, error) {
	if err := s.failure(); err != nil {
		return nil, err
	}

	s.smu.Lock()
	defer s.smu.Unlock()

	return slices.Clone(s.own), nil
}

// OwnWarehouses implements marketplace.StockReader.
func (s *Stocking) OwnWarehouses(context.Context, marketplace.Conn) ([]marketplace.Warehouse, error) {
	s.smu.Lock()
	defer s.smu.Unlock()

	return slices.Clone(s.names), nil
}

func formatMark(since, offset int) string { return strconv.Itoa(since) + ":" + strconv.Itoa(offset) }

// parseMark reads a mark formatMark made; a mark of another shape reads as the beginning.
func parseMark(mark string, since, offset *int) {
	a, b, ok := strings.Cut(mark, ":")
	if !ok {
		return
	}

	*since, _ = strconv.Atoi(a)
	*offset, _ = strconv.Atoi(b)
}
