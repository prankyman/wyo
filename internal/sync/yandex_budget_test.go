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
	"github.com/prankyman/wyo/internal/sync"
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
//
// Widened by plan 11 (section E): beside all of this the money documents' report «Отчет по стоимости услуг» is generated every
// 2 minutes, the one generateUnitedMarketplaceServicesReport allows, its state is looked at with getReportInfo (5 seconds
// apart, as the report says it takes, until it is done) and its file is fetched, through the adapter and the caller as the
// engine's money job does, with the longer wait of its requests. The adapter waits between two looks with the kit's own made-up
// clock, so the looks and the minute pass together: the minute's own time is the minute less what the report took. The first
// order delivered in the tenth minute is settled into the report, so every report from that minute holds its sale and its three
// charges (placement, delivery and the subscription), and those before it nothing. The fake never answers 420, generate was
// asked once for each report and never twice within 2 minutes, getReportInfo twice for each (once «PROCESSING», once done) and
// never more than 100 in any minute, and each file was fetched once and without a key.
//
// Widened by plan 14 (section G): the shop of FBY holds a supply request of 5 units on its way, and each minute the adapter reads
// the supply requests 16 times, each reading whole: the list (getSupplyRequests) and the request's products
// (getSupplyRequestItems). That is 960 requests of each method in the hour, near their 1 000 an hour; the fake never answers 420
// and every reading gave the request with its 5 units on their way.
func TestAnHourAtFullLoadOf500YandexMarketOrdersNeverExceedsItsLimits(t *testing.T) {
	t.Parallel()

	kit := synckit.NewInProcess(t, func(clk *clock.Fixed) http.Handler {
		return fakeyandex.New(fakeyandex.Options{Clock: clk, Delay: fakekit.ClockDelayer{Clock: clk}}).Handler()
	})

	adapter := yandex.New(yandex.Options{TestBase: kit.URL, Clock: kit.Clock, Wait: fakekit.ClockDelayer{Clock: kit.Clock}.Wait})
	engine, _ := kit.Engine(t, adapter)
	account, key := yandexAccount(t, kit, adapter, "budget")
	moneyConn := kit.Caller.Conn(sync.Target{
		Adapter: adapter, AccountID: account.ID, Job: "money.read", SecretName: account.SecretName, Profile: account.SellerProfileID,
		MaxWait: moneyMaxWait,
	})
	yandexCatalogue(t, yandexControl(kit, key), hourProducts)

	suppliesConn := kit.Caller.Conn(sync.Target{
		Adapter: adapter, AccountID: account.ID, Job: "supplies", SecretName: account.SecretName, Profile: account.SellerProfileID,
	})
	if err := yandexControl(kit, key).Do(t.Context(), http.MethodPost, "/__control/supplies", map[string]any{
		"campaign_id": 5002, "offer_id": "SHIRT", "units": 5, "status": "SHIPPED_TO_SERVICE", "day": "2026-11-17", "warehouse_id": 9001,
		"warehouse_name": "Яндекс Маркет Тарасовка",
	}, nil); err != nil {
		t.Fatalf("supply request: %v", err)
	}

	ids := yandexOrders(t, kit, key, 500)
	ctx := t.Context()

	if err := engine.RunWarehouses(ctx); err != nil {
		t.Fatalf("RunWarehouses: %v", err)
	}

	end := kit.Clock.Now().Add(time.Hour)
	nextProducts, nextStock, nextSales, nextMoney := kit.Clock.Now(), kit.Clock.Now(), kit.Clock.Now(), kit.Clock.Now()

	var (
		delivered []int64
		reports   reportsRead
	)

	returned, suppliesRead, minutes := 0, 0, 0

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

			if minute == 10 {
				if err := yandexControl(kit, key).Do(ctx, http.MethodPost, "/__control/money/settle", map[string]any{"order_id": changed[0]}, nil); err != nil {
					t.Fatalf("settle: %v", err)
				}

				reports.settledAfter = reports.count
			}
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

		for range 16 {
			list, err := adapter.Deliveries(ctx, suppliesConn, nil, nil)
			if err != nil || len(list) != 1 || len(list[0].Units) != 1 || list[0].Units[0].Remaining != 5 {
				t.Fatalf("Deliveries in minute %d: %+v, %v; want the one supply request with its 5 units on their way", minute, list, err)
			}

			suppliesRead++
		}

		minutes++

		// The report is made while the minute passes: what it took of the made-up clock is taken off the minute.
		var spent time.Duration

		if !kit.Clock.Now().Before(nextMoney) {
			spent = reports.read(t, adapter, moneyConn, kit.Clock)
			nextMoney = nextMoney.Add(2 * time.Minute)
		}

		kit.Clock.Advance(time.Minute - spent)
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

	// The supply requests: 16 readings in each minute the hour held (the first minute is longer, as it reads the 500 orders), each
	// reading the list once and the request's products once, never past 1 000 an hour.
	lists, items := callsTo(calls, "/v2/campaigns/5002/supply-requests"), callsTo(calls, "/v2/campaigns/5002/supply-requests/items")
	if suppliesRead != 16*minutes || lists != suppliesRead || items != suppliesRead || lists > 1000 {
		t.Fatalf("%d readings of the supply requests in %d minutes: %d lists, %d of the products; want 16 a minute, one of each a "+
			"reading, at most 1 000", suppliesRead, minutes, lists, items)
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

	// The report: 30 readings in the hour (the first one at the start of the first minute, which takes longer than the others
	// because it reads the 500 orders, so the others fall on every second minute after it); the ones read before the settlement
	// of the tenth minute hold nothing and every one after it the one sale and its three charges. Generate was asked once for each
	// and never twice within 2 minutes, getReportInfo twice for each and never more than 100 times within a minute, and each file
	// was fetched once and without a key.
	generated, looked := callTimes(calls, "/v2/reports/united-marketplace-services/generate"), callTimes(calls, "/v2/reports/info/")

	var fetched struct {
		Files []struct {
			WithKey bool `json:"with_key"`
		} `json:"files"`
	}

	if err := yandexControl(kit, key).Do(ctx, http.MethodGet, "/__control/report-files", nil, &fetched); err != nil {
		t.Fatalf("report files: %v", err)
	}

	if after := reports.count - reports.settledAfter; reports.count != 30 || reports.nothings != reports.settledAfter ||
		reports.withMoney != after || reports.sales != after || reports.charges != 3*after {
		t.Errorf("%d reports read, %d of them empty and %d with money (%d sales, %d charges); want 30, the %d read before the "+
			"settlement empty and the other %d each with one sale and three charges", reports.count, reports.nothings, reports.withMoney,
			reports.sales, reports.charges, reports.settledAfter, after)
	}

	if len(generated) != reports.count || len(looked) != 2*reports.count || len(fetched.Files) != reports.count {
		t.Errorf("generate was asked %d times, getReportInfo %d and %d files fetched for %d reports; want 1, 2 and 1 for each",
			len(generated), len(looked), len(fetched.Files), reports.count)
	}

	for _, f := range fetched.Files {
		if f.WithKey {
			t.Errorf("a report's file was fetched with the key")
		}
	}

	for i := 1; i < len(generated); i++ {
		if gap := generated[i].Sub(generated[i-1]); gap < 2*time.Minute {
			t.Errorf("generate was asked %v after the one before it, want at least 2 minutes", gap)
		}
	}

	if most := mostWithin(looked, time.Minute); most > 100 {
		t.Errorf("getReportInfo was asked %d times within one minute, want at most 100", most)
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

// reportsRead is what an hour of readings of the report «Отчет по стоимости услуг» found: how many were read, how many of them
// held money and how many nothing, and the sales and charges all of them held. settledAfter is how many were read when an order was
// settled into the report: the ones read before it can hold nothing, the ones after it hold the order's money.
type reportsRead struct {
	count, settledAfter, withMoney, nothings int
	sales, charges                           int
}

// read generates, looks at and downloads the report of the last 40 days, as the money job does for one document, and counts what
// it held. It gives the time the reading took of the made-up clock.
func (r *reportsRead) read(t *testing.T, reader marketplace.MoneyReader, conn marketplace.Conn, clk *clock.Fixed) time.Duration {
	t.Helper()

	started := clk.Now()

	refs, err := reader.RecentMoney(t.Context(), conn, started)
	if err != nil || len(refs) != 1 {
		t.Fatalf("RecentMoney: %d reports, %v; want the one of the last 40 days", len(refs), err)
	}

	doc, err := reader.ReadMoney(t.Context(), conn, refs[0])
	if err != nil {
		t.Fatalf("ReadMoney at %v: %v", started, err)
	}

	r.count++
	r.sales, r.charges = r.sales+len(doc.Sales), r.charges+len(doc.Charges)

	if len(doc.Sales) == 0 && len(doc.Charges) == 0 {
		r.nothings++
	} else {
		r.withMoney++
	}

	return clk.Now().Sub(started)
}

// callTimes are the moments of the calls whose path begins with prefix, in the order made.
func callTimes(calls []fakekit.Call, prefix string) []time.Time {
	var at []time.Time

	for _, c := range calls {
		if strings.HasPrefix(c.Path, prefix) {
			at = append(at, c.At)
		}
	}

	return at
}

// mostWithin is the most of the moments that fall within one span, counting from any one of them.
func mostWithin(at []time.Time, span time.Duration) int {
	most := 0

	for i, from := range at {
		n := 0

		for _, other := range at[i:] {
			if other.Before(from.Add(span)) {
				n++
			}
		}

		most = max(most, n)
	}

	return most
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
