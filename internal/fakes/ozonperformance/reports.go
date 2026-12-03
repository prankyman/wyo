package ozonperformance

import (
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"time"
)

// The two reports of pay-per-order spend per order (OPA 4.6): the one of the products the owner chose, and the one of all products.
// An order's spend is in the one or the other, or in both: the spend a test makes says which (orderRow.report).
const (
	reportSelected = "selected"
	reportAll      = "all"
	reportBoth     = "both"
)

// The columns of the two reports as OPA 4.6 lists them: «период отчёта; дату; ID заказа; номер заказа; SKU; SKU продвигаемого товара;
// артикул; наименование; источник заказа; количество; стоимость, ₽; ставку, %; ставку, ₽; расход, ₽» for the chosen products, and
// «период отчёта; дату; идентификатор заказа; номер заказа; SKU; SKU продвигаемого товара; артикул; название товара; количество;
// стоимость, ₽; стоимость продажи, ₽; ставку, %; ставку, ₽; расход, ₽» for all. The capitals and the exact words are the fake's
// choice, not Ozon's (the files' own header is not in the description).
var (
	selectedHeader = []string{
		"Период отчёта", "Дата", "ID заказа", "Номер заказа", "SKU", "SKU продвигаемого товара", "Артикул", "Наименование",
		"Источник заказа", "Количество", "Стоимость, ₽", "Ставка, %", "Ставка, ₽", "Расход, ₽",
	}
	allHeader = []string{
		"Период отчёта", "Дата", "Идентификатор заказа", "Номер заказа", "SKU", "SKU продвигаемого товара", "Артикул", "Название товара",
		"Количество", "Стоимость, ₽", "Стоимость продажи, ₽", "Ставка, %", "Ставка, ₽", "Расход, ₽",
	}
)

// generateSelected answers POST /api/client/statistic/orders/generate (OPA 4.6): the body holds «from» and «to» as RFC 3339.
func (c *call) generateSelected() {
	var in struct {
		From time.Time `json:"from"`
		To   time.Time `json:"to"`
	}

	if !c.body(&in) {
		return
	}

	c.generate(in.From, in.To, reportSelected, selectedHeader, map[string]any{"vendor": false})
}

// generateAll answers GET /api/client/statistics/all_sku_promo/orders/generate (OPA 4.6): the query holds «timeBounds.from» and
// «timeBounds.to» as RFC 3339. Its answer has no «vendor» (OPA 5).
func (c *call) generateAll() {
	q := c.r.URL.Query()

	from, errFrom := time.Parse(time.RFC3339, q.Get("timeBounds.from"))
	to, errTo := time.Parse(time.RFC3339, q.Get("timeBounds.to"))

	if errFrom != nil || errTo != nil {
		writeError(c.w, http.StatusBadRequest, "timeBounds.from and timeBounds.to are moments in RFC 3339")

		return
	}

	c.generate(from, to, reportAll, allHeader, nil)
}

// generate makes a report of the days the two moments fall on in Moscow time: an export, at most 62 days, one at a time. The report
// is made at once; what the client sees of it is its state, which moves a step at every look. The report ends in ERROR when a test
// said so (control /report-error).
func (c *call) generate(from, to time.Time, kind string, header []string, extra map[string]any) {
	days, err := daysOf(from.In(msk).Format(time.DateOnly), to.In(msk).Format(time.DateOnly))
	if err != nil {
		writeError(c.w, http.StatusBadRequest, err.Error())

		return
	}

	if !c.startExport() {
		return
	}

	st := c.st
	st.reportsMade++

	r := &report{uuid: fmt.Sprintf("00000000-0000-4000-8000-%012d", st.reportsMade), failure: st.failure, looks: st.looks}
	period := days[0] + " - " + days[len(days)-1]

	rows := [][]string{header}

	for _, o := range sortedOrders(st.orders) {
		if (o.report != kind && o.report != reportBoth) || !contains(days, o.day) {
			continue
		}

		rows = append(rows, orderCells(kind, period, o))
	}

	r.csv = csvText(rows)
	st.reports[r.uuid] = r

	answer := map[string]any{"UUID": r.uuid}
	for k, v := range extra {
		answer[k] = v
	}

	c.json(http.StatusOK, answer)
}

// orderCells is the cells of an order's row, in the columns of its report: only the ones the wyo server reads have a value of
// their own.
func orderCells(kind, period string, o orderRow) []string {
	order := o.order

	if kind == reportAll {
		return []string{period, o.day, "id-" + order, order, o.sku, o.sku, o.article, "Товар " + o.article, "1", "1000.00", "1000.00", "5", "50.00", fakeSpend(o)}
	}

	return []string{period, o.day, "id-" + order, order, o.sku, o.sku, o.article, "Товар " + o.article, "Поиск", "1", "1000.00", "5", "50.00", fakeSpend(o)}
}

func fakeSpend(o orderRow) string { return rubles(o.kopecks) }

func sortedOrders(rows []orderRow) []orderRow {
	out := append([]orderRow(nil), rows...)

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].day != out[j].day {
			return out[i].day < out[j].day
		}

		return out[i].order < out[j].order
	})

	return out
}

// status answers GET /api/client/statistics/{UUID} (OPA 5): the first look of a report that takes more than one says NOT_STARTED, the
// ones after it IN_PROGRESS, and the last one OK, with «link» («Относительная ссылка на отчёт», present on success), or ERROR, with
// «error» («Краткое описание возникшей ошибки», present on error). A look after the last says the same. A UUID the client never got
// is 404 (the fake's choice, not Ozon's).
func (c *call) status() {
	r, found := c.st.reports[c.uuid]
	if !found {
		writeError(c.w, http.StatusNotFound, "report not found")

		return
	}

	if !r.finished() {
		r.looked++
	}

	now := c.st.now().UTC().Format(time.RFC3339)
	answer := map[string]any{"UUID": r.uuid, "createdAt": now, "updatedAt": now, "kind": "STATS"}

	switch {
	case !r.finished() && r.looked == 1:
		answer["state"] = stateNotStarted
	case !r.finished():
		answer["state"] = stateInProgress
	case r.failure != "":
		answer["state"], answer["error"] = stateError, r.failure
	default:
		answer["state"] = stateOK
		answer["link"] = pathDownload + "?UUID=" + url.QueryEscape(r.uuid)
	}

	c.json(http.StatusOK, answer)
}

// download answers GET /api/client/statistics/report?UUID=… (OPA 5): the report's CSV, «text/csv». A UUID the client never got is
// 404 («Некорректный UUID», OPA 5), and a report that is not done is 400 (the fake's choice, not Ozon's).
func (c *call) download() {
	r, found := c.st.reports[c.r.URL.Query().Get("UUID")]

	switch {
	case !found:
		writeError(c.w, http.StatusNotFound, "report not found")
	case !r.finished() || r.failure != "":
		writeError(c.w, http.StatusBadRequest, "the report is not ready")
	default:
		c.w.Header().Set("Content-Type", "text/csv; charset=UTF-8")
		c.w.Header().Set("Content-Length", strconv.Itoa(len(r.csv)))
		c.w.WriteHeader(http.StatusOK)
		_, _ = c.w.Write([]byte(r.csv))
	}
}
