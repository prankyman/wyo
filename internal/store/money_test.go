package store_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/storekit"
)

// putMoney writes one money document of an account in one transaction.
func putMoney(t *testing.T, s *store.Store, account int64, at time.Time, doc store.MoneyRows) {
	t.Helper()

	err := s.Do(t.Context(), func(q *store.Queries) error {
		return q.PutMoneyDocument(t.Context(), account, doc, at, moscow)
	})
	if err != nil {
		t.Fatalf("PutMoneyDocument: %v", err)
	}
}

func daySales(t *testing.T, s *store.Store, from, to string) []store.Sale {
	t.Helper()

	list, err := s.Read().SalesOfDays(t.Context(), from, to)
	if err != nil {
		t.Fatalf("SalesOfDays: %v", err)
	}

	return list
}

func dayCharges(t *testing.T, s *store.Store, from, to string) []store.Charge {
	t.Helper()

	list, err := s.Read().ChargesOfDays(t.Context(), from, to)
	if err != nil {
		t.Fatalf("ChargesOfDays: %v", err)
	}

	return list
}

func documents(t *testing.T, s *store.Store, account int64) []store.MoneyDocument {
	t.Helper()

	list, err := s.Read().MoneyDocumentsOfAccount(t.Context(), account)
	if err != nil {
		t.Fatalf("MoneyDocumentsOfAccount: %v", err)
	}

	return list
}

// aWeeklyReport is a document that names the order and not the record: the sale's final money, a delivery charge of its
// product and a fine without a product.
func aWeeklyReport() store.MoneyRows {
	control := int64(100000)

	return store.MoneyRows{
		MoneyDocument: store.MoneyDocument{Number: "501", From: "2026-11-16", To: "2026-11-22", Version: "v1", Control: &control},
		Sales: []store.MoneySale{{ByOrder: true, Sale: store.Sale{
			Number: "srid/77", Kind: "sale", Order: "77", Card: "100", Size: "M", Barcode: "4601", Article: "SHIRT", Units: 1,
			Revenue: ptr(150000), Payout: ptr(118000), Currency: "RUB",
			Charges: []store.SaleAmount{{Kind: "vw", Amount: 32000, Group: "commission"}},
			Shown:   []store.SaleAmount{{Kind: "ppvzSalesCommission", Amount: 31000}},
		}}},
		Charges: []store.Charge{
			{Kind: "deliveryService", Group: "delivery", Amount: 9000, Day: "2026-11-18", Order: "77", Card: "100", Barcode: "4601", Currency: "RUB"},
			{Kind: "penalty", Group: "fines", Amount: 1000, Day: "2026-11-20", Currency: "RUB"},
		},
	}
}

func TestAFinalAmountReplacesThePreliminaryOneAndTheQuickReadingNeverUndoesIt(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	account := insertAccount(t, s, anAccount("money.1.key")).ID
	sold := time.Date(2026, 11, 17, 12, 0, 0, 0, moscow)

	quick := aSale()
	quick.At = sold
	putSales(t, s, account, sold, quick)

	putMoney(t, s, account, sold.Add(7*24*time.Hour), aWeeklyReport())

	list := daySales(t, s, "2026-11-17", "2026-11-17")
	if len(list) != 1 {
		t.Fatalf("the day's records: %+v", list)
	}

	got := list[0]
	if !got.Final || got.Number != "S1" || *got.Payout != 118000 || *got.Revenue != 150000 || got.DocumentID == 0 ||
		!reflect.DeepEqual(got.Charges, []store.SaleAmount{{Kind: "vw", Amount: 32000, Group: "commission"}}) ||
		!reflect.DeepEqual(got.Shown, []store.SaleAmount{{Kind: "ppvzSalesCommission", Amount: 31000}}) {
		t.Fatalf("the record made final: %+v", got)
	}

	// The quick reading reads the record again with its quick amounts and a new status: only the status changes.
	again := quick
	again.Status = "Продажа подтверждена"
	if n := putSales(t, s, account, sold.Add(8*24*time.Hour), again); n != 1 {
		t.Fatalf("the reading wrote %d records, want the status", n)
	}

	got = daySales(t, s, "2026-11-17", "2026-11-17")[0]
	if !got.Final || *got.Payout != 118000 || got.Status != "Продажа подтверждена" || len(got.Charges) != 1 || got.Charges[0].Kind != "vw" {
		t.Fatalf("the quick reading undid the final amounts: %+v", got)
	}

	if n := putSales(t, s, account, sold.Add(9*24*time.Hour), again); n != 0 {
		t.Fatalf("the same reading of a final record wrote %d records", n)
	}
}

