package yandex_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace/yandex/yandexapi"
)

// returnRecord is a return of getReturns as the tests read it: the amount stays the text Яндекс Маркет wrote.
type returnRecord struct {
	ID             int64  `json:"id"`
	OrderID        int64  `json:"orderId"`
	CreationDate   string `json:"creationDate"`
	UpdateDate     string `json:"updateDate"`
	RefundStatus   string `json:"refundStatus"`
	ShipmentStatus string `json:"shipmentStatus"`
	ReturnType     string `json:"returnType"`
	Amount         *struct {
		CurrencyID string      `json:"currencyId"`
		Value      json.Number `json:"value"`
	} `json:"amount"`
	Items []struct {
		ShopSku   string `json:"shopSku"`
		MarketSku int64  `json:"marketSku"`
		Count     int    `json:"count"`
	} `json:"items"`
}

type returnsAnswer struct {
	Status string `json:"status"`
	Result struct {
		Returns []returnRecord `json:"returns"`
		Paging  *struct {
			NextPageToken string `json:"nextPageToken"`
		} `json:"paging"`
	} `json:"result"`
}

// returns asks getReturns, demands 200, and reads the answer as text and into the type of the generated client.
func (r *rig) returns(query url.Values) returnsAnswer {
	r.t.Helper()

	path := pathReturns
	if len(query) > 0 {
		path += "?" + query.Encode()
	}

	got := r.call(http.MethodGet, path, nil)
	if got.status != http.StatusOK {
		r.t.Fatalf("getReturns answered %d %s", got.status, got.body)
	}

	var out returnsAnswer

	decode(r.t, got.body, &out)

	var shaped yandexapi.GetReturnsResponse

	decode(r.t, got.body, &shaped)
	same(r.t, "the shaped returns", len(shaped.Result.Returns), len(out.Result.Returns))

	return out
}

func returnIDs(a returnsAnswer) []int64 {
	out := make([]int64, len(a.Result.Returns))
	for i, x := range a.Result.Returns {
		out[i] = x.ID
	}

	return out
}

// makeReturn makes a return (or a refusal before receipt) of an order and gives its number.
func (r *rig) makeReturn(spec map[string]any) int64 {
	r.t.Helper()

	var out struct {
		ReturnID int64 `json:"return_id"`
	}

	r.control("returns/make", spec, &out)

	if out.ReturnID == 0 {
		r.t.Fatalf("the control call gave no return number")
	}

	return out.ReturnID
}

func TestAReturnOfADeliveredOrderIsListedWithItsAmountItsItemsAndItsStatuses(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.control("setup", map[string]any{"offers": []map[string]any{{"offer_id": "ART-1", "market_sku": 7788}}}, nil)

	order := r.newOrder(nil)
	r.deliver(order, paid())

	id := r.makeReturn(map[string]any{"order_id": order, "type": "RETURN", "amount": "750.25", "items": []map[string]any{{"offer_id": "ART-1", "count": 1}}})

	got := r.returns(nil)
	if len(got.Result.Returns) != 1 {
		t.Fatalf("%d returns, want 1: %+v", len(got.Result.Returns), got)
	}

	x := got.Result.Returns[0]
	same(t, "id", x.ID, id)
	same(t, "order", x.OrderID, order)
	same(t, "type", x.ReturnType, "RETURN")
	same(t, "refund status", x.RefundStatus, "STARTED_BY_USER")
	same(t, "shipment status", x.ShipmentStatus, "CREATED")
	same(t, "creation", x.CreationDate, "2026-10-01T12:00:00+03:00")
	same(t, "update", x.UpdateDate, "2026-10-01T12:00:00+03:00")

	if x.Amount == nil || x.Amount.CurrencyID != "RUR" || x.Amount.Value.String() != "750.25" {
		t.Fatalf("the amount: %+v, want 750.25 RUR", x.Amount)
	}

	if len(x.Items) != 1 || x.Items[0].ShopSku != "ART-1" || x.Items[0].Count != 1 || x.Items[0].MarketSku != 7788 {
		t.Fatalf("the items: %+v", x.Items)
	}
}

