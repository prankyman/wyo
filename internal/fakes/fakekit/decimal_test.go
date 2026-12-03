package fakekit_test

import (
	"testing"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
)

func TestKopecksAreWrittenAsRoublesWithTwoPlacesAndReadBackExactly(t *testing.T) {
	t.Parallel()

	cases := []struct {
		kopecks int64
		want    string
	}{
		{kopecks: 0, want: "0.00"},
		{kopecks: 5, want: "0.05"},
		{kopecks: 100, want: "1.00"},
		{kopecks: 123456, want: "1234.56"},
		{kopecks: -1250, want: "-12.50"},
	}

	for _, tc := range cases {
		got := fakekit.Decimal(tc.kopecks)
		if got != tc.want {
			t.Errorf("Decimal(%d) = %q, want %q", tc.kopecks, got, tc.want)
		}

		if back, err := adapterkit.Kopecks(got); err != nil || back != tc.kopecks {
			t.Errorf("Kopecks(%q) = %d, %v, want %d", got, back, err, tc.kopecks)
		}
	}
}
