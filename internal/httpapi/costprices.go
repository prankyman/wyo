package httpapi

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"github.com/prankyman/wyo/internal/httpapi/gen"
	"github.com/prankyman/wyo/internal/issue"
	"github.com/prankyman/wyo/internal/profit"
	"github.com/prankyman/wyo/internal/refusal"
	"github.com/prankyman/wyo/internal/sales"
	"github.com/prankyman/wyo/internal/store"
)

// catalogue reads the matched products, the accounts and the kept cost prices.
func (a *api) catalogue(ctx context.Context) (sales.Catalogue, []store.Account, []store.CostPrice, error) {
	q := a.deps.Store.Read()

	products, err := q.AllProducts(ctx)
	if err != nil {
		return sales.Catalogue{}, nil, nil, err
	}

	accounts, err := q.Accounts(ctx)
	if err != nil {
		return sales.Catalogue{}, nil, nil, err
	}

	kept, err := q.CostPrices(ctx)

	return sales.NewCatalogue(products), accounts, kept, err
}

// ListCostPrices answers GET /api/v1/cost-prices: every matched product of the catalogue, by article.
func (a *api) ListCostPrices(w http.ResponseWriter, r *http.Request) {
	c, accounts, kept, err := a.catalogue(r.Context())
	if err != nil {
		a.fail(w, r, err)

		return
	}

	codes := codesOf(accounts)
	body := gen.CostPriceList{Products: []gen.CostPriceProduct{}}

	for _, p := range c.Products() {
		body.Products = append(body.Products, costPriceBody(c, kept, p.ID, store.Sale{}, codes))
	}

	slices.SortFunc(body.Products, byArticle)
	writeJSON(w, http.StatusOK, body)
}

// PutCostPrice answers PUT /api/v1/cost-prices: one product's price from a day.
func (a *api) PutCostPrice(w http.ResponseWriter, r *http.Request) {
	var in gen.CostPriceInput
	if !decode(w, r, &in) {
		return
	}

	if in.From.IsZero() || in.Product == "" {
		BadRequest(w, r, nil)

		return
	}

	if in.Price < 0 || in.Price > maxCostPrice {
		a.fail(w, r, &issue.Error{Issues: []issue.Issue{{Path: "price", Code: issue.OutOfRange, Params: map[string]any{"min": 0}}}})

		return
	}

	ctx := r.Context()

	c, accounts, _, err := a.catalogue(ctx)
	if err != nil {
		a.fail(w, r, err)

		return
	}

	keys := c.KeysOf(in.Product)
	if len(keys) == 0 {
		refusal.Code(w, http.StatusNotFound, "not_found")

		return
	}

	err = a.deps.Store.Do(ctx, func(q *store.Queries) error {
		_, err := sales.SavePrice(ctx, q, keys, sales.Price{Price: in.Price, From: in.From.Format(store.DayLayout), Source: sales.Typed}, a.deps.Clock.Now())

		return err
	})
	if err != nil {
		a.fail(w, r, err)

		return
	}

	kept, err := a.deps.Store.Read().CostPrices(ctx)
	if err != nil {
		a.fail(w, r, err)

		return
	}

	named := store.Sale{}
	if kind, value, _ := strings.Cut(in.Product, ":"); kind == "b" {
		named.Barcode = value
	} else {
		named.Article = value
	}

	writeJSON(w, http.StatusOK, costPriceBody(c, kept, in.Product, named, codesOf(accounts)))
}

// maxCostPrice is the largest price of one unit the wyo server keeps: a billion roubles, in kopecks.
const maxCostPrice = 100_000_000_000

// ImportCostPrices answers POST /api/v1/cost-prices/import.
func (a *api) ImportCostPrices(w http.ResponseWriter, r *http.Request) {
	var in gen.CostPriceImport
	if !decode(w, r, &in) {
		return
	}

	if len(in.Rows) > sales.MaxRows {
		BadRequest(w, r, nil)

		return
	}

	ctx := r.Context()

	c, _, _, err := a.catalogue(ctx)
	if err != nil {
		a.fail(w, r, err)

		return
	}

	rows := make([]sales.Row, 0, len(in.Rows))
	for _, row := range in.Rows {
		rows = append(rows, sales.Row{Line: row.Line, Barcodes: row.Barcodes, Article: row.Article, Price: row.Price, From: row.From})
	}

	today := a.deps.Clock.Now().In(a.deps.Location).Format(store.DayLayout)

	var answer sales.ImportAnswer

	err = a.deps.Store.Do(ctx, func(q *store.Queries) error {
		var err error
		answer, err = sales.Import(ctx, q, c, rows, today, a.deps.Clock.Now())

		return err
	})
	if err != nil {
		a.fail(w, r, err)

		return
	}

	body := gen.CostPriceImportAnswer{Saved: answer.Saved, Changed: answer.Changed, Refused: []gen.CostPriceRefusedRow{}}
	for _, refused := range answer.Refused {
		body.Refused = append(body.Refused, gen.CostPriceRefusedRow{
			Line: refused.Line, Code: refused.Code, Barcode: text(refused.Barcode), Article: text(refused.Article),
		})
	}

	writeJSON(w, http.StatusOK, body)
}

