package wildberries_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/fakes/wildberries"
)

// The three methods of the deliveries to Wildberries' own warehouses (07-orders-fbw.yaml, host supplies-api.wildberries.ru) as a
// test addresses them.
const (
	pathDeliveries = "/supplies-api.wildberries.ru/api/v1/supplies"
)

// deliveryRow is a row of the list of deliveries (models.Supply).
type deliveryRow struct {
	SupplyID    *int    `json:"supplyID"`
	PreorderID  int     `json:"preorderID"`
	SupplyDate  *string `json:"supplyDate"`
	FactDate    *string `json:"factDate"`
	UpdatedDate *string `json:"updatedDate"`
	StatusID    int     `json:"statusID"`
	BoxTypeID   int     `json:"boxTypeID"`
	BoxOnPallet *bool   `json:"isBoxOnPallet"`
}

// deliveryDetails is the answer of one delivery (models.SupplyDetails), the fields wyo reads.
type deliveryDetails struct {
	StatusID             int     `json:"statusID"`
	BoxTypeID            int     `json:"boxTypeID"`
	WarehouseID          int     `json:"warehouseID"`
	WarehouseName        string  `json:"warehouseName"`
	Quantity             int     `json:"quantity"`
	AcceptedQuantity     int     `json:"acceptedQuantity"`
	ReadyForSaleQuantity int     `json:"readyForSaleQuantity"`
	SupplyDate           *string `json:"supplyDate"`
	UpdatedDate          string  `json:"updatedDate"`
}

// deliveryGood is a row of the goods of a delivery (models.GoodInSupply).
type deliveryGood struct {
	Barcode              string `json:"barcode"`
	VendorCode           string `json:"vendorCode"`
	NmID                 int    `json:"nmID"`
	TechSize             string `json:"techSize"`
	Quantity             int    `json:"quantity"`
	AcceptedQuantity     int    `json:"acceptedQuantity"`
	ReadyForSaleQuantity int    `json:"readyForSaleQuantity"`
}

// madeDelivery is what the control call answers: the numbers of the delivery.
type madeDelivery struct {
	SupplyID   *int `json:"supply_id"`
	PreorderID int  `json:"preorder_id"`
}

// delivery makes a delivery of one barcode at the fake with the spec's other fields and answers its numbers.
func (r *rig) delivery(spec map[string]any) madeDelivery {
	r.t.Helper()

	if _, named := spec["goods"]; !named {
		spec["goods"] = []map[string]any{{"barcode": "4600000000011", "units": 10}}
	}

	var out madeDelivery

	r.control(http.MethodPost, "/__control/deliveries", spec, &out)

	return out
}

func (r *rig) deliveryList(query, body string) (int, []deliveryRow, string) {
	r.t.Helper()

	status, _, text := r.raw(http.MethodPost, pathDeliveries+query, body)
	if status != http.StatusOK {
		return status, nil, text
	}

	var rows []deliveryRow
	if err := json.Unmarshal([]byte(text), &rows); err != nil {
		r.t.Fatalf("decode %q: %v", text, err)
	}

	return status, rows, text
}

func (r *rig) deliveryOne(id int, query string) (int, deliveryDetails, string) {
	r.t.Helper()

	status, _, text := r.raw(http.MethodGet, fmt.Sprintf("%s/%d%s", pathDeliveries, id, query), "")

	var out deliveryDetails
	if status == http.StatusOK {
		if err := json.Unmarshal([]byte(text), &out); err != nil {
			r.t.Fatalf("decode %q: %v", text, err)
		}
	}

	return status, out, text
}

func (r *rig) deliveryGoods(id int, query string) (int, http.Header, []deliveryGood, string) {
	r.t.Helper()

	status, header, text := r.raw(http.MethodGet, fmt.Sprintf("%s/%d/goods%s", pathDeliveries, id, query), "")

	var out []deliveryGood
	if status == http.StatusOK {
		if err := json.Unmarshal([]byte(text), &out); err != nil {
			r.t.Fatalf("decode %q: %v", text, err)
		}
	}

	return status, header, out, text
}

