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
	"github.com/prankyman/wyo/internal/marketplace"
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
//
// Widened by plan 11 (section E): the money documents' group of the finance host (one request a minute for the list of the
// realization reports and the rows of a report together) is used once a minute through the adapter, as the engine's money job
// does with its longer wait: the list in one minute, the rows of the report listed in the next. One of the three units sold is
// settled into the week's report, which holds its sale, the delivery of it and a fine without a product. The finance group is a
// group of its own too, so it changes nothing of the orders' arithmetic; the fake never answers 429 to it, it was asked the 60
// times the hour allows (30 lists, 30 readings of the report) and every reading gave the report's whole: one sale, two charges.
// Widened by plan 12 (section F): the advertising's groups of the promotion host are used every 20 seconds through the adapter —
// the statistics of the campaigns allow three requests a minute, 20 seconds apart —, as the engine's advertising job reads a
// window: the list of what the campaigns were billed, the campaigns, and their statistics. They are groups of their own too.
//
// Widened by plan 14 (section G): the deliveries' group of the supplies host (30 requests a minute, 2 seconds apart, 10 at once,
// for the list, a delivery and its goods together) is used to the full: a reading of the one delivery on its way, read whole —
// the list, the delivery, its goods —, every 6 seconds. It is a group of its own too; the fake never answers 429 to it, it was
// asked the 1 800 times the hour allows, and every reading gave the delivery's 10 units on their way.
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
	moneyConn := kit.Caller.Conn(sync.Target{
		Adapter: adapter, AccountID: 1, Job: "money.read", SecretName: "account.1.key", MaxWait: moneyMaxWait,
	})
	adsConn := kit.Caller.Conn(sync.Target{
		Adapter: adapter, AccountID: 1, Job: "advertising.read", SecretName: "account.1.key", MaxWait: moneyMaxWait,
	})
	suppliesConn := kit.Caller.Conn(sync.Target{Adapter: adapter, AccountID: 1, Job: "supplies", SecretName: "account.1.key"})
	end := synckit.Noon().Add(time.Hour)

	control := fakekit.NewControl(kit.URL, token, kit.HTTP)

	var sold struct {
		Srid string `json:"srid"`
	}

	for range 3 {
		if err := control.Do(t.Context(), http.MethodPost, "/__control/sales", map[string]any{}, &sold); err != nil {
			t.Fatalf("sell: %v", err)
		}
	}

	if err := control.Do(t.Context(), http.MethodPost, "/__control/finance/settle", map[string]any{"srid": sold.Srid}, nil); err != nil {
		t.Fatalf("settle: %v", err)
	}

	// A campaign that ran yesterday: charged 300 ₽ from the balance and 100 ₽ from the bonuses.
	if err := control.Do(t.Context(), http.MethodPost, "/__control/advertising/run", map[string]any{"day": "2026-11-17"}, nil); err != nil {
		t.Fatalf("advertising run: %v", err)
	}

	// A delivery of 10 units on its way to Wildberries' warehouse Коледино.
	if err := control.Do(t.Context(), http.MethodPost, "/__control/deliveries", map[string]any{
		"goods": []map[string]any{{"barcode": "4600001", "units": 10}}, "status": 3, "supply_date": "2026-11-17", "warehouse_id": 507,
		"warehouse_name": "Коледино",
	}, nil); err != nil {
		t.Fatalf("delivery: %v", err)
	}

	var sent, refused int

	nextSales, saleMark, soldRows := kit.Clock.Now(), "", 0
	nextMoney, money := kit.Clock.Now(), &hourMoney{}
	nextAds, adsRead, adsBilled := kit.Clock.Now(), 0, int64(0)
	nextDeliveries, deliveriesRead := kit.Clock.Now(), 0

	for kit.Clock.Now().Before(end) {
		if !kit.Clock.Now().Before(nextSales) {
			page, err := adapter.Sales(t.Context(), salesConn, saleMark, synckit.Noon().Add(-time.Hour))
			if err != nil {
				t.Fatalf("Sales at %v: %v", kit.Clock.Now(), err)
			}

			saleMark, soldRows = page.Mark, soldRows+len(page.Sales)
			nextSales = nextSales.Add(time.Minute)
		}

		if !kit.Clock.Now().Before(nextMoney) {
			money.step(t, adapter, moneyConn, kit.Clock.Now())

			nextMoney = nextMoney.Add(time.Minute)
		}

		if !kit.Clock.Now().Before(nextAds) {
			window, err := adapter.Advertising(t.Context(), adsConn, "2026-11-17", "2026-11-17")
			if err != nil {
				t.Fatalf("Advertising at %v: %v", kit.Clock.Now(), err)
			}

			for _, s := range window.Spend {
				if s.Role == marketplace.SpendBilled {
					adsBilled += s.Kopecks
				}
			}

			adsRead++
			nextAds = nextAds.Add(20 * time.Second)
		}

		if !kit.Clock.Now().Before(nextDeliveries) {
			list, err := adapter.Deliveries(t.Context(), suppliesConn, nil, nil)
			if err != nil || len(list) != 1 || len(list[0].Units) != 1 || list[0].Units[0].Remaining != 10 {
				t.Fatalf("Deliveries at %v: %+v, %v; want the one delivery with its 10 units on their way", kit.Clock.Now(), list, err)
			}

			deliveriesRead++
			nextDeliveries = nextDeliveries.Add(6 * time.Second)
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

	// The finance group: 30 lists and 30 readings of the report in the hour's 60 minutes, and each reading gave the report's whole,
	// the one sale settled and its delivery and the fine as two charges.
	lists, details := callsTo(calls, financeHost+"/api/finance/v1/sales-reports/list"), callsUnder(calls, financeHost+"/api/finance/v1/sales-reports/detailed/")
	if lists != 30 || details != 30 || money.lists != 30 || money.reads != 30 || money.sales != 30 || money.charges != 60 {
		t.Fatalf("the finance group was asked %d lists and %d readings; the job counted %d lists, %d readings, %d sales and %d charges; want 30 and 30, each reading one sale and two charges",
			lists, details, money.lists, money.reads, money.sales, money.charges)
	}

	// The promotion groups: 180 readings in the hour, each of the three methods once, each reading the 400 ₽ the campaign was billed.
	upd, count, stats := callsTo(calls, promotionHost+"/adv/v1/upd"), callsTo(calls, promotionHost+"/adv/v1/promotion/count"),
		callsTo(calls, promotionHost+"/api/advert/v4/fullstats")
	if adsRead != 180 || upd != 180 || count != 180 || stats != 180 || adsBilled != 180*40000 {
		t.Fatalf("%d readings of advertising: %d lists of charges, %d of campaigns, %d of statistics, %d kopecks billed; want 180 of each, 400 ₽ each",
			adsRead, upd, count, stats, adsBilled)
	}

	// The deliveries' group: 600 readings, each the list, the delivery and its goods — 1 800 requests, the hour's 30 a minute.
	if deliveriesAsked := callsUnder(calls, suppliesHost+"/api/v1/supplies"); deliveriesRead != 600 || deliveriesAsked != 1800 {
		t.Fatalf("%d readings of the deliveries, %d requests; want 600 readings and the 1 800 requests the hour allows", deliveriesRead, deliveriesAsked)
	}

	// The calls that follow are the orders' alone: the sales list, the finance group, the promotion groups and the deliveries' group
	// are groups of their own, counted above.
	calls = slices.DeleteFunc(calls, func(c fakekit.Call) bool {
		return strings.HasPrefix(c.Path, statisticsHost) || strings.HasPrefix(c.Path, financeHost) || strings.HasPrefix(c.Path, promotionHost) ||
			strings.HasPrefix(c.Path, suppliesHost)
	})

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

// promotionHost is the first part of the path of a call to the host of the category «Продвижение» in the fake Wildberries' call
// log (Plan 12).
const promotionHost = "/advert-api.wildberries.ru"

// suppliesHost is the first part of the path of a call to the host of the category «Поставки» in the fake Wildberries' call log
// (Plan 14).
const suppliesHost = "/supplies-api.wildberries.ru"

// financeHost is the first part of the path of a call to the host of the category «Финансы» in the fake Wildberries' call log.
const financeHost = "/finance-api.wildberries.ru"

// moneyMaxWait is how long a request of the money documents waits in place for its budget, as the engine's money job lets it
// (internal/sync/money.go): Wildberries allows one request of them a minute.
const moneyMaxWait = 3 * time.Minute

// hourMoney is what an hour of the money documents' readings found: the lists of the reports and the readings of the first
// report listed, and the sales and charges those readings gave.
type hourMoney struct {
	refs                         []marketplace.MoneyDocumentRef
	lists, reads, sales, charges int
}

// step sends the next request of the finance group: the list of the reports when the last report listed was read, else the rows of
// the report that list gave first. Two minutes make a list and a reading, and no request of the group waits for another.
func (m *hourMoney) step(t *testing.T, reader marketplace.MoneyReader, conn marketplace.Conn, now time.Time) {
	t.Helper()

	if m.lists == m.reads {
		refs, err := reader.RecentMoney(t.Context(), conn, now)
		if err != nil || len(refs) == 0 {
			t.Fatalf("RecentMoney: %d reports, %v; want the week's report", len(refs), err)
		}

		m.refs, m.lists = refs, m.lists+1

		return
	}

	doc, err := reader.ReadMoney(t.Context(), conn, m.refs[0])
	if err != nil {
		t.Fatalf("ReadMoney of report %s: %v", m.refs[0].Number, err)
	}

	m.reads, m.sales, m.charges = m.reads+1, m.sales+len(doc.Sales), m.charges+len(doc.Charges)
}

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

	// The orders' requests go the way the engine's own reading of the orders sends them, from the budget of the account's seller.
	_, _, conn, err := rig.engine.Conn(t.Context(), account.ID, "orders.new")
	if err != nil {
		t.Fatalf("Conn: %v", err)
	}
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

// callsUnder counts the calls whose path begins with prefix: a method that names an object in its path.
func callsUnder(calls []fakekit.Call, prefix string) int {
	return len(slices.DeleteFunc(slices.Clone(calls), func(c fakekit.Call) bool { return !strings.HasPrefix(c.Path, prefix) }))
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
