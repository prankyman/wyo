package megamarket_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
	"github.com/prankyman/wyo/internal/marketplace/megamarket/mmapi/assortment"
)

// everyMethod is each of the six methods with a body that is good for a token that has been set up.
var everyMethod = []struct {
	name string
	path string
	body map[string]any
}{
	{name: "order/search", path: pathSearch, body: map[string]any{"data": map[string]any{}}},
	{name: "order/get", path: pathGet, body: map[string]any{"data": map[string]any{"shipments": []string{"1"}}}},
	{name: "store/find", path: pathStores, body: map[string]any{"data": map[string]any{"filter": map[string]any{"isActive": true, "limit": 10, "offset": 0, "fields": []any{}}}}},
	{name: "card/get", path: pathCards, body: map[string]any{"limit": 10}},
	{name: "card/getAttributes", path: pathAttributes, body: map[string]any{"filter": map[string]any{"offerId": []string{"A-1"}}, "targetFields": "masterAttributes"}},
	{name: "stock/get", path: pathStock, body: map[string]any{"data": map[string]any{"locationId": "WH-NORTH", "limit": 10}}},
}

func TestEveryMethodAnswers200ToATokenInItsRightPlace(t *testing.T) {
	t.Parallel()

	for _, tc := range everyMethod {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newReadyRig(t)
			r.shipment(nil)

			if got := r.post(tc.path, tc.body); got.status != http.StatusOK {
				t.Fatalf("answered %d %s, want 200", got.status, got.body)
			}
		})
	}
}

func TestATokenInTheWrongPlaceIsRefusedAs401(t *testing.T) {
	t.Parallel()

	for _, tc := range everyMethod {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newReadyRig(t)
			r.tick()

			if bodyTokenPaths[tc.path] {
				// The two order methods want the token in data.token: in the header it is not found.
				got := r.send(http.MethodPost, tc.path, map[string]string{headerToken: r.token}, asJSON(t, tc.body))
				refused(t, got, http.StatusUnauthorized, bodyUnauthorized)

				return
			}

			// The four others want it in the header X-Merchant-Token: only in the body it is not found.
			body := asMap(t, tc.body)
			data, _ := body["data"].(map[string]any)

			if data == nil {
				data = map[string]any{}
			}

			data["token"] = r.token
			body["data"] = data

			got := r.send(http.MethodPost, tc.path, nil, asJSON(t, body))
			refused(t, got, http.StatusUnauthorized, bodyUnauthorized)

			// The Authorization header is not where Мегамаркет looks either (it is how a control call carries the token).
			got = r.send(http.MethodPost, tc.path, map[string]string{"Authorization": r.token}, asJSON(t, tc.body))
			refused(t, got, http.StatusUnauthorized, bodyUnauthorized)
		})
	}
}

func TestATokenThatWasNeverSetUpAndACallWithoutATokenAreRefusedAs401(t *testing.T) {
	t.Parallel()

	for _, tc := range everyMethod {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newRig(t)

			// The token is in its right place but was never set up.
			refused(t, r.post(tc.path, tc.body), http.StatusUnauthorized, bodyUnauthorized)

			// No token at all.
			refused(t, r.send(http.MethodPost, tc.path, nil, asJSON(t, tc.body)), http.StatusUnauthorized, bodyUnauthorized)
		})
	}
}

func TestEveryTokenHasAStateOfItsOwn(t *testing.T) {
	t.Parallel()

	first := newReadyRig(t)

	var out assortment.GetListResponse

	// A second token is set up with one card only.
	second := &rig{t: t, clock: first.clock, srv: first.srv, token: first.token + "-second", ctl: fakekit.NewControl(first.srv.URL, first.token+"-second", first.srv.Client())}
	second.control("setup", map[string]any{"cards": []map[string]any{{"offerId": "Z-9", "goodsId": 600000000009, "name": "Нож", "brand": "Б", "barcodes": []string{}}}}, nil)

	second.answer(pathCards, map[string]any{"limit": 10}, &out)
	same(t, "the second token's cards", out.Data.TotalAmount, 1)

	// The first token still has its three.
	first.answer(pathCards, map[string]any{"limit": 10}, &out)
	same(t, "the first token's cards", out.Data.TotalAmount, 3)
}

func TestAPathMayStartWithTheHostAndAnUnknownPathOrAMethodIsRefused(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.tick()

	headers := map[string]string{headerToken: r.token}

	if got := r.send(http.MethodPost, "/api.megamarket.tech"+pathCards, headers, `{"limit":10}`); got.status != http.StatusOK {
		t.Fatalf("a path that starts with the host answered %d %s", got.status, got.body)
	}

	r.tick()

	if got := r.send(http.MethodPost, "/api/no/such/method", headers, `{}`); got.status != http.StatusNotFound {
		t.Fatalf("an unknown path answered %d %s, want 404", got.status, got.body)
	}

	r.tick()

	got := r.send(http.MethodGet, pathCards, headers, "")
	if got.status != http.StatusMethodNotAllowed || got.header.Get("Allow") != http.MethodPost {
		t.Fatalf("a GET answered %d with Allow %q, want 405 and POST", got.status, got.header.Get("Allow"))
	}
}

func TestACallThatCannotBeReadIsRefusedAs400(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	// The token of an order method is read from the body; a body that is not JSON has none, so it is unauthorized. A body that
	// the method cannot use after the token was read is a 400.
	r.tick()

	got := r.send(http.MethodPost, pathCards, map[string]string{headerToken: r.token}, `not json`)
	if got.status != http.StatusBadRequest || !strings.Contains(got.body, `"code":"badRequest"`) {
		t.Fatalf("a body that is not JSON answered %d %s, want 400 badRequest", got.status, got.body)
	}

	r.tick()

	got = r.send(http.MethodPost, pathSearch, nil, `not json`)
	refused(t, got, http.StatusUnauthorized, bodyUnauthorized)
}

func TestTheCallLogKeepsTheBodyOfACallWithoutTheToken(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	r.post(pathSearch, map[string]any{"data": map[string]any{
		"processSchemes": []map[string]any{{"scheme": "DBS"}, {"scheme": "CC", "deliveryOperator": "CDEK"}},
	}})
	r.post(pathCards, map[string]any{"limit": 10})

	calls, err := r.ctl.Calls(t.Context())
	if err != nil {
		t.Fatalf("calls: %v", err)
	}

	if len(calls) != 2 {
		t.Fatalf("the call log holds %d calls, want 2: %v", len(calls), calls)
	}

	same(t, "the first call's path", calls[0].Path, pathSearch)

	for _, want := range []string{`"processSchemes"`, `"scheme":"CC"`, `"deliveryOperator":"CDEK"`} {
		if !strings.Contains(calls[0].Body, want) {
			t.Errorf("the body of order/search in the call log lacks %s: %s", want, calls[0].Body)
		}
	}

	for _, call := range calls {
		if strings.Contains(call.Body, r.token) {
			t.Errorf("the body of %s keeps the token: %s", call.Path, call.Body)
		}

		for name, values := range call.Header {
			if strings.Contains(strings.Join(values, ","), r.token) {
				t.Errorf("the header %s of %s keeps the token", name, call.Path)
			}
		}
	}

	if !strings.Contains(calls[0].Body, "[redacted]") {
		t.Errorf("the token in the body is not replaced by [redacted]: %s", calls[0].Body)
	}
}
