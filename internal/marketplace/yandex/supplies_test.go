package yandex_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/yandex"
)

// The goods on their way to Яндекс Маркет's own warehouses (Plan 14, section D): the supply requests of the shops of FBY.
const (
	pathRequests = "/supply-requests"
	pathItems    = "/supply-requests/items"

	ownWarehouse     = "9001"
	ownWarehouseName = "Склад Маркета Тарусское"
)

// supply makes a request at the shop of FBY of the key, with one product, SHIRT, 10 units, to the warehouse 9001, unless the spec says
// otherwise; it returns the request's number in the API, which is the delivery's number.
func (r *rig) supply(t *testing.T, key marketplace.Key, spec map[string]any) string {
	t.Helper()

	in := map[string]any{"campaign_id": shopFBY, "warehouse_id": 9001, "warehouse_name": ownWarehouseName}

	if _, items := spec["items"]; !items {
		in["offer_id"], in["units"] = "SHIRT", 10
	}

	for k, v := range spec {
		in[k] = v
	}

	out := r.control(t, key, "/__control/supplies", in)

	id, ok := out["request_id"].(float64)
	if !ok {
		t.Fatalf("the fake gave no request number: %v", out)
	}

	return strconv.FormatInt(int64(id), 10)
}

// apiNumber is a request's number in the API, which the control calls take as a number.
func apiNumber(t *testing.T, id string) int64 {
	t.Helper()

	n, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		t.Fatalf("the request number %q is not a number", id)
	}

	return n
}

// deliveries reads the key's catalogue and then its deliveries, with the marks known.
func (r *rig) deliveries(t *testing.T, key marketplace.Key, known map[string]string, missing ...string) ([]marketplace.Delivery, error) {
	t.Helper()

	conn := r.conn(t, key, missing...)

	page, err := r.adapter.Products(t.Context(), conn, "")
	if err != nil {
		t.Fatalf("Products: %v", err)
	}

	return r.adapter.Deliveries(t.Context(), conn, page.Products, known)
}

func deliveryOf(t *testing.T, list []marketplace.Delivery, number string) marketplace.Delivery {
	t.Helper()

	i := slices.IndexFunc(list, func(d marketplace.Delivery) bool { return d.Number == number })
	if i < 0 {
		t.Fatalf("the delivery %s is not in %+v", number, list)
	}

	return list[i]
}

func numbersOf(list []marketplace.Delivery) []string {
	out := make([]string, len(list))
	for i, d := range list {
		out[i] = d.Number
	}

	return out
}

// withCards gives the product SHIRT a card (market_sku) at the fake.
func withCards(s setup) {
	s["offers"] = []map[string]any{
		{"offer_id": "SHIRT", "barcodes": []string{"4600001"}, "market_sku": 1001},
		{"offer_id": "SOCKS", "barcodes": []string{"4600002"}},
	}
}

func TestADeliveryOnItsWayIsGivenWithItsNumbersStateStageWarehouseDayAndUnitsOfEachProduct(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, withCards)
	id := r.supply(t, key, map[string]any{
		"status": "WAREHOUSE_HANDLING", "day": "2026-12-05",
		"items": []map[string]any{
			{"offer_id": "SHIRT", "plan_count": 10, "fact_count": 4}, {"offer_id": "GHOST", "plan_count": 3}, {"offer_id": "SOCKS", "plan_count": 6, "fact_count": 6},
		},
	})

	list, err := r.deliveries(t, key, nil)
	if err != nil || len(list) != 1 {
		t.Fatalf("Deliveries = %+v, %v; want the one delivery", list, err)
	}

	got := list[0]
	if _, err := time.Parse(time.RFC3339Nano, got.Updated); err != nil {
		t.Fatalf("the mark of the last change %q is not a moment: %v", got.Updated, err)
	}

	want := marketplace.Delivery{
		Number: id, Cabinet: "SUP-" + id, State: "WAREHOUSE_HANDLING", Stage: marketplace.StageOnTheWay, Warehouse: ownWarehouse,
		WarehouseName: ownWarehouseName, Day: "2026-12-05", Updated: got.Updated,
		Units: []marketplace.DeliveryUnits{
			{Product: "SHIRT", Card: "1001", Article: "SHIRT", Planned: 10, Remaining: 6},
			// A product the catalogue does not have is kept with its article alone.
			{Article: "GHOST", Planned: 3, Remaining: 3},
			{Product: "SOCKS", Article: "SOCKS", Planned: 6, Remaining: 0},
		},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("the delivery\n got %+v\nwant %+v", got, want)
	}
}

