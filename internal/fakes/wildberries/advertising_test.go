package wildberries_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/fakes/wildberries"
)

// The three methods of advertising (08-promotion.yaml, host advert-api.wildberries.ru) as a test addresses them.
const (
	pathAdvertCount     = "/advert-api.wildberries.ru/adv/v1/promotion/count"
	pathAdvertUpd       = "/advert-api.wildberries.ru/adv/v1/upd"
	pathAdvertFullstats = "/advert-api.wildberries.ru/api/advert/v4/fullstats"
)

// advertCount is the answer of the campaign list (getV1PromotionCount).
type advertCount struct {
	Adverts []struct {
		Type       int `json:"type"`
		Status     int `json:"status"`
		Count      int `json:"count"`
		AdvertList []struct {
			AdvertID   int    `json:"advertId"`
			ChangeTime string `json:"changeTime"`
		} `json:"advert_list"`
	} `json:"adverts"`
	All int `json:"all"`
}

// advertCharge is a row of the list of what was billed (getV1Upd); updTime is nil when Wildberries writes null.
type advertCharge struct {
	UpdNum       int     `json:"updNum"`
	UpdTime      *string `json:"updTime"`
	UpdSum       int     `json:"updSum"`
	AdvertID     int     `json:"advertId"`
	CampName     string  `json:"campName"`
	AdvertType   int     `json:"advertType"`
	PaymentType  string  `json:"paymentType"`
	AdvertStatus int     `json:"advertStatus"`
}

// advertStat is a row of the flat statistics (V4FullStatsRow); the sum is kept as the text Wildberries wrote it.
type advertStat struct {
	AdvertID       int         `json:"advertId"`
	NmID           int         `json:"nmId"`
	Date           string      `json:"date"`
	Placement      string      `json:"placement"`
	ConversionType string      `json:"conversionType"`
	Currency       string      `json:"currency"`
	Views          int         `json:"views"`
	Sum            json.Number `json:"sum"`
	Orders         int         `json:"orders"`
}

// spaced makes the clock move half a minute after every call: more than the twenty seconds the statistics wait between two calls, so no
// budget runs out; the test of the budgets themselves leaves the clock where it is.
func (r *rig) spaced() *rig {
	*r.pace = 30 * time.Second

	return r
}

func (r *rig) campaign(spec map[string]any) int {
	r.t.Helper()

	var out struct {
		AdvertID int `json:"advert_id"`
	}

	r.control(http.MethodPost, "/__control/advertising/campaigns", spec, &out)

	return out.AdvertID
}

func (r *rig) advertCharged(spec map[string]any) {
	r.t.Helper()

	r.control(http.MethodPost, "/__control/advertising/charges", spec, nil)
}

func (r *rig) advertStatRow(spec map[string]any) {
	r.t.Helper()

	r.control(http.MethodPost, "/__control/advertising/stats", spec, nil)
}

func (r *rig) advertCount() advertCount {
	r.t.Helper()

	var out advertCount

	r.rawJSON(http.MethodGet, pathAdvertCount, "", http.StatusOK, &out)

	return out
}

func (r *rig) advertUpd(from, to string) (int, []advertCharge, string) {
	r.t.Helper()

	status, _, text := r.raw(http.MethodGet, pathAdvertUpd+"?from="+from+"&to="+to, "")
	if status != http.StatusOK {
		return status, nil, text
	}

	var rows []advertCharge
	if err := json.Unmarshal([]byte(text), &rows); err != nil {
		r.t.Fatalf("decode %q: %v", text, err)
	}

	return status, rows, text
}

func (r *rig) advertFullstats(ids []int, from, to string) (int, []advertStat, string) {
	r.t.Helper()

	list := make([]string, len(ids))
	for i, id := range ids {
		list[i] = fmt.Sprint(id)
	}

	query := url.Values{"advertIds": {strings.Join(list, ",")}, "beginDate": {from}, "endDate": {to}}

	status, _, text := r.raw(http.MethodGet, pathAdvertFullstats+"?"+query.Encode(), "")
	if status != http.StatusOK {
		return status, nil, text
	}

	var out struct {
		Rows []advertStat `json:"rows"`
	}

	if err := json.Unmarshal([]byte(text), &out); err != nil {
		r.t.Fatalf("decode %q: %v", text, err)
	}

	return status, out.Rows, text
}

