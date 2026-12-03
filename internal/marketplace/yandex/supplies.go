package yandex

import (
	"context"
	"slices"
	"strconv"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/yandex/yandexapi"
)

// The part supplies.read of Яндекс Маркет (Plan 14, section D; SOW = .agents/research/marketplaces-supplies-on-the-way-official-
// documents-check-2026-12-03.md, part Y): the seller's requests for a supply to Яндекс Маркет's own warehouses (FBY), only read, from
// getSupplyRequests (the list, with the state of each) and getSupplyRequestItems (the products of one request). A request's products
// are read only when its mark of the last change («updatedAt») is not the one the engine knows.
//
// Only requests of the type SUPPLY are asked for: a withdrawal and a disposal are no delivery (SOW Y3.2). Яндекс Маркет gives no
// grouping of its states, so the table below is the reading SOW Y3.1 sets down as an inference, to be checked on a real cabinet. A
// delivery to a pickup point is left out (SOW Y7). A multi-supply is a parent request that lists its children, which are requests
// of their own: the parent counts nothing and its children count; a parent without children counts itself (SOW gap 4, the cautious
// reading, so no unit counts twice).
//
// Not sourced: whether a request is visible under more than one shop of a cabinet (SOW gap 7); a request seen under two shops would
// be given twice. The cabinet's own name of the key's level is not documented either (SOW gap 8).

const (
	// supplyRequestsPage is the largest page of the list (PageLimit100). supplyItemsPage is a page of products: the description
	// allows 500 in the query and 100 in the answer (SOW Y2.2, gap 9), so the page asked is the smaller.
	supplyRequestsPage = 100
	supplyItemsPage    = 100
)

// supplyStages is THE table of Яндекс Маркет's states of a request in the stages of a delivery (SOW Y3.1). A state that is not in it
// is stageUnknown. The states of a withdrawal, a disposal and a move (READY_FOR_UTILIZATION, READY_TO_WITHDRAW, TRANSIT_MOVING) are
// not in it either: no delivery of the seller is ever in them.
var supplyStages = map[yandexapi.SupplyRequestStatusType]string{
	yandexapi.SupplyRequestStatusTypeREGISTEREDINELECTRONICQUEUE: marketplace.StageOnTheWay,
	yandexapi.SupplyRequestStatusTypeARRIVEDTOSERVICE:            marketplace.StageOnTheWay,
	yandexapi.SupplyRequestStatusTypeARRIVEDTOXDOCSERVICE:        marketplace.StageOnTheWay,
	yandexapi.SupplyRequestStatusTypeSHIPPEDTOSERVICE:            marketplace.StageOnTheWay,
	yandexapi.SupplyRequestStatusTypeWAREHOUSEHANDLING:           marketplace.StageOnTheWay,
	yandexapi.SupplyRequestStatusTypeWAREHOUSESIGNEDACT:          marketplace.StageOnTheWay,

	yandexapi.SupplyRequestStatusTypeCREATED:                   marketplace.StagePlanned,
	yandexapi.SupplyRequestStatusTypeVALIDATED:                 marketplace.StagePlanned,
	yandexapi.SupplyRequestStatusTypePUBLISHED:                 marketplace.StagePlanned,
	yandexapi.SupplyRequestStatusTypeACCEPTEDBYWAREHOUSESYSTEM: marketplace.StagePlanned,
	yandexapi.SupplyRequestStatusTypeNEEDPREPARATION:           marketplace.StagePlanned,

	yandexapi.SupplyRequestStatusTypeFINISHED:  marketplace.StageNothing,
	yandexapi.SupplyRequestStatusTypeCANCELLED: marketplace.StageNothing,
	yandexapi.SupplyRequestStatusTypeINVALID:   marketplace.StageNothing,

	// A cancellation asked and not decided keeps the stage the request had before (the request lives until CANCELLED).
	yandexapi.SupplyRequestStatusTypeCANCELLATIONREQUESTED: marketplace.StageKept,
	yandexapi.SupplyRequestStatusTypeCANCELLATIONREJECTED:  marketplace.StageKept,
}

