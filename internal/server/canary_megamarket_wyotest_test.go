//go:build wyotest

package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
	fakemegamarket "github.com/prankyman/wyo/internal/fakes/megamarket"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/server"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/apikit"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// The nine methods of Мегамаркет the wyo server calls — the six reading methods and the three of the advertising report (Plan 16),
// which only ask for a report of the seller's own data — as the fake's call log writes their paths (without the host), and which of
// them carry the token in a field of the body (data.token) instead of in the header X-Merchant-Token.
var (
	megamarketOrderPaths = []string{"/api/market/v1/orderService/order/search", "/api/market/v2/orderService/order/get"}

	megamarketHeaderPaths = []string{
		"/api/merchantIntegration/cc/v1/store/find", "/api/merchantIntegration/assortment/v1/card/get",
		"/api/merchantIntegration/assortment/v1/card/getAttributes", "/api/merchantIntegration/assortment/v1/stock/get",
		"/api/merchantIntegration/report/v1/ads/create", "/api/merchantIntegration/report/v1/status/get",
		"/api/merchantIntegration/report/v1/file/get",
	}
)

// megamarketTokenHeader is the header the seven methods that are not the orders' carry the token in.
const megamarketTokenHeader = "X-Merchant-Token"

// megamarketShipments are the numbers the fake gives the shipments seedMegamarketOrders makes: the first one is DBS at the
// warehouse «Север», the second one C&C at the shop STORE-1.
const (
	megamarketDBSNumber = "1000000001"
	megamarketCCNumber  = "1000000002"
)

// megamarketSetUp tells the fake Мегамаркет behind control about the token's cabinet: two product cards and two shops, one of them
// switched off. Until it is made, every call of the token is refused as unauthorized.
func megamarketSetUp(t *testing.T, control *fakekit.Control) {
	t.Helper()

	controlDo(t, control, "/__control/setup", map[string]any{
		"cards": []map[string]any{
			{"offerId": "SHIRT", "goodsId": 1001, "name": "Рубашка", "brand": "Бренд", "barcodes": []string{"4600001"}, "status": "ACTIVE"},
		},
		"shops": []map[string]any{
			{"id": "STORE-1", "caption": "Магазин на Ленина", "address": "Москва, ул. Ленина, 1", "timezone": "Europe/Moscow", "isActive": true},
			{"id": "STORE-2", "caption": "Магазин закрыт", "address": "Москва, ул. Мира, 2", "timezone": "Europe/Moscow", "isActive": false},
		},
	}, nil)
}

// megamarketLot is one lot of a shipment made at the fake Мегамаркет: a unit of the product SHIRT.
func megamarketLot() map[string]any {
	return map[string]any{"offerId": "SHIRT", "goodsId": 1001, "name": "Рубашка", "price": 1000}
}

// seedMegamarketOrders gives the fake Мегамаркет behind control one DBS shipment at the seller's warehouse «Север» and one C&C
// shipment at the shop STORE-1, each of two units of SHIRT, and the stock of SHIRT at both places, so that the readings of the
// orders, the warehouses learned from them, the catalogue and the stock find something.
func seedMegamarketOrders(t *testing.T, control *fakekit.Control, now time.Time) {
	t.Helper()

	controlDo(t, control, "/__control/shipments", map[string]any{
		"serviceScheme": "DELIVERY_BY_MERCHANT", "confirmedTimeLimit": now.Add(5 * time.Hour).Format(time.RFC3339),
		"location": map[string]any{"locationId": 77, "name": "Север", "address": "Москва, ул. Северная, 3", "externalId": "WH-NORTH"},
		"items":    []map[string]any{megamarketLot(), megamarketLot()},
	}, nil)
	controlDo(t, control, "/__control/shipments", map[string]any{
		"serviceScheme": "COLLECT_BY_CUSTOMER", "reserveExpirationDate": now.Add(48 * time.Hour).Format(time.RFC3339),
		"location": map[string]any{"locationId": 91, "name": "Магазин на Ленина", "address": "Москва, ул. Ленина, 1", "externalId": "STORE-1"},
		"items":    []map[string]any{megamarketLot(), megamarketLot()},
	}, nil)
	controlDo(t, control, "/__control/stock", map[string]any{"locationId": "WH-NORTH", "offerId": "SHIRT", "remainQuantity": 7, "sourceQuantity": 9}, nil)
	controlDo(t, control, "/__control/stock", map[string]any{"locationId": "STORE-1", "offerId": "SHIRT", "remainQuantity": 3, "sourceQuantity": 3}, nil)
}

