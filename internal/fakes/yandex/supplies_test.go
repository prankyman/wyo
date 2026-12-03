package yandex_test

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace/yandex/yandexapi"
)

// The two reading methods of Plan 14 at the shop of FBY of the stock tests (5002), and at the shop of FBS of the ready rig (5001),
// which the tables of the levels and of the limits call.
const (
	suppliesShop    = shopFBYOfStock
	pathSupplies    = "/v2/campaigns/5002/supply-requests"
	pathSupplyItems = pathSupplies + "/items"

	pathSuppliesOfFBS = "/v2/campaigns/5001/supply-requests"
	pathItemsOfFBS    = pathSuppliesOfFBS + "/items"
)

// supply makes a request for the shop of FBY at the fake and returns its number in the API. spec adds to the defaults: one product
// A, 10 units, the warehouse 9001.
func (r *rig) supply(spec map[string]any) int64 {
	r.t.Helper()

	in := map[string]any{"campaign_id": suppliesShop, "warehouse_id": 9001, "warehouse_name": "Склад Маркета Тарусское"}

	if _, items := spec["items"]; !items {
		in["offer_id"], in["units"] = "A", 10
	}

	for k, v := range spec {
		in[k] = v
	}

	var out struct {
		RequestID int64 `json:"request_id"`
	}

	r.control("supplies", in, &out)

	if out.RequestID == 0 {
		r.t.Fatal("the control call gave no request number")
	}

	return out.RequestID
}

// supplyList reads getSupplyRequests of the shop of FBY and demands 200.
func (r *rig) supplyList(body map[string]any, query url.Values) yandexapi.GetSupplyRequestsResponse {
	r.t.Helper()

	path := pathSupplies
	if len(query) > 0 {
		path += "?" + query.Encode()
	}

	var out yandexapi.GetSupplyRequestsResponse

	r.answer(http.MethodPost, path, body, &out)

	return out
}

// supplyItems reads getSupplyRequestItems of a request and demands 200.
func (r *rig) supplyItems(id int64, query url.Values) yandexapi.GetSupplyRequestItemsResponse {
	r.t.Helper()

	path := pathSupplyItems
	if len(query) > 0 {
		path += "?" + query.Encode()
	}

	var out yandexapi.GetSupplyRequestItemsResponse

	r.answer(http.MethodPost, path, map[string]any{"requestId": id}, &out)

	return out
}

func idsOfRequests(list []yandexapi.SupplyRequestDTO) []int64 {
	out := make([]int64, len(list))
	for i, q := range list {
		out[i] = q.Id.Id
	}

	return out
}

func TestTheSupplyRequestsOfAShopAreGivenWithTheirNumbersStateWarehouseDayAndUnits(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)
	id := r.supply(map[string]any{
		"status": "WAREHOUSE_HANDLING", "day": "2026-10-03",
		"items": []map[string]any{{"offer_id": "A", "plan_count": 10, "fact_count": 4}, {"offer_id": "B", "plan_count": 6}},
	})

	// A request of a shop of another scheme is not the FBY shop's.
	r.control("setup", map[string]any{"campaigns": []map[string]any{
		{"id": 5001, "name": "shop-fbs.test", "placement_type": "FBS"},
		{"id": suppliesShop, "name": "shop-fby.test", "placement_type": "FBY"},
		{"id": 5003, "name": "shop-fby-two.test", "placement_type": "FBY"},
	}}, nil)
	r.supply(map[string]any{"campaign_id": 5003})

	got := r.supplyList(map[string]any{}, nil).Result.Requests
	if len(got) != 1 || got[0].Id.Id != id {
		t.Fatalf("the requests of the shop: %v, want only %d", idsOfRequests(got), id)
	}

	q := got[0]
	same(t, "the type", q.Type, yandexapi.SupplyRequestTypeSUPPLY)
	same(t, "the status", q.Status, yandexapi.SupplyRequestStatusTypeWAREHOUSEHANDLING)
	same(t, "the number as the cabinet shows it", deref(q.Id.MarketplaceRequestId) != "" && deref(q.Id.WarehouseRequestId) != "", true)
	same(t, "the planned units", deref(q.Counters.PlanCount), int32(16))
	same(t, "the accepted units", deref(q.Counters.FactCount), int32(4))
	same(t, "the units not accepted", deref(q.Counters.UndefinedCount), int32(12))
	same(t, "the kind of the target", q.TargetLocation.Type, yandexapi.SupplyRequestLocationTypeFULFILLMENT)
	same(t, "the warehouse's number", q.TargetLocation.ServiceId, int64(9001))
	same(t, "the warehouse's name", q.TargetLocation.Name, "Склад Маркета Тарусское")
	same(t, "the requested day", q.TargetLocation.RequestedDate.In(moscow).Format("2006-01-02"), "2026-10-03")
	same(t, "the moment of the last change", q.UpdatedAt.Equal(midday), true)

	if q.ParentLink != nil || q.ChildrenLinks != nil {
		t.Errorf("a request of no multi-supply links to %+v and %+v", q.ParentLink, q.ChildrenLinks)
	}
}

