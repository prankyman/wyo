package megamarket_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
	"github.com/prankyman/wyo/internal/fakes/megamarket"
)

// The six methods of the fake Мегамаркет. The first two carry the token in the body (data.token), the other four in the header
// X-Merchant-Token.
const (
	pathSearch     = "/api/market/v1/orderService/order/search"
	pathGet        = "/api/market/v2/orderService/order/get"
	pathStores     = "/api/merchantIntegration/cc/v1/store/find"
	pathCards      = "/api/merchantIntegration/assortment/v1/card/get"
	pathAttributes = "/api/merchantIntegration/assortment/v1/card/getAttributes"
	pathStock      = "/api/merchantIntegration/assortment/v1/stock/get"

	headerToken = "X-Merchant-Token"
)

// bodyTokenPaths are the methods whose token is in the body.
var bodyTokenPaths = map[string]bool{pathSearch: true, pathGet: true}

// A refusal in Мегамаркет's words (the examples of its description files).
const (
	bodyUnauthorized = `{"errors":[{"code":"unauthorized","message":"Ошибка авторизации"}]}`
	bodyForbidden    = `{"errors":[{"code":"forbidden","message":"Доступ запрещён"}]}`
	bodyTooMany      = `{"errors":[{"code":"tooManyRequests","message":"Превышено допустимое количество запросов, попробуйте повторить запрос позже"}]}`
)

// moscow is the zone the tests' moments are written in; the fake answers dates in it.
var moscow = time.FixedZone("MSK", 3*60*60)

// midday is the moment the fake's clock stands at when a test starts.
var midday = time.Date(2026, 10, 1, 12, 0, 0, 0, moscow)

// rig is one fake Мегамаркет started in the test's own process, with a token of its own so that tests running side by side never
// share a state or a limit.
type rig struct {
	t     *testing.T
	clock *clock.Fixed
	srv   *httptest.Server
	token string
	ctl   *fakekit.Control
}

func newRigWith(t *testing.T, delay func(*clock.Fixed) fakekit.Delayer) *rig {
	t.Helper()

	fixed := clock.NewFixed(midday)
	fake := megamarket.New(megamarket.Options{Clock: fixed, Delay: delay(fixed)})
	srv := httptest.NewServer(fake.Handler())
	t.Cleanup(srv.Close)

	token := "token-of-" + strings.ReplaceAll(t.Name(), "/", "-")

	return &rig{t: t, clock: fixed, srv: srv, token: token, ctl: fakekit.NewControl(srv.URL, token, srv.Client())}
}

// newRig starts a fake whose token has never been set up: every call of it is refused as unauthorized.
func newRig(t *testing.T) *rig {
	t.Helper()

	return newRigWith(t, func(c *clock.Fixed) fakekit.Delayer { return fakekit.ClockDelayer{Clock: c} })
}

// newReadyRig is newRig with the token set up: three cards (one active, one blocked, one being processed) and two shops (one
// active, one switched off).
func newReadyRig(t *testing.T) *rig {
	t.Helper()

	r := newRig(t)
	r.control("setup", map[string]any{
		"cards": []map[string]any{
			{"offerId": "A-1", "goodsId": 600000000001, "name": "Чайник", "brand": "Бренд-1", "barcodes": []string{"4600000000011"}, "status": "ACTIVE"},
			{"offerId": "B-2", "goodsId": 600000000002, "name": "Кружка", "brand": "Бренд-2", "barcodes": []string{"4600000000028", "4600000000035"}, "status": "BLOCKED"},
			{"offerId": "C-3", "goodsId": 600000000003, "name": "Ложка", "brand": "Бренд-3", "barcodes": []string{}, "status": "PROCESSING"},
		},
		"shops": []map[string]any{
			{"id": "STORE-1", "caption": "Магазин на Тверской", "address": "г. Москва, Тверская ул., 1", "timezone": "Europe/Moscow", "isActive": true},
			{"id": "STORE-2", "caption": "Магазин на Арбате", "address": "г. Москва, Арбат, 2", "timezone": "Europe/Moscow", "isActive": false},
		},
	}, nil)

	return r
}

// reply is what a call answered.
type reply struct {
	status int
	header http.Header
	body   string
}

func (r *rig) send(method, path string, headers map[string]string, body string) reply {
	r.t.Helper()

	return r.sendIn(r.t.Context(), method, path, headers, body)
}