func TestTheCampaignListGroupsTheCampaignsByTypeAndStatusEachWithItsChangeTime(t *testing.T) {
	t.Parallel()

	r := newRig(t).spaced()

	empty := r.advertCount()
	if len(empty.Adverts) != 0 || empty.All != 0 {
		t.Fatalf("a seller with no campaign: %+v", empty)
	}

	if status, _, body := r.raw(http.MethodGet, pathAdvertCount, ""); status != http.StatusOK || !strings.Contains(body, `"adverts":null`) {
		t.Fatalf("a seller with no campaign: %d %s; want «adverts» null as the file allows", status, body)
	}

	changed := "2026-09-30T10:15:00+03:00"
	first := r.campaign(map[string]any{"name": "лук", "status": 9, "change_time": changed})
	second := r.campaign(map[string]any{"name": "чеснок", "status": 9})
	paused := r.campaign(map[string]any{"name": "перец", "status": 11, "advert_type": 8})

	got := r.advertCount()
	if got.All != 3 || len(got.Adverts) != 2 {
		t.Fatalf("the list %+v; want three campaigns in two groups", got)
	}

	// Groups come in the order of their type, then their status: type 8 paused, then type 9 active.
	if g := got.Adverts[0]; g.Type != 8 || g.Status != 11 || g.Count != 1 || len(g.AdvertList) != 1 || g.AdvertList[0].AdvertID != paused {
		t.Fatalf("the first group %+v", g)
	}

	if g := got.Adverts[1]; g.Type != 9 || g.Status != 9 || g.Count != 2 || len(g.AdvertList) != 2 ||
		g.AdvertList[0].AdvertID != first || g.AdvertList[1].AdvertID != second || g.AdvertList[0].ChangeTime != changed {
		t.Fatalf("the second group %+v", g)
	}
}

func TestTheListOfChargesHoldsTheRowsOfTheDaysAskedAsWildberriesWritesThem(t *testing.T) {
	t.Parallel()

	r := newRig(t).spaced()
	id := r.campaign(map[string]any{"name": "золотая луковица", "advert_type": 8, "status": 11})

	r.advertCharged(map[string]any{"advert_id": id, "day": "2026-09-05", "sum": 107, "payment_type": "Баланс"})
	r.advertCharged(map[string]any{"advert_id": id, "day": "2026-09-06", "sum": 12, "payment_type": "Бонусы"})
	r.advertCharged(map[string]any{"advert_id": id, "day": "2026-09-06", "sum": 5, "no_time": true})
	r.advertCharged(map[string]any{"advert_id": id, "day": "2026-09-07", "sum": 1})

	status, rows, text := r.advertUpd("2026-09-05", "2026-09-06")
	if status != http.StatusOK || len(rows) != 3 {
		t.Fatalf("the days 5 and 6: %d %s", status, text)
	}

	first := rows[0]
	if first.UpdTime == nil || *first.UpdTime != "2026-09-05T12:00:00+03:00" || first.UpdSum != 107 || first.AdvertID != id ||
		first.CampName != "золотая луковица" || first.AdvertType != 8 || first.PaymentType != "Баланс" || first.AdvertStatus != 11 {
		t.Fatalf("the first row %+v; want a charge at noon Moscow time, its campaign's name, type and status", first)
	}

	if rows[1].PaymentType != "Бонусы" || rows[1].UpdSum != 12 || rows[2].UpdTime != nil || rows[2].UpdSum != 5 {
		t.Fatalf("the other rows %+v %+v; want the bonus row and a row whose time is null", rows[1], rows[2])
	}

	if !strings.Contains(text, `"updTime":null`) || strings.Contains(text, "2026-09-07") {
		t.Fatalf("the text %s; want a written null and no row of the 7th", text)
	}

	numbers := []int{rows[0].UpdNum, rows[1].UpdNum, rows[2].UpdNum}
	if slices.Contains(numbers, 0) || numbers[0] == numbers[1] || numbers[1] == numbers[2] {
		t.Fatalf("the documents' numbers %v; each charge has a number of its own", numbers)
	}
}

