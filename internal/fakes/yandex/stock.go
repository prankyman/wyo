package yandex

import (
	"net/http"
	"slices"
	"strconv"

	"github.com/prankyman/wyo/internal/marketplace/yandex/yandexapi"
)

// The four reading methods of Plan 9, and the stock they answer. The fake never answers a method that changes stock
// (updateStocksOnPartnerWarehouses, updateStocks): the wyo server never writes stock to Яндекс Маркет.
//
//   - getStocksOnPartnerWarehouses (POST /v3/businesses/{businessId}/offers/stocks): the stock of one warehouse of the seller that
//     is in no group of warehouses, 100 a page, 500 requests a minute (YMC-stock Y§2.1);
//   - getStocks (POST /v2/campaigns/{campaignId}/offers/stocks): the stock of one shop — of the groups of warehouses its warehouses
//     are in, and, for a shop of FBY, of every warehouse of Яндекс Маркет — 100 products a page, 100 000 products a minute, counted
//     by the products returned (Y§2.1, Y§2.3);
//   - getFulfillmentWarehouses (GET /v2/warehouses): the numbers and names of Яндекс Маркет's own warehouses, 100 requests an hour;
//   - getPagedWarehouses (POST /v2/businesses/{businessId}/warehouses): the warehouses of a cabinet with groups of warehouses, each
//     with its shop and, in a group, the group's number and name, 30 a page, 100 requests an hour (Y§3).
//
// Where the documents are silent the fake chose, and says so: «the fake's choice, not Яндекс Маркет's».

// The levels of the four methods, read from their description files (a test compares them).
var (
	// scopesStock is getStocksOnPartnerWarehouses and getStocks (v3_businesses_businessId_offers_stocks.yaml,
	// v2_campaigns_campaignId_offers_stocks.yaml): the same four as getOfferMappings.
	scopesStock = scopesOffers

	// scopesFulfilment is getFulfillmentWarehouses (v2_warehouses.yaml).
	scopesFulfilment = scopesAny

	// scopesPaged is getPagedWarehouses (v2_businesses_businessId_warehouses.yaml): the four of getPartnerWarehouses.
	scopesPaged = scopesWarehouses
)

// stockTable is the four methods of Plan 9.
func stockTable() map[string]route {
	return map[string]route{
		"/v3/businesses/{businessId}/offers/stocks": {
			name: "getStocksOnPartnerWarehouses", method: http.MethodPost, scopes: scopesStock, limit: limitPartnerStocks, business: true,
			handle: (*call).partnerStocks,
		},
		"/v2/campaigns/{campaignId}/offers/stocks": {
			name: "getStocks", method: http.MethodPost, scopes: scopesStock, limit: limitShopStocks, campaign: true, handle: (*call).shopStocks,
		},
		"/v2/warehouses": {
			name: "getFulfillmentWarehouses", method: http.MethodGet, scopes: scopesFulfilment, limit: limitFulfilment, handle: (*call).fulfilmentWarehouses,
		},
		"/v2/businesses/{businessId}/warehouses": {
			name: "getPagedWarehouses", method: http.MethodPost, scopes: scopesPaged, limit: limitPaged, business: true, handle: (*call).pagedWarehouses,
		},
	}
}

// limitsStocks are the pages of the two stock lists: «default 50, min 1, max 100, a larger value is reduced to 100»
// (PageLimit100Truncate).
var limitsStocks = pageLimits{def: 50, largest: 100, truncate: true}

// stockKinds are a product's numbers in one place, by Яндекс Маркет's kind (the schema WarehouseStockType).
type stockKinds map[string]int64

// sellerKey is the place of a seller's stock: a warehouse of no group, or a group (whose warehouses share one stock).
type sellerKey struct {
	group, warehouse int64
	offer            string
}

// ownStockRow is a product's numbers in one warehouse of Яндекс Маркет, as the shop of FBY it is read at gives them.
type ownStockRow struct {
	shop      int64
	warehouse int64
	offer     string
	kinds     stockKinds
}

// fulfilmentWarehouse is a warehouse of Яндекс Маркет's own (FBY): its number and its name.
type fulfilmentWarehouse struct {
	id   int64
	name string
}

// keyOfWarehouse is where the stock of a seller's warehouse is kept: with its group when it is in one.
func keyOfWarehouse(w warehouse, offerID string) sellerKey {
	if w.GroupID > 0 {
		return sellerKey{group: w.GroupID, offer: offerID}
	}

	return sellerKey{warehouse: w.ID, offer: offerID}
}

