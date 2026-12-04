package store

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"time"

	"github.com/prankyman/wyo/internal/store/db"
)

// Sale is one record of an account's sales as the wyo server keeps it (migration 0010, table sales): a sale, a return or a
// refusal before receipt, with the product as the record names it, its amounts in kopecks (nil when not given) and the
// amounts the marketplace keeps (Charges) or only shows (Shown), each in its words. Day is the record's day in the
// installation's time zone, YYYY-MM-DD; Final says a money document replaced the quick amounts (Plan 11): DocumentID is that
// document, and the amounts the marketplace keeps inside the payout are then the document's. RowKind is the document's own
// word of a row the wyo server lists and does not count, because the marketplace does not document its meaning.
//
// A document loaded from a file (Plan 16) may give an order's money as one amount: PayoutBase is the record's part of the money
// for the goods its payout is worked out from, and Split says the wyo server divided the order's money between its records by
// their prices; FromDocument marks a record the document alone gave (a return the marketplace's API does not give), which goes
// when the document is removed.
type Sale struct {
	ID              int64
	AccountID       int64
	Number          string
	Kind            string
	Order           string
	Product         string
	Card            string
	Size            string
	Barcode         string
	Article         string
	Name            string
	Units           int
	At              time.Time
	Day             string
	Revenue         *int64
	Payout          *int64
	PayoutWorkedOut bool
	BuyerPrice      *int64
	Currency        string
	Status          string
	Final           bool
	Waiting         bool
	Test            bool
	ReadAt          time.Time
	DocumentID      int64
	RowKind         string
	DayOnly         bool
	PayoutBase      *int64
	Split           bool
	FromDocument    bool
	Charges         []SaleAmount
	Shown           []SaleAmount
}

// SaleAmount is one amount of a record in the marketplace's words, in kopecks, with the wyo server's kind of it (Group, empty
// for an amount only shown and for one kept before Plan 11).
type SaleAmount struct {
	Kind   string
	Amount int64
	Group  string
}

// CostPrice is the owner's price of one unit of a product from a day on (table cost_prices): KeyKind "barcode" or
// "article", the key, the day it starts on (YYYY-MM-DD), the price in kopecks, and Source "typed" or "file".
type CostPrice struct {
	KeyKind   string
	Key       string
	StartsOn  string
	Price     int64
	Source    string
	ChangedAt time.Time
}

// DayLayout writes a day as the sales and the cost prices keep it.
const DayLayout = "2006-01-02"

// dayOf is the day a record is counted on: its moment's day in loc, the time zone the owner chose; a record whose marketplace
// gave only its day (DayOnly, its moment midday UTC of that day) keeps that day in every zone (Plan 12, section J).
func dayOf(at time.Time, dayOnly bool, loc *time.Location) string {
	if dayOnly {
		return at.UTC().Format(DayLayout)
	}

	return at.In(loc).Format(DayLayout)
}

// maxInList is how many numbers one query's list holds, well inside SQLite's limit of variables.
const maxInList = 500

// PutSales writes an account's records as a reading gave them, each only when something of it changed, and gives how many
// were written: a reading that changed nothing writes nothing. A record whose moment is not given keeps the moment it
// was first read (readAt the first time); its day is that moment's day in loc, the installation's time zone.
//
// A final record keeps what its money document gave — its amounts, its moment, its day and its units — and takes from the
// quick reading only the rest (its status, its name). A record a money document wrote before the quick reading saw it (a
// sale whose report names the order and not the sale) is the one the reading names when it is the final record of
// the same order, kind and product: it takes the reading's number instead of being kept twice.
func (q *Queries) PutSales(ctx context.Context, accountID int64, list []Sale, readAt time.Time, loc *time.Location) (int, error) {
	written := 0

	for _, s := range list {
		s.AccountID, s.ReadAt, s.ID, s.Final, s.DocumentID, s.RowKind = accountID, readAt, 0, false, 0, ""

		row, err := q.q.GetSaleByNumber(ctx, db.GetSaleByNumberParams{AccountID: accountID, Number: s.Number})
		if errors.Is(err, sql.ErrNoRows) {
			row, err = q.adoptedSale(ctx, s)
		}

		switch {
		case errors.Is(err, sql.ErrNoRows):
			if s.At.IsZero() {
				s.At = readAt
			}

			s.Day = dayOf(s.At, s.DayOnly, loc)
			if err := q.insertSale(ctx, s); err != nil {
				return written, err
			}
		case err != nil:
			return written, kind(err)
		default:
			kept, err := q.withCharges(ctx, []db.Sale{row})
			if err != nil {
				return written, err
			}

			if s.At.IsZero() {
				s.At = kept[0].At
			}

			s.ID, s.Day, s.Final = row.ID, dayOf(s.At, s.DayOnly, loc), kept[0].Final
			if s.Final {
				s = finalKept(kept[0], s)
			}

			if sameSale(kept[0], s) {
				continue
			}

			if err := q.updateSale(ctx, s); err != nil {
				return written, err
			}
		}

		written++
	}

	return written, nil
}

