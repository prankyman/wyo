package ozon_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/prankyman/wyo/internal/marketplace"
)

// readCatalogue reads the whole catalogue page by page and gives the products and how many pages it took.
func readCatalogue(t *testing.T, r *rig, conn marketplace.Conn) ([]marketplace.Product, int) {
	t.Helper()

	var (
		all   []marketplace.Product
		mark  string
		pages int
	)

	for range 50 {
		page, err := r.adapter.Products(t.Context(), conn, mark)
		if err != nil {
			t.Fatalf("Products from %q: %v", mark, err)
		}

		pages++
		all = append(all, page.Products...)
		mark = page.Mark

		if page.Done {
			return all, pages
		}
	}

	t.Fatal("the catalogue did not end in 50 pages")

	return nil, 0
}

func TestTheCatalogueIsReadWholeInPagesWithTheDetailsOfEveryProductArchivedOnesIncluded(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, func(s setup) {
		s["product_page"] = 2
		s["products"] = []map[string]any{
			{"sku": 3001, "offer_id": "ONE", "name": "Один", "barcodes": []string{"4600000000011", "OZN1"}},
			{"sku": 3002, "offer_id": "TWO", "name": "Два"},
			{"sku": 3003, "offer_id": "THREE", "name": "Три", "barcodes": []string{"4600000000033"}},
			{"sku": 3004, "offer_id": "FOUR", "name": "Четыре", "archived": true},
			{"sku": 3005, "offer_id": "FIVE", "name": "Пять"},
		}
	})

	all, pages := readCatalogue(t, r, r.conn(t, key))

	// The fake numbers the products from 1000001 in the order they are set up.
	want := []marketplace.Product{
		{Number: "1000001", Card: "3001", Article: "ONE", Name: "Один", Barcodes: []string{"4600000000011", "OZN1"}},
		{Number: "1000002", Card: "3002", Article: "TWO", Name: "Два", Barcodes: []string{}},
		{Number: "1000003", Card: "3003", Article: "THREE", Name: "Три", Barcodes: []string{"4600000000033"}},
		{Number: "1000005", Card: "3005", Article: "FIVE", Name: "Пять", Barcodes: []string{}},
		{Number: "1000004", Card: "3004", Article: "FOUR", Name: "Четыре", Barcodes: []string{}, Archived: true},
	}

	if len(all) != len(want) {
		t.Fatalf("%d products: %+v, want %d", len(all), all, len(want))
	}

	for i, w := range want {
		g := all[i]
		if g.Number != w.Number || g.Card != w.Card || g.Article != w.Article || g.Name != w.Name || g.Archived != w.Archived ||
			!slices.Equal(g.Barcodes, w.Barcodes) {
			t.Errorf("product %d is %+v, want %+v", i, g, w)
		}
	}

	// Four live products on two pages of two and an empty page after them, then the archived product and the empty page after it.
	if pages != 5 {
		t.Errorf("the catalogue took %d pages, want 5", pages)
	}
}

func TestACataloguePageAsksTheDetailsOfItsProductsOnceAndNotTheTotalOfTheList(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	conn := r.conn(t, key)

	all, _ := readCatalogue(t, r, conn)

	if len(all) != 3 {
		t.Fatalf("%d products, want the three of the default key", len(all))
	}

	// Three live products and none archived: the list is asked for the live ones (the page and the empty page after it) and for
	// the archived (an empty page); the details only for the one page that holds products.
	if got := r.callsTo(t, key, "/v3/product/list"); got != 3 {
		t.Errorf("/v3/product/list asked %d times, want 3", got)
	}

	if got := r.callsTo(t, key, "/v3/product/info/list"); got != 1 {
		t.Errorf("/v3/product/info/list asked %d times, want 1", got)
	}
}

func TestAKeyWithoutALevelTheCatalogueNeedsReadsNothingAndAsksNobody(t *testing.T) {
	t.Parallel()

	for _, missing := range []string{"product_list", "product"} {
		t.Run(missing, func(t *testing.T) {
			t.Parallel()

			r := newRig(t)
			key := r.key(t)

			page, err := r.adapter.Products(t.Context(), r.conn(t, key, missing), "")
			if err != nil || len(page.Products) != 0 || !page.Done {
				t.Fatalf("Products = %+v, %v; want an empty last page", page, err)
			}

			if calls := r.callsTo(t, key, "/v3/product/list") + r.callsTo(t, key, "/v3/product/info/list"); calls != 0 {
				t.Errorf("%d calls were made for a catalogue the key may not read", calls)
			}
		})
	}
}

func TestAKeyOzonRefusesTheCatalogueForAfterItsRolesAllowedReadsAnEmptyLastPage(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	// The roles list the warehouses only: the connection says nothing is missing, so the list is asked, and Ozon's refusal
	// «missing a required role» ends the catalogue with no products and no error.
	key := r.key(t, func(s setup) {
		s["roles"] = []map[string]any{{"name": "Custom", "methods": []string{"/v2/warehouse/list"}}}
	})

	page, err := r.adapter.Products(t.Context(), r.conn(t, key), "")
	if err != nil || len(page.Products) != 0 || !page.Done {
		t.Fatalf("Products = %+v, %v; want an empty last page", page, err)
	}

	if got := r.callsTo(t, key, "/v3/product/list"); got != 1 {
		t.Errorf("/v3/product/list asked %d times, want once", got)
	}
}

func TestTheCatalogueOfAKeyOzonDeactivatedEndsInOzonsRefusalNotInAnEmptyCatalogue(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, func(s setup) { s["key_state"] = "deactivated" })

	page, err := r.adapter.Products(t.Context(), r.conn(t, key), "")

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || len(page.Products) != 0 || page.Done {
		t.Fatalf("Products = %+v, %v; want Ozon's refusal, so that the catalogue is not taken as empty", page, err)
	}
}

func TestACataloguePageMarkTheAdapterDidNotGiveIsRefusedBeforeOzonIsAsked(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)

	page, err := r.adapter.Products(t.Context(), r.conn(t, key), "not-a-mark")
	if err == nil || len(page.Products) != 0 || page.Done {
		t.Fatalf("Products = %+v, %v; want the mark refused", page, err)
	}

	if got := r.callsTo(t, key, "/v3/product/list"); got != 0 {
		t.Errorf("/v3/product/list asked %d times for a mark the adapter never gave", got)
	}
}

func TestThatTheCatalogueAndTheLinesOfAnOrderAreNamedByTheOneReadingOfTheProductsDetails(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	conn := r.conn(t, key)

	readCatalogue(t, r, conn)
	r.posting(t, key, "11111111-0001-1", warehouseFBS, product(2001, "SHIRT", 1))

	orders, err := r.adapter.NewOrders(t.Context(), conn)
	if err != nil || len(orders) != 1 || len(orders[0].Lines) != 1 || !slices.Equal(orders[0].Lines[0].Barcodes, []string{"4600001"}) {
		t.Fatalf("NewOrders = %+v, %v; want the line with the barcode the details gave", orders, err)
	}

	// The same route, /v3/product/info/list, served both: the catalogue by the numbers of its products, the line by its SKU.
	if got := r.callsTo(t, key, "/v3/product/info/list"); got != 2 {
		t.Errorf("/v3/product/info/list asked %d times, want 2 (the catalogue's page, the order's line)", got)
	}
}
