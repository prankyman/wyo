// Package profit is the one function that counts a period's sales into the numbers of «Прибыль» (Plan 10, section G): for
// each account, each marketplace, each matched product and the whole business. It names no marketplace, reads nothing and
// writes nothing: its caller gives it the records, the cost prices and the tax. Money is whole kopecks, never a
// floating-point number.
package profit

import (
	"slices"
	"sort"

	"github.com/prankyman/wyo/internal/money"
)

// The kinds of a record, as the store keeps them.
const (
	Sold     = "sale"
	Returned = "return"
	Refused  = "refusal"
)

// Rouble is the one currency the totals count.
const Rouble = "RUB"

// The bases of the tax: the business's revenue, or its profit above zero.
const (
	OfRevenue = "revenue"
	OfProfit  = "profit"
)

// Charge is an amount a marketplace keeps, in its words (Kind), with the wyo server's kind of it (Group, Plan 11).
type Charge struct {
	Kind   string
	Group  string
	Amount int64
}

// Beyond is a charge of a money document beyond every payout (Plan 11): delivery, storage, acceptance, a fine, a
// subscription. Product is the matched product it belongs to, empty for a charge without a product, which counts in its
// account's, its marketplace's and the business's profit and in no product's. Amount is positive for what the marketplace
// keeps and negative for what it adds; Bonus the part of it the marketplace paid with its bonuses, where it says so. A charge
// of the group AdvertisingGroup is advertising too (Plan 12).
type Beyond struct {
	Account     int64
	Marketplace string
	Product     string
	Kind        string
	Group       string
	Amount      int64
	Bonus       int64
	Currency    string
}

// AdvertisingGroup is the wyo server's kind of a charge that is advertising («Реклама», Plan 12).
const AdvertisingGroup = "advertising"

// AdvertisingAccountKind is the kind, in the wyo server's own words, of the billed spend of an advertising account counted as a
// charge of the group advertising: the interface words it (`profit.charge.own.advertising_account`).
const AdvertisingAccountKind = "advertising_account"

// The roles of an amount of advertising spend (Plan 12).
const (
	// Billed is what a marketplace charged for a campaign on a day: the money.
	Billed = "billed"
	// Attributed is the part of it the marketplace ties to one product: it says which product's profit carries the money.
	Attributed = "attributed"
)

// Advertising is one amount of advertising spend read apart from the money documents (Plan 12): its account, marketplace and
// matched product (empty when the marketplace ties it to none), its role, the amount and its bonus part in kopecks, and the
// currency. Counted says the money of the account's advertising is counted from these rows, because its marketplace's money
// documents do not hold it; false says the money document already holds it, so a billed amount is only shown beside
// (Totals.Advertising.Cabinet).
type Advertising struct {
	Account     int64
	Marketplace string
	Product     string
	Role        string
	Counted     bool
	Amount      int64
	Bonus       int64
	Currency    string
}

// AdvertisingTotals are a group's advertising (Plan 12): Spent is what its profit counts — the billed spend counted, the
// charges of the group advertising (those kept inside a payout, as Яндекс Маркет's boost of a sale, too: the payout has taken
// them already), and for a product the spend tied to it; WithoutProduct the part of Spent no product's;
// Bonus the part of Spent the marketplaces paid with their bonuses; Cabinet the billed spend of an advertising cabinet whose
// money the money documents already hold, shown beside and never counted again.
type AdvertisingTotals struct {
	Spent          int64
	WithoutProduct int64
	Bonus          int64
	Cabinet        int64
}

// Record is one record of a marketplace's sales: Product is the matched product it belongs to (Plan 9's one rule), Day
// its day (YYYY-MM-DD), its amounts for its units in kopecks, each nil when the marketplace does not give it. NeedsFile says its
// marketplace gives its money only in a file the owner loads (Plan 16, Мегамаркет): a sale of it no loaded document made final is
// not covered — its revenue counts, preliminary, and its payout and profit wait for the report.
type Record struct {
	Account         int64
	Marketplace     string
	Kind            string
	Order           string
	Product         string
	Units           int
	Day             string
	Revenue         *int64
	Payout          *int64
	PayoutWorkedOut bool
	Charges         []Charge
	Currency        string
	Final           bool
	Test            bool
	Waiting         bool
	NeedsFile       bool
}

