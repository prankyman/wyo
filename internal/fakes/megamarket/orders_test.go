package megamarket_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace/megamarket/mmapi/orders"
)

// searchAnswer is the answer of order/search: the DBS file's schema orderSearchResponse and the field meta, which the schema leaves
// out and the other methods of the same file carry (the fake writes it as an empty object).
type searchAnswer struct {
	orders.OrderSearchResponse

	Meta struct{} `json:"meta"`
}

// searchOK searches the shipments and returns their numbers.
func (r *rig) searchOK(data map[string]any) []string {
	r.t.Helper()

	var out searchAnswer

	got := r.answer(pathSearch, map[string]any{"data": data}, &out)
	sameShape(r.t, got.body, &out)
	same(r.t, "success", out.Success, 1)

	return out.Data.Shipments
}

// shipments reads the shipments by their numbers.
func (r *rig) shipments(numbers ...string) orders.OrderGetResponse {
	r.t.Helper()

	var out orders.OrderGetResponse

	got := r.answer(pathGet, map[string]any{"data": map[string]any{"shipments": numbers}}, &out)
	sameShape(r.t, got.body, &out)

	return out
}

func TestSearchAnswersTheNumbersSortedByCreationDateThenByNumber(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	late := r.shipment(map[string]any{"creationDate": "2026-10-01T11:00:00+03:00"})
	first := r.shipment(map[string]any{"creationDate": "2026-10-01T10:00:00+03:00"})
	second := r.shipment(map[string]any{"creationDate": "2026-10-01T10:00:00+03:00"})

	same(t, "the first number", late, "1000000001")
	same(t, "the second number", first, "1000000002")
	same(t, "the third number", second, "1000000003")

	got := r.post(pathSearch, map[string]any{"data": map[string]any{}})
	refused(t, got, http.StatusOK, `{"success":1,"meta":{},"data":{"shipments":["1000000002","1000000003","1000000001"]}}`)
}

func TestSearchOfNothingAnswersAnEmptyList(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	refused(t, r.post(pathSearch, map[string]any{"data": map[string]any{}}), http.StatusOK, `{"success":1,"meta":{},"data":{"shipments":[]}}`)
}

func TestSearchFiltersByTheDateOfCreationAndReadsADateWithoutAnOffsetAsUTC(t *testing.T) {
	t.Parallel()

	// The shipment is made at 10:00 in Moscow, which is 07:00 UTC.
	cases := []struct {
		name string
		data map[string]any
		want int
	}{
		{name: "from its own moment", data: map[string]any{"dateFrom": "2026-10-01T10:00:00+03:00"}, want: 1},
		{name: "from a second after it", data: map[string]any{"dateFrom": "2026-10-01T07:00:01Z"}, want: 0},
		{name: "to its own moment", data: map[string]any{"dateTo": "2026-10-01T07:00:00Z"}, want: 1},
		{name: "to a second before it", data: map[string]any{"dateTo": "2026-10-01T09:59:59+03:00"}, want: 0},
		{name: "from 10:00 without an offset, which is 10:00 UTC and later than the shipment", data: map[string]any{"dateFrom": "2026-10-01T10:00:00"}, want: 0},
		{name: "to 07:00 without an offset, which is 07:00 UTC and the shipment's moment", data: map[string]any{"dateTo": "2026-10-01T07:00:00"}, want: 1},
		{name: "to 06:59:59 without an offset", data: map[string]any{"dateTo": "2026-10-01T06:59:59"}, want: 0},
		{name: "from a day without a time, which is midnight UTC", data: map[string]any{"dateFrom": "2026-10-01"}, want: 1},
		{name: "from the next day", data: map[string]any{"dateFrom": "2026-10-02"}, want: 0},
		{name: "a range around it", data: map[string]any{"dateFrom": "2026-10-01T00:00:00Z", "dateTo": "2026-10-01T23:59:59Z"}, want: 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newReadyRig(t)
			r.shipment(map[string]any{"creationDate": "2026-10-01T10:00:00+03:00"})

			same(t, "the shipments found", len(r.searchOK(tc.data)), tc.want)
		})
	}
}

