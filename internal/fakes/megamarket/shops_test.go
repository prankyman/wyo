package megamarket_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/prankyman/wyo/internal/marketplace/megamarket/mmapi/stores"
)

// findShops asks store/find and returns the shops answered.
func (r *rig) findShops(filter map[string]any) []string {
	r.t.Helper()

	var resp stores.PostApiMerchantIntegrationCcV1StoreFindResponse

	got := r.post(pathStores, map[string]any{"data": map[string]any{"filter": filter}})
	if got.status != http.StatusOK {
		r.t.Fatalf("store/find answered %d %s", got.status, got.body)
	}

	strict(r.t, got.body, &resp.JSON200)

	var ids []string

	for _, shop := range *resp.JSON200.Data.Stores {
		ids = append(ids, *shop.Id)
	}

	return ids
}

func TestStoreFindAnswersTheShopsInTheShapeOfTheDescriptionFile(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	var resp stores.PostApiMerchantIntegrationCcV1StoreFindResponse

	got := r.post(pathStores, map[string]any{"data": map[string]any{"filter": map[string]any{"isActive": true, "limit": 500, "offset": 0, "fields": []any{}}}})
	strict(t, got.body, &resp.JSON200)

	var raw struct {
		Success int `json:"success"`
	}

	if err := json.Unmarshal([]byte(got.body), &raw); err != nil || raw.Success != 1 {
		t.Fatalf("the answer %s has no success: 1 (%v)", got.body, err)
	}

	shops := *resp.JSON200.Data.Stores
	if len(shops) != 1 {
		t.Fatalf("answered %d shops, want the one active shop: %s", len(shops), got.body)
	}

	same(t, "id", *shops[0].Id, "STORE-1")
	same(t, "isActive", *shops[0].IsActive, true)
	same(t, "label.caption", *shops[0].Label.Caption, "Магазин на Тверской")
	same(t, "location.address.source", *shops[0].Location.Address.Source, "г. Москва, Тверская ул., 1")
	same(t, "location.timezone", *shops[0].Location.Timezone, "Europe/Moscow")
	same(t, "serviceScheme", string(*shops[0].ServiceScheme), "COLLECT_BY_CUSTOMER")
}

func TestStoreFindAnswersOnlyTheShopsWhoseActivityIsTheOneAsked(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	same(t, "the active", strings.Join(r.findShops(map[string]any{"isActive": true}), ","), "STORE-1")
	same(t, "the switched off", strings.Join(r.findShops(map[string]any{"isActive": false}), ","), "STORE-2")
}

func TestStoreFindPagesByLimitAndOffsetAndReadsALimitOfZeroAsEveryShop(t *testing.T) {
	t.Parallel()

	r := newRig(t)

	var shops []map[string]any

	for _, id := range []string{"S-1", "S-2", "S-3", "S-4", "S-5"} {
		shops = append(shops, map[string]any{"id": id, "caption": id, "address": "адрес " + id, "timezone": "Europe/Moscow", "isActive": true})
	}

	r.control("setup", map[string]any{"shops": shops}, nil)

	cases := []struct {
		name   string
		filter map[string]any
		want   string
	}{
		{name: "the first two", filter: map[string]any{"isActive": true, "limit": 2, "offset": 0}, want: "S-1,S-2"},
		{name: "the next two", filter: map[string]any{"isActive": true, "limit": 2, "offset": 2}, want: "S-3,S-4"},
		{name: "the last", filter: map[string]any{"isActive": true, "limit": 2, "offset": 4}, want: "S-5"},
		{name: "past the end", filter: map[string]any{"isActive": true, "limit": 2, "offset": 7}, want: ""},
		{name: "a limit of zero is every shop", filter: map[string]any{"isActive": true, "limit": 0}, want: "S-1,S-2,S-3,S-4,S-5"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			same(t, "the shops", strings.Join(r.findShops(tc.filter), ","), tc.want)
		})
	}
}

func TestStoreFindRefusesARequestWithoutIsActiveOrWithANegativeNumber(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	cases := map[string]map[string]any{
		"no filter":       {},
		"no isActive":     {"filter": map[string]any{"limit": 10}},
		"a negative page": {"filter": map[string]any{"isActive": true, "limit": -1}},
		"a negative skip": {"filter": map[string]any{"isActive": true, "offset": -1}},
	}

	for name, data := range cases {
		got := r.post(pathStores, map[string]any{"data": data})
		if got.status != http.StatusBadRequest || !strings.Contains(got.body, `"code":"badRequest"`) {
			t.Errorf("%s: answered %d %s, want 400 badRequest", name, got.status, got.body)
		}
	}
}

func TestStoreFindAnswers403WhenSetupClosedTheListOfShops(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.control("setup", map[string]any{"shopsClosed": true}, nil)

	refused(t, r.post(pathStores, map[string]any{"data": map[string]any{"filter": map[string]any{"isActive": true}}}), http.StatusForbidden, bodyForbidden)

	// Only the shops are closed: the other methods still answer.
	same(t, "a card list", r.post(pathCards, map[string]any{"limit": 10}).status, http.StatusOK)

	r.control("setup", map[string]any{"shopsClosed": false}, nil)
	same(t, "the shops opened again", len(r.findShops(map[string]any{"isActive": true})), 1)
}
