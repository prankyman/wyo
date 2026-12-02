package contracttest

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
)

// MoneyFixture holds the fake's control calls of the part of Plan 11 (money.read); an adapter that does not claim it needs
// none. Each call acts for the key's seller only.
type MoneyFixture struct {
	// Settle makes the marketplace put the money of the sale of an order (made by Sales.Sell) into its money document of the
	// day the fake's clock stands at, with a charge tied to the sold product (a delivery) and a charge without a product (a
	// subscription, a fine of the shop, a storage charge without a product's number).
	Settle func(t *testing.T, key map[string]string, order string)
	// Correct makes the marketplace correct that document: one more charge of the order's product.
	Correct func(t *testing.T, key map[string]string, order string)
	// OmitPayout makes the document leave out the payout of that order's sale; nil for a marketplace whose document always
	// gives it.
	OmitPayout func(t *testing.T, key map[string]string, order string)
	// RefuseOld makes the marketplace refuse the documents of the days before the day it gives (a cabinet without the
	// subscription that opens older data); nil for a marketplace that refuses none of the history it lists.
	RefuseOld func(t *testing.T, key map[string]string) time.Time
}

// The case of the part of Plan 11.
func moneyCases() map[marketplace.Capability]func(t *testing.T, f Fixture) {
	return map[marketplace.Capability]func(t *testing.T, f Fixture){marketplace.MoneyRead: moneyRead}
}

// dayLayout writes a day as a money document names it.
const dayLayout = "2006-01-02"

// maxHistory is the longest history of money documents the contract allows: 12 months and a day of a leap year.
const maxHistory = 366 * 24 * time.Hour

func moneyRead(t *testing.T, f Fixture) {
	r := implements[marketplace.MoneyReader](t, f.Adapter, marketplace.MoneyRead)
	m, s := f.Money, f.Sales
	expect(t, m.Settle != nil && m.Correct != nil && s.Sell != nil, "the fixture gives no way to sell and settle a sale at the fake")

	desc := f.Adapter.Describe()
	expect(t, desc.MoneyHistory > 0 && desc.MoneyHistory <= maxHistory && desc.MoneyPerReading >= 0,
		"the history of money documents reaches back more than nothing and at most a year (%v), and a reading reads %d of them",
		desc.MoneyHistory, desc.MoneyPerReading)

	key := f.Key(t)
	conn := f.Conn(t, key)
	order := s.Sell(t, key)
	quick := soldRecord(t, f, conn, order)

	m.Settle(t, key, order)

	doc := settledDocument(t, r, conn, f.Now, order)
	checkDocument(t, doc)

	sale, ok := moneyOf(doc, order)
	expect(t, ok, "the document %s holds no money of the sale of the order %s: %+v", doc.Number, order, doc.Sales)
	expect(t, sale.Number == quick.Number || (sale.ByOrder && sale.Order == quick.Order && sameProduct(sale.Sale, quick)),
		"the money of the sale names the record the quick reading gave (%+v), by its number or by its order and product: %+v", quick, sale)
	expect(t, sale.Revenue != nil && (sale.Payout != nil || sale.PayoutWorkedOut) && sale.RowKind == "" && !sale.Waiting,
		"the money of a settled sale gives its revenue and its payout, or says the wyo server works the payout out, and is counted: %+v",
		sale)

	expect(t, slices.ContainsFunc(doc.Charges, marketplace.MoneyCharge.HasProduct), "the document holds no charge of a product: %+v", doc.Charges)
	expect(t, slices.ContainsFunc(doc.Charges, func(c marketplace.MoneyCharge) bool { return !c.HasProduct() }),
		"the document holds no charge without a product: %+v", doc.Charges)

	again, err := r.ReadMoney(t.Context(), conn, doc.MoneyDocumentRef)
	expect(t, err == nil && reflect.DeepEqual(again, doc), "the document read twice is read the same: %v\n%+v\n%+v", err, doc, again)

	moneyCorrected(t, f, r, conn, key, doc, order)
	moneyOmitted(t, f, r, conn, key)
	moneyHistory(t, f, r, conn, key)
}

// soldRecord reads the quick record of the sale of an order.
func soldRecord(t *testing.T, f Fixture, conn marketplace.Conn, order string) marketplace.Sale {
	t.Helper()

	reader := implements[marketplace.SalesReader](t, f.Adapter, marketplace.SalesRead)
	all, _ := readSales(t, reader, conn, "", f.Now.Add(-salesWindow))
	sold := ofOrder(all, order, marketplace.SaleSold)
	expect(t, len(sold) == 1, "one quick record of the sale of %s, got %+v", order, sold)

	return sold[0]
}

func sameProduct(a, b marketplace.Sale) bool {
	if a.Card != "" {
		return a.Card == b.Card
	}

	return a.Product != "" && a.Product == b.Product
}

// settledDocument lists the recent documents and gives the one that holds the money of the order's sale.
func settledDocument(t *testing.T, r marketplace.MoneyReader, conn marketplace.Conn, now time.Time, order string) marketplace.MoneyDocument {
	t.Helper()

	refs, err := r.RecentMoney(t.Context(), conn, now)
	expect(t, err == nil && len(refs) > 0, "the recent money documents are listed: %v, %+v", err, refs)

	for _, ref := range refs {
		checkRef(t, ref)

		doc, err := r.ReadMoney(t.Context(), conn, ref)
		expect(t, err == nil, "the document %s is read: %v", ref.Number, err)

		if _, ok := moneyOf(doc, order); ok {
			expect(t, doc.Number == ref.Number, "the document read is the one listed: %+v, %+v", ref, doc.MoneyDocumentRef)

			return doc
		}
	}

	t.Fatalf("no recent document holds the money of the sale of %s: %+v", order, refs)

	return marketplace.MoneyDocument{}
}