func TestADocumentReadTwiceIsCountedOnceAndItsTotalIsItsPayoutsLessItsCharges(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	account := insertAccount(t, s, anAccount("money.2.key")).ID
	at := time.Date(2026, 11, 24, 12, 0, 0, 0, moscow)

	putMoney(t, s, account, at, aWeeklyReport())

	corrected := aWeeklyReport()
	corrected.Version = "v2"
	corrected.Charges = append(corrected.Charges, store.Charge{
		Kind: "paidStorage", Group: "storage", Amount: 500, Day: "2026-11-21", Card: "100", Barcode: "4601", Currency: "RUB",
	})
	putMoney(t, s, account, at.Add(time.Hour), corrected)

	docs := documents(t, s, account)
	if len(docs) != 1 || docs[0].Version != "v2" || docs[0].Total != 118000-9000-1000-500 || *docs[0].Control != 100000 {
		t.Fatalf("the document: %+v", docs)
	}

	charges := dayCharges(t, s, "2026-11-16", "2026-11-22")
	kinds := []string{}

	for _, c := range charges {
		kinds = append(kinds, c.Kind)
	}

	if !reflect.DeepEqual(kinds, []string{"deliveryService", "penalty", "paidStorage"}) {
		t.Fatalf("the charges beyond the payouts: %v", kinds)
	}

	// The sale the quick reading never saw is written from the document alone, final, on the document's last day.
	list := daySales(t, s, "2026-11-16", "2026-11-22")
	if len(list) != 1 || !list[0].Final || list[0].Number != "srid/77" || list[0].Day != "2026-11-22" || len(list[0].Charges) != 1 {
		t.Fatalf("the records: %+v", list)
	}
}

func TestARecordADocumentWroteFirstTakesTheQuickReadingsNumber(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	account := insertAccount(t, s, anAccount("money.3.key")).ID
	at := time.Date(2026, 11, 24, 12, 0, 0, 0, moscow)

	putMoney(t, s, account, at, aWeeklyReport())

	quick := aSale()
	quick.At = time.Date(2026, 11, 17, 12, 0, 0, 0, moscow)
	if n := putSales(t, s, account, at.Add(time.Hour), quick); n != 1 {
		t.Fatalf("the reading wrote %d records", n)
	}

	list := daySales(t, s, "2026-11-01", "2026-11-30")
	if len(list) != 1 || list[0].Number != "S1" || !list[0].Final || *list[0].Payout != 118000 || list[0].Day != "2026-11-22" {
		t.Fatalf("the records: %+v", list)
	}
}

func TestARowOfAnUndocumentedKindIsListedAndCountedNowhereAndGoesWithItsDocument(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	account := insertAccount(t, s, anAccount("money.4.key")).ID
	at := time.Date(2026, 11, 24, 12, 0, 0, 0, moscow)

	doc := aWeeklyReport()
	doc.Sales = append(doc.Sales, store.MoneySale{Sale: store.Sale{
		Number: "report/501/9", Kind: "sale", RowKind: "Возврат", Order: "78", Card: "100", Units: 1, Payout: ptr(-50000), Currency: "RUB",
	}})
	putMoney(t, s, account, at, doc)

	counted, err := s.Read().CountedSalesOfDays(t.Context(), "2026-11-01", "2026-11-30")
	if err != nil || len(counted) != 1 || counted[0].RowKind != "" {
		t.Fatalf("the counted records: %+v, %v", counted, err)
	}

	list := daySales(t, s, "2026-11-01", "2026-11-30")
	if len(list) != 2 {
		t.Fatalf("the listed records: %+v", list)
	}

	if docs := documents(t, s, account); docs[0].Total != 118000-9000-1000 {
		t.Fatalf("the listed row counted in the document's total: %+v", docs)
	}

	// Read again without the row: the row goes.
	putMoney(t, s, account, at.Add(time.Hour), aWeeklyReport())

	if list := daySales(t, s, "2026-11-01", "2026-11-30"); len(list) != 1 || list[0].RowKind != "" {
		t.Fatalf("the row stayed: %+v", list)
	}
}

