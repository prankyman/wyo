package ozon_test

import (
	"net/http"
	"slices"
	"strconv"
	"testing"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

const pathAnalyticsStocks = "/v1/analytics/stocks"

// catalogueOf is the catalogue of products(n) as the adapter reads it: the product's number and its SKU.
func catalogueOf(n int) []marketplace.Product {
	out := make([]marketplace.Product, n)
	for i := range out {
		out[i] = marketplace.Product{Number: strconv.Itoa(numberOf(i)), Card: strconv.Itoa(4000 + i)}
	}

	return out
}

// rowOfStock is the row of the product in the warehouse, and whether there is one.
func rowOfStock(rows []marketplace.StockRow, product, warehouse string) (marketplace.StockRow, bool) {
	i := slices.IndexFunc(rows, func(r marketplace.StockRow) bool { return r.Product == product && r.Warehouse == warehouse })
	if i < 0 {
		return marketplace.StockRow{}, false
	}

	return rows[i], true
}

func TestTheUnitsOnTheWayAreAskedAHundredSKUsARequestAndJoinTheRowOfTheirWarehouse(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, func(s setup) { s["products"] = products(250) })
	conn := r.conn(t, key)

	// A product that holds stock in a warehouse and has units on the way to it; one in the last part of the SKUs that has units on
	// the way to a warehouse it holds nothing in; and the units moving between Ozon's warehouses, which are not counted.
	r.control(t, key, "/__control/stock/ozon", map[string]any{"warehouse_id": 20001, "name": "Хоругвино", "product_id": numberOf(0), "present": 9, "reserved": 2})
	r.control(t, key, "/__control/stock/ozon-transit", map[string]any{"warehouse_id": 20001, "product_id": numberOf(0), "transit": 50, "requested": 20, "moving": 7})
	r.control(t, key, "/__control/stock/ozon-transit", map[string]any{"warehouse_id": 20002, "name": "Тверь", "product_id": numberOf(249), "transit": 3, "moving": 4})

	rows, err := r.adapter.OwnStock(t.Context(), conn, catalogueOf(250))
	if err != nil || len(rows) != 2 {
		t.Fatalf("OwnStock = %+v, %v; want two rows", rows, err)
	}

	// «Доступно» is the analytics' «available_stock_count» («Доступно к продаже»), which the fake counts as what the warehouse holds
	// less what is reserved: 9 − 2.
	held, _ := rowOfStock(rows, strconv.Itoa(numberOf(0)), "20001")
	if !is(held.Total, 9) || !is(held.Reserved, 2) || !is(held.OnTheWay, 50) || !is(held.Planned, 20) || !is(held.Available, 7) {
		t.Fatalf("the row of the product that holds stock: %+v; want 9 total, 2 reserved, 7 available, 50 on the way and 20 planned", held)
	}

	only, found := rowOfStock(rows, strconv.Itoa(numberOf(249)), "20002")
	if !found || !is(only.OnTheWay, 3) || !is(only.Planned, 0) || only.Total != nil || only.Reserved != nil || !is(only.Available, 0) {
		t.Fatalf("the row of the product that has units on the way only: %+v; want 3 on the way, 0 planned, 0 available and no stock", only)
	}

	if got := r.callsTo(t, key, pathAnalyticsStocks); got != 3 {
		t.Errorf("the analytics of stock was asked %d times, want 3: a hundred SKUs, a hundred, then fifty", got)
	}
}

func TestUnitsMovingBetweenOzonsWarehousesAreNotCounted(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, func(s setup) { s["products"] = products(1) })

	r.control(t, key, "/__control/stock/ozon-transit", map[string]any{"warehouse_id": 20001, "name": "Хоругвино", "product_id": numberOf(0), "moving": 12})

	rows, err := r.adapter.OwnStock(t.Context(), r.conn(t, key), catalogueOf(1))
	if err != nil {
		t.Fatalf("OwnStock: %v", err)
	}

	for _, row := range rows {
		if is(row.OnTheWay, 12) || is(row.Planned, 12) || is(row.Total, 12) {
			t.Errorf("the 12 units moving between Ozon's warehouses are in the row %+v", row)
		}
	}
}

