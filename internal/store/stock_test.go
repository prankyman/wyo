package store_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/storekit"
)

func ptr(n int64) *int64 { return &n }

func TestACatalogueReadingWritesOnlyChangedProductsAndAWholeOneDropsTheProductsItDidNotName(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	account := insertAccount(t, s, anAccount("stock.1.key")).ID
	shirt := store.Product{Number: "11", Card: "100", Article: "SHIRT", Name: "Рубашка", Size: "M", Barcodes: []string{"4601", "4602"}}
	cap := store.Product{Number: "12", Card: "101", Article: "CAP", Name: "Кепка"}

	var written [3]int

	err := s.Do(ctx, func(q *store.Queries) error {
		var err error
		if written[0], err = q.PutProducts(ctx, account, []store.Product{shirt, cap}, noon()); err != nil {
			return err
		}

		if written[1], err = q.PutProducts(ctx, account, []store.Product{shirt, cap}, noon().Add(time.Hour)); err != nil {
			return err
		}

		renamed := cap
		renamed.Name = "Кепка летняя"
		if written[2], err = q.PutProducts(ctx, account, []store.Product{renamed}, noon().Add(2*time.Hour)); err != nil {
			return err
		}

		if err := q.ReplacePlaceStock(ctx, account, false, "W1", []store.StockRow{{Product: "11", Available: ptr(3)}}, noon()); err != nil {
			return err
		}

		return q.DropProductsNotNamed(ctx, account, []string{"12"})
	})
	if err != nil || written != [3]int{2, 0, 1} {
		t.Fatalf("written %v, want two new, none unchanged, one renamed: %v", written, err)
	}

	list, err := s.Read().Products(ctx, account)
	stock, _ := s.Read().PlaceStock(ctx, account, false, "W1")
	if err != nil || len(list) != 1 || list[0].Name != "Кепка летняя" || list[0].Card != "101" || len(stock) != 0 {
		t.Fatalf("after the whole reading named only the cap: %+v, its stock %+v, %v", list, stock, err)
	}
}

func TestAPlacesStockIsWrittenOnlyWhereItChangedAProductLeftOutLosesItsRowAndTheReadingIsRecorded(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	account := insertAccount(t, s, anAccount("stock.2.key")).ID
	first := []store.StockRow{
		{Product: "11", Available: ptr(5), Reserved: ptr(1), Total: ptr(6)},
		{Product: "12", Total: ptr(2), Other: map[string]int64{"QUARANTINE": 1}},
	}

	err := s.Do(ctx, func(q *store.Queries) error {
		if err := q.ReplacePlaceStock(ctx, account, true, "507", first, noon()); err != nil {
			return err
		}

		return q.ReplacePlaceStock(ctx, account, true, "507", first[1:], noon().Add(30*time.Minute))
	})
	if err != nil {
		t.Fatalf("ReplacePlaceStock: %v", err)
	}

	rows, err := s.Read().PlaceStock(ctx, account, true, "507")
	want := []store.StockRow{{
		AccountID: account, Own: true, Warehouse: "507", Product: "12", Total: ptr(2), Other: map[string]int64{"QUARANTINE": 1},
		ReadAt: noon().UTC(),
	}}
	if err != nil || !reflect.DeepEqual(rows, want) {
		t.Fatalf("rows %+v, want only the product still named, unchanged since its first reading (%+v): %v", rows, want, err)
	}

	reads, err := s.Read().StockReads(ctx)
	if err != nil || len(reads) != 1 || !reads[0].Own || reads[0].Warehouse != "507" || !reads[0].ReadAt.Equal(noon().Add(30*time.Minute)) {
		t.Fatalf("the reading's record %+v, want the second reading's time: %v", reads, err)
	}
}

func TestAnEmptyLineIsNamedFromTheCatalogueByItsCardAndANamedLineKeepsItsName(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	account := insertAccount(t, s, anAccount("stock.3.key")).ID
	unnamed := anOrder(account, "200", "fbs", noon())
	unnamed.Lines = []store.OrderLine{{ProductID: "100", Quantity: 1}, {ProductID: "999", Quantity: 1}}
	named := anOrder(account, "201", "fbs", noon())
	named.Lines = []store.OrderLine{{ProductID: "100", Name: "Своё имя", Quantity: 1}}
	insertOrder(t, s, unnamed)
	insertOrder(t, s, named)

	var n int64

	err := s.Do(ctx, func(q *store.Queries) error {
		if _, err := q.PutProducts(ctx, account, []store.Product{{Number: "11", Card: "100", Name: "Рубашка"}}, noon()); err != nil {
			return err
		}

		var err error
		n, err = q.NameLinesFromCatalogue(ctx, account)

		return err
	})
	if err != nil || n != 1 {
		t.Fatalf("named %d lines, want exactly the one empty line of a known card: %v", n, err)
	}

	orders, err := s.Read().OrdersOfNumbers(ctx, account, []string{"200", "201"})
	if err != nil || orders["200"].Lines[0].Name != "Рубашка" || orders["200"].Lines[1].Name != "" || orders["201"].Lines[0].Name != "Своё имя" {
		t.Fatalf("orders %+v: %v", orders, err)
	}
}

