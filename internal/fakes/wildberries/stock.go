package wildberries

import (
	"net/http"
	"slices"
	"strconv"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
)

// The limits of the two stock readings (02-items.yaml, postV3StocksWarehouseId: «maxItems: 1000»; 11-analytics.yaml,
// InventoryRequest: «nmIds maxItems 1000», «limit maximum and default 250000»).
const (
	maxStockSizes  = 1000
	maxReportRows  = 250000
	maxReportNmIDs = 1000
)

// POST /api/v3/stocks/{warehouseId}: the number the seller set in the warehouse, for each size asked for that has a record.
// A size without a record is left out of the answer: whether Wildberries leaves it out or answers 0 is not documented
// (.agents/research/marketplaces-stock-official-documents-check-2026-11-21.md, part W, section 7, gap 5), and the fake takes the
// cautious one.
func (c *call) sellerStock() {
	id, err := strconv.ParseInt(c.r.PathValue("warehouseId"), 10, 64)
	if err != nil || id < 1 {
		c.fail(http.StatusBadRequest, "IncorrectParameter")

		return
	}

	var in struct {
		ChrtIDs *[]uint64 `json:"chrtIds"`
	}

	if !c.body(&in, "IncorrectRequestBody") {
		return
	}

	if in.ChrtIDs == nil || len(*in.ChrtIDs) > maxStockSizes {
		c.fail(http.StatusBadRequest, "IncorrectRequestBody")

		return
	}

	if !slices.ContainsFunc(c.st.warehouses, func(w warehouse) bool { return w.ID == id }) {
		c.fail(http.StatusNotFound, "NotFound")

		return
	}

	rows := make([]map[string]any, 0, len(*in.ChrtIDs))

	for _, chrtID := range *in.ChrtIDs {
		if amount, set := c.st.sellerStock[id][chrtID]; set {
			rows = append(rows, map[string]any{"chrtId": chrtID, "amount": amount})
		}
	}

	c.json(http.StatusOK, map[string]any{"stocks": rows})
}

// POST /api/analytics/v1/stocks-report/wb-warehouses: the rows a test set, a size on a warehouse of Wildberries each, the
// listed articles only when nmIds names some (narrowed to the listed sizes when chrtIds names some), «limit» rows from
// «offset». No row left is a 204.
func (c *call) ownStock() {
	var in struct {
		NmIDs   []int    `json:"nmIds"`
		ChrtIDs []uint64 `json:"chrtIds"`
		Limit   *int     `json:"limit"`
		Offset  int      `json:"offset"`
	}

	if !c.body(&in, "IncorrectRequestBody") {
		return
	}

	limit := maxReportRows
	if in.Limit != nil {
		limit = *in.Limit
	}

	if limit < 1 || limit > maxReportRows || in.Offset < 0 || len(in.NmIDs) > maxReportNmIDs {
		c.fail(http.StatusBadRequest, "IncorrectRequestBody")

		return
	}

	var rows []map[string]any

	for _, row := range c.st.ownRows {
		if len(in.NmIDs) > 0 && (!slices.Contains(in.NmIDs, row.nmID) || (len(in.ChrtIDs) > 0 && !slices.Contains(in.ChrtIDs, row.chrtID))) {
			continue
		}

		rows = append(rows, map[string]any{
			"nmId": row.nmID, "chrtId": row.chrtID, "warehouseId": row.warehouseID, "warehouseName": row.warehouseName,
			"regionName": row.regionName, "quantity": row.quantity, "inWayToClient": row.inWayToClient, "inWayFromClient": row.inWayFromClient,
		})
	}

	if in.Offset >= len(rows) {
		c.noContent()

		return
	}

	rows = rows[in.Offset:]
	if len(rows) > limit {
		rows = rows[:limit]
	}

	c.json(http.StatusOK, map[string]any{"data": map[string]any{"items": rows}})
}

func (s *Server) controlStock(w http.ResponseWriter, r *http.Request) {
	var in struct {
		WarehouseID int64  `json:"warehouse_id"`
		ChrtID      uint64 `json:"chrt_id"`
		Amount      int    `json:"amount"`
	}

	if !fakekit.ControlBody(w, r, &in) {
		return
	}

	s.use(r, func(st *state) {
		switch {
		case st.cardOf(in.ChrtID) == nil:
			fakekit.ControlError(w, http.StatusNotFound, "no such product")
		case !slices.ContainsFunc(st.warehouses, func(w warehouse) bool { return w.ID == in.WarehouseID }):
			fakekit.ControlError(w, http.StatusNotFound, "no such warehouse of the seller")
		case in.Amount < 0:
			fakekit.ControlError(w, http.StatusBadRequest, "an amount is not below nothing")
		default:
			if st.sellerStock[in.WarehouseID] == nil {
				st.sellerStock[in.WarehouseID] = map[uint64]int{}
			}

			st.sellerStock[in.WarehouseID][in.ChrtID] = in.Amount
			fakekit.ControlOK(w)
		}
	})
}

func (s *Server) controlOwnStock(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ChrtID          uint64 `json:"chrt_id"`
		WarehouseID     int64  `json:"warehouse_id"`
		WarehouseName   string `json:"warehouse_name"`
		RegionName      string `json:"region_name"`
		Quantity        int    `json:"quantity"`
		InWayToClient   int    `json:"in_way_to_client"`
		InWayFromClient int    `json:"in_way_from_client"`
	}

	if !fakekit.ControlBody(w, r, &in) {
		return
	}

	s.use(r, func(st *state) {
		card := st.cardOf(in.ChrtID)

		switch {
		case card == nil:
			fakekit.ControlError(w, http.StatusNotFound, "no such product")
		case in.WarehouseID == 0 || in.WarehouseName == "":
			fakekit.ControlError(w, http.StatusBadRequest, "a row names its warehouse: warehouse_id and warehouse_name")
		case in.Quantity < 0 || in.InWayToClient < 0 || in.InWayFromClient < 0:
			fakekit.ControlError(w, http.StatusBadRequest, "a number of goods is not below nothing")
		default:
			row := &ownRow{
				chrtID: in.ChrtID, nmID: card.nmID, warehouseID: in.WarehouseID, warehouseName: in.WarehouseName,
				regionName: in.RegionName, quantity: in.Quantity, inWayToClient: in.InWayToClient, inWayFromClient: in.InWayFromClient,
			}

			if i := slices.IndexFunc(st.ownRows, func(r *ownRow) bool { return r.chrtID == in.ChrtID && r.warehouseID == in.WarehouseID }); i >= 0 {
				st.ownRows[i] = row
			} else {
				st.ownRows = append(st.ownRows, row)
			}

			fakekit.ControlOK(w)
		}
	})
}
