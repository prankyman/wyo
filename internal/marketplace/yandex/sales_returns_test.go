package yandex_test

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
	"github.com/prankyman/wyo/internal/marketplace"
)

func TestAReturnIsCountedOnlyOnceItsMoneyWentBackAndIsTheSameRecordAfterwards(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	conn := r.conn(t, key)
	order := r.sold(t, key)
	id := r.returnOf(t, key, order, map[string]any{"items": []map[string]any{{"offer_id": "SHIRT", "count": 1}}})
	number := fmt.Sprintf("return/%d", id)

	list, mark := r.salesOf(t, conn, "")
	back := forOrder(list, order)

	if len(back) != 2 || back[1].Number != number {
		t.Fatalf("the records of the order: %+v, want its sale and its return", back)
	}

	want := marketplace.Sale{
		Number: number, Kind: marketplace.SaleReturned, Order: order, Product: "SHIRT", Article: "SHIRT", Units: 1, At: back[1].At,
		Currency: "RUB", Status: "STARTED_BY_USER, CREATED", Waiting: true, Shown: []marketplace.Amount{{Kind: "amount", Kopecks: 75025}},
	}
	if !reflect.DeepEqual(back[1], want) {
		t.Fatalf("the return before its money went back:\n%+v\nwant\n%+v", back[1], want)
	}

	if !back[1].At.Equal(time.Date(2026, 11, 18, 12, 0, 0, 0, moscow)) {
		t.Errorf("the moment of the return %v, want the day it was made", back[1].At)
	}

	r.kit.Clock.Advance(time.Hour)
	r.moveReturn(t, key, id, nil)

	list, _ = r.salesOf(t, conn, mark)
	after := forOrder(list, order)

	if len(after) != 2 || after[1].Number != number || after[1].Waiting || after[1].Status != "REFUNDED, CREATED" ||
		!after[1].At.Equal(back[1].At) || after[1].Revenue != nil || after[1].Payout != nil {
		t.Fatalf("the return after: %+v, want the same record, no longer waiting, at the same moment and with no amount of its own", after)
	}
}

func TestEveryStatusThatSaysTheMoneyWentBackEndsTheWaitAndNoOtherDoes(t *testing.T) {
	t.Parallel()

	cases := map[string]bool{
		"STARTED_BY_USER": true, "REFUND_IN_PROGRESS": true, "FAILED": true, "CANCELLED": true, "REJECTED": true, "COMPLETE_WITHOUT_REFUND": true,
		"REFUNDED": false, "REFUNDED_WITH_BONUSES": false, "REFUNDED_BY_SHOP": false,
	}

	for status, waits := range cases {
		t.Run(status, func(t *testing.T) {
			t.Parallel()

			r := newRig(t)
			key := r.key(t)
			order := r.sold(t, key)
			r.moveReturn(t, key, r.returnOf(t, key, order, nil), map[string]any{"refund_status": status})

			back := forOrder(first(r.salesOf(t, r.conn(t, key), "")), order)[1]
			if back.Waiting != waits || back.Kind != marketplace.SaleReturned {
				t.Fatalf("the return in %s: %+v, want waiting = %v", status, back, waits)
			}
		})
	}
}

func first[T any, U any](a T, _ U) T { return a }

func TestARefusalBeforeReceiptIsListedAsOneAndWaitsForNothing(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	order := r.order(t, key, map[string]any{"items": []map[string]any{item("SHIRT", 2)}})
	id := r.returnOf(t, key, order, map[string]any{"type": "UNREDEEMED", "amount": "0"})

	list, _ := r.salesOf(t, r.conn(t, key), "")
	if len(list) != 1 {
		t.Fatalf("the records %+v, want the one refusal", list)
	}

	want := marketplace.Sale{
		Number: fmt.Sprintf("return/%d", id), Kind: marketplace.SaleRefused, Order: order, Product: "SHIRT", Article: "SHIRT", Units: 2, At: list[0].At,
		Currency: "RUB", Status: "CREATED", Shown: []marketplace.Amount{{Kind: "amount", Kopecks: 0}},
	}
	if !reflect.DeepEqual(list[0], want) {
		t.Fatalf("the refusal:\n%+v\nwant\n%+v", list[0], want)
	}
}

func TestAReturnOfSeveralItemsIsOneRecordForEachItemAndShowsItsAmountOnce(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	order := r.order(t, key, map[string]any{"items": []map[string]any{item("SHIRT", 2), item("SOCKS", 1)}})
	r.deliver(t, key, order, map[string]any{"prices": []map[string]any{{"offer_id": "SHIRT", "buyer": "100"}, {"offer_id": "SOCKS", "buyer": "50"}}})
	id := r.returnOf(t, key, order, map[string]any{"amount": "150"})

	list, _ := r.salesOf(t, r.conn(t, key), "")
	back := forOrder(list, order)[2:]

	if len(back) != 2 || back[0].Number != fmt.Sprintf("return/%d/SHIRT", id) || back[1].Number != fmt.Sprintf("return/%d/SOCKS", id) ||
		back[0].Units != 2 || back[1].Units != 1 || len(back[0].Shown) != 1 || back[0].Shown[0].Kopecks != 15000 || len(back[1].Shown) != 0 {
		t.Fatalf("the records of the return: %+v", back)
	}
}

