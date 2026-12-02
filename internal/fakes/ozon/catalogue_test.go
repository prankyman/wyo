package ozon_test

import (
	"net/http"
	"strconv"
	"testing"
)

// The methods of the catalogue and the stock that wyo reads (Plan 9). None of them is written to.
const (
	pathProductList    = "/v3/product/list"
	pathSellerStock    = "/v1/product/info/warehouse/stocks"
	pathOzonStock      = "/v1/product/info/stocks-by-warehouse/fbo"
	pathOzonWarehouses = "/v1/warehouse/ozon/list"
)

type listItemAnswer struct {
	ProductID    int64  `json:"product_id"`
	OfferID      string `json:"offer_id"`
	SKU          int64  `json:"sku"`
	Archived     bool   `json:"archived"`
	HasFBOStocks bool   `json:"has_fbo_stocks"`
	HasFBSStocks bool   `json:"has_fbs_stocks"`
}

type productListAnswer struct {
	Result struct {
		Items      []listItemAnswer `json:"items"`
		LastID     string           `json:"last_id"`
		TotalItems int64            `json:"total_items"`
		Total      *int64           `json:"total"`
	} `json:"result"`
}

// addProduct makes a product of the seller's catalogue with the control call and gives its number.
func (r *rig) addProduct(spec map[string]any) (productID, sku int64) {
	r.t.Helper()

	var out struct {
		ProductID int64 `json:"product_id"`
		SKU       int64 `json:"sku"`
	}

	r.control("products", spec, &out)

	if out.ProductID == 0 || out.SKU == 0 {
		r.t.Fatalf("the control call gave %+v: want the product's number and SKU", out)
	}

	return out.ProductID, out.SKU
}

func TestTheProductListGivesThePagesByLastIDAndEndsWithAnEmptyPage(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		total int
		limit int
		pages []int
	}{
		{name: "everything on one page", total: 3, limit: 1000, pages: []int{3, 0}},
		{name: "one at a time", total: 3, limit: 1, pages: []int{1, 1, 1, 0}},
		{name: "a short last page", total: 5, limit: 2, pages: []int{2, 2, 1, 0}},
		{name: "no products", total: 0, limit: 10, pages: []int{0}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newReadyRig(t)
			r.control("setup", map[string]any{"products": []map[string]any{}}, nil)

			for i := range tc.total {
				r.addProduct(map[string]any{"offer_id": "ART-" + strconv.Itoa(i), "name": "Product " + strconv.Itoa(i)})
			}

			lastID := ""

			var sizes []int

			for range tc.pages {
				var out productListAnswer

				r.answer(pathProductList, map[string]any{"limit": tc.limit, "last_id": lastID, "filter": map[string]any{"visibility": "ALL"}}, &out)

				sizes = append(sizes, len(out.Result.Items))

				// A page with products always names the last one it holds; the page after the end is empty and names none (the
				// end marker is not documented by Ozon, so the fake gives the one that costs the reader one more request).
				if (len(out.Result.Items) > 0) != (out.Result.LastID != "") {
					t.Fatalf("a page of %d products has last_id %q", len(out.Result.Items), out.Result.LastID)
				}

				// «total» is switched off on 2026-12-07 (the description file); the fake no longer answers it, so a reader that
				// still reads it finds nothing. «total_items» is answered: the number of the products the request matches.
				if out.Result.Total != nil || out.Result.TotalItems != int64(tc.total) {
					t.Fatalf("the fake answers total %v and total_items %d, want no total and %d", out.Result.Total, out.Result.TotalItems, tc.total)
				}

				lastID = out.Result.LastID
			}

			for i, size := range sizes {
				same(t, "the size of page "+strconv.Itoa(i+1), size, tc.pages[i])
			}
		})
	}
}

func TestTheProductListGivesTheNumbersOfEveryProductAndAskedForOnlyTheArchivedOnesByVisibility(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.control("setup", map[string]any{"products": []map[string]any{}}, nil)

	live, liveSKU := r.addProduct(map[string]any{"offer_id": "LIVE", "name": "Live"})
	old, _ := r.addProduct(map[string]any{"offer_id": "OLD", "name": "Old", "archived": true})

	var all, archived productListAnswer

	r.answer(pathProductList, map[string]any{"limit": 100, "filter": map[string]any{"visibility": "ALL"}}, &all)
	r.answer(pathProductList, map[string]any{"limit": 100, "filter": map[string]any{"visibility": "ARCHIVED"}}, &archived)

	// «ALL — все товары, кроме архивных» (the description file).
	if len(all.Result.Items) != 1 || all.Result.Items[0].ProductID != live || all.Result.Items[0].OfferID != "LIVE" ||
		all.Result.Items[0].SKU != liveSKU || all.Result.Items[0].Archived {
		t.Fatalf("ALL gave %+v, want the live product only", all.Result.Items)
	}

	if len(archived.Result.Items) != 1 || archived.Result.Items[0].ProductID != old || !archived.Result.Items[0].Archived {
		t.Fatalf("ARCHIVED gave %+v, want the archived product only", archived.Result.Items)
	}

	// Without a visibility the list is the default: ALL.
	var none productListAnswer

	r.answer(pathProductList, map[string]any{"limit": 100}, &none)
	same(t, "products of a request without a visibility", len(none.Result.Items), 1)

	same(t, "an unknown visibility", r.call(pathProductList, map[string]any{"limit": 10, "filter": map[string]any{"visibility": "SHINY"}}).status, http.StatusBadRequest)
}

