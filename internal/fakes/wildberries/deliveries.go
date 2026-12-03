package wildberries

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The deliveries of the seller to Wildberries' own warehouses (07-orders-fbw.yaml, host supplies-api.wildberries.ru, the category
// «Поставки»; Wildberries' «поставка» FBW, not the assembly supply of supplies.go): three methods that only read — the list
// (postV1Supplies, a POST because its filter travels in the body: x-readonly-method is true), one delivery (getV1SuppliesId) and its
// goods (getV1SuppliesIdGoods). They have one budget of their own (budget.go). A token that is only a test token has no host for them:
// the files name no sandbox for supplies.
//
// What the files say and the fake keeps: the limit of the list is 1 to 1000 (1000 unless named), of the goods 1 to 1000 (100 unless
// named); no answer has a total, so a reader pages until a page is short; the list gives no warehouse and no quantity; an order
// (status 1) has no supply number and is read by its own with isPreorderID=true, and once it has become a supply that answers 400;
// a virtual delivery (box type 0) has the order number 0; the pallet flag comes only with box type 2; the numbers are int32; a 400 of
// the goods is plain text. What the files do not say, and a test chooses in the fake's words: how the list is sorted (newest first),
// whether the days of a filter are inclusive (they are), how several date filters combine (all must hold), and at which step an
// accepted unit is ready for sale (at once: accepting a unit raises acceptedQuantity and readyForSaleQuantity together).

const (
	// maxDeliveryList and maxDeliveryGoods are the most rows a page of the list and of the goods holds.
	maxDeliveryList  = 1000
	maxDeliveryGoods = 1000
	// defaultDeliveryGoods is the size of a page of the goods when none is named.
	defaultDeliveryGoods = 100
	// firstSupplyID and firstPreorderID are the numbers the fake gives its first delivery; a test never meets a smaller one.
	firstSupplyID   = 90000000
	firstPreorderID = 70000000
)

// The statuses of a delivery (the file's six) and the box types it names.
const (
	deliveryNotPlanned = 1
	deliveryPlanned    = 2
	deliveryAccepting  = 4
	deliveryAccepted   = 5
	deliveryAtTheGates = 6
	boxVirtual         = 0
	boxPallet          = 2
)

var (
	deliveryStatuses = []int{1, 2, 3, 4, 5, 6}
	deliveryBoxTypes = []int{0, 1, 2, 5, 6}
	dateKinds        = []string{"factDate", "createDate", "supplyDate", "updatedDate"}
)

// deliveryGoodsRow is one barcode of a delivery with its units: the numbers of the goods' row, as models.GoodInSupply gives them.
type deliveryGoodsRow struct {
	barcode    string
	vendorCode string
	nmID       int
	techSize   string
	quantity   int
	accepted   int
	ready      int
	unloading  int
}

// delivery is a delivery of the seller. supplyID is 0 for an order that has no supply yet (status 1); preorderID is 0 for a virtual
// delivery. The times are kept whole; the dates are the texts Wildberries writes (nil is null).
type delivery struct {
	supplyID      int
	preorderID    int
	status        int
	boxType       int
	created       time.Time
	updated       time.Time
	supplyDate    *string
	factDate      *string
	warehouseID   int
	warehouseName string
	goods         []*deliveryGoodsRow
}

// deliveriesState is the deliveries of one key.
type deliveriesState struct {
	list         []*delivery
	nextSupply   int
	nextPreorder int
}

// find gives the delivery of a number: a supply's, or an order's when preorder says so.
func (d *deliveriesState) find(id int, preorder bool) *delivery {
	i := slices.IndexFunc(d.list, func(x *delivery) bool {
		if preorder {
			return x.preorderID == id
		}

		return x.supplyID == id
	})

	if i < 0 {
		return nil
	}

	return d.list[i]
}

// add gives a delivery its numbers and puts it into the list. A supply number is given when the delivery is not an order; an order
// number when it is not virtual.
func (d *deliveriesState) add(x *delivery) {
	if x.boxType != boxVirtual {
		d.nextPreorder = max(d.nextPreorder, firstPreorderID-1) + 1
		x.preorderID = d.nextPreorder
	}

	d.list = append(d.list, x)

	if x.status != deliveryNotPlanned {
		d.numberSupply(x)
	}
}

// numberSupply gives an order the number of the supply it has become.
func (d *deliveriesState) numberSupply(x *delivery) {
	if x.supplyID == 0 {
		d.nextSupply = max(d.nextSupply, firstSupplyID-1) + 1
		x.supplyID = d.nextSupply
	}
}

// moveTo sets the status of a delivery. An order that is planned becomes a supply; a shipping day is written the first time the goods
// leave (status 4, 5 or 6).
func (d *deliveriesState) moveTo(x *delivery, status int, now time.Time) {
	x.status = status

	if status != deliveryNotPlanned {
		d.numberSupply(x)
	}

	if status >= deliveryAccepting && x.factDate == nil {
		x.factDate = textOf(now.In(moscow).Format(time.RFC3339))
	}
}

