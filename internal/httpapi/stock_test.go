package httpapi_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/httpapi"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/apikit"
)

// stockOf writes an account with a seller's warehouse, two products and their stock there and in a marketplace's own warehouse.
func stockOf(t *testing.T, o owner) int64 {
	t.Helper()

	ctx := t.Context()

	var id int64

	err := o.f.Store.Do(ctx, func(q *store.Queries) error {
		a, err := q.InsertAccount(ctx, store.Account{
			Marketplace: "memory", Name: "Склад в памяти", State: "working", SecretName: "stock.key", KeyLast4: "…abcd",
			DeadlineHours: 48, CreatedAt: apikit.Noon(),
		})
		if err != nil {
			return err
		}

		id = a.ID
		at := apikit.Noon()
		four, two, nine := int64(4), int64(2), int64(9)

		if err := q.ReplaceWarehouses(ctx, id, []store.Warehouse{{Number: "10", Name: "Дом"}}, at); err != nil {
			return err
		}

		if _, err := q.PutProducts(ctx, id, []store.Product{
			{Number: "a", Article: "SHIRT", Name: "Рубашка", Barcodes: []string{"4601"}},
			{Number: "b", Article: "CAP", Name: "Кепка", Barcodes: []string{"4700"}},
		}, at); err != nil {
			return err
		}

		if err := q.ReplacePlaceStock(ctx, id, false, "10", []store.StockRow{{Product: "a", Available: &four}, {Product: "b", Available: &two}}, at); err != nil {
			return err
		}

		return q.ReplacePlaceStock(ctx, id, true, "507", []store.StockRow{{Product: "a", Total: &nine, Other: map[string]int64{"DEFECT": 1}}}, at)
	})
	if err != nil {
		t.Fatalf("write: %v", err)
	}

	return id
}

func TestTheStockPlacesTheirProductsAndTheMatchedProductsAreAnsweredAsTheStoreHoldsThem(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	id := stockOf(t, o)
	read := apikit.Noon().UTC().Format(time.RFC3339)

	places := o.call(t, http.MethodGet, "/api/v1/stock/places", "")
	want := fmt.Sprintf(`{"places":[`+
		`{"accountId":%[1]d,"accountName":"Склад в памяти","columns":["total"],"id":"%[1]d.o.507","marketplace":"memory","own":true,"products":1,"readAt":%[2]q,"sellerDelivers":false,"warehouse":"507","warehouseName":"507"},`+
		`{"accountId":%[1]d,"accountName":"Склад в памяти","available":6,"columns":["available"],"id":"%[1]d.s.10","marketplace":"memory","own":false,"products":2,"readAt":%[2]q,"sellerDelivers":false,"warehouse":"10","warehouseName":"Дом"}`+
		`],"refresh":{}}`, id, read)
	if places.Status != http.StatusOK || compact(t, places.Body) != compact(t, want) {
		t.Fatalf("places: %d\n%s\nwant\n%s", places.Status, places.Body, want)
	}

	rows := o.call(t, http.MethodGet, fmt.Sprintf("/api/v1/stock/places/%d.s.10/products?q=4700", id), "")
	if rows.Status != http.StatusOK || !strings.Contains(rows.Body, `"article":"CAP"`) || strings.Contains(rows.Body, `"SHIRT"`) ||
		!strings.Contains(rows.Body, `"numbers":{"available":2,"other":[]}`) || !strings.Contains(rows.Body, `"page":1,"pageSize":50,`) || !strings.Contains(rows.Body, `"total":1}`) {
		t.Fatalf("a place's products found by a barcode: %d %s", rows.Status, rows.Body)
	}

	if missing := o.call(t, http.MethodGet, "/api/v1/stock/places/999.s.10/products", ""); missing.Status != http.StatusNotFound ||
		missing.Body != `{"error":{"code":"not_found"}}` {
		t.Fatalf("a place that does not exist: %d %s", missing.Status, missing.Body)
	}

	matched := o.call(t, http.MethodGet, "/api/v1/stock/products?q=рубашка", "")
	if matched.Status != http.StatusOK || !strings.Contains(matched.Body, `"available":4`) ||
		!strings.Contains(matched.Body, `"other":[{"count":1,"word":"DEFECT"}]`) || !strings.Contains(matched.Body, `"total":1`) {
		t.Fatalf("the shirt with its two places: %d %s", matched.Status, matched.Body)
	}
}

