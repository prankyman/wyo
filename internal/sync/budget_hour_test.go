package sync_test

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
	fakewb "github.com/prankyman/wyo/internal/fakes/wildberries"
	"github.com/prankyman/wyo/internal/marketplace/wildberries"
	"github.com/prankyman/wyo/internal/sync"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// TestAnHourAtFullLoadNeverExceedsWildberriesBudget is rule R5's budget test (plan 3 section F): the engine's caller
// sends the seller-warehouse methods of one account as fast as its budget allows for a made-up hour, every second request
// one that Wildberries refuses with a 400 (which costs ten), against the fake Wildberries' own arithmetic of the limit
// (300 a minute, 200 milliseconds apart, 20 at once). The fake never answers 429, and the budget is used to the full.
//
// Widened by plan 10 (section H): the engine's caller also sends the sales list (the statistics host's own limit group, one
// request a minute) once a minute beside the orders, as the engine's sales job does. The list is in a group of its own, so it
// changes nothing of the orders' arithmetic above; the fake never answers 429 to it either, and it was asked once for each
// of the hour's 60 minutes and gave the three units sold before the hour, once each.
func TestAnHourAtFullLoadNeverExceedsWildberriesBudget(t *testing.T) {
	t.Parallel()

	kit := synckit.NewInProcess(t, func(clk *clock.Fixed) http.Handler {
		return fakewb.New(fakewb.Options{Clock: clk, Delay: fakekit.ClockDelayer{Clock: clk}}).Handler()
	})

	adapter := wildberries.New(wildberries.Options{TestBase: kit.URL})
	token := fakewb.MakeToken(fakewb.TokenClaims{ID: t.Name(), Seller: fakeSeller, Type: fakewb.TokenPersonal})

	if err := kit.Vault.Put(t.Context(), "account.1.key", token); err != nil {
		t.Fatalf("Vault.Put: %v", err)
	}

	conn := kit.Caller.Conn(sync.Target{Adapter: adapter, AccountID: 1, Job: "orders.new", SecretName: "account.1.key"})
	salesConn := kit.Caller.Conn(sync.Target{Adapter: adapter, AccountID: 1, Job: "sales", SecretName: "account.1.key"})
	end := synckit.Noon().Add(time.Hour)

	control := fakekit.NewControl(kit.URL, token, kit.HTTP)
	for range 3 {
		if err := control.Do(t.Context(), http.MethodPost, "/__control/sales", map[string]any{}, nil); err != nil {
			t.Fatalf("sell: %v", err)
		}
	}

	var sent, refused int

	nextSales, saleMark, soldRows := kit.Clock.Now(), "", 0

	for kit.Clock.Now().Before(end) {
		if !kit.Clock.Now().Before(nextSales) {
			page, err := adapter.Sales(t.Context(), salesConn, saleMark, synckit.Noon().Add(-time.Hour))
			if err != nil {
				t.Fatalf("Sales at %v: %v", kit.Clock.Now(), err)
			}

			saleMark, soldRows = page.Mark, soldRows+len(page.Sales)
			nextSales = nextSales.Add(time.Minute)
		}

		var err error

		if sent%2 == 1 {
			err = refusedRequest(t, conn.Doer, kit.URL)
			refused++
		} else {
			_, err = adapter.NewOrders(t.Context(), conn)
		}

		if err != nil {
			t.Fatalf("request %d at %v: %v", sent+1, kit.Clock.Now(), err)
		}

		sent++
	}

	calls, err := fakekit.NewControl(kit.URL, token, kit.HTTP).Calls(t.Context())
	if err != nil {
		t.Fatalf("Calls: %v", err)
	}

	for _, c := range calls {
		if c.Status == http.StatusTooManyRequests {
			t.Fatalf("the fake answered 429 at %v after %d requests: the budget was exceeded", c.At, c.Sequence)
		}
	}

	if asked := callsTo(calls, statisticsHost+"/api/v1/supplier/sales"); asked != 60 || soldRows != 3 {
		t.Fatalf("the sales list was asked %d times in the hour and gave %d units, want 60 times (once a minute) and the 3 sold", asked, soldRows)
	}

	// The calls that follow are the orders' alone: the sales list is a group of its own and is counted above.
	calls = slices.DeleteFunc(calls, func(c fakekit.Call) bool { return strings.HasPrefix(c.Path, statisticsHost) })

	// The hour's whole budget: a burst of 20 and one request every 200 ms, 18 020 in all; a refused request costs 10
	// («Один запрос с кодами ответов 4XX учитывается как 10 запросов»). The hour's last request, when it is a refused
	// one, leaves the 9 requests it costs beyond its own as a debt the next hour waits out.
	used := (sent - refused) + 10*refused

	carried := 0
	if sent%2 == 0 {
		carried = 9
	}

	if len(calls) != sent || used-carried > 18020 || used < 18000 {
		t.Fatalf("%d requests sent, %d received, %d of the hour's 18 020 used; want all of it used and none exceeded", sent, len(calls), used)
	}
}

