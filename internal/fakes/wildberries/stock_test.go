package wildberries_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
)

// stockOf asks the seller's warehouse for the stock of the sizes and returns chrtId -> amount.
func (r *rig) stockOf(warehouse int64, chrtIDs ...uint64) map[uint64]int {
	r.t.Helper()

	list := make([]string, len(chrtIDs))
	for i, id := range chrtIDs {
		list[i] = strconv.FormatUint(id, 10)
	}

	var out struct {
		Stocks []struct {
			ChrtID uint64 `json:"chrtId"`
			Amount int    `json:"amount"`
		} `json:"stocks"`
	}

	r.rawJSON(http.MethodPost, "/api/v3/stocks/"+itoa(warehouse), `{"chrtIds":[`+strings.Join(list, ",")+`]}`, http.StatusOK, &out)

	got := map[uint64]int{}
	for _, s := range out.Stocks {
		got[s.ChrtID] = s.Amount
	}

	return got
}

func TestTheStockOfASellersWarehouseHoldsTheSizesATestSetAndOmitsTheOthers(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	stocked := r.newProduct(map[string]any{"article": "ART-1"})
	absent := r.newProduct(map[string]any{"article": "ART-2"})

	r.control(http.MethodPost, "/__control/stocks", map[string]any{"warehouse_id": 1001, "chrt_id": stocked.ChrtID, "amount": 5}, nil)
	same(t, "the stock", r.stockOf(1001, stocked.ChrtID, absent.ChrtID, 424242), map[uint64]int{stocked.ChrtID: 5})

	// Setting it again replaces the number; a number of 0 is a record too.
	r.control(http.MethodPost, "/__control/stocks", map[string]any{"warehouse_id": 1001, "chrt_id": stocked.ChrtID, "amount": 0}, nil)
	same(t, "the stock after a second setting", r.stockOf(1001, stocked.ChrtID), map[uint64]int{stocked.ChrtID: 0})
}

func TestTheStockOfASellersWarehouseRefusesAWarehouseThatIsNotThereAndMoreThanAThousandSizes(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	r.slow()

	status, _, body := r.raw(http.MethodPost, "/api/v3/stocks/999", `{"chrtIds":[1]}`)
	if status != http.StatusNotFound {
		t.Fatalf("a warehouse that is not there answered %d %s", status, body)
	}

	many := make([]string, 1001)
	for i := range many {
		many[i] = strconv.Itoa(i + 1)
	}

	status, _, body = r.raw(http.MethodPost, "/api/v3/stocks/1001", `{"chrtIds":[`+strings.Join(many, ",")+`]}`)
	if status != http.StatusBadRequest || code(t, body) != "IncorrectRequestBody" {
		t.Fatalf("1001 sizes answered %d %s", status, body)
	}

	status, _, body = r.raw(http.MethodPost, "/api/v3/stocks/1001", `{"colour":"red"}`)
	if status != http.StatusBadRequest {
		t.Fatalf("a body without chrtIds answered %d %s", status, body)
	}
}

// setOwn sets one row of the report of Wildberries' own warehouses.
func (r *rig) setOwn(row map[string]any) {
	r.t.Helper()

	r.control(http.MethodPost, "/__control/wb-stock", row, nil)
}

type ownRow struct {
	NmID            int    `json:"nmId"`
	ChrtID          uint64 `json:"chrtId"`
	WarehouseID     int64  `json:"warehouseId"`
	WarehouseName   string `json:"warehouseName"`
	RegionName      string `json:"regionName"`
	Quantity        int    `json:"quantity"`
	InWayToClient   int    `json:"inWayToClient"`
	InWayFromClient int    `json:"inWayFromClient"`
}

