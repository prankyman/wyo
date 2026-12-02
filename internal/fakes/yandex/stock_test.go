package yandex_test

import (
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"testing"

	"github.com/prankyman/wyo/internal/marketplace/yandex/yandexapi"
)

// The cabinet of the stock tests: a shop of FBS (5001) with a warehouse of no group (301) and a group of two warehouses (311, 312)
// whose number is 90, and a shop of FBY (5002); four products, one of them archived.
const (
	shopFBYOfStock = 5002
	warehouseAlone = 301
	groupOne       = 90
	groupedOne     = 311
	groupedTwo     = 312
)

func newStockRig(t *testing.T) *rig {
	t.Helper()

	r := newReadyRig(t)
	r.control("setup", map[string]any{
		"campaigns": []map[string]any{
			{"id": 5001, "name": "shop-fbs.test", "placement_type": "FBS"},
			{"id": shopFBYOfStock, "name": "shop-fby.test", "placement_type": "FBY"},
		},
		"warehouses": []map[string]any{
			{"id": warehouseAlone, "name": "Склад без группы", "models": []map[string]any{{"placement_type": "FBS", "campaign_id": 5001}}},
			{"id": groupedOne, "name": "Склад группы один", "campaign_id": 5001, "group_id": groupOne, "group_name": "Москва"},
			{"id": groupedTwo, "name": "Склад группы два", "campaign_id": 5001, "group_id": groupOne, "group_name": "Москва", "express": true},
		},
		"offers": []map[string]any{
			{"offer_id": "A", "name": "Товар А", "barcodes": []string{"4600000000011"}, "market_sku": 1001},
			{"offer_id": "B", "name": "Товар Б", "barcodes": []string{"4600000000028"}},
			{"offer_id": "C", "name": "Товар В"},
			{"offer_id": "OLD", "name": "Старый товар", "archived": true},
		},
	}, nil)

	return r
}

// setStock sets a product's numbers in a warehouse of the seller (the group's, when the warehouse is in one).
func (r *rig) setStock(warehouse int64, offer string, kinds map[string]int64) {
	r.t.Helper()

	r.control("stock", map[string]any{"warehouse_id": warehouse, "offer_id": offer, "stocks": kinds}, nil)
}

// setOwnStock sets a product's numbers in a warehouse of Яндекс Маркет at a shop of FBY.
func (r *rig) setOwnStock(warehouse int64, name, offer string, kinds map[string]int64) {
	r.t.Helper()

	r.control("stock/own", map[string]any{
		"campaign_id": shopFBYOfStock, "warehouse_id": warehouse, "warehouse_name": name, "offer_id": offer, "stocks": kinds,
	}, nil)
}

// partnerStock reads getStocksOnPartnerWarehouses of a warehouse and demands 200.
func (r *rig) partnerStock(warehouse int64, body map[string]any, query url.Values) yandexapi.GetStocksOnPartnerWarehousesResponse {
	r.t.Helper()

	if body == nil {
		body = map[string]any{}
	}

	body["partnerWarehouseId"] = warehouse

	path := pathPartnerStocks
	if len(query) > 0 {
		path += "?" + query.Encode()
	}

	var out yandexapi.GetStocksOnPartnerWarehousesResponse

	r.answer(http.MethodPost, path, body, &out)

	return out
}

// shopStock reads getStocks of a shop and demands 200.
func (r *rig) shopStock(shop int, body map[string]any, query url.Values) (yandexapi.GetWarehouseStocksResponse, reply) {
	r.t.Helper()

	path := "/v2/campaigns/" + strconv.Itoa(shop) + "/offers/stocks"
	if len(query) > 0 {
		path += "?" + query.Encode()
	}

	got := r.call(http.MethodPost, path, body)
	if got.status != http.StatusOK {
		r.t.Fatalf("POST %s answered %d %s", path, got.status, got.body)
	}

	var out yandexapi.GetWarehouseStocksResponse

	decode(r.t, got.body, &out)

	return out, got
}

