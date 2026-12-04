//go:build wyotest

package server_test

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
	"github.com/prankyman/wyo/internal/server"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/daykit"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// dayCase is the accounts of a made-up day: how many of each marketplace.
type dayCase struct {
	name        string
	wildberries int
	ozon        int
	yandex      int
	megamarket  int
}

// madeUpDay is what a made-up day left behind: the wyo server, the one address of the fakes, every address its outbound
// gate was asked to call, the journal, and for each marketplace the accounts added and the call logs of their fakes.
type madeUpDay struct {
	app      *server.App
	fakeURL  string
	recorded []string
	rows     []store.JournalEntry
	accounts map[string][]int64
	controls map[string][]*fakekit.Control
}

// runAMadeUpDay runs the wyo server's scheduler through a made-up day with «External API» empty, behind an outbound gate that
// records every address its clients are asked to call, for the accounts of tc. Each account's fake holds a product with its
// numbers in a warehouse of the seller and in one of the marketplace's own, so that the day's readings of the catalogue and the
// stock find something, and a sale of it with its return, for the readings of the sales (Plan 10). Яндекс Маркет gets two
// orders, one a test order.
func runAMadeUpDay(t *testing.T, tc dayCase) *madeUpDay {
	t.Helper()

	clk := clock.NewFixed(synckit.Noon())
	fake := fakeMarketplaces(t, clk)
	gate, record := recordingGate(t, fake.URL)

	var day *daykit.Day

	app := openApp(t, server.Options{
		Clock: clk, Gate: gate, Random: synckit.Middle{}, Location: synckit.Noon().Location(), NewLock: locksOf(&day), Fork: forksOf(&day),
		Wait: func(ctx context.Context, d time.Duration) error {
			if day == nil { // before the day: the reading of the new accounts' warehouses, which moves the clock itself
				clk.Advance(d)

				return ctx.Err()
			}

			return day.Wait(ctx, d)
		},
	})

	left := &madeUpDay{app: app, fakeURL: fake.URL, accounts: map[string][]int64{}, controls: map[string][]*fakekit.Control{}}

	for i := range tc.wildberries {
		// Each account is of a seller of its own. Two accounts of one seller share the seller's budget (Plan 12, section K; the
		// caller's test TestTwoAccountsOfOneSellerShareTheSellersBudget): each reading of one then waits for the other's, every
		// job's next run comes later, and the day holds fewer readings than its 30 minutes give — fewer by how the two happen to
		// take turns. The exact counts below are those of accounts that read on budgets of their own.
		name, seller := []string{"north", "south"}[i], []string{fakeSeller, anotherSeller}[i]
		text := tokenOf(t.Name()+name, seller, clk.Now())
		control := fakekit.NewControl(fake.URL, text, fake.Client())

		left.accounts["wildberries"] = append(left.accounts["wildberries"], addAccountOf(t, app, name, text, seller, clk.Now()))
		left.controls["wildberries"] = append(left.controls["wildberries"], control)
		seedWildberriesStock(t, control)
		seedWildberriesSales(t, control)
	}

	for range tc.ozon {
		id, key := addOzonAccount(t, app, fake.URL, "east", clk.Now())
		control := fakekit.NewControl(fake.URL+"/"+ozonHost, key["api_key"], fake.Client())

		left.accounts["ozon"] = append(left.accounts["ozon"], id)
		left.controls["ozon"] = append(left.controls["ozon"], control)
		seedOzonStock(t, control)
		seedOzonSales(t, control)
	}

	for range tc.yandex {
		id := addYandexAccount(t, app, fake.URL, "west", clk.Now())
		key := "yandex-west-" + strings.ReplaceAll(t.Name(), "/", "-")
		control := fakekit.NewControl(fake.URL+"/"+yandexHost, key, nil)

		left.accounts["yandex"] = append(left.accounts["yandex"], id)
		left.controls["yandex"] = append(left.controls["yandex"], control)
		seedYandexStock(t, control)
		seedYandexSales(t, control)

		// Orders arrive during the day, one of them a test order: with «Внешний API» empty they are only read.
		for _, test := range []bool{false, true} {
			controlDo(t, control, "/__control/orders", map[string]any{
				"campaign_id": 5001, "fake": test, "items": []map[string]any{{"offer_id": "SHIRT", "count": 1, "required_instance_types": []string{"CIS"}}},
			}, nil)
		}
	}

	for range tc.megamarket {
		id, token := addMegamarketAccount(t, app, fake.URL, "south", clk.Now())
		control := fakekit.NewControl(fake.URL+"/"+megamarketHost, token, nil)

		left.accounts["megamarket"] = append(left.accounts["megamarket"], id)
		left.controls["megamarket"] = append(left.controls["megamarket"], control)

		// Shipments of the day, a DBS one and a C&C one, and the stock of their two places. The day's orders and stock jobs wake at
		// the same moment and which of them goes first is not fixed, so the two places are learned (the writes the first reading of
		// the orders makes) before the day starts: every reading of the stock then reads both.
		seedMegamarketOrders(t, control, clk.Now())

		if err := app.Store.Do(t.Context(), func(q *store.Queries) error {
			return q.LearnWarehouses(t.Context(), id, []store.Warehouse{
				{Number: "77", Name: "Север"}, {Number: "91", Name: "Магазин на Ленина", Shop: "STORE-1"},
			}, clk.Now())
		}); err != nil {
			t.Fatalf("LearnWarehouses: %v", err)
		}
	}

	// The accounts service reads an account's warehouses when it saves the account (internal/accounts), and the job of the
	// warehouses comes only once a day: the day's readings of the seller's stock need them.
	if err := app.Engine.RunWarehouses(t.Context()); err != nil {
		t.Fatalf("RunWarehouses: %v", err)
	}

	// One party per scheduled job: the copy's and the engine's (the exchange's are not scheduled while the connection to a
	// fulfilment centre is switched off).
	day = daykit.New(clk, len(app.Jobs()), clk.Now().Add(24*time.Hour))

	if err := app.RunWith(t.Context(), func(ctx context.Context) error {
		select {
		case <-day.Done():
		case <-ctx.Done():
		}

		return nil
	}); err != nil {
		t.Fatalf("RunWith: %v", err)
	}

	rows, err := app.Store.Read().JournalEntries(t.Context(), store.JournalFilter{PageSize: 100000})
	if err != nil {
		t.Fatalf("JournalEntries: %v", err)
	}

	left.recorded, left.rows = record.all(), rows

	return left
}

