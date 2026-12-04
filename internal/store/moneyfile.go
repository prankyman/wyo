package store

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"time"

	"github.com/prankyman/wyo/internal/money"
	"github.com/prankyman/wyo/internal/store/db"
)

// The money documents the owner loads from a file (Plan 16, migration 0016): a marketplace whose API gives no money gives a
// document in its cabinet, which the owner downloads and loads into one of the marketplace's accounts. The document is kept once,
// in the account it was loaded into; each of its rows goes to the account whose records hold its order.

// How a charge of a loaded document belongs to no record of a sale (table charges, column unmatched).
const (
	unmatchedNoAccount = "no_account"
	unmatchedNoSale    = "no_sale"
)

// GroupGoods is the wyo server's kind of the money a loaded document gives for the goods of an order that no record of a sale
// holds: negative for what the marketplace pays, positive for what it takes back. It counts in its account's and its
// marketplace's profit and in no product's.
const GroupGoods = "goods"

// MoneyFileOutcome is what a loading wrote: the document, how many orders it names, and the orders no account of the marketplace
// read (shown so: «заказ 804211150 не найден в wyo — возможно, он из магазина, токен которого не добавлен»).
type MoneyFileOutcome struct {
	DocumentID int64
	Orders     int
	Unmatched  []string
}

// PutMoneyFile writes a money document loaded from a file into an account, replacing the document of the same number loaded
// into any account of the same marketplace, so that a report loaded twice never counts twice:
//
//   - the money of an order's goods is the order's records': a sale's (PayoutFrom) and each of its charges are divided between the
//     order's records of a sale by their revenue (their prices), by the largest remainder in whole kopecks, and marked split when
//     there are several; each record becomes final, its revenue kept and its payout worked out — its part of the goods' money less
//     its part of the charges, which are inside the payout; the amounts it only showed are kept;
//   - a return's money (Payout taken back) makes a return of each of the order's records, which the document alone gives: its
//     units, its revenue, its part of the money, on the document's day;
//   - money of an order no account read, and a charge of an order without a record of a sale, is beyond every payout, in the
//     account that read the order or else in the account the file was loaded into, and in no product's;
//   - the document's total is its own sum (doc.Total), never counted again from the rows.
func (q *Queries) PutMoneyFile(
	ctx context.Context, accountID int64, doc MoneyRows, readAt time.Time, loc *time.Location,
) (MoneyFileOutcome, error) {
	account, err := q.Account(ctx, accountID)
	if err != nil {
		return MoneyFileOutcome{}, err
	}

	if err := q.deleteLoaded(ctx, account.Marketplace, doc.Number); err != nil {
		return MoneyFileOutcome{}, err
	}

	id, err := q.q.InsertLoadedMoneyDocument(ctx, db.InsertLoadedMoneyDocumentParams{
		AccountID: accountID, Number: doc.Number, FromDay: doc.From, ToDay: doc.To, Control: nullNumber(doc.Control), Total: doc.Total,
		ReadAt: seconds(readAt), Contract: doc.Contract, Title: doc.Title, Issued: doc.Issued,
	})
	if err != nil {
		return MoneyFileOutcome{}, kind(err)
	}

	w := &fileWriter{
		q: q, marketplace: account.Marketplace, loaded: accountID, document: id, number: doc.Number, day: doc.To, readAt: readAt,
		loc: loc, orders: map[string]bool{}, unmatched: map[string]bool{},
	}

	for _, s := range doc.Sales {
		if err := w.sale(ctx, s); err != nil {
			return MoneyFileOutcome{}, err
		}
	}

	for _, c := range doc.Charges {
		if err := w.charge(ctx, c); err != nil {
			return MoneyFileOutcome{}, err
		}
	}

	if err := q.recountMarketplace(ctx, account.Marketplace); err != nil {
		return MoneyFileOutcome{}, err
	}

	out := MoneyFileOutcome{DocumentID: id, Orders: len(w.orders)}
	for order := range w.unmatched {
		out.Unmatched = append(out.Unmatched, order)
	}

	slices.Sort(out.Unmatched)

	return out, nil
}