func offerIDsOf(offers []yandexapi.PartnerWarehouseOfferDTO) []string {
	out := make([]string, len(offers))
	for i, o := range offers {
		out[i] = o.OfferId
	}

	return out
}

// kindsOf is a stock answer's numbers by kind.
func kindsOf(stocks []yandexapi.WarehouseStockDTO) map[string]int64 {
	out := map[string]int64{}
	for _, s := range stocks {
		out[string(s.Type)] = s.Count
	}

	return out
}

func sameKinds(t *testing.T, what string, got, want map[string]int64) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("%s: got %v, want %v", what, got, want)
	}

	for k, v := range want {
		if got[k] != v {
			t.Fatalf("%s: got %v, want %v", what, got, want)
		}
	}
}

func TestTheOfferMappingsGiveTheNameTheCardNumberAndLeaveArchivedOffersOutUnlessAsked(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)

	var live, archived yandexapi.GetOfferMappingsResponse

	r.answer(http.MethodPost, pathOffers, map[string]any{}, &live)
	r.answer(http.MethodPost, pathOffers, map[string]any{"archived": true}, &archived)

	ids := func(res yandexapi.GetOfferMappingsResponse) []string {
		var out []string
		for _, m := range res.Result.OfferMappings {
			out = append(out, m.Offer.OfferId)
		}

		return out
	}

	if got := ids(live); !slices.Equal(got, []string{"A", "B", "C"}) {
		t.Fatalf("the offers of a request without the filter: %v, want A, B, C", got)
	}

	if got := ids(archived); !slices.Equal(got, []string{"OLD"}) {
		t.Fatalf("the offers of the filter archived: %v, want OLD", got)
	}

	first := live.Result.OfferMappings[0]
	same(t, "the name", deref(first.Offer.Name), "Товар А")
	same(t, "the card number", deref(deref(first.Mapping).MarketSku), int64(1001))
	same(t, "archived of a live offer", deref(first.Offer.Archived), false)
	same(t, "archived of the archived offer", deref(archived.Result.OfferMappings[0].Offer.Archived), true)

	if live.Result.OfferMappings[1].Mapping != nil {
		t.Errorf("an offer without a card number has the mapping %+v, want none", live.Result.OfferMappings[1].Mapping)
	}
}

func TestAnOfferNamedByItsArticleIsGivenWhetherArchivedOrNot(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)

	var out yandexapi.GetOfferMappingsResponse

	r.answer(http.MethodPost, pathOffers, map[string]any{"offerIds": []string{"OLD", "A"}}, &out)

	if len(out.Result.OfferMappings) != 2 || out.Result.OfferMappings[0].Offer.OfferId != "OLD" {
		t.Fatalf("the offers named: %+v, want OLD and A in the order asked", out.Result.OfferMappings)
	}
}

func TestTheProductControlCallsAddAndRemoveAnOfferOfTheCatalogue(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)
	r.control("products", map[string]any{"offer_id": "NEW", "name": "Новый товар", "barcodes": []string{"4600000000035"}}, nil)

	var out yandexapi.GetOfferMappingsResponse

	r.answer(http.MethodPost, pathOffers, map[string]any{}, &out)

	last := out.Result.OfferMappings[len(out.Result.OfferMappings)-1].Offer
	same(t, "the offer added comes last", last.OfferId, "NEW")
	same(t, "its name", deref(last.Name), "Новый товар")

	// A catalogue read page by page meets the product added between two pages on the later page.
	var paged yandexapi.GetOfferMappingsResponse

	r.answer(http.MethodPost, pathOffers+"?limit=3", map[string]any{}, &paged)
	token := deref(paged.Result.Paging.NextPageToken)

	if token == "" {
		t.Fatalf("a page of 3 over 4 products has no next page")
	}

	r.control("products", map[string]any{"offer_id": "NEWER"}, nil)

	var second yandexapi.GetOfferMappingsResponse

	r.answer(http.MethodPost, pathOffers+"?limit=3&pageToken="+token, map[string]any{}, &second)
	same(t, "the products on the second page", len(second.Result.OfferMappings), 2)

	r.control("products/remove", map[string]any{"offer_id": "NEW"}, nil)

	var after yandexapi.GetOfferMappingsResponse

	r.answer(http.MethodPost, pathOffers, map[string]any{}, &after)

	for _, m := range after.Result.OfferMappings {
		if m.Offer.OfferId == "NEW" {
			t.Fatalf("the offer NEW is still in the catalogue after its removal")
		}
	}
}

