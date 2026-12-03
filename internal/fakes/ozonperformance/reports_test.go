package ozonperformance_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

const (
	selectedPath = "/api/client/statistic/orders/generate"
	allPath      = "/api/client/statistics/all_sku_promo/orders/generate"
)

// generateSelected asks for the report of the chosen products over the days, as RFC 3339 moments in Moscow time.
func generateSelected(r *rig, token, from, to string) answer {
	r.t.Helper()

	return r.send(http.MethodPost, selectedPath, token, `{"from":"`+from+`T00:00:00+03:00","to":"`+to+`T23:59:59+03:00"}`)
}

func generateAll(r *rig, token, from, to string) answer {
	r.t.Helper()

	query := url.Values{"timeBounds.from": {from + "T00:00:00+03:00"}, "timeBounds.to": {to + "T23:59:59+03:00"}}

	return r.send(http.MethodGet, allPath+"?"+query.Encode(), token, "")
}

func uuidOf(t *testing.T, got answer) string {
	t.Helper()

	var out struct {
		UUID   string `json:"UUID"`
		Vendor *bool  `json:"vendor"`
	}

	if got.status != http.StatusOK || json.Unmarshal([]byte(got.body), &out) != nil || out.UUID == "" {
		t.Fatalf("a report was asked for and %d %s came back", got.status, got.body)
	}

	return out.UUID
}

// look looks at a report and returns its state, with the answer's other fields.
func look(t *testing.T, r *rig, token, uuid string) map[string]any {
	t.Helper()

	got := r.send(http.MethodGet, "/api/client/statistics/"+uuid, token, "")
	if got.status != http.StatusOK {
		t.Fatalf("a look at %s: %d %s", uuid, got.status, got.body)
	}

	var out map[string]any
	if err := json.Unmarshal([]byte(got.body), &out); err != nil {
		t.Fatalf("a look at %s: %v in %s", uuid, err, got.body)
	}

	return out
}

func TestAReportGoesFromNotStartedThroughInProgressToDoneAndItsFileCanBeDownloaded(t *testing.T) {
	t.Parallel()

	r := ready(t, nil)
	token := r.token()

	r.control("order-spend", map[string]any{"day": yesterday, "order": "O-1", "sku": "7007", "article": "SHIRT", "kopecks": 1250, "report": "selected"}, nil)
	r.control("order-spend", map[string]any{"day": "2026-09-20", "order": "O-0", "sku": "7007", "kopecks": 100, "report": "selected"}, nil)
	r.control("order-spend", map[string]any{"day": yesterday, "order": "O-2", "sku": "7008", "kopecks": 3000, "report": "all"}, nil)
	r.control("order-spend", map[string]any{"day": yesterday, "order": "O-3", "sku": "7009", "kopecks": 700, "report": "both"}, nil)

	uuid := uuidOf(t, generateSelected(r, token, "2026-09-28", yesterday))

	var states []string

	for range 4 {
		looked := look(t, r, token, uuid)
		states = append(states, looked["state"].(string)) //nolint:forcetypeassert,errcheck // the fake always gives a state
	}

	if strings.Join(states, " ") != "NOT_STARTED IN_PROGRESS OK OK" {
		t.Fatalf("the states are %v, want NOT_STARTED, IN_PROGRESS, then OK for good", states)
	}

	done := look(t, r, token, uuid)
	if link, _ := done["link"].(string); link != "/api/client/statistics/report?UUID="+uuid {
		t.Fatalf("the link of a report that is done is %q", link)
	}

	file := r.send(http.MethodGet, "/api/client/statistics/report?UUID="+uuid, token, "")
	if file.status != http.StatusOK || !strings.HasPrefix(file.header.Get("Content-Type"), "text/csv") {
		t.Fatalf("the download answered %d as %q", file.status, file.header.Get("Content-Type"))
	}

	lines := strings.Split(strings.TrimSpace(file.body), "\n")
	if len(lines) != 3 || !strings.HasPrefix(lines[0], "Период отчёта;Дата;ID заказа;Номер заказа;SKU;SKU продвигаемого товара;Артикул;") ||
		!strings.HasSuffix(lines[0], ";Расход, ₽") {
		t.Fatalf("the file holds %d lines, the first %q: want the header and the 2 orders of the chosen products inside the days", len(lines), lines[0])
	}

	if !strings.Contains(lines[1], ";"+yesterday+";id-O-1;O-1;7007;7007;SHIRT;") || !strings.HasSuffix(lines[1], ";12.50") ||
		!strings.Contains(lines[2], ";O-3;") || !strings.HasSuffix(lines[2], ";7.00") {
		t.Fatalf("the rows are %q and %q", lines[1], lines[2])
	}

	all := uuidOf(t, generateAll(r, token, "2026-09-28", yesterday))
	for range 3 {
		look(t, r, token, all)
	}

	file = r.send(http.MethodGet, "/api/client/statistics/report?UUID="+all, token, "")

	lines = strings.Split(strings.TrimSpace(file.body), "\n")
	if len(lines) != 3 || !strings.HasPrefix(lines[0], "Период отчёта;Дата;Идентификатор заказа;Номер заказа;") || !strings.Contains(lines[1], ";O-2;") ||
		!strings.HasSuffix(lines[1], ";30.00") || !strings.Contains(lines[2], ";O-3;") {
		t.Fatalf("the file of all products is %q, want its header and the orders O-2 and O-3", lines)
	}
}