func TestTheListOfDeliveriesIsFilteredByStatusAndGivenInPagesNewestFirst(t *testing.T) {
	t.Parallel()

	r := newRig(t).slow()

	order := r.delivery(map[string]any{"status": 1})
	planned := r.delivery(map[string]any{"status": 2, "supply_date": "2026-10-05"})
	allowed := r.delivery(map[string]any{"status": 3, "supply_date": "2026-10-03"})
	virtual := r.delivery(map[string]any{"status": 6, "box_type_id": 0})

	status, rows, text := r.deliveryList("", `{}`)
	if status != http.StatusOK || len(rows) != 4 || rows[0].BoxTypeID != 0 || rows[3].SupplyID != nil {
		t.Fatalf("the list without filters: %d %s; want four, the newest first", status, text)
	}

	// The shapes of the file: an order has no supply, a virtual delivery has the order number 0, the pallet flag only with box type 2.
	same(t, "an order", []any{rows[3].SupplyID == nil, rows[3].PreorderID == order.PreorderID, rows[3].StatusID, rows[3].SupplyDate == nil}, []any{true, true, 1, true})
	same(t, "the planned delivery", []any{*rows[2].SupplyID == *planned.SupplyID, rows[2].BoxTypeID, rows[2].BoxOnPallet != nil, *rows[2].SupplyDate}, []any{true, 2, true, "2026-10-05T00:00:00+03:00"})
	same(t, "a virtual delivery", []any{rows[0].PreorderID, rows[0].BoxOnPallet == nil, *rows[0].SupplyID == *virtual.SupplyID}, []any{0, true, true})

	if rows[1].UpdatedDate == nil || *rows[1].UpdatedDate == "" || *rows[1].SupplyID != *allowed.SupplyID {
		t.Fatalf("the allowed delivery: %+v", rows[1])
	}

	status, rows, text = r.deliveryList("", `{"statusIDs":[2,3]}`)
	if status != http.StatusOK || len(rows) != 2 || rows[0].StatusID != 3 || rows[1].StatusID != 2 {
		t.Fatalf("statuses 2 and 3: %d %s", status, text)
	}

	status, rows, text = r.deliveryList("?limit=1&offset=1", `{}`)
	if status != http.StatusOK || len(rows) != 1 || *rows[0].SupplyID != *allowed.SupplyID {
		t.Fatalf("the second page of one: %d %s", status, text)
	}

	status, rows, _ = r.deliveryList("?limit=3&offset=3", `{}`)
	if status != http.StatusOK || len(rows) != 1 || rows[0].SupplyID != nil {
		t.Fatalf("the page after the last full one holds the last delivery only: %d %+v", status, rows)
	}

	if status, rows, text = r.deliveryList("?offset=9", `{}`); status != http.StatusOK || text != "[]" || len(rows) != 0 {
		t.Fatalf("a page past the end is an empty array, not null: %d %s", status, text)
	}
}

func TestTheListOfDeliveriesIsFilteredByTheDateOfAKind(t *testing.T) {
	t.Parallel()

	r := newRig(t).slow()
	r.delivery(map[string]any{"status": 2, "supply_date": "2026-10-05"})
	late := r.delivery(map[string]any{"status": 2, "supply_date": "2026-10-20"})

	status, rows, text := r.deliveryList("", `{"dates":[{"type":"supplyDate","from":"2026-10-10","till":"2026-10-31"}]}`)
	if status != http.StatusOK || len(rows) != 1 || *rows[0].SupplyID != *late.SupplyID {
		t.Fatalf("the planned day in October's last part: %d %s", status, text)
	}

	// The creation day is the day of the fake's clock: noon on 2026-10-01 Moscow time.
	if status, rows, text = r.deliveryList("", `{"dates":[{"type":"createDate","from":"2026-10-01","till":"2026-10-01"}]}`); status != http.StatusOK || len(rows) != 2 {
		t.Fatalf("both made on the first: %d %s", status, text)
	}

	if status, rows, text = r.deliveryList("", `{"dates":[{"type":"factDate","from":"2026-10-01"}]}`); status != http.StatusOK || len(rows) != 0 {
		t.Fatalf("none is shipped yet, so a delivery with no shipping day is in no range: %d %s", status, text)
	}
}