func TestTheProductControlCallsRefuseWhatCannotBeDone(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		path string
		in   map[string]any
	}{
		{name: "an article used twice", path: "products", in: map[string]any{"offer_id": "A"}},
		{name: "no article", path: "products", in: map[string]any{"name": "Без артикула"}},
		{name: "a product that is not there is removed", path: "products/remove", in: map[string]any{"offer_id": "NOPE"}},
		{name: "a field the call does not know", path: "products", in: map[string]any{"offer_id": "X", "colour": "red"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			newStockRig(t).controlRefused(tc.path, tc.in)
		})
	}
}

func TestAGroupsWarehousesAreNotInThePartnerListButInThePagedListWithTheirGroup(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)

	var partner yandexapi.GetPartnerWarehousesResponse

	r.answer(http.MethodPost, pathWarehouses, map[string]any{}, &partner)

	if len(partner.Result.Warehouses) != 1 || partner.Result.Warehouses[0].Id != warehouseAlone {
		t.Fatalf("the partner list: %+v, want only the warehouse of no group", partner.Result.Warehouses)
	}

	var paged yandexapi.GetPagedWarehousesResponse

	r.answer(http.MethodPost, pathPagedWarehouses, map[string]any{}, &paged)

	got := paged.Result.Warehouses
	if len(got) != 2 {
		t.Fatalf("the paged list: %+v, want the two warehouses of the group and not the one of no group", got)
	}

	for i, want := range []struct {
		id      int64
		express bool
	}{{groupedOne, false}, {groupedTwo, true}} {
		w := got[i]
		same(t, "the number", w.Id, want.id)
		same(t, "the shop", w.CampaignId, int64(5001))
		same(t, "express", w.Express, want.express)

		if w.GroupInfo == nil || w.GroupInfo.Id != groupOne || w.GroupInfo.Name != "Москва" {
			t.Fatalf("the group of %d: %+v, want 90 «Москва»", w.Id, w.GroupInfo)
		}
	}
}

func TestThePagedListNamesAWarehouseOfNoGroupOnlyWhenTheSetupSaysSo(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)
	r.control("setup", map[string]any{"warehouses": []map[string]any{
		{"id": warehouseAlone, "name": "Склад без группы", "in_paged_list": true, "models": []map[string]any{{"placement_type": "EXPRESS", "campaign_id": 5001}}},
	}}, nil)

	var paged yandexapi.GetPagedWarehousesResponse

	r.answer(http.MethodPost, pathPagedWarehouses, map[string]any{}, &paged)

	if len(paged.Result.Warehouses) != 1 {
		t.Fatalf("the paged list: %+v, want the one warehouse", paged.Result.Warehouses)
	}

	w := paged.Result.Warehouses[0]
	same(t, "the shop is the model's", w.CampaignId, int64(5001))
	same(t, "an Express model makes it express", w.Express, true)

	if w.GroupInfo != nil {
		t.Errorf("a warehouse of no group has the group %+v", w.GroupInfo)
	}
}

