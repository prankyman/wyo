package sync_test

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	stdsync "sync"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
	fakemegamarket "github.com/prankyman/wyo/internal/fakes/megamarket"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/megamarket"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// megamarketPrefix is the first part of the path of a call to the fake Мегамаркет behind a kit (marketplace.Origin).
const megamarketPrefix = "/api.megamarket.tech"

// megamarketPlaces are the five places the shipments of a test name, in the order they are given out: a DBS warehouse of the
// seller's and a shop buyers collect from alternate, so that two shipments already name both schemes. number is Мегамаркет's
// number of the location (what the wyo server calls the warehouse), external the seller's own id of it (what the stock is kept
// under at the fake).
var megamarketPlaces = []struct {
	number   int
	external string
	name     string
	scheme   string
}{
	{77, "WH-NORTH", "Север", "DELIVERY_BY_MERCHANT"},
	{91, "STORE-1", "Магазин на Ленина", "COLLECT_BY_CUSTOMER"},
	{78, "WH-SOUTH", "Юг", "DELIVERY_BY_MERCHANT"},
	{92, "STORE-2", "Магазин на Мира", "COLLECT_BY_CUSTOMER"},
	{79, "WH-EAST", "Восток", "DELIVERY_BY_MERCHANT"},
}

// megamarketControl is the control address of the fake Мегамаркет for a token.
func megamarketControl(kit *synckit.Kit, key marketplace.Key) *fakekit.Control {
	return fakekit.NewControl(kit.URL+megamarketPrefix, key["token"], kit.HTTP)
}

// megamarketAccount sets a token up at the fake Мегамаркет behind the kit (two shops, one of them switched off, and no card) and
// adds its account the way the accounts service does. It returns the account and the key.
func megamarketAccount(t *testing.T, kit *synckit.Kit, adapter *megamarket.Adapter, name string) (store.Account, marketplace.Key) {
	t.Helper()

	key := marketplace.Key{"token": "megamarket-" + name}
	now := kit.Clock.Now()

	controlDo(t, megamarketControl(kit, key), "/__control/setup", map[string]any{
		"shops": []map[string]any{
			{"id": "STORE-1", "caption": "Магазин на Ленина", "address": "Москва, ул. Ленина, 1", "timezone": "Europe/Moscow", "isActive": true},
			{"id": "STORE-2", "caption": "Магазин на Мира", "address": "Москва, ул. Мира, 2", "timezone": "Europe/Moscow", "isActive": false},
		},
	}, nil)

	secret := "account." + name + ".key"
	if err := kit.Vault.Put(t.Context(), secret, marketplace.PackKey(adapter.Describe().KeyFields, key)); err != nil {
		t.Fatalf("Vault.Put: %v", err)
	}

	var added store.Account

	if err := kit.Store.Do(t.Context(), func(q *store.Queries) error {
		var err error

		added, err = q.InsertAccount(t.Context(), store.Account{
			Marketplace: megamarket.Code, Name: name, State: "working", SecretName: secret, KeyLast4: "…" + name,
			DeadlineHours: 48, LastSuccessAt: now, CreatedAt: now,
		})

		return err
	}); err != nil {
		t.Fatalf("InsertAccount: %v", err)
	}

	return added, key
}

// megamarketCatalogue gives the fake Мегамаркет behind control n cards ART-0 … ART-<n-1>, and the stock of each of them at each of
// the five places: «Доступно» and the number the seller passed.
func megamarketCatalogue(t *testing.T, control *fakekit.Control, n int) {
	t.Helper()

	cards := make([]map[string]any, 0, n)
	for i := range n {
		cards = append(cards, map[string]any{
			"offerId": fmt.Sprintf("ART-%d", i), "goodsId": 1000 + i, "name": fmt.Sprintf("Товар %d", i), "brand": "Бренд",
			"barcodes": []string{fmt.Sprintf("46%011d", i)}, "status": "ACTIVE",
		})
	}

	controlDo(t, control, "/__control/setup", map[string]any{"cards": cards}, nil)

	for _, place := range megamarketPlaces {
		for i := range n {
			controlDo(t, control, "/__control/stock", map[string]any{
				"locationId": place.external, "offerId": fmt.Sprintf("ART-%d", i), "remainQuantity": i%50 + 1, "sourceQuantity": i%50 + 2,
			}, nil)
		}
	}
}