func (r *rig) ownRows(body string) (int, []ownRow) {
	r.t.Helper()

	status, _, text := r.raw(http.MethodPost, "/api/analytics/v1/stocks-report/wb-warehouses", body)
	if status == http.StatusNoContent {
		return status, nil
	}

	var out struct {
		Data struct {
			Items []ownRow `json:"items"`
		} `json:"data"`
	}

	if status != http.StatusOK {
		r.t.Fatalf("the report answered %d %s", status, text)
	}

	if err := jsonUnmarshal(text, &out); err != nil {
		r.t.Fatalf("decode %q: %v", text, err)
	}

	return status, out.Data.Items
}

func TestTheReportOfWildberriesOwnWarehousesHoldsTheRowsATestSetAndPagesThemByLimitAndOffset(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	a := r.newProduct(map[string]any{"article": "ART-1"})
	b := r.newProduct(map[string]any{"article": "ART-2"})

	r.setOwn(map[string]any{"chrt_id": a.ChrtID, "warehouse_id": 507, "warehouse_name": "Коледино", "region_name": "Россия", "quantity": 7, "in_way_to_client": 3, "in_way_from_client": 2})
	r.setOwn(map[string]any{"chrt_id": a.ChrtID, "warehouse_id": 117501, "warehouse_name": "Казань", "region_name": "Россия", "quantity": 4})
	r.setOwn(map[string]any{"chrt_id": b.ChrtID, "warehouse_id": 507, "warehouse_name": "Коледино", "region_name": "Россия", "quantity": 1})

	// Another request a little later: the report's budget is three requests a minute, one at a time every 20 seconds.
	next := func() { r.clock.Advance(20 * time.Second) }

	_, rows := r.ownRows(`{}`)
	same(t, "every row", len(rows), 3)
	same(t, "the first row", rows[0], ownRow{
		NmID: a.NmID, ChrtID: a.ChrtID, WarehouseID: 507, WarehouseName: "Коледино", RegionName: "Россия", Quantity: 7, InWayToClient: 3, InWayFromClient: 2,
	})

	next()

	_, rows = r.ownRows(`{"limit":2}`)
	same(t, "the first page of two", len(rows), 2)

	next()

	_, rows = r.ownRows(`{"limit":2,"offset":2}`)
	same(t, "the second page holds the rest", len(rows), 1)
	same(t, "of the second size", rows[0].ChrtID, b.ChrtID)

	next()

	_, rows = r.ownRows(`{"nmIds":[` + strconv.Itoa(b.NmID) + `]}`)
	same(t, "the rows of one article", len(rows), 1)

	next()

	_, rows = r.ownRows(`{"nmIds":[` + strconv.Itoa(a.NmID) + `],"chrtIds":[` + strconv.FormatUint(a.ChrtID, 10) + `]}`)
	same(t, "the listed size of the listed article, on both its warehouses", len(rows), 2)

	next()

	status, _ := r.ownRows(`{"nmIds":[` + strconv.Itoa(a.NmID) + `],"chrtIds":[` + strconv.FormatUint(b.ChrtID, 10) + `]}`)
	same(t, "chrtIds narrows the sizes of the listed articles only: a size of another article leaves none", status, http.StatusNoContent)

	next()

	status, rows = r.ownRows(`{"offset":3}`)
	same(t, "no rows is a 204", status, http.StatusNoContent)
	same(t, "and an empty list", len(rows), 0)
}

