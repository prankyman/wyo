package megamarket

import (
	"context"
	"net/http"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/megamarket/mmapi/assortment"
)

// stockPage is how many rows one stock/get page asks for (the adapter's choice; the description writes no largest number).
const stockPage = 100

// kindSource is the kind of the stock Мегамаркет calls «Остаток, который передал продавец» (sourceQuantity, MMC D1): shown under
// its own words, never as «Всего», because Мегамаркет does not say how it differs from the available stock.
const kindSource = "sourceQuantity"

// SellerStock implements marketplace.StockReader: stock/get of one place an order named (a DBS warehouse or a C&C shop, by its
// locationId), page by page by lastId (MMC D1). «Доступно» is remainQuantity, «Доступный остаток»; sourceQuantity is kept under
// its own words. A product the answer leaves out has no row there, never 0. A place whose stock Мегамаркет refuses (403 — whether
// a shop's stock is read so is MMC J25) is marketplace.ErrPlaceNotGiven: it stays not read, and the others are read.
func (a *Adapter) SellerStock(ctx context.Context, conn marketplace.Conn, w marketplace.Warehouse, _ []marketplace.Product) ([]marketplace.StockRow, error) {
	client, err := a.assortmentClient(conn)
	if err != nil {
		return nil, err
	}

	var (
		rows []marketplace.StockRow
		last *string
	)

	for {
		var body assortment.StocksGetByLocationIdRequestBody

		body.Data.LocationId, body.Data.Limit, body.Data.LastId = w.Number, stockPage, last

		res, err := client.PostApiMerchantIntegrationAssortmenV1StockGetWithResponse(ctx,
			&assortment.PostApiMerchantIntegrationAssortmenV1StockGetParams{}, body)
		if err != nil {
			return nil, err
		}

		if res.StatusCode() == http.StatusForbidden {
			return nil, marketplace.ErrPlaceNotGiven
		}

		if res.StatusCode() != http.StatusOK || res.JSON200 == nil {
			return nil, refusalOf(res.StatusCode(), res.Body, pathStock)
		}

		items := res.JSON200.Data.Items
		for _, item := range items {
			available, source := int64(item.RemainQuantity), int64(item.SourceQuantity)
			rows = append(rows, marketplace.StockRow{
				Product: item.OfferId, Warehouse: w.Number, WarehouseName: w.Name,
				Amounts: marketplace.Amounts{Available: &available, Other: map[string]int64{kindSource: source}},
			})
		}

		next := adapterkit.Value(res.JSON200.Data.LastId)
		if len(items) < stockPage || next == "" || (last != nil && next == *last) {
			return rows, nil
		}

		last = &next
	}
}

// OwnStock implements marketplace.StockReader: Мегамаркет keeps no goods of the seller's in a warehouse of its own any more (MMC
// S1: FBO is suspended), so there is none.
func (a *Adapter) OwnStock(context.Context, marketplace.Conn, []marketplace.Product) ([]marketplace.StockRow, error) {
	return nil, nil
}

// OwnWarehouses implements marketplace.StockReader: none, as OwnStock.
func (a *Adapter) OwnWarehouses(context.Context, marketplace.Conn) ([]marketplace.Warehouse, error) {
	return nil, nil
}