func TestTheSupplyRequestsArePagedByTheTokenAndTheLimit(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)

	var made []int64
	for range 5 {
		made = append(made, r.supply(nil))
	}

	first := r.supplyList(map[string]any{}, url.Values{"limit": {"2"}})
	sameIDs(t, "the first page", idsOfRequests(first.Result.Requests), made[:2])

	token := deref(first.Result.Paging).NextPageToken
	if token == nil {
		t.Fatal("the first page has no token of the next")
	}

	second := r.supplyList(map[string]any{}, url.Values{"limit": {"2"}, "pageToken": {*token}})
	sameIDs(t, "the second page", idsOfRequests(second.Result.Requests), made[2:4])

	last := r.supplyList(map[string]any{}, url.Values{"limit": {"2"}, "page_token": {*deref(second.Result.Paging).NextPageToken}})
	sameIDs(t, "the last page", idsOfRequests(last.Result.Requests), made[4:])
	same(t, "the token of the last page", last.Result.Paging == nil || last.Result.Paging.NextPageToken == nil, true)

	same(t, "the default page holds all five", len(r.supplyList(nil, nil).Result.Requests), 5)

	for _, limit := range []string{"0", "101", "x"} {
		same(t, "the limit "+limit, r.post(pathSupplies+"?limit="+limit, map[string]any{}).status, http.StatusBadRequest)
	}

	same(t, "a page token the fake never gave", r.post(pathSupplies+"?pageToken=zz", map[string]any{}).status, http.StatusBadRequest)
}

func TestTheSupplyRequestsAreFilteredByNumberTypeSubtypeStatusAndDay(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)
	supply := r.supply(map[string]any{"status": "CREATED", "day": "2026-10-02"})
	going := r.supply(map[string]any{"status": "SHIPPED_TO_SERVICE", "day": "2026-10-05"})
	withdraw := r.supply(map[string]any{"type": "WITHDRAW", "subtype": "FORCE_PLAN", "status": "CREATED", "day": "2026-10-09"})

	cases := []struct {
		name   string
		filter map[string]any
		want   []int64
	}{
		{name: "nothing", filter: map[string]any{}, want: []int64{supply, going, withdraw}},
		{name: "supplies only", filter: map[string]any{"requestTypes": []string{"SUPPLY"}}, want: []int64{supply, going}},
		{name: "withdrawals only", filter: map[string]any{"requestTypes": []string{"WITHDRAW"}}, want: []int64{withdraw}},
		{name: "a subtype", filter: map[string]any{"requestSubtypes": []string{"FORCE_PLAN"}}, want: []int64{withdraw}},
		{name: "two statuses", filter: map[string]any{"requestStatuses": []string{"SHIPPED_TO_SERVICE", "CANCELLED"}}, want: []int64{going}},
		{name: "numbers", filter: map[string]any{"requestIds": []int64{supply, withdraw}}, want: []int64{supply, withdraw}},
		{name: "from a day", filter: map[string]any{"requestDateFrom": "2026-10-04T00:00:00+03:00"}, want: []int64{going, withdraw}},
		{name: "to a day", filter: map[string]any{"requestDateTo": "2026-10-06T00:00:00+03:00"}, want: []int64{supply, going}},
		{name: "a span", filter: map[string]any{"requestDateFrom": "2026-10-03T00:00:00+03:00", "requestDateTo": "2026-10-06T00:00:00+03:00"}, want: []int64{going}},
		{name: "two filters together", filter: map[string]any{"requestTypes": []string{"SUPPLY"}, "requestStatuses": []string{"CREATED"}}, want: []int64{supply}},
	}

	for _, tc := range cases {
		sameIDs(t, tc.name, idsOfRequests(r.supplyList(tc.filter, nil).Result.Requests), tc.want)
	}

	for name, filter := range map[string]map[string]any{
		"an empty list of types":   {"requestTypes": []string{}},
		"a type of no such kind":   {"requestTypes": []string{"GIFT"}},
		"a status of no such kind": {"requestStatuses": []string{"LOST"}},
		"more than 100 numbers":    {"requestIds": make([]int64, 101)},
		"a day that is no date":    {"requestDateFrom": "tomorrow"},
	} {
		same(t, name, r.post(pathSupplies, filter).status, http.StatusBadRequest)
	}
}