func TestThePagedListIsPagedByThirtyAndFilteredByShop(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)

	warehouses := make([]map[string]any, 0, 35)
	for i := range 35 {
		shop := 5001
		if i%2 == 1 {
			shop = shopFBYOfStock
		}

		warehouses = append(warehouses, map[string]any{
			"id": 400 + i, "name": "Склад " + strconv.Itoa(i), "campaign_id": shop, "group_id": 70, "group_name": "Группа",
		})
	}

	r.control("setup", map[string]any{"warehouses": warehouses}, nil)

	var first, second yandexapi.GetPagedWarehousesResponse

	r.answer(http.MethodPost, pathPagedWarehouses+"?limit=30", map[string]any{}, &first)
	same(t, "the first page holds", len(first.Result.Warehouses), 30)

	token := deref(first.Result.Paging.NextPageToken)

	r.answer(http.MethodPost, pathPagedWarehouses+"?limit=30&pageToken="+token, map[string]any{}, &second)
	same(t, "the second page holds", len(second.Result.Warehouses), 5)
	same(t, "the second page is the last", second.Result.Paging == nil, true)

	if got := r.post(pathPagedWarehouses+"?limit=31", map[string]any{}); got.status != http.StatusBadRequest {
		t.Errorf("a page of 31 answered %d, want 400: the largest page is 30", got.status)
	}

	var shop yandexapi.GetPagedWarehousesResponse

	r.answer(http.MethodPost, pathPagedWarehouses+"?limit=30", map[string]any{"campaignIds": []int64{shopFBYOfStock}}, &shop)
	same(t, "the warehouses of one shop", len(shop.Result.Warehouses), 17)
}

func TestTheStockOfAWarehouseOfNoGroupIsGivenKindByKindAndAProductWithoutARecordIsLeftOut(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)
	r.setStock(warehouseAlone, "A", map[string]int64{"AVAILABLE": 5, "FREEZE": 2, "FIT": 7, "QUARANTINE": 1})
	r.setStock(warehouseAlone, "B", map[string]int64{"AVAILABLE": 0})

	out := r.partnerStock(warehouseAlone, nil, nil)

	same(t, "the warehouse", out.Result.PartnerWarehouseId, int64(warehouseAlone))

	if got := offerIDsOf(out.Result.Offers); !slices.Equal(got, []string{"A", "B"}) {
		t.Fatalf("the offers with a record: %v, want A and B and not C", got)
	}

	sameKinds(t, "the numbers of A", kindsOf(out.Result.Offers[0].Stocks), map[string]int64{"AVAILABLE": 5, "FREEZE": 2, "FIT": 7, "QUARANTINE": 1})
	sameKinds(t, "the numbers of B", kindsOf(out.Result.Offers[1].Stocks), map[string]int64{"AVAILABLE": 0})

	if out.Result.Offers[0].UpdatedAt == nil {
		t.Errorf("an offer's stock has no time it was updated")
	}
}

func TestTheStockOfAWarehouseIsPagedAndKeepsArchivedOffersOutUnlessAsked(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)

	for _, id := range []string{"A", "B", "C", "OLD"} {
		r.setStock(warehouseAlone, id, map[string]int64{"AVAILABLE": 1})
	}

	first := r.partnerStock(warehouseAlone, nil, url.Values{"limit": {"2"}})
	if got := offerIDsOf(first.Result.Offers); !slices.Equal(got, []string{"A", "B"}) {
		t.Fatalf("the first page: %v, want A and B", got)
	}

	second := r.partnerStock(warehouseAlone, nil, url.Values{"limit": {"2"}, "pageToken": {deref(first.Result.Paging.NextPageToken)}})
	if got := offerIDsOf(second.Result.Offers); !slices.Equal(got, []string{"C"}) || second.Result.Paging != nil {
		t.Fatalf("the second page: %v with the next page %+v, want C and the last page: OLD is archived", got, second.Result.Paging)
	}

	archived := r.partnerStock(warehouseAlone, map[string]any{"archived": true}, nil)
	if got := offerIDsOf(archived.Result.Offers); !slices.Equal(got, []string{"OLD"}) {
		t.Fatalf("the archived offers: %v, want OLD", got)
	}

	if got := r.post(pathPartnerStocks+"?limit=101", map[string]any{"partnerWarehouseId": warehouseAlone}); got.status != http.StatusOK {
		t.Errorf("a page of 101 answered %d, want 200: a larger page is cut to 100", got.status)
	}
}

