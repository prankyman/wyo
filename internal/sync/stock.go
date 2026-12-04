package sync

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/purchase"
	"github.com/prankyman/wyo/internal/store"
)

// The marks of the catalogue and the stock in sync_marks: where a reading of the catalogue's changes goes on from, and
// when the catalogue was last read whole and the names of the marketplaces' own warehouses last read (Unix seconds).
const (
	productsMark      = "products"
	productsWholeMark = "products.whole"
	ownNamesMark      = "stock.own.names"
)

// maxCatalogueReadings bounds the pages of one reading of a catalogue: a catalogue that never ends is a defect.
const maxCatalogueReadings = 1000

// RunProducts reads the catalogue of every running account (products.read), each account under its own lock: whole when
// the adapter reads no changes or when the last whole reading is a day old, otherwise by changes from the last page's mark.
// A whole reading drops the products it did not name; then every order line without a name is named from the catalogue.
func (e *Engine) RunProducts(ctx context.Context) error {
	return e.forEachLocked(ctx, []part{{capability: marketplace.ProductsRead, run: e.takeProducts}}, nil)
}

// RunStock reads the stock of every place of every running account (stock.read): each of the seller's warehouses, and the
// marketplace's own warehouses with their names once a day. An account whose catalogue was never read reads it first.
func (e *Engine) RunStock(ctx context.Context) error {
	return e.forEachLocked(ctx, []part{{capability: marketplace.StockRead, run: e.takeStock}}, nil)
}

// timeMark reads a mark that holds a moment; zero when it was never written.
func (e *Engine) timeMark(ctx context.Context, accountID int64, feed string) (time.Time, error) {
	text, err := e.opts.Store.Read().Mark(ctx, accountID, feed)
	if errors.Is(err, store.ErrNotFound) {
		return time.Time{}, nil
	}

	if err != nil {
		return time.Time{}, err
	}

	unix, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return time.Time{}, nil //nolint:nilerr // a mark of another shape is read as never written: the reading is made again
	}

	return time.Unix(unix, 0), nil
}

func (e *Engine) takeProducts(ctx context.Context, a account) error {
	reader, ok := a.adapter.(marketplace.ProductReader)
	if !ok {
		return nil
	}

	now := e.opts.Clock.Now()

	lastWhole, err := e.timeMark(ctx, a.row.ID, productsWholeMark)
	if err != nil {
		return err
	}

	whole := !a.adapter.Describe().ProductChanges || lastWhole.IsZero() || now.Sub(lastWhole) >= wholeCatalogue
	mark := ""

	if !whole {
		if mark, err = e.opts.Store.Read().Mark(ctx, a.row.ID, productsMark); err != nil {
			return err
		}
	}

	conn := a.conn(string(marketplace.ProductsRead))

	var named []string

	for range maxCatalogueReadings {
		page, err := reader.Products(ctx, conn, mark)
		if err != nil {
			return err
		}

		for _, p := range page.Products {
			named = append(named, p.Number)
		}

		if err := e.opts.Store.Do(ctx, func(q *store.Queries) error {
			_, err := q.PutProducts(ctx, a.row.ID, storeProducts(page.Products), now)

			return err
		}); err != nil {
			return err
		}

		mark = page.Mark

		if page.Done {
			return e.endCatalogue(ctx, a.row.ID, whole, named, mark, now)
		}
	}

	return errors.New("the catalogue did not end within its readings")
}

// endCatalogue keeps the last page's mark, and after a whole reading drops what it did not name and records when it was
// made; then it names the order lines without a name.
func (e *Engine) endCatalogue(ctx context.Context, accountID int64, whole bool, named []string, mark string, now time.Time) error {
	return e.opts.Store.Do(ctx, func(q *store.Queries) error {
		if err := q.PutMark(ctx, accountID, productsMark, mark, now); err != nil {
			return err
		}

		if whole {
			if err := q.DropProductsNotNamed(ctx, accountID, named); err != nil {
				return err
			}

			if err := q.PutMark(ctx, accountID, productsWholeMark, strconv.FormatInt(now.Unix(), 10), now); err != nil {
				return err
			}
		}

		_, err := q.NameLinesFromCatalogue(ctx, accountID)

		return err
	})
}

func storeProducts(list []marketplace.Product) []store.Product {
	out := make([]store.Product, 0, len(list))
	for _, p := range list {
		out = append(out, store.Product{
			Number: p.Number, Card: p.Card, Article: p.Article, Name: p.Name, Size: p.Size, Barcodes: p.Barcodes, Archived: p.Archived, State: p.State,
		})
	}

	return out
}

func marketplaceProducts(list []store.Product) []marketplace.Product {
	out := make([]marketplace.Product, 0, len(list))
	for _, p := range list {
		out = append(out, marketplace.Product{
			Number: p.Number, Card: p.Card, Article: p.Article, Name: p.Name, Size: p.Size, Barcodes: p.Barcodes, Archived: p.Archived, State: p.State,
		})
	}

	return out
}

func storeStock(list []marketplace.StockRow) []store.StockRow {
	out := make([]store.StockRow, 0, len(list))
	for _, r := range list {
		out = append(out, store.StockRow{
			Product: r.Product, Available: r.Available, Reserved: r.Reserved, Total: r.Total, ToBuyers: r.ToBuyers,
			FromBuyers: r.FromBuyers, OnTheWay: r.OnTheWay, Planned: r.Planned, Other: r.Other,
		})
	}

	return out
}