func TestAParentRequestAndItsChildrenLinkToEachOther(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)
	parent := r.supply(map[string]any{"subtype": "VIRTUAL_DISTRIBUTION_CENTER", "units": 30})
	childOne := r.supply(map[string]any{"parent": parent, "units": 20, "warehouse_id": 9002, "warehouse_name": "Склад Маркета Софьино"})
	childTwo := r.supply(map[string]any{"parent": parent, "units": 10})

	byID := map[int64]yandexapi.SupplyRequestDTO{}
	for _, q := range r.supplyList(nil, nil).Result.Requests {
		byID[q.Id.Id] = q
	}

	same(t, "the parent's subtype", byID[parent].Subtype, yandexapi.SupplyRequestSubTypeVIRTUALDISTRIBUTIONCENTER)
	same(t, "the child's subtype", byID[childOne].Subtype, yandexapi.SupplyRequestSubTypeVIRTUALDISTRIBUTIONCENTERCHILD)

	var children []int64
	for _, l := range deref(byID[parent].ChildrenLinks) {
		children = append(children, l.Id.Id)
		same(t, "the kind of the link", l.Type, yandexapi.SupplyRequestReferenceTypeVIRTUALDISTRIBUTION)
	}

	sameIDs(t, "the parent's children", children, []int64{childOne, childTwo})

	for _, c := range []int64{childOne, childTwo} {
		link := byID[c].ParentLink
		if link == nil || link.Id.Id != parent || link.Type != yandexapi.SupplyRequestReferenceTypeVIRTUALDISTRIBUTION {
			t.Errorf("the child %d links to its parent as %+v", c, link)
		}
	}

	same(t, "the child's own warehouse", byID[childOne].TargetLocation.ServiceId, int64(9002))
}

func TestTheItemsOfARequestComeInPagesOfAtMost100(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)

	items := make([]map[string]any, 150)
	for i := range items {
		items[i] = map[string]any{"offer_id": "SKU-" + strconv.Itoa(i), "plan_count": i + 1, "fact_count": i % 2}
	}

	id := r.supply(map[string]any{"items": items})

	// The limit a request may ask is up to 500, but the answer holds at most 100 (the schema GetSupplyRequestItemsDTO).
	first := r.supplyItems(id, url.Values{"limit": {"500"}})
	same(t, "the first page", len(first.Result.Items), 100)
	same(t, "the first product", first.Result.Items[0].OfferId, "SKU-0")
	same(t, "its plan", deref(first.Result.Items[3].Counters.PlanCount), int32(4))
	same(t, "its accepted units", deref(first.Result.Items[3].Counters.FactCount), int32(1))

	second := r.supplyItems(id, url.Values{"pageToken": {*first.Result.Paging.NextPageToken}})
	same(t, "the second page", len(second.Result.Items), 50)
	same(t, "the last product", second.Result.Items[49].OfferId, "SKU-149")
	same(t, "the token of the last page", second.Result.Paging == nil || second.Result.Paging.NextPageToken == nil, true)

	paged := r.supplyItems(id, url.Values{"limit": {"30"}})
	same(t, "a page of the size asked", len(paged.Result.Items), 30)

	for _, limit := range []string{"0", "501"} {
		same(t, "the limit "+limit, r.post(pathSupplyItems+"?limit="+limit, map[string]any{"requestId": id}).status, http.StatusBadRequest)
	}
}

