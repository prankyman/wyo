package yandex_test

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

const (
	pathGenerate = "/v2/reports/united-marketplace-services/generate?format=JSON"
	pathInfo     = "/v2/reports/info/"
	wordsTooOld  = "Without subscription, you cannot request data older than 90 days. The dateFrom ('dateFrom') is too far in the past."
)

// settled makes an order of two units of ART-1, delivers it with prices and one fee, and settles its money into the report. The
// fake's clock stands at 2026-10-01 12:00 Moscow time.
func (r *rig) settled() int64 {
	r.t.Helper()

	id := r.newOrder(nil)
	r.control("sales/deliver", map[string]any{
		"order_id": id,
		"prices":   []map[string]any{{"offer_id": "ART-1", "buyer": "1500.50", "cashback": "100", "marketplace": "49.50"}},
		"fees":     []map[string]any{{"type": "FEE", "actual": "150.25"}},
		"delivery": "70",
	}, nil)
	r.control("money/settle", map[string]any{"order_id": id}, nil)

	return id
}

func span(from, to string) map[string]any {
	return map[string]any{"businessId": businessID, "dateFrom": from, "dateTo": to}
}

// generate asks for a report and gives its number.
func (r *rig) generate(from, to string) string {
	r.t.Helper()

	var out struct {
		Result struct {
			ReportID string `json:"reportId"`
			Estimate int64  `json:"estimatedGenerationTime"`
		} `json:"result"`
	}

	r.answer(http.MethodPost, pathGenerate, span(from, to), &out)

	if out.Result.ReportID == "" || out.Result.Estimate <= 0 {
		r.t.Fatalf("a report with a number and the time it takes: %+v", out)
	}

	return out.Result.ReportID
}

type reportState struct {
	Status string `json:"status"`
	Result struct {
		Status    string `json:"status"`
		SubStatus string `json:"subStatus"`
		File      string `json:"file"`
	} `json:"result"`
}

func (r *rig) state(id string) reportState {
	r.t.Helper()

	var out reportState

	r.answer(http.MethodGet, pathInfo+id, nil, &out)

	return out
}

// fetch asks for the file of a link without a key, as the wyo server does, and gives the status and the body.
func (r *rig) fetch(link string) (int, []byte) {
	r.t.Helper()

	u, err := url.Parse(link)
	if err != nil {
		r.t.Fatalf("the link %q: %v", link, err)
	}

	got, err := http.NewRequestWithContext(r.t.Context(), http.MethodGet, r.srv.URL+u.RequestURI(), http.NoBody)
	if err != nil {
		r.t.Fatalf("request: %v", err)
	}

	res, err := r.srv.Client().Do(got)
	if err != nil {
		r.t.Fatalf("fetch: %v", err)
	}

	defer func() { _ = res.Body.Close() }()

	raw, _ := io.ReadAll(res.Body)

	return res.StatusCode, raw
}

// sheets reads a ZIP of JSON files: the rows of each sheet by the sheet's file name.
func sheets(t *testing.T, raw []byte) map[string][]map[string]any {
	t.Helper()

	archive, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatalf("the file is no ZIP: %v", err)
	}

	out := map[string][]map[string]any{}

	for _, f := range archive.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open %s: %v", f.Name, err)
		}

		var rows []map[string]any

		dec := json.NewDecoder(rc)
		dec.UseNumber()

		if err := dec.Decode(&rows); err != nil {
			t.Fatalf("%s holds no array of rows: %v", f.Name, err)
		}

		_ = rc.Close()

		out[strings.TrimSuffix(f.Name, ".json")] = rows
	}

	return out
}

// done polls a report until it is done (the fake says PROCESSING once first) and gives its file.
func (r *rig) done(id string) []byte {
	r.t.Helper()

	st := r.state(id)
	for st.Result.Status == "PROCESSING" {
		st = r.state(id)
	}

	if st.Result.Status != "DONE" || st.Result.File == "" {
		r.t.Fatalf("the report %s: %+v, want DONE with a file", id, st)
	}

	status, body := r.fetch(st.Result.File)
	if status != http.StatusOK {
		r.t.Fatalf("the file answered %d", status)
	}

	return body
}

