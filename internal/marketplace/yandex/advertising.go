package yandex

import (
	"archive/zip"
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/yandex/yandexapi"
)

// The part advertising.read of Яндекс Маркет (Plan 13, section I; YSM = .agents/research/yandex-market-sales-and-money-check-2026-12-02.md,
// E1, E3 and E4): the statistics of its advertising — the shows, clicks, additions to the cart, orders and the sum of the orders —
// from three reports of its own: «Отчет по бусту показов» (generateShowsBoostReport), «Отчет по бусту продаж»
// (generateBoostConsolidatedReport) and the statistics of the shelves (generateShelfsStatisticsReport). They are made, looked at and
// fetched by the one report machinery (moneyreport.go), in the one budget (the group «report»: one report in two minutes), and
// they open to the level the money reading already asks for (finance-and-accounting).
//
// Only statistics are read. What the reports say of money (the expected and the real cost, the bonuses, the billed amount) is never
// read: the money of the advertising is the services report's alone (Plan 12, YSM F, «Read twice»), and the window gives no spend.
// The sum of the orders (ORDERED_AMOUNT) is the sum of orders, not money spent.
//
// What each report gives (YSM E1, E3, E4; the names are those of the JSON file's columns, compared without capitals, underscores and
// hyphens, so that CLICKS and clicks are one):
//   - the shows' report, sheet business_shows_boost_consolidated_campaigns: per campaign and day SHOWS, CLICKS, ORDERED_COUNT,
//     ORDERED_AMOUNT; sheet business_shows_boost_consolidated_offers: per product over the whole period SHOWS, CLICKS,
//     CART_ADDITION, ORDERED_COUNT, ORDERED_AMOUNT. The campaigns' sheet is read for the days of the window, the products' sheet for
//     yesterday alone, because a report of one day is a product's day: the two are two reports.
//   - the sales' report, sheet business_boost_consolidated: per product over the whole period SHOWS, CLICKS, ORDER_ITEMS; read for
//     yesterday alone for the same reason.
//   - the shelves' report, sheet shelfs_statistics_summary: per campaign and day IMPRESSIONS, CLICKS, TO_CART, ORDERED,
//     ORDERED_AMOUNT.
//
// Not sourced: the type of attribution the shows' and the shelves' reports require (CLICKS, by the clicks, or SHOWS, by the shows):
// YSM does not say which the owner wants, so the stricter one is asked, the orders that follow a click. The largest period of
// these reports: not written (YSM «Not documented» 8), so a window is 31 days, as the other readings of advertising are. The days
// of the day's data: not written, so the reading is made after 10:00 of Moscow's day.

const (
	pathShowsBoost = "/v2/reports/shows-boost/generate"
	pathBoostSales = "/v2/reports/boost-consolidated/generate"
	pathShelves    = "/v2/reports/shelf-statistics/generate"

	// The readings the statistics are told apart by (marketplace.Stat.Part), each the sheet it is read from.
	partShowsCampaigns = "shows_boost_campaigns"
	partShowsProducts  = "shows_boost_products"
	partBoostProducts  = "boost_products"
	partShelves        = "shelves"

	// advertisingWindow is how many days one window reads, advertisingRecent how many are read again every day, advertisingHistory
	// how far back the history goes («90 days» without the subscription «Медиум», YSM E1) and advertisingAfter the moment of Moscow's
	// day before which the day's reading waits.
	advertisingWindow  = 31
	advertisingRecent  = 7
	advertisingHistory = 90 * 24 * time.Hour
	advertisingAfter   = 10 * time.Hour

	// attribution is the type of attribution asked of the reports that require one (not sourced, above).
	attribution = yandexapi.CLICKS

	// The kinds of the campaigns of the sheets, the words of the services report's own sheets for the same advertising.
	kindShowsBoost = "cpm-boost"
	kindShelf      = "shelf"
)

var errAdvertisingWindow = errors.New("the days of a window of advertising are two days, at most 31 apart, the first not after the last")

// statColumns are the titles of the columns a sheet's numbers are read from, as the description writes them, each nil when the sheet
// has no such column by its description (the sales' report has no additions to the cart, and none of the products' sheets but the
// shows' has one).
type statColumns struct {
	shows, clicks, toCart, orders, orderSum []string
}