func TestAWindowOfTheChargesIsRefusedAsTextWhenItIsNoWindow(t *testing.T) {
	t.Parallel()

	r := newRig(t).spaced()

	for name, window := range map[string][2]string{
		"to before from":                      {"2026-09-06", "2026-09-05"},
		"one day only (the minimum is a day)": {"2026-09-05", "2026-09-05"},
		"over 31 days":                        {"2026-08-01", "2026-09-01"},
		"not a day":                           {"yesterday", "2026-09-05"},
	} {
		status, _, text := r.advertUpd(window[0], window[1])
		if status != http.StatusBadRequest || text == "" || strings.HasPrefix(text, "{") {
			t.Errorf("%s: %d %q; want a 400 with a plain text", name, status, text)
		}
	}

	if status, _, text := r.advertUpd("2026-08-05", "2026-09-04"); status != http.StatusOK {
		t.Fatalf("31 days (both ends included): %d %s", status, text)
	}
}

func TestTheStatisticsGiveRowsPerProductAndDayOnlyForTheCampaignsWhoseStatusAllowsThem(t *testing.T) {
	t.Parallel()

	r := newRig(t).spaced()
	active := r.campaign(map[string]any{"name": "лук", "status": 9})
	finished := r.campaign(map[string]any{"name": "чеснок", "status": 7})
	ready := r.campaign(map[string]any{"name": "перец", "status": 4})

	r.advertStatRow(map[string]any{"advert_id": active, "nm_id": 555, "day": "2026-09-05", "sum": 16510, "views": 260})
	r.advertStatRow(map[string]any{"advert_id": active, "nm_id": 555, "day": "2026-09-05", "placement": "recommendation", "sum": 5})
	r.advertStatRow(map[string]any{"advert_id": active, "nm_id": 556, "day": "2026-09-05", "conversion_type": "multicard"})
	r.advertStatRow(map[string]any{"advert_id": active, "nm_id": 557, "day": "2026-09-05", "conversion_type": "associated"})
	r.advertStatRow(map[string]any{"advert_id": active, "nm_id": 555, "day": "2026-09-08", "sum": 100})
	r.advertStatRow(map[string]any{"advert_id": finished, "nm_id": 555, "day": "2026-09-06", "sum": 200})
	r.advertStatRow(map[string]any{"advert_id": ready, "nm_id": 555, "day": "2026-09-06", "sum": 300})

	status, rows, text := r.advertFullstats([]int{active, finished, ready}, "2026-09-05", "2026-09-07")
	if status != http.StatusOK || len(rows) != 5 {
		t.Fatalf("%d %s; want the five rows of the days asked of the two campaigns whose status allows them (7, 9 and 11)", status, text)
	}

	first := rows[0]
	if first.AdvertID != active || first.NmID != 555 || first.Date != "2026-09-05" || first.Placement != "recommendation" ||
		first.ConversionType != "direct" || first.Currency != "RUB" || first.Sum != "0.05" {
		t.Fatalf("the first row %+v; want rows ordered by campaign, day, product, placement and type", first)
	}

	// The sum is a number with its kopecks, never a rounded one.
	if !strings.Contains(text, `"sum":165.1`) || !strings.Contains(text, `"views":260`) {
		t.Fatalf("the text %s; want the sum 165.1 as Wildberries writes an amount of roubles", text)
	}

	for _, row := range rows {
		if row.ConversionType != "direct" && row.Sum != "0" {
			t.Errorf("the row %+v: only a direct row carries spend", row)
		}

		if row.AdvertID == ready {
			t.Errorf("the row %+v belongs to a campaign that is not in status 7, 9 or 11", row)
		}
	}
}

