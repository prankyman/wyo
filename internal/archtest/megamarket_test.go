package archtest_test

import "testing"

// The methods of Мегамаркет's DBS and C&C files that change an order or a shop (api/megamarket/README.md). The wyo server only
// reads (Plan 15), so none of them is ever generated. order/new and order/cancel are the ones Мегамаркет itself calls on the
// seller's own system; task/info is the result of a shop import.
var (
	megamarketOrderWrites = []string{
		"post-api-market-v1-order-service-order-new", "post-api-market-v1-order-service-order-cancel",
		"post-api-market-v1-order-service-order-cancel-result", "post-api-market-v1-order-service-order-packing",
		"post-api-market-v1-order-service-order-close", "post-api-market-v1-order-service-order-reject",
		"post-api-market-v1-order-service-order-confirm", "post-order-return",
	}
	megamarketShopWrites = []string{
		"post-api-merchant-integration-cc-v1-store-import", "post-api-merchant-integration-cc-v1-store-edit",
		"post-api-merchant-integration-cc-v1-store-state-edit", "post-api-merchant-integration-cc-v1-task-info",
	}
)

func TestNoWritingMethodOfAnOrderOrAShopIsGeneratedForMegamarket(t *testing.T) {
	t.Parallel()

	megamarketOrders.neverListed(t, megamarketOrderWrites, "a method that changes a shipment at Мегамаркет")
	megamarketStores.neverListed(t, megamarketOrderWrites, "a method that changes a shipment at Мегамаркет")
	megamarketStores.neverListed(t, megamarketShopWrites, "a method that adds, edits or switches a shop at Мегамаркет")
}

func TestTheGeneratorsListsOfMegamarketNameExactlyTheSixMethodsThePlanReads(t *testing.T) {
	t.Parallel()

	megamarketOrders.listsExactly(t, []string{"post-order-search", "post-order-get"})
	megamarketStores.listsExactly(t, []string{"post-api-merchant-integration-cc-v1-store-find"})
	megamarketAssortment.listsExactly(t, []string{
		"post-api-merchant-integration-assortment-v1-card-get", "post-api-merchant-integration-assortmen-v1-product-getAttribute",
		"post-api-merchant-integration-assortmen-v1-stock-get",
	})
}
