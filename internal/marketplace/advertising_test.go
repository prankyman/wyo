package marketplace_test

import (
	"testing"

	"github.com/prankyman/wyo/internal/marketplace"
)

// TestAWindowCoversADayOnlyForTheRoleAndTheReadingOfOneOfItsSpans: a window gives whole the rows of a day only when one of its
// spans has that role and that reading and holds that day; a span whose first day is after its last gives none.
func TestAWindowCoversADayOnlyForTheRoleAndTheReadingOfOneOfItsSpans(t *testing.T) {
	t.Parallel()

	w := marketplace.AdvertisingWindow{Spans: []marketplace.SpendSpan{
		{DaySpan: marketplace.DaySpan{From: "2026-11-01", To: "2026-11-10"}, Role: marketplace.SpendBilled},
		{DaySpan: marketplace.DaySpan{From: "2026-11-20", To: "2026-11-12"}, Role: marketplace.SpendBilled, Part: "cabinet"},
	}}

	for _, tc := range []struct {
		name, role, part, day string
		want                  bool
	}{
		{"the first day", marketplace.SpendBilled, "", "2026-11-01", true},
		{"the last day", marketplace.SpendBilled, "", "2026-11-10", true},
		{"a day after", marketplace.SpendBilled, "", "2026-11-11", false},
		{"a day before", marketplace.SpendBilled, "", "2026-10-31", false},
		{"another role", marketplace.SpendAttributed, "", "2026-11-05", false},
		{"another reading", marketplace.SpendBilled, "cabinet", "2026-11-05", false},
		{"a span whose first day is after its last", marketplace.SpendBilled, "cabinet", "2026-11-15", false},
	} {
		if got := w.Covers(tc.role, tc.part, tc.day); got != tc.want {
			t.Errorf("%s: Covers(%q, %q, %s) = %v, want %v", tc.name, tc.role, tc.part, tc.day, got, tc.want)
		}
	}
}