// touch sets the mark of the delivery's last change to now; a change within the second of the last still gives another mark.
func (x *delivery) touch(now time.Time) {
	at := now.In(moscow).Truncate(time.Second)
	if !at.After(x.updated) {
		at = x.updated.Add(time.Second)
	}

	x.updated = at
}

// quantity, acceptedQuantity and readyForSaleQuantity are the delivery's totals over its goods.
func (x *delivery) total(of func(*deliveryGoodsRow) int) int {
	var sum int

	for _, g := range x.goods {
		sum += of(g)
	}

	return sum
}

// plannedDay is the text of a day as Wildberries writes a planned day: midnight Moscow time.
func plannedDay(text string) *string {
	if text == "" {
		return nil
	}

	return textOf(text + "T00:00:00+03:00")
}

// refuse answers a refusal of the list or of one delivery in the shape of models.ErrorModel.
func (c *call) refuse(status int, detail string) {
	c.json(status, map[string]any{
		"detail": detail, "origin": "fake-wildberries", "requestId": "fake-" + strconv.Itoa(status), "status": status,
		"title": http.StatusText(status),
	})
}

// paging reads limit and offset of a request: the limit's largest value and its default, the offset 0 unless named. It says why not
// when one is no number or out of its range.
func (c *call) paging(most, byDefault int) (limit, offset int, why string) {
	query := c.r.URL.Query()
	limit, offset = byDefault, 0

	if text := query.Get("limit"); text != "" {
		n, err := strconv.Atoi(text)
		if err != nil || n < 1 || n > most {
			return 0, 0, fmt.Sprintf("limit is a number from 1 to %d", most)
		}

		limit = n
	}

	if text := query.Get("offset"); text != "" {
		n, err := strconv.Atoi(text)
		if err != nil || n < 0 {
			return 0, 0, "offset is a number from 0"
		}

		offset = n
	}

	return limit, offset, ""
}

// dateFilter is one entry of the filter by dates of the list.
type dateFilter struct {
	From *string `json:"from"`
	Till *string `json:"till"`
	Type *string `json:"type"`
}

// matches says whether the delivery's date of the filter's kind lies in the filter's days, both ends included. A delivery with no such
// date is in no range.
func (f dateFilter) matches(x *delivery) bool {
	var text *string

	switch *f.Type {
	case "createDate":
		text = textOf(x.created.In(moscow).Format(time.RFC3339))
	case "updatedDate":
		text = textOf(x.updated.In(moscow).Format(time.RFC3339))
	case "supplyDate":
		text = x.supplyDate
	case "factDate":
		text = x.factDate
	}

	if text == nil {
		return false
	}

	on := (*text)[:len(dayLayout)]

	return (f.From == nil || on >= *f.From) && (f.Till == nil || on <= *f.Till)
}

// readDeliveryFilter reads the body of the list; it says why not when the body is no filter of the file's.
func readDeliveryFilter(raw []byte) (statuses []int, dates []dateFilter, why string) {
	var body struct {
		StatusIDs []int        `json:"statusIDs"`
		Dates     []dateFilter `json:"dates"`
	}

	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, nil, "the body is not a JSON object"
	}

	for i, status := range body.StatusIDs {
		if !slices.Contains(deliveryStatuses, status) {
			return nil, nil, fmt.Sprintf("Выберите значение параметра 'StatusIDs[%d]' из списка: '1 2 3 4 5 6'", i)
		}
	}

	for _, f := range body.Dates {
		if f.Type == nil || !slices.Contains(dateKinds, *f.Type) {
			return nil, nil, "the type of a date is one of " + strings.Join(dateKinds, ", ")
		}

		for _, text := range []*string{f.From, f.Till} {
			if text == nil {
				continue
			}

			if _, err := time.Parse(dayLayout, *text); err != nil {
				return nil, nil, "ISO Date: 2006-01-02"
			}
		}
	}

	return body.StatusIDs, body.Dates, ""
}

// supplyShape is the shape of a delivery in the list (models.Supply).
func (x *delivery) listed() map[string]any {
	out := map[string]any{
		"preorderID": x.preorderID, "phone": "+7 903 *** 98 62", "createDate": x.created.In(moscow).Format(time.RFC3339),
		"supplyDate": x.supplyDate, "factDate": x.factDate, "updatedDate": x.updated.In(moscow).Format(time.RFC3339),
		"statusID": x.status, "boxTypeID": x.boxType,
	}

	if x.supplyID != 0 {
		out["supplyID"] = x.supplyID
	} else {
		out["supplyID"] = nil
	}

	if x.boxType == boxPallet {
		out["isBoxOnPallet"] = false
	}

	return out
}

