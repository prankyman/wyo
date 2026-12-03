package ozon

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strconv"

	"github.com/prankyman/wyo/internal/marketplace/ozon/ozonapi"
)

// The analytics of stock, /v1/analytics/stocks (AnalyticsAPI_AnalyticsStocks): «аналитика по остаткам товаров на складах в реальном
// времени», one item for a product (a SKU) and a warehouse of Ozon, with the units in the supplies on the way («transit_stock_count»), in
// the requests for supplies («requested_stock_count») and moving between Ozon's warehouses («inbound_replenishment»). Which supply
// states each counter counts is not documented (SOW O§3.1): the control call sets each number as it is. A product with nothing in
// a warehouse and nothing on the way has no item there: whether Ozon gives one is not documented (SOW O§8 point 12), and the fake
// gives none, as its other stock methods give none.

// largestAnalyticsSKUs is how many SKUs one request may name: «maximum 100» of the field skus (the description file, which writes it as
// «maximum» and not as «maxItems»; SOW O§8 point 12). The fake refuses more, as Ozon's validation refuses what it cannot take.
const largestAnalyticsSKUs = 100

// transitRow is the units of one product on their way to one warehouse of Ozon: in supplies on the way, in requests for supplies and
// moving between Ozon's warehouses.
type transitRow struct {
	warehouseID int64
	productID   int64
	transit     int64
	requested   int64
	moving      int64
}

// transitAt is the units of the product on the way to the warehouse, made when there are none yet.
func (st *state) transitAt(warehouseID, productID int64) *transitRow {
	for _, row := range st.transit {
		if row.warehouseID == warehouseID && row.productID == productID {
			return row
		}
	}

	row := &transitRow{warehouseID: warehouseID, productID: productID}
	st.transit = append(st.transit, row)

	return row
}

// dropTransitOf takes the units on the way of the product away.
func (st *state) dropTransitOf(productID int64) {
	st.transit = slices.DeleteFunc(st.transit, func(r *transitRow) bool { return r.productID == productID })
}

// analyticsRow is what the analytics says of one product in one warehouse: the stock the warehouse holds and the units on the way.
type analyticsRow struct {
	warehouseID int64
	productID   int64
	present     int64
	reserved    int64
	transit     int64
	requested   int64
	moving      int64
}

// analyticsRows are the rows of every product and warehouse that holds a unit or has one on the way: first the stock's rows in the
// order they were made, then the places that have units on the way and no stock.
func (st *state) analyticsRows() []analyticsRow {
	var rows []analyticsRow

	for _, r := range st.ozonStock.list {
		row := analyticsRow{warehouseID: r.warehouseID, productID: r.productID, present: r.present, reserved: r.reserved}

		for _, t := range st.transit {
			if t.warehouseID == r.warehouseID && t.productID == r.productID {
				row.transit, row.requested, row.moving = t.transit, t.requested, t.moving
			}
		}

		rows = append(rows, row)
	}

	for _, t := range st.transit {
		if _, held := st.ozonStock.byKey[rowKey{t.warehouseID, t.productID}]; !held {
			rows = append(rows, analyticsRow{
				warehouseID: t.warehouseID, productID: t.productID, transit: t.transit, requested: t.requested, moving: t.moving,
			})
		}
	}

	return slices.DeleteFunc(rows, func(r analyticsRow) bool {
		return r.present == 0 && r.transit == 0 && r.requested == 0 && r.moving == 0
	})
}

// count32 is a number of units as the fields of the analytics write it, «int32» of the description file: a number past what int32
// holds is cut to it.
func count32(n int64) *int32 {
	v := int32(min(max(n, 0), math.MaxInt32))

	return &v
}

// nameOfOzonWarehouse is the name of a warehouse of Ozon.
func (st *state) nameOfOzonWarehouse(id int64) string {
	for _, w := range st.ozonWarehouses {
		if w.id == id {
			return w.name
		}
	}

	return ""
}

