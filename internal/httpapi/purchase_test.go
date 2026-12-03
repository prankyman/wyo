package httpapi_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/httpapi/gen"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/apikit"
)

// purchaseOf writes an account with two seller's warehouses, a shirt with 4 units at «Дом» and 60 units ordered from it on
// 10.11.2026 (2 a day over the 30 days to 16.11.2026), and a cap with 2 units and no order.
func purchaseOf(t *testing.T, o owner) int64 {
	t.Helper()

	ctx := t.Context()
	at := apikit.Noon()

	var id int64

	err := o.f.Store.Do(ctx, func(q *store.Queries) error {
		a, err := q.InsertAccount(ctx, store.Account{
			Marketplace: "memory", Name: "Склад в памяти", State: "working", SecretName: "purchase.key", KeyLast4: "…abcd",
			DeadlineHours: 48, CreatedAt: at,
		})
		if err != nil {
			return err
		}

		id = a.ID
		four, two := int64(4), int64(2)

		if err := q.ReplaceWarehouses(ctx, id, []store.Warehouse{{Number: "10", Name: "Дом"}, {Number: "20", Name: "Север"}}, at); err != nil {
			return err
		}

		if _, err := q.PutProducts(ctx, id, []store.Product{
			{Number: "a", Article: "SHIRT", Name: "Рубашка", Barcodes: []string{"4601"}},
			{Number: "b", Article: "CAP", Name: "Кепка", Barcodes: []string{"4700"}},
		}, at); err != nil {
			return err
		}

		if err := q.ReplacePlaceStock(ctx, id, false, "10", []store.StockRow{{Product: "a", Available: &four}, {Product: "b", Available: &two}}, at); err != nil {
			return err
		}

		ordered := time.Date(2026, 11, 10, 12, 0, 0, 0, at.Location())
		_, _, err = q.InsertOrder(ctx, store.Order{
			AccountID: id, Number: "o1", Scheme: "fbs", State: "received", WarehouseNumber: "10", CreatedAt: ordered, UpdatedAt: ordered,
			Lines: []store.OrderLine{{ProductID: "a", Article: "SHIRT", Barcodes: []string{"4601"}, Quantity: 60}},
		})

		return err
	})
	if err != nil {
		t.Fatalf("write: %v", err)
	}

	return id
}

// TestThePurchaseListCountsEachProductAndCountsItsStates: «Закупка» answers each product counted by wyo with the count of each
// state; without a state every state but «Не закупаю» is listed, without a page every row (the purchase list file).
func TestThePurchaseListCountsEachProductAndCountsItsStates(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	purchaseOf(t, o)

	all := o.call(t, http.MethodGet, "/api/v1/purchase", "")
	list := decodeAs[gen.PurchaseList](t, all.Body)

	// 60 units over 30 days: 2 a day; 4 units last 2 days, fewer than the delivery of 14: red «Пора заказать»; 2 × 51 − 4 = 98.
	// Both products, «Пора заказать» first: without a state every state but «Не закупаю» is listed.
	if all.Status != http.StatusOK || len(list.Products) != 2 || list.Total != 2 || list.PageSize != 2 || list.Accounts != 1 ||
		list.Counts != (gen.PurchaseCounts{Due: 1, NoSales: 1}) || list.Period.From.String() != "2026-10-18" ||
		list.Period.To.String() != "2026-11-16" || list.ReadAt == nil {
		t.Fatalf("the list: %d %s", all.Status, all.Body)
	}

	shirt := list.Products[0]
	if shirt.Id != "b:4601" || shirt.State != gen.PurchaseStateDue || !shirt.Urgent || shirt.Sales.Units != 60 || shirt.Sales.Counted != 30 ||
		*shirt.Lasts != 2 || shirt.Buy != 98 || shirt.Have != 4 || shirt.OrderBy.String() != "2026-11-17" || shirt.Earliest.Name != "Дом" {
		t.Fatalf("the shirt: %+v", shirt)
	}

	none := o.call(t, http.MethodGet, "/api/v1/purchase?state=noSales&page=1", "")
	page := decodeAs[gen.PurchaseList](t, none.Body)

	if none.Status != http.StatusOK || len(page.Products) != 1 || page.Products[0].Article != "CAP" || page.PageSize != 50 ||
		page.Products[0].Sales.Why == nil || *page.Products[0].Sales.Why != gen.PurchaseSalesWhyNoSales {
		t.Fatalf("the cap without sales: %d %s", none.Status, none.Body)
	}

	if bad := o.call(t, http.MethodGet, "/api/v1/purchase?state=later", ""); bad.Status != http.StatusBadRequest {
		t.Fatalf("an unknown state: %d %s", bad.Status, bad.Body)
	}

	card := o.call(t, http.MethodGet, "/api/v1/overview/purchase", "")
	got := decodeAs[gen.PurchaseOverview](t, card.Body)
	if card.Status != http.StatusOK || got.Nearest == nil || *got.Nearest != *shirt.OrderBy || got.Due != 1 || got.Urgent != 1 ||
		got.Soon != 0 || got.Sum != 0 || got.WithoutPrice != 1 || got.Late != 0 {
		t.Fatalf("the card of «Обзор»: %d %s", card.Status, card.Body)
	}

	bell := o.call(t, http.MethodGet, "/api/v1/notices", "")
	if !strings.Contains(bell.Body, `"code":"purchase.due","id":"purchase.due","params":{"count":1},"source":"purchase","tone":"stop"`) {
		t.Fatalf("the bell: %s", bell.Body)
	}
}

