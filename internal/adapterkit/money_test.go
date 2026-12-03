package adapterkit_test

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/prankyman/wyo/internal/adapterkit"
)

func TestKopecksReadsAnAmountOfRoublesWithoutAFloatingPointStep(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		text string
		want int64
		bad  bool
	}{
		{name: "whole roubles", text: "1234", want: 123400},
		{name: "one decimal place", text: "1234.5", want: 123450},
		{name: "two decimal places", text: "1234.56", want: 123456},
		{name: "a negative amount", text: "-12.3", want: -1230},
		{name: "a plus sign", text: "+7.01", want: 701},
		{name: "zeros past the second place", text: "99.9900", want: 9999},
		{name: "a large amount kept exactly", text: "12345678901.23", want: 1234567890123},
		{name: "a float32 would lose it", text: "16777217.01", want: 1677721701},
		{name: "spaces around it", text: " 5.5 ", want: 550},
		{name: "a third decimal place", text: "1.005", bad: true},
		{name: "an exponent", text: "1e3", bad: true},
		{name: "a comma", text: "1,5", bad: true},
		{name: "nothing", text: "", bad: true},
		{name: "a point alone", text: ".", bad: true},
		{name: "letters", text: "12р", bad: true},
		{name: "too large", text: "99999999999999999999", bad: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := adapterkit.Kopecks(tc.text)
			if tc.bad != (err != nil) || got != tc.want {
				t.Fatalf("Kopecks(%q) = %d, %v; want %d, refused %v", tc.text, got, err, tc.want, tc.bad)
			}
		})
	}
}

func TestMoneyReadsAnOptionalAmountOfAnAnswerAsKopecksOrNothing(t *testing.T) {
	t.Parallel()

	var answer struct {
		Number json.Number  `json:"number"`
		Text   json.Number  `json:"text"`
		Bad    json.Number  `json:"bad"`
		Absent *json.Number `json:"absent"`
	}

	if err := json.Unmarshal([]byte(`{"number": 1499.9, "text": "250.50", "bad": 0.001}`), &answer); err != nil {
		t.Fatal(err)
	}

	got := []*int64{adapterkit.Money(&answer.Number), adapterkit.Money(&answer.Text), adapterkit.Money(&answer.Bad), adapterkit.Money(answer.Absent)}
	if got[0] == nil || *got[0] != 149990 || got[1] == nil || *got[1] != 25050 || got[2] != nil || got[3] != nil {
		t.Fatalf("Money gave %v", got)
	}
}

func FuzzKopecks(f *testing.F) {
	for _, seed := range []string{"0", "1.5", "-3.25", "1e3", "1.005", "", "12345678901.23"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, text string) {
		got, err := adapterkit.Kopecks(text)
		if err != nil {
			return
		}

		// An amount read is written back by whole roubles and two places, and that text reads as the same amount.
		sign, abs := "", got
		if got < 0 {
			sign, abs = "-", -got
		}

		again, err := adapterkit.Kopecks(sign + strconv.FormatInt(abs/100, 10) + "." + leftPad(abs%100))
		if err != nil || again != got {
			t.Fatalf("Kopecks(%q) = %d, read back as %d, %v", text, got, again, err)
		}
	})
}

func leftPad(n int64) string {
	text := strconv.FormatInt(n, 10)

	return strings.Repeat("0", 2-len(text)) + text
}

func TestCountReadsAWholeNumberAndGivesNilForAnythingElse(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		text string
		want int64
		none bool
	}{
		{text: "0", want: 0},
		{text: "12", want: 12},
		{text: " 7 ", want: 7},
		{text: "12.0", want: 12},
		{text: "12.000", want: 12},
		{text: "9223372036854775807", want: 9223372036854775807},
		{text: "", none: true},
		{text: "12.5", none: true},
		{text: "-3", none: true},
		{text: "1e3", none: true},
		{text: "1,5", none: true},
		{text: "twelve", none: true},
		{text: "9223372036854775808", none: true},
	} {
		got := adapterkit.Count(tc.text)

		switch {
		case tc.none && got != nil:
			t.Errorf("Count(%q) = %d, want nil", tc.text, *got)
		case !tc.none && (got == nil || *got != tc.want):
			t.Errorf("Count(%q) = %v, want %d", tc.text, got, tc.want)
		}
	}
}
