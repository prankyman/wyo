package sync_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
	fakeyandex "github.com/prankyman/wyo/internal/fakes/yandex"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/yandex"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// TestAnHourAtFullLoadOf500YandexMarketOrdersNeverExceedsItsLimits is rule R5's budget test for Яндекс Маркет (Plan 7,
// sections C.6 and F): an account of 500 open orders for a made-up hour, ten of them changing every minute, each change
// notified and read at once, beside the safety read every 15 minutes, against the fake Яндекс Маркет's own arithmetic of
// its hourly limits (YMC §5). The fake never answers 420, and the orders' method stays far inside its 10 000 an hour.
//
// Widened by plan 9 (section E): the account also holds 10 000 offers, each in stock at its seller's warehouse and at one
// warehouse of Яндекс Маркет's own (a shop of FBY), and the engine reads the catalogue every hour (100 requests of 100 offers,
// the whole of the minute's 100), the stock of both places every 30 minutes (100 requests of 100 offers at the seller's
// warehouse, among the 500 a minute, and 100 of the shop of FBY, counted by products, 100 000 a minute) and the warehouses'
// lists, getPagedWarehouses and getFulfillmentWarehouses, at their 100 requests an hour.
//
// Widened by plan 10 (section H): the engine's sales job also runs every 30 minutes, reading getOrdersStats and getReturns of
// the shop, and the account's orders are delivered and returned in the hour: ten of the orders that changed in the tenth minute
// and ten of those of the twentieth are delivered, five of each lot are returned a minute later, and each return is notified
// (ORDER_RETURN_CREATED) and read at once by getReturn. The fake never answers 420, and each of the three methods stays far inside
// its hourly limit: getOrdersStats 10 000, getReturns 5 000, getReturn 7 000.
func TestAnHourAtFullLoadOf500YandexMarketOrdersNeverExceedsItsLimits(t *testing.T) {
	t.Parallel()

	kit := synckit.NewInProcess(t, func(clk *clock.Fixed) http.Handler {
		return fakeyandex.New(fakeyandex.Options{Clock: clk, Delay: fakekit.ClockDelayer{Clock: clk}}).Handler()
	})

	adapter := yandex.New(yandex.Options{TestBase: kit.URL, Clock: kit.Clock})
	engine, _ := kit.Engine(t, adapter)
	account, key := yandexAccount(t, kit, adapter, "budget")
	yandexCatalogue(t, yandexControl(kit, key), hourProducts)

	ids := yandexOrders(t, kit, key, 500)
	ctx := t.Context()

	if err := engine.RunWarehouses(ctx); err != nil {
		t.Fatalf("RunWarehouses: %v", err)
	}

	end := kit.Clock.Now().Add(time.Hour)
	nextProducts, nextStock, nextSales := kit.Clock.Now(), kit.Clock.Now(), kit.Clock.Now()

	var delivered []int64

	returned := 0

	for minute := 0; kit.Clock.Now().Before(end); minute++ {
		if !kit.Clock.Now().Before(nextSales) {
			if err := engine.RunSales(ctx); err != nil {
				t.Fatalf("RunSales: %v", err)
			}

			nextSales = nextSales.Add(30 * time.Minute)
		}

		if !kit.Clock.Now().Before(nextProducts) {
			if err := engine.RunProducts(ctx); err != nil {
				t.Fatalf("RunProducts: %v", err)
			}

			nextProducts = nextProducts.Add(time.Hour)
		}

		if !kit.Clock.Now().Before(nextStock) {
			if err := engine.RunStock(ctx); err != nil {
				t.Fatalf("RunStock: %v", err)
			}

			nextStock = nextStock.Add(30 * time.Minute)
		}

		changed := ids[(minute*10)%500 : (minute*10)%500+10]

		for _, id := range changed {
			if err := yandexControl(kit, key).Do(ctx, http.MethodPost, "/__control/orders/status", map[string]any{
				"order_id": id, "status": "PROCESSING", "substatus": []string{"READY_TO_SHIP", "STARTED"}[minute%2],
			}, nil); err != nil {
				t.Fatalf("status: %v", err)
			}
		}

		notified(t, kit, account.ID, changed...)

		// The orders of the tenth and twentieth minutes change no more in the hour, so they are delivered after their change.
		if minute == 10 || minute == 20 {
			yandexDelivered(t, kit, key, changed...)

			delivered = append(delivered, changed...)
		}

		if minute == 11 || minute == 21 {
			returns := yandexReturned(t, kit, key, delivered[len(delivered)-10:len(delivered)-5]...)
			notifiedReturns(t, kit, account.ID, returns...)

			returned += len(returns)
		}

		if err := engine.ReadNotified(ctx); err != nil {
			t.Fatalf("ReadNotified: %v", err)
		}

		if err := engine.RunChangesDue(ctx); err != nil {
			t.Fatalf("RunChangesDue: %v", err)
		}

		kit.Clock.Advance(time.Minute)
	}

	calls, err := yandexControl(kit, key).Calls(ctx)
	if err != nil {
		t.Fatalf("Calls: %v", err)
	}

	orders := 0

	for _, c := range calls {
		if c.Status == 420 {
			t.Fatalf("the fake answered 420 at %v after %d requests: a limit of Яндекс Маркет was exceeded", c.At, c.Sequence)
		}

		if c.Path == "/v1/businesses/7001/orders" {
			orders++
		}
	}

	kept, err := kit.Store.Read().CountOrderViews(ctx, store.OrderFilter{AccountID: account.ID})
	if err != nil || kept != 500 || orders < 60 || orders > 1000 {
		t.Fatalf("%d orders kept, %d requests of the orders' method in the hour; want the 500 kept, a reading a minute and "+
			"the safety reads, far inside 10 000", kept, orders)
	}

	// The catalogue was read once, whole: 100 requests of 100 offers (the minute's whole 100) and the one request that names the
	// orders' lines. Each of the two readings of the stock asked 100 requests of 100 offers of the seller's warehouse and 100 of
	// the shop of FBY. The names of Яндекс Маркет's own warehouses, and the two lists of the seller's warehouses, once each.
	for path, want := range map[string]int{
		"/v2/businesses/7001/offer-mappings": 100 + 1, "/v3/businesses/7001/offers/stocks": 2 * 100, "/v2/campaigns/5002/offers/stocks": 2 * 100,
		"/v2/warehouses": 1, "/v2/businesses/7001/warehouses": 1, "/v3/businesses/7001/warehouses": 1,
	} {
		if got := callsTo(calls, path); got != want {
			t.Errorf("%s was asked %d times in the hour, want %d", path, got, want)
		}
	}

	storedStock(t, kit, account.ID, hourProducts, map[string]int{"seller 301": hourProducts, "own 9001": hourProducts})

	// What the sales job and the notified returns asked, each far inside its hourly limit. getOrdersStats: the first reading's
	// quick list and its first window of the history each page the 500 orders by two hundred (3 + 3), the second reading's quick
	// list does (3) and its window, the month before, is one empty page (1). getReturns: one page for the quick list and one for the
	// window at each of the two readings. getReturn: once for each of the 10 returns notified, none twice.
	for _, want := range []struct {
		method string
		got    int
		asked  int
		limit  int
	}{
		{"getOrdersStats", callsTo(calls, "/v2/campaigns/5001/stats/orders"), 3 + 3 + 3 + 1, 10000},
		{"getReturns", callsTo(calls, "/v2/campaigns/5001/returns"), 2 + 2, 5000},
		{"getReturn", oneReturnCalls(calls), returned, 7000},
	} {
		if want.got != want.asked || want.got > want.limit {
			t.Errorf("%s was asked %d times in the hour, want %d and at most %d", want.method, want.got, want.asked, want.limit)
		}
	}

	// The 20 orders delivered before the second reading are 20 sales, and the 10 returns are 10 records of returns, each once
	// whether the notification or the second reading's list read it first.
	list, err := kit.Store.Read().SalesOfDays(ctx, "2000-01-01", "2100-01-01")
	if err != nil {
		t.Fatalf("SalesOfDays: %v", err)
	}

	kinds := map[string]int{}
	for _, s := range list {
		kinds[s.Kind]++
	}

	if len(list) != 30 || kinds[string(marketplace.SaleSold)] != 20 || kinds[string(marketplace.SaleReturned)] != 10 || returned != 10 {
		t.Fatalf("%d sales stored %v, %d returns made; want 20 sold and 10 returned, each once", len(list), kinds, returned)
	}
}

// oneReturnCalls counts the calls of getReturn, which names an order and a return of it.
func oneReturnCalls(calls []fakekit.Call) int {
	n := 0

	for _, c := range calls {
		if strings.Contains(c.Path, "/orders/") && strings.Contains(c.Path, "/returns/") {
			n++
		}
	}

	return n
}