func TestARefusedBeforeReceiptOrderIsAnUnredeemedReturnWithoutARefundStatus(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	order := r.newOrder(nil)

	r.makeReturn(map[string]any{"order_id": order, "type": "UNREDEEMED", "amount": "0"})

	x := r.returns(nil).Result.Returns[0]
	same(t, "type", x.ReturnType, "UNREDEEMED")
	same(t, "no refund status", x.RefundStatus, "")
	same(t, "shipment status", x.ShipmentStatus, "CREATED")
	same(t, "the whole order is in it", x.Items[0].Count, 2)

	r.controlRefused("returns/status", map[string]any{"return_id": x.ID, "refund_status": "REFUNDED"})
}

func TestTheStatusOfAReturnCanBeMovedAndItsUpdateDateMoves(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	order := r.newOrder(nil)
	r.deliver(order, paid())
	id := r.makeReturn(map[string]any{"order_id": order, "type": "RETURN", "amount": "10"})

	r.clock.Advance(26 * time.Hour)
	r.control("returns/status", map[string]any{"return_id": id}, nil)

	x := r.returns(nil).Result.Returns[0]
	same(t, "the refund status is REFUNDED unless another is named", x.RefundStatus, "REFUNDED")
	same(t, "update", x.UpdateDate, "2026-10-02T14:00:00+03:00")
	same(t, "creation", x.CreationDate, "2026-10-01T12:00:00+03:00")

	r.control("returns/status", map[string]any{"return_id": id, "refund_status": "REFUNDED_BY_SHOP", "shipment_status": "RECEIVED"}, nil)

	x = r.returns(nil).Result.Returns[0]
	same(t, "refund status", x.RefundStatus, "REFUNDED_BY_SHOP")
	same(t, "shipment status", x.ShipmentStatus, "RECEIVED")
}

func TestTheReturnsAreFilteredByTypeStatusOrderAndTheDayOfTheirUpdate(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	one, two := r.newOrder(nil), r.newOrder(nil)
	r.deliver(one, paid())
	r.deliver(two, paid())

	back := r.makeReturn(map[string]any{"order_id": one, "type": "RETURN", "amount": "1"})
	r.clock.Advance(48 * time.Hour)
	refused := r.makeReturn(map[string]any{"order_id": two, "type": "UNREDEEMED", "amount": "0"})
	r.control("returns/status", map[string]any{"return_id": back}, nil)

	cases := []struct {
		name  string
		query url.Values
		want  []int64
	}{
		{"all", nil, []int64{back, refused}},
		{"by type", url.Values{"type": {"UNREDEEMED"}}, []int64{refused}},
		{"by refund status", url.Values{"statuses": {"REFUNDED"}}, []int64{back}},
		{"by two refund statuses", url.Values{"statuses": {"REFUNDED,STARTED_BY_USER"}}, []int64{back}},
		{"by shipment status", url.Values{"shipmentStatuses": {"CREATED"}}, []int64{back, refused}},
		{"by order", url.Values{"orderIds": {itoa(two)}}, []int64{refused}},
		{"updated from a day", url.Values{"fromDate": {"2026-10-03"}}, []int64{back, refused}},
		{"updated to a day, the day itself in", url.Values{"fromDate": {"2026-10-01"}, "toDate": {"2026-10-01"}}, nil},
		{"updated to the third", url.Values{"toDate": {"2026-10-03"}}, []int64{back, refused}},
	}

	for _, tc := range cases {
		sameIDs(t, tc.name, returnIDs(r.returns(tc.query)), tc.want)
	}
}

