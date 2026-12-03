package ozon_test

import (
	"net/http"
	"slices"
	"strconv"
	"testing"
)

type analyticsItem struct {
	SKU                 int64  `json:"sku"`
	OfferID             string `json:"offer_id"`
	Name                string `json:"name"`
	WarehouseID         int64  `json:"warehouse_id"`
	WarehouseName       string `json:"warehouse_name"`
	AvailableStockCount *int64 `json:"available_stock_count"`
	ValidStockCount     *int64 `json:"valid_stock_count"`
	TransitStockCount   *int64 `json:"transit_stock_count"`
	RequestedStockCount *int64 `json:"requested_stock_count"`
	InboundReplenish    *int64 `json:"inbound_replenishment"`
}

type analyticsAnswer struct {
	Items []analyticsItem `json:"items"`
}

const pathAnalyticsStocks = "/v1/analytics/stocks"

func skusOf(skus ...int64) []string {
	out := make([]string, len(skus))
	for i, s := range skus {
		out[i] = strconv.FormatInt(s, 10)
	}

	return out
}

func TestTheAnalyticsOfStockGivesTheUnitsInSuppliesOnTheWayInRequestsAndMovingPerProductAndWarehouse(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	ids, skus := r.threeProducts()

	// A product with stock, and units on the way to the same warehouse; a product with units on the way and no stock; one with
	// nothing at all.
	r.control("stock/ozon", map[string]any{"warehouse_id": 20001, "name": "Хоругвино", "product_id": ids[0], "present": 9, "reserved": 2}, nil)
	r.control("stock/ozon-transit", map[string]any{"warehouse_id": 20001, "product_id": ids[0], "transit": 50, "requested": 20, "moving": 7}, nil)
	r.control("stock/ozon-transit", map[string]any{"warehouse_id": 20002, "name": "Тверь", "product_id": ids[1], "transit": 3}, nil)

	var out analyticsAnswer

	r.answer(pathAnalyticsStocks, map[string]any{"skus": skusOf(skus...)}, &out)

	if len(out.Items) != 2 {
		t.Fatalf("the items: %+v, want one for each product and warehouse that holds a unit or has one on the way", out.Items)
	}

	have, onTheWay := out.Items[0], out.Items[1]
	if have.SKU != skus[0] || have.OfferID != "A" || have.Name != "Product A" || have.WarehouseID != 20001 || have.WarehouseName != "Хоругвино" ||
		!eq(have.TransitStockCount, 50) || !eq(have.RequestedStockCount, 20) || !eq(have.InboundReplenish, 7) ||
		!eq(have.AvailableStockCount, 7) || !eq(have.ValidStockCount, 0) {
		t.Fatalf("the product with stock: %+v", have)
	}

	if onTheWay.SKU != skus[1] || onTheWay.WarehouseID != 20002 || onTheWay.WarehouseName != "Тверь" || !eq(onTheWay.TransitStockCount, 3) ||
		!eq(onTheWay.RequestedStockCount, 0) || !eq(onTheWay.InboundReplenish, 0) || !eq(onTheWay.AvailableStockCount, 0) {
		t.Fatalf("the product with units on the way only: %+v", onTheWay)
	}
}

func TestTheAnalyticsOfStockAnswersOnlyTheSKUsAskedAndOnlyTheWarehousesFilteredFor(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	ids, skus := r.threeProducts()

	for i, id := range ids {
		r.control("stock/ozon-transit", map[string]any{"warehouse_id": 20001, "name": "Хоругвино", "product_id": id, "transit": i + 1}, nil)
		r.control("stock/ozon-transit", map[string]any{"warehouse_id": 20002, "name": "Тверь", "product_id": id, "transit": 10 + i}, nil)
	}

	var named, filtered analyticsAnswer

	r.answer(pathAnalyticsStocks, map[string]any{"skus": skusOf(skus[1])}, &named)
	r.answer(pathAnalyticsStocks, map[string]any{"skus": skusOf(skus...), "warehouse_ids": []string{"20002"}}, &filtered)

	if len(named.Items) != 2 || named.Items[0].SKU != skus[1] || named.Items[1].SKU != skus[1] {
		t.Fatalf("one SKU asked: %+v", named.Items)
	}

	if len(filtered.Items) != 3 || slices.ContainsFunc(filtered.Items, func(i analyticsItem) bool {
		return i.WarehouseID != 20002
	}) {
		t.Fatalf("one warehouse filtered for: %+v", filtered.Items)
	}
}

