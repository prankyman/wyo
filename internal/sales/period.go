package sales

import (
	"context"
	"slices"

	"github.com/prankyman/wyo/internal/profit"
	"github.com/prankyman/wyo/internal/store"
)

// Data is what a period is counted from: the accounts, every account's products, the records the totals count (no test
// record and no waiting one) of the period's days, the sales of the returns' orders whatever their day, the charges beyond
// the payouts of the period's days (Plan 11), the advertising spend of its days (Plan 12), the cost prices kept, the tax, and
// each marketplace's rule of advertising by its code.
type Data struct {
	Accounts    []store.Account
	Products    []store.Product
	Records     []store.Sale
	Sales       []store.Sale
	Charges     []store.Charge
	Advertising []store.AdvertisingSpend
	// Stats are the advertising statistics of the period's days (Plan 13): shown, never counted as money.
	Stats  []store.AdvertisingStat
	Prices []store.CostPrice
	Tax    profit.Tax
	Rules  map[string]AdvertisingRule
	// FileMoney are the marketplaces, by their code, whose money comes only in a file the owner loads (money.file, Plan 16): their
	// sales are covered only once a loaded document made them final.
	FileMoney map[string]bool
}

// AdvertisingRule is how a marketplace's advertising is counted (Plan 12, from its adapter's description): whether its money
// documents hold its advertising (InMoneyDocument — the billed spend read apart is then only shown beside), and the kinds of the
// charges of its documents that are advertising (Kinds, in the marketplace's words), counted under «Реклама» whatever group they
// were read under.
type AdvertisingRule struct {
	InMoneyDocument bool
	Kinds           []string
}

// Read reads a period of days, from and to both included (YYYY-MM-DD), with each marketplace's rule of advertising.
func Read(ctx context.Context, q *store.Queries, from, to string, tax profit.Tax, rules map[string]AdvertisingRule) (Data, error) {
	d := Data{Tax: tax, Rules: rules}

	var err error
	if d.Accounts, err = q.Accounts(ctx); err != nil {
		return d, err
	}

	if d.Products, err = q.AllProducts(ctx); err != nil {
		return d, err
	}

	if d.Records, err = q.CountedSalesOfDays(ctx, from, to); err != nil {
		return d, err
	}

	if d.Sales, err = salesOfReturns(ctx, q, d.Records); err != nil {
		return d, err
	}

	if d.Charges, err = q.ChargesOfDays(ctx, from, to); err != nil {
		return d, err
	}

	if d.Advertising, err = q.AdvertisingSpendOfDays(ctx, from, to); err != nil {
		return d, err
	}

	if d.Stats, err = q.AdvertisingStatsOfDays(ctx, from, to); err != nil {
		return d, err
	}

	d.Prices, err = q.CostPrices(ctx)

	return d, err
}

// salesOfReturns reads the records of every order a return of the period belongs to, each order once.
func salesOfReturns(ctx context.Context, q *store.Queries, records []store.Sale) ([]store.Sale, error) {
	type order struct {
		account int64
		number  string
	}

	seen := map[order]bool{}

	var out []store.Sale

	for _, r := range records {
		o := order{r.AccountID, r.Order}
		if r.Kind != profit.Returned || r.Order == "" || seen[o] {
			continue
		}

		seen[o] = true

		list, err := q.SalesOfOrder(ctx, o.account, o.number)
		if err != nil {
			return nil, err
		}

		out = append(out, list...)
	}

	return out, nil
}

// Counted is a period counted, with the catalogue that named its products and each product's cost prices.
type Counted struct {
	Result    profit.Result
	Catalogue Catalogue
	Prices    map[string]profit.CostPrice
}

// Count counts a period by the one profit function: each record named by its matched product, each product's cost prices
// read from its keys.
func Count(d Data) Counted {
	c := periodCatalogue(d)
	codes := map[int64]string{}

	for _, a := range d.Accounts {
		codes[a.ID] = a.Marketplace
	}

	keys := map[string][]Key{}
	records := recordsOf(c, codes, d.Records, keys, d.Rules, d.FileMoney)
	sold := recordsOf(c, codes, d.Sales, keys, d.Rules, d.FileMoney)
	beyond := beyondOf(c, codes, d.Charges, keys, d.Rules)
	advertising := advertisingOf(c, codes, d.Advertising, keys, d.Rules)

	for _, p := range c.Products() {
		keys[p.ID] = p.Keys
	}

	prices := PricesOf(d.Prices, keys)

	return Counted{
		Result: profit.Count(profit.Input{
			Records: records, Sales: sold, Beyond: beyond, Advertising: advertising, Prices: prices, Tax: d.Tax,
		}),
		Catalogue: c,
		Prices:    prices,
	}
}

