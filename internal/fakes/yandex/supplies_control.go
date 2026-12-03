package yandex

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/prankyman/wyo/internal/marketplace/yandex/yandexapi"
)

// The control calls of the supply requests (Plan 14; the list of the others is in control.go). Each acts for the key's cabinet
// only, and answers {"status": "ok"}.
//
//	POST /__control/supplies         (answers request_id) makes a request at a shop of FBY or LaaS: campaign_id (the first such shop
//	                                 when left out), the products — offer_id and units for one product, or items [{offer_id,
//	                                 plan_count, fact_count (0 when left out)}] — status (CREATED when left out), type (SUPPLY),
//	                                 subtype (DEFAULT, or VIRTUAL_DISTRIBUTION_CENTER_CHILD when a parent is named), day (the
//	                                 requested day of the delivery, YYYY-MM-DD, none when left out; the fake puts it at midday of
//	                                 Moscow), warehouse_id and warehouse_name (the warehouse it goes to; the name may be left out
//	                                 when stock/own or an earlier request named the warehouse), location_type (FULFILLMENT, or
//	                                 PICKUP_POINT or XDOC), parent (the number of a request of the same shop: this one becomes its
//	                                 child in a multi-supply)
//	POST /__control/supplies/status  request_id, status: moves the request to the status
//	POST /__control/supplies/accept  request_id, units, offer_id (optional): the warehouse accepts units — of the product named, or of
//	                                 the products in the order of the request —, which raises their accepted count; when every unit
//	                                 of the request is accepted the request is FINISHED
//
// Every change moves the request's moment of last change to the clock's now, and past the moment it had, even when the clock stands
// still.
func (s *Server) suppliesControlRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/__control/supplies", controlCall(s, false, (*state).makeSupply))
	mux.HandleFunc("/__control/supplies/status", controlCall(s, false, (*state).moveSupply))
	mux.HandleFunc("/__control/supplies/accept", controlCall(s, false, (*state).acceptSupply))
}

type supplyItemRequest struct {
	OfferID   string `json:"offer_id"`
	PlanCount int32  `json:"plan_count"`
	FactCount int32  `json:"fact_count"`
}

type makeSupplyRequest struct {
	CampaignID    int64               `json:"campaign_id"`
	OfferID       string              `json:"offer_id"`
	Units         int32               `json:"units"`
	Items         []supplyItemRequest `json:"items"`
	Status        string              `json:"status"`
	Type          string              `json:"type"`
	Subtype       string              `json:"subtype"`
	Day           string              `json:"day"`
	WarehouseID   int64               `json:"warehouse_id"`
	WarehouseName string              `json:"warehouse_name"`
	LocationType  string              `json:"location_type"`
	Parent        int64               `json:"parent"`
}

// itemsOf are the products a request is made with: the one product named, or the list.
func (in makeSupplyRequest) itemsOf() ([]*supplyItem, error) {
	list := in.Items

	switch {
	case in.OfferID != "" && len(in.Items) > 0:
		return nil, errors.New("name one product with offer_id and units, or a list of items, not both")
	case in.OfferID != "":
		list = []supplyItemRequest{{OfferID: in.OfferID, PlanCount: in.Units}}
	case len(list) == 0:
		return nil, errors.New("the request holds no product: name offer_id and units, or items")
	}

	items := make([]*supplyItem, len(list))

	for i, it := range list {
		switch {
		case it.OfferID == "":
			return nil, errors.New("a product of the request has no offer_id")
		case it.PlanCount < 1:
			return nil, fmt.Errorf("the units of %q are below one", it.OfferID)
		case it.FactCount < 0 || it.FactCount > it.PlanCount:
			return nil, fmt.Errorf("the accepted units of %q are from 0 to the units planned", it.OfferID)
		case slices.ContainsFunc(items[:i], func(other *supplyItem) bool { return other.offer == it.OfferID }):
			return nil, fmt.Errorf("the product %q is named twice", it.OfferID)
		}

		items[i] = &supplyItem{offer: it.OfferID, plan: it.PlanCount, fact: it.FactCount}
	}

	return items, nil
}

// wordOf is the word given, or the default when none is; a word that is not one of the schema's is refused.
func wordOf(name, given, def string, valid func(string) bool) (string, error) {
	if given == "" {
		return def, nil
	}

	if !valid(given) {
		return "", fmt.Errorf("%q is not a word of the schema of %s", given, name)
	}

	return given, nil
}

// makeSupply makes a request at a shop of FBY or LaaS.
func (st *state) makeSupply(in makeSupplyRequest) (outcome, error) {
	shop, err := st.ownShop(in.CampaignID)
	if err != nil {
		return outcome{}, err
	}

	items, err := in.itemsOf()
	if err != nil {
		return outcome{}, err
	}

	q := &supplyRequest{shop: shop, items: items, warehouse: in.WarehouseID, warehouseName: in.WarehouseName}

	if err := st.fillSupply(q, in); err != nil {
		return outcome{}, err
	}

	st.nextSupply++
	q.seq, q.id = st.nextSupply, supplyNumberBase+int64(st.nextSupply)
	q.updated = st.now()
	st.supplies = append(st.supplies, q)

	return outcome{requestID: q.id}, nil
}

