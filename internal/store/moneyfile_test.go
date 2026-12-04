package store_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/storekit"
)

// megamarketAccount adds an account of the marketplace whose money comes only in a file the owner loads.
func megamarketAccount(t *testing.T, s *store.Store, secret string) int64 {
	t.Helper()

	a := anAccount(secret)
	a.Marketplace, a.SellerProfileID = "megamarket", ""

	return insertAccount(t, s, a).ID
}

func putMoneyFile(t *testing.T, s *store.Store, account int64, at time.Time, doc store.MoneyRows) store.MoneyFileOutcome {
	t.Helper()

	var out store.MoneyFileOutcome

	err := s.Do(t.Context(), func(q *store.Queries) error {
		var err error

		out, err = q.PutMoneyFile(t.Context(), account, doc, at, moscow)

		return err
	})
	if err != nil {
		t.Fatalf("PutMoneyFile: %v", err)
	}

	return out
}

func deleteMoneyFile(t *testing.T, s *store.Store, account int64, number string) bool {
	t.Helper()

	var found bool

	err := s.Do(t.Context(), func(q *store.Queries) error {
		var err error

		found, err = q.DeleteMoneyFile(t.Context(), account, number)

		return err
	})
	if err != nil {
		t.Fatalf("DeleteMoneyFile: %v", err)
	}

	return found
}

// shipmentSale is a quick record of one product of a shipment, as the reading of the marketplace's orders gives it: the
// price, no payout, and the delivery the buyer paid only shown.
func shipmentSale(order, offer string, price int64, units int, at time.Time) store.Sale {
	return store.Sale{
		Number: order + "/" + offer, Kind: "sale", Order: order, Product: offer, Article: offer, Units: units, At: at,
		Revenue: ptr(price), BuyerPrice: ptr(price - 1000), Currency: "RUB", Status: "DELIVERED",
		Shown: []store.SaleAmount{{Kind: "delivery", Amount: 19900}},
	}
}

// aFinancialReport is one report of the contract: the goods' money of shipment 900 (two products) with its charges, of
// shipment 901 (another account's), of shipment 904 (no account read it), a fine of shipment 902 (no sale) and a claim.
func aFinancialReport() store.MoneyRows {
	control := int64(5864015)

	return store.MoneyRows{
		MoneyDocument: store.MoneyDocument{
			Number: "Д-1 №001 от 2024-09-11", From: "2024-09-11", To: "2024-09-11", Control: &control, Total: 5864015,
			Contract: "Д-1", Title: "001", Issued: "2024-09-11",
		},
		Sales: []store.MoneySale{
			{ByOrder: true, PayoutFrom: ptr(478900), Words: "Товары продавцов", Sale: store.Sale{
				Kind: "sale", Order: "900", Currency: "RUB",
				Charges: []store.SaleAmount{
					{Kind: "Комиссия за товарную категорию", Amount: 47891, Group: "commission"},
					{Kind: "Комиссия за доставку до покупателя", Amount: 10000, Group: "delivery"},
				},
			}},
			{ByOrder: true, PayoutFrom: ptr(100000), Words: "Товары продавцов", Sale: store.Sale{
				Kind: "sale", Order: "901", Currency: "RUB",
				Charges: []store.SaleAmount{{Kind: "Комиссия за товарную категорию", Amount: 5000, Group: "commission"}},
			}},
			{ByOrder: true, PayoutFrom: ptr(50000), Words: "Товары продавцов", Sale: store.Sale{
				Kind: "sale", Order: "904", Currency: "RUB",
				Charges: []store.SaleAmount{{Kind: "Комиссия за товарную категорию", Amount: 2000, Group: "commission"}},
			}},
		},
		Charges: []store.Charge{
			{Kind: "Комиссия за отмену после подтверждения", Group: "fines", Amount: 1500, Day: "2024-09-11", Order: "902", Currency: "RUB"},
			{Kind: "Претензия", Group: "deductions", Amount: 3000, Day: "2024-09-11", Currency: "RUB"},
		},
	}
}

