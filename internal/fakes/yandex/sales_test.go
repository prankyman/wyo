package yandex_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace/yandex/yandexapi"
)

const (
	pathStats   = "/v2/campaigns/5001/stats/orders"
	pathReturns = "/v2/campaigns/5001/returns"
)

func pathReturn(order, id int64) string {
	return fmt.Sprintf("/v2/campaigns/5001/orders/%d/returns/%d", order, id)
}

// statsOrder is an order of getOrdersStats as the tests read it: the money stays the text Яндекс Маркет wrote.
type statsOrder struct {
	ID               int64  `json:"id"`
	CreationDate     string `json:"creationDate"`
	StatusUpdateDate string `json:"statusUpdateDate"`
	Status           string `json:"status"`
	Fake             bool   `json:"fake"`
	Currency         string `json:"currency"`
	Items            []struct {
		OfferName string `json:"offerName"`
		ShopSku   string `json:"shopSku"`
		Count     int    `json:"count"`
		Prices    []struct {
			Type        string      `json:"type"`
			Total       json.Number `json:"total"`
			CostPerItem json.Number `json:"costPerItem"`
		} `json:"prices"`
		Details []struct {
			ItemStatus string `json:"itemStatus"`
			ItemCount  int    `json:"itemCount"`
		} `json:"details"`
	} `json:"items"`
	Commissions []struct {
		Type   string      `json:"type"`
		Actual json.Number `json:"actual"`
	} `json:"commissions"`
	Payments []struct {
		Type   string      `json:"type"`
		Source string      `json:"source"`
		Total  json.Number `json:"total"`
	} `json:"payments"`
}

type statsAnswer struct {
	Status string `json:"status"`
	Result struct {
		Orders []statsOrder `json:"orders"`
		Paging *struct {
			NextPageToken string `json:"nextPageToken"`
		} `json:"paging"`
	} `json:"result"`
}

// stats asks getOrdersStats, demands 200, and reads the answer twice: with the money as text, and into the type of the generated
// client, which proves the answer is in the shape of Яндекс Маркет's description.
func (r *rig) stats(body any, query url.Values) statsAnswer {
	r.t.Helper()

	path := pathStats
	if len(query) > 0 {
		path += "?" + query.Encode()
	}

	got := r.call(http.MethodPost, path, body)
	if got.status != http.StatusOK {
		r.t.Fatalf("getOrdersStats answered %d %s", got.status, got.body)
	}

	var out statsAnswer

	decode(r.t, got.body, &out)

	var shaped yandexapi.GetOrdersStatsResponse

	decode(r.t, got.body, &shaped)
	same(r.t, "the shaped orders", len(shaped.Result.Orders), len(out.Result.Orders))

	return out
}

func statsIDs(a statsAnswer) []int64 {
	out := make([]int64, len(a.Result.Orders))
	for i, o := range a.Result.Orders {
		out[i] = o.ID
	}

	return out
}

// deliver makes the order delivered with the money the spec gives.
func (r *rig) deliver(id int64, spec map[string]any) {
	r.t.Helper()

	body := map[string]any{"order_id": id}
	for k, v := range spec {
		body[k] = v
	}

	r.control("sales/deliver", body, nil)
}

// paid is the money of a line of 2 units of ART-1: what the buyer paid, the Plus points and the coupons.
func paid() map[string]any {
	return map[string]any{"prices": []map[string]any{{"offer_id": "ART-1", "buyer": "1500.50", "cashback": "100", "marketplace": "49.50"}}}
}