// statSheet is how one sheet of a statistics report is read: the reading it belongs to, the titles of the columns of its day (none for
// a product's sheet, which is the report's day), of its campaign or product, and of the campaign's name, and of its numbers.
type statSheet struct {
	name    string
	part    string
	kind    string
	day     []string
	key     []string
	title   []string
	columns statColumns
}

var (
	sheetShowsCampaigns = statSheet{
		name: "business_shows_boost_consolidated_campaigns", part: partShowsCampaigns, kind: kindShowsBoost,
		day: []string{"DATE"}, key: []string{"SALE_CAMPAIGN_ID"}, title: []string{"SALE_CAMPAIGN_NAME"},
		columns: statColumns{
			shows: []string{"SHOWS"}, clicks: []string{"CLICKS"}, orders: []string{"ORDERED_COUNT"}, orderSum: []string{"ORDERED_AMOUNT"},
		},
	}
	sheetShelves = statSheet{
		name: "shelfs_statistics_summary", part: partShelves, kind: kindShelf,
		day: []string{"DATE"}, key: []string{"INCUT_ID"}, title: []string{"TITLE"},
		columns: statColumns{
			shows: []string{"IMPRESSIONS"}, clicks: []string{"CLICKS"}, toCart: []string{"TO_CART"}, orders: []string{"ORDERED"},
			orderSum: []string{"ORDERED_AMOUNT"},
		},
	}
	sheetShowsProducts = statSheet{
		name: "business_shows_boost_consolidated_offers", part: partShowsProducts, key: []string{"OFFER_ID"},
		columns: statColumns{
			shows: []string{"SHOWS"}, clicks: []string{"CLICKS"}, toCart: []string{"CART_ADDITION"}, orders: []string{"ORDERED_COUNT"},
			orderSum: []string{"ORDERED_AMOUNT"},
		},
	}
	sheetBoostProducts = statSheet{
		name: "business_boost_consolidated", part: partBoostProducts, key: []string{"SHOP_SKU"},
		columns: statColumns{shows: []string{"SHOWS"}, clicks: []string{"CLICKS"}, orders: []string{"ORDER_ITEMS"}},
	}
)

// statReport is one report of the statistics: the route that makes it (its template is the path, its generated method the method),
// how it is asked for a span of days, and the sheet of it that is read.
type statReport struct {
	path   string
	method string
	start  func(first, last time.Time) startReport
	sheet  statSheet
}

// statRead is one report asked for a span of days.
type statRead struct {
	statReport
	from, to string
}

// Advertising implements marketplace.AdvertisingReader: the statistics of the days from to to (both included, at most 31). A key that
// lacks the financial level reads an empty window and asks nobody. The campaigns' sheets are read for the days of the window, and,
// when the window holds yesterday, the products' sheets for yesterday alone; each report is one generation of the cabinet's one
// budget. A report Яндекс Маркет has no data for gives no row, and its days are given whole all the same.
func (a *Adapter) Advertising(ctx context.Context, conn marketplace.Conn, from, to string) (marketplace.AdvertisingWindow, error) {
	if conn.Lacks(categoryFinance) {
		return marketplace.AdvertisingWindow{}, nil
	}

	first, errFrom := time.Parse(dayLayout, from)
	last, errTo := time.Parse(dayLayout, to)

	if errFrom != nil || errTo != nil || last.Before(first) || int(last.Sub(first).Hours()/24)+1 > advertisingWindow {
		return marketplace.AdvertisingWindow{}, errAdvertisingWindow
	}

	reads := []statRead{{showsBoostReport(sheetShowsCampaigns), from, to}, {shelvesReport(), from, to}}

	if yesterday := dayStart(a.opts.Clock.Now()).AddDate(0, 0, -1).Format(dayLayout); from <= yesterday && yesterday <= to {
		reads = append(reads, statRead{showsBoostReport(sheetShowsProducts), yesterday, yesterday}, statRead{boostSalesReport(), yesterday, yesterday})
	}

	var out marketplace.AdvertisingWindow

	names := map[string]marketplace.Campaign{}

	for _, read := range reads {
		if err := a.statistics(ctx, conn, read, &out, names); err != nil {
			return marketplace.AdvertisingWindow{}, err
		}
	}

	for _, c := range names {
		out.Campaigns = append(out.Campaigns, c)
	}

	slices.SortFunc(out.Campaigns, func(x, y marketplace.Campaign) int {
		return cmp.Or(cmp.Compare(len(x.Number), len(y.Number)), strings.Compare(x.Number, y.Number))
	})

	return out, nil
}

