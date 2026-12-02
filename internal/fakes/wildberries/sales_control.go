package wildberries

import (
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
)

// The control calls of the sales list (all amounts are whole kopecks; the list writes them as roubles):
//
//	POST /__control/sales                       one unit sold (article, nm_id, barcode, tech_size, total_price, price_with_disc,
//	                                            finished_price, for_pay, date, last_change_date, warehouse_type; srid to sell
//	                                            a unit of an order the fake already has, which then gives its article, product,
//	                                            barcode and warehouse); an amount that is not named gets a value of the fake's
//	                                            own, and one named 0 is 0, as Wildberries writes it for up to 24 hours;
//	                                            answers {"sale_id": "S…", "srid": "…"}
//	POST /__control/sales/{saleId}/amounts      fills amounts in later (for_pay, price_with_disc, finished_price, total_price),
//	                                            as Wildberries does within 24 hours; the row's lastChangeDate becomes now
//	POST /__control/sales/{saleId}/return       the buyer returns the unit: a row «R…» of the same order and product is added,
//	                                            carrying the sale's amounts as they are now, positive, or below nothing with
//	                                            "negative": true (the sign is not documented); a sale is returned once;
//	                                            answers {"sale_id": "R…"}
func (s *Server) salesControlRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /__control/sales", s.controlSale)
	mux.HandleFunc("POST /__control/sales/{saleId}/amounts", s.controlSaleAmounts)
	mux.HandleFunc("POST /__control/sales/{saleId}/return", s.controlSaleReturn)
}

// The amounts of a sold unit when a test names none (kopecks): «Цена без скидок» 1000 roubles, «Цена со скидкой продавца» 900,
// «Фактическая цена» 855, «К перечислению продавцу» 700.
const (
	defaultTotalPrice    = 100000
	defaultPriceWithDisc = 90000
	defaultFinishedPrice = 85500
	defaultForPay        = 70000
)

// amountIn is an amount a control call may name: nil when it did not.
type amountIn = *int64

func (s *Server) controlSale(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Article       string     `json:"article"`
		NmID          int        `json:"nm_id"`
		Barcode       string     `json:"barcode"`
		TechSize      string     `json:"tech_size"`
		Srid          string     `json:"srid"`
		WarehouseType string     `json:"warehouse_type"`
		TotalPrice    amountIn   `json:"total_price"`
		PriceWithDisc amountIn   `json:"price_with_disc"`
		FinishedPrice amountIn   `json:"finished_price"`
		ForPay        amountIn   `json:"for_pay"`
		Date          *time.Time `json:"date"`
		LastChange    *time.Time `json:"last_change_date"`
	}

	if !fakekit.ControlBody(w, r, &in) {
		return
	}

	if negative(in.TotalPrice, in.PriceWithDisc, in.FinishedPrice, in.ForPay) {
		fakekit.ControlError(w, http.StatusBadRequest, "an amount of a sale is not below nothing")

		return
	}

	if in.WarehouseType != "" && in.WarehouseType != warehouseOfSeller && in.WarehouseType != warehouseOfWB {
		fakekit.ControlError(w, http.StatusBadRequest, "warehouse_type is «Склад WB» or «Склад продавца»")

		return
	}

	var made *saleRow

	product := saleProduct{article: in.Article, nmID: in.NmID, barcode: in.Barcode, techSize: in.TechSize, warehouseType: in.WarehouseType}
	amounts := saleAmounts{total: in.TotalPrice, withDisc: in.PriceWithDisc, finished: in.FinishedPrice, forPay: in.ForPay}

	s.use(r, func(st *state) { made = st.sell(in.Srid, product, amounts, in.Date, in.LastChange) })

	fakekit.JSON(w, http.StatusCreated, map[string]string{"sale_id": made.saleID, "srid": made.srid})
}

// negative says some named amount is below nothing.
func negative(amounts ...amountIn) bool {
	return slices.ContainsFunc(amounts, func(a amountIn) bool { return a != nil && *a < 0 })
}

// saleProduct is what a test names of the unit sold: empty or zero for what it leaves to the fake.
type saleProduct struct {
	article       string
	nmID          int
	barcode       string
	techSize      string
	warehouseType string
}

// saleAmounts are the amounts a test names, each nil when it did not.
type saleAmounts struct {
	total, withDisc, finished, forPay amountIn
}

