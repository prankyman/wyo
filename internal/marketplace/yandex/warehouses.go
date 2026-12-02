package yandex

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/yandex/yandexapi"
)

// cabinetWarehouse is a warehouse of the cabinet as the two lists of Яндекс Маркет give it, joined by its number: the list of
// getPartnerWarehouses gives the models it works in (and none for a warehouse in a group of warehouses: it «не возвращает
// группы складов»), the list of getPagedWarehouses gives its shop, whether it takes Express and, in a group, the group.
// A warehouse only one list names is kept as that list gives it.
type cabinetWarehouse struct {
	ID   int64
	Name string
	// Models are the models of the first list; none when only the second list names the warehouse.
	Models []yandexapi.PartnerWarehouseModelDTO
	// Shop and Express are the second list's campaignId and express, 0 and false when it does not name the warehouse.
	Shop    int64
	Express bool
	// Group and GroupName are the group of warehouses the second list puts the warehouse in; 0 and empty for none.
	Group     int64
	GroupName string
}

// serves says whether the warehouse takes the orders of a shop of the scheme the program wants. A warehouse of the first list
// does by its models (the model of that scheme at that shop); one only the second list names has no models and does by its
// shop, and for Express by its express flag, because that list has no scheme to name.
func (w cabinetWarehouse) serves(shop int64, want yandexapi.WarehouseProgramType) bool {
	if len(w.Models) > 0 {
		return slices.ContainsFunc(w.Models, func(m yandexapi.PartnerWarehouseModelDTO) bool {
			return m.PlacementType == want && adapterkit.Value(m.CampaignId) == shop
		})
	}

	return w.Shop == shop && (want != yandexapi.WarehouseProgramTypeEXPRESS || w.Express)
}

// express says the warehouse is an Express one: it has an EXPRESS model, or, with no model known, the second list says it takes Express.
func (w cabinetWarehouse) express() bool {
	if len(w.Models) == 0 {
		return w.Express
	}

	return slices.ContainsFunc(w.Models, func(m yandexapi.PartnerWarehouseModelDTO) bool {
		return m.PlacementType == yandexapi.WarehouseProgramTypeEXPRESS
	})
}

// sellerDelivers says every model of the warehouse is DBS: the seller delivers its orders to the buyer itself.
func (w cabinetWarehouse) sellerDelivers() bool {
	return len(w.Models) > 0 && !slices.ContainsFunc(w.Models, func(m yandexapi.PartnerWarehouseModelDTO) bool {
		return m.PlacementType != yandexapi.WarehouseProgramTypeDBS
	})
}

// joinWarehouses joins the two lists by the warehouse's number and drops none: the first list's order, then the warehouses only the
// second list names, in its order.
func joinWarehouses(partner []yandexapi.PartnerWarehouseDTO, paged []yandexapi.WarehouseDetailsDTO) []cabinetWarehouse {
	joined := make([]cabinetWarehouse, 0, len(partner)+len(paged))

	for _, w := range partner {
		joined = append(joined, cabinetWarehouse{ID: w.Id, Name: w.Name, Models: w.Models})
	}

	for _, w := range paged {
		at := slices.IndexFunc(joined, func(j cabinetWarehouse) bool { return j.ID == w.Id })
		if at < 0 {
			joined = append(joined, cabinetWarehouse{ID: w.Id, Name: w.Name})
			at = len(joined) - 1
		}

		joined[at].Shop, joined[at].Express = w.CampaignId, w.Express

		if w.GroupInfo != nil {
			joined[at].Group, joined[at].GroupName = w.GroupInfo.Id, w.GroupInfo.Name
		}
	}

	return joined
}

// Warehouses implements marketplace.WarehouseReader: the warehouses of the cabinet, both lists joined (readWarehouses). A warehouse
// whose every model is DBS is one whose orders the seller delivers to the buyer itself (they are never read); one with an EXPRESS
// model is an Express warehouse; one in a group of warehouses keeps the group's number and name and its shop, whose stock reading
// reads the group's stock.
func (a *Adapter) Warehouses(ctx context.Context, conn marketplace.Conn) ([]marketplace.Warehouse, error) {
	business, err := a.business(ctx, conn)
	if err != nil {
		return nil, err
	}

	raw, err := a.readWarehouses(ctx, conn, business)
	if err != nil {
		return nil, err
	}

	list := make([]marketplace.Warehouse, 0, len(raw))

	for _, w := range raw {
		out := marketplace.Warehouse{Number: strconv.FormatInt(w.ID, 10), Name: w.Name, SellerDelivers: w.sellerDelivers(), Express: w.express()}

		if w.Group > 0 {
			out.Group, out.GroupName, out.Shop = strconv.FormatInt(w.Group, 10), w.GroupName, strconv.FormatInt(w.Shop, 10)
		}

		list = append(list, out)
	}

	return list, nil
}