func TestAWindowOfTheStatisticsIsRefusedAsAnErrorOfTheBatchWhenItIsNoWindow(t *testing.T) {
	t.Parallel()

	r := newRig(t).spaced()
	id := r.campaign(map[string]any{"name": "лук"})

	many := make([]int, 51)
	for i := range many {
		many[i] = id + i
	}

	cases := map[string]struct {
		ids      []int
		from, to string
	}{
		"no campaign":          {ids: nil, from: "2026-09-05", to: "2026-09-06"},
		"51 campaigns":         {ids: many, from: "2026-09-05", to: "2026-09-06"},
		"to before from":       {ids: []int{id}, from: "2026-09-06", to: "2026-09-05"},
		"over 31 days":         {ids: []int{id}, from: "2026-08-01", to: "2026-09-01"},
		"a begin date no date": {ids: []int{id}, from: "2026-13-45", to: "2026-09-05"},
	}

	for name, tc := range cases {
		status, _, text := r.advertFullstats(tc.ids, tc.from, tc.to)

		var body struct {
			Status int    `json:"status"`
			Title  string `json:"title"`
			Detail string `json:"detail"`
		}

		if err := json.Unmarshal([]byte(text), &body); status != http.StatusBadRequest || err != nil || body.Status != http.StatusBadRequest || body.Detail == "" {
			t.Errorf("%s: %d %q; want a 400 in the shape of StandardizedBatchError", name, status, text)
		}
	}

	status, _, text := r.raw(http.MethodGet, pathAdvertFullstats+"?advertIds=abc&beginDate=2026-09-05&endDate=2026-09-06", "")
	if status != http.StatusBadRequest || !strings.Contains(text, "advertIds") {
		t.Fatalf("an id that is no number: %d %s", status, text)
	}

	if status, _, text := r.advertFullstats([]int{id}, "2026-09-05", "2026-09-05"); status != http.StatusOK {
		t.Fatalf("one day is a window of the statistics: %d %s", status, text)
	}
}

func TestACampaignThatRunsOnADayIsBilledInPartWithBonusesAndTiedToOneProductInPart(t *testing.T) {
	t.Parallel()

	r := newRig(t).spaced()

	var made struct {
		AdvertID int `json:"advert_id"`
		NmID     int `json:"nm_id"`
	}

	r.control(http.MethodPost, "/__control/advertising/run", map[string]any{"day": "2026-09-05", "name": "лук", "nm_id": 555}, &made)

	if made.NmID != 555 || made.AdvertID == 0 {
		t.Fatalf("the campaign made %+v", made)
	}

	_, charges, _ := r.advertUpd("2026-09-05", "2026-09-06")

	var billed, bonus int

	for _, row := range charges {
		billed += row.UpdSum

		if row.PaymentType == "Бонусы" {
			bonus += row.UpdSum
		}

		if row.AdvertID != made.AdvertID || row.CampName != "лук" {
			t.Errorf("the row %+v is not the campaign's", row)
		}
	}

	_, stats, _ := r.advertFullstats([]int{made.AdvertID}, "2026-09-05", "2026-09-05")

	var direct, other int

	for _, row := range stats {
		if row.ConversionType == "direct" {
			direct++

			if row.NmID != 555 {
				t.Errorf("a direct row of another product: %+v", row)
			}
		} else {
			other++

			if row.Sum != "0" {
				t.Errorf("a %s row with spend: %+v", row.ConversionType, row)
			}
		}
	}

	if billed != 400 || bonus != 100 || direct < 1 || other != 2 {
		t.Fatalf("billed %d roubles (of which %d bonuses), %d direct rows, %d other rows; want 400, 100, at least 1 and 2", billed, bonus, direct, other)
	}

	a, b := made.AdvertID, 0
	r.control(http.MethodPost, "/__control/advertising/run", map[string]any{"day": "2026-09-05"}, &made)

	if b = made.AdvertID; a == b || made.NmID == 0 {
		t.Fatalf("a second campaign %+v after %d; want a campaign of its own and a product it chose", made, a)
	}
}