// DeleteMoneyFile removes the loaded document of the number from an account, and says whether there was one: its records of
// sales are preliminary again (their quick amounts back), the returns it alone gave and its charges go with it.
func (q *Queries) DeleteMoneyFile(ctx context.Context, accountID int64, number string) (bool, error) {
	doc, found, err := q.MoneyDocumentByNumber(ctx, accountID, number)
	if err != nil || !found || doc.Source != SourceFile {
		return false, err
	}

	return true, q.deleteDocument(ctx, doc.ID)
}

// UnmatchedOrders lists the orders of a loaded document that no record of a sale holds, and how (unmatched).
func (q *Queries) UnmatchedOrders(ctx context.Context, documentID int64) ([]UnmatchedOrder, error) {
	rows, err := q.q.ListUnmatchedOrdersOfDocument(ctx, documentID)
	if err != nil {
		return nil, kind(err)
	}

	out := make([]UnmatchedOrder, 0, len(rows))
	for _, r := range rows {
		out = append(out, UnmatchedOrder{Order: r.OrderNumber, How: r.Unmatched})
	}

	return out, nil
}

// UnmatchedOrder is an order of a loaded document that no record of a sale holds: How is "no_account" when no account of the
// marketplace read it, "no_sale" when one read the order and not its sale.
type UnmatchedOrder struct {
	Order string
	How   string
}

// SourceFile is the source of a document loaded from a file (table money_documents, column source).
const SourceFile = "file"

// deleteLoaded removes the documents of the number loaded into any account of the marketplace.
func (q *Queries) deleteLoaded(ctx context.Context, marketplace, number string) error {
	docs, err := q.q.ListLoadedDocumentsOfNumber(ctx, db.ListLoadedDocumentsOfNumberParams{Marketplace: marketplace, Number: number})
	if err != nil {
		return kind(err)
	}

	for _, d := range docs {
		if err := q.deleteDocument(ctx, d.ID); err != nil {
			return err
		}
	}

	return nil
}

// deleteDocument removes one loaded document: the records it alone gave, then its records' final state; its charges go with it.
func (q *Queries) deleteDocument(ctx context.Context, id int64) error {
	if err := q.q.DeleteSalesFromDocument(ctx, nullID(id)); err != nil {
		return kind(err)
	}

	if err := q.q.ResetSalesOfDocument(ctx, nullID(id)); err != nil {
		return kind(err)
	}

	return kind(q.q.DeleteMoneyDocument(ctx, id))
}

// recountMarketplace works out again the payouts of every account of the marketplace.
func (q *Queries) recountMarketplace(ctx context.Context, marketplace string) error {
	accounts, err := q.q.ListAccountsOfMarketplace(ctx, marketplace)
	if err != nil {
		return kind(err)
	}

	for _, a := range accounts {
		if err := q.q.RecountWorkedOutPayouts(ctx, a); err != nil {
			return kind(err)
		}
	}

	return nil
}

// fileWriter writes the rows of one loaded document.
type fileWriter struct {
	q           *Queries
	marketplace string
	loaded      int64
	document    int64
	number      string
	day         string
	readAt      time.Time
	loc         *time.Location
	orders      map[string]bool
	unmatched   map[string]bool
}

// sale writes the money of an order's goods to the order's records, or beyond the payouts when no record holds it.
func (w *fileWriter) sale(ctx context.Context, s MoneySale) error {
	if s.Order != "" {
		w.orders[s.Order] = true
	}

	records, err := w.records(ctx, s)
	if err != nil {
		return err
	}

	if len(records) == 0 {
		return w.withoutRecord(ctx, s)
	}

	weights := make([]int64, len(records))
	for i, r := range records {
		weights[i] = r.Revenue.Int64
	}

	if !slices.ContainsFunc(weights, func(v int64) bool { return v > 0 }) {
		for i, r := range records {
			weights[i] = r.Units
		}
	}

	charges := make([][]int64, len(s.Charges))
	for k, c := range s.Charges {
		charges[k] = money.Split(c.Amount, weights)
	}

	if s.Kind == "return" {
		return w.returns(ctx, s, records, weights, charges)
	}

	var bases []int64
	if s.PayoutFrom != nil {
		bases = money.Split(*s.PayoutFrom, weights)
	}

	for i, r := range records {
		base := sql.NullInt64{}
		if bases != nil {
			base = sql.NullInt64{Int64: bases[i], Valid: true}
		}

		if err := w.q.q.SetSaleMoneyOfOrder(ctx, db.SetSaleMoneyOfOrderParams{
			DocumentID: nullID(w.document), PayoutBase: base, Split: boolInt(len(records) > 1), ReadAt: seconds(w.readAt), ID: r.ID,
		}); err != nil {
			return kind(err)
		}

		// The amounts a preliminary record only showed stay shown while it is final; its quick amounts stay where they are, for
		// the day the document is removed.
		if r.Final == 0 {
			if err := w.q.q.CopyShownSaleCharges(ctx, db.CopyShownSaleChargesParams{DocumentID: w.document, SaleID: r.ID}); err != nil {
				return kind(err)
			}
		}

		if err := w.inside(ctx, r, r.ID, s.Charges, charges, i); err != nil {
			return err
		}
	}

	return nil
}

