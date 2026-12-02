package store_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/storekit"
)

// putSales writes records of an account in one transaction and gives how many were written.
func putSales(t *testing.T, s *store.Store, account int64, at time.Time, list ...store.Sale) int {
	t.Helper()

	var written int

	err := s.Do(t.Context(), func(q *store.Queries) error {
		var err error
		written, err = q.PutSales(t.Context(), account, list, at, moscow)

		return err
	})
	if err != nil {
		t.Fatalf("PutSales: %v", err)
	}

	return written
}

func aSale() store.Sale {
	return store.Sale{
		Number: "S1", Kind: "sale", Order: "77", Product: "11", Card: "100", Size: "M", Barcode: "4601", Article: "SHIRT", Units: 1,
		Revenue: ptr(150000), Payout: ptr(120000), Currency: "RUB", Status: "Продажа",
		Charges: []store.SaleAmount{{Kind: "Комиссия", Amount: 30000}}, Shown: []store.SaleAmount{{Kind: "Сумма возврата", Amount: 5}},
	}
}

func TestASaleIsWrittenOnceAndAgainOnlyWhenSomethingOfItChangedAndKeepsTheMomentItWasFirstRead(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	account := insertAccount(t, s, anAccount("sales.1.key")).ID
	// 23:30 in Moscow is the next day in UTC's eyes for nothing: the day is the installation's.
	late := time.Date(2026, 11, 17, 23, 30, 0, 0, moscow)

	first := aSale()
	written := []int{putSales(t, s, account, late, first), putSales(t, s, account, late.Add(time.Hour), first)}

	changed := first
	changed.Payout = ptr(119000)
	changed.Charges = []store.SaleAmount{{Kind: "Комиссия", Amount: 31000}}
	written = append(written, putSales(t, s, account, late.Add(2*time.Hour), changed))

	if !reflect.DeepEqual(written, []int{1, 0, 1}) {
		t.Fatalf("written %v, want the record, nothing for the same record, the changed one", written)
	}

	list, err := s.Read().SalesOfDays(t.Context(), "2026-11-17", "2026-11-17")
	if err != nil || len(list) != 1 {
		t.Fatalf("the day's records: %+v, %v", list, err)
	}

	got := list[0]
	if !got.At.Equal(late) || got.Day != "2026-11-17" || *got.Payout != 119000 || *got.Revenue != 150000 || got.Final ||
		!reflect.DeepEqual(got.Charges, changed.Charges) || !reflect.DeepEqual(got.Shown, first.Shown) || got.Order != "77" {
		t.Fatalf("the record kept %+v", got)
	}
}

func TestAnAmountNotGivenStaysEmptyAndAGivenMomentIsKept(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	account := insertAccount(t, s, anAccount("sales.2.key")).ID
	moment := time.Date(2026, 11, 10, 12, 0, 0, 0, moscow)

	sale := aSale()
	sale.At, sale.Revenue, sale.Payout, sale.Charges, sale.Shown = moment, nil, nil, nil, nil

	putSales(t, s, account, noon(), sale)

	list, err := s.Read().SalesOfOrder(t.Context(), account, "77")
	if err != nil || len(list) != 1 || list[0].Revenue != nil || list[0].Payout != nil || len(list[0].Charges) != 0 ||
		!list[0].At.Equal(moment) || list[0].Day != "2026-11-10" {
		t.Fatalf("the order's records: %+v, %v", list, err)
	}
}

