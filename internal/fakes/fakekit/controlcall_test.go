package fakekit_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
	"github.com/prankyman/wyo/internal/testkit/httpkit"
)

type addition struct {
	By int `json:"by"`
}

func TestAControlCallChangesTheStateOfTheKeyAndAnswersOkOrWhatTheChangeGives(t *testing.T) {
	t.Parallel()

	r := newRig(t)

	adds := fakekit.ControlCall(r.kit, func(c *counter, in addition) (any, error) {
		if in.By < 0 {
			return nil, errors.New("a counter only goes up")
		}

		c.n += in.By

		if in.By == 0 {
			return nil, nil //nolint:nilnil // no answer: the call answers {"status":"ok"}
		}

		return map[string]int{"now": c.n}, nil
	})

	cases := []struct {
		name   string
		method string
		body   string
		status int
		want   string
	}{
		{name: "a change that gives an answer", method: http.MethodPost, body: `{"by":2}`, status: http.StatusOK, want: `{"now":2}`},
		{name: "a change that gives none", method: http.MethodPost, body: `{"by":0}`, status: http.StatusOK, want: `{"status":"ok"}`},
		{name: "a change that cannot be done", method: http.MethodPost, body: `{"by":-1}`, status: http.StatusBadRequest, want: "a counter only goes up"},
		{name: "a field the call does not have", method: http.MethodPost, body: `{"bye":1}`, status: http.StatusBadRequest, want: "bye"},
		{name: "a method that is not POST", method: http.MethodGet, body: ``, status: http.StatusMethodNotAllowed, want: "method not allowed"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// One key's counter is shared by the cases, so they run one after another.
			got := httpkit.Do(t, withKey(adds, "key-1"), tc.method, "/__control/add", tc.body)
			if got.Status != tc.status || !strings.Contains(got.Body, tc.want) {
				t.Fatalf("%s answered %d %s, want %d holding %q", tc.name, got.Status, got.Body, tc.status, tc.want)
			}
		})
	}

	state := 0

	r.kit.Use("key-1", func(c *counter) { state = c.n })

	if state != 2 {
		t.Fatalf("the counter of the key is %d, want the 2 that the one good change gave", state)
	}
}

// withKey sends every request of the handler as the key's.
func withKey(h http.Handler, key string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("Authorization", key)
		h.ServeHTTP(w, r)
	})
}