// checkRef holds a listed document to what the contract promises of any.
func checkRef(t *testing.T, ref marketplace.MoneyDocumentRef) {
	t.Helper()

	from, errFrom := time.Parse(dayLayout, ref.From)
	to, errTo := time.Parse(dayLayout, ref.To)
	expect(t, ref.Number != "" && errFrom == nil && errTo == nil && !to.Before(from),
		"a document with its own number and a span of days from its first to its last: %+v", ref)
}

// checkDocument holds every row of a document to what the contract promises of any.
func checkDocument(t *testing.T, doc marketplace.MoneyDocument) {
	t.Helper()

	checkRef(t, doc.MoneyDocumentRef)

	for _, sale := range doc.Sales {
		expect(t, sale.Number != "" && sale.Currency != "" && sale.Units >= 0, "the money of a record with its number, its currency and its units: %+v", sale)
		expect(t, sale.RowKind == "" || sale.Waiting, "a row of a kind the marketplace does not document is counted nowhere: %+v", sale)

		for _, c := range append(slices.Clone(sale.Charges), sale.Shown...) {
			expect(t, c.Kind != "", "an amount of the record %s names its kind in the marketplace's words: %+v", sale.Number, c)
		}

		for _, c := range sale.Charges {
			expect(t, slices.Contains(marketplace.ChargeGroups, c.Group), "a charge of the record %s has a group of the wyo server: %+v", sale.Number, c)
		}
	}

	for _, c := range doc.Charges {
		_, err := time.Parse(dayLayout, c.Day)
		expect(t, c.Kind != "" && slices.Contains(marketplace.ChargeGroups, c.Group) && err == nil && c.Currency != "",
			"a charge names its kind in the marketplace's words, its group, its day and its currency: %+v", c)
	}
}

// moneyOf finds the money of the sale of an order in a document.
func moneyOf(doc marketplace.MoneyDocument, order string) (marketplace.MoneySale, bool) {
	for _, s := range doc.Sales {
		if s.Order == order && s.Kind == marketplace.SaleSold && s.RowKind == "" {
			return s, true
		}
	}

	return marketplace.MoneySale{}, false
}

// moneyCorrected: a document the marketplace corrects is listed again as changed, and read again with the correction.
func moneyCorrected(
	t *testing.T, f Fixture, r marketplace.MoneyReader, conn marketplace.Conn, key map[string]string, doc marketplace.MoneyDocument, order string,
) {
	t.Helper()

	f.Money.Correct(t, key, order)

	refs, err := r.RecentMoney(t.Context(), conn, f.Now)
	expect(t, err == nil, "the recent money documents are listed again: %v", err)

	i := slices.IndexFunc(refs, func(ref marketplace.MoneyDocumentRef) bool { return ref.Number == doc.Number })
	expect(t, i >= 0 && (refs[i].Version == "" || refs[i].Version != doc.Version),
		"the corrected document %s is listed as one to read again: %+v", doc.Number, refs)

	corrected, err := r.ReadMoney(t.Context(), conn, refs[i])
	expect(t, err == nil && len(corrected.Charges) == len(doc.Charges)+1,
		"the corrected document is read with its one more charge: %v, %d charges, before %d", err, len(corrected.Charges), len(doc.Charges))
}

// moneyOmitted: an amount the document does not give is empty, never 0.
func moneyOmitted(t *testing.T, f Fixture, r marketplace.MoneyReader, conn marketplace.Conn, key map[string]string) {
	t.Helper()

	if f.Money.OmitPayout == nil {
		return
	}

	order := f.Sales.Sell(t, key)
	f.Money.Settle(t, key, order)
	f.Money.OmitPayout(t, key, order)

	sale, ok := moneyOf(settledDocument(t, r, conn, f.Now, order), order)
	expect(t, ok && sale.Payout == nil, "a payout the document leaves out is empty, never 0: %+v", sale)
}

// moneyHistory: the history is listed within its span, and a document the marketplace refuses for its age says so.
func moneyHistory(t *testing.T, f Fixture, r marketplace.MoneyReader, conn marketplace.Conn, key map[string]string) {
	t.Helper()

	from := f.Now.Add(-f.Adapter.Describe().MoneyHistory)

	refs, err := r.MoneyHistory(t.Context(), conn, from, f.Now)
	expect(t, err == nil, "the history of money documents is listed: %v", err)

	for _, ref := range refs {
		checkRef(t, ref)
	}

	if f.Money.RefuseOld == nil {
		return
	}

	earliest := f.Money.RefuseOld(t, key)
	older := earliest.AddDate(0, 0, -1).Format(dayLayout)

	refs, err = r.MoneyHistory(t.Context(), conn, from, f.Now)
	expect(t, err == nil, "the history of money documents is listed: %v", err)

	i := slices.IndexFunc(refs, func(ref marketplace.MoneyDocumentRef) bool { return ref.From <= older })
	expect(t, i >= 0, "the history lists a document of the days before %s: %+v", earliest.Format(dayLayout), refs)

	_, err = r.ReadMoney(t.Context(), conn, refs[i])

	var refusal *marketplace.Refusal
	expect(t, errors.As(err, &refusal) && refusal.Code == marketplace.MoneyTooOld,
		"a document of the days the marketplace no longer gives is refused as too old: %v", err)
}
