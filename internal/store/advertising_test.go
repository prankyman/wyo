package store_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/storekit"
)

// errStop fails a transaction on purpose.
var errStop = errors.New("stop")

func putAdvertising(t *testing.T, s *store.Store, account int64, rows store.AdvertisingRows) {
	t.Helper()

	err := s.Do(t.Context(), func(q *store.Queries) error { return q.PutAdvertising(t.Context(), account, rows, noon()) })
	if err != nil {
		t.Fatalf("PutAdvertising: %v", err)
	}
}

func spendOfDays(t *testing.T, s *store.Store, from, to string) []store.AdvertisingSpend {
	t.Helper()

	list, err := s.Read().AdvertisingSpendOfDays(t.Context(), from, to)
	if err != nil {
		t.Fatalf("AdvertisingSpendOfDays: %v", err)
	}

	for i := range list {
		list[i].ID, list[i].AccountID, list[i].ReadAt = 0, 0, time.Time{}
	}

	return list
}

func billed(day string, amount, bonus int64) store.AdvertisingSpend {
	return store.AdvertisingSpend{
		Role: "billed", Source: store.SpendOfAccount, Campaign: "501", Day: day, Amount: amount, Bonus: bonus, Currency: "RUB",
	}
}

func attributed(part, day string, amount int64) store.AdvertisingSpend {
	return store.AdvertisingSpend{
		Role: "attributed", Part: part, Source: store.SpendOfSecondKey, Campaign: "501", Day: day, Product: "sku-1", Amount: amount,
		Currency: "RUB",
	}
}

func TestAWindowReadAgainReplacesOnlyTheRowsOfItsSpansAndCountsNothingTwice(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	account := insertAccount(t, s, anAccount("ads.1.key")).ID

	putAdvertising(t, s, account, store.AdvertisingRows{
		Campaigns: []store.AdvertisingCampaign{{Number: "501", Name: "Осень", Kind: "auction"}},
		Spend: []store.AdvertisingSpend{
			billed("2026-11-10", 10000, 2000), billed("2026-11-11", 20000, 0),
			attributed("click", "2026-11-11", 5000), attributed("order", "2026-11-10", 3000),
		},
		Spans: []store.SpendSpan{
			{Role: "billed", From: "2026-11-10", To: "2026-11-11"},
			{Role: "attributed", Part: "click", From: "2026-11-11", To: "2026-11-11"},
			{Role: "attributed", Part: "order", From: "2026-11-10", To: "2026-11-11"},
		},
	})

	// The next day's window: billed spend of both days again, one changed; the clicks only of the new day; no reading of orders.
	putAdvertising(t, s, account, store.AdvertisingRows{
		Campaigns: []store.AdvertisingCampaign{{Number: "501", Name: "Осень — распродажа", Kind: "auction"}},
		Spend: []store.AdvertisingSpend{
			billed("2026-11-10", 10000, 2000), billed("2026-11-11", 21000, 0), billed("2026-11-12", 7000, 0),
			attributed("click", "2026-11-12", 4000),
		},
		Spans: []store.SpendSpan{
			{Role: "billed", From: "2026-11-10", To: "2026-11-12"},
			{Role: "attributed", Part: "click", From: "2026-11-12", To: "2026-11-12"},
		},
	})

	want := []store.AdvertisingSpend{
		attributed("order", "2026-11-10", 3000), billed("2026-11-10", 10000, 2000),
		attributed("click", "2026-11-11", 5000), billed("2026-11-11", 21000, 0),
		billed("2026-11-12", 7000, 0), attributed("click", "2026-11-12", 4000),
	}

	got := spendOfDays(t, s, "2026-11-01", "2026-11-30")
	if !sameSpend(got, want) {
		t.Fatalf("the spend kept:\n%+v\nwant\n%+v", got, want)
	}

	campaigns, err := s.Read().AdvertisingCampaigns(t.Context())
	if err != nil || len(campaigns) != 1 || campaigns[0].Name != "Осень — распродажа" || campaigns[0].AccountID != account {
		t.Fatalf("the campaigns: %+v, %v", campaigns, err)
	}

	if got := spendOfDays(t, s, "2026-11-12", "2026-11-12"); len(got) != 2 {
		t.Fatalf("the spend of one day: %+v", got)
	}
}

// sameSpend compares two lists of spend whatever their order inside a day.
func sameSpend(got, want []store.AdvertisingSpend) bool {
	count := map[store.AdvertisingSpend]int{}
	for _, s := range got {
		count[s]++
	}

	for _, s := range want {
		count[s]--
	}

	for _, n := range count {
		if n != 0 {
			return false
		}
	}

	return len(got) == len(want)
}

