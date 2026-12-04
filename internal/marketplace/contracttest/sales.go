package contracttest

import (
	"slices"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
)

// SalesFixture holds the fake's control calls of the parts of Plan 10 (sales.read, sales.named); an adapter that claims
// neither needs none. Each call acts for the key's seller only.
type SalesFixture struct {
	// Sell makes the fake sell one unit or more of a product from one of the seller's warehouses: the order is made, the
	// buyer receives it, and the marketplace's quick amounts of the sale are there. It gives the order's number as the
	// records name it.
	Sell func(t *testing.T, key map[string]string) string
	// Return makes the buyer give back the units of that order after receiving them, and the marketplace finish the return
	// (the money has gone back).
	Return func(t *testing.T, key map[string]string, order string)
	// Refuse makes an order the buyer refuses before receiving it and gives its number; nil for a marketplace whose list
	// names no refusal (the case says so in its name).
	Refuse func(t *testing.T, key map[string]string) string
	// Change makes the marketplace change the amounts of that order's sale, as it does when it fills in a payout later; nil
	// for a marketplace whose reading by changes does not see a change of amounts.
	Change func(t *testing.T, key map[string]string, order string)
	// SellTest makes a sale of a test order and gives the order's number; nil for a marketplace whose sales name no test
	// order.
	SellTest func(t *testing.T, key map[string]string) string
	// SellWithoutPayout makes a sale whose payout the marketplace does not give yet and gives the order's number.
	SellWithoutPayout func(t *testing.T, key map[string]string) string
	// ReturnNotification gives the body of the marketplace's notification that a return of the order appeared (sales.named).
	ReturnNotification func(t *testing.T, key map[string]string, order string) []byte
	// SellOwn makes a sale from the marketplace's own warehouse that its daily reading sees (DailySalesReader) and gives the
	// order's number; nil for an adapter without a daily reading.
	SellOwn func(t *testing.T, key map[string]string) string
	// NoReturns says the marketplace's API gives no return of a sale at all (Мегамаркет's, Plan 16): the case then makes and
	// checks no return, Return stays nil, and the case's name for it says it is not checked.
	NoReturns bool
	// NoPayout says the marketplace's API gives no payout of a sale at all, only the prices (Мегамаркет's, Plan 16): the case then
	// demands that a sale carries no payout, never one worked out, and makes no sale «without a payout yet», SellWithoutPayout stays
	// nil, and the case's name for it says it is not checked.
	NoPayout bool
}

// The cases of the parts of Plan 10.
func salesCases() map[marketplace.Capability]func(t *testing.T, f Fixture) {
	return map[marketplace.Capability]func(t *testing.T, f Fixture){
		marketplace.SalesRead:  salesRead,
		marketplace.SalesNamed: salesNamed,
	}
}

// maxSalesPages bounds the pages of one reading of sales in a case: a reading that never ends is a defect.
const maxSalesPages = 20

// salesWindow is how far back a case's first reading starts.
const salesWindow = 24 * time.Hour

// readSales reads the sales on from mark to the page that says Done, and gives the records and that page's mark.
func readSales(t *testing.T, r marketplace.SalesReader, conn marketplace.Conn, mark string, since time.Time) ([]marketplace.Sale, string) {
	t.Helper()

	var all []marketplace.Sale

	for range maxSalesPages {
		page, err := r.Sales(t.Context(), conn, mark, since)
		expect(t, err == nil, "a page of sales from %q: %v", mark, err)

		checkRecords(t, page.Sales)

		all = append(all, page.Sales...)
		mark = page.Mark

		if page.Done {
			return all, mark
		}
	}

	t.Fatalf("the sales did not end in %d pages", maxSalesPages)

	return nil, ""
}

// checkRecords holds every record to what the contract promises of any record.
func checkRecords(t *testing.T, list []marketplace.Sale) {
	t.Helper()

	kinds := []marketplace.SaleKind{marketplace.SaleSold, marketplace.SaleReturned, marketplace.SaleRefused}

	for _, s := range list {
		expect(t, s.Number != "" && slices.Contains(kinds, s.Kind) && s.Units >= 0 && s.Currency != "",
			"a record with its own number, a kind, units that are not negative and a currency: %+v", s)

		for _, c := range append(slices.Clone(s.Charges), s.Shown...) {
			expect(t, c.Kind != "", "an amount of the record %s names its kind in the marketplace's words: %+v", s.Number, c)
		}
	}
}

