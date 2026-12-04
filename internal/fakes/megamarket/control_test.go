package megamarket_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace/megamarket/mmapi/assortment"
)

func TestEveryControlCallRefusesAFieldItDoesNotKnow(t *testing.T) {
	t.Parallel()

	for _, path := range []string{"setup", "shipments", "shipments/status", "stock"} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()

			r := newReadyRig(t)
			r.controlRefused(path, map[string]any{"no_such_field": 1})
		})
	}
}

func TestEveryControlCallTakesOnlyAPost(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	for _, path := range []string{"setup", "shipments", "shipments/status", "stock"} {
		got := r.send(http.MethodGet, "/__control/"+path, map[string]string{"Authorization": r.token}, "")
		if got.status != http.StatusMethodNotAllowed {
			t.Errorf("GET /__control/%s answered %d, want 405", path, got.status)
		}
	}

	if got := r.send(http.MethodPost, "/__control/no-such-call", map[string]string{"Authorization": r.token}, `{}`); got.status != http.StatusNotFound {
		t.Errorf("an unknown control call answered %d, want 404", got.status)
	}
}

func TestASetupThatCannotBeUsedIsRefusedAndChangesNothing(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		in   map[string]any
	}{
		{name: "a card without an article", in: map[string]any{"cards": []map[string]any{{"goodsId": 1}}}},
		{name: "a card without a goods number", in: map[string]any{"cards": []map[string]any{{"offerId": "X-1"}}}},
		{name: "an article used twice", in: map[string]any{"cards": []map[string]any{{"offerId": "X-1", "goodsId": 1}, {"offerId": "X-1", "goodsId": 2}}}},
		{name: "a goods number used twice", in: map[string]any{"cards": []map[string]any{{"offerId": "X-1", "goodsId": 1}, {"offerId": "X-2", "goodsId": 1}}}},
		{name: "a goods number that is not a number", in: map[string]any{"cards": []map[string]any{{"offerId": "X-1", "goodsId": "abc"}}}},
		{name: "a shop without an id", in: map[string]any{"shops": []map[string]any{{"caption": "x"}}}},
		{name: "a shop used twice", in: map[string]any{"shops": []map[string]any{{"id": "S-1"}, {"id": "S-1"}}}},
		{name: "a negative limit of get", in: map[string]any{"getLimit": -1}},
		{name: "a negative depth of the search", in: map[string]any{"searchDepthDays": -1}},
		{name: "a refused location that is empty", in: map[string]any{"stockRefused": []any{""}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newReadyRig(t)
			r.controlRefused("setup", tc.in)

			// The cards and the shops of the ready rig are still there.
			articles, total, _ := r.cardPage(map[string]any{"limit": 10})
			same(t, "the cards", strings.Join(articles, ","), "A-1,B-2,C-3")
			same(t, "the total", total, 3)
			same(t, "the shops", len(r.findShops(map[string]any{"isActive": true})), 1)
		})
	}
}

func TestASetupReplacesOnlyThePartsItNames(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	number := r.shipment(nil)
	r.setStock("WH-NORTH", "A-1", 4, 4)

	r.control("setup", map[string]any{"cards": []map[string]any{{"offerId": "N-1", "goodsId": 800000000001, "name": "Новый", "brand": "Б", "barcodes": []string{}}}}, nil)

	articles, _, _ := r.cardPage(map[string]any{"limit": 10})
	same(t, "the cards are replaced", strings.Join(articles, ","), "N-1")

	var out assortment.GetListResponse

	r.answer(pathCards, map[string]any{"limit": 10}, &out)
	same(t, "the card's status is ACTIVE when setup left it out", (*out.Data.CardsInfo)[0].Status.Code, "ACTIVE")

	// The shops, the shipment and the stock were not named, so they stay.
	same(t, "the shops stay", len(r.findShops(map[string]any{"isActive": false})), 1)
	same(t, "the shipment stays", strings.Join(r.searchOK(map[string]any{}), ","), number)

	articles, _, _ = r.stockPage(map[string]any{"locationId": "WH-NORTH", "limit": 10})
	same(t, "the stock stays", strings.Join(articles, ","), "A-1")
}

