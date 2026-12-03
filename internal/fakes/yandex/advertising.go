package yandex

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"
)

// The three statistics reports of the advertising (Plan 13, section I; api/yandex/paths/v2_reports_shows-boost_generate.yaml,
// v2_reports_boost-consolidated_generate.yaml and v2_reports_shelf-statistics_generate.yaml; research
// .agents/research/yandex-market-sales-and-money-check-2026-12-02.md, cited as YSM, E1, E3 and E4): «Отчет по бусту показов»
// (generateShowsBoostReport), «Отчет по бусту продаж» (generateBoostConsolidatedReport) and the statistics of the shelves
// (generateShelfsStatisticsReport). They are made, looked at and fetched exactly as the services report is (money.go): the same
// report numbers, the same states, the same signed links, the same format JSON, the same age of data. Each method has the levels
// its description file lists and the limit «1 запрос в 2 минуты» of a business without the subscription «Медиум» (counted by the
// fake per method, as the files write it).
//
// The sheets and their columns are those of YSM E1, E3 and E4, written in the names of the JSON files (camel case). The shows' report
// has two sheets, one row for each campaign and day and one for each product over the period asked; the sales' report one row for
// each product over the period; the shelves' report one row for each campaign and day. The fake adds the columns of money (the
// expected and the real cost) that the wyo server never reads as money.
const (
	pathShowsBoost = "/v2/reports/shows-boost/generate"
	pathBoostSales = "/v2/reports/boost-consolidated/generate"
	pathShelves    = "/v2/reports/shelf-statistics/generate"
)

// The statistics reports, by the word a control call and a report use.
const (
	reportShowsBoost = "shows_boost"
	reportBoostSales = "boost_sales"
	reportShelves    = "shelves"
)

// The sheets of the statistics reports (YSM E1, E3, E4).
const (
	sheetShowsCampaigns = "business_shows_boost_consolidated_campaigns"
	sheetShowsOffers    = "business_shows_boost_consolidated_offers"
	sheetBoostOffers    = "business_boost_consolidated"
	sheetShelves        = "shelfs_statistics_summary"
)

// scopesStatistics are the levels the three description files list: all-methods, all-methods:read-only, promotion,
// promotion:read-only and finance-and-accounting.
var scopesStatistics = []string{"ALL_METHODS", "ALL_METHODS_READ_ONLY", "PROMOTION", "PROMOTION_READ_ONLY", "FINANCE_AND_ACCOUNTING"}

func statisticsTable() map[string]route {
	return map[string]route{
		pathShowsBoost: {
			name: "generateShowsBoostReport", method: http.MethodPost, scopes: scopesStatistics, limit: limitReportGenerate,
			handle: func(c *call) { c.makeReport(reportShowsBoost, true) },
		},
		pathBoostSales: {
			name: "generateBoostConsolidatedReport", method: http.MethodPost, scopes: scopesStatistics, limit: limitReportGenerate,
			handle: func(c *call) { c.makeReport(reportBoostSales, false) },
		},
		pathShelves: {
			name: "generateShelfsStatisticsReport", method: http.MethodPost, scopes: scopesStatistics, limit: limitReportGenerate,
			handle: func(c *call) { c.makeReport(reportShelves, true) },
		},
	}
}

// statRow is one row the statistics reports are made of: the report it is in, the sheet, the day it is dated by (empty for a
// product's row, which is over the period asked), its key (the campaign or the product) and its numbers; a number left nil is not
// written in the row.
type statRow struct {
	report, sheet, day, key, name string
	shows, clicks, toCart, orders *int64
	orderSum                      *int64
}

// statsState is what a key keeps of the statistics reports.
type statsState struct {
	rows []statRow
	// dropped are the names of the columns the sheets lack from now on (camel case, as the file writes them).
	dropped []string
}

// adStatsRequest is a row a test puts into a statistics report: the report (shows_boost, boost_sales or shelves), the day, the
// campaign (with its name) of a campaign's row or the product of a product's row, and the numbers; kopecks for the sum of the orders.
type adStatsRequest struct {
	Report   string `json:"report"`
	Day      string `json:"day"`
	Campaign string `json:"campaign"`
	Name     string `json:"name"`
	Offer    string `json:"offer"`
	Shows    *int64 `json:"shows"`
	Clicks   *int64 `json:"clicks"`
	ToCart   *int64 `json:"to_cart"`
	Orders   *int64 `json:"orders"`
	OrderSum *int64 `json:"order_sum"`
}

func (s *Server) statisticsControlRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/__control/advertising/stats", controlCall(s, false, (*state).addStatsRow))
	mux.HandleFunc("/__control/advertising/drop-columns", controlCall(s, false, (*state).dropStatsColumns))
}

// addStatsRow puts a row into a statistics report: a campaign's row of a day, in the shows' report's campaign sheet or the
// shelves' sheet, or a product's row, which the shows' and the sales' reports add up over the period they are asked for.
func (st *state) addStatsRow(in adStatsRequest) (outcome, error) {
	row := statRow{
		report: in.Report, day: in.Day, key: in.Campaign, name: in.Name, shows: in.Shows, clicks: in.Clicks, toCart: in.ToCart,
		orders: in.Orders, orderSum: in.OrderSum,
	}

	for _, n := range []*int64{in.Shows, in.Clicks, in.ToCart, in.Orders, in.OrderSum} {
		if n != nil && *n < 0 {
			return outcome{}, errors.New("shows, clicks, to_cart, orders and order_sum are not below zero")
		}
	}

	switch {
	case !slices.Contains([]string{reportShowsBoost, reportBoostSales, reportShelves}, in.Report):
		return outcome{}, fmt.Errorf("report %q is none of %s, %s and %s", in.Report, reportShowsBoost, reportBoostSales, reportShelves)
	case in.Report == reportShelves && in.Campaign != "":
		row.sheet = sheetShelves
	case in.Report == reportShowsBoost && in.Campaign != "":
		row.sheet = sheetShowsCampaigns
	case in.Report == reportShowsBoost && in.Offer != "":
		row.sheet, row.key = sheetShowsOffers, in.Offer
	case in.Report == reportBoostSales && in.Offer != "":
		row.sheet, row.key = sheetBoostOffers, in.Offer
	default:
		return outcome{}, errors.New("a row names the campaign of a campaign sheet, or the offer of a product sheet of its report")
	}

	if _, err := time.Parse(dateLayout, in.Day); err != nil {
		return outcome{}, fmt.Errorf("day %q is not YYYY-MM-DD", in.Day)
	}

	st.stats.rows = append(st.stats.rows, row)

	return outcome{}, nil
}

