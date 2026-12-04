package megamarket_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
	fakemegamarket "github.com/prankyman/wyo/internal/fakes/megamarket"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// searchBody is the part of an order/search request a test reads from the fake's call log.
type searchBody struct {
	Data struct {
		DateFrom       string `json:"dateFrom"`
		DateTo         string `json:"dateTo"`
		Count          int    `json:"count"`
		Offset         int    `json:"offset"`
		ProcessSchemes []struct {
			Scheme string `json:"scheme"`
		} `json:"processSchemes"`
	} `json:"data"`
}

func decodeCall[T any](t *testing.T, c fakekit.Call) T {
	t.Helper()

	var out T
	if err := json.Unmarshal([]byte(c.Body), &out); err != nil {
		t.Fatalf("the body of %s: %v (%s)", c.Path, err, c.Body)
	}

	return out
}

func TestNewShipmentsAreSearchedByPagesFromTheMomentGivenAndReadFiftyAtATime(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	started := r.kit.Clock.Now()
	since := started.Add(-2 * time.Hour)

	for range 101 {
		r.shipment(t, key, map[string]any{})
	}

	orders, err := r.adapter.NewOrdersSince(t.Context(), r.conn(t, key), since)
	if err != nil || len(orders) != 101 {
		t.Fatalf("NewOrdersSince: %d orders, %v; want 101", len(orders), err)
	}

	searches := r.calls(t, key, "/order/search")
	if len(searches) != 2 {
		t.Fatalf("%d searches, want two pages", len(searches))
	}

	for i, c := range searches {
		body := decodeCall[searchBody](t, c)

		var schemes []string
		for _, s := range body.Data.ProcessSchemes {
			schemes = append(schemes, s.Scheme)
		}

		if body.Data.Count != 100 || body.Data.Offset != 100*i || body.Data.DateFrom != since.Format(time.RFC3339) ||
			body.Data.DateTo != started.Format(time.RFC3339) || !slices.Equal(schemes, []string{"DBS", "CC"}) {
			t.Fatalf("search %d asked %+v", i, body.Data)
		}
	}

	var sizes []int

	for _, c := range r.calls(t, key, "/order/get") {
		body := decodeCall[struct {
			Data struct {
				Shipments []string `json:"shipments"`
			} `json:"data"`
		}](t, c)
		sizes = append(sizes, len(body.Data.Shipments))
	}

	if !slices.Equal(sizes, []int{50, 50, 1}) {
		t.Fatalf("order/get named %v shipments a request, want 50, 50 and 1", sizes)
	}
}

func TestAReadingWithoutAMomentAsksForTheLastThirtyDays(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)

	if _, err := r.adapter.NewOrders(t.Context(), r.conn(t, key)); err != nil {
		t.Fatalf("NewOrders: %v", err)
	}

	searches := r.calls(t, key, "/order/search")
	if len(searches) != 1 {
		t.Fatalf("%d searches, want one", len(searches))
	}

	asked, err := time.Parse(time.RFC3339, decodeCall[searchBody](t, searches[0]).Data.DateFrom)
	if err != nil || !asked.Equal(r.kit.Clock.Now().Add(-30*24*time.Hour)) {
		t.Fatalf("asked from %v (%v), want 30 days back", asked, err)
	}
}

