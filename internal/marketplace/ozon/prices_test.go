package ozon_test

import (
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// waiting makes an FBS posting at the fake that waits to be packed, with the money given.
func (r *rig) waiting(t *testing.T, key marketplace.Key, number string, money []map[string]any, products ...map[string]any) {
	t.Helper()

	r.control(t, key, "/__control/postings", map[string]any{
		"posting_number": number, "order_number": "9", "warehouse_id": warehouseFBS, "shipment_date": synckit.Noon().Add(5 * time.Hour),
		"products": products, "finance": money,
	})
}

func TestAnOrdersLinesCarryThePricesPerUnitAndTheirCurrencyWhenOzonGivesThem(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	conn := r.conn(t, key)

	// Two units of the shirt, the amounts given for the line as one unit's (OSM gap 9): the line's prices are the amounts as given, and
	// are never multiplied by the units. The socks have a price only, the cap no financial data at all.
	r.waiting(t, key, "9-0001-1", []map[string]any{
		{"sku": 2001, "price": "1000.10", "customer_price": "900.50", "currency": "RUB", "customer_currency": "RUB"},
		{"sku": 2002, "price": "300.00"},
	}, product(2001, "SHIRT", 2), product(2002, "SOCKS", 1), product(2003, "CAP", 1))

	list, err := r.adapter.NewOrders(t.Context(), conn)
	if err != nil || len(list) != 1 || len(list[0].Lines) != 3 {
		t.Fatalf("NewOrders = %+v, %v", list, err)
	}

	shirt, socks, cap := list[0].Lines[0], list[0].Lines[1], list[0].Lines[2]

	if !is(shirt.SellerPrice, 100010) || !is(shirt.BuyerPrice, 90050) || shirt.Currency != "RUB" || shirt.Quantity != 2 {
		t.Errorf("the shirt is %+v; want the seller's price 100010, the buyer's 90050 kopecks of one unit, in RUB", shirt)
	}

	if !is(socks.SellerPrice, 30000) || socks.BuyerPrice != nil || socks.Currency != "RUB" {
		t.Errorf("the socks are %+v; want the price only: an amount Ozon does not give is empty", socks)
	}

	if cap.SellerPrice != nil || cap.BuyerPrice != nil || cap.Currency != "" {
		t.Errorf("the cap is %+v; want no price and no currency when Ozon gave none", cap)
	}

	if got := r.callsTo(t, key, "/v4/posting/fbs/unfulfilled/list"); got != 1 {
		t.Errorf("the list was asked %d times: the prices come with the reading already made", got)
	}
}

func TestTheBuyersPriceInAnotherCurrencyIsNotGivenBesideThePriceInTheSellersOne(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.waiting(t, key, "9-0001-1", []map[string]any{
		{"sku": 2001, "price": "1000.10", "customer_price": "11.00", "currency": "RUB", "customer_currency": "USD"},
	}, product(2001, "SHIRT", 1))

	list, err := r.adapter.NewOrders(t.Context(), r.conn(t, key))
	if err != nil || len(list) != 1 {
		t.Fatalf("NewOrders = %+v, %v", list, err)
	}

	if line := list[0].Lines[0]; !is(line.SellerPrice, 100010) || line.BuyerPrice != nil || line.Currency != "RUB" {
		t.Fatalf("the line is %+v; a line has one currency, so the buyer's price in dollars is not given", line)
	}
}

func TestAnFBOOrdersLinesCarryTheSellersPriceAndNoBuyersPrice(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.fboSold(t, key, "9-0002-1", "delivering", time.Hour, []map[string]any{finance(2001, "850.50")}, product(2001, "SHIRT", 2))

	page, err := r.adapter.Feed(t.Context(), r.conn(t, key), "", synckit.Noon())
	if err != nil || len(page.Rows) != 1 {
		t.Fatalf("Feed = %+v, %v", page, err)
	}

	if line := page.Rows[0].Lines[0]; !is(line.SellerPrice, 100010) || line.BuyerPrice != nil || line.Currency != "RUB" {
		t.Fatalf("the line is %+v; want the seller's price of one unit and no buyer's price: the FBO list has none", line)
	}
}

// bodiesOf gives the bodies of the calls the fake received for the key at a path.
func (r *rig) bodiesOf(t *testing.T, key marketplace.Key, path string) []string {
	t.Helper()

	list, err := fakekit.NewControl(r.kit.URL, key["api_key"], r.kit.HTTP).Calls(t.Context())
	if err != nil {
		t.Fatalf("Calls: %v", err)
	}

	var bodies []string

	for _, c := range list {
		if strings.HasSuffix(c.Path, path) {
			bodies = append(bodies, c.Body)
		}
	}

	return bodies
}

func TestTheReadingsOfOrdersAskForTheFinancialDataInTheRequestTheyAlreadyMake(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	conn := r.conn(t, key)
	r.waiting(t, key, "9-0001-1", nil, product(2001, "SHIRT", 1))
	r.fboSold(t, key, "9-0002-1", "delivering", time.Hour, nil, product(2001, "SHIRT", 1))

	if _, err := r.adapter.NewOrders(t.Context(), conn); err != nil {
		t.Fatalf("NewOrders: %v", err)
	}

	if _, err := r.adapter.Feed(t.Context(), conn, "", synckit.Noon()); err != nil {
		t.Fatalf("Feed: %v", err)
	}

	for _, path := range []string{"/v4/posting/fbs/unfulfilled/list", "/v3/posting/fbo/list"} {
		bodies := r.bodiesOf(t, key, path)
		if len(bodies) != 1 || !strings.Contains(bodies[0], `"financial_data":true`) {
			t.Errorf("%s was asked %q; want one request that asks for the financial data", path, bodies)
		}
	}
}