// stageOf is the stage of a state in Яндекс Маркет's words.
func stageOf(state string) string {
	if stage, ok := supplyStages[yandexapi.SupplyRequestStatusType(state)]; ok {
		return stage
	}

	return marketplace.StageUnknown
}

// askedStates are the states the list is asked for: those of a request that is planned, on its way, or in a cancellation not decided.
// What counts nothing in the end (accepted, cancelled, refused) is not asked for, and a request not given any more counts nothing.
var askedStates = func() []yandexapi.SupplyRequestStatusType {
	var asked []yandexapi.SupplyRequestStatusType

	for state, stage := range supplyStages {
		if stage != marketplace.StageNothing {
			asked = append(asked, state)
		}
	}

	slices.Sort(asked)

	return asked
}()

// supplyRequest is a request of getSupplyRequests, read as the answer writes it: the moments stay the text Яндекс Маркет wrote, so
// that the mark of a change is given as it was written.
type supplyRequest struct {
	ID struct {
		ID                   int64  `json:"id"`
		MarketplaceRequestID string `json:"marketplaceRequestId"`
		WarehouseRequestID   string `json:"warehouseRequestId"`
	} `json:"id"`
	Status         string `json:"status"`
	UpdatedAt      string `json:"updatedAt"`
	TargetLocation struct {
		RequestedDate string `json:"requestedDate"`
		ServiceID     int64  `json:"serviceId"`
		Name          string `json:"name"`
		Type          string `json:"type"`
	} `json:"targetLocation"`
	ChildrenLinks []struct{} `json:"childrenLinks"`
}

// supplyItem is a product of getSupplyRequestItems: its seller's article and the units planned and accepted.
type supplyItem struct {
	OfferID  string `json:"offerId"`
	Counters struct {
		PlanCount int64 `json:"planCount"`
		FactCount int64 `json:"factCount"`
	} `json:"counters"`
}

// Deliveries implements marketplace.SuppliesReader: the requests of every shop of FBY whose API is on, of the type SUPPLY and in a
// state that is planned, on its way, or in a cancellation not decided. A key without the level of supplies reads nothing and asks
// nobody; a shop of another scheme is not asked.
func (a *Adapter) Deliveries(ctx context.Context, conn marketplace.Conn, products []marketplace.Product, known map[string]string) ([]marketplace.Delivery, error) {
	if conn.Lacks(categorySupplies) {
		return nil, nil
	}

	shops, err := a.fbyShops(ctx, conn)
	if err != nil {
		return nil, err
	}

	// A product's number is its article (productOf), so the seller's article, which is all a request's product names, finds it.
	catalogue := make(map[string]marketplace.Product, len(products))
	for _, p := range products {
		catalogue[p.Article] = p
	}

	var list []marketplace.Delivery

	for _, shop := range shops {
		requests, err := a.supplyRequests(ctx, conn, shop)
		if err != nil {
			return nil, err
		}

		for _, q := range requests {
			d, ok := deliveryOf(q)
			if !ok {
				continue
			}

			mark, isKnown := known[d.Number]

			switch {
			case isKnown && mark == d.Updated:
				d.Unchanged = true
			case len(q.ChildrenLinks) == 0:
				if d.Units, err = a.supplyUnits(ctx, conn, shop, q.ID.ID, catalogue); err != nil {
					return nil, err
				}
			}

			list = append(list, d)
		}
	}

	return list, nil
}

// deliveryOf is the delivery a request is, without its products; false for a request that is left out, one to a pickup point. A
// parent that lists children counts nothing.
func deliveryOf(q supplyRequest) (marketplace.Delivery, bool) {
	if q.TargetLocation.Type == string(yandexapi.SupplyRequestLocationTypePICKUPPOINT) {
		return marketplace.Delivery{}, false
	}

	number := strconv.FormatInt(q.ID.ID, 10)

	d := marketplace.Delivery{
		Number: number, Cabinet: firstOf(q.ID.MarketplaceRequestID, q.ID.WarehouseRequestID, number),
		State: q.Status, Stage: stageOf(q.Status), WarehouseName: q.TargetLocation.Name, Updated: q.UpdatedAt,
	}

	if len(q.ChildrenLinks) > 0 {
		d.Stage = marketplace.StageNothing
	}

	if q.TargetLocation.ServiceID != 0 {
		d.Warehouse = strconv.FormatInt(q.TargetLocation.ServiceID, 10)
	}

	// The day is the cabinet's: Moscow's.
	if day := momentOf(q.TargetLocation.RequestedDate); !day.IsZero() {
		d.Day = day.In(moscow).Format("2006-01-02")
	}

	return d, true
}

