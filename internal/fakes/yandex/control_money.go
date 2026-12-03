package yandex

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
)

// The control calls of the services report (see the list in control.go). Amounts are written as decimal text with at most two
// places, the way the report's cells are in the fake, and kept exact (json.Number): never through a floating-point number.

func (s *Server) moneyControlRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/__control/money/settle", controlCall(s, false, (*state).settleOrder))
	mux.HandleFunc("/__control/money/correct", controlCall(s, false, (*state).correctOrder))
	mux.HandleFunc("/__control/money/advertise", controlCall(s, false, (*state).advertiseOrder))
	mux.HandleFunc("/__control/money/report", controlCall(s, false, (*state).planReports))
	mux.HandleFunc("/__control/money/old", controlCall(s, false, (*state).refuseOld))
	mux.HandleFunc("/__control/report-files", s.controlReportFiles)
}

// The rows a settled order puts into the report: the amounts the fake chose, in kopecks (the fake's choice, not Яндекс Маркет's).
const (
	defaultPlacementKopecks = 10000
	defaultDeliveryKopecks  = 5000
	subscriptionKopecks     = 99000
	storageKopecks          = 1230
	boostKopecks            = 3000
	shelfKopecks            = 20000
	shelfBonusKopecks       = 5000

	stampLayout = "2006-01-02T15:04:05"
)

// moneyOrderRequest names an order of the key.
type moneyOrderRequest struct {
	OrderID int64 `json:"order_id"`
}

// deliveredOrder is the order of a request when it was delivered: the report holds the money of delivered orders only.
func (st *state) deliveredOrder(in moneyOrderRequest) (*order, error) {
	o := st.orderOf(in.OrderID)

	switch {
	case o == nil:
		return nil, fmt.Errorf("there is no order %d", in.OrderID)
	case o.sale == nil:
		return nil, fmt.Errorf("the order %d was not delivered: the report holds no money of it", in.OrderID)
	}

	return o, nil
}

// settleOrder puts the money of a delivered order into the report, in the days of its delivery: for each delivered line a row of
// the sheet «placement» (the fee for placing the product: the order's fee of the kind FEE when it has one) with the line's price
// for one unit and its count, one row of the sheet «delivery» for the first line, and, without an order and a product, one row of
// the sheet «business_subscription». The rows are the fake's choice, not Яндекс Маркет's.
func (st *state) settleOrder(in moneyOrderRequest) (outcome, error) {
	o, err := st.deliveredOrder(in)
	if err != nil {
		return outcome{}, err
	}

	if st.money.settled[o.id] {
		return outcome{}, fmt.Errorf("the order %d is settled already", o.id)
	}

	day, stamp := o.sale.at.In(msk).Format(dateLayout), o.sale.at.In(msk).Format(stampLayout)

	placement := int64(defaultPlacementKopecks)
	if i := slices.IndexFunc(o.sale.fees, func(f fee) bool { return f.kind == "FEE" }); i >= 0 {
		placement = o.sale.fees[i].kopecks
	}

	deliveryKopecks := int64(defaultDeliveryKopecks)
	if o.sale.delivery != nil {
		deliveryKopecks = *o.sale.delivery
	}

	var rows []serviceRow

	for i, it := range o.items {
		units := it.Count
		if n, partly := o.sale.delivered[it.OfferID]; partly {
			units = n
		}

		line := map[string]any{
			"businessId": st.business.ID, "partnerId": o.campaignID, "orderId": o.id, "shopSku": it.OfferID, "offerName": it.OfferName,
			"count": units, "serviceDateTime": stamp, "actDate": day,
		}

		if revenue := o.sale.prices[it.OfferID].revenue(); revenue != nil {
			if *revenue%int64(units) != 0 {
				return outcome{}, fmt.Errorf("the line %q was paid %d kopecks for %d units: the report gives the price of one unit exactly", it.OfferID, *revenue, units)
			}

			line["price"] = decimal(*revenue / int64(units))
		}

		rows = append(rows, serviceRow{sheet: "placement", day: day, cells: with(line, map[string]any{"serviceName": "Размещение", "totalAmount": decimal(placement)})})

		if i == 0 {
			rows = append(rows, serviceRow{sheet: "delivery", day: day, cells: with(line, map[string]any{"serviceName": "Доставка покупателю", "servicePrice": decimal(deliveryKopecks)})})
		}
	}

	rows = append(rows, serviceRow{sheet: "business_subscription", day: day, cells: map[string]any{
		"businessId": st.business.ID, "serviceName": "Подписка", "serviceDate": day, "actDate": day, "servicePrice": decimal(subscriptionKopecks),
	}})

	if st.money.settled == nil {
		st.money.settled = map[int64]bool{}
	}

	st.money.settled[o.id] = true
	st.money.rows = append(st.money.rows, rows...)

	return outcome{}, nil
}

// revenue is the line's prices added up, nil when it has none.
func (p linePrices) revenue() *int64 {
	var sum int64

	found := false

	for _, part := range []*int64{p.buyer, p.cashback, p.marketplace} {
		if part != nil {
			sum, found = sum+*part, true
		}
	}

	if !found {
		return nil
	}

	return &sum
}