func TestEachShipmentIsReadWithItsSchemeDeadlineAndPlace(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	now := r.kit.Clock.Now()
	at := func(h int) string { return now.Add(time.Duration(h) * time.Hour).Format(time.RFC3339) }
	shop := map[string]any{"locationId": placeShop, "name": "Магазин на Ленина", "address": "Москва, ул. Ленина, 1", "externalId": placeShopExt}

	dbs := r.shipment(t, key, map[string]any{"confirmedTimeLimit": at(2), "packingTimeLimit": at(5)})
	cdek := r.shipment(t, key, map[string]any{"deliveryOperator": "CDEK", "status": "CONFIRMED", "confirmedTimeLimit": at(1), "packingTimeLimit": at(6)})
	delivering := r.shipment(t, key, map[string]any{"status": "PACKED", "deliveryDate": at(20), "deliveryDateTo": at(24)})
	dated := r.shipment(t, key, map[string]any{"status": "SHIPPED", "deliveryDate": at(30)})
	pickup := r.shipment(t, key, map[string]any{
		"serviceScheme": "COLLECT_BY_CUSTOMER", "status": "PACKED", "location": shop, "reserveExpirationDate": at(72), "packingTimeLimit": at(3),
	})

	orders, err := r.adapter.NewOrdersSince(t.Context(), r.conn(t, key), now.Add(-time.Hour))
	if err != nil {
		t.Fatalf("NewOrdersSince: %v", err)
	}

	byNumber := map[string]marketplace.Order{}
	for _, o := range orders {
		byNumber[o.Number] = o
	}

	want := []struct {
		number    string
		scheme    marketplace.Scheme
		shipBy    string
		warehouse string
		name      string
		shop      string
	}{
		{dbs, marketplace.SchemeDBS, at(2), placeNorthID, "Север", ""},
		{cdek, marketplace.SchemeDBS, at(6), placeNorthID, "Север", ""},
		{delivering, marketplace.SchemeDBS, at(24), placeNorthID, "Север", ""},
		{dated, marketplace.SchemeDBS, at(30), placeNorthID, "Север", ""},
		{pickup, marketplace.SchemePickup, at(72), "91", "Магазин на Ленина", placeShopExt},
	}

	for _, w := range want {
		o, ok := byNumber[w.number]
		if !ok || o.Scheme != w.scheme || o.ShipBy.Format(time.RFC3339) != w.shipBy || o.WarehouseNumber != w.warehouse ||
			o.WarehouseName != w.name || o.Shop != w.shop || !o.CreatedAt.Equal(now) || o.Scheme.Base() != marketplace.SchemeFBS {
			t.Errorf("shipment %s read as %+v, want %+v", w.number, o, w)
		}
	}
}

func TestAShipmentOfAnotherSchemeIsLeftOutWithOneNoteInTheJournal(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)

	r.shipment(t, key, map[string]any{"serviceScheme": "DELIVERY_BY_GOODS"})
	r.shipment(t, key, map[string]any{"serviceScheme": "DELIVERY_BY_GOODS"})
	kept := r.shipment(t, key, map[string]any{})

	orders, err := r.adapter.NewOrdersSince(t.Context(), r.conn(t, key), r.kit.Clock.Now().Add(-time.Hour))
	if err != nil || len(orders) != 1 || orders[0].Number != kept {
		t.Fatalf("orders %+v, %v; want only the DBS one", orders, err)
	}

	var notes []string

	for _, row := range r.kit.Rows(t) {
		if row.ErrorCode == "scheme_dropped" {
			notes = append(notes, row.ErrorText)
		}
	}

	if !slices.Equal(notes, []string{"DELIVERY_BY_GOODS"}) {
		t.Fatalf("notes %v, want one of the word DELIVERY_BY_GOODS", notes)
	}
}

func TestTheLotsAreGroupedIntoLinesWithoutTheDeliveryLotOrACancelledOne(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	marked := lot("ART-2", 1002, "NEW")
	marked["isDigitalMarkRequired"] = true

	grouped := r.shipment(t, key, map[string]any{
		"deliveryPrice": 300,
		"items":         []map[string]any{lot("ART-1", 1001, "NEW"), marked, lot("ART-1", 1001, "NEW"), lot("ART-2", 1002, "CUSTOMER_CANCELED")},
	})
	cancelled := r.shipment(t, key, map[string]any{
		"status": "MERCHANT_CANCELED",
		"items":  []map[string]any{lot("ART-1", 1001, "MERCHANT_CANCELED"), lot("ART-1", 1001, "MERCHANT_CANCELED")},
	})

	orders, err := r.adapter.NewOrdersSince(t.Context(), r.conn(t, key), r.kit.Clock.Now().Add(-time.Hour))
	if err != nil || len(orders) != 2 {
		t.Fatalf("NewOrdersSince: %+v, %v", orders, err)
	}

	lines := func(o marketplace.Order) string {
		var parts []string
		for _, l := range o.Lines {
			parts = append(parts, fmt.Sprintf("%s/%s/%s×%d", l.Article, l.ProductID, l.Name, l.Quantity))
		}

		return strings.Join(parts, ", ")
	}

	for _, o := range orders {
		switch o.Number {
		case grouped:
			if lines(o) != "ART-1/1001/Товар ART-1×2, ART-2/1002/Товар ART-2×1" || !slices.Equal(o.Required, []string{marketplace.IdentifierMarking}) {
				t.Errorf("the grouped shipment: %s, required %v", lines(o), o.Required)
			}
		case cancelled:
			if lines(o) != "ART-1/1001/Товар ART-1×2" || len(o.Required) != 0 || o.Status.State != marketplace.StateCancelled {
				t.Errorf("the cancelled shipment keeps its lots as its lines: %s, %+v", lines(o), o.Status)
			}
		}
	}
}

