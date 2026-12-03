package ozon_test

import (
	"errors"
	"fmt"
	"strconv"
	"testing"

	"github.com/prankyman/wyo/internal/marketplace"
)

func is(n *int64, want int64) bool { return n != nil && *n == want }

// products are the setup's products: n products with a SKU, an article and a name each.
func products(n int) []map[string]any {
	out := make([]map[string]any, n)
	for i := range out {
		out[i] = map[string]any{"sku": 4000 + i, "offer_id": fmt.Sprintf("ART-%d", i), "name": fmt.Sprintf("Товар %d", i)}
	}

	return out
}

// numberOf is the number the fake gives the i-th product of a setup.
func numberOf(i int) int { return 1_000_000 + i + 1 }

func TestASellersWarehouseGivesAvailableReservedAndTotalFromFreeStockReservedAndPresent(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, func(s setup) { s["products"] = products(3) })
	conn := r.conn(t, key)

	// Three different numbers, so that a mixed-up field shows: free_stock 4, reserved 3, present 10.
	r.control(t, key, "/__control/stock/seller", map[string]any{
		"warehouse_id": warehouseFBS, "product_id": numberOf(0), "present": 10, "reserved": 3, "free_stock": 4,
	})

	rows, err := r.adapter.SellerStock(t.Context(), conn, marketplace.Warehouse{Number: strconv.Itoa(warehouseFBS)}, nil)
	if err != nil || len(rows) != 1 {
		t.Fatalf("SellerStock = %+v, %v; want one row", rows, err)
	}

	row := rows[0]
	if row.Product != strconv.Itoa(numberOf(0)) || row.Warehouse != strconv.Itoa(warehouseFBS) || !is(row.Available, 4) || !is(row.Reserved, 3) ||
		!is(row.Total, 10) || row.ToBuyers != nil || row.FromBuyers != nil || len(row.Other) != 0 {
		t.Fatalf("the row is %+v: want available 4, reserved 3, total 10 and nothing else", row)
	}
}

func TestASellersWarehouseIsReadPageByPageToItsEnd(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, func(s setup) { s["products"] = products(5); s["stock_page"] = 2 })
	conn := r.conn(t, key)

	for i := range 5 {
		r.control(t, key, "/__control/stock/seller", map[string]any{"warehouse_id": warehouseFBS, "product_id": numberOf(i), "present": i + 1})
	}

	rows, err := r.adapter.SellerStock(t.Context(), conn, marketplace.Warehouse{Number: strconv.Itoa(warehouseFBS)}, nil)
	if err != nil || len(rows) != 5 {
		t.Fatalf("SellerStock = %d rows, %v; want 5", len(rows), err)
	}

	for i, row := range rows {
		if row.Product != strconv.Itoa(numberOf(i)) || !is(row.Total, int64(i+1)) {
			t.Errorf("row %d is %+v", i, row)
		}
	}

	if got := r.callsTo(t, key, "/v1/product/info/warehouse/stocks"); got != 3 {
		t.Errorf("the stock was asked %d times, want 3 pages of 2, 2 and 1", got)
	}
}

// The stock method of Ozon's own warehouses gives no free number: «Доступно» comes only from the analytics of stock (Plan 14,
// ontheway_test.go), so this test reads the stock method alone, through a key whose list of methods leaves the analytics out.
func TestOzonsOwnStockIsAskedForTheCataloguesSKUsInPartsOfAThousandAndGivesTotalAndReservedNeverAvailable(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, func(s setup) { s["products"] = products(1001) })
	conn := r.conn(t, key, "stock_transit")

	r.control(t, key, "/__control/stock/ozon", map[string]any{"warehouse_id": 20001, "name": "Хоругвино", "product_id": numberOf(0), "present": 9, "reserved": 2})
	r.control(t, key, "/__control/stock/ozon", map[string]any{"warehouse_id": 20002, "name": "Тверь", "product_id": numberOf(1000), "present": 4, "reserved": 0})

	catalogue := make([]marketplace.Product, 1001)
	for i := range catalogue {
		catalogue[i] = marketplace.Product{Number: strconv.Itoa(numberOf(i)), Card: strconv.Itoa(4000 + i)}
	}

	rows, err := r.adapter.OwnStock(t.Context(), conn, catalogue)
	if err != nil || len(rows) != 2 {
		t.Fatalf("OwnStock = %+v, %v; want two rows", rows, err)
	}

	first, last := rows[0], rows[1]
	if first.Product != strconv.Itoa(numberOf(0)) || first.Warehouse != "20001" || first.WarehouseName != "" || !is(first.Total, 9) || !is(first.Reserved, 2) ||
		first.Available != nil || last.Product != strconv.Itoa(numberOf(1000)) || last.Warehouse != "20002" || !is(last.Total, 4) {
		t.Fatalf("the rows are %+v and %+v: want total and reserved, no available, the product's number and the warehouse's", first, last)
	}

	if got := r.callsTo(t, key, "/v1/product/info/stocks-by-warehouse/fbo"); got != 2 {
		t.Errorf("the stock was asked %d times, want 2: a thousand SKUs, then the one left", got)
	}
}

func TestOzonsOwnStockNeverAsksForAProductWithoutASKU(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)

	rows, err := r.adapter.OwnStock(t.Context(), r.conn(t, key), []marketplace.Product{{Number: "1", Article: "NO-SKU"}})
	if err != nil || len(rows) != 0 {
		t.Fatalf("OwnStock = %+v, %v; want nothing", rows, err)
	}

	if got := r.callsTo(t, key, "/v1/product/info/stocks-by-warehouse/fbo"); got != 0 {
		t.Errorf("Ozon was asked %d times for stock by no SKU: it refuses such a request", got)
	}
}

