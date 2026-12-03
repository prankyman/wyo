package wildberries_test

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/contracttest"
	"github.com/prankyman/wyo/internal/marketplace/wildberries"
)

// suppliesFixture is the control calls of the fake Wildberries for the case of supplies.read (Plan 14). A delivery on the way is one
// whose shipping Wildberries allowed (status 3); a planned one is status 2. The key that lacks the category is the form's field
// "lacking".
func suppliesFixture(r *rig) contracttest.SuppliesFixture {
	return contracttest.SuppliesFixture{
		NewDelivery: func(t *testing.T, key map[string]string, d contracttest.DeliverySpec) string {
			status := 2
			if d.Stage == marketplace.StageOnTheWay {
				status = 3
			}

			var made struct {
				SupplyID int `json:"supply_id"`
			}

			r.control(t, key["token"], http.MethodPost, "/__control/deliveries", map[string]any{
				"status": status, "supply_date": d.Day, "goods": []map[string]any{{"chrt_id": chrtNumber(t, d.Product), "units": d.Units}},
			}, &made)

			return strconv.Itoa(made.SupplyID)
		},
		Accept: func(t *testing.T, key map[string]string, number string, units int64) {
			r.control(t, key["token"], http.MethodPost, "/__control/deliveries/"+number+"/accept", map[string]any{"units": units}, nil)
		},
		Lacking: func(t *testing.T) map[string]string {
			return map[string]string{"token": r.token(t), "lacking": "supplies"}
		},
	}
}

// newDelivery makes a delivery at the fake and gives its supply number (0 for an order that has none) and its order's.
func (r *rig) newDelivery(t *testing.T, token string, spec map[string]any) (supply, preorder int) {
	t.Helper()

	var made struct {
		SupplyID   *int `json:"supply_id"`
		PreorderID int  `json:"preorder_id"`
	}

	r.control(t, token, http.MethodPost, "/__control/deliveries", spec, &made)

	if made.SupplyID != nil {
		supply = *made.SupplyID
	}

	return supply, made.PreorderID
}

// chrtNumber reads the number of a size as the control call takes it.
func chrtNumber(t *testing.T, chrt string) uint64 {
	t.Helper()

	n, err := strconv.ParseUint(chrt, 10, 64)
	if err != nil {
		t.Fatalf("a size's number %q: %v", chrt, err)
	}

	return n
}

// goodsOf is the control call's goods of the barcodes and their units.
func goodsOf(rows ...any) []map[string]any {
	var goods []map[string]any

	for i := 0; i+1 < len(rows); i += 2 {
		goods = append(goods, map[string]any{"barcode": rows[i], "units": rows[i+1]})
	}

	return goods
}

func deliveriesOf(t *testing.T, r *rig, conn marketplace.Conn, catalogue []marketplace.Product, known map[string]string) ([]marketplace.Delivery, error) {
	t.Helper()

	return r.adapter.Deliveries(t.Context(), conn, catalogue, known)
}

// deliveryStub answers the three methods with what a test gives, each as "<status> <body>".
type deliveryStub struct {
	list, details, goods string
}

func (s deliveryStub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	answer := s.list

	switch {
	case strings.HasSuffix(r.URL.Path, "/goods"):
		answer = s.goods
	case r.Method == http.MethodGet:
		answer = s.details
	}

	status, body, _ := strings.Cut(answer, " ")
	code, _ := strconv.Atoi(status)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	_, _ = w.Write([]byte(body))
}

const (
	// oneDelivery is a list of one delivery on the way, as the file's example writes one.
	oneDelivery = `200 [{"supplyID":77,"preorderID":66,"phone":"+7 903 *** 98 62","createDate":"2026-11-10T10:00:00+03:00","supplyDate":"2026-11-20T00:00:00+03:00","updatedDate":"2026-11-12T09:30:00+03:00","statusID":3,"boxTypeID":2}]`
	// oneDetails is the delivery's details, with the warehouse.
	oneDetails = `200 {"statusID":3,"boxTypeID":2,"warehouseID":507,"warehouseName":"Коледино","quantity":10,"acceptedQuantity":0,"readyForSaleQuantity":0,"unloadingQuantity":0,"createDate":"x","phone":"x","actualWarehouseName":"","transitWarehouseName":""}`
	oneGoods   = `200 [{"barcode":"4600000000011","vendorCode":"ART-1","nmID":5,"techSize":"M","quantity":10,"readyForSaleQuantity":0,"needKiz":false}]`
)