func TestTheStatesOfBothSchemesAreMegamarketsOnTheConnectorsStates(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	shop := map[string]any{"locationId": placeShop, "name": "Магазин", "externalId": placeShopExt}

	cases := []struct {
		status, scheme string
		want           marketplace.State
		by             string
	}{
		{"NEW", "DELIVERY_BY_MERCHANT", marketplace.StateNew, ""},
		{"CONFIRMED", "DELIVERY_BY_MERCHANT", marketplace.StateAssembling, ""},
		{"PACKED", "DELIVERY_BY_MERCHANT", marketplace.StateAssembling, ""},
		{"PACKING_EXPIRED", "DELIVERY_BY_MERCHANT", marketplace.StateAssembling, ""},
		{"SHIPPED", "DELIVERY_BY_MERCHANT", marketplace.StateInDelivery, ""},
		{"DELIVERED", "DELIVERY_BY_MERCHANT", marketplace.StateReceived, ""},
		{"MERCHANT_CANCELED", "DELIVERY_BY_MERCHANT", marketplace.StateCancelled, marketplace.CancelledBySeller},
		{"CUSTOMER_CANCELED", "DELIVERY_BY_MERCHANT", marketplace.StateCancelled, marketplace.CancelledByBuyer},
		{"NEW", "COLLECT_BY_CUSTOMER", marketplace.StateNew, ""},
		{"CONFIRMED", "COLLECT_BY_CUSTOMER", marketplace.StateAssembling, ""},
		{"PACKED", "COLLECT_BY_CUSTOMER", marketplace.StateAssembling, ""},
		{"PACKING_EXPIRED", "COLLECT_BY_CUSTOMER", marketplace.StateAssembling, ""},
		{"DELIVERED", "COLLECT_BY_CUSTOMER", marketplace.StateReceived, ""},
		{"MERCHANT_CANCELED", "COLLECT_BY_CUSTOMER", marketplace.StateCancelled, marketplace.CancelledBySeller},
		{"CUSTOMER_CANCELED", "COLLECT_BY_CUSTOMER", marketplace.StateCancelled, marketplace.CancelledByBuyer},
	}

	numbers := make([]string, len(cases))
	for i, c := range cases {
		in := map[string]any{"serviceScheme": c.scheme}
		if c.scheme == "COLLECT_BY_CUSTOMER" {
			in["location"] = shop
		}

		numbers[i] = r.shipment(t, key, in)
		r.status(t, key, numbers[i], c.status, "")
	}

	numbers = append(numbers, "9999999999") // a shipment Мегамаркет does not give is left out

	states, err := r.adapter.States(t.Context(), r.conn(t, key), numbers)
	if err != nil || len(states) != len(cases) {
		t.Fatalf("States: %+v, %v", states, err)
	}

	for i, c := range cases {
		s := states[i]
		if s.Number != numbers[i] || s.Status.State != c.want || s.Status.CancelledBy != c.by || s.Status.Marketplace != c.status {
			t.Errorf("%s of %s read as %+v, want %s by %q", c.status, c.scheme, s, c.want, c.by)
		}
	}
}

func TestNoBuyerValueReachesAnOrderOrAState(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	number := r.shipment(t, key, map[string]any{})
	conn := r.conn(t, key) // one account of the token, as the engine has: its budget keeps the token's limit

	orders, err := r.adapter.NewOrdersSince(t.Context(), conn, r.kit.Clock.Now().Add(-time.Hour))
	states, stateErr := r.adapter.States(t.Context(), conn, []string{number})

	if err != nil || stateErr != nil || len(orders) != 1 || len(states) != 1 {
		t.Fatalf("orders %+v, %v; states %+v, %v", orders, err, states, stateErr)
	}

	read := fmt.Sprintf("%+v %+v", orders, states)
	for _, value := range fakemegamarket.BuyerValues() {
		if strings.Contains(read, value) {
			t.Errorf("the buyer's %q reached what the adapter gives", value)
		}
	}

	if gets := r.calls(t, key, "/order/get"); len(gets) != 2 {
		var statuses []int
		for _, g := range gets {
			statuses = append(statuses, g.Status)
		}

		t.Fatalf("the fake was asked order/get %d times (statuses %v), want once for the orders and once for the states", len(gets), statuses)
	}
}

