package wildberries

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/wildberries/wbapi/analytics"
	"github.com/prankyman/wyo/internal/marketplace/wildberries/wbapi/items"
)

// maxStockSizes is how many sizes one request of the stock of a seller's warehouse asks for (02-items.yaml,
// postV3StocksWarehouseId: «maxItems: 1000»).
const maxStockSizes = 1000

// maxOwnStockRows is the most rows one request of the report of Wildberries' own warehouses holds (11-analytics.yaml,
// InventoryRequest: «limit maximum and default 250000»).
const maxOwnStockRows = 250000

// count writes a number a marketplace gave as the connector's own.
func count[T int | uint64](n T) *int64 {
	c := int64(n)

	return &c
}

// SellerStock implements marketplace.StockReader for a seller's warehouse (POST /api/v3/stocks/{warehouseId}): the sizes of
// the catalogue are asked a thousand at a time, and «amount» of each answered size is «Доступно» («Заказы поступают на
// каждый склад в соответствии с остатками, которые вы указали для него», STK W§5). A size the answer leaves out has no row:
// whether Wildberries leaves out a size without a record or answers 0 is not documented (STK W§7, gap 5). The warehouse can
// be asked only by the sizes' numbers, and they come from the catalogue, so a key without the category «Контент» reads
// nothing; a number that is no whole number is not Wildberries' and is not asked.
func (a *Adapter) SellerStock(ctx context.Context, conn marketplace.Conn, warehouse marketplace.Warehouse, products []marketplace.Product) ([]marketplace.StockRow, error) {
	warehouseID, err := strconv.ParseInt(warehouse.Number, 10, 64)
	if err != nil || conn.Lacks(categoryContent) {
		return nil, nil //nolint:nilerr // a warehouse that is not Wildberries' is not asked; it is not a failure
	}

	ids := make([]uint64, 0, len(products))

	for _, p := range products {
		if id, err := strconv.ParseUint(p.Number, 10, 64); err == nil {
			ids = append(ids, id)
		}
	}

	client, err := itemsClient(conn, a.marketplaceOrigin(conn.Test))
	if err != nil {
		return nil, err
	}

	var rows []marketplace.StockRow

	err = adapterkit.EachPart(ids, maxStockSizes, func(part []uint64) error {
		res, err := client.PostV3StocksWarehouseIdWithResponse(ctx, warehouseID, items.PostV3StocksWarehouseIdJSONRequestBody{ChrtIds: part})
		if err != nil {
			return err
		}

		if res.StatusCode() != http.StatusOK || res.JSON200 == nil {
			return Refusal(res.StatusCode(), res.Body, categoryMarketplace)
		}

		for _, s := range adapterkit.Value(res.JSON200.Stocks) {
			if s.ChrtId == nil || s.Amount == nil {
				continue
			}

			rows = append(rows, marketplace.StockRow{
				Product: adapterkit.Number(s.ChrtId), Warehouse: warehouse.Number, Amounts: marketplace.Amounts{Available: count(*s.Amount)},
			})
		}

		return nil
	})

	return rows, err
}

// OwnStock implements marketplace.StockReader for Wildberries' own warehouses (POST
// /api/analytics/v1/stocks-report/wb-warehouses): every row of the report is one size on one warehouse, and it is read
// whole, in pages of ownStockPage rows from an offset, until a page is shorter than asked or Wildberries answers 204, «Нет
// данных». «quantity» is «Доступно», «inWayToClient» «Едет к покупателям», «inWayFromClient» «Едет обратно»; the answer names
// the warehouse of each row, and a row is of the size whose number it gives (chrtId), the catalogue's own number, so the
// catalogue is not needed. «Reserved» and «Total» are not given. A key without the category «Аналитика» reads nothing, and so
// does a test key: the sandbox has no host for the report.
func (a *Adapter) OwnStock(ctx context.Context, conn marketplace.Conn, _ []marketplace.Product) ([]marketplace.StockRow, error) {
	if conn.Lacks(categoryAnalytics) || conn.Test {
		return nil, nil
	}

	client, err := analyticsClient(conn, a.origin(hostAnalytics))
	if err != nil {
		return nil, err
	}

	var rows []marketplace.StockRow

	for offset := uint32(0); ; offset += uint32(a.ownStockPage) { //nolint:gosec // G115: the page is at most 250 000
		limit := uint32(a.ownStockPage) //nolint:gosec // G115: the same

		raw, err := json.Marshal(analytics.InventoryRequest{Limit: &limit, Offset: &offset})
		if err != nil {
			return nil, err
		}

		res, err := client.PostV1StocksReportWbWarehousesWithBodyWithResponse(ctx, "application/json", bytes.NewReader(raw))
		if err != nil {
			return nil, err
		}

		if res.StatusCode() == http.StatusNoContent {
			return rows, nil
		}

		if res.StatusCode() != http.StatusOK || res.JSON200 == nil {
			return nil, Refusal(res.StatusCode(), res.Body, categoryAnalytics)
		}

		for _, item := range res.JSON200.Data.Items {
			rows = append(rows, marketplace.StockRow{
				Product: strconv.FormatUint(item.ChrtId, 10), Warehouse: strconv.FormatInt(item.WarehouseId, 10), WarehouseName: item.WarehouseName,
				Amounts: marketplace.Amounts{Available: count(item.Quantity), ToBuyers: count(item.InWayToClient), FromBuyers: count(item.InWayFromClient)},
			})
		}

		if len(res.JSON200.Data.Items) < a.ownStockPage {
			return rows, nil
		}
	}
}

// OwnWarehouses implements marketplace.StockReader: the report names the warehouse of every row, so none is listed here.
func (a *Adapter) OwnWarehouses(_ context.Context, _ marketplace.Conn) ([]marketplace.Warehouse, error) {
	return nil, nil
}