func TestALoadedReportSplitsAnOrdersMoneyByPricesAndMakesTheSalesOfEveryAccountOfItsMarketplaceFinal(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	loaded, other := megamarketAccount(t, s, "mm.file.1"), megamarketAccount(t, s, "mm.file.2")
	sold := time.Date(2024, 9, 2, 12, 0, 0, 0, moscow)

	putSales(t, s, loaded, sold, shipmentSale("900", "CAP", 129900, 1, sold), shipmentSale("900", "COAT", 349000, 1, sold))
	putSales(t, s, other, sold, shipmentSale("901", "SHIRT", 120000, 1, sold))
	insertOrder(t, s, anOrder(loaded, "902", "fbs", sold))

	out := putMoneyFile(t, s, loaded, sold.Add(10*24*time.Hour), aFinancialReport())
	if out.Orders != 4 || !slices.Equal(out.Unmatched, []string{"904"}) {
		t.Fatalf("the outcome: %+v, want 4 orders and 904 not found", out)
	}

	records := daySales(t, s, "2024-09-02", "2024-09-02")
	byNumber := map[string]store.Sale{}
	for _, r := range records {
		byNumber[r.Number] = r
	}

	// 4 789 ₽ by the prices 1 299 ₽ and 3 490 ₽: 1 299 ₽ and 3 490 ₽; the commission 478,91 ₽ split 129,90 ₽ and 349,01 ₽ and the
	// delivery 100 ₽ split 27,12 ₽ and 72,88 ₽ by the largest remainder.
	for _, want := range []struct {
		number          string
		account         int64
		base, payout    int64
		split           bool
		commission, del int64
	}{
		{"900/CAP", loaded, 129900, 129900 - 12990 - 2712, true, 12990, 2712},
		{"900/COAT", loaded, 349000, 349000 - 34901 - 7288, true, 34901, 7288},
		{"901/SHIRT", other, 100000, 95000, false, 5000, 0},
	} {
		r := byNumber[want.number]
		if !r.Final || r.DocumentID == 0 || r.AccountID != want.account || !r.PayoutWorkedOut || r.Split != want.split ||
			r.PayoutBase == nil || *r.PayoutBase != want.base || r.Payout == nil || *r.Payout != want.payout {
			t.Fatalf("%s made final: %+v", want.number, r)
		}

		if r.Revenue == nil || (want.number == "900/CAP" && *r.Revenue != 129900) {
			t.Fatalf("%s lost its revenue: %+v", want.number, r)
		}

		var commission, del int64

		for _, c := range r.Charges {
			switch c.Group {
			case "commission":
				commission += c.Amount
			case "delivery":
				del += c.Amount
			}
		}

		if commission != want.commission || del != want.del ||
			!reflect.DeepEqual(r.Shown, []store.SaleAmount{{Kind: "delivery", Amount: 19900}}) {
			t.Fatalf("%s amounts: kept %+v, shown %+v", want.number, r.Charges, r.Shown)
		}
	}

	beyond := dayCharges(t, s, "2024-09-11", "2024-09-11")
	got := map[string]store.Charge{}
	for _, c := range beyond {
		got[c.Order+"|"+c.Kind] = c
	}

	for key, want := range map[string]struct {
		account   int64
		amount    int64
		unmatched string
	}{
		"904|Товары продавцов":                       {loaded, -50000, "no_account"},
		"904|Комиссия за товарную категорию":         {loaded, 2000, "no_account"},
		"902|Комиссия за отмену после подтверждения": {loaded, 1500, ""},
		"|Претензия": {loaded, 3000, ""},
	} {
		c, ok := got[key]
		if !ok || c.AccountID != want.account || c.Amount != want.amount || c.Unmatched != want.unmatched || c.Product != "" {
			t.Fatalf("the charge %s beyond the payouts: %+v in %+v", key, c, beyond)
		}
	}

	if len(beyond) != 4 {
		t.Fatalf("%d charges beyond the payouts, want 4: %+v", len(beyond), beyond)
	}

	docs := documents(t, s, loaded)
	if len(docs) != 1 || docs[0].Source != "file" || docs[0].Total != 5864015 || docs[0].Contract != "Д-1" || docs[0].Title != "001" ||
		docs[0].Issued != "2024-09-11" || len(documents(t, s, other)) != 0 {
		t.Fatalf("the loaded document: %+v, the other account's: %+v", docs, documents(t, s, other))
	}

	// A document read later in the same account recounts its own total and never the loaded one's.
	putMoney(t, s, loaded, sold.Add(11*24*time.Hour), store.MoneyRows{
		MoneyDocument: store.MoneyDocument{Number: "R-1", From: "2024-09-12", To: "2024-09-12"},
	})

	for _, d := range documents(t, s, loaded) {
		if d.Number == "Д-1 №001 от 2024-09-11" && d.Total != 5864015 {
			t.Fatalf("the loaded document's total was counted again: %+v", d)
		}
	}
}