func TestABadRequestForTheListOfDeliveriesIsRefusedInTheFilesWords(t *testing.T) {
	t.Parallel()

	r := newRig(t).slow()

	cases := []struct {
		name  string
		query string
		body  string
		want  string
	}{
		{name: "a status that does not exist", body: `{"statusIDs":[7]}`, want: "StatusIDs[0]"},
		{name: "a date that is not a plain day", body: `{"dates":[{"type":"supplyDate","from":"2026-10-01T10:00:00Z"}]}`, want: "2006-01-02"},
		{name: "a kind of date that does not exist", body: `{"dates":[{"type":"colour"}]}`, want: "type"},
		{name: "a body that is not JSON", body: `statusIDs`, want: "body"},
		{name: "no body", body: ``, want: "body"},
		{name: "a limit of nothing", query: "?limit=0", body: `{}`, want: "limit"},
		{name: "a limit over a thousand", query: "?limit=1001", body: `{}`, want: "limit"},
		{name: "an offset below nothing", query: "?offset=-1", body: `{}`, want: "offset"},
		{name: "a limit that is no number", query: "?limit=many", body: `{}`, want: "limit"},
	}

	for _, tc := range cases {
		status, _, text := r.raw(http.MethodPost, pathDeliveries+tc.query, tc.body)
		if status != http.StatusBadRequest || !strings.Contains(text, tc.want) {
			t.Errorf("%s: %d %s; want 400 naming %q", tc.name, status, text, tc.want)
		}
	}
}

func TestOneDeliveryIsReadBySupplyNumberOrByItsOrderNumberAndRefusedInTheFilesWords(t *testing.T) {
	t.Parallel()

	r := newRig(t).slow()

	order := r.delivery(map[string]any{"status": 1, "warehouse_id": 117501, "warehouse_name": "Подольск"})
	planned := r.delivery(map[string]any{"status": 2, "supply_date": "2026-10-05"})

	status, one, text := r.deliveryOne(order.PreorderID, "?isPreorderID=true")
	if status != http.StatusOK || one.StatusID != 1 || one.WarehouseID != 117501 || one.WarehouseName != "Подольск" || one.Quantity != 10 || one.SupplyDate != nil {
		t.Fatalf("the order read by its number: %d %s", status, text)
	}

	status, one, text = r.deliveryOne(*planned.SupplyID, "")
	if status != http.StatusOK || one.StatusID != 2 || one.WarehouseID != 507 || one.WarehouseName != "Коледино" || one.UpdatedDate == "" || *one.SupplyDate != "2026-10-05T00:00:00+03:00" {
		t.Fatalf("the planned delivery by its supply number (the fake's default warehouse): %d %s", status, text)
	}

	// «по заказу … найдена поставка …. Используйте поиск по ID поставки».
	if status, _, text = r.deliveryOne(planned.PreorderID, "?isPreorderID=true"); status != http.StatusBadRequest || !strings.Contains(text, "Используйте поиск по ID поставки") {
		t.Fatalf("an order that is already a supply, read as an order: %d %s", status, text)
	}

	cases := []struct {
		name  string
		path  string
		code  int
		words string
	}{
		{name: "an unknown number", path: "/1234", code: http.StatusNotFound, words: "поставка 1234 не найдена"},
		{name: "a number that is no number", path: "/abc", code: http.StatusBadRequest, words: "int32"},
		{name: "a number beyond int32", path: "/4294967296", code: http.StatusBadRequest, words: "int32"},
		{name: "an order number read as a supply's", path: fmt.Sprintf("/%d", order.PreorderID), code: http.StatusNotFound, words: "не найдена"},
	}

	for _, tc := range cases {
		if status, _, text = r.raw(http.MethodGet, pathDeliveries+tc.path, ""); status != tc.code || !strings.Contains(text, tc.words) {
			t.Errorf("%s: %d %s; want %d with %q", tc.name, status, text, tc.code, tc.words)
		}
	}
}

