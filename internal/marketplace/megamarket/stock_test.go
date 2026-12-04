package megamarket_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/prankyman/wyo/internal/marketplace"
)

func TestTheStockOfAPlaceIsItsAvailableStockAndTheSellersNumberInItsOwnWords(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	conn := r.conn(t, key)

	for i := range 150 {
		r.control(t, key, "/__control/stock", map[string]any{
			"locationId": placeNorthID, "offerId": fmt.Sprintf("ART-%03d", i), "remainQuantity": i, "sourceQuantity": i + 1,
		})
	}

	rows, err := r.adapter.SellerStock(t.Context(), conn, marketplace.Warehouse{Number: placeNorthID, Name: "Север"}, nil)
	if err != nil || len(rows) != 150 || len(r.calls(t, key, "/stock/get")) != 2 {
		t.Fatalf("SellerStock: %d rows, %d calls, %v; want 150 rows in two pages", len(rows), len(r.calls(t, key, "/stock/get")), err)
	}

	byProduct := map[string]marketplace.StockRow{}
	for _, row := range rows {
		byProduct[row.Product] = row
	}

	zero, some := byProduct["ART-000"], byProduct["ART-042"]
	if zero.Available == nil || *zero.Available != 0 || some.Available == nil || *some.Available != 42 || some.Other["sourceQuantity"] != 43 ||
		some.Total != nil || some.Reserved != nil || some.Warehouse != placeNorthID || some.WarehouseName != "Север" {
		t.Fatalf("the rows %+v and %+v", zero, some)
	}

	if _, ok := byProduct["ART-150"]; ok {
		t.Fatal("a product the answer left out has a row")
	}
}

func TestAPlaceWhoseStockMegamarketRefusesIsNotGivenAndAnUnknownPlaceIsARefusal(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, func(s setup) { s["stockRefused"] = []any{placeShop} })
	conn := r.conn(t, key)

	if _, err := r.adapter.SellerStock(t.Context(), conn, marketplace.Warehouse{Number: "91"}, nil); !errors.Is(err, marketplace.ErrPlaceNotGiven) {
		t.Fatalf("a refused place: %v, want ErrPlaceNotGiven", err)
	}

	_, err := r.adapter.SellerStock(t.Context(), conn, marketplace.Warehouse{Number: "no-such-place"}, nil)

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != "request_refused" || refusal.Words() == "" {
		t.Fatalf("a place Мегамаркет does not know: %v (%+v)", err, refusal)
	}

	own, ownErr := r.adapter.OwnStock(t.Context(), conn, nil)
	places, placesErr := r.adapter.OwnWarehouses(t.Context(), conn)

	if own != nil || ownErr != nil || places != nil || placesErr != nil {
		t.Fatalf("Мегамаркет's own warehouses: %+v %v, %+v %v; want none", own, ownErr, places, placesErr)
	}
}
