package megamarket_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/prankyman/wyo/internal/marketplace/megamarket/mmapi/assortment"
)

// setStock sets one product's numbers at one location by the control call.
func (r *rig) setStock(location any, offerID string, remain, source int) {
	r.t.Helper()

	r.control("stock", map[string]any{"locationId": location, "offerId": offerID, "remainQuantity": remain, "sourceQuantity": source}, nil)
}

// stockPage reads one page of stock/get and returns the articles on it and the token of the next page.
func (r *rig) stockPage(data map[string]any) (articles []string, next string, out assortment.StocksGetByLocationIdResponseBody) {
	r.t.Helper()

	got := r.answer(pathStock, map[string]any{"data": data}, &out)
	sameShape(r.t, got.body, &out)

	for _, item := range out.Data.Items {
		articles = append(articles, item.OfferId)
	}

	if out.Data.LastId != nil {
		next = *out.Data.LastId
	}

	return articles, next, out
}

func TestStockGetAnswersTheNumbersOfOneLocationInTheShapeOfTheDescriptionFile(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.setStock("WH-NORTH", "A-1", 9, 10)
	r.setStock("WH-NORTH", "B-2", 0, 4)
	r.setStock("WH-SOUTH", "A-1", 77, 77)

	articles, next, out := r.stockPage(map[string]any{"locationId": "WH-NORTH", "limit": 100})

	same(t, "the articles, in order", strings.Join(articles, ","), "A-1,B-2")
	same(t, "the token of a next page after the last", next, "")
	same(t, "the location echoed", out.Data.LocationId, "WH-NORTH")

	same(t, "A-1 remainQuantity", out.Data.Items[0].RemainQuantity, 9)
	same(t, "A-1 sourceQuantity", out.Data.Items[0].SourceQuantity, 10)
	same(t, "A-1 goodsId, from its card", out.Data.Items[0].GoodsId, 600000000001)
	same(t, "B-2 remainQuantity, a real zero", out.Data.Items[1].RemainQuantity, 0)
	same(t, "B-2 sourceQuantity", out.Data.Items[1].SourceQuantity, 4)
}

func TestStockGetPagesByLastIdAndTheTokenOfOnePageOpensTheNext(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	for i, offer := range []string{"S-1", "S-2", "S-3", "S-4", "S-5"} {
		r.setStock("WH-NORTH", offer, i+1, i+1)
	}

	first, next, _ := r.stockPage(map[string]any{"locationId": "WH-NORTH", "limit": 2})
	same(t, "the first page", strings.Join(first, ","), "S-1,S-2")

	if next == "" {
		t.Fatal("the first page has no lastId")
	}

	second, next, _ := r.stockPage(map[string]any{"locationId": "WH-NORTH", "limit": 2, "lastId": next})
	same(t, "the second page", strings.Join(second, ","), "S-3,S-4")

	third, next, _ := r.stockPage(map[string]any{"locationId": "WH-NORTH", "limit": 2, "lastId": next})
	same(t, "the last page", strings.Join(third, ","), "S-5")
	same(t, "the lastId after the last page", next, "")

	got := r.post(pathStock, map[string]any{"data": map[string]any{"locationId": "WH-NORTH", "limit": 2, "lastId": "%%%"}})
	if got.status != http.StatusBadRequest || !strings.Contains(got.body, `"code":"badRequest"`) {
		t.Errorf("a lastId the fake never gave answered %d %s, want 400 badRequest", got.status, got.body)
	}
}

func TestStockGetReadsALocationByEitherNumberAShipmentGaveIt(t *testing.T) {
	t.Parallel()

	// A shipment names its location by Мегамаркет's number (101) and by the seller's own (WH-NORTH). The description file calls the
	// seller's id of a warehouse «locationId», a text; the fake reads the number as the same location.
	r := newReadyRig(t)
	r.shipment(nil)
	r.setStock(101, "A-1", 5, 6)

	for _, location := range []string{"WH-NORTH", "101"} {
		articles, _, out := r.stockPage(map[string]any{"locationId": location, "limit": 10})
		same(t, "the articles at "+location, strings.Join(articles, ","), "A-1")
		same(t, "the location echoed as asked", out.Data.LocationId, location)
	}

	// A number written as a number is read too.
	articles, _, _ := r.stockPage(map[string]any{"locationId": 101, "limit": 10})
	same(t, "the articles at the number written as a number", strings.Join(articles, ","), "A-1")
}

