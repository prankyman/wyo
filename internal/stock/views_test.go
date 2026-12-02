package stock_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/stock"
	"github.com/prankyman/wyo/internal/store"
)

func n(v int64) *int64 { return &v }

var noon = time.Date(2026, 11, 29, 12, 0, 0, 0, time.FixedZone("MSK", 3*60*60))

func TestThePlacesAreTheSellersWarehousesAndTheMarketplacesOwnWithTheColumnsTheirNumbersGive(t *testing.T) {
	t.Parallel()

	in := stock.Data{
		Accounts: []store.Account{{ID: 1, Name: "Мой WB", Marketplace: "wb"}},
		Warehouses: map[int64][]store.Warehouse{
			1: {{Number: "10", Name: "Склад у дома"}, {Number: "11", Name: "Сам везу", SellerDelivers: true, GroupName: "Москва"}},
		},
		Own: []store.OwnWarehouse{{AccountID: 1, Number: "507", Name: "Коледино"}},
		Stock: []store.StockRow{
			{AccountID: 1, Warehouse: "10", Product: "a", Available: n(3)},
			{AccountID: 1, Warehouse: "10", Product: "b", Available: n(2)},
			{AccountID: 1, Own: true, Warehouse: "507", Product: "a", Available: n(5), ToBuyers: n(1)},
			{AccountID: 1, Own: true, Warehouse: "900", Product: "b", Total: n(4)},
		},
		Reads: []store.StockRead{{AccountID: 1, Warehouse: "10", ReadAt: noon}, {AccountID: 1, Own: true, Warehouse: "507", ReadAt: noon}},
	}

	got := stock.Places(in)
	want := []stock.Place{
		{
			ID: "1.o.507", AccountID: 1, AccountName: "Мой WB", Marketplace: "wb", Own: true, Warehouse: "507", WarehouseName: "Коледино",
			Columns: []string{"available", "toBuyers"}, Products: 1, Available: n(5), ReadAt: noon,
		},
		{
			ID: "1.o.900", AccountID: 1, AccountName: "Мой WB", Marketplace: "wb", Own: true, Warehouse: "900", WarehouseName: "900",
			Columns: []string{"total"}, Products: 1,
		},
		{
			ID: "1.s.10", AccountID: 1, AccountName: "Мой WB", Marketplace: "wb", Warehouse: "10", WarehouseName: "Склад у дома",
			Columns: []string{"available"}, Products: 2, Available: n(5), ReadAt: noon,
		},
		{
			ID: "1.s.11", AccountID: 1, AccountName: "Мой WB", Marketplace: "wb", Warehouse: "11", WarehouseName: "Сам везу",
			SellerDelivers: true, GroupName: "Москва", Columns: []string{},
		},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("places\n%+v\nwant\n%+v", got, want)
	}
}

func TestAPlacesRowsAndTheMatchedProductsAreFoundByArticleNameOrBarcode(t *testing.T) {
	t.Parallel()

	in := stock.Data{
		Accounts:   []store.Account{{ID: 1, Name: "WB", Marketplace: "wb"}, {ID: 2, Name: "Ozon", Marketplace: "ozon"}},
		Warehouses: map[int64][]store.Warehouse{1: {{Number: "10", Name: "Дом"}}, 2: {{Number: "20", Name: "Ozon склад"}}},
		Products: []store.Product{
			{AccountID: 1, Number: "a", Article: "SHIRT-M", Name: "Рубашка", Barcodes: []string{"4601"}},
			{AccountID: 1, Number: "b", Article: "CAP", Name: "Кепка", Barcodes: []string{"4700"}},
			{AccountID: 2, Number: "z", Article: "shirt-m", Name: "Рубашка мужская", Barcodes: []string{"4601"}},
		},
		Stock: []store.StockRow{
			{AccountID: 1, Warehouse: "10", Product: "a", Available: n(3)},
			{AccountID: 1, Warehouse: "10", Product: "b", Available: n(1)},
			{AccountID: 2, Warehouse: "20", Product: "z", Available: n(4), Other: map[string]int64{"DEFECT": 1}},
		},
	}

	rows, ok := stock.PlaceRows(in, "1.s.10", "4700")
	if !ok || len(rows) != 1 || rows[0].Product.Number != "b" || !reflect.DeepEqual(rows[0].Numbers.Available, n(1)) {
		t.Fatalf("the rows of 1.s.10 found by a barcode: %+v, %v", rows, ok)
	}

	if _, ok := stock.PlaceRows(in, "9.s.10", ""); ok {
		t.Fatal("a place that does not exist is found")
	}

	matched := stock.Products(in, "рубашка")
	if len(matched) != 1 || len(matched[0].Products) != 2 || len(matched[0].Places) != 2 || !reflect.DeepEqual(matched[0].Available, n(7)) ||
		matched[0].Places[1].Numbers.Other["DEFECT"] != 1 {
		t.Fatalf("the shirt across two marketplaces with 7 available in two places: %+v", matched)
	}
}

func TestTheStockOfAGroupOfWarehousesIsCountedOnceInAProductsUnitsAvailableEverywhere(t *testing.T) {
	t.Parallel()

	in := stock.Data{
		Accounts: []store.Account{{ID: 1, Name: "Маркет", Marketplace: "ym"}},
		Warehouses: map[int64][]store.Warehouse{1: {
			{Number: "1", Name: "Север", Group: "77", GroupName: "Москва"},
			{Number: "2", Name: "Юг", Group: "77", GroupName: "Москва"},
			{Number: "3", Name: "Отдельный"},
		}},
		Products: []store.Product{{AccountID: 1, Number: "a", Article: "SHIRT", Barcodes: []string{"4601"}}},
		Stock: []store.StockRow{
			{AccountID: 1, Warehouse: "1", Product: "a", Available: n(6)},
			{AccountID: 1, Warehouse: "2", Product: "a", Available: n(6)},
			{AccountID: 1, Warehouse: "3", Product: "a", Available: n(4)},
		},
	}

	matched := stock.Products(in, "")
	if len(matched) != 1 || len(matched[0].Places) != 3 || !reflect.DeepEqual(matched[0].Available, n(10)) {
		t.Fatalf("the group's one stock of 6 counted once beside the 4 of the other warehouse, every place listed: %+v", matched)
	}
}