func TestTheAdapterClaimsSuppliesReadInTheCategorySuppliesWithoutASandboxAndReadsNoWriteMethod(t *testing.T) {
	t.Parallel()

	a := wildberries.New(wildberries.Options{})
	desc := a.Describe()

	if !desc.Supports(marketplace.SuppliesRead) || desc.OnTheWayCategory != "supplies" || desc.OnTheWayInStock {
		t.Fatalf("the description: supplies.read %v, category %q, in stock %v; want the part, «supplies» and deliveries read one by one",
			desc.Supports(marketplace.SuppliesRead), desc.OnTheWayCategory, desc.OnTheWayInStock)
	}

	if a.Capable(marketplace.SuppliesRead, true) || !a.Capable(marketplace.SuppliesRead, false) {
		t.Fatal("a test key reads no deliveries (no sandbox host serves them), a real one does")
	}

	if !slices.Contains(a.Hosts(), "supplies-api.wildberries.ru") {
		t.Fatalf("the hosts %v lack supplies-api.wildberries.ru", a.Hosts())
	}

	limit, ok := a.Limit("supplies", false)
	if !ok || limit.Interval != 2*time.Second || limit.Burst != 10 || limit.ErrorCost != 1 ||
		limit.RemainingHeader != "X-Ratelimit-Remaining" || limit.RetryHeader != "X-Ratelimit-Retry" {
		t.Fatalf("the group supplies: %+v, %v; want 30 a minute as one every 2 seconds with a burst of 10, and Wildberries' headers", limit, ok)
	}

	found := map[string]string{}

	for _, route := range a.Routes() {
		if route.Category == "supplies" {
			found[route.Method+" "+route.Template] = route.Group

			if route.Write {
				t.Errorf("the route %+v; the deliveries are only read", route)
			}
		}
	}

	want := map[string]string{
		"POST /api/v1/supplies": "supplies", "GET /api/v1/supplies/{ID}": "supplies", "GET /api/v1/supplies/{ID}/goods": "supplies",
	}
	if !reflect.DeepEqual(found, want) {
		t.Fatalf("the routes of the category «Поставки» %v, want %v", found, want)
	}
}

func TestADeliveryIsReadWhole(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	chrt, nm := r.newProduct(t, token, map[string]any{"article": "ART-1", "title": "Рубашка", "tech_size": "M", "skus": []string{"4600000000011"}})
	catalogue := []marketplace.Product{{Number: chrt, Card: nm, Article: "ART-1", Name: "Рубашка", Size: "M", Barcodes: []string{"4600000000011"}}}

	id, _ := r.newDelivery(t, token, map[string]any{
		"status": 4, "supply_date": "2026-11-20", "warehouse_id": 117501, "warehouse_name": "Подольск",
		"goods": []map[string]any{{"chrt_id": chrtNumber(t, chrt), "units": 10}, {"barcode": "4609999999999", "units": 3, "nm_id": 9, "vendor_code": "OTHER"}},
	})
	r.control(t, token, http.MethodPost, "/__control/deliveries/"+strconv.Itoa(id)+"/accept", map[string]any{"units": 4}, nil)

	got, err := deliveriesOf(t, r, r.connEveryMinute(t, token), catalogue, nil)
	if err != nil || len(got) != 1 {
		t.Fatalf("Deliveries = %+v, %v; want the one delivery", got, err)
	}

	if _, err := time.Parse(time.RFC3339, got[0].Updated); err != nil {
		t.Fatalf("the mark %q is not the moment Wildberries wrote: %v", got[0].Updated, err)
	}

	want := marketplace.Delivery{
		Number: strconv.Itoa(id), Cabinet: strconv.Itoa(id), State: "Идёт приёмка", Stage: marketplace.StageOnTheWay,
		Warehouse: "117501", WarehouseName: "Подольск", Day: "2026-11-20", Updated: got[0].Updated,
		Units: []marketplace.DeliveryUnits{
			{Product: chrt, Card: nm, Size: "M", Barcode: "4600000000011", Article: "ART-1", Planned: 10, Remaining: 6},
			// Accepting units takes the first goods first, so every unit of the second row is still to come.
			{Barcode: "4609999999999", Planned: 3, Remaining: 3},
		},
	}

	if !reflect.DeepEqual(got[0], want) {
		t.Fatalf("the delivery\n got  %+v\n want %+v", got[0], want)
	}
}

