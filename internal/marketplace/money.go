package marketplace

import (
	"context"
	"time"
)

// The part money.read (Plan 11, .agents/plans/wyo-money-the-marketplaces-financial-reports-final-numbers-delivery-storage-fines-and-every-other-charge.md):
// a marketplace's own account of money, read whole — a money document: a weekly report, the accruals of one day, or a report of a
// span of days, as each marketplace keeps its account (each adapter's package says which). Nothing is ever written.

// ChargeGroup is the wyo server's kind of a charge, under which the screens split what a marketplace keeps; the marketplace's
// own words stay beside it (Amount.Kind, MoneyCharge.Kind).
type ChargeGroup string

// The groups of a charge, in the order the screens show them.
const (
	GroupCommission ChargeGroup = "commission"
	GroupDelivery   ChargeGroup = "delivery"
	GroupStorage    ChargeGroup = "storage"
	GroupAcceptance ChargeGroup = "acceptance"
	GroupFines      ChargeGroup = "fines"
	GroupLoyalty    ChargeGroup = "loyalty"
	GroupDeductions ChargeGroup = "deductions"
	// GroupAdvertising is advertising (Plan 12): the charges of a money document that the marketplace names as advertising.
	GroupAdvertising ChargeGroup = "advertising"
	GroupOther       ChargeGroup = "other"
)

// ChargeGroups lists every group in the order the screens show them.
var ChargeGroups = []ChargeGroup{
	GroupCommission, GroupDelivery, GroupStorage, GroupAcceptance, GroupFines, GroupLoyalty, GroupDeductions, GroupAdvertising,
	GroupOther,
}

// MoneyTooOld is the code of the refusal of a money document that reaches further back than the marketplace gives: it ends
// the account's history of money documents there, and the account's card says so in the marketplace's words.
const MoneyTooOld = "money.too_old"

// MoneyDocumentRef names one money document as the marketplace lists it. Number is the marketplace's own number of it,
// unique in the account (a report's number, a day, a span of days); From and To are the first and the
// last day it covers (YYYY-MM-DD, both included, in the marketplace's own days). Version is what the list says of the document
// that changes when the document changes (the sums the list gives of a report): a document whose Version is the one kept is not
// read again, and one whose Version is empty is read again each time it is listed. Control is the control total the
// marketplace gives for the document (the total to be paid that a report states), in kopecks; nil when it gives none.
type MoneyDocumentRef struct {
	Number  string
	From    string
	To      string
	Version string
	Control *int64
}

// MoneyDocument is one money document read whole: its rows of the money of sales and returns, and its charges.
type MoneyDocument struct {
	MoneyDocumentRef

	Sales   []MoneySale
	Charges []MoneyCharge
}

// MoneySale is the money of one sale or return in a money document: the record as sales.read keys it (Sale.Number), with its
// Revenue, its Payout and the amounts the marketplace keeps inside the payout (Sale.Charges, each with its Group), each given
// only when the document gives it. The final amounts replace the record's quick ones. At, when not zero, replaces the record's
// moment (the day of an accrual); zero keeps it.
//
// ByOrder says the document cannot name the record's own number (a report that names the order and not the sale):
// the record of the same account, order and kind that names the same product (Sale.Card, else Sale.Product) is the one, and
// Sale.Number is the number a record the quick reading never saw is kept under.
//
// RowKind is the document's own word of a row whose meaning the marketplace does not document (a row of a kind of document its
// description does not explain): such a row is listed in the marketplace's words and counted nowhere (Sale.Waiting).
type MoneySale struct {
	Sale

	ByOrder bool
	RowKind string
}

// MoneyCharge is one charge of a money document that the marketplace keeps beyond the payout of a sale — delivery, storage,
// acceptance, a fine, a subscription — or pays the seller besides it (a negative amount). Kind is the marketplace's own words,
// Group the wyo server's kind; Kopecks is positive for an amount the marketplace keeps and negative for one it adds. Day is the
// day the document gives it (YYYY-MM-DD). Order and the product's numbers (Product, Card, Size, Barcode, Article) are given
// when the document gives them; a charge without any of the product's numbers is a charge without a product, counted in the
// marketplace's profit and in no product's. Currency is the currency of the amount. Bonus is the part of the amount the
// marketplace paid with its bonuses, where the document says so (Plan 12: an advertising sheet's bonuses).
type MoneyCharge struct {
	Kind     string
	Group    ChargeGroup
	Kopecks  int64
	Day      string
	Order    string
	Product  string
	Card     string
	Size     string
	Barcode  string
	Article  string
	Currency string
	Bonus    int64
	// Campaign and CampaignName are the marketplace's number and name of the advertising campaign the charge paid for, where its
	// document names one (Plan 12; Яндекс Маркет's sheets of advertising).
	Campaign     string
	CampaignName string
}

// HasProduct says whether the charge names a product.
func (c MoneyCharge) HasProduct() bool {
	return c.Product != "" || c.Card != "" || c.Barcode != "" || c.Article != ""
}

// MoneyControl is a control total the marketplace gives for a period apart from its documents (a balance of a month): the first
// and the last day (YYYY-MM-DD, both included) and the amount in kopecks.
type MoneyControl struct {
	From    string
	To      string
	Kopecks int64
}

// MoneyReader is the part money.read. RecentMoney lists the documents of the recent days that the marketplace may still add or
// change, read once a day; MoneyHistory lists the documents of the days from from to to (to not included) of the account's
// history, the newest first, listed once; ReadMoney reads one document whole. A key that lacks what the readings need lists
// nothing, and the account's card says what is not shown. A history document the marketplace refuses for its age answers a
// *Refusal with the code MoneyTooOld.
type MoneyReader interface {
	RecentMoney(ctx context.Context, conn Conn, now time.Time) ([]MoneyDocumentRef, error)
	MoneyHistory(ctx context.Context, conn Conn, from, to time.Time) ([]MoneyDocumentRef, error)
	ReadMoney(ctx context.Context, conn Conn, ref MoneyDocumentRef) (MoneyDocument, error)
}

// MoneyControlReader is read once a day by an adapter whose marketplace gives its control totals for periods rather than for
// its documents (a balance of a month): the totals of the recent periods.
type MoneyControlReader interface {
	MoneyControls(ctx context.Context, conn Conn, now time.Time) ([]MoneyControl, error)
}

// MoneyName is the marketplace's own name of a kind of charge that its documents name only by a number (a list of the types of
// accruals): the number as MoneyCharge.Kind and Amount.Kind give it, the name and the description.
type MoneyName struct {
	Number      string
	Name        string
	Description string
}

// MoneyNamer is read once a day by an adapter whose documents name their kinds of charge by numbers: the names of the kinds.
type MoneyNamer interface {
	MoneyNames(ctx context.Context, conn Conn) ([]MoneyName, error)
}
