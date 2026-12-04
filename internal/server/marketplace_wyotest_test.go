//go:build wyotest

package server_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	gosync "sync"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
	fakemegamarket "github.com/prankyman/wyo/internal/fakes/megamarket"
	fakeozon "github.com/prankyman/wyo/internal/fakes/ozon"
	"github.com/prankyman/wyo/internal/fakes/ozonperformance"
	fakewb "github.com/prankyman/wyo/internal/fakes/wildberries"
	fakeyandex "github.com/prankyman/wyo/internal/fakes/yandex"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/outbound"
	"github.com/prankyman/wyo/internal/server"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/apikit"
)

// The helpers of the tests that point a test build's wyo server at the fake Wildberries (only a build made with the
// wyotest tag may be given a fake marketplace's address).

// wildberriesHosts are the hosts the Wildberries adapter calls.
var wildberriesHosts = []string{
	"marketplace-api.wildberries.ru", "marketplace-api-sandbox.wildberries.ru", "common-api.wildberries.ru", "statistics-api.wildberries.ru",
	"content-api.wildberries.ru", "content-api-sandbox.wildberries.ru", "seller-analytics-api.wildberries.ru", "finance-api.wildberries.ru",
	"advert-api.wildberries.ru",   // the advertising (Plan 12)
	"supplies-api.wildberries.ru", // the deliveries to its own warehouses (Plan 14)
}

// ozonHost is the host the Ozon adapter calls.
const ozonHost = "api-seller.ozon.ru"

// yandexHost is Яндекс Маркет's API host, the first part of the path of a call to the fake Яндекс Маркет.
const yandexHost = "api.partner.market.yandex.ru"

// megamarketHost is Мегамаркет's API host, the first part of the path of a call to the fake Мегамаркет.
const megamarketHost = "api.megamarket.tech"

// fakeSeller is the profile id the fake Wildberries gives every seller.
const fakeSeller = "00000000-0000-0000-0000-000000000001"

// anotherSeller is the profile id of a second seller, for an account whose requests draw from a budget of their own.
const anotherSeller = "00000000-0000-0000-0000-000000000002"

// fakeWildberries starts the fake Wildberries on the test's clock: a slow answer moves the clock instead of waiting.
func fakeWildberries(t *testing.T, clk *clock.Fixed) *httptest.Server {
	t.Helper()

	fake := httptest.NewServer(fakewb.New(fakewb.Options{Clock: clk, Delay: fakekit.ClockDelayer{Clock: clk}}).Handler())
	t.Cleanup(fake.Close)

	return fake
}

// addresses is the record of every address the wyo server's clients were asked to call, with its purpose.
type addresses struct {
	mu   gosync.Mutex
	list []string
}

func (a *addresses) add(p outbound.Purpose, u *url.URL) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.list = append(a.list, string(p)+" "+u.String())
}

func (a *addresses) all() []string {
	a.mu.Lock()
	defer a.mu.Unlock()

	return append([]string(nil), a.list...)
}

// fakeMarketplaces starts the fake Wildberries, the fake Ozon, the fake Яндекс Маркет and the fake Мегамаркет on one address,
// as the fakes program serves them, on the test's clock.
func fakeMarketplaces(t *testing.T, clk *clock.Fixed) *httptest.Server {
	t.Helper()

	wb := fakewb.New(fakewb.Options{Clock: clk, Delay: fakekit.ClockDelayer{Clock: clk}})
	oz := fakeozon.New(fakeozon.Options{Clock: clk, Delay: fakekit.ClockDelayer{Clock: clk}})
	ya := fakeyandex.New(fakeyandex.Options{Clock: clk, Delay: fakekit.ClockDelayer{Clock: clk}})
	mm := fakemegamarket.New(fakemegamarket.Options{Clock: clk, Delay: fakekit.ClockDelayer{Clock: clk}})
	// Ozon's advertising cabinet answers its own host on the same address, as cmd/wyofakes serves it (Plan 12).
	cabinet := ozonperformance.New(ozonperformance.Options{Clock: clk, Delay: fakekit.ClockDelayer{Clock: clk}})

	fake := httptest.NewServer(fakekit.HostRouter(wb.Handler(), oz, ya, cabinet, mm))
	t.Cleanup(fake.Close)

	return fake
}