func TestSearchRefusesADateItCannotRead(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	for _, field := range []string{"dateFrom", "dateTo"} {
		got := r.post(pathSearch, map[string]any{"data": map[string]any{field: "yesterday"}})
		if got.status != http.StatusBadRequest || !strings.Contains(got.body, `"code":"badRequest"`) || !strings.Contains(got.body, field) {
			t.Errorf("%s: answered %d %s, want 400 badRequest naming the field", field, got.status, got.body)
		}
	}
}

func TestSearchFiltersByTheStatusesOfTheShipment(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	one := r.shipment(nil)
	two := r.shipment(map[string]any{"status": "CONFIRMED"})
	three := r.shipment(map[string]any{"status": "SHIPPED"})

	same(t, "the default status", strings.Join(r.searchOK(map[string]any{"statuses": []string{"NEW"}}), ","), one)
	same(t, "two statuses", strings.Join(r.searchOK(map[string]any{"statuses": []string{"CONFIRMED", "SHIPPED"}}), ","), two+","+three)
	same(t, "a status nobody has", len(r.searchOK(map[string]any{"statuses": []string{"DELIVERED"}})), 0)
	same(t, "no filter", len(r.searchOK(map[string]any{})), 3)
}

func TestSearchPagesByCountAndOffsetAndHoldsTheCountToOneHundred(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	var numbers []string

	for range 5 {
		numbers = append(numbers, r.shipment(nil))
	}

	cases := []struct {
		name string
		data map[string]any
		want []string
	}{
		{name: "the first two", data: map[string]any{"count": 2, "offset": 0}, want: numbers[0:2]},
		{name: "the next two", data: map[string]any{"count": 2, "offset": 2}, want: numbers[2:4]},
		{name: "the last one", data: map[string]any{"count": 2, "offset": 4}, want: numbers[4:5]},
		{name: "past the end", data: map[string]any{"count": 2, "offset": 9}, want: nil},
		{name: "no count: the default of 100 holds all five", data: map[string]any{}, want: numbers},
		{name: "a count of exactly 100", data: map[string]any{"count": 100}, want: numbers},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := r.searchOK(tc.data); !slices.Equal(got, tc.want) {
				t.Fatalf("found %v, want %v", got, tc.want)
			}
		})
	}

	for name, data := range map[string]map[string]any{
		"a count above 100": {"count": 101},
		"a negative count":  {"count": -1},
		"a negative offset": {"offset": -1},
	} {
		got := r.post(pathSearch, map[string]any{"data": data})
		if got.status != http.StatusBadRequest || !strings.Contains(got.body, `"code":"badRequest"`) {
			t.Errorf("%s: answered %d %s, want 400 badRequest", name, got.status, got.body)
		}
	}
}

func TestSearchReadsTheSchemesOfTheRequestAndDoesNotFilterByThem(t *testing.T) {
	t.Parallel()

	// The documents do not say which shipment each scheme takes (the research's gap J5), so the fake takes every shipment
	// whatever schemes were named; the call log keeps the request (access_test.go).
	r := newReadyRig(t)
	dbs := r.shipment(nil)
	cc := r.shipment(map[string]any{"serviceScheme": "COLLECT_BY_CUSTOMER"})
	cdek := r.shipment(map[string]any{"deliveryOperator": "CDEK"})

	got := r.searchOK(map[string]any{"processSchemes": []map[string]any{{"scheme": "FBO"}}})
	same(t, "every shipment is found", strings.Join(got, ","), strings.Join([]string{dbs, cc, cdek}, ","))
}