// reading is a method of a marketplace that reads its catalogue or its stock, as the end of the path of a call in its fake's call
// log (which may begin with the host), and how many times a made-up day of 24 hours asks it with one account: the catalogue
// every hour and the stock of each place every 30 minutes (the first reading comes one period after the start, so 24 and 47),
// the names of the marketplace's own warehouses once a day; 0 says it is asked at least once, because other readings share it.
type reading struct {
	path  string
	times int
}

var readings = map[string][]reading{
	"wildberries": {{"/content/v2/get/cards/list", 24}, {"/api/v3/stocks/1001", 47}, {"/api/analytics/v1/stocks-report/wb-warehouses", 47}},
	"ozon": {
		// Each reading of the catalogue asks a page of the products «ALL», the empty page that ends them and the one of the archived.
		{"/v3/product/list", 3 * 24},
		{"/v3/product/info/list", 24},
		{"/v1/product/info/warehouse/stocks", 47},
		{"/v1/product/info/stocks-by-warehouse/fbo", 47},
		{"/v1/warehouse/ozon/list", 1},
	},
	"yandex": {
		// The one request more than the 24 readings names the lines of the orders; the lists of the cabinet's warehouses are
		// read for the orders as well.
		{"/v2/businesses/7001/offer-mappings", 24 + 1},
		{"/v3/businesses/7001/offers/stocks", 47},
		{"/v2/campaigns/5002/offers/stocks", 47},
		{"/v2/warehouses", 1},
		{"/v2/businesses/7001/warehouses", 0},
	},
	"megamarket": {
		// The new shipments are searched at each of the 47 readings of the orders (one page), and read by order/get once, at the first;
		// their states are read by order/get at every reading, one request of at most 50. The sales (Plan 16) search the delivered
		// shipments too: the quick reading of the last 30 days at each of its 47 readings, and the history of a year once, a month a
		// window — 13 windows, since a year back from the 18th is the last 12 days of a month, 11 whole months and 18 days.
		{"/api/market/v1/orderService/order/search", 47 + 47 + 13},
		{"/api/market/v2/orderService/order/get", 1 + 47},
		// The catalogue's one page of cards and its one request of the names, every hour.
		{"/api/merchantIntegration/assortment/v1/card/get", 24},
		{"/api/merchantIntegration/assortment/v1/card/getAttributes", 24},
		// The stock of the two places the shipments named, every 30 minutes.
		{"/api/merchantIntegration/assortment/v1/stock/get", 2 * 47},
		// The shops, active and switched off, are listed once in the day's start, with the warehouses.
		{"/api/merchantIntegration/cc/v1/store/find", 2},
	},
}