func TestASecondKeysRowIsKeptCheckedReplacedAndForgottenWhileItsSpendStays(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	account := insertAccount(t, s, anAccount("ads.2.key")).ID
	ctx := t.Context()

	if _, found, err := s.Read().SecondKey(ctx, account); found || err != nil {
		t.Fatalf("a second key before any was saved: %v, %v", found, err)
	}

	saved := store.SecondKeyRow{
		AccountID: account, SecretName: "account.1.second", Shown: "123-1@advertising.performance.ozon.ru", Last4: "wxyz",
		State: store.SecondKeyChecked, LastCheckAt: noon().UTC(), SavedAt: noon().UTC(),
	}
	refused := saved
	refused.State, refused.RefusalCode, refused.RefusalStatus, refused.RefusalText = store.SecondKeyRefused, "second_key_refused", 401, "invalid_client"
	refused.LastCheckAt = noon().Add(time.Hour).UTC()

	err := s.Do(ctx, func(q *store.Queries) error {
		if err := q.PutSecondKey(ctx, saved); err != nil {
			return err
		}

		if err := q.SetSecondKeyCheck(ctx, refused); err != nil {
			return err
		}

		return q.PutAdvertising(ctx, account, store.AdvertisingRows{
			Spend: []store.AdvertisingSpend{attributed("click", "2026-11-11", 5000)},
		}, noon())
	})
	if err != nil {
		t.Fatalf("saving and checking: %v", err)
	}

	got, found, err := s.Read().SecondKey(ctx, account)
	if err != nil || !found || !reflect.DeepEqual(got, refused) {
		t.Fatalf("the second key: %+v, %v, %v; want %+v", got, found, err, refused)
	}

	if list, err := s.Read().SecondKeys(ctx); err != nil || len(list) != 1 || list[0] != refused {
		t.Fatalf("the list of second keys: %+v, %v", list, err)
	}

	if err := s.Do(ctx, func(q *store.Queries) error { return q.DeleteSecondKey(ctx, account) }); err != nil {
		t.Fatalf("DeleteSecondKey: %v", err)
	}

	if _, found, _ := s.Read().SecondKey(ctx, account); found {
		t.Fatal("the second key stayed after it was forgotten")
	}

	if got := spendOfDays(t, s, "2026-11-11", "2026-11-11"); len(got) != 1 {
		t.Fatalf("the spend read with the second key: %+v, want it kept", got)
	}
}

func TestTheDayOfARecordFollowsTheZoneAndADayOnlyAmountKeepsItsDay(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	account := insertAccount(t, s, anAccount("days.1.key")).ID
	kamchatka := time.FixedZone("PETT", 12*60*60)

	// 20:00 in Moscow on the 17th is 05:00 on the 18th in Kamchatka. An accrual given only for the 17th is midday UTC of it, which
	// is midnight of the 18th in Kamchatka, yet it keeps the 17th. A charge of a money document gives a whole day and keeps it.
	timed := aSale()
	timed.At = time.Date(2026, 11, 17, 20, 0, 0, 0, moscow)
	dayOnly := aSale()
	dayOnly.Number, dayOnly.Order, dayOnly.DayOnly = "S2", "78", true
	dayOnly.At = time.Date(2026, 11, 17, 12, 0, 0, 0, time.UTC)

	err := s.Do(t.Context(), func(q *store.Queries) error {
		if _, err := q.PutSales(t.Context(), account, []store.Sale{timed, dayOnly}, noon(), kamchatka); err != nil {
			return err
		}

		return q.PutMoneyDocument(t.Context(), account, store.MoneyRows{
			MoneyDocument: store.MoneyDocument{Number: "D1", From: "2026-11-17", To: "2026-11-17"},
			Charges:       []store.Charge{{Kind: "Штраф", Group: "fines", Amount: 1000, Day: "2026-11-17", Currency: "RUB", Bonus: 0}},
		}, noon(), kamchatka)
	})
	if err != nil {
		t.Fatalf("writing: %v", err)
	}

	days := map[string]string{}
	for _, sale := range daySales(t, s, "2026-11-01", "2026-11-30") {
		days[sale.Number] = sale.Day
	}

	if !reflect.DeepEqual(days, map[string]string{"S1": "2026-11-18", "S2": "2026-11-17"}) {
		t.Fatalf("the days %v, want the moment's day in Kamchatka and the day-only record's own day", days)
	}

	if charges := dayCharges(t, s, "2026-11-17", "2026-11-17"); len(charges) != 1 {
		t.Fatalf("the money document's charge: %+v, want it on its own day", charges)
	}
}

