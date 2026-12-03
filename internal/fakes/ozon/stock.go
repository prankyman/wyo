package ozon

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/prankyman/wyo/internal/marketplace/ozon/ozonapi"
)

// The stock Ozon keeps and wyo reads (never writes): in the seller's own warehouses (FBS and rFBS, /v1/product/info/warehouse/stocks)
// and in Ozon's own warehouses (FBO, /v1/product/info/stocks-by-warehouse/fbo, their names from /v1/warehouse/ozon/list). Each is
// a row of numbers for one product in one warehouse; a product without a row has no record there, and the fake answers no row
// for it, as the documents do not say Ozon answers a row of zeros (STK O gap 10).

// largestStockPage is the largest page of the two stock methods: «maximum 1000» of the field limit (the description file), and so
// is the number of SKUs or articles a request of the FBO stock may name.
const largestStockPage = 1000

// stockRow is the numbers of one product in one warehouse. seq is its place in the order the rows were made, which is what a
// cursor remembers.
type stockRow struct {
	seq         int
	warehouseID int64
	productID   int64
	present     int64
	reserved    int64
	free        int64
	updatedAt   time.Time
}

// ozonWarehouse is a warehouse Ozon runs itself (FBO), named by the control call that first set stock in it.
type ozonWarehouse struct {
	id   int64
	name string
}

// ozonWarehouseType is the type the fake gives every warehouse of Ozon: «FULL_FILLMENT» («фулфилмент») of the description file.
const ozonWarehouseType = ozonapi.WarehouseOZONListResponseWarehouseWarehouseTypeEnum("FULL_FILLMENT")

// rowKey is the place of a row: a warehouse and a product.
type rowKey struct {
	warehouse, product int64
}

// stockRows are the rows of one kind of warehouse in the order they were made, found by their place and by their product without
// a look at every row (a catalogue of 10 000 products has as many rows in each warehouse). The zero value holds none.
type stockRows struct {
	list      []*stockRow
	byKey     map[rowKey]*stockRow
	byProduct map[int64][]*stockRow
}

// hasStock says whether the product has stock (more than none present) in any warehouse of the rows.
func (s *stockRows) hasStock(productID int64) bool {
	return slices.ContainsFunc(s.byProduct[productID], func(r *stockRow) bool { return r.present > 0 })
}

// dropProduct takes every row of the product away.
func (s *stockRows) dropProduct(productID int64) {
	s.list = slices.DeleteFunc(s.list, func(r *stockRow) bool { return r.productID == productID })

	for _, r := range s.byProduct[productID] {
		delete(s.byKey, rowKey{r.warehouseID, productID})
	}

	delete(s.byProduct, productID)
}

// dropStockOf takes every row of the product away, in the seller's warehouses and in Ozon's.
func (st *state) dropStockOf(productID int64) {
	st.sellerStock.dropProduct(productID)
	st.ozonStock.dropProduct(productID)
	st.dropTransitOf(productID)
}

// setRow makes or changes the row of the product in the warehouse.
func (st *state) setRow(rows *stockRows, warehouseID, productID, present, reserved, free int64) {
	key := rowKey{warehouseID, productID}
	row := rows.byKey[key]

	if row == nil {
		if rows.byKey == nil {
			rows.byKey, rows.byProduct = map[rowKey]*stockRow{}, map[int64][]*stockRow{}
		}

		row = &stockRow{warehouseID: warehouseID, productID: productID, seq: st.newSeq()}
		rows.list = append(rows.list, row)
		rows.byKey[key] = row
		rows.byProduct[productID] = append(rows.byProduct[productID], row)
	}

	row.present, row.reserved, row.free, row.updatedAt = present, reserved, free, st.now()
}

// setOf is the values of a list, to ask whether one is among them without a look at each.
func setOf(list []string) map[string]bool {
	set := make(map[string]bool, len(list))
	for _, v := range list {
		set[v] = true
	}

	return set
}

func rowsOf(rows []*stockRow, keep func(*stockRow) bool) []*stockRow {
	var out []*stockRow

	for _, r := range rows {
		if keep(r) {
			out = append(out, r)
		}
	}

	return out
}

// stockPageSize is the size of the page a stock method gives: the limit asked, cut to the page a setup made smaller.
func (c *call) stockPageSize(limit int64) (int, bool) {
	size, ok := c.pageSize(limit, largestStockPage, true)
	if ok && c.st.stockPage > 0 {
		size = min(size, c.st.stockPage)
	}

	return size, ok
}

