package httpapi

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/prankyman/wyo/internal/httpapi/gen"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/profit"
	"github.com/prankyman/wyo/internal/refusal"
	"github.com/prankyman/wyo/internal/sales"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/sync"
)

// periodDays is how many days a period of «Прибыль» holds when the call names none, and the card of «Обзор» counts.
const periodDays = 30

// days turns a period's dates into its first and last day (YYYY-MM-DD) of the installation's time zone: the last 30
// days, today included, by default.
func (a *api) days(from, to *openapi_types.Date) (string, string) {
	loc := a.deps.Zone.Location()
	today := a.deps.Clock.Now().In(loc)
	last := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, loc)

	if to != nil {
		last = to.Time
	}

	first := last.AddDate(0, 0, -(periodDays - 1))
	if from != nil {
		first = from.Time
	}

	return first.Format(store.DayLayout), last.Format(store.DayLayout)
}

func dateOf(day string) openapi_types.Date {
	t, _ := time.Parse(store.DayLayout, day) // the days are the wyo server's own

	return openapi_types.Date{Time: t}
}

// tax is the owner's tax for the profit function: none while the rate is 0.
func (a *api) tax(ctx context.Context) (profit.Tax, int, string, error) {
	rate, base, err := a.deps.Settings.Tax(ctx)
	if err != nil || rate == 0 {
		return profit.Tax{}, rate, base, err
	}

	return profit.Tax{Rate: int64(rate), Base: base}, rate, base, nil
}

// counted reads and counts a period.
func (a *api) counted(ctx context.Context, from, to string) (sales.Data, sales.Counted, error) {
	tax, _, _, err := a.tax(ctx)
	if err != nil {
		return sales.Data{}, sales.Counted{}, err
	}

	d, err := sales.Read(ctx, a.deps.Store.Read(), from, to, tax, a.advertisingRules())
	if err != nil {
		return d, sales.Counted{}, err
	}

	d.FileMoney = a.fileMoney()

	return d, sales.Count(d), nil
}

// fileMoney are the marketplaces whose money comes only in a file the owner loads (Plan 16): their adapters claim money.file.
func (a *api) fileMoney() map[string]bool {
	out := map[string]bool{}

	for _, adapter := range a.deps.Marketplaces.All() {
		if d := adapter.Describe(); d.Supports(marketplace.MoneyFile) {
			out[d.Code] = true
		}
	}

	return out
}

// advertisingRules are the marketplaces' rules of advertising, from their adapters' descriptions (Plan 12).
func (a *api) advertisingRules() map[string]sales.AdvertisingRule {
	rules := map[string]sales.AdvertisingRule{}

	for _, adapter := range a.deps.Marketplaces.All() {
		d := adapter.Describe()
		rules[d.Code] = sales.AdvertisingRule{InMoneyDocument: d.Advertising.InMoneyDocument, Kinds: d.Advertising.Kinds}
	}

	return rules
}

func totalsBody(t profit.Totals) gen.ProfitTotals {
	body := gen.ProfitTotals{
		Sold: t.Sold, Returned: t.Returned, Refused: t.Refused, Revenue: t.Revenue, Payout: t.Payout, Charges: amountsBody(t.Charges),
		Cost: t.Cost, WithoutCost: t.WithoutCost, Different: t.Different, NoRevenue: t.NoRevenue, NoPayout: t.NoPayout, NoSale: t.NoSale,
		OtherCurrency: []gen.CurrencyCount{}, Profit: t.Profit, Tax: t.Tax, AfterTax: t.AfterTax, Preliminary: t.Preliminary,
		PayoutWorkedOut: t.PayoutWorkedOut, Final: t.Final, Beyond: amountsBody(t.Beyond), BeyondTotal: t.BeyondTotal,
		WithoutProduct: t.WithoutProduct, Advertising: advertisingBody(t.Advertising), Coverage: coverageBody(t.Coverage),
	}

	for c, n := range t.OtherCurrency {
		body.OtherCurrency = append(body.OtherCurrency, gen.CurrencyCount{Currency: c, Count: n})
	}

	slices.SortFunc(body.OtherCurrency, func(a, b gen.CurrencyCount) int { return strings.Compare(a.Currency, b.Currency) })

	return body
}

// coverageBody is how far the loaded reports cover a group's sales (Plan 16); nil for a group without sales that need them.
func coverageBody(c *profit.Coverage) *gen.ProfitCoverage {
	if c == nil {
		return nil
	}

	body := &gen.ProfitCoverage{Counted: c.Counted, Uncovered: c.Uncovered}
	if c.Since != "" {
		since := dateOf(c.Since)
		body.Since = &since
	}

	return body
}

