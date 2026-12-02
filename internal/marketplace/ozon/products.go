package ozon

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/ozon/ozonapi"
)

// productsPage is how many products one request of the list asks for: «Минимум — 1, максимум — 1000» (STK O§4.1).
const productsPage = 1000

// The two passes of the catalogue. «ALL — все товары, кроме архивных» is the default of /v3/product/list, so the products the seller
// put into the archive come on a pass of their own, «ARCHIVED — товары в архиве» (the description file, STK O§4.1). The mark of
// a page says which pass it belongs to and where in it the next page starts: «<pass>|<last_id>».
const (
	passAll      = string(ozonapi.ALL)
	passArchived = string(ozonapi.ARCHIVED)
	markCut      = "|"
)

// productDetail is one product's details as /v3/product/info/list gives them.
type productDetail struct {
	ProductID string
	SKU       string
	Article   string
	Name      string
	Barcodes  []string
	Archived  bool
}

// detailKey says which of the three numbers a request of the product details names its products by.
type detailKey int

const (
	bySKU detailKey = iota
	byProductID
)

// productDetails is THE one reading of Ozon's product details, /v3/product/info/list («Получить информацию о товарах по
// идентификаторам»), used by the catalogue (its products' names, barcodes and SKUs, by product number) and by an order's lines
// (their products' barcodes, by SKU). At most 1000 numbers go in a request («не больше 1000 товаров по параметрам offer_id,
// product_id и sku в сумме», STK O§4.2); a longer list is cut. A number Ozon does not answer is missing from the answer.
func (a *Adapter) productDetails(ctx context.Context, conn marketplace.Conn, by detailKey, numbers []string) ([]productDetail, error) {
	client, err := a.client(conn)
	if err != nil {
		return nil, err
	}

	var details []productDetail

	err = adapterkit.EachPart(numbers, maxProducts, func(part []string) error {
		req := ozonapi.V3GetProductInfoListRequest{}
		if by == bySKU {
			req.Sku = &part
		} else {
			req.ProductId = &part
		}

		res, err := client.ProductAPIGetProductInfoListWithResponse(ctx, &ozonapi.ProductAPIGetProductInfoListParams{}, req)
		if err != nil {
			return err
		}

		if res.StatusCode() != http.StatusOK || res.JSON200 == nil {
			return refusalOf(res.StatusCode(), res.Body, categoryProduct)
		}

		for _, item := range adapterkit.Value(res.JSON200.Items) {
			details = append(details, productDetail{
				ProductID: adapterkit.Number(item.Id), SKU: adapterkit.Number(item.Sku), Article: adapterkit.Value(item.OfferId),
				Name: adapterkit.Value(item.Name), Barcodes: adapterkit.Value(item.Barcodes), Archived: adapterkit.Value(item.IsArchived),
			})
		}

		return nil
	})

	return details, err
}

// levelMissing says Ozon refused a call because the key lacks the role of its method. A reading whose category the key's list
// of methods said was open meets it only when that list and Ozon's own check differ; the reading then ends with nothing, as one
// of a key that lacks the category does, and the journal holds the refused call.
func levelMissing(err error) bool {
	var refusal *marketplace.Refusal

	return errors.As(err, &refusal) && refusal.Code == codeAccessLevelMissing
}

// Products implements marketplace.ProductReader: the whole catalogue, a page at a time (no ProductChanges: Ozon has no list of the
// products changed since). A page is one page of /v3/product/list (the product number, the article, the SKU and whether the product
// is archived; never its field «total», which Ozon switches off on 2026-12-07) and the details of its products from
// /v3/product/info/list (the name, the barcodes, the SKU, is_archived). The end of the list is not documented (STK O§8 gap 9), so
// a pass ends at the first page with no products, or with no last_id, or with the last_id it was asked from. A key without the
// category of the list or of the details reads an empty last page.
func (a *Adapter) Products(ctx context.Context, conn marketplace.Conn, mark string) (marketplace.ProductPage, error) {
	if conn.Lacks(categoryProductList) || conn.Lacks(categoryProduct) {
		return marketplace.ProductPage{Done: true}, nil
	}

	pass, lastID, err := parseMark(mark)
	if err != nil {
		return marketplace.ProductPage{}, err
	}

	items, next, err := a.productList(ctx, conn, pass, lastID)
	if err != nil {
		if levelMissing(err) {
			return marketplace.ProductPage{Done: true}, nil
		}

		return marketplace.ProductPage{}, err
	}

	products, err := a.catalogued(ctx, conn, items)
	if err != nil {
		if levelMissing(err) {
			return marketplace.ProductPage{Done: true}, nil
		}

		return marketplace.ProductPage{}, err
	}

	switch {
	case len(items) > 0 && next != "" && next != lastID:
		return marketplace.ProductPage{Products: products, Mark: pass + markCut + next}, nil
	case pass == passAll:
		return marketplace.ProductPage{Products: products, Mark: passArchived + markCut}, nil
	default:
		return marketplace.ProductPage{Products: products, Done: true}, nil
	}
}

