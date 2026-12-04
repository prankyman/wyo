package megamarket_test

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	stdsync "sync"
	"sync/atomic"
	"testing"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
	fakemegamarket "github.com/prankyman/wyo/internal/fakes/megamarket"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/megamarket"
	"github.com/prankyman/wyo/internal/sync"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// The place every shipment of a test is collected at unless it says another: a DBS warehouse of the seller's, by Мегамаркет's
// number of its location and the seller's own.
const (
	placeNorth    = 77
	placeNorthID  = "77"
	placeNorthExt = "WH-NORTH"
	placeShop     = 91
	placeShopExt  = "STORE-1"
)

// rig is the adapter in front of a fake Мегамаркет started in the test's own process, behind the engine's caller. The caller's
// budget of one request a second moves the kit's clock, so the fake's own limit is kept without waiting for real.
type rig struct {
	kit      *synckit.Kit
	adapter  *megamarket.Adapter
	keys     atomic.Int64
	accounts atomic.Int64

	mu    stdsync.Mutex
	cards map[string][]map[string]any
}

func newRig(t *testing.T) *rig {
	t.Helper()

	kit := synckit.NewFor(t, func(clk *clock.Fixed) http.Handler {
		return fakemegamarket.New(fakemegamarket.Options{Clock: clk, Delay: fakekit.ClockDelayer{Clock: clk}}).Handler()
	})

	return &rig{kit: kit, adapter: megamarket.New(megamarket.Options{TestBase: kit.URL, Clock: kit.Clock, Wait: fakekit.ClockDelayer{Clock: kit.Clock}.Wait}), cards: map[string][]map[string]any{}}
}

type setup map[string]any

// card is one product card at the fake.
func card(article string, goods int, name string, barcodes ...string) map[string]any {
	return map[string]any{"offerId": article, "goodsId": goods, "name": name, "brand": "Бренд", "barcodes": barcodes, "status": "ACTIVE"}
}

// key makes a token of its own (the fake keeps a state per token) with two cards and two shops, one of them switched off, unless
// change says otherwise.
func (r *rig) key(t *testing.T, change ...func(setup)) marketplace.Key {
	t.Helper()

	key := marketplace.Key{"token": fmt.Sprintf("%s-token-%d", strings.ReplaceAll(t.Name(), "/", "-"), r.keys.Add(1))}
	s := setup{
		"cards": []map[string]any{card("ART-1", 1001, "Кружка", "4600001"), card("ART-2", 1002, "Тарелка", "4600002", "4600003")},
		"shops": []map[string]any{
			{"id": placeShopExt, "caption": "Магазин на Ленина", "address": "Москва, ул. Ленина, 1", "timezone": "Europe/Moscow", "isActive": true},
			{"id": "STORE-2", "caption": "Магазин закрыт", "address": "Москва, ул. Мира, 2", "timezone": "Europe/Moscow", "isActive": false},
		},
	}

	for _, c := range change {
		c(s)
	}

	if cards, ok := s["cards"].([]map[string]any); ok {
		r.mu.Lock()
		r.cards[key["token"]] = cards
		r.mu.Unlock()
	}

	r.control(t, key, "/__control/setup", s)

	return key
}

// conn keeps the token as an account's key and gives the adapter the engine's Conn for it, with the categories it lacks.
func (r *rig) conn(t *testing.T, key marketplace.Key, missing ...string) marketplace.Conn {
	t.Helper()

	id := r.accounts.Add(1)
	name := fmt.Sprintf("account.%d.key", id)

	if err := r.kit.Vault.Put(t.Context(), name, marketplace.PackKey(r.adapter.Describe().KeyFields, key)); err != nil {
		t.Fatalf("Vault.Put: %v", err)
	}

	return r.kit.Caller.Conn(sync.Target{Adapter: r.adapter, AccountID: id, Job: "test", SecretName: name, Missing: missing})
}

// control drives the fake for the token and returns the control call's answer.
func (r *rig) control(t *testing.T, key marketplace.Key, path string, in any) map[string]any {
	t.Helper()

	var out map[string]any
	if err := fakekit.NewControl(r.kit.URL, key["token"], r.kit.HTTP).Do(t.Context(), http.MethodPost, path, in, &out); err != nil {
		t.Fatalf("control %s: %v", path, err)
	}

	return out
}

