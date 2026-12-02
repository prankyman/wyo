package ozon_test

import (
	"net/http"
	"strconv"
	"testing"
)

type sellerStockAnswer struct {
	Cursor  string `json:"cursor"`
	HasNext bool   `json:"has_next"`
	Stocks  []struct {
		SKU         int64  `json:"sku"`
		ProductID   int64  `json:"product_id"`
		OfferID     string `json:"offer_id"`
		WarehouseID int64  `json:"warehouse_id"`
		Present     *int64 `json:"present"`
		Reserved    *int64 `json:"reserved"`
		FreeStock   *int64 `json:"free_stock"`
		UpdatedAt   string `json:"updated_at"`
	} `json:"stocks"`
}

type ozonStockAnswer struct {
	Cursor   string `json:"cursor"`
	HasNext  bool   `json:"has_next"`
	Products []struct {
		SKU         int64  `json:"sku"`
		ProductID   int64  `json:"product_id"`
		OfferID     string `json:"offer_id"`
		WarehouseID int64  `json:"warehouse_id"`
		Present     *int64 `json:"present"`
		Reserved    *int64 `json:"reserved"`
	} `json:"products"`
}

func eq(p *int64, want int64) bool { return p != nil && *p == want }

// threeProducts makes three products of the catalogue and gives their product numbers and SKUs.
func (r *rig) threeProducts() (ids, skus []int64) {
	r.t.Helper()

	r.control("setup", map[string]any{"products": []map[string]any{}}, nil)

	for _, article := range []string{"A", "B", "C"} {
		id, sku := r.addProduct(map[string]any{"offer_id": article, "name": "Product " + article})
		ids, skus = append(ids, id), append(skus, sku)
	}

	return ids, skus
}

func TestASellersWarehouseGivesItsProductsWithPresentReservedAndFreeStockByCursor(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	ids, skus := r.threeProducts()

	r.control("stock/seller", map[string]any{"warehouse_id": 1001, "product_id": ids[0], "present": 10, "reserved": 3}, nil)
	r.control("stock/seller", map[string]any{"warehouse_id": 1001, "product_id": ids[1], "present": 5, "reserved": 0, "free_stock": 4}, nil)
	r.control("stock/seller", map[string]any{"warehouse_id": 1001, "product_id": ids[2], "present": 0}, nil)

	var first, second sellerStockAnswer

	r.answer(pathSellerStock, map[string]any{"warehouse_id": 1001, "limit": 2}, &first)

	if len(first.Stocks) != 2 || !first.HasNext || first.Cursor == "" {
		t.Fatalf("the first page: %+v", first)
	}

	r.answer(pathSellerStock, map[string]any{"warehouse_id": 1001, "limit": 2, "cursor": first.Cursor}, &second)

	if len(second.Stocks) != 1 || second.HasNext || second.Cursor != "" {
		t.Fatalf("the second page: %+v", second)
	}

	one := first.Stocks[0]
	// The fake's choice, not Ozon's (how present, reserved and free_stock relate is not documented): free_stock is present minus
	// reserved unless a test sets it.
	if one.ProductID != ids[0] || one.SKU != skus[0] || one.OfferID != "A" || one.WarehouseID != 1001 || !eq(one.Present, 10) || !eq(one.Reserved, 3) ||
		!eq(one.FreeStock, 7) || one.UpdatedAt == "" {
		t.Fatalf("the first row: %+v", one)
	}

	if !eq(first.Stocks[1].FreeStock, 4) || !eq(second.Stocks[0].Present, 0) || !eq(second.Stocks[0].FreeStock, 0) {
		t.Fatalf("a free_stock set by a test, and a row of zeros: %+v, %+v", first.Stocks[1], second.Stocks[0])
	}
}

func TestASellersWarehouseGivesNoRowForAProductWithoutAStockRecordAndRefusesWhatItDoesNotKnow(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	ids, _ := r.threeProducts()
	r.control("setup", map[string]any{"warehouses": []map[string]any{{"id": 1001, "name": "One"}, {"id": 1002, "name": "Two"}}}, nil)
	r.control("stock/seller", map[string]any{"warehouse_id": 1001, "product_id": ids[1], "present": 2}, nil)

	var out sellerStockAnswer

	r.answer(pathSellerStock, map[string]any{"warehouse_id": 1001, "limit": 10}, &out)
	same(t, "rows of a warehouse where one product has a record", len(out.Stocks), 1)

	var other sellerStockAnswer

	r.answer(pathSellerStock, map[string]any{"warehouse_id": 1002, "limit": 10}, &other)
	same(t, "rows of the warehouse that holds none", len(other.Stocks), 0)

	cases := []struct {
		name string
		body map[string]any
	}{
		{name: "an unknown warehouse", body: map[string]any{"warehouse_id": 4040, "limit": 10}},
		{name: "no warehouse", body: map[string]any{"limit": 10}},
		{name: "no limit", body: map[string]any{"warehouse_id": 1001}},
		{name: "a limit over a thousand", body: map[string]any{"warehouse_id": 1001, "limit": 1001}},
		{name: "a cursor it never gave", body: map[string]any{"warehouse_id": 1001, "limit": 10, "cursor": "x"}},
	}

	for _, tc := range cases {
		same(t, tc.name, r.call(pathSellerStock, tc.body).status, http.StatusBadRequest)
	}
}

