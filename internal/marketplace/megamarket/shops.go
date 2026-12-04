package megamarket

import (
	"context"
	"net/http"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/megamarket/mmapi/stores"
)

// storesPage is how many shops one store/find page asks for (the adapter's choice; the file's example asks for 500).
const storesPage = 100

// Warehouses implements marketplace.WarehouseReader: Мегамаркет gives no list of the seller's warehouses (MMC J13), so the
// reading gives none, without a call; each warehouse is learned from the first order that names it
// (Description.WarehousesFromOrders) and kept through this daily reading.
func (a *Adapter) Warehouses(context.Context, marketplace.Conn) ([]marketplace.Warehouse, error) {
	return []marketplace.Warehouse{}, nil
}

// Shops implements marketplace.ShopReader: the seller's shops from store/find (MMC B9), active and switched off alike, pages of
// storesPage by offset until a shorter page. Each shop is its id (the seller's own), its caption and the address as the answer
// gives them, and whether it is switched off in the cabinet. A token Мегамаркет refused the shops to at its check reads none, and
// the shops kept stay as they are.
func (a *Adapter) Shops(ctx context.Context, conn marketplace.Conn) ([]marketplace.Shop, error) {
	if conn.Lacks(categoryShops) {
		return nil, nil
	}

	client, err := a.storesClient(conn)
	if err != nil {
		return nil, err
	}

	list := []marketplace.Shop{}

	for _, active := range []bool{true, false} {
		shops, err := findShops(ctx, client, active)
		if err != nil {
			return nil, err
		}

		list = append(list, shops...)
	}

	return list, nil
}

// findShops reads every page of the shops whose isActive is active.
func findShops(ctx context.Context, client *stores.ClientWithResponses, active bool) ([]marketplace.Shop, error) {
	var found []marketplace.Shop

	for offset := 0; ; offset += storesPage {
		filter := struct {
			Fields   []map[string]interface{} `json:"fields"`
			IsActive bool                     `json:"isActive"`
			Limit    int                      `json:"limit"`
			Offset   int                      `json:"offset"`
		}{Fields: []map[string]interface{}{}, IsActive: active, Limit: storesPage, Offset: offset}

		var body stores.PostApiMerchantIntegrationCcV1StoreFindJSONRequestBody

		body.Data = &struct {
			Filter *struct {
				Fields   []map[string]interface{} `json:"fields"`
				IsActive bool                     `json:"isActive"`
				Limit    int                      `json:"limit"`
				Offset   int                      `json:"offset"`
			} `json:"filter,omitempty"`
		}{Filter: &filter}

		res, err := client.PostApiMerchantIntegrationCcV1StoreFindWithResponse(ctx, &stores.PostApiMerchantIntegrationCcV1StoreFindParams{}, body)
		if err != nil {
			return nil, err
		}

		if res.StatusCode() != http.StatusOK || res.JSON200 == nil {
			return nil, refusalOf(res.StatusCode(), res.Body, pathStores)
		}

		var page int

		if res.JSON200.Data != nil && res.JSON200.Data.Stores != nil {
			for _, s := range *res.JSON200.Data.Stores {
				page++

				shop := marketplace.Shop{Number: adapterkit.Value(s.Id), Scheme: string(marketplace.SchemePickup), Inactive: !adapterkit.Value(s.IsActive)}
				if s.Label != nil {
					shop.Name = adapterkit.Value(s.Label.Caption)
				}

				if s.Location != nil && s.Location.Address != nil {
					shop.Address = adapterkit.Value(s.Location.Address.Source)
				}

				if shop.Name == "" {
					shop.Name = shop.Number
				}

				found = append(found, shop)
			}
		}

		if page < storesPage {
			return found, nil
		}
	}
}