func TestARequestOfTheReturnsThatCannotBeUsedIsRefusedWith400(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	cases := []struct {
		name  string
		query string
		words string
	}{
		{"the old from_date, switched off", "from_date=2026-10-01", "from_date and to_date are switched off: use fromDate and toDate"},
		{"the old to_date, switched off", "to_date=2026-10-01", "from_date and to_date are switched off: use fromDate and toDate"},
		{"a date that is not one", "fromDate=soon", "fromDate is not a date written YYYY-MM-DD"},
		{"a type that is not one", "type=NOPE", "type is not RETURN or UNREDEEMED"},
		{"a refund status that is not one", "statuses=NOPE", "statuses holds NOPE, which is not a refund status"},
		{"a shipment status that is not one", "shipmentStatuses=NOPE", "shipmentStatuses holds NOPE, which is not a shipment status"},
		{"an order number that is not one", "orderIds=abc", "orderIds holds abc, which is not an order number"},
		{"a limit of zero", "limit=0", ""},
		{"a page token the fake did not give", "pageToken=nope", "pageToken is not one this method gave"},
	}

	for _, tc := range cases {
		got := r.call(http.MethodGet, pathReturns+"?"+tc.query, nil)
		if got.status != http.StatusBadRequest {
			t.Errorf("%s: answered %d %s, want 400", tc.name, got.status, got.body)

			continue
		}

		if tc.words != "" {
			refused(t, got, http.StatusBadRequest, tc.words)
		}
	}
}

func TestTheReturnsArePagedByHundredsAndALargerLimitIsCutTo100(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	order := r.newOrder(nil)
	r.deliver(order, paid())

	var ids []int64
	for range 120 {
		ids = append(ids, r.makeReturn(map[string]any{"order_id": order, "type": "RETURN", "amount": "1"}))
	}

	first := r.returns(url.Values{"limit": {"500"}})
	sameIDs(t, "the first page", returnIDs(first), ids[:100])

	last := r.returns(url.Values{"limit": {"500"}, "pageToken": {first.Result.Paging.NextPageToken}})
	sameIDs(t, "the last page", returnIDs(last), ids[100:])

	same(t, "the default page is 50", len(r.returns(nil).Result.Returns), 50)
}

func TestOneReturnIsGivenByItsNumberAndOnlyToTheOrderAndShopItBelongsTo(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	order, other := r.newOrder(nil), r.newOrder(nil)
	r.deliver(order, paid())

	id := r.makeReturn(map[string]any{"order_id": order, "type": "RETURN", "amount": "750.25"})

	got := r.call(http.MethodGet, pathReturn(order, id), nil)
	same(t, "status", got.status, http.StatusOK)

	var one struct {
		Status string       `json:"status"`
		Result returnRecord `json:"result"`
	}

	decode(t, got.body, &one)
	same(t, "the return", one.Result.ID, id)
	same(t, "the amount", one.Result.Amount.Value.String(), "750.25")

	var shaped yandexapi.GetReturnResponse

	decode(t, got.body, &shaped)
	same(t, "the shaped return", shaped.Result.Id, id)

	same(t, "another order's number", r.call(http.MethodGet, pathReturn(other, id), nil).status, http.StatusNotFound)
	same(t, "a number nobody has", r.call(http.MethodGet, pathReturn(order, id+1), nil).status, http.StatusNotFound)
	same(t, "a number that is not one", r.call(http.MethodGet, "/v2/campaigns/5001/orders/"+itoa(order)+"/returns/abc", nil).status, http.StatusNotFound)
	same(t, "a shop that is not the key's", r.call(http.MethodGet, "/v2/campaigns/9999/orders/1/returns/1", nil).status, http.StatusNotFound)
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func TestTheLimitOfOneReturnIs7000AnHour(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	order := r.newOrder(nil)
	r.deliver(order, paid())
	id := r.makeReturn(map[string]any{"order_id": order, "type": "RETURN", "amount": "1"})

	for i := 1; i <= 7000; i++ {
		got := r.call(http.MethodGet, pathReturn(order, id), nil)
		if got.status != http.StatusOK || got.header.Get(headerRemaining) != strconv.Itoa(7000-i) {
			t.Fatalf("call %d answered %d with %s %q, want 200 and %d", i, got.status, headerRemaining, got.header.Get(headerRemaining), 7000-i)
		}
	}

	got := r.call(http.MethodGet, pathReturn(order, id), nil)
	refused(t, got, 420, "Resource limit is exceeded")
	same(t, headerLimit, got.header.Get(headerLimit), "7000")
}