func TestOzonsOwnWarehousesGiveTheStockOfTheAskedSKUsByWarehouseWithoutAFreeNumber(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	ids, skus := r.threeProducts()

	r.control("stock/ozon", map[string]any{"warehouse_id": 20001, "name": "Хоругвино", "product_id": ids[0], "present": 9, "reserved": 2}, nil)
	r.control("stock/ozon", map[string]any{"warehouse_id": 20002, "name": "Тверь", "product_id": ids[0], "present": 4, "reserved": 0}, nil)
	r.control("stock/ozon", map[string]any{"warehouse_id": 20001, "product_id": ids[1], "present": 7}, nil)

	var out ozonStockAnswer

	r.answer(pathOzonStock, map[string]any{"limit": 1000, "skus": []string{strconv.FormatInt(skus[0], 10)}}, &out)

	if len(out.Products) != 2 || out.HasNext || out.Cursor != "" {
		t.Fatalf("the stock of the first SKU: %+v", out)
	}

	got := out.Products[0]
	if got.SKU != skus[0] || got.ProductID != ids[0] || got.OfferID != "A" || got.WarehouseID != 20001 || !eq(got.Present, 9) || !eq(got.Reserved, 2) {
		t.Fatalf("the first row: %+v", got)
	}

	var byArticle ozonStockAnswer

	r.answer(pathOzonStock, map[string]any{"limit": 1000, "offer_ids": []string{"B"}}, &byArticle)

	if len(byArticle.Products) != 1 || byArticle.Products[0].ProductID != ids[1] || !eq(byArticle.Products[0].Present, 7) {
		t.Fatalf("the stock of the article B: %+v", byArticle)
	}

	var pages [2]ozonStockAnswer

	r.answer(pathOzonStock, map[string]any{"limit": 1, "skus": []string{strconv.FormatInt(skus[0], 10)}}, &pages[0])
	r.answer(pathOzonStock, map[string]any{"limit": 1, "skus": []string{strconv.FormatInt(skus[0], 10)}, "cursor": pages[0].Cursor}, &pages[1])

	if len(pages[0].Products) != 1 || !pages[0].HasNext || len(pages[1].Products) != 1 || pages[1].HasNext || pages[1].Products[0].WarehouseID != 20002 {
		t.Fatalf("by cursor: %+v, %+v", pages[0], pages[1])
	}
}

func TestOzonsOwnStockIsRefusedWithoutSKUsOrArticlesWithoutALimitAndWithMoreThanAThousand(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	many := make([]string, 1001)

	for i := range many {
		many[i] = strconv.Itoa(i + 1)
	}

	cases := []struct {
		name   string
		body   map[string]any
		status int
	}{
		{name: "neither skus nor offer_ids", body: map[string]any{"limit": 10}, status: http.StatusBadRequest},
		{name: "no limit", body: map[string]any{"skus": []string{"1"}}, status: http.StatusBadRequest},
		{name: "a limit over a thousand", body: map[string]any{"limit": 1001, "skus": []string{"1"}}, status: http.StatusBadRequest},
		{name: "a thousand and one skus", body: map[string]any{"limit": 10, "skus": many}, status: http.StatusBadRequest},
		{name: "a thousand skus", body: map[string]any{"limit": 10, "skus": many[:1000]}, status: http.StatusOK},
	}

	for _, tc := range cases {
		same(t, tc.name, r.call(pathOzonStock, tc.body).status, tc.status)
	}
}

type ozonWarehousesAnswer struct {
	Warehouses []struct {
		WarehouseID   int64  `json:"warehouse_id"`
		Name          string `json:"name"`
		IsActive      bool   `json:"is_active"`
		WarehouseType string `json:"warehouse_type"`
	} `json:"warehouses"`
}

