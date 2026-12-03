package performance_test

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/ozon/performance"
)

func TestEveryRouteOfTheCabinetReadsOnlyAndNamesItsHostAndTheSecondKey(t *testing.T) {
	t.Parallel()

	routes := performance.New(performance.Options{}).Routes()

	if len(routes) != 8 {
		t.Fatalf("%d routes, want 8: the token, the campaigns, the expense, the products, the two reports' requests, the file and the state", len(routes))
	}

	for _, r := range routes {
		if r.Write || r.Host != performance.Host || r.Key != marketplace.KeySecond || r.NoKey {
			t.Errorf("the route %s %s is %+v, want a reading of the cabinet's host with the second key", r.Method, r.Template, r)
		}

		if _, ok := performance.Limit(r.Group); !ok {
			t.Errorf("the route %s %s names the group %q that has no limit", r.Method, r.Template, r.Group)
		}

		if r.KeyBody != (r.Template == "/api/client/token") {
			t.Errorf("the route %s %s has KeyBody %v: only the request for a token carries the key", r.Method, r.Template, r.KeyBody)
		}
	}
}

func TestEveryPathOfTheCabinetMatchesItsOwnRouteBeforeTheOneForAReportsNumber(t *testing.T) {
	t.Parallel()

	routes := performance.New(performance.Options{}).Routes()

	cases := []struct{ method, path, want string }{
		{http.MethodPost, "/api/client/token", "/api/client/token"},
		{http.MethodGet, "/api/client/campaign", "/api/client/campaign"},
		{http.MethodGet, "/api/client/statistics/expense", "/api/client/statistics/expense"},
		{http.MethodPost, "/api/client/statistics/products/sku", "/api/client/statistics/products/sku"},
		{http.MethodPost, "/api/client/statistic/orders/generate", "/api/client/statistic/orders/generate"},
		{http.MethodGet, "/api/client/statistics/all_sku_promo/orders/generate", "/api/client/statistics/all_sku_promo/orders/generate"},
		{http.MethodGet, "/api/client/statistics/report", "/api/client/statistics/report"},
		{http.MethodGet, "/api/client/statistics/0000-1111", "/api/client/statistics/{UUID}"},
	}

	for _, tc := range cases {
		u := &url.URL{Scheme: "https", Host: performance.Host, Path: tc.path}

		route, host, ok := marketplace.MatchRoute(routes, tc.method, u)
		if !ok || route.Template != tc.want || host != performance.Host {
			t.Errorf("%s %s matches %+v (host %q, found %v), want %s", tc.method, tc.path, route, host, ok, tc.want)
		}
	}

	// A method that writes is no route of the cabinet: a DELETE or a PUT of any path matches nothing.
	for _, method := range []string{http.MethodPut, http.MethodDelete, http.MethodPatch} {
		u := &url.URL{Scheme: "https", Host: performance.Host, Path: "/api/client/campaign"}

		if route, _, ok := marketplace.MatchRoute(routes, method, u); ok {
			t.Errorf("%s of the campaigns matches %+v", method, route)
		}
	}
}

func TestTheLimitsAreGlobalAndKeepEveryDayUnderOzonsCaps(t *testing.T) {
	t.Parallel()

	const day = 24 * time.Hour

	requests, ok := performance.Limit("ozon-performance")
	exports, found := performance.Limit("ozon-performance-export")

	if !ok || !found || !requests.Global || !exports.Global {
		t.Fatalf("the groups are %+v %+v, want both known and global: whose the caps are is not documented", requests, exports)
	}

	if n := int(day / requests.Interval); n >= 100_000 {
		t.Errorf("%d requests a day at the pace of the requests' group, want under 100 000", n)
	}

	if n := int(day / exports.Interval); n >= 2_000 {
		t.Errorf("%d exports a day at the pace of the exports' group, want under 2 000", n)
	}

	if _, known := performance.Limit("other"); known {
		t.Error("a group the cabinet does not have is known")
	}
}

func TestOzonsWordsAreReadOutOfAnErrorAnswerOrTheAnswerItselfCut(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		`{"error":"  token expired "}`: "token expired",
		`{"error":""}`:                 "",
		`{}`:                           "",
		"  <html>Bad gateway</html> ":  "<html>Bad gateway</html>",
		"":                             "",
	}

	for body, want := range cases {
		if got := performance.ErrorWords([]byte(body)); got != want {
			t.Errorf("the words of %q are %q, want %q", body, got, want)
		}
	}

	if got := performance.ErrorWords([]byte(strings.Repeat("я", 1000))); len([]rune(got)) != 300 {
		t.Errorf("a long answer is cut to %d characters, want 300", len([]rune(got)))
	}
}

func TestTheDescriptionOfTheCabinetsReadingsIsTheOneTheTwoWindowsAreMadeFrom(t *testing.T) {
	t.Parallel()

	got := performance.Advertising()

	if got.WindowDays != 62 || got.History != 365*24*time.Hour || got.RecentDays != 7 || got.DailyAfter != 10*time.Hour || !got.InMoneyDocument ||
		!slices.Equal(got.Second.Fields, performance.KeyFields()) {
		t.Fatalf("the description is %+v", got)
	}

	fields := performance.KeyFields()
	if len(fields) != 2 || fields[0].Name != "client_id" || fields[0].Secret || fields[1].Name != "client_secret" || !fields[1].Secret {
		t.Fatalf("the key's fields are %+v, want the client's number shown and its secret hidden", fields)
	}
}
