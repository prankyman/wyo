package httpapi_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/prankyman/wyo/internal/httpapi/gen"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/apikit"
	"github.com/prankyman/wyo/internal/testkit/memadapter"
)

// advertisingOwner is the signed-in owner of an API whose marketplace in memory gives its advertising, with one account.
func advertisingOwner(t *testing.T, second bool) (owner, gen.Account) {
	t.Helper()

	o, account, _ := advertisingOwnerWith(t, second)

	return o, account
}

// advertisingOwnerWith is advertisingOwner with the marketplace in memory, for a test that makes it refuse.
func advertisingOwnerWith(t *testing.T, second bool) (owner, gen.Account, *memadapter.Advertiser) {
	t.Helper()

	f, ads := apikit.NewAdvertising(t, second)
	o := owner{f: f.WithOwner(t), cookie: f.SignIn(t)}

	got := o.call(t, http.MethodPost, "/api/v1/accounts", `{"marketplace":"memory","name":"Основной","key":{"token":"mem-seller-7788"}}`)
	if got.Status != http.StatusCreated {
		t.Fatalf("status %d: %s", got.Status, got.Body)
	}

	return o, decodeAs[gen.Account](t, got.Body), ads
}

const theCabinetsSecret = "the-cabinets-own-secret-WXYZ"

func TestASecondKeyIsSavedShownByItsLastFourCharactersAndRemoved(t *testing.T) {
	t.Parallel()

	o, account := advertisingOwner(t, true)
	if account.Advertising == nil || !account.Advertising.Reads || !account.Advertising.NeedsSecondKey || account.SecondKey != nil {
		t.Fatalf("a new account %+v waits for its second key", account.Advertising)
	}

	path := "/api/v1/accounts/1/second-key"

	got := o.call(t, http.MethodPut, path, `{"key":{"client_id":"cabinet-1","client_secret":"`+theCabinetsSecret+`"}}`)
	if got.Status != http.StatusOK || strings.Contains(got.Body, theCabinetsSecret) {
		t.Fatalf("status %d: %s", got.Status, got.Body)
	}

	saved := decodeAs[gen.Account](t, got.Body)
	if k := saved.SecondKey; k == nil || k.Shown != "cabinet-1" || k.Last4 != "WXYZ" || k.State != gen.SecondKeyStateChecked || saved.Advertising.NeedsSecondKey {
		t.Fatalf("the saved second key %+v, %+v", saved.SecondKey, saved.Advertising)
	}

	if list := o.call(t, http.MethodGet, "/api/v1/accounts", ""); strings.Contains(list.Body, theCabinetsSecret) ||
		!strings.Contains(list.Body, `"last4":"WXYZ"`) {
		t.Fatalf("the list of accounts: %s", list.Body)
	}

	got = o.call(t, http.MethodDelete, path, "")
	if removed := decodeAs[gen.Account](t, got.Body); got.Status != http.StatusOK || removed.SecondKey != nil ||
		!removed.Advertising.NeedsSecondKey {
		t.Fatalf("status %d: %s", got.Status, got.Body)
	}
}

func TestASecondKeyWithAnEmptyFieldIsRefusedOnThatField(t *testing.T) {
	t.Parallel()

	o, _ := advertisingOwner(t, true)

	got := o.call(t, http.MethodPut, "/api/v1/accounts/1/second-key", `{"key":{"client_id":"cabinet-1","client_secret":""}}`)
	if got.Status != http.StatusUnprocessableEntity || !strings.Contains(got.Body, `"second.client_secret"`) {
		t.Fatalf("status %d: %s", got.Status, got.Body)
	}

	if got := o.call(t, http.MethodPut, "/api/v1/accounts/1/second-key", `{}`); got.Status != http.StatusBadRequest {
		t.Fatalf("a body without a key: status %d: %s", got.Status, got.Body)
	}
}

