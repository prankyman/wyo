package sync_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
	fakeozon "github.com/prankyman/wyo/internal/fakes/ozon"
	"github.com/prankyman/wyo/internal/marketplace"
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
//
// Widened by plan 10 (section H): at each reading the engine's sales job also runs, beside the orders and the stock. The fake
// holds, for each reading, 120 FBS postings delivered, 120 FBO postings delivered and 120 returns made since the one before, and,
// from 10 days before the hour, 5 of each. The job reads the quick lists (the FBS postings, the FBO postings of the last 30 days
// and the returns, in pages of a hundred postings), one window of the history, and, at the first reading only, the FBO postings of
// the last 90 days: the daily reading. The fake never answers 429, the sales job asks each list as often as the readings make
// it, and every record is stored once.
//
// Widened by plan 11 (section E): the engine's money job also wakes every 10 minutes, as it does, six times in the hour. The first
// wake reads the 14 recent days of accruals, the names of the accrual types and the three balances of the control totals (October
// takes two requests of at most 30 days, November one), and starts the history of 12 months, listed with no request; each wake,
// the first included, reads 14 days of the history, a day a request, the newest first. The fake holds one accrual of a fee for
// each of the 90 days up to the one of the hour, so each request of a day gives one accrual and no second page. The fake never
// answers 429 to them beside the postings, the money job asked the accruals of 14 + 6 * 14 = 98 days (the 14 recent days are the
// first 14 of the history too, read again) and stored 84 days, each with its one charge.
//
// Widened by plan 14 (section G): each reading of the stock also reads the goods on their way in Ozon's analytics of stock
// (/v1/analytics/stocks), 100 SKUs a request — 100 requests for the 10 000 products, still inside the 50 requests a second.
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
	ozonSold(t, kit, key, "30000000", 5, kit.Clock.Now().Add(-10*24*time.Hour))
	ozonAccrualDays(t, kit, key, 90)

	if err := engine.RunWarehouses(t.Context()); err != nil {
		t.Fatalf("RunWarehouses: %v", err)
	}

	end := kit.Clock.Now().Add(time.Hour)
	nextProducts := kit.Clock.Now()

	readings, wakes := 0, 0
	salesAsked := map[string]int{}

	for kit.Clock.Now().Before(end) {
		ozonSold(t, kit, key, fmt.Sprintf("4000000%d", readings), 120, kit.Clock.Now())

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

		before := soldCalls(t, kit, key)

		if err := engine.RunSales(t.Context()); err != nil {
			t.Fatalf("RunSales: %v", err)
		}

		after := soldCalls(t, kit, key)
		for path, n := range after {
			salesAsked[path] += n - before[path]
		}

		readings++

		for range 3 {
			if err := engine.RunMoney(t.Context()); err != nil {
				t.Fatalf("RunMoney: %v", err)
			}

			wakes++

			kit.Clock.Advance(10 * time.Minute)
		}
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
	// order's lines). Each of the two readings of the stock asked 10 pages of the seller's warehouse and 10 of Ozon's, and the
	// analytics of stock for the goods on their way by 100 SKUs (Plan 14).
	for path, want := range map[string]int{
		"/v3/product/list": 12, "/v3/product/info/list": 11, "/v1/product/info/warehouse/stocks": 2 * 10,
		"/v1/product/info/stocks-by-warehouse/fbo": 2 * 10, "/v1/warehouse/ozon/list": 1, "/v1/analytics/stocks": 2 * hourProducts / 100,
	} {
		if got := callsTo(calls, path); got != want {
			t.Errorf("%s was asked %d times in the hour, want %d", path, got, want)
		}
	}

	storedStock(t, kit, account.ID, hourProducts, map[string]int{"seller 1001": hourProducts, "own 2001": hourProducts})

	// What the sales job alone asked, counted around each of its runs (the orders' reading asks the FBO list too). The first run
	// began the history at the moment it started, after the orders' 500 requests had moved the made-up clock on, so the 120 postings
	// and 120 returns made before it lie before that moment: the quick lists find none of them (one empty page of each), and the
	// history's first window finds them, the postings in two pages of a hundred. The second run's quick lists find the 120 made
	// since: two pages of FBS postings, three of FBO postings (the 245 delivered of the last 30 days) and one of returns, and its
	// window, the month before, is empty (one page). The daily reading of the FBO postings of 90 days, at the first run only,
	// is two pages of the 125.
	for path, want := range map[string]int{
		"/v4/posting/fbs/list": (1 + 2) + (2 + 1), "/v3/posting/fbo/list": (2 + 2 + 2) + (3 + 1), "/v1/returns/list": (1 + 1) + (1 + 1),
	} {
		if got := salesAsked[path]; got != want {
			t.Errorf("the sales job asked %s %d times in the hour, want %d", path, got, want)
		}
	}

	// What the money job asked beside them, 6 wakes in the hour: no request for the lists of days, the days one request each, the
	// names once, the balances of the two months once.
	for path, want := range map[string]int{
		"/v1/finance/accrual/by-day": 14 + 6*14, "/v1/finance/accrual/types": 1, "/v1/finance/balance": 3,
	} {
		if got := callsTo(calls, path); got != want {
			t.Errorf("the money job asked %s %d times in the hour, want %d", path, got, want)
		}
	}

	if documents, err := kit.Store.Read().MoneyDocumentsOfAccount(t.Context(), account.ID); err != nil || wakes != 6 || len(documents) != 6*14 {
		t.Fatalf("%d money documents stored (%v) after %d wakes, want the 84 days of the history, the recent 14 among them", len(documents), err, wakes)
	}

	// Each posting delivered and each return is one record: 5 and 120 and 120 of each of the three kinds, 735 in all, none twice
	// (the postings the quick list and the daily reading find again are the same records).
	if stored, err := kit.Store.Read().CountSalesOfAccount(t.Context(), account.ID); err != nil || stored != 3*(5+120+120) {
		t.Fatalf("%d sales stored (%v), want %d: the FBS postings, the FBO postings and the returns, each once", stored, err, 3*(5+120+120))
	}
}

