package sync_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/prankyman/wyo/internal/journal"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// bodyKeyAdapter is an adapter whose route carries the account's key in a field of its body (Plan 15, section A.1: Мегамаркет's
// order methods take the token in data.token), and whose other route carries it in a header.
type bodyKeyAdapter struct{ adapter }

func (bodyKeyAdapter) Routes() []marketplace.Route {
	return append(adapter{}.Routes(),
		marketplace.Route{Method: http.MethodPost, Template: "/api/orders/search", Group: "orders", KeyField: "data.token"},
	)
}

func TestAKeyFieldRouteCarriesTheKeyInItsBodyFieldAndInNoHeader(t *testing.T) {
	t.Parallel()

	// A server error first: the repeat carries the key in its body field as well.
	marketplaceSide := &script{statuses: []int{http.StatusInternalServerError}}
	k := synckit.New(t, marketplaceSide)
	target := savedTarget(t, k)
	target.Adapter = bodyKeyAdapter{}

	res, err := send(t, k, target, http.MethodPost, "/api/orders/search", `{"data":{"count":1,"dateFrom":"2026-12-04T00:00:00+03:00"},"meta":{}}`)
	if err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("the search: %+v, %v", res, err)
	}

	if len(marketplaceSide.bodies) != 2 {
		t.Fatalf("%d requests left, want the first and its repeat", len(marketplaceSide.bodies))
	}

	for i, raw := range marketplaceSide.bodies {
		var body struct {
			Data map[string]any `json:"data"`
			Meta map[string]any `json:"meta"`
		}

		if err := json.Unmarshal([]byte(raw), &body); err != nil || body.Data["token"] != secretKey || body.Data["count"] != 1.0 ||
			body.Data["dateFrom"] != "2026-12-04T00:00:00+03:00" || body.Meta == nil {
			t.Fatalf("request %d's body %q: want the adapter's fields and the key in data.token (%v)", i, raw, err)
		}

		if marketplaceSide.auth[i] != "" {
			t.Fatalf("request %d carried the key in a header too: %q", i, marketplaceSide.auth[i])
		}

		for name, values := range marketplaceSide.headers[i] {
			if strings.Contains(strings.Join(values, " "), secretKey) {
				t.Fatalf("request %d carried the key in its header %s", i, name)
			}
		}
	}

	// A route without KeyField still carries the key in its header, and its body is the adapter's own.
	if _, err := send(t, k, target, http.MethodPost, "/api/orders/status", `{"a":1}`); err != nil {
		t.Fatalf("the status: %v", err)
	}

	if marketplaceSide.lastKey() != secretKey || marketplaceSide.bodies[2] != `{"a":1}` {
		t.Fatalf("a header route: Authorization %q, body %q", marketplaceSide.lastKey(), marketplaceSide.bodies[2])
	}

	for _, row := range k.Rows(t) {
		if strings.Contains(row.ErrorText+row.Path+row.ErrorCode, secretKey) {
			t.Fatalf("the key reached a journal row: %+v", row)
		}
	}

	if strings.Contains(k.Logs.String(), secretKey) {
		t.Fatal("the key reached a log")
	}
}

func TestAKeyFieldRouteMakesTheFieldsOnItsPathAndRefusesABodyThatIsNoObject(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name, body string
		want       string // the body that left, or "" when none may leave
	}{
		{name: "no data object yet", body: `{"meta":{}}`, want: `{"data":{"token":"` + secretKey + `"},"meta":{}}`},
		{name: "a token the adapter put is replaced", body: `{"data":{"token":"x"}}`, want: `{"data":{"token":"` + secretKey + `"}}`},
		{name: "a body that is a list", body: `[1]`},
		{name: "a body that is not JSON", body: `token`},
		{name: "a field on the path that is no object", body: `{"data":5}`},
		{name: "no body", body: ``},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			marketplaceSide := &script{}
			k := synckit.New(t, marketplaceSide)
			target := savedTarget(t, k)
			target.Adapter = bodyKeyAdapter{}

			_, err := send(t, k, target, http.MethodPost, "/api/orders/search", tc.body)

			if tc.want == "" {
				if err == nil || len(marketplaceSide.bodies) != 0 || strings.Contains(err.Error(), secretKey) {
					t.Fatalf("error %v, %d requests left; want a refusal before the request leaves, without the key", err, len(marketplaceSide.bodies))
				}

				return
			}

			if err != nil || len(marketplaceSide.bodies) != 1 || marketplaceSide.bodies[0] != tc.want {
				t.Fatalf("the body that left %q, %v; want %s", marketplaceSide.bodies, err, tc.want)
			}

			if rows := k.Rows(t); len(rows) != 1 || rows[0].Outcome != journal.Done {
				t.Fatalf("journal %+v", rows)
			}
		})
	}
}

// An adapter that leaves something out of an answer it read (Plan 15: a shipment of a scheme the connector does not read) has it
// journaled through the connection: one row of the account and the job, done, by the route it came from, its code and the
// marketplace's word; nothing is sent.
func TestWhatTheAdapterLeftOutOfAnAnswerIsJournaledAsANote(t *testing.T) {
	t.Parallel()

	side := &script{}
	k := synckit.New(t, side)
	conn := k.Caller.Conn(savedTarget(t, k))

	conn.Noted(t.Context(), http.MethodPost, "/api/orders/get", "scheme_dropped", "DELIVERY_BY_GOODS")

	rows := k.Rows(t)
	if side.calls() != 0 || len(rows) != 1 {
		t.Fatalf("%d calls, %d rows; want nothing sent and one row", side.calls(), len(rows))
	}

	row := rows[0]
	if row.AccountID != 7 || row.Method != http.MethodPost || row.Path != "/api/orders/get" || row.Outcome != journal.Done ||
		row.ErrorCode != "scheme_dropped" || row.ErrorText != "DELIVERY_BY_GOODS" || row.Job != "orders.new" {
		t.Fatalf("row %+v", row)
	}

	// A connection the caller did not make notes nothing and does not fail.
	marketplace.Conn{}.Noted(t.Context(), http.MethodPost, "/api/orders/get", "scheme_dropped", "DELIVERY_BY_GOODS")
}