// Coverage is how far the loaded reports cover a group's sales whose money comes only in a file (Plan 16): Counted, the sales its
// profit counts (with a payout, of every marketplace of the group); Uncovered, the sales no loaded report covers yet, whose profit
// is not counted and never worked out; Since, the day of the oldest of them (YYYY-MM-DD). It is nil for a group without such sales.
type Coverage struct {
	Counted   int
	Uncovered int
	Since     string
}

// DayPrice is a cost price of one unit from a day on.
type DayPrice struct {
	From  string
	Price int64
}

// CostPrice is a matched product's cost prices, by the day each starts on. Different holds the prices of products that
// joined into this one with different prices: the product then counts as one without a cost price.
type CostPrice struct {
	Prices    []DayPrice
	Different []int64
}

// Tax is the owner's tax: Rate in hundredths of a percent (700 is 7.00 %), Base OfRevenue or OfProfit. A rate of 0 with
// no base is no tax.
type Tax struct {
	Rate int64
	Base string
}

// Input is a period: its records (Records), the sales of its returns' orders whatever their day (Sales: a return that
// carries no amounts takes back its sale's), the charges beyond the payouts of its days (Beyond), the cost prices by matched
// product and the tax.
type Input struct {
	Records     []Record
	Sales       []Record
	Beyond      []Beyond
	Advertising []Advertising
	Prices      map[string]CostPrice
	Tax         Tax
}

// Totals are the numbers of a group: units sold, returned and refused; revenue, payout and the charges by kind; the cost;
// the products without a cost price (WithoutCost) or with different ones (Different); the records left out of the
// revenue (NoRevenue) or the payout and the profit (NoPayout) because the marketplace did not give their amount, and the
// returns whose sale was not read (NoSale); the records in another currency by currency; profit, the tax's share and
// profit after tax — nil when not counted; Preliminary when any amount is a quick one, Final when any amount is a money
// document's, PayoutWorkedOut when a payout was worked out by the wyo server. Beyond are the charges beyond the payouts by
// kind, BeyondTotal their sum and WithoutProduct the part of it no product's (Plan 11). Advertising is the group's
// advertising (Plan 12), counted inside Beyond and BeyondTotal, the cabinet's shown beside them.
type Totals struct {
	Sold, Returned, Refused int
	Revenue, Payout         int64
	Charges                 []Charge
	Beyond                  []Charge
	BeyondTotal             int64
	WithoutProduct          int64
	Cost                    int64
	WithoutCost, Different  int
	NoRevenue, NoPayout     int
	NoSale                  int
	OtherCurrency           map[string]int
	Profit, Tax, AfterTax   *int64
	Preliminary             bool
	Final                   bool
	PayoutWorkedOut         bool
	Advertising             AdvertisingTotals
	Coverage                *Coverage
}

// Result is a period counted: the whole business, each marketplace by its code, each account, each matched product and
// each product at each marketplace, and the matched products sold without a cost price, in order.
type Result struct {
	Business            Totals
	Marketplaces        map[string]Totals
	Accounts            map[int64]Totals
	Products            map[string]Totals
	ProductMarketplaces map[string]map[string]Totals
	WithoutCost         []string
}

// productAt names a product at a marketplace.
type productAt struct{ product, marketplace string }

func (p productAt) String() string { return p.product + "\x00" + p.marketplace }

// group is a Totals being counted, with the products it holds, and how far the loaded reports cover its sales (Coverage):
// whether it holds a sale whose money comes in a file, its sales counted with a payout, and its sales not covered.
type group struct {
	t        Totals
	products map[string]bool

	fileSales bool
	counted   int
	uncovered int
	since     string
}