func TestStockGetAnswersAnEmptyListForALocationAShipmentNamedAndAnUnknownOneIs422(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.shipment(nil)

	articles, _, out := r.stockPage(map[string]any{"locationId": "WH-NORTH", "limit": 10})
	same(t, "the articles of a location with no stock set", len(articles), 0)
	same(t, "the location", out.Data.LocationId, "WH-NORTH")

	// The list is written as [], never as null: the description file requires it.
	if got := r.post(pathStock, map[string]any{"data": map[string]any{"locationId": "WH-NORTH", "limit": 10}}); !strings.Contains(got.body, `"items":[]`) {
		t.Errorf("an empty list is not written as []: %s", got.body)
	}

	got := r.post(pathStock, map[string]any{"data": map[string]any{"locationId": "WH-NOWHERE", "limit": 10}})
	refused(t, got, http.StatusUnprocessableEntity, `{"errors":[{"code":"validationError","message":"Склад с id WH-NOWHERE не найден"}]}`)
}

func TestStockGetAnswers403ForALocationSetupRefused(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.setStock("WH-NORTH", "A-1", 1, 1)
	r.setStock("WH-SOUTH", "A-1", 2, 2)
	r.control("setup", map[string]any{"stockRefused": []any{"WH-NORTH"}}, nil)

	refused(t, r.post(pathStock, map[string]any{"data": map[string]any{"locationId": "WH-NORTH", "limit": 10}}), http.StatusForbidden, bodyForbidden)
	same(t, "the other location", r.post(pathStock, map[string]any{"data": map[string]any{"locationId": "WH-SOUTH", "limit": 10}}).status, http.StatusOK)

	// A location listed by its number is refused by the seller's name of it too, once a shipment tied the two.
	r.shipment(map[string]any{"location": map[string]any{"locationId": 303, "name": "Склад Юг", "externalId": "WH-EAST"}})
	r.setStock("WH-EAST", "A-1", 3, 3)
	r.control("setup", map[string]any{"stockRefused": []any{303}}, nil)

	refused(t, r.post(pathStock, map[string]any{"data": map[string]any{"locationId": "WH-EAST", "limit": 10}}), http.StatusForbidden, bodyForbidden)

	// An empty list lifts every refusal.
	r.control("setup", map[string]any{"stockRefused": []any{}}, nil)
	same(t, "after the refusals are lifted", r.post(pathStock, map[string]any{"data": map[string]any{"locationId": "WH-NORTH", "limit": 10}}).status, http.StatusOK)
}

func TestStockGetRefusesARequestTheDescriptionFileRefuses(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.setStock("WH-NORTH", "A-1", 1, 1)

	cases := map[string]map[string]any{
		"no location":         {"limit": 10},
		"an empty location":   {"locationId": "", "limit": 10},
		"no limit":            {"locationId": "WH-NORTH"},
		"a limit of zero":     {"locationId": "WH-NORTH", "limit": 0},
		"a limit above 1000":  {"locationId": "WH-NORTH", "limit": 1001},
		"a limit of a letter": {"locationId": "WH-NORTH", "limit": "x"},
	}

	for name, data := range cases {
		got := r.post(pathStock, map[string]any{"data": data})
		if got.status != http.StatusBadRequest || !strings.Contains(got.body, `"code":"badRequest"`) {
			t.Errorf("%s: answered %d %s, want 400 badRequest", name, got.status, got.body)
		}
	}

	same(t, "a limit of exactly 1000", r.post(pathStock, map[string]any{"data": map[string]any{"locationId": "WH-NORTH", "limit": 1000}}).status, http.StatusOK)
}
