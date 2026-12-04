package fakekit_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
)

// mustEqual stops the test when the two values differ.
func mustEqual[T comparable](t *testing.T, want, got T) {
	t.Helper()

	if want != got {
		t.Fatalf("want %v, got %v", want, got)
	}
}

func TestWithoutHostTakesTheHostOffTheFrontOfThePathAndLeavesEveryOtherPathAlone(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		in   string
		want string
	}{
		{name: "the host and a path", in: "/api.test/v1/roles", want: "/v1/roles"},
		{name: "a path without the host", in: "/v1/roles", want: "/v1/roles"},
		{name: "the host alone, with no slash after it", in: "/api.test", want: "/api.test"},
		{name: "the host and a slash", in: "/api.test/", want: "/"},
		{name: "another host", in: "/api.other/v1/roles", want: "/api.other/v1/roles"},
		{name: "the host not at the front", in: "/v1/api.test/roles", want: "/v1/api.test/roles"},
		{name: "a name that only starts like the host", in: "/api.test2/v1", want: "/api.test2/v1"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var got string

			handler := fakekit.WithoutHost("api.test", http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				got = r.URL.Path
			}))

			handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, tc.in, nil))

			mustEqual(t, tc.want, got)
		})
	}
}

func TestWithoutHostClearsTheEncodedPathKeepsTheQueryAndDoesNotChangeTheCallersRequest(t *testing.T) {
	t.Parallel()

	var seen *http.Request

	handler := fakekit.WithoutHost("api.test", http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { seen = r }))

	original := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api.test/v1/a%2Fb?x=1", nil)
	original.URL.RawPath = "/api.test/v1/a%2Fb"

	handler.ServeHTTP(httptest.NewRecorder(), original)

	mustEqual(t, "/v1/a/b", seen.URL.Path)
	mustEqual(t, 0, len(seen.URL.RawPath))
	mustEqual(t, "1", seen.URL.Query().Get("x"))
	mustEqual(t, http.MethodPost, seen.Method)
	mustEqual(t, "/api.test/v1/a/b", original.URL.Path)
	mustEqual(t, "/api.test/v1/a%2Fb", original.URL.RawPath)
}