// Count counts a period. A test record and a waiting one are counted nowhere; a refusal only as refused; a record in
// another currency than the rouble only by its currency. A sale adds its units, its amounts and its units' cost at the
// price of its day (the first price for a day before it); a return takes back its units, its own amounts or, when it has
// none, its sale's for its units, and its units' cost at its sale's day. A record without its payout is left out of the
// payout and the profit. A charge beyond the payouts counts in its account's, its marketplace's and the business's groups,
// and in its product's when it has one. Profit is payout minus the charges beyond it minus cost, counted only when every
// product of the group sold has one cost price.
// The tax is counted once for the business and shared out in proportion to revenue (or to profit above zero), so the
// shares add up to it.
func Count(in Input) Result {
	business := &group{products: map[string]bool{}}
	markets, accounts, products := map[string]*group{}, map[int64]*group{}, map[string]*group{}
	places := map[productAt]*group{}

	for _, r := range in.Records {
		groups := []*group{
			business, of(markets, r.Marketplace), of(accounts, r.Account), of(products, r.Product),
			of(places, productAt{r.Product, r.Marketplace}),
		}
		add(groups, r, in)
	}

	for _, b := range in.Beyond {
		groups := []*group{business, of(markets, b.Marketplace), of(accounts, b.Account)}
		if b.Product != "" {
			groups = append(groups, of(products, b.Product), of(places, productAt{b.Product, b.Marketplace}))
		}

		addBeyond(groups, b)
	}

	for _, a := range in.Advertising {
		account := []*group{business, of(markets, a.Marketplace), of(accounts, a.Account)}

		var product []*group
		if a.Product != "" {
			product = []*group{of(products, a.Product), of(places, productAt{a.Product, a.Marketplace})}
		}

		addAdvertising(account, product, a)
	}

	result := Result{
		Marketplaces: map[string]Totals{}, Accounts: map[int64]Totals{}, Products: map[string]Totals{},
		ProductMarketplaces: map[string]map[string]Totals{},
	}

	byPlace := map[string]*group{}
	for k, g := range places {
		byPlace[k.String()] = g
	}

	for _, g := range append(all(business, markets, accounts, products), sortedGroups(byPlace)...) {
		finish(g, in.Prices)
	}

	share(in.Tax, business, markets, accounts, products)
	shareOut(in.Tax, business.t.Tax, sortedGroups(byPlace))
	afterTax(in.Tax, sortedGroups(byPlace))

	for k, g := range places {
		if result.ProductMarketplaces[k.product] == nil {
			result.ProductMarketplaces[k.product] = map[string]Totals{}
		}

		result.ProductMarketplaces[k.product][k.marketplace] = g.t
	}

	result.Business = business.t
	for k, g := range markets {
		result.Marketplaces[k] = g.t
	}

	for k, g := range accounts {
		result.Accounts[k] = g.t
	}

	for k, g := range products {
		result.Products[k] = g.t
		if g.t.WithoutCost > 0 {
			result.WithoutCost = append(result.WithoutCost, k)
		}
	}

	slices.Sort(result.WithoutCost)

	return result
}

func of[K comparable](m map[K]*group, key K) *group {
	g := m[key]
	if g == nil {
		g = &group{products: map[string]bool{}}
		m[key] = g
	}

	return g
}

func all(business *group, markets map[string]*group, accounts map[int64]*group, products map[string]*group) []*group {
	list := []*group{business}
	for _, g := range markets {
		list = append(list, g)
	}

	for _, g := range accounts {
		list = append(list, g)
	}

	for _, g := range products {
		list = append(list, g)
	}

	return list
}

// amounts are what one record adds to its groups (negative for a return).
type amounts struct {
	revenue, payout *int64
	charges         []Charge
	cost            *int64 // nil: no cost price
}

