package adapterkit

// This test is in the package itself because the guard it proves cannot be reached through a ZIP file: Go's ZIP reader stops a
// part at the size its header declares, so only a reader that gives more than it was told can show the guard works.

import (
	"errors"
	"io"
	"strings"
	"testing"
)

func TestLimitedFailsWhenAPartGivesMoreThanItMayOrThanTheWholeMay(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		text string
		part int64
		all  int64
		over bool
	}{
		{name: "exactly the part's limit", text: "12345", part: 5, all: 100},
		{name: "one byte over the part's limit", text: "123456", part: 5, all: 100, over: true},
		{name: "exactly what the whole may still unpack", text: "12345", part: 100, all: 5},
		{name: "one byte over what the whole may still unpack", text: "123456", part: 100, all: 5, over: true},
		{name: "nothing is left", text: "1", part: 0, all: 0, over: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			all := tc.all
			read, err := io.ReadAll(&limited{r: strings.NewReader(tc.text), part: tc.part, all: &all})

			if tc.over != errors.Is(err, errUnpacked) || !tc.over && (err != nil || string(read) != tc.text) {
				t.Fatalf("read %q, %v; over the limit: %v", read, err, tc.over)
			}
		})
	}

	t.Run("a reader that is read again after its refusal refuses again", func(t *testing.T) {
		t.Parallel()

		all := int64(1)
		r := &limited{r: strings.NewReader("abc"), part: 1, all: &all}

		_, _ = io.ReadAll(r)

		if _, err := r.Read(make([]byte, 4)); !errors.Is(err, errUnpacked) {
			t.Fatalf("read again gave %v", err)
		}
	})
}
