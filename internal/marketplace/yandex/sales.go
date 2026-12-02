package yandex

import (
	"context"
	"math/big"
	"slices"
	"strconv"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/yandex/yandexapi"
)

// salesHistory is how far back the history of sales is read: 12 months, the maintainer's answer of 2026-12-02. Яндекс Маркет
// writes no lower bound for getOrdersStats or getReturns (YSM, «Not documented» 3), so a window it refuses ends the history there.
const salesHistory = 365 * 24 * time.Hour

// statsLate is how long Яндекс Маркет may be late with an order: «Информация по созданным или обновленным заказам может появиться
// с задержкой до 40 минут» (YSM A2). A reading goes on from forty minutes before its mark.
const statsLate = 40 * time.Minute

// The statuses of getOrdersStats that make a sale (the schema OrderStatsStatusType): the order reached the buyer, whole or in part.
const (
	statsDelivered       = string(yandexapi.OrderStatsStatusTypeDELIVERED)
	statsPartlyDelivered = string(yandexapi.OrderStatsStatusTypePARTIALLYDELIVERED)
	detailReturned       = string(yandexapi.OrdersStatsItemStatusTypeRETURNED)
)

// The types of an item's prices that make the seller's revenue: what the buyer paid, what the Plus points paid and what the
// coupons paid (YSM A2). That the three together are the seller's price is an inference, not a documented fact (YSM, «Not
// documented» 17), so the screens say which three parts the revenue is made of.
var revenueTypes = []string{
	string(yandexapi.OrdersStatsPriceTypeBUYER), string(yandexapi.OrdersStatsPriceTypeCASHBACK), string(yandexapi.OrdersStatsPriceTypeMARKETPLACE),
}

// Sales implements marketplace.SalesReader: for every shop of the account, the orders of getOrdersStats changed since the mark (by
// the day, from forty minutes before it) and the returns of getReturns updated since it (by the day), every page. The reading
// ends in one page, and its mark is the moment it began, so that what changed while it ran is read next time. An empty mark starts
// at since. A key without the level of orders reads an empty last page.
func (a *Adapter) Sales(ctx context.Context, conn marketplace.Conn, mark string, since time.Time) (marketplace.SalesPage, error) {
	if conn.Lacks(categoryOrders) {
		return marketplace.SalesPage{Mark: mark, Done: true}, nil
	}

	began := a.opts.Clock.Now().UTC()
	from := since

	if at, err := time.Parse(time.RFC3339, mark); err == nil {
		from = at.Add(-statsLate)
	}

	first := lowerDay(from)

	list, err := a.shopsSales(ctx, conn, yandexapi.GetOrdersStatsRequest{UpdateFrom: &first}, first, nil)
	if err != nil {
		return marketplace.SalesPage{}, err
	}

	return marketplace.SalesPage{Sales: list, Mark: began.Format(time.RFC3339), Done: true}, nil
}

// SalesWindow implements marketplace.SalesWindowReader: the orders made in the window [from, to) by the days of their creation
// (dateFrom, dateTo) and the returns by the days of their update (fromDate, toDate), every page of every shop. The window is
// asked from the earlier of the two days its start may be on and to the later of the two its end may be on, because the zone
// of the days is not written (YSM, «Not documented» 3); an order read twice is one record. A window Яндекс Маркет refuses ends
// the history there: its refusal, with its own words, is the answer.
func (a *Adapter) SalesWindow(ctx context.Context, conn marketplace.Conn, from, to time.Time) (marketplace.SalesPage, error) {
	if conn.Lacks(categoryOrders) {
		return marketplace.SalesPage{Done: true}, nil
	}

	first, last := lowerDay(from), upperDay(to)

	list, err := a.shopsSales(ctx, conn, yandexapi.GetOrdersStatsRequest{DateFrom: &first, DateTo: &last}, first, &last)
	if err != nil {
		return marketplace.SalesPage{}, err
	}

	return marketplace.SalesPage{Sales: list, Done: true}, nil
}