// Rule R3, alone by default (plan 3, section F; plan 5, section F; plan 9, section H): the wyo server's scheduler runs through
// a made-up day with «External API» empty, behind an outbound gate that records every address its clients are asked to call.
// With accounts, only the hosts of their marketplaces appear (here through the fakes on one address), besides the release
// address and the certificate authority; a marketplace with no account is never reached (Яндекс Маркет's host among them);
// with no account, no marketplace host appears at all. The day's readings of the catalogue and of the stock of every account
// happen, each one at its own marketplace: the hosts of the catalogue and of the report of Wildberries' own warehouses are
// reached only with a Wildberries account. Widened by Plan 10 (section J): the readings of the sales and the returns of every
// account happen at its own marketplace too, and what they read is kept.
func TestAMadeUpDayReachesOnlyTheMarketplacesOfTheAccounts(t *testing.T) {
	t.Parallel()

	cases := []dayCase{
		{name: "no account"},
		{name: "two Wildberries accounts of two sellers", wildberries: 2},
		{name: "a Wildberries and an Ozon account", wildberries: 1, ozon: 1},
		{name: "a Wildberries, an Ozon and a Яндекс Маркет account", wildberries: 1, ozon: 1, yandex: 1},
		{name: "an account of each of the four marketplaces", wildberries: 1, ozon: 1, yandex: 1, megamarket: 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			day := runAMadeUpDay(t, tc)
			recorded, rows := day.recorded, day.rows

			onlyMarketplacesThroughTheFake(t, recorded, day.fakeURL)

			if tc.wildberries+tc.ozon+tc.yandex+tc.megamarket == 0 {
				if len(recorded) != 0 || len(rows) != 0 {
					t.Fatalf("with no account the wyo server reached %v and journaled %d requests", recorded, len(rows))
				}

				return
			}

			// Every 30 minutes for a day: the readings happened, each one a journal row, each one recorded by the gate.
			reached := map[string]bool{}
			for _, line := range recorded {
				_, address, _ := strings.Cut(line, " ")
				reached[hostOfFake(address, day.fakeURL)] = true
			}

			if !reached["marketplace-api.wildberries.ru"] || !reached["statistics-api.wildberries.ru"] || len(rows) < 2*48 {
				t.Fatalf("hosts %v, %d journal rows, %d recorded addresses: the day's readings did not happen", reached, len(rows), len(recorded))
			}

			if reached[ozonHost] != (tc.ozon > 0) {
				t.Fatalf("Ozon's host reached: %v, with %d Ozon accounts; hosts %v", reached[ozonHost], tc.ozon, reached)
			}

			if reached[yandexHost] != (tc.yandex > 0) {
				t.Fatalf("Яндекс Маркет's host reached: %v, with %d accounts of it; hosts %v", reached[yandexHost], tc.yandex, reached)
			}

			if reached[megamarketHost] != (tc.megamarket > 0) {
				t.Fatalf("Мегамаркет's host reached: %v, with %d accounts of it; hosts %v", reached[megamarketHost], tc.megamarket, reached)
			}

			// The catalogue and the report of Wildberries' own warehouses are other hosts of Wildberries: with an account of it they
			// are reached, without one they are not.
			for _, host := range []string{"content-api.wildberries.ru", "seller-analytics-api.wildberries.ru"} {
				if reached[host] != (tc.wildberries > 0) {
					t.Fatalf("%s reached: %v, with %d Wildberries accounts; hosts %v", host, reached[host], tc.wildberries, reached)
				}
			}

			// Nothing but readings reached a marketplace: no box report, status, courier's code or confirmation of a shipment.
			for _, row := range rows {
				if strings.HasSuffix(row.Path, "/boxes") || strings.HasSuffix(row.Path, "/verifyEac") || strings.HasSuffix(row.Path, "/confirm") ||
					(strings.HasSuffix(row.Path, "/status") && !strings.HasSuffix(row.Path, "/identifiers/status")) {
					t.Fatalf("with «Внешний API» empty the wyo server wrote %s %s", row.Method, row.Path)
				}
			}

			// The readings of the catalogue and of the stock of each account reached its fake, and what they read is kept: the
			// product, and its numbers in the seller's warehouse and in the marketplace's own.
			for code, controls := range day.controls {
				for i, control := range controls {
					calls, err := control.Calls(t.Context())
					if err != nil {
						t.Fatalf("Calls of the %s fake: %v", code, err)
					}

					for _, r := range readings[code] {
						got := answered(calls, r.path)
						if (r.times == 0 && got == 0) || (r.times > 0 && got != r.times) {
							t.Errorf("the day's calls of a %s account asked %s %d times, want %d (0: at least once); the fake's answers %v, "+
								"the journal's outcomes %v", code, r.path, got, r.times, statusesOf(calls, r.path), outcomesOf(rows, r.path))
						}
					}

					products, err := day.app.Store.Read().Products(t.Context(), day.accounts[code][i])
					if err != nil || len(products) != 1 {
						t.Errorf("the %s account keeps %d products, %v; want its one", code, len(products), err)
					}

					if code == "megamarket" {
						// Мегамаркет's sales are read by order/search, counted above; the two shipments the day starts with are not
						// delivered, so no sale is kept. Every call its fake logged is one of its nine methods.
						onlyTheNineMethodsOfMegamarket(t, calls)

						continue
					}

					for _, end := range salesReadings[code] {
						if answered(calls, end) == 0 {
							t.Errorf("the day's calls of a %s account never read %s", code, end)
						}
					}

					sales, err := day.app.Store.Read().CountSalesOfAccount(t.Context(), day.accounts[code][i])
					if err != nil || sales < 2 {
						t.Errorf("the %s account keeps %d records of sales, %v; want its sale and its return", code, sales, err)
					}
				}
			}
		})
	}
}

