package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/prankyman/wyo/internal/store/db"
)

// The money documents (Plan 11, migration 0011): a marketplace's own account of money read whole, its charges, the control
// totals it gives for periods and the names it gives its kinds of charge.

// The roles of a charge (table charges, column role).
const (
	// roleInside: inside the payout of its sale, shown under «Удержано маркетплейсом» and never subtracted again.
	roleInside = "inside"
	// roleBeyond: beyond every payout, subtracted from the profit.
	roleBeyond = "beyond"
	// roleShown: only shown in its sale's details.
	roleShown = "shown"
)

// MoneyDocument is one money document of an account as the wyo server keeps it (table money_documents): the marketplace's own
// number of it, its days (YYYY-MM-DD, both included), the Version its list gave, the control total the marketplace gives for
// it (nil when none) and the wyo server's own sum of it (Total: the payouts of its counted sales less its charges beyond them).
//
// Source says where it came from: "read" from the marketplace, or "file" — loaded by the owner (Plan 16, migration 0016), whose
// Total is the file's own sum of its rows, given and never counted again, and whose Contract, Title and Issued are the contract
// the document is of and its own number and day as the marketplace writes them.
type MoneyDocument struct {
	ID        int64
	AccountID int64
	Number    string
	From      string
	To        string
	Version   string
	Control   *int64
	Total     int64
	ReadAt    time.Time
	Source    string
	Contract  string
	Title     string
	Issued    string
}

// Charge is one charge of a money document (table charges) beyond every payout: its kind in the marketplace's words, the wyo
// server's kind (Group), the amount in kopecks (positive for what the marketplace keeps, negative for what it adds), its day
// and the order's and the product's numbers the document gives.
type Charge struct {
	ID         int64
	DocumentID int64
	AccountID  int64
	Kind       string
	Group      string
	Amount     int64
	Day        string
	Order      string
	Product    string
	Card       string
	Size       string
	Barcode    string
	Article    string
	Currency   string
	Bonus      int64
	// Campaign and CampaignName are the advertising campaign the charge paid for, where the document names one (Plan 12).
	Campaign     string
	CampaignName string
	// Unmatched says the charge is of an order no record of a sale holds (Plan 16): "no_account" — no account of the marketplace
	// read the order; "no_sale" — an account read the order and not its sale. It counts in no product's profit.
	Unmatched string
}

// MoneySale is the money of one record in a money document. ByOrder says the document names the order and not the record's
// own number: the record of the same order, kind and product is the one.
//
// In a document loaded from a file (Plan 16) the money may name the order and no product: the money of the order's goods —
// PayoutFrom for a sale, Payout taken back for a return — and the order's charges (Charges), which the wyo server divides
// between the order's records by their prices. Words are the document's own words of the goods' money, shown when no record holds
// the order.
type MoneySale struct {
	Sale

	ByOrder    bool
	PayoutFrom *int64
	Words      string
}

// MoneyRows is one money document read whole: the document, the money of its records and its charges. ByDays says the
// marketplace's documents are spans of days that a newer one covers again (Яндекс Маркет): a document read replaces every
// other document's charges of its days, and every document wholly inside its days.
type MoneyRows struct {
	MoneyDocument

	Sales   []MoneySale
	Charges []Charge
	ByDays  bool
}

// MoneyControl is a control total a marketplace gives for a period apart from its documents (table money_controls).
type MoneyControl struct {
	AccountID int64
	From      string
	To        string
	Control   int64
	ReadAt    time.Time
}

// MarketplaceName is the marketplace's own name of a kind of charge its documents name only by a number (table
// marketplace_names).
type MarketplaceName struct {
	AccountID   int64
	Number      string
	Name        string
	Description string
}

// MoneyDocumentByNumber gives the document an account keeps under a number, and false when it keeps none.
func (q *Queries) MoneyDocumentByNumber(ctx context.Context, accountID int64, number string) (MoneyDocument, bool, error) {
	row, err := q.q.GetMoneyDocumentByNumber(ctx, db.GetMoneyDocumentByNumberParams{AccountID: accountID, Number: number})
	if errors.Is(err, sql.ErrNoRows) {
		return MoneyDocument{}, false, nil
	}

	if err != nil {
		return MoneyDocument{}, false, kind(err)
	}

	return moneyDocumentOf(row), true, nil
}

// MoneyDocumentsOfDays lists the documents of every account that cover any of the days from to to (both included), by account
// and the newest first.
func (q *Queries) MoneyDocumentsOfDays(ctx context.Context, from, to string) ([]MoneyDocument, error) {
	rows, err := q.q.ListMoneyDocumentsOfDays(ctx, db.ListMoneyDocumentsOfDaysParams{FromDay: from, ToDay: to})
	if err != nil {
		return nil, kind(err)
	}

	out := make([]MoneyDocument, 0, len(rows))
	for _, r := range rows {
		out = append(out, moneyDocumentOf(r))
	}

	return out, nil
}

