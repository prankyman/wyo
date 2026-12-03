package wildberries

import (
	"cmp"
	"net/http"
	"slices"
	"time"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
)

// The control calls of the advertising of the seller (advertising.go):
//
//	POST /__control/advertising/campaigns         a campaign: advert_id (otherwise the next number), name, advert_type (9 unless named),
//	                                              status (9, «активна», unless named), change_time (a moment, now unless named); answers
//	                                              {"advert_id": ...}
//	POST /__control/advertising/charges           a charge of a campaign: advert_id, day (the day it is listed on), sum (whole roubles),
//	                                              payment_type (Баланс unless named), at (the text of its moment as Wildberries writes it,
//	                                              noon Moscow time of the day unless named) or no_time (Wildberries writes null); answers
//	                                              {"upd_num": ...}
//	POST /__control/advertising/stats             a row of the statistics: advert_id, nm_id, day, placement (search), conversion_type
//	                                              (direct), sum (kopecks; spend only for a direct row, but the fake keeps what it is
//	                                              told), views, clicks, to_cart (atbs), orders, order_sum (sumPrice, kopecks; the
//	                                              statistics of the row, which wyo reads for the shows, clicks, carts and orders)
//	POST /__control/advertising/run               a campaign that runs on a day (day, name, nm_id): its charges, of which one is paid by
//	                                              the marketplace's bonuses, and its statistics, of which only the direct rows of one
//	                                              product carry spend, less than was charged; answers {"advert_id": ..., "nm_id": ...}
//	POST /__control/advertising/refuse-before     the day before which a window is refused for its age
func (s *Server) advertisingControlRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /__control/advertising/campaigns", s.controlAdvertCampaign)
	mux.HandleFunc("POST /__control/advertising/charges", s.controlAdvertCharge)
	mux.HandleFunc("POST /__control/advertising/stats", s.controlAdvertStat)
	mux.HandleFunc("POST /__control/advertising/run", s.controlAdvertRun)
	mux.HandleFunc("POST /__control/advertising/refuse-before", s.controlAdvertRefuseBefore)
}

// The amounts of the campaign a run makes: what it is charged on the day (roubles), of which paid by bonuses, and what the
// marketplace ties to the product (kopecks), per placement.
const (
	runCharged     = 300
	runBonus       = 100
	runSearch      = 15010
	runRecommended = 5000
	// runOrderSum is the sum of the orders of the one order the search row of a run makes (kopecks): the fake's choice.
	runOrderSum = 129900
	runProduct  = 555000001
)

// isDay says a text is a day written YYYY-MM-DD.
func isDay(text string) bool {
	_, err := time.Parse(dayLayout, text)

	return err == nil
}

func (s *Server) controlAdvertCampaign(w http.ResponseWriter, r *http.Request) {
	var in struct {
		AdvertID   int    `json:"advert_id"`
		Name       string `json:"name"`
		AdvertType int    `json:"advert_type"`
		Status     *int   `json:"status"`
		ChangeTime string `json:"change_time"`
	}

	if !fakekit.ControlBody(w, r, &in) {
		return
	}

	status := 9
	if in.Status != nil {
		status = *in.Status
	}

	changed, err := time.Parse(time.RFC3339, cmp.Or(in.ChangeTime, "2000-01-01T00:00:00Z"))

	switch {
	case !slices.Contains(advertStatuses, status):
		fakekit.ControlError(w, http.StatusBadRequest, "status is one of -1, 4, 7, 8, 9, 11")

		return
	case err != nil:
		fakekit.ControlError(w, http.StatusBadRequest, "change_time is a moment written as RFC 3339")

		return
	}

	s.use(r, func(st *state) {
		if in.AdvertID != 0 && st.advertising.campaignOf(in.AdvertID) != nil {
			fakekit.ControlError(w, http.StatusConflict, "a campaign has that number already")

			return
		}

		if in.ChangeTime == "" {
			changed = st.now()
		}

		made := st.advertising.addCampaign(in.AdvertID, in.Name, cmp.Or(in.AdvertType, 9), status, changed)
		fakekit.JSON(w, http.StatusCreated, map[string]int{"advert_id": made.id})
	})
}

func (s *Server) controlAdvertCharge(w http.ResponseWriter, r *http.Request) {
	var in struct {
		AdvertID    int     `json:"advert_id"`
		Day         string  `json:"day"`
		Sum         int     `json:"sum"`
		PaymentType string  `json:"payment_type"`
		At          *string `json:"at"`
		NoTime      bool    `json:"no_time"`
	}

	if !fakekit.ControlBody(w, r, &in) {
		return
	}

	payment := cmp.Or(in.PaymentType, advertPayments[0])

	switch {
	case !isDay(in.Day):
		fakekit.ControlError(w, http.StatusBadRequest, "day is a day written YYYY-MM-DD")

		return
	case !slices.Contains(advertPayments, payment):
		fakekit.ControlError(w, http.StatusBadRequest, "payment_type is Баланс, Бонусы, Счёт or Кэшбэк")

		return
	}

	s.use(r, func(st *state) {
		if st.advertising.campaignOf(in.AdvertID) == nil {
			fakekit.ControlError(w, http.StatusNotFound, "no such campaign")

			return
		}

		at := in.At
		if at == nil && !in.NoTime {
			noon := in.Day + "T12:00:00+03:00"
			at = &noon
		}

		if in.NoTime {
			at = nil
		}

		made := st.advertising.addCharge(&advertCharge{campaign: in.AdvertID, day: in.Day, at: at, sum: in.Sum, payment: payment})
		fakekit.JSON(w, http.StatusCreated, map[string]int{"upd_num": made.num})
	})
}