func TestTheGoodsOfADeliveryAreGivenByBarcodeInPagesAndARefusalIsPlainText(t *testing.T) {
	t.Parallel()

	r := newRig(t).slow()

	made := r.delivery(map[string]any{"status": 3, "supply_date": "2026-10-05", "goods": []map[string]any{
		{"barcode": "4600000000011", "units": 10, "nm_id": 777, "tech_size": "M", "vendor_code": "ART-1"},
		{"barcode": "4600000000028", "units": 4},
		{"barcode": "4600000000035", "units": 1},
	}})

	status, _, rows, text := r.deliveryGoods(*made.SupplyID, "?limit=2&offset=0")
	if status != http.StatusOK || len(rows) != 2 || rows[0] != (deliveryGood{Barcode: "4600000000011", VendorCode: "ART-1", NmID: 777, TechSize: "M", Quantity: 10}) {
		t.Fatalf("the first page of two: %d %s", status, text)
	}

	if status, _, rows, text = r.deliveryGoods(*made.SupplyID, "?limit=2&offset=2"); status != http.StatusOK || len(rows) != 1 || rows[0].Barcode != "4600000000035" || rows[0].Quantity != 1 {
		t.Fatalf("the second page: %d %s", status, text)
	}

	if status, _, rows, text = r.deliveryGoods(*made.SupplyID, ""); status != http.StatusOK || len(rows) != 3 {
		t.Fatalf("a page of the default size holds the three: %d %s", status, text)
	}

	if status, _, _, text = r.deliveryGoods(*made.SupplyID, "?offset=9"); status != http.StatusOK || text != "[]" {
		t.Fatalf("a page past the end is an empty array: %d %s", status, text)
	}

	status, header, _, text := r.deliveryGoods(*made.SupplyID, "?limit=1001")
	if status != http.StatusBadRequest || !strings.HasPrefix(header.Get("Content-Type"), "text/plain") || !strings.Contains(text, "limit") {
		t.Fatalf("a refusal of the goods is plain text (07-orders-fbw.yaml): %d %v %s", status, header, text)
	}

	order := r.delivery(map[string]any{"status": 1})
	if status, _, rows, text = r.deliveryGoods(order.PreorderID, "?isPreorderID=true"); status != http.StatusOK || len(rows) != 1 {
		t.Fatalf("the goods of an order, by its number: %d %s", status, text)
	}

	if status, _, _, _ = r.deliveryGoods(1234, ""); status != http.StatusNotFound {
		t.Fatalf("the goods of a delivery that is not there answered %d", status)
	}
}