// onlyTheNineMethodsOfMegamarket fails for a call in the fake Мегамаркет's log that is not a POST of one of the nine methods the
// wyo server reads with (rule R3: with «Внешний API» empty it only reads): the two order methods, the shops, the catalogue's two,
// the stock, and the three of the advertising report, which only ask for a report of the seller's own data (Plan 16). It also fails
// unless every one of the nine was asked in the day.
func onlyTheNineMethodsOfMegamarket(t *testing.T, calls []fakekit.Call) {
	t.Helper()

	seen := map[string]bool{}

	for _, c := range calls {
		if c.Method != http.MethodPost || (!slices.Contains(megamarketOrderPaths, c.Path) && !slices.Contains(megamarketHeaderPaths, c.Path)) {
			t.Errorf("the wyo server called %s %s at the fake Мегамаркет: not one of its nine methods", c.Method, c.Path)
		}

		seen[c.Path] = true
	}

	for _, path := range slices.Concat(megamarketOrderPaths, megamarketHeaderPaths) {
		if !seen[path] {
			t.Errorf("the day's calls of a Мегамаркет account never asked %s", path)
		}
	}
}

// answered counts the calls of a fake's log that ended with an answer of 200 at a method, given as the end of its path.
// statusesOf counts the fake's answers to the calls of a path by their status, for a failure's message.
func statusesOf(calls []fakekit.Call, path string) map[int]int {
	got := map[int]int{}

	for _, c := range calls {
		if strings.HasSuffix(c.Path, path) {
			got[c.Status]++
		}
	}

	return got
}

// outcomesOf counts the journal's rows of a path by their outcome, for a failure's message.
func outcomesOf(rows []store.JournalEntry, path string) map[string]int {
	got := map[string]int{}

	for _, row := range rows {
		if strings.HasSuffix(row.Path, path) || strings.Contains(row.Path, strings.TrimPrefix(path, "/")) {
			got[row.Outcome]++
		}
	}

	return got
}