func TestGetAnswersADeliveryShipmentInTheShapeOfTheDescriptionFile(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	number := r.shipment(map[string]any{
		"deliveryOperator":   "CDEK",
		"creationDate":       "2026-10-01T07:00:00Z",
		"confirmedTimeLimit": "2026-10-01T15:00:00+03:00",
		"packingTimeLimit":   "2026-10-02T12:00:00+03:00",
		"shippingTimeLimit":  "2026-10-03T12:00:00+03:00",
		"deliveryDate":       "2026-10-05T00:00:00+03:00",
		"deliveryDateFrom":   "2026-10-05T10:00:00+03:00",
		"deliveryDateTo":     "2026-10-05T14:00:00+03:00",
		"items": []map[string]any{
			{"offerId": "A-1", "goodsId": 600000000001, "name": "Чайник", "price": 1500, "isDigitalMarkRequired": true},
			{"offerId": "A-1", "goodsId": 600000000001, "name": "Чайник", "price": 1500, "status": "MERCHANT_CANCELED"},
		},
		"deliveryPrice": 300,
	})

	out := r.shipments(number, "9999999999")
	same(t, "the success mark", out.Success, 1)
	same(t, "the shipments answered, the unknown number left out", len(out.Data.Shipments), 1)

	s := out.Data.Shipments[0]
	same(t, "shipmentId", s.ShipmentId, number)
	same(t, "status", s.Status, "NEW")
	same(t, "statusDate", s.StatusDate, "2026-10-01T12:00:00+03:00")
	same(t, "creationDate, written in Moscow's offset", s.CreationDate, "2026-10-01T10:00:00+03:00")
	same(t, "confirmedTimeLimit", s.ConfirmedTimeLimit, "2026-10-01T15:00:00+03:00")
	same(t, "packingTimeLimit", s.PackingTimeLimit, "2026-10-02T12:00:00+03:00")
	same(t, "shippingTimeLimit", s.ShippingTimeLimit, "2026-10-03T12:00:00+03:00")
	same(t, "deliveryDate", s.DeliveryDate, "2026-10-05T00:00:00+03:00")
	same(t, "deliveryDateFrom", s.DeliveryDateFrom, "2026-10-05T10:00:00+03:00")
	same(t, "deliveryDateTo", s.DeliveryDateTo, "2026-10-05T14:00:00+03:00")
	same(t, "reserveExpirationDate, not given", s.ReserveExpirationDate, "")
	same(t, "serviceScheme", s.ServiceScheme, "DELIVERY_BY_MERCHANT")
	same(t, "deliveryMethodId of a delivery", s.DeliveryMethodId, "")
	same(t, "deliveryOperator", s.DeliveryOperator, "CDEK")
	same(t, "fulfillmentMethod", s.FulfillmentMethod, "FULFILLMENT_BY_MERCHANT")
	same(t, "shippingPoint", s.ShippingPoint, "WH-NORTH")
	same(t, "shippingPointInfo.name", s.ShippingPointInfo.Name, "Склад Север")
	same(t, "shippingPointInfo.locationId", s.ShippingPointInfo.LocationId, 101)
	same(t, "shippingPointInfo.address", s.ShippingPointInfo.Address, "г. Москва, Складская ул., 5")
	same(t, "shippingPointInfo.externalId", s.ShippingPointInfo.ExternalId, "WH-NORTH")

	same(t, "the lots: two goods and the delivery", len(s.Items), 3)

	same(t, "lot 1 index", s.Items[0].ItemIndex, "1")
	same(t, "lot 1 status", s.Items[0].Status, "NEW")
	same(t, "lot 1 price", s.Items[0].Price, 1500)
	same(t, "lot 1 finalPrice", s.Items[0].FinalPrice, 1500)
	same(t, "lot 1 quantity", s.Items[0].Quantity, 1)
	same(t, "lot 1 offerId", s.Items[0].OfferId, "A-1")
	same(t, "lot 1 goodsId", s.Items[0].GoodsId, "600000000001")
	same(t, "lot 1 name", s.Items[0].GoodsData.Name, "Чайник")
	same(t, "lot 1 isDelivery", s.Items[0].GoodsData.IsDelivery, false)
	same(t, "lot 1 isDigitalMarkRequired", s.Items[0].GoodsData.IsDigitalMarkRequired, true)

	same(t, "lot 2 index", s.Items[1].ItemIndex, "2")
	same(t, "lot 2 own status", s.Items[1].Status, "MERCHANT_CANCELED")
	same(t, "lot 2 isDigitalMarkRequired", s.Items[1].GoodsData.IsDigitalMarkRequired, false)

	same(t, "the delivery lot index", s.Items[2].ItemIndex, "3")
	same(t, "the delivery lot name", s.Items[2].GoodsData.Name, "Доставка")
	same(t, "the delivery lot isDelivery", s.Items[2].GoodsData.IsDelivery, true)
	same(t, "the delivery lot price", s.Items[2].Price, 300)
	same(t, "the delivery lot offerId", s.Items[2].OfferId, "")
}