// TestTheOwnersNumbersOfAProductAreSavedAndCountedAtOnce: the settings, «На моём складе» and the entries ordered from a supplier are
// saved through the API and the product is answered counted with them; a value out of its limits is refused by its field.
func TestTheOwnersNumbersOfAProductAreSavedAndCountedAtOnce(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	purchaseOf(t, o)

	const shirt = "/api/v1/purchase/products/b:4601"

	saved := o.call(t, http.MethodPut, shirt+"/settings", `{"leadDays":21,"pack":12,"supplier":" Текстиль "}`)
	d := decodeAs[gen.PurchaseDetails](t, saved.Body)

	// 2 × (21 + 30 + 7) − 4 = 112, 120 by the pack of 12.
	if saved.Status != http.StatusOK || d.Settings.LeadDays != (gen.PurchaseSettingValue{Value: 21, Own: true}) ||
		d.Settings.CoverDays != (gen.PurchaseSettingValue{Value: 30}) || d.Settings.Supplier != "Текстиль" || d.Product.Buy != 120 ||
		d.Product.LeadDays != 21 || !d.HasKeys || len(d.Places) != 1 || d.Period.Days != 30 {
		t.Fatalf("the settings: %d %s", saved.Status, saved.Body)
	}

	if bad := o.call(t, http.MethodPut, shirt+"/settings", `{"leadDays":400}`); bad.Status != http.StatusUnprocessableEntity ||
		!strings.Contains(bad.Body, `"path":"leadDays"`) {
		t.Fatalf("out of range: %d %s", bad.Status, bad.Body)
	}

	mine := decodeAs[gen.PurchaseDetails](t, o.call(t, http.MethodPut, shirt+"/my-stock", `{"units":10}`).Body)
	if mine.Mine == nil || mine.Mine.Units != 10 || mine.Mine.SetOn.String() != "2026-11-17" || mine.Product.Have != 14 {
		t.Fatalf("«На моём складе»: %+v", mine)
	}

	if gone := decodeAs[gen.PurchaseDetails](t, o.call(t, http.MethodPut, shirt+"/my-stock", `{}`).Body); gone.Mine != nil {
		t.Fatalf("removed: %+v", gone.Mine)
	}

	added := o.call(t, http.MethodPost, shirt+"/orders", `{"units":120,"expectedOn":"2026-12-01","note":"счёт 15"}`)
	entry := decodeAs[gen.PurchaseDetails](t, added.Body)

	if added.Status != http.StatusCreated || len(entry.Orders) != 1 || entry.Orders[0].State != gen.Open ||
		entry.Product.Ordered != 120 {
		t.Fatalf("«Заказал»: %d %s", added.Status, added.Body)
	}

	arrived := fmt.Sprintf("/api/v1/purchase/orders/%d/arrived", entry.Orders[0].Id)
	if r := o.call(t, http.MethodPost, arrived, `{"addToMine":true}`); r.Status != http.StatusNoContent {
		t.Fatalf("«Пришло»: %d %s", r.Status, r.Body)
	}

	after := decodeAs[gen.PurchaseDetails](t, o.call(t, http.MethodGet, shirt, "").Body)
	if after.Product.Ordered != 0 || after.Mine == nil || after.Mine.Units != 120 || after.Orders[0].State != gen.Arrived ||
		after.Orders[0].ClosedAt == nil {
		t.Fatalf("after «Пришло»: %+v", after)
	}

	if again := o.call(t, http.MethodPost, arrived, `{"addToMine":true}`); again.Status != http.StatusNotFound {
		t.Fatalf("an entry already arrived: %d %s", again.Status, again.Body)
	}

	entryPath := fmt.Sprintf("/api/v1/purchase/orders/%d", entry.Orders[0].Id)
	if r := o.call(t, http.MethodDelete, entryPath, ""); r.Status != http.StatusNoContent {
		t.Fatalf("«Удалить»: %d %s", r.Status, r.Body)
	}

	if r := o.call(t, http.MethodDelete, entryPath, ""); r.Status != http.StatusNotFound {
		t.Fatalf("deleted twice: %d %s", r.Status, r.Body)
	}

	if r := o.call(t, http.MethodGet, "/api/v1/purchase/products/b:0000", ""); r.Status != http.StatusNotFound {
		t.Fatalf("an unknown product: %d %s", r.Status, r.Body)
	}
}

