package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/prankyman/wyo/internal/store/db"
)

// «Закупка» (Plan 13, migration 0013): the daily record of each product's stock, the seller's real warehouses that several
// marketplaces list, the owner's purchase settings and numbers of a product, the units ordered from a supplier, and the lines of
// the orders the speed of sales is counted from. Nothing here is ever written to a marketplace or sent to a supplier.

// StockDay is the record of one marketplace product's stock on one day of the owner's zone (table stock_days): the largest units
// «Доступно» of the account's places any reading of the day found, and whether any reading of the day named the product.
type StockDay struct {
	AccountID int64
	Product   string
	Day       string
	Available int64
	Named     bool
}

// PutStockDays keeps a reading's numbers of one day of an account: each product's row takes the larger of the kept and the read
// number, and named once any reading named it; a row that would not change is not written. It gives how many rows it wrote.
func (q *Queries) PutStockDays(ctx context.Context, accountID int64, day string, list []StockDay) (int, error) {
	written := 0

	for _, d := range list {
		n, err := q.q.UpsertStockDay(ctx, db.UpsertStockDayParams{
			AccountID: accountID, Product: d.Product, Day: day, Available: d.Available, Named: boolInt(d.Named),
		})
		if err != nil {
			return written, kind(err)
		}

		written += int(n)
	}

	return written, nil
}

// StockDaysSince lists the records of every account from a day on, by account, product and day.
func (q *Queries) StockDaysSince(ctx context.Context, day string) ([]StockDay, error) {
	rows, err := q.q.ListStockDaysSince(ctx, day)
	if err != nil {
		return nil, kind(err)
	}

	out := make([]StockDay, 0, len(rows))
	for _, r := range rows {
		out = append(out, StockDay{AccountID: r.AccountID, Product: r.Product, Day: r.Day, Available: r.Available, Named: r.Named == 1})
	}

	return out, nil
}

// FirstStockDay gives the first day the record keeps, "" when it keeps none.
func (q *Queries) FirstStockDay(ctx context.Context) (string, error) {
	day, err := q.q.FirstStockDay(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}

	return day, kind(err)
}

// PruneStockDays deletes the records of the days before the one given and says how many it deleted.
func (q *Queries) PruneStockDays(ctx context.Context, before string) (int, error) {
	n, err := q.q.DeleteStockDaysBefore(ctx, before)

	return int(n), kind(err)
}

// RealPlace is a seller's warehouse of an account that is part of a real warehouse.
type RealPlace struct {
	AccountID int64
	Warehouse string
}

// RealWarehouse is one physical warehouse of the seller that several marketplaces list (tables real_warehouses and
// real_warehouse_places): its name and its places.
type RealWarehouse struct {
	ID     int64
	Name   string
	Places []RealPlace
}

// RealWarehouses lists the real warehouses by name, each with its places.
func (q *Queries) RealWarehouses(ctx context.Context) ([]RealWarehouse, error) {
	rows, err := q.q.ListRealWarehouses(ctx)
	if err != nil {
		return nil, kind(err)
	}

	places, err := q.q.ListRealWarehousePlaces(ctx)
	if err != nil {
		return nil, kind(err)
	}

	byReal := map[int64][]RealPlace{}
	for _, p := range places {
		byReal[p.RealID] = append(byReal[p.RealID], RealPlace{AccountID: p.AccountID, Warehouse: p.Warehouse})
	}

	out := make([]RealWarehouse, 0, len(rows))
	for _, r := range rows {
		out = append(out, RealWarehouse{ID: r.ID, Name: r.Name, Places: byReal[r.ID]})
	}

	return out, nil
}

// PutRealWarehouse keeps a real warehouse: a new one when its ID is 0, otherwise renamed with its places replaced. It gives the
// warehouse's ID; ErrNotFound for an ID that does not exist, ErrExists when a place is already in another real warehouse.
func (q *Queries) PutRealWarehouse(ctx context.Context, w RealWarehouse, at time.Time) (int64, error) {
	id := w.ID

	if id == 0 {
		var err error
		if id, err = q.q.InsertRealWarehouse(ctx, db.InsertRealWarehouseParams{Name: w.Name, CreatedAt: seconds(at)}); err != nil {
			return 0, kind(err)
		}
	} else {
		n, err := q.q.RenameRealWarehouse(ctx, db.RenameRealWarehouseParams{Name: w.Name, ID: id})
		if err != nil {
			return 0, kind(err)
		}

		if n == 0 {
			return 0, ErrNotFound
		}

		if err := q.q.DeleteRealWarehousePlaces(ctx, id); err != nil {
			return 0, kind(err)
		}
	}

	for _, p := range w.Places {
		if err := q.q.InsertRealWarehousePlace(ctx, db.InsertRealWarehousePlaceParams{
			RealID: id, AccountID: p.AccountID, Warehouse: p.Warehouse,
		}); err != nil {
			return 0, kind(err)
		}
	}

	return id, nil
}

