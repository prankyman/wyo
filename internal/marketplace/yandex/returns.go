package yandex

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/yandex/yandexapi"
)

// maxNamedSales is the most returns one reading of the notified ones asks: one getReturn each, 7 000 an hour (YSM C1).
const maxNamedSales = 20

// shownAmount is the kind of the amount a return shows: its «Сумма возврата» (YSM C1), which wyo only shows and counts nowhere.
// The words are the message key marketplace.yandex.shown.amount.
const shownAmount = "amount"

// MaxNamedSales implements marketplace.NamedSalesReader.
func (a *Adapter) MaxNamedSales() int { return maxNamedSales }

// returnNumber is the text that names a return the way a notification does: its shop, its order and itself, which are the three
// numbers getReturn takes (YSM C2).
func returnNumber(shop, order, id int64) string {
	return strconv.FormatInt(shop, 10) + "/" + strconv.FormatInt(order, 10) + "/" + strconv.FormatInt(id, 10)
}

// parseReturnNumber reads a text of returnNumber; false for anything else.
func parseReturnNumber(text string) (shop, order, id int64, ok bool) {
	parts := strings.Split(text, "/")
	if len(parts) != 3 {
		return 0, 0, 0, false
	}

	var numbers [3]int64

	for i, p := range parts {
		n, err := strconv.ParseInt(p, 10, 64)
		if err != nil || n <= 0 {
			return 0, 0, 0, false
		}

		numbers[i] = n
	}

	return numbers[0], numbers[1], numbers[2], true
}

// NamedSales implements marketplace.NamedSalesReader: the returns a notification named, each by getReturn, at once. A number that
// is not a return's, and one Яндекс Маркет has no return of, is left out with no error. A key without the level of orders reads none.
func (a *Adapter) NamedSales(ctx context.Context, conn marketplace.Conn, numbers []string) ([]marketplace.Sale, error) {
	if conn.Lacks(categoryOrders) {
		return nil, nil
	}

	var (
		list []marketplace.Sale
		seen = map[string]bool{}
	)

	for _, n := range numbers {
		shop, order, id, ok := parseReturnNumber(n)
		if !ok || seen[n] {
			continue
		}

		seen[n] = true

		x, found, err := a.oneReturn(ctx, conn, shop, order, id)
		if err != nil {
			return nil, err
		}

		if found {
			list = append(list, returnedOf(x)...)
		}
	}

	return list, nil
}

// refundDone says the money of a return went back to the buyer: «REFUNDED» («деньги возвращены»), «REFUNDED_WITH_BONUSES» (by Plus
// points or a promo code) and «REFUNDED_BY_SHOP» (the shop gave the money back itself), the statuses that say so (YSM C1).
var refundDone = []string{
	string(yandexapi.RefundStatusTypeREFUNDED), string(yandexapi.RefundStatusTypeREFUNDEDWITHBONUSES), string(yandexapi.RefundStatusTypeREFUNDEDBYSHOP),
}

// returnedOf turns a record of getReturns into the connector's: a return after receipt (RETURN) takes its units back and waits
// until its money went back; a refusal before receipt (UNREDEEMED, «невыкуп») never was a sale and takes nothing back, so it is
// listed in Яндекс Маркет's words. One record for each item of it; a return of several items numbers each by its article. A return
// carries no price of a unit (YSM C1), so it has no revenue or payout of its own: the wyo server takes its sale's amounts. Its
// «Сумма возврата» is shown, on its first record only, and counted nowhere. Its moment is the day it was made, which does not move
// with its later statuses. A record of another type is not listed.
func returnedOf(x returnRecord) []marketplace.Sale {
	var kind marketplace.SaleKind

	switch x.Type {
	case string(yandexapi.RETURN):
		kind = marketplace.SaleReturned
	case string(yandexapi.UNREDEEMED):
		kind = marketplace.SaleRefused
	default:
		return nil
	}

	at := momentOf(x.CreatedAt)
	if at.IsZero() {
		at = momentOf(x.UpdatedAt)
	}

	currency, shown := marketplace.Rouble, []marketplace.Amount(nil)

	if x.Amount != nil {
		currency = currencyOf(x.Amount.Currency)

		if kopecks := adapterkit.Money(x.Amount.Value); kopecks != nil {
			shown = []marketplace.Amount{{Kind: shownAmount, Kopecks: *kopecks}}
		}
	}

	list := make([]marketplace.Sale, len(x.Items))

	for i, it := range x.Items {
		number := "return/" + strconv.FormatInt(x.ID, 10)
		if len(x.Items) > 1 {
			number += "/" + it.ShopSku
		}

		list[i] = marketplace.Sale{
			Number: number, Kind: kind, Order: strconv.FormatInt(x.OrderID, 10), Product: it.ShopSku, Article: it.ShopSku, Units: it.Count, At: at,
			Currency: currency, Status: returnStatus(x), Waiting: kind == marketplace.SaleReturned && !slices.Contains(refundDone, x.RefundStatus),
		}

		if it.MarketSku > 0 {
			list[i].Card = strconv.FormatInt(it.MarketSku, 10)
		}

		if i == 0 {
			list[i].Shown = shown
		}
	}

	return list
}

// returnStatus is the return's own words: its refund status (only a return has one) and its shipment status.
func returnStatus(x returnRecord) string {
	var words []string

	for _, w := range []string{x.RefundStatus, x.ShipmentStatus} {
		if w != "" {
			words = append(words, w)
		}
	}

	return strings.Join(words, ", ")
}
