package yandex_test

import (
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
	"github.com/prankyman/wyo/internal/marketplace"
)

func TestASaleIsOneRecordForEachRealItemAndNeverForTheDeliveryItem(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	number := r.order(t, key, map[string]any{"items": []map[string]any{item("SHIRT", 2), item("SOCKS", 1)}})

	r.deliver(t, key, number, map[string]any{
		"prices": []map[string]any{
			{"offer_id": "SHIRT", "buyer": "1500.50", "cashback": "100", "marketplace": "49.50"},
			{"offer_id": "SOCKS", "buyer": "500"},
		},
		"delivery": "199.00",
		"fees":     []map[string]any{{"type": "FEE", "actual": "100"}, {"type": "DELIVERY_TO_CUSTOMER", "actual": "60"}},
	})

	list, _ := r.salesOf(t, r.conn(t, key), "")
	if len(list) != 2 {
		t.Fatalf("%d records, want one for each of the two products and none for the delivery: %+v", len(list), list)
	}

	// The fees belong to the order, not to a line: the order's two fees are shared by what each line was paid (1650.00 and 500.00 of
	// 2150.00), the last line taking what is left, so the shares add up to the fees to the kopeck.
	want := []marketplace.Sale{
		{
			Number: number + "/SHIRT", Kind: marketplace.SaleSold, Order: number, Product: "SHIRT", Article: "SHIRT", Name: "Товар SHIRT",
			Units: 2, At: list[0].At, Revenue: kop(165000), Payout: kop(165000 - 7674 - 4604), PayoutWorkedOut: true, Currency: "RUB", Status: "DELIVERED",
			Charges: []marketplace.Amount{{Kind: "FEE", Kopecks: 7674, Group: marketplace.GroupCommission}, {Kind: "DELIVERY_TO_CUSTOMER", Kopecks: 4604, Group: marketplace.GroupDelivery}},
		},
		{
			Number: number + "/SOCKS", Kind: marketplace.SaleSold, Order: number, Product: "SOCKS", Article: "SOCKS", Name: "Товар SOCKS",
			Units: 1, At: list[1].At, Revenue: kop(50000), Payout: kop(50000 - 2326 - 1396), PayoutWorkedOut: true, Currency: "RUB", Status: "DELIVERED",
			Charges: []marketplace.Amount{{Kind: "FEE", Kopecks: 2326, Group: marketplace.GroupCommission}, {Kind: "DELIVERY_TO_CUSTOMER", Kopecks: 1396, Group: marketplace.GroupDelivery}},
		},
	}

	if !reflect.DeepEqual(list, want) {
		t.Fatalf("the records:\n%+v\nwant\n%+v", list, want)
	}

	if !list[0].At.Equal(time.Date(2026, 11, 18, 12, 0, 0, 0, moscow)) {
		t.Errorf("the moment of the sale %v, want the moment the order's status was set", list[0].At)
	}
}

func TestTheFeesOfAnOrderOfOneLineAreAllItsOwnAndACorrectionKeepsItsSign(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	number := r.sold(t, key, map[string]any{"fees": []map[string]any{{"type": "FEE", "actual": "150.25"}, {"type": "SHOP_SERVICE_PLACEMENT", "actual": "-20.10"}}})

	list, _ := r.salesOf(t, r.conn(t, key), "")
	if len(list) != 1 || list[0].Number != number+"/SHIRT" || list[0].Units != 2 || *list[0].Revenue != 165000 ||
		!reflect.DeepEqual(list[0].Charges, []marketplace.Amount{{Kind: "FEE", Kopecks: 15025, Group: marketplace.GroupCommission}, {Kind: "SHOP_SERVICE_PLACEMENT", Kopecks: -2010, Group: marketplace.GroupCommission}}) ||
		*list[0].Payout != 165000-15025+2010 || !list[0].PayoutWorkedOut || list[0].Test || list[0].Waiting {
		t.Fatalf("the sale: %+v", list)
	}
}