// DeleteRealWarehouse deletes a real warehouse; its places become plain places again. ErrNotFound when it does not exist.
func (q *Queries) DeleteRealWarehouse(ctx context.Context, id int64) error {
	n, err := q.q.DeleteRealWarehouse(ctx, id)
	if err != nil {
		return kind(err)
	}

	if n == 0 {
		return ErrNotFound
	}

	return nil
}

// PurchaseSetting is a product's purchase settings kept against one of its keys (table purchase_settings): a nil value is «по
// умолчанию» — the registry's setting counts, and for NotBought whether the marketplace archived the product.
type PurchaseSetting struct {
	KeyKind    string
	Key        string
	LeadDays   *int64
	CoverDays  *int64
	SafetyDays *int64
	Pack       *int64
	Supplier   *string
	NotBought  *bool
	Source     string
	ChangedAt  time.Time
}

func nullText(s *string) sql.NullString {
	if s == nil {
		return sql.NullString{}
	}

	return sql.NullString{String: *s, Valid: true}
}

func textPointer(s sql.NullString) *string {
	if !s.Valid {
		return nil
	}

	return &s.String
}

func nullFlag(b *bool) sql.NullInt64 {
	if b == nil {
		return sql.NullInt64{}
	}

	return sql.NullInt64{Int64: boolInt(*b), Valid: true}
}

func flagPointer(n sql.NullInt64) *bool {
	if !n.Valid {
		return nil
	}

	b := n.Int64 == 1

	return &b
}

// PutPurchaseSetting keeps the settings of one key as given, replacing what the key held.
func (q *Queries) PutPurchaseSetting(ctx context.Context, s PurchaseSetting, at time.Time) error {
	return kind(q.q.UpsertPurchaseSettings(ctx, db.UpsertPurchaseSettingsParams{
		KeyKind: s.KeyKind, Key: s.Key, LeadDays: nullNumber(s.LeadDays), CoverDays: nullNumber(s.CoverDays),
		SafetyDays: nullNumber(s.SafetyDays), Pack: nullNumber(s.Pack), Supplier: nullText(s.Supplier), NotBought: nullFlag(s.NotBought),
		Source: s.Source, ChangedAt: seconds(at),
	}))
}

// PurchaseSettings lists the settings of every key.
func (q *Queries) PurchaseSettings(ctx context.Context) ([]PurchaseSetting, error) {
	rows, err := q.q.ListPurchaseSettings(ctx)
	if err != nil {
		return nil, kind(err)
	}

	out := make([]PurchaseSetting, 0, len(rows))
	for _, r := range rows {
		out = append(out, PurchaseSetting{
			KeyKind: r.KeyKind, Key: r.Key, LeadDays: pointer(r.LeadDays), CoverDays: pointer(r.CoverDays),
			SafetyDays: pointer(r.SafetyDays), Pack: pointer(r.Pack), Supplier: textPointer(r.Supplier), NotBought: flagPointer(r.NotBought),
			Source: r.Source, ChangedAt: moment(r.ChangedAt),
		})
	}

	return out, nil
}

// MyStock is «На моём складе» of one key (table my_stock): the units in a warehouse no marketplace knows, the owner's day they
// were typed on, and whether they were typed or loaded from a file.
type MyStock struct {
	KeyKind   string
	Key       string
	Units     int64
	SetOn     string
	Source    string
	ChangedAt time.Time
}

// PutMyStock keeps «На моём складе» of one key.
func (q *Queries) PutMyStock(ctx context.Context, m MyStock, at time.Time) error {
	return kind(q.q.UpsertMyStock(ctx, db.UpsertMyStockParams{
		KeyKind: m.KeyKind, Key: m.Key, Units: m.Units, SetOn: m.SetOn, Source: m.Source, ChangedAt: seconds(at),
	}))
}

// DropMyStock deletes «На моём складе» of one key.
func (q *Queries) DropMyStock(ctx context.Context, keyKind, key string) error {
	return kind(q.q.DeleteMyStock(ctx, db.DeleteMyStockParams{KeyKind: keyKind, Key: key}))
}

