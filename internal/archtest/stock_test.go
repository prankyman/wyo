package archtest_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The generator lists of Wildberries' two files that the stock reads (Plan 9): an operation's Go name is its id with a
// capital first letter.
var (
	wildberriesItems     = generator{config: "wildberries-items", client: "wildberries/wbapi/items/items", goName: capitalFirst}
	wildberriesAnalytics = generator{config: "wildberries-analytics", client: "wildberries/wbapi/analytics/analytics", goName: capitalFirst}
)

func capitalFirst(op string) string { return strings.ToUpper(op[:1]) + op[1:] }

// The methods that write a marketplace's stock or change its products. wyo only reads stock and products (the maintainer,
// 2026-11-29: «WYO now only reads and analyzes»), so none of them is ever generated.
var (
	wildberriesStockWrites = []string{
		"putV3StocksWarehouseId", "deleteV3StocksWarehouseId", "postV2CardsUpdate", "postV2CardsMoveNm", "postV2CardsDeleteTrash",
		"postV2CardsRecover", "postV2CardsUpload", "postV2CardsUploadAdd",
	}
	ozonStockWrites = []string{
		"ProductAPI_ProductsStocksV2", "ProductAPI_ImportProductsV3", "ProductAPI_ProductUpdateOfferID", "ProductAPI_ImportProductsPrices",
		"ProductAPI_ProductArchive", "ProductAPI_DeleteProducts",
	}
	yandexStockWrites = []string{
		"updateStocks", "updateStocksOnPartnerWarehouses", "updateOfferMappings", "updateOfferContent", "addOffersToArchive",
		"deleteOffersFromArchive", "deleteOffers",
	}
	// Мегамаркет's Assortment file (api/megamarket/README.md): the card's saving, and the prices and the stock written by the
	// seller's article or by Мегамаркет's number, in both versions.
	megamarketStockWrites = []string{
		"post-api-merchant-integration-assortment-v1-card-save",
		"post-api-merchant-integration-assortmen-v1-price-updateByOfferId",
		"post-api-merchant-integration-assortmen-v1-price-update-by-goods-id",
		"post-api-merchant-integration-assortmen-v2-price-update-by-goods-id",
		"post-api-merchant-integration-assortmen-v2-price-updateByOfferId",
		"post-api-merchant-integration-assortmen-v1-stock-update-by-offer-id",
		"post-api-merchant-integration-assortmen-v1-stock-update-by-goods-id",
		"post-api-merchant-integration-assortmen-v2-stock-update-by-offer-id",
		"post-api-merchant-integration-assortmen-v2-stock-update-by-goods-id",
	}
)

func TestNoWritingMethodOfStockOrProductsIsGeneratedInThisRepository(t *testing.T) {
	t.Parallel()

	wildberriesItems.neverListed(t, wildberriesStockWrites, "a method that writes Wildberries' stock or changes a card")
	ozon.neverListed(t, ozonStockWrites, "a method that writes Ozon's stock or changes a product")
	yandex.neverListed(t, yandexStockWrites, "a method that writes Яндекс Маркет's stock or changes an offer")
	megamarketAssortment.neverListed(t, megamarketStockWrites, "a method that writes Мегамаркет's stock or prices or changes a card")
}

func TestTheGeneratorsListsOfWildberriesStockNameExactlyTheMethodsThePlansNeed(t *testing.T) {
	t.Parallel()

	wildberriesItems.listsExactly(t, []string{"getV3Warehouses", "getV3Offices", "postV2GetCardsList", "postV3StocksWarehouseId"})
	wildberriesAnalytics.listsExactly(t, []string{"postV1StocksReportWbWarehouses"})
}

// TestTheProductDetailsOfOzonAndYandexMarketAreReadByOneFunctionEach: the catalogue and the lines of an order read a
// product's details through the same function of the adapter, so there is one reading of them (Plan 9, sections C and D).
func TestTheProductDetailsOfOzonAndYandexMarketAreReadByOneFunctionEach(t *testing.T) {
	t.Parallel()

	for _, c := range []struct{ adapter, call string }{
		{adapter: "ozon", call: ".ProductAPIGetProductInfoListWithResponse("},
		{adapter: "yandex", call: ".GetOfferMappingsWithResponse("},
	} {
		files, err := filepath.Glob(moduleRoot + "/internal/marketplace/" + c.adapter + "/*.go")
		if err != nil || len(files) == 0 {
			t.Fatalf("the files of %s: %v, %v", c.adapter, files, err)
		}

		calls := 0

		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}

			raw, err := os.ReadFile(file) //nolint:gosec // G304: a file of this repository found by a glob of this test
			if err != nil {
				t.Fatalf("read %s: %v", file, err)
			}

			calls += strings.Count(string(raw), c.call)
		}

		if calls != 1 {
			t.Errorf("%s calls %s %d times: one function reads the product details for the catalogue and for an order's lines",
				c.adapter, strings.Trim(c.call, ".("), calls)
		}
	}
}
