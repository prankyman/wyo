package yandex

import (
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/prankyman/wyo/internal/marketplace/yandex/yandexapi"
)

// The control calls of the products and the stock (the list of the others is in control.go). Each answers {"status": "ok"}.
//
//	POST /__control/products         offer_id (the article, used once), name, barcodes, market_sku (the card's number; none when
//	                                 left out), archived: adds a product to the catalogue, after the ones it has
//	POST /__control/products/remove  offer_id: takes a product out of the catalogue, with every number of its stock
//	POST /__control/stock            warehouse_id (one of the seller's, as getPartnerWarehouses or getPagedWarehouses name it),
//	                                 offer_id, stocks (kind → number, the kinds of Яндекс Маркет's WarehouseStockType: AVAILABLE,
//	                                 FIT, FREEZE, QUARANTINE, DEFECT, EXPIRED, UTILIZATION; an empty list takes the record away):
//	                                 sets the numbers of a product in that warehouse — in its group, shared by every warehouse of
//	                                 the group, when it is in one
//	POST /__control/stock/own        campaign_id (a shop of FBY or LAAS; the first one when left out), warehouse_id,
//	                                 warehouse_name (required the first time a warehouse is named; getFulfillmentWarehouses gives
//	                                 it), offer_id, stocks (as above): sets the numbers of a product in a warehouse of Яндекс Маркет
//	                                 at that shop
func (s *Server) stockControlRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/__control/products", controlCall(s, false, (*state).addProduct))
	mux.HandleFunc("/__control/products/remove", controlCall(s, false, (*state).removeProduct))
	mux.HandleFunc("/__control/stock", controlCall(s, false, (*state).setStock))
	mux.HandleFunc("/__control/stock/own", controlCall(s, false, (*state).setOwnStock))
}

// addProduct adds a product after the ones the catalogue has.
func (st *state) addProduct(in offer) (outcome, error) {
	if err := checkOffers([]offer{in}); err != nil {
		return outcome{}, err
	}

	if st.offerOf(in.OfferID) != nil {
		return outcome{}, fmt.Errorf("the article %q is in the catalogue already", in.OfferID)
	}

	for _, o := range st.offers {
		in.seq = max(in.seq, o.seq)
	}

	in.seq++
	st.offers = append(st.offers, in)

	return outcome{}, nil
}

type removeProductRequest struct {
	OfferID string `json:"offer_id"`
}

// removeProduct takes a product out of the catalogue and its numbers out of every warehouse.
func (st *state) removeProduct(in removeProductRequest) (outcome, error) {
	if st.offerOf(in.OfferID) == nil {
		return outcome{}, fmt.Errorf("there is no product %q", in.OfferID)
	}

	st.offers = slices.DeleteFunc(st.offers, func(o offer) bool { return o.OfferID == in.OfferID })

	for k := range st.sellerStock {
		if k.offer == in.OfferID {
			delete(st.sellerStock, k)
		}
	}

	st.ownStock = slices.DeleteFunc(st.ownStock, func(r *ownStockRow) bool { return r.offer == in.OfferID })
	st.ownAt = nil

	return outcome{}, nil
}

// checkKinds refuses a kind that is not Яндекс Маркет's and a number below zero.
func checkKinds(kinds map[string]int64) error {
	for kind, count := range kinds {
		if !yandexapi.WarehouseStockType(kind).Valid() {
			return fmt.Errorf("%q is not a kind of Яндекс Маркет's schema WarehouseStockType", kind)
		}

		if count < 0 {
			return fmt.Errorf("the number of %s cannot be negative", kind)
		}
	}

	return nil
}

type stockRequest struct {
	WarehouseID int64            `json:"warehouse_id"`
	OfferID     string           `json:"offer_id"`
	Stocks      map[string]int64 `json:"stocks"`
}

// setStock sets a product's numbers in a warehouse of the seller; an empty list takes the record away.
func (st *state) setStock(in stockRequest) (outcome, error) {
	w, found := st.warehouseOf(in.WarehouseID)
	if !found {
		return outcome{}, fmt.Errorf("there is no warehouse %d", in.WarehouseID)
	}

	if st.offerOf(in.OfferID) == nil {
		return outcome{}, fmt.Errorf("there is no product %q", in.OfferID)
	}

	if err := checkKinds(in.Stocks); err != nil {
		return outcome{}, err
	}

	key := keyOfWarehouse(w, in.OfferID)

	if len(in.Stocks) == 0 {
		delete(st.sellerStock, key)

		return outcome{}, nil
	}

	st.sellerStock[key] = in.Stocks

	return outcome{}, nil
}

type ownStockRequest struct {
	CampaignID    int64            `json:"campaign_id"`
	WarehouseID   int64            `json:"warehouse_id"`
	WarehouseName string           `json:"warehouse_name"`
	OfferID       string           `json:"offer_id"`
	Stocks        map[string]int64 `json:"stocks"`
}

// ownShop is the shop of FBY or LAAS a number is set at: the one named, or the first.
func (st *state) ownShop(id int64) (int64, error) {
	isOwn := func(c *campaign) bool {
		return c.PlacementType == string(yandexapi.PlacementTypeFBY) || c.PlacementType == string(yandexapi.PlacementTypeLAAS)
	}

	if id == 0 {
		for _, c := range st.campaigns {
			if isOwn(c) {
				return c.ID, nil
			}
		}

		return 0, errors.New("there is no shop of FBY or LAAS")
	}

	c := st.campaignOf(id)

	switch {
	case c == nil:
		return 0, fmt.Errorf("there is no shop %d", id)
	case !isOwn(c):
		return 0, fmt.Errorf("the shop %d is not of FBY or LAAS", id)
	}

	return id, nil
}

// setOwnStock sets a product's numbers in a warehouse of Яндекс Маркет at a shop, and keeps the warehouse's name.
func (st *state) setOwnStock(in ownStockRequest) (outcome, error) {
	shop, err := st.ownShop(in.CampaignID)
	if err != nil {
		return outcome{}, err
	}

	if in.WarehouseID <= 0 {
		return outcome{}, errors.New("warehouse_id must be a positive number")
	}

	if st.offerOf(in.OfferID) == nil {
		return outcome{}, fmt.Errorf("there is no product %q", in.OfferID)
	}

	if err := checkKinds(in.Stocks); err != nil {
		return outcome{}, err
	}

	named := slices.IndexFunc(st.fulfilment, func(w fulfilmentWarehouse) bool { return w.id == in.WarehouseID })

	switch {
	case named < 0 && in.WarehouseName == "":
		return outcome{}, fmt.Errorf("the warehouse %d is new: warehouse_name is required", in.WarehouseID)
	case named < 0:
		st.fulfilment = append(st.fulfilment, fulfilmentWarehouse{id: in.WarehouseID, name: in.WarehouseName})
	case in.WarehouseName != "":
		st.fulfilment[named].name = in.WarehouseName
	}

	row := st.ownRowOf(shop, in.WarehouseID, in.OfferID)

	switch {
	case len(in.Stocks) == 0 && row != nil:
		at := slices.Index(st.ownStock, row)
		st.ownStock = slices.Delete(st.ownStock, at, at+1)
		st.ownAt = nil
	case len(in.Stocks) == 0:
	case row != nil:
		row.kinds = in.Stocks
	default:
		row = &ownStockRow{shop: shop, warehouse: in.WarehouseID, offer: in.OfferID, kinds: in.Stocks}
		st.ownStock = append(st.ownStock, row)
		st.ownAt[ownKey{shop, in.WarehouseID, in.OfferID}] = row
	}

	return outcome{}, nil
}
