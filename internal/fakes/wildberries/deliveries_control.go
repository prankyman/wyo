package wildberries

import (
	"cmp"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
)

// The control calls of the seller's deliveries to Wildberries' own warehouses (deliveries.go). Each acts for the key's seller only.
//
//	POST /__control/deliveries                    a delivery: goods (a list of rows, each with units and either chrt_id — a size of the
//	                                              catalogue, which gives the barcode, the card's number, the seller's article and the size —
//	                                              or barcode, with nm_id, tech_size and vendor_code to say more), status (2 «Запланировано»
//	                                              unless named), supply_date (a day YYYY-MM-DD; none unless named), warehouse_id and
//	                                              warehouse_name (507 «Коледино» unless named), box_type_id (2 unless named; 0 makes a
//	                                              virtual delivery); answers {"supply_id": ... (null for an order), "preorder_id": ...}
//	POST /__control/deliveries/{id}/status        the delivery's status (status), the number being the supply's or, with is_preorder, the
//	                                              order's; an order that is moved on becomes a supply; supply_date sets the planned day
//	POST /__control/deliveries/{id}/accept        Wildberries accepts units (units), the first goods first: they are ready for sale at once;
//	                                              the delivery is being accepted (4), and accepting all of it ends it (5); the number
//	                                              being the supply's
func (s *Server) deliveriesControlRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /__control/deliveries", s.controlDelivery)
	mux.HandleFunc("POST /__control/deliveries/{id}/status", s.controlDeliveryStatus)
	mux.HandleFunc("POST /__control/deliveries/{id}/accept", s.controlDeliveryAccept)
}

// The warehouse a delivery goes to unless a test names another: an example of 11-analytics.yaml's kind.
const (
	defaultWarehouseID   = 507
	defaultWarehouseName = "Коледино"
)

// goodsSpec is one row of the goods a test asks for.
type goodsSpec struct {
	ChrtID     uint64 `json:"chrt_id"`
	Barcode    string `json:"barcode"`
	NmID       int    `json:"nm_id"`
	TechSize   string `json:"tech_size"`
	VendorCode string `json:"vendor_code"`
	Units      int    `json:"units"`
}

// row makes the goods' row of a spec; it says why not when the row is none: it has units, and it names a size of the catalogue or a
// barcode.
func (g goodsSpec) row(st *state) (*deliveryGoodsRow, string) {
	row := &deliveryGoodsRow{barcode: g.Barcode, vendorCode: g.VendorCode, nmID: g.NmID, techSize: g.TechSize, quantity: g.Units}

	switch {
	case g.Units < 1:
		return nil, "a goods row holds at least one unit"
	case g.ChrtID != 0:
		card := st.cardOf(g.ChrtID)
		if card == nil || len(card.skus) == 0 {
			return nil, "no such product, or a product with no barcode"
		}

		row.barcode, row.vendorCode, row.nmID, row.techSize = card.skus[0], card.vendorCode, card.nmID, card.techSize
	case g.Barcode == "":
		return nil, "a goods row names a size of the catalogue (chrt_id) or a barcode"
	}

	return row, ""
}