func TestOzonsOwnWarehousesAreNamedByOzonsListOfThem(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, func(s setup) { s["products"] = products(1) })
	r.control(t, key, "/__control/stock/ozon", map[string]any{"warehouse_id": 20002, "name": "Тверь", "product_id": numberOf(0), "present": 1})
	r.control(t, key, "/__control/stock/ozon", map[string]any{"warehouse_id": 20001, "name": "Хоругвино", "product_id": numberOf(0), "present": 1})

	list, err := r.adapter.OwnWarehouses(t.Context(), r.conn(t, key))
	if err != nil || len(list) != 2 || list[0].Number != "20002" || list[0].Name != "Тверь" || list[1].Number != "20001" || list[1].Name != "Хоругвино" {
		t.Fatalf("OwnWarehouses = %+v, %v; want the two warehouses in the order Ozon gave them", list, err)
	}
}

// stockReading is one of the three readings of stock: the level of the key it needs, the method of Ozon it asks and the reading
// itself, over the one product of SKU 4000 (the first product of products(1)), giving how many rows or warehouses it read.
type stockReading struct {
	name    string
	missing string
	path    string
	read    func(t *testing.T, r *rig, conn marketplace.Conn) (int, error)
}

// stockReadings are the three readings of stock: a seller's warehouse, Ozon's own stock and the names of Ozon's own warehouses.
func stockReadings() []stockReading {
	one := []marketplace.Product{{Number: strconv.Itoa(numberOf(0)), Card: "4000"}}

	return []stockReading{
		{
			name: "a seller's warehouse", missing: "stock_fbs", path: "/v1/product/info/warehouse/stocks",
			read: func(t *testing.T, r *rig, conn marketplace.Conn) (int, error) {
				rows, err := r.adapter.SellerStock(t.Context(), conn, marketplace.Warehouse{Number: strconv.Itoa(warehouseFBS)}, one)

				return len(rows), err
			},
		},
		{
			name: "Ozon's own stock", missing: "stock_fbo", path: "/v1/product/info/stocks-by-warehouse/fbo",
			read: func(t *testing.T, r *rig, conn marketplace.Conn) (int, error) {
				rows, err := r.adapter.OwnStock(t.Context(), conn, one)

				return len(rows), err
			},
		},
		{
			name: "Ozon's own warehouses", missing: "stock_fbo", path: "/v1/warehouse/ozon/list",
			read: func(t *testing.T, r *rig, conn marketplace.Conn) (int, error) {
				list, err := r.adapter.OwnWarehouses(t.Context(), conn)

				return len(list), err
			},
		},
	}
}

func TestAReadingOfStockThatTheKeyMayNotMakeReadsNothingAndAsksNobody(t *testing.T) {
	t.Parallel()

	for _, tc := range stockReadings() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newRig(t)
			key := r.key(t)

			if n, err := tc.read(t, r, r.conn(t, key, tc.missing)); err != nil || n != 0 {
				t.Fatalf("read %d rows, %v; want none and no error", n, err)
			}

			if got := r.callsTo(t, key, tc.path); got != 0 {
				t.Errorf("%s was asked %d times by a key that lacks %s", tc.path, got, tc.missing)
			}
		})
	}
}

func TestAKeyOzonRefusesTheStockMethodForAfterItsRolesAllowedItReadsNothing(t *testing.T) {
	t.Parallel()

	for _, tc := range stockReadings() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newRig(t)
			// The key's roles list the other methods only, as a key whose list differs from what Ozon allows would; the connection
			// says nothing is missing, so the reading asks, and Ozon's refusal «missing a required role» ends it with no rows and no
			// error.
			key := r.key(t, func(s setup) {
				s["products"] = products(1)
				s["roles"] = []map[string]any{{"name": "Custom", "methods": []string{"/v2/warehouse/list"}}}
			})

			if n, err := tc.read(t, r, r.conn(t, key)); err != nil || n != 0 {
				t.Fatalf("read %d rows, %v; want nothing and no error", n, err)
			}

			if got := r.callsTo(t, key, tc.path); got != 1 {
				t.Errorf("%s was asked %d times, want once", tc.path, got)
			}
		})
	}
}

func TestAStockReadingOfAKeyOzonDeactivatedEndsInOzonsRefusalNotInEmptyStock(t *testing.T) {
	t.Parallel()

	for _, tc := range stockReadings() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newRig(t)
			key := r.key(t, func(s setup) { s["products"] = products(1); s["key_state"] = "deactivated" })

			n, err := tc.read(t, r, r.conn(t, key))

			var refusal *marketplace.Refusal
			if !errors.As(err, &refusal) || n != 0 {
				t.Fatalf("read %d rows, %v; want Ozon's refusal, so that no stock is shown as empty", n, err)
			}
		})
	}
}

func TestASellersWarehouseWhoseNumberIsNotANumberIsRefusedBeforeOzonIsAsked(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)

	rows, err := r.adapter.SellerStock(t.Context(), r.conn(t, key), marketplace.Warehouse{Number: "Склад-1"}, nil)

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || len(rows) != 0 {
		t.Fatalf("SellerStock = %+v, %v; want a refusal of the warehouse's number", rows, err)
	}

	if got := r.callsTo(t, key, "/v1/product/info/warehouse/stocks"); got != 0 {
		t.Errorf("Ozon was asked %d times for a warehouse it cannot have", got)
	}
}
