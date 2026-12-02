package wildberries_test

import (
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/wildberries"
)

// seller is the warehouse of the fake's seller (the one warehouses.read gives).
var seller = marketplace.Warehouse{Number: "1001", Name: "Seller warehouse"}

func (r *rig) setSellerStock(t *testing.T, token, chrt string, amount int) {
	t.Helper()

	n, err := strconv.ParseUint(chrt, 10, 64)
	if err != nil {
		t.Fatalf("a size's number %q: %v", chrt, err)
	}

	r.control(t, token, http.MethodPost, "/__control/stocks", map[string]any{"warehouse_id": 1001, "chrt_id": n, "amount": amount}, nil)
}

func (r *rig) setOwnStock(t *testing.T, token, chrt string, row map[string]any) {
	t.Helper()

	n, err := strconv.ParseUint(chrt, 10, 64)
	if err != nil {
		t.Fatalf("a size's number %q: %v", chrt, err)
	}

	row["chrt_id"] = n
	r.control(t, token, http.MethodPost, "/__control/wb-stock", row, nil)
}

func count(n int64) *int64 { return &n }

func TestTheStockOfASellersWarehouseIsReadForTheSizesOfTheCatalogueAsAvailable(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	stocked, _ := r.newProduct(t, token, map[string]any{"article": "ART-1"})
	absent, _ := r.newProduct(t, token, map[string]any{"article": "ART-2"})
	r.setSellerStock(t, token, stocked, 5)

	rows, err := r.adapter.SellerStock(t.Context(), r.conn(t, token, false), seller, []marketplace.Product{{Number: stocked}, {Number: absent}})
	if err != nil {
		t.Fatalf("SellerStock: %v", err)
	}

	want := []marketplace.StockRow{{Product: stocked, Warehouse: "1001", Amounts: marketplace.Amounts{Available: count(5)}}}
	if !reflect.DeepEqual(rows, want) {
		t.Fatalf("rows %+v\nwant %+v: only the size with a record has a row, and only «Доступно»", rows, want)
	}
}

func TestTheSizesOfASellersWarehouseAreAskedAThousandAtATimeAndOnlyTheWholeNumbersOfTheCatalogue(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)

	products := make([]marketplace.Product, 0, 2502)
	for i := range 2500 {
		products = append(products, marketplace.Product{Number: strconv.Itoa(300000000 + i)})
	}

	products = append(products, marketplace.Product{Number: "not a number"}, marketplace.Product{Number: ""})

	if _, err := r.adapter.SellerStock(t.Context(), r.conn(t, token, false), seller, products); err != nil {
		t.Fatalf("SellerStock: %v", err)
	}

	asked := r.callsTo(t, token, http.MethodPost, "/api/v3/stocks/1001")

	sizes := make([]int, len(asked))
	for i, c := range asked {
		sizes[i] = strings.Count(c.Body, ",") + 1
	}

	if !reflect.DeepEqual(sizes, []int{1000, 1000, 500}) {
		t.Fatalf("the requests hold %v sizes, want [1000 1000 500]", sizes)
	}
}

func TestACatalogueOfNoSizesAsksNobodyForASellersStock(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)

	rows, err := r.adapter.SellerStock(t.Context(), r.conn(t, token, false), seller, nil)
	if err != nil || len(rows) != 0 || len(r.callsTo(t, token, http.MethodPost, "/api/v3/stocks/1001")) != 0 {
		t.Fatalf("rows %+v, %v, %d requests; want nothing asked", rows, err, len(r.callsTo(t, token, http.MethodPost, "/api/v3/stocks/1001")))
	}
}

func TestAKeyWithoutTheContentCategoryReadsNoSellerStockAndAsksNobody(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	chrt, _ := r.newProduct(t, token, map[string]any{"article": "ART-1"})
	r.setSellerStock(t, token, chrt, 5)

	rows, err := r.adapter.SellerStock(t.Context(), r.connLacking(t, token, false, "content"), seller, []marketplace.Product{{Number: chrt}})
	if err != nil || len(rows) != 0 || len(r.callsTo(t, token, http.MethodPost, "/api/v3/stocks/1001")) != 0 {
		t.Fatalf("rows %+v, %v; want nothing read and nothing asked", rows, err)
	}
}

func TestAWarehouseThatIsNotTheSellersIsARefusalOfTheRequest(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)

	_, err := r.adapter.SellerStock(t.Context(), r.conn(t, token, false), marketplace.Warehouse{Number: "999"}, []marketplace.Product{{Number: "1"}})
	if refusal := refusalOf(t, err); refusal.Code != "request_refused" || refusal.Params["status"] != http.StatusNotFound {
		t.Fatalf("the refusal %+v; want request_refused with status 404", refusal)
	}
}