// MoneyDocumentsOfAccount lists an account's documents, the newest first.
func (q *Queries) MoneyDocumentsOfAccount(ctx context.Context, accountID int64) ([]MoneyDocument, error) {
	rows, err := q.q.ListMoneyDocumentsOfAccount(ctx, accountID)
	if err != nil {
		return nil, kind(err)
	}

	out := make([]MoneyDocument, 0, len(rows))
	for _, r := range rows {
		out = append(out, moneyDocumentOf(r))
	}

	return out, nil
}

func moneyDocumentOf(r db.MoneyDocument) MoneyDocument {
	return MoneyDocument{
		ID: r.ID, AccountID: r.AccountID, Number: r.Number, From: r.FromDay, To: r.ToDay, Version: r.Version,
		Control: pointer(r.Control), Total: r.Total, ReadAt: moment(r.ReadAt), Source: r.Source, Contract: r.Contract, Title: r.Title,
		Issued: r.Issued,
	}
}

// PutMoneyDocument writes one money document read whole, replacing whatever an earlier reading of it wrote, so that a
// corrected document never counts twice:
//
//   - its records' final amounts replace their quick ones: revenue, payout, the amounts kept inside the payout and, when the
//     document gives it, the moment; a record the quick reading never saw is written from the document alone, already final;
//   - a record of a row whose meaning the marketplace does not document (RowKind) is listed and counted nowhere;
//   - a charge of an order and a product whose record's payout the wyo server works out (PayoutWorkedOut) is inside that
//     payout; every other charge is beyond the payouts;
//   - the document's Total is its counted payouts less its charges beyond them.
//
// A record's day is its moment's day in loc, the installation's time zone; a record the document gives no moment of is put on
// the document's last day.
func (q *Queries) PutMoneyDocument(ctx context.Context, accountID int64, doc MoneyRows, readAt time.Time, loc *time.Location) error {
	id, err := q.q.UpsertMoneyDocument(ctx, db.UpsertMoneyDocumentParams{
		AccountID: accountID, Number: doc.Number, FromDay: doc.From, ToDay: doc.To, Version: doc.Version, Control: nullNumber(doc.Control),
		ReadAt: seconds(readAt),
	})
	if err != nil {
		return kind(err)
	}

	if err := q.clearDocument(ctx, accountID, id, doc); err != nil {
		return err
	}

	last, err := time.ParseInLocation(DayLayout, doc.To, loc)
	if err != nil {
		return err
	}

	workedOut := map[string]int64{}

	for _, s := range doc.Sales {
		s.AccountID, s.ReadAt, s.DocumentID, s.Final = accountID, readAt, id, true
		if s.RowKind != "" {
			s.Waiting = true
		}

		if s.At.IsZero() && s.RowKind != "" {
			s.At = last
		}

		saleID, err := q.putMoneySale(ctx, s, last, loc)
		if err != nil {
			return err
		}

		if s.PayoutWorkedOut && s.RowKind == "" {
			workedOut[orderProductKey(s.Order, s.Card, s.Product, s.Article)] = saleID
		}
	}

	for _, c := range doc.Charges {
		c.AccountID, c.DocumentID = accountID, id
		role, saleID := roleBeyond, int64(0)

		if c.Order != "" {
			if found, ok := workedOut[orderProductKey(c.Order, c.Card, c.Product, c.Article)]; ok {
				role, saleID = roleInside, found
			}
		}

		if err := q.insertCharge(ctx, c, role, saleID); err != nil {
			return err
		}
	}

	if err := q.q.RecountWorkedOutPayouts(ctx, accountID); err != nil {
		return kind(err)
	}

	return kind(q.q.RecountDocumentTotals(ctx, accountID))
}

// clearDocument removes what an earlier reading of the document wrote — its charges and its listed rows — and, for a
// marketplace whose documents are spans of days, every other document's charges of its days and every document wholly
// inside them.
func (q *Queries) clearDocument(ctx context.Context, accountID, id int64, doc MoneyRows) error {
	if doc.ByDays {
		if err := q.q.DeleteChargesOfDaysButDocument(ctx, db.DeleteChargesOfDaysButDocumentParams{
			AccountID: accountID, DocumentID: id, FromDay: doc.From, ToDay: doc.To,
		}); err != nil {
			return kind(err)
		}

		if err := q.q.DeleteListedSalesOfDocumentsInside(ctx, db.DeleteListedSalesOfDocumentsInsideParams{
			AccountID: accountID, DocumentID: id, FromDay: doc.From, ToDay: doc.To,
		}); err != nil {
			return kind(err)
		}

		if err := q.q.DeleteDocumentsInside(ctx, db.DeleteDocumentsInsideParams{
			AccountID: accountID, DocumentID: id, FromDay: doc.From, ToDay: doc.To,
		}); err != nil {
			return kind(err)
		}
	}

	if err := q.q.DeleteChargesOfDocument(ctx, id); err != nil {
		return kind(err)
	}

	return kind(q.q.DeleteListedSalesOfDocument(ctx, nullID(id)))
}