// The stage of each state (SOW Y3.1, as the plan's section D reads it).
var stagesOfStates = []struct {
	state string
	stage string
}{
	{"REGISTERED_IN_ELECTRONIC_QUEUE", marketplace.StageOnTheWay},
	{"ARRIVED_TO_SERVICE", marketplace.StageOnTheWay},
	{"ARRIVED_TO_XDOC_SERVICE", marketplace.StageOnTheWay},
	{"SHIPPED_TO_SERVICE", marketplace.StageOnTheWay},
	{"WAREHOUSE_HANDLING", marketplace.StageOnTheWay},
	{"WAREHOUSE_SIGNED_ACT", marketplace.StageOnTheWay},
	{"CREATED", marketplace.StagePlanned},
	{"VALIDATED", marketplace.StagePlanned},
	{"PUBLISHED", marketplace.StagePlanned},
	{"ACCEPTED_BY_WAREHOUSE_SYSTEM", marketplace.StagePlanned},
	{"NEED_PREPARATION", marketplace.StagePlanned},
	{"FINISHED", marketplace.StageNothing},
	{"CANCELLED", marketplace.StageNothing},
	{"INVALID", marketplace.StageNothing},
	{"CANCELLATION_REQUESTED", marketplace.StageKept},
	{"CANCELLATION_REJECTED", marketplace.StageKept},
	// The states of a withdrawal, a disposal and a move: no delivery of the seller is in them, and the adapter does not know them.
	{"READY_FOR_UTILIZATION", marketplace.StageUnknown},
	{"READY_TO_WITHDRAW", marketplace.StageUnknown},
	{"TRANSIT_MOVING", marketplace.StageUnknown},
	{"A_STATE_THAT_IS_NEW", marketplace.StageUnknown},
}

func TestEveryStateOfARequestIsReadAsTheStageTheTableGives(t *testing.T) {
	t.Parallel()

	for _, tc := range stagesOfStates {
		if got := yandex.StageOfState(tc.state); got != tc.stage {
			t.Errorf("the state %s is read as %q, want %q", tc.state, got, tc.stage)
		}
	}
}