func TestTheDaysBeforeTheOneTheMarketplaceNamesAreRefusedInBothListsAndTheDaysFromItAreServed(t *testing.T) {
	t.Parallel()

	r := newRig(t).spaced()
	id := r.campaign(map[string]any{"name": "лук"})
	r.advertCharged(map[string]any{"advert_id": id, "day": "2026-09-10", "sum": 10})
	r.control(http.MethodPost, "/__control/advertising/refuse-before", map[string]any{"day": "2026-09-05"}, nil)

	status, _, text := r.advertUpd("2026-08-05", "2026-09-04")
	if status != http.StatusBadRequest || strings.TrimSpace(text) == "" {
		t.Fatalf("a window of the charges before the day: %d %q", status, text)
	}

	status, _, text = r.advertFullstats([]int{id}, "2026-09-04", "2026-09-06")
	if status != http.StatusBadRequest || !strings.Contains(text, `"detail"`) {
		t.Fatalf("a window of the statistics that begins before the day: %d %q", status, text)
	}

	if status, rows, text := r.advertUpd("2026-09-05", "2026-09-11"); status != http.StatusOK || len(rows) != 1 {
		t.Fatalf("a window from the day on: %d %s", status, text)
	}

	if status, _, text := r.advertFullstats([]int{id}, "2026-09-05", "2026-09-06"); status != http.StatusOK {
		t.Fatalf("a window of the statistics from the day on: %d %s", status, text)
	}
}

