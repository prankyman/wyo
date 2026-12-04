package httpapi_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/httpapi"
	"github.com/prankyman/wyo/internal/httpapi/gen"
	"github.com/prankyman/wyo/internal/journal"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/apikit"
)

// owner is the API with its owner signed in.
type owner struct {
	f      *apikit.Fixture
	cookie *http.Cookie
}

func signedIn(t *testing.T) owner {
	t.Helper()

	f := apikit.New(t).WithOwner(t)

	return owner{f: f, cookie: f.SignIn(t)}
}

func (o owner) call(t *testing.T, method, path, body string) apikit.Response {
	t.Helper()

	return apikit.Do(t, o.f.Handler, apikit.Request{Method: method, Path: path, Body: body, Cookie: o.cookie})
}

// added adds an account of the adapter in memory through the API and returns it as answered.
func (o owner) added(t *testing.T, name, key string) gen.Account {
	t.Helper()

	got := o.call(t, http.MethodPost, "/api/v1/accounts", `{"marketplace":"memory","name":"`+name+`","key":{"token":"`+key+`"}}`)
	if got.Status != http.StatusCreated {
		t.Fatalf("add the account: %d %s", got.Status, got.Body)
	}

	return decodeAs[gen.Account](t, got.Body)
}

// decodeAs reads an answer into a type of api/wyo.yaml, refusing a field the type does not have.
func decodeAs[T any](t *testing.T, body string) T {
	t.Helper()

	decoder := json.NewDecoder(strings.NewReader(body))
	decoder.DisallowUnknownFields()

	var v T
	if err := decoder.Decode(&v); err != nil {
		t.Fatalf("the answer is not a %T of api/wyo.yaml: %v: %s", v, err, body)
	}

	return v
}

func TestTheMarketplacesAreListedFromTheirAdapters(t *testing.T) {
	t.Parallel()

	got := signedIn(t).call(t, http.MethodGet, "/api/v1/marketplaces", "")

	// The memory adapter confirms an order (it does not claim to pack it) and declares no hand-over steps, so it needs all six.
	want := `{"marketplaces":[{"advertisingInMoneyDocument":false,"capabilities":["key.check","warehouses.read","orders.new","orders.states","orders.feed"],` +
		`"code":"memory","exchangeFlow":"confirm","givesDeadline":false,"handoverSettings":[],` +
		`"handoverSteps":["batch","move","boxes","shipping","close","documents"],"keyFields":[{"name":"token","secret":true}],"mark":"ink",` +
		`"receivesNotifications":false,"secondKeyFields":[]}]}`
	if got.Status != http.StatusOK || got.Body != want {
		t.Fatalf("status %d\n got  %s\n want %s", got.Status, got.Body, want)
	}
}

func TestAnAddedAccountIsAnsweredWithItsKeysLastFourCharactersOnly(t *testing.T) {
	t.Parallel()

	o := signedIn(t)

	got := o.call(t, http.MethodPost, "/api/v1/accounts", `{"marketplace":"memory","name":"Основной","key":{"token":"mem-seller-7788"}}`)
	if got.Status != http.StatusCreated {
		t.Fatalf("status %d: %s", got.Status, got.Body)
	}

	noon := apikit.Noon().UTC().Format(time.RFC3339)
	want := fmt.Sprintf(`{"advertising":{"accountId":1,"accountName":"Основной","categories":[],"historyBegun":false,"historyDone":false,`+
		`"marketplace":"memory","needsSecondKey":false,"reads":false},"createdAt":%q,"deadlineHours":48,"failuresInRow":0,"hasOrders":false,"id":1,"keyLast4":"7788",`+
		`"keyType":"personal","lastCheckAt":%q,"lastSuccessAt":%q,"marketplace":"memory","missingCategories":[],`+
		`"money":{"accountId":1,"accountName":"Основной","historyBegun":false,"historyDone":false,"historyLeft":0,"marketplace":"memory","reads":false},`+
		`"name":"Основной",`+
		`"readOnly":false,"sales":{"accountId":1,"accountName":"Основной","historyDone":false,"marketplace":"memory","read":false,`+
		`"reads":false},"sellerName":"Memory seller","state":"working","test":false}`, noon, noon, noon)
	if got.Body != want {
		t.Fatalf("got  %s\nwant %s", got.Body, want)
	}

	for _, path := range []string{"/api/v1/accounts", "/api/v1/accounts/1"} {
		if read := o.call(t, http.MethodGet, path, ""); read.Status != http.StatusOK || !strings.Contains(read.Body, want) {
			t.Fatalf("%s: %d %s", path, read.Status, read.Body)
		}
	}
}