// recordsOf turns the store's records into the profit function's, each named by its matched product, and notes the keys of
// every product a record names. A charge whose kind its marketplace's rule names as advertising is of the group advertising. A
// record of a marketplace of fileMoney needs a loaded file to be covered.
func recordsOf(c Catalogue, codes map[int64]string, list []store.Sale, keys map[string][]Key, rules map[string]AdvertisingRule,
	fileMoney map[string]bool,
) []profit.Record {
	out := make([]profit.Record, 0, len(list))

	for _, s := range list {
		id := found(c, s, keys)

		charges := make([]profit.Charge, 0, len(s.Charges))
		for _, a := range s.Charges {
			charges = append(charges, profit.Charge{Kind: a.Kind, Group: groupOf(rules[codes[s.AccountID]], a.Kind, a.Group), Amount: a.Amount})
		}

		out = append(out, profit.Record{
			Account: s.AccountID, Marketplace: codes[s.AccountID], Kind: s.Kind, Order: s.Order, Product: id, Units: s.Units, Day: s.Day,
			Revenue: s.Revenue, Payout: s.Payout, PayoutWorkedOut: s.PayoutWorkedOut, Charges: charges, Currency: s.Currency,
			Final: s.Final, Test: s.Test, Waiting: s.Waiting, NeedsFile: fileMoney[codes[s.AccountID]],
		})
	}

	return out
}

// found names a record's matched product and notes the product's keys.
func found(c Catalogue, s store.Sale, keys map[string][]Key) string {
	id := c.Find(s)
	if _, ok := keys[id]; !ok {
		keys[id] = c.KeysOf(id)
	}

	return id
}

// beyondOf turns the charges beyond the payouts into the profit function's, each named by its matched product by the one
// rule of the records; a charge that names no product stays without one. A charge whose kind its marketplace's rule names as
// advertising is of the group advertising, whatever group it was read under (a charge read before Plan 12); a charge of
// advertising that names only a card of several sizes is split between them (advertisingShares).
func beyondOf(c Catalogue, codes map[int64]string, list []store.Charge, keys map[string][]Key, rules map[string]AdvertisingRule) []profit.Beyond {
	out := make([]profit.Beyond, 0, len(list))

	for _, ch := range list {
		market := codes[ch.AccountID]
		group := groupOf(rules[market], ch.Kind, ch.Group)

		shares := []share{{product: c.FindNumbers(ch.AccountID, ch.Product, ch.Card, ch.Size, ch.Barcode, ch.Article), units: 1}}
		if group == profit.AdvertisingGroup {
			shares = c.advertisingShares(ch.AccountID, ch.Product, ch.Card, ch.Size, ch.Barcode, ch.Article)
		}

		amounts, bonuses := divide(ch.Amount, shares), divide(ch.Bonus, shares)

		for i, sh := range shares {
			out = append(out, profit.Beyond{
				Account: ch.AccountID, Marketplace: market, Product: noted(c, sh.product, keys), Kind: ch.Kind, Group: group,
				Amount: amounts[i], Bonus: bonuses[i], Currency: ch.Currency,
			})
		}
	}

	return out
}

// groupOf is the group of a charge: advertising when its marketplace's rule names its kind so (a charge read before Plan 12, under
// «Прочее»), else the group it was read under.
func groupOf(rule AdvertisingRule, kind, group string) string {
	if slices.Contains(rule.Kinds, kind) {
		return profit.AdvertisingGroup
	}

	return group
}

// advertisingOf turns the advertising spend into the profit function's, each amount named by its matched product by the one
// rule of the records — an amount that names only a card of several sizes split between them (advertisingShares) — and counted
// unless its marketplace's money documents already hold its money.
func advertisingOf(c Catalogue, codes map[int64]string, list []store.AdvertisingSpend, keys map[string][]Key,
	rules map[string]AdvertisingRule,
) []profit.Advertising {
	out := make([]profit.Advertising, 0, len(list))

	for _, s := range list {
		market := codes[s.AccountID]
		shares := c.advertisingShares(s.AccountID, s.Product, s.Card, s.Size, s.Barcode, s.Article)
		amounts, bonuses := divide(s.Amount, shares), divide(s.Bonus, shares)

		for i, sh := range shares {
			out = append(out, profit.Advertising{
				Account: s.AccountID, Marketplace: market, Product: noted(c, sh.product, keys), Role: s.Role,
				Counted: !rules[market].InMoneyDocument, Amount: amounts[i], Bonus: bonuses[i], Currency: s.Currency,
			})
		}
	}

	return out
}

// noted notes the keys of an amount's matched product and gives the product back; an amount of no product ("") notes nothing.
func noted(c Catalogue, id string, keys map[string][]Key) string {
	if _, ok := keys[id]; id != "" && !ok {
		keys[id] = c.KeysOf(id)
	}

	return id
}
