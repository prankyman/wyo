package sync_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
	fakeozon "github.com/prankyman/wyo/internal/fakes/ozon"
	"github.com/prankyman/wyo/internal/marketplace/ozon"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// TestAnHourOfReadingsOf500OzonPostingsNeverExceedsOzonsLimit is rule R5's budget test for Ozon (plan 5, section F):
// the engine reads an account of 500 open FBS postings at this plan's periods (every 30 minutes) for a made-up hour,
// against the fake Ozon's own arithmetic of «50 запросов в секунду с одного Client ID». Each reading asks every posting's
// state one by one, 500 requests in a burst of 50 and one every 20 milliseconds after it; the fake never answers 429.
//
// Widened by plan 9 (section E): the same account holds 10 000 products, each in stock at its seller's warehouse and at one
// warehouse of Ozon's, and the engine reads the catalogue every hour and the stock of both places every 30 minutes beside the
// orders: 10 pages of 1000 numbers and 10 of 1000 details for the catalogue, and for each reading of the stock 10 pages of the
// seller's warehouse and 10 of Ozon's, still inside the 50 requests a second.
func TestAnHourOfReadingsOf500OzonPostingsNeverExceedsOzonsLimit(t *testing.T) {
	t.Parallel()

	kit := synckit.NewInProcess(t, func(clk *clock.Fixed) http.Handler {
		return fakeozon.New(fakeozon.Options{Clock: clk, Delay: fakekit.ClockDelayer{Clock: clk}}).Handler()
	})

	adapter := ozon.New(ozon.Options{TestBase: kit.URL, Clock: kit.Clock})
	engine, _ := kit.Engine(t, adapter)
	account, key := ozonAccount(t, kit, adapter, "budget")
	ozonPostings(t, kit, key, 500)
	ozonCatalogue(t, fakekit.NewControl(kit.URL+"/api-seller.ozon.ru", key["api_key"], kit.HTTP), hourProducts)

	if err := engine.RunWarehouses(t.Context()); err != nil {
		t.Fatalf("RunWarehouses: %v", err)
	}

	end := kit.Clock.Now().Add(time.Hour)
	nextProducts := kit.Clock.Now()

	readings := 0

	for kit.Clock.Now().Before(end) {
		if !kit.Clock.Now().Before(nextProducts) {
			if err := engine.RunProducts(t.Context()); err != nil {
				t.Fatalf("RunProducts: %v", err)
			}

			nextProducts = nextProducts.Add(time.Hour)
		}

		if err := engine.RunOrders(t.Context()); err != nil {
			t.Fatalf("RunOrders: %v", err)
		}

		if err := engine.RunStock(t.Context()); err != nil {
			t.Fatalf("RunStock: %v", err)
		}

		readings++
		kit.Clock.Advance(30 * time.Minute)
	}

	calls, err := fakekit.NewControl(kit.URL+"/api-seller.ozon.ru", key["api_key"], kit.HTTP).Calls(t.Context())
	if err != nil {
		t.Fatalf("Calls: %v", err)
	}

	states := 0

	for _, c := range calls {
		if c.Status == http.StatusTooManyRequests {
			t.Fatalf("the fake answered 429 at %v after %d requests: Ozon's limit was exceeded", c.At, c.Sequence)
		}

		if c.Path == "/v3/posting/fbs/get" {
			states++
		}
	}

	open, err := kit.Store.Read().CountOrderViews(t.Context(), store.OrderFilter{AccountID: account.ID, State: "new"})
	if err != nil || open != 500 || readings != 2 || states != 2*500 {
		t.Fatalf("%d open orders, %d readings, %d states asked; want the 500 read and their states asked at each of two readings", open, readings, states)
	}

	// The catalogue was read once, whole: 10 pages of 1000 products, the page after them that is empty and ends the pass of the
	// products «ALL», and the pass of the archived ones with its one page; 10 pages of details (and the one request that names an
	// order's lines). Each of the two readings of the stock asked 10 pages of the seller's warehouse and 10 of Ozon's.
	for path, want := range map[string]int{
		"/v3/product/list": 12, "/v3/product/info/list": 11, "/v1/product/info/warehouse/stocks": 2 * 10,
		"/v1/product/info/stocks-by-warehouse/fbo": 2 * 10, "/v1/warehouse/ozon/list": 1,
	} {
		if got := callsTo(calls, path); got != want {
			t.Errorf("%s was asked %d times in the hour, want %d", path, got, want)
		}
	}

	storedStock(t, kit, account.ID, hourProducts, map[string]int{"seller 1001": hourProducts, "own 2001": hourProducts})
}
