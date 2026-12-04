package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"maps"
	"slices"
	"time"

	"github.com/prankyman/wyo/internal/store/db"
)

// Product is one marketplace product of an account as the wyo server last read it (Plan 9): Number is the one its stock
// is kept by, Card its other number. ReadAt is when its row was last written, which a reading that changed nothing does
// not move.
type Product struct {
	AccountID int64
	Number    string
	Card      string
	Article   string
	Name      string
	Size      string
	Barcodes  []string
	Archived  bool
	// State is the marketplace's own code of the card's state that the owner must see (Plan 15: Мегамаркет's BLOCKED); empty for a
	// card on sale.
	State  string
	ReadAt time.Time
}

// OwnWarehouse is a warehouse a marketplace runs itself, with the name the marketplace gives it.
type OwnWarehouse struct {
	AccountID int64
	Number    string
	Name      string
}

// StockRow is one product's numbers in one warehouse: Own for a warehouse the marketplace runs itself. A number is nil when
// the marketplace does not give it there; Other holds further kinds in the marketplace's own words. ReadAt is when the row
// last changed.
type StockRow struct {
	AccountID  int64
	Own        bool
	Warehouse  string
	Product    string
	Available  *int64
	Reserved   *int64
	Total      *int64
	ToBuyers   *int64
	FromBuyers *int64
	OnTheWay   *int64
	Planned    *int64
	Other      map[string]int64
	ReadAt     time.Time
}

// StockRead is when a warehouse's stock was last read, whatever the answer held.
type StockRead struct {
	AccountID int64
	Own       bool
	Warehouse string
	ReadAt    time.Time
	// NotGiven says the marketplace refused the place's stock at its last reading (Plan 15); ReadAt is then that moment.
	NotGiven bool
}

// PutProducts writes the products given and says how many rows it wrote: a product whose fields did not change is not
// written again.
func (q *Queries) PutProducts(ctx context.Context, accountID int64, list []Product, at time.Time) (int, error) {
	written := 0

	for _, p := range list {
		n, err := q.q.UpsertProduct(ctx, db.UpsertProductParams{
			AccountID: accountID, Number: p.Number, Card: p.Card, Article: p.Article, Name: p.Name, Size: p.Size,
			Barcodes: words(p.Barcodes), Archived: boolInt(p.Archived), State: p.State, ReadAt: seconds(at),
		})
		if err != nil {
			return written, kind(err)
		}

		written += int(n)
	}

	return written, nil
}

// DropProductsNotNamed deletes, with their stock, the account's products a whole reading of its catalogue did not name.
func (q *Queries) DropProductsNotNamed(ctx context.Context, accountID int64, named []string) error {
	kept, err := q.Products(ctx, accountID)
	if err != nil {
		return err
	}

	for _, p := range kept {
		if slices.Contains(named, p.Number) {
			continue
		}

		if err := q.q.DeleteStockOfProduct(ctx, db.DeleteStockOfProductParams{AccountID: accountID, Product: p.Number}); err != nil {
			return kind(err)
		}

		if err := q.q.DeleteProduct(ctx, db.DeleteProductParams{AccountID: accountID, Number: p.Number}); err != nil {
			return kind(err)
		}
	}

	return nil
}

func productOf(row db.MarketplaceProduct) Product {
	return Product{
		AccountID: row.AccountID, Number: row.Number, Card: row.Card, Article: row.Article, Name: row.Name, Size: row.Size,
		Barcodes: wordsOf(row.Barcodes), Archived: row.Archived == 1, State: row.State, ReadAt: moment(row.ReadAt),
	}
}

// Products lists an account's products by article and size.
func (q *Queries) Products(ctx context.Context, accountID int64) ([]Product, error) {
	rows, err := q.q.ListProducts(ctx, accountID)
	if err != nil {
		return nil, kind(err)
	}

	list := make([]Product, 0, len(rows))
	for _, row := range rows {
		list = append(list, productOf(row))
	}

	return list, nil
}

