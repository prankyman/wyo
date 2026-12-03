package ozonperformance_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// campaignPage reads one page of the list of campaigns and returns the numbers on it.
func campaignPage(t *testing.T, r *rig, token string, page, size int) []string {
	t.Helper()

	got := r.send(http.MethodGet, fmt.Sprintf("/api/client/campaign?page=%d&pageSize=%d", page, size), token, "")
	if got.status != http.StatusOK {
		t.Fatalf("page %d: %d %s", page, got.status, got.body)
	}

	var out struct {
		List []struct {
			ID            string `json:"id"`
			Title         string `json:"title"`
			AdvObjectType string `json:"advObjectType"`
		} `json:"list"`
	}

	if err := json.Unmarshal([]byte(got.body), &out); err != nil {
		t.Fatalf("page %d: %v in %s", page, err, got.body)
	}

	ids := []string{}
	for _, c := range out.List {
		ids = append(ids, c.ID+":"+c.AdvObjectType+":"+c.Title)
	}

	return ids
}

func TestTheCampaignsAreListedPageByPageFromPageOneAndAPagePastTheLastIsEmpty(t *testing.T) {
	t.Parallel()

	r := ready(t, map[string]any{"campaign_page": 2})
	token := r.token()

	for _, id := range []string{"11", "12", "13", "14", "15"} {
		r.control("campaigns", map[string]any{"id": id, "title": "Кампания " + id, "adv_object_type": "SKU"}, nil)
	}

	pages := [][]string{
		campaignPage(t, r, token, 1, 100), campaignPage(t, r, token, 2, 100), campaignPage(t, r, token, 3, 100), campaignPage(t, r, token, 4, 100),
	}

	want := [][]string{{"11:SKU:Кампания 11", "12:SKU:Кампания 12"}, {"13:SKU:Кампания 13", "14:SKU:Кампания 14"}, {"15:SKU:Кампания 15"}, {}}
	if fmt.Sprint(pages) != fmt.Sprint(want) {
		t.Fatalf("the pages are %v, want %v: two at most (the setup's), counted from one, and empty past the last", pages, want)
	}

	if got := r.send(http.MethodGet, "/api/client/campaign?page=0", token, ""); got.status != http.StatusBadRequest {
		t.Errorf("page 0: %d, want 400: «Пагинация начинается с единицы»", got.status)
	}

	if got := r.send(http.MethodGet, "/api/client/campaign?pageSize=x", token, ""); got.status != http.StatusBadRequest {
		t.Errorf("pageSize x: %d, want 400", got.status)
	}

	if got := campaignPage(t, r, token, 1, 1); len(got) != 1 {
		t.Errorf("a page of size 1 holds %v", got)
	}

	if got := r.send(http.MethodGet, "/api/client/campaign?campaignIds=13,15", token, ""); !strings.Contains(got.body, `"13"`) ||
		!strings.Contains(got.body, `"15"`) || strings.Contains(got.body, `"11"`) {
		t.Errorf("the list of campaigns 13 and 15 is %s", got.body)
	}
}

func TestTheExpenseIsACSVWithTheSixColumnsForTheCampaignsAndDaysAskedFor(t *testing.T) {
	t.Parallel()

	r := ready(t, nil)
	token := r.token()

	first := r.advertise(yesterday, map[string]any{"kopecks": 12345, "bonus": 345})
	second := r.advertise(yesterday, nil)
	r.advertise("2026-09-28", map[string]any{"campaign": first, "kopecks": 500, "bonus": 0, "clicked": 0})

	got := r.send(http.MethodGet, "/api/client/statistics/expense?campaignIds="+first+"&dateFrom=2026-09-28&dateTo="+yesterday, token, "")
	if got.status != http.StatusOK || !strings.HasPrefix(got.header.Get("Content-Type"), "text/csv") {
		t.Fatalf("the expense answered %d %s as %q", got.status, got.body, got.header.Get("Content-Type"))
	}

	want := "ID кампании;Дата;Название;Расход, ₽;Расход с абонентского счёта, ₽;Расход бонусов, ₽\n" +
		first + ";2026-09-28;Кампания " + first + ";5.00;5.00;0.00\n" +
		first + ";" + yesterday + ";Кампания " + first + ";123.45;120.00;3.45\n"
	if got.body != want {
		t.Fatalf("the expense file is\n%s\nwant\n%s", got.body, want)
	}

	// With no campaign named every campaign is asked for, and with no dates the last 7 days.
	all := r.send(http.MethodGet, "/api/client/statistics/expense", token, "")
	if !strings.Contains(all.body, second+";"+yesterday) || !strings.Contains(all.body, first+";2026-09-28") {
		t.Fatalf("the expense of every campaign of the last 7 days is\n%s", all.body)
	}
}