func TestAReportIsGeneratedThenPolledThenItsFileHoldsTheSettledRowsBySheet(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	id := r.settled()

	report := r.generate("2026-09-01", "2026-10-01")

	if first := r.state(report); first.Result.Status != "PROCESSING" {
		t.Fatalf("the first answer is %+v, want PROCESSING", first)
	}

	file := sheets(t, r.done(report))

	if len(file) != 3 {
		t.Fatalf("the sheets are %v, want placement, delivery and business_subscription", file)
	}

	placement := file["placement"]
	if len(placement) != 1 {
		t.Fatalf("placement holds %v", placement)
	}

	row := placement[0]
	for name, want := range map[string]string{
		"orderId": "1000000001", "shopSku": "ART-1", "count": "2", "price": "825.00", "totalAmount": "150.25",
		"serviceDateTime": "2026-10-01T12:00:00", "serviceName": "Размещение",
	} {
		if got := toText(row[name]); got != want {
			t.Errorf("placement %s = %q, want %q: %v", name, got, want, row)
		}
	}

	if toText(row["orderId"]) != "1000000001" || id != 1000000001 {
		t.Errorf("the order of the row is %v, the order made %d", row["orderId"], id)
	}

	if delivery := file["delivery"]; len(delivery) != 1 || toText(delivery[0]["servicePrice"]) != "70.00" || toText(delivery[0]["shopSku"]) != "ART-1" {
		t.Errorf("delivery holds %v", delivery)
	}

	if sub := file["business_subscription"]; len(sub) != 1 || toText(sub[0]["servicePrice"]) != "990.00" || sub[0]["orderId"] != nil || sub[0]["shopSku"] != nil {
		t.Errorf("the subscription has no order and no product: %v", sub)
	}
}

func toText(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case json.Number:
		return x.String()
	case string:
		return x
	default:
		raw, _ := json.Marshal(v)

		return string(raw)
	}
}

func TestOnlyTheRowsOfTheSpanAreInTheFile(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.settled()

	if got := sheets(t, r.done(r.generate("2026-09-01", "2026-09-30"))); len(got) != 0 {
		t.Fatalf("a span before the day holds %v", got)
	}

	r.clock.Advance(2 * time.Minute)

	if got := sheets(t, r.done(r.generate("2026-10-01", "2026-10-01"))); len(got["placement"]) != 1 {
		t.Fatalf("the day itself holds %v, want its rows", got)
	}
}

func TestACorrectionAddsARowOfTheProductToTheStorageSheet(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	id := r.settled()
	r.control("money/correct", map[string]any{"order_id": id}, nil)

	file := sheets(t, r.done(r.generate("2026-09-01", "2026-10-01")))

	storage := file["paid_storage_after_01-09-26"]
	if len(storage) != 1 || toText(storage[0]["shopSku"]) != "ART-1" || toText(storage[0]["paidStorage"]) != "12.30" || storage[0]["orderId"] != nil ||
		toText(storage[0]["serviceDate"]) != "2026-10-01" {
		t.Fatalf("the storage sheet holds %v", storage)
	}
}

// TestAnAdvertisedOrderAddsABoostRowAndACampaignRow: the control call money/advertise puts a delivered order's advertising into
// the report (Plan 12, section D): a row of the sheet «boost» for the order's first product, and a row of the campaign sheet «shelf»
// with the campaign, part of it paid with bonuses.
func TestAnAdvertisedOrderAddsABoostRowAndACampaignRow(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	id := r.settled()
	r.control("money/advertise", map[string]any{"order_id": id, "campaign_id": 7001, "campaign_name": "Полка осени"}, nil)

	file := sheets(t, r.done(r.generate("2026-09-01", "2026-10-01")))

	boost := file["boost"]
	if len(boost) != 1 || toText(boost[0]["orderId"]) != toText(id) || toText(boost[0]["shopSku"]) != "ART-1" ||
		toText(boost[0]["servicePrice"]) != "30.00" || toText(boost[0]["serviceDate"]) != "2026-10-01" {
		t.Fatalf("the boost sheet holds %v", boost)
	}

	shelf := file["shelf"]
	if len(shelf) != 1 || toText(shelf[0]["campaignId"]) != "7001" || toText(shelf[0]["campaignName"]) != "Полка осени" ||
		toText(shelf[0]["servicePrice"]) != "200.00" || toText(shelf[0]["bonusPaid"]) != "50.00" || shelf[0]["orderId"] != nil ||
		toText(shelf[0]["serviceDate"]) != "2026-10-01" {
		t.Fatalf("the campaign sheet holds %v", shelf)
	}
}