func amountsBody(list []profit.Charge) []gen.MoneyAmount {
	out := make([]gen.MoneyAmount, 0, len(list))
	for _, c := range list {
		out = append(out, amountBody(c.Kind, c.Amount, c.Group))
	}

	return out
}

// amountBody is one amount in the marketplace's words with the wyo server's kind of it, when known.
func amountBody(kind string, amount int64, group string) gen.MoneyAmount {
	body := gen.MoneyAmount{Kind: kind, Amount: amount}
	if g := gen.ChargeGroup(group); g.Valid() {
		body.Group = &g
	}

	return body
}

// readsMoney says whether an account's money documents are read: its adapter claims money.read and is capable of it.
func (a *api) readsMoney(acc store.Account) bool {
	adapter, ok := a.deps.Marketplaces.Get(acc.Marketplace)

	return ok && adapter.Describe().Supports(marketplace.MoneyRead) && adapter.Capable(marketplace.MoneyRead, acc.Test)
}

// moneyReading says how far an account's money documents have been read.
func (a *api) moneyReading(ctx context.Context, acc store.Account) (gen.MoneyReading, error) {
	h, err := a.deps.Refresher.MoneyHistory(ctx, acc.ID)
	if err != nil {
		return gen.MoneyReading{}, err
	}

	body := gen.MoneyReading{
		AccountId: acc.ID, AccountName: acc.Name, Marketplace: acc.Marketplace, Reads: a.readsMoney(acc), ReadAt: moment(h.ReadAt),
		HistoryBegun: h.Begun, HistoryLeft: h.Left, HistoryDone: h.Done,
	}

	if h.Stopped != nil {
		body.HistoryStoppedCode, body.HistoryStoppedText = text(h.Stopped.Code), text(h.Stopped.Text)
	}

	if !a.fileMoney()[acc.Marketplace] {
		return body, nil
	}

	files, err := a.deps.Store.Read().LoadedFilesOfAccount(ctx, acc.ID)
	if err != nil {
		return body, err
	}

	loads := true
	body.LoadsFile, body.FilesLoaded = &loads, &files.Loaded

	if files.LastPaid != "" {
		paid := dateOf(files.LastPaid)
		body.LastFilePaid = &paid
	}

	return body, nil
}

// chargeNames are the marketplaces' own names of the kinds of charge their documents name by numbers, one per marketplace
// and number.
func (a *api) chargeNames(ctx context.Context, accounts []store.Account) ([]gen.ChargeName, error) {
	names, err := a.deps.Store.Read().MarketplaceNames(ctx)
	if err != nil {
		return nil, err
	}

	codes := codesOf(accounts)
	out := []gen.ChargeName{}

	for _, n := range names {
		code := codes[n.AccountID]
		if code == "" || slices.ContainsFunc(out, func(c gen.ChargeName) bool { return c.Marketplace == code && c.Number == n.Number }) {
			continue
		}

		out = append(out, gen.ChargeName{Marketplace: code, Number: n.Number, Name: n.Name, Description: n.Description})
	}

	return out, nil
}

// readsSales says whether an account's sales are read: its adapter claims sales.read and is capable of it with its key.
func (a *api) readsSales(acc store.Account) bool {
	adapter, ok := a.deps.Marketplaces.Get(acc.Marketplace)

	return ok && adapter.Describe().Supports(marketplace.SalesRead) && adapter.Capable(marketplace.SalesRead, acc.Test)
}

// GetProfit answers GET /api/v1/profit.
func (a *api) GetProfit(w http.ResponseWriter, r *http.Request, params gen.GetProfitParams) {
	ctx := r.Context()
	from, to := a.days(params.From, params.To)

	d, c, err := a.counted(ctx, from, to)
	if err != nil {
		a.fail(w, r, err)

		return
	}

	_, rate, base, err := a.tax(ctx)
	if err != nil {
		a.fail(w, r, err)

		return
	}

	body := gen.ProfitAnswer{
		From: dateOf(from), To: dateOf(to), Business: totalsBody(c.Result.Business), Marketplaces: []gen.ProfitMarketplace{},
		TaxRate: rate, TaxBase: gen.TaxBase(base), Readings: []gen.SalesReading{}, Refresh: refreshBody(a.deps.Refresher.SalesRefreshState()),
		MoneyReadings: []gen.MoneyReading{}, AdvertisingReadings: []gen.AdvertisingReading{},
	}

	if body.ChargeNames, err = a.chargeNames(ctx, d.Accounts); err != nil {
		a.fail(w, r, err)

		return
	}

	for _, acc := range d.Accounts {
		i := slices.IndexFunc(body.Marketplaces, func(m gen.ProfitMarketplace) bool { return m.Marketplace == acc.Marketplace })
		if i < 0 {
			body.Marketplaces = append(body.Marketplaces, gen.ProfitMarketplace{
				Marketplace: acc.Marketplace, Totals: totalsBody(c.Result.Marketplaces[acc.Marketplace]), Accounts: []gen.ProfitAccount{},
			})
			i = len(body.Marketplaces) - 1
		}

		body.Marketplaces[i].Accounts = append(body.Marketplaces[i].Accounts, gen.ProfitAccount{
			AccountId: acc.ID, AccountName: acc.Name, Totals: totalsBody(c.Result.Accounts[acc.ID]),
		})

		reading, err := a.reading(ctx, acc)
		if err != nil {
			a.fail(w, r, err)

			return
		}

		body.Readings = append(body.Readings, reading)

		money, err := a.moneyReading(ctx, acc)
		if err != nil {
			a.fail(w, r, err)

			return
		}

		body.MoneyReadings = append(body.MoneyReadings, money)

		advertising, err := a.advertisingReading(ctx, acc)
		if err != nil {
			a.fail(w, r, err)

			return
		}

		body.AdvertisingReadings = append(body.AdvertisingReadings, advertising)
	}

	writeJSON(w, http.StatusOK, body)
}