func (e *Engine) takeStock(ctx context.Context, a account) error {
	reader, ok := a.adapter.(marketplace.StockReader)
	if !ok {
		return nil
	}

	catalogue, err := e.opts.Store.Read().Products(ctx, a.row.ID)
	if err != nil {
		return err
	}

	if len(catalogue) == 0 && a.adapter.Describe().Supports(marketplace.ProductsRead) {
		if err := e.takeProducts(ctx, a); err != nil {
			return err
		}

		if catalogue, err = e.opts.Store.Read().Products(ctx, a.row.ID); err != nil {
			return err
		}
	}

	products := marketplaceProducts(catalogue)
	conn := a.conn(string(marketplace.StockRead))

	if err := e.takeSellerStock(ctx, a, reader, conn, products); err != nil {
		return err
	}

	return e.takeOwnStock(ctx, a, reader, conn, products)
}

// takeSellerStock reads each of the seller's warehouses the account keeps; a place the marketplace does not give is skipped.
func (e *Engine) takeSellerStock(ctx context.Context, a account, reader marketplace.StockReader, conn marketplace.Conn, products []marketplace.Product) error {
	warehouses, err := e.opts.Store.Read().Warehouses(ctx, a.row.ID)
	if err != nil {
		return err
	}

	for _, w := range warehouses {
		rows, err := reader.SellerStock(ctx, conn, marketplace.Warehouse{
			Number: w.Number, Name: w.Name, SellerDelivers: w.SellerDelivers, LabelType: w.LabelType, AutoAssembly: w.AutoAssembly,
			Express: w.Express, Group: w.Group, GroupName: w.GroupName, Shop: w.Shop,
		}, products)
		if errors.Is(err, marketplace.ErrPlaceNotGiven) {
			// The place holds no number, never 0, and is marked so; the caller's journal holds the refusal.
			if err := e.opts.Store.Do(ctx, func(q *store.Queries) error {
				return q.MarkPlaceNotGiven(ctx, a.row.ID, false, w.Number, e.opts.Clock.Now())
			}); err != nil {
				return err
			}

			continue
		}

		if err != nil {
			return err
		}

		if err := e.opts.Store.Do(ctx, func(q *store.Queries) error {
			return q.ReplacePlaceStock(ctx, a.row.ID, false, w.Number, storeStock(rows), e.opts.Clock.Now())
		}); err != nil {
			return err
		}
	}

	return nil
}

// takeOwnStock reads the marketplace's own warehouses: each warehouse its answer names, and each it named before, which
// now holds nothing; the names come with the rows or, once a day, from OwnWarehouses.
func (e *Engine) takeOwnStock(ctx context.Context, a account, reader marketplace.StockReader, conn marketplace.Conn, products []marketplace.Product) error {
	rows, err := reader.OwnStock(ctx, conn, products)
	if err != nil {
		return err
	}

	now := e.opts.Clock.Now()
	byWarehouse := map[string][]marketplace.StockRow{}
	names := map[string]string{}

	for _, r := range rows {
		byWarehouse[r.Warehouse] = append(byWarehouse[r.Warehouse], r)
		if r.WarehouseName != "" {
			names[r.Warehouse] = r.WarehouseName
		}
	}

	reads, err := e.opts.Store.Read().StockReads(ctx)
	if err != nil {
		return err
	}

	for _, r := range reads {
		if r.AccountID == a.row.ID && r.Own {
			byWarehouse[r.Warehouse] = append(byWarehouse[r.Warehouse], []marketplace.StockRow{}...)
		}
	}

	if err := e.ownNames(ctx, a, reader, conn, names, now); err != nil {
		return err
	}

	return e.opts.Store.Do(ctx, func(q *store.Queries) error {
		for warehouse, list := range byWarehouse {
			if err := q.ReplacePlaceStock(ctx, a.row.ID, true, warehouse, storeStock(list), now); err != nil {
				return err
			}
		}

		own := make([]store.OwnWarehouse, 0, len(names))
		for number, name := range names {
			own = append(own, store.OwnWarehouse{Number: number, Name: name})
		}

		if err := q.PutOwnWarehouses(ctx, a.row.ID, own, now); err != nil {
			return err
		}

		// The record of the day (Plan 13, section A), in the same transaction as the reading.
		_, err := purchase.RecordDay(ctx, q, a.row.ID, e.opts.Zone.Today(now))

		return err
	})
}

// PruneStockDays is the night's prune of the record of stock: today in the owner's zone and the 60 days before it are kept.
func (e *Engine) PruneStockDays(ctx context.Context) error {
	return e.opts.Store.Do(ctx, func(q *store.Queries) error {
		_, err := purchase.Prune(ctx, q, e.opts.Zone.Today(e.opts.Clock.Now()))

		return err
	})
}

// ownNames adds to names the names OwnWarehouses gives, read once a day.
func (e *Engine) ownNames(ctx context.Context, a account, reader marketplace.StockReader, conn marketplace.Conn, names map[string]string, now time.Time) error {
	last, err := e.timeMark(ctx, a.row.ID, ownNamesMark)
	if err != nil || (!last.IsZero() && now.Sub(last) < ownNamesPeriod) {
		return err
	}

	list, err := reader.OwnWarehouses(ctx, conn)
	if err != nil {
		return err
	}

	for _, w := range list {
		if w.Name != "" {
			names[w.Number] = w.Name
		}
	}

	return e.opts.Store.Do(ctx, func(q *store.Queries) error {
		return q.PutMark(ctx, a.row.ID, ownNamesMark, strconv.FormatInt(now.Unix(), 10), now)
	})
}
