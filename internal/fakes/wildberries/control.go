package wildberries

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
)

// The control calls of this fake, besides the ones of fakekit.
//
//	POST /__control/setup                        seller, warehouses, offices, shipping_points, denied (areas the token may not
//	                                             use: marketplace, statistics, common, content, analytics, finance, promotion, supplies), shipping_required, token_refused
//	                                             ("expired" or "invalid": every call answers 401; "" lifts it)
//	POST /__control/orders                       a new assembly order (article, nm_id, chrt_id, skus, required_meta,
//	                                             optional_meta, cargo_type, and the buyer's address and comment, which
//	                                             a test sends to prove the connector drops them; sale_price, final_price in
//	                                             kopecks and currency_code, the amounts and currency of OrderNew); answers {"id": ...}
//	POST /__control/orders/{id}/wb-status        what Wildberries has done with the order (waiting, sold, declined_by_client, ...)
//	POST /__control/orders/{id}/reshipment       the order must be shipped again
//	POST /__control/orders/{id}/new-sticker      the order's sticker gets a new number, so a label read again differs (a
//	                                             sticker that changes on command)
//	POST /__control/verdicts                     the verdict Wildberries gives an order's marking codes of one kind
//	POST /__control/supplies/{supplyId}/scan     the supply was scanned at the receiving point
//	POST /__control/supplies/{supplyId}/drop     an order leaves the supply before it is closed (body {"order_id": ...}); the order stays
//	                                             as it is (not cancelled) and no supply holds it. Whether Wildberries does this is
//	                                             not sourced: the control models it, to test a supply that lost an order
//	POST /__control/feed                         rows of the statistics feed (orders of other schemes; finished_price and
//	                                             price_with_disc in kopecks)
//	POST /__control/products                     a product: a card with one size (article, title, tech_size, skus); answers
//	                                             {"chrt_id": ..., "nm_id": ...}
//	POST /__control/products/{chrtId}/trash      the card goes to the trash: the list of cards no longer returns it
//	POST /__control/stocks                       the number the seller set for a size in one of the seller's warehouses
//	                                             (warehouse_id, chrt_id, amount)
//	POST /__control/sales…                      sales, their amounts filled later and returns (sales_control.go)
//	POST /__control/finance…                    the realization reports of the money: a report, its rows, a total that does not
//	                                            agree, a sale settled into the week's report, corrected, its payout left out
//	                                            (finance_control.go)
//	POST /__control/advertising…                the advertising of the seller: campaigns, what they were billed, their statistics per
//	                                            product and day, a campaign that runs on a day, and the day before which the windows are
//	                                            refused (advertising_control.go)
//	POST /__control/deliveries…                 the seller's deliveries to Wildberries' own warehouses: a delivery, its status, units
//	                                            accepted (deliveries_control.go)
//	POST /__control/wb-stock                     a row of the report of Wildberries' own warehouses: a size in a warehouse
//	                                             with its number and name (chrt_id, warehouse_id, warehouse_name, region_name,
//	                                             quantity, in_way_to_client, in_way_from_client)
func (s *Server) controlRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /__control/setup", s.controlSetup)
	mux.HandleFunc("POST /__control/orders", s.controlOrder)
	mux.HandleFunc("POST /__control/orders/{id}/wb-status", s.controlWBStatus)
	mux.HandleFunc("POST /__control/orders/{id}/reshipment", s.controlReshipment)
	mux.HandleFunc("POST /__control/orders/{id}/new-sticker", s.controlNewSticker)
	mux.HandleFunc("POST /__control/verdicts", s.controlVerdict)
	mux.HandleFunc("POST /__control/supplies/{supplyId}/scan", s.controlScan)
	mux.HandleFunc("POST /__control/supplies/{supplyId}/drop", s.controlDrop)
	mux.HandleFunc("POST /__control/feed", s.controlFeed)
	mux.HandleFunc("POST /__control/products", s.controlProduct)
	mux.HandleFunc("POST /__control/products/{chrtId}/trash", s.controlTrash)
	mux.HandleFunc("POST /__control/stocks", s.controlStock)
	mux.HandleFunc("POST /__control/wb-stock", s.controlOwnStock)
	s.salesControlRoutes(mux)
	s.financeControlRoutes(mux)
	s.advertisingControlRoutes(mux)
	s.deliveriesControlRoutes(mux)
}