func TestAReportLoadedAgainReplacesItselfWholeInWhicheverAccountItIsLoaded(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	first, second := megamarketAccount(t, s, "mm.file.3"), megamarketAccount(t, s, "mm.file.4")
	sold := time.Date(2024, 9, 2, 12, 0, 0, 0, moscow)

	putSales(t, s, first, sold, shipmentSale("900", "CAP", 129900, 1, sold), shipmentSale("900", "COAT", 349000, 1, sold))
	putSales(t, s, second, sold, shipmentSale("901", "SHIRT", 120000, 1, sold))

	putMoneyFile(t, s, first, sold.Add(10*24*time.Hour), aFinancialReport())
	putMoneyFile(t, s, second, sold.Add(11*24*time.Hour), aFinancialReport())

	if len(documents(t, s, first)) != 0 || len(documents(t, s, second)) != 1 {
		t.Fatalf("the report is kept %d and %d times, want once, in the account it was loaded into last",
			len(documents(t, s, first)), len(documents(t, s, second)))
	}

	// 904's goods and commission, 902's fine and the claim — once, all in the second account now (no account read 902 here).
	beyond := dayCharges(t, s, "2024-09-11", "2024-09-11")
	if len(beyond) != 4 || slices.ContainsFunc(beyond, func(c store.Charge) bool { return c.AccountID != second }) {
		t.Fatalf("the charges beyond the payouts after the second loading: %+v", beyond)
	}

	for _, r := range daySales(t, s, "2024-09-02", "2024-09-02") {
		var kept int64
		for _, c := range r.Charges {
			kept += c.Amount
		}

		if !r.Final || (r.Number == "901/SHIRT" && kept != 5000) {
			t.Fatalf("a record after the second loading: %+v", r)
		}
	}
}

func TestARemovedReportMakesItsSalesPreliminaryAgainAndTakesItsReturnsAndChargesWithIt(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	account := megamarketAccount(t, s, "mm.file.5")
	sold := time.Date(2024, 9, 2, 12, 0, 0, 0, moscow)

	putSales(t, s, account, sold, shipmentSale("900", "CAP", 129900, 1, sold), shipmentSale("900", "COAT", 349000, 2, sold))

	doc := aFinancialReport()
	doc.Sales = append(doc.Sales, store.MoneySale{ByOrder: true, Words: "Товары продавцов", Sale: store.Sale{
		Kind: "return", Order: "900", Currency: "RUB", Payout: ptr(20000),
	}})
	putMoneyFile(t, s, account, sold.Add(10*24*time.Hour), doc)

	returns := daySales(t, s, "2024-09-11", "2024-09-11")
	if len(returns) != 2 {
		t.Fatalf("the returns the report alone gives: %+v", returns)
	}

	for _, r := range returns {
		// 200 ₽ taken back, split 54,25 ₽ and 145,75 ₽ by the prices; each return takes back its sale's units and revenue.
		want := map[string]struct {
			units   int
			revenue int64
			payout  int64
		}{"CAP": {1, 129900, 5425}, "COAT": {2, 349000, 14575}}[r.Product]
		if r.Kind != "return" || !r.FromDocument || !r.Final || !r.DayOnly || r.Day != "2024-09-11" || r.Units != want.units ||
			*r.Revenue != want.revenue || *r.Payout != want.payout || !r.Split {
			t.Fatalf("a return the report gives: %+v", r)
		}
	}

	if !deleteMoneyFile(t, s, account, "Д-1 №001 от 2024-09-11") {
		t.Fatal("the report was not found to remove")
	}

	if deleteMoneyFile(t, s, account, "Д-1 №001 от 2024-09-11") {
		t.Fatal("a report removed twice was found the second time")
	}

	if left := daySales(t, s, "2024-09-11", "2024-09-11"); len(left) != 0 {
		t.Fatalf("the returns stayed after their report was removed: %+v", left)
	}

	if left := dayCharges(t, s, "2024-09-11", "2024-09-11"); len(left) != 0 {
		t.Fatalf("the charges stayed after their report was removed: %+v", left)
	}

	for _, r := range daySales(t, s, "2024-09-02", "2024-09-02") {
		if r.Final || r.DocumentID != 0 || r.Payout != nil || r.PayoutWorkedOut || r.PayoutBase != nil || r.Split || len(r.Charges) != 0 ||
			r.Revenue == nil || !reflect.DeepEqual(r.Shown, []store.SaleAmount{{Kind: "delivery", Amount: 19900}}) {
			t.Fatalf("a record after its report was removed: %+v", r)
		}
	}

	if len(documents(t, s, account)) != 0 {
		t.Fatalf("the removed report is still listed: %+v", documents(t, s, account))
	}
}