// MyStock lists «На моём складе» of every key.
func (q *Queries) MyStock(ctx context.Context) ([]MyStock, error) {
	rows, err := q.q.ListMyStock(ctx)
	if err != nil {
		return nil, kind(err)
	}

	out := make([]MyStock, 0, len(rows))
	for _, r := range rows {
		out = append(out, MyStock{KeyKind: r.KeyKind, Key: r.Key, Units: r.Units, SetOn: r.SetOn, Source: r.Source, ChangedAt: moment(r.ChangedAt)})
	}

	return out, nil
}

// The states of an entry ordered from a supplier (table supplier_orders, column state).
const (
	SupplierOrderOpen    = "open"
	SupplierOrderArrived = "arrived"
)

// SupplierOrder is one entry of «Заказано у поставщика» (table supplier_orders): the units ordered of the product of its key, the
// day the owner expects them, a note, whether it is open or arrived, and when it was written and closed (zero while open).
type SupplierOrder struct {
	ID         int64
	KeyKind    string
	Key        string
	Units      int64
	ExpectedOn string
	Note       string
	State      string
	CreatedAt  time.Time
	ClosedAt   time.Time
}

func supplierOrderOf(r db.SupplierOrder) SupplierOrder {
	o := SupplierOrder{
		ID: r.ID, KeyKind: r.KeyKind, Key: r.Key, Units: r.Units, ExpectedOn: r.ExpectedOn, Note: r.Note, State: r.State,
		CreatedAt: moment(r.CreatedAt),
	}

	if r.ClosedAt.Valid {
		o.ClosedAt = moment(r.ClosedAt.Int64)
	}

	return o
}

// AddSupplierOrder writes a new open entry and gives it as kept.
func (q *Queries) AddSupplierOrder(ctx context.Context, o SupplierOrder, at time.Time) (SupplierOrder, error) {
	row, err := q.q.InsertSupplierOrder(ctx, db.InsertSupplierOrderParams{
		KeyKind: o.KeyKind, Key: o.Key, Units: o.Units, ExpectedOn: o.ExpectedOn, Note: o.Note, CreatedAt: seconds(at),
	})
	if err != nil {
		return SupplierOrder{}, kind(err)
	}

	return supplierOrderOf(row), nil
}

// SupplierOrder finds an entry by its ID; ErrNotFound when there is none.
func (q *Queries) SupplierOrder(ctx context.Context, id int64) (SupplierOrder, error) {
	row, err := q.q.GetSupplierOrder(ctx, id)
	if err != nil {
		return SupplierOrder{}, kind(err)
	}

	return supplierOrderOf(row), nil
}

// SupplierOrders lists the open entries and the ones that arrived since a moment.
func (q *Queries) SupplierOrders(ctx context.Context, arrivedSince time.Time) ([]SupplierOrder, error) {
	rows, err := q.q.ListSupplierOrders(ctx, sql.NullInt64{Int64: seconds(arrivedSince), Valid: true})
	if err != nil {
		return nil, kind(err)
	}

	out := make([]SupplierOrder, 0, len(rows))
	for _, r := range rows {
		out = append(out, supplierOrderOf(r))
	}

	return out, nil
}

// MarkSupplierOrderArrived closes an open entry at a moment; ErrNotFound when no open entry has the ID.
func (q *Queries) MarkSupplierOrderArrived(ctx context.Context, id int64, at time.Time) error {
	n, err := q.q.MarkSupplierOrderArrived(ctx, db.MarkSupplierOrderArrivedParams{ClosedAt: sql.NullInt64{Int64: seconds(at), Valid: true}, ID: id})
	if err != nil {
		return kind(err)
	}

	if n == 0 {
		return ErrNotFound
	}

	return nil
}

// DeleteSupplierOrder deletes an entry; ErrNotFound when there is none.
func (q *Queries) DeleteSupplierOrder(ctx context.Context, id int64) error {
	n, err := q.q.DeleteSupplierOrder(ctx, id)
	if err != nil {
		return kind(err)
	}

	if n == 0 {
		return ErrNotFound
	}

	return nil
}

// OrderedLine is one line of an order the speed of sales counts: the order's account, scheme, state, warehouse and moment of
// creation, and the line's product as the marketplace names it with its units.
type OrderedLine struct {
	AccountID       int64
	Scheme          string
	State           string
	WarehouseNumber string
	WarehouseName   string
	CreatedAt       time.Time
	ProductID       string
	Article         string
	Barcodes        []string
	Size            string
	Quantity        int
}