func TestAListOfArticlesIsAnsweredWholeAndMayNotBeCombinedWithOtherFilters(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)
	r.setStock(warehouseAlone, "A", map[string]int64{"AVAILABLE": 3})
	r.setStock(warehouseAlone, "OLD", map[string]int64{"AVAILABLE": 4})

	out := r.partnerStock(warehouseAlone, map[string]any{"offerIds": []string{"OLD", "B", "A"}}, nil)
	if got := offerIDsOf(out.Result.Offers); !slices.Equal(got, []string{"A", "OLD"}) {
		t.Fatalf("the offers named: %v, want A and OLD (archived ones too, B has no record)", got)
	}

	refused(t, r.post(pathPartnerStocks, map[string]any{"partnerWarehouseId": warehouseAlone, "offerIds": []string{"A"}, "archived": true}),
		http.StatusBadRequest, "Forbidden to use Shop SKUs with any other filters.")
	refused(t, r.post(pathPartnerStocks+"?limit=5", map[string]any{"partnerWarehouseId": warehouseAlone, "offerIds": []string{"A"}}),
		http.StatusBadRequest, "Forbidden to use Shop SKUs with any other filters.")
}

func TestTheStockOfAWarehouseRefusesWhatItCannotAnswer(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		body   any
		status int
	}{
		{name: "no body", body: nil, status: http.StatusBadRequest},
		{name: "no warehouse number", body: map[string]any{}, status: http.StatusBadRequest},
		{name: "a warehouse number that is not positive", body: map[string]any{"partnerWarehouseId": 0}, status: http.StatusBadRequest},
		{name: "a warehouse the cabinet does not have", body: map[string]any{"partnerWarehouseId": 999}, status: http.StatusNotFound},
		{name: "a warehouse of a group, which getStocks answers", body: map[string]any{"partnerWarehouseId": groupedOne}, status: http.StatusBadRequest},
		{name: "an empty list of articles", body: map[string]any{"partnerWarehouseId": warehouseAlone, "offerIds": []string{}}, status: http.StatusBadRequest},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := newStockRig(t).post(pathPartnerStocks, tc.body)
			if got.status != tc.status {
				t.Fatalf("answered %d %s, want %d", got.status, got.body, tc.status)
			}
		})
	}
}

func TestTheStockOfAGroupIsOneNumberKeptWithTheGroupsFirstWarehouseOfTheShop(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)
	// A number set at the second warehouse of the group is the number of the whole group.
	r.setStock(groupedTwo, "A", map[string]int64{"AVAILABLE": 9, "FREEZE": 1})
	r.setStock(warehouseAlone, "B", map[string]int64{"AVAILABLE": 4})

	out, _ := r.shopStock(5001, map[string]any{}, nil)

	if len(out.Result.Warehouses) != 1 {
		t.Fatalf("the warehouses of the shop: %+v, want the group once, under its first warehouse, and not the warehouse of no group", out.Result.Warehouses)
	}

	w := out.Result.Warehouses[0]
	same(t, "the warehouse the group's stock is kept under", w.WarehouseId, int64(groupedOne))
	same(t, "the offers", len(w.Offers), 1)
	same(t, "the offer", w.Offers[0].OfferId, "A")
	sameKinds(t, "the numbers", kindsOf(w.Offers[0].Stocks), map[string]int64{"AVAILABLE": 9, "FREEZE": 1})

	if got := r.post(pathPartnerStocks, map[string]any{"partnerWarehouseId": groupedTwo}); got.status != http.StatusBadRequest {
		t.Errorf("the stock of a group's warehouse by getStocksOnPartnerWarehouses answered %d, want 400", got.status)
	}
}