func answered(calls []fakekit.Call, path string) int {
	n := 0

	for _, c := range calls {
		if strings.HasSuffix(c.Path, path) && c.Status == http.StatusOK {
			n++
		}
	}

	return n
}

// ozonWrites are the methods of Ozon that change a product or its stock, or take it out of the catalogue (the description file
// api/ozon/seller-api.json holds each of them).
var ozonWrites = map[string]bool{
	"/v2/products/stocks": true, "/v3/product/import": true, "/v1/product/import-by-sku": true, "/v1/product/attributes/update": true,
	"/v1/product/pictures/import": true, "/v2/product/pictures/import": true, "/v1/product/archive": true, "/v1/product/unarchive": true,
	"/v2/products/delete": true, "/v1/product/import/prices": true, "/v1/product/update/offer-id": true, "/v1/product/digital/stocks/import": true,
}

// yandexWrites are the ends of the paths of the methods of Яндекс Маркет that change an offer, its card or its stock (the
// description files in api/yandex/paths hold each of them); setting the stock of a shop, PUT .../offers/stocks, shares its
// path with the reading of it, so it is told by its method.
var yandexWrites = []string{
	"/offers/stocks/update", "/offer-mappings/update", "/offer-cards/update", "/offer-mappings/archive", "/offer-mappings/unarchive",
	"/offer-mappings/delete", "/offers/update", "/offers/delete",
}

// writesStockOrProducts says whether a call of a marketplace's API changes a stock or a product: Wildberries' PUT and DELETE of
// /api/v3/stocks/{warehouseId} (its POST reads) and every method that changes a card, Ozon's and Яндекс Маркет's listed above.
// The path may begin with the host, as in the call log of an in-process fake.
func writesStockOrProducts(method, path string) bool {
	if first, rest, found := strings.Cut(strings.TrimPrefix(path, "/"), "/"); found && strings.Contains(first, ".") {
		path = "/" + rest
	}

	switch {
	case ozonWrites[path]:
		return true
	case strings.HasPrefix(path, "/api/v3/stocks/"):
		return method != http.MethodPost
	case strings.HasPrefix(path, "/content/v2/cards/"):
		// Its two reading methods: the limits of the cards and the list of the cards' errors.
		return path != "/content/v2/cards/limits" && path != "/content/v2/cards/error/list"
	case method == http.MethodPut && strings.HasSuffix(path, "/offers/stocks"):
		return true
	}

	return slices.ContainsFunc(yandexWrites, func(end string) bool { return strings.HasSuffix(path, end) })
}

