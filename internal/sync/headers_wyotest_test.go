//go:build wyotest

package sync_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
	fakemegamarket "github.com/prankyman/wyo/internal/fakes/megamarket"
	fakeozon "github.com/prankyman/wyo/internal/fakes/ozon"
	fakeyandex "github.com/prankyman/wyo/internal/fakes/yandex"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/megamarket"
	"github.com/prankyman/wyo/internal/marketplace/ozon"
	"github.com/prankyman/wyo/internal/marketplace/yandex"
	"github.com/prankyman/wyo/internal/outbound"
	"github.com/prankyman/wyo/internal/sync"
	"github.com/prankyman/wyo/internal/testkit/synckit"
	"github.com/prankyman/wyo/internal/version"
)

// headerRow is one adapter of the header test: its fake, how its account, orders, catalogue and stock are made, the control
// address of its fake, the methods of the catalogue and the stock its run must reach (the end of their paths), and what its
// requests carry beside User-Agent. A marketplace may take its key in a field of the body on some of its routes
// (bodyKeyRoutes, the ends of their paths, and bodyKeyField, the field's dotted path): there the key is in that field and in no
// header, and carries is asked of the other routes only.
type headerRow struct {
	name     string
	fake     func(clk *clock.Fixed) http.Handler
	prepare  func(t *testing.T, kit *synckit.Kit) (engine *sync.Engine, code string, id int64, key marketplace.Key, control *fakekit.Control)
	minCalls int
	reaches  []string
	carries  func(h http.Header, key marketplace.Key) bool

	bodyKeyField  string
	bodyKeyRoutes []string
}