func TestTheReturnsAreAskedByTheNewNamesOfTheDatesAndAnOrderOfAnotherTypeIsNotListed(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.salesOf(t, r.conn(t, key), "")

	calls := r.callsTo(t, key, "/v2/campaigns/5001/returns")
	if len(calls) != 1 || !strings.Contains(calls[0].Query, "fromDate=2026-11-17") || strings.Contains(calls[0].Query, "from_date") ||
		strings.Contains(calls[0].Query, "toDate") || !strings.Contains(calls[0].Query, "limit=100") {
		t.Fatalf("the request of the returns: %+v, want fromDate of the day of since, no old names and no end", calls)
	}

	conn, _ := cannedConn(
		cannedAnswer{suffix: "/stats/orders", status: 200, body: `{"status":"OK","result":{"orders":[]}}`},
		cannedAnswer{suffix: "/returns", status: 200, body: `{"status":"OK","result":{"returns":[{"id":1,"orderId":2,"returnType":"SOMETHING_NEW","items":[{"shopSku":"A","count":1}]}]}}`},
	)

	if page, err := r.adapter.Sales(t.Context(), conn, "", since()); err != nil || len(page.Sales) != 0 {
		t.Fatalf("Sales = %+v, %v; want a return of a type not known left out", page, err)
	}
}

func TestANotifiedReturnIsReadAtOnceByItsNumber(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	conn := r.conn(t, key)
	order := r.sold(t, key)
	id := r.returnOf(t, key, order, nil)
	r.moveReturn(t, key, id, nil)

	for _, kind := range []string{"ORDER_RETURN_CREATED", "ORDER_RETURN_STATUS_UPDATED"} {
		body := fmt.Sprintf(`{"notificationType":%q,"campaignId":5001,"orderId":%s,"returnId":%d,"returnType":"RETURN","items":[]}`, kind, order, id)

		n, err := r.adapter.ReadNotification([]byte(body))
		if err != nil || n.Kind != kind || n.Ping || len(n.Numbers) != 0 || len(n.Sales) != 1 {
			t.Fatalf("ReadNotification(%s) = %+v, %v", kind, n, err)
		}

		list, err := r.adapter.NamedSales(t.Context(), conn, append(n.Sales, n.Sales[0]))
		if err != nil || len(list) != 1 || list[0].Kind != marketplace.SaleReturned || list[0].Order != order || list[0].Waiting || list[0].Units != 2 {
			t.Fatalf("NamedSales = %+v, %v; want the return, once, read by getReturn", list, err)
		}
	}

	if calls := r.callsTo(t, key, fmt.Sprintf("/returns/%d", id)); len(calls) != 2 || r.callsTo(t, key, "/v2/campaigns/5001/returns") != nil {
		t.Fatalf("%d requests of the one return and some of the list, want 2 and none", len(calls))
	}

	if r.adapter.MaxNamedSales() != 20 {
		t.Errorf("MaxNamedSales = %d, want 20", r.adapter.MaxNamedSales())
	}
}

func TestANumberThatNamesNoReturnIsLeftOutAndAFailureIsNot(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	conn := r.conn(t, key)
	order := r.sold(t, key)
	id := r.returnOf(t, key, order, nil)

	named := fmt.Sprintf("5001/%s/%d", order, id)

	for _, number := range []string{"", "x", "5001/1", "5001/1/2/3", "5001/a/1", "0/1/1", "-5/1/1", "5001/" + order + "/99", "9999/1/1"} {
		list, err := r.adapter.NamedSales(t.Context(), conn, []string{number})
		if err != nil || len(list) != 0 {
			t.Errorf("NamedSales(%q) = %+v, %v; want nothing and no error", number, list, err)
		}
	}

	if list, err := r.adapter.NamedSales(t.Context(), conn, []string{"x", named}); err != nil || len(list) != 1 {
		t.Fatalf("NamedSales = %+v, %v; want the one return among numbers of none", list, err)
	}

	if err := r.ctl(key).QueueFault(t.Context(), fakekit.Fault{
		Kind: fakekit.FaultRefuse, PathSuffix: fmt.Sprintf("/returns/%d", id), Status: http.StatusForbidden,
		Body: `{"status":"ERROR","errors":[{"code":"FORBIDDEN","message":"Token does not have any of the scopes to access the API method"}]}`,
	}); err != nil {
		t.Fatalf("QueueFault: %v", err)
	}

	_, err := r.adapter.NamedSales(t.Context(), conn, []string{named})

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != "access_level_missing" {
		t.Fatalf("NamedSales of a return the key may not read = %v, want the refusal naming the level", err)
	}

	broken, _ := cannedConn(cannedAnswer{suffix: "/returns/3", status: 200, body: `{"status":"OK"}`})
	if _, err := r.adapter.NamedSales(t.Context(), broken, []string{"5001/2/3"}); !errors.As(err, &refusal) || refusal.Code != "answer_unreadable" {
		t.Fatalf("NamedSales of an answer without a return = %v, want the refusal that the answer cannot be read", err)
	}
}

func TestANotificationOfAReturnWithoutItsNumbersIsRefusedAndTheOtherKindsAreAsBefore(t *testing.T) {
	t.Parallel()

	r := newRig(t)

	for _, body := range []string{
		`{"notificationType":"ORDER_RETURN_CREATED","orderId":1,"returnId":2}`,
		`{"notificationType":"ORDER_RETURN_CREATED","campaignId":1,"returnId":2}`,
		`{"notificationType":"ORDER_RETURN_STATUS_UPDATED","campaignId":1,"orderId":2}`,
	} {
		if n, err := r.adapter.ReadNotification([]byte(body)); err == nil {
			t.Errorf("ReadNotification(%s) = %+v, want a refusal", body, n)
		}
	}

	n, err := r.adapter.ReadNotification([]byte(`{"notificationType":"ORDER_CREATED","campaignId":1,"orderId":7}`))
	if err != nil || len(n.Sales) != 0 || !reflect.DeepEqual(n.Numbers, []string{"7"}) {
		t.Fatalf("an order's notification = %+v, %v", n, err)
	}
}