func TestARefusalOfManyShipmentsAtOnceIsInMegamarketsWords(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, func(s setup) { s["getLimit"] = 10 })

	for range 11 {
		r.shipment(t, key, map[string]any{})
	}

	_, err := r.adapter.NewOrdersSince(t.Context(), r.conn(t, key), r.kit.Clock.Now().Add(-time.Hour))

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != "get_refused" || refusal.Status != http.StatusBadRequest || refusal.Words() == "" {
		t.Fatalf("the refusal of 50 at once: %v", err)
	}
}

func TestAnOrderAnswerThatSaysSuccessZeroIsARefusalInMegamarketsWordsAndOneThatIsNoJSONAFailure(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name, search, get string
		code, words       string // the refusal's code and words; empty code: a failure that is no refusal
	}{
		{
			name: "a search with success 0", search: `{"success":0,"meta":{},"error":{"code":"MCS-201","message":"Ошибка поиска","description":""}}`,
			code: "request_refused", words: "Ошибка поиска",
		},
		{
			name: "a get with success 0", get: `{"success":0,"meta":{},"error":{"code":42,"message":"","description":"Описание ошибки"}}`,
			code: "get_refused", words: "Описание ошибки",
		},
		{name: "a get that is no JSON", get: `<html>`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			adapter, conn := scripted(t, func(w http.ResponseWriter, r *http.Request) {
				switch {
				case strings.HasSuffix(r.URL.Path, "/order/search") && tc.search != "":
					_, _ = w.Write([]byte(tc.search))
				case strings.HasSuffix(r.URL.Path, "/order/search"):
					_, _ = w.Write([]byte(`{"success":1,"meta":{},"data":{"shipments":["1000000001"]}}`))
				default:
					_, _ = w.Write([]byte(tc.get))
				}
			})

			_, err := adapter.NewOrdersSince(t.Context(), conn, synckit.Noon().Add(-time.Hour))

			var refusal *marketplace.Refusal

			switch {
			case tc.code == "" && (err == nil || errors.As(err, &refusal)):
				t.Fatalf("an answer that is no JSON: %v, want a failure that is no refusal", err)
			case tc.code != "" && (!errors.As(err, &refusal) || refusal.Code != tc.code || refusal.Words() != tc.words || refusal.StopsJobs):
				t.Fatalf("the answer: %v (%+v), want %s in the words %q", err, refusal, tc.code, tc.words)
			}
		})
	}
}

func TestEachLineHoldsThePriceOfOneUnitForTheBuyerAndTheSellerWithoutAnyCancelledLot(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	priced := func(article string, goods, price, final int, status string) map[string]any {
		l := lot(article, goods, status)
		l["price"], l["finalPrice"] = price, final

		return l
	}

	number := r.shipment(t, key, map[string]any{
		"deliveryPrice": 300,
		"items": []map[string]any{
			priced("ART-1", 1001, 500, 450, "NEW"), priced("ART-1", 1001, 500, 470, "NEW"), priced("ART-1", 1001, 900, 900, "CUSTOMER_CANCELED"),
			priced("ART-2", 1002, 300, 100, "NEW"), priced("ART-2", 1002, 300, 100, "NEW"), priced("ART-2", 1002, 300, 101, "NEW"),
		},
	})

	orders, err := r.adapter.NewOrdersSince(t.Context(), r.conn(t, key), r.kit.Clock.Now().Add(-time.Hour))
	if err != nil || len(orders) != 1 || orders[0].Number != number {
		t.Fatalf("NewOrdersSince: %+v, %v", orders, err)
	}

	var got []string

	for _, l := range orders[0].Lines {
		got = append(got, fmt.Sprintf("%s×%d seller %s buyer %s %s", l.Article, l.Quantity, amount(l.SellerPrice), amount(l.BuyerPrice), l.Currency))
	}

	// ART-2's three units cost the buyer 301 roubles, 100 roubles 33 kopecks a unit: the kopeck that does not divide is dropped.
	want := []string{"ART-1×2 seller 50000 buyer 46000 RUB", "ART-2×3 seller 30000 buyer 10033 RUB"}
	if !slices.Equal(got, want) {
		t.Fatalf("lines %q, want %q", got, want)
	}
}