func TestAPartlyDeliveredOrderIsASaleOfTheUnitsThatCameAtTheirOwnPrice(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	number := r.order(t, key, map[string]any{"items": []map[string]any{item("SHIRT", 3)}})

	r.deliver(t, key, number, map[string]any{
		"prices":    []map[string]any{{"offer_id": "SHIRT", "buyer": "300"}},
		"delivered": []map[string]any{{"offer_id": "SHIRT", "count": 2}},
		"fees":      []map[string]any{{"type": "FEE", "actual": "30"}},
	})

	list, _ := r.salesOf(t, r.conn(t, key), "")
	if len(list) != 1 || list[0].Units != 2 || *list[0].Revenue != 20000 || *list[0].Payout != 17000 || list[0].Status != "PARTIALLY_DELIVERED" {
		t.Fatalf("the sale: %+v, want 2 units at 100.00 each less the fee of 30.00", list)
	}
}

func TestAnOrderThatWasNotDeliveredIsNoSale(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.order(t, key, map[string]any{})
	gone := r.order(t, key, map[string]any{})
	r.control(t, key, "/__control/orders/cancel", map[string]any{"order_id": orderID(t, gone), "substatus": "USER_CHANGED_MIND"})

	if list, _ := r.salesOf(t, r.conn(t, key), ""); len(list) != 0 {
		t.Fatalf("the records %+v, want none: an order that did not reach the buyer is no sale", list)
	}
}

func TestAnOrderDeliveredWithoutPricesKeepsItsRevenueAndPayoutEmptyButTellsItsFees(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	plain := r.order(t, key, map[string]any{})
	fees := r.order(t, key, map[string]any{})
	priced := r.order(t, key, map[string]any{})

	r.deliver(t, key, plain, nil)
	r.deliver(t, key, fees, map[string]any{"fees": []map[string]any{{"type": "FEE", "actual": "10"}}})
	r.deliver(t, key, priced, map[string]any{"prices": []map[string]any{{"offer_id": "SHIRT", "buyer": "100"}}})

	list, _ := r.salesOf(t, r.conn(t, key), "")
	if len(list) != 3 || list[0].Revenue != nil || list[0].Payout != nil || list[0].PayoutWorkedOut || len(list[0].Charges) != 0 ||
		list[1].Revenue != nil || list[1].Payout != nil || len(list[1].Charges) != 1 || list[1].Charges[0].Kopecks != 1000 ||
		*list[2].Revenue != 10000 || list[2].Payout != nil || list[2].PayoutWorkedOut || len(list[2].Charges) != 0 {
		t.Fatalf("the records: %+v; want no payout, never 0, where the revenue or the fees are not given, and the fee where it was given", list)
	}
}

func TestTheFeesOfAnOrderOfSeveralLinesAreNotSharedWhenAnyLineHasNoPrice(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	number := r.order(t, key, map[string]any{"items": []map[string]any{item("SHIRT", 1), item("SOCKS", 1)}})

	r.deliver(t, key, number, map[string]any{
		"prices": []map[string]any{{"offer_id": "SHIRT", "buyer": "100"}},
		"fees":   []map[string]any{{"type": "FEE", "actual": "10"}},
	})

	list, _ := r.salesOf(t, r.conn(t, key), "")
	if len(list) != 2 || list[0].Payout != nil || list[1].Payout != nil || len(list[0].Charges) != 0 || len(list[1].Charges) != 0 ||
		*list[0].Revenue != 10000 || list[1].Revenue != nil {
		t.Fatalf("the records: %+v; want the fees left unshared and no payout, as how a fee divides is not written", list)
	}
}

func TestATestOrdersSaleIsMarkedAsATest(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	test := r.order(t, key, map[string]any{"fake": true})
	r.deliver(t, key, test, shirts())

	list, _ := r.salesOf(t, r.conn(t, key), "")
	if len(list) != 1 || !list[0].Test || list[0].Order != test {
		t.Fatalf("the records: %+v, want the one record of the test order, marked", list)
	}
}