// TestTheWholeListIsMarkedOrderedAtOnceAndAFileOfValuesIsLoaded: «Отметить всё как заказанное» adds an entry to each product given,
// and none when one of them is not found; the file of purchase values is answered as the cost-price file is.
func TestTheWholeListIsMarkedOrderedAtOnceAndAFileOfValuesIsLoaded(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	purchaseOf(t, o)

	refused := o.call(t, http.MethodPost, "/api/v1/purchase/orders",
		`{"entries":[{"productId":"b:4601","units":98,"expectedOn":"2026-12-01"},{"productId":"b:0000","units":1,"expectedOn":"2026-12-01"}]}`)
	if refused.Status != http.StatusNotFound {
		t.Fatalf("a product not found: %d %s", refused.Status, refused.Body)
	}

	if d := decodeAs[gen.PurchaseDetails](t, o.call(t, http.MethodGet, "/api/v1/purchase/products/b:4601", "").Body); len(d.Orders) != 0 {
		t.Fatalf("nothing is added when one is refused: %+v", d.Orders)
	}

	all := o.call(t, http.MethodPost, "/api/v1/purchase/orders",
		`{"entries":[{"productId":"b:4601","units":98,"expectedOn":"2026-12-01"},{"productId":"b:4700","units":5,"expectedOn":"2026-12-02","note":"кепки"}]}`)
	if all.Status != http.StatusCreated || compact(t, all.Body) != compact(t, `{"added":2}`) {
		t.Fatalf("«Отметить всё как заказанное»: %d %s", all.Status, all.Body)
	}

	file := o.call(t, http.MethodPost, "/api/v1/purchase/file",
		`{"rows":[{"line":2,"barcodes":["4700"],"leadDays":"5","myStock":"3"},{"line":3,"barcodes":["9"],"pack":"3"},{"line":4,"article":"shirt","safetyDays":"много"}]}`)
	want := `{"changed":1,"refused":[{"barcode":"9","code":"costPrice.row.notFound","line":3},` +
		`{"article":"shirt","code":"purchase.row.notNumber","line":4}],"saved":1}`

	if file.Status != http.StatusOK || compact(t, file.Body) != compact(t, want) {
		t.Fatalf("the file: %d %s\nwant %s", file.Status, file.Body, want)
	}

	hat := decodeAs[gen.PurchaseDetails](t, o.call(t, http.MethodGet, "/api/v1/purchase/products/b:4700", "").Body)
	if hat.Settings.LeadDays != (gen.PurchaseSettingValue{Value: 5, Own: true}) || hat.Mine == nil || hat.Mine.Units != 3 ||
		hat.Mine.Source != gen.MyStockSourceFile || hat.Product.Ordered != 5 {
		t.Fatalf("the cap after the file: %+v", hat)
	}
}

