package megamarket_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
	"github.com/prankyman/wyo/internal/marketplace"
)

func TestATokenIsReadAsOneLineWithoutSpaces(t *testing.T) {
	t.Parallel()

	r := newRig(t)

	cases := []struct {
		token, code, kept string
	}{
		{token: "", code: "required"},
		{token: "  ", code: "required"},
		{token: "two words", code: "key_unreadable"},
		{token: "line\nbreak", code: "key_unreadable"},
		{token: "  a-token-1234 \n", kept: "a-token-1234"}, //nolint:gosec // G101: a made-up token of a test
	}

	for _, tc := range cases {
		facts, kept, err := r.adapter.ReadKey(marketplace.Key{"token": tc.token}, r.kit.Clock.Now())

		var refusal *marketplace.Refusal

		switch {
		case tc.code != "" && (!errors.As(err, &refusal) || refusal.Code != tc.code || refusal.Field != "key.token"):
			t.Errorf("the token %q: %v, want %s on key.token", tc.token, err, tc.code)
		case tc.code == "" && (err != nil || kept["token"] != tc.kept || facts.ProfileID != ""):
			t.Errorf("the token %q: kept %v, %+v, %v", tc.token, kept, facts, err)
		}
	}
}

func TestAWorkingTokenIsCheckedByItsThreeCallsAndItsShopsAreRead(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)

	checked, err := r.adapter.CheckKey(t.Context(), r.conn(t, key), marketplace.KeyFacts{})
	if err != nil || checked.ProfileID != "" || !slices.Equal(checked.Categories, []string{"shops"}) || len(checked.MissingCategories) != 0 {
		t.Fatalf("CheckKey: %+v, %v", checked, err)
	}

	want := []marketplace.Shop{
		{Number: "STORE-1", Name: "Магазин на Ленина", Scheme: "pickup", Address: "Москва, ул. Ленина, 1"},
		{Number: "STORE-2", Name: "Магазин закрыт", Scheme: "pickup", Address: "Москва, ул. Мира, 2", Inactive: true},
	}
	if !slices.Equal(checked.Shops, want) {
		t.Fatalf("the shops %+v, want %+v", checked.Shops, want)
	}

	cards, searches, stores := r.calls(t, key, "/card/get"), r.calls(t, key, "/order/search"), r.calls(t, key, "/store/find")
	if len(cards) != 1 || !strings.Contains(cards[0].Body, `"limit":1`) || len(searches) != 1 ||
		!strings.Contains(searches[0].Body, `"count":1`) || len(stores) != 2 {
		t.Fatalf("calls: %d card/get %v, %d order/search, %d store/find", len(cards), cards, len(searches), len(stores))
	}

	var active []bool

	for _, c := range stores {
		var body struct {
			Data struct {
				Filter struct {
					IsActive bool `json:"isActive"`
					Limit    int  `json:"limit"`
				} `json:"filter"`
			} `json:"data"`
		}

		if err := json.Unmarshal([]byte(c.Body), &body); err != nil || body.Data.Filter.Limit != 100 {
			t.Fatalf("store/find asked %s (%v)", c.Body, err)
		}

		active = append(active, body.Data.Filter.IsActive)
	}

	if !slices.Equal(active, []bool{true, false}) {
		t.Fatalf("store/find asked the active shops %v, want the active ones and then the switched off ones", active)
	}
}

func TestATokenMegamarketDoesNotKnowIsRefusedAndItsReadingsStop(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	unknown := marketplace.Key{"token": "never-set-up-" + t.Name()}

	_, err := r.adapter.CheckKey(t.Context(), r.conn(t, unknown), marketplace.KeyFacts{})

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != "key_refused" || refusal.State != marketplace.AccountKeyRefused || !refusal.StopsJobs ||
		refusal.Status != http.StatusUnauthorized || refusal.Field != "key.token" {
		t.Fatalf("an unknown token: %v (%+v)", err, refusal)
	}
}

func TestATokenRefusedTheShopsIsAcceptedAndItsShopsAreNotListed(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, func(s setup) { s["shopsClosed"] = true })

	checked, err := r.adapter.CheckKey(t.Context(), r.conn(t, key), marketplace.KeyFacts{})
	if err != nil || !slices.Equal(checked.MissingCategories, []string{"shops"}) || len(checked.Categories) != 0 || len(checked.Shops) != 0 ||
		checked.Shops == nil {
		t.Fatalf("CheckKey of a token without the shops: %+v, %v", checked, err)
	}

	// The daily reading of an account whose token lacks the shops reads none and asks nobody: the shops kept stay.
	before := len(r.calls(t, key, "/store/find"))

	shops, err := r.adapter.Shops(t.Context(), r.conn(t, key, "shops"))
	if err != nil || shops != nil || len(r.calls(t, key, "/store/find")) != before {
		t.Fatalf("Shops without the category: %+v, %v", shops, err)
	}

	// A token whose shops are refused later, after a check that found them: the part stops this time, in Мегамаркет's words.
	_, err = r.adapter.Shops(t.Context(), r.conn(t, key))

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != "forbidden" || refusal.Words() != "Доступ запрещён" || refusal.StopsJobs || refusal.State != "" {
		t.Fatalf("a refusal of the shops: %v (%+v)", err, refusal)
	}
}

func TestTheWarehousesAreLearnedFromOrdersAndTheirReadingAsksNobody(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)

	list, err := r.adapter.Warehouses(t.Context(), r.conn(t, key))
	if err != nil || list == nil || len(list) != 0 || !r.adapter.Describe().WarehousesFromOrders {
		t.Fatalf("Warehouses: %+v, %v", list, err)
	}

	if calls := r.calls(t, key, ""); len(calls) != 0 {
		t.Fatalf("the reading of the warehouses asked the fake %d times", len(calls))
	}
}

func TestATokenWhoseOrdersAreRefusedIsRefusedAtItsCheck(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.fault(t, key, fakekit.Fault{
		Kind: fakekit.FaultRefuse, Status: http.StatusUnauthorized, PathPrefix: "/api/market/v1/orderService/order/search",
		Body: `{"errors":[{"code":"unauthorized","message":"Ошибка авторизации"}]}`,
	})

	_, err := r.adapter.CheckKey(t.Context(), r.conn(t, key), marketplace.KeyFacts{})

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != "key_refused" || len(r.calls(t, key, "/store/find")) != 0 {
		t.Fatalf("a token whose orders are refused: %v", err)
	}
}