func TestTheItemsOfARequestThatIsNotTheShopsOrNoOnesAreRefused(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)
	r.control("setup", map[string]any{"campaigns": []map[string]any{
		{"id": 5001, "name": "shop-fbs.test", "placement_type": "FBS"},
		{"id": suppliesShop, "name": "shop-fby.test", "placement_type": "FBY"},
		{"id": 5003, "name": "shop-fby-two.test", "placement_type": "FBY"},
	}}, nil)

	other := r.supply(map[string]any{"campaign_id": 5003})

	got := r.post(pathSupplyItems, map[string]any{"requestId": other})
	refused(t, got, http.StatusNotFound, fmt.Sprintf("Failed to find supply request with id '%d'", other))
	refused(t, r.post(pathSupplyItems, map[string]any{"requestId": 77}), http.StatusNotFound, "Failed to find supply request with id '77'")
	same(t, "a request with no body", r.post(pathSupplyItems, nil).status, http.StatusBadRequest)
	same(t, "a request with no number", r.post(pathSupplyItems, map[string]any{"requestId": 0}).status, http.StatusBadRequest)
	same(t, "a shop that is not the key's", r.post("/v2/campaigns/4999/supply-requests", map[string]any{}).status, http.StatusNotFound)
	same(t, "the wrong HTTP method", r.call(http.MethodGet, pathSupplies, nil).status, http.StatusMethodNotAllowed)
}

func TestAShopThatIsNotOfFbyOrLaasHasNoSupplyRequests(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)
	r.supply(nil)

	var out yandexapi.GetSupplyRequestsResponse

	r.answer(http.MethodPost, pathSuppliesOfFBS, map[string]any{}, &out)
	same(t, "the requests of a shop of FBS", len(out.Result.Requests), 0)
}

func TestTheSupplyMethodsAreOpenedByTheLevelOfSuppliesAndTheTwoOfAllMethods(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		scope string
		want  int
	}{
		{scope: "SUPPLIES_MANAGEMENT_READ_ONLY", want: http.StatusOK},
		{scope: "ALL_METHODS", want: http.StatusOK},
		{scope: "ALL_METHODS_READ_ONLY", want: http.StatusOK},
		{scope: "INVENTORY_AND_ORDER_PROCESSING_READ_ONLY", want: http.StatusForbidden},
		{scope: "OFFERS_AND_CARDS_MANAGEMENT_READ_ONLY", want: http.StatusForbidden},
		{scope: "FINANCE_AND_ACCOUNTING", want: http.StatusForbidden},
	} {
		t.Run(tc.scope, func(t *testing.T) {
			t.Parallel()

			r := newStockRig(t)
			r.control("setup", map[string]any{"scopes": []string{tc.scope}}, nil)

			got := r.post(pathSupplies, map[string]any{})
			same(t, "the status", got.status, tc.want)

			if tc.want == http.StatusForbidden {
				refused(t, got, http.StatusForbidden, wordsNoScope)
			}
		})
	}
}

func TestTheItemsMethodAnswers420WhenItsThousandAnHourAreUsedUp(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)
	id := r.supply(nil)

	for i := 1; i <= 1000; i++ {
		got := r.post(pathSupplyItems, map[string]any{"requestId": id})
		if got.status != http.StatusOK || got.header.Get(headerRemaining) != strconv.Itoa(1000-i) {
			t.Fatalf("call %d answered %d with %s %q, want 200 and %d", i, got.status, headerRemaining, got.header.Get(headerRemaining), 1000-i)
		}
	}

	r.clock.Advance(30 * time.Minute)
	got := r.post(pathSupplyItems, map[string]any{"requestId": id})
	refused(t, got, 420, "Resource limit is exceeded")
	same(t, headerLimit, got.header.Get(headerLimit), "1000")

	// The list has a count of its own.
	same(t, "the list's first call", r.post(pathSupplies, map[string]any{}).header.Get(headerRemaining), "999")

	r.clock.Advance(30 * time.Minute)
	same(t, "a call at the end of the hour", r.post(pathSupplyItems, map[string]any{"requestId": id}).status, http.StatusOK)
}

func TestTheCallLogHoldsTheSupplyCallsAndTheControlCallsAreNotInIt(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)
	id := r.supply(nil)
	r.supplyList(nil, nil)
	r.supplyItems(id, nil)

	calls, err := r.ctl.Calls(t.Context())
	if err != nil {
		t.Fatalf("calls: %v", err)
	}

	var paths []string
	for _, c := range calls {
		paths = append(paths, c.Method+" "+c.Path)
	}

	want := []string{"POST " + pathSupplies, "POST " + pathSupplyItems}
	if !slices.Equal(paths, want) {
		t.Fatalf("the call log holds %v, want %v", paths, want)
	}
}