// with is a copy of a row with more cells.
func with(row, more map[string]any) map[string]any {
	out := make(map[string]any, len(row)+len(more))

	for _, cells := range []map[string]any{row, more} {
		for name, value := range cells {
			out[name] = value
		}
	}

	return out
}

// correctOrder is the report corrected after it was made: one more row, of the sheet «paid_storage_after_01-09-26», for the first
// product of the order and today, which has the product and no order.
func (st *state) correctOrder(in moneyOrderRequest) (outcome, error) {
	o, err := st.deliveredOrder(in)
	if err != nil {
		return outcome{}, err
	}

	day := st.now().In(msk).Format(dateLayout)

	st.money.rows = append(st.money.rows, serviceRow{sheet: "paid_storage_after_01-09-26", day: day, cells: map[string]any{
		"businessId": st.business.ID, "shopSku": o.items[0].OfferID, "serviceDate": day, "actDate": day, "paidStorage": decimal(storageKopecks),
	}})

	return outcome{}, nil
}

// advertiseRequest names a delivered order and the campaign of the shelf that advertised its products.
type advertiseRequest struct {
	OrderID      int64  `json:"order_id"`
	CampaignID   int64  `json:"campaign_id"`
	CampaignName string `json:"campaign_name"`
}

// advertiseOrder puts a delivered order's advertising into the report, in the day of its delivery (Plan 12): a row of the sheet
// «boost» (the boost paid for by sales) for the order's first product, and a row of the campaign sheet «shelf» with the campaign,
// part of it paid with bonuses, which names no order and no product. The amounts are the fake's choice, not Яндекс Маркет's.
func (st *state) advertiseOrder(in advertiseRequest) (outcome, error) {
	o, err := st.deliveredOrder(moneyOrderRequest{OrderID: in.OrderID})
	if err != nil {
		return outcome{}, err
	}

	day := o.sale.at.In(msk).Format(dateLayout)

	st.money.rows = append(st.money.rows,
		serviceRow{sheet: "boost", day: day, cells: map[string]any{
			"businessId": st.business.ID, "partnerId": o.campaignID, "orderId": o.id, "shopSku": o.items[0].OfferID, "serviceDate": day,
			"actDate": day, "servicePrice": decimal(boostKopecks), "bonusPaid": decimal(0),
		}},
		serviceRow{sheet: "shelf", day: day, cells: map[string]any{
			"businessId": st.business.ID, "campaignId": in.CampaignID, "campaignName": in.CampaignName, "serviceDate": day, "actDate": day,
			"servicePrice": decimal(shelfKopecks), "bonusPaid": decimal(shelfBonusKopecks),
		}},
	)

	return outcome{}, nil
}

// planReports says what the reports generated from now on are (see reportPlan). A field left out is its default.
func (st *state) planReports(in reportPlan) (outcome, error) {
	switch {
	case !slices.Contains([]string{"", outcomeFailed, outcomeNoData, outcomeTooBig}, in.Outcome):
		return outcome{}, fmt.Errorf("outcome %q is none of failed, no_data and too_large", in.Outcome)
	case !slices.Contains([]string{"", fileNotAZip, fileBadAmount, fileGone}, in.File):
		return outcome{}, fmt.Errorf("file %q is none of not_a_zip, bad_amount and gone", in.File)
	case !slices.Contains([]string{"", amountsAsText}, in.Amounts):
		return outcome{}, fmt.Errorf("amounts %q is not text", in.Amounts)
	case in.Processing != nil && *in.Processing < 0:
		return outcome{}, errors.New("processing cannot be negative")
	case in.ForeignHost != "" && strings.ContainsAny(in.ForeignHost, "/:@? #"):
		return outcome{}, fmt.Errorf("foreign_host is a host name only, got %q", in.ForeignHost)
	}

	st.money.plan = in

	return outcome{}, nil
}

// refuseOld makes the cabinet one without the subscription «Медиум»: a report that asks for a day before the first one it gives
// (90 days before today) is refused in Яндекс Маркет's words. It answers that first day.
func (st *state) refuseOld(_ struct{}) (outcome, error) {
	earliest := st.now().In(msk).AddDate(0, 0, -oldestDays).Format(dateLayout)
	st.money.earliest = earliest

	return outcome{earliest: earliest}, nil
}

// controlReportFiles lists the requests for the files of the key's reports, which the call list does not (they carry no key, so
// the kit has no key to list them under): a test learns from it that the wyo server asked for a file, and that it asked without a
// key.
func (s *Server) controlReportFiles(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		fakekit.ControlError(w, http.StatusMethodNotAllowed, "method not allowed")

		return
	}

	type fetch struct {
		Path    string `json:"path"`
		WithKey bool   `json:"with_key"`
	}

	files := []fetch{}

	s.kit.Use(s.kit.KeyOf(r), func(st *state) {
		for _, f := range st.money.fetches {
			files = append(files, fetch{Path: f.path, WithKey: f.withKey})
		}
	})

	fakekit.JSON(w, http.StatusOK, map[string]any{"files": files})
}