func TestTheExpenseRefusesMoreThanTenCampaignsMoreThan62DaysAndADayThatIsNotADay(t *testing.T) {
	t.Parallel()

	r := ready(t, nil)
	token := r.token()

	ids := make([]string, 11)
	for i := range ids {
		ids[i] = fmt.Sprint(100 + i)
	}

	cases := map[string]string{
		"eleven campaigns":                  "campaignIds=" + strings.Join(ids, ",") + "&dateFrom=" + yesterday + "&dateTo=" + yesterday,
		"63 days":                           "dateFrom=2026-07-29&dateTo=" + yesterday,
		"a day that is not one":             "dateFrom=tomorrow&dateTo=" + yesterday,
		"a span that ends before it begins": "dateFrom=" + today + "&dateTo=" + yesterday,
		"a last day that is not one":        "dateFrom=" + yesterday + "&dateTo=soon",
	}

	for name, query := range cases {
		if got := r.send(http.MethodGet, "/api/client/statistics/expense?"+query, token, ""); got.status != http.StatusBadRequest {
			t.Errorf("%s: %d %s, want 400", name, got.status, got.body)
		}
	}

	if got := r.send(http.MethodGet, "/api/client/statistics/expense?dateFrom=2026-08-01&dateTo="+yesterday, token, ""); got.status != http.StatusOK {
		t.Errorf("62 days: %d %s, want 200", got.status, got.body)
	}
}

func TestTheSpendOfProductsIsGivenForYesterdayAndRefusedForAnEarlierStart(t *testing.T) {
	t.Parallel()

	r := ready(t, nil)
	token := r.token()

	campaign := r.advertise(yesterday, map[string]any{"clicked": 4550, "sku": "7007"})
	other := r.advertise(yesterday, map[string]any{"clicked": 100})
	r.advertise("2026-09-25", map[string]any{"campaign": campaign})

	body := `{"campaignIds":["` + campaign + `"],"dateFrom":"` + yesterday + `","dateTo":"` + yesterday + `"}`

	got := r.send(http.MethodPost, "/api/client/statistics/products/sku", token, body)
	if got.status != http.StatusOK {
		t.Fatalf("the spend of products: %d %s", got.status, got.body)
	}

	var out struct {
		Rows []map[string]any `json:"rows"`
	}

	if err := json.Unmarshal([]byte(got.body), &out); err != nil || len(out.Rows) != 1 {
		t.Fatalf("the rows are %s (%v), want the one of the campaign asked for", got.body, err)
	}

	row := out.Rows[0]
	if row["campaignId"] != campaign || row["date"] != yesterday || row["sku"] != "7007" || row["expense"] != "45.50" {
		t.Fatalf("the row is %v, want the campaign's, yesterday's, the product 7007 and 45.50 roubles", row)
	}

	if strings.Contains(got.body, other) {
		t.Fatalf("the rows hold the campaign %s that was not asked for: %s", other, got.body)
	}

	cases := map[string]string{
		"a start earlier than yesterday": `{"campaignIds":["` + campaign + `"],"dateFrom":"2026-09-25","dateTo":"` + yesterday + `"}`,
		"an end before the start":        `{"dateFrom":"` + today + `","dateTo":"` + yesterday + `"}`,
		"a body that is not JSON":        `dateFrom=` + yesterday,
	}

	for name, in := range cases {
		if got := r.send(http.MethodPost, "/api/client/statistics/products/sku", token, in); got.status != http.StatusBadRequest {
			t.Errorf("%s: %d %s, want 400", name, got.status, got.body)
		}
	}

	// With no campaign named every campaign is in the answer.
	if got := r.send(http.MethodPost, "/api/client/statistics/products/sku", token,
		`{"dateFrom":"`+yesterday+`","dateTo":"`+today+`"}`); !strings.Contains(got.body, campaign) || !strings.Contains(got.body, other) {
		t.Errorf("with no campaign named, the rows are %s", got.body)
	}
}