func (r *rig) sendIn(ctx context.Context, method, path string, headers map[string]string, body string) reply {
	r.t.Helper()

	req, err := http.NewRequestWithContext(ctx, method, r.srv.URL+path, strings.NewReader(body))
	if err != nil {
		r.t.Fatalf("request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")

	for name, value := range headers {
		req.Header.Set(name, value)
	}

	res, err := r.srv.Client().Do(req)
	if err != nil {
		r.t.Fatalf("%s %s: %v", method, path, err)
	}

	defer func() { _ = res.Body.Close() }()

	raw, err := io.ReadAll(res.Body)
	if err != nil {
		r.t.Fatalf("read: %v", err)
	}

	return reply{status: res.StatusCode, header: res.Header, body: strings.TrimSpace(string(raw))}
}

// withToken puts the rig's token where Мегамаркет wants it for the path: in data.token for the two order methods, in the header
// for the others. body is a map or a struct of the generated types.
func (r *rig) withToken(path string, body any) (headers map[string]string, text string) {
	r.t.Helper()

	fields := asMap(r.t, body)

	if !bodyTokenPaths[path] {
		return map[string]string{headerToken: r.token}, asJSON(r.t, fields)
	}

	data, _ := fields["data"].(map[string]any)
	if data == nil {
		data = map[string]any{}
	}

	data["token"] = r.token
	fields["data"] = data

	return nil, asJSON(r.t, fields)
}

// postNow makes a POST with the rig's token in its right place, at the clock's moment as it stands.
func (r *rig) postNow(path string, body any) reply {
	r.t.Helper()

	headers, text := r.withToken(path, body)

	return r.send(http.MethodPost, path, headers, text)
}

// tick moves the clock by a second: the fake lets one request of a token in a second.
func (r *rig) tick() { r.clock.Advance(time.Second) }

// post is postNow a second after the last call: the fake lets one request of a token in a second, so every call of a test that is
// not about the limit moves the clock by a second first.
func (r *rig) post(path string, body any) reply {
	r.t.Helper()

	r.tick()

	return r.postNow(path, body)
}

// answer demands 200 and reads the JSON answer into out, refusing a field out does not have.
func (r *rig) answer(path string, body, out any) reply {
	r.t.Helper()

	got := r.post(path, body)
	if got.status != http.StatusOK {
		r.t.Fatalf("POST %s answered %d %s", path, got.status, got.body)
	}

	strict(r.t, got.body, out)

	return got
}

// control makes a control call and demands that it succeeds; out receives the answer.
func (r *rig) control(path string, in, out any) {
	r.t.Helper()

	if err := r.ctl.Do(r.t.Context(), http.MethodPost, "/__control/"+path, in, out); err != nil {
		r.t.Fatalf("control: %v", err)
	}
}

// controlRefused demands that a control call is refused with 400, and returns the words of the refusal.
func (r *rig) controlRefused(path string, in any) string {
	r.t.Helper()

	err := r.ctl.Do(r.t.Context(), http.MethodPost, "/__control/"+path, in, nil)
	if err == nil {
		r.t.Fatalf("control call %s %v was accepted, want 400", path, in)
	}

	if !strings.Contains(err.Error(), "answered 400") {
		r.t.Fatalf("control call %s %v: %v, want 400", path, in, err)
	}

	return err.Error()
}

// shipment makes a shipment by the control call and returns its number. in is merged over a minimal DBS shipment of one lot.
func (r *rig) shipment(in map[string]any) string {
	r.t.Helper()

	made := map[string]any{
		"serviceScheme": "DELIVERY_BY_MERCHANT",
		"location":      map[string]any{"locationId": 101, "name": "Склад Север", "address": "г. Москва, Складская ул., 5", "externalId": "WH-NORTH"},
		"items":         []map[string]any{{"offerId": "A-1", "goodsId": 600000000001, "name": "Чайник", "price": 1500}},
	}

	for name, value := range in {
		made[name] = value
	}

	var out struct {
		ShipmentID string `json:"shipmentId"`
	}

	r.control("shipments", made, &out)

	if out.ShipmentID == "" {
		r.t.Fatalf("the control call made no shipment: %v", made)
	}

	return out.ShipmentID
}

func asMap(t *testing.T, body any) map[string]any {
	t.Helper()

	if m, ok := body.(map[string]any); ok {
		copied := map[string]any{}
		for name, value := range m {
			copied[name] = value
		}

		return copied
	}

	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("encode %v: %v", body, err)
	}

	out := map[string]any{}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode %s: %v", raw, err)
	}

	return out
}

func asJSON(t *testing.T, body any) string {
	t.Helper()

	if text, ok := body.(string); ok {
		return text
	}

	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("encode %v: %v", body, err)
	}

	return string(raw)
}

// strict reads raw into out and refuses a field out does not have: the fields of an answer are those of the description file.
func strict(t *testing.T, raw string, out any) {
	t.Helper()

	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(out); err != nil {
		t.Fatalf("the answer %s does not fit the description file: %v", raw, err)
	}
}

// sameShape proves an answer carries every field the description file requires: out is the generated type the answer was read
// into; written out again, it must give back exactly what was received. A required field the answer lacked comes back as a zero
// value and differs; an optional field the answer had is kept.
func sameShape(t *testing.T, raw string, out any) {
	t.Helper()

	again, err := json.Marshal(out)
	if err != nil {
		t.Fatalf("encode %v: %v", out, err)
	}

	var want, got any

	if err := json.Unmarshal([]byte(raw), &want); err != nil {
		t.Fatalf("decode %s: %v", raw, err)
	}

	if err := json.Unmarshal(again, &got); err != nil {
		t.Fatalf("decode %s: %v", again, err)
	}

	if !reflect.DeepEqual(want, got) {
		t.Fatalf("the answer lacks a field the description file requires\nanswer:  %s\nexpected: %s", raw, again)
	}
}

func same[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()

	if got != want {
		t.Fatalf("%s: got %v, want %v", what, got, want)
	}
}

func refused(t *testing.T, got reply, status int, body string) {
	t.Helper()

	if got.status != status || got.body != body {
		t.Fatalf("answered %d %s, want %d %s", got.status, got.body, status, body)
	}
}