// reading says how far an account's sales have been read.
func (a *api) reading(ctx context.Context, acc store.Account) (gen.SalesReading, error) {
	n, err := a.deps.Store.Read().CountSalesOfAccount(ctx, acc.ID)
	if err != nil {
		return gen.SalesReading{}, err
	}

	h, err := a.deps.Refresher.SalesHistory(ctx, acc.ID)
	if err != nil {
		return gen.SalesReading{}, err
	}

	body := gen.SalesReading{
		AccountId: acc.ID, AccountName: acc.Name, Marketplace: acc.Marketplace, Reads: a.readsSales(acc), Read: n > 0, HistoryDone: h.Done,
		HistoryReadBackTo: moment(h.ReadBackTo),
	}

	if h.Stopped != nil {
		body.HistoryStoppedCode, body.HistoryStoppedText = text(h.Stopped.Code), text(h.Stopped.Text)
	}

	return body, nil
}

// costPriceBody is a product with its cost prices: a catalogue product, or one only a record names (first).
func costPriceBody(c sales.Catalogue, kept []store.CostPrice, id string, named store.Sale, codes map[int64]string) gen.CostPriceProduct {
	keys := c.KeysOf(id)
	history, different := sales.HistoryOf(kept, keys)

	body := gen.CostPriceProduct{
		Id: id, Barcodes: []string{}, Marketplaces: []string{}, History: []gen.CostPriceEntry{}, Different: different, CanKeep: len(keys) > 0,
	}

	if body.Different == nil {
		body.Different = []int64{}
	}

	if p, ok := c.Product(id); ok {
		body.Article, body.Name, body.Barcodes = p.Article, p.Name, words(p.Barcodes)
		for _, m := range p.Members {
			if code := codes[m.AccountID]; !slices.Contains(body.Marketplaces, code) {
				body.Marketplaces = append(body.Marketplaces, code)
			}
		}
	} else {
		body.Article, body.Name = named.Article, named.Name
		if named.Barcode != "" {
			body.Barcodes = []string{named.Barcode}
		}

		if code := codes[named.AccountID]; code != "" {
			body.Marketplaces = []string{code}
		}
	}

	for _, p := range history {
		body.History = append(body.History, gen.CostPriceEntry{From: dateOf(p.StartsOn), Price: p.Price, Source: gen.CostPriceEntrySource(p.Source)})
	}

	return body
}

func codesOf(accounts []store.Account) map[int64]string {
	codes := map[int64]string{}
	for _, acc := range accounts {
		codes[acc.ID] = acc.Marketplace
	}

	return codes
}

// found says whether a product answers a search: a part of its article, name or a barcode, case ignored.
func found(p gen.CostPriceProduct, q string) bool {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return true
	}

	return strings.Contains(strings.ToLower(p.Article), q) || strings.Contains(strings.ToLower(p.Name), q) ||
		slices.ContainsFunc(p.Barcodes, func(b string) bool { return strings.Contains(b, q) })
}

// byArticle orders products by article, then name, then id.
func byArticle(a, b gen.CostPriceProduct) int {
	return cmp.Or(strings.Compare(strings.ToLower(a.Article), strings.ToLower(b.Article)), strings.Compare(a.Name, b.Name), strings.Compare(a.Id, b.Id))
}