// fileDocument is a loaded report of one day with no rows of its own.
func fileDocument(number string) store.MoneyRows {
	return store.MoneyRows{
		MoneyDocument: store.MoneyDocument{Number: number, From: "2024-09-11", To: "2024-09-11", Contract: "Д-1", Title: number, Issued: "2024-09-11"},
	}
}

func TestMoneyThatNamesAProductGoesToThatProductsRecordAloneAndTheOrdersOtherRecordWaits(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	account := megamarketAccount(t, s, "mm.file.6")
	sold := time.Date(2024, 9, 2, 12, 0, 0, 0, moscow)

	putSales(t, s, account, sold, shipmentSale("900", "CAP", 129900, 1, sold), shipmentSale("900", "COAT", 349000, 1, sold))

	doc := fileDocument("002")
	doc.Sales = []store.MoneySale{{PayoutFrom: ptr(349000), Words: "Товары продавцов", Sale: store.Sale{
		Kind: "sale", Order: "900", Product: "COAT", Currency: "RUB",
		Charges: []store.SaleAmount{{Kind: "Комиссия за товарную категорию", Amount: 34900, Group: "commission"}},
	}}}
	putMoneyFile(t, s, account, sold.Add(10*24*time.Hour), doc)

	records := daySales(t, s, "2024-09-02", "2024-09-02")
	if len(records) != 2 {
		t.Fatalf("the order's records: %+v, want CAP and COAT", records)
	}

	for _, r := range records {
		switch r.Product {
		case "COAT":
			if !r.Final || r.Split || r.PayoutBase == nil || *r.PayoutBase != 349000 || r.Payout == nil || *r.Payout != 349000-34900 {
				t.Fatalf("the record the money names: %+v", r)
			}
		case "CAP":
			if r.Final || r.Payout != nil || r.PayoutBase != nil || len(r.Charges) != 0 {
				t.Fatalf("the order's other record took money that names another product: %+v", r)
			}
		}
	}
}