func TestOzonsWarehousesAreNamedByTheControlCallsThatSetTheirStock(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	ids, _ := r.threeProducts()

	var none ozonWarehousesAnswer

	r.answer(pathOzonWarehouses, map[string]any{}, &none)
	same(t, "Ozon's warehouses before any stock", len(none.Warehouses), 0)

	r.control("stock/ozon", map[string]any{"warehouse_id": 20002, "name": "Тверь", "product_id": ids[0], "present": 1}, nil)
	r.control("stock/ozon", map[string]any{"warehouse_id": 20001, "name": "Хоругвино", "product_id": ids[0], "present": 1}, nil)
	r.control("stock/ozon", map[string]any{"warehouse_id": 20001, "product_id": ids[1], "present": 1}, nil)

	var out ozonWarehousesAnswer

	r.answer(pathOzonWarehouses, map[string]any{}, &out)

	if len(out.Warehouses) != 2 || out.Warehouses[0].WarehouseID != 20002 || out.Warehouses[0].Name != "Тверь" || !out.Warehouses[0].IsActive ||
		out.Warehouses[1].WarehouseID != 20001 || out.Warehouses[1].Name != "Хоругвино" {
		t.Fatalf("Ozon's warehouses: %+v, want the two named ones in the order they came", out.Warehouses)
	}
}

func TestTheStockControlCallsRefuseWhatTheyCannotUse(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	ids, _ := r.threeProducts()

	cases := []struct {
		name string
		path string
		body map[string]any
	}{
		{name: "an unknown product", path: "stock/seller", body: map[string]any{"warehouse_id": 1001, "product_id": 1, "present": 1}},
		{name: "an unknown seller's warehouse", path: "stock/seller", body: map[string]any{"warehouse_id": 4040, "product_id": ids[0], "present": 1}},
		{name: "a negative number", path: "stock/seller", body: map[string]any{"warehouse_id": 1001, "product_id": ids[0], "present": -1}},
		{name: "an unknown product at Ozon", path: "stock/ozon", body: map[string]any{"warehouse_id": 20001, "name": "N", "product_id": 1, "present": 1}},
		{name: "a new warehouse of Ozon without a name", path: "stock/ozon", body: map[string]any{"warehouse_id": 20001, "product_id": ids[0], "present": 1}},
		{name: "a warehouse number of no use", path: "stock/ozon", body: map[string]any{"warehouse_id": 0, "name": "N", "product_id": ids[0], "present": 1}},
		{name: "reserved above present at Ozon", path: "stock/ozon", body: map[string]any{"warehouse_id": 20001, "name": "N", "product_id": ids[0], "present": 1, "reserved": 2}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { r.forTest(t).controlRefused(tc.path, tc.body) })
	}
}

func TestEveryNewMethodIsPostedAndAnswersOnlyAKeyThatMayCallIt(t *testing.T) {
	t.Parallel()

	for _, path := range []string{pathProductList, pathSellerStock, pathOzonStock, pathOzonWarehouses} {
		r := newReadyRig(t)
		r.control("setup", map[string]any{"roles": []map[string]any{{"name": "Custom", "methods": []string{"/v2/warehouse/list"}}}}, nil)

		refused(t, r.call(path, map[string]any{}), http.StatusForbidden, "Api-Key is missing a required role for a method")
		same(t, path+" by GET", r.send(http.MethodGet, path, r.keyHeaders(), "").status, http.StatusMethodNotAllowed)

		r.control("setup", map[string]any{"roles": []map[string]any{{"name": "Custom", "methods": []string{path}}}}, nil)
		same(t, path+" with its own role", r.call(path, map[string]any{"limit": 10, "warehouse_id": 1001, "skus": []string{"1"}}).status, http.StatusOK)
	}
}

func TestASetupCanMakeThePagesOfTheStockMethodsSmallerAndNeverLargerThanTheLimitAsked(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	ids, skus := r.threeProducts()
	r.control("setup", map[string]any{"stock_page": 2}, nil)

	for _, id := range ids {
		r.control("stock/seller", map[string]any{"warehouse_id": 1001, "product_id": id, "present": 1}, nil)
		r.control("stock/ozon", map[string]any{"warehouse_id": 20001, "name": "Хоругвино", "product_id": id, "present": 1}, nil)
	}

	var seller sellerStockAnswer

	var ozonStock ozonStockAnswer

	r.answer(pathSellerStock, map[string]any{"warehouse_id": 1001, "limit": 1000}, &seller)
	r.answer(pathOzonStock, map[string]any{"limit": 1000, "skus": []string{strconv.FormatInt(skus[0], 10), strconv.FormatInt(skus[1], 10), strconv.FormatInt(skus[2], 10)}}, &ozonStock)

	if len(seller.Stocks) != 2 || !seller.HasNext || len(ozonStock.Products) != 2 || !ozonStock.HasNext {
		t.Fatalf("pages of %d and %d rows (has_next %v and %v), want 2 and 2 with more to come", len(seller.Stocks), len(ozonStock.Products), seller.HasNext, ozonStock.HasNext)
	}

	r.controlRefused("setup", map[string]any{"stock_page": 1001})
	r.controlRefused("setup", map[string]any{"stock_page": -1})
}