func TestAResetEmptiesTheStateAndTheTokenIsUnknownAgain(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.shipment(nil)

	if err := r.ctl.Reset(t.Context()); err != nil {
		t.Fatalf("reset: %v", err)
	}

	refused(t, r.post(pathCards, map[string]any{"limit": 10}), http.StatusUnauthorized, bodyUnauthorized)

	// After a new setup nothing of the old state is left, and the numbering starts again.
	r.control("setup", map[string]any{}, nil)
	same(t, "the shipments after a reset", len(r.searchOK(map[string]any{})), 0)
	same(t, "the first number after a reset", r.shipment(nil), "1000000001")
}

func TestAShipmentThatCannotBeUsedIsRefusedAndMakesNothing(t *testing.T) {
	t.Parallel()

	good := map[string]any{
		"serviceScheme": "DELIVERY_BY_MERCHANT",
		"location":      map[string]any{"locationId": 101, "externalId": "WH-NORTH"},
		"items":         []map[string]any{{"offerId": "A-1", "goodsId": 1, "name": "x", "price": 1}},
	}

	with := func(name string, value any) map[string]any {
		made := map[string]any{}
		for key, v := range good {
			made[key] = v
		}

		made[name] = value

		return made
	}

	cases := []struct {
		name string
		in   map[string]any
	}{
		{name: "no scheme", in: with("serviceScheme", "")},
		{name: "a scheme that does not exist", in: with("serviceScheme", "DELIVERY_BY_DRONE")},
		{name: "an operator that is not known", in: with("deliveryOperator", "POST")},
		{name: "a status that does not exist", in: with("status", "LOST")},
		{name: "a date that is not RFC 3339", in: with("creationDate", "yesterday")},
		{name: "a time limit that is not RFC 3339", in: with("confirmedTimeLimit", "soon")},
		{name: "no location", in: with("location", map[string]any{})},
		{name: "no lots", in: with("items", []map[string]any{})},
		{name: "a lot without an article", in: with("items", []map[string]any{{"goodsId": 1}})},
		{name: "a negative delivery price", in: with("deliveryPrice", -1)},
		{name: "a negative price", in: with("items", []map[string]any{{"offerId": "A-1", "price": -5}})},
		{name: "a negative final price", in: with("items", []map[string]any{{"offerId": "A-1", "price": 5, "finalPrice": -1}})},
		{name: "a status date of a lot that is not RFC 3339", in: with("items", []map[string]any{{"offerId": "A-1", "price": 5, "statusDate": "soon"}})},
		{name: "a negative amount of the loyalty", in: with("items", []map[string]any{
			{"offerId": "A-1", "price": 5, "discounts": []map[string]any{{"discountDescription": "x", "discountAmount": -1}}},
		})},
		{name: "a negative amount of the seller's discount", in: with("items", []map[string]any{
			{"offerId": "A-1", "price": 5, "priceAdjustments": []map[string]any{{"priceAdjustmentDescription": "x", "priceAdjustmentAmount": -1}}},
		})},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newReadyRig(t)
			r.controlRefused("shipments", tc.in)
			same(t, "the shipments after a refusal", len(r.searchOK(map[string]any{})), 0)
		})
	}
}

func TestEveryShipmentIsNumberedByTheFakeAndItsDefaultsAreTheDocumentedOnes(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	first, second := r.shipment(nil), r.shipment(nil)
	same(t, "the first number", first, "1000000001")
	same(t, "the second number", second, "1000000002")

	// Status NEW and the moment of the clock when they are left out.
	r.clock.Advance(90 * time.Minute)

	s := r.shipments(first).Data.Shipments[0]
	same(t, "the default status", s.Status, "NEW")
	same(t, "the default creation date is the clock's moment of the call", s.CreationDate, "2026-10-01T12:00:00+03:00")
}

