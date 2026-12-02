package yandex_test

import (
	"testing"
)

func TestAnOrdersLineGivesTheBuyersPriceOfOneUnitFromWhatTheBuyerAndThePlusPointsPaid(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	number := r.order(t, key, map[string]any{"items": []map[string]any{item("SHIRT", 2), item("SOCKS", 3), item("CAP", 1)}})

	// 1500.50 paid and 100.00 in points for two units is 800.25 a unit; the 49.50 of coupons is the shop's own money and is not
	// the buyer's price. 10.01 for three units is 3.33 (the kopeck that does not divide is dropped). The cap has no price.
	r.deliver(t, key, number, map[string]any{"prices": []map[string]any{
		{"offer_id": "SHIRT", "buyer": "1500.50", "cashback": "100", "marketplace": "49.50"},
		{"offer_id": "SOCKS", "buyer": "10.01"},
	}})

	list, err := r.adapter.Named(t.Context(), r.conn(t, key), []string{number})
	if err != nil || len(list) != 1 || len(list[0].Lines) != 3 {
		t.Fatalf("Named = %+v, %v", list, err)
	}

	for i, want := range []struct {
		buyer    int64
		hasPrice bool
	}{{80025, true}, {333, true}, {0, false}} {
		line := list[0].Lines[i]
		if line.SellerPrice != nil || (line.BuyerPrice != nil) != want.hasPrice || (want.hasPrice && *line.BuyerPrice != want.buyer) ||
			(want.hasPrice && line.Currency != "RUB") || (!want.hasPrice && line.Currency != "") {
			t.Errorf("line %d: buyer price %v, seller price %v, currency %q; want %v kopecks (%v) and no seller price", i, line.BuyerPrice, line.SellerPrice,
				line.Currency, want.buyer, want.hasPrice)
		}
	}
}

func TestAnOrderNotDeliveredYetGivesNoPriceOfItsLines(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	number := r.order(t, key, map[string]any{})

	list, err := r.adapter.Named(t.Context(), r.conn(t, key), []string{number})
	if err != nil || len(list) != 1 || list[0].Lines[0].BuyerPrice != nil || list[0].Lines[0].Currency != "" {
		t.Fatalf("Named = %+v, %v; want a line with no price and no currency", list, err)
	}
}

func TestAPriceThatCannotBeReadExactlyIsLeftOutAndTheOtherPartsOfTheAnswerStillRead(t *testing.T) {
	t.Parallel()

	conn, c := cannedConn(cannedAnswer{suffix: "/offer-mappings", status: 200, body: `{"status":"OK","result":{"offerMappings":[]}}`},
		cannedAnswer{suffix: "/warehouses", status: 200, body: `{"status":"OK","result":{"warehouses":[]}}`},
		cannedAnswer{suffix: "/orders", status: 200, body: `{"orders":[{"orderId":7,"programType":"FBS","status":"PROCESSING","substatus":"STARTED",` +
			`"creationDate":"2026-11-18T10:00:00+03:00","items":[` +
			`{"id":1,"offerId":"A","offerName":"A","count":2,"prices":{"payment":{"currencyId":"RUR","value":1.005}}},` +
			`{"id":2,"offerId":"B","offerName":"B","count":0,"prices":{"payment":{"currencyId":"RUR","value":5}}},` +
			`{"id":3,"offerId":"C","offerName":"C","count":1,"prices":{"cashback":{"currencyId":"RUR","value":5}}},` +
			`{"id":4,"offerId":"D","offerName":"D","count":1,"prices":{"payment":{"currencyId":"KZT","value":7},"cashback":{"currencyId":"KZT","value":1.5}}}],` +
			`"delivery":{"type":"DELIVERY"}}],"paging":{}}`})

	list, err := newRig(t).adapter.Named(t.Context(), conn, []string{"7"})
	if err != nil || len(list) != 1 || len(list[0].Lines) != 4 {
		t.Fatalf("Named = %+v, %v; calls %v", list, err, c.calls)
	}

	lines := list[0].Lines

	// 1.005 has three places, which is no amount of money; a count of 0 is read as 1 unit, so 5.00; a line with points and no
	// payment gives nothing; points and payment of another currency are in that currency, with 1.50 in points: 8.50.
	if lines[0].BuyerPrice != nil || lines[0].Currency != "" {
		t.Errorf("a payment of three places: %+v", lines[0])
	}

	if lines[1].BuyerPrice == nil || *lines[1].BuyerPrice != 500 || lines[1].Currency != "RUB" {
		t.Errorf("a line of count 0: %+v", lines[1])
	}

	if lines[2].BuyerPrice != nil {
		t.Errorf("a line with points and no payment: %+v", lines[2])
	}

	if lines[3].BuyerPrice == nil || *lines[3].BuyerPrice != 850 || lines[3].Currency != "KZT" {
		t.Errorf("a line paid in another currency: %+v", lines[3])
	}
}
