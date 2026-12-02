package yandex_test

import (
	"net/http"
	"reflect"
	"strconv"
	"testing"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
	"github.com/prankyman/wyo/internal/marketplace"
)

// A cabinet with a group of warehouses: the warehouse 301 of no group (named by the first list, and by the second too), 302 of no
// group (named by the first list only), and the group 90 «Москва» of two warehouses, 311 and 312, of the shop 5001 (named by the
// second list only, because the first «не возвращает группы складов»).
const (
	whAlone      = 301
	whAloneOnly  = 302
	whGroupOne   = 311
	whGroupTwo   = 312
	groupMoscow  = "90"
	groupMoscowN = "Москва"
)

func withGroup(s setup) {
	s["warehouses"] = []map[string]any{
		{"id": whAlone, "name": "Склад без группы", "in_paged_list": true, "models": []map[string]any{{"placement_type": "FBS", "campaign_id": shopFBS}}},
		{"id": whAloneOnly, "name": "Склад без группы, один список", "models": []map[string]any{{"placement_type": "FBS", "campaign_id": shopFBS}}},
		{"id": whGroupOne, "name": "Склад группы один", "campaign_id": shopFBS, "group_id": 90, "group_name": groupMoscowN},
		{"id": whGroupTwo, "name": "Склад группы два", "campaign_id": shopFBS, "group_id": 90, "group_name": groupMoscowN, "express": true},
	}
	s["offers"] = []map[string]any{{"offer_id": "A", "name": "Товар А"}, {"offer_id": "B", "name": "Товар Б"}}
}

func TestTheWarehousesOfACabinetWithAGroupAreJoinedFromBothListsByNumberAndNoneIsDropped(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, withGroup)

	list, err := r.adapter.Warehouses(t.Context(), r.conn(t, key))

	want := []marketplace.Warehouse{
		{Number: "301", Name: "Склад без группы"},
		{Number: "302", Name: "Склад без группы, один список"},
		{Number: "311", Name: "Склад группы один", Group: groupMoscow, GroupName: groupMoscowN, Shop: "5001"},
		{Number: "312", Name: "Склад группы два", Express: true, Group: groupMoscow, GroupName: groupMoscowN, Shop: "5001"},
	}
	if err != nil || !reflect.DeepEqual(list, want) {
		t.Fatalf("Warehouses = %+v, %v\nwant %+v", list, err, want)
	}

	if calls := r.callsTo(t, key, "/v3/businesses/7001/warehouses"); len(calls) != 1 {
		t.Errorf("%d requests of the list of warehouses without groups, want one", len(calls))
	}

	if calls := r.callsTo(t, key, "/v2/businesses/7001/warehouses"); len(calls) != 1 {
		t.Errorf("%d requests of the list of a cabinet with groups, want one", len(calls))
	}
}

func TestACabinetWithoutGroupsReadsItsWarehousesAsBeforeWhateverTheSecondListAnswers(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)

	list, err := r.adapter.Warehouses(t.Context(), r.conn(t, key))
	if err != nil || len(list) != 3 || list[0].Group != "" || list[0].Shop != "" {
		t.Fatalf("Warehouses = %+v, %v; want the three warehouses of no group", list, err)
	}
}

func TestTheStockOfAGroupIsReadByTheShopAndTheStockOfAWarehouseWithoutAGroupByTheWarehouse(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, withGroup)
	conn := r.conn(t, key)

	// The group's stock is one, whichever of its warehouses the number was set at; the seller's other warehouses have their own.
	r.setStock(t, key, whGroupTwo, "A", kinds{"AVAILABLE": 9, "FREEZE": 1})
	r.setStock(t, key, whAlone, "B", kinds{"AVAILABLE": 4})
	r.setStock(t, key, whAloneOnly, "A", kinds{"AVAILABLE": 2})

	list, err := r.adapter.Warehouses(t.Context(), conn)
	if err != nil {
		t.Fatalf("Warehouses: %v", err)
	}

	byNumber := map[string]marketplace.Warehouse{}
	for _, w := range list {
		byNumber[w.Number] = w
	}

	groupOne, err := r.adapter.SellerStock(t.Context(), conn, byNumber["311"], nil)
	if err != nil {
		t.Fatalf("SellerStock of 311: %v", err)
	}

	groupTwo, err := r.adapter.SellerStock(t.Context(), conn, byNumber["312"], nil)
	if err != nil {
		t.Fatalf("SellerStock of 312: %v", err)
	}

	same := marketplace.Amounts{Available: n(9), Reserved: n(1)}

	if row, count := rowFor(groupOne, "A"); count != 1 || len(groupOne) != 1 || row.Warehouse != "311" || !reflect.DeepEqual(row.Amounts, same) {
		t.Fatalf("the stock of 311: %+v, want the one row of A with %+v", groupOne, same)
	}

	if row, count := rowFor(groupTwo, "A"); count != 1 || len(groupTwo) != 1 || row.Warehouse != "312" || !reflect.DeepEqual(row.Amounts, same) {
		t.Fatalf("the stock of 312: %+v, want the one row of A with the same %+v as 311's", groupTwo, same)
	}

	alone, err := r.adapter.SellerStock(t.Context(), conn, byNumber["301"], nil)
	if row, count := rowFor(alone, "B"); err != nil || count != 1 || len(alone) != 1 || row.Available == nil || *row.Available != 4 {
		t.Fatalf("the stock of 301: %+v, %v; want the one row of B with 4", alone, err)
	}

	aloneOnly, err := r.adapter.SellerStock(t.Context(), conn, byNumber["302"], nil)
	if row, count := rowFor(aloneOnly, "A"); err != nil || count != 1 || len(aloneOnly) != 1 || row.Available == nil || *row.Available != 2 {
		t.Fatalf("the stock of 302: %+v, %v; want the one row of A with 2", aloneOnly, err)
	}

	// Which method read which: the shop's for the group (twice), the warehouse's for the other two, never the other way round.
	if calls := r.callsTo(t, key, "/v2/campaigns/5001/offers/stocks"); len(calls) != 2 {
		t.Errorf("%d requests of the stock of the shop, want 2 (one for each warehouse of the group)", len(calls))
	}

	if calls := r.callsTo(t, key, "/v3/businesses/7001/offers/stocks"); len(calls) != 2 {
		t.Errorf("%d requests of the stock of a warehouse, want 2 (301 and 302)", len(calls))
	}
}