// addOzonAccount sets a key up at the fake Ozon (the role Admin, one FBS warehouse, living 60 days) and saves its account
// the way the accounts service does, without asking: the key's two fields packed in the secret store, the row as checked
// now. It returns the account and the key.
func addOzonAccount(t *testing.T, app *server.App, fakeURL, name string, now time.Time) (int64, marketplace.Key) {
	t.Helper()

	key := marketplace.Key{"client_id": fmt.Sprint(700000 + len(name)), "api_key": "ozon-" + name + "-" + strings.ReplaceAll(t.Name(), "/", "-")}
	expires := now.Add(60 * 24 * time.Hour)

	if err := fakekit.NewControl(fakeURL+"/"+ozonHost, key["api_key"], nil).Do(t.Context(), http.MethodPost, "/__control/setup", map[string]any{
		"client_id": key["client_id"], "seller_name": "Продавец " + name, "expires_at": expires,
		"roles": []map[string]any{{"name": "Admin", "methods": []string{}}}, "warehouses": []map[string]any{{"id": 1001, "name": "Склад FBS"}},
		"products": []map[string]any{{"sku": 2001, "offer_id": "SHIRT", "name": "Рубашка", "barcodes": []string{"4600001"}}},
	}, nil); err != nil {
		t.Fatalf("set the key up at the fake Ozon: %v", err)
	}

	secret := "account." + name + ".key"
	packed := marketplace.PackKey([]marketplace.KeyField{{Name: "client_id"}, {Name: "api_key", Secret: true}}, key)

	if err := app.Vault.Put(t.Context(), secret, packed); err != nil {
		t.Fatalf("Vault.Put: %v", err)
	}

	var id int64

	if err := app.Store.Do(t.Context(), func(q *store.Queries) error {
		row, err := q.InsertAccount(t.Context(), store.Account{
			Marketplace: "ozon", Name: name, State: "working", SellerProfileID: key["client_id"], SecretName: secret,
			KeyLast4: key["api_key"][len(key["api_key"])-4:], KeyFields: []store.KeyField{{Name: "client_id", Value: key["client_id"]}},
			KeyExpiresAt: expires, Categories: []string{"posting_fbs", "warehouse", "posting_fbo", "product", "seller_info"},
			DeadlineHours: 48, LastSuccessAt: now, CreatedAt: now,
		})
		id = row.ID

		return err
	}); err != nil {
		t.Fatalf("InsertAccount: %v", err)
	}

	return id, key
}

// addYandexAccount sets a key up at the fake Яндекс Маркет (the cabinet 7001 with every level, one FBS shop and its
// warehouse) and saves its account the way the accounts service does, without asking. It returns the account.
func addYandexAccount(t *testing.T, app *server.App, fakeURL, name string, now time.Time) int64 {
	t.Helper()

	key := "yandex-" + name + "-" + strings.ReplaceAll(t.Name(), "/", "-")

	if err := fakekit.NewControl(fakeURL+"/"+yandexHost, key, nil).Do(t.Context(), http.MethodPost, "/__control/setup", map[string]any{
		"business": map[string]any{"id": 7001, "name": "Кабинет " + name}, "scopes": []string{"ALL_METHODS"},
		"campaigns":  []map[string]any{{"id": 5001, "name": "shop.test", "placement_type": "FBS"}},
		"warehouses": []map[string]any{{"id": 301, "name": "Склад FBS", "models": []map[string]any{{"placement_type": "FBS", "campaign_id": 5001}}}},
	}, nil); err != nil {
		t.Fatalf("set the key up at the fake Яндекс Маркет: %v", err)
	}

	secret := "account." + name + ".key"
	if err := app.Vault.Put(t.Context(), secret, key); err != nil {
		t.Fatalf("Vault.Put: %v", err)
	}

	var id int64

	if err := app.Store.Do(t.Context(), func(q *store.Queries) error {
		row, err := q.InsertAccount(t.Context(), store.Account{
			Marketplace: "yandex", Name: name, State: "working", SellerProfileID: "7001", SecretName: secret, KeyLast4: key[len(key)-4:],
			Categories: []string{"orders", "products", "orders_write"}, DeadlineHours: 48, LastSuccessAt: now, CreatedAt: now,
			HookText: "hook-" + name,
		})
		id = row.ID

		return err
	}); err != nil {
		t.Fatalf("InsertAccount: %v", err)
	}

	return id
}

