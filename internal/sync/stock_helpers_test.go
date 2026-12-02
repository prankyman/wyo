package sync_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// hourProducts is how many products the hour tests of rule R5 read: the plan's 10 000 sizes, products or offers.
const hourProducts = 10_000

// sellerWarehouses are the three warehouses of a seller at the fake Wildberries in the hour test.
var sellerWarehouses = []int64{1001, 1002, 1003}

// wildberriesCatalogue sets the fake Wildberries behind control up with the seller's three warehouses and n products of one
// size each, every size in stock at every warehouse of the seller and in one warehouse of Wildberries' own. The fake's own
// numbers and the products' article and name tell one product from another.
func wildberriesCatalogue(t *testing.T, control *fakekit.Control, n int) {
	t.Helper()

	warehouses := make([]map[string]any, 0, len(sellerWarehouses))
	for i, id := range sellerWarehouses {
		warehouses = append(warehouses, map[string]any{
			"id": id, "name": fmt.Sprintf("Склад продавца %d", i+1), "office_id": 2001, "cargo_type": 1, "delivery_type": 1,
		})
	}

	controlDo(t, control, "/__control/setup", map[string]any{"warehouses": warehouses}, nil)

	for i := range n {
		var made struct {
			ChrtID uint64 `json:"chrt_id"`
		}

		controlDo(t, control, "/__control/products", map[string]any{
			"article": fmt.Sprintf("ART-%05d", i), "title": fmt.Sprintf("Товар %05d", i), "tech_size": "M", "skus": []string{fmt.Sprintf("46%011d", i)},
		}, &made)

		for _, id := range sellerWarehouses {
			controlDo(t, control, "/__control/stocks", map[string]any{"warehouse_id": id, "chrt_id": made.ChrtID, "amount": i%50 + 1}, nil)
		}

		controlDo(t, control, "/__control/wb-stock", map[string]any{
			"chrt_id": made.ChrtID, "warehouse_id": 507, "warehouse_name": "Коледино", "region_name": "Центральный",
			"quantity": i%40 + 1, "in_way_to_client": i % 3, "in_way_from_client": i % 2,
		}, nil)
	}
}

// ozonCatalogue sets the fake Ozon behind control up with n products (the first one the SHIRT of ozonAccount, so its
// postings stay valid), every product in stock at the seller's warehouse 1001 and in one warehouse of Ozon's own. The
// fake numbers its products from 1 000 001 in the order given.
func ozonCatalogue(t *testing.T, control *fakekit.Control, n int) {
	t.Helper()

	products := make([]map[string]any, 0, n)

	for i := range n {
		offer, name := fmt.Sprintf("ART-%05d", i), fmt.Sprintf("Товар %05d", i)
		if i == 0 {
			offer, name = "SHIRT", "Рубашка"
		}

		products = append(products, map[string]any{"sku": 2001 + i, "offer_id": offer, "name": name, "barcodes": []string{fmt.Sprintf("46%011d", i)}})
	}

	controlDo(t, control, "/__control/setup", map[string]any{"products": products}, nil)

	for i := range n {
		id := 1_000_001 + i

		controlDo(t, control, "/__control/stock/seller", map[string]any{"warehouse_id": 1001, "product_id": id, "present": i%50 + 5, "reserved": i % 5}, nil)
		controlDo(t, control, "/__control/stock/ozon", map[string]any{
			"warehouse_id": 2001, "name": "Хоругвино", "product_id": id, "present": i%40 + 3, "reserved": i % 3,
		}, nil)
	}
}

// yandexCatalogue sets the fake Яндекс Маркет behind control up with a shop of FBS (5001) and one of FBY (5002) and n
// products (the first one the SHIRT of yandexAccount, so its orders stay valid), every product in stock at the seller's
// warehouse 301 and in one warehouse of Яндекс Маркет's own, read at the shop of FBY.
func yandexCatalogue(t *testing.T, control *fakekit.Control, n int) {
	t.Helper()

	offers := make([]map[string]any, 0, n)

	for i := range n {
		offer, name := fmt.Sprintf("ART-%05d", i), fmt.Sprintf("Товар %05d", i)
		if i == 0 {
			offer, name = "SHIRT", "Рубашка"
		}

		offers = append(offers, map[string]any{"offer_id": offer, "name": name, "barcodes": []string{fmt.Sprintf("46%011d", i)}})
	}

	controlDo(t, control, "/__control/setup", map[string]any{
		"campaigns": []map[string]any{
			{"id": 5001, "name": "shop.test", "placement_type": "FBS"}, {"id": 5002, "name": "fby.shop.test", "placement_type": "FBY"},
		},
		"offers": offers,
	}, nil)

	for i, o := range offers {
		controlDo(t, control, "/__control/stock", map[string]any{
			"warehouse_id": 301, "offer_id": o["offer_id"], "stocks": map[string]int{"AVAILABLE": i%50 + 2, "FREEZE": i % 4, "FIT": i%50 + 2 + i%4},
		}, nil)
		controlDo(t, control, "/__control/stock/own", map[string]any{
			"campaign_id": 5002, "warehouse_id": 9001, "warehouse_name": "Яндекс Маркет Тарасовка", "offer_id": o["offer_id"],
			"stocks": map[string]int{"AVAILABLE": i%40 + 1, "QUARANTINE": i % 2},
		}, nil)
	}
}

// controlDo makes one control call that must succeed.
func controlDo(t *testing.T, control *fakekit.Control, path string, in, out any) {
	t.Helper()

	if err := control.Do(t.Context(), http.MethodPost, path, in, out); err != nil {
		t.Fatalf("control %s %v: %v", path, in, err)
	}
}

// callsTo counts the calls a fake received at a path.
func callsTo(calls []fakekit.Call, path string) int {
	n := 0

	for _, c := range calls {
		if c.Path == path {
			n++
		}
	}

	return n
}

// storedStock fails unless the kit's database holds exactly the products and the rows of stock an account's readings made:
// products catalogue entries, and for each place named «seller <number>» or «own <number>» that many rows.
func storedStock(t *testing.T, kit *synckit.Kit, account int64, products int, places map[string]int) {
	t.Helper()

	catalogue, err := kit.Store.Read().Products(t.Context(), account)
	if err != nil {
		t.Fatalf("Products: %v", err)
	}

	rows, err := kit.Store.Read().AllStock(t.Context())
	if err != nil {
		t.Fatalf("AllStock: %v", err)
	}

	got := map[string]int{}

	for _, r := range rows {
		if r.AccountID != account {
			continue
		}

		side := "seller"
		if r.Own {
			side = "own"
		}

		got[side+" "+r.Warehouse]++
	}

	if len(catalogue) != products || fmt.Sprint(got) != fmt.Sprint(places) {
		t.Fatalf("%d products and stock %v kept; want %d products and stock %v", len(catalogue), got, products, places)
	}
}