// megamarketShipmentsAt makes n shipments at the fake Мегамаркет, each of one unit of one card, given out to the places in turn
// (a DBS one and a C&C one first), made at the moment given, and returns their numbers.
func megamarketShipmentsAt(t *testing.T, kit *synckit.Kit, key marketplace.Key, n int, madeAt time.Time) []string {
	t.Helper()

	numbers := make([]string, 0, n)

	for i := range n {
		place := megamarketPlaces[i%len(megamarketPlaces)]

		var out struct {
			ShipmentID string `json:"shipmentId"`
		}

		controlDo(t, megamarketControl(kit, key), "/__control/shipments", map[string]any{
			"serviceScheme": place.scheme, "creationDate": madeAt.Format(time.RFC3339), "confirmedTimeLimit": madeAt.Add(24 * time.Hour).Format(time.RFC3339),
			"reserveExpirationDate": madeAt.Add(72 * time.Hour).Format(time.RFC3339),
			"location":              map[string]any{"locationId": place.number, "name": place.name, "address": "Москва", "externalId": place.external},
			"items":                 []map[string]any{{"offerId": fmt.Sprintf("ART-%d", i%2000), "goodsId": 1000 + i%2000, "name": "Товар", "price": 500}},
		}, &out)

		numbers = append(numbers, out.ShipmentID)
	}

	return numbers
}

// watching is a wall in front of a fake that counts, for a whole test, the requests of the wyo server being answered at the same
// moment (the most there were) and every answer of 429, the in-flight refusals of the fake included, which its call log never holds.
type watching struct {
	next http.Handler

	mu       stdsync.Mutex
	now      int
	most     int
	tooMany  int
	requests int
}

func (w *watching) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	// The test's own control calls are no request of the wyo server: they are neither counted nor limited.
	if strings.Contains(r.URL.Path, fakekit.ControlPrefix) {
		w.next.ServeHTTP(rw, r)

		return
	}

	w.mu.Lock()
	w.now++
	w.requests++
	w.most = max(w.most, w.now)
	w.mu.Unlock()

	rec := &statusSeen{ResponseWriter: rw}
	w.next.ServeHTTP(rec, r)

	w.mu.Lock()
	w.now--

	if rec.status == http.StatusTooManyRequests {
		w.tooMany++
	}
	w.mu.Unlock()
}

// statusSeen remembers the status a handler answered with.
type statusSeen struct {
	http.ResponseWriter

	status int
}

func (s *statusSeen) WriteHeader(status int) {
	if s.status == 0 {
		s.status = status
	}

	s.ResponseWriter.WriteHeader(status)
}

func (s *statusSeen) Write(p []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}

	return s.ResponseWriter.Write(p)
}