// returns writes a return of each of the order's records, which the document alone gives.
func (w *fileWriter) returns(ctx context.Context, s MoneySale, records []db.Sale, weights []int64, charges [][]int64) error {
	var parts []int64
	if s.Payout != nil {
		parts = money.Split(*s.Payout, weights)
	}

	day, err := time.ParseInLocation(DayLayout, w.day, time.UTC)
	if err != nil {
		return err
	}

	at := day.Add(12 * time.Hour)

	for i, r := range records {
		payout := sql.NullInt64{}
		if parts != nil {
			payout = sql.NullInt64{Int64: parts[i], Valid: true}
		}

		id, err := w.q.q.InsertDocumentSale(ctx, db.InsertDocumentSaleParams{
			AccountID: r.AccountID, Number: r.Number + " / " + w.number, Kind: "return", OrderNumber: r.OrderNumber, Product: r.Product,
			Card: r.Card, Size: r.Size, Barcode: r.Barcode, Article: r.Article, Name: r.Name, Units: r.Units, At: seconds(at),
			Day: dayOf(at, true, w.loc), Revenue: r.Revenue, Payout: payout, Currency: r.Currency, ReadAt: seconds(w.readAt),
			DocumentID: nullID(w.document), Split: boolInt(len(records) > 1),
		})
		if err != nil {
			return kind(err)
		}

		r.Day = dayOf(at, true, w.loc)
		if err := w.inside(ctx, r, id, s.Charges, charges, i); err != nil {
			return err
		}
	}

	return nil
}

// inside writes the parts of an order's charges that fall to one of its records, inside that record's payout.
func (w *fileWriter) inside(ctx context.Context, r db.Sale, saleID int64, list []SaleAmount, parts [][]int64, i int) error {
	for k, a := range list {
		if parts[k][i] == 0 {
			continue
		}

		c := Charge{
			DocumentID: w.document, AccountID: r.AccountID, Kind: a.Kind, Group: a.Group, Amount: parts[k][i], Day: r.Day, Order: r.OrderNumber,
			Product: r.Product, Card: r.Card, Size: r.Size, Barcode: r.Barcode, Article: r.Article, Currency: r.Currency,
		}

		if err := w.q.insertCharge(ctx, c, roleInside, saleID); err != nil {
			return err
		}
	}

	return nil
}

// records finds the records of a sale the money names, in every account of the marketplace: the order's records of a sale, and
// of them the product's when the money names a product.
func (w *fileWriter) records(ctx context.Context, s MoneySale) ([]db.Sale, error) {
	if s.Order == "" {
		return nil, nil
	}

	rows, err := w.q.q.ListSalesOfOrderInMarketplace(ctx, db.ListSalesOfOrderInMarketplaceParams{
		Marketplace: w.marketplace, OrderNumber: s.Order, Kind: "sale",
	})
	if err != nil {
		return nil, kind(err)
	}

	if s.Product == "" && s.Card == "" && s.Barcode == "" && s.Article == "" && s.Size == "" {
		return rows, nil
	}

	var out []db.Sale

	for _, r := range rows {
		if sameProduct(saleOf(r), s.Sale) {
			out = append(out, r)
		}
	}

	return out, nil
}

// withoutRecord writes the money of an order's goods that no record holds, and its charges, beyond every payout.
func (w *fileWriter) withoutRecord(ctx context.Context, s MoneySale) error {
	account, how, err := w.accountOf(ctx, s.Order, unmatchedNoSale)
	if err != nil {
		return err
	}

	goods := int64(0)

	switch {
	case s.Kind == "return" && s.Payout != nil:
		goods = *s.Payout
	case s.PayoutFrom != nil:
		goods = -*s.PayoutFrom
	}

	list := append([]Charge{{Kind: s.Words, Group: GroupGoods, Amount: goods}}, chargesOf(s.Charges)...)
	for _, c := range list {
		c.Day, c.Order, c.Currency = w.day, s.Order, s.Currency
		if err := w.beyond(ctx, c, account, how); err != nil {
			return err
		}
	}

	return nil
}