// TestAProductsPlaceSaysHowManyUnitsAreOnTheirWayToIt: the units of a delivery on its way, not yet accepted, are answered in the
// numbers of its product's place at the warehouse it goes to (Plan 14, «едет на этот склад»); a planned delivery adds nothing.
func TestAProductsPlaceSaysHowManyUnitsAreOnTheirWayToIt(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	id := stockOf(t, o)
	ctx := t.Context()

	err := o.f.Store.Do(ctx, func(q *store.Queries) error {
		_, err := q.ReplaceDeliveries(ctx, id, []store.Delivery{
			{Number: "77", State: "3", Stage: store.StageOnTheWay, Warehouse: "507", Day: "2026-11-20", Units: []store.DeliveryUnits{{Product: "a", Planned: 10, Remaining: 6}}},
			{Number: "78", State: "2", Stage: store.StagePlanned, Warehouse: "507", Day: "2026-11-25", Units: []store.DeliveryUnits{{Product: "a", Planned: 5, Remaining: 5}}},
		}, apikit.Noon())

		return err
	})
	if err != nil {
		t.Fatalf("write the deliveries: %v", err)
	}

	matched := o.call(t, http.MethodGet, "/api/v1/stock/products?q=рубашка", "")
	if matched.Status != http.StatusOK || !strings.Contains(matched.Body, `"onTheWay":6,`) || strings.Contains(matched.Body, `"onTheWay":11`) {
		t.Fatalf("the shirt's place 507 with 6 on their way: %d %s", matched.Status, matched.Body)
	}
}

func TestTheStockRefreshIsAnsweredAtMostOnceInFiveMinutesApartFromTheOrders(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	noon := apikit.Noon().UTC()
	next := noon.Add(5 * time.Minute).Format(time.RFC3339)

	if orders := o.call(t, http.MethodPost, "/api/v1/sync/refresh", `{}`); orders.Status != http.StatusAccepted {
		t.Fatalf("the orders' refresh: %d %s", orders.Status, orders.Body)
	}

	if first := o.call(t, http.MethodPost, "/api/v1/stock/refresh", `{}`); first.Status != http.StatusAccepted {
		t.Fatalf("the stock's first press: %d %s", first.Status, first.Body)
	}

	soon := o.call(t, http.MethodPost, "/api/v1/stock/refresh", `{}`)
	if want := fmt.Sprintf(`{"error":{"code":"too_soon","params":{"nextAllowedAt":%q}}}`, next); soon.Status != http.StatusTooManyRequests || soon.Body != want {
		t.Fatalf("a press too soon: %d %s", soon.Status, soon.Body)
	}

	places := o.call(t, http.MethodGet, "/api/v1/stock/places", "")
	if !strings.Contains(places.Body, fmt.Sprintf(`"refresh":{"lastRefreshAt":%q,"nextAllowedAt":%q}`, noon.Format(time.RFC3339), next)) {
		t.Fatalf("the places name when «Обновить» may be pressed: %s", places.Body)
	}
}

// compact gives a JSON text with its keys in order and no spaces, so two texts compare by what they hold.
func compact(t *testing.T, text string) string {
	t.Helper()

	var v any
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, text)
	}

	out, _ := json.Marshal(v)

	return string(out)
}