func TestGetAnswersAClickAndCollectShipmentWithItsShopAndReserve(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	number := r.shipment(map[string]any{
		"serviceScheme":         "COLLECT_BY_CUSTOMER",
		"location":              map[string]any{"locationId": 202, "name": "Магазин на Тверской", "address": "г. Москва, Тверская ул., 1", "externalId": "STORE-1"},
		"reserveExpirationDate": "2026-10-04T20:00:00+03:00",
	})

	s := r.shipments(number).Data.Shipments[0]
	same(t, "serviceScheme", s.ServiceScheme, "COLLECT_BY_CUSTOMER")
	same(t, "deliveryMethodId", s.DeliveryMethodId, "CLICK_COLLECT")
	same(t, "deliveryOperator", s.DeliveryOperator, "")
	same(t, "reserveExpirationDate", s.ReserveExpirationDate, "2026-10-04T20:00:00+03:00")
	same(t, "shippingPoint", s.ShippingPoint, "STORE-1")
	same(t, "shippingPointInfo.locationId", s.ShippingPointInfo.LocationId, 202)
	same(t, "the lots: one, and no delivery lot", len(s.Items), 1)
}

func TestGetAnswersAShipmentOfTheSchemeThatTheWyoServerDropsToo(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	number := r.shipment(map[string]any{"serviceScheme": "DELIVERY_BY_GOODS"})

	s := r.shipments(number).Data.Shipments[0]
	same(t, "serviceScheme", s.ServiceScheme, "DELIVERY_BY_GOODS")
	same(t, "fulfillmentMethod", s.FulfillmentMethod, "FULFILLMENT_BY_GOODS")
}