func TestOneReportInTwoMinutesAndASecondOneAfterTheWindowEnds(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	r.generate("2026-09-01", "2026-10-01")

	got := r.post(pathGenerate, span("2026-09-01", "2026-10-01"))
	if got.status != 420 || got.header.Get("X-RateLimit-Resource-Remaining") != "0" || got.header.Get("X-RateLimit-Resource-Until") == "" {
		t.Fatalf("a second report at once answered %d %s %v, want 420 with the three headers", got.status, got.body, got.header)
	}

	r.clock.Advance(2 * time.Minute)
	r.generate("2026-09-01", "2026-10-01")
}

func TestTheStateOfAReportAnswers420AfterAHundredAnswersInAMinute(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	id := r.generate("2026-09-01", "2026-10-01")

	for i := 1; i <= 100; i++ {
		if got := r.call(http.MethodGet, pathInfo+id, nil); got.status != http.StatusOK {
			t.Fatalf("answer %d was %d %s, want 200", i, got.status, got.body)
		}
	}

	refused(t, r.call(http.MethodGet, pathInfo+id, nil), 420, "Resource limit is exceeded")

	r.clock.Advance(time.Minute)

	if got := r.call(http.MethodGet, pathInfo+id, nil); got.status != http.StatusOK {
		t.Fatalf("an answer after the window was %d, want 200", got.status)
	}
}

func TestARequestForAReportThatCannotBeUsedIsRefused(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		path  string
		body  any
		want  int
		words string
	}{
		{name: "another format", path: "/v2/reports/united-marketplace-services/generate?format=CSV", body: span("2026-09-01", "2026-10-01"), want: 400},
		{name: "no format", path: "/v2/reports/united-marketplace-services/generate", body: span("2026-09-01", "2026-10-01"), want: 400},
		{name: "no body", path: pathGenerate, body: nil, want: 400},
		{name: "no cabinet", path: pathGenerate, body: map[string]any{"dateFrom": "2026-09-01", "dateTo": "2026-10-01"}, want: 400},
		{name: "another cabinet", path: pathGenerate, body: map[string]any{"businessId": 7002, "dateFrom": "2026-09-01", "dateTo": "2026-10-01"}, want: 403, words: wordsOtherBiz},
		{name: "no days", path: pathGenerate, body: map[string]any{"businessId": businessID}, want: 400},
		{name: "a day that is none", path: pathGenerate, body: span("2026-09-31", "2026-10-01"), want: 400},
		{name: "an end before the start", path: pathGenerate, body: span("2026-10-01", "2026-09-01"), want: 400},
		{name: "more than three months", path: pathGenerate, body: span("2026-06-30", "2026-10-01"), want: 400, words: "The period is longer than 3 months"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newReadyRig(t)

			got := r.post(tc.path, tc.body)
			if got.status != tc.want {
				t.Fatalf("answered %d %s, want %d", got.status, got.body, tc.want)
			}

			if tc.words != "" {
				refused(t, got, tc.want, tc.words)
			}
		})
	}
}

func TestExactlyThreeMonthsIsAllowed(t *testing.T) {
	t.Parallel()

	newReadyRig(t).generate("2026-07-02", "2026-10-01")
}

func TestACabinetWithoutTheSubscriptionIsRefusedADayOlderThan90DaysInYandexMarketsWords(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	var old struct {
		Earliest string `json:"earliest"`
	}

	r.control("money/old", map[string]any{}, &old)

	if old.Earliest != "2026-07-03" {
		t.Fatalf("the first day it may ask for is %q, want 2026-07-03", old.Earliest)
	}

	refused(t, r.post(pathGenerate, span("2026-07-02", "2026-08-01")), http.StatusBadRequest, wordsTooOld)

	r.clock.Advance(2 * time.Minute)
	r.generate("2026-07-03", "2026-08-01")
}