// /v1/product/info/warehouse/stocks (ProductInfoWarehouseStocks): «Получить информацию по остаткам на складе FBS и rFBS», one
// warehouse of the seller, its products by cursor: present («Общее количество товара на складе»), reserved and free_stock
// («Количество товара на складе, которое доступно для заказа»), and updated_at.
func (c *call) sellerStockList() {
	var req ozonapi.V1ProductInfoWarehouseStocksRequest
	if !c.body(&req) {
		return
	}

	size, ok := c.stockPageSize(req.Limit)
	if !ok {
		return
	}

	if _, known := c.st.warehouseOf(req.WarehouseId); !known {
		badRequest(c.w, "the warehouse "+strconv.FormatInt(req.WarehouseId, 10)+" is not a warehouse of the seller")

		return
	}

	rows := rowsOf(c.st.sellerStock.list, func(r *stockRow) bool { return r.warehouseID == req.WarehouseId })

	page, next, err := paged(rows, func(r *stockRow) int { return r.seq }, deref(req.Cursor), size)
	if err != nil {
		badRequest(c.w, err.Error())

		return
	}

	out := make([]ozonapi.ProductInfoWarehouseStocksResponseStocks, len(page))

	for i, r := range page {
		p, _ := c.st.productOf(r.productID)
		out[i] = ozonapi.ProductInfoWarehouseStocksResponseStocks{
			Sku: new(p.SKU), ProductId: new(p.id), OfferId: new(p.OfferID), WarehouseId: new(r.warehouseID),
			Present: new(r.present), Reserved: new(r.reserved), FreeStock: new(r.free), UpdatedAt: new(r.updatedAt),
		}
	}

	c.json(http.StatusOK, ozonapi.V1ProductInfoWarehouseStocksResponse{Stocks: &out, Cursor: new(next), HasNext: new(next != "")})
}

// /v1/product/info/stocks-by-warehouse/fbo (GetProductInfoStocksByWarehouseFbo): «Передайте в запросе offer_ids или skus», at most a
// thousand of each; for every product named and every warehouse of Ozon holding it, present and reserved. There is no free number
// and no name of the warehouse: names are /v1/warehouse/ozon/list.
func (c *call) ozonStockList() {
	var req ozonapi.ProductV1GetProductInfoStocksByWarehouseFboRequest
	if !c.body(&req) {
		return
	}

	size, ok := c.stockPageSize(int64(min(req.Limit, math.MaxInt32))) // a limit past the largest is refused all the same
	if !ok {
		return
	}

	skus, offers := deref(req.Skus), deref(req.OfferIds)

	if len(skus)+len(offers) == 0 || len(skus) > largestStockPage || len(offers) > largestStockPage {
		badRequest(c.w, "name from 1 to "+strconv.Itoa(largestStockPage)+" skus or offer_ids")

		return
	}

	namedSKUs, namedOffers := setOf(skus), setOf(offers)

	rows := rowsOf(c.st.ozonStock.list, func(r *stockRow) bool {
		p, _ := c.st.productOf(r.productID)

		return namedSKUs[strconv.FormatInt(p.SKU, 10)] || namedOffers[p.OfferID]
	})

	page, next, err := paged(rows, func(r *stockRow) int { return r.seq }, deref(req.Cursor), size)
	if err != nil {
		badRequest(c.w, err.Error())

		return
	}

	out := make([]ozonapi.ProductV1GetProductInfoStocksByWarehouseFboResponseProduct, len(page))

	for i, r := range page {
		p, _ := c.st.productOf(r.productID)
		out[i] = ozonapi.ProductV1GetProductInfoStocksByWarehouseFboResponseProduct{
			Sku: new(p.SKU), ProductId: new(p.id), OfferId: new(p.OfferID), WarehouseId: new(r.warehouseID),
			Present: new(r.present), Reserved: new(r.reserved),
		}
	}

	c.json(http.StatusOK, ozonapi.ProductV1GetProductInfoStocksByWarehouseFboResponse{Products: &out, Cursor: new(next), HasNext: new(next != "")})
}