func (s *Server) use(r *http.Request, fn func(st *state)) { s.kit.Use(s.kit.KeyOf(r), fn) }

func (s *Server) controlSetup(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Seller           *seller          `json:"seller"`
		Warehouses       *[]warehouse     `json:"warehouses"`
		Offices          *[]office        `json:"offices"`
		ShippingPoints   *[]shippingPoint `json:"shipping_points"`
		Denied           *[]string        `json:"denied"`
		ShippingRequired *bool            `json:"shipping_required"`
		TokenRefused     *string          `json:"token_refused"`
	}

	if !fakekit.ControlBody(w, r, &in) {
		return
	}

	if in.Denied != nil {
		for _, area := range *in.Denied {
			if !slices.Contains([]string{areaMarketplace, areaStatistics, areaCommon, areaContent, areaAnalytics, areaFinance, areaPromotion, areaSupplies}, area) {
				fakekit.ControlError(w, http.StatusBadRequest, "denied names marketplace, statistics, common, content, analytics, finance, promotion or supplies")

				return
			}
		}
	}

	if in.TokenRefused != nil && *in.TokenRefused != "" && refusedTokenDetails[*in.TokenRefused] == "" {
		fakekit.ControlError(w, http.StatusBadRequest, "token_refused is expired, invalid or empty")

		return
	}

	if (in.Warehouses != nil && len(*in.Warehouses) == 0) || (in.Offices != nil && len(*in.Offices) == 0) {
		fakekit.ControlError(w, http.StatusBadRequest, "a seller has at least one warehouse and Wildberries at least one office")

		return
	}

	s.use(r, func(st *state) {
		if in.Seller != nil {
			merge(&st.seller.Name, in.Seller.Name)
			merge(&st.seller.SID, in.Seller.SID)
			merge(&st.seller.TIN, in.Seller.TIN)
			merge(&st.seller.TradeMark, in.Seller.TradeMark)
			merge(&st.seller.Country, in.Seller.Country)
		}

		if in.Warehouses != nil {
			st.warehouses = *in.Warehouses
		}

		if in.Offices != nil {
			st.offices = *in.Offices
		}

		if in.ShippingPoints != nil {
			st.points = *in.ShippingPoints
		}

		if in.Denied != nil {
			st.denied = map[string]bool{}
			for _, area := range *in.Denied {
				st.denied[area] = true
			}
		}

		if in.ShippingRequired != nil {
			st.shippingNeeded = *in.ShippingRequired
		}

		if in.TokenRefused != nil {
			st.tokenRefused = *in.TokenRefused
		}
	})

	fakekit.ControlOK(w)
}

func merge(dst *string, value string) {
	if value != "" {
		*dst = value
	}
}