// lowerDay is the day a period that starts at the moment may be said to start on, in the earlier of UTC and Moscow time: UTC.
func lowerDay(at time.Time) openapi_types.Date {
	y, m, d := at.UTC().Date()

	return dayOf(time.Date(y, m, d, 0, 0, 0, 0, time.UTC))
}

// upperDay is the day a period that ends at the moment may be said to end on, in the later of UTC and Moscow time: Moscow.
func upperDay(at time.Time) openapi_types.Date {
	y, m, d := at.In(moscow).Date()

	return dayOf(time.Date(y, m, d, 0, 0, 0, 0, time.UTC))
}

// salesShops are the shops whose sales are read: every shop of the key, but one whose API is off (it is refused as «API for
// campaign … disabled», YMC §4) and one of LaaS (getOrdersStats has no model for it, YSM A2).
func (a *Adapter) salesShops(ctx context.Context, conn marketplace.Conn) ([]int64, error) {
	campaigns, err := a.campaigns(ctx, conn)
	if err != nil {
		return nil, err
	}

	var shops []int64

	for _, c := range campaigns {
		available := adapterkit.Value(c.ApiAvailability)
		if c.Id == nil || (available != "" && available != yandexapi.ApiAvailabilityStatusTypeAVAILABLE) ||
			adapterkit.Value(c.PlacementType) == yandexapi.PlacementTypeLAAS {
			continue
		}

		shops = append(shops, *c.Id)
	}

	return shops, nil
}

// shopsSales is THE one reading of the sales and returns of every shop: the orders asked by req and the returns updated from the
// day from, to the day to when it is given, every page, each turned into the connector's records.
func (a *Adapter) shopsSales(ctx context.Context, conn marketplace.Conn, req yandexapi.GetOrdersStatsRequest, from openapi_types.Date, to *openapi_types.Date) ([]marketplace.Sale, error) {
	shops, err := a.salesShops(ctx, conn)
	if err != nil {
		return nil, err
	}

	var list []marketplace.Sale

	for _, shop := range shops {
		orders, err := a.shopOrders(ctx, conn, shop, req)
		if err != nil {
			return nil, err
		}

		for _, o := range orders {
			list = append(list, soldOf(o)...)
		}

		returns, err := a.shopReturns(ctx, conn, shop, from, to)
		if err != nil {
			return nil, err
		}

		for _, x := range returns {
			list = append(list, returnedOf(x)...)
		}
	}

	return list, nil
}

// soldLine is a real item of an order that reached the buyer, with the units that did and what they were paid.
type soldLine struct {
	item    statsItem
	units   int
	revenue *int64
}

// soldOf turns an order of getOrdersStats into its sales: none unless it was delivered, whole or in part; then one record for each
// real item — never the pseudo-item «Доставка» and never a service of the shop — by the units that reached the buyer.
func soldOf(o statsOrder) []marketplace.Sale {
	if o.Status != statsDelivered && o.Status != statsPartlyDelivered {
		return nil
	}

	var lines []soldLine

	for _, it := range o.Items {
		if it.Name == itemDelivery || it.Service != "" {
			continue
		}

		if units := deliveredUnits(it); units > 0 {
			lines = append(lines, soldLine{item: it, units: units, revenue: revenueOf(it, units)})
		}
	}

	charges := chargesOf(o)
	shares, shared := sharedCharges(charges, lines)
	at, order := momentOf(o.UpdatedAt), strconv.FormatInt(o.ID, 10)

	list := make([]marketplace.Sale, len(lines))

	for i, l := range lines {
		list[i] = marketplace.Sale{
			Number: order + "/" + l.item.ShopSku, Kind: marketplace.SaleSold, Order: order, Product: l.item.ShopSku, Article: l.item.ShopSku,
			Name: l.item.Name, Units: l.units, At: at, Revenue: l.revenue, Currency: currencyOf(o.Currency), Status: o.Status, Test: o.Fake,
		}

		if l.item.MarketSku > 0 {
			list[i].Card = strconv.FormatInt(l.item.MarketSku, 10)
		}

		// The fees are an order's, and how an order's fees divide among its lines is not written (YSM A2). They are given to a
		// line only when they are the line's alone or when every line's price is known to share them by; the payout is worked out
		// by wyo (revenue less the fees) only from fees Яндекс Маркет gave, and marked so.
		if shared && len(charges) > 0 {
			list[i].Charges = shares[i]
			list[i].Payout, list[i].PayoutWorkedOut = payoutOf(l.revenue, shares[i])
		}
	}

	return list
}