func (st *state) warehouseOf(id int64) (warehouse, bool) {
	for _, w := range st.warehouses {
		if w.ID == id {
			return w, true
		}
	}

	return warehouse{}, false
}

func (st *state) offerOf(id string) *offer {
	if at, found := st.offerAt[id]; found && at < len(st.offers) && st.offers[at].OfferID == id {
		return &st.offers[at]
	}

	st.offerAt = make(map[string]int, len(st.offers))
	for i, o := range st.offers {
		st.offerAt[o.OfferID] = i
	}

	if at, found := st.offerAt[id]; found {
		return &st.offers[at]
	}

	return nil
}

// ownKey is the place of a row of Яндекс Маркет's own stock: a shop, a warehouse and a product.
type ownKey struct {
	shop, warehouse int64
	offer           string
}

// ownRowOf finds the row of a product in a warehouse at a shop, or nil.
func (st *state) ownRowOf(shop, warehouse int64, offerID string) *ownStockRow {
	if st.ownAt == nil {
		st.ownAt = make(map[ownKey]*ownStockRow, len(st.ownStock))
		for _, r := range st.ownStock {
			st.ownAt[ownKey{r.shop, r.warehouse, r.offer}] = r
		}
	}

	return st.ownAt[ownKey{shop, warehouse, offerID}]
}

// listed says whether an offer is in the answer for the filter «archived»: a request without it or with false gives the offers
// that are not in the archive, one with true the ones that are.
func listed(o offer, archived *bool) bool { return o.Archived == (archived != nil && *archived) }

// largestOfferNames is the most articles a stock request may name (the schema GetStocksOnPartnerWarehousesRequest: maxItems 500).
const largestOfferNames = 500

// partnerStocksRequest is what getStocksOnPartnerWarehouses reads of its body.
type partnerStocksRequest struct {
	PartnerWarehouseID int64     `json:"partnerWarehouseId"`
	Archived           *bool     `json:"archived"`
	OfferIDs           *[]string `json:"offerIds"`
}

// wordsAloneFilter are Яндекс Маркет's own words for a list of articles combined with another filter (YMC-stock Y§2.1).
const wordsAloneFilter = "Forbidden to use Shop SKUs with any other filters."

// partnerStocks is getStocksOnPartnerWarehouses: the products with a record at the warehouse, in the order of the catalogue. A
// product without a record is left out. A list of articles is answered whole, archived products among them, and may not be
// combined with a page token, a limit or the filter «archived». A warehouse that is not the cabinet's is refused with 404, and
// one in a group of warehouses with 400, both the fake's choice, not Яндекс Маркет's.
func (c *call) partnerStocks() {
	var req partnerStocksRequest
	if !c.requireBody(&req) {
		return
	}

	if req.PartnerWarehouseID < 1 {
		badRequest(c.w, "partnerWarehouseId must be a positive number")

		return
	}

	w, found := c.st.warehouseOf(req.PartnerWarehouseID)

	switch {
	case !found:
		writeRefusal(c.w, refusal{http.StatusNotFound, "NOT_FOUND", "Warehouse " + strconv.FormatInt(req.PartnerWarehouseID, 10) + " not found"})

		return
	case w.GroupID > 0:
		badRequest(c.w, "Warehouse "+strconv.FormatInt(w.ID, 10)+" is in a group of warehouses: use getStocks")

		return
	}

	named := req.OfferIDs != nil
	if named && (len(*req.OfferIDs) == 0 || len(*req.OfferIDs) > largestOfferNames) {
		badRequest(c.w, "offerIds holds from 1 to "+strconv.Itoa(largestOfferNames)+" articles")

		return
	}

	query := c.r.URL.Query()
	if named && (req.Archived != nil || query.Get("pageToken") != "" || query.Get("page_token") != "" || query.Get("limit") != "") {
		badRequest(c.w, wordsAloneFilter)

		return
	}

	var matching []offer

	for _, o := range c.st.offers {
		if _, has := c.st.sellerStock[keyOfWarehouse(w, o.OfferID)]; !has {
			continue
		}

		if named && !slices.Contains(*req.OfferIDs, o.OfferID) || !named && !listed(o, req.Archived) {
			continue
		}

		matching = append(matching, o)
	}

	token, size, ok := c.paging(limitsStocks)
	if !ok {
		return
	}

	if named {
		token, size = "", len(matching)+1
	}

	got, nextToken, ok := page(c, matching, func(o offer) int { return o.seq }, token, size)
	if !ok {
		return
	}

	offers := make([]yandexapi.PartnerWarehouseOfferDTO, len(got))
	for i, o := range got {
		offers[i] = yandexapi.PartnerWarehouseOfferDTO{
			OfferId: o.OfferID, Stocks: stocksOf(c.st.sellerStock[keyOfWarehouse(w, o.OfferID)]), UpdatedAt: ptr(c.st.now()),
		}
	}

	c.json(http.StatusOK, yandexapi.GetStocksOnPartnerWarehousesResponse{
		Status: statusOK,
		Result: &yandexapi.GetStocksOnPartnerWarehousesDTO{PartnerWarehouseId: w.ID, Offers: offers, Paging: next(nextToken)},
	})
}

