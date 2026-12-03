package yandex

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/prankyman/wyo/internal/marketplace/yandex/yandexapi"
)

// The two reading methods of Plan 14, the goods on their way to Яндекс Маркет's own warehouses (research
// .agents/research/marketplaces-supplies-on-the-way-official-documents-check-2026-12-03.md, part Y, cited as SOW):
//
//   - getSupplyRequests (POST /v2/campaigns/{campaignId}/supply-requests): the shop's requests for a supply, a withdrawal and a
//     disposal, with the totals of each, 100 a page (default 50), filtered by the body (SOW Y2.1);
//   - getSupplyRequestItems (POST /v2/campaigns/{campaignId}/supply-requests/items): the products of one request, 250 a page by
//     default and 500 at most by the query, but at most 100 in an answer (the two files disagree, SOW Y2.2: the fake follows the
//     smaller, and so a page holds at most 100) (SOW Y2.2).
//
// Each has the limit of 1 000 requests an hour (SOW Y5), counted per method and per key, and the levels all-methods,
// all-methods:read-only and supplies-management:read-only. The fake has no method that creates, changes or cancels a request: a
// control call (supplies_control.go) makes and moves them.
//
// Where the files are silent the fake chose, and says so: «the fake's choice, not Яндекс Маркет's». A shop that is not of FBY or LaaS
// has no requests (SOW Y7: the answer for such a shop is not documented). Of a request's reference to another the fake keeps the
// multi-supply only (VIRTUAL_DISTRIBUTION). It keeps no transit warehouse.

// The paths of the two methods.
const (
	pathSupplyRequests     = "/v2/campaigns/{campaignId}/supply-requests"
	pathSupplyRequestItems = "/v2/campaigns/{campaignId}/supply-requests/items"
)

// scopesSupplies are the levels both description files list (x-auth-scopes): all-methods, all-methods:read-only and
// supplies-management:read-only.
var scopesSupplies = []string{"ALL_METHODS", "ALL_METHODS_READ_ONLY", "SUPPLIES_MANAGEMENT_READ_ONLY"}

// limitSupplies is the limit of both methods (x-resource-limit-config of their description files), the same without and with the
// subscription «Медиум».
var limitSupplies = limitSpec{amount: 1000, period: time.Hour}

var (
	// limitsSupplyRequests is PageLimit100: default 50, at most 100, a larger value refused.
	limitsSupplyRequests = pageLimits{def: 50, largest: 100}
	// limitsSupplyItems is PageLimit500: default 250, at most 500, a larger value refused.
	limitsSupplyItems = pageLimits{def: 250, largest: 500}
)

// largestSupplyItemsAnswer is the most products an answer of getSupplyRequestItems holds (the schema GetSupplyRequestItemsDTO,
// maxItems 100).
const largestSupplyItemsAnswer = 100

// largestRequestNumbers is the most requests a filter may name (the schema GetSupplyRequestsRequest: maxItems 100).
const largestRequestNumbers = 100

// The numbering of the requests: the API's number of the first request of a key is 3000001, and the numbers the cabinet shows are
// made of it.
const supplyNumberBase = 3_000_000

func suppliesTable() map[string]route {
	return map[string]route{
		pathSupplyRequests: {
			name: "getSupplyRequests", method: http.MethodPost, scopes: scopesSupplies, limit: limitSupplies, campaign: true, handle: (*call).supplyRequests,
		},
		pathSupplyRequestItems: {
			name: "getSupplyRequestItems", method: http.MethodPost, scopes: scopesSupplies, limit: limitSupplies, campaign: true, handle: (*call).supplyRequestItems,
		},
	}
}

// supplyItem is one product of a request: the seller's article, the units planned and the units the warehouse has accepted.
type supplyItem struct {
	offer string
	plan  int32
	fact  int32
}

// supplyRequest is a request for a supply, a withdrawal or a disposal, a shop's. seq is its place in the order the requests were
// made, which is what a page token remembers; the number in the API is made of it. The moment of the last change is kept in UTC.
type supplyRequest struct {
	seq     int
	id      int64
	shop    int64
	kind    string
	subtype string
	status  string
	updated time.Time
	parent  int64
	items   []*supplyItem

	warehouse     int64
	warehouseName string
	location      string
	// day is the requested day of the delivery, at midday of Moscow; the zero time is none.
	day time.Time
}

func (st *state) supplyOf(id int64) *supplyRequest {
	for _, q := range st.supplies {
		if q.id == id {
			return q
		}
	}

	return nil
}