// statistics makes one report, reads the sheet of it that the read wants, and adds its rows, its span and its gaps to the window.
func (a *Adapter) statistics(ctx context.Context, conn marketplace.Conn, read statRead, out *marketplace.AdvertisingWindow, names map[string]marketplace.Campaign) error {
	first, _ := time.Parse(dayLayout, read.from) // the days were read before
	last, _ := time.Parse(dayLayout, read.to)

	file, err := a.reportOf(ctx, conn, read.method, read.start(first, last))
	if err != nil {
		return advertisingRefusal(err)
	}

	out.StatSpans = append(out.StatSpans, marketplace.StatSpan{DaySpan: marketplace.DaySpan{From: read.from, To: read.to}, Part: read.sheet.part})

	if file == nil {
		return nil
	}

	return eachSheet(file, func(sheet string, f *zip.File) error {
		if sheet != read.sheet.name {
			return nil
		}

		return read.sheetRows(sheet, f, out, names)
	})
}

// advertisingRefusal turns the refusal of a report that asks for data older than Яндекс Маркет gives into the refusal that ends the
// account's history of advertising, in Яндекс Маркет's own words.
func advertisingRefusal(err error) error {
	var refusal *marketplace.Refusal
	if errors.As(err, &refusal) && refusal.Code == marketplace.MoneyTooOld {
		return &marketplace.Refusal{Code: marketplace.AdvertisingTooOld, Status: refusal.Status, Params: refusal.Params}
	}

	return err
}

// sheetRows reads the rows of the read's sheet. A day outside the read's days is left out; a row with no day, no campaign or no
// product, or with a day that is none or a number that is no count or no amount, is a refusal naming the sheet (never the value);
// a row that gives no number above nothing is not kept. A column of the sheet's description that no row of a sheet that has rows
// has is a gap: its number stays empty and the window says so.
func (r statRead) sheetRows(name string, f *zip.File, out *marketplace.AdvertisingWindow, names map[string]marketplace.Campaign) error {
	s := r.sheet
	seen := map[string]bool{}
	rows := 0

	err := eachRowOf(name, f, func(row row) error {
		rows++

		for _, title := range s.columns.listed() {
			if _, ok := row[columnName(title)]; ok {
				seen[title] = true
			}
		}

		stat, err := s.statOf(name, row, r.from)
		if err != nil {
			return err
		}

		if stat.Day < r.from || stat.Day > r.to {
			return nil
		}

		if s.title != nil {
			c := names[stat.Campaign]
			c.Number, c.Kind = stat.Campaign, s.kind
			c.Name = cmp.Or(c.Name, row.text(columnNames(s.title...)...))
			names[stat.Campaign] = c
		}

		if !stat.Empty() {
			out.Stats = append(out.Stats, stat)
		}

		return nil
	})
	if err != nil {
		return err
	}

	if rows == 0 {
		return nil
	}

	for _, title := range s.columns.listed() {
		if !seen[title] {
			out.Gaps = append(out.Gaps, marketplace.Gap{Path: r.path, Sheet: name, Column: title})
		}
	}

	return nil
}

// listed are the titles of the columns the description lists for the sheet's numbers.
func (c statColumns) listed() []string {
	var out []string

	for _, titles := range [][]string{c.shows, c.clicks, c.toCart, c.orders, c.orderSum} {
		out = append(out, titles...)
	}

	return out
}