// TestARealWarehouseIsJoinedCountedOnceRenamedAndUnjoined: the owner joins seller's warehouses into one real warehouse; a place in
// another one, a place no account lists and fewer than two places are refused; the stock answers name it; «Разъединить» deletes it.
func TestARealWarehouseIsJoinedCountedOnceRenamedAndUnjoined(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	id := purchaseOf(t, o)
	body := func(name string, places ...string) string {
		var list []string
		for _, p := range places {
			list = append(list, fmt.Sprintf(`{"accountId":%d,"warehouse":%q}`, id, p))
		}

		return fmt.Sprintf(`{"name":%q,"places":[%s]}`, name, strings.Join(list, ","))
	}

	added := o.call(t, http.MethodPost, "/api/v1/stock/real-warehouses", body("Склад на Лесной", "10", "20"))
	rw := decodeAs[gen.RealWarehouse](t, added.Body)

	if added.Status != http.StatusCreated || rw.Name != "Склад на Лесной" || len(rw.Places) != 2 {
		t.Fatalf("joined: %d %s", added.Status, added.Body)
	}

	for _, tc := range []struct {
		body   string
		status int
	}{
		{body: body("Ещё один", "10", "20"), status: http.StatusConflict},
		{body: body("Один", "10"), status: http.StatusUnprocessableEntity},
		{body: body("Чужой", "10", "99"), status: http.StatusUnprocessableEntity},
		{body: body(" ", "10", "20"), status: http.StatusUnprocessableEntity},
	} {
		if r := o.call(t, http.MethodPost, "/api/v1/stock/real-warehouses", tc.body); r.Status != tc.status {
			t.Fatalf("%s: %d %s, want %d", tc.body, r.Status, r.Body, tc.status)
		}
	}

	// «Закупка» counts the joined warehouse as one place, and the product's panel names each of its places that holds a number of
	// the product: the shirt is counted only at «Дом» (warehouse 10).
	shirt := decodeAs[gen.PurchaseDetails](t, o.call(t, http.MethodGet, "/api/v1/purchase/products/b:4601", "").Body)

	joined := 0

	for _, pl := range shirt.Places {
		if pl.RealId != nil && *pl.RealId == rw.Id {
			joined++
		}
	}

	if joined != 1 || len(shirt.RealPlaces) != 1 || shirt.RealPlaces[0].WarehouseName != "Дом" {
		t.Fatalf("the product's places with the joined warehouse: %+v, %+v", shirt.Places, shirt.RealPlaces)
	}

	products := o.call(t, http.MethodGet, "/api/v1/stock/products", "")
	if !strings.Contains(products.Body, fmt.Sprintf(`"reals":[{"available":4,"different":false,"id":%d,"name":"Склад на Лесной"}]`, rw.Id)) ||
		!strings.Contains(products.Body, `"realName":"Склад на Лесной"`) {
		t.Fatalf("the stock names the real warehouse: %s", products.Body)
	}

	path := fmt.Sprintf("/api/v1/stock/real-warehouses/%d", rw.Id)
	if r := o.call(t, http.MethodPut, path, body("Лесная, 5", "10", "20")); r.Status != http.StatusOK || !strings.Contains(r.Body, "Лесная, 5") {
		t.Fatalf("renamed: %d %s", r.Status, r.Body)
	}

	if list := o.call(t, http.MethodGet, "/api/v1/stock/real-warehouses", ""); !strings.Contains(list.Body, "Лесная, 5") {
		t.Fatalf("the list: %s", list.Body)
	}

	if r := o.call(t, http.MethodDelete, path, ""); r.Status != http.StatusNoContent {
		t.Fatalf("unjoined: %d %s", r.Status, r.Body)
	}

	if r := o.call(t, http.MethodDelete, path, ""); r.Status != http.StatusNotFound {
		t.Fatalf("unjoined twice: %d %s", r.Status, r.Body)
	}
}