// stocksOf is a product's numbers as the answer lists them, in the order of the kinds' names.
func stocksOf(kinds stockKinds) []yandexapi.WarehouseStockDTO {
	names := make([]string, 0, len(kinds))
	for k := range kinds {
		names = append(names, k)
	}

	slices.Sort(names)

	out := make([]yandexapi.WarehouseStockDTO, len(names))
	for i, k := range names {
		out[i] = yandexapi.WarehouseStockDTO{Type: yandexapi.WarehouseStockType(k), Count: kinds[k]}
	}

	return out
}

// shopStocksRequest is what getStocks reads of its body. hasStocks and withTurnover are read and not used: the fake keeps no
// turnover.
type shopStocksRequest struct {
	StocksWarehouseID *int64    `json:"stocksWarehouseId"`
	HasStocks         *bool     `json:"hasStocks"`
	WithTurnover      *bool     `json:"withTurnover"`
	Archived          *bool     `json:"archived"`
	OfferIDs          *[]string `json:"offerIds"`
}

// stockRow is one product's numbers in one warehouse of an answer of getStocks, numbered in the order the answer lists them (a
// page token remembers the number).
type stockRow struct {
	seq       int
	warehouse int64
	offer     offer
	kinds     stockKinds
}

// shopRows are the rows getStocks of a shop answers. For a shop of FBY they are the rows of Яндекс Маркет's warehouses the control
// call set at the shop, in the order they were set. For any other shop they are the groups of warehouses with a warehouse at the
// shop, each group once, under the group's first warehouse at the shop (the fake's choice: the documents say «передавайте остатки
// только для одного любого склада» and do not say which warehouse's number the answer carries), each with the products the group
// has a record of. The seller's warehouses of no group are not in the answer (the fake's choice).
func (st *state) shopRows(shop int64, req shopStocksRequest) []stockRow {
	var rows []stockRow

	add := func(warehouse int64, o offer, kinds stockKinds) {
		if req.StocksWarehouseID != nil && *req.StocksWarehouseID != warehouse {
			return
		}

		if req.OfferIDs != nil && !slices.Contains(*req.OfferIDs, o.OfferID) || req.OfferIDs == nil && !listed(o, req.Archived) {
			return
		}

		rows = append(rows, stockRow{seq: len(rows) + 1, warehouse: warehouse, offer: o, kinds: kinds})
	}

	if cp := st.campaignOf(shop); cp != nil && (cp.PlacementType == string(yandexapi.PlacementTypeFBY) || cp.PlacementType == string(yandexapi.PlacementTypeLAAS)) {
		for _, row := range st.ownStock {
			if row.shop != shop {
				continue
			}

			if o := st.offerOf(row.offer); o != nil {
				add(row.warehouse, *o, row.kinds)
			}
		}

		return rows
	}

	var done []int64

	for _, w := range st.warehouses {
		if w.GroupID == 0 || w.shop() != shop || slices.Contains(done, w.GroupID) {
			continue
		}

		done = append(done, w.GroupID)

		for _, o := range st.offers {
			if kinds, has := st.sellerStock[sellerKey{group: w.GroupID, offer: o.OfferID}]; has {
				add(w.ID, o, kinds)
			}
		}
	}

	return rows
}