func TestAKeyThatLacksTheAnalyticsOfStockReadsTheStockWithoutTheUnitsOnTheWayAndAsksNobody(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, func(s setup) { s["products"] = products(1) })
	r.control(t, key, "/__control/stock/ozon", map[string]any{"warehouse_id": 20001, "name": "Хоругвино", "product_id": numberOf(0), "present": 9})
	r.control(t, key, "/__control/stock/ozon-transit", map[string]any{"warehouse_id": 20001, "product_id": numberOf(0), "transit": 50})

	rows, err := r.adapter.OwnStock(t.Context(), r.conn(t, key, "stock_transit"), catalogueOf(1))
	if err != nil || len(rows) != 1 || !is(rows[0].Total, 9) || rows[0].OnTheWay != nil || rows[0].Planned != nil || rows[0].Available != nil {
		t.Fatalf("OwnStock = %+v, %v; want the stock without the units on the way and without «Доступно»", rows, err)
	}

	if got := r.callsTo(t, key, pathAnalyticsStocks); got != 0 {
		t.Errorf("the analytics of stock was asked %d times by a key that lacks it", got)
	}
}

func TestAKeyOzonRefusesTheAnalyticsOfStockForAfterItsRolesAllowedItReadsTheStockWithoutTheUnitsOnTheWay(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, func(s setup) { s["products"] = products(1) })
	r.control(t, key, "/__control/stock/ozon", map[string]any{"warehouse_id": 20001, "name": "Хоругвино", "product_id": numberOf(0), "present": 9})
	r.control(t, key, "/__control/stock/ozon-transit", map[string]any{"warehouse_id": 20001, "product_id": numberOf(0), "transit": 50})
	r.control(t, key, "/__control/roles/all-but", map[string]any{"methods": []string{pathAnalyticsStocks}})

	rows, err := r.adapter.OwnStock(t.Context(), r.conn(t, key), catalogueOf(1))
	if err != nil || len(rows) != 1 || !is(rows[0].Total, 9) || rows[0].OnTheWay != nil {
		t.Fatalf("OwnStock = %+v, %v; want the stock without the units on the way and no error", rows, err)
	}

	if got := r.callsTo(t, key, pathAnalyticsStocks); got != 1 {
		t.Errorf("the analytics of stock was asked %d times, want once", got)
	}
}