// ListSales answers GET /api/v1/sales: the records of a period, newest first.
func (a *api) ListSales(w http.ResponseWriter, r *http.Request, params gen.ListSalesParams) {
	page, ok := pageOf(params.Page)
	if !ok || (params.Kind != nil && !params.Kind.Valid()) {
		BadRequest(w, r, nil)

		return
	}

	ctx := r.Context()
	from, to := a.days(params.From, params.To)

	list, err := a.deps.Store.Read().SalesOfDays(ctx, from, to)
	if err != nil {
		a.fail(w, r, err)

		return
	}

	c, accounts, _, err := a.catalogue(ctx)
	if err != nil {
		a.fail(w, r, err)

		return
	}

	names := map[int64]store.Account{}
	for _, acc := range accounts {
		names[acc.ID] = acc
	}

	var rows []gen.SaleRow

	for _, s := range list {
		row := saleBody(s, c, names[s.AccountID])
		if (params.Kind == nil || row.Kind == *params.Kind) && saleFound(row, c, valueOf(params.Q)) {
			rows = append(rows, row)
		}
	}

	body := gen.SaleList{Sales: []gen.SaleRow{}, Total: len(rows), Page: page, PageSize: store.DefaultPageSize}

	for _, row := range pageOfList(rows, page) {
		if id, ok := a.orderOf(ctx, row.AccountId, row.Order); ok {
			row.OrderId = &id
		}

		body.Sales = append(body.Sales, row)
	}

	writeJSON(w, http.StatusOK, body)
}

// orderOf finds the order a record names: by its number, else by the key the marketplace joins its lists by.
func (a *api) orderOf(ctx context.Context, account int64, number string) (int64, bool) {
	if number == "" {
		return 0, false
	}

	q := a.deps.Store.Read()
	if o, err := q.OrderByNumber(ctx, account, number); err == nil {
		return o.ID, true
	}

	if o, err := q.OrderByJoinKey(ctx, account, number); err == nil {
		return o.ID, true
	}

	return 0, false
}

func saleBody(s store.Sale, c sales.Catalogue, acc store.Account) gen.SaleRow {
	row := gen.SaleRow{
		Id: s.ID, AccountId: s.AccountID, AccountName: acc.Name, Marketplace: acc.Marketplace, Number: s.Number, Kind: gen.SaleKind(s.Kind),
		Order: s.Order, ProductId: c.Find(s), Article: s.Article, Name: s.Name, Barcode: s.Barcode, Size: s.Size, Units: s.Units, At: s.At,
		Revenue: s.Revenue, Payout: s.Payout, PayoutWorkedOut: s.PayoutWorkedOut, BuyerPrice: s.BuyerPrice, Charges: storedAmounts(s.Charges),
		Shown: storedAmounts(s.Shown), Currency: s.Currency, Status: s.Status, Final: s.Final, Waiting: s.Waiting, Test: s.Test,
		RowKind: text(s.RowKind),
	}

	if p, ok := c.Product(row.ProductId); ok {
		if row.Article == "" {
			row.Article = p.Article
		}

		if row.Name == "" {
			row.Name = p.Name
		}
	}

	return row
}

func storedAmounts(list []store.SaleAmount) []gen.MoneyAmount {
	out := make([]gen.MoneyAmount, 0, len(list))
	for _, a := range list {
		out = append(out, amountBody(a.Kind, a.Amount, a.Group))
	}

	return out
}

// saleFound says whether a record answers a search: a part of its article, name, barcode or order number, or of its
// matched product's article, name or barcodes, case ignored.
func saleFound(row gen.SaleRow, c sales.Catalogue, q string) bool {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return true
	}

	for _, word := range []string{row.Article, row.Name, row.Barcode, row.Order} {
		if strings.Contains(strings.ToLower(word), q) {
			return true
		}
	}

	p, ok := c.Product(row.ProductId)

	return ok && found(gen.CostPriceProduct{Article: p.Article, Name: p.Name, Barcodes: p.Barcodes}, q)
}

// orderPayout is «Вам перечислят» of an order: its records counted by the one profit function, each return finding its sale
// by the order and the matched product of the catalogue c, as on «Прибыль»; nil before a sale of it is read.
func (a *api) orderPayout(ctx context.Context, o store.OrderView, c sales.Catalogue) (*gen.OrderPayout, error) {
	q := a.deps.Store.Read()

	list, err := q.SalesOfOrder(ctx, o.AccountID, o.Number)
	if err != nil {
		return nil, err
	}

	if o.JoinKey != "" && o.JoinKey != o.Number {
		more, err := q.SalesOfOrder(ctx, o.AccountID, o.JoinKey)
		if err != nil {
			return nil, err
		}

		list = append(list, more...)
	}

	records := make([]profit.Record, 0, len(list))

	for _, s := range list {
		records = append(records, profit.Record{
			Account: s.AccountID, Kind: s.Kind, Order: s.Order, Product: c.Find(s), Units: s.Units, Day: s.Day, Revenue: s.Revenue,
			Payout: s.Payout, PayoutWorkedOut: s.PayoutWorkedOut, Currency: s.Currency, Final: s.Final, Test: s.Test, Waiting: s.Waiting,
		})
	}

	t := profit.Count(profit.Input{Records: records}).Business
	if t.Sold == 0 {
		return nil, nil //nolint:nilnil // no sale of the order is read yet: «Появится, когда заказ будет продан»
	}

	body := &gen.OrderPayout{Currency: profit.Rouble, Preliminary: t.Preliminary, WorkedOut: t.PayoutWorkedOut, Waiting: t.NoPayout > 0}
	if t.NoPayout == 0 && t.NoSale == 0 {
		body.Amount = &t.Payout
	}

	return body, nil
}
