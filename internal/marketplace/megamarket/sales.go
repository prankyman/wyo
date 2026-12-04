package megamarket

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
)

// salesHistory is how far back the history of sales is read: 12 months, the maintainer's answer of 2026-12-02. How far back the dates
// of order/search may reach is not documented (MMC J5), so a window Мегамаркет refuses ends the history there.
const salesHistory = 365 * 24 * time.Hour

// statusDelivered is the shipment status that makes a sale: «DELIVERED — исполнение заказа» (MMC B5).
const statusDelivered = "DELIVERED"

// kindDelivery is how the order shows what the buyer paid for the delivery lot of a DBS shipment, in the words of the wyo server
// (the lot is no product and no revenue, MMC S2).
const kindDelivery = "Доставка, оплаченная покупателем"

// describeSales adds the parts of the sales (Plan 16, section B) to the description: sales.read, and a history of a year read by
// windows of one month. Мегамаркет gives no return and no payout of a sale in its API (MMC G1, B10), so the adapter claims neither
// sales.named nor any money of a record but the prices.
func describeSales(d *marketplace.Description) {
	d.Capabilities = append(d.Capabilities, marketplace.SalesRead)
	d.SalesHistory = salesHistory
}

// readMark is the engine's mark of the quick reading, kept as text: the shipments whose sale was read already, each with the moment
// it was created at (Unix seconds), so that the next reading asks order/get only for the delivered shipments it has not read, and
// forgets a shipment once it is older than the 30 days the reading asks for.
type readMark struct {
	Read map[string]int64 `json:"read"`
}

// readOf reads the mark; a text that is no mark of ours is read as no mark, and everything is read again, which only repeats work.
func readOf(mark string) map[string]int64 {
	var m readMark
	if json.Unmarshal([]byte(mark), &m) != nil || m.Read == nil {
		return map[string]int64{}
	}

	return m.Read
}

// Sales implements marketplace.SalesReader: order/search for the shipments DELIVERED that were created in the last 30 days, then
// order/get only for those whose sale the mark does not hold yet, and one record for each product of each of them. The moment the
// engine asks to start from is not used: Мегамаркет gives no list of what changed (MMC B2), and a shipment made before the first
// reading can be delivered after it, so the reading always goes by the creation dates of the last 30 days. The page is the only
// one of the reading; its mark holds the shipments read, and an unchanged mark means nothing new was found.
func (a *Adapter) Sales(ctx context.Context, conn marketplace.Conn, mark string, _ time.Time) (marketplace.SalesPage, error) {
	client, err := a.ordersClient(conn)
	if err != nil {
		return marketplace.SalesPage{}, err
	}

	now := a.opts.Clock.Now()
	from := now.Add(-firstWindow)

	numbers, err := search(ctx, client, from, now, statusDelivered)
	if err != nil {
		return marketplace.SalesPage{}, err
	}

	read := readOf(mark)

	fresh := make([]string, 0, len(numbers))
	for _, n := range numbers {
		if _, ok := read[n]; !ok {
			fresh = append(fresh, n)
		}
	}

	shipments, err := get(ctx, client, fresh)
	if err != nil {
		return marketplace.SalesPage{}, err
	}

	next := make(map[string]int64, len(read)+len(shipments))

	for number, created := range read {
		if created >= from.Unix() {
			next[number] = created
		}
	}

	for _, s := range shipments {
		if s.Status != statusDelivered {
			continue
		}

		created := moment(s.CreationDate)
		if created.IsZero() {
			created = now
		}

		next[string(s.ShipmentID)] = created.Unix()
	}

	raw, err := json.Marshal(readMark{Read: next})
	if err != nil {
		return marketplace.SalesPage{}, err
	}

	return marketplace.SalesPage{Sales: salesOf(shipments), Mark: string(raw), Done: true}, nil
}

// SalesWindow implements marketplace.SalesWindowReader: the delivered shipments created in the window [from, to), read whole. A
// window Мегамаркет refuses ends the history there, and the refusal carries its own words as its text.
func (a *Adapter) SalesWindow(ctx context.Context, conn marketplace.Conn, from, to time.Time) (marketplace.SalesPage, error) {
	client, err := a.ordersClient(conn)
	if err != nil {
		return marketplace.SalesPage{}, err
	}

	numbers, err := search(ctx, client, from, to, statusDelivered)
	if err != nil {
		return marketplace.SalesPage{}, err
	}

	shipments, err := get(ctx, client, numbers)
	if err != nil {
		return marketplace.SalesPage{}, wordsOfHistory(err)
	}

	return marketplace.SalesPage{Sales: salesOf(shipments), Done: true}, nil
}

// wordsOfHistory gives a refused order/get the text the history keeps for a refusal, as the refusal of order/search has it: the
// words of Мегамаркет.
func wordsOfHistory(err error) error {
	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != codeGetRefused {
		return err
	}

	words := *refusal
	words.Params = maps.Clone(refusal.Params)
	words.Params["text"] = refusal.Params["message"]

	return &words
}

