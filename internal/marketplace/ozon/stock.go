package ozon

import (
	"context"
	"net/http"
	"strconv"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/ozon/ozonapi"
)

// stockPage is how many rows one request of a stock method asks for: «maximum 1000» of the field limit (STK O§2.2, §5.2). It is
// also how many SKUs one request of Ozon's own stock may name.
const stockPage = 1000

// eachPage calls read for each page of a method read by cursor, the first with no cursor, and goes on while read says there is more
// and gives a cursor it was not asked from. read says «more» only for a page that holds rows: an empty page is the end whatever
// has_next says.
func eachPage(read func(cursor *string) (next string, more bool, err error)) error {
	var cursor *string

	for {
		next, more, err := read(cursor)
		if err != nil || !more || next == "" || (cursor != nil && next == *cursor) {
			return err
		}

		cursor = &next
	}
}

// SellerStock implements marketplace.StockReader for a seller's warehouse (FBS or rFBS): /v1/product/info/warehouse/stocks, one
// warehouse, up to 1000 rows a page by cursor (STK O§2.2). «free_stock» («Количество товара на складе, которое доступно для
// заказа») is Available, «reserved» Reserved and «present» («Общее количество товара на складе») Total; nothing else is given.
// A product the answer leaves out has no row. The catalogue is not needed: Ozon names the warehouse's products itself.
func (a *Adapter) SellerStock(ctx context.Context, conn marketplace.Conn, warehouse marketplace.Warehouse, _ []marketplace.Product) ([]marketplace.StockRow, error) {
	if conn.Lacks(categoryStockFBS) {
		return nil, nil
	}

	id, err := strconv.ParseInt(warehouse.Number, 10, 64)
	if err != nil {
		return nil, ownRefusal(codeNotANumber, "", map[string]any{"what": "warehouse"})
	}

	client, err := a.client(conn)
	if err != nil {
		return nil, err
	}

	var rows []marketplace.StockRow

	err = eachPage(func(cursor *string) (string, bool, error) {
		res, err := client.ProductInfoWarehouseStocksWithResponse(ctx,
			ozonapi.V1ProductInfoWarehouseStocksRequest{WarehouseId: id, Limit: stockPage, Cursor: cursor})
		if err != nil {
			return "", false, err
		}

		if res.StatusCode() != http.StatusOK || res.JSON200 == nil {
			return "", false, refusalOf(res.StatusCode(), res.Body, categoryStockFBS)
		}

		stocks := adapterkit.Value(res.JSON200.Stocks)

		for _, s := range stocks {
			if s.ProductId == nil {
				continue
			}

			rows = append(rows, marketplace.StockRow{
				Product: number(*s.ProductId), Warehouse: warehouse.Number,
				Amounts: marketplace.Amounts{Available: s.FreeStock, Reserved: s.Reserved, Total: s.Present},
			})
		}

		return adapterkit.Value(res.JSON200.Cursor), adapterkit.Value(res.JSON200.HasNext) && len(stocks) > 0, nil
	})
	if err != nil {
		if levelMissing(err) {
			return nil, nil
		}

		return nil, err
	}

	return rows, nil
}

