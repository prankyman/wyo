package yandex_test

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"testing"

	"github.com/prankyman/wyo/internal/marketplace"
)

// kinds are numbers by the kind Яндекс Маркет names them, as the fake keeps them.
type kinds map[string]int64

func (r *rig) setStock(t *testing.T, key marketplace.Key, warehouse int, offer string, k kinds) {
	t.Helper()

	r.control(t, key, "/__control/stock", map[string]any{"warehouse_id": warehouse, "offer_id": offer, "stocks": k})
}

func (r *rig) setOwnStock(t *testing.T, key marketplace.Key, shop, warehouse int, name, offer string, k kinds) {
	t.Helper()

	r.control(t, key, "/__control/stock/own", map[string]any{
		"campaign_id": shop, "warehouse_id": warehouse, "warehouse_name": name, "offer_id": offer, "stocks": k,
	})
}

func n(v int64) *int64 { return &v }

func rowFor(rows []marketplace.StockRow, product string) (marketplace.StockRow, int) {
	var (
		found marketplace.StockRow
		count int
	)

	for _, row := range rows {
		if row.Product == product {
			found = row
			count++
		}
	}

	return found, count
}

func TestTheStockOfAWarehouseGivesEachKindUnderItsNameAndLeavesOutWhatIsNotAnswered(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		set  kinds
		want marketplace.Amounts
	}{
		{
			name: "every kind of the list",
			set:  kinds{"AVAILABLE": 5, "FREEZE": 2, "FIT": 7, "QUARANTINE": 1, "DEFECT": 3, "EXPIRED": 4, "UTILIZATION": 6},
			want: marketplace.Amounts{
				Available: n(5), Reserved: n(2), Total: n(7), Other: map[string]int64{"QUARANTINE": 1, "DEFECT": 3, "EXPIRED": 4, "UTILIZATION": 6},
			},
		},
		{name: "only the available", set: kinds{"AVAILABLE": 0}, want: marketplace.Amounts{Available: n(0)}},
		{name: "a kind that is no number of wyo's", set: kinds{"QUARANTINE": 9}, want: marketplace.Amounts{Other: map[string]int64{"QUARANTINE": 9}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newRig(t)
			key := r.key(t, offers(2))
			r.setStock(t, key, whFBS, "P-001", tc.set)

			products, _ := r.adapter.Products(t.Context(), r.conn(t, key), "")
			rows, err := r.adapter.SellerStock(t.Context(), r.conn(t, key), marketplace.Warehouse{Number: strconv.Itoa(whFBS)}, products.Products)

			row, count := rowFor(rows, "P-001")
			if err != nil || count != 1 || len(rows) != 1 || row.Warehouse != strconv.Itoa(whFBS) || !reflect.DeepEqual(row.Amounts, tc.want) {
				t.Fatalf("SellerStock = %+v, %v; want the one row of P-001 with %+v and none for the product without a record", rows, err, tc.want)
			}
		})
	}
}

func TestTheStockOfAWarehouseIsReadPageByPage(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, offers(230))

	for i := 1; i <= 230; i++ {
		r.setStock(t, key, whFBS, fmt.Sprintf("P-%03d", i), kinds{"AVAILABLE": int64(i)})
	}

	rows, err := r.adapter.SellerStock(t.Context(), r.conn(t, key), marketplace.Warehouse{Number: strconv.Itoa(whFBS)}, nil)
	if err != nil || len(rows) != 230 {
		t.Fatalf("SellerStock = %d rows, %v; want 230", len(rows), err)
	}

	if last, count := rowFor(rows, "P-230"); count != 1 || last.Available == nil || *last.Available != 230 {
		t.Fatalf("the last product's row %+v (%d times)", last, count)
	}

	if calls := r.callsTo(t, key, "/offers/stocks"); len(calls) != 3 {
		t.Fatalf("230 products took %d requests, want 3 pages of up to 100", len(calls))
	}
}

