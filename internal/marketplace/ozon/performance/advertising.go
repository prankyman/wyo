package performance

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/ozon/performance/performanceapi"
)

// The roles' readings (marketplace.Spend.Part): the spend of a pay-per-click campaign's product, and the spend of a pay-per-order
// order.
const (
	partClick = "click"
	partOrder = "order"
)

// kindClick is the kind of the campaigns that are paid per click («SKU» is «Оплата за клик», OPA 6).
const kindClick = "SKU"

// Advertising reads the cabinet for a window of days (From and To both included, at most 62): the campaigns, the billed spend of each
// per day, the spend of each product of the pay-per-click campaigns for yesterday (the products' method does not go further back,
// OPA 4.3: when the window does not hold yesterday it is not read, and its span is not given), and the spend per order of the
// pay-per-order reports. An account without the second key reads an empty window and asks nobody.
func (c *Cabinet) Advertising(ctx context.Context, conn marketplace.Conn, from, to string) (marketplace.AdvertisingWindow, error) {
	if conn.Second == "" {
		return marketplace.AdvertisingWindow{}, nil
	}

	api, err := c.client(conn)
	if err != nil {
		return marketplace.AdvertisingWindow{}, err
	}

	window := marketplace.DaySpan{From: from, To: to}

	campaigns, err := c.campaigns(ctx, conn, api)
	if err != nil {
		return marketplace.AdvertisingWindow{}, err
	}

	var out marketplace.AdvertisingWindow

	out.Campaigns = campaigns
	out.Spans = append(out.Spans, marketplace.SpendSpan{DaySpan: window, Role: marketplace.SpendBilled})

	billed, err := c.billed(ctx, conn, api, campaigns, window)
	if err != nil {
		return marketplace.AdvertisingWindow{}, err
	}

	out.Spend = billed

	if yesterday := c.yesterday(); window.From <= yesterday && yesterday <= window.To {
		clicks, err := c.clicks(ctx, conn, api, campaigns, yesterday)
		if err != nil {
			return marketplace.AdvertisingWindow{}, err
		}

		span := marketplace.DaySpan{From: yesterday, To: yesterday}

		out.Spend = append(out.Spend, clicks.spend...)
		out.Spans = append(out.Spans, marketplace.SpendSpan{DaySpan: span, Role: marketplace.SpendAttributed, Part: partClick})
		out.Stats = append(out.Stats, clicks.stats...)
		out.StatSpans = append(out.StatSpans, marketplace.StatSpan{DaySpan: span, Part: partClick})
	}

	orders, err := c.orders(ctx, conn, api, window)
	if err != nil {
		return marketplace.AdvertisingWindow{}, err
	}

	out.Spend = append(out.Spend, orders.spend...)
	out.Spans = append(out.Spans, marketplace.SpendSpan{DaySpan: window, Role: marketplace.SpendAttributed, Part: partOrder})
	out.Stats = append(out.Stats, orders.stats...)
	out.StatSpans = append(out.StatSpans, marketplace.StatSpan{DaySpan: window, Part: partOrder})

	return out, nil
}

// campaigns lists every campaign of the cabinet, page by page, until a page is empty or brings no campaign not seen before (the
// size of Ozon's page is not documented, OPA gap 8).
func (c *Cabinet) campaigns(ctx context.Context, conn marketplace.Conn, api *performanceapi.ClientWithResponses) ([]marketplace.Campaign, error) {
	var (
		list []marketplace.Campaign
		seen = map[string]bool{}
	)

	for page := int64(1); ; page++ {
		size := int64(campaignPage)

		body, err := c.ask(ctx, conn, pathCampaigns, func() (answer, error) {
			r, err := api.ListCampaignsWithResponse(ctx, &performanceapi.ListCampaignsParams{Page: &page, PageSize: &size})
			if err != nil {
				return answer{}, err
			}

			return answer{r.StatusCode(), r.Body}, nil
		})
		if err != nil {
			return nil, err
		}

		given, err := decode[performanceapi.ExtcampaignCampaignsList](body, pathCampaigns)
		if err != nil {
			return nil, err
		}

		fresh := false

		for _, camp := range adapterkit.Value(given.List) {
			id := adapterkit.Value(camp.Id)
			if id == "" || seen[id] {
				continue
			}

			seen[id], fresh = true, true
			list = append(list, marketplace.Campaign{Number: id, Name: adapterkit.Value(camp.Title), Kind: adapterkit.Value(camp.AdvObjectType)})
		}

		if !fresh {
			return list, nil
		}
	}
}