func TestTheStockOfAShopOfFBYGivesEachOwnWarehouseItsNumberAndPagesByProducts(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)
	r.setOwnStock(9001, "Маркет Софьино", "A", map[string]int64{"AVAILABLE": 7, "FIT": 8, "FREEZE": 1})
	r.setOwnStock(9002, "Маркет Томилино", "A", map[string]int64{"AVAILABLE": 2})
	r.setOwnStock(9001, "Маркет Софьино", "B", map[string]int64{"AVAILABLE": 3, "DEFECT": 1})

	out, _ := r.shopStock(shopFBYOfStock, map[string]any{}, nil)

	if len(out.Result.Warehouses) != 2 {
		t.Fatalf("the warehouses: %+v, want 9001 and 9002", out.Result.Warehouses)
	}

	sofino := out.Result.Warehouses[0]
	same(t, "the first warehouse", sofino.WarehouseId, int64(9001))
	same(t, "its offers", len(sofino.Offers), 2)
	sameKinds(t, "A in 9001", kindsOf(sofino.Offers[0].Stocks), map[string]int64{"AVAILABLE": 7, "FIT": 8, "FREEZE": 1})
	sameKinds(t, "B in 9001", kindsOf(sofino.Offers[1].Stocks), map[string]int64{"AVAILABLE": 3, "DEFECT": 1})
	same(t, "the second warehouse", out.Result.Warehouses[1].WarehouseId, int64(9002))

	one, _ := r.shopStock(shopFBYOfStock, map[string]any{"stocksWarehouseId": 9002}, nil)
	if len(one.Result.Warehouses) != 1 || one.Result.Warehouses[0].WarehouseId != 9002 {
		t.Fatalf("the stock of the warehouse 9002: %+v", one.Result.Warehouses)
	}

	// Two products of a page: the second page holds the rest, the warehouse that began on the first page goes on.
	first, _ := r.shopStock(shopFBYOfStock, map[string]any{}, url.Values{"limit": {"2"}})
	token := deref(first.Result.Paging.NextPageToken)

	second, _ := r.shopStock(shopFBYOfStock, map[string]any{}, url.Values{"limit": {"2"}, "pageToken": {token}})
	same(t, "the products of the first page", countOffers(first), 2)
	same(t, "the products of the second page", countOffers(second), 1)
	same(t, "the second page is the last", second.Result.Paging == nil, true)
}

func countOffers(res yandexapi.GetWarehouseStocksResponse) int {
	n := 0
	for _, w := range res.Result.Warehouses {
		n += len(w.Offers)
	}

	return n
}

func TestTheStockOfAShopIsCountedByTheProductsItReturns(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)
	r.setOwnStock(9001, "Маркет Софьино", "A", map[string]int64{"AVAILABLE": 7})
	r.setOwnStock(9001, "Маркет Софьино", "B", map[string]int64{"AVAILABLE": 3})
	r.setOwnStock(9001, "Маркет Софьино", "C", map[string]int64{"AVAILABLE": 3})

	_, first := r.shopStock(shopFBYOfStock, map[string]any{}, nil)
	same(t, headerRemaining+" after three products", first.header.Get(headerRemaining), "99997")

	_, second := r.shopStock(shopFBYOfStock, map[string]any{}, url.Values{"limit": {"1"}})
	same(t, headerRemaining+" after one more", second.header.Get(headerRemaining), "99996")

	// A shop with nothing to give uses nothing up.
	_, empty := r.shopStock(5001, map[string]any{}, nil)
	same(t, headerRemaining+" after none", empty.header.Get(headerRemaining), "99996")
}