func TestEveryShopOfTheAccountIsReadAndAShopWhoseApiIsOffOrOfLaaSIsNot(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, func(s setup) {
		s["campaigns"] = []map[string]any{
			{"id": shopFBS, "name": "fbs.shop.test", "placement_type": "FBS"},
			{"id": shopFBY, "name": "fby.shop.test", "placement_type": "FBY"},
			{"id": 5004, "name": "off.shop.test", "placement_type": "FBS", "api_off": true},
			{"id": 5005, "name": "laas.shop.test", "placement_type": "LAAS"},
		}
	})

	one := r.order(t, key, map[string]any{"campaign_id": shopFBS})
	two := r.order(t, key, map[string]any{"campaign_id": shopFBY, "program_type": "FBY"})
	r.deliver(t, key, one, shirts())
	r.deliver(t, key, two, shirts())

	list, _ := r.salesOf(t, r.conn(t, key), "")
	if len(list) != 2 || list[0].Order != one || list[1].Order != two {
		t.Fatalf("the records: %+v, want the sales of both shops", list)
	}

	for _, path := range []string{"/v2/campaigns/5001/stats/orders", "/v2/campaigns/5003/stats/orders", "/v2/campaigns/5001/returns", "/v2/campaigns/5003/returns"} {
		if calls := r.callsTo(t, key, path); len(calls) != 1 {
			t.Errorf("%s was asked %d times, want once", path, len(calls))
		}
	}

	for _, path := range []string{"/v2/campaigns/5004/stats/orders", "/v2/campaigns/5005/stats/orders", "/v2/campaigns/5004/returns", "/v2/campaigns/5005/returns"} {
		if calls := r.callsTo(t, key, path); len(calls) != 0 {
			t.Errorf("%s was asked: a shop whose API is off or that is of LaaS is not read", path)
		}
	}
}

func TestEveryPageOfTheStatsIsReadAndTheNextReadingStartsFortyMinutesBeforeTheMarkAtItsDay(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)

	for range 201 {
		r.sold(t, key)
	}

	conn := r.conn(t, key)

	list, mark := r.salesOf(t, conn, "")
	if len(list) != 201 {
		t.Fatalf("%d records, want the 201 sales of two pages", len(list))
	}

	if calls := r.callsTo(t, key, "/v2/campaigns/5001/stats/orders"); len(calls) != 2 || !strings.Contains(calls[0].Body, `"updateFrom":"2026-11-17"`) ||
		strings.Contains(calls[0].Body, `"dateFrom"`) || strings.Contains(calls[1].Body, "updateTo") {
		t.Fatalf("the two requests of the stats: %+v, want updateFrom of the day of since and no end", calls)
	}

	if mark != "2026-11-18T09:00:00Z" {
		t.Fatalf("the mark %q, want the moment the reading began", mark)
	}

	// A reading made on the next day starts at the day of its mark less forty minutes, the day the first reading began.
	r.kit.Clock.Set(time.Date(2026, 11, 19, 0, 20, 0, 0, time.UTC))
	r.sold(t, key)

	list, next := r.salesOf(t, conn, mark)
	if len(list) != 202 {
		t.Fatalf("%d records, want the 202 sales the fake holds, all from the day of the mark", len(list))
	}

	calls := r.callsTo(t, key, "/v2/campaigns/5001/stats/orders")
	if last := calls[len(calls)-2]; !strings.Contains(last.Body, `"updateFrom":"2026-11-18"`) {
		t.Fatalf("the request after the mark %q: %s, want updateFrom 2026-11-18", mark, last.Body)
	}

	if next != "2026-11-19T00:20:00Z" {
		t.Fatalf("the next mark %q", next)
	}

	// Just after midnight, forty minutes before the mark is the day before: Яндекс Маркет may show an order up to forty minutes late.
	r.kit.Clock.Set(time.Date(2026, 11, 19, 0, 30, 0, 0, time.UTC))
	r.salesOf(t, conn, next)

	if body := r.callsTo(t, key, "/v2/campaigns/5001/stats/orders")[len(calls)].Body; !strings.Contains(body, `"updateFrom":"2026-11-18"`) {
		t.Fatalf("a mark of 00:20 of the 19th starts the next reading at the 18th, forty minutes earlier being 23:40: %s", body)
	}
}

func TestAKeyWithoutTheLevelOfOrdersReadsNothingAndAsksNobody(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.sold(t, key)

	page, err := r.adapter.Sales(t.Context(), r.conn(t, key, "orders"), "mark", since())
	if err != nil || !page.Done || len(page.Sales) != 0 || page.Mark != "mark" {
		t.Fatalf("Sales = %+v, %v; want an empty last page that keeps the mark", page, err)
	}

	window, err := r.adapter.SalesWindow(t.Context(), r.conn(t, key, "orders"), since(), since().Add(time.Hour))
	if err != nil || !window.Done || len(window.Sales) != 0 {
		t.Fatalf("SalesWindow = %+v, %v", window, err)
	}

	named, err := r.adapter.NamedSales(t.Context(), r.conn(t, key, "orders"), []string{"5001/1/1"})
	if err != nil || len(named) != 0 {
		t.Fatalf("NamedSales = %+v, %v", named, err)
	}

	if calls := r.callsTo(t, key, "/orders"); len(calls) != 0 {
		t.Fatalf("%d requests of orders were sent", len(calls))
	}
}