// salesOf is the records of the shipments, in their order: for each, one record for each product of the delivered ones.
func salesOf(shipments []shipment) []marketplace.Sale {
	var list []marketplace.Sale

	for _, s := range shipments {
		list = append(list, soldOf(s)...)
	}

	return list
}

// soldOf is the records of one shipment, one for each product (offerId) in the order of the articles. A shipment that is not
// DELIVERED, one of a scheme the connector does not read, and a cancelled lot give nothing: a cancelled lot is no sale, and
// Мегамаркет marks no test order (MMC J10). The records hold the money only as the lots give it (MMC B4): the sum of the lots'
// price as the revenue, the sum of their finalPrice as what the buyer paid, the loyalty and the seller's own discounts in their own
// words, and, on the first record, what the buyer paid for the delivery. They carry no payout and no charge, because the API gives
// none (MMC G1); the financial report the owner loads makes them final.
func soldOf(s shipment) []marketplace.Sale {
	if _, ok := schemeOf(s.ServiceScheme); !ok || s.Status != statusDelivered {
		return nil
	}

	var (
		byArticle = map[string][]lot{}
		delivery  []lot
	)

	for _, l := range s.Items {
		switch {
		case l.cancelled():
		case l.GoodsData.IsDelivery:
			delivery = append(delivery, l)
		default:
			byArticle[l.OfferID] = append(byArticle[l.OfferID], l)
		}
	}

	list := make([]marketplace.Sale, 0, len(byArticle))

	for _, article := range slices.Sorted(maps.Keys(byArticle)) {
		list = append(list, productSale(s, article, byArticle[article]))
	}

	if paid := sum(delivery, priceOf); paid != nil && len(list) > 0 {
		list[0].Shown = append(list[0].Shown, marketplace.Amount{Kind: kindDelivery, Kopecks: *paid})
	}

	return list
}

// productSale is the record of one product of a shipment: its units are the lots, and its moment the latest status date of its
// lots (the shipment's when no lot has one). The product is named as the catalogue names it: its number and its article the seller's
// article (offerId), its card Мегамаркет's number (goodsId).
func productSale(s shipment, article string, lots []lot) marketplace.Sale {
	at := moment(s.StatusDate)
	if at.IsZero() {
		at = moment(s.CreationDate)
	}

	var latest time.Time

	for _, l := range lots {
		if when := moment(l.StatusDate); when.After(latest) {
			latest = when
		}
	}

	if !latest.IsZero() {
		at = latest
	}

	shown := append(shownOf(lots, loyaltyOf), shownOf(lots, ownDiscountsOf)...)

	return marketplace.Sale{
		Number: string(s.ShipmentID) + "/" + article, Kind: marketplace.SaleSold, Order: string(s.ShipmentID),
		Product: article, Card: string(lots[0].GoodsID), Article: article, Name: lots[0].GoodsData.Name,
		Units: len(lots), At: at, Revenue: sum(lots, priceOf), BuyerPrice: sum(lots, finalPriceOf), Currency: marketplace.Rouble,
		Status: s.Status, Shown: shown,
	}
}

// reduction is one discount of a lot in Мегамаркет's words: the description, else the kind of the discount.
type reduction struct {
	words  string
	amount text
}

// loyaltyOf is the loyalty a buyer used on the lot (discounts), given by Мегамаркет.
func loyaltyOf(l lot) []reduction {
	list := make([]reduction, 0, len(l.Discounts))
	for _, d := range l.Discounts {
		list = append(list, reduction{words: wordsOr(d.Description, d.Type), amount: d.Amount})
	}

	return list
}

// ownDiscountsOf is the seller's own discounts on the lot (priceAdjustments), from its advertising cabinet.
func ownDiscountsOf(l lot) []reduction {
	list := make([]reduction, 0, len(l.PriceAdjustments))
	for _, a := range l.PriceAdjustments {
		list = append(list, reduction{words: wordsOr(a.Description, a.Type), amount: a.Amount})
	}

	return list
}

// shownOf is the discounts of the lots as amounts only shown, each kind of discount in its own words once with the lots' amounts
// added, in the order the words first appear. A discount with no words, and one whose amount is not an exact amount, is not shown:
// an amount without its words says nothing, and one that cannot be read is never worked out.
func shownOf(lots []lot, of func(lot) []reduction) []marketplace.Amount {
	var (
		list []marketplace.Amount
		at   = map[string]int{}
	)

	for _, l := range lots {
		for _, r := range of(l) {
			kopecks := r.amount.kopecks()
			if r.words == "" || kopecks == nil {
				continue
			}

			if i, ok := at[r.words]; ok {
				list[i].Kopecks += *kopecks

				continue
			}

			at[r.words] = len(list)
			list = append(list, marketplace.Amount{Kind: r.words, Kopecks: *kopecks})
		}
	}

	return list
}

// wordsOr is the words when there are any, else the fallback.
func wordsOr(words, fallback string) string {
	if words == "" {
		return fallback
	}

	return words
}