// sell adds the row of one unit sold. A unit of an order the fake has (srid names it in the orders feed) takes its article,
// product, barcode and warehouse from the order's row; what the test names is kept over it; what neither gives is the fake's
// own.
func (st *state) sell(srid string, p saleProduct, a saleAmounts, date, lastChange *time.Time) *saleRow {
	row := &saleRow{
		saleID: st.newSaleID("S"), srid: srid, date: st.now(), lastChange: st.now(), warehouseName: st.warehouses[0].Name,
		warehouseType: warehouseOfSeller, article: "ART-1", nmID: 12345678, barcode: "4600000000000", techSize: "0",
		totalPrice: defaultTotalPrice, priceWithDisc: defaultPriceWithDisc, finishedPrice: defaultFinishedPrice, forPay: defaultForPay,
	}

	if i := slices.IndexFunc(st.feed, func(f *feedRow) bool { return f.srid == srid && srid != "" }); i >= 0 {
		f := st.feed[i]
		row.article, row.nmID, row.barcode, row.warehouseName, row.warehouseType = f.article, f.nmID, f.barcode, f.warehouseName, f.warehouseType
		row.gNumber = f.gNumber
	}

	if row.srid == "" {
		row.srid = "sale." + strings.TrimPrefix(row.saleID, "S")
	}

	if row.gNumber == "" {
		row.gNumber = "g-" + row.srid
	}

	setIf(&row.article, p.article)
	setIf(&row.barcode, p.barcode)
	setIf(&row.techSize, p.techSize)
	setIf(&row.warehouseType, p.warehouseType)

	if p.nmID != 0 {
		row.nmID = p.nmID
	}

	row.fill(a)

	if date != nil {
		row.date = date.UTC()
	}

	if lastChange != nil {
		row.lastChange = lastChange.UTC()
	}

	st.sales = append(st.sales, row)

	return row
}

func setIf(dst *string, value string) {
	if value != "" {
		*dst = value
	}
}

// fill writes the amounts a test named into the row.
func (row *saleRow) fill(a saleAmounts) {
	for _, f := range []struct {
		to   *int64
		from amountIn
	}{{&row.totalPrice, a.total}, {&row.priceWithDisc, a.withDisc}, {&row.finishedPrice, a.finished}, {&row.forPay, a.forPay}} {
		if f.from != nil {
			*f.to = *f.from
		}
	}
}

func (s *Server) controlSaleAmounts(w http.ResponseWriter, r *http.Request) {
	var in struct {
		TotalPrice    amountIn `json:"total_price"`
		PriceWithDisc amountIn `json:"price_with_disc"`
		FinishedPrice amountIn `json:"finished_price"`
		ForPay        amountIn `json:"for_pay"`
	}

	if !fakekit.ControlBody(w, r, &in) {
		return
	}

	s.use(r, func(st *state) {
		row := st.saleOf(r.PathValue("saleId"))

		switch {
		case row == nil:
			fakekit.ControlError(w, http.StatusNotFound, "no such sale")
		case negative(in.TotalPrice, in.PriceWithDisc, in.FinishedPrice, in.ForPay):
			fakekit.ControlError(w, http.StatusBadRequest, "an amount is not below nothing")
		default:
			row.fill(saleAmounts{total: in.TotalPrice, withDisc: in.PriceWithDisc, finished: in.FinishedPrice, forPay: in.ForPay})
			row.lastChange = st.now()
			fakekit.ControlOK(w)
		}
	})
}

func (s *Server) controlSaleReturn(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Negative bool `json:"negative"`
	}

	if !fakekit.ControlBody(w, r, &in) {
		return
	}

	s.use(r, func(st *state) {
		sold := st.saleOf(r.PathValue("saleId"))

		switch {
		case sold == nil:
			fakekit.ControlError(w, http.StatusNotFound, "no such sale")
		case strings.HasPrefix(sold.saleID, "R"):
			fakekit.ControlError(w, http.StatusConflict, "a return is not returned")
		case sold.returned:
			fakekit.ControlError(w, http.StatusConflict, "the sale was returned already")
		default:
			sold.returned = true

			back := *sold
			back.saleID, back.returned = st.newSaleID("R"), false
			back.date, back.lastChange = st.now(), st.now()

			if in.Negative {
				back.totalPrice, back.priceWithDisc, back.finishedPrice, back.forPay =
					-back.totalPrice, -back.priceWithDisc, -back.finishedPrice, -back.forPay
			}

			st.sales = append(st.sales, &back)
			fakekit.JSON(w, http.StatusCreated, map[string]string{"sale_id": back.saleID})
		}
	})
}