func add(groups []*group, r Record, in Input) {
	switch {
	case r.Test || r.Waiting:
		return
	case r.Kind == Refused:
		for _, g := range groups {
			g.t.Refused += r.Units
		}

		return
	case r.Currency != Rouble:
		for _, g := range groups {
			if g.t.OtherCurrency == nil {
				g.t.OtherCurrency = map[string]int{}
			}

			g.t.OtherCurrency[r.Currency]++
		}

		return
	}

	if r.NeedsFile && r.Kind == Sold && !r.Final {
		uncovered(groups, r)

		return
	}

	a, ok := recordAmounts(r, in)

	for _, g := range groups {
		g.fileSales = g.fileSales || r.NeedsFile
		g.t.Preliminary = g.t.Preliminary || !r.Final
		g.t.Final = g.t.Final || r.Final
		g.t.PayoutWorkedOut = g.t.PayoutWorkedOut || r.PayoutWorkedOut

		if r.Kind == Sold {
			g.t.Sold += r.Units
		} else {
			g.t.Returned += r.Units
		}

		if !ok {
			g.t.NoSale++

			continue
		}

		addAmounts(g, r, a)
	}
}

func addAmounts(g *group, r Record, a amounts) {
	if a.revenue == nil {
		g.t.NoRevenue++
	} else {
		g.t.Revenue += *a.revenue
	}

	if a.payout == nil {
		g.t.NoPayout++

		return
	}

	g.t.Payout += *a.payout
	if r.Kind == Sold {
		g.counted++
	}

	for _, c := range a.charges {
		g.t.Charges = addCharge(g.t.Charges, c)

		if c.Group == AdvertisingGroup {
			g.t.Advertising.Spent += c.Amount
		}
	}

	g.products[r.Product] = true

	if a.cost != nil {
		g.t.Cost += *a.cost
	}
}

// addBeyond adds a charge beyond the payouts to its groups; one in another currency than the rouble only by its currency.
func addBeyond(groups []*group, b Beyond) {
	for _, g := range groups {
		if b.Currency != Rouble {
			if g.t.OtherCurrency == nil {
				g.t.OtherCurrency = map[string]int{}
			}

			g.t.OtherCurrency[b.Currency]++

			continue
		}

		g.t.Final = true
		g.t.Beyond = addCharge(g.t.Beyond, Charge{Kind: b.Kind, Group: b.Group, Amount: b.Amount})
		g.t.BeyondTotal += b.Amount

		if b.Product == "" {
			g.t.WithoutProduct += b.Amount
		}

		if b.Group == AdvertisingGroup {
			g.t.Advertising.Spent += b.Amount
			g.t.Advertising.Bonus += b.Bonus

			if b.Product == "" {
				g.t.Advertising.WithoutProduct += b.Amount
			}
		}
	}
}

// addAdvertising adds an amount of advertising spend by the one rule against counting it twice (Plan 12, section E): the
// money of advertising is counted from the money documents wherever they hold it, else from the billed spend. So a billed
// amount counted is a charge of the group advertising of its account's groups — none of a product's — and the part of it
// no product's until the attributed amounts take theirs; a billed amount not counted is only shown beside (Cabinet); and an
// attributed amount is a charge of its product's groups only, never adding money to its account's, and takes its part out of
// what is no product's when its account's billed spend is counted.
func addAdvertising(account, product []*group, a Advertising) {
	if a.Currency != Rouble {
		for _, g := range append(account, product...) {
			if g.t.OtherCurrency == nil {
				g.t.OtherCurrency = map[string]int{}
			}

			g.t.OtherCurrency[a.Currency]++
		}

		return
	}

	charge := Charge{Kind: AdvertisingAccountKind, Group: AdvertisingGroup, Amount: a.Amount}

	switch {
	case a.Role == Billed && a.Counted:
		for _, g := range account {
			g.t.Final = true
			g.t.Beyond = addCharge(g.t.Beyond, charge)
			g.t.BeyondTotal += a.Amount
			g.t.WithoutProduct += a.Amount
			g.t.Advertising.Spent += a.Amount
			g.t.Advertising.WithoutProduct += a.Amount
			g.t.Advertising.Bonus += a.Bonus
		}
	case a.Role == Billed:
		for _, g := range account {
			g.t.Advertising.Cabinet += a.Amount
		}
	case a.Role == Attributed && len(product) > 0:
		for _, g := range product {
			g.t.Final = true
			g.t.Beyond = addCharge(g.t.Beyond, charge)
			g.t.BeyondTotal += a.Amount
			g.t.Advertising.Spent += a.Amount
			g.t.Advertising.Bonus += a.Bonus
		}

		if a.Counted {
			for _, g := range account {
				g.t.WithoutProduct -= a.Amount
				g.t.Advertising.WithoutProduct -= a.Amount
			}
		}
	}
}