func TestAcceptingUnitsRaisesTheReadyUnitsAndChangesTheMarkAndAcceptingAllEndsTheDelivery(t *testing.T) {
	t.Parallel()

	r := newRig(t).slow()

	made := r.delivery(map[string]any{"status": 3, "supply_date": "2026-10-05", "goods": []map[string]any{
		{"barcode": "4600000000011", "units": 6}, {"barcode": "4600000000028", "units": 4},
	}})
	id := *made.SupplyID

	_, before, _ := r.deliveryOne(id, "")

	r.control(http.MethodPost, fmt.Sprintf("/__control/deliveries/%d/accept", id), map[string]any{"units": 7}, nil)

	_, after, text := r.deliveryOne(id, "")
	if after.StatusID != 4 || after.Quantity != 10 || after.AcceptedQuantity != 7 || after.ReadyForSaleQuantity != 7 || after.UpdatedDate == before.UpdatedDate {
		t.Fatalf("seven of ten accepted: %s; want status 4, 7 accepted and ready, and another update time than %s", text, before.UpdatedDate)
	}

	_, _, rows, _ := r.deliveryGoods(id, "")
	same(t, "the first goods take the units first", []int{rows[0].ReadyForSaleQuantity, rows[1].ReadyForSaleQuantity}, []int{6, 1})
	same(t, "the accepted units", []int{rows[0].AcceptedQuantity, rows[1].AcceptedQuantity}, []int{6, 1})

	r.control(http.MethodPost, fmt.Sprintf("/__control/deliveries/%d/accept", id), map[string]any{"units": 3}, nil)

	if _, done, text := r.deliveryOne(id, ""); done.StatusID != 5 || done.ReadyForSaleQuantity != 10 || done.UpdatedDate == after.UpdatedDate {
		t.Fatalf("all accepted: %s; want status 5", text)
	}

	// The list gives the new mark too.
	if _, listed, _ := r.deliveryList("?limit=1", `{"statusIDs":[5]}`); len(listed) != 1 || listed[0].UpdatedDate == nil {
		t.Fatalf("the accepted delivery is listed under status 5: %+v", listed)
	}
}

func TestADeliveryIsMovedFromStateToStateAndAnOrderBecomesASupplyWhenItIsPlanned(t *testing.T) {
	t.Parallel()

	r := newRig(t).slow()
	order := r.delivery(map[string]any{"status": 1})

	r.control(http.MethodPost, fmt.Sprintf("/__control/deliveries/%d/status", order.PreorderID), map[string]any{"status": 2, "is_preorder": true, "supply_date": "2026-10-07"}, nil)

	_, rows, text := r.deliveryList("", `{"statusIDs":[2]}`)
	if len(rows) != 1 || rows[0].SupplyID == nil || rows[0].PreorderID != order.PreorderID || *rows[0].SupplyDate != "2026-10-07T00:00:00+03:00" {
		t.Fatalf("the order planned: %s; want a supply that keeps the order's number", text)
	}

	id := *rows[0].SupplyID
	updated := *rows[0].UpdatedDate

	r.control(http.MethodPost, fmt.Sprintf("/__control/deliveries/%d/status", id), map[string]any{"status": 6}, nil)

	_, rows, _ = r.deliveryList("", `{"statusIDs":[6]}`)
	if len(rows) != 1 || *rows[0].UpdatedDate == updated || rows[0].FactDate == nil {
		t.Fatalf("shipped at the gates: %+v; want a new update time and a shipping day", rows)
	}
}