// ozonAccrualDays makes the fake Ozon hold one accrual of a fee for each of the days up to the one the clock stands in (the
// days of Ozon are UTC days) and the days before it, n days in all.
func ozonAccrualDays(t *testing.T, kit *synckit.Kit, key marketplace.Key, n int) {
	t.Helper()

	today := kit.Clock.Now().UTC()
	accruals := make([]map[string]any, 0, n)

	for i := range n {
		day := today.AddDate(0, 0, -i).Format(time.DateOnly)
		accruals = append(accruals, map[string]any{
			"date": day, "unit_number": "fee-" + day, "accrued_category": "NON_ITEM",
			"non_item_fee": map[string]any{"type_id": 301, "accrued": map[string]any{"amount": "-100.00"}},
		})
	}

	if err := fakekit.NewControl(kit.URL+"/api-seller.ozon.ru", key["api_key"], kit.HTTP).Do(
		t.Context(), http.MethodPost, "/__control/accruals", map[string]any{"accruals": accruals}, nil); err != nil {
		t.Fatalf("accruals: %v", err)
	}
}

// soldCalls counts the calls of the fake Ozon at the three lists the sales are read from: the FBS postings, the FBO postings and
// the returns.
func soldCalls(t *testing.T, kit *synckit.Kit, key marketplace.Key) map[string]int {
	t.Helper()

	calls, err := fakekit.NewControl(kit.URL+"/api-seller.ozon.ru", key["api_key"], kit.HTTP).Calls(t.Context())
	if err != nil {
		t.Fatalf("Calls: %v", err)
	}

	out := map[string]int{}
	for _, path := range []string{"/v4/posting/fbs/list", "/v3/posting/fbo/list", "/v1/returns/list"} {
		out[path] = callsTo(calls, path)
	}

	return out
}