// ListProfitProducts answers GET /api/v1/profit/products.
func (a *api) ListProfitProducts(w http.ResponseWriter, r *http.Request, params gen.ListProfitProductsParams) {
	page, ok := pageOf(params.Page)
	if !ok || (params.Filter != nil && !params.Filter.Valid()) {
		BadRequest(w, r, nil)

		return
	}

	from, to := a.days(params.From, params.To)

	d, c, err := a.counted(r.Context(), from, to)
	if err != nil {
		a.fail(w, r, err)

		return
	}

	named := map[string]store.Sale{}
	for _, s := range d.Records {
		if id := c.Catalogue.Find(s); named[id].Number == "" {
			named[id] = s
		}
	}

	filter := gen.Sold
	if params.Filter != nil {
		filter = *params.Filter
	}

	ids := a.productIDs(c, filter)
	codes := codesOf(d.Accounts)

	list := make([]gen.CostPriceProduct, 0, len(ids))
	for _, id := range ids {
		if p := costPriceBody(c.Catalogue, d.Prices, id, named[id], codes); found(p, valueOf(params.Q)) {
			list = append(list, p)
		}
	}

	slices.SortFunc(list, byArticle)

	marketplaceOf := marketplacesOf(d.Accounts)
	body := gen.ProfitProductList{Products: []gen.ProfitProduct{}, Total: len(list), Page: page, PageSize: store.DefaultPageSize}

	if body.ChargeNames, err = a.chargeNames(r.Context(), d.Accounts); err != nil {
		a.fail(w, r, err)

		return
	}

	for _, p := range pageOfList(list, page) {
		item := gen.ProfitProduct{Product: p, Totals: totalsBody(c.Result.Products[p.Id]), Products: []gen.StockProduct{}, Marketplaces: []gen.ProfitPlaceTotals{}}

		if m, ok := c.Catalogue.Product(p.Id); ok {
			for _, member := range m.Members {
				item.Products = append(item.Products, a.productBody(member, marketplaceOf))
			}
		}

		for code, t := range c.Result.ProductMarketplaces[p.Id] {
			item.Marketplaces = append(item.Marketplaces, gen.ProfitPlaceTotals{Marketplace: code, Totals: totalsBody(t)})
		}

		slices.SortFunc(item.Marketplaces, func(a, b gen.ProfitPlaceTotals) int { return strings.Compare(a.Marketplace, b.Marketplace) })
		body.Products = append(body.Products, item)
	}

	writeJSON(w, http.StatusOK, body)
}

// productIDs are the products a filter lists: the ones the period's records name, every product of the catalogue too,
// or the ones sold without one cost price.
func (a *api) productIDs(c sales.Counted, filter gen.ListProfitProductsParamsFilter) []string {
	var ids []string

	switch filter {
	case gen.WithoutCost:
		for id, t := range c.Result.Products {
			if t.WithoutCost > 0 || t.Different > 0 {
				ids = append(ids, id)
			}
		}
	case gen.All:
		for _, p := range c.Catalogue.Products() {
			ids = append(ids, p.ID)
		}

		fallthrough
	case gen.Sold:
		for id := range c.Result.Products {
			if !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
	}

	return ids
}

// GetOverviewSales answers GET /api/v1/overview/sales: the last 30 days.
func (a *api) GetOverviewSales(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	from, to := a.days(nil, nil)

	d, c, err := a.counted(ctx, from, to)
	if err != nil {
		a.fail(w, r, err)

		return
	}

	b := c.Result.Business
	body := gen.SalesOverview{
		From: dateOf(from), To: dateOf(to), Sold: b.Sold, Revenue: b.Revenue, Profit: b.Profit, WithoutCost: b.WithoutCost,
		Different: b.Different, Preliminary: b.Preliminary, Coverage: coverageBody(b.Coverage),
	}

	for _, acc := range d.Accounts {
		body.Reads = body.Reads || a.readsSales(acc)

		n, err := a.deps.Store.Read().CountSalesOfAccount(ctx, acc.ID)
		if err != nil {
			a.fail(w, r, err)

			return
		}

		body.Read = body.Read || n > 0
	}

	writeJSON(w, http.StatusOK, body)
}

// RefreshSales answers POST /api/v1/sales/refresh, as RefreshStock answers the stock's «Обновить».
func (a *api) RefreshSales(w http.ResponseWriter, r *http.Request) {
	state, err := a.deps.Refresher.RefreshSales(a.deps.Lifetime)
	if errors.Is(err, sync.ErrTooSoon) {
		refusal.Write(w, http.StatusTooManyRequests, refusal.Error{
			Code: "too_soon", Params: map[string]any{"nextAllowedAt": state.NextAllowedAt.UTC().Format(time.RFC3339)},
		})

		return
	}

	if err != nil {
		a.fail(w, r, err)

		return
	}

	writeJSON(w, http.StatusAccepted, refreshBody(state))
}