// POST /api/v1/supplies: the deliveries that are in one of the statuses and in every range of dates asked for, newest first, a page of
// them. The body is required.
func (c *call) deliveryList() {
	limit, offset, why := c.paging(maxDeliveryList, maxDeliveryList)
	if why != "" {
		c.refuse(http.StatusBadRequest, why)

		return
	}

	raw, err := io.ReadAll(c.r.Body)
	if err != nil || len(strings.TrimSpace(string(raw))) == 0 {
		c.refuse(http.StatusBadRequest, "the body of the request is required")

		return
	}

	statuses, dates, why := readDeliveryFilter(raw)
	if why != "" {
		c.refuse(http.StatusBadRequest, why)

		return
	}

	out := []map[string]any{}

	for _, x := range slices.Backward(c.st.deliveries.list) {
		if (len(statuses) > 0 && !slices.Contains(statuses, x.status)) || slices.ContainsFunc(dates, func(f dateFilter) bool { return !f.matches(x) }) {
			continue
		}

		out = append(out, x.listed())
	}

	c.json(http.StatusOK, out[min(offset, len(out)):min(offset+limit, len(out))])
}

// deliveryOf reads the number in the address and finds the delivery of it, by its supply number or, with isPreorderID=true, by its
// order's. It answers the refusal itself and says whether to go on. text is whether the refusal is plain text, as the goods' is.
func (c *call) deliveryOf(text bool) (*delivery, bool) {
	refuse := c.refuse
	if text {
		refuse = c.textRefusal
	}

	id, err := strconv.ParseInt(c.r.PathValue("id"), 10, 64)

	switch {
	case err != nil:
		refuse(http.StatusBadRequest, "неверный формат id (должен быть int32)")

		return nil, false
	case id > math.MaxInt32 || id < 1:
		refuse(http.StatusBadRequest, "id выходит за рамки int32")

		return nil, false
	}

	preorder := c.r.URL.Query().Get("isPreorderID") == "true"
	found := c.st.deliveries.find(int(id), preorder)

	switch {
	case found == nil:
		refuse(http.StatusNotFound, fmt.Sprintf("поставка %d не найдена", id))

		return nil, false
	case preorder && found.supplyID != 0:
		refuse(http.StatusBadRequest, fmt.Sprintf("по заказу %d найдена поставка %d. Используйте поиск по ID поставки", id, found.supplyID))

		return nil, false
	}

	return found, true
}

// GET /api/v1/supplies/{ID}: one delivery, with its warehouse and its totals (models.SupplyDetails).
func (c *call) deliveryDetails() {
	x, ok := c.deliveryOf(false)
	if !ok {
		return
	}

	out := map[string]any{
		"statusID": x.status, "boxTypeID": x.boxType, "phone": "+7 903 *** 98 62", "createDate": x.created.In(moscow).Format(time.RFC3339),
		"supplyDate": x.supplyDate, "factDate": x.factDate, "updatedDate": x.updated.In(moscow).Format(time.RFC3339),
		"warehouseID": x.warehouseID, "warehouseName": x.warehouseName,
		"actualWarehouseID": nil, "actualWarehouseName": "", "transitWarehouseID": nil, "transitWarehouseName": "",
		"quantity":         x.total(func(g *deliveryGoodsRow) int { return g.quantity }),
		"acceptedQuantity": x.total(func(g *deliveryGoodsRow) int { return g.accepted }), "readyForSaleQuantity": x.total(func(g *deliveryGoodsRow) int { return g.ready }),
		"unloadingQuantity": x.total(func(g *deliveryGoodsRow) int { return g.unloading }), "depersonalizedQuantity": nil, "rejectReason": nil,
	}

	if x.boxType == boxVirtual {
		out["virtualTypeID"] = 0
	}

	if x.boxType == boxPallet {
		out["isBoxOnPallet"] = false
	}

	if x.status == deliveryAccepted {
		out["discrepancies"] = 0
	}

	c.json(http.StatusOK, out)
}

// GET /api/v1/supplies/{ID}/goods: a page of the delivery's goods (models.GoodInSupply); a refusal is plain text.
func (c *call) deliveryGoods() {
	x, ok := c.deliveryOf(true)
	if !ok {
		return
	}

	limit, offset, why := c.paging(maxDeliveryGoods, defaultDeliveryGoods)
	if why != "" {
		c.textRefusal(http.StatusBadRequest, why)

		return
	}

	out := []map[string]any{}

	for _, g := range x.goods[min(offset, len(x.goods)):min(offset+limit, len(x.goods))] {
		out = append(out, map[string]any{
			"barcode": g.barcode, "vendorCode": g.vendorCode, "nmID": g.nmID, "techSize": g.techSize, "quantity": g.quantity,
			"acceptedQuantity": g.accepted, "readyForSaleQuantity": g.ready, "unloadingQuantity": g.unloading, "needKiz": false,
		})
	}

	c.json(http.StatusOK, out)
}

// textOf is the address of a text, for a field that is null when absent.
func textOf(text string) *string { return &text }