// ofOrder finds the records of an order of a kind.
func ofOrder(list []marketplace.Sale, order string, kind marketplace.SaleKind) []marketplace.Sale {
	var found []marketplace.Sale

	for _, s := range list {
		if s.Order == order && s.Kind == kind {
			found = append(found, s)
		}
	}

	return found
}

func salesRead(t *testing.T, f Fixture) {
	r := implements[marketplace.SalesReader](t, f.Adapter, marketplace.SalesRead)
	s := f.Sales
	expect(t, s.Sell != nil && (s.NoReturns || s.Return != nil) && (s.NoPayout || s.SellWithoutPayout != nil),
		"the fixture gives no way to sell and return at the fake")

	desc := f.Adapter.Describe()
	expect(t, desc.SalesHistory > 0 && desc.SalesHistory <= 366*24*time.Hour,
		"the history of sales reaches back more than nothing and at most a year: %v", desc.SalesHistory)

	key := f.Key(t)
	conn := f.Conn(t, key)
	since := f.Now.Add(-salesWindow)

	sold := s.Sell(t, key)

	var returned, unpaid string

	if !s.NoReturns {
		returned = s.Sell(t, key)
	}

	if !s.NoPayout {
		unpaid = s.SellWithoutPayout(t, key)
	}

	if !s.NoReturns {
		s.Return(t, key, returned)
	}

	all, mark := readSales(t, r, conn, "", since)

	sale := ofOrder(all, sold, marketplace.SaleSold)
	expect(t, len(sale) >= 1 && sale[0].Units >= 1 && sale[0].Revenue != nil && !sale[0].Test && !sale[0].Waiting,
		"the sale of %s with its units and revenue: %+v", sold, sale)

	t.Run(subtestName("a payout of a sale", s.NoPayout, "the marketplace gives no payout"), func(t *testing.T) {
		if s.NoPayout {
			expect(t, sale[0].Payout == nil && !sale[0].PayoutWorkedOut && len(sale[0].Charges) == 0,
				"a marketplace that gives no payout gives none, and works none out: %+v", sale[0])

			return
		}

		expect(t, sale[0].Payout != nil, "the sale of %s with its payout: %+v", sold, sale)

		empty := ofOrder(all, unpaid, marketplace.SaleSold)
		expect(t, len(empty) >= 1 && empty[0].Payout == nil, "the sale of %s whose payout the marketplace does not give is kept empty, never 0: %+v",
			unpaid, empty)
	})

	t.Run(subtestName("a finished return", s.NoReturns, "the marketplace gives no return"), func(t *testing.T) {
		if s.NoReturns {
			return
		}

		back := ofOrder(all, returned, marketplace.SaleReturned)
		expect(t, len(back) >= 1 && back[0].Units >= 1 && !back[0].Waiting, "the finished return of %s with its units: %+v", returned, back)
	})

	t.Run("a refusal before receipt", func(t *testing.T) { refusal(t, r, f, key) })
	t.Run("a record changed after it was read", func(t *testing.T) { changedRecord(t, r, f, key, sold, mark) })
	t.Run("a record of a test order", func(t *testing.T) { testRecord(t, r, f, key) })
	t.Run("the history and the daily reading", func(t *testing.T) { history(t, f, key, sold) })
}

// subtestName is the name of a check, and says when the check is not made because the marketplace's API gives nothing to check.
func subtestName(check string, notGiven bool, why string) string {
	if notGiven {
		return check + " (not checked: " + why + ")"
	}

	return check
}

func refusal(t *testing.T, r marketplace.SalesReader, f Fixture, key map[string]string) {
	if f.Sales.Refuse == nil {
		t.Log("the marketplace's list names no refusal before receipt")

		return
	}

	refused := f.Sales.Refuse(t, key)
	all, _ := readSales(t, r, f.Conn(t, key), "", f.Now.Add(-salesWindow))

	found := ofOrder(all, refused, marketplace.SaleRefused)
	expect(t, len(found) >= 1 && len(ofOrder(all, refused, marketplace.SaleSold)) == 0,
		"the refusal of %s is listed as one and never as a sale: %+v", refused, all)
}