// statIn is a row of the statistics a control call describes.
type statIn struct {
	AdvertID   int    `json:"advert_id"`
	NmID       int    `json:"nm_id"`
	Day        string `json:"day"`
	Placement  string `json:"placement"`
	Conversion string `json:"conversion_type"`
	Sum        int64  `json:"sum"`
	Views      int    `json:"views"`
	Clicks     int    `json:"clicks"`
	ToCart     int    `json:"to_cart"`
	Orders     int    `json:"orders"`
	OrderSum   int64  `json:"order_sum"`
}

func (in statIn) row() *advertStat {
	return &advertStat{
		campaign: in.AdvertID, nmID: in.NmID, day: in.Day, placement: cmp.Or(in.Placement, advertPlacements[0]),
		conversion: cmp.Or(in.Conversion, advertConversions[0]), kopecks: in.Sum, views: in.Views, clicks: in.Clicks,
		toCart: in.ToCart, orders: in.Orders, orderSum: in.OrderSum,
	}
}

func (s *Server) controlAdvertStat(w http.ResponseWriter, r *http.Request) {
	var in statIn

	if !fakekit.ControlBody(w, r, &in) {
		return
	}

	row := in.row()

	switch {
	case !isDay(in.Day):
		fakekit.ControlError(w, http.StatusBadRequest, "day is a day written YYYY-MM-DD")

		return
	case !slices.Contains(advertPlacements, row.placement):
		fakekit.ControlError(w, http.StatusBadRequest, "placement is search or recommendation")

		return
	case !slices.Contains(advertConversions, row.conversion):
		fakekit.ControlError(w, http.StatusBadRequest, "conversion_type is direct, multicard or associated")

		return
	}

	s.use(r, func(st *state) {
		if st.advertising.campaignOf(in.AdvertID) == nil {
			fakekit.ControlError(w, http.StatusNotFound, "no such campaign")

			return
		}

		st.advertising.stats = append(st.advertising.stats, row)
		fakekit.ControlOK(w)
	})
}

func (s *Server) controlAdvertRun(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Day  string `json:"day"`
		Name string `json:"name"`
		NmID int    `json:"nm_id"`
	}

	if !fakekit.ControlBody(w, r, &in) {
		return
	}

	if !isDay(in.Day) {
		fakekit.ControlError(w, http.StatusBadRequest, "day is a day written YYYY-MM-DD")

		return
	}

	product := cmp.Or(in.NmID, runProduct)

	var made *advertCampaign

	s.use(r, func(st *state) {
		a := &st.advertising

		made = a.addCampaign(0, in.Name, 9, 9, st.now())
		noon := in.Day + "T12:00:00+03:00"

		a.addCharge(&advertCharge{campaign: made.id, day: in.Day, at: &noon, sum: runCharged, payment: "Баланс"})
		a.addCharge(&advertCharge{campaign: made.id, day: in.Day, at: &noon, sum: runBonus, payment: "Бонусы"})

		// Only the direct rows of the product advertised carry spend; the orders of its other variants and of other products that the
		// advertising brought carry none.
		for _, row := range []statIn{
			{AdvertID: made.id, NmID: product, Day: in.Day, Placement: "search", Sum: runSearch, Views: 260, Clicks: 12, ToCart: 5, Orders: 1, OrderSum: runOrderSum},
			{AdvertID: made.id, NmID: product, Day: in.Day, Placement: "recommendation", Sum: runRecommended, Views: 40, Clicks: 3, ToCart: 1},
			{AdvertID: made.id, NmID: product + 1, Day: in.Day, Conversion: "multicard", Orders: 1},
			{AdvertID: made.id, NmID: product + 2, Day: in.Day, Conversion: "associated", Orders: 1},
		} {
			a.stats = append(a.stats, row.row())
		}

		fakekit.JSON(w, http.StatusCreated, map[string]int{"advert_id": made.id, "nm_id": product})
	})
}

func (s *Server) controlAdvertRefuseBefore(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Day string `json:"day"`
	}

	if !fakekit.ControlBody(w, r, &in) {
		return
	}

	if !isDay(in.Day) {
		fakekit.ControlError(w, http.StatusBadRequest, "day is a day written YYYY-MM-DD")

		return
	}

	s.use(r, func(st *state) {
		st.advertising.refuseBefore = in.Day
		fakekit.ControlOK(w)
	})
}
