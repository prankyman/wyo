package marketplace_test

import (
	"errors"
	"net/http"
	"reflect"
	"slices"
	"testing"

	"github.com/prankyman/wyo/internal/marketplace"
)

func TestADescriptionSaysItsMessageKeysAndWhatItSupports(t *testing.T) {
	t.Parallel()

	d := stub{code: "alpha"}.Describe()

	if d.MessageKey() != "marketplace.alpha" || !d.Supports(marketplace.OrdersNew) || d.Supports(marketplace.OrdersFeed) {
		t.Fatalf("MessageKey %q, supports new %v, feed %v", d.MessageKey(), d.Supports(marketplace.OrdersNew), d.Supports(marketplace.OrdersFeed))
	}
}

func TestEveryPartOfTheContractIsNamedAndOnlyThisStagesPartsAreSupported(t *testing.T) {
	t.Parallel()

	all := marketplace.AllCapabilities()

	supported := map[marketplace.Capability]bool{}
	for _, c := range all {
		if marketplace.Supported(c) {
			supported[c] = true
		}
	}

	want := map[marketplace.Capability]bool{
		marketplace.KeyCheck: true, marketplace.WarehousesRead: true, marketplace.OrdersNew: true, marketplace.OrdersStates: true,
		marketplace.OrdersFeed: true, marketplace.OrdersConfirm: true, marketplace.OrdersPack: true, marketplace.LabelsFetch: true, marketplace.CodesReport: true,
		marketplace.CodesVerdict: true, marketplace.HandoverGroup: true, marketplace.HandoverClose: true,
		marketplace.HandoverDocuments: true, marketplace.OrdersChanges: true, marketplace.OrdersNamed: true,
		marketplace.NotificationsReceive: true, marketplace.OrdersReady: true, marketplace.OrdersCourierCode: true,
		marketplace.ProductsRead: true, marketplace.StockRead: true, marketplace.SalesRead: true, marketplace.SalesNamed: true,
		marketplace.MoneyRead: true, marketplace.AdvertisingRead: true, marketplace.SuppliesRead: true, marketplace.MoneyFile: true,
	}

	if !reflect.DeepEqual(supported, want) {
		t.Fatalf("supported parts %v, want %v", supported, want)
	}

	// wyo never writes stock and Stage 5 was dropped (the maintainer, 2026-11-29): those parts are not even named. supplies.read
	// (Plan 14) only reads the deliveries the seller made in the marketplace's cabinet.
	for _, dropped := range []marketplace.Capability{"stock.push", "supplies.request", "supplies.contents"} {
		if slices.Contains(all, dropped) {
			t.Fatalf("%s is named; wyo never writes stock and builds no supplies", dropped)
		}
	}

	// Every part named is driven: the last one named, money.file, arrived with Plan 16.
	if len(supported) != len(all) {
		t.Fatalf("%d parts named, %d of them supported; want every part named supported", len(all), len(supported))
	}
}

func TestACallErrorAndARefusalSayWhatHappenedWithoutAKey(t *testing.T) {
	t.Parallel()

	var err error = &marketplace.CallError{Outcome: "limited", Status: http.StatusTooManyRequests}

	var callErr *marketplace.CallError
	if !errors.As(err, &callErr) || callErr.Error() != "the marketplace call ended limited (status 429)" {
		t.Fatalf("CallError: %v", err)
	}

	err = &marketplace.Refusal{Code: "key_refused", Status: http.StatusUnauthorized}

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Error() != "the marketplace refused: key_refused (status 401)" {
		t.Fatalf("Refusal: %v", err)
	}
}

func TestACallErrorOrARefusalWithoutAnAnswerSaysSo(t *testing.T) {
	t.Parallel()

	if got := (&marketplace.CallError{Outcome: "no_connection"}).Error(); got != "the marketplace call ended no_connection" {
		t.Fatalf("CallError = %q", got)
	}

	if got := (&marketplace.Refusal{Code: "key_expired"}).Error(); got != "the marketplace refused: key_expired" {
		t.Fatalf("Refusal = %q", got)
	}
}

func TestASchemeOfAMarketplacesOwnNameIsReadAsTheSchemeOfWhoPacks(t *testing.T) {
	t.Parallel()

	cases := map[marketplace.Scheme]marketplace.Scheme{
		marketplace.SchemeFBS: marketplace.SchemeFBS, marketplace.SchemeFBO: marketplace.SchemeFBO,
		marketplace.SchemeExpress: marketplace.SchemeFBS, marketplace.SchemeFBY: marketplace.SchemeFBO,
		marketplace.SchemeDBS: marketplace.SchemeFBS, marketplace.SchemePickup: marketplace.SchemeFBS,
	}

	for scheme, want := range cases {
		if got := scheme.Base(); got != want {
			t.Errorf("%s.Base() = %s, want %s", scheme, got, want)
		}
	}
}

func TestALimitIsMetByItsOwnStatusOr429(t *testing.T) {
	t.Parallel()

	own := marketplace.LimitGroup{LimitStatus: 420}
	plain := marketplace.LimitGroup{}

	if !own.MetBy(420) || own.MetBy(http.StatusTooManyRequests) || !plain.MetBy(http.StatusTooManyRequests) || plain.MetBy(420) {
		t.Fatalf("own: 420 %v, 429 %v; plain: 429 %v, 420 %v", own.MetBy(420), own.MetBy(429), plain.MetBy(429), plain.MetBy(420))
	}
}

// Plan 15: a refusal's own words are the marketplace's message, else its text, else none.
func TestARefusalsWordsAreTheMarketplacesMessageElseItsText(t *testing.T) {
	t.Parallel()

	cases := []struct {
		params map[string]any
		want   string
	}{
		{params: map[string]any{"message": "Доступ запрещён", "text": "другое"}, want: "Доступ запрещён"},
		{params: map[string]any{"status": 400, "text": "Bad request"}, want: "Bad request"},
		{params: map[string]any{"level": "Просмотр"}, want: ""},
		{params: map[string]any{"message": 5}, want: ""},
		{params: nil, want: ""},
	}

	for _, tc := range cases {
		if got := (&marketplace.Refusal{Code: "x", Params: tc.params}).Words(); got != tc.want {
			t.Errorf("Words of %v = %q, want %q", tc.params, got, tc.want)
		}
	}
}