// billed reads the spend of every campaign for the window, one campaign a request: an export holds at most 10 campaigns and one
// campaign is one export (OPA 3), and one at a time, as the requests follow one another.
func (c *Cabinet) billed(ctx context.Context, conn marketplace.Conn, api *performanceapi.ClientWithResponses, campaigns []marketplace.Campaign,
	window marketplace.DaySpan,
) ([]marketplace.Spend, error) {
	var spend []marketplace.Spend

	for _, camp := range campaigns {
		body, err := c.ask(ctx, conn, pathExpense, func() (answer, error) {
			r, err := api.GetCampaignExpenseWithResponse(ctx, &performanceapi.GetCampaignExpenseParams{
				CampaignIds: &[]string{camp.Number}, DateFrom: &window.From, DateTo: &window.To,
			})
			if err != nil {
				return answer{}, err
			}

			return answer{r.StatusCode(), r.Body}, nil
		})
		if err != nil {
			return nil, err
		}

		rows, err := parseExpense(body, window)
		if err != nil {
			return nil, err
		}

		spend = append(spend, rows...)
	}

	return spend, nil
}

// reading is what one reading of the cabinet gives: the spend of its rows and their statistics (Plan 13, section I).
type reading struct {
	spend []marketplace.Spend
	stats []marketplace.Stat
}

// clicks reads the spend and the statistics of the products of the pay-per-click campaigns for one day, ten campaigns a request
// (OPA 4.3). The statistics are the products' own numbers of the same rows: the shows, the clicks, the additions to the cart, the
// orders and the sum of the orders («sales»); a number a row does not carry is nil, and a row with no number gives no statistics.
func (c *Cabinet) clicks(ctx context.Context, conn marketplace.Conn, api *performanceapi.ClientWithResponses, campaigns []marketplace.Campaign,
	day string,
) (reading, error) {
	var ids []string

	for _, camp := range campaigns {
		if camp.Kind == kindClick {
			ids = append(ids, camp.Number)
		}
	}

	var got reading

	err := adapterkit.EachPart(ids, clickCampaigns, func(part []string) error {
		body, err := c.ask(ctx, conn, pathProducts, func() (answer, error) {
			r, err := api.SearchPromoProductsSKUStatistics2WithResponse(ctx, performanceapi.SearchPromoProductsSKUStatistics2JSONRequestBody{
				CampaignIds: &part, DateFrom: &day, DateTo: &day,
			})
			if err != nil {
				return answer{}, err
			}

			return answer{r.StatusCode(), r.Body}, nil
		})
		if err != nil {
			return err
		}

		given, err := decode[performanceapi.ExtstatisticsSearchPromoProductsSKUStatisticsResponse](body, pathProducts)
		if err != nil {
			return err
		}

		for _, row := range adapterkit.Value(given.Rows) {
			if d, ok := dayOf(adapterkit.Value(row.Date)); !ok || d != day {
				continue
			}

			kopecks, err := adapterkit.Kopecks(adapterkit.Value(row.Expense))
			if err != nil {
				return badCell(pathProducts, 0, adapterkit.Value(row.Expense))
			}

			campaign, card := adapterkit.Value(row.CampaignId), strings.TrimSpace(adapterkit.Value(row.Sku))

			if stat := productStat(row, campaign, card, day); stat != nil {
				got.stats = append(got.stats, *stat)
			}

			if kopecks == 0 {
				continue
			}

			got.spend = append(got.spend, marketplace.Spend{
				Role: marketplace.SpendAttributed, Part: partClick, Campaign: campaign, Day: day, Card: card, Kopecks: kopecks, Currency: currency,
			})
		}

		return nil
	})
	if err != nil {
		return reading{}, err
	}

	order := map[string]int{}
	for i, camp := range campaigns {
		order[camp.Number] = i
	}

	slices.SortStableFunc(got.spend, func(a, b marketplace.Spend) int {
		if d := order[a.Campaign] - order[b.Campaign]; d != 0 {
			return d
		}

		return strings.Compare(a.Card, b.Card)
	})

	slices.SortStableFunc(got.stats, func(a, b marketplace.Stat) int {
		if d := order[a.Campaign] - order[b.Campaign]; d != 0 {
			return d
		}

		return strings.Compare(a.Card, b.Card)
	})

	return got, nil
}

