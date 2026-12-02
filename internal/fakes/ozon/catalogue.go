package ozon

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
	"github.com/prankyman/wyo/internal/marketplace/ozon/ozonapi"
)

// The catalogue of the seller: the list of its products (/v3/product/list) and the control calls that add a product to it and
// take one out. The details of a product (name, barcodes, is_archived) are /v3/product/info/list, in general.go.

// largestProductListPage is the largest page of /v3/product/list: «Минимум — 1, максимум — 1000» (the description file).
const largestProductListPage = 1000

// productSKUBase is where the fake's numbering of the SKU of a product it makes itself begins. The fake's choice: Ozon's SKUs are
// its own.
const productSKUBase = 900_000_000

// The visibilities of /v3/product/list the fake knows: «ALL — все товары, кроме архивных» and «ARCHIVED — товары в архиве» (the
// description file). The other values of the file are refused: the fake keeps no state for them.
const (
	visibilityAll      = "ALL"
	visibilityArchived = "ARCHIVED"
)

type productListRequest struct {
	Filter struct {
		OfferID    []string `json:"offer_id"`
		ProductID  []string `json:"product_id"`
		SKUs       []string `json:"skus"`
		Visibility string   `json:"visibility"`
	} `json:"filter"`
	LastID string `json:"last_id"`
	Limit  int64  `json:"limit"`
}

// /v3/product/list (ProductAPI_GetProductList): «Метод для получения списка всех товаров». By an identifier (offer_id, product_id or
// skus) the answer holds the products named, whatever their visibility; otherwise it holds the products of the visibility asked
// (ALL when left out), page by page, the page after last_id. Each item says whether the product has stock in a seller's warehouse
// and in Ozon's (has_fbs_stocks, has_fbo_stocks). How the end of the list is shown is not documented (OZC gap): the fake names the
// last product of every page in last_id, so the page after the end is empty and names none, which is the end that costs a reader
// one more request. «total» is switched off on 2026-12-07 and the fake never answers it; total_items is the number of products
// the request matches.
func (c *call) productList() {
	var req productListRequest
	if !c.body(&req) {
		return
	}

	size, ok := c.pageSize(req.Limit, largestProductListPage, false)
	if !ok {
		return
	}

	if c.st.productPage > 0 {
		size = min(size, c.st.productPage)
	}

	matching, err := c.st.productsOfList(req)
	if err != nil {
		badRequest(c.w, err.Error())

		return
	}

	page, _, err := paged(matching, func(p product) int { return int(p.id) }, req.LastID, size)
	if err != nil {
		badRequest(c.w, err.Error())

		return
	}

	items := make([]ozonapi.Productv3GetProductListResponseItem, len(page))

	for i, p := range page {
		items[i] = ozonapi.Productv3GetProductListResponseItem{
			ProductId: new(p.id), OfferId: new(p.OfferID), Sku: new(p.SKU), Archived: new(p.Archived),
			HasFbsStocks: new(c.st.sellerStock.hasStock(p.id)), HasFboStocks: new(c.st.ozonStock.hasStock(p.id)),
		}
	}

	last := ""
	if len(page) > 0 {
		last = strconv.FormatInt(page[len(page)-1].id, 10)
	}

	c.json(http.StatusOK, ozonapi.Productv3GetProductListResponse{
		Result: &ozonapi.Productv3GetProductListResponseResult{Items: items, LastId: &last, TotalItems: new(int64(len(matching)))},
	})
}

// productsOfList are the products a request of the list matches, in the order of their numbers.
func (st *state) productsOfList(req productListRequest) ([]product, error) {
	named := len(req.Filter.OfferID)+len(req.Filter.ProductID)+len(req.Filter.SKUs) > 0

	visibility := req.Filter.Visibility
	if visibility == "" {
		visibility = visibilityAll
	}

	if !named && visibility != visibilityAll && visibility != visibilityArchived {
		return nil, fmt.Errorf("the fake knows the visibilities %s and %s only, got %q", visibilityAll, visibilityArchived, visibility)
	}

	var out []product

	for _, p := range st.products {
		switch {
		case named:
			if !slices.Contains(req.Filter.OfferID, p.OfferID) && !slices.Contains(req.Filter.ProductID, strconv.FormatInt(p.id, 10)) &&
				!slices.Contains(req.Filter.SKUs, strconv.FormatInt(p.SKU, 10)) {
				continue
			}
		case p.Archived != (visibility == visibilityArchived):
			continue
		}

		out = append(out, p)
	}

	return out, nil
}