// TestThePurchaseRefusesWhatItCannotTakeAndListsAProductNotBought: a page that is no page, an unknown product, too many entries
// or rows, and an entry of no unit are refused; a product marked «Не закупаю» is listed under that state, saying who marked it.
func TestThePurchaseRefusesWhatItCannotTakeAndListsAProductNotBought(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	purchaseOf(t, o)

	many := func(row string) string {
		return strings.TrimSuffix(strings.Repeat(row+",", 10_001), ",")
	}

	for _, tc := range []struct {
		method, path, body string
		status             int
	}{
		{http.MethodGet, "/api/v1/purchase?page=0", "", http.StatusBadRequest},
		{http.MethodPut, "/api/v1/purchase/products/b:9999/settings", `{"leadDays":3}`, http.StatusNotFound},
		{http.MethodPut, "/api/v1/purchase/products/b:9999/my-stock", `{"units":3}`, http.StatusNotFound},
		{http.MethodPost, "/api/v1/purchase/orders", `{"entries":[` + many(`{"productId":"b:4601","units":1,"expectedOn":"2026-12-19"}`) + `]}`, http.StatusBadRequest},
		{http.MethodPost, "/api/v1/purchase/orders", `{"entries":[{"productId":"b:4601","units":0,"expectedOn":"2026-12-19"}]}`, http.StatusUnprocessableEntity},
		{http.MethodPost, "/api/v1/purchase/file", `{"rows":[` + many(`{"line":2,"barcodes":["4601"],"leadDays":"3"}`) + `]}`, http.StatusBadRequest},
	} {
		if r := o.call(t, tc.method, tc.path, tc.body); r.Status != tc.status {
			t.Errorf("%s %s: %d %s, want %d", tc.method, tc.path, r.Status, r.Body[:min(len(r.Body), 200)], tc.status)
		}
	}

	if r := o.call(t, http.MethodPut, "/api/v1/purchase/products/b:4700/settings", `{"notBought":true}`); r.Status != http.StatusOK {
		t.Fatalf("not bought: %d %s", r.Status, r.Body)
	}

	list := decodeAs[gen.PurchaseList](t, o.call(t, http.MethodGet, "/api/v1/purchase?state=notBought", "").Body)
	if len(list.Products) != 1 || list.Products[0].NotBoughtBy == nil || *list.Products[0].NotBoughtBy != gen.Owner {
		t.Fatalf("the products not bought: %+v", list.Products)
	}
}

// TestThePurchaseAnswersTheGoodsOnTheirWayAndEachDelivery: «В пути» counts the units of a delivery on its way not yet accepted, a
// delivery not sent yet is answered as planned, one 30 days past its day as long on its way; the product's panel lists each
// delivery, and the card of «Обзор» counts the deliveries long on their way.
func TestThePurchaseAnswersTheGoodsOnTheirWayAndEachDelivery(t *testing.T) {
	t.Parallel()

	o := signedIn(t)
	id := purchaseOf(t, o)
	ctx := t.Context()

	err := o.f.Store.Do(ctx, func(q *store.Queries) error {
		_, err := q.ReplaceDeliveries(ctx, id, []store.Delivery{
			{
				Number: "77", Cabinet: "WB-77", State: "Идёт приёмка", Stage: store.StageOnTheWay, Warehouse: "507", WarehouseName: "Коледино",
				Day: "2026-11-20", Units: []store.DeliveryUnits{{Product: "a", Barcode: "4601", Planned: 10, Remaining: 6}},
			},
			{Number: "78", State: "Запланировано", Stage: store.StagePlanned, Day: "2026-11-25", Units: []store.DeliveryUnits{{Product: "a", Planned: 5, Remaining: 5}}},
			{Number: "60", State: "Отгрузка разрешена", Stage: store.StageOnTheWay, Day: "2026-10-01", Units: []store.DeliveryUnits{{Product: "a", Planned: 3, Remaining: 3}}},
		}, apikit.Noon())

		return err
	})
	if err != nil {
		t.Fatalf("write the deliveries: %v", err)
	}

	list := decodeAs[gen.PurchaseList](t, o.call(t, http.MethodGet, "/api/v1/purchase", "").Body)
	shirt := list.Products[0]

	if shirt.Id != "b:4601" || shirt.OnTheWay != 6 || shirt.Planned != 5 || shirt.Long != 1 || shirt.Total != 10 || len(shirt.Hidden) != 0 {
		t.Fatalf("the shirt: on the way %d, planned %d, long %d, total %d, hidden %+v; want 6, 5, 1, 10 and none",
			shirt.OnTheWay, shirt.Planned, shirt.Long, shirt.Total, shirt.Hidden)
	}

	details := decodeAs[gen.PurchaseDetails](t, o.call(t, http.MethodGet, "/api/v1/purchase/products/b:4601", "").Body)

	var got []string
	for _, d := range details.Deliveries {
		got = append(got, fmt.Sprintf("%s %s %s %d/%d %s", d.Number, d.State, d.Warehouse, d.Units, d.Planned, d.Counts))
	}

	want := "60 Отгрузка разрешена  3/3 long|78 Запланировано  5/5 planned|WB-77 Идёт приёмка Коледино 6/10 on_the_way"
	if strings.Join(got, "|") != want {
		t.Fatalf("the deliveries:\n%s\nwant\n%s", strings.Join(got, "|"), want)
	}

	overview := decodeAs[gen.PurchaseOverview](t, o.call(t, http.MethodGet, "/api/v1/overview/purchase", "").Body)
	if overview.Long != 1 {
		t.Fatalf("the overview %+v, want one delivery long on its way", overview)
	}
}