func TestAnAccountThatCannotBeAddedIsRefusedWithACode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		body       string
		fail       error
		wantStatus int
		wantBody   string
	}{
		{
			name: "no name", body: `{"marketplace":"memory","name":" ","key":{"token":"mem-a"}}`,
			wantStatus: http.StatusUnprocessableEntity, wantBody: `{"error":{"code":"invalid","issues":[{"path":"name","code":"required"}]}}`,
		},
		{
			name: "a key the adapter cannot read", body: `{"marketplace":"memory","name":"Магазин","key":{"token":"what"}}`,
			wantStatus: http.StatusUnprocessableEntity, wantBody: `{"error":{"code":"invalid","issues":[{"path":"key.token","code":"key_unreadable"}]}}`,
		},
		{
			name: "a refusal on the key with parameters", body: `{"marketplace":"memory","name":"Магазин","key":{"token":"mem-a"}}`,
			fail:       &marketplace.Refusal{Code: "category_missing", Field: "key.token", Params: map[string]any{"category": "marketplace"}, Status: 403},
			wantStatus: http.StatusUnprocessableEntity,
			wantBody:   `{"error":{"code":"invalid","params":{"category":"marketplace"},"issues":[{"path":"key.token","code":"category_missing"}]}}`,
		},
		{
			name: "a refusal that lies on no field", body: `{"marketplace":"memory","name":"Магазин","key":{"token":"mem-a"}}`,
			fail:       &marketplace.Refusal{Code: "request_refused", Params: map[string]any{"status": 400}, Status: 400},
			wantStatus: http.StatusUnprocessableEntity, wantBody: `{"error":{"code":"request_refused","params":{"status":400}}}`,
		},
		{
			name: "no connection", body: `{"marketplace":"memory","name":"Магазин","key":{"token":"mem-a"}}`,
			fail:       &marketplace.CallError{Outcome: journal.ServerError, Status: 503},
			wantStatus: http.StatusBadGateway, wantBody: `{"error":{"code":"no_connection"}}`,
		},
		{
			name: "the marketplace's limit, with the wait it asked for", body: `{"marketplace":"memory","name":"Магазин","key":{"token":"mem-a"}}`,
			fail:       &marketplace.CallError{Outcome: journal.Limited, Status: 429, RetryAt: apikit.Noon().Add(90 * time.Second)},
			wantStatus: http.StatusServiceUnavailable, wantBody: `{"error":{"code":"marketplace_busy","params":{"retryAfterSeconds":90}}}`,
		},
		{
			name: "the marketplace's limit, with no wait named", body: `{"marketplace":"memory","name":"Магазин","key":{"token":"mem-a"}}`,
			fail:       &marketplace.CallError{Outcome: journal.Limited, Status: 429},
			wantStatus: http.StatusServiceUnavailable, wantBody: `{"error":{"code":"marketplace_busy"}}`,
		},
		{
			name: "a marketplace no adapter has", body: `{"marketplace":"nowhere","name":"Магазин","key":{"token":"mem-a"}}`,
			wantStatus: http.StatusUnprocessableEntity, wantBody: `{"error":{"code":"marketplace_unknown"}}`,
		},
		{
			name: "a field the description does not have", body: `{"marketplace":"memory","name":"Магазин","key":{"token":"mem-a"},"x":1}`,
			wantStatus: http.StatusBadRequest, wantBody: `{"error":{"code":"bad_request"}}`,
		},
		{
			name: "no key at all", body: `{"marketplace":"memory","name":"Магазин"}`,
			wantStatus: http.StatusBadRequest, wantBody: `{"error":{"code":"bad_request"}}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			o := signedIn(t)
			o.f.Memory.Fail(tc.fail)

			got := o.call(t, http.MethodPost, "/api/v1/accounts", tc.body)
			if got.Status != tc.wantStatus || got.Body != tc.wantBody {
				t.Fatalf("status %d, body %s; want %d %s", got.Status, got.Body, tc.wantStatus, tc.wantBody)
			}

			if list := o.call(t, http.MethodGet, "/api/v1/accounts", ""); list.Body != `{"accounts":[]}` {
				t.Fatalf("an account was added: %s", list.Body)
			}
		})
	}
}

func TestAnAccountIsChangedWithinItsLimits(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	id := o.added(t, "Магазин", "mem-seller").Id
	path := fmt.Sprintf("/api/v1/accounts/%d", id)

	changed := o.call(t, http.MethodPatch, path, `{"name":"Склад «Север»","deadlineHours":24}`)
	if account := decodeAs[gen.Account](t, changed.Body); changed.Status != http.StatusOK || account.Name != "Склад «Север»" || account.DeadlineHours != 24 {
		t.Fatalf("status %d: %s", changed.Status, changed.Body)
	}

	tests := []struct {
		name, path, body string
		wantStatus       int
		wantBody         string
	}{
		{
			name: "too many hours", path: path, body: `{"deadlineHours":169}`, wantStatus: http.StatusUnprocessableEntity,
			wantBody: `{"error":{"code":"invalid","params":{"max":168,"min":1},"issues":[{"path":"deadlineHours","code":"out_of_range"}]}}`,
		},
		{
			name: "no hours", path: path, body: `{"name":"","deadlineHours":0}`, wantStatus: http.StatusUnprocessableEntity,
			wantBody: `{"error":{"code":"invalid","params":{"max":168,"min":1},"issues":[{"path":"name","code":"required"},{"path":"deadlineHours","code":"out_of_range"}]}}`,
		},
		{name: "an account that does not exist", path: "/api/v1/accounts/99", body: `{"deadlineHours":24}`, wantStatus: http.StatusNotFound, wantBody: `{"error":{"code":"not_found"}}`},
		{name: "not JSON", path: path, body: `{`, wantStatus: http.StatusBadRequest, wantBody: `{"error":{"code":"bad_request"}}`},
	}

	for _, tc := range tests {
		if got := o.call(t, http.MethodPatch, tc.path, tc.body); got.Status != tc.wantStatus || got.Body != tc.wantBody {
			t.Errorf("%s: status %d, body %s", tc.name, got.Status, got.Body)
		}
	}
}

func TestAKeyIsReplacedOnlyByTheSameSellersKey(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	id := o.added(t, "Магазин", "mem-seller").Id
	path := fmt.Sprintf("/api/v1/accounts/%d/key", id)

	other := o.call(t, http.MethodPut, path, `{"key":{"token":"mem-another"}}`)
	if other.Status != http.StatusUnprocessableEntity || other.Body != `{"error":{"code":"invalid","issues":[{"path":"key.token","code":"other_seller"}]}}` {
		t.Fatalf("another seller's key: %d %s", other.Status, other.Body)
	}

	same := o.call(t, http.MethodPut, path, `{"key":{"token":"mem-seller"}}`)
	if account := decodeAs[gen.Account](t, same.Body); same.Status != http.StatusOK || account.KeyLast4 != "ller" {
		t.Fatalf("the same seller's key: %d %s", same.Status, same.Body)
	}

	if noKey := o.call(t, http.MethodPut, path, `{}`); noKey.Status != http.StatusBadRequest || noKey.Body != `{"error":{"code":"bad_request"}}` {
		t.Fatalf("no key at all: %d %s", noKey.Status, noKey.Body)
	}

	if missing := o.call(t, http.MethodPut, "/api/v1/accounts/99/key", `{"key":{"token":"mem-seller"}}`); missing.Status != http.StatusNotFound {
		t.Fatalf("an account that does not exist: %d %s", missing.Status, missing.Body)
	}
}

func TestAnAccountIsCheckedSwitchedOffAndOnWithAnEmptyBody(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	id := o.added(t, "Магазин", "mem-seller").Id

	steps := []struct {
		action    string
		fail      error
		wantState gen.AccountState
		refusal   string
	}{
		{action: "disable", wantState: gen.AccountStateDisabled},
		{action: "check", wantState: gen.AccountStateDisabled},
		{action: "enable", wantState: gen.AccountStateWorking},
		{action: "check", fail: &marketplace.Refusal{Code: "key_refused", Status: 401, State: marketplace.AccountKeyRefused, StopsJobs: true}, wantState: gen.AccountStateKeyRefused, refusal: "key_refused"},
	}

	for _, step := range steps {
		o.f.Memory.Fail(step.fail)

		got := o.call(t, http.MethodPost, fmt.Sprintf("/api/v1/accounts/%d/%s", id, step.action), `{}`)
		account := decodeAs[gen.Account](t, got.Body)

		if got.Status != http.StatusOK || account.State != step.wantState {
			t.Fatalf("%s: status %d: %s", step.action, got.Status, got.Body)
		}

		if step.refusal != "" && (account.LastRefusal == nil || account.LastRefusal.Code != step.refusal || *account.LastRefusal.Status != 401) {
			t.Fatalf("%s: the refusal is not on the account: %s", step.action, got.Body)
		}
	}

	for _, action := range []string{"check", "disable", "enable"} {
		if got := o.call(t, http.MethodPost, "/api/v1/accounts/99/"+action, `{}`); got.Status != http.StatusNotFound || got.Body != `{"error":{"code":"not_found"}}` {
			t.Fatalf("%s of an account that does not exist: %d %s", action, got.Status, got.Body)
		}
	}
}

func TestOnlyAnAccountWithoutOrdersIsDeleted(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	empty := o.added(t, "Пустой", "mem-empty").Id
	busy := o.added(t, "С заказами", "mem-busy").Id

	insertOrder(t, o.f.Store, store.Order{AccountID: busy, Number: "1", Scheme: "fbs", CreatedAt: apikit.Noon(), State: "new", UpdatedAt: apikit.Noon()})

	if got := o.call(t, http.MethodDelete, fmt.Sprintf("/api/v1/accounts/%d", busy), ""); got.Status != http.StatusConflict || got.Body != `{"error":{"code":"account_has_orders"}}` {
		t.Fatalf("an account with orders: %d %s", got.Status, got.Body)
	}

	if got := o.call(t, http.MethodDelete, fmt.Sprintf("/api/v1/accounts/%d", empty), ""); got.Status != http.StatusNoContent || got.Body != "" {
		t.Fatalf("an account without orders: %d %s", got.Status, got.Body)
	}

	if got := o.call(t, http.MethodDelete, fmt.Sprintf("/api/v1/accounts/%d", empty), ""); got.Status != http.StatusNotFound {
		t.Fatalf("a second deletion: %d %s", got.Status, got.Body)
	}

	if list := decodeAs[gen.AccountList](t, o.call(t, http.MethodGet, "/api/v1/accounts", "").Body); len(list.Accounts) != 1 || !list.Accounts[0].HasOrders {
		t.Fatalf("the list: %+v", list)
	}
}

// An account's answers never carry more of its key than the last four characters (rule R4): every call about an
// account is made, and the key's last five characters are in none of the answers.
func TestNoAccountAnswerCarriesMoreThanTheKeysLastFourCharacters(t *testing.T) {
	t.Parallel()

	const key = "mem-CANARY0123456789"

	o := signedIn(t)
	id := o.added(t, "Канарейка", key).Id
	at := fmt.Sprintf("/api/v1/accounts/%d", id)

	calls := []struct{ method, path, body string }{
		{http.MethodGet, "/api/v1/accounts", ""},
		{http.MethodGet, at, ""},
		{http.MethodPatch, at, `{"name":"Канарейка 2"}`},
		{http.MethodPut, at + "/key", `{"key":{"token":"` + key + `"}}`},
		{http.MethodPut, at + "/key", `{"key":{"token":"mem-CANARY-other-0123456789"}}`},
		{http.MethodPost, at + "/check", `{}`},
		{http.MethodPost, at + "/disable", `{}`},
		{http.MethodPost, at + "/enable", `{}`},
		{http.MethodPost, "/api/v1/accounts", `{"marketplace":"memory","name":"","key":{"token":"` + key + `"}}`},
		{http.MethodGet, "/api/v1/notices", ""},
		{http.MethodGet, "/api/v1/journal", ""},
	}

	for _, c := range calls {
		got := o.call(t, c.method, c.path, c.body)

		if strings.Contains(got.Body, key[len(key)-5:]) || strings.Contains(got.Body, "CANARY") {
			t.Fatalf("%s %s answered more of the key than its last four characters: %s", c.method, c.path, got.Body)
		}

		if c.method == http.MethodGet && strings.HasPrefix(c.path, "/api/v1/accounts") && !strings.Contains(got.Body, `"keyLast4":"6789"`) {
			t.Fatalf("%s %s does not show the last four characters: %s", c.method, c.path, got.Body)
		}
	}

	for name, logs := range map[string]string{"the API's": o.f.Logs.String(), "the engine's": o.f.Sync.Logs.String()} {
		if strings.Contains(logs, "CANARY") {
			t.Fatalf("the key is in %s log:\n%s", name, logs)
		}
	}
}

func insertOrder(t *testing.T, st *store.Store, o store.Order) int64 {
	t.Helper()

	var id int64

	if err := st.Do(t.Context(), func(q *store.Queries) error {
		var err error

		id, _, err = q.InsertOrder(t.Context(), o)

		return err
	}); err != nil {
		t.Fatalf("InsertOrder: %v", err)
	}

	return id
}

// While the connection to a fulfilment centre is switched off (every release), an account's missing levels of its key leave out
// the levels that only the exchange's writing needs (the adapter's WriteCategories): wyo does not write, so the key lacks nothing
// it uses, and the card asks for nothing. With the connection on, every missing level is answered.
func TestAnAccountsMissingLevelsLeaveOutTheOnesOnlyTheWritingNeedsWhileTheConnectionIsOff(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	account := o.added(t, "Склад", "mem-seller")

	if err := o.f.Store.Do(t.Context(), func(q *store.Queries) error {
		return q.UpdateAccountKey(t.Context(), account.Id, store.AccountKey{
			State: "working", KeyLast4: account.KeyLast4, KeyType: "personal", MissingCategories: []string{"statistics", "write"},
			ReadOnly: true, CheckedAt: apikit.Noon(), CheckOutcome: "done",
		})
	}); err != nil {
		t.Fatalf("UpdateAccountKey: %v", err)
	}

	deps := o.f.Deps
	deps.Info.FulfilmentCentre = false

	off, err := httpapi.New(deps)
	if err != nil {
		t.Fatalf("httpapi.New: %v", err)
	}

	one := fmt.Sprintf("/api/v1/accounts/%d", account.Id)

	for _, tc := range []struct {
		name string
		h    http.Handler
		want []string
	}{
		{name: "off", h: off, want: []string{"statistics"}},
		{name: "on", h: o.f.Handler, want: []string{"statistics", "write"}},
	} {
		list := decodeAs[gen.AccountList](t, apikit.Do(t, tc.h, apikit.Request{Path: "/api/v1/accounts", Cookie: o.cookie}).Body)
		single := decodeAs[gen.Account](t, apikit.Do(t, tc.h, apikit.Request{Path: one, Cookie: o.cookie}).Body)

		if len(list.Accounts) != 1 || !slices.Equal(list.Accounts[0].MissingCategories, tc.want) || !slices.Equal(single.MissingCategories, tc.want) {
			t.Errorf("%s: the list %+v, the account %v; want missing %v", tc.name, list.Accounts, single.MissingCategories, tc.want)
		}
	}
}

// TestAnAccountAnswersItsShopsWithTheirStateAndAddressAndTheWarehousesLearnedFromItsOrders (Plan 15): a shop the seller switched
// off and a shop's address, and the warehouses learned from orders with the moment of the first, are in the account's answer; a
// warehouse the marketplace lists is not among the learned ones; the last refusal carries the marketplace's own words.
func TestAnAccountAnswersItsShopsWithTheirStateAndAddressAndTheWarehousesLearnedFromItsOrders(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	account := o.added(t, "Склад", "mem-seller")
	first := apikit.Noon().Add(-time.Hour)

	if err := o.f.Store.Do(t.Context(), func(q *store.Queries) error {
		if err := q.ReplaceShops(t.Context(), account.Id, []store.Shop{
			{Number: "STORE-1", Name: "На Ленина", Scheme: "pickup", Address: "Москва, ул. Ленина, 1"},
			{Number: "STORE-2", Name: "Закрытый", Scheme: "pickup", Inactive: true},
		}, apikit.Noon()); err != nil {
			return err
		}

		if err := q.ReplaceWarehouses(t.Context(), account.Id, []store.Warehouse{{Number: "1", Name: "Из списка"}}, apikit.Noon()); err != nil {
			return err
		}

		if err := q.RecordAccountRefusal(t.Context(), account.Id, "", "forbidden", 403, "Доступ запрещён", apikit.Noon()); err != nil {
			return err
		}

		return q.LearnWarehouses(t.Context(), account.Id, []store.Warehouse{{Number: "77", Name: "Магазин", Shop: "STORE-1"}}, first)
	}); err != nil {
		t.Fatalf("shops and warehouses: %v", err)
	}

	got := decodeAs[gen.Account](t, apikit.Do(t, o.f.Handler, apikit.Request{Path: fmt.Sprintf("/api/v1/accounts/%d", account.Id), Cookie: o.cookie}).Body)

	if got.Shops == nil || len(*got.Shops) != 2 || (*got.Shops)[0].Number != "STORE-2" || !(*got.Shops)[0].Inactive ||
		(*got.Shops)[0].Address != nil || (*got.Shops)[1].Inactive || (*got.Shops)[1].Address == nil ||
		*(*got.Shops)[1].Address != "Москва, ул. Ленина, 1" {
		t.Fatalf("the shops %+v", got.Shops)
	}

	if got.LearnedWarehouses == nil || len(*got.LearnedWarehouses) != 1 || (*got.LearnedWarehouses)[0].Number != "77" ||
		(*got.LearnedWarehouses)[0].Shop == nil || *(*got.LearnedWarehouses)[0].Shop != "STORE-1" ||
		!(*got.LearnedWarehouses)[0].FromOrder.Equal(first) {
		t.Fatalf("the learned warehouses %+v", got.LearnedWarehouses)
	}

	if got.LastRefusal == nil || got.LastRefusal.Code != "forbidden" || got.LastRefusal.Words == nil || *got.LastRefusal.Words != "Доступ запрещён" {
		t.Fatalf("the last refusal %+v, want it with the marketplace's words", got.LastRefusal)
	}
}