func TestADeliveredOrderIsListedWithItsPricesFeesAndTheDeliveryItem(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	id := r.newOrder(nil)
	r.deliver(id, map[string]any{
		"prices": paid()["prices"], "delivery": "199.00",
		"fees": []map[string]any{{"type": "FEE", "actual": "150.25"}, {"type": "DELIVERY_TO_CUSTOMER", "actual": "99"}},
	})

	got := r.stats(map[string]any{"updateFrom": "2026-10-01"}, nil)
	same(t, "status of the answer", got.Status, "OK")

	if len(got.Result.Orders) != 1 {
		t.Fatalf("%d orders, want 1: %+v", len(got.Result.Orders), got)
	}

	o := got.Result.Orders[0]
	same(t, "id", o.ID, id)
	same(t, "status", o.Status, "DELIVERED")
	same(t, "fake", o.Fake, false)
	same(t, "currency", o.Currency, "RUR")
	same(t, "the moment of the status", o.StatusUpdateDate, "2026-10-01T12:00:00+03:00")
	same(t, "the day of creation", o.CreationDate, "2026-10-01")

	if len(o.Items) != 2 {
		t.Fatalf("%d items, want the product and the delivery: %+v", len(o.Items), o.Items)
	}

	product, delivery := o.Items[0], o.Items[1]
	same(t, "the product's article", product.ShopSku, "ART-1")
	same(t, "the product's units", product.Count, 2)
	same(t, "the delivery's name", delivery.OfferName, "Доставка")

	want := map[string][2]string{"BUYER": {"1500.50", "750.25"}, "CASHBACK": {"100.00", "50.00"}, "MARKETPLACE": {"49.50", "24.75"}}
	if len(product.Prices) != len(want) {
		t.Fatalf("%d prices, want the three kinds: %+v", len(product.Prices), product.Prices)
	}

	for _, p := range product.Prices {
		w, ok := want[p.Type]
		if !ok || p.Total.String() != w[0] || p.CostPerItem.String() != w[1] {
			t.Errorf("the price %s: total %s, per unit %s; want %v", p.Type, p.Total, p.CostPerItem, w)
		}
	}

	if len(delivery.Prices) != 1 || delivery.Prices[0].Type != "BUYER" || delivery.Prices[0].Total.String() != "199.00" {
		t.Errorf("the delivery's price: %+v", delivery.Prices)
	}

	if len(o.Commissions) != 2 || o.Commissions[0].Type != "FEE" || o.Commissions[0].Actual.String() != "150.25" ||
		o.Commissions[1].Type != "DELIVERY_TO_CUSTOMER" || o.Commissions[1].Actual.String() != "99.00" {
		t.Errorf("the fees: %+v", o.Commissions)
	}

	// What the buyer paid in is not what Яндекс Маркет pays the seller: the answer holds it apart.
	if len(o.Payments) != 1 || o.Payments[0].Type != "PAYMENT" || o.Payments[0].Source != "BUYER" {
		t.Errorf("the buyer's payments: %+v", o.Payments)
	}
}

func TestAPartlyDeliveredOrderSaysHowManyUnitsCameBack(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	id := r.newOrder(map[string]any{"items": []map[string]any{{"offer_id": "ART-1", "count": 3}}})
	r.deliver(id, map[string]any{
		"prices":    []map[string]any{{"offer_id": "ART-1", "buyer": "300"}},
		"delivered": []map[string]any{{"offer_id": "ART-1", "count": 2}},
	})

	o := r.stats(map[string]any{}, nil).Result.Orders[0]
	same(t, "status", o.Status, "PARTIALLY_DELIVERED")
	same(t, "units", o.Items[0].Count, 3)

	if len(o.Items[0].Details) != 1 || o.Items[0].Details[0].ItemStatus != "RETURNED" || o.Items[0].Details[0].ItemCount != 1 {
		t.Fatalf("the details: %+v, want one unit RETURNED", o.Items[0].Details)
	}
}

func TestADeliveredOrderWithoutPricesAndFeesHasNoneAndATestOrderSaysSo(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	plain := r.newOrder(nil)
	test := r.newOrder(map[string]any{"fake": true})
	r.deliver(plain, nil)
	r.deliver(test, paid())

	got := r.stats(map[string]any{}, nil).Result.Orders
	if len(got) != 2 {
		t.Fatalf("%d orders, want 2", len(got))
	}

	same(t, "no prices", len(got[0].Items[0].Prices), 0)
	same(t, "no fees", len(got[0].Commissions), 0)
	same(t, "a real order is not a test", got[0].Fake, false)
	same(t, "a test order", got[1].Fake, true)
}

func TestAnOrderNotDeliveredIsListedInItsOwnStatusAndACancelledOneAsCancelled(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	open := r.newOrder(nil)
	gone := r.newOrder(nil)
	r.control("orders/cancel", map[string]any{"order_id": gone, "substatus": "USER_CHANGED_MIND"}, nil)

	got := r.stats(map[string]any{}, nil).Result.Orders
	same(t, "the first", got[0].ID, open)
	same(t, "the open order's status", got[0].Status, "PROCESSING")
	same(t, "the cancelled order's status", got[1].Status, "CANCELLED_IN_PROCESSING")
}