func TestASupplyRequestMadeByTheControlCallHasTheDefaultsOfASupplyOnItsWay(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)
	r.setOwnStock(9001, "Склад Маркета Тарусское", "A", map[string]int64{"AVAILABLE": 1})

	// The warehouse is named once at the stock; a request to it needs no name again.
	id := r.supply(map[string]any{"warehouse_name": ""})
	q := r.supplyList(nil, nil).Result.Requests[0]

	same(t, "the number", q.Id.Id, id)
	same(t, "the type", q.Type, yandexapi.SupplyRequestTypeSUPPLY)
	same(t, "the subtype", q.Subtype, yandexapi.SupplyRequestSubTypeDEFAULT)
	same(t, "the status", q.Status, yandexapi.SupplyRequestStatusTypeCREATED)
	same(t, "the warehouse's name", q.TargetLocation.Name, "Склад Маркета Тарусское")
	same(t, "the target is a storage warehouse", q.TargetLocation.Type, yandexapi.SupplyRequestLocationTypeFULFILLMENT)

	if q.TargetLocation.RequestedDate != nil {
		t.Errorf("a request made with no day has the requested day %v", q.TargetLocation.RequestedDate)
	}

	pickup := r.supply(map[string]any{"location_type": "PICKUP_POINT"})

	for _, q := range r.supplyList(nil, nil).Result.Requests {
		if q.Id.Id == pickup {
			same(t, "a pickup point", q.TargetLocation.Type, yandexapi.SupplyRequestLocationTypePICKUPPOINT)
		}
	}
}

func TestASupplyRequestThatCannotBeMadeIsRefusedAndMakesNothing(t *testing.T) {
	t.Parallel()

	cases := map[string]map[string]any{
		"a shop that is not there":             {"campaign_id": 4999},
		"a shop of FBS":                        {"campaign_id": 5001},
		"no product":                           {"offer_id": "", "units": 0},
		"units below one":                      {"units": 0},
		"a product named twice":                {"items": []map[string]any{{"offer_id": "A", "plan_count": 1}, {"offer_id": "A", "plan_count": 2}}},
		"an item that holds more than planned": {"items": []map[string]any{{"offer_id": "A", "plan_count": 1, "fact_count": 2}}},
		"a status of no such kind":             {"status": "LOST"},
		"a type of no such kind":               {"type": "GIFT"},
		"a subtype of no such kind":            {"subtype": "LOT"},
		"a kind of target of no such kind":     {"location_type": "HOME"},
		"a day that is no date":                {"day": "tomorrow"},
		"no warehouse":                         {"warehouse_id": 0},
		"a new warehouse with no name":         {"warehouse_id": 9099, "warehouse_name": ""},
		"a parent that is not there":           {"parent": 12},
		"a product and a list of items":        {"offer_id": "A", "items": []map[string]any{{"offer_id": "B", "plan_count": 1}}},
	}

	for name, spec := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			r := newStockRig(t)

			in := map[string]any{"campaign_id": suppliesShop, "offer_id": "A", "units": 10, "warehouse_id": 9001, "warehouse_name": "Склад"}
			for k, v := range spec {
				in[k] = v
			}

			r.controlRefused("supplies", in)
			same(t, "the requests made", len(r.supplyList(nil, nil).Result.Requests), 0)
		})
	}
}