func TestABadControlCallOfDeliveriesIsRefused(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		method string
		path   string
		body   any
	}{
		{name: "a delivery with no goods", path: "/__control/deliveries", body: map[string]any{"status": 2}},
		{name: "a goods row of no units", path: "/__control/deliveries", body: map[string]any{"goods": []map[string]any{{"barcode": "1", "units": 0}}}},
		{name: "a goods row of nothing to name it", path: "/__control/deliveries", body: map[string]any{"goods": []map[string]any{{"units": 1}}}},
		{name: "a goods row of a size that is not there", path: "/__control/deliveries", body: map[string]any{"goods": []map[string]any{{"chrt_id": 999, "units": 1}}}},
		{name: "a status that does not exist", path: "/__control/deliveries", body: map[string]any{"status": 7, "goods": []map[string]any{{"barcode": "1", "units": 1}}}},
		{name: "a box type that does not exist", path: "/__control/deliveries", body: map[string]any{"box_type_id": 3, "goods": []map[string]any{{"barcode": "1", "units": 1}}}},
		{name: "a day that is no day", path: "/__control/deliveries", body: map[string]any{"supply_date": "soon", "goods": []map[string]any{{"barcode": "1", "units": 1}}}},
		{name: "a virtual order", path: "/__control/deliveries", body: map[string]any{"status": 1, "box_type_id": 0, "goods": []map[string]any{{"barcode": "1", "units": 1}}}},
		{name: "an unknown field", path: "/__control/deliveries", body: map[string]any{"colour": "red"}},
		{name: "a status of a delivery that is not there", path: "/__control/deliveries/999/status", body: map[string]any{"status": 3}},
		{name: "a status that does not exist for a delivery", path: "/__control/deliveries/999/status", body: map[string]any{"status": 0}},
		{name: "a number that is no number", path: "/__control/deliveries/abc/status", body: map[string]any{"status": 3}},
		{name: "an acceptance at a delivery that is not there", path: "/__control/deliveries/999/accept", body: map[string]any{"units": 1}},
		{name: "an acceptance of nothing", path: "/__control/deliveries/999/accept", body: map[string]any{"units": 0}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newRig(t)

			if err := r.ctl.Do(r.ctx(), http.MethodPost, tc.path, tc.body, nil); err == nil {
				t.Fatal("the control call was accepted")
			}
		})
	}

	t.Run("an acceptance that is not possible", func(t *testing.T) {
		t.Parallel()

		r := newRig(t)
		planned := r.delivery(map[string]any{"status": 2, "supply_date": "2026-10-05"})
		allowed := r.delivery(map[string]any{"status": 3, "supply_date": "2026-10-05"})

		for name, call := range map[string]struct {
			id    int
			units int
		}{
			"a delivery that has not left the seller": {*planned.SupplyID, 1},
			"more units than the delivery holds":      {*allowed.SupplyID, 11},
		} {
			if err := r.ctl.Do(r.ctx(), http.MethodPost, fmt.Sprintf("/__control/deliveries/%d/accept", call.id), map[string]any{"units": call.units}, nil); err == nil {
				t.Errorf("%s: the control call was accepted", name)
			}
		}

		r.control(http.MethodPost, fmt.Sprintf("/__control/deliveries/%d/accept", *allowed.SupplyID), map[string]any{"units": 10}, nil)

		if err := r.ctl.Do(r.ctx(), http.MethodPost, fmt.Sprintf("/__control/deliveries/%d/accept", *allowed.SupplyID), map[string]any{"units": 1}, nil); err == nil {
			t.Error("a delivery that is accepted whole was accepted again")
		}
	})
}

func TestAGoodsRowOfASizeTakesItsNumbersFromTheCatalogue(t *testing.T) {
	t.Parallel()

	r := newRig(t).slow()

	var product struct {
		ChrtID uint64 `json:"chrt_id"`
		NmID   int    `json:"nm_id"`
	}

	r.control(http.MethodPost, "/__control/products", map[string]any{"article": "ART-9", "tech_size": "L", "skus": []string{"4600000099", "4600000100"}}, &product)

	made := r.delivery(map[string]any{"status": 3, "goods": []map[string]any{{"chrt_id": product.ChrtID, "units": 5}}})

	_, _, rows, text := r.deliveryGoods(*made.SupplyID, "")
	if len(rows) != 1 || rows[0] != (deliveryGood{Barcode: "4600000099", VendorCode: "ART-9", NmID: product.NmID, TechSize: "L", Quantity: 5}) {
		t.Fatalf("the goods of a size of the catalogue: %s", text)
	}
}