// productStat is the statistics of a product's row for a day: each number as the row writes it, nil where the row writes none or
// writes what is no whole number (or, for the sum, no amount of money), nil as a whole when the row gives no number above nothing.
func productStat(row performanceapi.SearchPromoProductsSKUStatisticsResponseRow, campaign, card, day string) *marketplace.Stat {
	stat := marketplace.Stat{
		Part: partClick, Campaign: campaign, Day: day, Card: card, Currency: currency,
		Shows: adapterkit.Count(adapterkit.Value(row.Views)), Clicks: adapterkit.Count(adapterkit.Value(row.Clicks)),
		ToCart: adapterkit.Count(adapterkit.Value(row.ToCart)), Orders: adapterkit.Count(adapterkit.Value(row.Orders)),
	}

	if kopecks, err := adapterkit.Kopecks(adapterkit.Value(row.Sales)); err == nil {
		stat.OrderSum = &kopecks
	}

	if stat.Empty() {
		return nil
	}

	return &stat
}

// orders reads the spend per order of the two pay-per-order reports, the one of the products the owner chose and the one of all
// products. An order and product the two both tell is counted once, as the first (the chosen products') tells it.
func (c *Cabinet) orders(ctx context.Context, conn marketplace.Conn, api *performanceapi.ClientWithResponses, window marketplace.DaySpan) (reading, error) {
	var spend []marketplace.Spend

	told := map[[3]string]bool{}
	counted := map[[2]string]*marketplace.Stat{}

	var stats []*marketplace.Stat

	for _, kind := range []reportKind{reportSelected, reportAll} {
		lines, err := c.report(ctx, conn, api, kind, window)
		if err != nil {
			return reading{}, err
		}

		for _, l := range lines {
			key := [3]string{l.day, l.order, l.sku}
			if told[key] {
				continue
			}

			told[key] = true

			spend = append(spend, marketplace.Spend{
				Role: marketplace.SpendAttributed, Part: partOrder, Day: l.day, Order: l.order, Card: l.sku, Article: l.article,
				Kopecks: l.kopecks, Currency: currency,
			})

			// Every order the reports tell is one order from advertising of the product advertised on its day (OPA 4.6): the reports
			// give no shows, clicks or additions to the cart, and the sum of an order is not read, so those stay nil.
			stat := counted[[2]string{l.day, l.sku}]
			if stat == nil {
				stat = &marketplace.Stat{Part: partOrder, Day: l.day, Card: l.sku, Article: l.article, Orders: new(int64)}
				counted[[2]string{l.day, l.sku}] = stat
				stats = append(stats, stat)
			}

			stat.Article = cmp.Or(stat.Article, l.article)
			*stat.Orders++
		}
	}

	slices.SortStableFunc(spend, func(a, b marketplace.Spend) int {
		return strings.Compare(a.Day+"\x00"+a.Order+"\x00"+a.Card, b.Day+"\x00"+b.Order+"\x00"+b.Card)
	})

	slices.SortStableFunc(stats, func(a, b *marketplace.Stat) int {
		return strings.Compare(a.Day+"\x00"+a.Card, b.Day+"\x00"+b.Card)
	})

	got := reading{spend: spend}
	for _, stat := range stats {
		got.stats = append(got.stats, *stat)
	}

	return got, nil
}