// touch moves the moment of the last change: to now, and always past the moment it had, so that a change made while the clock
// stands still is a change all the same (a reading that compares the moments finds it).
func (q *supplyRequest) touch(now time.Time) {
	at := now.UTC()
	if !at.After(q.updated) {
		at = q.updated.Add(time.Millisecond)
	}

	q.updated = at
}

// counts are the totals of the request's products.
func (q *supplyRequest) counts() (plan, fact int32) {
	for _, it := range q.items {
		plan += it.plan
		fact += it.fact
	}

	return plan, fact
}

// numbers are the request's number in the API and the two numbers the cabinet shows; the words of the cabinet's are the fake's choice.
func (q *supplyRequest) numbers() yandexapi.SupplyRequestIdDTO {
	return yandexapi.SupplyRequestIdDTO{
		Id: q.id, MarketplaceRequestId: ptr("SUP-" + strconv.FormatInt(q.id, 10)), WarehouseRequestId: ptr("WH-" + strconv.FormatInt(q.id, 10)),
	}
}

// supplyDTO is the request as getSupplyRequests gives it.
func (st *state) supplyDTO(q *supplyRequest) yandexapi.SupplyRequestDTO {
	plan, fact := q.counts()

	target := yandexapi.SupplyRequestLocationDTO{
		Name: q.warehouseName, ServiceId: q.warehouse, Type: yandexapi.SupplyRequestLocationType(q.location),
		Address: yandexapi.SupplyRequestLocationAddressDTO{FullAddress: "Адрес: " + q.warehouseName},
	}
	if !q.day.IsZero() {
		target.RequestedDate = ptr(q.day)
	}

	out := yandexapi.SupplyRequestDTO{
		Id: q.numbers(), Type: yandexapi.SupplyRequestType(q.kind), Subtype: yandexapi.SupplyRequestSubType(q.subtype),
		Status: yandexapi.SupplyRequestStatusType(q.status), UpdatedAt: q.updated, TargetLocation: target,
		Counters: yandexapi.SupplyRequestCountersDTO{PlanCount: ptr(plan), FactCount: ptr(fact), UndefinedCount: ptr(plan - fact)},
	}

	if parent := st.supplyOf(q.parent); parent != nil {
		out.ParentLink = &yandexapi.SupplyRequestReferenceDTO{Id: parent.numbers(), Type: yandexapi.SupplyRequestReferenceTypeVIRTUALDISTRIBUTION}
	}

	var children []yandexapi.SupplyRequestReferenceDTO

	for _, c := range st.supplies {
		if c.parent == q.id {
			children = append(children, yandexapi.SupplyRequestReferenceDTO{Id: c.numbers(), Type: yandexapi.SupplyRequestReferenceTypeVIRTUALDISTRIBUTION})
		}
	}

	if children != nil {
		out.ChildrenLinks = &children
	}

	return out
}

// supplyRequestsFilter is what getSupplyRequests reads of its body (GetSupplyRequestsRequest). The sorting is read and not used:
// the requests come in the order they were made.
type supplyRequestsFilter struct {
	RequestIDs      *[]int64   `json:"requestIds"`
	RequestDateFrom *time.Time `json:"requestDateFrom"`
	RequestDateTo   *time.Time `json:"requestDateTo"`
	RequestTypes    *[]string  `json:"requestTypes"`
	RequestSubtypes *[]string  `json:"requestSubtypes"`
	RequestStatuses *[]string  `json:"requestStatuses"`
}

// valid refuses a filter the description does not allow: a list that is empty, one of more than 100 numbers, a word that is not one
// of the schema's.
func (f supplyRequestsFilter) valid() error {
	if f.RequestIDs != nil && (len(*f.RequestIDs) == 0 || len(*f.RequestIDs) > largestRequestNumbers) {
		return fmt.Errorf("requestIds holds from 1 to %d numbers", largestRequestNumbers)
	}

	for name, list := range map[string]struct {
		words *[]string
		valid func(string) bool
	}{
		"requestTypes":    {f.RequestTypes, func(w string) bool { return yandexapi.SupplyRequestType(w).Valid() }},
		"requestSubtypes": {f.RequestSubtypes, func(w string) bool { return yandexapi.SupplyRequestSubType(w).Valid() }},
		"requestStatuses": {f.RequestStatuses, func(w string) bool { return yandexapi.SupplyRequestStatusType(w).Valid() }},
	} {
		if list.words == nil {
			continue
		}

		if len(*list.words) == 0 {
			return fmt.Errorf("%s holds at least one word", name)
		}

		if i := slices.IndexFunc(*list.words, func(w string) bool { return !list.valid(w) }); i >= 0 {
			return fmt.Errorf("%q is not one of the words of %s", (*list.words)[i], name)
		}
	}

	return nil
}