func TestTheControlCallsOfAdvertisingRefuseWhatIsNotACampaignACharge(t *testing.T) {
	t.Parallel()

	r := newRig(t).spaced()
	id := r.campaign(map[string]any{"name": "лук"})

	cases := map[string]struct {
		path string
		body map[string]any
		want int
	}{
		"a campaign in a status Wildberries does not have":  {"/__control/advertising/campaigns", map[string]any{"status": 5}, http.StatusBadRequest},
		"a campaign whose number is taken":                  {"/__control/advertising/campaigns", map[string]any{"advert_id": id}, http.StatusConflict},
		"a campaign with a change time that is no time":     {"/__control/advertising/campaigns", map[string]any{"change_time": "soon"}, http.StatusBadRequest},
		"a charge of a campaign nobody made":                {"/__control/advertising/charges", map[string]any{"advert_id": 1, "day": "2026-09-05", "sum": 1}, http.StatusNotFound},
		"a charge on no day":                                {"/__control/advertising/charges", map[string]any{"advert_id": id, "day": "5 September", "sum": 1}, http.StatusBadRequest},
		"a charge paid from nowhere":                        {"/__control/advertising/charges", map[string]any{"advert_id": id, "day": "2026-09-05", "sum": 1, "payment_type": "Карта"}, http.StatusBadRequest},
		"a statistics row of a campaign nobody made":        {"/__control/advertising/stats", map[string]any{"advert_id": 1, "nm_id": 5, "day": "2026-09-05"}, http.StatusNotFound},
		"a statistics row of a kind Wildberries lacks":      {"/__control/advertising/stats", map[string]any{"advert_id": id, "nm_id": 5, "day": "2026-09-05", "conversion_type": "other"}, http.StatusBadRequest},
		"a statistics row on a placement Wildberries lacks": {"/__control/advertising/stats", map[string]any{"advert_id": id, "nm_id": 5, "day": "2026-09-05", "placement": "map"}, http.StatusBadRequest},
		"a statistics row on no day":                        {"/__control/advertising/stats", map[string]any{"advert_id": id, "nm_id": 5, "day": "x"}, http.StatusBadRequest},
		"a run on no day":                                   {"/__control/advertising/run", map[string]any{"day": "x"}, http.StatusBadRequest},
		"a refusal from no day":                             {"/__control/advertising/refuse-before", map[string]any{"day": "x"}, http.StatusBadRequest},
	}

	for name, tc := range cases {
		status, _, text := r.raw(http.MethodPost, tc.path, mustJSON(t, tc.body))
		if status != tc.want {
			t.Errorf("%s: %d %s, want %d", name, status, text, tc.want)
		}
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()

	raw, err := jsonMarshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	return string(raw)
}

func TestTheMethodsOfAdvertisingKeepTheirBudgetsAndStayOffTheBudgetsOfTheOthers(t *testing.T) {
	t.Parallel()

	r := newRig(t)

	// «1 сек | 5 запросов | 200 мс | 5 запросов»: five at once, then 429 with the headers.
	for i := 1; i <= 5; i++ {
		if status, left := r.remaining(http.MethodGet, pathAdvertCount, ""); status != http.StatusOK || left != fmt.Sprint(5-i) {
			t.Fatalf("count call %d: %d, remaining %q", i, status, left)
		}
	}

	if status, header, _ := r.raw(http.MethodGet, pathAdvertCount, ""); status != http.StatusTooManyRequests || header.Get("X-Ratelimit-Retry") == "" ||
		header.Get("X-Ratelimit-Limit") != "5" {
		t.Fatalf("the sixth count call answered %d %v", status, header)
	}

	// «1 сек | 1 запрос | 1 сек | 5 запросов»: five at once.
	for i := 1; i <= 5; i++ {
		if status, _, _ := r.advertUpd("2026-09-01", "2026-09-02"); status != http.StatusOK {
			t.Fatalf("upd call %d answered %d", i, status)
		}
	}

	if status, _, _ := r.advertUpd("2026-09-01", "2026-09-02"); status != http.StatusTooManyRequests {
		t.Fatalf("the sixth upd call answered %d", status)
	}

	r.clock.Advance(time.Second)

	if status, _, _ := r.advertUpd("2026-09-01", "2026-09-02"); status != http.StatusOK {
		t.Fatalf("a second later the upd budget gives one call, answered %d", status)
	}

	// «1 мин | 3 запроса | 20 сек | 1 запрос»: one call, then twenty seconds.
	id := r.campaign(map[string]any{"name": "лук"})

	if status, _, _ := r.advertFullstats([]int{id}, "2026-09-01", "2026-09-02"); status != http.StatusOK {
		t.Fatalf("the first statistics call answered %d", status)
	}

	status, header, _ := r.raw(http.MethodGet, pathAdvertFullstats+"?advertIds=1&beginDate=2026-09-01&endDate=2026-09-02", "")
	if status != http.StatusTooManyRequests || header.Get("X-Ratelimit-Retry") != "20" {
		t.Fatalf("the second statistics call answered %d, retry %q; want 429 and 20 seconds", status, header.Get("X-Ratelimit-Retry"))
	}

	r.clock.Advance(20 * time.Second)

	if status, _, _ := r.advertFullstats([]int{id}, "2026-09-01", "2026-09-02"); status != http.StatusOK {
		t.Fatalf("twenty seconds later the statistics answer, got %d", status)
	}

	// The marketplace's own budget is another one.
	if status, left := r.remaining(http.MethodGet, "/api/v3/warehouses", ""); status != http.StatusOK || left != "19" {
		t.Fatalf("the warehouses after all that: %d, remaining %q; want a whole budget of its own", status, left)
	}
}

func TestACallOfAdvertisingMeetsTheDeniedCategoryOfAToken(t *testing.T) {
	t.Parallel()

	r := newRig(t).spaced()
	r.control(http.MethodPost, "/__control/setup", map[string]any{"denied": []string{"promotion"}}, nil)

	for _, path := range []string{
		pathAdvertCount,
		pathAdvertUpd + "?from=2026-09-01&to=2026-09-02",
		pathAdvertFullstats + "?advertIds=1&beginDate=2026-09-01&endDate=2026-09-02",
		"/adv/v1/promotion/count",
	} {
		status, _, text := r.raw(http.MethodGet, path, "")
		if status != http.StatusForbidden || !strings.Contains(text, "scope is not allowed") {
			t.Errorf("%s answered %d %s; want 403 «scope is not allowed for this resource»", path, status, text)
		}
	}

	if status, _, _ := r.raw(http.MethodGet, "/api/v3/warehouses", ""); status != http.StatusOK {
		t.Fatalf("the marketplace is not denied: %d", status)
	}
}

func TestAMadeUpTokenMayHoldTheCategoryPromotion(t *testing.T) {
	t.Parallel()

	if wildberries.CategoryPromotion != 1<<6 {
		t.Fatalf("the category «Продвижение» is bit 6, got %d", wildberries.CategoryPromotion)
	}
}