func TestTheStatsAreFilteredByTheDayOfCreationTheDayOfAChangeTheNumbersAndTheStatuses(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	first := r.newOrder(nil)

	r.clock.Advance(48 * time.Hour)

	second := r.newOrder(nil)
	r.deliver(second, paid())

	cases := []struct {
		name string
		body map[string]any
		want []int64
	}{
		{"by creation from a day", map[string]any{"dateFrom": "2026-10-02"}, []int64{second}},
		{"by creation to a day (the day itself is in)", map[string]any{"dateFrom": "2026-10-01", "dateTo": "2026-10-01"}, []int64{first}},
		{"by creation over both days", map[string]any{"dateFrom": "2026-10-01", "dateTo": "2026-10-03"}, []int64{first, second}},
		{"by change from a day", map[string]any{"updateFrom": "2026-10-03"}, []int64{second}},
		{"by change to a day", map[string]any{"updateFrom": "2026-10-01", "updateTo": "2026-10-02"}, []int64{first}},
		{"by number", map[string]any{"orders": []int64{second}}, []int64{second}},
		{"by status", map[string]any{"statuses": []string{"DELIVERED"}}, []int64{second}},
		{"no filter", map[string]any{}, []int64{first, second}},
	}

	for _, tc := range cases {
		sameIDs(t, tc.name, statsIDs(r.stats(tc.body, nil)), tc.want)
	}
}

func TestARequestOfTheStatsThatCannotBeUsedIsRefusedWith400(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	cases := []struct {
		name  string
		body  any
		query string
		words string
	}{
		{"both kinds of period", map[string]any{"dateFrom": "2026-10-01", "updateFrom": "2026-10-01"}, "", `Periods "orderDate" and "orderUpdate" can't be specified simultaneously!`},
		{"a date that is not one", map[string]any{"dateFrom": "soon"}, "", ""},
		{"a status that is not one", map[string]any{"statuses": []string{"NOPE"}}, "", "statuses holds NOPE, which is not a status"},
		{"an empty list of numbers", map[string]any{"orders": []int64{}}, "", "orders holds at least one order"},
		{"a filter the fake does not keep", map[string]any{"hasCis": true}, "", "the fake keeps no marking codes of an order: leave hasCis out"},
		{"a page of 201", map[string]any{}, "limit=201", ""},
		{"a page token the fake did not give", map[string]any{}, "pageToken=nope", "pageToken is not one this method gave"},
	}

	for _, tc := range cases {
		path := pathStats
		if tc.query != "" {
			path += "?" + tc.query
		}

		got := r.call(http.MethodPost, path, tc.body)
		if got.status != http.StatusBadRequest {
			t.Errorf("%s: answered %d %s, want 400", tc.name, got.status, got.body)

			continue
		}

		if tc.words != "" {
			refused(t, got, http.StatusBadRequest, tc.words)
		}
	}
}

func TestTheStatsArePagedByTheTokenAndTheLimit(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	var ids []int64
	for range 5 {
		ids = append(ids, r.newOrder(nil))
	}

	first := r.stats(map[string]any{}, url.Values{"limit": {"2"}})
	sameIDs(t, "the first page", statsIDs(first), ids[:2])

	if first.Result.Paging == nil || first.Result.Paging.NextPageToken == "" {
		t.Fatalf("the first page has no token for the next")
	}

	second := r.stats(map[string]any{}, url.Values{"limit": {"2"}, "pageToken": {first.Result.Paging.NextPageToken}})
	sameIDs(t, "the second page", statsIDs(second), ids[2:4])

	last := r.stats(map[string]any{}, url.Values{"limit": {"2"}, "page_token": {second.Result.Paging.NextPageToken}})
	sameIDs(t, "the last page", statsIDs(last), ids[4:])
	same(t, "the last page has no token", last.Result.Paging == nil, true)

	same(t, "a page of the default size holds all five", len(r.stats(nil, nil).Result.Orders), 5)
}