// adoptedSale finds the final record a money document wrote of the same order, kind and product as a record read under a
// number the wyo server does not hold; sql.ErrNoRows when there is none.
func (q *Queries) adoptedSale(ctx context.Context, s Sale) (db.Sale, error) {
	if s.Order == "" {
		return db.Sale{}, sql.ErrNoRows
	}

	rows, err := q.q.ListFinalSalesOfOrder(ctx, db.ListFinalSalesOfOrderParams{AccountID: s.AccountID, OrderNumber: s.Order, Kind: s.Kind})
	if err != nil {
		return db.Sale{}, err
	}

	for _, r := range rows {
		if sameProduct(saleOf(r), s) {
			if err := q.q.SetSaleNumber(ctx, db.SetSaleNumberParams{Number: s.Number, ID: r.ID}); err != nil {
				return db.Sale{}, err
			}

			r.Number = s.Number

			return r, nil
		}
	}

	return db.Sale{}, sql.ErrNoRows
}

// sameProduct says two records name the same product: by the card when both name one, else by the product's number.
func sameProduct(a, b Sale) bool {
	if a.Card != "" && b.Card != "" {
		return a.Card == b.Card && (a.Size == "" || b.Size == "" || a.Size == b.Size)
	}

	return a.Product != "" && a.Product == b.Product
}

// finalKept is a record read of a final one: what the money document gave stays, the rest is the reading's.
func finalKept(kept, read Sale) Sale {
	read.Revenue, read.Payout, read.PayoutWorkedOut = kept.Revenue, kept.Payout, kept.PayoutWorkedOut
	read.At, read.Day, read.DayOnly, read.Units, read.Charges, read.Shown = kept.At, kept.Day, kept.DayOnly, kept.Units, kept.Charges, kept.Shown
	read.DocumentID, read.RowKind = kept.DocumentID, kept.RowKind
	read.PayoutBase, read.Split, read.FromDocument = kept.PayoutBase, kept.Split, kept.FromDocument

	for _, f := range []struct{ kept, read *string }{
		{&kept.Product, &read.Product},
		{&kept.Card, &read.Card},
		{&kept.Size, &read.Size},
		{&kept.Barcode, &read.Barcode},
		{&kept.Article, &read.Article},
	} {
		if *f.kept != "" {
			*f.read = *f.kept
		}
	}

	return read
}

// sameSale says a record read is the one kept: everything but the moment of the reading.
func sameSale(kept, read Sale) bool {
	kept.ReadAt, read.ReadAt = time.Time{}, time.Time{}
	kept.At, read.At = kept.At.UTC(), read.At.UTC()

	return reflect.DeepEqual(normalAmounts(kept), normalAmounts(read))
}

// normalAmounts makes an empty list of amounts no list, so that the two compare alike.
func normalAmounts(s Sale) Sale {
	if len(s.Charges) == 0 {
		s.Charges = nil
	}

	if len(s.Shown) == 0 {
		s.Shown = nil
	}

	return s
}

func (q *Queries) insertSale(ctx context.Context, s Sale) error {
	id, err := q.q.InsertSale(ctx, insertSaleParams(s))
	if err != nil {
		return kind(err)
	}

	return q.insertCharges(ctx, id, s)
}