func TestAShipmentStatusChangesTheShipmentOrOneLotAndMovesItsDate(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	number := r.shipment(map[string]any{
		"items": []map[string]any{
			{"offerId": "A-1", "goodsId": 600000000001, "name": "Чайник", "price": 1500},
			{"offerId": "A-1", "goodsId": 600000000001, "name": "Чайник", "price": 1500},
		},
		"deliveryPrice": 300,
	})

	r.clock.Advance(3 * time.Hour)

	// A lot's own status: the shipment keeps its status and its date.
	r.control("shipments/status", map[string]any{"shipmentId": number, "itemIndex": "2", "status": "CUSTOMER_CANCELED"}, nil)

	s := r.shipments(number).Data.Shipments[0]
	same(t, "the shipment's status", s.Status, "NEW")
	same(t, "the shipment's date", s.StatusDate, "2026-10-01T12:00:00+03:00")
	same(t, "lot 1", s.Items[0].Status, "NEW")
	same(t, "lot 2", s.Items[1].Status, "CUSTOMER_CANCELED")
	same(t, "the delivery lot", s.Items[2].Status, "NEW")

	// The shipment's status moves its date to now.
	r.control("shipments/status", map[string]any{"shipmentId": number, "status": "CONFIRMED"}, nil)

	s = r.shipments(number).Data.Shipments[0]
	same(t, "the shipment's new status", s.Status, "CONFIRMED")
	same(t, "the shipment's new date", s.StatusDate, "2026-10-01T15:00:01+03:00")
	same(t, "a lot is left as it was", s.Items[1].Status, "CUSTOMER_CANCELED")

	same(t, "the search sees the new status", strings.Join(r.searchOK(map[string]any{"statuses": []string{"CONFIRMED"}}), ","), number)
}

func TestAShipmentStatusThatCannotBeUsedIsRefused(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	number := r.shipment(nil)

	cases := map[string]map[string]any{
		"a shipment nobody made":    {"shipmentId": "9999999999", "status": "CONFIRMED"},
		"no shipment":               {"status": "CONFIRMED"},
		"a status that is not one":  {"shipmentId": number, "status": "LOST"},
		"no status":                 {"shipmentId": number},
		"a lot that does not exist": {"shipmentId": number, "itemIndex": "9", "status": "CUSTOMER_CANCELED"},
	}

	for name, in := range cases {
		if err := r.ctl.Do(t.Context(), http.MethodPost, "/__control/shipments/status", in, nil); err == nil || !strings.Contains(err.Error(), "answered 400") {
			t.Errorf("%s: %v, want 400", name, err)
		}
	}
}

func TestAStockThatCannotBeUsedIsRefused(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	cases := map[string]map[string]any{
		"no location":       {"offerId": "A-1", "remainQuantity": 1, "sourceQuantity": 1},
		"no article":        {"locationId": "WH-NORTH", "remainQuantity": 1, "sourceQuantity": 1},
		"a negative number": {"locationId": "WH-NORTH", "offerId": "A-1", "remainQuantity": -1, "sourceQuantity": 1},
	}

	for name, in := range cases {
		if err := r.ctl.Do(t.Context(), http.MethodPost, "/__control/stock", in, nil); err == nil || !strings.Contains(err.Error(), "answered 400") {
			t.Errorf("%s: %v, want 400", name, err)
		}
	}
}

func TestASetStockReplacesTheNumbersOfTheSameProductAtTheSameLocation(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.setStock("WH-NORTH", "A-1", 9, 10)
	r.setStock("WH-NORTH", "A-1", 3, 10)

	_, _, out := r.stockPage(map[string]any{"locationId": "WH-NORTH", "limit": 10})
	same(t, "the rows", len(out.Data.Items), 1)
	same(t, "the new remainQuantity", out.Data.Items[0].RemainQuantity, 3)
}