func TestOnlyTheStatesThatCountAreAskedAVirtualDeliveryIsLeftOutAndAnAcceptedOneIsNotListed(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)

	order, orderPreorder := r.newDelivery(t, token, map[string]any{"status": 1, "goods": goodsOf("4600000000011", 5)})
	planned, _ := r.newDelivery(t, token, map[string]any{"status": 2, "supply_date": "2026-11-25", "goods": goodsOf("4600000000011", 5)})
	allowed, _ := r.newDelivery(t, token, map[string]any{"status": 3, "supply_date": "2026-11-20", "goods": goodsOf("4600000000011", 5)})
	accepting, _ := r.newDelivery(t, token, map[string]any{"status": 4, "supply_date": "2026-11-19", "goods": goodsOf("4600000000011", 5)})
	accepted, _ := r.newDelivery(t, token, map[string]any{"status": 5, "supply_date": "2026-11-01", "goods": goodsOf("4600000000011", 5)})
	gates, _ := r.newDelivery(t, token, map[string]any{"status": 6, "supply_date": "2026-11-18", "goods": goodsOf("4600000000011", 5)})
	virtual, _ := r.newDelivery(t, token, map[string]any{"status": 3, "box_type_id": 0, "goods": goodsOf("4600000000011", 5)})

	got, err := deliveriesOf(t, r, r.connEveryMinute(t, token), nil, nil)
	if err != nil {
		t.Fatalf("Deliveries: %v", err)
	}

	type view struct{ number, cabinet, state, stage string }

	var seen []view

	for _, d := range got {
		seen = append(seen, view{d.Number, d.Cabinet, d.State, d.Stage})
	}

	// The list is read newest first, as the fake gives it; the deliveries that never count are not here.
	want := []view{
		{strconv.Itoa(gates), strconv.Itoa(gates), "Отгружено на воротах", marketplace.StageOnTheWay},
		{strconv.Itoa(accepting), strconv.Itoa(accepting), "Идёт приёмка", marketplace.StageOnTheWay},
		{strconv.Itoa(allowed), strconv.Itoa(allowed), "Отгрузка разрешена", marketplace.StageOnTheWay},
		{strconv.Itoa(planned), strconv.Itoa(planned), "Запланировано", marketplace.StagePlanned},
		{"preorder-" + strconv.Itoa(orderPreorder), strconv.Itoa(orderPreorder), "Не запланировано", marketplace.StagePlanned},
	}

	if !reflect.DeepEqual(seen, want) {
		t.Fatalf("the deliveries read %+v, want %+v (order %d, accepted %d and virtual %d are left out)", seen, want, order, accepted, virtual)
	}

	asked := r.callsTo(t, token, http.MethodPost, "/api/v1/supplies")
	if len(asked) != 1 || !strings.Contains(asked[0].Query, "limit=1000") || !strings.Contains(asked[0].Query, "offset=0") ||
		!strings.Contains(strings.ReplaceAll(asked[0].Body, " ", ""), `"statusIDs":[1,2,3,4,6]`) {
		t.Fatalf("the list was asked %+v; want one call for the statuses 1, 2, 3, 4 and 6, a thousand at a time", asked)
	}
}