func TestAWindowLongerThanTheSetLimitIsRefusedWithYandexMarketsErrorBody(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.newOrder(nil)
	r.control("sales/window", map[string]any{"max_days": 31}, nil)

	got := r.call(http.MethodPost, pathStats, map[string]any{"dateFrom": "2026-08-01", "dateTo": "2026-10-01"})
	refused(t, got, http.StatusBadRequest, "The period is longer than 31 days")

	same(t, "a window of 31 days", r.call(http.MethodPost, pathStats, map[string]any{"dateFrom": "2026-09-01", "dateTo": "2026-10-01"}).status, http.StatusOK)

	r.control("sales/window", map[string]any{"max_days": 0}, nil)
	same(t, "no limit again", r.call(http.MethodPost, pathStats, map[string]any{"dateFrom": "2026-01-01", "dateTo": "2026-10-01"}).status, http.StatusOK)

	r.controlRefused("sales/window", map[string]any{"max_days": -1})
}

func TestChangingTheFeesOfADeliveredOrderMovesItsChangeButNotTheMomentOfItsStatus(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	id := r.newOrder(nil)
	r.deliver(id, map[string]any{"prices": paid()["prices"], "fees": []map[string]any{{"type": "FEE", "actual": "150.25"}}})

	r.clock.Advance(48 * time.Hour)
	r.control("sales/fees", map[string]any{"order_id": id, "fees": []map[string]any{{"type": "FEE", "actual": "160.00"}, {"type": "SORTING", "actual": "12.5"}}}, nil)

	sameIDs(t, "not changed since the third", statsIDs(r.stats(map[string]any{"updateFrom": "2026-10-03"}, nil)), []int64{id})

	o := r.stats(map[string]any{}, nil).Result.Orders[0]
	same(t, "the status keeps its moment", o.StatusUpdateDate, "2026-10-01T12:00:00+03:00")

	if len(o.Commissions) != 2 || o.Commissions[0].Actual.String() != "160.00" || o.Commissions[1].Type != "SORTING" || o.Commissions[1].Actual.String() != "12.50" {
		t.Fatalf("the fees: %+v", o.Commissions)
	}
}

func TestAShopWithItsApiOffAndAShopThatIsNotTheKeysAreRefusedByTheStats(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.control("campaigns/api-off", map[string]any{"campaign_id": 5001, "off": true}, nil)

	refused(t, r.post(pathStats, map[string]any{}), http.StatusForbidden, wordsAPIDisOff)
	refused(t, r.call(http.MethodGet, pathReturns, nil), http.StatusForbidden, wordsAPIDisOff)

	same(t, "a shop that is not the key's", r.post("/v2/campaigns/9999/stats/orders", map[string]any{}).status, http.StatusNotFound)
	same(t, "the wrong HTTP method", r.call(http.MethodGet, pathStats, nil).status, http.StatusMethodNotAllowed)
}

func TestTheOrdersReadingGivesTheItemsPricesOfADeliveredOrderAndNoneToAnotherOrToAnItemWithoutPrices(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	plain := r.newOrder(nil)
	priced := r.newOrder(nil)
	r.deliver(priced, paid())

	for _, o := range r.listOrders(nil, nil).Orders {
		for _, it := range o.Items {
			if o.OrderId == plain && it.Prices != nil {
				t.Errorf("an order not delivered has the prices %+v", it.Prices)
			}

			if o.OrderId != priced {
				continue
			}

			p := it.Prices
			if p == nil || p.Payment == nil || p.Cashback == nil || p.Subsidy == nil || p.Payment.Value != 1500.5 || p.Cashback.Value != 100 ||
				p.Subsidy.Value != 49.5 || string(p.Payment.CurrencyId) != "RUR" {
				t.Errorf("the prices of the delivered order's item: %+v", p)
			}
		}
	}

	only := r.newOrder(nil)
	r.deliver(only, map[string]any{"prices": []map[string]any{{"offer_id": "ART-1", "buyer": "10"}}})

	for _, o := range r.listOrders(nil, nil).Orders {
		if o.OrderId != only {
			continue
		}

		if p := o.Items[0].Prices; p == nil || p.Payment == nil || p.Cashback != nil || p.Subsidy != nil {
			t.Errorf("a line paid by the buyer alone has the prices %+v, want the payment only", p)
		}
	}
}