func TestTheStockMethodsHaveTheirOwnBudgets(t *testing.T) {
	t.Parallel()

	r := newRig(t)

	// The catalogue: 80 a minute, 750 ms apart, a burst of five.
	for i := 1; i <= 5; i++ {
		if status, _, body := r.raw(http.MethodPost, "/content/v2/get/cards/list", `{}`); status != http.StatusOK {
			t.Fatalf("catalogue call %d answered %d %s", i, status, body)
		}
	}

	if status, _, _ := r.raw(http.MethodPost, "/content/v2/get/cards/list", `{}`); status != http.StatusTooManyRequests {
		t.Fatalf("the sixth catalogue call answered %d, want 429", status)
	}

	r.clock.Advance(750 * time.Millisecond)

	if status, _, _ := r.raw(http.MethodPost, "/content/v2/get/cards/list", `{}`); status != http.StatusOK {
		t.Fatalf("a catalogue call 750 ms later answered %d", status)
	}

	// Wildberries' own warehouses: 3 a minute, one every 20 seconds, a burst of one.
	if status, _, _ := r.raw(http.MethodPost, "/api/analytics/v1/stocks-report/wb-warehouses", `{}`); status == http.StatusTooManyRequests {
		t.Fatal("the first report call was refused")
	}

	status, header, _ := r.raw(http.MethodPost, "/api/analytics/v1/stocks-report/wb-warehouses", `{}`)
	if status != http.StatusTooManyRequests || header.Get("X-Ratelimit-Retry") != "20" {
		t.Fatalf("a second report call at once answered %d, retry %q; want 429 and 20", status, header.Get("X-Ratelimit-Retry"))
	}

	// The seller's warehouse stock shares the budget of the category «Маркетплейс» with the warehouses.
	for i := 1; i <= 20; i++ {
		if status, _, _ := r.raw(http.MethodPost, "/api/v3/stocks/1001", `{"chrtIds":[1]}`); status != http.StatusOK {
			t.Fatalf("stock call %d answered %d", i, status)
		}
	}

	if status, _, _ := r.raw(http.MethodGet, "/api/v3/warehouses", ""); status != http.StatusTooManyRequests {
		t.Fatalf("the warehouses after twenty stock calls answered %d, want 429", status)
	}
}

func TestACategoryTheTokenLacksIsRefusedOnTheHostOfItsMethods(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	r.control(http.MethodPost, "/__control/setup", map[string]any{"denied": []string{"content", "analytics"}}, nil)

	for _, path := range []string{"/content/v2/get/cards/list", "/api/analytics/v1/stocks-report/wb-warehouses"} {
		status, _, body := r.raw(http.MethodPost, path, `{}`)
		if status != http.StatusForbidden || !strings.Contains(body, "scope is not allowed") {
			t.Fatalf("%s answered %d %s", path, status, body)
		}
	}

	// The seller's warehouse stock is of the category «Маркетплейс», which the token still has.
	same(t, "the stock of the seller's warehouse", len(r.stockOf(1001, 1)), 0)
}

func TestTheFakeHasNoMethodThatWritesStockOrProducts(t *testing.T) {
	t.Parallel()

	r := newRig(t)

	for _, tc := range []struct{ method, path string }{
		{http.MethodPut, "/api/v3/stocks/1001"},
		{http.MethodDelete, "/api/v3/stocks/1001"},
		{http.MethodPost, "/content/v2/cards/update"},
		{http.MethodPost, "/content/v2/cards/upload"},
	} {
		if status, _, _ := r.raw(tc.method, tc.path, `{}`); status != http.StatusNotFound {
			t.Errorf("%s %s answered %d, want 404 (no such method)", tc.method, tc.path, status)
		}
	}
}

func TestARowOfTheOwnWarehousesReportNeedsANameAndANumberOfTheWarehouse(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	made := r.newProduct(map[string]any{"article": "ART-1"})

	for name, row := range map[string]map[string]any{
		"no name":   {"chrt_id": made.ChrtID, "warehouse_id": 507, "quantity": 1},
		"no number": {"chrt_id": made.ChrtID, "warehouse_name": "Коледино", "quantity": 1},
		"a number below nothing": {
			"chrt_id": made.ChrtID, "warehouse_id": 507, "warehouse_name": "Коледино", "quantity": -1,
		},
	} {
		if err := r.ctl.Do(r.ctx(), http.MethodPost, "/__control/wb-stock", row, nil); err == nil {
			t.Errorf("%s: the row was accepted", name)
		}
	}
}