func TestAShopThatIsNotOneOfTheKeysIsRefusedByTheStockOfAShop(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)

	got := r.post("/v2/campaigns/4242/offers/stocks", map[string]any{})
	same(t, "the status", got.status, http.StatusNotFound)
}

func TestTheFulfilmentWarehousesAreTheOnesTheStockControlCallNamed(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)

	var none yandexapi.GetFulfillmentWarehousesResponse

	r.answer(http.MethodGet, pathFulfilmentWarehouses, nil, &none)
	same(t, "the warehouses before any stock", len(none.Result.Warehouses), 0)

	r.setOwnStock(9001, "Маркет Софьино", "A", map[string]int64{"AVAILABLE": 1})
	r.setOwnStock(9002, "Маркет Томилино", "A", map[string]int64{"AVAILABLE": 1})
	r.setOwnStock(9001, "Маркет Софьино-2", "B", map[string]int64{"AVAILABLE": 1})

	var out yandexapi.GetFulfillmentWarehousesResponse

	r.answer(http.MethodGet, pathFulfilmentWarehouses, nil, &out)

	got := map[int64]string{}
	for _, w := range out.Result.Warehouses {
		got[w.Id] = w.Name
	}

	if len(got) != 2 || got[9001] != "Маркет Софьино-2" || got[9002] != "Маркет Томилино" {
		t.Fatalf("the warehouses: %v, want 9001 under its last name and 9002", got)
	}
}

func TestRemovingAProductTakesItsNumbersOutOfEveryWarehouse(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)
	r.setStock(warehouseAlone, "B", map[string]int64{"AVAILABLE": 4})
	r.setStock(warehouseAlone, "C", map[string]int64{"AVAILABLE": 1})
	r.setOwnStock(9001, "Маркет Софьино", "B", map[string]int64{"AVAILABLE": 3})
	r.setOwnStock(9001, "Маркет Софьино", "C", map[string]int64{"AVAILABLE": 2})

	r.control("products/remove", map[string]any{"offer_id": "B"}, nil)

	if got := offerIDsOf(r.partnerStock(warehouseAlone, nil, nil).Result.Offers); !slices.Equal(got, []string{"C"}) {
		t.Fatalf("the seller's warehouse holds %v after B was removed, want C only", got)
	}

	own, _ := r.shopStock(shopFBYOfStock, map[string]any{}, nil)
	if len(own.Result.Warehouses) != 1 || len(own.Result.Warehouses[0].Offers) != 1 || own.Result.Warehouses[0].Offers[0].OfferId != "C" {
		t.Fatalf("Яндекс Маркет's warehouses hold %+v after B was removed, want C only", own.Result.Warehouses)
	}
}

func TestAnEmptyListOfNumbersTakesAProductsRecordOutOfTheSellersWarehouse(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)
	r.setStock(warehouseAlone, "A", map[string]int64{"AVAILABLE": 5})
	r.setStock(warehouseAlone, "B", map[string]int64{"AVAILABLE": 2})

	r.setStock(warehouseAlone, "A", map[string]int64{})

	if got := offerIDsOf(r.partnerStock(warehouseAlone, nil, nil).Result.Offers); !slices.Equal(got, []string{"B"}) {
		t.Fatalf("the warehouse holds %v after A's record was taken away, want B only", got)
	}
}