func TestAnOrderThatIsNoSupplyYetIsReadByItsOwnNumberAndKeepsItsOwnNumber(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	_, preorder := r.newDelivery(t, token, map[string]any{"status": 1, "goods": goodsOf("4600000000011", 7)})

	got, err := deliveriesOf(t, r, r.connEveryMinute(t, token), nil, nil)
	if err != nil || len(got) != 1 {
		t.Fatalf("Deliveries = %+v, %v", got, err)
	}

	d := got[0]
	if d.Number != "preorder-"+strconv.Itoa(preorder) || d.Cabinet != strconv.Itoa(preorder) || d.Day != "" || d.Warehouse != "507" ||
		len(d.Units) != 1 || d.Units[0].Planned != 7 || d.Units[0].Remaining != 7 {
		t.Fatalf("the order %+v", d)
	}

	for _, suffix := range []string{fmt.Sprintf("/api/v1/supplies/%d", preorder), fmt.Sprintf("/api/v1/supplies/%d/goods", preorder)} {
		asked := r.callsTo(t, token, http.MethodGet, suffix)
		if len(asked) != 1 || !strings.Contains(asked[0].Query, "isPreorderID=true") {
			t.Fatalf("%s was asked %+v; want one call, by the order's number (isPreorderID=true)", suffix, asked)
		}
	}
}

func TestTheDetailsAndTheGoodsAreReadOnlyForADeliveryWhoseMarkChanged(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	conn := r.connEveryMinute(t, token)

	first, _ := r.newDelivery(t, token, map[string]any{"status": 3, "supply_date": "2026-11-20", "goods": goodsOf("4600000000011", 10)})
	second, _ := r.newDelivery(t, token, map[string]any{"status": 3, "supply_date": "2026-11-21", "goods": goodsOf("4600000000028", 4)})

	got, err := deliveriesOf(t, r, conn, nil, nil)
	if err != nil || len(got) != 2 {
		t.Fatalf("Deliveries = %+v, %v", got, err)
	}

	known := map[string]string{}
	for _, d := range got {
		known[d.Number] = d.Updated
	}

	askedBefore := len(r.calls(t, token))

	again, err := deliveriesOf(t, r, conn, nil, known)
	if err != nil || len(again) != 2 {
		t.Fatalf("Deliveries again = %+v, %v", again, err)
	}

	for _, d := range again {
		// A delivery whose mark is the one known carries what the list gave and nothing more: its warehouse and units are the kept ones.
		if !d.Unchanged || d.Number == "" || d.Stage != marketplace.StageOnTheWay || d.State != "Отгрузка разрешена" || d.Updated != known[d.Number] || d.Day == "" || len(d.Units) != 0 || d.Warehouse != "" {
			t.Errorf("a delivery of a known mark: %+v", d)
		}
	}

	if calls := r.calls(t, token)[askedBefore:]; len(calls) != 1 {
		t.Fatalf("the second reading asked %v; want the list only", calls)
	}

	r.control(t, token, http.MethodPost, "/__control/deliveries/"+strconv.Itoa(second)+"/accept", map[string]any{"units": 1}, nil)

	askedBefore = len(r.calls(t, token))

	changed, err := deliveriesOf(t, r, conn, nil, known)
	if err != nil || len(changed) != 2 {
		t.Fatalf("Deliveries after a change = %+v, %v", changed, err)
	}

	byNumber := map[string]marketplace.Delivery{}
	for _, d := range changed {
		byNumber[d.Number] = d
	}

	if !byNumber[strconv.Itoa(first)].Unchanged || byNumber[strconv.Itoa(second)].Unchanged || byNumber[strconv.Itoa(second)].Units[0].Remaining != 3 {
		t.Fatalf("the delivery accepted from is read again, the other is not: %+v", changed)
	}

	wantCalls := []string{
		"POST /supplies-api.wildberries.ru/api/v1/supplies",
		fmt.Sprintf("GET /supplies-api.wildberries.ru/api/v1/supplies/%d", second),
		fmt.Sprintf("GET /supplies-api.wildberries.ru/api/v1/supplies/%d/goods", second),
	}
	if calls := r.calls(t, token)[askedBefore:]; !reflect.DeepEqual(calls, wantCalls) {
		t.Fatalf("the third reading asked %v, want %v", calls, wantCalls)
	}
}