func TestTheHistoryIsReadByTheDaysOfCreationAndReturnsByTheDaysOfUpdateEveryPageAndAWindowYandexMarketRefusesEndsInItsWords(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)

	for range 201 {
		r.sold(t, key)
	}

	number := r.sold(t, key)
	r.moveReturn(t, key, r.returnOf(t, key, number, nil), nil)

	conn := r.conn(t, key)
	from, to := time.Date(2026, 11, 1, 0, 0, 0, 0, moscow), time.Date(2026, 12, 1, 0, 0, 0, 0, moscow)

	page, err := r.adapter.SalesWindow(t.Context(), conn, from, to)
	if err != nil || !page.Done || len(page.Sales) != 203 {
		t.Fatalf("SalesWindow = %d records, %v; want the 202 sales and the return, every page", len(page.Sales), err)
	}

	stats := r.callsTo(t, key, "/v2/campaigns/5001/stats/orders")
	if len(stats) != 2 || !strings.Contains(stats[0].Body, `"dateFrom":"2026-10-31"`) || !strings.Contains(stats[0].Body, `"dateTo":"2026-12-01"`) ||
		strings.Contains(stats[0].Body, `"updateFrom"`) {
		t.Fatalf("the requests of the stats: %+v, want dateFrom of the earlier day and dateTo, by the days of creation", stats)
	}

	if returns := r.callsTo(t, key, "/v2/campaigns/5001/returns"); len(returns) != 1 || !strings.Contains(returns[0].Path+returns[0].Query, "fromDate=2026-10-31") ||
		!strings.Contains(returns[0].Path+returns[0].Query, "toDate=2026-12-01") {
		t.Fatalf("the requests of the returns: %+v", returns)
	}

	r.control(t, key, "/__control/sales/window", map[string]any{"max_days": 5})

	_, err = r.adapter.SalesWindow(t.Context(), conn, from, to)

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != "request_refused" || refusal.Status != http.StatusBadRequest ||
		refusal.Params["text"] != "The period is longer than 5 days" {
		t.Fatalf("SalesWindow of a window refused = %+v, want the refusal with Яндекс Маркет's own words", err)
	}
}

func TestTheAnswersOfAMethodThatFailsAreTheCallersOrTheRefusalOfTheMarketplace(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		status int
		body   string
		check  func(error) bool
	}{
		{
			name: "a limit used up", status: 420, body: `{"status":"ERROR","errors":[{"code":"REQUEST_LIMIT_EXCEEDED","message":"Resource limit is exceeded"}]}`,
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
			name: "a level the key lacks", status: 403, body: `{"status":"ERROR","errors":[{"code":"FORBIDDEN","message":"Token does not have any of the scopes to access the API method"}]}`,
			check: func(err error) bool {
				var refusal *marketplace.Refusal

				return errors.As(err, &refusal) && refusal.Code == "access_level_missing" && refusal.Params["level"] == "Просмотр информации о заказах"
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
			name: "an answer that is not JSON", status: 200, body: `<html>nope</html>`,
			check: func(err error) bool {
				var refusal *marketplace.Refusal

				return errors.As(err, &refusal) && refusal.Code == "answer_unreadable"
			},
		},
	}

	for _, tc := range cases {
		for _, method := range []string{"/stats/orders", "/returns"} {
			t.Run(tc.name+method, func(t *testing.T) {
				t.Parallel()

				// The other method answers well, so that the failure is the one asked for.
				conn, _ := cannedConn(
					cannedAnswer{suffix: method, status: tc.status, body: tc.body},
					cannedAnswer{suffix: "/stats/orders", status: 200, body: `{"status":"OK","result":{"orders":[]}}`},
				)
				a := newRig(t).adapter

				if _, err := a.Sales(t.Context(), conn, "", since()); !tc.check(err) {
					t.Fatalf("Sales = %v", err)
				}

				if _, err := a.SalesWindow(t.Context(), conn, since(), since().Add(24*time.Hour)); !tc.check(err) {
					t.Fatalf("SalesWindow = %v", err)
				}
			})
		}
	}
}

