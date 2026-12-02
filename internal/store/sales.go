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
// installation's time zone, YYYY-MM-DD; Final says a financial report replaced the quick amounts.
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
	Charges         []SaleAmount
	Shown           []SaleAmount
}

// SaleAmount is one amount of a record in the marketplace's words, in kopecks.
type SaleAmount struct {
	Kind   string
	Amount int64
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

// maxInList is how many numbers one query's list holds, well inside SQLite's limit of variables.
const maxInList = 500

// PutSales writes an account's records as a reading gave them, each only when something of it changed, and gives how many
// were written: a reading that changed nothing writes nothing. A record whose moment is not given keeps the moment it
// was first read (readAt the first time); its day is that moment's day in loc, the installation's time zone.
func (q *Queries) PutSales(ctx context.Context, accountID int64, list []Sale, readAt time.Time, loc *time.Location) (int, error) {
	written := 0

	for _, s := range list {
		s.AccountID, s.ReadAt, s.ID, s.Final = accountID, readAt, 0, false

		row, err := q.q.GetSaleByNumber(ctx, db.GetSaleByNumberParams{AccountID: accountID, Number: s.Number})

		switch {
		case errors.Is(err, sql.ErrNoRows):
			if s.At.IsZero() {
				s.At = readAt
			}

			s.Day = s.At.In(loc).Format(DayLayout)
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

			s.ID, s.Day, s.Final = row.ID, s.At.In(loc).Format(DayLayout), kept[0].Final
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
	id, err := q.q.InsertSale(ctx, db.InsertSaleParams{
		AccountID: s.AccountID, Number: s.Number, Kind: s.Kind, OrderNumber: s.Order, Product: s.Product, Card: s.Card, Size: s.Size,
		Barcode: s.Barcode, Article: s.Article, Name: s.Name, Units: int64(s.Units), At: seconds(s.At), Day: s.Day,
		Revenue: nullNumber(s.Revenue), Payout: nullNumber(s.Payout), PayoutWorkedOut: boolInt(s.PayoutWorkedOut),
		BuyerPrice: nullNumber(s.BuyerPrice), Currency: s.Currency, Status: s.Status, Final: boolInt(s.Final),
		Waiting: boolInt(s.Waiting), Test: boolInt(s.Test), ReadAt: seconds(s.ReadAt),
	})
	if err != nil {
		return kind(err)
	}

	return q.insertCharges(ctx, id, s)
}

func (q *Queries) updateSale(ctx context.Context, s Sale) error {
	err := q.q.UpdateSale(ctx, db.UpdateSaleParams{
		Kind: s.Kind, OrderNumber: s.Order, Product: s.Product, Card: s.Card, Size: s.Size, Barcode: s.Barcode, Article: s.Article,
		Name: s.Name, Units: int64(s.Units), At: seconds(s.At), Day: s.Day, Revenue: nullNumber(s.Revenue), Payout: nullNumber(s.Payout),
		PayoutWorkedOut: boolInt(s.PayoutWorkedOut), BuyerPrice: nullNumber(s.BuyerPrice), Currency: s.Currency, Status: s.Status,
		Waiting: boolInt(s.Waiting), Test: boolInt(s.Test), ReadAt: seconds(s.ReadAt), ID: s.ID,
	})
	if err != nil {
		return kind(err)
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

			err := q.q.InsertSaleCharge(ctx, db.InsertSaleChargeParams{SaleID: id, Line: line, Kind: a.Kind, Amount: a.Amount, Counted: part.counted})
			if err != nil {
				return kind(err)
			}
		}
	}

	return nil
}

// withCharges turns rows of the table into records with their amounts.
func (q *Queries) withCharges(ctx context.Context, rows []db.Sale) ([]Sale, error) {
	out := make([]Sale, 0, len(rows))
	ids := make([]int64, 0, len(rows))
	at := map[int64]int{}

	for i, r := range rows {
		out = append(out, saleOf(r))
		ids = append(ids, r.ID)
		at[r.ID] = i
	}

	for start := 0; start < len(ids); start += maxInList {
		charges, err := q.q.ListSaleChargesOf(ctx, ids[start:min(start+maxInList, len(ids))])
		if err != nil {
			return nil, kind(err)
		}

		for _, c := range charges {
			s := &out[at[c.SaleID]]
			if c.Counted == 1 {
				s.Charges = append(s.Charges, SaleAmount{Kind: c.Kind, Amount: c.Amount})
			} else {
				s.Shown = append(s.Shown, SaleAmount{Kind: c.Kind, Amount: c.Amount})
			}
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