// fillSupply reads the words, the day, the warehouse and the parent of a request made, and refuses what cannot be used.
func (st *state) fillSupply(q *supplyRequest, in makeSupplyRequest) error {
	var err error

	if q.status, err = wordOf("status", in.Status, string(yandexapi.SupplyRequestStatusTypeCREATED), func(w string) bool { return yandexapi.SupplyRequestStatusType(w).Valid() }); err != nil {
		return err
	}

	if q.kind, err = wordOf("type", in.Type, string(yandexapi.SupplyRequestTypeSUPPLY), func(w string) bool { return yandexapi.SupplyRequestType(w).Valid() }); err != nil {
		return err
	}

	defaultSubtype := yandexapi.SupplyRequestSubTypeDEFAULT
	if in.Parent != 0 {
		defaultSubtype = yandexapi.SupplyRequestSubTypeVIRTUALDISTRIBUTIONCENTERCHILD
	}

	if q.subtype, err = wordOf("subtype", in.Subtype, string(defaultSubtype), func(w string) bool { return yandexapi.SupplyRequestSubType(w).Valid() }); err != nil {
		return err
	}

	if q.location, err = wordOf("location_type", in.LocationType, string(yandexapi.SupplyRequestLocationTypeFULFILLMENT), func(w string) bool { return yandexapi.SupplyRequestLocationType(w).Valid() }); err != nil {
		return err
	}

	if in.Day != "" {
		day, err := time.ParseInLocation(dateLayout, in.Day, msk)
		if err != nil {
			return fmt.Errorf("day %q is not YYYY-MM-DD", in.Day)
		}

		q.day = day.Add(12 * time.Hour)
	}

	if in.Parent != 0 {
		if parent := st.supplyOf(in.Parent); parent == nil || parent.shop != q.shop {
			return fmt.Errorf("there is no request %d at the shop %d to be the parent", in.Parent, q.shop)
		}

		q.parent = in.Parent
	}

	if q.warehouse <= 0 {
		return errors.New("warehouse_id must be a positive number")
	}

	if q.warehouseName != "" {
		return nil
	}

	if i := slices.IndexFunc(st.fulfilment, func(w fulfilmentWarehouse) bool { return w.id == q.warehouse }); i >= 0 {
		q.warehouseName = st.fulfilment[i].name

		return nil
	}

	if i := slices.IndexFunc(st.supplies, func(other *supplyRequest) bool { return other.warehouse == q.warehouse }); i >= 0 {
		q.warehouseName = st.supplies[i].warehouseName

		return nil
	}

	return fmt.Errorf("the warehouse %d is new: warehouse_name is required", q.warehouse)
}

type moveSupplyRequest struct {
	RequestID int64  `json:"request_id"`
	Status    string `json:"status"`
}

// moveSupply moves a request to a status.
func (st *state) moveSupply(in moveSupplyRequest) (outcome, error) {
	q := st.supplyOf(in.RequestID)
	if q == nil {
		return outcome{}, fmt.Errorf("there is no request %d", in.RequestID)
	}

	if !yandexapi.SupplyRequestStatusType(in.Status).Valid() {
		return outcome{}, fmt.Errorf("%q is not a status of the schema SupplyRequestStatusType", in.Status)
	}

	q.status = in.Status
	q.touch(st.now())

	return outcome{}, nil
}

type acceptSupplyRequest struct {
	RequestID int64  `json:"request_id"`
	Units     int32  `json:"units"`
	OfferID   string `json:"offer_id"`
}

// acceptSupply makes the warehouse accept units: of the product named, or of the products in the order of the request, each up to
// its plan. More units than the products have left to accept are refused, and nothing is accepted.
func (st *state) acceptSupply(in acceptSupplyRequest) (outcome, error) {
	q := st.supplyOf(in.RequestID)
	if q == nil {
		return outcome{}, fmt.Errorf("there is no request %d", in.RequestID)
	}

	if in.Units < 1 {
		return outcome{}, errors.New("units must be a positive number")
	}

	var chosen []*supplyItem

	for _, it := range q.items {
		if in.OfferID == "" || it.offer == in.OfferID {
			chosen = append(chosen, it)
		}
	}

	if len(chosen) == 0 {
		return outcome{}, fmt.Errorf("the request %d has no product %q", q.id, in.OfferID)
	}

	left := int32(0)
	for _, it := range chosen {
		left += it.plan - it.fact
	}

	if in.Units > left {
		return outcome{}, fmt.Errorf("%d units cannot be accepted: %d are left to accept", in.Units, left)
	}

	rest := in.Units

	for _, it := range chosen {
		take := min(rest, it.plan-it.fact)
		it.fact += take
		rest -= take
	}

	if plan, fact := q.counts(); fact == plan {
		q.status = string(yandexapi.SupplyRequestStatusTypeFINISHED)
	}

	q.touch(st.now())

	return outcome{}, nil
}