// /v1/analytics/stocks: the request names the SKUs (from one to a hundred) and may filter by warehouse; one of cluster_ids and
// macrolocal_cluster_ids may be named, never both («иначе вернётся ошибка»). The clusters are read and not used: the fake has no
// clusters, and its items name none.
func (c *call) analyticsStocks() {
	var req ozonapi.V1AnalyticsStocksRequest
	if !c.body(&req) {
		return
	}

	if len(req.Skus) == 0 || len(req.Skus) > largestAnalyticsSKUs {
		badRequest(c.w, "name from 1 to "+strconv.Itoa(largestAnalyticsSKUs)+" skus")

		return
	}

	if len(deref(req.ClusterIds)) > 0 && len(deref(req.MacrolocalClusterIds)) > 0 {
		badRequest(c.w, "use only one of cluster_ids and macrolocal_cluster_ids")

		return
	}

	for _, sku := range req.Skus {
		if _, err := strconv.ParseInt(sku, 10, 64); err != nil {
			badRequest(c.w, "the sku "+strconv.Quote(sku)+" is not a number")

			return
		}
	}

	namedSKUs := setOf(req.Skus)
	namedWarehouses := setOf(deref(req.WarehouseIds))
	items := []ozonapi.V1AnalyticsStocksResponseItem{}

	for _, r := range c.st.analyticsRows() {
		p, known := c.st.productOf(r.productID)
		if !known || !namedSKUs[strconv.FormatInt(p.SKU, 10)] ||
			(len(namedWarehouses) > 0 && !namedWarehouses[strconv.FormatInt(r.warehouseID, 10)]) {
			continue
		}

		// The fake's choice, not Ozon's: what is available for sale is what the warehouse holds less what is reserved, and nothing
		// is being prepared for sale (valid_stock_count 0).
		items = append(items, ozonapi.V1AnalyticsStocksResponseItem{
			Sku: new(p.SKU), OfferId: new(p.OfferID), Name: new(p.Name),
			WarehouseId: new(r.warehouseID), WarehouseName: new(c.st.nameOfOzonWarehouse(r.warehouseID)),
			AvailableStockCount: count32(r.present - r.reserved), ValidStockCount: count32(0),
			TransitStockCount: count32(r.transit), RequestedStockCount: count32(r.requested), InboundReplenishment: count32(r.moving),
		})
	}

	c.json(http.StatusOK, ozonapi.V1AnalyticsStocksResponse{Items: &items})
}

type transitRequest struct {
	WarehouseID int64 `json:"warehouse_id"`
	// Name names a warehouse of Ozon that has none yet; a warehouse that has one keeps it.
	Name      string `json:"name"`
	ProductID int64  `json:"product_id"`
	// Transit is the units in supplies on the way, Requested the units in requests for supplies, Moving the units moving between
	// Ozon's warehouses.
	Transit   int64 `json:"transit"`
	Requested int64 `json:"requested"`
	Moving    int64 `json:"moving"`
}

// setTransit sets the units of a product on the way to a warehouse of Ozon, and makes the warehouse, with its name, when it is new.
func (st *state) setTransit(in transitRequest) error {
	if _, known := st.productOf(in.ProductID); !known {
		return fmt.Errorf("the product %d is not in the catalogue", in.ProductID)
	}

	if in.Transit < 0 || in.Requested < 0 || in.Moving < 0 {
		return errors.New("transit, requested and moving are not negative")
	}

	if err := st.ozonWarehouseNamed(in.WarehouseID, in.Name); err != nil {
		return err
	}

	row := st.transitAt(in.WarehouseID, in.ProductID)
	row.transit, row.requested, row.moving = in.Transit, in.Requested, in.Moving

	return nil
}

type allButRequest struct {
	Methods []string `json:"methods"`
}

// allBut gives the key one role that lists every method of the fake but the ones named, so that the key lacks exactly those: how a
// key made in the cabinet without the role that opens a method looks (a smoke test of a key that lacks a method).
func (s *Server) allBut(st *state, in allButRequest) error {
	for _, path := range in.Methods {
		if _, known := s.routes[path]; !known {
			return fmt.Errorf("%s is not a method of the fake", path)
		}
	}

	methods := []string{}

	for path := range s.routes {
		if !slices.Contains(in.Methods, path) {
			methods = append(methods, path)
		}
	}

	slices.Sort(methods)

	st.roles = []role{{Name: "Custom", Methods: methods}}

	return nil
}

// analyticsControlRoutes are the control calls of the units on the way:
//
//	POST /__control/stock/ozon-transit  warehouse_id, name (needed when Ozon's warehouse is new), product_id, transit (units in
//	                                    supplies on the way), requested (units in requests for supplies), moving (units moving
//	                                    between Ozon's warehouses): what /v1/analytics/stocks gives for the product there
//	POST /__control/roles/all-but       methods: the key's roles become one role that lists every method of the fake but these
func (s *Server) analyticsControlRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /__control/stock/ozon-transit", controlCall(s, (*state).setTransit))
	mux.HandleFunc("POST /__control/roles/all-but", controlCall(s, s.allBut))
}