// putMoneySale writes the money of one record and gives the record's id.
func (q *Queries) putMoneySale(ctx context.Context, s MoneySale, last time.Time, loc *time.Location) (int64, error) {
	row, found, err := q.moneySaleRecord(ctx, s)
	if err != nil {
		return 0, err
	}

	if !found {
		if s.At.IsZero() {
			s.At = last
		}

		s.Day = dayOf(s.At, s.DayOnly, loc)

		id, err := q.q.InsertSale(ctx, insertSaleParams(s.Sale))
		if err != nil {
			return 0, kind(err)
		}

		return id, q.insertSaleCharges(ctx, s.Sale, id)
	}

	at, dayOnly := s.At, s.DayOnly
	if at.IsZero() {
		at, dayOnly = moment(row.At), row.DayOnly == 1
	}

	day := dayOf(at, dayOnly, loc)

	err = q.q.SetSaleMoney(ctx, db.SetSaleMoneyParams{
		Revenue: nullNumber(s.Revenue), Payout: nullNumber(s.Payout), PayoutWorkedOut: boolInt(s.PayoutWorkedOut), At: seconds(at),
		Day: day, DayOnly: boolInt(dayOnly), Units: int64(s.Units), DocumentID: nullID(s.DocumentID), Product: s.Product, Card: s.Card,
		Size: s.Size, Barcode: s.Barcode, Article: s.Article, ReadAt: seconds(s.ReadAt), ID: row.ID,
	})
	if err != nil {
		return 0, kind(err)
	}

	// The quick amounts give way to the document's; a payout the document gives replaces another document's amounts of it,
	// while a payout the wyo server works out gathers its amounts from every document of the record's days.
	if err := q.q.DeleteSaleCharges(ctx, row.ID); err != nil {
		return 0, kind(err)
	}

	if !s.PayoutWorkedOut {
		if err := q.q.DeleteSaleChargesOfOtherDocuments(ctx, db.DeleteSaleChargesOfOtherDocumentsParams{
			SaleID: nullID(row.ID), DocumentID: s.DocumentID,
		}); err != nil {
			return 0, kind(err)
		}
	}

	s.Day = day

	return row.ID, q.insertSaleCharges(ctx, s.Sale, row.ID)
}

// moneySaleRecord finds the record the money names: by its number, else, when the document names the order, the record of
// the same order, kind and product.
func (q *Queries) moneySaleRecord(ctx context.Context, s MoneySale) (db.Sale, bool, error) {
	row, err := q.q.GetSaleByNumber(ctx, db.GetSaleByNumberParams{AccountID: s.AccountID, Number: s.Number})
	if err == nil {
		return row, true, nil
	}

	if !errors.Is(err, sql.ErrNoRows) {
		return db.Sale{}, false, kind(err)
	}

	if !s.ByOrder || s.Order == "" || s.RowKind != "" {
		return db.Sale{}, false, nil
	}

	rows, err := q.q.ListSalesOfOrderAndKind(ctx, db.ListSalesOfOrderAndKindParams{AccountID: s.AccountID, OrderNumber: s.Order, Kind: s.Kind})
	if err != nil {
		return db.Sale{}, false, kind(err)
	}

	for _, r := range rows {
		if sameProduct(saleOf(r), s.Sale) {
			return r, true, nil
		}
	}

	return db.Sale{}, false, nil
}

// insertSaleCharges writes a final record's amounts kept inside its payout and only shown, on the record's day.
func (q *Queries) insertSaleCharges(ctx context.Context, s Sale, saleID int64) error {
	for _, part := range []struct {
		role string
		list []SaleAmount
	}{{roleInside, s.Charges}, {roleShown, s.Shown}} {
		for _, a := range part.list {
			c := Charge{
				DocumentID: s.DocumentID, AccountID: s.AccountID, Kind: a.Kind, Group: a.Group, Amount: a.Amount, Day: s.Day, Order: s.Order,
				Product: s.Product, Card: s.Card, Size: s.Size, Barcode: s.Barcode, Article: s.Article, Currency: s.Currency,
			}

			if err := q.insertCharge(ctx, c, part.role, saleID); err != nil {
				return err
			}
		}
	}

	return nil
}