func TestAQueuedLimitOfTheFakeIsTheCallersLimitToo(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.sold(t, key)

	if err := r.ctl(key).QueueFault(t.Context(), fakekit.Fault{Kind: fakekit.FaultRateLimited, PathSuffix: "/stats/orders", RetryAfterSeconds: 3600}); err != nil {
		t.Fatalf("QueueFault: %v", err)
	}

	_, err := r.adapter.Sales(t.Context(), r.conn(t, key), "", since())

	var call *marketplace.CallError
	if !errors.As(err, &call) || call.Outcome != "limited" || call.RetryAt.IsZero() {
		t.Fatalf("Sales = %v; want the limit with the moment to come back at", err)
	}
}

func TestADateWithoutItsOffsetAndAnAmountOfManyDigitsAreReadAsTheyAreWritten(t *testing.T) {
	t.Parallel()

	conn, _ := cannedConn(
		cannedAnswer{suffix: "/stats/orders", status: 200, body: `{"status":"OK","result":{"orders":[{"id":77,"status":"DELIVERED","statusUpdateDate":"2026-11-18T12:00:00","currency":"RUR",` +
			`"items":[{"offerName":"Товар","shopSku":"A","marketSku":99,"count":1,"prices":[{"type":"BUYER","costPerItem":123456789.10,"total":123456789.10}]}],` +
			`"commissions":[{"type":"FEE","actual":0.10}],"payments":[]}]}}`},
		cannedAnswer{suffix: "/returns", status: 200, body: `{"status":"OK","result":{"returns":[]}}`},
	)

	page, err := newRig(t).adapter.Sales(t.Context(), conn, "", since())
	if err != nil || len(page.Sales) != 1 {
		t.Fatalf("Sales = %+v, %v", page, err)
	}

	s := page.Sales[0]
	if !s.At.Equal(time.Date(2026, 11, 18, 12, 0, 0, 0, moscow)) || *s.Revenue != 12345678910 || *s.Payout != 12345678900 || s.Card != "99" || s.Number != "77/A" {
		t.Fatalf("the sale: %+v, want the Moscow moment, 123456789.10 and the fee of 0.10 taken exactly", s)
	}
}

func TestAnAmountThatIsNotReadableLeavesTheAmountEmptyAndAPriceOfAnotherKindIsNotRevenue(t *testing.T) {
	t.Parallel()

	conn, _ := cannedConn(
		cannedAnswer{suffix: "/stats/orders", status: 200, body: `{"status":"OK","result":{"orders":[` +
			`{"id":1,"status":"DELIVERED","statusUpdateDate":"2026-11-18T12:00:00+03:00","currency":"RUR","items":[{"shopSku":"A","count":1,"prices":[{"type":"BUYER","total":1.234}]}],"commissions":[],"payments":[]},` +
			`{"id":2,"status":"DELIVERED","statusUpdateDate":"2026-11-18T12:00:00+03:00","currency":"RUR","items":[{"shopSku":"A","count":1,"prices":[{"type":"OTHER","total":5}]}],"commissions":[{"type":"FEE"}],"payments":[]},` +
			`{"id":3,"status":"DELIVERED","statusUpdateDate":"2026-11-18T12:00:00+03:00","currency":"RUR","items":[{"shopSku":"A","count":2,"prices":[{"type":"BUYER","total":10}]},{"shopSku":"B","offerName":"` + "Установка" + `","shopServiceType":"INSTALLATION","count":1,"prices":[{"type":"BUYER","total":99}]}],` +
			`"commissions":[{"type":"FEE","actual":1}],"payments":[]}]}}`},
		cannedAnswer{suffix: "/returns", status: 200, body: `{"status":"OK","result":{"returns":[]}}`},
	)

	page, err := newRig(t).adapter.Sales(t.Context(), conn, "", since())
	if err != nil || len(page.Sales) != 3 {
		t.Fatalf("Sales = %+v, %v", page, err)
	}

	if s := page.Sales[0]; s.Revenue != nil || s.Payout != nil {
		t.Errorf("a price of three decimal places: %+v, want no revenue", s)
	}

	if s := page.Sales[1]; s.Revenue != nil || s.Payout != nil || len(s.Charges) != 0 {
		t.Errorf("a price of a kind that is not the seller's and a fee without an amount: %+v", s)
	}

	if s := page.Sales[2]; *s.Revenue != 1000 || *s.Payout != 900 || len(page.Sales) != 3 {
		t.Errorf("an order with a service of the shop: %+v, want only the product", s)
	}
}