func TestTheListAndTheGoodsAreReadInPagesUntilAShortOneAndABarcodeSeenTwiceIsAddedUp(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	r.adapter = wildberries.New(wildberries.Options{TestBase: r.kit.URL, DeliveriesPage: 2, DeliveryGoodsPage: 2})

	for range 5 {
		r.newDelivery(t, token, map[string]any{"status": 3, "goods": goodsOf("4600000000011", 1)})
	}

	many, _ := r.newDelivery(t, token, map[string]any{"status": 3, "goods": goodsOf("4600000000011", 4, "4600000000028", 3, "4600000000011", 5, "4600000000035", 1, "4600000000042", 2)})

	got, err := deliveriesOf(t, r, r.connEveryMinute(t, token), nil, nil)
	if err != nil || len(got) != 6 {
		t.Fatalf("Deliveries = %d, %v; want six", len(got), err)
	}

	if asked := r.callsTo(t, token, http.MethodPost, "/api/v1/supplies"); len(asked) != 4 {
		t.Fatalf("the list of six was asked %d times, two a page; want 4: three full pages and the empty one that ends it", len(asked))
	}

	if asked := r.callsTo(t, token, http.MethodGet, fmt.Sprintf("/api/v1/supplies/%d/goods", many)); len(asked) != 3 {
		t.Fatalf("the goods of five rows were asked %d times, two a page; want 3", len(asked))
	}

	var seen []marketplace.DeliveryUnits

	for _, d := range got {
		if d.Number == strconv.Itoa(many) {
			seen = d.Units
		}
	}

	// A barcode that comes twice in one delivery (a box each) is one row with the units added up.
	want := []marketplace.DeliveryUnits{
		{Barcode: "4600000000011", Planned: 9, Remaining: 9},
		{Barcode: "4600000000028", Planned: 3, Remaining: 3},
		{Barcode: "4600000000035", Planned: 1, Remaining: 1},
		{Barcode: "4600000000042", Planned: 2, Remaining: 2},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Fatalf("the units %+v, want %+v", seen, want)
	}
}

func TestTheUnitsNotInSaleAreTheQuantityLessWhatIsReadyForSaleAndNeverBelowNothing(t *testing.T) {
	t.Parallel()

	stub := newStubRig(t, deliveryStub{list: oneDelivery, details: oneDetails, goods: `200 [
		{"barcode":"b-1","quantity":10,"readyForSaleQuantity":4,"nmID":1,"techSize":"M","vendorCode":"A"},
		{"barcode":"b-2","quantity":10,"readyForSaleQuantity":null,"nmID":1,"techSize":"M","vendorCode":"A"},
		{"barcode":"b-3","quantity":10,"readyForSaleQuantity":12,"nmID":1,"techSize":"M","vendorCode":"A"},
		{"barcode":"b-3","quantity":5,"readyForSaleQuantity":0,"nmID":1,"techSize":"M","vendorCode":"A"}
	]`})

	got, err := deliveriesOf(t, stub, stub.connEveryMinute(t, "a-token"), nil, nil)
	if err != nil || len(got) != 1 {
		t.Fatalf("Deliveries = %+v, %v", got, err)
	}

	want := []marketplace.DeliveryUnits{
		{Barcode: "b-1", Planned: 10, Remaining: 6}, {Barcode: "b-2", Planned: 10, Remaining: 10}, {Barcode: "b-3", Planned: 15, Remaining: 5},
	}
	if !reflect.DeepEqual(got[0].Units, want) {
		t.Fatalf("the units %+v, want %+v", got[0].Units, want)
	}
}