func changedRecord(t *testing.T, r marketplace.SalesReader, f Fixture, key map[string]string, order, mark string) {
	if f.Sales.Change == nil {
		t.Log("the marketplace's reading by changes does not see a change of amounts")

		return
	}

	conn := f.Conn(t, key)
	before, _ := readSales(t, r, conn, "", f.Now.Add(-salesWindow))
	was := ofOrder(before, order, marketplace.SaleSold)

	f.Sales.Change(t, key, order)

	after, _ := readSales(t, r, conn, mark, f.Now.Add(-salesWindow))
	now := ofOrder(after, order, marketplace.SaleSold)

	expect(t, len(was) >= 1 && len(now) == len(was) && now[0].Number == was[0].Number &&
		(differ(now[0].Payout, was[0].Payout) || differ(now[0].Revenue, was[0].Revenue)),
		"read on from the mark, the changed sale of %s is the same record with new amounts: before %+v, after %+v", order, was, now)
}

func differ(a, b *int64) bool { return (a == nil) != (b == nil) || a != nil && *a != *b }

func testRecord(t *testing.T, r marketplace.SalesReader, f Fixture, key map[string]string) {
	if f.Sales.SellTest == nil {
		t.Log("the marketplace's sales name no test order")

		return
	}

	order := f.Sales.SellTest(t, key)
	all, _ := readSales(t, r, f.Conn(t, key), "", f.Now.Add(-salesWindow))

	found := slices.ContainsFunc(all, func(s marketplace.Sale) bool { return s.Order == order && s.Test })
	expect(t, found, "the sale of the test order %s is marked as a test: %+v", order, all)
}

// history reads the sale through the history's window and, for an adapter that has one, the daily reading.
func history(t *testing.T, f Fixture, key map[string]string, order string) {
	conn := f.Conn(t, key)

	if w, ok := f.Adapter.(marketplace.SalesWindowReader); ok {
		page, err := w.SalesWindow(t.Context(), conn, f.Now.Add(-30*24*time.Hour), f.Now.Add(time.Hour))
		expect(t, err == nil, "the history's window: %v", err)
		checkRecords(t, page.Sales)
		expect(t, len(ofOrder(page.Sales, order, marketplace.SaleSold)) >= 1, "the window of the last 30 days holds the sale of %s: %+v",
			order, page.Sales)
	}

	daily, ok := f.Adapter.(marketplace.DailySalesReader)
	if !ok {
		return
	}

	expect(t, f.Sales.SellOwn != nil && f.Adapter.Describe().OwnOrdersWindow > 0,
		"an adapter with a daily reading says how far back it reads and its fixture sells from the marketplace's own warehouse")

	own := f.Sales.SellOwn(t, key)

	page, err := daily.DailySales(t.Context(), conn)
	expect(t, err == nil, "the daily reading: %v", err)
	checkRecords(t, page.Sales)

	seen := slices.ContainsFunc(page.Orders, func(o marketplace.FeedRow) bool { return o.Number == own || o.Basket == own })
	expect(t, len(ofOrder(page.Sales, own, marketplace.SaleSold)) >= 1 && seen,
		"the daily reading holds the sale of %s and the order itself: %+v, %+v", own, page.Sales, page.Orders)
}

func salesNamed(t *testing.T, f Fixture) {
	named := implements[marketplace.NamedSalesReader](t, f.Adapter, marketplace.SalesNamed)
	receiver := implements[marketplace.NotificationReceiver](t, f.Adapter, marketplace.NotificationsReceive)
	expect(t, f.Sales.Sell != nil && f.Sales.Return != nil && f.Sales.ReturnNotification != nil && named.MaxNamedSales() > 0,
		"the fixture gives the notification of a return, and the adapter reads at least one record a call")

	key := f.Key(t)
	order := f.Sales.Sell(t, key)
	f.Sales.Return(t, key, order)

	n, err := receiver.ReadNotification(f.Sales.ReturnNotification(t, key, order))
	expect(t, err == nil && len(n.Sales) == 1 && len(n.Numbers) == 0, "the notification of a return names one record and no order: %+v, %v", n, err)

	list, err := named.NamedSales(t.Context(), f.Conn(t, key), n.Sales)
	expect(t, err == nil, "the named records: %v", err)
	checkRecords(t, list)
	expect(t, len(ofOrder(list, order, marketplace.SaleReturned)) == 1, "the named return of %s, once: %+v", order, list)

	none, err := named.NamedSales(t.Context(), f.Conn(t, key), []string{"no-such-record"})
	expect(t, err == nil && len(none) == 0, "a number of no record is left out: %+v, %v", none, err)
}