// recordingGate is the outbound gate of a test build pointed at the fake marketplace, recording every address.
func recordingGate(t *testing.T, fakeURL string) (*outbound.Gate, *addresses) {
	t.Helper()

	record := &addresses{}

	gate, err := outbound.New(outbound.Options{Version: "9.9.9", MarketplaceURL: fakeURL, Observe: record.add})
	if err != nil {
		t.Fatalf("outbound.New: %v", err)
	}

	return gate, record
}

// token is a made-up Personal token of the fake's seller with the five categories the wyo server reads with (the orders, the
// statistics, the catalogue, the report of Wildberries' own warehouses and the realization reports), living 180 days from now; id
// makes it the test's own (the fake keeps a state per token).
func token(id string, now time.Time) string { return tokenOf(id, fakeSeller, now) }

// tokenOf is token of the seller given.
func tokenOf(id, seller string, now time.Time) string {
	return fakewb.MakeToken(fakewb.TokenClaims{
		ID: id, Seller: seller, Type: fakewb.TokenPersonal, Expires: now.Add(180 * 24 * time.Hour),
		Categories: fakewb.CategoryMarketplace | fakewb.CategoryStatistics | fakewb.CategoryContent | fakewb.CategoryAnalytics | fakewb.CategoryFinance,
	})
}

// suppliesToken is token with «Поставки» too, which opens the deliveries to Wildberries' own warehouses (Plan 14).
func suppliesToken(id string, now time.Time) string {
	return fakewb.MakeToken(fakewb.TokenClaims{
		ID: id, Seller: fakeSeller, Type: fakewb.TokenPersonal, Expires: now.Add(180 * 24 * time.Hour),
		Categories: fakewb.CategoryMarketplace | fakewb.CategoryStatistics | fakewb.CategoryContent | fakewb.CategoryAnalytics |
			fakewb.CategoryFinance | fakewb.CategorySupplies,
	})
}

// addAccount saves an account the way the accounts service does, without asking the marketplace: its token in the secret
// store, its row as checked now.
func addAccount(t *testing.T, app *server.App, name, tokenText string, now time.Time) int64 {
	t.Helper()

	return addAccountOf(t, app, name, tokenText, fakeSeller, now)
}

// addAccountOf is addAccount of the seller given.
func addAccountOf(t *testing.T, app *server.App, name, tokenText, seller string, now time.Time) int64 {
	t.Helper()

	secret := "account." + name + ".key"
	if err := app.Vault.Put(t.Context(), secret, tokenText); err != nil {
		t.Fatalf("Vault.Put: %v", err)
	}

	var id int64

	if err := app.Store.Do(t.Context(), func(q *store.Queries) error {
		row, err := q.InsertAccount(t.Context(), store.Account{
			Marketplace: "wildberries", Name: name, State: "working", SellerProfileID: seller, SecretName: secret,
			KeyLast4: tokenText[len(tokenText)-4:], KeyType: "personal", KeyExpiresAt: now.Add(180 * 24 * time.Hour),
			Categories: []string{"marketplace", "statistics"}, DeadlineHours: 48, LastSuccessAt: now, CreatedAt: now,
		})
		id = row.ID

		return err
	}); err != nil {
		t.Fatalf("InsertAccount: %v", err)
	}

	return id
}