func TestARefusedOrFailedAnalyticsOfStockIsAnErrorAndNotStockWithoutUnitsOnTheWay(t *testing.T) {
	t.Parallel()

	deactivated := `{"code":7,"message":"Api-key is deactivated, use another one or generate a new one","details":[]}`
	limited := `{"code":8,"message":"You have reached request rate limit per second","details":[]}`

	cases := []struct {
		name   string
		status int
		body   string
	}{
		{name: "a key Ozon deactivated", status: http.StatusForbidden, body: deactivated},
		{name: "a limit met", status: http.StatusTooManyRequests, body: limited},
		{name: "Ozon failing", status: http.StatusInternalServerError, body: `{"code":13,"message":"Internal error","details":[]}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newRig(t)
			key := r.key(t, func(s setup) { s["products"] = products(1) })
			r.control(t, key, "/__control/stock/ozon", map[string]any{"warehouse_id": 20001, "name": "Хоругвино", "product_id": numberOf(0), "present": 9})

			if err := fakekit.NewControl(r.kit.URL, key["api_key"], r.kit.HTTP).QueueFault(t.Context(), fakekit.Fault{
				Kind: fakekit.FaultRefuse, PathPrefix: pathAnalyticsStocks, Status: tc.status, Body: tc.body, Count: 10,
			}); err != nil {
				t.Fatalf("QueueFault: %v", err)
			}

			rows, err := r.adapter.OwnStock(t.Context(), r.conn(t, key), catalogueOf(1))
			if err == nil || len(rows) != 0 {
				t.Fatalf("OwnStock = %+v, %v; want the refusal and no rows: stock without the units on the way would be read as nothing on the way", rows, err)
			}
		})
	}
}

func TestAnAnalyticsOfStockThatIsNotJSONIsAnError(t *testing.T) {
	t.Parallel()

	r := newGarbledRig(t, pathAnalyticsStocks, `<html>not json`)
	key := r.key(t, func(s setup) { s["products"] = products(1) })

	rows, err := r.adapter.OwnStock(t.Context(), r.conn(t, key), catalogueOf(1))
	if err == nil || len(rows) != 0 {
		t.Fatalf("OwnStock = %+v, %v; want an error and no rows", rows, err)
	}
}

func TestACounterOzonLeavesOutIsNilAndOneThatIsZeroIsZero(t *testing.T) {
	t.Parallel()

	// Ozon's answer gives the units in supplies on the way and leaves out those in requests; a SKU the catalogue does not hold and an
	// item without a warehouse are left out.
	body := `{"items":[
		{"sku":4000,"warehouse_id":20001,"warehouse_name":"Хоругвино","transit_stock_count":0},
		{"sku":4001,"warehouse_id":20001,"warehouse_name":"Хоругвино","transit_stock_count":4,"requested_stock_count":0},
		{"sku":4000,"warehouse_id":20002,"requested_stock_count":6},
		{"sku":99999,"warehouse_id":20001,"transit_stock_count":8},
		{"sku":4000,"transit_stock_count":9}]}`

	r := newGarbledRig(t, pathAnalyticsStocks, body)
	key := r.key(t, func(s setup) { s["products"] = products(2) })

	rows, err := r.adapter.OwnStock(t.Context(), r.conn(t, key), catalogueOf(2))
	if err != nil || len(rows) != 3 {
		t.Fatalf("OwnStock = %+v, %v; want three rows", rows, err)
	}

	zero, _ := rowOfStock(rows, strconv.Itoa(numberOf(0)), "20001")
	if !is(zero.OnTheWay, 0) || zero.Planned != nil || zero.WarehouseName != "Хоругвино" {
		t.Errorf("the row of a counter that is zero and one that is left out: %+v", zero)
	}

	both, _ := rowOfStock(rows, strconv.Itoa(numberOf(1)), "20001")
	if !is(both.OnTheWay, 4) || !is(both.Planned, 0) {
		t.Errorf("the row of two counters: %+v", both)
	}

	left, _ := rowOfStock(rows, strconv.Itoa(numberOf(0)), "20002")
	if left.OnTheWay != nil || !is(left.Planned, 6) {
		t.Errorf("the row of the counter in requests only: %+v", left)
	}
}

func TestADescriptionClaimsTheUnitsOnTheWayAsNumbersOfTheStockOfTheCategoryTheKeyMayLack(t *testing.T) {
	t.Parallel()

	desc := newRig(t).adapter.Describe()
	if !desc.Supports(marketplace.SuppliesRead) || !desc.OnTheWayInStock || desc.OnTheWayCategory != "stock_transit" {
		t.Fatalf("the description: %+v", desc)
	}
}

func TestTheKeyCheckNotesTheUnitsOnTheWayOnlyWhenTheKeyMayNotCallTheAnalyticsOfStock(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	base := []string{"/v4/posting/fbs/unfulfilled/list", "/v3/posting/fbs/get", "/v2/warehouse/list"}

	cases := []struct {
		name    string
		methods []string
		missing bool
	}{
		{name: "without the method", methods: base, missing: true},
		{name: "with the method", methods: append(slices.Clone(base), pathAnalyticsStocks)},
		{name: "with the beginning of its path", methods: append(slices.Clone(base), "/v1/analytics")},
		{name: "with a near miss", methods: append(slices.Clone(base), "/v1/analytic"), missing: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			key := r.key(t, rolesOf(tc.methods...))
			facts, _, _ := r.adapter.ReadKey(key, synckit.Noon())

			checked, err := r.adapter.CheckKey(t.Context(), r.conn(t, key), facts)
			if err != nil || slices.Contains(checked.MissingCategories, "stock_transit") != tc.missing {
				t.Fatalf("CheckKey = %v, %v; want stock_transit missing: %v", checked.MissingCategories, err, tc.missing)
			}
		})
	}
}

func TestTheAnalyticsOfStockIsARouteOfItsOwnCategoryThatDoesNotWrite(t *testing.T) {
	t.Parallel()

	found := 0

	for _, route := range newRig(t).adapter.Routes() {
		if route.Template != pathAnalyticsStocks {
			continue
		}

		found++

		if route.Category != "stock_transit" || route.Write || route.Method != http.MethodPost || route.Group != "ozon" {
			t.Errorf("the route is %+v: want a POST of the category stock_transit in Ozon's one limit group that writes nothing", route)
		}
	}

	if found != 1 {
		t.Errorf("%d routes of the analytics of stock, want 1", found)
	}
}