func TestAnOrdersRecordsWithoutAPriceShareItsMoneyByTheirUnitsAndAKopeckThatFallsToNoneWritesNoCharge(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	account := megamarketAccount(t, s, "mm.file.7")
	sold := time.Date(2024, 9, 2, 12, 0, 0, 0, moscow)

	unpriced := func(offer string, units int) store.Sale {
		r := shipmentSale("905", offer, 0, units, sold)
		r.Revenue, r.BuyerPrice = nil, nil

		return r
	}

	putSales(t, s, account, sold, unpriced("TEA", 2), unpriced("BAG", 1))

	doc := fileDocument("003")
	doc.Sales = []store.MoneySale{{ByOrder: true, PayoutFrom: ptr(30000), Words: "Товары продавцов", Sale: store.Sale{
		Kind: "sale", Order: "905", Currency: "RUB",
		Charges: []store.SaleAmount{{Kind: "Комиссия за товарную категорию", Amount: 1, Group: "commission"}},
	}}}
	putMoneyFile(t, s, account, sold.Add(10*24*time.Hour), doc)

	// 300 ₽ by the units 2 and 1: 200 ₽ and 100 ₽; the commission of 1 kopeck goes whole to the larger remainder, TEA's.
	want := map[string]struct {
		base, payout int64
		charges      int
	}{"TEA": {20000, 19999, 1}, "BAG": {10000, 10000, 0}}

	records := daySales(t, s, "2024-09-02", "2024-09-02")
	if len(records) != 2 {
		t.Fatalf("the order's records: %+v, want TEA and BAG", records)
	}

	for _, r := range records {
		w := want[r.Product]
		if !r.Final || !r.Split || r.PayoutBase == nil || *r.PayoutBase != w.base || r.Payout == nil || *r.Payout != w.payout ||
			len(r.Charges) != w.charges {
			t.Fatalf("%s of an order without prices: %+v, want the base %d, the payout %d and %d charges", r.Product, r, w.base, w.payout, w.charges)
		}
	}
}

func TestMoneyOfNoOrderAReturnNoRecordHoldsAndAChargeWithoutADayAreBeyondEveryPayoutOnTheReportsDay(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	account := megamarketAccount(t, s, "mm.file.8")
	at := time.Date(2024, 9, 12, 12, 0, 0, 0, moscow)

	doc := fileDocument("004")
	doc.Sales = []store.MoneySale{
		{PayoutFrom: ptr(7000), Words: "Компенсация", Sale: store.Sale{Kind: "sale", Currency: "RUB"}},
		{ByOrder: true, Words: "Товары продавцов", Sale: store.Sale{Kind: "return", Order: "906", Currency: "RUB", Payout: ptr(20000)}},
	}
	doc.Charges = []store.Charge{{Kind: "Претензия", Group: "deductions", Amount: 3000, Currency: "RUB"}}

	out := putMoneyFile(t, s, account, at, doc)
	if out.Orders != 1 || !slices.Equal(out.Unmatched, []string{"906"}) {
		t.Fatalf("the outcome: %+v, want the order 906, named as no account's", out)
	}

	if sales := daySales(t, s, "2024-09-11", "2024-09-11"); len(sales) != 0 {
		t.Fatalf("a record was made of money no record holds: %+v", sales)
	}

	got := map[string]store.Charge{}
	for _, c := range dayCharges(t, s, "2024-09-11", "2024-09-11") {
		got[c.Order+"|"+c.Kind] = c
	}

	for key, want := range map[string]struct {
		group     string
		amount    int64
		unmatched string
	}{
		"|Компенсация":         {store.GroupGoods, -7000, ""},
		"906|Товары продавцов": {store.GroupGoods, 20000, "no_account"},
		"|Претензия":           {"deductions", 3000, ""},
	} {
		c, ok := got[key]
		if !ok || c.AccountID != account || c.Group != want.group || c.Amount != want.amount || c.Unmatched != want.unmatched {
			t.Fatalf("the charge %s beyond the payouts: %+v in %+v", key, c, got)
		}
	}

	if len(got) != 3 {
		t.Fatalf("%d charges beyond the payouts, want 3: %+v", len(got), got)
	}
}

func TestAReportLoadedIntoAnAccountThatIsNotThereIsRefusedAndWritesNothing(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	account := megamarketAccount(t, s, "mm.file.9")

	err := s.Do(t.Context(), func(q *store.Queries) error {
		_, err := q.PutMoneyFile(t.Context(), account+1, fileDocument("005"), time.Date(2024, 9, 12, 12, 0, 0, 0, moscow), moscow)

		return err
	})
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("PutMoneyFile into an account that is not there: %v, want store.ErrNotFound", err)
	}

	if docs := documents(t, s, account+1); len(docs) != 0 {
		t.Fatalf("a document was written: %+v", docs)
	}
}