// parseMark reads the mark of a page: empty is the first page of the first pass.
func parseMark(mark string) (pass, lastID string, err error) {
	if mark == "" {
		return passAll, "", nil
	}

	pass, lastID, found := strings.Cut(mark, markCut)
	if !found || (pass != passAll && pass != passArchived) {
		return "", "", fmt.Errorf("ozon: %q is not a mark this adapter gave for the catalogue", mark)
	}

	return pass, lastID, nil
}

// listAnswer is the answer of /v3/product/list as it is read here. The description file leaves the type of `items` out of the
// schema, so the generated answer holds them as an untyped value; they are read from the body with the generated type of one item.
type listAnswer struct {
	Result struct {
		Items  []ozonapi.Productv3GetProductListResponseItem `json:"items"`
		LastID string                                        `json:"last_id"`
	} `json:"result"`
}

// productList reads one page of the list of a pass, from last_id, and gives its items and the last_id to ask the next page from.
func (a *Adapter) productList(ctx context.Context, conn marketplace.Conn, pass, lastID string) ([]ozonapi.Productv3GetProductListResponseItem, string, error) {
	client, err := a.client(conn)
	if err != nil {
		return nil, "", err
	}

	visibility, limit := ozonapi.Productv3GetProductListRequestFilterFilterVisibility(pass), int64(productsPage)

	res, err := client.ProductAPIGetProductListWithResponse(ctx, &ozonapi.ProductAPIGetProductListParams{}, ozonapi.Productv3GetProductListRequest{
		Filter: &ozonapi.Productv3GetProductListRequestFilter{Visibility: &visibility}, LastId: &lastID, Limit: &limit,
	})
	if err != nil {
		return nil, "", err
	}

	if res.StatusCode() != http.StatusOK {
		return nil, "", refusalOf(res.StatusCode(), res.Body, categoryProductList)
	}

	var answer listAnswer
	if err := json.Unmarshal(res.Body, &answer); err != nil {
		return nil, "", fmt.Errorf("ozon: the list of products cannot be read: %w", err)
	}

	return answer.Result.Items, answer.Result.LastID, nil
}

// catalogued makes the products of a page of the list: the list gives the numbers, the article and whether it is archived, the
// details give the name, the barcodes and the SKU. A product whose details Ozon does not answer stays with what the list gave.
func (a *Adapter) catalogued(ctx context.Context, conn marketplace.Conn, items []ozonapi.Productv3GetProductListResponseItem) ([]marketplace.Product, error) {
	ids := make([]string, 0, len(items))

	for _, item := range items {
		if item.ProductId != nil {
			ids = append(ids, number(*item.ProductId))
		}
	}

	if len(ids) == 0 {
		return nil, nil
	}

	details, err := a.productDetails(ctx, conn, byProductID, ids)
	if err != nil {
		return nil, err
	}

	byID := make(map[string]productDetail, len(details))
	for _, d := range details {
		byID[d.ProductID] = d
	}

	products := make([]marketplace.Product, 0, len(ids))

	for _, item := range items {
		if item.ProductId == nil {
			continue
		}

		id := number(*item.ProductId)
		d := byID[id]

		products = append(products, marketplace.Product{
			Number: id, Card: firstOf(d.SKU, adapterkit.Number(item.Sku)), Article: firstOf(adapterkit.Value(item.OfferId), d.Article),
			Name: d.Name, Barcodes: d.Barcodes, Archived: adapterkit.Value(item.Archived) || d.Archived,
		})
	}

	return products, nil
}

// firstOf is the first text that is not empty.
func firstOf(texts ...string) string {
	for _, t := range texts {
		if t != "" {
			return t
		}
	}

	return ""
}