type dropColumnsRequest struct {
	Columns []string `json:"columns"`
}

// dropStatsColumns makes the sheets of the statistics reports lack the columns named from now on, as a report whose structure
// «может измениться без предварительного уведомления» (YSM B0.5) would.
func (st *state) dropStatsColumns(in dropColumnsRequest) (outcome, error) {
	st.stats.dropped = in.Columns

	return outcome{}, nil
}

// statsSheets are the sheets of a statistics report of the days of the report asked: the campaign rows of the days inside it, and
// the product rows added up over it, each sheet only when it has a row.
func (st *state) statsSheets(rep *report) map[string][]map[string]any {
	sheets := map[string][]map[string]any{}

	type product struct{ row statRow }

	var (
		offers []*product
		at     = map[string]*product{}
	)

	for _, row := range st.stats.rows {
		if row.report != rep.kind || row.day < rep.from || row.day > rep.to {
			continue
		}

		if row.sheet == sheetShowsCampaigns || row.sheet == sheetShelves {
			sheets[row.sheet] = append(sheets[row.sheet], st.campaignCells(row))

			continue
		}

		p := at[row.sheet+"\x00"+row.key]
		if p == nil {
			p = &product{row: statRow{sheet: row.sheet, key: row.key}}
			at[row.sheet+"\x00"+row.key] = p
			offers = append(offers, p)
		}

		p.row.shows, p.row.clicks = added(p.row.shows, row.shows), added(p.row.clicks, row.clicks)
		p.row.toCart, p.row.orders = added(p.row.toCart, row.toCart), added(p.row.orders, row.orders)
		p.row.orderSum = added(p.row.orderSum, row.orderSum)
	}

	for _, p := range offers {
		sheets[p.row.sheet] = append(sheets[p.row.sheet], st.offerCells(p.row))
	}

	return sheets
}

// added is the sum of two numbers of which either may be missing; both missing is missing.
func added(a, b *int64) *int64 {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	}

	sum := *a + *b

	return &sum
}

// campaignCells are the cells of a campaign's row of a day.
func (st *state) campaignCells(row statRow) map[string]any {
	cells := map[string]any{"date": row.day}

	if row.sheet == sheetShelves {
		cells["incutId"], cells["title"] = row.key, row.name
		st.putCount(cells, "impressions", row.shows)
		st.putCount(cells, "clicks", row.clicks)
		st.putCount(cells, "toCart", row.toCart)
		st.putCount(cells, "ordered", row.orders)
		st.putMoney(cells, "orderedAmount", row.orderSum)
		st.putMoney(cells, "cost", roubles(1000))
		st.putMoney(cells, "realCost", roubles(1200))

		return st.without(cells)
	}

	cells["saleCampaignId"], cells["saleCampaignName"] = row.key, row.name
	st.putCount(cells, "shows", row.shows)
	st.putCount(cells, "clicks", row.clicks)
	st.putCount(cells, "orderedCount", row.orders)
	st.putMoney(cells, "orderedAmount", row.orderSum)
	st.putMoney(cells, "cost", roubles(1000))
	st.putMoney(cells, "realCost", roubles(1200))

	return st.without(cells)
}

// offerCells are the cells of a product's row over the period.
func (st *state) offerCells(row statRow) map[string]any {
	cells := map[string]any{}

	if row.sheet == sheetBoostOffers {
		cells["shopSku"], cells["offerName"] = row.key, "Товар "+row.key
		st.putCount(cells, "shows", row.shows)
		st.putCount(cells, "clicks", row.clicks)
		st.putCount(cells, "orderItems", row.orders)
		st.putMoney(cells, "billedAmount", roubles(500))

		return st.without(cells)
	}

	cells["offerId"], cells["offerName"] = row.key, "Товар "+row.key
	st.putCount(cells, "shows", row.shows)
	st.putCount(cells, "clicks", row.clicks)
	st.putCount(cells, "cartAddition", row.toCart)
	st.putCount(cells, "orderedCount", row.orders)
	st.putMoney(cells, "orderedAmount", row.orderSum)
	st.putMoney(cells, "cost", roubles(1000))

	return st.without(cells)
}

// roubles is an amount of kopecks as the pointer a cell takes.
func roubles(kopecks int64) *int64 { return &kopecks }

// putCount writes a count into a row, unless the row has none.
func (st *state) putCount(cells map[string]any, name string, n *int64) {
	if n != nil {
		cells[name] = *n
	}
}

// putMoney writes an amount of kopecks as Яндекс Маркет's decimal text of roubles, unless the row has none.
func (st *state) putMoney(cells map[string]any, name string, kopecks *int64) {
	if kopecks != nil {
		cells[name] = decimal(*kopecks)
	}
}

// without takes the columns a test dropped out of a row.
func (st *state) without(cells map[string]any) map[string]any {
	for _, name := range st.stats.dropped {
		delete(cells, name)
	}

	return cells
}
