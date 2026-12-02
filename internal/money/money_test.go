package money_test

import (
	"testing"

	"github.com/prankyman/wyo/internal/money"
)

func ptr(n int64) *int64 { return &n }

func TestADocumentsControlTotalMarksItAndNeverCorrectsIt(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		control *int64
		total   int64
		want    money.Mark
	}{
		{"no control total: nothing to compare", nil, 1000, money.Mark{State: money.NoControl}},
		{"the same kopecks: it agrees", ptr(1000), 1000, money.Mark{State: money.Agrees}},
		{"the wyo server's sum is larger: it differs by the difference", ptr(1000), 1250, money.Mark{State: money.Differs, Difference: 250}},
		{"the wyo server's sum is smaller: a negative difference", ptr(1000), 900, money.Mark{State: money.Differs, Difference: -100}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := money.Compare(tc.control, tc.total); got != tc.want {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestAPeriodsControlTotalIsComparedOnlyWhenEveryDayOfItWasRead(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		from, to  string
		documents int64
		total     int64
		want      money.Mark
	}{
		{"November with its 30 days read", "2026-11-01", "2026-11-30", 30, 500, money.Mark{State: money.Agrees}},
		{"November with 29 days read: not compared yet", "2026-11-01", "2026-11-30", 29, 500, money.Mark{State: money.Partial}},
		{"a period that differs", "2026-12-01", "2026-12-02", 2, 400, money.Mark{State: money.Differs, Difference: -100}},
		{"days that cannot be read as days", "2026-12-xx", "2026-12-02", 2, 500, money.Mark{State: money.Partial}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := money.ComparePeriod(tc.from, tc.to, 500, tc.total, tc.documents); got != tc.want {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