func (s *Server) controlDelivery(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Goods         []goodsSpec `json:"goods"`
		Status        int         `json:"status"`
		SupplyDate    string      `json:"supply_date"`
		WarehouseID   int         `json:"warehouse_id"`
		WarehouseName string      `json:"warehouse_name"`
		BoxTypeID     *int        `json:"box_type_id"`
	}

	if !fakekit.ControlBody(w, r, &in) {
		return
	}

	status, boxType := cmp.Or(in.Status, deliveryPlanned), boxPallet
	if in.BoxTypeID != nil {
		boxType = *in.BoxTypeID
	}

	switch {
	case len(in.Goods) == 0:
		fakekit.ControlError(w, http.StatusBadRequest, "a delivery holds goods")

		return
	case !slices.Contains(deliveryStatuses, status):
		fakekit.ControlError(w, http.StatusBadRequest, "status is one of 1 to 6")

		return
	case !slices.Contains(deliveryBoxTypes, boxType):
		fakekit.ControlError(w, http.StatusBadRequest, "box_type_id is one of 0, 1, 2, 5, 6")

		return
	case boxType == boxVirtual && status == deliveryNotPlanned:
		fakekit.ControlError(w, http.StatusBadRequest, "a virtual delivery has no order, so it is never in status 1")

		return
	case in.SupplyDate != "" && !isDay(in.SupplyDate):
		fakekit.ControlError(w, http.StatusBadRequest, "supply_date is a day written YYYY-MM-DD")

		return
	}

	s.use(r, func(st *state) {
		made := &delivery{
			status: status, boxType: boxType, created: st.now().In(moscow).Truncate(time.Second), supplyDate: plannedDay(in.SupplyDate),
			warehouseID: cmp.Or(in.WarehouseID, defaultWarehouseID), warehouseName: cmp.Or(in.WarehouseName, defaultWarehouseName),
		}
		made.updated = made.created

		for _, spec := range in.Goods {
			row, why := spec.row(st)
			if why != "" {
				fakekit.ControlError(w, http.StatusBadRequest, why)

				return
			}

			made.goods = append(made.goods, row)
		}

		st.deliveries.add(made)

		if status >= deliveryAccepting && made.factDate == nil {
			made.factDate = textOf(made.created.Format(time.RFC3339))
		}

		out := map[string]any{"supply_id": nil, "preorder_id": made.preorderID}
		if made.supplyID != 0 {
			out["supply_id"] = made.supplyID
		}

		fakekit.JSON(w, http.StatusCreated, out)
	})
}

// deliveryNumber reads the number of a control call's address.
func deliveryNumber(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		fakekit.ControlError(w, http.StatusBadRequest, fmt.Sprintf("a delivery's number is a whole number, not %q", r.PathValue("id")))

		return 0, false
	}

	return id, true
}

func (s *Server) controlDeliveryStatus(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Status     int    `json:"status"`
		IsPreorder bool   `json:"is_preorder"`
		SupplyDate string `json:"supply_date"`
	}

	id, ok := deliveryNumber(w, r)
	if !ok || !fakekit.ControlBody(w, r, &in) {
		return
	}

	if !slices.Contains(deliveryStatuses, in.Status) || (in.SupplyDate != "" && !isDay(in.SupplyDate)) {
		fakekit.ControlError(w, http.StatusBadRequest, "status is one of 1 to 6 and supply_date a day written YYYY-MM-DD")

		return
	}

	s.use(r, func(st *state) {
		x := st.deliveries.find(id, in.IsPreorder)
		if x == nil {
			fakekit.ControlError(w, http.StatusNotFound, "no such delivery")

			return
		}

		if in.SupplyDate != "" {
			x.supplyDate = plannedDay(in.SupplyDate)
		}

		st.deliveries.moveTo(x, in.Status, st.now())
		x.touch(st.now())
		fakekit.ControlOK(w)
	})
}

func (s *Server) controlDeliveryAccept(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Units int `json:"units"`
	}

	id, ok := deliveryNumber(w, r)
	if !ok || !fakekit.ControlBody(w, r, &in) {
		return
	}

	if in.Units < 1 {
		fakekit.ControlError(w, http.StatusBadRequest, "units is at least one")

		return
	}

	s.use(r, func(st *state) {
		x := st.deliveries.find(id, false)

		switch {
		case x == nil:
			fakekit.ControlError(w, http.StatusNotFound, "no such delivery")
		case x.status <= deliveryPlanned || x.status == deliveryAccepted:
			fakekit.ControlError(w, http.StatusConflict, "only a delivery that has left the seller and is not accepted whole takes units")
		case in.Units > x.total(func(g *deliveryGoodsRow) int { return g.quantity - g.accepted }):
			fakekit.ControlError(w, http.StatusConflict, "the delivery holds fewer units that are not accepted yet")
		default:
			left := in.Units

			for _, g := range x.goods {
				taken := min(left, g.quantity-g.accepted)
				g.accepted, g.ready, left = g.accepted+taken, g.ready+taken, left-taken
			}

			status := deliveryAccepting
			if x.total(func(g *deliveryGoodsRow) int { return g.quantity - g.accepted }) == 0 {
				status = deliveryAccepted
			}

			st.deliveries.moveTo(x, status, st.now())
			x.touch(st.now())
			fakekit.ControlOK(w)
		}
	})
}