// OrderedLinesSince lists the lines of the orders made since a moment, by the moment: a test order's left out, a cancelled
// order's kept with its state.
func (q *Queries) OrderedLinesSince(ctx context.Context, since time.Time) ([]OrderedLine, error) {
	rows, err := q.q.ListOrderLinesSince(ctx, seconds(since))
	if err != nil {
		return nil, kind(err)
	}

	out := make([]OrderedLine, 0, len(rows))
	for _, r := range rows {
		out = append(out, OrderedLine{
			AccountID: r.AccountID, Scheme: r.Scheme, State: r.State, WarehouseNumber: r.WarehouseNumber, WarehouseName: r.WarehouseName,
			CreatedAt: moment(r.CreatedAt), ProductID: r.ProductID, Article: r.Article, Barcodes: wordsOf(r.Barcodes), Size: r.Size,
			Quantity: int(r.Quantity),
		})
	}

	return out, nil
}

// AdvertisingStat is one row of advertising statistics (table advertising_stats): the reading it comes from, which key read it,
// the campaign, the day — or the period Day..DayTo where the marketplace gives only a period —, the product's numbers as the
// marketplace gives them, and the shows, clicks, additions to the cart, orders and their sum in kopecks, each nil when the
// marketplace does not give it. Nothing of it is ever counted as money.
type AdvertisingStat struct {
	AccountID int64
	Part      string
	Source    string
	Campaign  string
	Day       string
	DayTo     string
	Product   string
	Card      string
	Size      string
	Barcode   string
	Article   string
	Shows     *int64
	Clicks    *int64
	ToCart    *int64
	Orders    *int64
	OrderSum  *int64
	Currency  string
	ReadAt    time.Time
}

// StatSpan is a span of days (both included) whose statistics of one reading an advertising window gives whole.
type StatSpan struct {
	Part string
	From string
	To   string
}

// putAdvertisingStats replaces the statistics kept of every span the window gives whole with the window's.
func (q *Queries) putAdvertisingStats(ctx context.Context, accountID int64, rows AdvertisingRows, readAt time.Time) error {
	for _, s := range rows.StatSpans {
		if err := q.q.DeleteAdvertisingStatsOfSpan(ctx, db.DeleteAdvertisingStatsOfSpanParams{
			AccountID: accountID, Part: s.Part, FromDay: s.From, ToDay: s.To,
		}); err != nil {
			return kind(err)
		}
	}

	for _, s := range rows.Stats {
		to := s.DayTo
		if to == "" {
			to = s.Day
		}

		if err := q.q.InsertAdvertisingStat(ctx, db.InsertAdvertisingStatParams{
			AccountID: accountID, Part: s.Part, Source: s.Source, Campaign: s.Campaign, Day: s.Day, DayTo: to, Product: s.Product,
			Card: s.Card, Size: s.Size, Barcode: s.Barcode, Article: s.Article, Shows: nullNumber(s.Shows), Clicks: nullNumber(s.Clicks),
			ToCart: nullNumber(s.ToCart), Orders: nullNumber(s.Orders), OrderSum: nullNumber(s.OrderSum), Currency: s.Currency,
			ReadAt: seconds(readAt),
		}); err != nil {
			return kind(err)
		}
	}

	return nil
}

// AdvertisingStatsOfDays lists the statistics whose day or period lies inside a span of days.
func (q *Queries) AdvertisingStatsOfDays(ctx context.Context, from, to string) ([]AdvertisingStat, error) {
	rows, err := q.q.ListAdvertisingStatsOfDays(ctx, db.ListAdvertisingStatsOfDaysParams{FromDay: from, ToDay: to})
	if err != nil {
		return nil, kind(err)
	}

	out := make([]AdvertisingStat, 0, len(rows))
	for _, r := range rows {
		out = append(out, AdvertisingStat{
			AccountID: r.AccountID, Part: r.Part, Source: r.Source, Campaign: r.Campaign, Day: r.Day, DayTo: r.DayTo, Product: r.Product,
			Card: r.Card, Size: r.Size, Barcode: r.Barcode, Article: r.Article, Shows: pointer(r.Shows), Clicks: pointer(r.Clicks),
			ToCart: pointer(r.ToCart), Orders: pointer(r.Orders), OrderSum: pointer(r.OrderSum), Currency: r.Currency, ReadAt: moment(r.ReadAt),
		})
	}

	return out, nil
}