// statisticsHost is the first part of the path of a call to the host of the category «Статистика» in the fake Wildberries'
// call log.
const statisticsHost = "/statistics-api.wildberries.ru"

// marketplaceHost is the first part of the path of a call to the host of the category «Маркетплейс» in the fake Wildberries'
// call log: the calls of an in-process kit name their host there.
const marketplaceHost = "/marketplace-api.wildberries.ru"

// TestAnHourOfTheCatalogueAndTheStockOf10000SizesBesideTheOrdersNeverExceedsWildberriesBudget is rule R5's budget test for the
// readings of plan 9 (section E), beside the orders' load of the test above: the same account, and the same orders' requests
// as fast as the budget allows with every second one refused, and on top of them 10 000 sizes on three warehouses of the seller.
// The engine reads the catalogue every hour (the limit of the catalogue's group, 80 a minute 750 milliseconds apart), the stock of
// the three warehouses every 30 minutes (a thousand sizes a request, in the pool of the orders: 300 a minute, an error counted
// as ten) and Wildberries' own warehouses every 30 minutes (the analytics' 3 a minute). The jobs run one after another with the
// orders' requests, so slots of the pool pass unused while a job waits for the catalogue's group: this test asks for no lower
// bound of the pool's use, the test above asks it. The fake never answers 429 and the pool's hour is never overspent.
func TestAnHourOfTheCatalogueAndTheStockOf10000SizesBesideTheOrdersNeverExceedsWildberriesBudget(t *testing.T) {
	t.Parallel()

	kit := synckit.NewInProcess(t, func(clk *clock.Fixed) http.Handler {
		return fakewb.New(fakewb.Options{Clock: clk, Delay: fakekit.ClockDelayer{Clock: clk}}).Handler()
	})

	rig := newEngineRigOn(t, kit)
	account := rig.account(t)
	token := rig.token(account.ID)
	control := fakekit.NewControl(kit.URL, token, kit.HTTP)

	wildberriesCatalogue(t, control, hourProducts)

	conn := kit.Caller.Conn(sync.Target{Adapter: rig.adapter, AccountID: account.ID, Job: "orders.new", SecretName: account.SecretName})
	end := synckit.Noon().Add(time.Hour)
	nextProducts, nextStock := kit.Clock.Now(), kit.Clock.Now()

	job := func(name string, run func(context.Context) error) {
		if err := run(t.Context()); err != nil {
			t.Fatalf("%s at %v: %v", name, kit.Clock.Now(), err)
		}
	}

	job("RunWarehouses", rig.engine.RunWarehouses)

	var sent, refused int

	for kit.Clock.Now().Before(end) {
		if !kit.Clock.Now().Before(nextProducts) {
			job("RunProducts", rig.engine.RunProducts)

			nextProducts = nextProducts.Add(time.Hour)
		}

		if !kit.Clock.Now().Before(nextStock) {
			job("RunStock", rig.engine.RunStock)

			nextStock = nextStock.Add(30 * time.Minute)
		}

		var err error

		if sent%2 == 1 {
			err = refusedRequest(t, conn.Doer, kit.URL)
			refused++
		} else {
			_, err = rig.adapter.NewOrders(t.Context(), conn)
		}

		if err != nil {
			t.Fatalf("request %d at %v: %v", sent+1, kit.Clock.Now(), err)
		}

		sent++
	}

	calls, err := control.Calls(t.Context())
	if err != nil {
		t.Fatalf("Calls: %v", err)
	}

	for _, c := range calls {
		if c.Status == http.StatusTooManyRequests {
			t.Fatalf("the fake answered 429 at %v after %d requests: the budget was exceeded", c.At, c.Sequence)
		}
	}

	// What the engine's jobs asked of the pool of the category «Маркетплейс»: the seller's warehouses once, and each reading of
	// the stock the ten requests of a thousand sizes of each of the three warehouses; all succeeded, so each cost one.
	engine := 0

	for _, c := range calls {
		if c.Path == marketplaceHost+"/api/v3/warehouses" || strings.HasPrefix(c.Path, marketplaceHost+"/api/v3/stocks/") {
			engine++
		}
	}

	// The hour's budget of the pool: a burst of 20 and one request every 200 ms, 18 020 in all; a refused request costs 10. The
	// hour's last request, when it is a refused one, leaves the 9 requests it costs beyond its own as a debt the next hour waits out.
	used := (sent - refused) + 10*refused + engine

	carried := 0
	if sent%2 == 0 {
		carried = 9
	}

	if orders := callsTo(calls, marketplaceHost+"/api/v3/orders/new") + callsTo(calls, marketplaceHost+"/api/v3/orders/status"); orders != sent || used-carried > 18020 {
		t.Fatalf("%d requests of the orders sent, %d received, %d of the hour's 18 020 used; want none exceeded", sent, orders, used)
	}

	// The catalogue was read once, whole: 100 pages of 100 cards and the empty one after them. Each of the two readings of the
	// stock asked 10 requests of each of the three warehouses and the one report of Wildberries' own warehouses.
	for path, want := range map[string]int{
		"/content-api.wildberries.ru/content/v2/get/cards/list":                             101,
		"/seller-analytics-api.wildberries.ru/api/analytics/v1/stocks-report/wb-warehouses": 2,
		marketplaceHost + "/api/v3/warehouses":                                              1,
		marketplaceHost + "/api/v3/stocks/1001":                                             2 * 10,
		marketplaceHost + "/api/v3/stocks/1002":                                             2 * 10,
		marketplaceHost + "/api/v3/stocks/1003":                                             2 * 10,
	} {
		if got := callsTo(calls, path); got != want {
			t.Errorf("%s was asked %d times in the hour, want %d", path, got, want)
		}
	}

	storedStock(t, kit, account.ID, hourProducts, map[string]int{
		"seller 1001": hourProducts, "seller 1002": hourProducts, "seller 1003": hourProducts, "own 507": hourProducts,
	})
}

// refusedRequest asks for the states of no order at all, which Wildberries refuses with 400 IncorrectRequestBody.
func refusedRequest(t *testing.T, doer interface {
	Do(*http.Request) (*http.Response, error)
}, base string,
) error {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, base+"/marketplace-api.wildberries.ru/api/v3/orders/status",
		bytes.NewBufferString(`{"orders":[]}`))
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}

	res, err := doer.Do(req)
	if err != nil {
		return err
	}

	defer func() { _ = res.Body.Close() }()

	_, _ = io.Copy(io.Discard, res.Body)

	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("status %d, want the 400 of an empty list", res.StatusCode)
	}

	return nil
}