func TestTheProductListSaysWhichProductsHaveStock(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.control("setup", map[string]any{"products": []map[string]any{}}, nil)

	id, _ := r.addProduct(map[string]any{"offer_id": "A", "name": "A"})
	r.addProduct(map[string]any{"offer_id": "B", "name": "B"})
	r.control("stock/seller", map[string]any{"warehouse_id": 1001, "product_id": id, "present": 4, "reserved": 1}, nil)

	var out productListAnswer

	r.answer(pathProductList, map[string]any{"limit": 100}, &out)

	if len(out.Result.Items) != 2 || !out.Result.Items[0].HasFBSStocks || out.Result.Items[0].HasFBOStocks || out.Result.Items[1].HasFBSStocks {
		t.Fatalf("the list says %+v: want stock in a seller's warehouse for the first product only", out.Result.Items)
	}
}

func TestTheProductListRefusesALimitOutsideOneToAThousand(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	same(t, "1000", r.call(pathProductList, map[string]any{"limit": 1000}).status, http.StatusOK)
	same(t, "1001", r.call(pathProductList, map[string]any{"limit": 1001}).status, http.StatusBadRequest)
	same(t, "negative", r.call(pathProductList, map[string]any{"limit": -1}).status, http.StatusBadRequest)
}

func TestASetupCanMakeTheProductListsPageSmallerAndNeverLargerThanTheLimitAsked(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.control("setup", map[string]any{"products": []map[string]any{}, "product_page": 2}, nil)

	for i := range 3 {
		r.addProduct(map[string]any{"offer_id": "ART-" + strconv.Itoa(i), "name": "N"})
	}

	var first, second productListAnswer

	r.answer(pathProductList, map[string]any{"limit": 1000}, &first)
	r.answer(pathProductList, map[string]any{"limit": 1000, "last_id": first.Result.LastID}, &second)

	if len(first.Result.Items) != 2 || len(second.Result.Items) != 1 {
		t.Fatalf("pages of %d and %d products, want 2 and 1", len(first.Result.Items), len(second.Result.Items))
	}

	var one productListAnswer

	r.answer(pathProductList, map[string]any{"limit": 1}, &one)
	same(t, "a limit smaller than the page", len(one.Result.Items), 1)

	r.controlRefused("setup", map[string]any{"product_page": 1001})
	r.controlRefused("setup", map[string]any{"product_page": -1})
}

func TestAProductAddedAndRemovedByControlCallsIsInTheCatalogueAndOutOfIt(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.control("setup", map[string]any{"products": []map[string]any{}}, nil)

	id, sku := r.addProduct(map[string]any{"offer_id": "NEW", "name": "Новый", "barcodes": []string{"4600000000099"}})
	other, otherSKU := r.addProduct(map[string]any{"offer_id": "SECOND", "name": "Второй"})

	if id == other || sku == otherSKU {
		t.Fatalf("two products got the same numbers: %d/%d and %d/%d", id, sku, other, otherSKU)
	}

	var info productsAnswer

	r.answer(pathProducts, map[string]any{"product_id": []string{strconv.FormatInt(id, 10)}}, &info)

	if len(info.Items) != 1 || info.Items[0].Name != "Новый" || info.Items[0].SKU != sku || len(info.Items[0].Barcodes) != 1 || info.Items[0].IsArchived {
		t.Fatalf("the details of the new product: %+v", info.Items)
	}

	r.control("stock/seller", map[string]any{"warehouse_id": 1001, "product_id": id, "present": 3}, nil)
	r.control("products/remove", map[string]any{"product_id": id}, nil)

	var list productListAnswer

	r.answer(pathProductList, map[string]any{"limit": 100}, &list)

	if len(list.Result.Items) != 1 || list.Result.Items[0].ProductID != other {
		t.Fatalf("after the removal the list holds %+v", list.Result.Items)
	}

	var stock sellerStockAnswer

	r.answer(pathSellerStock, map[string]any{"warehouse_id": 1001, "limit": 10}, &stock)
	same(t, "stock rows of a removed product", len(stock.Stocks), 0)

	r.controlRefused("products/remove", map[string]any{"product_id": id})
	r.controlRefused("products", map[string]any{"name": "No article"})
	r.controlRefused("products", map[string]any{"offer_id": "SECOND", "name": "The article is taken"})
}

func TestProductInfoSaysWhetherAProductIsArchived(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.control("setup", map[string]any{"products": []map[string]any{
		{"sku": 5001, "offer_id": "ART-1", "name": "One", "archived": true}, {"sku": 5002, "offer_id": "ART-2", "name": "Two"},
	}}, nil)

	var out productsAnswer

	r.answer(pathProducts, map[string]any{"sku": []string{"5001", "5002"}}, &out)

	if len(out.Items) != 2 || !out.Items[0].IsArchived || out.Items[1].IsArchived {
		t.Fatalf("the details %+v: want the first archived and the second not", out.Items)
	}
}