func TestTheMarketplacesOwnWarehousesKeepTheirNamesAndAWarehouseKeepsItsGroup(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	account := insertAccount(t, s, anAccount("stock.4.key")).ID

	err := s.Do(ctx, func(q *store.Queries) error {
		if err := q.PutOwnWarehouses(ctx, account, []store.OwnWarehouse{{Number: "507", Name: "Коледино"}}, noon()); err != nil {
			return err
		}

		return q.ReplaceWarehouses(ctx, account, []store.Warehouse{{Number: "1", Name: "Склад", Group: "77", GroupName: "Москва", Shop: "5"}}, noon())
	})
	if err != nil {
		t.Fatalf("write: %v", err)
	}

	own, err := s.Read().OwnWarehouses(ctx)
	seller, _ := s.Read().Warehouses(ctx, account)
	if err != nil || len(own) != 1 || own[0].Name != "Коледино" || own[0].AccountID != account ||
		len(seller) != 1 || seller[0].Group != "77" || seller[0].GroupName != "Москва" || seller[0].Shop != "5" {
		t.Fatalf("own %+v, seller %+v: %v", own, seller, err)
	}
}

func TestALineWrittenAfterTheCatalogueWasReadIsNamedAtOnce(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	account := insertAccount(t, s, anAccount("stock.5.key")).ID

	err := s.Do(ctx, func(q *store.Queries) error {
		_, err := q.PutProducts(ctx, account, []store.Product{{Number: "11", Card: "100", Name: "Рубашка"}}, noon())

		return err
	})
	if err != nil {
		t.Fatalf("PutProducts: %v", err)
	}

	later := anOrder(account, "300", "fbs", noon())
	later.Lines = []store.OrderLine{{ProductID: "100", Quantity: 1}}
	insertOrder(t, s, later)

	orders, err := s.Read().OrdersOfNumbers(ctx, account, []string{"300"})
	if err != nil || orders["300"].Lines[0].Name != "Рубашка" {
		t.Fatalf("the line of a card the catalogue holds is named when it is written: %+v, %v", orders["300"].Lines, err)
	}
}

// TestTheUnitsOnTheWayOfAPlaceAreKeptWithItsStockAndAChangeOfThemAloneIsWritten: a marketplace that gives the units on their way
// to its own warehouse as numbers of its stock (Plan 14) has them kept in the place's row, NULL where it does not give them, and a
// reading in which only they changed writes the row.
func TestTheUnitsOnTheWayOfAPlaceAreKeptWithItsStockAndAChangeOfThemAloneIsWritten(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	account := insertAccount(t, s, anAccount("stock.4.key")).ID
	first := []store.StockRow{{Product: "11", Total: ptr(4), OnTheWay: ptr(50), Planned: ptr(20)}, {Product: "12", Total: ptr(1)}}
	second := []store.StockRow{{Product: "11", Total: ptr(4), OnTheWay: ptr(30), Planned: ptr(20)}, {Product: "12", Total: ptr(1)}}

	err := s.Do(ctx, func(q *store.Queries) error {
		if err := q.ReplacePlaceStock(ctx, account, true, "15431806189000", first, noon()); err != nil {
			return err
		}

		return q.ReplacePlaceStock(ctx, account, true, "15431806189000", second, noon().Add(30*time.Minute))
	})
	if err != nil {
		t.Fatalf("ReplacePlaceStock: %v", err)
	}

	rows, err := s.Read().PlaceStock(ctx, account, true, "15431806189000")
	want := []store.StockRow{
		{
			AccountID: account, Own: true, Warehouse: "15431806189000", Product: "11", Total: ptr(4), OnTheWay: ptr(30), Planned: ptr(20),
			ReadAt: noon().Add(30 * time.Minute).UTC(),
		},
		{AccountID: account, Own: true, Warehouse: "15431806189000", Product: "12", Total: ptr(1), ReadAt: noon().UTC()},
	}
	if err != nil || !reflect.DeepEqual(rows, want) {
		t.Fatalf("rows %+v, want 30 on the way written at the second reading and the other row as first read (%+v): %v", rows, want, err)
	}
}
