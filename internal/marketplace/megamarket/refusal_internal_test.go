package megamarket

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
)

func TestEveryAnswerOfMegamarketIsTurnedIntoItsRefusalByTheOneFunction(t *testing.T) {
	t.Parallel()

	errorsBody := func(code, message string) []byte {
		return []byte(`{"errors":[{"code":"` + code + `","message":"` + message + `"}]}`)
	}

	cases := []struct {
		name    string
		status  int
		body    []byte
		path    string
		code    string // a refusal's code; empty for a call that comes back later
		outcome string // a CallError's outcome
		state   marketplace.AccountState
		stops   bool
		words   string
	}{
		{
			name: "401", status: http.StatusUnauthorized, body: errorsBody("unauthorized", "Ошибка авторизации"), path: pathCards,
			code: codeKeyRefused, state: marketplace.AccountKeyRefused, stops: true,
		},
		{
			name: "403", status: http.StatusForbidden, body: errorsBody("forbidden", "Доступ запрещён"), path: pathStock,
			code: codeForbidden, words: "Доступ запрещён",
		},
		{name: "429", status: http.StatusTooManyRequests, body: errorsBody("tooManyRequests", "Превышено"), path: pathSearch, outcome: limitedOutcome},
		{name: "500", status: http.StatusInternalServerError, body: errorsBody("internalError", "x"), path: pathGet, outcome: serverErrorOutcome},
		{name: "503", status: http.StatusServiceUnavailable, body: nil, path: pathCards, outcome: serverErrorOutcome},
		{name: "408", status: http.StatusRequestTimeout, body: errorsBody("requestTimeout", "x"), path: pathStores, outcome: serverErrorOutcome},
		{
			name: "a refused order/get", status: http.StatusBadRequest, body: errorsBody("badRequest", "Слишком много отправлений"), path: pathGet,
			code: codeGetRefused, words: "Слишком много отправлений",
		},
		{
			name: "another 400", status: http.StatusBadRequest, body: errorsBody("badRequest", "Неверный запрос"), path: pathAttributes,
			code: codeRequestRefused, words: "Неверный запрос",
		},
		{
			name: "a 200 with success 0", status: http.StatusOK, body: []byte(`{"success":0,"error":{"code":"MCS-201","message":"Ошибка"}}`),
			path: pathSearch, code: codeRequestRefused, words: "Ошибка",
		},
	}

	for _, tc := range cases {
		err := refusalOf(tc.status, tc.body, tc.path)

		var (
			refusal *marketplace.Refusal
			callErr *marketplace.CallError
		)

		switch {
		case tc.outcome != "":
			if !errors.As(err, &callErr) || callErr.Outcome != tc.outcome || callErr.Status != tc.status {
				t.Errorf("%s: %v, want a call that comes back later, %s", tc.name, err, tc.outcome)
			}
		case !errors.As(err, &refusal) || refusal.Code != tc.code || refusal.State != tc.state || refusal.StopsJobs != tc.stops ||
			refusal.Words() != tc.words || refusal.Status != tc.status:
			t.Errorf("%s: %+v, want %s (state %q, stops %v, words %q)", tc.name, refusal, tc.code, tc.state, tc.stops, tc.words)
		}
	}
}

func TestTheErrorOfEitherBodyIsReadWithItsCodeAndWords(t *testing.T) {
	t.Parallel()

	cases := []struct {
		body, code, message string
	}{
		{body: `{"errors":[{"code":"forbidden","message":"Доступ запрещён"}]}`, code: "forbidden", message: "Доступ запрещён"},
		{body: `{"success":0,"error":{"code":"MCS-201","message":"Ошибка","description":"Описание"}}`, code: "MCS-201", message: "Ошибка"},
		{body: `{"success":0,"error":{"code":42,"message":"","description":"Описание"}}`, code: "42", message: "Описание"},
		{body: ` not json `, code: "", message: "not json"},
		{body: `{"other":1}`, code: "", message: `{"other":1}`},
	}

	for _, tc := range cases {
		if code, message := (&Adapter{}).ErrorOf(http.StatusBadRequest, []byte(tc.body)); code != tc.code || message != tc.message {
			t.Errorf("ErrorOf(%s) = %q, %q; want %q, %q", tc.body, code, message, tc.code, tc.message)
		}
	}
}

func TestAMomentIsReadWithItsOffsetOrAsUTCAndANumberOrTextAsText(t *testing.T) {
	t.Parallel()

	moscow := time.FixedZone("MSK", 3*60*60)

	for value, want := range map[string]time.Time{
		"2026-12-04T10:00:00+03:00": time.Date(2026, 12, 4, 10, 0, 0, 0, moscow),
		"2026-12-04T10:00:00":       time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC),
		"":                          {},
		"4 декабря":                 {},
	} {
		if got := moment(value); !got.Equal(want) {
			t.Errorf("moment(%q) = %v, want %v", value, got, want)
		}
	}

	var read struct {
		A, B, C text
	}

	if err := json.Unmarshal([]byte(`{"A":77,"B":"WH-1","C":null}`), &read); err != nil || read.A != "77" || read.B != "WH-1" || read.C != "" {
		t.Fatalf("read %+v, %v", read, err)
	}
}

func TestAStatusTheTableDoesNotHoldIsUnknownWithItsWordAndAFinalShipmentHasNoNewDeadline(t *testing.T) {
	t.Parallel()

	if s := statusOf("pending"); s.State != marketplace.StateUnknown || s.Marketplace != "pending" {
		t.Fatalf("statusOf(pending) = %+v", s)
	}

	s := shipment{Status: "DELIVERED", ConfirmedTimeLimit: "2026-12-04T10:00:00+03:00", DeliveryDate: "2026-12-05T10:00:00+03:00"}
	if got := deadline(s, marketplace.SchemeDBS); !got.IsZero() {
		t.Fatalf("a delivered shipment's deadline %v, want none", got)
	}

	if _, ok := orderOf(shipment{ServiceScheme: "DELIVERY_BY_GOODS"}); ok {
		t.Fatal("a shipment of another scheme was read")
	}

	o, ok := orderOf(shipment{ShipmentID: "1", ServiceScheme: serviceDelivery, ShippingPoint: "point-5", Items: []lot{{OfferID: "A"}}})
	if !ok || o.WarehouseNumber != "point-5" {
		t.Fatalf("a shipment without a location's number is placed by its shipping point: %+v", o)
	}
}
