package archtest_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// The generator list of Wildberries' file of its own warehouses' deliveries (Plan 14, section B): the list of the seller's
// deliveries, one delivery's details and its goods — all three only read.
var wildberriesSupplies = generator{config: "wildberries-supplies", client: "wildberries/wbapi/supplies/supplies", goName: capitalFirst}

// wildberriesSupplyMethods are the three methods that read the seller's deliveries to Wildberries' warehouses.
var wildberriesSupplyMethods = []string{"postV1Supplies", "getV1SuppliesId", "getV1SuppliesIdGoods"}

// wildberriesDraftMethods are the four methods of 07-orders-fbw.yaml that write: they create or delete a draft of a delivery and
// add or delete its goods (the research of Plan 14, part W section 5).
var wildberriesDraftMethods = []string{"postV1Drafts", "deleteV1DraftsDraftId", "postV1DraftsDraftIdItems", "deleteV1DraftsDraftIdItems"}

// ozonDeliveryWrites are the beginnings of the addresses of Ozon's methods that create, change or cancel a supply order, a draft, a
// cargo place or an order of the FBP scheme, with the methods of the same chains that only follow such a write (the research of Plan
// 14, part O section 5): none of them may be generated.
var ozonDeliveryWrites = []string{
	"/v1/supply-order/", "/v2/supply-order/", "/v3/supply-order/", "/v1/draft/", "/v2/draft/", "/v1/cargoes", "/v2/cargoes",
	"/v1/fbp/", "/v1/warehouse/fbo/seller/",
}

// yandexDeliveryMethods are the only methods of Яндекс Маркет's supply requests generated (the research of Plan 14, part Y sections
// Y2 and Y6): the list of the shop's requests and the items of one, both only read. generateBarcodesReport, which makes a file of
// a request's barcodes on Яндекс Маркет's side, is never generated.
var yandexDeliveryMethods = []string{"getSupplyRequests", "getSupplyRequestItems"}

func TestTheGeneratorsListOfWildberriesSuppliesNamesExactlyTheMethodsThePlanNeeds(t *testing.T) {
	t.Parallel()

	wildberriesSupplies.listsExactly(t, wildberriesSupplyMethods)
}

// TestNoMethodThatCreatesOrChangesADeliveryIsGeneratedInThisRepository: deliveries are only read (Plan 14, section A; constitution,
// principle XIII). Every method generated from Wildberries' file of its warehouses' deliveries carries the file's mark of a method
// that only reads, and none of its four draft methods is listed; no generated Ozon method lies under the addresses of supply orders,
// drafts, cargo places or the FBP scheme; Яндекс Маркет's generated supply methods are the two that read, and generateBarcodesReport
// is never listed.
func TestNoMethodThatCreatesOrChangesADeliveryIsGeneratedInThisRepository(t *testing.T) {
	t.Parallel()

	onlyRead(t, "07-orders-fbw.yaml", wildberriesSupplyMethods)
	wildberriesSupplies.neverListed(t, wildberriesDraftMethods, "a method that writes a draft of a delivery at Wildberries")

	for path := range ozonPathsGenerated(t) {
		for _, prefix := range ozonDeliveryWrites {
			if strings.HasPrefix(path, prefix) {
				t.Errorf("api/codegen/ozon.cfg.yaml lists the method of %s, a method of Ozon's chain that writes a delivery", path)
			}
		}
	}

	yandex.neverListed(t, []string{"generateBarcodesReport"}, "a method that makes a file of a supply request's barcodes")

	config, _ := yandex.read(t)
	for line := range strings.Lines(config) {
		name, found := strings.CutPrefix(strings.TrimSpace(line), "- ")
		if found && strings.Contains(strings.ToLower(name), "supply") && !contains(yandexDeliveryMethods, name) {
			t.Errorf("api/codegen/yandex.cfg.yaml lists %s; the only supply methods generated are %v", name, yandexDeliveryMethods)
		}
	}
}

// ozonPathsGenerated gives the address of every method the generator's list of Ozon names, read from Ozon's description file.
func ozonPathsGenerated(t *testing.T) map[string]string {
	t.Helper()

	config, _ := ozon.read(t)

	listed := map[string]bool{}
	for line := range strings.Lines(config) {
		if name, found := strings.CutPrefix(strings.TrimSpace(line), "- "); found {
			listed[name] = true
		}
	}

	raw, err := os.ReadFile(moduleRoot + "/api/ozon/seller-api.json")
	if err != nil {
		t.Fatalf("read Ozon's description file: %v", err)
	}

	var doc struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}

	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("read Ozon's description file as JSON: %v", err)
	}

	paths := map[string]string{}

	for path, item := range doc.Paths {
		for _, body := range item {
			var op struct {
				ID string `json:"operationId"`
			}

			if json.Unmarshal(body, &op) == nil && listed[op.ID] {
				paths[path] = op.ID
			}
		}
	}

	if len(paths) != len(listed) {
		t.Fatalf("Ozon's description file holds %d of the %d methods listed: the list names a method the file lacks", len(paths), len(listed))
	}

	return paths
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}

	return false
}