// addMegamarketAccount sets a token up at the fake Мегамаркет (two cards, two shops) and saves its account the way the accounts
// service does, without asking: the token in the secret store, the row as checked now with the shops' reading allowed. It returns
// the account and the token.
func addMegamarketAccount(t *testing.T, app *server.App, fakeURL, name string, now time.Time) (int64, string) {
	t.Helper()

	token := "megamarket-" + name + "-" + strings.ReplaceAll(t.Name(), "/", "-")

	megamarketSetUp(t, fakekit.NewControl(fakeURL+"/"+megamarketHost, token, nil))

	secret := "account." + name + ".key"
	packed := marketplace.PackKey([]marketplace.KeyField{{Name: "token", Secret: true}}, marketplace.Key{"token": token})

	if err := app.Vault.Put(t.Context(), secret, packed); err != nil {
		t.Fatalf("Vault.Put: %v", err)
	}

	var id int64

	if err := app.Store.Do(t.Context(), func(q *store.Queries) error {
		row, err := q.InsertAccount(t.Context(), store.Account{
			Marketplace: "megamarket", Name: name, State: "working", SecretName: secret, KeyLast4: token[len(token)-4:],
			Categories: []string{"shops"}, DeadlineHours: 48, LastSuccessAt: now, CreatedAt: now,
		})
		id = row.ID

		return err
	}); err != nil {
		t.Fatalf("InsertAccount: %v", err)
	}

	return id, token
}