func insertSaleParams(s Sale) db.InsertSaleParams {
	return db.InsertSaleParams{
		AccountID: s.AccountID, Number: s.Number, Kind: s.Kind, OrderNumber: s.Order, Product: s.Product, Card: s.Card, Size: s.Size,
		Barcode: s.Barcode, Article: s.Article, Name: s.Name, Units: int64(s.Units), At: seconds(s.At), Day: s.Day,
		Revenue: nullNumber(s.Revenue), Payout: nullNumber(s.Payout), PayoutWorkedOut: boolInt(s.PayoutWorkedOut),
		BuyerPrice: nullNumber(s.BuyerPrice), Currency: s.Currency, Status: s.Status, Final: boolInt(s.Final),
		Waiting: boolInt(s.Waiting), Test: boolInt(s.Test), ReadAt: seconds(s.ReadAt), DocumentID: nullID(s.DocumentID), RowKind: s.RowKind,
		DayOnly: boolInt(s.DayOnly),
	}
}

func (q *Queries) updateSale(ctx context.Context, s Sale) error {
	err := q.q.UpdateSale(ctx, db.UpdateSaleParams{
		Kind: s.Kind, OrderNumber: s.Order, Product: s.Product, Card: s.Card, Size: s.Size, Barcode: s.Barcode, Article: s.Article,
		Name: s.Name, Units: int64(s.Units), At: seconds(s.At), Day: s.Day, Revenue: nullNumber(s.Revenue), Payout: nullNumber(s.Payout),
		PayoutWorkedOut: boolInt(s.PayoutWorkedOut), BuyerPrice: nullNumber(s.BuyerPrice), Currency: s.Currency, Status: s.Status,
		Waiting: boolInt(s.Waiting), Test: boolInt(s.Test), ReadAt: seconds(s.ReadAt), DayOnly: boolInt(s.DayOnly), ID: s.ID,
	})
	if err != nil {
		return kind(err)
	}

	// A final record's amounts are its money document's charges: the quick reading never writes them.
	if s.Final {
		return nil
	}

	if err := q.q.DeleteSaleCharges(ctx, s.ID); err != nil {
		return kind(err)
	}

	return q.insertCharges(ctx, s.ID, s)
}

// insertCharges adds a record's amounts: the charges counted, then the amounts only shown, numbered in that order.
func (q *Queries) insertCharges(ctx context.Context, id int64, s Sale) error {
	line := int64(0)

	for _, part := range []struct {
		counted int64
		list    []SaleAmount
	}{{1, s.Charges}, {0, s.Shown}} {
		for _, a := range part.list {
			line++

			err := q.q.InsertSaleCharge(ctx, db.InsertSaleChargeParams{
				SaleID: id, Line: line, Kind: a.Kind, Amount: a.Amount, Counted: part.counted, ChargeGroup: a.Group,
			})
			if err != nil {
				return kind(err)
			}
		}
	}

	return nil
}

// withCharges turns rows of the table into records with their amounts: a quick record's from sale_charges, a final record's
// from its money documents' charges inside its payout and only shown.
func (q *Queries) withCharges(ctx context.Context, rows []db.Sale) ([]Sale, error) {
	out := make([]Sale, 0, len(rows))
	var quick, final []int64
	at := map[int64]int{}

	for i, r := range rows {
		out = append(out, saleOf(r))
		at[r.ID] = i

		if r.Final == 1 {
			final = append(final, r.ID)
		} else {
			quick = append(quick, r.ID)
		}
	}

	add := func(id int64, counted bool, a SaleAmount) {
		s := &out[at[id]]
		if counted {
			s.Charges = append(s.Charges, a)
		} else {
			s.Shown = append(s.Shown, a)
		}
	}

	for start := 0; start < len(quick); start += maxInList {
		charges, err := q.q.ListSaleChargesOf(ctx, quick[start:min(start+maxInList, len(quick))])
		if err != nil {
			return nil, kind(err)
		}

		for _, c := range charges {
			add(c.SaleID, c.Counted == 1, SaleAmount{Kind: c.Kind, Amount: c.Amount, Group: c.ChargeGroup})
		}
	}

	for start := 0; start < len(final); start += maxInList {
		charges, err := q.q.ListChargesOfSales(ctx, nullIDs(final[start:min(start+maxInList, len(final))]))
		if err != nil {
			return nil, kind(err)
		}

		for _, c := range charges {
			add(c.SaleID.Int64, c.Role == roleInside, SaleAmount{Kind: c.Kind, Amount: c.Amount, Group: c.ChargeGroup})
		}
	}

	return out, nil
}