// TestAnHourAtFullLoadOf500MegamarketShipmentsNeverExceedsItsCautiousLimit is rule R5's budget test for Мегамаркет (Plan 15,
// section D): an account of 500 open shipments (DBS and C&C, at five places), 2 000 products, each in stock at each of the five
// places, for a made-up hour of the engine's schedule — the shops once (the daily reading), the catalogue every hour, and the
// new shipments and the states of the open ones and the stock of the five places every 30 minutes — against the fake Мегамаркет,
// which keeps the wyo server's cautious limit of one request a second for a token and one request in flight and answers 429 to
// a request over it. The limit is the adapter's own (Мегамаркет writes none for these methods): the test proves the wyo server
// keeps it.
//
// The engine's jobs run one after another here, as in the other hour tests, because the made-up clock is shared: a reading
// moves it while it waits for its second. The fake never answers 429 (counted in front of it, so the refusals of its own
// in-flight wall are counted too), never has two requests in flight, and no second of its call log holds more than one call of
// the token. Every one of the 500 shipments is read, and every place's stock; the numbers of requests of each method are those
// of the readings: the shipments 6 pages of search (5 full ones and the empty one that ends them) and 10 requests of order/get
// at the first reading, the states of the 500 open shipments 10 requests of order/get at each of the two readings; the catalogue
// 20 pages of 100 cards and the names of each; the stock 20 pages of 100 rows for each of the 5 places at each of the two
// readings.
func TestAnHourAtFullLoadOf500MegamarketShipmentsNeverExceedsItsCautiousLimit(t *testing.T) {
	t.Parallel()

	var watch *watching

	kit := synckit.NewInProcess(t, func(clk *clock.Fixed) http.Handler {
		watch = &watching{next: fakemegamarket.New(fakemegamarket.Options{Clock: clk, Delay: fakekit.ClockDelayer{Clock: clk}}).Handler()}

		return watch
	})

	adapter := megamarket.New(megamarket.Options{TestBase: kit.URL, Clock: kit.Clock, Wait: fakekit.ClockDelayer{Clock: kit.Clock}.Wait})
	engine, _ := kit.Engine(t, adapter)
	account, key := megamarketAccount(t, kit, adapter, "budget")
	control := megamarketControl(kit, key)

	const (
		shipments = 500
		products  = 2000
	)

	megamarketCatalogue(t, control, products)
	// The shipments were made two hours before the hour, so that the second reading's search (which reaches back 10 minutes from
	// the first one's start) does not find them again: they are 500 open shipments waiting, as at full load.
	megamarketShipmentsAt(t, kit, key, shipments, kit.Clock.Now().Add(-2*time.Hour))

	ctx := t.Context()
	start := kit.Clock.Now()

	if err := engine.RunWarehouses(ctx); err != nil {
		t.Fatalf("RunWarehouses: %v", err)
	}

	end := start.Add(time.Hour)
	nextOrders, nextStock, nextProducts := start, start, start

	readings := 0

	for kit.Clock.Now().Before(end) {
		if !kit.Clock.Now().Before(nextOrders) {
			if err := engine.RunOrders(ctx); err != nil {
				t.Fatalf("RunOrders: %v", err)
			}

			nextOrders = nextOrders.Add(30 * time.Minute)
			readings++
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

		kit.Clock.Advance(time.Minute)
	}

	calls, err := control.Calls(ctx)
	if err != nil {
		t.Fatalf("Calls: %v", err)
	}

	// The limit: no answer of 429 anywhere (the fake's in-flight refusals are not in its call log, so they are counted in front
	// of it), never two requests in flight, never two calls within one second of the made-up clock.
	watch.mu.Lock()
	most, tooMany, requests := watch.most, watch.tooMany, watch.requests
	watch.mu.Unlock()

	if tooMany != 0 || most != 1 {
		t.Fatalf("the fake answered 429 %d times, with at most %d requests in flight at once; want none and one", tooMany, most)
	}

	inASecond := map[int64]int{}

	for i, c := range calls {
		if c.Status == http.StatusTooManyRequests {
			t.Fatalf("the fake answered 429 at %v after %d requests: the cautious limit was exceeded", c.At, c.Sequence)
		}

		inASecond[c.At.Unix()]++

		if i > 0 && c.At.Sub(calls[i-1].At) < time.Second {
			t.Errorf("call %d (%s) came %v after the one before it, want at least a second", c.Sequence, c.Path, c.At.Sub(calls[i-1].At))
		}
	}

	for second, n := range inASecond {
		if n > 1 {
			t.Errorf("%d calls of the token in the second %v, want at most 1", n, time.Unix(second, 0).UTC())
		}
	}

	// The engine's own readings: two of the orders and of the stock, one of the catalogue, one of the shops; each request is one
	// call of the log (the log holds every call that reached the fake, and the wall in front of it saw as many).
	if readings != 2 || len(calls) != requests {
		t.Fatalf("%d readings of the orders, %d calls logged and %d requests seen in front of the fake; want 2 readings and the same number", readings, len(calls), requests)
	}

	asked := map[string]int{}
	for _, c := range calls {
		asked[c.Path]++
	}

	// The requests of the hour, by method: the search of the shipments (the first reading's five full pages and the empty one,
	// the second's empty one), order/get for the 500 new shipments (10 of 50) and for their states at each reading (10 and 10),
	// the shops (the active and the switched off, once), the catalogue (20 pages of cards and 20 of names) and the stock (20 pages
	// of each of the 5 places at each of the 2 readings).
	want := map[string]int{
		"/api/market/v1/orderService/order/search":                  6 + 1,
		"/api/market/v2/orderService/order/get":                     10 + 10 + 10,
		"/api/merchantIntegration/cc/v1/store/find":                 2,
		"/api/merchantIntegration/assortment/v1/card/get":           products / 100,
		"/api/merchantIntegration/assortment/v1/card/getAttributes": products / 100,
		"/api/merchantIntegration/assortment/v1/stock/get":          2 * len(megamarketPlaces) * (products / 100),
	}

	if fmt.Sprint(asked) != fmt.Sprint(want) {
		t.Errorf("requests by method in the hour %v, want %v", asked, want)
	}

	if total := len(calls); total > int(time.Hour/time.Second) {
		t.Errorf("%d requests in an hour, more than one a second allows", total)
	}

	// Every one of the 500 shipments was read and kept, all of them open (state «Новый»); the five places they named were learned
	// as warehouses; the catalogue and the stock of every place were kept.
	open, err := kit.Store.Read().CountOrderViews(ctx, store.OrderFilter{AccountID: account.ID, State: "new"})
	if err != nil || open != shipments {
		t.Fatalf("%d open orders kept, %v; want the %d shipments", open, err, shipments)
	}

	learned, err := kit.Store.Read().Warehouses(ctx, account.ID)
	if err != nil {
		t.Fatalf("Warehouses: %v", err)
	}

	numbers := make([]string, 0, len(learned))
	for _, w := range learned {
		numbers = append(numbers, w.Number)
	}

	slices.Sort(numbers)

	if fmt.Sprint(numbers) != "[77 78 79 91 92]" {
		t.Errorf("the places learned from the shipments are %v, want [77 78 79 91 92]", numbers)
	}

	storedStock(t, kit, account.ID, products, map[string]int{
		"seller 77": products, "seller 78": products, "seller 79": products, "seller 91": products, "seller 92": products,
	})

	for _, row := range kit.Rows(t) {
		if row.Outcome != "done" {
			t.Errorf("a request of the hour ended %q: %+v", row.Outcome, row)
		}
	}

	// The daily reading of the shops kept both, the one switched off in the cabinet marked.
	shops, err := kit.Store.Read().Shops(ctx, account.ID)
	if err != nil || len(shops) != 2 || shops[0].Inactive == shops[1].Inactive {
		t.Errorf("%d shops kept, %v: %+v; want the two, one of them switched off", len(shops), err, shops)
	}
}
