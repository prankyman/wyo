package contracttest

import (
	"reflect"
	"slices"
	"testing"

	"github.com/prankyman/wyo/internal/marketplace"
)

// MoneyFileFixture gives the files of the part of Plan 16 (money.file); an adapter that does not claim it needs none.
type MoneyFileFixture struct {
	// File makes the marketplace's money file of the key's seller: the goods' money of each of the orders (made by Sales.Sell) with
	// a charge of the order, a charge of no order, and the goods' money of an order no reading of the seller gives, whose number it
	// returns as foreign. Its control total agrees with its rows when agrees, and differs from them when not.
	File func(t *testing.T, key map[string]string, orders []string, agrees bool) (file []byte, foreign string)
	// Broken are files the adapter must refuse whole, each by the code of its refusal.
	Broken func(t *testing.T) map[string][]byte
}

// The case of the part of Plan 16.
func moneyFileCases() map[marketplace.Capability]func(t *testing.T, f Fixture) {
	return map[marketplace.Capability]func(t *testing.T, f Fixture){marketplace.MoneyFile: moneyFile}
}

func moneyFile(t *testing.T, f Fixture) {
	r := implements[marketplace.MoneyFileReader](t, f.Adapter, marketplace.MoneyFile)
	m := f.MoneyFile
	expect(t, m.File != nil && m.Broken != nil, "the fixture gives no way to make the marketplace's money file")

	key := f.Key(t)

	var (
		orders []string
		quick  marketplace.Sale
	)

	sells := f.Adapter.Describe().Supports(marketplace.SalesRead) && f.Sales.Sell != nil
	if sells {
		order := f.Sales.Sell(t, key)
		quick = soldRecord(t, f, f.Conn(t, key), order)
		orders = []string{order}
	}

	file, foreign := m.File(t, key, orders, true)

	doc, err := r.ReadMoneyFile(file)
	expect(t, err == nil, "the money file is not read: %v", err)
	checkFileDocument(t, doc)

	expect(t, doc.Control != nil && doc.Sum != nil && *doc.Control == *doc.Sum,
		"a file whose control total agrees with its rows gives both, alike: control %v, sum %v", doc.Control, doc.Sum)
	expect(t, slices.ContainsFunc(doc.Charges, func(c marketplace.MoneyCharge) bool { return !c.HasProduct() && c.Order == "" }),
		"the file holds no charge of no order: %+v", doc.Charges)
	expect(t, holdsOrder(doc, foreign), "the file holds no money of the order %s that no reading gives: %+v", foreign, doc.Sales)

	again, err := r.ReadMoneyFile(file)
	expect(t, err == nil && reflect.DeepEqual(again, doc), "the file read twice is read differently: %v", err)

	if sells {
		t.Run("a sale made final", func(t *testing.T) { fileSale(t, doc, quick) })
	} else {
		t.Run("a sale made final: left out, the adapter reads no sales", func(*testing.T) {})
	}

	differs, _ := m.File(t, key, orders, false)
	other, err := r.ReadMoneyFile(differs)
	expect(t, err == nil && other.Control != nil && other.Sum != nil && *other.Control != *other.Sum,
		"a file whose control total differs from its rows is read, and its control total kept as given: %v, %+v", err, other.MoneyDocumentRef)

	for code, broken := range m.Broken(t) {
		t.Run("refused: "+code, func(t *testing.T) {
			_, err := r.ReadMoneyFile(broken)
			got, _ := refusalCode(err)
			expect(t, got == code, "a broken file is refused with %q, want %q: %v", got, code, err)
		})
	}
}

// fileSale: the money of the sold order names it, by its number or by its order, and gives what its payout comes from.
func fileSale(t *testing.T, doc marketplace.MoneyDocument, quick marketplace.Sale) {
	t.Helper()

	sale, ok := moneyOf(doc, quick.Order)
	expect(t, ok, "the file holds no money of the sale of the order %s: %+v", quick.Order, doc.Sales)
	expect(t, sale.Number == quick.Number || (sale.ByOrder && sale.Order == quick.Order),
		"the money names the record the quick reading gave (%+v), by its number or by its order: %+v", quick, sale)
	expect(t, sale.PayoutFrom != nil || sale.Payout != nil || sale.PayoutWorkedOut,
		"the money of a sale gives its payout, or what the wyo server works the payout out from: %+v", sale)
}

// checkFileDocument checks a document read from a file as checkDocument checks one read, except that the money of an order may name
// no record (OrderMoney), and that the file gives its contract, its own number and day, and its sum.
func checkFileDocument(t *testing.T, doc marketplace.MoneyDocument) {
	t.Helper()

	checkRef(t, doc.MoneyDocumentRef)
	expect(t, doc.Title != "" && doc.Issued != "" && doc.Sum != nil, "the file gives its own number, its day and its sum: %+v", doc)

	for _, sale := range doc.Sales {
		expect(t, (sale.Number != "" || sale.OrderMoney()) && sale.Currency != "" && sale.Units >= 0,
			"the money of a record names it or its order, with its currency: %+v", sale)

		for _, c := range sale.Charges {
			expect(t, c.Kind != "" && slices.Contains(marketplace.ChargeGroups, c.Group), "a charge of an order names its kind and group: %+v", c)
		}
	}

	for _, c := range doc.Charges {
		expect(t, c.Kind != "" && slices.Contains(marketplace.ChargeGroups, c.Group) && c.Day != "" && c.Currency != "",
			"a charge names its kind in the marketplace's words, its group, its day and its currency: %+v", c)
	}
}

// holdsOrder says the document holds money of the order: a sale's or a charge's.
func holdsOrder(doc marketplace.MoneyDocument, order string) bool {
	return slices.ContainsFunc(doc.Sales, func(s marketplace.MoneySale) bool { return s.Order == order }) ||
		slices.ContainsFunc(doc.Charges, func(c marketplace.MoneyCharge) bool { return c.Order == order })
}