func TestTheRequestsAskedForAreOfTheTypeSupplyAndOfTheStatesThatCountOrMayCountAndNoOtherIsGiven(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	made := map[string]string{}

	for _, tc := range stagesOfStates {
		// A state of another kind of request is not one a request for a supply can be in at the fake.
		if tc.stage == marketplace.StageUnknown {
			continue
		}

		made[tc.state] = r.supply(t, key, map[string]any{"status": tc.state})
	}

	// A withdrawal and a disposal are never a delivery, whatever their state.
	withdrawal := r.supply(t, key, map[string]any{"type": "WITHDRAW", "status": "CREATED"})
	disposal := r.supply(t, key, map[string]any{"type": "UTILIZATION", "status": "SHIPPED_TO_SERVICE"})

	list, err := r.deliveries(t, key, nil)
	if err != nil {
		t.Fatalf("Deliveries: %v", err)
	}

	for _, tc := range stagesOfStates {
		number, ok := made[tc.state]
		if !ok {
			continue
		}

		// What counts nothing in the end (accepted, cancelled, refused) is not asked for: such a request is no longer given.
		if tc.stage == marketplace.StageNothing {
			if slices.Contains(numbersOf(list), number) {
				t.Errorf("the request in %s is given, but a finished one is not asked for", tc.state)
			}

			continue
		}

		if d := deliveryOf(t, list, number); d.Stage != tc.stage || d.State != tc.state {
			t.Errorf("the request in %s is given as %q in the stage %q, want %q", tc.state, d.State, d.Stage, tc.stage)
		}
	}

	if slices.Contains(numbersOf(list), withdrawal) || slices.Contains(numbersOf(list), disposal) {
		t.Errorf("a withdrawal or a disposal is given: %v", numbersOf(list))
	}

	// What was asked of Яндекс Маркет: the type and the states, the page of 100.
	calls := r.callsTo(t, key, pathRequests)
	if len(calls) != 1 {
		t.Fatalf("%d calls for the list, want 1", len(calls))
	}

	var body struct {
		Types    []string `json:"requestTypes"`
		Statuses []string `json:"requestStatuses"`
	}

	if err := json.Unmarshal([]byte(calls[0].Body), &body); err != nil {
		t.Fatalf("the body %q: %v", calls[0].Body, err)
	}

	var asked []string

	for _, tc := range stagesOfStates {
		if tc.stage != marketplace.StageNothing && tc.stage != marketplace.StageUnknown {
			asked = append(asked, tc.state)
		}
	}

	slices.Sort(asked)
	slices.Sort(body.Statuses)

	if !slices.Equal(body.Types, []string{"SUPPLY"}) || !slices.Equal(body.Statuses, asked) || !strings.Contains(calls[0].Query, "limit=100") {
		t.Fatalf("the list was asked for the types %v, the states %v and the query %q; want SUPPLY, %v and a page of 100", body.Types, body.Statuses, calls[0].Query, asked)
	}
}

func TestAParentWithChildrenCountsNothingAndItsChildrenCountOnceAndAParentWithoutChildrenCountsItself(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)

	parent := r.supply(t, key, map[string]any{"subtype": "VIRTUAL_DISTRIBUTION_CENTER", "status": "SHIPPED_TO_SERVICE", "units": 30})
	onTheWay := r.supply(t, key, map[string]any{"parent": apiNumber(t, parent), "status": "SHIPPED_TO_SERVICE", "units": 20})
	planned := r.supply(t, key, map[string]any{"parent": apiNumber(t, parent), "status": "CREATED", "units": 10})
	alone := r.supply(t, key, map[string]any{"subtype": "VIRTUAL_DISTRIBUTION_CENTER", "status": "SHIPPED_TO_SERVICE", "units": 5})

	list, err := r.deliveries(t, key, nil)
	if err != nil {
		t.Fatalf("Deliveries: %v", err)
	}

	stages := map[string]string{}
	for _, d := range list {
		stages[d.Number] = d.Stage
	}

	want := map[string]string{
		parent: marketplace.StageNothing, onTheWay: marketplace.StageOnTheWay, planned: marketplace.StagePlanned, alone: marketplace.StageOnTheWay,
	}

	if !reflect.DeepEqual(stages, want) {
		t.Fatalf("the stages %v, want %v", stages, want)
	}

	var counted int64

	for _, d := range list {
		if d.Stage == marketplace.StageOnTheWay {
			for _, u := range d.Units {
				counted += u.Remaining
			}
		}
	}

	if counted != 25 {
		t.Errorf("%d units on the way, want the child's 20 and the lone parent's 5, with the parent of the children not counted", counted)
	}

	if parentRead := deliveryOf(t, list, parent); len(parentRead.Units) != 0 {
		t.Errorf("the parent of children is read for its products: %+v", parentRead.Units)
	}
}