func TestTheStockOfWildberriesOwnWarehousesIsReadRowByRowWithTheWarehousesNumberAndName(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	a, _ := r.newProduct(t, token, map[string]any{"article": "ART-1"})
	b, _ := r.newProduct(t, token, map[string]any{"article": "ART-2"})
	r.setOwnStock(t, token, a, map[string]any{"warehouse_id": 507, "warehouse_name": "Коледино", "region_name": "Россия", "quantity": 7, "in_way_to_client": 3, "in_way_from_client": 2})
	r.setOwnStock(t, token, b, map[string]any{"warehouse_id": -999999, "warehouse_name": "Склад WB РФ", "region_name": "Россия", "quantity": 0})

	rows, err := r.adapter.OwnStock(t.Context(), r.conn(t, token, false), nil)
	if err != nil {
		t.Fatalf("OwnStock: %v", err)
	}

	want := []marketplace.StockRow{
		{Product: a, Warehouse: "507", WarehouseName: "Коледино", Amounts: marketplace.Amounts{Available: count(7), ToBuyers: count(3), FromBuyers: count(2)}},
		{Product: b, Warehouse: "-999999", WarehouseName: "Склад WB РФ", Amounts: marketplace.Amounts{Available: count(0), ToBuyers: count(0), FromBuyers: count(0)}},
	}

	if !reflect.DeepEqual(rows, want) {
		t.Fatalf("rows %+v\nwant %+v", rows, want)
	}
}

func TestTheReportOfWildberriesOwnWarehousesIsReadPageByPageUntilAShortPage(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	r.adapter = wildberries.New(wildberries.Options{TestBase: r.kit.URL, OwnStockPage: 2})
	token := r.token(t)

	for i := range 3 {
		chrt, _ := r.newProduct(t, token, map[string]any{"article": fmt.Sprintf("ART-%d", i)})
		r.setOwnStock(t, token, chrt, map[string]any{"warehouse_id": 507, "warehouse_name": "Коледино", "quantity": i + 1})
	}

	rows, err := r.adapter.OwnStock(t.Context(), r.conn(t, token, false), nil)
	if err != nil || len(rows) != 3 {
		t.Fatalf("OwnStock: %d rows, %v; want 3", len(rows), err)
	}

	asked := r.callsTo(t, token, http.MethodPost, "/api/analytics/v1/stocks-report/wb-warehouses")
	if len(asked) != 2 || !strings.Contains(asked[0].Body, `"limit":2`) || !strings.Contains(asked[1].Body, `"offset":2`) {
		t.Fatalf("the requests %+v; want two, the second from offset 2", asked)
	}
}

func TestAReportWithNoRowsIsNothingNotAnError(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)

	rows, err := r.adapter.OwnStock(t.Context(), r.conn(t, token, false), nil)
	if err != nil || len(rows) != 0 {
		t.Fatalf("OwnStock of an empty report: %+v, %v", rows, err)
	}
}

func TestAKeyWithoutTheAnalyticsCategoryAndATestKeyReadNoOwnStockAndAskNobody(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		conn func(r *rig, t *testing.T, token string) marketplace.Conn
	}{
		{name: "without the category", conn: func(r *rig, t *testing.T, token string) marketplace.Conn {
			return r.connLacking(t, token, false, "analytics")
		}},
		{name: "a test key: the sandbox has no such host", conn: func(r *rig, t *testing.T, token string) marketplace.Conn { return r.conn(t, token, true) }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newRig(t)
			token := r.token(t)
			chrt, _ := r.newProduct(t, token, map[string]any{"article": "ART-1"})
			r.setOwnStock(t, token, chrt, map[string]any{"warehouse_id": 507, "warehouse_name": "Коледино", "quantity": 7})

			rows, err := r.adapter.OwnStock(t.Context(), tc.conn(r, t, token), nil)
			if err != nil || len(rows) != 0 || len(r.callsTo(t, token, http.MethodPost, "/api/analytics/v1/stocks-report/wb-warehouses")) != 0 {
				t.Fatalf("rows %+v, %v; want nothing read and nothing asked", rows, err)
			}
		})
	}
}

func TestAReportRefusedForItsCategoryIsARefusalThatStopsNothing(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	r.control(t, token, http.MethodPost, "/__control/setup", map[string]any{"denied": []string{"analytics"}}, nil)

	_, err := r.adapter.OwnStock(t.Context(), r.conn(t, token, false), nil)
	refusal := refusalOf(t, err)

	if refusal.Code != "category_missing" || refusal.Params["category"] != "analytics" || refusal.StopsJobs {
		t.Fatalf("the refusal %+v; want category_missing for analytics, stopping nothing", refusal)
	}
}

func TestWildberriesOwnWarehousesAreNamedByTheStockSoNoneIsListed(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)

	list, err := r.adapter.OwnWarehouses(t.Context(), r.conn(t, token, false))
	if err != nil || len(list) != 0 || len(r.calls(t, token)) != 0 {
		t.Fatalf("OwnWarehouses = %+v, %v with %d requests; want an empty list and nobody asked", list, err, len(r.calls(t, token)))
	}
}

func TestTheOwnStockReportHasItsOwnLimitOfThreeAMinuteAndTheSellersStockShareTheMarketplacesPool(t *testing.T) {
	t.Parallel()

	a := wildberries.New(wildberries.Options{})

	report, ok := a.Limit("analytics_stock", false)
	if !ok || report.Interval.Seconds() != 20 || report.Burst != 1 {
		t.Fatalf("the report's limit %+v; want a request every 20 seconds, burst 1", report)
	}

	for _, route := range a.Routes() {
		if route.Template == "/api/v3/stocks/{warehouseId}" && (route.Group != "marketplace" || route.Category != "marketplace" || route.Write) {
			t.Fatalf("the seller's stock route %+v: want the group and category marketplace, reading", route)
		}
	}
}