// firstOf is the first text that is not empty.
func firstOf(texts ...string) string {
	if i := slices.IndexFunc(texts, func(text string) bool { return text != "" }); i >= 0 {
		return texts[i]
	}

	return ""
}

// supplyRequests reads getSupplyRequests of a shop, every page: the requests of the type SUPPLY in the states asked for.
func (a *Adapter) supplyRequests(ctx context.Context, conn marketplace.Conn, shop int64) ([]supplyRequest, error) {
	client, err := a.client(conn)
	if err != nil {
		return nil, err
	}

	types, states := []yandexapi.SupplyRequestType{yandexapi.SupplyRequestTypeSUPPLY}, askedStates

	return readPages(func(token *string) ([]supplyRequest, *string, error) {
		limit := yandexapi.PageLimit100(supplyRequestsPage)

		res, err := client.GetSupplyRequests(ctx, shop, &yandexapi.GetSupplyRequestsParams{PageToken: token, Limit: &limit},
			yandexapi.GetSupplyRequestsRequest{RequestTypes: &types, RequestStatuses: &states})
		if err != nil {
			return nil, nil, err
		}

		defer func() { _ = res.Body.Close() }()

		var page struct {
			Result *struct {
				Requests []supplyRequest `json:"requests"`
				Paging   *paging         `json:"paging"`
			} `json:"result"`
		}

		if err := answerOf(res, "getSupplyRequests", categorySupplies, &page); err != nil {
			return nil, nil, err
		}

		if page.Result == nil {
			return nil, nil, ownRefusal(codeAnswerUnreadable, map[string]any{"method": "getSupplyRequests"})
		}

		return page.Result.Requests, tokenOf(page.Result.Paging), nil
	})
}

// supplyUnits reads getSupplyRequestItems of a request, every page, and turns the products into the delivery's units: a product is
// found in the catalogue by its seller's article (offerId), and one the catalogue does not have is kept with its article alone. The
// units not accepted are those planned less those accepted, never below none.
func (a *Adapter) supplyUnits(ctx context.Context, conn marketplace.Conn, shop, request int64, catalogue map[string]marketplace.Product) ([]marketplace.DeliveryUnits, error) {
	client, err := a.client(conn)
	if err != nil {
		return nil, err
	}

	items, err := readPages(func(token *string) ([]supplyItem, *string, error) {
		limit := yandexapi.PageLimit500(supplyItemsPage)

		res, err := client.GetSupplyRequestItems(ctx, shop, &yandexapi.GetSupplyRequestItemsParams{PageToken: token, Limit: &limit},
			yandexapi.GetSupplyRequestItemsRequest{RequestId: request})
		if err != nil {
			return nil, nil, err
		}

		defer func() { _ = res.Body.Close() }()

		var page struct {
			Result *struct {
				Items  []supplyItem `json:"items"`
				Paging *paging      `json:"paging"`
			} `json:"result"`
		}

		if err := answerOf(res, "getSupplyRequestItems", categorySupplies, &page); err != nil {
			return nil, nil, err
		}

		if page.Result == nil {
			return nil, nil, ownRefusal(codeAnswerUnreadable, map[string]any{"method": "getSupplyRequestItems"})
		}

		return page.Result.Items, tokenOf(page.Result.Paging), nil
	})
	if err != nil {
		return nil, err
	}

	units := make([]marketplace.DeliveryUnits, len(items))

	for i, it := range items {
		units[i] = marketplace.DeliveryUnits{
			Article: it.OfferID, Planned: it.Counters.PlanCount, Remaining: max(0, it.Counters.PlanCount-it.Counters.FactCount),
		}

		if p, found := catalogue[it.OfferID]; found {
			units[i].Product, units[i].Card = p.Number, p.Card
		}
	}

	return units, nil
}