// readWarehouses reads a cabinet's warehouses from both lists, every page of each, joins them by number and keeps them for finding
// an order's warehouse. The list of getPagedWarehouses is made for cabinets with groups of warehouses; whether it also names a
// warehouse of no group, and what it answers a cabinet without groups, is not documented. So a warehouse of the first list is never
// dropped for the second's silence, and a refusal of the second list's request itself (400 or 404 — an answer, not a limit, a
// failure of Яндекс Маркет or a missing level) is taken for «this cabinet has no groups»: the first list stands alone.
func (a *Adapter) readWarehouses(ctx context.Context, conn marketplace.Conn, business int64) ([]cabinetWarehouse, error) {
	partner, err := a.partnerWarehouses(ctx, conn, business)
	if err != nil {
		return nil, err
	}

	paged, err := a.pagedWarehouses(ctx, conn, business)

	var refusal *marketplace.Refusal
	if errors.As(err, &refusal) && refusal.Code == codeRequestRefused && refusal.Status != 0 && refusal.Status < http.StatusInternalServerError {
		paged, err = nil, nil
	}

	if err != nil {
		return nil, err
	}

	joined := joinWarehouses(partner, paged)

	a.mu.Lock()
	a.warehouses[business] = cachedWarehouses{at: a.opts.Clock.Now(), list: joined}
	a.mu.Unlock()

	return joined, nil
}

// partnerWarehouses reads getPartnerWarehouses, every page: the warehouses of no group, with their models.
func (a *Adapter) partnerWarehouses(ctx context.Context, conn marketplace.Conn, business int64) ([]yandexapi.PartnerWarehouseDTO, error) {
	client, err := a.client(conn)
	if err != nil {
		return nil, err
	}

	return readPages(func(token *string) ([]yandexapi.PartnerWarehouseDTO, *string, error) {
		limit := yandexapi.PageLimit30(warehousesPage)

		res, err := client.GetPartnerWarehousesWithResponse(ctx, business,
			&yandexapi.GetPartnerWarehousesParams{PageToken: token, Limit: &limit}, yandexapi.GetPartnerWarehousesRequest{})
		if err != nil {
			return nil, nil, err
		}

		if res.StatusCode() != http.StatusOK || res.JSON200 == nil || res.JSON200.Result == nil {
			return nil, nil, refusalOf(res.StatusCode(), res.Body, categoryOrders)
		}

		return res.JSON200.Result.Warehouses, nextToken(res.JSON200.Result.Paging), nil
	})
}

// pagedWarehouses reads getPagedWarehouses, every page: the warehouses of a cabinet with groups, each with its shop and, in a
// group, the group.
func (a *Adapter) pagedWarehouses(ctx context.Context, conn marketplace.Conn, business int64) ([]yandexapi.WarehouseDetailsDTO, error) {
	client, err := a.client(conn)
	if err != nil {
		return nil, err
	}

	return readPages(func(token *string) ([]yandexapi.WarehouseDetailsDTO, *string, error) {
		limit := yandexapi.PageLimit30(warehousesPage)

		res, err := client.GetPagedWarehousesWithResponse(ctx, business,
			&yandexapi.GetPagedWarehousesParams{PageToken: token, Limit: &limit}, yandexapi.GetPagedWarehousesRequest{})
		if err != nil {
			return nil, nil, err
		}

		if res.StatusCode() != http.StatusOK || res.JSON200 == nil || res.JSON200.Result == nil {
			return nil, nil, refusalOf(res.StatusCode(), res.Body, categoryOrders)
		}

		return res.JSON200.Result.Warehouses, nextToken(res.JSON200.Result.Paging), nil
	})
}
