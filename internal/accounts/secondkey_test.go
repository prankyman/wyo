package accounts_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/prankyman/wyo/internal/accounts"
	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/memadapter"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// newSecondKeyRig is the accounts service with the marketplace in memory whose advertising needs a second key.
func newSecondKeyRig(t *testing.T) (*synckit.Kit, *memadapter.Advertiser, *accounts.Service, accounts.View) {
	t.Helper()

	kit := synckit.NewInProcess(t, func(*clock.Fixed) http.Handler { return http.NotFoundHandler() })
	ads := memadapter.NewAdvertiser(true)
	engine, registry := kit.Engine(t, ads)
	service := accounts.New(accounts.Options{
		Store: kit.Store, Keys: kit.Vault, Engine: engine, Registry: registry, Clock: kit.Clock, Log: kit.Logger(),
	})

	view, err := service.Create(t.Context(), memadapter.Code, "Shop", map[string]string{"token": "mem-seller-0042"}) //nolint:gosec // G101: a made-up key of the marketplace in memory
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	return kit, ads, service, view
}

const cabinetSecret = "a-distinctive-cabinet-secret-WXYZ"

func TestASecondKeyIsSavedAfterTheMarketplacesCheckAndShownOnlyByItsLastFourCharacters(t *testing.T) {
	t.Parallel()

	kit, _, service, account := newSecondKeyRig(t)
	ctx := t.Context()

	view, err := service.SaveSecondKey(ctx, account.ID, marketplace.Key{"client_id": "123-1@cabinet", "client_secret": cabinetSecret})
	if err != nil || view.SecondKey == nil {
		t.Fatalf("SaveSecondKey: %+v, %v", view.SecondKey, err)
	}

	got := *view.SecondKey
	if got.Shown != "123-1@cabinet" || got.Last4 != "WXYZ" || got.State != store.SecondKeyChecked || !got.SavedAt.Equal(kit.Clock.Now()) {
		t.Fatalf("the second key %+v", got)
	}

	if strings.Contains(strings.Join([]string{got.Shown, got.Last4, got.SecretName, got.RefusalText}, " "), cabinetSecret) {
		t.Fatal("the second key's secret is kept outside the secret store")
	}

	sealed, err := kit.Vault.Get(ctx, got.SecretName)
	if err != nil || !strings.Contains(sealed, cabinetSecret) {
		t.Fatalf("the secret store holds %q, %v", sealed, err)
	}

	// Replaced: under the same name in the secret store.
	replaced, err := service.SaveSecondKey(ctx, account.ID, marketplace.Key{"client_id": "123-1@cabinet", "client_secret": "another-secret-ABCD"})
	if err != nil || replaced.SecondKey.SecretName != got.SecretName || replaced.SecondKey.Last4 != "ABCD" {
		t.Fatalf("replaced: %+v, %v", replaced.SecondKey, err)
	}
}

func TestASecondKeyTheMarketplaceRefusesOrWithAnEmptyFieldIsNotSaved(t *testing.T) {
	t.Parallel()

	_, ads, service, account := newSecondKeyRig(t)
	ctx := t.Context()

	_, err := service.SaveSecondKey(ctx, account.ID, marketplace.Key{"client_id": "123-1@cabinet"})

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Field != "second.client_secret" {
		t.Fatalf("an empty secret: %v", err)
	}

	ads.RefuseSecond(true)

	_, err = service.SaveSecondKey(ctx, account.ID, marketplace.Key{"client_id": "123-1@cabinet", "client_secret": cabinetSecret})
	if !errors.As(err, &refusal) || refusal.Code != "second_key_refused" || refusal.Field != "second.client_secret" {
		t.Fatalf("a refused key: %v, want the refusal on the secret field", err)
	}

	if view, err := service.Get(ctx, account.ID); err != nil || view.SecondKey != nil {
		t.Fatalf("after the refusals: %+v, %v", view.SecondKey, err)
	}
}

func TestADeletedSecondKeyLeavesTheSecretStoreAndTheSpendStays(t *testing.T) {
	t.Parallel()

	kit, _, service, account := newSecondKeyRig(t)
	ctx := t.Context()

	saved, err := service.SaveSecondKey(ctx, account.ID, marketplace.Key{"client_id": "123-1@cabinet", "client_secret": cabinetSecret})
	if err != nil {
		t.Fatalf("SaveSecondKey: %v", err)
	}

	err = kit.Store.Do(ctx, func(q *store.Queries) error {
		return q.PutAdvertising(ctx, account.ID, store.AdvertisingRows{Spend: []store.AdvertisingSpend{{
			Role: "billed", Source: store.SpendOfSecondKey, Day: "2026-11-17", Amount: 100, Currency: "RUB",
		}}}, kit.Clock.Now())
	})
	if err != nil {
		t.Fatal(err)
	}

	view, err := service.DeleteSecondKey(ctx, account.ID)
	if err != nil || view.SecondKey != nil {
		t.Fatalf("DeleteSecondKey: %+v, %v", view.SecondKey, err)
	}

	if _, err := kit.Vault.Get(ctx, saved.SecondKey.SecretName); err == nil {
		t.Fatal("the second key stayed in the secret store")
	}

	if spend, err := kit.Store.Read().AdvertisingSpendOfDays(ctx, "2026-11-17", "2026-11-17"); err != nil || len(spend) != 1 {
		t.Fatalf("the spend: %+v, %v", spend, err)
	}

	// Deleting again answers the account as it is.
	if view, err := service.DeleteSecondKey(ctx, account.ID); err != nil || view.ID != account.ID {
		t.Fatalf("deleting again: %+v, %v", view, err)
	}
}