func (s *Server) controlOrder(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Article      string   `json:"article"`
		NmID         int      `json:"nm_id"`
		ChrtID       uint64   `json:"chrt_id"`
		Skus         []string `json:"skus"`
		RequiredMeta []string `json:"required_meta"`
		OptionalMeta []string `json:"optional_meta"`
		CargoType    int      `json:"cargo_type"`
		Address      string   `json:"address"`
		Comment      string   `json:"comment"`
		// The amounts OrderNew carries, in kopecks, and the code of the sale's currency (ISO 4217, 643 is the rouble).
		SalePrice    amountIn `json:"sale_price"`
		FinalPrice   amountIn `json:"final_price"`
		CurrencyCode *int     `json:"currency_code"`
	}

	if !fakekit.ControlBody(w, r, &in) {
		return
	}

	if in.CargoType == 0 {
		in.CargoType = 1
	}

	if in.CargoType < 1 || in.CargoType > 3 {
		fakekit.ControlError(w, http.StatusBadRequest, "cargo_type is 1, 2 or 3")

		return
	}

	if negative(in.SalePrice, in.FinalPrice) {
		fakekit.ControlError(w, http.StatusBadRequest, "an amount of an order is not below nothing")

		return
	}

	for _, key := range append(append([]string{}, in.RequiredMeta...), in.OptionalMeta...) {
		if !slices.Contains(metaKeys, key) {
			fakekit.ControlError(w, http.StatusBadRequest, "a kind of marking code is one of imei, uin, gtin, sgtin, expiration, customsDeclaration")

			return
		}
	}

	var id int64

	s.use(r, func(st *state) {
		id = st.newOrderID()

		o := &order{
			id: id, rid: fmt.Sprintf("rid.%d", id), orderUID: fmt.Sprintf("uid-%d", id), article: in.Article, nmID: in.NmID,
			chrtID: in.ChrtID, skus: in.Skus, warehouseID: int(st.warehouses[0].ID), officeID: st.warehouses[0].OfficeID,
			cargoType: in.CargoType, createdAt: st.now(), required: in.RequiredMeta, optional: in.OptionalMeta,
			supplierStatus: statusNew, wbStatus: "waiting", meta: map[string][]string{}, verdicts: map[string]string{},
			buyerAddress: in.Address, buyerComment: in.Comment, salePrice: defaultPriceWithDisc, finalPrice: defaultFinishedPrice,
			currencyISO: 643,
		}

		if in.SalePrice != nil {
			o.salePrice = int(*in.SalePrice)
		}

		if in.FinalPrice != nil {
			o.finalPrice = int(*in.FinalPrice)
		}

		if in.CurrencyCode != nil {
			o.currencyISO = *in.CurrencyCode
		}

		if o.article == "" {
			o.article = "ART-1"
		}

		if o.nmID == 0 {
			o.nmID = 12345678
		}

		if o.chrtID == 0 {
			o.chrtID = 987654321
		}

		if o.skus == nil {
			o.skus = []string{"4600000000000"}
		}

		st.orders[id] = o
		st.orderList = append(st.orderList, o)
		st.addFeedRow(o)
	})

	fakekit.JSON(w, http.StatusCreated, map[string]int64{"id": id})
}

// cancelledByWildberries are the statuses after which the statistics show the order as cancelled.
var cancelledByWildberries = []string{"canceled", "canceled_by_client", "declined_by_client", "defect", "canceled_by_carrier"}

var wbStatuses = append([]string{
	"waiting", "sorted", "sold", "ready_for_pickup", "accepted_by_carrier", "sent_to_carrier", "postponed_delivery",
}, cancelledByWildberries...)

func (s *Server) orderFromPath(w http.ResponseWriter, r *http.Request, st *state) *order {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	var o *order
	if err == nil {
		o = st.orderOf(id)
	}

	if o == nil {
		fakekit.ControlError(w, http.StatusNotFound, "no such order")
	}

	return o
}

func (s *Server) controlWBStatus(w http.ResponseWriter, r *http.Request) {
	var in struct {
		WBStatus string `json:"wb_status"`
	}

	if !fakekit.ControlBody(w, r, &in) {
		return
	}

	s.use(r, func(st *state) {
		o := s.orderFromPath(w, r, st)
		if o == nil {
			return
		}

		if !slices.Contains(wbStatuses, in.WBStatus) {
			fakekit.ControlError(w, http.StatusBadRequest, "wb_status is one of "+fmt.Sprint(wbStatuses))

			return
		}

		o.wbStatus = in.WBStatus
		st.touchFeed(o, slices.Contains(cancelledByWildberries, in.WBStatus))
		fakekit.ControlOK(w)
	})
}

func (s *Server) controlReshipment(w http.ResponseWriter, r *http.Request) {
	s.use(r, func(st *state) {
		o := s.orderFromPath(w, r, st)
		if o == nil {
			return
		}

		if o.supplierStatus != statusComplete {
			fakekit.ControlError(w, http.StatusConflict, "only an order in delivery needs to be shipped again")

			return
		}

		o.reshipment = true
		fakekit.ControlOK(w)
	})
}

func (s *Server) controlNewSticker(w http.ResponseWriter, r *http.Request) {
	s.use(r, func(st *state) {
		o := s.orderFromPath(w, r, st)
		if o == nil {
			return
		}

		st.nextSticker++
		o.stickerID = st.nextSticker
		fakekit.ControlOK(w)
	})
}