// lot is one line of a shipment made at the fake.
func lot(article string, goods int, status string) map[string]any {
	return map[string]any{"offerId": article, "goodsId": goods, "name": "Товар " + article, "price": 500, "status": status}
}

// shipment makes a shipment at the fake and returns its number: a DBS one at the warehouse «Север» with one lot of ART-1, unless in
// says otherwise.
func (r *rig) shipment(t *testing.T, key marketplace.Key, in map[string]any) string {
	t.Helper()

	defaults := map[string]any{
		"serviceScheme": "DELIVERY_BY_MERCHANT",
		"location":      map[string]any{"locationId": placeNorth, "name": "Север", "address": "Москва, ул. Северная, 3", "externalId": placeNorthExt},
		"items":         []map[string]any{lot("ART-1", 1001, "NEW")},
	}

	for name, value := range defaults {
		if _, ok := in[name]; !ok {
			in[name] = value
		}
	}

	out := r.control(t, key, "/__control/shipments", in)

	number, ok := out["shipmentId"].(string)
	if !ok || number == "" {
		t.Fatalf("the fake gave no shipment number: %v", out)
	}

	return number
}

// status sets a shipment's status, or one lot's when index is given.
func (r *rig) status(t *testing.T, key marketplace.Key, number, status, index string) {
	t.Helper()

	in := map[string]any{"shipmentId": number, "status": status}
	if index != "" {
		in["itemIndex"] = index
	}

	r.control(t, key, "/__control/shipments/status", in)
}

// addCard puts one more card into the token's catalogue at the fake.
func (r *rig) addCard(t *testing.T, key marketplace.Key, c map[string]any) {
	t.Helper()

	r.mu.Lock()
	cards := append(slices.Clone(r.cards[key["token"]]), c)
	r.cards[key["token"]] = cards
	r.mu.Unlock()

	r.control(t, key, "/__control/setup", setup{"cards": cards})
}

// removeCard takes a card out of the token's catalogue at the fake.
func (r *rig) removeCard(t *testing.T, key marketplace.Key, article string) {
	t.Helper()

	r.mu.Lock()
	cards := slices.DeleteFunc(slices.Clone(r.cards[key["token"]]), func(c map[string]any) bool { return c["offerId"] == article })
	r.cards[key["token"]] = cards
	r.mu.Unlock()

	r.control(t, key, "/__control/setup", setup{"cards": cards})
}

// calls are the fake's calls of the token whose path ends so.
func (r *rig) calls(t *testing.T, key marketplace.Key, suffix string) []fakekit.Call {
	t.Helper()

	all, err := fakekit.NewControl(r.kit.URL, key["token"], r.kit.HTTP).Calls(t.Context())
	if err != nil {
		t.Fatalf("calls: %v", err)
	}

	var found []fakekit.Call

	for _, c := range all {
		if strings.HasSuffix(c.Path, suffix) {
			found = append(found, c)
		}
	}

	return found
}

// scripted is the adapter in front of a server that answers as the test writes, behind the engine's caller, with the Conn of a
// saved account: for the answers no fake gives (a 200 that says success 0, an answer that is no JSON).
func scripted(t *testing.T, answer http.HandlerFunc) (*megamarket.Adapter, marketplace.Conn) {
	t.Helper()

	kit := synckit.New(t, answer)
	adapter := megamarket.New(megamarket.Options{TestBase: kit.URL, Clock: kit.Clock, Wait: fakekit.ClockDelayer{Clock: kit.Clock}.Wait})

	if err := kit.Vault.Put(t.Context(), "account.1.key", marketplace.PackKey(adapter.Describe().KeyFields, marketplace.Key{"token": "scripted"})); err != nil {
		t.Fatalf("Vault.Put: %v", err)
	}

	return adapter, kit.Caller.Conn(sync.Target{Adapter: adapter, AccountID: 1, Job: "test", SecretName: "account.1.key"})
}

// fault queues a fault at the fake for the token.
func (r *rig) fault(t *testing.T, key marketplace.Key, f fakekit.Fault) {
	t.Helper()

	if err := fakekit.NewControl(r.kit.URL, key["token"], r.kit.HTTP).QueueFault(t.Context(), f); err != nil {
		t.Fatalf("fault %+v: %v", f, err)
	}
}