func TestAReportThatIsNotTheKeysIsNotFoundAndAKeyWithoutTheLevelIsRefused(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	refused(t, r.call(http.MethodGet, pathInfo+"report-99", nil), http.StatusNotFound, "Report not found")

	r.control("setup", map[string]any{"scopes": []string{"INVENTORY_AND_ORDER_PROCESSING"}}, nil)
	refused(t, r.post(pathGenerate, span("2026-09-01", "2026-10-01")), http.StatusForbidden, wordsNoScope)

	r.control("setup", map[string]any{"scopes": []string{"FINANCE_AND_ACCOUNTING"}}, nil)
	r.generate("2026-09-01", "2026-10-01")
}

func TestThePlanSaysHowTheNextReportsEnd(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		outcome string
		status  string
		sub     string
	}{
		{name: "failed", outcome: "failed", status: "FAILED"},
		{name: "no data", outcome: "no_data", status: "FAILED", sub: "NO_DATA"},
		{name: "too large", outcome: "too_large", status: "FAILED", sub: "TOO_LARGE"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newReadyRig(t)
			r.control("money/report", map[string]any{"outcome": tc.outcome, "processing": 2}, nil)

			id := r.generate("2026-09-01", "2026-10-01")

			for range 2 {
				if st := r.state(id); st.Result.Status != "PROCESSING" {
					t.Fatalf("the answer %+v, want PROCESSING twice", st)
				}
			}

			if st := r.state(id); st.Result.Status != tc.status || st.Result.SubStatus != tc.sub || st.Result.File != "" {
				t.Fatalf("the last answer %+v, want %s %s without a file", st, tc.status, tc.sub)
			}
		})
	}
}

func TestEveryAnswerThatSaysDoneCarriesALinkOfItsOwnAndALinkIsSigned(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.settled()

	id := r.generate("2026-09-01", "2026-10-01")
	r.state(id)

	one, two := r.state(id), r.state(id)
	if one.Result.File == "" || one.Result.File == two.Result.File {
		t.Fatalf("the links %q and %q, want two different ones", one.Result.File, two.Result.File)
	}

	if status, _ := r.fetch(strings.Split(one.Result.File, "?")[0]); status != http.StatusForbidden {
		t.Fatalf("a link without its signature answered %d, want 403", status)
	}

	if status, _ := r.fetch(strings.Split(one.Result.File, "?")[0] + "?signature=forged"); status != http.StatusForbidden {
		t.Fatalf("a forged signature answered %d, want 403", status)
	}
}

func TestAFileIsFetchedWithoutAKeyAndTheFakeKeepsAccountOfIt(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.settled()

	id := r.generate("2026-09-01", "2026-10-01")
	r.state(id)

	link := r.state(id).Result.File

	if status, _ := r.fetch(link); status != http.StatusOK {
		t.Fatalf("the file answered %d", status)
	}

	// A fetch that carries a key is told apart from one that does not.
	u, _ := url.Parse(link)
	if got := r.send(http.MethodGet, u.RequestURI(), map[string]string{"Api-Key": r.key}, "").status; got != http.StatusOK {
		t.Fatalf("the file with a key answered %d", got)
	}

	var listed struct {
		Files []struct {
			Path    string `json:"path"`
			WithKey bool   `json:"with_key"`
		} `json:"files"`
	}

	if err := r.ctl.Do(t.Context(), http.MethodGet, "/__control/report-files", nil, &listed); err != nil {
		t.Fatalf("report-files: %v", err)
	}

	if len(listed.Files) != 2 || listed.Files[0].WithKey || !listed.Files[1].WithKey || !strings.HasPrefix(listed.Files[0].Path, "/report-files/report-1-") {
		t.Fatalf("the fetches %+v, want one without a key and one with", listed.Files)
	}

	if got := r.send(http.MethodPost, u.RequestURI(), nil, "").status; got != http.StatusMethodNotAllowed {
		t.Fatalf("a file asked for by POST answered %d, want 405", got)
	}
}