func TestTheStockControlCallsRefuseWhatCannotBeDone(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		path string
		in   map[string]any
	}{
		{name: "a warehouse the cabinet does not have", path: "stock", in: map[string]any{"warehouse_id": 999, "offer_id": "A", "stocks": map[string]int64{"AVAILABLE": 1}}},
		{name: "a product that is not in the catalogue", path: "stock", in: map[string]any{"warehouse_id": warehouseAlone, "offer_id": "NOPE", "stocks": map[string]int64{"AVAILABLE": 1}}},
		{name: "a kind Яндекс Маркет does not have", path: "stock", in: map[string]any{"warehouse_id": warehouseAlone, "offer_id": "A", "stocks": map[string]int64{"LOST": 1}}},
		{name: "a negative number", path: "stock", in: map[string]any{"warehouse_id": warehouseAlone, "offer_id": "A", "stocks": map[string]int64{"AVAILABLE": -1}}},
		{name: "an own warehouse without a name", path: "stock/own", in: map[string]any{"campaign_id": shopFBYOfStock, "warehouse_id": 9001, "offer_id": "A", "stocks": map[string]int64{"AVAILABLE": 1}}},
		{name: "an own warehouse at a shop that is not of FBY", path: "stock/own", in: map[string]any{
			"campaign_id": 5001, "warehouse_id": 9001, "warehouse_name": "Маркет", "offer_id": "A", "stocks": map[string]int64{"AVAILABLE": 1},
		}},
		{name: "an own warehouse at a shop that is not there", path: "stock/own", in: map[string]any{
			"campaign_id": 4242, "warehouse_id": 9001, "warehouse_name": "Маркет", "offer_id": "A", "stocks": map[string]int64{"AVAILABLE": 1},
		}},
		{name: "an own warehouse of no number", path: "stock/own", in: map[string]any{
			"campaign_id": shopFBYOfStock, "warehouse_id": 0, "warehouse_name": "Маркет", "offer_id": "A", "stocks": map[string]int64{"AVAILABLE": 1},
		}},
		{name: "a product that is not in the catalogue, in an own warehouse", path: "stock/own", in: map[string]any{
			"campaign_id": shopFBYOfStock, "warehouse_id": 9001, "warehouse_name": "Маркет", "offer_id": "NOPE", "stocks": map[string]int64{"AVAILABLE": 1},
		}},
		{name: "a kind Яндекс Маркет does not have, in an own warehouse", path: "stock/own", in: map[string]any{
			"campaign_id": shopFBYOfStock, "warehouse_id": 9001, "warehouse_name": "Маркет", "offer_id": "A", "stocks": map[string]int64{"LOST": 1},
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			newStockRig(t).controlRefused(tc.path, tc.in)
		})
	}
}

func TestTheOwnWarehouseControlCallTakesTheFirstShopOfFBYWhenNoShopIsNamed(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)
	r.control("stock/own", map[string]any{"warehouse_id": 9001, "warehouse_name": "Маркет Софьино", "offer_id": "A", "stocks": map[string]int64{"AVAILABLE": 2}}, nil)

	out, _ := r.shopStock(shopFBYOfStock, map[string]any{}, nil)
	same(t, "the products of the shop of FBY", countOffers(out), 1)
}

func TestNoMethodThatWritesStockIsAnswered(t *testing.T) {
	t.Parallel()

	r := newStockRig(t)
	r.setStock(warehouseAlone, "A", map[string]int64{"AVAILABLE": 5})

	body := map[string]any{"partnerWarehouseId": warehouseAlone, "skus": []map[string]any{{"sku": "A", "items": []map[string]any{{"count": 99}}}}}

	for _, path := range []string{"/v3/businesses/7001/offers/stocks/update", pathShopStocks} {
		got := r.call(http.MethodPut, path, body)
		if got.status != http.StatusMethodNotAllowed && got.status != http.StatusNotFound {
			t.Errorf("PUT %s answered %d, want the method refused or unknown", path, got.status)
		}
	}

	out := r.partnerStock(warehouseAlone, nil, nil)
	sameKinds(t, "the number after the attempts to write", kindsOf(out.Result.Offers[0].Stocks), map[string]int64{"AVAILABLE": 5})

	calls, err := r.ctl.Calls(t.Context())
	if err != nil {
		t.Fatalf("calls: %v", err)
	}

	for _, c := range calls {
		if c.Method == http.MethodPut && c.Status < http.StatusMultipleChoices {
			t.Errorf("a writing call was answered with success: %s %s %d", c.Method, c.Path, c.Status)
		}
	}
}