func (q *Queries) insertCharge(ctx context.Context, c Charge, role string, saleID int64) error {
	return kind(q.q.InsertCharge(ctx, db.InsertChargeParams{
		DocumentID: c.DocumentID, AccountID: c.AccountID, SaleID: nullID(saleID), Role: role, Kind: c.Kind, ChargeGroup: c.Group,
		Amount: c.Amount, Day: c.Day, OrderNumber: c.Order, Product: c.Product, Card: c.Card, Size: c.Size, Barcode: c.Barcode,
		Article: c.Article, Currency: c.Currency, Bonus: c.Bonus, Campaign: c.Campaign, CampaignName: c.CampaignName,
	}))
}

// orderProductKey ties a charge to its record's worked-out payout: the order and the product's first number given.
func orderProductKey(order, card, product, article string) string {
	for _, p := range []string{card, product, article} {
		if p != "" {
			return order + "\x00" + p
		}
	}

	return order + "\x00"
}

// ChargesOfDays lists every charge beyond the payouts of the days from to to (both included), by account and day.
func (q *Queries) ChargesOfDays(ctx context.Context, from, to string) ([]Charge, error) {
	rows, err := q.q.ListBeyondChargesOfDays(ctx, db.ListBeyondChargesOfDaysParams{FromDay: from, ToDay: to})
	if err != nil {
		return nil, kind(err)
	}

	out := make([]Charge, 0, len(rows))
	for _, r := range rows {
		out = append(out, Charge{
			ID: r.ID, DocumentID: r.DocumentID, AccountID: r.AccountID, Kind: r.Kind, Group: r.ChargeGroup, Amount: r.Amount, Day: r.Day,
			Order: r.OrderNumber, Product: r.Product, Card: r.Card, Size: r.Size, Barcode: r.Barcode, Article: r.Article, Currency: r.Currency,
			Bonus: r.Bonus, Campaign: r.Campaign, CampaignName: r.CampaignName, Unmatched: r.Unmatched,
		})
	}

	return out, nil
}

// PutMoneyControl keeps the control total a marketplace gives for a period, replacing the one kept for the same days.
func (q *Queries) PutMoneyControl(ctx context.Context, c MoneyControl) error {
	return kind(q.q.UpsertMoneyControl(ctx, db.UpsertMoneyControlParams{
		AccountID: c.AccountID, FromDay: c.From, ToDay: c.To, Control: c.Control, ReadAt: seconds(c.ReadAt),
	}))
}

// MoneyControlsOfDays lists the control totals of every account whose periods touch the days from to to.
func (q *Queries) MoneyControlsOfDays(ctx context.Context, from, to string) ([]MoneyControl, error) {
	rows, err := q.q.ListMoneyControlsOfDays(ctx, db.ListMoneyControlsOfDaysParams{FromDay: from, ToDay: to})
	if err != nil {
		return nil, kind(err)
	}

	out := make([]MoneyControl, 0, len(rows))
	for _, r := range rows {
		out = append(out, MoneyControl{AccountID: r.AccountID, From: r.FromDay, To: r.ToDay, Control: r.Control, ReadAt: moment(r.ReadAt)})
	}

	return out, nil
}

// SumOfDocuments gives the wyo server's sum of an account's documents wholly inside the days from to to, and how many there
// are.
func (q *Queries) SumOfDocuments(ctx context.Context, accountID int64, from, to string) (int64, int64, error) {
	row, err := q.q.SumDocumentsOfDays(ctx, db.SumDocumentsOfDaysParams{AccountID: accountID, FromDay: from, ToDay: to})
	if err != nil {
		return 0, 0, kind(err)
	}

	return row.Total, row.Documents, nil
}

// PutMarketplaceNames keeps the names of an account's kinds of charge and gives how many changed.
func (q *Queries) PutMarketplaceNames(ctx context.Context, accountID int64, names []MarketplaceName, at time.Time) error {
	for _, n := range names {
		if err := q.q.UpsertMarketplaceName(ctx, db.UpsertMarketplaceNameParams{
			AccountID: accountID, Number: n.Number, Name: n.Name, Description: n.Description, ReadAt: seconds(at),
		}); err != nil {
			return kind(err)
		}
	}

	return nil
}

// MarketplaceNames lists the names of every account's kinds of charge.
func (q *Queries) MarketplaceNames(ctx context.Context) ([]MarketplaceName, error) {
	rows, err := q.q.ListMarketplaceNames(ctx)
	if err != nil {
		return nil, kind(err)
	}

	out := make([]MarketplaceName, 0, len(rows))
	for _, r := range rows {
		out = append(out, MarketplaceName{AccountID: r.AccountID, Number: r.Number, Name: r.Name, Description: r.Description})
	}

	return out, nil
}

func nullID(id int64) sql.NullInt64 {
	return sql.NullInt64{Int64: id, Valid: id != 0}
}

func nullIDs(ids []int64) []sql.NullInt64 {
	out := make([]sql.NullInt64, 0, len(ids))
	for _, id := range ids {
		out = append(out, nullID(id))
	}

	return out
}