func TestADeletedAccountTakesItsSecondKeyOutOfTheSecretStore(t *testing.T) {
	t.Parallel()

	kit, _, service, account := newSecondKeyRig(t)
	ctx := t.Context()

	saved, err := service.SaveSecondKey(ctx, account.ID, marketplace.Key{"client_id": "123-1@cabinet", "client_secret": cabinetSecret})
	if err != nil {
		t.Fatalf("SaveSecondKey: %v", err)
	}

	if err := service.Delete(ctx, account.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	if _, err := kit.Vault.Get(ctx, saved.SecondKey.SecretName); err == nil {
		t.Fatal("the second key stayed in the secret store after its account was deleted")
	}
}

func TestAnAccountWhoseMarketplaceHasNoSecondKeyRefusesOne(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	account := r.create(t, "Shop", "mem-seller-0042")

	if _, err := r.service.SaveSecondKey(t.Context(), account.ID, marketplace.Key{"client_id": "x", "client_secret": "y"}); err == nil {
		t.Fatal("a second key was saved for a marketplace without one")
	}
}

// failingKeys is the secret store that refuses to keep or to forget a key.
type failingKeys struct{}

var errKeys = errors.New("the secret store is not writable")

func (failingKeys) Put(context.Context, string, string) error { return errKeys }
func (failingKeys) Delete(context.Context, string) error      { return errKeys }

// TestASecondKeyTheSecretStoreCannotKeepIsNotSaved: the second key the marketplace accepted is kept in the secret store first; when
// the secret store refuses it, the failure is answered and the account keeps no second key.
func TestASecondKeyTheSecretStoreCannotKeepIsNotSaved(t *testing.T) {
	t.Parallel()

	kit, ads, _, account := newSecondKeyRig(t)
	ctx := t.Context()
	engine, registry := kit.Engine(t, ads)
	service := accounts.New(accounts.Options{
		Store: kit.Store, Keys: failingKeys{}, Engine: engine, Registry: registry, Clock: kit.Clock, Log: kit.Logger(),
	})

	if _, err := service.SaveSecondKey(ctx, account.ID, marketplace.Key{"client_id": "123-1@cabinet", "client_secret": cabinetSecret}); !errors.Is(err, errKeys) {
		t.Fatalf("SaveSecondKey with a secret store that refuses: %v, want its failure", err)
	}

	if _, found, err := kit.Store.Read().SecondKey(ctx, account.ID); err != nil || found {
		t.Fatalf("the account keeps a second key: %v, %v", found, err)
	}
}

// TestASecondKeyTheSecretStoreCannotForgetIsAnswered: forgetting a second key takes it out of the secret store; when the secret
// store refuses, the failure is answered.
func TestASecondKeyTheSecretStoreCannotForgetIsAnswered(t *testing.T) {
	t.Parallel()

	kit, ads, saver, account := newSecondKeyRig(t)
	ctx := t.Context()

	if _, err := saver.SaveSecondKey(ctx, account.ID, marketplace.Key{"client_id": "123-1@cabinet", "client_secret": cabinetSecret}); err != nil {
		t.Fatalf("SaveSecondKey: %v", err)
	}

	engine, registry := kit.Engine(t, ads)
	service := accounts.New(accounts.Options{
		Store: kit.Store, Keys: failingKeys{}, Engine: engine, Registry: registry, Clock: kit.Clock, Log: kit.Logger(),
	})

	if _, err := service.DeleteSecondKey(ctx, account.ID); !errors.Is(err, errKeys) {
		t.Fatalf("DeleteSecondKey with a secret store that refuses: %v, want its failure", err)
	}
}

// TestASecondKeyIsNeitherSavedNorForgottenWithoutTheDatabase: with the database gone, saving and forgetting a second key answer
// the failure.
func TestASecondKeyIsNeitherSavedNorForgottenWithoutTheDatabase(t *testing.T) {
	t.Parallel()

	kit, _, service, account := newSecondKeyRig(t)

	if err := kit.Store.Close(); err != nil { // the database goes away under the running wyo server
		t.Fatalf("Close: %v", err)
	}

	if _, err := service.SaveSecondKey(t.Context(), account.ID, marketplace.Key{"client_id": "123-1@cabinet", "client_secret": cabinetSecret}); err == nil {
		t.Fatal("SaveSecondKey without the database answered no failure")
	}

	if _, err := service.DeleteSecondKey(t.Context(), account.ID); err == nil {
		t.Fatal("DeleteSecondKey without the database answered no failure")
	}
}
