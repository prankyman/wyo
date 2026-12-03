package ozon

import (
	"context"
	"net/http"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/ozon/ozonapi"
)

// The units on their way to Ozon's own warehouses and their units «Доступно» (Plan 14, SOW O§3.1): Ozon gives them as numbers of
// its stock, in
// /v1/analytics/stocks («аналитика по остаткам товаров на складах в реальном времени»), one item for a SKU and a warehouse. The
// reading is part of OwnStock (stock.go): Ozon is not read for deliveries, and the part supplies.read is not implemented.

// analyticsSKUs is how many SKUs one request of the analytics of stock names: «maximum 100» of the field skus (SOW O§3.1).
const analyticsSKUs = 100

// onTheWayRows reads the analytics of stock for the SKUs, a hundred a request, and gives for every product and warehouse it names
// a row that holds only «Доступно», the units on the way and the units planned:
//
//   - «available_stock_count» («Количество товаров, которые доступны к продаже. Соответствует столбцу «Доступно к продаже».») is
//     Available: the stock of Ozon's own warehouses gives no free number (stock.go, OwnStock), and without it «Закупка» would count
//     none of the units lying there;
//   - «transit_stock_count» («Количество единиц товара в поставках в пути») is OnTheWay;
//   - «requested_stock_count» («Количество единиц товара в заявках на поставку») is Planned;
//   - «inbound_replenishment» («Количество товаров в перемещении») is NOT counted: the words are those the older method uses for
//     goods moving between Ozon's own warehouses, which are in Ozon's stock already (SOW O§3.1, not documented).
//
// A counter that is zero gives 0, one that Ozon leaves out gives nil. numberOf finds the product of a SKU; an item of a SKU the
// catalogue does not hold, or without a warehouse, is left out. Any refusal ends the reading with its error: a stock read
// without the units on the way would say that nothing is on the way.
func (a *Adapter) onTheWayRows(ctx context.Context, conn marketplace.Conn, skus []string, numberOf map[string]string) ([]marketplace.StockRow, error) {
	client, err := a.client(conn)
	if err != nil {
		return nil, err
	}

	var rows []marketplace.StockRow

	err = adapterkit.EachPart(skus, analyticsSKUs, func(part []string) error {
		res, err := client.AnalyticsAPIAnalyticsStocksWithResponse(ctx, &ozonapi.AnalyticsAPIAnalyticsStocksParams{},
			ozonapi.V1AnalyticsStocksRequest{Skus: part})
		if err != nil {
			return err
		}

		if res.StatusCode() != http.StatusOK || res.JSON200 == nil {
			return refusalOf(res.StatusCode(), res.Body, categoryStockTransit)
		}

		for _, item := range adapterkit.Value(res.JSON200.Items) {
			product := numberOf[adapterkit.Number(item.Sku)]
			if product == "" || item.WarehouseId == nil {
				continue
			}

			rows = append(rows, marketplace.StockRow{
				Product: product, Warehouse: number(*item.WarehouseId), WarehouseName: adapterkit.Value(item.WarehouseName),
				Amounts: marketplace.Amounts{
					Available: wide(item.AvailableStockCount), OnTheWay: wide(item.TransitStockCount), Planned: wide(item.RequestedStockCount),
				},
			})
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return rows, nil
}

// wide is Ozon's whole number as the connector's: nil stays nil, and zero stays zero.
func wide(n *int32) *int64 {
	if n == nil {
		return nil
	}

	return new(int64(*n))
}

// withOnTheWay joins «Доступно» and the units on the way to the stock's rows: a row of the same product and warehouse takes the three
// numbers, and a product and warehouse the stock has no row for gets a row of its own, after the stock's, holding only them and the
// name of the warehouse the analytics gives (the rows of the stock name none: OwnWarehouses does). The warehouse is matched by the
// number both methods give as «warehouse_id» («Идентификатор склада»); that the two numbers are the same numbering is the wording of
// both, and not stated in so many words (SOW O§3.1).
func withOnTheWay(rows, onTheWay []marketplace.StockRow) []marketplace.StockRow {
	for _, extra := range onTheWay {
		held := false

		for i := range rows {
			if rows[i].Product != extra.Product || rows[i].Warehouse != extra.Warehouse {
				continue
			}

			rows[i].Available, rows[i].OnTheWay, rows[i].Planned = extra.Available, extra.OnTheWay, extra.Planned
			held = true

			break
		}

		if !held {
			rows = append(rows, extra)
		}
	}

	return rows
}