// AllProducts lists the products of every account.
func (q *Queries) AllProducts(ctx context.Context) ([]Product, error) {
	rows, err := q.q.ListAllProducts(ctx)
	if err != nil {
		return nil, kind(err)
	}

	list := make([]Product, 0, len(rows))
	for _, row := range rows {
		list = append(list, productOf(row))
	}

	return list, nil
}

// PutOwnWarehouses writes the names of the warehouses a marketplace runs itself; a name that did not change is not written.
func (q *Queries) PutOwnWarehouses(ctx context.Context, accountID int64, list []OwnWarehouse, at time.Time) error {
	for _, w := range list {
		if _, err := q.q.UpsertOwnWarehouse(ctx, db.UpsertOwnWarehouseParams{
			AccountID: accountID, Number: w.Number, Name: w.Name, ReadAt: seconds(at),
		}); err != nil {
			return kind(err)
		}
	}

	return nil
}

// OwnWarehouses lists the warehouses the marketplaces run themselves, of every account.
func (q *Queries) OwnWarehouses(ctx context.Context) ([]OwnWarehouse, error) {
	rows, err := q.q.ListOwnWarehouses(ctx)
	if err != nil {
		return nil, kind(err)
	}

	list := make([]OwnWarehouse, 0, len(rows))
	for _, row := range rows {
		list = append(list, OwnWarehouse{AccountID: row.AccountID, Number: row.Number, Name: row.Name})
	}

	return list, nil
}

func nullNumber(n *int64) sql.NullInt64 {
	if n == nil {
		return sql.NullInt64{}
	}

	return sql.NullInt64{Int64: *n, Valid: true}
}

func pointer(n sql.NullInt64) *int64 {
	if !n.Valid {
		return nil
	}

	return &n.Int64
}

func samePointer(a, b *int64) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && *a == *b)
}

// sameNumbers says two rows of one product hold the same numbers.
func sameNumbers(a, b StockRow) bool {
	return samePointer(a.Available, b.Available) && samePointer(a.Reserved, b.Reserved) && samePointer(a.Total, b.Total) &&
		samePointer(a.ToBuyers, b.ToBuyers) && samePointer(a.FromBuyers, b.FromBuyers) && samePointer(a.OnTheWay, b.OnTheWay) &&
		samePointer(a.Planned, b.Planned) && maps.Equal(a.Other, b.Other)
}

func stockRowOf(row db.MarketplaceStock) StockRow {
	var other map[string]int64
	if row.Other != "" && row.Other != "{}" {
		_ = json.Unmarshal([]byte(row.Other), &other) // the column holds only what otherText wrote
	}

	return StockRow{
		AccountID: row.AccountID, Own: row.Own == 1, Warehouse: row.Warehouse, Product: row.Product,
		Available: pointer(row.Available), Reserved: pointer(row.Reserved), Total: pointer(row.Total),
		ToBuyers: pointer(row.ToBuyers), FromBuyers: pointer(row.FromBuyers), OnTheWay: pointer(row.OnTheWay), Planned: pointer(row.Planned),
		Other: other, ReadAt: moment(row.ReadAt),
	}
}

func otherText(other map[string]int64) string {
	if len(other) == 0 {
		return "{}"
	}

	text, _ := json.Marshal(other) // a map of words to numbers always encodes

	return string(text)
}

// ReplacePlaceStock keeps the stock of one warehouse as a reading gave it: a row whose numbers changed is written, a
// product the reading left out loses its row, an unchanged row is not written, and the reading's time is recorded.
func (q *Queries) ReplacePlaceStock(ctx context.Context, accountID int64, own bool, warehouse string, rows []StockRow, at time.Time) error {
	kept, err := q.PlaceStock(ctx, accountID, own, warehouse)
	if err != nil {
		return err
	}

	before := make(map[string]StockRow, len(kept))
	for _, row := range kept {
		before[row.Product] = row
	}

	named := make(map[string]bool, len(rows))

	for _, row := range rows {
		named[row.Product] = true

		if old, ok := before[row.Product]; ok && sameNumbers(old, row) {
			continue
		}

		if err := q.q.UpsertStock(ctx, db.UpsertStockParams{
			AccountID: accountID, Own: boolInt(own), Warehouse: warehouse, Product: row.Product,
			Available: nullNumber(row.Available), Reserved: nullNumber(row.Reserved), Total: nullNumber(row.Total),
			ToBuyers: nullNumber(row.ToBuyers), FromBuyers: nullNumber(row.FromBuyers), OnTheWay: nullNumber(row.OnTheWay),
			Planned: nullNumber(row.Planned), Other: otherText(row.Other), ReadAt: seconds(at),
		}); err != nil {
			return kind(err)
		}
	}

	for product := range before {
		if named[product] {
			continue
		}

		if err := q.q.DeleteStockRow(ctx, db.DeleteStockRowParams{
			AccountID: accountID, Own: boolInt(own), Warehouse: warehouse, Product: product,
		}); err != nil {
			return kind(err)
		}
	}

	return kind(q.q.PutStockRead(ctx, db.PutStockReadParams{AccountID: accountID, Own: boolInt(own), Warehouse: warehouse, ReadAt: seconds(at)}))
}