func TestARequestToAPickupPointIsLeftOut(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)

	pickup := r.supply(t, key, map[string]any{"status": "SHIPPED_TO_SERVICE", "location_type": "PICKUP_POINT"})
	storage := r.supply(t, key, map[string]any{"status": "SHIPPED_TO_SERVICE"})

	list, err := r.deliveries(t, key, nil)
	if err != nil || !slices.Equal(numbersOf(list), []string{storage}) {
		t.Fatalf("Deliveries = %v, %v; want the request to the storage warehouse alone, not %s", numbersOf(list), err, pickup)
	}

	if items := r.callsTo(t, key, pathItems); len(items) != 1 {
		t.Errorf("%d reads of products, want 1: the products of a request that is left out are not read", len(items))
	}
}

func TestAKeyWithoutTheLevelOfSuppliesReadsNothingAndAsksNobody(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.supply(t, key, map[string]any{"status": "SHIPPED_TO_SERVICE"})

	list, err := r.adapter.Deliveries(t.Context(), r.conn(t, key, "supplies"), nil, nil)
	if err != nil || list != nil {
		t.Fatalf("Deliveries = %+v, %v; want nothing and no error", list, err)
	}

	if calls, _ := r.ctl(key).Calls(t.Context()); len(calls) != 0 {
		t.Fatalf("%d calls made for a key without the level, want none", len(calls))
	}
}

func TestOnlyTheShopsOfFbyWhoseApiIsOnAreAsked(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, func(s setup) {
		shops, _ := s["campaigns"].([]map[string]any)
		s["campaigns"] = append(shops,
			map[string]any{"id": 5004, "name": "laas.shop.test", "placement_type": "LAAS"},
			map[string]any{"id": 5005, "name": "fby-off.shop.test", "placement_type": "FBY", "api_off": true},
		)
	})

	kept := r.supply(t, key, map[string]any{"status": "SHIPPED_TO_SERVICE"})
	r.supply(t, key, map[string]any{"campaign_id": 5004, "status": "SHIPPED_TO_SERVICE"})
	r.supply(t, key, map[string]any{"campaign_id": 5005, "status": "SHIPPED_TO_SERVICE"})

	list, err := r.deliveries(t, key, nil)
	if err != nil || !slices.Equal(numbersOf(list), []string{kept}) {
		t.Fatalf("Deliveries = %v, %v; want the request of the shop of FBY alone", numbersOf(list), err)
	}

	calls := r.callsTo(t, key, pathRequests)
	if len(calls) != 1 || !strings.Contains(calls[0].Path, "/campaigns/"+strconv.Itoa(shopFBY)+"/") {
		t.Fatalf("the lists were asked at %+v, want the one shop of FBY", calls)
	}
}

func TestTheRequestsAndTheProductsOfARequestAreReadPageByPage(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)

	// A hundred and one requests that are left out fill the first page and spill over to the second; the one that counts is the last.
	for range 101 {
		r.supply(t, key, map[string]any{"location_type": "PICKUP_POINT"})
	}

	items := make([]map[string]any, 150)
	for i := range items {
		items[i] = map[string]any{"offer_id": "SKU-" + strconv.Itoa(i), "plan_count": 2, "fact_count": i % 2}
	}

	last := r.supply(t, key, map[string]any{"status": "SHIPPED_TO_SERVICE", "items": items})

	list, err := r.deliveries(t, key, nil)
	if err != nil || !slices.Equal(numbersOf(list), []string{last}) {
		t.Fatalf("Deliveries = %v, %v; want the last request alone", numbersOf(list), err)
	}

	units := list[0].Units
	if len(units) != 150 || units[0].Article != "SKU-0" || units[0].Remaining != 2 || units[149].Article != "SKU-149" || units[149].Remaining != 1 {
		t.Fatalf("%d products read, the first %+v and the last %+v; want the 150 of both pages", len(units), units[0], units[len(units)-1])
	}

	if got := len(r.callsTo(t, key, pathRequests)); got != 2 {
		t.Errorf("%d calls for the list, want 2 pages", got)
	}

	if got := len(r.callsTo(t, key, pathItems)); got != 2 {
		t.Errorf("%d calls for the products, want 2 pages", got)
	}
}