func TestACallOfDeliveriesMeetsTheDeniedCategoryOfAToken(t *testing.T) {
	t.Parallel()

	r := newRig(t).slow()
	made := r.delivery(map[string]any{"status": 3})
	r.control(http.MethodPost, "/__control/setup", map[string]any{"denied": []string{"supplies"}}, nil)

	for _, call := range []struct{ method, path, body string }{
		{http.MethodPost, pathDeliveries, `{}`},
		{http.MethodGet, fmt.Sprintf("%s/%d", pathDeliveries, *made.SupplyID), ""},
		{http.MethodGet, fmt.Sprintf("%s/%d/goods", pathDeliveries, *made.SupplyID), ""},
		{http.MethodPost, "/api/v1/supplies", `{}`},
	} {
		status, _, text := r.raw(call.method, call.path, call.body)
		if status != http.StatusForbidden || !strings.Contains(text, "scope is not allowed") {
			t.Errorf("%s %s answered %d %s; want 403 «scope is not allowed for this resource»", call.method, call.path, status, text)
		}
	}

	if status, _, _ := r.raw(http.MethodGet, "/api/v3/warehouses", ""); status != http.StatusOK {
		t.Fatalf("the marketplace is not denied: %d", status)
	}
}

func TestTheThreeMethodsOfDeliveriesShareOneBudgetOfThirtyAMinuteWithABurstOfTen(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	made := r.delivery(map[string]any{"status": 3})

	for i := range 10 {
		status, header, _ := r.raw(http.MethodPost, pathDeliveries, `{}`)
		if status != http.StatusOK || header.Get("X-Ratelimit-Remaining") != fmt.Sprint(9-i) {
			t.Fatalf("call %d: %d, remaining %q; want 200 and %d left", i+1, status, header.Get("X-Ratelimit-Remaining"), 9-i)
		}
	}

	// The three methods count together: the details and the goods meet the empty budget too.
	for _, path := range []string{fmt.Sprintf("/%d", *made.SupplyID), fmt.Sprintf("/%d/goods", *made.SupplyID)} {
		status, header, _ := r.raw(http.MethodGet, pathDeliveries+path, "")
		if status != http.StatusTooManyRequests || header.Get("X-Ratelimit-Retry") != "2" || header.Get("X-Ratelimit-Limit") != "10" {
			t.Fatalf("%s after the burst answered %d, retry %q, limit %q; want 429, 2 seconds, 10", path, status, header.Get("X-Ratelimit-Retry"), header.Get("X-Ratelimit-Limit"))
		}
	}

	r.clock.Advance(2 * time.Second)

	if status, _, _ := r.raw(http.MethodPost, pathDeliveries, `{}`); status != http.StatusOK {
		t.Fatalf("two seconds later a call is taken again: %d", status)
	}

	// The marketplace's own budget is another one.
	if status, left := r.remaining(http.MethodGet, "/api/v3/warehouses", ""); status != http.StatusOK || left != "19" {
		t.Fatalf("the warehouses after all that: %d, remaining %q; want a whole budget of its own", status, left)
	}
}

func TestAMadeUpTokenMayHoldTheCategorySupplies(t *testing.T) {
	t.Parallel()

	if wildberries.CategorySupplies != 1<<10 {
		t.Fatalf("the category «Поставки» is bit 10, got %d", wildberries.CategorySupplies)
	}
}

func TestEveryCallOfDeliveriesIsInTheCallLog(t *testing.T) {
	t.Parallel()

	r := newRig(t).slow()
	made := r.delivery(map[string]any{"status": 3})

	r.deliveryList("", `{}`)
	r.deliveryOne(*made.SupplyID, "")
	r.deliveryGoods(*made.SupplyID, "")

	calls, err := r.ctl.Calls(r.ctx())
	if err != nil {
		t.Fatalf("Calls: %v", err)
	}

	var got []string

	for _, c := range calls {
		got = append(got, c.Method+" "+c.Path)
	}

	same(t, "the calls", got, []string{
		"POST /supplies-api.wildberries.ru/api/v1/supplies",
		fmt.Sprintf("GET /supplies-api.wildberries.ru/api/v1/supplies/%d", *made.SupplyID),
		fmt.Sprintf("GET /supplies-api.wildberries.ru/api/v1/supplies/%d/goods", *made.SupplyID),
	})
}
