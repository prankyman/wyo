package yandex_test

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/prankyman/wyo/internal/marketplace"
)

// offers makes the setup's catalogue of n products, article P-001, P-002 and so on, each with a name, a card number and a barcode.
func offers(n int) func(setup) {
	return func(s setup) {
		list := make([]map[string]any, n)
		for i := range list {
			list[i] = map[string]any{
				"offer_id": fmt.Sprintf("P-%03d", i+1), "name": fmt.Sprintf("Товар %d", i+1), "market_sku": 1000 + i + 1,
				"barcodes": []string{fmt.Sprintf("46000000%05d", i+1)},
			}
		}

		s["offers"] = list
	}
}

func TestTheCatalogueIsReadWholeAPageOfOneHundredAtATimeWithEachProductsNumbers(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, offers(205))
	conn := r.conn(t, key)

	var (
		all   []marketplace.Product
		mark  string
		sizes []int
	)

	for range 5 {
		page, err := r.adapter.Products(t.Context(), conn, mark)
		if err != nil {
			t.Fatalf("Products from %q: %v", mark, err)
		}

		all = append(all, page.Products...)
		sizes = append(sizes, len(page.Products))
		mark = page.Mark

		if page.Done {
			break
		}

		if mark == "" {
			t.Fatalf("a page that is not the last has no mark to read on from")
		}
	}

	if !reflect.DeepEqual(sizes, []int{100, 100, 5}) {
		t.Fatalf("the pages hold %v products, want 100, 100 and 5 (the last)", sizes)
	}

	want := marketplace.Product{
		Number: "P-001", Card: "1001", Article: "P-001", Name: "Товар 1", Barcodes: []string{"4600000000001"},
	}
	if !reflect.DeepEqual(all[0], want) {
		t.Fatalf("the first product %+v, want %+v", all[0], want)
	}

	if last := all[len(all)-1]; last.Number != "P-205" || last.Card != "1205" {
		t.Fatalf("the last product %+v, want P-205 with the card 1205", last)
	}

	if calls := r.callsTo(t, key, "/offer-mappings"); len(calls) != 3 {
		t.Fatalf("the catalogue of 205 products took %d requests, want 3", len(calls))
	}
}

func TestAProductWithoutACardNumberOrBarcodeHasNeither(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, func(s setup) { s["offers"] = []map[string]any{{"offer_id": "BARE", "name": "Голый товар"}} })

	page, err := r.adapter.Products(t.Context(), r.conn(t, key), "")
	if want := []marketplace.Product{{Number: "BARE", Article: "BARE", Name: "Голый товар"}}; err != nil || !page.Done || !reflect.DeepEqual(page.Products, want) {
		t.Fatalf("Products = %+v, %v; want only %+v", page, err, want)
	}
}

func TestTheCatalogueGivesNoArchivedProductAndDoesNotReadByChanges(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, func(s setup) {
		s["offers"] = []map[string]any{{"offer_id": "LIVE"}, {"offer_id": "GONE", "archived": true}}
	})

	page, err := r.adapter.Products(t.Context(), r.conn(t, key), "")
	if err != nil || len(page.Products) != 1 || page.Products[0].Number != "LIVE" || page.Products[0].Archived {
		t.Fatalf("Products = %+v, %v; want only LIVE", page, err)
	}

	if r.adapter.Describe().ProductChanges {
		t.Errorf("Яндекс Маркет is read whole every time, yet the description says it gives changes")
	}
}

func TestWithoutTheLevelOfProductsTheCatalogueIsAnEmptyLastPageAndNothingIsAsked(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, offers(3))

	page, err := r.adapter.Products(t.Context(), r.conn(t, key, "products"), "")
	if err != nil || !page.Done || len(page.Products) != 0 || page.Mark != "" {
		t.Fatalf("Products = %+v, %v; want an empty last page", page, err)
	}

	if calls := r.callsTo(t, key, "/offer-mappings"); len(calls) != 0 {
		t.Fatalf("%d requests were made without the level", len(calls))
	}
}

func TestACatalogueRefusedForItsLevelNamesTheLevelToAdd(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, scopes("INVENTORY_AND_ORDER_PROCESSING_READ_ONLY"), offers(1))

	// The engine had no reason to think the level missing: the answer is what says so.
	_, err := r.adapter.Products(t.Context(), r.conn(t, key), "")

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != "access_level_missing" || refusal.Params["level"] != "Просмотр товаров и карточек" {
		t.Fatalf("Products = %v, want access_level_missing naming «Просмотр товаров и карточек»", err)
	}
}

func TestTheCatalogueAndAnOrdersLinesAskTheOffersOfTheCabinetThroughTheOneRequest(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, offers(2))
	conn := r.conn(t, key)

	if _, err := r.adapter.Products(t.Context(), conn, ""); err != nil {
		t.Fatalf("Products: %v", err)
	}

	r.order(t, key, map[string]any{"items": []map[string]any{item("P-001", 1), item("P-002", 1)}})

	list, err := r.adapter.Changes(t.Context(), conn, hourAgo())
	if err != nil || len(list) != 1 || len(list[0].Lines) != 2 || list[0].Lines[0].Barcodes[0] != "4600000000001" {
		t.Fatalf("Changes = %+v, %v; want the lines with their barcodes", list, err)
	}

	for _, c := range r.callsTo(t, key, "/offer-mappings") {
		if c.Method != "POST" {
			t.Errorf("a request of the offers by %s", c.Method)
		}
	}

	// The line's articles are named whole: no page token and no limit with them (the description of offerIds).
	calls := r.callsTo(t, key, "/offer-mappings")
	if len(calls) != 2 || calls[0].Query != "limit=100" || calls[1].Query != "" {
		t.Fatalf("the requests of the offers: %+v, want the catalogue's page of 100 and then the articles named, whole", calls)
	}
}
