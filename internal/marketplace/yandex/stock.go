package yandex

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strconv"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/yandex/yandexapi"
)

// stocksPage is the largest page of the stock lists (PageLimit100Truncate).
const stocksPage = 100

// The kinds of stock Яндекс Маркет names in its answers (the schema WarehouseStockType): «AVAILABLE» is what buyers may order,
// «FREEZE» what is reserved for orders, «FIT» what is fit for sale, available or already reserved. Every other kind (QUARANTINE,
// DEFECT, EXPIRED, UTILIZATION) is kept in Яндекс Маркет's own word.
const (
	kindAvailable = yandexapi.WarehouseStockTypeAVAILABLE
	kindReserved  = yandexapi.WarehouseStockTypeFREEZE
	kindFit       = yandexapi.WarehouseStockTypeFIT
)

// amountsOf is a product's numbers by Яндекс Маркет's kinds: «Доступно» is AVAILABLE, «В резерве» FREEZE and «Всего» FIT; a kind
// the answer does not name stays nil, never worked out from the others (the documents give the formula of none, and the research
// «AVAILABLE = FIT − FREEZE» is an inference only).
func amountsOf(stocks []yandexapi.WarehouseStockDTO) marketplace.Amounts {
	var out marketplace.Amounts

	for _, s := range stocks {
		count := s.Count

		switch s.Type {
		case kindAvailable:
			out.Available = &count
		case kindReserved:
			out.Reserved = &count
		case kindFit:
			out.Total = &count
		case yandexapi.WarehouseStockTypeDEFECT, yandexapi.WarehouseStockTypeEXPIRED, yandexapi.WarehouseStockTypeQUARANTINE,
			yandexapi.WarehouseStockTypeUTILIZATION:
			fallthrough
		default:
			if out.Other == nil {
				out.Other = map[string]int64{}
			}

			out.Other[string(s.Type)] = count
		}
	}

	return out
}

// rowOf is the row of a product's numbers in a warehouse. The answers do not name the warehouse, so the row has no name.
func rowOf(warehouse, article string, stocks []yandexapi.WarehouseStockDTO) marketplace.StockRow {
	return marketplace.StockRow{Product: article, Warehouse: warehouse, Amounts: amountsOf(stocks)}
}

// SellerStock implements marketplace.StockReader: the stock of one of the seller's warehouses. A warehouse in no group is read by
// getStocksOnPartnerWarehouses, every page of 100; one in a group of warehouses (Яндекс Маркет keeps one stock for the whole group)
// by getStocks of the warehouse's shop. A product the answer leaves out has no row. The catalogue is not needed: Яндекс Маркет
// answers for every product it has a record of. A key without the level of the products reads nothing.
func (a *Adapter) SellerStock(ctx context.Context, conn marketplace.Conn, warehouse marketplace.Warehouse, _ []marketplace.Product) ([]marketplace.StockRow, error) {
	if conn.Lacks(categoryProducts) {
		return nil, nil
	}

	if warehouse.Group != "" {
		return a.groupStock(ctx, conn, warehouse)
	}

	id, err := strconv.ParseInt(warehouse.Number, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("the warehouse number %q is not a number", warehouse.Number)
	}

	business, err := a.business(ctx, conn)
	if err != nil {
		return nil, err
	}

	offers, err := a.partnerStock(ctx, conn, business, id)
	if err != nil {
		return nil, err
	}

	rows := make([]marketplace.StockRow, len(offers))
	for i, o := range offers {
		rows[i] = rowOf(warehouse.Number, o.OfferId, o.Stocks)
	}

	return rows, nil
}

// partnerStock reads getStocksOnPartnerWarehouses of one warehouse, every page.
func (a *Adapter) partnerStock(ctx context.Context, conn marketplace.Conn, business, warehouse int64) ([]yandexapi.PartnerWarehouseOfferDTO, error) {
	client, err := a.client(conn)
	if err != nil {
		return nil, err
	}

	return readPages(func(token *string) ([]yandexapi.PartnerWarehouseOfferDTO, *string, error) {
		limit := yandexapi.PageLimit100Truncate(stocksPage)

		res, err := client.GetStocksOnPartnerWarehousesWithResponse(ctx, business,
			&yandexapi.GetStocksOnPartnerWarehousesParams{PageToken: token, Limit: &limit},
			yandexapi.GetStocksOnPartnerWarehousesRequest{PartnerWarehouseId: warehouse})
		if err != nil {
			return nil, nil, err
		}

		if res.StatusCode() != http.StatusOK || res.JSON200 == nil || res.JSON200.Result == nil {
			return nil, nil, refusalOf(res.StatusCode(), res.Body, categoryProducts)
		}

		return res.JSON200.Result.Offers, nextToken(res.JSON200.Result.Paging), nil
	})
}

// shopStock reads getStocks of one shop, every page: the warehouses it answers for, each with its products' numbers. A warehouse
// may come on more than one page.
func (a *Adapter) shopStock(ctx context.Context, conn marketplace.Conn, shop int64) ([]yandexapi.WarehouseOffersDTO, error) {
	client, err := a.client(conn)
	if err != nil {
		return nil, err
	}

	return readPages(func(token *string) ([]yandexapi.WarehouseOffersDTO, *string, error) {
		limit := yandexapi.PageLimit100Truncate(stocksPage)

		res, err := client.GetStocksWithResponse(ctx, shop, &yandexapi.GetStocksParams{PageToken: token, Limit: &limit}, yandexapi.GetWarehouseStocksRequest{})
		if err != nil {
			return nil, nil, err
		}

		if res.StatusCode() != http.StatusOK || res.JSON200 == nil || res.JSON200.Result == nil {
			return nil, nil, refusalOf(res.StatusCode(), res.Body, categoryProducts)
		}

		return res.JSON200.Result.Warehouses, nextToken(res.JSON200.Result.Paging), nil
	})
}