// deliveredUnits are the units of an item that reached the buyer: the units less those of the item's details that came back
// («RETURNED — товар вернули»). The documents do not say whether the item's count is already less the units a buyer refused, nor
// what a «REJECTED» unit does to it, so only the returned ones are taken off (YSM A2).
func deliveredUnits(it statsItem) int {
	units := it.Count

	for _, d := range it.Details {
		if d.Status == detailReturned {
			units -= d.Count
		}
	}

	return max(units, 0)
}

// revenueOf is the revenue of an item's delivered units: the sum of its prices of the three types of revenueTypes, each by the
// total of all the item's units when all of them were delivered and by the price of one unit times the delivered ones otherwise
// (the item's count is not the delivered units of a partly delivered order). Every price of the three types must be readable
// and one must exist, or the revenue is not given: a sum of some of the parts is not the revenue.
func revenueOf(it statsItem, units int) *int64 {
	var sum int64

	found := false

	for _, p := range it.Prices {
		if !slices.Contains(revenueTypes, p.Type) {
			continue
		}

		var amount *int64

		if units == it.Count {
			amount = adapterkit.Money(p.Total)
		} else if each := adapterkit.Money(p.CostPerItem); each != nil {
			amount = new(int64)
			*amount = *each * int64(units)
		}

		if amount == nil {
			return nil
		}

		sum, found = sum+*amount, true
	}

	if !found {
		return nil
	}

	return &sum
}

// chargesOf are the fees of an order, each element of its commissions with the amount Яндекс Маркет gave, in its words: the kind
// is the element's type as a code (the screens give it Яндекс Маркет's words of YSM A2's table). A correction may be negative.
func chargesOf(o statsOrder) []marketplace.Amount {
	var list []marketplace.Amount

	for _, c := range o.Commissions {
		if amount := adapterkit.Money(c.Actual); amount != nil && c.Type != "" {
			list = append(list, marketplace.Amount{Kind: c.Type, Kopecks: *amount, Group: commissionGroup(c.Type)})
		}
	}

	return list
}

// sharedCharges gives each line its part of an order's fees: all of them to the only line; to several lines, each fee shared by
// the revenue of the lines, the last line taking what the others left so that the parts add up to the fee to the kopeck. When a
// line of several has no revenue, nothing can be shared and false is said.
func sharedCharges(charges []marketplace.Amount, lines []soldLine) ([][]marketplace.Amount, bool) {
	if len(lines) == 1 {
		return [][]marketplace.Amount{charges}, true
	}

	var total int64

	for _, l := range lines {
		if l.revenue == nil {
			return nil, false
		}

		total += *l.revenue
	}

	if total <= 0 {
		return nil, false
	}

	shares := make([][]marketplace.Amount, len(lines))

	for _, c := range charges {
		left := c.Kopecks

		for i, l := range lines {
			part := left
			if i < len(lines)-1 {
				part = proportion(c.Kopecks, *l.revenue, total)
			}

			left -= part
			shares[i] = append(shares[i], marketplace.Amount{Kind: c.Kind, Kopecks: part, Group: c.Group})
		}
	}

	return shares, true
}

// proportion is amount times part over whole, cut toward zero, without overflowing: both factors may be billions of kopecks.
func proportion(amount, part, whole int64) int64 {
	n := new(big.Int).Mul(big.NewInt(amount), big.NewInt(part))

	return n.Quo(n, big.NewInt(whole)).Int64()
}

// payoutOf is the payout wyo works out: the revenue less the fees given; nil, and not worked out, when there is no revenue.
func payoutOf(revenue *int64, charges []marketplace.Amount) (*int64, bool) {
	if revenue == nil {
		return nil, false
	}

	payout := *revenue
	for _, c := range charges {
		payout -= c.Kopecks
	}

	return &payout, true
}