// shopStocks is getStocks: a page of the shop's rows, grouped by warehouse, counted by the products returned.
func (c *call) shopStocks() {
	var req shopStocksRequest
	if !c.body(&req) {
		return
	}

	if req.OfferIDs != nil && (len(*req.OfferIDs) == 0 || len(*req.OfferIDs) > largestOfferNames) {
		badRequest(c.w, "offerIds holds from 1 to "+strconv.Itoa(largestOfferNames)+" articles")

		return
	}

	token, size, ok := c.paging(limitsStocks)
	if !ok {
		return
	}

	shop, _ := strconv.ParseInt(c.r.PathValue("campaignId"), 10, 64)

	got, nextToken, ok := page(c, c.st.shopRows(shop, req), func(r stockRow) int { return r.seq }, token, size)
	if !ok {
		return
	}

	var warehouses []yandexapi.WarehouseOffersDTO

	for _, r := range got {
		at := slices.IndexFunc(warehouses, func(w yandexapi.WarehouseOffersDTO) bool { return w.WarehouseId == r.warehouse })
		if at < 0 {
			warehouses = append(warehouses, yandexapi.WarehouseOffersDTO{WarehouseId: r.warehouse, Offers: []yandexapi.WarehouseOfferDTO{}})
			at = len(warehouses) - 1
		}

		warehouses[at].Offers = append(warehouses[at].Offers, yandexapi.WarehouseOfferDTO{
			OfferId: r.offer.OfferID, Stocks: stocksOf(r.kinds), UpdatedAt: ptr(c.st.now()),
		})
	}

	c.countProducts(len(got))

	if warehouses == nil {
		warehouses = []yandexapi.WarehouseOffersDTO{}
	}

	c.json(http.StatusOK, yandexapi.GetWarehouseStocksResponse{
		Status: statusOK, Result: &yandexapi.GetWarehouseStocksDTO{Warehouses: warehouses, Paging: next(nextToken)},
	})
}

// fulfilmentWarehouses is getFulfillmentWarehouses: the warehouses of Яндекс Маркет that the control call named, whatever the shop
// (the optional campaignId is read and not used: the fake keeps no warehouse apart per shop).
func (c *call) fulfilmentWarehouses() {
	out := make([]yandexapi.FulfillmentWarehouseDTO, len(c.st.fulfilment))
	for i, w := range c.st.fulfilment {
		out[i] = yandexapi.FulfillmentWarehouseDTO{Id: w.id, Name: w.name}
	}

	c.json(http.StatusOK, yandexapi.GetFulfillmentWarehousesResponse{
		Status: statusOK, Result: &yandexapi.FulfillmentWarehousesDTO{Warehouses: out},
	})
}

// pagedWarehousesRequest is what getPagedWarehouses reads of its body: the shops to give the warehouses of.
type pagedWarehousesRequest struct {
	CampaignIDs *[]int64 `json:"campaignIds"`
}

// pagedWarehouses is getPagedWarehouses: every warehouse in a group of warehouses and, when the setup says so, one of no group;
// each with its shop, whether it takes Express, and, in a group, the group's number and name.
func (c *call) pagedWarehouses() {
	var req pagedWarehousesRequest
	if !c.body(&req) {
		return
	}

	token, size, ok := c.paging(limitsWarehouses)
	if !ok {
		return
	}

	var matching []warehouse

	for _, w := range c.st.warehouses {
		if w.GroupID == 0 && !w.InPagedList {
			continue
		}

		if req.CampaignIDs != nil && !slices.Contains(*req.CampaignIDs, w.shop()) {
			continue
		}

		matching = append(matching, w)
	}

	got, nextToken, ok := page(c, matching, func(w warehouse) int { return w.seq }, token, size)
	if !ok {
		return
	}

	out := make([]yandexapi.WarehouseDetailsDTO, len(got))

	for i, w := range got {
		express := w.Express || slices.ContainsFunc(w.Models, func(m warehouseModel) bool { return m.PlacementType == string(yandexapi.WarehouseProgramTypeEXPRESS) })
		out[i] = yandexapi.WarehouseDetailsDTO{Id: w.ID, Name: w.Name, CampaignId: w.shop(), Express: express}

		if w.GroupID > 0 {
			out[i].GroupInfo = &yandexapi.WarehouseGroupInfoDTO{Id: w.GroupID, Name: w.GroupName}
		}
	}

	c.json(http.StatusOK, yandexapi.GetPagedWarehousesResponse{
		Status: statusOK, Result: &yandexapi.PagedWarehousesDTO{Warehouses: out, Paging: next(nextToken)},
	})
}
