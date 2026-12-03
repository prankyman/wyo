//go:build wyotest

package server_test

import (
	"cmp"
	"context"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/ozon"
	"github.com/prankyman/wyo/internal/marketplace/wildberries"
	"github.com/prankyman/wyo/internal/marketplace/yandex"
	"github.com/prankyman/wyo/internal/server"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// suppliesPaths are the paths of the readings of the goods on their way (Plan 14), by the marketplace's host: Wildberries'
// deliveries, Ozon's analytics of stock and Яндекс Маркет's supply requests.
var suppliesPaths = map[string]string{
	"supplies-api.wildberries.ru": "/api/v1/supplies", ozonHost: "/v1/analytics/stocks", yandexHost: "/supply-requests",
}

// TestNoDeliveryIsCreatedOrChangedOnAnyMarketplace is rule R3's test of Plan 14 (section G): the deliveries to the marketplaces'
// own warehouses are only read. An account of each marketplace has goods on their way at its fake — a delivery on its way at
// Wildberries, units in transit in Ozon's analytics, a supply request on its way at Яндекс Маркет —; after the wyo server has run
// every job and read the goods on their way, the goods were read, and every call each fake received is a route its adapter
// declares and none of them writes: no delivery was created, changed or cancelled.
func TestNoDeliveryIsCreatedOrChangedOnAnyMarketplace(t *testing.T) {
	t.Parallel()

	clk := clock.NewFixed(synckit.Noon())
	fake := fakeMarketplaces(t, clk)

	cfg := server.Options{
		Clock: clk, Log: logTo(&synckit.Buffer{}), Random: synckit.Middle{}, Location: synckit.Noon().Location(),
		Wait: func(ctx context.Context, d time.Duration) error { clk.Advance(d); return ctx.Err() },
	}
	cfg.Config.Test.MarketplaceURL = fake.URL

	app := openApp(t, cfg)
	ctx := t.Context()
	now := clk.Now()
	day := now.AddDate(0, 0, -2).Format(time.DateOnly)

	wbToken := suppliesToken(t.Name(), now)
	addAccount(t, app, "Поставки WB", wbToken, now)

	wbControl := fakekit.NewControl(fake.URL, wbToken, fake.Client())
	seedWildberriesStock(t, wbControl)
	seedWildberriesDelivery(t, wbControl, day)

	_, ozonKey := addOzonAccount(t, app, fake.URL, "Поставки Ozon", now)
	ozonControl := fakekit.NewControl(fake.URL+"/"+ozonHost, ozonKey["api_key"], fake.Client())
	seedOzonStock(t, ozonControl)
	seedOzonTransit(t, ozonControl)

	addYandexAccount(t, app, fake.URL, "Поставки ЯМ", now)
	yandexControl := fakekit.NewControl(fake.URL+"/"+yandexHost, "yandex-Поставки ЯМ-"+strings.ReplaceAll(t.Name(), "/", "-"), fake.Client())
	seedYandexStock(t, yandexControl)
	seedYandexSupply(t, yandexControl, day)

	for name, run := range map[string]func(context.Context) error{
		"RunWarehouses": app.Engine.RunWarehouses, "RunProducts": app.Engine.RunProducts,
	} {
		if err := run(ctx); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}

	if err := app.Engine.RunStock(ctx); err != nil {
		t.Fatalf("RunStock: %v", err)
	}

	if err := app.Engine.RunSupplies(ctx); err != nil {
		t.Fatalf("RunSupplies: %v", err)
	}

	for _, job := range app.Engine.Jobs() {
		_ = job.Run(ctx) // every job runs; what each one wrote is not this test's matter, only what it sent
	}

	deliveries, err := app.Store.Read().Deliveries(ctx)
	if err != nil || len(deliveries) != 2 {
		t.Fatalf("the deliveries read: %+v, %v; want Wildberries' one and Яндекс Маркет's one", deliveries, err)
	}

	asked := map[string]int{}

	for host, look := range map[string]struct {
		control *fakekit.Control
		adapter marketplace.Adapter
	}{
		"wildberries": {wbControl, wildberries.New(wildberries.Options{})},
		ozonHost:      {ozonControl, ozon.New(ozon.Options{})},
		yandexHost:    {yandexControl, yandex.New(yandex.Options{})},
	} {
		calls, err := look.control.Calls(ctx)
		if err != nil {
			t.Fatalf("Calls at %s: %v", host, err)
		}

		for _, c := range calls {
			route, at, found := callRoute(look.adapter.Routes(), host, c)

			switch {
			case !found:
				t.Errorf("%s %s reached the fake at %s and is no route its adapter declares", c.Method, c.Path, host)
			case route.Write:
				t.Errorf("%s %s at %s writes", c.Method, c.Path, at)
			}

			for supplies, path := range suppliesPaths {
				if found && at == supplies && strings.Contains(route.Template, path) {
					asked[supplies]++
				}
			}
		}
	}

	if len(asked) != len(suppliesPaths) {
		t.Fatalf("the readings of the goods on their way that reached the fakes: %v; want each of %v", asked, suppliesPaths)
	}
}

// seedWildberriesDelivery gives the fake Wildberries behind control, seeded by seedWildberriesStock, a delivery of 10 units of
// the product's barcode on its way to Wildberries' warehouse 507, planned for day.
func seedWildberriesDelivery(t *testing.T, control *fakekit.Control, day string) {
	t.Helper()

	controlDo(t, control, "/__control/deliveries", map[string]any{
		"goods": []map[string]any{{"barcode": "4600001", "units": 10}}, "status": 3, "supply_date": day, "warehouse_id": 507,
		"warehouse_name": "Коледино",
	}, nil)
}

// seedOzonTransit gives the product of a fake Ozon seeded by seedOzonStock 7 units on their way and 9 in supply requests at
// Ozon's warehouse 2001, in its analytics of stock.
func seedOzonTransit(t *testing.T, control *fakekit.Control) {
	t.Helper()

	controlDo(t, control, "/__control/stock/ozon-transit", map[string]any{
		"warehouse_id": 2001, "name": "Хоругвино", "product_id": 1_000_001, "transit": 7, "requested": 9, "moving": 0,
	}, nil)
}

// seedYandexSupply gives the shop of FBY 5002 of a fake Яндекс Маркет seeded by seedYandexStock a supply request of 5 units of
// SHIRT on its way to Яндекс Маркет's warehouse 9001, planned for day.
func seedYandexSupply(t *testing.T, control *fakekit.Control, day string) {
	t.Helper()

	controlDo(t, control, "/__control/supplies", map[string]any{
		"campaign_id": 5002, "offer_id": "SHIRT", "units": 5, "status": "SHIPPED_TO_SERVICE", "day": day, "warehouse_id": 9001,
		"warehouse_name": "Яндекс Маркет Тарасовка",
	}, nil)
}

// callRoute finds the route of a call a fake logged, and the host it was sent to: by its path as logged, which begins with the
// host where the fake serves several, else under the host given. A route that names no host was sent to the host given.
func callRoute(routes []marketplace.Route, host string, c fakekit.Call) (marketplace.Route, string, bool) {
	u := &url.URL{Path: c.Path, RawQuery: c.Query}
	if route, at, found := marketplace.MatchRoute(routes, c.Method, u); found {
		return route, cmp.Or(at, host), true
	}

	return marketplace.MatchRoute(routes, c.Method, &url.URL{Path: "/" + host + c.Path, RawQuery: c.Query})
}
