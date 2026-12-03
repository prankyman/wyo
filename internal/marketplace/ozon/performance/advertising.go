package performance

import (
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

		out.Spend = append(out.Spend, clicks...)
		out.Spans = append(out.Spans, marketplace.SpendSpan{
			DaySpan: marketplace.DaySpan{From: yesterday, To: yesterday}, Role: marketplace.SpendAttributed, Part: partClick,
		})
	}

	orders, err := c.orders(ctx, conn, api, window)
	if err != nil {
		return marketplace.AdvertisingWindow{}, err
	}

	out.Spend = append(out.Spend, orders...)
	out.Spans = append(out.Spans, marketplace.SpendSpan{DaySpan: window, Role: marketplace.SpendAttributed, Part: partOrder})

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

// clicks reads the spend of the products of the pay-per-click campaigns for one day, ten campaigns a request (OPA 4.3).
func (c *Cabinet) clicks(ctx context.Context, conn marketplace.Conn, api *performanceapi.ClientWithResponses, campaigns []marketplace.Campaign,
	day string,
) ([]marketplace.Spend, error) {
	var ids []string

	for _, camp := range campaigns {
		if camp.Kind == kindClick {
			ids = append(ids, camp.Number)
		}
	}

	var spend []marketplace.Spend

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

			if kopecks == 0 {
				continue
			}

			spend = append(spend, marketplace.Spend{
				Role: marketplace.SpendAttributed, Part: partClick, Campaign: adapterkit.Value(row.CampaignId), Day: day,
				Card: strings.TrimSpace(adapterkit.Value(row.Sku)), Kopecks: kopecks, Currency: currency,
			})
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	order := map[string]int{}
	for i, camp := range campaigns {
		order[camp.Number] = i
	}

	slices.SortStableFunc(spend, func(a, b marketplace.Spend) int {
		if d := order[a.Campaign] - order[b.Campaign]; d != 0 {
			return d
		}

		return strings.Compare(a.Card, b.Card)
	})

	return spend, nil
}

// orders reads the spend per order of the two pay-per-order reports, the one of the products the owner chose and the one of all
// products. An order and product the two both tell is counted once, as the first (the chosen products') tells it.
func (c *Cabinet) orders(ctx context.Context, conn marketplace.Conn, api *performanceapi.ClientWithResponses, window marketplace.DaySpan) ([]marketplace.Spend, error) {
	var spend []marketplace.Spend

	told := map[[3]string]bool{}

	for _, kind := range []reportKind{reportSelected, reportAll} {
		lines, err := c.report(ctx, conn, api, kind, window)
		if err != nil {
			return nil, err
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
		}
	}

	slices.SortStableFunc(spend, func(a, b marketplace.Spend) int {
		return strings.Compare(a.Day+"\x00"+a.Order+"\x00"+a.Card, b.Day+"\x00"+b.Order+"\x00"+b.Card)
	})

	return spend, nil
}