// The canary of rule R4 for Мегамаркет (Plan 15, section F): a distinctive token is saved through POST /api/v1/accounts; the fake
// Мегамаркет is given DBS and C&C shipments of a made-up buyer (one of them delivered by CDEK, one of a scheme the wyo server does
// not read), and stock at the seller's warehouse and at a shop; every job of the plan runs with every kind of failure (429, 500, a
// slow answer, a refusal in each of Мегамаркет's two bodies whose words hold the token, a refused token, a refused list of shops);
// the owner's calls about the account, the orders, the stock, the journal and the bell are made. The token must be in no log line,
// no journal row, no answer of the wyo server's own API and no error text. The fake's own call log proves it reached the fake only in
// the header X-Merchant-Token for the four methods that take it there, and only in the body field data.token for the two order
// methods, with no header there. The fake's made-up buyer must be in none of those places and not in the database file.
func TestAMegamarketTokenStaysInItsHeaderOrBodyFieldAndTheBuyerIsNowhere(t *testing.T) {
	t.Parallel()

	clk := clock.NewFixed(synckit.Noon())
	fake := fakeMarketplaces(t, clk)

	var logs synckit.Buffer

	cfg := server.Options{
		Clock: clk, Log: logTo(&logs), Random: synckit.Middle{}, Location: synckit.Noon().Location(),
		Wait: func(ctx context.Context, d time.Duration) error { clk.Advance(d); return ctx.Err() },
	}
	cfg.Config.Test.MarketplaceURL = fake.URL

	app := openApp(t, cfg)
	ctx := t.Context()

	canary := "CANARY-m3gamarket-6d2b9f4e1a7c8305"
	control := fakekit.NewControl(fake.URL+"/"+megamarketHost, canary, fake.Client())

	megamarketSetUp(t, control)

	if err := app.Auth.CreateOwner(ctx, "anna", "a long enough password"); err != nil {
		t.Fatalf("CreateOwner: %v", err)
	}

	answers := &answerLog{h: app.Handler()}
	cookie := signInThrough(t, answers)
	call := func(method, path, body string) apikit.Response {
		return answers.call(t, apikit.Request{Method: method, Path: path, Body: body, Cookie: cookie})
	}
	key := `{"token":"` + canary + `"}`

	added := call(http.MethodPost, "/api/v1/accounts", `{"marketplace":"megamarket","name":"Канарейка","key":`+key+`}`)
	if added.Status != http.StatusCreated || !strings.Contains(added.Body, `"keyLast4":"`+canary[len(canary)-4:]+`"`) {
		t.Fatalf("add the account: %d %s", added.Status, added.Body)
	}

	seedMegamarketOrders(t, control, clk.Now())

	// A DBS shipment delivered by CDEK with a lot cancelled by the buyer and the delivery as a lot, one the seller packed already,
	// and one of the scheme Мегамаркет no longer runs, which the wyo server drops.
	controlDo(t, control, "/__control/shipments", map[string]any{
		"serviceScheme": "DELIVERY_BY_MERCHANT", "deliveryOperator": "CDEK", "status": "CONFIRMED", "deliveryPrice": 300,
		"packingTimeLimit": clk.Now().Add(6 * time.Hour).Format(time.RFC3339),
		"location":         map[string]any{"locationId": 77, "name": "Север", "address": "Москва, ул. Северная, 3", "externalId": "WH-NORTH"},
		"items":            []map[string]any{megamarketLot(), megamarketLot()},
	}, nil)
	controlDo(t, control, "/__control/shipments/status", map[string]any{"shipmentId": "1000000003", "status": "CUSTOMER_CANCELED", "itemIndex": "2"}, nil)
	controlDo(t, control, "/__control/shipments", map[string]any{
		"serviceScheme": "DELIVERY_BY_GOODS",
		"location":      map[string]any{"locationId": 77, "name": "Север", "externalId": "WH-NORTH"},
		"items":         []map[string]any{megamarketLot()},
	}, nil)

	var errorTexts strings.Builder

	run := func(name string, job func(context.Context) error) {
		if err := job(ctx); err != nil {
			errorTexts.WriteString(name + ": " + err.Error() + "\n")
		}
	}
	jobs := func() {
		run("orders", app.Engine.RunOrders)
		run("warehouses", app.Engine.RunWarehouses)
		run("products", app.Engine.RunProducts)
		run("stock", app.Engine.RunStock)
		run("key checks", app.Engine.RunKeyChecks)
	}
	fault := func(f fakekit.Fault) {
		if err := control.QueueFault(ctx, f); err != nil {
			t.Fatalf("fault %+v: %v", f, err)
		}
	}
	// The two bodies of Мегамаркет's refusals, each with the token in its words: the Assortment and C&C methods' errors list, and
	// the order methods' success 0.
	listBody := `{"errors":[{"code":"badRequest","message":"Invalid request, token ` + canary + `"}]}`
	orderBody := `{"success":0,"error":{"code":"badRequest","message":"Invalid request, token ` + canary +
		`","description":"token ` + canary + `"}}`

	jobs() // every job answered

	fault(fakekit.Fault{Kind: fakekit.FaultRateLimited, Count: 3})
	jobs()
	fault(fakekit.Fault{Kind: fakekit.FaultServerError, Count: 6})
	jobs()
	fault(fakekit.Fault{Kind: fakekit.FaultSlow, Count: 2, DelayMS: 40_000})
	jobs()
	fault(fakekit.Fault{Kind: fakekit.FaultRefuse, Status: http.StatusBadRequest, Count: 2, PathSuffix: "/order/search", Body: orderBody})
	fault(fakekit.Fault{Kind: fakekit.FaultRefuse, Status: http.StatusBadRequest, Count: 2, PathSuffix: "/order/get", Body: orderBody})
	fault(fakekit.Fault{Kind: fakekit.FaultRefuse, Status: http.StatusBadRequest, Count: 2, PathSuffix: "/card/get", Body: listBody})
	fault(fakekit.Fault{Kind: fakekit.FaultRefuse, Status: http.StatusBadRequest, Count: 2, PathSuffix: "/stock/get", Body: listBody})
	jobs()
	// The shops' list refused, and a method refused to the token (403) in Мегамаркет's words, with the token in them.
	fault(fakekit.Fault{Kind: fakekit.FaultRefuse, Status: http.StatusForbidden, Count: 2, PathSuffix: "/store/find", Body: listBody})
	fault(fakekit.Fault{Kind: fakekit.FaultRefuse, Status: http.StatusForbidden, Count: 2, PathSuffix: "/card/getAttributes", Body: listBody})
	jobs()
	controlDo(t, control, "/__control/setup", map[string]any{"shopsClosed": true, "stockRefused": []string{"STORE-1"}}, nil)
	call(http.MethodPost, "/api/v1/accounts/1/check", `{}`) // a token Мегамаркет does not list its shops to
	jobs()
	controlDo(t, control, "/__control/setup", map[string]any{"shopsClosed": false, "stockRefused": []string{}}, nil)

	// A token Мегамаркет does not accept (401), met by a reading and by the owner's check; then the owner saves it again.
	fault(fakekit.Fault{Kind: fakekit.FaultRefuse, Status: http.StatusUnauthorized, PathSuffix: "/card/get", Body: listBody})
	jobs()
	fault(fakekit.Fault{Kind: fakekit.FaultRefuse, Status: http.StatusUnauthorized, PathSuffix: "/order/search", Body: orderBody})
	call(http.MethodPost, "/api/v1/accounts/1/check", `{}`)
	call(http.MethodPut, "/api/v1/accounts/1/key", `{"key":`+key+`}`)
	call(http.MethodPost, "/api/v1/accounts/1/enable", `{}`)

	controlDo(t, control, "/__control/shipments/status", map[string]any{"shipmentId": megamarketDBSNumber, "status": "MERCHANT_CANCELED"}, nil)
	call(http.MethodPost, "/api/v1/sync/refresh", `{}`)
	app.Engine.Wait()

	for _, job := range app.Engine.Jobs() {
		run(job.Name, job.Run)
	}

	for _, path := range []string{
		"/api/v1/accounts", "/api/v1/accounts/1", "/api/v1/orders", "/api/v1/orders/1", "/api/v1/orders/2", "/api/v1/journal",
		"/api/v1/notices", "/api/v1/overview/marketplaces", "/api/v1/sync/refresh", "/api/v1/marketplaces",
	} {
		call(http.MethodGet, path, "")
	}

	// The stock page's calls of the wyo server's own API, over the stock the readings kept: the warehouse «Север» and the shop
	// STORE-1, both learned from orders.
	walkTheStockAPI(t, call, 2)

	app.Engine.Wait()

	rows, err := app.Store.Read().JournalEntries(ctx, store.JournalFilter{PageSize: 100000})
	if err != nil {
		t.Fatalf("JournalEntries: %v", err)
	}

	outcomes := map[string]bool{}

	var journalText strings.Builder
	for _, row := range rows {
		outcomes[row.Outcome] = true
		_, _ = fmt.Fprintf(&journalText, "%+v\n", row)
	}

	for _, outcome := range []string{"done", "limited", "server_error", "refused", "key_refused"} {
		if !outcomes[outcome] {
			t.Fatalf("no journal row with the outcome %q, so the canary proves less than it says:\n%s", outcome, journalText.String())
		}
	}

	// Мегамаркет's money is loaded by the owner (Plan 16): its canary proves the catalogue, the stock and its nine methods.
	theReadingsAreInTheJournal(t, rows, []string{string(marketplace.ProductsRead), string(marketplace.StockRead)},
		slices.Concat(megamarketOrderPaths, megamarketHeaderPaths)...)

	if orders := call(http.MethodGet, "/api/v1/orders", ""); !strings.Contains(orders.Body, megamarketCCNumber) ||
		!strings.Contains(orders.Body, megamarketDBSNumber) || strings.Contains(orders.Body, `"number":"1000000004"`) {
		t.Fatalf("the orders read: want the DBS and the C&C shipments, never the one of the scheme that is dropped: %s", orders.Body)
	}

	places := map[string]string{
		"a log line": logs.String(), "a journal row": journalText.String(), "an answer": answers.String(), "an error text": errorTexts.String(),
	}

	for place, text := range places {
		if strings.Contains(text, canary) {
			t.Errorf("the token is in %s:\n%s", place, text)
		}
	}

	places["the database"] = databaseText(t, app.Store.Path())

	for _, buyer := range fakemegamarket.BuyerValues() {
		for place, text := range places {
			if strings.Contains(text, buyer) {
				t.Errorf("the buyer's %q is in %s", buyer, place)
			}
		}
	}

	onlyWhereTheRouteSays(t, control, canary)

	if without, err := fakekit.NewControl(fake.URL+"/"+megamarketHost, "", fake.Client()).Calls(ctx); err != nil || len(without) != 0 {
		t.Fatalf("calls that came without the token where Мегамаркет takes it: %+v, %v", without, err)
	}
}