func TestABadPageIsRefusedAndAGroupAndACardAreAnswered(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	id := stockOf(t, o)

	for _, path := range []string{"/api/v1/stock/products?page=0", fmt.Sprintf("/api/v1/stock/places/%d.s.10/products?page=0", id)} {
		if got := o.call(t, http.MethodGet, path, ""); got.Status != http.StatusBadRequest {
			t.Fatalf("%s: %d %s; a page under 1 is refused", path, got.Status, got.Body)
		}
	}

	err := o.f.Store.Do(t.Context(), func(q *store.Queries) error {
		if err := q.ReplaceWarehouses(t.Context(), id, []store.Warehouse{{Number: "10", Name: "Дом", Group: "7", GroupName: "Москва", Shop: "5"}}, apikit.Noon()); err != nil {
			return err
		}

		_, err := q.PutProducts(t.Context(), id, []store.Product{{Number: "a", Card: "C-1", Article: "SHIRT", Barcodes: []string{"4601"}}}, apikit.Noon())

		return err
	})
	if err != nil {
		t.Fatalf("write: %v", err)
	}

	rows := o.call(t, http.MethodGet, fmt.Sprintf("/api/v1/stock/places/%d.s.10/products?q=shirt", id), "")
	if !strings.Contains(rows.Body, `"groupName":"Москва"`) || !strings.Contains(rows.Body, `"card":"C-1"`) {
		t.Fatalf("the place's group and the product's card: %s", rows.Body)
	}
}

func TestAStockCallWhoseDatabaseFailsOrWhoseRefreshCannotStartIsAnsweredInternal(t *testing.T) {
	t.Parallel()

	o := signedIn(t)

	deps := o.f.Deps
	deps.Refresher = failingRefresher{}

	h, err := httpapi.New(deps)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	refresh := apikit.Do(t, h, apikit.Request{Method: http.MethodPost, Path: "/api/v1/stock/refresh", Body: `{}`, Cookie: o.cookie})
	if refresh.Status != http.StatusInternalServerError || refresh.Body != `{"error":{"code":"internal"}}` {
		t.Fatalf("a refresh that cannot start: %d %s", refresh.Status, refresh.Body)
	}

	if err := o.f.Store.Close(); err != nil { // the database goes away under the running wyo server
		t.Fatalf("Close: %v", err)
	}

	for _, path := range []string{"/api/v1/stock/places", "/api/v1/stock/places/1.s.1/products", "/api/v1/stock/products"} {
		if got := o.call(t, http.MethodGet, path, ""); got.Status != http.StatusInternalServerError || got.Body != `{"error":{"code":"internal"}}` {
			t.Fatalf("%s with the database gone: %d %s", path, got.Status, got.Body)
		}
	}
}

// Plan 15: a place whose stock the marketplace refused is answered as not given, with the refusal's moment and no number; a
// product's card state is answered by the marketplace's code, and a card on sale has none.
func TestAPlaceNotGivenAndABlockedCardAreAnsweredSo(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	id := stockOf(t, o)

	if err := o.f.Store.Do(t.Context(), func(q *store.Queries) error {
		if err := q.MarkPlaceNotGiven(t.Context(), id, false, "10", apikit.Noon().Add(time.Hour)); err != nil {
			return err
		}

		_, err := q.PutProducts(t.Context(), id, []store.Product{{Number: "BLK", Article: "BLK", Name: "Заблокированная", State: "BLOCKED"}}, apikit.Noon())

		return err
	}); err != nil {
		t.Fatal(err)
	}

	places := o.call(t, http.MethodGet, "/api/v1/stock/places", "")
	want := fmt.Sprintf(`"id":"%d.s.10","marketplace":"memory","notGiven":true,"own":false,"products":0,"readAt":%q`, id,
		apikit.Noon().Add(time.Hour).UTC().Format(time.RFC3339))
	if places.Status != http.StatusOK || !strings.Contains(places.Body, want) || strings.Count(places.Body, `"notGiven"`) != 1 {
		t.Fatalf("places: %d\n%s\nwant a part %s", places.Status, places.Body, want)
	}

	products := o.call(t, http.MethodGet, "/api/v1/stock/products?q=BLK", "")
	if products.Status != http.StatusOK || !strings.Contains(products.Body, `"state":"BLOCKED"`) {
		t.Fatalf("the blocked card: %d %s", products.Status, products.Body)
	}

	if others := o.call(t, http.MethodGet, "/api/v1/stock/products?q=рубашка", ""); strings.Contains(others.Body, `"state"`) {
		t.Fatalf("a card on sale answered a state: %s", others.Body)
	}
}