func TestARequestWhoseMarkIsTheOneKnownIsNotReadAgainAndAChangedOneIsReadWhole(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)

	going := r.supply(t, key, map[string]any{"status": "SHIPPED_TO_SERVICE"})
	waiting := r.supply(t, key, map[string]any{"status": "CREATED", "day": "2026-12-09"})

	first, err := r.deliveries(t, key, nil)
	if err != nil || len(first) != 2 {
		t.Fatalf("Deliveries = %+v, %v", first, err)
	}

	known := map[string]string{}
	for _, d := range first {
		known[d.Number] = d.Updated
	}

	readBefore := len(r.callsTo(t, key, pathItems))

	again, err := r.deliveries(t, key, known)
	if err != nil || len(again) != 2 {
		t.Fatalf("Deliveries = %+v, %v", again, err)
	}

	for _, d := range again {
		before := deliveryOf(t, first, d.Number)
		if !d.Unchanged || len(d.Units) != 0 || d.Stage != before.Stage || d.State != before.State || d.Warehouse != before.Warehouse ||
			d.Day != before.Day || d.Cabinet != before.Cabinet || d.Updated != before.Updated {
			t.Errorf("the delivery %s read again: %+v, want it Unchanged with its words, its stage, its warehouse and its day, and no products", d.Number, d)
		}
	}

	if got := len(r.callsTo(t, key, pathItems)); got != readBefore {
		t.Errorf("%d reads of products after %d, want none for requests whose mark is known", got, readBefore)
	}

	// One change is read whole, the other still is not.
	r.control(t, key, "/__control/supplies/accept", map[string]any{"request_id": apiNumber(t, waiting), "units": 3})

	changed, err := r.deliveries(t, key, known)
	if err != nil {
		t.Fatalf("Deliveries: %v", err)
	}

	if d := deliveryOf(t, changed, waiting); d.Unchanged || len(d.Units) != 1 || d.Units[0].Remaining != 7 || d.Updated == known[waiting] {
		t.Errorf("the changed delivery %+v, want it read whole, 7 units not accepted, with a new mark", d)
	}

	if d := deliveryOf(t, changed, going); !d.Unchanged {
		t.Errorf("the delivery that did not change is read again: %+v", d)
	}
}

// suppliesConn is a connection to a Яндекс Маркет that answers what a test wrote: one shop of FBY, 5003, and the cabinet 7001. For the
// answers the fake never gives: a date without its offset, a state nobody knows, a number that is not written, an answer that is
// not JSON, the refusals.
func suppliesConn(answers ...cannedAnswer) (marketplace.Conn, *canned) {
	shops := cannedAnswer{suffix: "/v2/campaigns", status: 200, body: `{"campaigns":[{"id":5003,"domain":"a.test","placementType":"FBY","apiAvailability":"AVAILABLE","business":{"id":7001,"name":"Кабинет"}}]}`}
	c := &canned{answers: append([]cannedAnswer{shops}, answers...)}

	return marketplace.Conn{Doer: c, Profile: "7001"}, c
}

// requestJSON is one request of an answer of getSupplyRequests.
func requestJSON(id int, ids, status, updated, target string) string {
	return fmt.Sprintf(`{"id":{"id":%d%s},"type":"SUPPLY","subtype":"DEFAULT","status":%q,"updatedAt":%q,"counters":{},"targetLocation":%s}`,
		id, ids, status, updated, target)
}

func listOf(requests ...string) string {
	return `{"status":"OK","result":{"requests":[` + strings.Join(requests, ",") + `]}}`
}