func TestTheStockOfAWarehouseReadsOnlyThatWarehouse(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, offers(2))
	r.setStock(t, key, whFBS, "P-001", kinds{"AVAILABLE": 1})
	r.setStock(t, key, whExpress, "P-002", kinds{"AVAILABLE": 2})

	rows, err := r.adapter.SellerStock(t.Context(), r.conn(t, key), marketplace.Warehouse{Number: strconv.Itoa(whExpress)}, nil)
	if row, count := rowFor(rows, "P-002"); err != nil || len(rows) != 1 || count != 1 || row.Available == nil || *row.Available != 2 {
		t.Fatalf("SellerStock of the Express warehouse = %+v, %v", rows, err)
	}
}

func TestTheStockOwnedByYandexMarketIsReadAtEachShopOfFBYWithEachWarehousesNumber(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, offers(2), func(s setup) {
		s["campaigns"] = []map[string]any{
			{"id": shopFBS, "name": "fbs.shop.test", "placement_type": "FBS"},
			{"id": shopFBY, "name": "fby.shop.test", "placement_type": "FBY"},
			{"id": 5009, "name": "fby-two.shop.test", "placement_type": "FBY"},
		}
	})

	r.setOwnStock(t, key, shopFBY, 9001, "Маркет Софьино", "P-001", kinds{"AVAILABLE": 7, "FIT": 9, "FREEZE": 2})
	r.setOwnStock(t, key, shopFBY, 9002, "Маркет Томилино", "P-001", kinds{"AVAILABLE": 1})
	r.setOwnStock(t, key, 5009, 9001, "Маркет Софьино", "P-002", kinds{"AVAILABLE": 4, "DEFECT": 1})

	rows, err := r.adapter.OwnStock(t.Context(), r.conn(t, key), nil)
	if err != nil || len(rows) != 3 {
		t.Fatalf("OwnStock = %+v, %v; want three rows", rows, err)
	}

	want := map[string]marketplace.Amounts{
		"P-001/9001": {Available: n(7), Reserved: n(2), Total: n(9)},
		"P-001/9002": {Available: n(1)},
		"P-002/9001": {Available: n(4), Other: map[string]int64{"DEFECT": 1}},
	}

	for _, row := range rows {
		if !reflect.DeepEqual(row.Amounts, want[row.Product+"/"+row.Warehouse]) || row.WarehouseName != "" {
			t.Errorf("the row of %s in %s: %+v, want %+v and no name (the stock does not name the warehouse)", row.Product, row.Warehouse, row, want[row.Product+"/"+row.Warehouse])
		}
	}

	if calls := r.callsTo(t, key, "/offers/stocks"); len(calls) != 2 {
		t.Fatalf("%d requests of the stock of a shop, want one for each shop of FBY and none for the shop of FBS", len(calls))
	}
}

func TestTheStockOfAShopOfFBYWhoseAPIIsOffIsSkippedAndTheOthersAreRead(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, offers(1), func(s setup) {
		s["campaigns"] = []map[string]any{
			{"id": shopFBY, "name": "fby.shop.test", "placement_type": "FBY"},
			{"id": 5009, "name": "fby-two.shop.test", "placement_type": "FBY"},
		}
	})

	r.setOwnStock(t, key, 5009, 9002, "Маркет Томилино", "P-001", kinds{"AVAILABLE": 3})
	r.control(t, key, "/__control/campaigns/api-off", map[string]any{"campaign_id": shopFBY, "off": true})

	rows, err := r.adapter.OwnStock(t.Context(), r.conn(t, key), nil)
	if err != nil || len(rows) != 1 || rows[0].Warehouse != "9002" {
		t.Fatalf("OwnStock = %+v, %v; want the row of the shop whose API is on", rows, err)
	}
}

func TestAnAccountWithoutAShopOfFBYHasNoStockOfYandexMarketsAndNoWarehousesOfIts(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, offers(1), func(s setup) {
		s["campaigns"] = []map[string]any{{"id": shopFBS, "name": "fbs.shop.test", "placement_type": "FBS"}}
	})

	rows, err := r.adapter.OwnStock(t.Context(), r.conn(t, key), nil)
	if err != nil || len(rows) != 0 {
		t.Fatalf("OwnStock = %+v, %v; want none", rows, err)
	}

	own, err := r.adapter.OwnWarehouses(t.Context(), r.conn(t, key))
	if err != nil || len(own) != 0 {
		t.Fatalf("OwnWarehouses = %+v, %v; want none", own, err)
	}
}