// TestTheWritingMethodsOfStockAndProductsAreToldFromTheReadingOnes proves the eye of TestNoStockOrProductIsWrittenToAnyMarketplace:
// every writing method of the three marketplaces is recognised, and the methods the wyo server reads with are not.
func TestTheWritingMethodsOfStockAndProductsAreToldFromTheReadingOnes(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		method string
		path   string
		writes bool
	}{
		{name: "Wildberries sets a stock", method: http.MethodPut, path: "/api/v3/stocks/1001", writes: true},
		{name: "Wildberries deletes a stock", method: http.MethodDelete, path: "/marketplace-api.wildberries.ru/api/v3/stocks/1001", writes: true},
		{name: "Wildberries changes a card", method: http.MethodPost, path: "/content/v2/cards/update", writes: true},
		{name: "Wildberries moves a card", method: http.MethodPost, path: "/content-api.wildberries.ru/content/v2/cards/moveNm", writes: true},
		{name: "Wildberries reads a warehouse's stock", method: http.MethodPost, path: "/api/v3/stocks/1001"},
		{name: "Wildberries reads the catalogue", method: http.MethodPost, path: "/content/v2/get/cards/list"},
		{name: "Wildberries reads the cards' limits", method: http.MethodGet, path: "/content/v2/cards/limits"},
		{name: "Wildberries reads its own warehouses' report", method: http.MethodPost, path: "/api/analytics/v1/stocks-report/wb-warehouses"},
		{name: "Ozon sets a stock", method: http.MethodPost, path: "/v2/products/stocks", writes: true},
		{name: "Ozon imports a product", method: http.MethodPost, path: "/api-seller.ozon.ru/v3/product/import", writes: true},
		{name: "Ozon archives a product", method: http.MethodPost, path: "/v1/product/archive", writes: true},
		{name: "Ozon deletes a product", method: http.MethodPost, path: "/v2/products/delete", writes: true},
		{name: "Ozon sets prices", method: http.MethodPost, path: "/v1/product/import/prices", writes: true},
		{name: "Ozon renames an article", method: http.MethodPost, path: "/v1/product/update/offer-id", writes: true},
		{name: "Ozon lists the catalogue", method: http.MethodPost, path: "/v3/product/list"},
		{name: "Ozon reads the details", method: http.MethodPost, path: "/v3/product/info/list"},
		{name: "Ozon reads a seller's warehouse", method: http.MethodPost, path: "/v1/product/info/warehouse/stocks"},
		{name: "Ozon reads its own warehouses", method: http.MethodPost, path: "/v1/product/info/stocks-by-warehouse/fbo"},
		{name: "Яндекс Маркет updates the stock of warehouses", method: http.MethodPost, path: "/v3/businesses/7001/offers/stocks/update", writes: true},
		{name: "Яндекс Маркет updates the stock of a shop", method: http.MethodPut, path: "/v2/campaigns/5002/offers/stocks", writes: true},
		{name: "Яндекс Маркет changes an offer's mapping", method: http.MethodPost, path: "/api.partner.market.yandex.ru/v2/businesses/7001/offer-mappings/update", writes: true},
		{name: "Яндекс Маркет changes an offer's card", method: http.MethodPost, path: "/v2/businesses/7001/offer-cards/update", writes: true},
		{name: "Яндекс Маркет archives an offer", method: http.MethodPost, path: "/v2/businesses/7001/offer-mappings/archive", writes: true},
		{name: "Яндекс Маркет unarchives an offer", method: http.MethodPost, path: "/v2/businesses/7001/offer-mappings/unarchive", writes: true},
		{name: "Яндекс Маркет deletes an offer", method: http.MethodPost, path: "/v2/businesses/7001/offer-mappings/delete", writes: true},
		{name: "Яндекс Маркет reads the offers", method: http.MethodPost, path: "/v2/businesses/7001/offer-mappings"},
		{name: "Яндекс Маркет reads the stock of warehouses", method: http.MethodPost, path: "/v3/businesses/7001/offers/stocks"},
		{name: "Яндекс Маркет reads the stock of a shop", method: http.MethodPost, path: "/v2/campaigns/5002/offers/stocks"},
		{name: "Яндекс Маркет reads its own warehouses", method: http.MethodGet, path: "/v2/warehouses"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := writesStockOrProducts(tc.method, tc.path); got != tc.writes {
				t.Fatalf("%s %s: written %v, want %v", tc.method, tc.path, got, tc.writes)
			}
		})
	}
}

// Rule R3, alone (plan 9, section H): nothing is written to any marketplace's stock or products. A made-up day of readings with
// an account at each of the three fakes leaves no call of a writing method of stock or products in any fake's call log, and no
// such row in the journal; the day's readings did reach the fakes, so the look is made on calls that exist.
func TestNoStockOrProductIsWrittenToAnyMarketplace(t *testing.T) {
	t.Parallel()

	day := runAMadeUpDay(t, dayCase{wildberries: 1, ozon: 1, yandex: 1})
	reads := 0

	for code, controls := range day.controls {
		for _, control := range controls {
			calls, err := control.Calls(t.Context())
			if err != nil {
				t.Fatalf("Calls of the %s fake: %v", code, err)
			}

			for _, c := range calls {
				if writesStockOrProducts(c.Method, c.Path) {
					t.Errorf("the wyo server called a writing method of the %s fake: %s %s", code, c.Method, c.Path)
				}

				if slices.ContainsFunc(readings[code], func(r reading) bool { return strings.HasSuffix(c.Path, r.path) }) {
					reads++
				}
			}
		}
	}

	for _, row := range day.rows {
		if writesStockOrProducts(row.Method, row.Path) {
			t.Errorf("the journal holds a writing method of stock or products: %s %s", row.Method, row.Path)
		}
	}

	if reads < 3*48 {
		t.Fatalf("only %d readings of the catalogue and the stock reached the three fakes in the day: the look proves nothing", reads)
	}
}