func TestADayIsTheDayWildberriesWroteAndOneItDidNotWriteIsNone(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name, supplyDate, want string
	}{
		{name: "midnight Moscow time", supplyDate: `"2026-11-20T00:00:00+03:00"`, want: "2026-11-20"},
		{name: "another offset keeps its own day", supplyDate: `"2026-11-20T23:30:00-05:00"`, want: "2026-11-20"},
		{name: "a plain day", supplyDate: `"2026-11-20"`, want: "2026-11-20"},
		{name: "null", supplyDate: `null`, want: ""},
		{name: "a text that is no day", supplyDate: `"soon"`, want: ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			list := `200 [{"supplyID":77,"preorderID":66,"supplyDate":` + tc.supplyDate + `,"updatedDate":"2026-11-12T09:30:00+03:00","statusID":3,"boxTypeID":2}]`
			stub := newStubRig(t, deliveryStub{list: list, details: oneDetails, goods: oneGoods})

			got, err := deliveriesOf(t, stub, stub.connEveryMinute(t, "a-token"), nil, nil)
			if err != nil || len(got) != 1 || got[0].Day != tc.want {
				t.Fatalf("Deliveries = %+v, %v; want the day %q", got, err, tc.want)
			}
		})
	}
}

func TestAStateThatIsNotOneOfTheSixIsShownByItsNumberAndCountsNothingForTheEngineToNote(t *testing.T) {
	t.Parallel()

	list := `200 [{"supplyID":77,"preorderID":66,"updatedDate":"2026-11-12T09:30:00+03:00","statusID":9,"boxTypeID":2}]`
	stub := newStubRig(t, deliveryStub{list: list, details: oneDetails, goods: oneGoods})

	got, err := deliveriesOf(t, stub, stub.connEveryMinute(t, "a-token"), nil, nil)
	if err != nil || len(got) != 1 || got[0].Stage != marketplace.StageUnknown || got[0].State != "9" || got[0].Cabinet != "77" {
		t.Fatalf("Deliveries = %+v, %v; want one delivery of the stage unknown, its state the number 9", got, err)
	}
}

func TestADeliveryWithoutAnyNumberToReadItByIsLeftOutAndOneThatIsNoMoreIsLeftOutToo(t *testing.T) {
	t.Parallel()

	list := `200 [
		{"supplyID":null,"preorderID":0,"updatedDate":"2026-11-12T09:30:00+03:00","statusID":1,"boxTypeID":2},
		{"supplyID":78,"preorderID":66,"updatedDate":"2026-11-12T09:30:00+03:00","statusID":3,"boxTypeID":2}
	]`

	// Wildberries lists a delivery and then does not know it: 404 for the details.
	stub := newStubRig(t, deliveryStub{list: list, details: `404 {"title":"not found","detail":"поставка 78 не найдена"}`, goods: oneGoods})

	got, err := deliveriesOf(t, stub, stub.connEveryMinute(t, "a-token"), nil, nil)
	if err != nil || len(got) != 0 {
		t.Fatalf("Deliveries = %+v, %v; want none and no error", got, err)
	}

	gone := newStubRig(t, deliveryStub{list: oneDelivery, details: oneDetails, goods: `404 not found`})

	got, err = deliveriesOf(t, gone, gone.connEveryMinute(t, "a-token"), nil, nil)
	if err != nil || len(got) != 0 {
		t.Fatalf("Deliveries = %+v, %v; want none and no error for goods that are no more", got, err)
	}
}

func TestATestKeyAndAKeyWithoutSuppliesReadNothingAndAskNobody(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	r.newDelivery(t, token, map[string]any{"status": 3, "goods": goodsOf("4600000000011", 1)})

	for name, conn := range map[string]marketplace.Conn{
		"a test key":               r.conn(t, token, true),
		"a key without «Поставки»": r.connLacking(t, token, false, "supplies"),
	} {
		got, err := deliveriesOf(t, r, conn, nil, nil)
		if err != nil || got != nil {
			t.Errorf("%s: %+v, %v; want nothing and no error", name, got, err)
		}
	}

	if calls := r.calls(t, token); len(calls) != 0 {
		t.Fatalf("the fake was asked %v; a key that cannot read deliveries asks nobody", calls)
	}
}

