package sales

import (
	"cmp"
	"slices"

	"github.com/prankyman/wyo/internal/profit"
	"github.com/prankyman/wyo/internal/store"
)

// CampaignRow is one advertising campaign of a period (Plan 12): what the marketplace billed for it, the part of that paid with
// its bonuses and the part it tied to products — to the product asked, when one is. Beside says its money is already in the
// marketplace's money documents (an advertising cabinet's spend), so it is shown beside them and never counted again. A money
// document's advertising that names no campaign (Яндекс Маркет's boost of a sale) is one row of its kind, with no number.
type CampaignRow struct {
	Account    int64
	Number     string
	Name       string
	Kind       string
	Currency   string
	Beside     bool
	Billed     int64
	Bonus      int64
	Attributed int64
	// Stats are the campaign's advertising statistics (Plan 13), the product's when one is asked.
	Stats AdvertisingStats
}

// campaignKey is one row of the list: an account's campaign — or, for a money document's advertising with no campaign, its kind
// — in one currency.
type campaignKey struct {
	account                  int64
	campaign, kind, currency string
}

// campaigns collects the rows of the list.
type campaigns struct {
	rows    map[campaignKey]*CampaignRow
	tied    map[campaignKey]bool
	account int64
	product string
	c       Catalogue
}

func (l *campaigns) row(k campaignKey) *CampaignRow {
	row := l.rows[k]
	if row == nil {
		row = &CampaignRow{Account: k.account, Number: k.campaign, Kind: k.kind, Currency: k.currency}
		l.rows[k] = row
	}

	return row
}

// attribute adds an amount tied to a product: when a product is asked, only its part — the whole amount when it names the
// product, its share when it names only the product's card of several sizes (advertisingShares).
func (l *campaigns) attribute(k campaignKey, account int64, amount int64, product, card, size, barcode, article string) {
	if l.product != "" {
		shares := l.c.advertisingShares(account, product, card, size, barcode, article)

		i := slices.IndexFunc(shares, func(s share) bool { return s.product == l.product })
		if i < 0 {
			return
		}

		amount = divide(amount, shares)[i]
	}

	l.row(k).Attributed += amount
	l.tied[k] = true
}

// Campaigns sums a period's advertising by account, campaign and currency: the spend read apart from the money documents, named
// by the campaigns the marketplaces gave (names), and the charges of advertising of the money documents. Of one account when
// account is not 0; of one matched product when product is not "" — then only the campaigns that spent on it, their attributed
// spend only its. The largest bill first.
func Campaigns(d Data, names []store.AdvertisingCampaign, account int64, product string) []CampaignRow {
	codes := map[int64]string{}
	for _, a := range d.Accounts {
		codes[a.ID] = a.Marketplace
	}

	l := &campaigns{rows: map[campaignKey]*CampaignRow{}, tied: map[campaignKey]bool{}, account: account, product: product, c: periodCatalogue(d)}
	l.spend(d, codes)
	l.documents(d, codes)
	l.stats(d)

	named := map[campaignKey]store.AdvertisingCampaign{}
	for _, n := range names {
		named[campaignKey{account: n.AccountID, campaign: n.Number}] = n
	}

	out := make([]CampaignRow, 0, len(l.rows))

	for k, row := range l.rows {
		if product != "" && !l.tied[k] {
			continue
		}

		if n, ok := named[campaignKey{account: k.account, campaign: k.campaign}]; ok && k.kind == "" {
			row.Name, row.Kind = n.Name, n.Kind
		}

		out = append(out, *row)
	}

	slices.SortFunc(out, func(a, b CampaignRow) int {
		return cmp.Or(cmp.Compare(b.Billed, a.Billed), cmp.Compare(a.Account, b.Account), cmp.Compare(a.Number, b.Number),
			cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.Currency, b.Currency))
	})

	return out
}

// spend adds the spend read apart from the money documents.
func (l *campaigns) spend(d Data, codes map[int64]string) {
	for _, s := range d.Advertising {
		if l.account != 0 && s.AccountID != l.account {
			continue
		}

		k := campaignKey{account: s.AccountID, campaign: s.Campaign, currency: s.Currency}
		l.row(k).Beside = d.Rules[codes[s.AccountID]].InMoneyDocument

		switch s.Role {
		case profit.Billed:
			l.row(k).Billed += s.Amount
			l.row(k).Bonus += s.Bonus
		case profit.Attributed:
			l.attribute(k, s.AccountID, s.Amount, s.Product, s.Card, s.Size, s.Barcode, s.Article)
		}
	}
}

// documents adds the charges of advertising of the money documents: beyond the payouts by their campaign, and inside a sale's
// payout by their kind, tied to the sale's product.
func (l *campaigns) documents(d Data, codes map[int64]string) {
	for _, ch := range d.Charges {
		if l.account != 0 && ch.AccountID != l.account || groupOf(d.Rules[codes[ch.AccountID]], ch.Kind, ch.Group) != profit.AdvertisingGroup {
			continue
		}

		k := campaignKey{account: ch.AccountID, campaign: ch.Campaign, kind: ch.Kind, currency: ch.Currency}
		l.row(k).Name = ch.CampaignName
		l.row(k).Billed += ch.Amount
		l.row(k).Bonus += ch.Bonus

		if ch.Product != "" || ch.Card != "" || ch.Barcode != "" || ch.Article != "" {
			l.attribute(k, ch.AccountID, ch.Amount, ch.Product, ch.Card, ch.Size, ch.Barcode, ch.Article)
		}
	}

	for _, s := range d.Records {
		if l.account != 0 && s.AccountID != l.account || s.Kind != profit.Sold {
			continue
		}

		for _, a := range s.Charges {
			if groupOf(d.Rules[codes[s.AccountID]], a.Kind, a.Group) != profit.AdvertisingGroup {
				continue
			}

			k := campaignKey{account: s.AccountID, kind: a.Kind, currency: s.Currency}
			l.row(k).Billed += a.Amount
			l.attribute(k, s.AccountID, a.Amount, s.Product, s.Card, s.Size, s.Barcode, s.Article)
		}
	}
}
