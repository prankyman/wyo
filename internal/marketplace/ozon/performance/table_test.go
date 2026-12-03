package performance_test

import (
	"slices"
	"testing"

	"github.com/prankyman/wyo/internal/marketplace/ozon/performance"
)

func TestAFileIsReadWithTheDelimiterThatIsTheMostFrequentInItsFirstLines(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		body  string
		first string
		rows  [][]string
	}{
		{name: "an empty file", body: "", first: "", rows: nil},
		{name: "only empty lines", body: "\n \r\n\n", first: "", rows: nil},
		{name: "semicolons", body: "a;b\n1;2\n", first: "a;b", rows: [][]string{{"a", "b"}, {"1", "2"}}},
		{name: "commas", body: "a,b\n1,2\n", first: "a,b", rows: [][]string{{"a", "b"}, {"1", "2"}}},
		{name: "tabs", body: "a\tb\n1\t2\n", first: "a\tb", rows: [][]string{{"a", "b"}, {"1", "2"}}},
		{name: "a tie is a semicolon", body: "a;b,c\n1;2\n", first: "a;b,c", rows: [][]string{{"a", "b,c"}, {"1", "2"}}},
		{name: "a title with commas before a header with semicolons", body: "Title, of the report, here\na;b;c;d\n1;2;3;4\n", first: "Title, of the report, here", rows: [][]string{{"Title, of the report, here"}, {"a", "b", "c", "d"}, {"1", "2", "3", "4"}}},
		{name: "quoted cells hold the delimiter", body: "a;b\n\"x;y\";2\n", first: "a;b", rows: [][]string{{"a", "b"}, {"x;y", "2"}}},
		{name: "a stray quote is kept", body: "a;b\nx\"y;2\n", first: "a;b", rows: [][]string{{"a", "b"}, {"x\"y", "2"}}},
		{name: "lines of different lengths", body: "a;b;c\n1\n", first: "a;b;c", rows: [][]string{{"a", "b", "c"}, {"1"}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			first, rows, err := performance.ReadTable([]byte(tc.body))
			if err != nil || first != tc.first || !slices.EqualFunc(rows, tc.rows, slices.Equal[[]string]) {
				t.Fatalf("the file is read as %q %q (%v), want %q %q", first, rows, err, tc.first, tc.rows)
			}
		})
	}
}

func FuzzReadTable(f *testing.F) {
	for _, seed := range []string{"", "a;b\n1;2\n", "\xef\xbb\xbfa,b\r\n\r\n1,2", "a\tb\n\"x\ty\"\t2", "\"unterminated;1\n2;3", ";;;\n;;;"} {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, body []byte) {
		// Whatever the file holds, reading it never panics; and a file that is read has a first line that is not blank.
		first, rows, err := performance.ReadTable(body)
		if err == nil && len(rows) > 0 && first == "" {
			t.Fatalf("the rows %q have no first line", rows)
		}
	})
}

func TestADayIsReadFromTheFormsTheCabinetMayWriteAndFromNothingElse(t *testing.T) {
	t.Parallel()

	cases := []struct {
		text string
		day  string
		ok   bool
	}{
		{text: "2026-11-17", day: "2026-11-17", ok: true},
		{text: " 2026-11-17 ", day: "2026-11-17", ok: true},
		{text: "17.11.2026", day: "2026-11-17", ok: true},
		{text: "2026-11-17 23:59:59", day: "2026-11-17", ok: true},
		{text: "2026-11-17T23:59:59", day: "2026-11-17", ok: true},
		{text: "2026-11-17T23:30:00+03:00", day: "2026-11-17", ok: true},
		// A moment is Moscow's day it falls on.
		{text: "2026-11-17T22:30:00Z", day: "2026-11-18", ok: true},
		{text: "", ok: false},
		{text: "Итого", ok: false},
		{text: "2026-13-40", ok: false},
		{text: "17/11/2026", ok: false},
	}

	for _, tc := range cases {
		day, ok := performance.DayOf(tc.text)
		if day != tc.day || ok != tc.ok {
			t.Errorf("the day of %q is %q, %v; want %q, %v", tc.text, day, ok, tc.day, tc.ok)
		}
	}
}