func TestAKeyThatWildberriesDeniesSuppliesIsARefusalWithoutAStop(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	r.control(t, token, http.MethodPost, "/__control/setup", map[string]any{"denied": []string{"supplies"}}, nil)

	_, err := deliveriesOf(t, r, r.connEveryMinute(t, token), nil, nil)

	if got := refusalOf(t, err); got.Code != "category_missing" || got.Params["category"] != "supplies" || got.StopsJobs || got.State != "" {
		t.Fatalf("the refusal %+v; want «category missing» for «supplies», stopping nothing", got)
	}
}

func TestARefusedPageAnAnswerThatIsNoJSONAndATooManyRequestsAreAnErrorAndNoDelivery(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		stub deliveryStub
		want string
	}{
		{name: "the list refused", stub: deliveryStub{list: `400 {"title":"bad","detail":"Выберите значение параметра"}`}, want: "request_refused"},
		{name: "the list refused for the token", stub: deliveryStub{list: `401 {"title":"token expired"}`}, want: "key_refused"},
		{name: "the details refused", stub: deliveryStub{list: oneDelivery, details: `400 {"title":"bad","detail":"неверный формат id (должен быть int32)"}`}, want: "request_refused"},
		{name: "the goods refused in plain text", stub: deliveryStub{list: oneDelivery, details: oneDetails, goods: `400 limit is a number from 1 to 1000`}, want: "request_refused"},
		{name: "the list that is no JSON", stub: deliveryStub{list: `200 Bad Gateway`}},
		{name: "the list that is an object", stub: deliveryStub{list: `200 {"supplyID":1}`}},
		{name: "the details that are no JSON", stub: deliveryStub{list: oneDelivery, details: `200 Bad Gateway`}},
		{name: "the goods that are no JSON", stub: deliveryStub{list: oneDelivery, details: oneDetails, goods: `200 Bad Gateway`}},
		{name: "the goods cut short", stub: deliveryStub{list: oneDelivery, details: oneDetails, goods: `200 [{"barcode":"b-1","quantity":`}},
		{name: "units below nothing", stub: deliveryStub{list: oneDelivery, details: oneDetails, goods: `200 [{"barcode":"b-1","quantity":-3}]`}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			stub := newStubRig(t, tc.stub)

			got, err := deliveriesOf(t, stub, stub.connEveryMinute(t, "a-token"), nil, nil)
			if err == nil || len(got) != 0 {
				t.Fatalf("Deliveries = %+v, %v; want an error and no delivery", got, err)
			}

			if tc.want != "" {
				if refusal := refusalOf(t, err); refusal.Code != tc.want {
					t.Fatalf("the refusal %+v; want %s", refusal, tc.want)
				}
			}
		})
	}

	limited := newStubRig(t, salesStub(http.StatusTooManyRequests, `{"title":"Too Many Requests","detail":"too many requests"}`, "X-Ratelimit-Retry", "7200"))

	_, err := deliveriesOf(t, limited, limited.conn(t, "a-token", false), nil, nil)

	var called *marketplace.CallError
	if !errors.As(err, &called) || called.Status != http.StatusTooManyRequests || called.RetryAt.IsZero() {
		t.Fatalf("a 429 that asks for two hours: %v; want the caller's error with the moment to come back", err)
	}
}

func TestNoKeyIsInAnErrorOrAnAnswerOfTheDeliveries(t *testing.T) {
	t.Parallel()

	stub := newStubRig(t, deliveryStub{list: `401 {"title":"token expired"}`})

	_, err := deliveriesOf(t, stub, stub.connEveryMinute(t, "the-secret-token-value"), nil, nil)
	if err == nil || strings.Contains(err.Error(), "the-secret-token-value") {
		t.Fatalf("the error %v must not hold the key", err)
	}
}