func TestTheWarehousesOfYandexMarketAreNamedByTheirOwnList(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, offers(1))
	r.setOwnStock(t, key, shopFBY, 9001, "Маркет Софьино", "P-001", kinds{"AVAILABLE": 1})
	r.setOwnStock(t, key, shopFBY, 9002, "Маркет Томилино", "P-001", kinds{"AVAILABLE": 1})

	own, err := r.adapter.OwnWarehouses(t.Context(), r.conn(t, key))
	if want := []marketplace.Warehouse{{Number: "9001", Name: "Маркет Софьино"}, {Number: "9002", Name: "Маркет Томилино"}}; err != nil || !reflect.DeepEqual(own, want) {
		t.Fatalf("OwnWarehouses = %+v, %v; want %+v", own, err, want)
	}

	if calls := r.callsTo(t, key, "/v2/warehouses"); len(calls) != 1 {
		t.Fatalf("%d requests of the list of Яндекс Маркет's warehouses, want one", len(calls))
	}
}

func TestWithoutTheLevelOfProductsNoStockIsReadAndNothingIsAsked(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, offers(1))
	r.setStock(t, key, whFBS, "P-001", kinds{"AVAILABLE": 1})
	r.setOwnStock(t, key, shopFBY, 9001, "Маркет Софьино", "P-001", kinds{"AVAILABLE": 1})

	conn := r.conn(t, key, "products")

	rows, err := r.adapter.SellerStock(t.Context(), conn, marketplace.Warehouse{Number: strconv.Itoa(whFBS)}, nil)
	if err != nil || len(rows) != 0 {
		t.Fatalf("SellerStock = %+v, %v; want none", rows, err)
	}

	rows, err = r.adapter.OwnStock(t.Context(), conn, nil)
	if err != nil || len(rows) != 0 {
		t.Fatalf("OwnStock = %+v, %v; want none", rows, err)
	}

	own, err := r.adapter.OwnWarehouses(t.Context(), conn)
	if err != nil || len(own) != 0 {
		t.Fatalf("OwnWarehouses = %+v, %v; want none", own, err)
	}

	for _, suffix := range []string{"/offers/stocks", "/v2/warehouses", "/v2/campaigns"} {
		if calls := r.callsTo(t, key, suffix); len(calls) != 0 {
			t.Errorf("%d requests to %s were made without the level", len(calls), suffix)
		}
	}
}

func TestAStockRefusedForItsLevelNamesTheLevelToAdd(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, scopes("INVENTORY_AND_ORDER_PROCESSING_READ_ONLY"), offers(1))
	conn := r.conn(t, key)

	cases := []struct {
		name string
		read func() error
	}{
		{name: "a seller's warehouse", read: func() error {
			_, err := r.adapter.SellerStock(t.Context(), conn, marketplace.Warehouse{Number: strconv.Itoa(whFBS)}, nil)

			return err
		}},
		{name: "a seller's warehouse in a group", read: func() error {
			_, err := r.adapter.SellerStock(t.Context(), conn, marketplace.Warehouse{Number: "311", Group: "90", GroupName: "Москва", Shop: strconv.Itoa(shopFBS)}, nil)

			return err
		}},
		{name: "the stock of Яндекс Маркет", read: func() error { _, err := r.adapter.OwnStock(t.Context(), conn, nil); return err }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var refusal *marketplace.Refusal
			if err := tc.read(); !errors.As(err, &refusal) || refusal.Code != "access_level_missing" || refusal.Params["level"] != "Просмотр товаров и карточек" {
				t.Fatalf("the reading gave %v, want access_level_missing naming «Просмотр товаров и карточек»", err)
			}
		})
	}
}