func (s *Server) controlVerdict(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Order    int64  `json:"order"`
		Key      string `json:"key"`
		Decision string `json:"decision"`
	}

	if !fakekit.ControlBody(w, r, &in) {
		return
	}

	s.use(r, func(st *state) {
		o := st.orderOf(in.Order)

		switch {
		case o == nil:
			fakekit.ControlError(w, http.StatusNotFound, "no such order")
		case in.Decision == "":
			fakekit.ControlError(w, http.StatusBadRequest, "a decision is required")
		case !o.takes(in.Key):
			fakekit.ControlError(w, http.StatusConflict, "the order does not take that kind of marking code")
		default:
			o.verdicts[in.Key] = in.Decision
			fakekit.ControlOK(w)
		}
	})
}

func (s *Server) controlScan(w http.ResponseWriter, r *http.Request) {
	s.use(r, func(st *state) {
		sp := st.supplyOf(r.PathValue("supplyId"))
		if sp == nil {
			fakekit.ControlError(w, http.StatusNotFound, "no such supply")

			return
		}

		now := st.now()
		sp.scanDt = &now
		fakekit.ControlOK(w)
	})
}

func (s *Server) controlDrop(w http.ResponseWriter, r *http.Request) {
	var in struct {
		OrderID int64 `json:"order_id"`
	}

	if !fakekit.ControlBody(w, r, &in) {
		return
	}

	s.use(r, func(st *state) {
		sp := st.supplyOf(r.PathValue("supplyId"))
		o := st.orderOf(in.OrderID)

		switch {
		case sp == nil:
			fakekit.ControlError(w, http.StatusNotFound, "no such supply")
		case sp.done:
			fakekit.ControlError(w, http.StatusConflict, "an order leaves an open supply only")
		case o == nil || o.supplyID != sp.id:
			fakekit.ControlError(w, http.StatusNotFound, "the supply does not hold that order")
		default:
			st.removeFromSupply(o)
			fakekit.ControlOK(w)
		}
	})
}

func (s *Server) controlFeed(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Rows []struct {
			Srid            string     `json:"srid"`
			GNumber         string     `json:"g_number"`
			Date            *time.Time `json:"date"`
			LastChangeDate  *time.Time `json:"last_change_date"`
			WarehouseName   string     `json:"warehouse_name"`
			WarehouseType   string     `json:"warehouse_type"`
			SupplierArticle string     `json:"supplier_article"`
			NmID            int        `json:"nm_id"`
			Barcode         string     `json:"barcode"`
			IsCancel        bool       `json:"is_cancel"`
			RegionName      string     `json:"region_name"`
			FinishedPrice   amountIn   `json:"finished_price"`
			PriceWithDisc   amountIn   `json:"price_with_disc"`
		} `json:"rows"`
	}

	if !fakekit.ControlBody(w, r, &in) {
		return
	}

	for _, row := range in.Rows {
		if negative(row.FinishedPrice, row.PriceWithDisc) {
			fakekit.ControlError(w, http.StatusBadRequest, "an amount of a row is not below nothing")

			return
		}

		if row.Srid == "" || (row.WarehouseType != "" && row.WarehouseType != warehouseOfSeller && row.WarehouseType != warehouseOfWB) {
			fakekit.ControlError(w, http.StatusBadRequest, "a row has an srid, and a warehouse_type of «Склад WB» or «Склад продавца»")

			return
		}
	}

	s.use(r, func(st *state) {
		for _, row := range in.Rows {
			added := &feedRow{
				srid: row.Srid, gNumber: row.GNumber, date: st.now(), lastChange: st.now(), warehouseName: row.WarehouseName,
				warehouseType: row.WarehouseType, article: row.SupplierArticle, nmID: row.NmID, barcode: row.Barcode,
				cancelled: row.IsCancel, cancelDate: st.now(), region: row.RegionName,
				finishedPrice: defaultFinishedPrice, priceWithDisc: defaultPriceWithDisc,
			}

			if row.FinishedPrice != nil {
				added.finishedPrice = *row.FinishedPrice
			}

			if row.PriceWithDisc != nil {
				added.priceWithDisc = *row.PriceWithDisc
			}

			if row.Date != nil {
				added.date = row.Date.UTC()
			}

			if row.LastChangeDate != nil {
				added.lastChange = row.LastChangeDate.UTC()
			}

			if added.warehouseType == "" {
				added.warehouseType = warehouseOfWB
			}

			st.feed = append(st.feed, added)
		}
	})

	fakekit.ControlOK(w)
}