// groupStock reads the stock of a warehouse in a group of warehouses: getStocks of its shop, the rows of the warehouse's own
// number. Яндекс Маркет keeps one stock for the whole group, but which warehouse's number its answer carries is not documented
// («передавайте остатки только для одного любого склада»): when the answer has none of this warehouse's number, the rows of
// another warehouse of the same group are its rows, the group's stock, each product once.
func (a *Adapter) groupStock(ctx context.Context, conn marketplace.Conn, warehouse marketplace.Warehouse) ([]marketplace.StockRow, error) {
	shop, err := strconv.ParseInt(warehouse.Shop, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("the shop %q of the warehouse %s is not a number", warehouse.Shop, warehouse.Number)
	}

	own, err := strconv.ParseInt(warehouse.Number, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("the warehouse number %q is not a number", warehouse.Number)
	}

	answered, err := a.shopStock(ctx, conn, shop)
	if err != nil {
		return nil, err
	}

	from := func(numbers ...int64) []yandexapi.WarehouseOffersDTO {
		return slices.DeleteFunc(slices.Clone(answered), func(w yandexapi.WarehouseOffersDTO) bool { return !slices.Contains(numbers, w.WarehouseId) })
	}

	entries := from(own)

	if len(entries) == 0 {
		mates, err := a.groupMates(ctx, conn, warehouse)
		if err != nil {
			return nil, err
		}

		entries = from(mates...)
	}

	var rows []marketplace.StockRow

	for _, w := range entries {
		for _, o := range w.Offers {
			if !slices.ContainsFunc(rows, func(r marketplace.StockRow) bool { return r.Product == o.OfferId }) {
				rows = append(rows, rowOf(warehouse.Number, o.OfferId, o.Stocks))
			}
		}
	}

	return rows, nil
}

// groupMates are the numbers of the other warehouses of the warehouse's group, from the cabinet's warehouses as last read.
func (a *Adapter) groupMates(ctx context.Context, conn marketplace.Conn, warehouse marketplace.Warehouse) ([]int64, error) {
	business, err := a.business(ctx, conn)
	if err != nil {
		return nil, err
	}

	known, err := a.knownWarehouses(ctx, conn, business)
	if err != nil {
		return nil, err
	}

	var mates []int64

	for _, w := range known {
		if number := strconv.FormatInt(w.ID, 10); w.Group > 0 && strconv.FormatInt(w.Group, 10) == warehouse.Group && number != warehouse.Number {
			mates = append(mates, w.ID)
		}
	}

	return mates, nil
}

// fbyShops are the numbers of the shops of FBY whose API is on: the shops that have Яндекс Маркет's own warehouses, whose stock and
// whose supply requests are read. A shop of another scheme (a shop of LaaS among them) or one whose API is off is left out.
func (a *Adapter) fbyShops(ctx context.Context, conn marketplace.Conn) ([]int64, error) {
	campaigns, err := a.campaigns(ctx, conn)
	if err != nil {
		return nil, err
	}

	var shops []int64

	for _, shop := range campaigns {
		if adapterkit.Value(shop.PlacementType) == yandexapi.PlacementTypeFBY && shop.Id != nil &&
			adapterkit.Value(shop.ApiAvailability) == yandexapi.ApiAvailabilityStatusTypeAVAILABLE {
			shops = append(shops, *shop.Id)
		}
	}

	return shops, nil
}

// OwnStock implements marketplace.StockReader: the stock in Яндекс Маркет's own warehouses (FBY), read by getStocks of each shop of
// FBY, every page, each row naming the warehouse it lies in by that warehouse's number. A shop whose API is off is left out; the
// others are read. A key without the level of the products reads nothing.
func (a *Adapter) OwnStock(ctx context.Context, conn marketplace.Conn, _ []marketplace.Product) ([]marketplace.StockRow, error) {
	if conn.Lacks(categoryProducts) {
		return nil, nil
	}

	shops, err := a.fbyShops(ctx, conn)
	if err != nil {
		return nil, err
	}

	var rows []marketplace.StockRow

	for _, shop := range shops {
		answered, err := a.shopStock(ctx, conn, shop)
		if err != nil {
			return nil, err
		}

		for _, w := range answered {
			for _, o := range w.Offers {
				rows = append(rows, rowOf(strconv.FormatInt(w.WarehouseId, 10), o.OfferId, o.Stocks))
			}
		}
	}

	return rows, nil
}

// OwnWarehouses implements marketplace.StockReader: the numbers and names of Яндекс Маркет's own warehouses, which the stock's
// answer does not name, by getFulfillmentWarehouses. A key without the level of the products reads nothing.
func (a *Adapter) OwnWarehouses(ctx context.Context, conn marketplace.Conn) ([]marketplace.Warehouse, error) {
	if conn.Lacks(categoryProducts) {
		return nil, nil
	}

	client, err := a.client(conn)
	if err != nil {
		return nil, err
	}

	res, err := client.GetFulfillmentWarehousesWithResponse(ctx, &yandexapi.GetFulfillmentWarehousesParams{})
	if err != nil {
		return nil, err
	}

	if res.StatusCode() != http.StatusOK || res.JSON200 == nil || res.JSON200.Result == nil {
		return nil, refusalOf(res.StatusCode(), res.Body, categoryProducts)
	}

	list := make([]marketplace.Warehouse, len(res.JSON200.Result.Warehouses))
	for i, w := range res.JSON200.Result.Warehouses {
		list[i] = marketplace.Warehouse{Number: strconv.FormatInt(w.Id, 10), Name: w.Name}
	}

	return list, nil
}
