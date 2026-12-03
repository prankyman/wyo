package sales

import (
	"cmp"
	"slices"

	"github.com/prankyman/wyo/internal/store"
)

// AdvertisingStats are the advertising statistics of a campaign as the marketplaces gave them (Plan 13, section I): the shows,
// clicks, additions to the cart, orders from advertising and their sum in kopecks, each summed over the rows that give it and nil
// when no row gives it — never worked out from another number. WholeCard says a row counted for one product names only the card
// of several sizes the product is one of: its numbers are the whole card's, never split by size. Nothing of it is money: the
// sum of the orders is revenue the marketplace tied to advertising, never a cost.
type AdvertisingStats struct {
	Shows     *int64
	Clicks    *int64
	ToCart    *int64
	Orders    *int64
	OrderSum  *int64
	WholeCard bool
}

// plus adds a number to a sum: nil stays nil until a row gives the number.
func plus(sum, v *int64) *int64 {
	if v == nil {
		return sum
	}

	total := *v
	if sum != nil {
		total += *sum
	}

	return &total
}

// add adds a row's numbers.
func (s *AdvertisingStats) add(r store.AdvertisingStat) {
	s.Shows, s.Clicks, s.ToCart = plus(s.Shows, r.Shows), plus(s.Clicks, r.Clicks), plus(s.ToCart, r.ToCart)
	s.Orders, s.OrderSum = plus(s.Orders, r.Orders), plus(s.OrderSum, r.OrderSum)
}

// ofProduct says whether a row names a product (or its card) rather than the campaign as a whole.
func ofProduct(r store.AdvertisingStat) bool {
	return r.Product != "" || r.Card != "" || r.Barcode != "" || r.Article != ""
}

// statOf says whether a row of statistics is the asked product's, and whether it names only the card of several sizes the
// product is one of.
func (l *campaigns) statOf(r store.AdvertisingStat) (mine, wholeCard bool) {
	if id := l.c.FindNumbers(r.AccountID, r.Product, r.Card, r.Size, r.Barcode, r.Article); id != "" {
		return id == l.product, false
	}

	if r.Product != "" || r.Barcode != "" || r.Article != "" || r.Size != "" || r.Card == "" {
		return false, false
	}

	return slices.Contains(l.c.cards[numberKey(r.AccountID, r.Card)], l.product), true
}

// statKey finds the row of the list a row of statistics goes to: a row of its campaign — of any kind, since a money document's
// campaign is listed by the document's kind —, the one in the row's currency, else the first by kind and currency; else a new row
// of the campaign. A row that names no campaign goes to its account's row of no campaign and no kind, and makes one only when a
// product is asked.
func (l *campaigns) statKey(r store.AdvertisingStat) (campaignKey, bool) {
	var found []campaignKey

	for k := range l.rows {
		if k.account == r.AccountID && k.campaign == r.Campaign && (r.Campaign != "" || k.kind == "") {
			found = append(found, k)
		}
	}

	if len(found) > 0 {
		return slices.MinFunc(found, func(a, b campaignKey) int {
			return cmp.Or(-cmp.Compare(boolInt(a.currency == r.Currency), boolInt(b.currency == r.Currency)), cmp.Compare(a.kind, b.kind),
				cmp.Compare(a.currency, b.currency))
		}), true
	}

	return campaignKey{account: r.AccountID, campaign: r.Campaign, currency: r.Currency}, r.Campaign != "" || l.product != ""
}

func boolInt(b bool) int {
	if b {
		return 1
	}

	return 0
}

// stats adds the statistics to the rows. Without a product, a campaign carries its own rows when the marketplace gives the
// campaign's totals, else the sum of its products' rows, and a row of no campaign goes to its account's row of no campaign only
// when the spend made one. With a product, only the rows of that product count, a row of no campaign in its account's row of no
// campaign.
func (l *campaigns) stats(d Data) {
	own, products := map[campaignKey]*AdvertisingStats{}, map[campaignKey]*AdvertisingStats{}

	for _, r := range d.Stats {
		if l.account != 0 && r.AccountID != l.account {
			continue
		}

		whole := false

		if l.product != "" {
			mine, card := l.statOf(r)
			if !mine {
				continue
			}

			whole = card
		}

		k, ok := l.statKey(r)
		if !ok {
			continue
		}

		into := products
		if !ofProduct(r) {
			into = own
		}

		if into[k] == nil {
			into[k] = &AdvertisingStats{}
		}

		into[k].add(r)
		into[k].WholeCard = into[k].WholeCard || whole
	}

	for k, s := range products {
		if _, ok := own[k]; !ok {
			own[k] = s
		}
	}

	for k, s := range own {
		l.row(k).Stats = *s
		l.tied[k] = true
	}
}