func addCharge(list []Charge, c Charge) []Charge {
	for i := range list {
		if list[i].Kind == c.Kind && list[i].Group == c.Group {
			list[i].Amount += c.Amount

			return list
		}
	}

	return append(list, c)
}

// recordAmounts gives what a record adds: a sale its own amounts and cost; a return its own amounts or its sale's for its
// units, taken back, and its units' cost at its sale's day. It is false for a return without amounts whose sale was
// not read.
func recordAmounts(r Record, in Input) (amounts, bool) {
	if r.Kind == Sold {
		return amounts{revenue: r.Revenue, payout: r.Payout, charges: r.Charges, cost: CostOf(in.Prices[r.Product], r.Day, r.Units)}, true
	}

	sold, found := saleOf(r, in)
	day := r.Day

	if found {
		day = sold.Day
	}

	a := amounts{revenue: r.Revenue, payout: r.Payout, charges: r.Charges, cost: CostOf(in.Prices[r.Product], day, r.Units)}

	if r.Revenue == nil && r.Payout == nil {
		if !found || sold.Units == 0 {
			return amounts{}, false
		}

		a.revenue, a.payout = part(sold.Revenue, r.Units, sold.Units), part(sold.Payout, r.Units, sold.Units)
		a.charges = nil

		for _, c := range sold.Charges {
			a.charges = append(a.charges, Charge{Kind: c.Kind, Group: c.Group, Amount: c.Amount * int64(r.Units) / int64(sold.Units)})
		}
	}

	return negative(a), true
}

// saleOf finds the sale a return belongs to: the sale of the same account, order and product, among the period's
// records and then among the sales given for the returns.
func saleOf(r Record, in Input) (Record, bool) {
	for _, list := range [][]Record{in.Records, in.Sales} {
		for _, s := range list {
			if s.Kind == Sold && s.Account == r.Account && s.Order == r.Order && s.Product == r.Product && r.Order != "" {
				return s, true
			}
		}
	}

	return Record{}, false
}

// part is an amount of whole units for some of them: amount × units ÷ of, rounded towards zero.
func part(amount *int64, units, of int) *int64 {
	if amount == nil {
		return nil
	}

	v := *amount * int64(units) / int64(of)

	return &v
}

func negative(a amounts) amounts {
	neg := func(v *int64) *int64 {
		if v == nil {
			return nil
		}

		n := -*v

		return &n
	}

	a.revenue, a.payout, a.cost = neg(a.revenue), neg(a.payout), neg(a.cost)

	charges := make([]Charge, 0, len(a.charges))
	for _, c := range a.charges {
		charges = append(charges, Charge{Kind: c.Kind, Group: c.Group, Amount: -c.Amount})
	}

	a.charges = charges

	return a
}

// CostOf is the cost of units on a day: the price that starts on or before the day, or the first price for a day before
// every price; nil when the product has no one price.
func CostOf(c CostPrice, day string, units int) *int64 {
	if len(c.Different) > 0 || len(c.Prices) == 0 {
		return nil
	}

	list := slices.Clone(c.Prices)
	sort.Slice(list, func(i, j int) bool { return list[i].From < list[j].From })

	price := list[0].Price
	for _, p := range list {
		if p.From <= day {
			price = p.Price
		}
	}

	cost := price * int64(units)

	return &cost
}