var headerRows = []headerRow{
	{
		name: "Wildberries", fake: fakeWildberries, minCalls: 6,
		prepare: func(t *testing.T, kit *synckit.Kit) (*sync.Engine, string, int64, marketplace.Key, *fakekit.Control) {
			r := newEngineRigOn(t, kit)
			a := r.account(t)
			r.newOrder(t, a.ID, nil)
			wildberriesCatalogue(t, fakekit.NewControl(kit.URL, r.token(a.ID), kit.HTTP), 2)

			return r.engine, "wildberries", a.ID, marketplace.Key{"token": r.token(a.ID)}, fakekit.NewControl(kit.URL, r.token(a.ID), kit.HTTP)
		},
		reaches: []string{
			"/content/v2/get/cards/list", "/api/v3/stocks/1001", "/api/v3/stocks/1003", "/api/analytics/v1/stocks-report/wb-warehouses",
		},
		// The fake Wildberries drops the Authorization header from its call log.
		carries: func(h http.Header, _ marketplace.Key) bool { return h.Get("Authorization") == "" },
	},
	{
		name: "Ozon", minCalls: 8,
		fake: func(clk *clock.Fixed) http.Handler {
			return fakeozon.New(fakeozon.Options{Clock: clk, Delay: fakekit.ClockDelayer{Clock: clk}}).Handler()
		},
		prepare: func(t *testing.T, kit *synckit.Kit) (*sync.Engine, string, int64, marketplace.Key, *fakekit.Control) {
			adapter := ozon.New(ozon.Options{TestBase: kit.URL, Clock: kit.Clock})
			engine, _ := kit.Engine(t, adapter)
			account, key := ozonAccount(t, kit, adapter, "headers")
			ozonPostings(t, kit, key, 2)
			ozonCatalogue(t, fakekit.NewControl(kit.URL+"/api-seller.ozon.ru", key["api_key"], kit.HTTP), 2)

			return engine, ozon.Code, account.ID, key, fakekit.NewControl(kit.URL, key["api_key"], kit.HTTP)
		},
		reaches: []string{
			"/v3/product/list", "/v3/product/info/list", "/v1/product/info/warehouse/stocks", "/v1/product/info/stocks-by-warehouse/fbo",
			"/v1/warehouse/ozon/list",
		},
		carries: func(h http.Header, key marketplace.Key) bool {
			return h.Get("Api-Key") == "[redacted]" && h.Get("Client-Id") == key["client_id"] && h.Get("Authorization") == ""
		},
	},
	{
		name: "Яндекс Маркет", minCalls: 5,
		fake: func(clk *clock.Fixed) http.Handler {
			return fakeyandex.New(fakeyandex.Options{Clock: clk, Delay: fakekit.ClockDelayer{Clock: clk}}).Handler()
		},
		prepare: func(t *testing.T, kit *synckit.Kit) (*sync.Engine, string, int64, marketplace.Key, *fakekit.Control) {
			adapter := yandex.New(yandex.Options{TestBase: kit.URL, Clock: kit.Clock})
			engine, _ := kit.Engine(t, adapter)
			account, key := yandexAccount(t, kit, adapter, "headers")
			yandexOrders(t, kit, key, 2)
			yandexCatalogue(t, yandexControl(kit, key), 2)

			return engine, yandex.Code, account.ID, key, fakekit.NewControl(kit.URL, key["api_key"], kit.HTTP)
		},
		reaches: []string{
			"/v2/businesses/7001/offer-mappings", "/v3/businesses/7001/offers/stocks", "/v2/campaigns/5002/offers/stocks", "/v2/warehouses",
			"/v2/businesses/7001/warehouses",
		},
		// Яндекс Маркет's own header names the program too (YMC §3).
		carries: func(h http.Header, _ marketplace.Key) bool {
			return h.Get("Api-Key") == "[redacted]" && h.Get("X-Market-Integration") == "wyo/"+version.Version && h.Get("Authorization") == ""
		},
	},
	{
		name: "Мегамаркет", minCalls: 12,
		fake: func(clk *clock.Fixed) http.Handler {
			return fakemegamarket.New(fakemegamarket.Options{Clock: clk, Delay: fakekit.ClockDelayer{Clock: clk}}).Handler()
		},
		prepare: func(t *testing.T, kit *synckit.Kit) (*sync.Engine, string, int64, marketplace.Key, *fakekit.Control) {
			adapter := megamarket.New(megamarket.Options{TestBase: kit.URL, Clock: kit.Clock, Wait: fakekit.ClockDelayer{Clock: kit.Clock}.Wait})
			engine, _ := kit.Engine(t, adapter)
			account, key := megamarketAccount(t, kit, adapter, "headers")
			megamarketCatalogue(t, megamarketControl(kit, key), 2)
			megamarketShipmentsAt(t, kit, key, 2, kit.Clock.Now())

			return engine, megamarket.Code, account.ID, key, megamarketControl(kit, key)
		},
		reaches: []string{
			"/api/market/v1/orderService/order/search", "/api/market/v2/orderService/order/get", "/api/merchantIntegration/cc/v1/store/find",
			"/api/merchantIntegration/assortment/v1/card/get", "/api/merchantIntegration/assortment/v1/card/getAttributes",
			"/api/merchantIntegration/assortment/v1/stock/get",
		},
		// The four methods of the Assortment and C&C files take the token in the header X-Merchant-Token; the two order methods
		// take it in the body's data.token and in no header.
		carries: func(h http.Header, _ marketplace.Key) bool {
			return h.Get("X-Merchant-Token") == "[redacted]" && h.Get("Authorization") == ""
		},
		bodyKeyField:  "data.token",
		bodyKeyRoutes: []string{"/order/search", "/order/get"},
	},
}