// statOf reads a row of a sheet into its statistics. The day of a product's row is the report's day (the day the report was asked
// for); that of a campaign's row is its own.
func (s statSheet) statOf(sheet string, r row, reportDay string) (marketplace.Stat, error) {
	stat := marketplace.Stat{Part: s.part, Day: reportDay}

	if s.day != nil {
		day, ok := r.statDay(columnNames(s.day...))
		if !ok {
			return marketplace.Stat{}, unreadable(sheet)
		}

		stat.Day = day
	}

	key := r.id(columnNames(s.key...))
	if key == "" {
		return marketplace.Stat{}, unreadable(sheet)
	}

	if s.title != nil {
		stat.Campaign = key
	} else {
		stat.Product, stat.Article = key, key
	}

	stat.Shows, stat.Clicks = r.count(s.columns.shows), r.count(s.columns.clicks)
	stat.ToCart, stat.Orders = r.count(s.columns.toCart), r.count(s.columns.orders)

	sum, found, err := r.amount(columnNames(s.columns.orderSum...))
	if err != nil || (found && sum < 0) {
		return marketplace.Stat{}, unreadable(sheet)
	}

	if found {
		stat.OrderSum, stat.Currency = &sum, marketplace.Rouble
	}

	return stat, nil
}

// count is a number of the row as a whole number, nil when the row has none (or it is none): never worked out.
func (r row) count(columns []string) *int64 {
	if columns == nil {
		return nil
	}

	return adapterkit.Count(r.text(columnNames(columns...)...))
}

// statDay is the day of a row of a campaign: the first ten characters of an ISO date or date and time, or «ДД.ММ.ГГГГ»; false when
// the row has none, or it is none of the forms.
func (r row) statDay(columns []string) (string, bool) {
	t := r.text(columns...)

	for _, layout := range dayLayouts {
		if len(t) >= len(layout) {
			if at, err := time.Parse(layout, t[:len(layout)]); err == nil {
				return at.Format(dayLayout), true
			}
		}
	}

	return "", false
}

// showsBoostReport is «Отчет по бусту показов»: its campaigns' sheet for the days of a window, its products' sheet for yesterday alone.
func showsBoostReport(sheet statSheet) statReport {
	return statReport{
		path: pathShowsBoost, method: "generateShowsBoostReport", sheet: sheet,
		start: func(first, last time.Time) startReport {
			format := yandexapi.JSON

			return func(ctx context.Context, client *yandexapi.ClientWithResponses, business int64) (reportStart, error) {
				asked, err := client.GenerateShowsBoostReportWithResponse(ctx, &yandexapi.GenerateShowsBoostReportParams{Format: &format},
					yandexapi.GenerateShowsBoostRequest{BusinessId: business, DateFrom: dayOf(first), DateTo: dayOf(last), AttributionType: attribution})
				if err != nil {
					return reportStart{}, err
				}

				return reportStart{status: asked.StatusCode(), body: asked.Body, made: asked.JSON200}, nil
			}
		},
	}
}

// boostSalesReport is «Отчет по бусту продаж», read for yesterday alone: its products' sheet.
func boostSalesReport() statReport {
	return statReport{
		path: pathBoostSales, method: "generateBoostConsolidatedReport", sheet: sheetBoostProducts,
		start: func(first, last time.Time) startReport {
			format := yandexapi.JSON

			return func(ctx context.Context, client *yandexapi.ClientWithResponses, business int64) (reportStart, error) {
				asked, err := client.GenerateBoostConsolidatedReportWithResponse(ctx, &yandexapi.GenerateBoostConsolidatedReportParams{Format: &format},
					yandexapi.GenerateBoostConsolidatedRequest{BusinessId: business, DateFrom: dayOf(first), DateTo: dayOf(last)})
				if err != nil {
					return reportStart{}, err
				}

				return reportStart{status: asked.StatusCode(), body: asked.Body, made: asked.JSON200}, nil
			}
		},
	}
}

// shelvesReport is the statistics of the shelves, for the days of a window.
func shelvesReport() statReport {
	return statReport{
		path: pathShelves, method: "generateShelfsStatisticsReport", sheet: sheetShelves,
		start: func(first, last time.Time) startReport {
			format := yandexapi.JSON

			return func(ctx context.Context, client *yandexapi.ClientWithResponses, business int64) (reportStart, error) {
				asked, err := client.GenerateShelfsStatisticsReportWithResponse(ctx, &yandexapi.GenerateShelfsStatisticsReportParams{Format: &format},
					yandexapi.GenerateShelfsStatisticsRequest{BusinessId: business, DateFrom: dayOf(first), DateTo: dayOf(last), AttributionType: attribution})
				if err != nil {
					return reportStart{}, err
				}

				return reportStart{status: asked.StatusCode(), body: asked.Body, made: asked.JSON200}, nil
			}
		},
	}
}