func TestChangingTheZoneRewritesEveryRecordsDayInOneTransaction(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	account := insertAccount(t, s, anAccount("days.2.key")).ID
	kamchatka := time.FixedZone("PETT", 12*60*60)

	timed := aSale()
	timed.At = time.Date(2026, 11, 17, 20, 0, 0, 0, moscow)
	dayOnly := aSale()
	dayOnly.Number, dayOnly.Order, dayOnly.DayOnly = "S2", "78", true
	dayOnly.At = time.Date(2026, 11, 17, 12, 0, 0, 0, time.UTC)
	putSales(t, s, account, noon(), timed, dayOnly)

	// A zone change whose transaction fails keeps every day as it was.
	failed := s.Do(t.Context(), func(q *store.Queries) error {
		if _, err := q.RecutDays(t.Context(), kamchatka); err != nil {
			return err
		}

		return errStop
	})
	if failed == nil || len(daySales(t, s, "2026-11-18", "2026-11-18")) != 0 {
		t.Fatalf("a failed change: %v, the 18th %+v", failed, daySales(t, s, "2026-11-18", "2026-11-18"))
	}

	var changed int

	err := s.Do(t.Context(), func(q *store.Queries) error {
		var err error
		changed, err = q.RecutDays(t.Context(), kamchatka)

		return err
	})
	if err != nil || changed != 1 {
		t.Fatalf("RecutDays: %d, %v; want the one record with its moment", changed, err)
	}

	moved := daySales(t, s, "2026-11-18", "2026-11-18")
	if len(moved) != 1 || moved[0].Number != "S1" || moved[0].Charges[0].Amount != 30000 {
		t.Fatalf("the 18th: %+v, want the record with its moment and its amounts", moved)
	}

	if kept := daySales(t, s, "2026-11-17", "2026-11-17"); len(kept) != 1 || kept[0].Number != "S2" {
		t.Fatalf("the 17th: %+v, want the day-only record", kept)
	}

	// Back to Moscow: the record returns to its day, and a second run changes nothing.
	err = s.Do(t.Context(), func(q *store.Queries) error {
		if _, err := q.RecutDays(t.Context(), moscow); err != nil {
			return err
		}

		changed, err = q.RecutDays(t.Context(), moscow)

		return err
	})
	if err != nil || changed != 0 || len(daySales(t, s, "2026-11-17", "2026-11-17")) != 2 {
		t.Fatalf("back to Moscow: %d, %v, %+v", changed, err, daySales(t, s, "2026-11-17", "2026-11-17"))
	}
}

func TestTheDatabaseOfVersion0017KeepsItsMoneyAndGainsTheAdvertisingTables(t *testing.T) {
	t.Parallel()

	s := storekit.OpenAt(t, copyOfSnapshot(t, "0011.db"))
	ctx := t.Context()

	accounts, err := s.Read().Accounts(ctx)
	if err != nil || len(accounts) != 1 {
		t.Fatalf("accounts %+v, %v", accounts, err)
	}

	list := daySales(t, s, "2026-11-17", "2026-11-17")
	if len(list) != 1 || list[0].DayOnly || *list[0].Payout != 85000 {
		t.Fatalf("the sale: %+v, want it kept, with its moment", list)
	}

	if spend := spendOfDays(t, s, "2000-01-01", "2100-01-01"); len(spend) != 0 {
		t.Fatalf("the spend: %+v", spend)
	}

	if keys, err := s.Read().SecondKeys(ctx); err != nil || len(keys) != 0 {
		t.Fatalf("the second keys: %+v, %v", keys, err)
	}

	putAdvertising(t, s, accounts[0].ID, store.AdvertisingRows{Spend: []store.AdvertisingSpend{billed("2026-11-17", 100, 0)}})
}

// Every reading of advertising answers the database's error rather than an empty answer.
func TestEveryReadingOfAdvertisingAnswersTheErrorOfAClosedDatabase(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	ctx, q := t.Context(), s.Read()

	readings := map[string]func() error{
		"AdvertisingCampaigns":   func() error { _, err := q.AdvertisingCampaigns(ctx); return err },
		"AdvertisingSpendOfDays": func() error { _, err := q.AdvertisingSpendOfDays(ctx, "2026-11-01", "2026-11-30"); return err },
		"SecondKey":              func() error { _, _, err := q.SecondKey(ctx, 1); return err },
		"SecondKeys":             func() error { _, err := q.SecondKeys(ctx); return err },
		"PutAdvertising": func() error {
			return q.PutAdvertising(ctx, 1, store.AdvertisingRows{Campaigns: []store.AdvertisingCampaign{{Number: "1"}}}, noon())
		},
		"PutAdvertising spans": func() error {
			return q.PutAdvertising(ctx, 1, store.AdvertisingRows{Spans: []store.SpendSpan{{Role: "billed", From: "a", To: "b"}}}, noon())
		},
		"PutAdvertising spend": func() error {
			return q.PutAdvertising(ctx, 1, store.AdvertisingRows{Spend: []store.AdvertisingSpend{billed("2026-11-01", 1, 0)}}, noon())
		},
		"PutSecondKey":      func() error { return q.PutSecondKey(ctx, store.SecondKeyRow{AccountID: 1}) },
		"SetSecondKeyCheck": func() error { return q.SetSecondKeyCheck(ctx, store.SecondKeyRow{AccountID: 1}) },
		"DeleteSecondKey":   func() error { return q.DeleteSecondKey(ctx, 1) },
		"RecutDays":         func() error { _, err := q.RecutDays(ctx, moscow); return err },
	}

	for name, read := range readings {
		if read() == nil {
			t.Errorf("%s on a closed database answered no error", name)
		}
	}
}