func TestTheReportsTakeAsManyLooksAsTheSetupSaysAndAReportThatFailsSaysWhy(t *testing.T) {
	t.Parallel()

	r := ready(t, map[string]any{"report_looks": 1})
	token := r.token()

	uuid := uuidOf(t, generateSelected(r, token, yesterday, yesterday))
	if state := look(t, r, token, uuid)["state"]; state != "OK" {
		t.Fatalf("with one look a report is done at the first: %v", state)
	}

	r.control("report-error", map[string]any{"text": "internal error while counting"}, nil)

	failed := uuidOf(t, generateAll(r, token, yesterday, yesterday))
	looked := look(t, r, token, failed)

	if looked["state"] != "ERROR" || looked["error"] != "internal error while counting" || looked["link"] != nil {
		t.Fatalf("the failed report says %v, want ERROR with the words and no link", looked)
	}

	if got := r.send(http.MethodGet, "/api/client/statistics/report?UUID="+failed, token, ""); got.status != http.StatusBadRequest {
		t.Fatalf("the download of a failed report: %d %s, want 400", got.status, got.body)
	}

	r.control("report-error", map[string]any{"text": ""}, nil)

	if state := look(t, r, token, uuidOf(t, generateSelected(r, token, yesterday, yesterday)))["state"]; state != "OK" {
		t.Fatalf("after the error was cleared a report is done: %v", state)
	}
}

func TestAReportIsAnExportAndOnlyOneRunsAtATimeASecondOneStartedTooSoonIsCountedAndRefused(t *testing.T) {
	t.Parallel()

	r := ready(t, nil)
	token := r.token()

	first := uuidOf(t, generateSelected(r, token, yesterday, yesterday))

	too := generateAll(r, token, yesterday, yesterday)
	if too.status != http.StatusTooManyRequests || too.header.Get("Retry-After") == "" {
		t.Fatalf("an export started while another was going: %d %s, want 429 with the wait", too.status, too.body)
	}

	if got := r.send(http.MethodGet, "/api/client/statistics/expense", token, ""); got.status != http.StatusTooManyRequests {
		t.Fatalf("an expense asked for while a report was going: %d, want 429: it is counted as an export too", got.status)
	}

	for range 3 {
		look(t, r, token, first)
	}

	if got := generateAll(r, token, yesterday, yesterday); got.status != http.StatusOK {
		t.Fatalf("an export started after the first was done: %d %s, want 200", got.status, got.body)
	}

	var out struct{ Started, Overlaps int }

	r.control("exports", nil, &out)

	if out.Started != 4 || out.Overlaps != 2 {
		t.Fatalf("the cabinet counted %+v, want 4 exports started and 2 of them overlapping", out)
	}
}

func TestAReportAnswersAMomentInUTCAsTheMoscowDayItFallsOnAndRefusesWhatItCannotGive(t *testing.T) {
	t.Parallel()

	r := ready(t, nil)
	token := r.token()

	// 21:30 UTC on the 29th is 00:30 on the 30th in Moscow.
	r.control("order-spend", map[string]any{"day": yesterday, "order": "O-9", "sku": "1", "kopecks": 100, "report": "selected"}, nil)

	got := r.send(http.MethodPost, selectedPath, token, `{"from":"2026-09-29T21:30:00Z","to":"2026-09-30T20:59:59Z"}`)
	file := r.send(http.MethodGet, "/api/client/statistics/report?UUID="+uuidOf(t, got), token, "")

	if file.status != http.StatusBadRequest {
		t.Fatalf("the report was downloaded before it was looked at: %d, want 400", file.status)
	}

	cases := map[string]answer{
		"a span of 63 days":               generateSelected(r, token, "2026-07-29", yesterday),
		"moments that are not moments":    r.send(http.MethodPost, selectedPath, token, `{"from":"yesterday"}`),
		"a body that is not JSON":         r.send(http.MethodPost, selectedPath, token, `from=1`),
		"the other generator, no moments": r.send(http.MethodGet, allPath, token, ""),
	}

	for name, got := range cases {
		if got.status != http.StatusBadRequest {
			t.Errorf("%s: %d %s, want 400", name, got.status, got.body)
		}
	}

	for name, path := range map[string]string{"a UUID nobody got": "/api/client/statistics/nope", "a download of one": "/api/client/statistics/report?UUID=nope"} {
		if got := r.send(http.MethodGet, path, token, ""); got.status != http.StatusNotFound {
			t.Errorf("%s: %d %s, want 404", name, got.status, got.body)
		}
	}
}
