package sales

import (
	"context"

	"github.com/prankyman/wyo/internal/profit"
	"github.com/prankyman/wyo/internal/store"
)

// Data is what a period is counted from: the accounts, every account's products, the records the totals count (no test
// record and no waiting one) of the period's days, the sales of the returns' orders whatever their day, the charges beyond
// the payouts of the period's days (Plan 11), the cost prices kept and the tax.
type Data struct {
	Accounts []store.Account
	Products []store.Product
	Records  []store.Sale
	Sales    []store.Sale
	Charges  []store.Charge
	Prices   []store.CostPrice
	Tax      profit.Tax
}

// Read reads a period of days, from and to both included (YYYY-MM-DD).
func Read(ctx context.Context, q *store.Queries, from, to string, tax profit.Tax) (Data, error) {
	d := Data{Tax: tax}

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
	c := NewCatalogue(d.Products)
	codes := map[int64]string{}

	for _, a := range d.Accounts {
		codes[a.ID] = a.Marketplace
	}

	keys := map[string][]Key{}
	records := recordsOf(c, codes, d.Records, keys)
	sold := recordsOf(c, codes, d.Sales, keys)
	beyond := beyondOf(c, codes, d.Charges, keys)

	for _, p := range c.Products() {
		keys[p.ID] = p.Keys
	}

	prices := PricesOf(d.Prices, keys)

	return Counted{
		Result:    profit.Count(profit.Input{Records: records, Sales: sold, Beyond: beyond, Prices: prices, Tax: d.Tax}),
		Catalogue: c,
		Prices:    prices,
	}
}

// recordsOf turns the store's records into the profit function's, each named by its matched product, and notes the keys of
// every product a record names.
func recordsOf(c Catalogue, codes map[int64]string, list []store.Sale, keys map[string][]Key) []profit.Record {
	out := make([]profit.Record, 0, len(list))

	for _, s := range list {
		id := found(c, s, keys)

		charges := make([]profit.Charge, 0, len(s.Charges))
		for _, a := range s.Charges {
			charges = append(charges, profit.Charge{Kind: a.Kind, Group: a.Group, Amount: a.Amount})
		}

		out = append(out, profit.Record{
			Account: s.AccountID, Marketplace: codes[s.AccountID], Kind: s.Kind, Order: s.Order, Product: id, Units: s.Units, Day: s.Day,
			Revenue: s.Revenue, Payout: s.Payout, PayoutWorkedOut: s.PayoutWorkedOut, Charges: charges, Currency: s.Currency,
			Final: s.Final, Test: s.Test, Waiting: s.Waiting,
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
// rule of the records; a charge that names no product stays without one.
func beyondOf(c Catalogue, codes map[int64]string, list []store.Charge, keys map[string][]Key) []profit.Beyond {
	out := make([]profit.Beyond, 0, len(list))

	for _, ch := range list {
		id := ""
		if ch.Product != "" || ch.Card != "" || ch.Barcode != "" || ch.Article != "" {
			id = found(c, store.Sale{
				AccountID: ch.AccountID, Product: ch.Product, Card: ch.Card, Size: ch.Size, Barcode: ch.Barcode, Article: ch.Article,
			}, keys)
		}

		out = append(out, profit.Beyond{
			Account: ch.AccountID, Marketplace: codes[ch.AccountID], Product: id, Kind: ch.Kind, Group: ch.Group, Amount: ch.Amount,
			Currency: ch.Currency,
		})
	}

	return out
}