func TestTheLinkCanNameAHostOutsideTheListAndTheFileCanBeBrokenOrWrittenAsText(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.settled()

	r.control("money/report", map[string]any{"foreign_host": "files.example.com"}, nil)

	id := r.generate("2026-09-01", "2026-10-01")
	r.state(id)

	if link := r.state(id).Result.File; !strings.HasPrefix(link, "https://files.example.com/report-files/") {
		t.Fatalf("the link %q, want one on files.example.com", link)
	}

	r.clock.Advance(2 * time.Minute)
	r.control("money/report", map[string]any{"file": "not_a_zip"}, nil)

	if _, err := zip.NewReader(bytes.NewReader(r.done(r.generate("2026-09-01", "2026-10-01"))), 22); err == nil {
		t.Fatal("a file that is no ZIP was made a ZIP")
	}

	r.clock.Advance(2 * time.Minute)
	r.control("money/report", map[string]any{"amounts": "text", "new_column": true, "file": "bad_amount"}, nil)

	file := sheets(t, r.done(r.generate("2026-09-01", "2026-10-01")))

	if got := file["placement"][0]["totalAmount"]; got != "150.25" {
		t.Errorf("the amount as text is %#v, want \"150.25\"", got)
	}

	if file["placement"][0]["newColumn"] == nil || len(file["brand_new_sheet"]) != 1 {
		t.Errorf("the new column and the new sheet are missing: %v", file)
	}

	if bad := file["delivery"][len(file["delivery"])-1]["servicePrice"]; bad != "12,5" {
		t.Errorf("the row with an amount that is no amount: %#v", bad)
	}
}

func TestAnOrderIsSettledOnceAndOnlyWhenDelivered(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	id := r.settled()

	r.controlRefused("money/settle", map[string]any{"order_id": id})
	r.controlRefused("money/settle", map[string]any{"order_id": 999})
	r.controlRefused("money/settle", map[string]any{"order_id": r.newOrder(nil)})
	r.controlRefused("money/correct", map[string]any{"order_id": 999})
	r.controlRefused("money/correct", map[string]any{"order_id": r.newOrder(nil)})
}

func TestALineThatWasPaidAPriceThatDoesNotDivideByItsUnitsCannotBeSettled(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	id := r.newOrder(nil)
	r.control("sales/deliver", map[string]any{"order_id": id, "prices": []map[string]any{{"offer_id": "ART-1", "buyer": "100.01"}}}, nil)

	r.controlRefused("money/settle", map[string]any{"order_id": id})
}

func TestTheControlCallsOfTheReportRefuseWhatTheyCannotUse(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	for _, path := range []string{"money/settle", "money/correct", "money/report", "money/old"} {
		r.controlRefused(path, map[string]any{"no_such_field": 1})
	}

	for name, plan := range map[string]map[string]any{
		"an outcome that is none": {"outcome": "lost"},
		"a file that is none":     {"file": "huge"},
		"amounts that are none":   {"amounts": "words"},
		"a negative number":       {"processing": -1},
		"a host with a path":      {"foreign_host": "files.example.com/x"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			r.forTest(t).controlRefused("money/report", plan)
		})
	}
}

func TestAFileListIsAskedByGetOnly(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	if got := r.send(http.MethodPost, "/__control/report-files", map[string]string{"Authorization": r.key}, ""); got.status != http.StatusMethodNotAllowed {
		t.Fatalf("answered %d, want 405", got.status)
	}
}

func TestALinkTheFileIsNotAtAnswers403(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.control("money/report", map[string]any{"file": "gone"}, nil)

	id := r.generate("2026-09-01", "2026-10-01")
	r.state(id)

	link := r.state(id).Result.File
	if !strings.HasPrefix(link, "https://api.partner.market.yandex.ru/report-files/") {
		t.Fatalf("the link %q, want one on the host of the Partner API", link)
	}

	if status, _ := r.fetch(link); status != http.StatusForbidden {
		t.Fatalf("the file that is not there answered %d, want 403", status)
	}
}
