package settings_test

import (
	"errors"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/issue"
	"github.com/prankyman/wyo/internal/settings"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/storekit"
	"github.com/prankyman/wyo/internal/zone"
)

// aRecordAtEightInTheEvening keeps one record of 20:00 in Moscow on the 17th: the 18th in Kamchatka (UTC+12).
func aRecordAtEightInTheEvening(t *testing.T, st *store.Store) {
	t.Helper()

	err := st.Do(t.Context(), func(q *store.Queries) error {
		account, err := q.InsertAccount(t.Context(), store.Account{
			Marketplace: "wildberries", Name: "Shop", State: "working", SecretName: "a.1.key", KeyLast4: "…abcd", LastCheckAt: noon(),
			LastCheckOutcome: "done", CreatedAt: noon(), DeadlineHours: 48,
		})
		if err != nil {
			return err
		}

		_, err = q.PutSales(t.Context(), account.ID, []store.Sale{{
			Number: "S1", Kind: "sale", Units: 1, Currency: "RUB", At: time.Date(2026, 11, 17, 20, 0, 0, 0, moscow),
		}}, noon(), moscow)

		return err
	})
	if err != nil {
		t.Fatalf("the record: %v", err)
	}
}

func dayOfTheRecord(t *testing.T, st *store.Store) string {
	t.Helper()

	list, err := st.Read().SalesOfDays(t.Context(), "2026-11-01", "2026-11-30")
	if err != nil || len(list) != 1 {
		t.Fatalf("the records: %+v, %v", list, err)
	}

	return list[0].Day
}

func TestAZoneSavedIsHeldAndCutsTheRecordsDaysAgain(t *testing.T) {
	t.Parallel()

	st := storekit.Open(t)
	zones := zone.NewHolder()
	svc := settings.NewService(st, clock.NewFixed(noon()), zones)
	aRecordAtEightInTheEvening(t, st)

	group, err := svc.Save(t.Context(), "time", map[string]any{"time.zone": "Asia/Kamchatka"})
	if err != nil || group.Settings[0].Value != "Asia/Kamchatka" {
		t.Fatalf("Save: %+v, %v", group, err)
	}

	if z := svc.Zone(); z.Name != "Asia/Kamchatka" || !z.Chosen || zones.Current() != z {
		t.Fatalf("the zone held: %+v", z)
	}

	if day := dayOfTheRecord(t, st); day != "2026-11-18" {
		t.Fatalf("the record's day %s, want its moment's day in Kamchatka", day)
	}

	// The next start holds the zone saved and cuts nothing again.
	reopened := zone.NewHolder()
	if err := settings.NewService(st, clock.NewFixed(noon()), reopened).LoadZone(t.Context()); err != nil {
		t.Fatalf("LoadZone: %v", err)
	}

	if z := reopened.Current(); z.Name != "Asia/Kamchatka" || !z.Chosen {
		t.Fatalf("the zone held after a start: %+v", z)
	}
}

// The list holds every zone of the world (zone.tab), so the zone refused is one Go knows and the list does not: US/Eastern, an old
// alias of New York's zone.
func TestAZoneOutsideTheListIsRefusedAndChangesNothing(t *testing.T) {
	t.Parallel()

	st := storekit.Open(t)
	svc := settings.NewService(st, clock.NewFixed(noon()), nil)
	aRecordAtEightInTheEvening(t, st)

	_, err := svc.Save(t.Context(), "time", map[string]any{"time.zone": "US/Eastern"})

	var refused *issue.Error
	if !errors.As(err, &refused) || refused.Issues[0].Path != "time.zone" {
		t.Fatalf("Save: %v, want the zone refused", err)
	}

	if z := svc.Zone(); z.Name != zone.Default || z.Chosen || dayOfTheRecord(t, st) != "2026-11-17" {
		t.Fatalf("after a refused zone: %+v, the day %s", z, dayOfTheRecord(t, st))
	}
}

func TestAZoneWhoseSaveFailsLeavesTheZoneHeldBefore(t *testing.T) {
	t.Parallel()

	st := storekit.Open(t)
	zones := zone.NewHolder()
	svc := settings.NewService(st, clock.NewFixed(noon()), zones)

	if err := st.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	if _, err := svc.Save(t.Context(), "time", map[string]any{"time.zone": "Asia/Kamchatka"}); err == nil {
		t.Fatal("a save into a closed database succeeded")
	}

	if z := zones.Current(); z.Name != zone.Default || z.Chosen {
		t.Fatalf("the zone held after a failed save: %+v, want Moscow's, not chosen", z)
	}
}

func TestTheFirstStartAfterTheUpgradeCutsTheDaysInMoscowAndSaysTheZoneIsNotChosen(t *testing.T) {
	t.Parallel()

	st := storekit.Open(t)
	aRecordAtEightInTheEvening(t, st)

	// The days were cut before in the server's own zone, here UTC+12: the record sits on the 18th.
	err := st.Do(t.Context(), func(q *store.Queries) error {
		_, err := q.RecutDays(t.Context(), time.FixedZone("PETT", 12*60*60))

		return err
	})

	if err != nil || dayOfTheRecord(t, st) != "2026-11-18" {
		t.Fatalf("the days cut before: %v, %s", err, dayOfTheRecord(t, st))
	}

	zones := zone.NewHolder()
	svc := settings.NewService(st, clock.NewFixed(noon()), zones)

	if err := svc.LoadZone(t.Context()); err != nil {
		t.Fatalf("LoadZone: %v", err)
	}

	if z := zones.Current(); z.Name != zone.Default || z.Chosen || dayOfTheRecord(t, st) != "2026-11-17" {
		t.Fatalf("after the first start: %+v, the day %s; want Moscow's, not chosen, and the day cut in it", z, dayOfTheRecord(t, st))
	}
}

func TestLoadingTheZoneFromAClosedDatabaseIsAnError(t *testing.T) {
	t.Parallel()

	st := storekit.Open(t)
	svc := settings.NewService(st, clock.NewFixed(noon()), nil)

	if err := st.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	if err := svc.LoadZone(t.Context()); err == nil {
		t.Fatal("LoadZone on a closed database answered no error")
	}
}
