package yandex_test

import (
	"fmt"
	"testing"
	"time"
)

func TestEverySalesControlCallRefusesAFieldItDoesNotKnow(t *testing.T) {
	t.Parallel()

	for _, path := range []string{"sales/deliver", "sales/fees", "sales/window", "returns/make", "returns/status"} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()

			newReadyRig(t).controlRefused(path, map[string]any{"no_such_field": 1})
		})
	}
}

func TestADeliveryThatCannotBeUsedIsRefused(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	id := r.newOrder(nil)
	gone := r.newOrder(nil)
	r.control("orders/cancel", map[string]any{"order_id": gone, "substatus": "USER_CHANGED_MIND"}, nil)

	cases := map[string]map[string]any{
		"an order nobody has":              {"order_id": 999},
		"a cancelled order":                {"order_id": gone},
		"a line the order does not hold":   {"order_id": id, "prices": []map[string]any{{"offer_id": "NOPE", "buyer": "1"}}},
		"a line priced twice":              {"order_id": id, "prices": []map[string]any{{"offer_id": "ART-1", "buyer": "1"}, {"offer_id": "ART-1", "buyer": "2"}}},
		"a price that is not an amount":    {"order_id": id, "prices": []map[string]any{{"offer_id": "ART-1", "buyer": "12,5"}}},
		"a price with three places":        {"order_id": id, "prices": []map[string]any{{"offer_id": "ART-1", "cashback": "1.234"}}},
		"a line without its article":       {"order_id": id, "prices": []map[string]any{{"buyer": "1"}}},
		"a delivery that is not an amount": {"order_id": id, "delivery": "free"},
		"a fee of no known kind":           {"order_id": id, "fees": []map[string]any{{"type": "NOPE", "actual": "1"}}},
		"a fee that is not an amount":      {"order_id": id, "fees": []map[string]any{{"type": "FEE", "actual": "x"}}},
		"a delivered line the order lacks": {"order_id": id, "delivered": []map[string]any{{"offer_id": "NOPE", "count": 1}}},
		"more units delivered than made":   {"order_id": id, "delivered": []map[string]any{{"offer_id": "ART-1", "count": 3}}},
		"a line delivered twice":           {"order_id": id, "delivered": []map[string]any{{"offer_id": "ART-1", "count": 1}, {"offer_id": "ART-1", "count": 1}}},
		"no units delivered":               {"order_id": id, "delivered": []map[string]any{{"offer_id": "ART-1", "count": 0}}},
	}

	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			r.forTest(t).controlRefused("sales/deliver", body)
		})
	}
}

func TestTheFeesOfAnOrderThatWasNotDeliveredCannotBeChanged(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	id := r.newOrder(nil)

	r.controlRefused("sales/fees", map[string]any{"order_id": id, "fees": []map[string]any{{"type": "FEE", "actual": "1"}}})
	r.controlRefused("sales/fees", map[string]any{"order_id": 999})

	r.deliver(id, nil)
	r.controlRefused("sales/fees", map[string]any{"order_id": id, "fees": []map[string]any{{"type": "NOPE", "actual": "1"}}})
}

func TestAReturnThatCannotBeMadeIsRefused(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	open := r.newOrder(nil)
	done := r.newOrder(nil)
	r.deliver(done, paid())

	cases := map[string]map[string]any{
		"an order nobody has":                {"order_id": 999, "type": "RETURN", "amount": "1"},
		"no type":                            {"order_id": done, "amount": "1"},
		"a type that is not one":             {"order_id": done, "type": "NOPE", "amount": "1"},
		"no amount":                          {"order_id": done, "type": "RETURN"},
		"an amount that is not one":          {"order_id": done, "type": "RETURN", "amount": "one"},
		"a return of an order not delivered": {"order_id": open, "type": "RETURN", "amount": "1"},
		"a line the order does not hold":     {"order_id": done, "type": "RETURN", "amount": "1", "items": []map[string]any{{"offer_id": "NOPE", "count": 1}}},
		"more units than the order holds":    {"order_id": done, "type": "RETURN", "amount": "1", "items": []map[string]any{{"offer_id": "ART-1", "count": 3}}},
		"no unit of a line":                  {"order_id": done, "type": "RETURN", "amount": "1", "items": []map[string]any{{"offer_id": "ART-1", "count": 0}}},
		"the same line twice":                {"order_id": done, "type": "RETURN", "amount": "1", "items": []map[string]any{{"offer_id": "ART-1", "count": 1}, {"offer_id": "ART-1", "count": 1}}},
	}

	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			r.forTest(t).controlRefused("returns/make", body)
		})
	}
}