func saleOf(r db.Sale) Sale {
	return Sale{
		ID: r.ID, AccountID: r.AccountID, Number: r.Number, Kind: r.Kind, Order: r.OrderNumber, Product: r.Product, Card: r.Card,
		Size: r.Size, Barcode: r.Barcode, Article: r.Article, Name: r.Name, Units: int(r.Units), At: moment(r.At), Day: r.Day,
		Revenue: pointer(r.Revenue), Payout: pointer(r.Payout), PayoutWorkedOut: r.PayoutWorkedOut == 1, BuyerPrice: pointer(r.BuyerPrice),
		Currency: r.Currency, Status: r.Status, Final: r.Final == 1, Waiting: r.Waiting == 1, Test: r.Test == 1, ReadAt: moment(r.ReadAt),
		DocumentID: r.DocumentID.Int64, RowKind: r.RowKind, DayOnly: r.DayOnly == 1, PayoutBase: pointer(r.PayoutBase), Split: r.Split == 1,
		FromDocument: r.FromDocument == 1,
	}
}

// SalesOfDays lists every record of the days from to to (both included, YYYY-MM-DD), the newest first: test and waiting
// records too, because the list of sales shows them, marked.
func (q *Queries) SalesOfDays(ctx context.Context, from, to string) ([]Sale, error) {
	rows, err := q.q.ListSalesOfDays(ctx, db.ListSalesOfDaysParams{FromDay: from, ToDay: to})
	if err != nil {
		return nil, kind(err)
	}

	return q.withCharges(ctx, rows)
}

// CountedSalesOfDays lists the records of the days that totals count: no test record and no waiting one.
func (q *Queries) CountedSalesOfDays(ctx context.Context, from, to string) ([]Sale, error) {
	rows, err := q.q.ListCountedSalesOfDays(ctx, db.ListCountedSalesOfDaysParams{FromDay: from, ToDay: to})
	if err != nil {
		return nil, kind(err)
	}

	return q.withCharges(ctx, rows)
}

// SalesOfOrder lists the records of one order of an account, the oldest first.
func (q *Queries) SalesOfOrder(ctx context.Context, accountID int64, order string) ([]Sale, error) {
	rows, err := q.q.ListSalesOfOrder(ctx, db.ListSalesOfOrderParams{AccountID: accountID, OrderNumber: order})
	if err != nil {
		return nil, kind(err)
	}

	return q.withCharges(ctx, rows)
}

// CountSalesOfAccount is how many records an account holds: none means its sales were not read yet.
func (q *Queries) CountSalesOfAccount(ctx context.Context, accountID int64) (int64, error) {
	n, err := q.q.CountSalesOfAccount(ctx, accountID)

	return n, kind(err)
}

// PutCostPrice keeps a price of a key from its day and gives 1, or 0 when that key already holds that price from that day:
// the same price saved again changes nothing.
func (q *Queries) PutCostPrice(ctx context.Context, p CostPrice, at time.Time) (int, error) {
	n, err := q.q.UpsertCostPrice(ctx, db.UpsertCostPriceParams{
		KeyKind: p.KeyKind, Key: p.Key, StartsOn: p.StartsOn, Price: p.Price, Source: p.Source, ChangedAt: seconds(at),
	})

	return int(n), kind(err)
}

// DropCostPricesOfKey deletes every price of a key.
func (q *Queries) DropCostPricesOfKey(ctx context.Context, keyKind, key string) error {
	return kind(q.q.DeleteCostPricesOfKey(ctx, db.DeleteCostPricesOfKeyParams{KeyKind: keyKind, Key: key}))
}

// CostPrices lists every price kept, by key and day.
func (q *Queries) CostPrices(ctx context.Context) ([]CostPrice, error) {
	rows, err := q.q.ListCostPrices(ctx)
	if err != nil {
		return nil, kind(err)
	}

	out := make([]CostPrice, 0, len(rows))
	for _, r := range rows {
		out = append(out, CostPrice{
			KeyKind: r.KeyKind, Key: r.Key, StartsOn: r.StartsOn, Price: r.Price, Source: r.Source, ChangedAt: moment(r.ChangedAt),
		})
	}

	return out, nil
}
