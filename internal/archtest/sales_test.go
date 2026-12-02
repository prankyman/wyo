package archtest_test

import "testing"

// The generator list of Wildberries' reports file: the sales list (Plan 10) and the orders' list of the marketplace's own
// warehouses (Plan 3).
var wildberriesReports = generator{config: "wildberries-reports", client: "wildberries/wbapi/reports/reports", goName: capitalFirst}

// The methods that decide a return, cancel or make one, or write a price or a discount (Plan 10). wyo only reads sales,
// returns and prices (rule 7 of the plan: «Nothing is written to a marketplace, ever: no return decided, no price
// changed»), so none of them is ever generated.
var (
	wildberriesSalesWrites = []string{
		"postV2UploadTaskClubDiscount", "patchV3FbsSettingsAutoreturns", "postV3FbsSettingsAutoreturnsItems",
		"patchV3FbsSettingsAutoreturnsItems",
	}
	ozonSalesWrites = []string{
		"ProductAPI_ImportProductsPrices", "ProductAPI_ProductUpdateDiscount", "promos_task_approve", "promos_task_decline",
		"returnPassCreate", "returnPassUpdate", "returnPassDelete", "ReturnsAPI_ReturnsRfbsActionSet", "UtilizationUpdate",
		"ReturnAPI_GiveoutBarcodeReset", "ProductAPI_SetProductStairwayDiscountByQuantity", "SellerActionsCreateDiscount",
		"SellerActionsCreateDiscountWithCondition", "SellerActionsCreateMultiLevelDiscount", "SellerActionsUpdateDiscount",
		"SellerActionsUpdateDiscountWithCondition", "SellerActionsUpdateMultiLevelDiscount",
	}
	yandexSalesWrites = []string{
		"setReturnDecision", "submitReturnDecision", "createReturn", "cancelReturn", "updatePrices", "updateBusinessPrices",
		"confirmBusinessPrices", "confirmCampaignPrices",
	}
)

func TestNoWritingMethodOfSalesOrReturnsIsGeneratedInThisRepository(t *testing.T) {
	t.Parallel()

	wildberriesReports.neverListed(t, wildberriesSalesWrites, "a method that writes Wildberries' prices or returns")
	wildberriesItems.neverListed(t, wildberriesSalesWrites, "a method that writes Wildberries' prices or returns")
	ozon.neverListed(t, ozonSalesWrites, "a method that writes Ozon's prices, discounts or returns")
	yandex.neverListed(t, yandexSalesWrites, "a method that decides a return or writes a price at Яндекс Маркет")
}

func TestTheGeneratorsListOfWildberriesReportsNamesExactlyTheMethodsThePlansNeed(t *testing.T) {
	t.Parallel()

	wildberriesReports.listsExactly(t, []string{"getV1SupplierOrders", "getV1SupplierSales"})
}