func TestAGroupsWarehouseIsGivenTheNumbersOfItsGroupEvenWhenTheShopNamesAnotherOfTheGroup(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, withGroup)
	conn := r.conn(t, key)

	r.setStock(t, key, whGroupOne, "B", kinds{"AVAILABLE": 3})

	rows, err := r.adapter.SellerStock(t.Context(), conn, marketplace.Warehouse{
		Number: strconv.Itoa(whGroupTwo), Group: groupMoscow, GroupName: groupMoscowN, Shop: strconv.Itoa(shopFBS),
	}, nil)
	if row, count := rowFor(rows, "B"); err != nil || count != 1 || len(rows) != 1 || row.Warehouse != "312" || row.Available == nil || *row.Available != 3 {
		t.Fatalf("the stock of 312 = %+v, %v; want the row of B under 312 with 3", rows, err)
	}
}

func TestAnOrderOfAShopFindsItsWarehouseInAGroupToo(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, func(s setup) {
		s["warehouses"] = []map[string]any{{"id": whGroupOne, "name": "Склад группы один", "campaign_id": shopFBS, "group_id": 90, "group_name": groupMoscowN}}
	})

	r.order(t, key, map[string]any{})

	list, err := r.adapter.Changes(t.Context(), r.conn(t, key), hourAgo())
	if err != nil || len(list) != 1 || list[0].WarehouseNumber != "311" || list[0].WarehouseName != "Склад группы один" {
		t.Fatalf("Changes = %+v, %v; want the order in the warehouse 311 of the group", list, err)
	}
}

func TestTheWarehousesOfACabinetWithGroupsAreAllReadWhenThereAreMoreThanAPage(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, func(s setup) {
		list := make([]map[string]any, 0, 65)
		for i := range 65 {
			list = append(list, map[string]any{
				"id": 500 + i, "name": "Склад " + strconv.Itoa(i), "campaign_id": shopFBS, "group_id": 90 + i%2, "group_name": "Группа " + strconv.Itoa(i%2),
			})
		}

		s["warehouses"] = list
	})

	list, err := r.adapter.Warehouses(t.Context(), r.conn(t, key))
	if err != nil || len(list) != 65 {
		t.Fatalf("Warehouses = %d, %v; want all 65 warehouses of the three pages", len(list), err)
	}

	if calls := r.callsTo(t, key, "/v2/businesses/7001/warehouses"); len(calls) != 3 {
		t.Errorf("%d requests of the paged list for 65 warehouses, want 3 pages of 30", len(calls))
	}
}

func TestACabinetWhoseSecondListIsRefusedKeepsTheFirstListsWarehouses(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		status int
	}{
		{name: "a request that cannot be used", status: 400},
		{name: "a cabinet the method does not know", status: 404},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newRig(t)
			key := r.key(t, withGroup)

			if err := r.ctl(key).QueueFault(t.Context(), fakekit.Fault{
				Kind: fakekit.FaultRefuse, Method: http.MethodPost, PathPrefix: "/v2/businesses/", Status: tc.status,
				Body: `{"status":"ERROR","errors":[{"code":"BAD_REQUEST","message":"not for this cabinet"}]}`,
			}); err != nil {
				t.Fatalf("QueueFault: %v", err)
			}

			list, err := r.adapter.Warehouses(t.Context(), r.conn(t, key))
			if err != nil || len(list) != 2 || list[0].Number != "301" || list[1].Number != "302" {
				t.Fatalf("Warehouses = %+v, %v; want the two warehouses of the first list", list, err)
			}
		})
	}
}

func TestACabinetWhoseSecondListFailsOnTheServersSideReadsNoWarehousesAndSaysSo(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, withGroup)

	if err := r.ctl(key).QueueFault(t.Context(), fakekit.Fault{
		Kind: fakekit.FaultRefuse, Method: http.MethodPost, PathPrefix: "/v2/businesses/", Status: 503, Count: 10,
		Body: `{"status":"ERROR","errors":[{"code":"SERVICE_UNAVAILABLE","message":"try later"}]}`,
	}); err != nil {
		t.Fatalf("QueueFault: %v", err)
	}

	if list, err := r.adapter.Warehouses(t.Context(), r.conn(t, key)); err == nil {
		t.Fatalf("Warehouses = %+v with no error; want the failure of the second list, not a list that drops the group", list)
	}
}