// MarkPlaceNotGiven keeps that the marketplace refused the stock of one place at a reading (Plan 15): the rows of an earlier
// reading are deleted, so the place shows no number rather than an old one or 0, and the refusal's moment is recorded.
func (q *Queries) MarkPlaceNotGiven(ctx context.Context, accountID int64, own bool, warehouse string, at time.Time) error {
	if err := q.q.DeletePlaceStock(ctx, db.DeletePlaceStockParams{AccountID: accountID, Own: boolInt(own), Warehouse: warehouse}); err != nil {
		return kind(err)
	}

	return kind(q.q.PutStockRead(ctx, db.PutStockReadParams{
		AccountID: accountID, Own: boolInt(own), Warehouse: warehouse, ReadAt: seconds(at), NotGiven: 1,
	}))
}

// PlaceStock lists the stock of one warehouse by product.
func (q *Queries) PlaceStock(ctx context.Context, accountID int64, own bool, warehouse string) ([]StockRow, error) {
	rows, err := q.q.ListStockOfPlace(ctx, db.ListStockOfPlaceParams{AccountID: accountID, Own: boolInt(own), Warehouse: warehouse})
	if err != nil {
		return nil, kind(err)
	}

	list := make([]StockRow, 0, len(rows))
	for _, row := range rows {
		list = append(list, stockRowOf(row))
	}

	return list, nil
}

// AllStock lists the stock of every warehouse of every account.
func (q *Queries) AllStock(ctx context.Context) ([]StockRow, error) {
	rows, err := q.q.ListAllStock(ctx)
	if err != nil {
		return nil, kind(err)
	}

	list := make([]StockRow, 0, len(rows))
	for _, row := range rows {
		list = append(list, stockRowOf(row))
	}

	return list, nil
}

// StockReads lists when each warehouse's stock was last read.
func (q *Queries) StockReads(ctx context.Context) ([]StockRead, error) {
	rows, err := q.q.ListStockReads(ctx)
	if err != nil {
		return nil, kind(err)
	}

	list := make([]StockRead, 0, len(rows))
	for _, row := range rows {
		list = append(list, StockRead{
			AccountID: row.AccountID, Own: row.Own == 1, Warehouse: row.Warehouse, ReadAt: moment(row.ReadAt), NotGiven: row.NotGiven == 1,
		})
	}

	return list, nil
}

// NameLinesFromCatalogue gives every order line of the account that has no name the name of the catalogue's product of
// its card or its number, and says how many lines it named: the one naming of order lines for every marketplace, after
// each reading of a catalogue.
func (q *Queries) NameLinesFromCatalogue(ctx context.Context, accountID int64) (int64, error) {
	n, err := q.q.NameEmptyLinesFromProducts(ctx, db.NameEmptyLinesFromProductsParams{AccountID: accountID})

	return n, kind(err)
}

// nameLinesOfOrder names the lines without a name of one order from its account's catalogue, as they are written.
func (q *Queries) nameLinesOfOrder(ctx context.Context, orderID int64) error {
	_, err := q.q.NameEmptyLinesFromProducts(ctx, db.NameEmptyLinesFromProductsParams{OrderID: orderID})

	return kind(err)
}
