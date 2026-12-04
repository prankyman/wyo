package httpapi

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/prankyman/wyo/internal/httpapi/gen"
	"github.com/prankyman/wyo/internal/refusal"
	"github.com/prankyman/wyo/internal/stock"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/sync"
)

// stockData reads what the page «Остатки» is made of.
func (a *api) stockData(ctx context.Context) (stock.Data, error) {
	q := a.deps.Store.Read()

	d, err := stock.Load(ctx, q)
	if err != nil {
		return d, err
	}

	// Plan 14: the units of the deliveries on their way, added to their warehouses' rows («едет на этот склад»).
	deliveries, err := q.Deliveries(ctx)
	if err != nil {
		return d, err
	}

	return stock.WithDeliveries(d, deliveries, a.deps.Zone.Today(a.deps.Clock.Now()), a.deps.Zone.Location()), nil
}

func placeBody(p stock.Place) gen.StockPlace {
	cols := make([]gen.StockColumn, 0, len(p.Columns))
	for _, c := range p.Columns {
		cols = append(cols, gen.StockColumn(c))
	}

	body := gen.StockPlace{
		Id: p.ID, AccountId: p.AccountID, AccountName: p.AccountName, Marketplace: p.Marketplace, Own: p.Own, Warehouse: p.Warehouse,
		WarehouseName: p.WarehouseName, SellerDelivers: p.SellerDelivers, Columns: cols, Products: p.Products, Available: p.Available,
	}

	if p.GroupName != "" {
		body.GroupName = &p.GroupName
	}

	if p.RealID != 0 {
		body.RealId, body.RealName = &p.RealID, &p.RealName
	}

	if !p.ReadAt.IsZero() {
		body.ReadAt = moment(p.ReadAt.UTC())
	}

	if p.NotGiven {
		body.NotGiven = &p.NotGiven
	}

	return body
}

func numbersBody(row store.StockRow) gen.StockNumbers {
	other := make([]gen.StockWord, 0, len(row.Other))
	for w, n := range row.Other {
		other = append(other, gen.StockWord{Count: n, Word: w})
	}

	slices.SortFunc(other, func(a, b gen.StockWord) int { return strings.Compare(a.Word, b.Word) })

	return gen.StockNumbers{
		Available: row.Available, Reserved: row.Reserved, Total: row.Total, ToBuyers: row.ToBuyers, FromBuyers: row.FromBuyers,
		OnTheWay: row.OnTheWay, Planned: row.Planned, Other: other,
	}
}

func (a *api) productBody(p store.Product, marketplaceOf map[int64]string) gen.StockProduct {
	body := gen.StockProduct{
		AccountId: p.AccountID, Marketplace: marketplaceOf[p.AccountID], Number: p.Number, Article: p.Article, Name: p.Name,
		Size: p.Size, Barcodes: append([]string{}, p.Barcodes...), Archived: p.Archived, State: text(p.State),
	}

	if p.Card != "" {
		body.Card = &p.Card
	}

	return body
}

func marketplacesOf(accounts []store.Account) map[int64]string {
	out := map[int64]string{}
	for _, acc := range accounts {
		out[acc.ID] = acc.Marketplace
	}

	return out
}

// pageOfList gives the part of a list a page holds, DefaultPageSize a page.
func pageOfList[T any](list []T, page int) []T {
	from := min((page-1)*store.DefaultPageSize, len(list))

	return list[from:min(from+store.DefaultPageSize, len(list))]
}

// ListStockPlaces answers GET /api/v1/stock/places.
func (a *api) ListStockPlaces(w http.ResponseWriter, r *http.Request) {
	d, err := a.stockData(r.Context())
	if err != nil {
		a.fail(w, r, err)

		return
	}

	places := stock.Places(d)
	body := gen.StockPlaceList{Places: make([]gen.StockPlace, 0, len(places)), Refresh: refreshBody(a.deps.Refresher.StockRefreshState())}

	for _, p := range places {
		body.Places = append(body.Places, placeBody(p))
	}

	writeJSON(w, http.StatusOK, body)
}

// ListStockPlaceProducts answers GET /api/v1/stock/places/{place}/products: a place that does not exist is not found.
func (a *api) ListStockPlaceProducts(w http.ResponseWriter, r *http.Request, place string, params gen.ListStockPlaceProductsParams) {
	page, ok := pageOf(params.Page)
	if !ok {
		BadRequest(w, r, nil)

		return
	}

	d, err := a.stockData(r.Context())
	if err != nil {
		a.fail(w, r, err)

		return
	}

	rows, found := stock.PlaceRows(d, place, valueOf(params.Q))
	if !found {
		refusal.Code(w, http.StatusNotFound, "not_found")

		return
	}

	i := slices.IndexFunc(stock.Places(d), func(p stock.Place) bool { return p.ID == place })
	marketplaceOf := marketplacesOf(d.Accounts)
	body := gen.StockPlaceProducts{
		Place: placeBody(stock.Places(d)[i]), Rows: []gen.StockPlaceRow{}, Total: len(rows), Page: page, PageSize: store.DefaultPageSize,
	}

	for _, row := range pageOfList(rows, page) {
		body.Rows = append(body.Rows, gen.StockPlaceRow{Numbers: numbersBody(row.Numbers), Product: a.productBody(row.Product, marketplaceOf)})
	}

	writeJSON(w, http.StatusOK, body)
}

// ListStockProducts answers GET /api/v1/stock/products: the products the one matching rule made one, with their places.
func (a *api) ListStockProducts(w http.ResponseWriter, r *http.Request, params gen.ListStockProductsParams) {
	page, ok := pageOf(params.Page)
	if !ok {
		BadRequest(w, r, nil)

		return
	}

	d, err := a.stockData(r.Context())
	if err != nil {
		a.fail(w, r, err)

		return
	}

	matched := stock.Products(d, valueOf(params.Q))
	marketplaceOf := marketplacesOf(d.Accounts)
	body := gen.StockProductList{Products: []gen.StockMatchedProduct{}, Total: len(matched), Page: page, PageSize: store.DefaultPageSize}

	for _, m := range pageOfList(matched, page) {
		item := gen.StockMatchedProduct{Available: m.Available, Places: []gen.StockPlacedNumbers{}}
		for _, p := range m.Products {
			item.Products = append(item.Products, a.productBody(p, marketplaceOf))
		}

		for _, pl := range m.Places {
			item.Places = append(item.Places, gen.StockPlacedNumbers{Place: placeBody(pl.Place), Numbers: numbersBody(pl.Numbers)})
		}

		if len(m.Reals) > 0 {
			reals := make([]gen.StockRealNumbers, 0, len(m.Reals))
			for _, rn := range m.Reals {
				reals = append(reals, gen.StockRealNumbers{Id: rn.ID, Name: rn.Name, Available: rn.Available, Different: rn.Different})
			}

			item.Reals = &reals
		}

		body.Products = append(body.Products, item)
	}

	writeJSON(w, http.StatusOK, body)
}

// RefreshStock answers POST /api/v1/stock/refresh, as RefreshOrders answers the orders' «Обновить».
func (a *api) RefreshStock(w http.ResponseWriter, r *http.Request) {
	state, err := a.deps.Refresher.RefreshStock(a.deps.Lifetime)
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
