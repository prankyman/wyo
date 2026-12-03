package wildberries

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/wildberries/wbapi/supplies"
)

// The part supplies.read (Plan 14, section B): the seller's deliveries to Wildberries' own warehouses — «поставка» FBW, not the
// assembly supply of the orders — from supplies-api.wildberries.ru (07-orders-fbw.yaml, read 2026-12-03), only read, in the token
// category «Поставки». Three methods, all with x-readonly-method: true: the list (a POST, because its filter is the body), one
// delivery and its goods. Every fact below is from that file or from .agents/research/marketplaces-supplies-on-the-way-official-
// documents-check-2026-12-03.md, part W («SOW»); what neither says is marked «not sourced».

const (
	// maxDeliveries and maxDeliveryGoods are the most rows a page of the list and of the goods holds: «maximum 1000» of both.
	maxDeliveries    = 1000
	maxDeliveryGoods = 1000
	// preorderPrefix starts the number of a delivery that is still an order: an order has no supply number (supplyID is null) and is
	// read by its own number, with isPreorderID=true. When Wildberries plans it, it becomes a supply with a number of its own, so a
	// reading no longer gives the order and the engine drops it (a delivery the reading no longer gives counts nothing).
	preorderPrefix = "preorder-"
)

var errGoodsBelowNothing = errors.New("the goods of a delivery hold a number of units below nothing")

// The statuses of a delivery in Wildberries' own words (07-orders-fbw.yaml: 1 to 6, the same in the filter, the list and the details),
// and the stage the adapter reads each as (SOW W§2): 3, 4 and 6 are on the way — the goods have left the seller and are not all
// accepted —, 1 and 2 are planned — not sent yet —, 5 is accepted and counts nothing.
var deliveryStatuses = map[int]struct{ words, stage string }{
	1: {"Не запланировано", marketplace.StagePlanned},
	2: {"Запланировано", marketplace.StagePlanned},
	3: {"Отгрузка разрешена", marketplace.StageOnTheWay},
	4: {"Идёт приёмка", marketplace.StageOnTheWay},
	5: {"Принято", marketplace.StageNothing},
	6: {"Отгружено на воротах", marketplace.StageOnTheWay},
}

// askedStatuses are the statuses the list is asked for: every one that counts or is planned (SOW W§2). «Принято» (5) is not asked.
var askedStatuses = []supplies.ModelsHandySupplyStatus{1, 2, 3, 4, 6}

// listed is a delivery of the list with the number it is read by.
type listed struct {
	number     string
	id         int
	isPreorder bool
	delivery   marketplace.Delivery
}

// Deliveries implements marketplace.SuppliesReader: every delivery of the account in a status the list is asked for, a virtual one
// («Перенос остатков» and the rest, boxTypeID 0: not goods travelling, SOW W§2) left out. A delivery whose mark (updatedDate) is the
// one known is given Unchanged without being read again; another is read with its details (the warehouse) and its goods, by pages.
// The number of a delivery is its supply number, or «preorder-» and its order's number while it has none; the number the cabinet
// shows is the same number without the prefix. A delivery Wildberries lists and then does not know (404) is left out, as is one that
// has no number at all to be read by. A key without the category «Поставки» and a test key (no sandbox host serves these methods)
// read nothing and ask nobody.
func (a *Adapter) Deliveries(ctx context.Context, conn marketplace.Conn, products []marketplace.Product, known map[string]string) ([]marketplace.Delivery, error) {
	if conn.Test || conn.Lacks(categorySupplies) {
		return nil, nil
	}

	client, err := suppliesClient(conn, a.origin(hostSupplies))
	if err != nil {
		return nil, err
	}

	list, err := a.listDeliveries(ctx, client)
	if err != nil {
		return nil, err
	}

	byBarcode := productsByBarcode(products)

	var out []marketplace.Delivery

	for _, item := range list {
		d := item.delivery

		if mark, ok := known[item.number]; ok && d.Updated != "" && mark == d.Updated {
			d.Unchanged = true
			out = append(out, d)

			continue
		}

		found, err := a.readDelivery(ctx, client, item, &d, byBarcode)
		if err != nil {
			return nil, err
		}

		if found {
			out = append(out, d)
		}
	}

	return out, nil
}

// listDeliveries reads the whole list of the statuses asked, a page of a.deliveriesPage from an offset, until a page is shorter than
// asked (the answer has no total and no cursor, SOW W§1.1). Each delivery carries what the list gives: its numbers, its state and
// stage, its planned day and its mark.
func (a *Adapter) listDeliveries(ctx context.Context, client *supplies.ClientWithResponses) ([]listed, error) {
	var out []listed

	for offset := 0; ; offset += a.deliveriesPage {
		res, err := client.PostV1SuppliesWithResponse(ctx,
			&supplies.PostV1SuppliesParams{Limit: &a.deliveriesPage, Offset: &offset}, supplies.PostV1SuppliesJSONRequestBody{StatusIDs: &askedStatuses})
		if err != nil {
			return nil, err
		}

		if res.StatusCode() != http.StatusOK || res.JSON200 == nil {
			return nil, RefusalWithWords(res.StatusCode(), res.Body, categorySupplies)
		}

		for _, row := range *res.JSON200 {
			if item, ok := listedDelivery(row); ok {
				out = append(out, item)
			}
		}

		if len(*res.JSON200) < a.deliveriesPage {
			return out, nil
		}
	}
}