func TestWhatYandexMarketWritesDifferentlyIsReadAsItIsWritten(t *testing.T) {
	t.Parallel()

	storage := `{"requestedDate":"2026-12-07T09:30:00","serviceId":9001,"name":"Склад","type":"FULFILLMENT","address":{}}`
	conn, _ := suppliesConn(
		cannedAnswer{suffix: pathRequests, status: 200, body: listOf(
			// The mark is kept as it is written, a date without its offset is Moscow's day, the cabinet's number is the marketplace's.
			requestJSON(41, `,"marketplaceRequestId":"MP-41","warehouseRequestId":"WH-41"`, "SHIPPED_TO_SERVICE", "2026-12-03T10:00:00.50+03:00", storage),
			// The number of the warehouse's own when the marketplace's is not written, the API's when neither is.
			requestJSON(42, `,"warehouseRequestId":"WH-42"`, "SHIPPED_TO_SERVICE", "2026-12-03T10:00:00Z", storage),
			requestJSON(43, ``, "CREATED", "2026-12-03T10:00:00Z", `{"serviceId":9002,"name":"Склад два","type":"FULFILLMENT","address":{}}`),
			// A state nobody knows is shown in its words and gets no stage.
			requestJSON(44, ``, "A_STATE_THAT_IS_NEW", "2026-12-03T10:00:00Z", storage),
		)},
		cannedAnswer{suffix: pathItems, status: 200, body: `{"status":"OK","result":{"items":[` +
			`{"offerId":"SHIRT","name":"Рубашка","counters":{"planCount":10,"factCount":12}},` +
			`{"offerId":"SOCKS","name":"Носки","counters":{}}]}}`},
	)

	list, err := yandex.New(yandex.Options{}).Deliveries(t.Context(), conn, []marketplace.Product{{Number: "SHIRT", Article: "SHIRT"}}, nil)
	if err != nil || len(list) != 4 {
		t.Fatalf("Deliveries = %+v, %v", list, err)
	}

	for _, tc := range []struct {
		number, cabinet, updated, day, warehouse, stage string
	}{
		{"41", "MP-41", "2026-12-03T10:00:00.50+03:00", "2026-12-07", "9001", marketplace.StageOnTheWay},
		{"42", "WH-42", "2026-12-03T10:00:00Z", "2026-12-07", "9001", marketplace.StageOnTheWay},
		{"43", "43", "2026-12-03T10:00:00Z", "", "9002", marketplace.StagePlanned},
		{"44", "44", "2026-12-03T10:00:00Z", "2026-12-07", "9001", marketplace.StageUnknown},
	} {
		d := deliveryOf(t, list, tc.number)
		if d.Cabinet != tc.cabinet || d.Updated != tc.updated || d.Day != tc.day || d.Warehouse != tc.warehouse || d.Stage != tc.stage {
			t.Errorf("the delivery %s: %+v, want the cabinet's number %s, the mark %s, the day %q, the warehouse %s, the stage %s",
				tc.number, d, tc.cabinet, tc.updated, tc.day, tc.warehouse, tc.stage)
		}
	}

	if d := deliveryOf(t, list, "44"); d.State != "A_STATE_THAT_IS_NEW" {
		t.Errorf("the state of an unknown one is %q, want its own words", d.State)
	}

	// The units accepted above the plan leave nothing to wait for, and a product with no counts has none.
	units := deliveryOf(t, list, "41").Units
	if want := []marketplace.DeliveryUnits{
		{Product: "SHIRT", Article: "SHIRT", Planned: 10, Remaining: 0}, {Article: "SOCKS"},
	}; !reflect.DeepEqual(units, want) {
		t.Errorf("the units %+v, want %+v", units, want)
	}
}