func TestTheAnalyticsOfStockIsRefusedWithoutSKUsWithMoreThanAHundredWithBothClusterFiltersAndWithASKUThatIsNotANumber(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	many := make([]string, 101)

	for i := range many {
		many[i] = strconv.Itoa(i + 1)
	}

	cases := []struct {
		name   string
		body   any
		status int
	}{
		{name: "no skus", body: map[string]any{}, status: http.StatusBadRequest},
		{name: "an empty list of skus", body: map[string]any{"skus": []string{}}, status: http.StatusBadRequest},
		{name: "a hundred and one skus", body: map[string]any{"skus": many}, status: http.StatusBadRequest},
		{name: "a hundred skus", body: map[string]any{"skus": many[:100]}, status: http.StatusOK},
		{name: "both lists of clusters", body: map[string]any{"skus": []string{"1"}, "cluster_ids": []string{"1"}, "macrolocal_cluster_ids": []string{"2"}}, status: http.StatusBadRequest},
		{name: "a sku that is not a number", body: map[string]any{"skus": []string{"abc"}}, status: http.StatusBadRequest},
		{name: "a body that is not JSON", body: "{", status: http.StatusBadRequest},
	}

	for _, tc := range cases {
		same(t, tc.name, r.call(pathAnalyticsStocks, tc.body).status, tc.status)
	}
}

func TestTheUnitsOnTheWayLeaveWithTheProduct(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	ids, skus := r.threeProducts()

	r.control("stock/ozon-transit", map[string]any{"warehouse_id": 20001, "name": "Хоругвино", "product_id": ids[0], "transit": 5}, nil)
	r.control("products/remove", map[string]any{"product_id": ids[0]}, nil)

	var out analyticsAnswer

	r.answer(pathAnalyticsStocks, map[string]any{"skus": skusOf(skus...)}, &out)
	same(t, "the items of a product that was removed", len(out.Items), 0)
}

func TestTheControlCallOfTheUnitsOnTheWayRefusesWhatItCannotUse(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	ids, _ := r.threeProducts()

	cases := []struct {
		name string
		body map[string]any
	}{
		{name: "an unknown product", body: map[string]any{"warehouse_id": 20001, "name": "N", "product_id": 1, "transit": 1}},
		{name: "a new warehouse without a name", body: map[string]any{"warehouse_id": 20001, "product_id": ids[0], "transit": 1}},
		{name: "a warehouse number of no use", body: map[string]any{"warehouse_id": 0, "name": "N", "product_id": ids[0], "transit": 1}},
		{name: "a negative number", body: map[string]any{"warehouse_id": 20001, "name": "N", "product_id": ids[0], "requested": -1}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { r.forTest(t).controlRefused("stock/ozon-transit", tc.body) })
	}
}

func TestTheAnalyticsOfStockAnswersOnlyAKeyThatMayCallItAndASetupOfAllButItMakesSuchAKey(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	ids, skus := r.threeProducts()
	r.control("stock/ozon-transit", map[string]any{"warehouse_id": 20001, "name": "Хоругвино", "product_id": ids[0], "transit": 5}, nil)
	same(t, "by GET", r.send(http.MethodGet, pathAnalyticsStocks, r.keyHeaders(), "").status, http.StatusMethodNotAllowed)

	r.control("roles/all-but", map[string]any{"methods": []string{pathAnalyticsStocks}}, nil)

	refused(t, r.call(pathAnalyticsStocks, map[string]any{"skus": skusOf(skus...)}), http.StatusForbidden, "Api-Key is missing a required role for a method")

	// Every other method is still open to the key, and the key's list of roles names them.
	same(t, "another method", r.call(pathOzonWarehouses, map[string]any{}).status, http.StatusOK)

	var roles struct {
		Roles []struct {
			Name    string   `json:"name"`
			Methods []string `json:"methods"`
		} `json:"roles"`
	}

	r.answer(pathRoles, map[string]any{}, &roles)

	if len(roles.Roles) != 1 || slices.Contains(roles.Roles[0].Methods, pathAnalyticsStocks) || !slices.Contains(roles.Roles[0].Methods, pathOzonStock) {
		t.Fatalf("the roles: %+v, want one role that holds every method but the analytics of stock", roles.Roles)
	}

	r.controlRefused("roles/all-but", map[string]any{"methods": []string{"/v9/nothing"}})
}
