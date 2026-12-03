//go:build wyotest

package server_test

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
	fakewb "github.com/prankyman/wyo/internal/fakes/wildberries"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/ozon"
	"github.com/prankyman/wyo/internal/marketplace/wildberries"
	"github.com/prankyman/wyo/internal/marketplace/yandex"
	"github.com/prankyman/wyo/internal/server"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// The hosts of the marketplaces' advertising (Plan 12): Wildberries' category «Продвижение» and Ozon's advertising cabinet. Яндекс
// Маркет's advertising is read from its money document only, so it has no host of its own.
const (
	wildberriesAdvertisingHost = "advert-api.wildberries.ru"
	ozonAdvertisingHost        = "api-performance.ozon.ru"
)

// TestNoCampaignIsChangedOnAnyMarketplace is rule R3's test of Plan 12 (section F): advertising is only read. Every route of
// advertising the three adapters declare is a reading; and after an account of each marketplace — Ozon's with its second key —
// has run every job of the wyo server and read its advertising against the fakes, every call the fakes received on an advertising
// host is a route its adapter declares, and none of them writes: no campaign was created, changed or stopped and no bid was set.
func TestNoCampaignIsChangedOnAnyMarketplace(t *testing.T) {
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
	yesterday := now.AddDate(0, 0, -1).Format(time.DateOnly)

	wbToken := fakewb.MakeToken(fakewb.TokenClaims{
		ID: t.Name(), Seller: fakeSeller, Type: fakewb.TokenPersonal, Expires: now.Add(180 * 24 * time.Hour),
		Categories: fakewb.CategoryMarketplace | fakewb.CategoryStatistics | fakewb.CategoryFinance | fakewb.CategoryPromotion,
	})
	addAccount(t, app, "Реклама WB", wbToken, now)

	wbControl := fakekit.NewControl(fake.URL, wbToken, fake.Client())
	if err := wbControl.Do(ctx, http.MethodPost, "/__control/advertising/run", map[string]any{"day": yesterday}, nil); err != nil {
		t.Fatalf("advertising run: %v", err)
	}

	ozonID, _ := addOzonAccount(t, app, fake.URL, "Реклама Ozon", now)
	cabinetKey := marketplace.Key{"client_id": "77002-readonly@advertising.performance.ozon.ru", "client_secret": "a-secret-of-the-cabinet"}
	cabinet := fakekit.NewControl(fake.URL+"/"+ozonAdvertisingHost, cabinetKey["client_id"], fake.Client())

	for path, in := range map[string]map[string]any{
		"/__control/setup": {"client_secret": cabinetKey["client_secret"]}, "/__control/advertise": {"day": yesterday},
	} {
		if err := cabinet.Do(ctx, http.MethodPost, path, in, nil); err != nil {
			t.Fatalf("control %s: %v", path, err)
		}
	}

	if _, err := app.Accounts.SaveSecondKey(ctx, ozonID, cabinetKey); err != nil {
		t.Fatalf("SaveSecondKey: %v", err)
	}

	addYandexAccount(t, app, fake.URL, "Реклама ЯМ", now)

	if err := app.Engine.ReadAdvertisingNow(ctx); err != nil {
		t.Fatalf("ReadAdvertisingNow: %v", err)
	}

	for _, job := range app.Engine.Jobs() {
		_ = job.Run(ctx) // every job runs; what each one wrote is not this test's matter, only what it sent
	}

	adapters := map[string]marketplace.Adapter{
		wildberriesAdvertisingHost: wildberries.New(wildberries.Options{}), ozonAdvertisingHost: ozon.New(ozon.Options{}),
	}

	advertisingRoutes := 0

	for _, adapter := range []marketplace.Adapter{adapters[wildberriesAdvertisingHost], adapters[ozonAdvertisingHost], yandex.New(yandex.Options{})} {
		for _, route := range adapter.Routes() {
			// A route of advertising: on an advertising host, of Wildberries' category «Продвижение», or one the second key opens.
			advertising := route.Host == wildberriesAdvertisingHost || route.Host == ozonAdvertisingHost ||
				route.Category == "promotion" || route.Key == marketplace.KeySecond
			if !advertising {
				continue
			}

			advertisingRoutes++

			if route.Write {
				t.Errorf("%s declares %s %s, a route of advertising, as one that writes", adapter.Describe().Code, route.Method, route.Template)
			}
		}
	}

	if advertisingRoutes < 3+8 {
		t.Errorf("only %d routes of advertising are declared, want Wildberries' 3 and the cabinet's 8", advertisingRoutes)
	}

	read := 0

	for host, control := range map[string]*fakekit.Control{wildberriesAdvertisingHost: wbControl, ozonAdvertisingHost: cabinet} {
		calls, err := control.Calls(ctx)
		if err != nil {
			t.Fatalf("Calls at %s: %v", host, err)
		}

		for _, c := range calls {
			u := &url.URL{Path: c.Path, RawQuery: c.Query}

			route, at, found := marketplace.MatchRoute(adapters[host].Routes(), c.Method, u)
			if at != host && found {
				continue // a call of the same account to another host of the marketplace
			}

			switch {
			case !found && hostOfPath(c.Path) == host:
				t.Errorf("%s %s reached the fake at %s and is no route its adapter declares", c.Method, c.Path, host)
			case found && route.Write:
				t.Errorf("%s %s at %s writes", c.Method, c.Path, host)
			case found:
				read++
			}
		}
	}

	if read < 4 {
		t.Fatalf("only %d calls reached an advertising host, so the test proves less than it says", read)
	}
}

// hostOfPath is the host a fake's path begins with (/advert-api.wildberries.ru/adv/v1/upd is advert-api.wildberries.ru); empty
// when the path begins with none.
func hostOfPath(path string) string {
	first, _, _ := strings.Cut(strings.TrimPrefix(path, "/"), "/")
	if !strings.Contains(first, ".") {
		return ""
	}

	return first
}
