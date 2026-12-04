package archtest_test

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

// The generator list of Wildberries' promotion file (Plan 12, section E): the campaigns grouped by type and status, what each
// campaign was billed, and each campaign's statistics per product and day.
var wildberriesPromotion = generator{config: "wildberries-promotion", client: "wildberries/wbapi/promotion/promotion", goName: capitalFirst}

// wildberriesAdvertisingMethods are the three methods of Wildberries' advertising spend.
var wildberriesAdvertisingMethods = []string{"getV1PromotionCount", "getV1Upd", "getV4Fullstats"}

func TestTheGeneratorsListOfWildberriesPromotionNamesExactlyTheMethodsThePlansNeed(t *testing.T) {
	t.Parallel()

	wildberriesPromotion.listsExactly(t, wildberriesAdvertisingMethods)
}

// TestNoAdvertisingMethodThatWritesIsGeneratedInThisRepository: advertising is only read (Plan 12: no campaign is created,
// changed or stopped, no bid is set). Every method generated from Wildberries' promotion file carries the file's own mark of a
// method that only reads.
func TestNoAdvertisingMethodThatWritesIsGeneratedInThisRepository(t *testing.T) {
	t.Parallel()

	onlyRead(t, "08-promotion.yaml", wildberriesAdvertisingMethods)

	// Мегамаркет's Report file (Plan 16): three methods, each allowed by name; the one that asks for a report file to be made
	// changes nothing of the seller's.
	megamarketReportFileChangesNothing(t)
}

// The generator list of Ozon's advertising cabinet (Plan 12, section C): the campaigns, the spend of the campaigns per day, the
// spend of the products of pay-per-click campaigns, the two reports of pay-per-order spend, a report's state and its file. The
// request for a token is written by hand (constitution, principle VI), so it is no method here.
var ozonPerformance = generator{
	config: "ozon-performance", client: "ozon/performance/performanceapi/performanceapi", goName: capitalFirst,
}

// ozonAdvertisingMethods are the seven methods of Ozon's advertising cabinet.
var ozonAdvertisingMethods = []string{
	"ListCampaigns", "GetCampaignExpense", "SearchPromoProductsSKUStatistics2", "SearchPromoOrdersReportSubmitRequest",
	"GenerateAllSkuPromoOrdersReport", "StatisticsCheck", "DownloadStatistics",
}

func TestTheGeneratorsListOfOzonsAdvertisingCabinetNamesExactlyTheMethodsThePlanNeeds(t *testing.T) {
	t.Parallel()

	ozonPerformance.listsExactly(t, ozonAdvertisingMethods)
}

// TestNoMethodOfOzonsAdvertisingCabinetThatWritesIsGenerated: Ozon's file of its advertising cabinet carries no mark of a method
// that only reads, so each method generated from it is read from the file itself: a GET, or a POST that asks statistics or a
// report (`/api/client/statistic/…`, `/api/client/statistics/…`). The methods that create, change or stop a campaign or set a bid
// are under other paths (`/api/client/campaign/…`, `/api/client/min/…`), and none of them may be generated.
func TestNoMethodOfOzonsAdvertisingCabinetThatWritesIsGenerated(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile(moduleRoot + "/api/ozon/performance-api.json")
	if err != nil {
		t.Fatalf("read Ozon's file of its advertising cabinet: %v", err)
	}

	var doc struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}

	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("read Ozon's file of its advertising cabinet as JSON: %v", err)
	}

	found := map[string]bool{}

	for path, item := range doc.Paths {
		for method, body := range item {
			var op struct {
				ID string `json:"operationId"`
			}

			if json.Unmarshal(body, &op) != nil || !slices.Contains(ozonAdvertisingMethods, op.ID) {
				continue
			}

			found[op.ID] = true

			statistics := strings.HasPrefix(path, "/api/client/statistic/") || strings.HasPrefix(path, "/api/client/statistics/")
			if method != "get" && (method != "post" || !statistics) {
				t.Errorf("%s is generated, and it is %s %s: neither a reading nor a request of statistics", op.ID, strings.ToUpper(method), path)
			}
		}
	}

	for _, id := range ozonAdvertisingMethods {
		if !found[id] {
			t.Errorf("%s is generated and is no method of Ozon's file", id)
		}
	}
}