// charge writes a charge of the document beyond every payout: in the account that read its order, else in the account the file
// was loaded into.
func (w *fileWriter) charge(ctx context.Context, c Charge) error {
	account, how := w.loaded, ""

	if c.Order != "" {
		w.orders[c.Order] = true

		rows, err := w.q.q.ListSalesOfOrderInMarketplace(ctx, db.ListSalesOfOrderInMarketplaceParams{
			Marketplace: w.marketplace, OrderNumber: c.Order, Kind: "sale",
		})
		if err != nil {
			return kind(err)
		}

		if len(rows) > 0 {
			account = rows[0].AccountID
		} else if account, how, err = w.accountOf(ctx, c.Order, ""); err != nil {
			return err
		}
	}

	return w.beyond(ctx, c, account, how)
}

// accountOf gives the account that read an order, with known as how it is marked; else the account the file was loaded into,
// with the order marked as no account's and listed.
func (w *fileWriter) accountOf(ctx context.Context, order, known string) (int64, string, error) {
	if order == "" {
		return w.loaded, "", nil
	}

	account, err := w.q.q.GetAccountOfOrderInMarketplace(ctx, db.GetAccountOfOrderInMarketplaceParams{
		Marketplace: w.marketplace, Number: order,
	})
	if err == nil {
		return account, known, nil
	}

	if !errors.Is(err, sql.ErrNoRows) {
		return 0, "", kind(err)
	}

	w.unmatched[order] = true

	return w.loaded, unmatchedNoAccount, nil
}

// beyond writes one charge beyond every payout.
func (w *fileWriter) beyond(ctx context.Context, c Charge, account int64, how string) error {
	c.DocumentID, c.AccountID = w.document, account
	if c.Day == "" {
		c.Day = w.day
	}

	if how == "" {
		return w.q.insertCharge(ctx, c, roleBeyond, 0)
	}

	return kind(w.q.q.InsertUnmatchedCharge(ctx, db.InsertUnmatchedChargeParams{
		DocumentID: c.DocumentID, AccountID: c.AccountID, Kind: c.Kind, ChargeGroup: c.Group, Amount: c.Amount, Day: c.Day,
		OrderNumber: c.Order, Currency: c.Currency, Unmatched: how,
	}))
}

// chargesOf turns a record's amounts into charges.
func chargesOf(list []SaleAmount) []Charge {
	out := make([]Charge, 0, len(list))
	for _, a := range list {
		out = append(out, Charge{Kind: a.Kind, Group: a.Group, Amount: a.Amount})
	}

	return out
}

// LoadedFiles are the money documents loaded into an account from files (Plan 16): how many, and the payment day of the latest.
type LoadedFiles struct {
	Loaded   int
	LastPaid string
}

// LoadedFilesOfAccount says how many money documents were loaded into an account from files, and the payment day of the latest
// (empty when none).
func (q *Queries) LoadedFilesOfAccount(ctx context.Context, accountID int64) (LoadedFiles, error) {
	row, err := q.q.CountLoadedMoneyFilesOfAccount(ctx, accountID)

	return LoadedFiles{Loaded: int(row.Loaded), LastPaid: row.LastPaid}, kind(err)
}

// Uncovered are a marketplace's sales that no money document made final, of days before a day: how many, and the oldest day.
type Uncovered struct {
	Marketplace string
	Sales       int
	Since       string
}

// UncoveredSalesBefore lists, by marketplace, the sales of the days before a day (YYYY-MM-DD) that no money document made final:
// no test sale and no waiting one.
func (q *Queries) UncoveredSalesBefore(ctx context.Context, before string) ([]Uncovered, error) {
	rows, err := q.q.ListUncoveredSalesBefore(ctx, before)
	if err != nil {
		return nil, kind(err)
	}

	out := make([]Uncovered, 0, len(rows))
	for _, r := range rows {
		out = append(out, Uncovered{Marketplace: r.Marketplace, Sales: int(r.Sales), Since: r.Since})
	}

	return out, nil
}