// OwnStock implements marketplace.StockReader for Ozon's own warehouses (FBO): /v1/product/info/stocks-by-warehouse/fbo, asked by the
// SKUs of the catalogue, at most 1000 in a request, each answer by cursor (STK O§5.2). «present» is Total and «reserved» Reserved;
// Available stays empty, because Ozon gives no free number there and does not say that it is present minus reserved. The answer
// names its warehouse by number only; OwnWarehouses names them. A product without a SKU is not asked for: Ozon refuses a request
// that names no SKU. The units on their way to those warehouses are added from /v1/analytics/stocks (ontheway.go).
func (a *Adapter) OwnStock(ctx context.Context, conn marketplace.Conn, products []marketplace.Product) ([]marketplace.StockRow, error) {
	if conn.Lacks(categoryStockFBO) {
		return nil, nil
	}

	var (
		skus     []string
		numberOf = map[string]string{}
	)

	for _, p := range products {
		if _, seen := numberOf[p.Card]; p.Card != "" && !seen {
			skus = append(skus, p.Card)
			numberOf[p.Card] = p.Number
		}
	}

	client, err := a.client(conn)
	if err != nil {
		return nil, err
	}

	var rows []marketplace.StockRow

	err = adapterkit.EachPart(skus, stockPage, func(part []string) error {
		return eachPage(func(cursor *string) (string, bool, error) {
			res, err := client.GetProductInfoStocksByWarehouseFboWithResponse(ctx,
				ozonapi.ProductV1GetProductInfoStocksByWarehouseFboRequest{Limit: stockPage, Skus: &part, Cursor: cursor})
			if err != nil {
				return "", false, err
			}

			if res.StatusCode() != http.StatusOK || res.JSON200 == nil {
				return "", false, refusalOf(res.StatusCode(), res.Body, categoryStockFBO)
			}

			stocks := adapterkit.Value(res.JSON200.Products)

			for _, s := range stocks {
				product := adapterkit.Number(s.ProductId)
				if product == "" {
					product = numberOf[adapterkit.Number(s.Sku)]
				}

				if product == "" || s.WarehouseId == nil {
					continue
				}

				rows = append(rows, marketplace.StockRow{
					Product: product, Warehouse: number(*s.WarehouseId), Amounts: marketplace.Amounts{Reserved: s.Reserved, Total: s.Present},
				})
			}

			return adapterkit.Value(res.JSON200.Cursor), adapterkit.Value(res.JSON200.HasNext) && len(stocks) > 0, nil
		})
	})
	if err != nil {
		if levelMissing(err) {
			return nil, nil
		}

		return nil, err
	}

	return a.withOnTheWay(ctx, conn, rows, skus, numberOf)
}

// withOnTheWay adds the units on the way to Ozon's own warehouses (ontheway.go) to the rows read: a key that lacks the analytics of
// stock, by its list of methods or by Ozon's own refusal, reads the stock without them and no error.
func (a *Adapter) withOnTheWay(ctx context.Context, conn marketplace.Conn, rows []marketplace.StockRow, skus []string, numberOf map[string]string) ([]marketplace.StockRow, error) {
	if conn.Lacks(categoryStockTransit) || len(skus) == 0 {
		return rows, nil
	}

	onTheWay, err := a.onTheWayRows(ctx, conn, skus, numberOf)
	if err != nil {
		if levelMissing(err) {
			return rows, nil
		}

		return nil, err
	}

	return withOnTheWay(rows, onTheWay), nil
}

// OwnWarehouses implements marketplace.StockReader: the names of Ozon's own warehouses, /v1/warehouse/ozon/list (STK O§3.3). The
// answer of the FBO stock names none, so the list is always read; it has no pages.
func (a *Adapter) OwnWarehouses(ctx context.Context, conn marketplace.Conn) ([]marketplace.Warehouse, error) {
	if conn.Lacks(categoryStockFBO) {
		return nil, nil
	}

	client, err := a.client(conn)
	if err != nil {
		return nil, err
	}

	res, err := client.WarehouseOZONListWithResponse(ctx, &ozonapi.WarehouseOZONListParams{}, ozonapi.V1WarehouseOZONListRequest{})
	if err != nil {
		return nil, err
	}

	if res.StatusCode() != http.StatusOK || res.JSON200 == nil {
		if err := refusalOf(res.StatusCode(), res.Body, categoryStockFBO); !levelMissing(err) {
			return nil, err
		}

		return nil, nil
	}

	var list []marketplace.Warehouse

	for _, w := range adapterkit.Value(res.JSON200.Warehouses) {
		if w.WarehouseId == nil {
			continue
		}

		list = append(list, marketplace.Warehouse{Number: number(*w.WarehouseId), Name: adapterkit.Value(w.Name)})
	}

	return list, nil
}