// finish counts a group's products without a cost price and its profit.
// uncovered adds a sale no loaded report covers: its units and its revenue, preliminary, and nothing of its payout.
func uncovered(groups []*group, r Record) {
	for _, g := range groups {
		g.fileSales = true
		g.uncovered++
		g.t.Sold += r.Units
		g.t.Preliminary = true

		if r.Revenue != nil {
			g.t.Revenue += *r.Revenue
		}

		if g.since == "" || r.Day < g.since {
			g.since = r.Day
		}
	}
}

func finish(g *group, prices map[string]CostPrice) {
	for p := range g.products {
		c := prices[p]

		switch {
		case len(c.Different) > 0:
			g.t.Different++
		case len(c.Prices) == 0:
			g.t.WithoutCost++
		}
	}

	if g.fileSales {
		g.t.Coverage = &Coverage{Counted: g.counted, Uncovered: g.uncovered, Since: g.since}
	}

	// A group whose sales no loaded report covers has no profit to count: it is not worked out from the revenue.
	if g.t.WithoutCost == 0 && g.t.Different == 0 && (g.uncovered == 0 || g.counted > 0) {
		p := g.t.Payout - g.t.BeyondTotal - g.t.Cost
		g.t.Profit = &p
	}
}

// share counts the business's tax and gives each group of a kind its share; then each group's profit after tax.
func share(tax Tax, business *group, markets map[string]*group, accounts map[int64]*group, products map[string]*group) {
	total := businessTax(tax, business.t)
	business.t.Tax = total

	shareOut(tax, total, sortedGroups(markets))
	shareOut(tax, total, sortedGroups(accounts))
	shareOut(tax, total, sortedGroups(products))
	afterTax(tax, all(business, markets, accounts, products))
}

// afterTax counts each group's profit after its share of the tax: its profit when no tax is set.
func afterTax(tax Tax, groups []*group) {
	for _, g := range groups {
		switch {
		case g.t.Profit == nil:
		case g.t.Tax == nil && tax.Base == "":
			after := *g.t.Profit
			g.t.AfterTax = &after
		case g.t.Tax != nil:
			after := *g.t.Profit - *g.t.Tax
			g.t.AfterTax = &after
		}
	}
}

func businessTax(tax Tax, t Totals) *int64 {
	var base int64

	switch tax.Base {
	case OfRevenue:
		base = t.Revenue
	case OfProfit:
		if t.Profit == nil {
			return nil
		}

		base = max(*t.Profit, 0)
	default:
		return nil
	}

	v := (base*tax.Rate + 5000) / 10000 // half a kopeck and more is a kopeck

	return &v
}

func sortedGroups[K int64 | string](m map[K]*group) []*group {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}

	slices.Sort(keys)

	out := make([]*group, 0, len(keys))
	for _, k := range keys {
		out = append(out, m[k])
	}

	return out
}

// shareOut gives each group its share of the tax in proportion to its revenue, or to its profit above zero: the whole
// kopecks of each share first, then one kopeck more to the shares with the largest remainders, so the shares add up
// to the tax (money.Split; a revenue or a profit below zero weighs nothing). A group whose profit is not counted gets no share of a
// tax of profit.
func shareOut(tax Tax, total *int64, groups []*group) {
	if total == nil {
		return
	}

	weights := make([]int64, len(groups))

	for i, g := range groups {
		switch {
		case tax.Base == OfRevenue:
			weights[i] = g.t.Revenue
		case g.t.Profit != nil:
			weights[i] = *g.t.Profit
		}
	}

	shares := money.Split(*total, weights)

	for i, g := range groups {
		if tax.Base == OfProfit && g.t.Profit == nil {
			continue
		}

		v := shares[i]
		g.t.Tax = &v
	}
}
