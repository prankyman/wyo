package zone_test

import (
	"slices"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/zone"
)

func TestAnUnchosenZoneIsMoscowAndSaysSo(t *testing.T) {
	t.Parallel()

	for name, h := range map[string]*zone.Holder{"new": zone.NewHolder(), "nil": nil, "zero": {}} {
		z := h.Current()
		if z.Name != zone.Default || z.Chosen || z.Location.String() != "Europe/Moscow" || h.Location() != z.Location {
			t.Errorf("%s holder: %+v, want Moscow's zone, not chosen", name, z)
		}
	}

	// 22:30 UTC on the 17th is already the 18th in Moscow.
	if day := zone.NewHolder().Today(time.Date(2026, 11, 17, 22, 30, 0, 0, time.UTC)); day != "2026-11-18" {
		t.Fatalf("today %s, want Moscow's day", day)
	}
}

func TestAChosenZoneIsHeldAndAnUnknownNameKeepsTheZoneHeld(t *testing.T) {
	t.Parallel()

	h := zone.NewHolder()
	if err := h.Set("Asia/Kamchatka", true); err != nil {
		t.Fatalf("Set: %v", err)
	}

	if err := h.Set("Mars/Olympus", true); err == nil {
		t.Fatal("an unknown zone was held")
	}

	z := h.Current()
	if z.Name != "Asia/Kamchatka" || !z.Chosen {
		t.Fatalf("held %+v, want Kamchatka, chosen", z)
	}

	// 13:00 UTC on the 17th is 01:00 of the 18th in Kamchatka (UTC+12).
	if day := h.Today(time.Date(2026, 11, 17, 13, 0, 0, 0, time.UTC)); day != "2026-11-18" {
		t.Fatalf("today %s, want Kamchatka's day", day)
	}
}

func TestEveryZoneOfferedIsKnownAndMoscowIsAmongThem(t *testing.T) {
	t.Parallel()

	offered := zone.Offered()
	if !slices.Contains(offered, zone.Default) {
		t.Fatalf("the zones offered %v lack Moscow's", offered)
	}

	for _, name := range offered {
		if _, err := time.LoadLocation(name); err != nil {
			t.Errorf("the zone %s offered is unknown: %v", name, err)
		}
	}

	offered[0] = "changed"
	if zone.Offered()[0] == "changed" {
		t.Fatal("a change of the list given changed the list offered")
	}
}

// TestEveryZoneOfTheWorldIsOfferedFromTheWestToTheEast is the maintainer's answer of 2026-12-03: «Часовой пояс» offers every zone of
// the world — the 418 rows of the IANA list zone.tab (tzdata 2026c), one per country and zone — ordered by the distance from Greenwich
// on 1 January 2026, then by name, each once.
func TestEveryZoneOfTheWorldIsOfferedFromTheWestToTheEast(t *testing.T) {
	t.Parallel()

	offered := zone.Offered()
	if len(offered) != 418 {
		t.Fatalf("%d zones offered, want the 418 of zone.tab", len(offered))
	}

	for _, name := range []string{
		"Europe/Kaliningrad", "Europe/Moscow", "Europe/Samara", "Asia/Yekaterinburg", "Asia/Omsk", "Asia/Krasnoyarsk", "Asia/Irkutsk",
		"Asia/Yakutsk", "Asia/Vladivostok", "Asia/Magadan", "Asia/Kamchatka", "Asia/Novosibirsk", "Europe/Minsk", "Asia/Almaty",
		"Asia/Tashkent", "Europe/Berlin", "America/New_York", "Asia/Kolkata", "Pacific/Chatham",
	} {
		if !slices.Contains(offered, name) {
			t.Errorf("%s is not offered", name)
		}
	}

	january := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	offset := func(name string) int {
		loc, err := time.LoadLocation(name)
		if err != nil {
			t.Fatalf("LoadLocation(%s): %v", name, err)
		}

		_, seconds := january.In(loc).Zone()

		return seconds
	}

	for i := 1; i < len(offered); i++ {
		before, after := offered[i-1], offered[i]
		if offset(before) > offset(after) || offset(before) == offset(after) && before >= after {
			t.Errorf("%s (%d s) comes before %s (%d s)", before, offset(before), after, offset(after))
		}
	}

	if first, last := offset(offered[0]), offset(offered[len(offered)-1]); first != -11*3600 || last != 14*3600 {
		t.Errorf("the list runs from %d s to %d s, want from UTC-11 to UTC+14", first, last)
	}
}