func TestAChargeOfAWorkedOutPayoutIsInsideItAndASpanOfDaysReplacesTheOlderSpansCharges(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	account := insertAccount(t, s, anAccount("money.5.key")).ID
	at := time.Date(2026, 11, 24, 12, 0, 0, 0, moscow)

	quick := store.Sale{
		Number: "90/SKU", Kind: "sale", Order: "90", Product: "SKU", Article: "SKU", Units: 2, Revenue: ptr(200000), PayoutWorkedOut: true,
		Payout: ptr(180000), At: time.Date(2026, 11, 10, 12, 0, 0, 0, moscow), Currency: "RUB",
		Charges: []store.SaleAmount{{Kind: "FEE", Amount: 20000, Group: "commission"}},
	}
	putSales(t, s, account, at, quick)

	span := func(from, to string, charges ...store.Charge) store.MoneyRows {
		return store.MoneyRows{
			ByDays:        true,
			MoneyDocument: store.MoneyDocument{Number: from + ".." + to, From: from, To: to},
			Sales: []store.MoneySale{{Sale: store.Sale{
				Number: "90/SKU", Kind: "sale", Order: "90", Product: "SKU", Article: "SKU", Units: 2, Revenue: ptr(200000),
				PayoutWorkedOut: true, Currency: "RUB",
			}}},
			Charges: charges,
		}
	}
	placement := store.Charge{Kind: "placement", Group: "commission", Amount: 15000, Day: "2026-11-10", Order: "90", Product: "SKU", Article: "SKU", Currency: "RUB"}
	delivery := store.Charge{Kind: "delivery", Group: "delivery", Amount: 7000, Day: "2026-11-12", Order: "90", Product: "SKU", Article: "SKU", Currency: "RUB"}
	subscription := store.Charge{Kind: "business_subscription", Group: "other", Amount: 99000, Day: "2026-11-12", Currency: "RUB"}

	putMoney(t, s, account, at, span("2026-11-01", "2026-11-15", placement, delivery, subscription))

	got := daySales(t, s, "2026-11-10", "2026-11-10")[0]
	if !got.Final || got.Payout == nil || *got.Payout != 200000-15000-7000 || len(got.Charges) != 2 {
		t.Fatalf("the worked-out payout: %+v", got)
	}

	if c := dayCharges(t, s, "2026-11-01", "2026-11-30"); len(c) != 1 || c[0].Kind != "business_subscription" {
		t.Fatalf("the charges beyond the payouts: %+v", c)
	}

	// A newer span covers 2026-11-12 again, with a corrected delivery: the older span's charges of its days give way, and the
	// placement of 2026-11-10, outside the newer span, still counts inside the payout.
	corrected := delivery
	corrected.Amount = 8000
	putMoney(t, s, account, at.Add(24*time.Hour), span("2026-11-11", "2026-11-20", corrected, subscription))

	got = daySales(t, s, "2026-11-10", "2026-11-10")[0]
	if *got.Payout != 200000-15000-8000 || len(got.Charges) != 2 {
		t.Fatalf("the worked-out payout after the newer span: %+v", got)
	}

	if c := dayCharges(t, s, "2026-11-01", "2026-11-30"); len(c) != 1 || c[0].Amount != 99000 {
		t.Fatalf("the subscription counted twice: %+v", c)
	}

	// A span wholly inside the newest one goes.
	putMoney(t, s, account, at.Add(48*time.Hour), span("2026-11-01", "2026-11-30", placement, corrected, subscription))

	if docs := documents(t, s, account); len(docs) != 1 || docs[0].Number != "2026-11-01..2026-11-30" {
		t.Fatalf("the documents: %+v", docs)
	}
}