// onlyWhereTheRouteSays reads the fake Мегамаркет's call log: it keeps a state per token and replaces the token by [redacted]
// wherever it appears in a call, so the seven methods that take it in the header must show it there and nowhere else, and the
// two order methods must show it in the body's data.token and nowhere else, with no header carrying it.
func onlyWhereTheRouteSays(t *testing.T, control *fakekit.Control, canary string) {
	t.Helper()

	calls, err := control.Calls(t.Context())
	if err != nil {
		t.Fatalf("Calls: %v", err)
	}

	if len(calls) < 10 {
		t.Fatalf("the fake received only %d calls with the token; the canary proves nothing", len(calls))
	}

	seen := map[string]int{}

	for _, c := range calls {
		inBody := slices.Contains(megamarketOrderPaths, c.Path)
		if !inBody && !slices.Contains(megamarketHeaderPaths, c.Path) {
			t.Fatalf("a call to %s: not one of the nine methods the wyo server reads with: %+v", c.Path, c)
		}

		seen[c.Path]++

		var headers bytes.Buffer

		for name, values := range c.Header {
			if strings.EqualFold(name, megamarketTokenHeader) {
				if inBody || strings.Join(values, ",") != "[redacted]" {
					t.Fatalf("the %s header of a call to %s is %v: it belongs to the four methods that take the token there, redacted", name, c.Path, values)
				}

				continue
			}

			headers.WriteString(name + ": " + strings.Join(values, ",") + "\n")
		}

		body := c.Body

		if inBody {
			var in struct {
				Data map[string]any `json:"data"`
			}

			if err := json.Unmarshal([]byte(c.Body), &in); err != nil || in.Data["token"] != "[redacted]" {
				t.Fatalf("the body of a call to %s does not carry the token in data.token: %+v, %v", c.Path, c, err)
			}

			body = strings.Replace(body, `"token":"[redacted]"`, `"token":""`, 1)
		} else if len(c.Header[megamarketTokenHeader]) == 0 {
			t.Fatalf("a call to %s without the %s header: %+v", c.Path, megamarketTokenHeader, c)
		}

		whole := c.Path + "?" + c.Query + "\n" + headers.String() + body
		if strings.Contains(whole, "[redacted]") || strings.Contains(whole, canary) {
			t.Fatalf("the token reached the fake outside the place its route names: %+v", c)
		}
	}

	for _, path := range slices.Concat(megamarketOrderPaths, megamarketHeaderPaths) {
		if seen[path] == 0 {
			t.Errorf("%s was never asked at the fake, so the canary proves nothing of it", path)
		}
	}
}