// onlyMarketplacesThroughTheFake fails for an address that is not a marketplace host reached through the fake.
func onlyMarketplacesThroughTheFake(t *testing.T, recorded []string, fakeURL string) {
	t.Helper()

	for _, line := range recorded {
		purpose, address, _ := strings.Cut(line, " ")

		switch outbound.Purpose(purpose) {
		case outbound.PurposeRelease, outbound.PurposeAuthority:
			continue
		case outbound.PurposeMarketplace:
			if hostOfFake(address, fakeURL) != "" {
				continue
			}
		case outbound.PurposeLocal, outbound.PurposeFulfilment:
			// With «Внешний API» empty (rule R3) the fulfilment centre is never reached.
		}

		t.Fatalf("the wyo server reached %s (purpose %s): only the marketplaces' hosts, the release address and the "+
			"certificate authority may appear", address, purpose)
	}
}

// hostOfFake is the marketplace host an address reaches through the fake, or "".
func hostOfFake(address, fakeURL string) string {
	rest, ok := strings.CutPrefix(address, fakeURL+"/")
	if !ok {
		return ""
	}

	host, _, _ := strings.Cut(rest, "/")
	for _, known := range append([]string{ozonHost, yandexHost, megamarketHost}, wildberriesHosts...) {
		if host == known {
			return host
		}
	}

	return ""
}

// controlDo makes one control call of a fake that must succeed.
func controlDo(t *testing.T, control *fakekit.Control, path string, in, out any) {
	t.Helper()

	if err := control.Do(t.Context(), http.MethodPost, path, in, out); err != nil {
		t.Fatalf("control %s %v: %v", path, in, err)
	}
}

// seedWildberriesStock gives the fake Wildberries behind control one product of one size, in stock at the seller's warehouse
// 1001 and at warehouse 507 of Wildberries' own, so that the readings of the catalogue and of both kinds of stock find
// something.
func seedWildberriesStock(t *testing.T, control *fakekit.Control) {
	t.Helper()

	var made struct {
		ChrtID uint64 `json:"chrt_id"`
	}

	controlDo(t, control, "/__control/products", map[string]any{"article": "SHIRT", "title": "Рубашка", "tech_size": "M", "skus": []string{"4600001"}}, &made)
	controlDo(t, control, "/__control/stocks", map[string]any{"warehouse_id": 1001, "chrt_id": made.ChrtID, "amount": 7}, nil)
	controlDo(t, control, "/__control/wb-stock", map[string]any{
		"chrt_id": made.ChrtID, "warehouse_id": 507, "warehouse_name": "Коледино", "region_name": "Центральный",
		"quantity": 12, "in_way_to_client": 3, "in_way_from_client": 1,
	}, nil)
}

// seedOzonStock gives the product SHIRT of a fake Ozon set up by addOzonAccount (the product 1 000 001) stock at the seller's
// warehouse 1001 and at warehouse 2001 of Ozon's own.
func seedOzonStock(t *testing.T, control *fakekit.Control) {
	t.Helper()

	controlDo(t, control, "/__control/stock/seller", map[string]any{"warehouse_id": 1001, "product_id": 1_000_001, "present": 9, "reserved": 2}, nil)
	controlDo(t, control, "/__control/stock/ozon", map[string]any{"warehouse_id": 2001, "name": "Хоругвино", "product_id": 1_000_001, "present": 20, "reserved": 4}, nil)
}