func TestControlTotalsAndMarketplaceNamesAreKeptAndReplaced(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	account := insertAccount(t, s, anAccount("money.6.key")).ID
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, moscow)

	err := s.Do(t.Context(), func(q *store.Queries) error {
		for _, c := range []int64{100, 250} {
			if err := q.PutMoneyControl(t.Context(), store.MoneyControl{AccountID: account, From: "2026-11-01", To: "2026-11-30", Control: c, ReadAt: at}); err != nil {
				return err
			}
		}

		return q.PutMarketplaceNames(t.Context(), account, []store.MarketplaceName{{Number: "42", Name: "Логистика", Description: "Доставка"}}, at)
	})
	if err != nil {
		t.Fatalf("write: %v", err)
	}

	controls, err := s.Read().MoneyControlsOfDays(t.Context(), "2026-11-15", "2026-12-15")
	names, errNames := s.Read().MarketplaceNames(t.Context())

	if err != nil || errNames != nil || len(controls) != 1 || controls[0].Control != 250 || len(names) != 1 || names[0].Name != "Логистика" {
		t.Fatalf("controls %+v, names %+v: %v %v", controls, names, err, errNames)
	}

	putMoney(t, s, account, at, store.MoneyRows{
		MoneyDocument: store.MoneyDocument{Number: "2026-11-02", From: "2026-11-02", To: "2026-11-02"},
		Charges:       []store.Charge{{Kind: "42", Group: "other", Amount: 300, Day: "2026-11-02", Currency: "RUB"}},
	})

	total, count, err := s.Read().SumOfDocuments(t.Context(), account, "2026-11-01", "2026-11-30")
	if err != nil || total != -300 || count != 1 {
		t.Fatalf("the documents' sum %d of %d: %v", total, count, err)
	}

	doc, found, err := s.Read().MoneyDocumentByNumber(t.Context(), account, "2026-11-02")
	_, missing, errMissing := s.Read().MoneyDocumentByNumber(t.Context(), account, "2026-11-03")

	if err != nil || errMissing != nil || !found || missing || doc.Total != -300 {
		t.Fatalf("by number: %+v %v %v: %v %v", doc, found, missing, err, errMissing)
	}

	if list, err := s.Read().MoneyDocumentsOfDays(t.Context(), "2026-11-02", "2026-11-02"); err != nil || len(list) != 1 {
		t.Fatalf("the documents of the day: %+v, %v", list, err)
	}
}

func TestTheDatabaseOfVersion0016KeepsItsSalesAndCostPricesAndGainsTheMoneyTables(t *testing.T) {
	t.Parallel()

	s := storekit.OpenAt(t, copyOfSnapshot(t, "0010.db"))
	ctx := t.Context()

	accounts, err := s.Read().Accounts(ctx)
	if err != nil || len(accounts) != 1 {
		t.Fatalf("accounts %+v, %v", accounts, err)
	}

	list := daySales(t, s, "2026-11-17", "2026-11-17")
	if len(list) != 1 || list[0].Final || list[0].DocumentID != 0 || list[0].RowKind != "" || *list[0].Payout != 85000 ||
		!reflect.DeepEqual(list[0].Charges, []store.SaleAmount{{Kind: "snapshot", Amount: 15000}}) {
		t.Fatalf("the sale: %+v", list)
	}

	prices, err := s.Read().CostPrices(ctx)
	if err != nil || len(prices) != 1 || prices[0].Price != 50000 {
		t.Fatalf("the cost prices: %+v, %v", prices, err)
	}

	if docs := documents(t, s, accounts[0].ID); len(docs) != 0 {
		t.Fatalf("the money documents: %+v", docs)
	}
}

// Every reading of the money documents answers the database's error rather than an empty answer: a page then says it could not
// read them, never that there are none.
func TestEveryReadingOfTheMoneyAnswersTheErrorOfAClosedDatabase(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	ctx, q := t.Context(), s.Read()

	readings := map[string]func() error{
		"MoneyDocumentByNumber":   func() error { _, _, err := q.MoneyDocumentByNumber(ctx, 1, "501"); return err },
		"MoneyDocumentsOfDays":    func() error { _, err := q.MoneyDocumentsOfDays(ctx, "2026-11-01", "2026-11-30"); return err },
		"MoneyDocumentsOfAccount": func() error { _, err := q.MoneyDocumentsOfAccount(ctx, 1); return err },
		"ChargesOfDays":           func() error { _, err := q.ChargesOfDays(ctx, "2026-11-01", "2026-11-30"); return err },
		"MoneyControlsOfDays":     func() error { _, err := q.MoneyControlsOfDays(ctx, "2026-11-01", "2026-11-30"); return err },
		"SumOfDocuments":          func() error { _, _, err := q.SumOfDocuments(ctx, 1, "2026-11-01", "2026-11-30"); return err },
		"MarketplaceNames":        func() error { _, err := q.MarketplaceNames(ctx); return err },
	}

	for name, read := range readings {
		if read() == nil {
			t.Errorf("%s on a closed database answered no error", name)
		}
	}
}