func TestGetRefusesARequestWithoutShipmentsAndATooLongOneWhenSetupSetALimit(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	one, two, three := r.shipment(nil), r.shipment(nil), r.shipment(nil)

	// Without a limit of setup, any number of shipments is answered.
	same(t, "no limit", len(r.shipments(one, two, three).Data.Shipments), 3)

	got := r.post(pathGet, map[string]any{"data": map[string]any{}})
	if got.status != http.StatusBadRequest || !strings.Contains(got.body, `"code":"badRequest"`) {
		t.Errorf("a request without shipments answered %d %s, want 400 badRequest", got.status, got.body)
	}

	// The largest number of shipments is not documented (the research's gap J6): setup chooses it.
	r.control("setup", map[string]any{"getLimit": 2}, nil)

	same(t, "two are within the limit", len(r.shipments(one, two).Data.Shipments), 2)

	got = r.post(pathGet, map[string]any{"data": map[string]any{"shipments": []string{one, two, three}}})

	var refusal struct {
		Errors []struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"errors"`
	}

	if got.status != http.StatusBadRequest {
		t.Fatalf("three shipments with a limit of two answered %d %s, want 400", got.status, got.body)
	}

	if err := json.Unmarshal([]byte(got.body), &refusal); err != nil || len(refusal.Errors) != 1 || refusal.Errors[0].Code != "badRequest" || refusal.Errors[0].Message == "" {
		t.Fatalf("the refusal %s is not {errors: [{code: badRequest, message}]}: %v", got.body, err)
	}

	if !strings.Contains(refusal.Errors[0].Message, "2") {
		t.Errorf("the refusal does not name the limit: %s", refusal.Errors[0].Message)
	}
}

func TestGetAnswersThePriceTheFinalPriceTheLoyaltyAndTheSellersDiscountsOfEachLot(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	number := r.shipment(map[string]any{
		"status": "DELIVERED",
		"items": []map[string]any{
			{
				"offerId": "A-1", "goodsId": 600000000001, "name": "Чайник", "price": 1500, "finalPrice": 1380,
				"statusDate": "2026-09-30T09:30:00+03:00",
				"discounts": []map[string]any{
					{"discountType": "SPASIBO", "discountDescription": "Оплата баллами Спасибо", "discountAmount": 100},
					{"discountType": "PROMO", "discountDescription": "Скидка Мегамаркета", "discountAmount": 20},
				},
				"priceAdjustments": []map[string]any{
					{"priceAdjustmentType": "SELLER_PROMO", "priceAdjustmentDescription": "Скидка продавца", "priceAdjustmentAmount": 50},
				},
			},
			{"offerId": "A-1", "goodsId": 600000000001, "name": "Чайник", "price": 1500},
		},
		"deliveryPrice": 300,
	})

	items := r.shipments(number).Data.Shipments[0].Items

	same(t, "lot 1 price", items[0].Price, 1500)
	same(t, "lot 1 finalPrice", items[0].FinalPrice, 1380)
	same(t, "lot 1 statusDate", items[0].StatusDate, "2026-09-30T09:30:00+03:00")
	same(t, "lot 1 discounts", asJSON(t, items[0].Discounts),
		`[{"discountAmount":100,"discountDescription":"Оплата баллами Спасибо","discountType":"SPASIBO"},`+
			`{"discountAmount":20,"discountDescription":"Скидка Мегамаркета","discountType":"PROMO"}]`)
	same(t, "lot 1 priceAdjustments", asJSON(t, items[0].PriceAdjustments),
		`[{"priceAdjustmentAmount":50,"priceAdjustmentDescription":"Скидка продавца","priceAdjustmentType":"SELLER_PROMO"}]`)

	same(t, "lot 2 finalPrice is its price when nothing was given", items[1].FinalPrice, 1500)
	same(t, "lot 2 statusDate is the moment the shipment was made", items[1].StatusDate, "2026-10-01T12:00:00+03:00")
	same(t, "lot 2 discounts", asJSON(t, items[1].Discounts), `[]`)
	same(t, "lot 2 priceAdjustments", asJSON(t, items[1].PriceAdjustments), `[]`)

	same(t, "the delivery lot finalPrice", items[2].FinalPrice, 300)
	same(t, "the delivery lot discounts", asJSON(t, items[2].Discounts), `[]`)
}

func TestSearchRefusesAWindowThatReachesFurtherBackThanSetupAllowsAndOnlyThen(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	number := r.shipment(nil)
	ago := func(days int) string { return midday.AddDate(0, 0, -days).Format(time.RFC3339) }

	// Nothing is refused until setup gives a depth.
	same(t, "a window of a year, no depth set", strings.Join(r.searchOK(map[string]any{"dateFrom": ago(365)}), ","), number)

	r.control("setup", map[string]any{"searchDepthDays": 60}, nil)

	same(t, "a window of 59 days", strings.Join(r.searchOK(map[string]any{"dateFrom": ago(59)}), ","), number)
	same(t, "no start at all", strings.Join(r.searchOK(map[string]any{}), ","), number)

	got := r.post(pathSearch, map[string]any{"data": map[string]any{"dateFrom": ago(61), "dateTo": ago(31)}})
	if got.status != http.StatusBadRequest || !strings.Contains(got.body, `"code":"badRequest"`) ||
		!strings.Contains(got.body, "dateFrom") || !strings.Contains(got.body, "60") {
		t.Fatalf("a window of 61 days answered %d %s, want 400 badRequest naming dateFrom and the 60 days", got.status, got.body)
	}

	r.control("setup", map[string]any{"searchDepthDays": 0}, nil)
	same(t, "a depth of 0 lifts the refusal", strings.Join(r.searchOK(map[string]any{"dateFrom": ago(365)}), ","), number)
}