// /v1/warehouse/ozon/list (WarehouseOZONList): «Получить список складов Ozon», the warehouses of Ozon the stock was set in, in the
// order they came. The request's warehouse_types is read and not used: the fake has one type of warehouse.
func (c *call) ozonWarehouseList() {
	if !c.body(&ozonapi.V1WarehouseOZONListRequest{}) {
		return
	}

	out := make([]ozonapi.V1WarehouseOZONListResponseWarehouse, len(c.st.ozonWarehouses))

	for i, w := range c.st.ozonWarehouses {
		out[i] = ozonapi.V1WarehouseOZONListResponseWarehouse{
			WarehouseId: new(w.id), Name: new(w.name), IsActive: new(true), WarehouseType: new(ozonWarehouseType),
		}
	}

	c.json(http.StatusOK, ozonapi.V1WarehouseOZONListResponse{Warehouses: &out})
}

type sellerStockRequest struct {
	WarehouseID int64 `json:"warehouse_id"`
	ProductID   int64 `json:"product_id"`
	Present     int64 `json:"present"`
	Reserved    int64 `json:"reserved"`
	// FreeStock is what the warehouse says is free; left out, the fake works it out as present minus reserved (the fake's choice:
	// how the three relate is not documented, STK O gap 7).
	FreeStock *int64 `json:"free_stock"`
}

// setSellerStock sets the numbers of a product in one of the seller's warehouses.
func (st *state) setSellerStock(in sellerStockRequest) error {
	if _, known := st.productOf(in.ProductID); !known {
		return fmt.Errorf("the product %d is not in the catalogue", in.ProductID)
	}

	if _, known := st.warehouseOf(in.WarehouseID); !known {
		return fmt.Errorf("the warehouse %d is not a warehouse of the seller", in.WarehouseID)
	}

	free := in.Present - in.Reserved
	if in.FreeStock != nil {
		free = *in.FreeStock
	}

	if in.Present < 0 || in.Reserved < 0 || free < 0 {
		return errors.New("present, reserved and free_stock are not negative")
	}

	st.setRow(&st.sellerStock, in.WarehouseID, in.ProductID, in.Present, in.Reserved, free)

	return nil
}

type ozonStockRequest struct {
	WarehouseID int64 `json:"warehouse_id"`
	// Name names a warehouse of Ozon that has none yet; a warehouse that has one keeps it.
	Name      string `json:"name"`
	ProductID int64  `json:"product_id"`
	Present   int64  `json:"present"`
	Reserved  int64  `json:"reserved"`
}

// setOzonStock sets the numbers of a product in a warehouse of Ozon, and makes the warehouse, with its name, when it is new.
func (st *state) setOzonStock(in ozonStockRequest) error {
	if _, known := st.productOf(in.ProductID); !known {
		return fmt.Errorf("the product %d is not in the catalogue", in.ProductID)
	}

	if in.Present < 0 || in.Reserved < 0 || in.Reserved > in.Present {
		return errors.New("present and reserved are not negative, and reserved is at most present")
	}

	if err := st.ozonWarehouseNamed(in.WarehouseID, in.Name); err != nil {
		return err
	}

	st.setRow(&st.ozonStock, in.WarehouseID, in.ProductID, in.Present, in.Reserved, 0)

	return nil
}

// ozonWarehouseNamed makes the warehouse of Ozon, with the name given, when it is new; a warehouse that exists keeps its name.
func (st *state) ozonWarehouseNamed(id int64, name string) error {
	if id <= 0 {
		return fmt.Errorf("the warehouse number %d is not a positive number", id)
	}

	if slices.ContainsFunc(st.ozonWarehouses, func(w ozonWarehouse) bool { return w.id == id }) {
		return nil
	}

	if name == "" {
		return fmt.Errorf("the warehouse %d of Ozon is new and needs a name", id)
	}

	st.ozonWarehouses = append(st.ozonWarehouses, ozonWarehouse{id: id, name: name})

	return nil
}

// stockControlRoutes are the control calls of the stock:
//
//	POST /__control/stock/seller  warehouse_id (a warehouse of the seller), product_id, present, reserved, free_stock (present minus
//	                              reserved when left out): the numbers of the product there
//	POST /__control/stock/ozon    warehouse_id, name (needed when Ozon's warehouse is new), product_id, present, reserved: the numbers
//	                              of the product in a warehouse of Ozon
func (s *Server) stockControlRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /__control/stock/seller", controlCall(s, (*state).setSellerStock))
	mux.HandleFunc("POST /__control/stock/ozon", controlCall(s, (*state).setOzonStock))
	s.catalogueControlRoutes(mux)
}
