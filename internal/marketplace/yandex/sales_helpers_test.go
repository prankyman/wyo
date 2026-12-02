package yandex_test

import (
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
)

// since is how far back a reading of the tests starts when the mark is empty.
func since() time.Time { return hourAgo().Add(-23 * time.Hour) }

// deliver makes an order delivered at the fake with the money the spec gives.
func (r *rig) deliver(t *testing.T, key marketplace.Key, order string, spec map[string]any) {
	t.Helper()

	body := map[string]any{"order_id": orderID(t, order)}
	for k, v := range spec {
		body[k] = v
	}

	r.control(t, key, "/__control/sales/deliver", body)
}

// shirts is the spec of a delivery of an order of two shirts: what the buyer paid, the Plus points and the coupons, and one fee.
func shirts() map[string]any {
	return map[string]any{
		"prices": []map[string]any{{"offer_id": "SHIRT", "buyer": "1500.50", "cashback": "100", "marketplace": "49.50"}},
		"fees":   []map[string]any{{"type": "FEE", "actual": "150.25"}},
	}
}

// sold makes an order of two shirts and delivers it with shirts() and more; it gives the order's number.
func (r *rig) sold(t *testing.T, key marketplace.Key, more ...map[string]any) string {
	t.Helper()

	number := r.order(t, key, map[string]any{"items": []map[string]any{item("SHIRT", 2)}})
	spec := shirts()

	for _, m := range more {
		for k, v := range m {
			spec[k] = v
		}
	}

	r.deliver(t, key, number, spec)

	return number
}

// salesOf reads the sales of the account from a mark, demands one last page and gives its records and its mark.
func (r *rig) salesOf(t *testing.T, conn marketplace.Conn, mark string) ([]marketplace.Sale, string) {
	t.Helper()

	page, err := r.adapter.Sales(t.Context(), conn, mark, since())
	if err != nil || !page.Done {
		t.Fatalf("Sales(%q) = %+v, %v; want one last page", mark, page, err)
	}

	return page.Sales, page.Mark
}

// returnOf makes a return of the order at the fake and gives its number.
func (r *rig) returnOf(t *testing.T, key marketplace.Key, order string, spec map[string]any) int64 {
	t.Helper()

	body := map[string]any{"order_id": orderID(t, order), "type": "RETURN", "amount": "750.25"}
	for k, v := range spec {
		body[k] = v
	}

	out := r.control(t, key, "/__control/returns/make", body)

	id, _ := out["return_id"].(float64)
	if id == 0 {
		t.Fatalf("the fake gave no return number: %v", out)
	}

	return int64(id)
}

// moveReturn changes the status of a return at the fake.
func (r *rig) moveReturn(t *testing.T, key marketplace.Key, id int64, spec map[string]any) {
	t.Helper()

	body := map[string]any{"return_id": id}
	for k, v := range spec {
		body[k] = v
	}

	r.control(t, key, "/__control/returns/status", body)
}

// forOrder finds the records of an order.
func forOrder(list []marketplace.Sale, order string) []marketplace.Sale {
	return slices.DeleteFunc(slices.Clone(list), func(s marketplace.Sale) bool { return s.Order != order })
}

func kop(n int64) *int64 { return &n }

// canned is a Яндекс Маркет that answers what a test wrote, in place of the fake: for the answers the fake never gives (a date
// without its offset, an answer that is not JSON). A path is answered by the first entry whose suffix ends it.
type canned struct {
	mu      sync.Mutex
	answers []cannedAnswer
	calls   []string
}

type cannedAnswer struct {
	suffix string
	status int
	body   string
}

func (c *canned) Do(req *http.Request) (*http.Response, error) {
	c.mu.Lock()
	c.calls = append(c.calls, req.Method+" "+req.URL.RequestURI())
	c.mu.Unlock()

	for _, a := range c.answers {
		if strings.HasSuffix(req.URL.Path, a.suffix) {
			h := http.Header{"Content-Type": {"application/json"}}

			return &http.Response{StatusCode: a.status, Header: h, Body: io.NopCloser(strings.NewReader(a.body)), Request: req}, nil
		}
	}

	return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(strings.NewReader(`{"status":"ERROR","errors":[{"code":"NOT_FOUND","message":"no such answer"}]}`)), Request: req}, nil
}

// cannedConn is a connection to a Яндекс Маркет that answers what a test wrote, with one shop, 5001, and the cabinet 7001.
func cannedConn(answers ...cannedAnswer) (marketplace.Conn, *canned) {
	shops := cannedAnswer{suffix: "/v2/campaigns", status: 200, body: `{"campaigns":[{"id":5001,"domain":"a.test","placementType":"FBS","apiAvailability":"AVAILABLE","business":{"id":7001,"name":"Кабинет"}}]}`}
	c := &canned{answers: append([]cannedAnswer{shops}, answers...)}

	return marketplace.Conn{Doer: c, Profile: "7001"}, c
}