func TestTheCampaignsOfAPeriodAndTheProfitsAdvertisingAreAnswered(t *testing.T) {
	t.Parallel()

	o, account := advertisingOwner(t, false)
	ctx := t.Context()
	shows, clicks, orders, orderSum := int64(1000), int64(40), int64(3), int64(450000)

	// The card 100 is a product of the account's catalogue, of one size: the spend the marketplace ties to the card is that
	// product's.
	err := o.f.Store.Do(ctx, func(q *store.Queries) error {
		if _, err := q.PutProducts(ctx, account.Id, []store.Product{{Number: "c1", Card: "100", Article: "SHIRT", Barcodes: []string{"4601"}}}, apikit.Noon()); err != nil {
			return err
		}

		return q.PutAdvertising(ctx, account.Id, store.AdvertisingRows{
			Campaigns: []store.AdvertisingCampaign{{Number: "501", Name: "Осень", Kind: "auction"}},
			Spend: []store.AdvertisingSpend{
				{Role: "billed", Source: store.SpendOfAccount, Campaign: "501", Day: "2026-11-10", Amount: 12000, Bonus: 2000, Currency: "RUB"},
				{Role: "attributed", Source: store.SpendOfAccount, Campaign: "501", Day: "2026-11-10", Card: "100", Amount: 7000, Currency: "RUB"},
			},
			// The statistics of the card (Plan 13): shows, clicks and orders as the marketplace gives them, no additions to the cart.
			Stats: []store.AdvertisingStat{{
				Part: "stats", Source: store.SpendOfAccount, Campaign: "501", Day: "2026-11-10", Card: "100", Shows: &shows, Clicks: &clicks,
				Orders: &orders, OrderSum: &orderSum, Currency: "RUB",
			}},
			StatSpans: []store.StatSpan{{Part: "stats", From: "2026-11-10", To: "2026-11-10"}},
		}, apikit.Noon())
	})
	if err != nil {
		t.Fatal(err)
	}

	got := o.call(t, http.MethodGet, "/api/v1/advertising/campaigns?from=2026-11-01&to=2026-11-17", "")
	want := `{"campaigns":[{"accountId":1,"accountName":"Основной","attributed":7000,"beside":false,"billed":12000,"bonus":2000,` +
		`"currency":"RUB","kind":"auction","marketplace":"memory","name":"Осень","number":"501",` +
		`"stats":{"clicks":40,"orderSum":450000,"orders":3,"shows":1000,"wholeCard":false}}],"from":"2026-11-01","to":"2026-11-17"}`
	if got.Status != http.StatusOK || got.Body != want {
		t.Fatalf("status %d\n got  %s\n want %s", got.Status, got.Body, want)
	}

	if other := o.call(t, http.MethodGet, "/api/v1/advertising/campaigns?account=2&product=b:1", ""); other.Status != http.StatusOK ||
		!strings.Contains(other.Body, `"campaigns":[]`) {
		t.Fatalf("another account's campaigns: status %d: %s", other.Status, other.Body)
	}

	// 70 ₽ of the 120 ₽ are tied to the card 100: 50 ₽ are no product's.
	profit := decodeAs[gen.ProfitAnswer](t, o.call(t, http.MethodGet, "/api/v1/profit?from=2026-11-01&to=2026-11-17", "").Body)
	if a := profit.Business.Advertising; a.Spent != 12000 || a.Bonus != 2000 || a.WithoutProduct != 5000 || a.Cabinet != 0 {
		t.Fatalf("the business's advertising %+v", a)
	}

	if len(profit.AdvertisingReadings) != 1 || !profit.AdvertisingReadings[0].Reads || profit.AdvertisingReadings[0].NeedsSecondKey ||
		!slices.Equal(profit.AdvertisingReadings[0].Categories, []string{"promotion"}) {
		t.Fatalf("the readings of advertising, with the categories of the key they need: %+v", profit.AdvertisingReadings)
	}
}

// TestARefusedSecondKeyAndAStoppedHistoryAreAnsweredWithTheMarketplacesWords: an account whose second key the marketplace
// refused answers the refusal's code, status and words with the key, and one whose history of advertising stopped — the
// marketplace keeps no older days — answers the code and the words it stopped with.
func TestARefusedSecondKeyAndAStoppedHistoryAreAnsweredWithTheMarketplacesWords(t *testing.T) {
	t.Parallel()

	o, account, ads := advertisingOwnerWith(t, true)
	ctx := t.Context()

	if got := o.call(t, http.MethodPut, "/api/v1/accounts/1/second-key", `{"key":{"client_id":"cabinet-1","client_secret":"`+theCabinetsSecret+`"}}`); got.Status != http.StatusOK {
		t.Fatalf("save the second key: %d %s", got.Status, got.Body)
	}

	ads.RefuseBefore("2026-11-01")

	if err := o.f.Engine.ReadAdvertisingNow(ctx); err != nil {
		t.Fatalf("ReadAdvertisingNow: %v", err)
	}

	err := o.f.Store.Do(ctx, func(q *store.Queries) error {
		return q.SetSecondKeyCheck(ctx, store.SecondKeyRow{
			AccountID: account.Id, State: store.SecondKeyRefused, LastCheckAt: o.f.Clock.Now(), RefusalCode: "second_key_refused",
			RefusalStatus: http.StatusUnauthorized, RefusalText: "invalid_client",
		})
	})
	if err != nil {
		t.Fatal(err)
	}

	got := decodeAs[gen.Account](t, o.call(t, http.MethodGet, "/api/v1/accounts/1", "").Body)

	k := got.SecondKey
	if k == nil || k.State != gen.SecondKeyStateRefused || k.RefusalStatus == nil || *k.RefusalStatus != http.StatusUnauthorized ||
		k.RefusalCode == nil || *k.RefusalCode != "second_key_refused" || k.RefusalText == nil || *k.RefusalText != "invalid_client" {
		t.Fatalf("the refused second key %+v", k)
	}

	a := got.Advertising
	if a == nil || !a.HistoryBegun || a.HistoryStoppedCode == nil || *a.HistoryStoppedCode == "" || a.HistoryStoppedText == nil ||
		!strings.Contains(*a.HistoryStoppedText, "90 дней") {
		t.Fatalf("the stopped history %+v", a)
	}
}

// TestTheCampaignsAreNotAnsweredWithoutTheDatabase: with the database gone, the campaigns answer the internal failure.
func TestTheCampaignsAreNotAnsweredWithoutTheDatabase(t *testing.T) {
	t.Parallel()

	o, _ := advertisingOwner(t, false)

	if err := o.f.Store.Close(); err != nil { // the database goes away under the running wyo server
		t.Fatalf("Close: %v", err)
	}

	if got := o.call(t, http.MethodGet, "/api/v1/advertising/campaigns", ""); got.Status != http.StatusInternalServerError ||
		got.Body != `{"error":{"code":"internal"}}` {
		t.Fatalf("the campaigns with the database gone: %d %s", got.Status, got.Body)
	}
}