// seedYandexStock sets the fake Яндекс Маркет behind control up with a shop of FBS (5001) and one of FBY (5002) and the
// product SHIRT, in stock at the seller's warehouse 301 and at warehouse 9001 of Яндекс Маркет's own, read at the shop of FBY.
func seedYandexStock(t *testing.T, control *fakekit.Control) {
	t.Helper()

	controlDo(t, control, "/__control/setup", map[string]any{
		"campaigns": []map[string]any{{"id": 5001, "name": "shop.test", "placement_type": "FBS"}, {"id": 5002, "name": "fby.shop.test", "placement_type": "FBY"}},
		"offers":    []map[string]any{{"offer_id": "SHIRT", "name": "Рубашка", "barcodes": []string{"4600001"}}},
	}, nil)
	controlDo(t, control, "/__control/stock", map[string]any{
		"warehouse_id": 301, "offer_id": "SHIRT", "stocks": map[string]int{"AVAILABLE": 8, "FREEZE": 1, "FIT": 9, "QUARANTINE": 2},
	}, nil)
	controlDo(t, control, "/__control/stock/own", map[string]any{
		"campaign_id": 5002, "warehouse_id": 9001, "warehouse_name": "Яндекс Маркет Тарасовка", "offer_id": "SHIRT",
		"stocks": map[string]int{"AVAILABLE": 20, "DEFECT": 1},
	}, nil)
}

// walkTheStockAPI makes every call the wyo interface's page «Остатки» makes of the wyo server's own API: the places, each
// place's products (searched too), the products matched across places, and «Обновить». It fails unless the places named are
// exactly want.
func walkTheStockAPI(t *testing.T, call func(method, path, body string) apikit.Response, want int) {
	t.Helper()

	var places struct {
		Places []struct {
			ID string `json:"id"`
		} `json:"places"`
	}

	listed := call(http.MethodGet, "/api/v1/stock/places", "")
	if err := json.Unmarshal([]byte(listed.Body), &places); err != nil || listed.Status != http.StatusOK {
		t.Fatalf("the places of the stock: %d %s, %v", listed.Status, listed.Body, err)
	}

	for _, place := range places.Places {
		call(http.MethodGet, "/api/v1/stock/places/"+place.ID+"/products", "")
		call(http.MethodGet, "/api/v1/stock/places/"+place.ID+"/products?q=SHIRT", "")
	}

	call(http.MethodGet, "/api/v1/stock/products", "")
	call(http.MethodGet, "/api/v1/stock/products?q=SHIRT", "")
	call(http.MethodPost, "/api/v1/stock/refresh", `{}`)

	if again := call(http.MethodGet, "/api/v1/stock/places", ""); again.Status != http.StatusOK {
		t.Fatalf("the places of the stock after «Обновить»: %d %s", again.Status, again.Body)
	}

	if len(places.Places) != want {
		t.Fatalf("the stock API names %d places, want %d: %s", len(places.Places), want, listed.Body)
	}
}

// readingJobs are the jobs a canary of a marketplace that reads the catalogue, the stock and the money documents (Plan 11)
// proves it ran.
var readingJobs = []string{string(marketplace.ProductsRead), string(marketplace.StockRead), string(marketplace.MoneyRead)}

// theReadingsAreInTheJournal fails unless the journal holds a finished request of each job given and of each path given (the
// readings of the goods on their way, Plan 14; Мегамаркет's six methods, Plan 15): the canaries' look into the journal then covers
// those readings too.
func theReadingsAreInTheJournal(t *testing.T, rows []store.JournalEntry, jobs []string, paths ...string) {
	t.Helper()

	finished := map[string]bool{}

	for _, row := range rows {
		if row.Outcome != "done" {
			continue
		}

		finished[row.Job] = true

		for _, path := range paths {
			if strings.Contains(row.Path, path) {
				finished[path] = true
			}
		}
	}

	for _, path := range paths {
		if !finished[path] {
			t.Fatalf("the journal holds no finished request of %s, so the canary proves less than it says", path)
		}
	}

	for _, job := range jobs {
		if !finished[job] {
			t.Fatalf("the journal holds no finished request of the job %q, so the canary proves less than it says", job)
		}
	}
}