// listedDelivery reads a row of the list. A virtual delivery, and one with no number to read it by, is none.
func listedDelivery(row supplies.ModelsSupply) (listed, bool) {
	if box, isNumber := row.BoxTypeID.(float64); isNumber && box == 0 {
		return listed{}, false
	}

	item := listed{id: adapterkit.Value(row.SupplyID)}
	item.number = strconv.Itoa(item.id)

	if item.id == 0 {
		item.id, item.isPreorder = row.PreorderID, true
		item.number = preorderPrefix + strconv.Itoa(item.id)
	}

	if item.id == 0 {
		return listed{}, false
	}

	status := int(row.StatusID)

	named, known := deliveryStatuses[status]
	if !known {
		// A state the adapter does not know is shown by its number and counts nothing; the engine writes a note of it.
		named.words, named.stage = strconv.Itoa(status), marketplace.StageUnknown
	}

	item.delivery = marketplace.Delivery{
		Number: item.number, Cabinet: strconv.Itoa(item.id), State: named.words, Stage: named.stage,
		Day: dayOfDelivery(adapterkit.Value(row.SupplyDate)), Updated: adapterkit.Value(row.UpdatedDate),
	}

	return item, true
}

// dayOfDelivery is the day Wildberries wrote for the planned day, as it wrote it (its own offset, not converted): «2026-11-20T00:00:00+03:00»
// is 2026-11-20. The files write the dates as plain strings (SOW W§8, point 15), so a plain day is taken as it is, and a text that is
// neither is no day.
func dayOfDelivery(text string) string {
	if at, err := time.Parse(time.RFC3339, text); err == nil {
		return at.Format(dayLayout)
	}

	if _, err := time.Parse(dayLayout, text); err == nil {
		return text
	}

	return ""
}

// readDelivery reads the details and the goods of a delivery into d. It says whether the delivery was there to be read: one Wildberries
// no longer knows (404, SOW W§1.2) is not, and counts nothing.
func (a *Adapter) readDelivery(ctx context.Context, client *supplies.ClientWithResponses, item listed, d *marketplace.Delivery, byBarcode map[string]marketplace.Product) (bool, error) {
	res, err := client.GetV1SuppliesIdWithResponse(ctx, item.id, &supplies.GetV1SuppliesIdParams{IsPreorderID: &item.isPreorder})
	if err != nil {
		return false, err
	}

	switch {
	case res.StatusCode() == http.StatusNotFound:
		return false, nil
	case res.StatusCode() != http.StatusOK || res.JSON200 == nil:
		return false, RefusalWithWords(res.StatusCode(), res.Body, categorySupplies)
	}

	d.Warehouse, d.WarehouseName = strconv.Itoa(res.JSON200.WarehouseID), res.JSON200.WarehouseName

	units, found, err := a.readGoods(ctx, client, item, byBarcode)
	d.Units = units

	return found, err
}

// readGoods reads the goods of a delivery by pages of a.goodsPage until a short one, and adds up the rows of one barcode (a barcode
// may come once for each box; the files do not say, SOW W§1.3). The units of a row are `quantity`, planned, and `quantity` less
// `readyForSaleQuantity`, not yet in sale — the cautious reading of when a unit enters «Доступно», which the files do not say (SOW
// W§8, point 1) —, never below nothing. It says whether the goods were there to be read (a 404 is not).
func (a *Adapter) readGoods(ctx context.Context, client *supplies.ClientWithResponses, item listed, byBarcode map[string]marketplace.Product) ([]marketplace.DeliveryUnits, bool, error) {
	var (
		units []marketplace.DeliveryUnits
		index = map[string]int{}
	)

	for offset := 0; ; offset += a.goodsPage {
		res, err := client.GetV1SuppliesIdGoodsWithResponse(ctx, item.id, &supplies.GetV1SuppliesIdGoodsParams{Limit: &a.goodsPage, Offset: &offset, IsPreorderID: &item.isPreorder})
		if err != nil {
			return nil, false, err
		}

		switch {
		case res.StatusCode() == http.StatusNotFound:
			return nil, false, nil
		case res.StatusCode() != http.StatusOK || res.JSON200 == nil:
			return nil, false, RefusalWithWords(res.StatusCode(), res.Body, categorySupplies)
		}

		for _, row := range *res.JSON200 {
			if row.Quantity < 0 {
				return nil, false, errGoodsBelowNothing
			}

			at, seen := index[row.Barcode]
			if !seen {
				at = len(units)
				index[row.Barcode] = at
				units = append(units, unitsOfBarcode(row.Barcode, byBarcode))
			}

			units[at].Planned += int64(row.Quantity)
			units[at].Remaining += int64(max(0, row.Quantity-adapterkit.Value(row.ReadyForSaleQuantity)))
		}

		if len(*res.JSON200) < a.goodsPage {
			return units, true, nil
		}
	}
}

// unitsOfBarcode is the units of a barcode with the product of the catalogue it belongs to: the product's number, its card's, its size
// and its seller's article. A barcode no product of the account has is kept with its barcode only.
func unitsOfBarcode(barcode string, byBarcode map[string]marketplace.Product) marketplace.DeliveryUnits {
	p, found := byBarcode[barcode]
	if !found {
		return marketplace.DeliveryUnits{Barcode: barcode}
	}

	return marketplace.DeliveryUnits{Product: p.Number, Card: p.Card, Size: p.Size, Barcode: barcode, Article: p.Article}
}

// productsByBarcode lists the catalogue's products by each barcode of their sizes («skus», 02-items.yaml). Whether a barcode may belong
// to two products is not documented; the first one keeps it.
func productsByBarcode(products []marketplace.Product) map[string]marketplace.Product {
	out := make(map[string]marketplace.Product, len(products))

	for _, p := range products {
		for _, barcode := range p.Barcodes {
			if _, taken := out[barcode]; !taken {
				out[barcode] = p
			}
		}
	}

	return out
}