func TestTheCountedRecordsOfDaysLeaveOutTestAndWaitingOnesAndTheListShowsThemAll(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	account := insertAccount(t, s, anAccount("sales.3.key")).ID

	real, test, waiting := aSale(), aSale(), aSale()
	test.Number, test.Test = "S2", true
	waiting.Number, waiting.Kind, waiting.Waiting = "R1", "return", true

	putSales(t, s, account, noon(), real, test, waiting)

	counted, err := s.Read().CountedSalesOfDays(t.Context(), "2026-11-17", "2026-11-17")
	all, errAll := s.Read().SalesOfDays(t.Context(), "2026-11-01", "2026-11-30")
	none, errNone := s.Read().SalesOfDays(t.Context(), "2026-11-18", "2026-11-30")

	if err != nil || errAll != nil || errNone != nil || len(counted) != 1 || counted[0].Number != "S1" || len(all) != 3 || len(none) != 0 {
		t.Fatalf("counted %+v, all %d, after the day %d: %v %v %v", counted, len(all), len(none), err, errAll, errNone)
	}

	if n, err := s.Read().CountSalesOfAccount(t.Context(), account); err != nil || n != 3 {
		t.Fatalf("the account holds %d records: %v", n, err)
	}
}

func TestACostPriceIsKeptPerKeyAndDayAndTheSamePriceAgainChangesNothing(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	price := store.CostPrice{KeyKind: "barcode", Key: "4601", StartsOn: "2026-11-01", Price: 30000, Source: "typed"}

	var written [3]int

	err := s.Do(ctx, func(q *store.Queries) error {
		var err error
		if written[0], err = q.PutCostPrice(ctx, price, noon()); err != nil {
			return err
		}

		if written[1], err = q.PutCostPrice(ctx, price, noon()); err != nil {
			return err
		}

		later := price
		later.StartsOn, later.Price, later.Source = "2026-11-15", 32000, "file"
		if written[2], err = q.PutCostPrice(ctx, later, noon()); err != nil {
			return err
		}

		_, err = q.PutCostPrice(ctx, store.CostPrice{KeyKind: "article", Key: "cap", StartsOn: "2026-11-01", Price: 100, Source: "typed"}, noon())

		return err
	})
	if err != nil || written != [3]int{1, 0, 1} {
		t.Fatalf("written %v, %v", written, err)
	}

	if err := s.Do(ctx, func(q *store.Queries) error { return q.DropCostPricesOfKey(ctx, "article", "cap") }); err != nil {
		t.Fatal(err)
	}

	list, err := s.Read().CostPrices(ctx)
	if err != nil || len(list) != 2 || list[0].Price != 30000 || list[1].StartsOn != "2026-11-15" || list[1].Source != "file" ||
		!list[1].ChangedAt.Equal(noon()) {
		t.Fatalf("the prices kept: %+v, %v", list, err)
	}
}

func TestTheDatabaseOfVersion0015KeepsItsLinesProductsStockAndNotificationsAndGainsTheSalesTables(t *testing.T) {
	t.Parallel()

	s := storekit.OpenAt(t, copyOfSnapshot(t, "0009.db"))
	ctx := t.Context()

	accounts, err := s.Read().Accounts(ctx)
	if err != nil || len(accounts) != 1 {
		t.Fatalf("accounts %+v, %v", accounts, err)
	}

	id := accounts[0].ID

	o, err := s.Read().OrderByNumber(ctx, id, "1")
	if err != nil || len(o.Lines) != 1 || o.Lines[0].Article != "snapshot" || o.Lines[0].BuyerPrice != nil ||
		o.Lines[0].SellerPrice != nil || o.Lines[0].Currency != "" {
		t.Fatalf("the order's line: %+v, %v", o.Lines, err)
	}

	products, err := s.Read().Products(ctx, id)
	stock, errStock := s.Read().PlaceStock(ctx, id, false, "1")
	unread, errUnread := s.Read().UnreadNotifications(ctx, id, 10)

	if err != nil || errStock != nil || errUnread != nil || len(products) != 1 || len(stock) != 1 || len(unread) != 1 ||
		len(unread[0].Sales) != 0 {
		t.Fatalf("products %+v, stock %+v, notifications %+v: %v %v %v", products, stock, unread, err, errStock, errUnread)
	}

	if n, err := s.Read().CountSalesOfAccount(ctx, id); err != nil || n != 0 {
		t.Fatalf("the sales table: %d, %v", n, err)
	}
}