type addProductRequest struct {
	OfferID  string   `json:"offer_id"`
	Name     string   `json:"name"`
	Barcodes []string `json:"barcodes"`
	Archived bool     `json:"archived"`
	// SKU is Ozon's SKU of the product; left out, the fake gives the next one.
	SKU int64 `json:"sku"`
}

// addProduct puts a product at the end of the catalogue and gives the number and the SKU it got.
func (st *state) addProduct(in addProductRequest) (id, sku int64, err error) {
	if in.OfferID == "" {
		return 0, 0, errors.New("a product needs an offer_id, the seller's article")
	}

	id, sku = int64(productNumberBase), int64(productSKUBase)

	for _, p := range st.products {
		if p.OfferID == in.OfferID {
			return 0, 0, fmt.Errorf("the article %q is the article of another product", in.OfferID)
		}

		if in.SKU != 0 && p.SKU == in.SKU {
			return 0, 0, fmt.Errorf("the SKU %d is the SKU of another product", in.SKU)
		}

		id, sku = max(id, p.id), max(sku, p.SKU)
	}

	if in.SKU < 0 {
		return 0, 0, fmt.Errorf("the SKU %d is not a positive number", in.SKU)
	}

	id++

	if in.SKU != 0 {
		sku = in.SKU
	} else {
		sku++
	}

	st.products = append(st.products, product{
		SKU: sku, OfferID: in.OfferID, Name: in.Name, Barcodes: slices.Clone(in.Barcodes), Archived: in.Archived, id: id,
	})

	return id, sku, nil
}

type removeProductRequest struct {
	ProductID int64 `json:"product_id"`
}

// removeProduct takes a product out of the catalogue, with every number of stock it had.
func (st *state) removeProduct(in removeProductRequest) error {
	at := slices.IndexFunc(st.products, func(p product) bool { return p.id == in.ProductID })
	if at < 0 {
		return fmt.Errorf("the product %d is not in the catalogue", in.ProductID)
	}

	st.products = slices.Delete(st.products, at, at+1)
	st.dropStockOf(in.ProductID)

	return nil
}

// productOf finds a product by its number.
func (st *state) productOf(id int64) (product, bool) {
	if at, found := st.productAt[id]; found && at < len(st.products) && st.products[at].id == id {
		return st.products[at], true
	}

	st.productAt = make(map[int64]int, len(st.products))
	for i, p := range st.products {
		st.productAt[p.id] = i
	}

	if at, found := st.productAt[id]; found {
		return st.products[at], true
	}

	return product{}, false
}

// catalogueControlRoutes are the control calls of the catalogue, besides setup's `products` and `product_page`:
//
//	POST /__control/products         a new product at the end of the catalogue: offer_id (required, used once), name, barcodes,
//	                                 archived, sku (the next number when left out); answers {"status": "ok", "product_id", "sku"}
//	POST /__control/products/remove  product_id: the product leaves the catalogue with all its stock
func (s *Server) catalogueControlRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /__control/products", func(w http.ResponseWriter, r *http.Request) {
		var in addProductRequest
		if !fakekit.ControlBody(w, r, &in) {
			return
		}

		var (
			id, sku int64
			err     error
		)

		s.kit.Use(s.kit.KeyOf(r), func(st *state) { id, sku, err = st.addProduct(in) })

		if err != nil {
			fakekit.ControlError(w, http.StatusBadRequest, err.Error())

			return
		}

		fakekit.JSON(w, http.StatusOK, map[string]any{"status": "ok", "product_id": id, "sku": sku})
	})
	mux.HandleFunc("POST /__control/products/remove", controlCall(s, (*state).removeProduct))
}