func TestARefusedPageAnAnswerThatIsNotJsonAndALimitAreTheCallersFailuresAndNeverCarryTheKey(t *testing.T) {
	t.Parallel()

	const forbidden = `{"status":"ERROR","errors":[{"code":"FORBIDDEN","message":"Token does not have any of the scopes to access the API method"}]}`

	storage := `{"requestedDate":"2026-12-07T09:30:00","serviceId":9001,"name":"Склад","type":"FULFILLMENT","address":{}}`
	one := listOf(requestJSON(41, ``, "SHIPPED_TO_SERVICE", "2026-12-03T10:00:00Z", storage))

	cases := []struct {
		name   string
		status int
		body   string
		check  func(err error) bool
	}{
		{
			name: "a level the key lacks", status: 403, body: forbidden,
			check: func(err error) bool {
				var refusal *marketplace.Refusal

				return errors.As(err, &refusal) && refusal.Code == "access_level_missing" && refusal.Params["level"] == "Получение информации по заявкам на поставку"
			},
		},
		{
			name: "a key that is refused", status: 401, body: `{"status":"ERROR","errors":[{"code":"UNAUTHORIZED","message":"Api-Key token is invalid"}]}`,
			check: func(err error) bool {
				var refusal *marketplace.Refusal

				return errors.As(err, &refusal) && refusal.Code == "key_refused" && refusal.StopsJobs
			},
		},
		{
			name: "a request that cannot be used", status: 400, body: `{"status":"ERROR","errors":[{"code":"BAD_REQUEST","message":"limit is wrong"}]}`,
			check: func(err error) bool {
				var refusal *marketplace.Refusal

				return errors.As(err, &refusal) && refusal.Code == "request_refused" && refusal.Status == 400
			},
		},
		{
			name: "a limit met", status: 420, body: `{"status":"ERROR","errors":[{"code":"REQUEST_LIMIT_EXCEEDED","message":"Resource limit is exceeded"}]}`,
			check: func(err error) bool {
				var call *marketplace.CallError

				return errors.As(err, &call) && call.Outcome == "limited" && call.Status == 420
			},
		},
		{
			name: "a server error", status: 503, body: `oops`,
			check: func(err error) bool {
				var call *marketplace.CallError

				return errors.As(err, &call) && call.Outcome == "server_error"
			},
		},
		{
			name: "an answer that is not JSON", status: 200, body: `<html>nope</html>`,
			check: func(err error) bool {
				var refusal *marketplace.Refusal

				return errors.As(err, &refusal) && refusal.Code == "answer_unreadable"
			},
		},
		{
			name: "an answer with no result", status: 200, body: `{"status":"OK"}`,
			check: func(err error) bool {
				var refusal *marketplace.Refusal

				return errors.As(err, &refusal) && refusal.Code == "answer_unreadable"
			},
		},
	}

	for _, tc := range cases {
		for _, method := range []string{pathRequests, pathItems} {
			t.Run(tc.name+method, func(t *testing.T) {
				t.Parallel()

				// The other method answers well, so that the failure is the one asked for.
				answers := []cannedAnswer{{suffix: method, status: tc.status, body: tc.body}}
				if method == pathItems {
					answers = append(answers, cannedAnswer{suffix: pathRequests, status: 200, body: one})
				}

				conn, _ := suppliesConn(append(answers, cannedAnswer{suffix: pathItems, status: 200, body: `{"status":"OK","result":{"items":[]}}`})...)

				list, err := yandex.New(yandex.Options{}).Deliveries(t.Context(), conn, nil, nil)
				if !tc.check(err) || list != nil {
					t.Fatalf("Deliveries = %+v, %v", list, err)
				}
			})
		}
	}
}

func TestAQueuedLimitOfTheFakeOnTheSupplyListIsTheCallersLimitToo(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.supply(t, key, map[string]any{"status": "SHIPPED_TO_SERVICE"})

	if err := r.ctl(key).QueueFault(t.Context(), fakekit.Fault{Kind: fakekit.FaultRateLimited, PathSuffix: pathRequests, RetryAfterSeconds: 3600}); err != nil {
		t.Fatalf("QueueFault: %v", err)
	}

	_, err := r.deliveries(t, key, nil)

	var call *marketplace.CallError
	if !errors.As(err, &call) || call.Outcome != "limited" || call.RetryAt.IsZero() {
		t.Fatalf("Deliveries = %v; want the limit with the moment to come back at", err)
	}

	if strings.Contains(err.Error(), key["api_key"]) {
		t.Fatalf("the failure carries the key: %v", err)
	}
}