func TestTheStatusOfAReturnThatCannotBeMovedIsRefused(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	order := r.newOrder(nil)
	r.deliver(order, paid())
	id := r.makeReturn(map[string]any{"order_id": order, "type": "RETURN", "amount": "1"})

	r.controlRefused("returns/status", map[string]any{"return_id": 999})
	r.controlRefused("returns/status", map[string]any{"return_id": id, "refund_status": "NOPE"})
	r.controlRefused("returns/status", map[string]any{"return_id": id, "shipment_status": "NOPE"})
}

func TestDeliveringAnOrderAndMovingAReturnSendTheirNotificationsInYandexMarketsShape(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	rc := newReceiver(t)
	r.listen(rc)

	order := r.newOrder(map[string]any{"order_id": 880001})
	r.deliver(order, paid())

	type told struct {
		ReturnID      int64 `json:"return_id"`
		Notifications []struct {
			Type   string `json:"type"`
			Status int    `json:"status"`
		} `json:"notifications"`
	}

	var made, moved told

	r.control("returns/make", map[string]any{"order_id": order, "type": "RETURN", "amount": "10", "items": []map[string]any{{"offer_id": "ART-1", "count": 1}}}, &made)
	r.clock.Advance(time.Hour)
	r.control("returns/status", map[string]any{"return_id": made.ReturnID}, &moved)

	if len(made.Notifications) != 1 || made.Notifications[0].Type != "ORDER_RETURN_CREATED" || made.Notifications[0].Status != 200 ||
		len(moved.Notifications) != 1 || moved.Notifications[0].Type != "ORDER_RETURN_STATUS_UPDATED" || moved.Notifications[0].Status != 200 {
		t.Fatalf("the control calls say %+v and %+v", made.Notifications, moved.Notifications)
	}

	same(t, "the kinds sent", fmt.Sprint(rc.types()), "[PING ORDER_CREATED ORDER_STATUS_UPDATED ORDER_RETURN_CREATED ORDER_RETURN_STATUS_UPDATED]")

	created, updated := rc.all()[3].body, rc.all()[4].body
	same(t, "the shop", created["campaignId"], any(float64(5001)))
	same(t, "the order", created["orderId"], any(float64(order)))
	same(t, "the return", created["returnId"], any(float64(made.ReturnID)))
	same(t, "the type", created["returnType"], any("RETURN"))
	same(t, "the items", fmt.Sprint(created["items"]), "[map[count:1 offerId:ART-1]]")
	same(t, "the moment of creation", created["createdAt"], any("2026-10-01T09:00:00Z"))

	same(t, "the shop of the update", updated["campaignId"], any(float64(5001)))
	same(t, "the order of the update", updated["orderId"], any(float64(order)))
	same(t, "the return of the update", updated["returnId"], any(float64(made.ReturnID)))
	same(t, "the statuses", fmt.Sprint(updated["statuses"]), "map[refundStatus:REFUNDED]")
	same(t, "the moment of the update", updated["updatedAt"], any("2026-10-01T10:00:00Z"))

	if _, has := updated["returnType"]; has {
		t.Errorf("the update of a status carries no returnType: %v", updated)
	}
}