func TestMovingARequestToAStatusMovesItsMomentOfChangeEvenWhenTheClockStandsStill(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)
	id := r.supply(nil)
	other := r.supply(nil)

	moments := []time.Time{r.supplyList(map[string]any{"requestIds": []int64{id}}, nil).Result.Requests[0].UpdatedAt}

	for _, status := range []string{"VALIDATED", "SHIPPED_TO_SERVICE", "WAREHOUSE_HANDLING"} {
		r.control("supplies/status", map[string]any{"request_id": id, "status": status}, nil)

		q := r.supplyList(map[string]any{"requestIds": []int64{id}}, nil).Result.Requests[0]
		same(t, "the status", string(q.Status), status)

		if !q.UpdatedAt.After(moments[len(moments)-1]) {
			t.Fatalf("the moment of change after %s is %v, not after %v", status, q.UpdatedAt, moments[len(moments)-1])
		}

		moments = append(moments, q.UpdatedAt)
	}

	untouched := r.supplyList(map[string]any{"requestIds": []int64{other}}, nil).Result.Requests[0]
	same(t, "another request's moment", untouched.UpdatedAt.Equal(midday), true)

	r.clock.Advance(time.Hour)
	r.control("supplies/status", map[string]any{"request_id": id, "status": "FINISHED"}, nil)

	q := r.supplyList(map[string]any{"requestIds": []int64{id}}, nil).Result.Requests[0]
	same(t, "the moment after the clock moved", q.UpdatedAt.Equal(r.clock.Now()), true)
}

func TestAcceptingUnitsRaisesTheAcceptedCountAndAcceptingAllFinishesTheRequest(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)
	id := r.supply(map[string]any{
		"status": "WAREHOUSE_HANDLING",
		"items":  []map[string]any{{"offer_id": "A", "plan_count": 10}, {"offer_id": "B", "plan_count": 5}},
	})

	counters := func() (int32, int32, yandexapi.SupplyRequestStatusType) {
		q := r.supplyList(nil, nil).Result.Requests[0]

		return deref(q.Counters.FactCount), deref(q.Counters.UndefinedCount), q.Status
	}

	// The units go to the products in the order of the request.
	r.control("supplies/accept", map[string]any{"request_id": id, "units": 6}, nil)

	fact, undefined, status := counters()
	same(t, "accepted", fact, int32(6))
	same(t, "not accepted", undefined, int32(9))
	same(t, "the status of a request accepted in part", status, yandexapi.SupplyRequestStatusTypeWAREHOUSEHANDLING)

	items := r.supplyItems(id, nil).Result.Items
	same(t, "A accepted", deref(items[0].Counters.FactCount), int32(6))
	same(t, "B accepted", deref(items[1].Counters.FactCount), int32(0))

	// A product named takes the units.
	r.control("supplies/accept", map[string]any{"request_id": id, "units": 3, "offer_id": "B"}, nil)
	items = r.supplyItems(id, nil).Result.Items
	same(t, "B accepted after", deref(items[1].Counters.FactCount), int32(3))

	r.control("supplies/accept", map[string]any{"request_id": id, "units": 6}, nil)

	fact, undefined, status = counters()
	same(t, "all accepted", fact, int32(15))
	same(t, "none left", undefined, int32(0))
	same(t, "the status of a request accepted whole", status, yandexapi.SupplyRequestStatusTypeFINISHED)

	r.controlRefused("supplies/accept", map[string]any{"request_id": id, "units": 1})
}

func TestAnAcceptanceOrAMoveThatCannotBeMadeIsRefused(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)
	id := r.supply(nil)

	for name, call := range map[string]struct {
		path string
		in   map[string]any
	}{
		"a move of a request that is not there":      {"supplies/status", map[string]any{"request_id": 9, "status": "CREATED"}},
		"a move to a status of no such kind":         {"supplies/status", map[string]any{"request_id": id, "status": "LOST"}},
		"a move to no status":                        {"supplies/status", map[string]any{"request_id": id, "status": ""}},
		"an acceptance of a request not there":       {"supplies/accept", map[string]any{"request_id": 9, "units": 1}},
		"an acceptance of no units":                  {"supplies/accept", map[string]any{"request_id": id, "units": 0}},
		"an acceptance of more units than are left":  {"supplies/accept", map[string]any{"request_id": id, "units": 11}},
		"an acceptance of a product not in it":       {"supplies/accept", map[string]any{"request_id": id, "units": 1, "offer_id": "B"}},
		"an acceptance of more than the product has": {"supplies/accept", map[string]any{"request_id": id, "units": 11, "offer_id": "A"}},
	} {
		t.Run(name, func(t *testing.T) {
			r.controlRefused(call.path, call.in)
		})
	}

	q := r.supplyList(nil, nil).Result.Requests[0]
	same(t, "the units accepted after the refusals", deref(q.Counters.FactCount), int32(0))
	same(t, "the status after the refusals", q.Status, yandexapi.SupplyRequestStatusTypeCREATED)
}