// matches says whether a request is one the filter names: the filters of the days read the requested day of the delivery (the
// description of the filter), and a request with no day is left out when a day is asked.
func (f supplyRequestsFilter) matches(q *supplyRequest) bool {
	switch {
	case f.RequestIDs != nil && !slices.Contains(*f.RequestIDs, q.id),
		f.RequestTypes != nil && !slices.Contains(*f.RequestTypes, q.kind),
		f.RequestSubtypes != nil && !slices.Contains(*f.RequestSubtypes, q.subtype),
		f.RequestStatuses != nil && !slices.Contains(*f.RequestStatuses, q.status):
		return false
	case f.RequestDateFrom != nil && (q.day.IsZero() || q.day.Before(*f.RequestDateFrom)),
		f.RequestDateTo != nil && (q.day.IsZero() || q.day.After(*f.RequestDateTo)):
		return false
	}

	return true
}

// supplyRequests is getSupplyRequests: a page of the shop's requests that the filter names.
func (c *call) supplyRequests() {
	var filter supplyRequestsFilter
	if !c.body(&filter) {
		return
	}

	if err := filter.valid(); err != nil {
		badRequest(c.w, err.Error())

		return
	}

	token, size, ok := c.paging(limitsSupplyRequests)
	if !ok {
		return
	}

	shop, _ := strconv.ParseInt(c.r.PathValue("campaignId"), 10, 64)

	var matching []*supplyRequest

	for _, q := range c.st.supplies {
		if q.shop == shop && filter.matches(q) {
			matching = append(matching, q)
		}
	}

	got, nextToken, ok := page(c, matching, func(q *supplyRequest) int { return q.seq }, token, size)
	if !ok {
		return
	}

	out := make([]yandexapi.SupplyRequestDTO, len(got))
	for i, q := range got {
		out[i] = c.st.supplyDTO(q)
	}

	c.json(http.StatusOK, yandexapi.GetSupplyRequestsResponse{
		Status: statusOK, Result: &yandexapi.GetSupplyRequestsDTO{Requests: out, Paging: next(nextToken)},
	})
}

// supplyItemsRequest is what getSupplyRequestItems reads of its body: the number of the request in the API.
type supplyItemsRequest struct {
	RequestID int64 `json:"requestId"`
}

// supplyRequestItems is getSupplyRequestItems: a page of the products of one request of the shop. A request that is not the
// shop's, or is no one's, is answered 404 (the description lists it), in the fake's words.
func (c *call) supplyRequestItems() {
	var req supplyItemsRequest
	if !c.requireBody(&req) {
		return
	}

	if req.RequestID < 1 {
		badRequest(c.w, "requestId must be a positive number")

		return
	}

	token, size, ok := c.paging(limitsSupplyItems)
	if !ok {
		return
	}

	shop, _ := strconv.ParseInt(c.r.PathValue("campaignId"), 10, 64)

	q := c.st.supplyOf(req.RequestID)
	if q == nil || q.shop != shop {
		writeRefusal(c.w, refusal{http.StatusNotFound, "NOT_FOUND", "Failed to find supply request with id '" + strconv.FormatInt(req.RequestID, 10) + "'"})

		return
	}

	type placed struct {
		seq  int
		item *supplyItem
	}

	items := make([]placed, len(q.items))
	for i, it := range q.items {
		items[i] = placed{seq: i + 1, item: it}
	}

	got, nextToken, ok := page(c, items, func(p placed) int { return p.seq }, token, min(size, largestSupplyItemsAnswer))
	if !ok {
		return
	}

	out := make([]yandexapi.SupplyRequestItemDTO, len(got))

	for i, p := range got {
		name := p.item.offer
		if o := c.st.offerOf(p.item.offer); o != nil {
			name = o.Name
		}

		out[i] = yandexapi.SupplyRequestItemDTO{
			OfferId: p.item.offer, Name: name,
			Counters: yandexapi.SupplyRequestItemCountersDTO{PlanCount: ptr(p.item.plan), FactCount: ptr(p.item.fact)},
		}
	}

	c.json(http.StatusOK, yandexapi.GetSupplyRequestItemsResponse{
		Status: statusOK, Result: &yandexapi.GetSupplyRequestItemsDTO{Items: out, Paging: next(nextToken)},
	})
}
