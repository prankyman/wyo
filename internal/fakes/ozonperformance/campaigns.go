package ozonperformance

import (
	"encoding/csv"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
)

// campaigns answers the list of campaigns (OPA 6): «page», counted from one («Пагинация начинается с единицы»), and «pageSize»; the
// answer holds only «list», no total (the fake's pages never exceed what setup allows). A page past the last is empty.
func (c *call) campaigns() {
	q := c.r.URL.Query()

	page, size := 1, c.st.campaignPage

	if text := q.Get("page"); text != "" {
		n, err := strconv.Atoi(text)
		if err != nil || n < 1 {
			writeError(c.w, http.StatusBadRequest, "page counts from one")

			return
		}

		page = n
	}

	if text := q.Get("pageSize"); text != "" {
		n, err := strconv.Atoi(text)
		if err != nil || n < 1 {
			writeError(c.w, http.StatusBadRequest, "pageSize is a number of one or more")

			return
		}

		size = min(n, size)
	}

	wanted := idsOf(q["campaignIds"])
	list := []map[string]string{}

	for _, camp := range c.st.campaigns {
		if len(wanted) > 0 && !contains(wanted, camp.id) {
			continue
		}

		list = append(list, map[string]string{
			"id": camp.id, "title": camp.title, "state": camp.state, "advObjectType": camp.objectType, "paymentType": camp.paymentType,
		})
	}

	from := min((page-1)*size, len(list))
	to := min(from+size, len(list))

	c.json(http.StatusOK, map[string]any{"list": list[from:to]})
}

// expense answers the spend of campaigns per day (OPA 4.1) as a CSV with the six columns the description file lists, in its order:
// the campaign's number, the day, its name, the spend, the spend from the subscriber account and the spend by bonuses; the cabinet's
// words for the columns are not documented (OPA gap 6), so the fake's own words are the ones of the file's sentence. Several
// campaigns in one request are as many exports, at most ten, and a span holds at most 62 days (OPA 3). With no campaign named, every
// campaign is asked for, and no dates mean the last 7 days (OPA 4.1). It counts as an export (OPA gap 6: not documented either way).
func (c *call) expense() {
	q := c.r.URL.Query()

	to, from := q.Get("dateTo"), q.Get("dateFrom")
	if to == "" && from == "" {
		to = c.st.today()
		from = c.st.now().In(msk).AddDate(0, 0, -6).Format(time.DateOnly)
	}

	days, err := daysOf(from, to)
	if err != nil {
		writeError(c.w, http.StatusBadRequest, err.Error())

		return
	}

	wanted := idsOf(q["campaignIds"])
	if len(wanted) > maxExportCampaigns {
		writeError(c.w, http.StatusBadRequest, "an export holds at most "+strconv.Itoa(maxExportCampaigns)+" campaigns")

		return
	}

	if !c.startExport() {
		return
	}

	rows := [][]string{{"ID кампании", "Дата", "Название", "Расход, ₽", "Расход с абонентского счёта, ₽", "Расход бонусов, ₽"}}

	for _, e := range sorted(c.st.expenses) {
		camp := c.st.campaignOf(e.campaign)
		if camp == nil || (len(wanted) > 0 && !contains(wanted, e.campaign)) || !contains(days, e.day) {
			continue
		}

		rows = append(rows, []string{e.campaign, e.day, camp.title, rubles(e.kopecks), rubles(e.subscriber), rubles(e.bonus)})
	}

	writeCSV(c.w, rows)
}

// productsSKU answers the spend of the products of pay-per-click campaigns per day (OPA 4.3): «dateFrom» is «не раньше предыдущего
// дня», so a request whose dateFrom is earlier than yesterday is refused, 400 (the fake's choice of the status, not Ozon's: OPA gap
// 7 does not say what happens). It does not count as an export («Не расходует лимиты Performance API», OPA 4.3).
func (c *call) productsSKU() {
	var in struct {
		CampaignIDs []string `json:"campaignIds"`
		DateFrom    string   `json:"dateFrom"`
		DateTo      string   `json:"dateTo"`
	}

	if !c.body(&in) {
		return
	}

	if in.DateFrom < c.st.yesterday() {
		writeError(c.w, http.StatusBadRequest, "dateFrom must not be earlier than the previous day")

		return
	}

	days, err := daysOf(in.DateFrom, in.DateTo)
	if err != nil {
		writeError(c.w, http.StatusBadRequest, err.Error())

		return
	}

	rows := []map[string]any{}

	for _, k := range c.st.clicks {
		if (len(in.CampaignIDs) > 0 && !contains(in.CampaignIDs, k.campaign)) || !contains(days, k.day) {
			continue
		}

		rows = append(rows, map[string]any{
			"campaignId": k.campaign, "date": k.day, "sku": k.sku, "expense": rubles(k.kopecks), "views": strconv.FormatInt(k.views, 10),
			"clicks": strconv.FormatInt(k.clicks, 10), "toCart": strconv.FormatInt(k.toCart, 10), "orders": strconv.FormatInt(k.orders, 10),
			"sales": rubles(k.sales),
		})
	}

	c.json(http.StatusOK, map[string]any{"rows": rows})
}

// sorted is the spend rows in the order of campaign and day, so that the file is the same every time it is asked for.
func sorted(rows []expenseRow) []expenseRow {
	out := append([]expenseRow(nil), rows...)

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].campaign != out[j].campaign {
			return out[i].campaign < out[j].campaign
		}

		return out[i].day < out[j].day
	})

	return out
}

// startExport counts an export and refuses it, with 429 and the wait, when another export of the client is going.
func (c *call) startExport() bool {
	if c.st.startExport() {
		return true
	}

	tooManyRequests(c.w, time.Second)

	return false
}

// idsOf reads the identifiers a request names, one value or a list separated by commas.
func idsOf(values []string) []string {
	var ids []string

	for _, v := range values {
		for id := range strings.SplitSeq(v, ",") {
			if id = strings.TrimSpace(id); id != "" {
				ids = append(ids, id)
			}
		}
	}

	return ids
}

func contains(list []string, item string) bool {
	for _, x := range list {
		if x == item {
			return true
		}
	}

	return false
}

// rubles writes kopecks as roubles with two decimal places («Расход в рублях»), without a floating-point step.
func rubles(kopecks int64) string { return fakekit.Decimal(kopecks) }

// writeCSV answers rows as a CSV report: «text/csv; charset=UTF-8» (OPA 5), cells separated by semicolons, the way the
// description file's sample header of the report is (its cells are separated by «;»).
func writeCSV(w http.ResponseWriter, rows [][]string) {
	w.Header().Set("Content-Type", "text/csv; charset=UTF-8")
	w.WriteHeader(http.StatusOK)

	_, _ = io.WriteString(w, csvText(rows)) // the status line is sent; a failed write has nobody left to tell
}

// csvText writes rows as the text of a CSV report.
func csvText(rows [][]string) string {
	var text strings.Builder

	out := csv.NewWriter(&text)
	out.Comma = ';'

	_ = out.WriteAll(rows) // a builder never fails

	return text.String()
}