// TestEveryRequestNamesTheProgramAndCarriesTheKeyOnlyWhereItsRouteSays is rule R5's header test, one row for every adapter with
// its fake: through the real gate of internal/outbound pointed at the fake, the engine checks a key and reads warehouses,
// orders, the catalogue and the stock (plan 9: the catalogue's and the report's hosts of Wildberries among the routes); every
// request the fake received names the program, its version and where it is published, carries what its marketplace wants beside
// (a marketplace's own program header among it), and has the key only where its route says: in its header, or, for a route a
// row names as one that takes the key in a field of the body (Мегамаркет's two order methods, Plan 15), only in that field and in
// no header — in no address or query, and nowhere else in the body (the fakes' call logs blank a key they find there).
func TestEveryRequestNamesTheProgramAndCarriesTheKeyOnlyWhereItsRouteSays(t *testing.T) {
	t.Parallel()

	for _, row := range headerRows {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()

			clk := clock.NewFixed(synckit.Noon())
			server := httptest.NewServer(row.fake(clk))
			t.Cleanup(server.Close)

			gate, err := outbound.New(outbound.Options{Version: "1.2.3", MarketplaceURL: server.URL})
			if err != nil {
				t.Fatalf("outbound.New: %v", err)
			}

			client, err := gate.Client(outbound.PurposeMarketplace)
			if err != nil {
				t.Fatalf("Client: %v", err)
			}

			kit := synckit.NewWithClient(t, gate.MarketplaceURL(), client, clk)
			kit.HTTP = server.Client()

			engine, code, id, key, control := row.prepare(t, kit)
			ctx := t.Context()

			if _, _, err := engine.CheckNewKey(ctx, code, id, key); err != nil {
				t.Fatalf("CheckNewKey: %v", err)
			}

			for _, run := range []func() error{
				func() error { return engine.RunWarehouses(ctx) },
				func() error { return engine.RunOrders(ctx) },
				func() error { return engine.RunProducts(ctx) },
				func() error { return engine.RunStock(ctx) },
			} {
				if err := run(); err != nil {
					t.Fatalf("run: %v", err)
				}
			}

			calls, err := control.Calls(ctx)
			if err != nil || len(calls) < row.minCalls {
				t.Fatalf("calls %d, %v; want the check, the warehouses and the orders", len(calls), err)
			}

			for _, end := range row.reaches {
				if answeredAt(calls, end) == 0 {
					t.Errorf("no call to %s was answered: the catalogue's and the stock's route is not among the requests looked at", end)
				}
			}

			// The secret field of each key: the token of Wildberries and of Мегамаркет, the API key of Ozon and of Яндекс Маркет.
			var secret []string
			for _, name := range []string{"token", "api_key"} {
				if key[name] != "" {
					secret = append(secret, key[name])
				}
			}

			for _, c := range calls {
				h := http.Header(c.Header)
				if agent := h.Get("User-Agent"); agent != "wyo/1.2.3 (+https://github.com/prankyman/wyo)" {
					t.Errorf("%s %s named itself %q", c.Method, c.Path, agent)
				}

				if slices.ContainsFunc(row.bodyKeyRoutes, func(end string) bool { return strings.HasSuffix(c.Path, end) }) {
					if !keyOnlyInBodyField(c, row.bodyKeyField) {
						t.Errorf("%s %s does not carry the key in the body field %s alone, or carries it in a header or elsewhere: %+v",
							c.Method, c.Path, row.bodyKeyField, c)
					}
				} else if !row.carries(h, key) || strings.Contains(c.Path+c.Query+c.Body, "[redacted]") {
					t.Errorf("%s %s does not carry what its marketplace wants, or carries the key outside its header: %+v", c.Method, c.Path, c)
				}

				for _, s := range secret {
					if strings.Contains(c.Path+c.Query+c.Body, s) {
						t.Errorf("%s %s carried the key outside its header: %+v", c.Method, c.Path, c)
					}
				}
			}
		})
	}
}

// keyOnlyInBodyField says whether a call the fake logged carries the key in the body field named by the dotted path field and
// nowhere else: the fake's call log writes [redacted] where the key was, so the field must say it, no header may say it or
// hold an Authorization, and once the field is emptied the address, the query and the rest of the body must not say it.
func keyOnlyInBodyField(c fakekit.Call, field string) bool {
	for name, values := range c.Header {
		if strings.Contains(strings.Join(values, ","), "[redacted]") || strings.EqualFold(name, "Authorization") {
			return false
		}
	}

	var body map[string]any
	if json.Unmarshal([]byte(c.Body), &body) != nil {
		return false
	}

	parts := strings.Split(field, ".")
	holder := body

	for _, part := range parts[:len(parts)-1] {
		next, ok := holder[part].(map[string]any)
		if !ok {
			return false
		}

		holder = next
	}

	last := parts[len(parts)-1]
	if holder[last] != "[redacted]" {
		return false
	}

	holder[last] = ""

	rest, err := json.Marshal(body)

	return err == nil && !strings.Contains(c.Path+c.Query+string(rest), "[redacted]")
}

// answeredAt counts the calls a fake received at a method, given as the end of its path (a call in an in-process fake's log may
// begin with the host), that it answered with 200.
func answeredAt(calls []fakekit.Call, end string) int {
	n := 0

	for _, c := range calls {
		if strings.HasSuffix(c.Path, end) && c.Status == http.StatusOK {
			n++
		}
	}

	return n
}
