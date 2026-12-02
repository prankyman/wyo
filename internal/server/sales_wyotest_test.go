//go:build wyotest

package server_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
	"github.com/prankyman/wyo/internal/testkit/apikit"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// seedWildberriesSales sells the size of seedWildberriesStock at the fake Wildberries behind control, puts the sale into the
// weekly report with a fine without a product (Plan 11) and returns it, so that the day's readings of the sales find a sale and
// a return and its reading of the money documents a report.
func seedWildberriesSales(t *testing.T, control *fakekit.Control) {
	t.Helper()

	var sold struct {
		SaleID string `json:"sale_id"`
		Srid   string `json:"srid"`
	}

	controlDo(t, control, "/__control/sales", map[string]any{
		"article": "SHIRT", "barcode": "4600001", "tech_size": "M", "total_price": 150000, "price_with_disc": 120000,
		"finished_price": 110000, "for_pay": 100000,
	}, &sold)
	controlDo(t, control, "/__control/finance/settle", map[string]any{"srid": sold.Srid}, nil)
	controlDo(t, control, "/__control/sales/"+sold.SaleID+"/return", map[string]any{}, nil)
}

// seedOzonSales delivers a posting of the product of seedOzonStock with its money at the fake Ozon behind control, books its
// accruals of the day (Plan 11), and the buyer returns it.
func seedOzonSales(t *testing.T, control *fakekit.Control) {
	t.Helper()

	product := map[string]any{"sku": 2001, "offer_id": "SHIRT", "name": "Рубашка", "quantity": 1}

	controlDo(t, control, "/__control/postings", map[string]any{
		"posting_number": "9001-0001-1", "order_number": "9001-0001", "warehouse_id": 1001, "status": "delivered",
		"in_process_at": synckit.Noon().Add(-48 * time.Hour), "shipment_date": synckit.Noon().Add(-24 * time.Hour),
		"products": []map[string]any{product},
		"finance": []map[string]any{{
			"sku": 2001, "price": json.Number("1000.00"), "commission": json.Number("200.00"), "payout": json.Number("800.00"), "currency": "RUB",
		}},
	}, nil)
	controlDo(t, control, "/__control/accruals/settle", map[string]any{"posting_number": "9001-0001-1"}, nil)
	controlDo(t, control, "/__control/returns", map[string]any{
		"posting_number": "9001-0001-1", "type": "ClientReturn",
		"product": map[string]any{"sku": 2001, "offer_id": "SHIRT", "name": "Рубашка", "quantity": 1, "price": json.Number("1000.00")},
	}, nil)
}

// seedYandexSales makes an order of the shop of FBS at the fake Яндекс Маркет behind control, delivers it with its prices and a
// fee, puts its services into the report «Отчет по стоимости услуг» (Plan 11), and the buyer returns it and is refunded; each
// step notifies the wyo server's address, which no one listens to here.
func seedYandexSales(t *testing.T, control *fakekit.Control) {
	t.Helper()

	var order struct {
		OrderID int64 `json:"order_id"`
	}

	controlDo(t, control, "/__control/orders", map[string]any{
		"campaign_id": 5001, "items": []map[string]any{{"offer_id": "SHIRT", "count": 1, "required_instance_types": []string{"CIS"}}},
	}, &order)
	controlDo(t, control, "/__control/sales/deliver", map[string]any{
		"order_id": order.OrderID,
		"prices":   []map[string]any{{"offer_id": "SHIRT", "buyer": "1500.00", "cashback": "0", "marketplace": "0"}},
		"fees":     []map[string]any{{"type": "FEE", "actual": "150.00"}},
	}, nil)
	controlDo(t, control, "/__control/money/settle", map[string]any{"order_id": order.OrderID}, nil)

	var made struct {
		ReturnID int64 `json:"return_id"`
	}

	controlDo(t, control, "/__control/returns/make", map[string]any{"order_id": order.OrderID, "type": "RETURN", "amount": "1500.00"}, &made)
	controlDo(t, control, "/__control/returns/status", map[string]any{"return_id": made.ReturnID, "refund_status": "REFUNDED"}, nil)
}

// salesWrites are the methods of the three marketplaces that change a price or a discount, or decide, make or cancel a return
// (the description files in api/ hold each of them; the architecture test TestNoWritingMethodOfSalesOrReturnsIsGeneratedInThisRepository
// proves none of them is generated): each as its method and path, a part in braces standing for any one part.
var salesWrites = []string{
	"POST /api/v2/upload/task/club-discount",
	"PATCH /api/marketplace/v3/fbs/settings/autoreturns",
	"POST /api/marketplace/v3/fbs/settings/autoreturns/items",
	"PATCH /api/marketplace/v3/fbs/settings/autoreturns/items",
	"POST /v1/product/import/prices",
	"POST /v1/product/update/discount",
	"POST /v1/product/stairway-discount/by-quantity/set",
	"POST /v1/actions/discounts-task/approve",
	"POST /v1/actions/discounts-task/decline",
	"POST /v1/return/pass/create",
	"POST /v1/return/pass/update",
	"POST /v1/return/pass/delete",
	"POST /v1/returns/rfbs/action/set",
	"POST /v1/returns/settings/utilization/update",
	"POST /v1/return/giveout/barcode-reset",
	"POST /v1/seller-actions/create/discount",
	"POST /v1/seller-actions/create/discount-with-condition",
	"POST /v1/seller-actions/create/multi-level-discount",
	"POST /v1/seller-actions/update/discount",
	"POST /v1/seller-actions/update/discount-with-condition",
	"POST /v1/seller-actions/update/multi-level-discount",
	"POST /v2/campaigns/{campaignId}/orders/{orderId}/returns/{returnId}/decision",
	"POST /v2/campaigns/{campaignId}/orders/{orderId}/returns/{returnId}/decision/submit",
	"POST /v1/campaigns/{campaignId}/returns/create",
	"POST /v1/campaigns/{campaignId}/returns/cancel",
	"POST /v2/campaigns/{campaignId}/offer-prices/updates",
	"POST /v2/businesses/{businessId}/offer-prices/updates",
	"POST /v2/businesses/{businessId}/price-quarantine/confirm",
	"POST /v2/campaigns/{campaignId}/price-quarantine/confirm",
}

// writesSalesOrReturns says whether a call of a marketplace's API is one of salesWrites. The path may begin with the host, as in
// the call log of an in-process fake.
func writesSalesOrReturns(method, path string) bool {
	if first, rest, found := strings.Cut(strings.TrimPrefix(path, "/"), "/"); found && strings.Contains(first, ".") {
		path = "/" + rest
	}

	parts := strings.Split(path, "/")

	return slices.ContainsFunc(salesWrites, func(write string) bool {
		verb, template, _ := strings.Cut(write, " ")
		pattern := strings.Split(template, "/")

		if verb != method || len(pattern) != len(parts) {
			return false
		}

		for i, p := range pattern {
			if p != parts[i] && (!strings.HasPrefix(p, "{") || parts[i] == "") {
				return false
			}
		}

		return true
	})
}

// TestTheWritingMethodsOfSalesAndReturnsAreToldFromTheReadingOnes proves the eye of TestNoSaleOrReturnIsWrittenToAnyMarketplace:
// every writing method of prices, discounts and returns is recognised, and the methods the wyo server reads sales with are not.
func TestTheWritingMethodsOfSalesAndReturnsAreToldFromTheReadingOnes(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		method string
		path   string
		writes bool
	}{
		{name: "Wildberries sets a club discount", method: http.MethodPost, path: "/discounts-prices-api.wildberries.ru/api/v2/upload/task/club-discount", writes: true},
		{name: "Wildberries changes the automatic returns", method: http.MethodPatch, path: "/api/marketplace/v3/fbs/settings/autoreturns", writes: true},
		{name: "Wildberries adds an automatic return", method: http.MethodPost, path: "/api/marketplace/v3/fbs/settings/autoreturns/items", writes: true},
		{name: "Wildberries reads the sales", method: http.MethodGet, path: "/statistics-api.wildberries.ru/api/v1/supplier/sales"},
		{name: "Wildberries reads the automatic returns", method: http.MethodGet, path: "/api/marketplace/v3/fbs/settings/autoreturns"},
		{name: "Ozon sets prices", method: http.MethodPost, path: "/api-seller.ozon.ru/v1/product/import/prices", writes: true},
		{name: "Ozon approves a discount", method: http.MethodPost, path: "/v1/actions/discounts-task/approve", writes: true},
		{name: "Ozon makes a return pass", method: http.MethodPost, path: "/v1/return/pass/create", writes: true},
		{name: "Ozon decides an rFBS return", method: http.MethodPost, path: "/v1/returns/rfbs/action/set", writes: true},
		{name: "Ozon makes a discount", method: http.MethodPost, path: "/v1/seller-actions/create/discount", writes: true},
		{name: "Ozon reads the postings of a period", method: http.MethodPost, path: "/v4/posting/fbs/list"},
		{name: "Ozon reads the returns", method: http.MethodPost, path: "/api-seller.ozon.ru/v1/returns/list"},
		{name: "Яндекс Маркет decides a return", method: http.MethodPost, path: "/v2/campaigns/5001/orders/77/returns/9/decision", writes: true},
		{name: "Яндекс Маркет submits a return's decision", method: http.MethodPost, path: "/v2/campaigns/5001/orders/77/returns/9/decision/submit", writes: true},
		{name: "Яндекс Маркет makes a return", method: http.MethodPost, path: "/v1/campaigns/5001/returns/create", writes: true},
		{name: "Яндекс Маркет cancels a return", method: http.MethodPost, path: "/v1/campaigns/5001/returns/cancel", writes: true},
		{name: "Яндекс Маркет sets a shop's prices", method: http.MethodPost, path: "/v2/campaigns/5001/offer-prices/updates", writes: true},
		{name: "Яндекс Маркет sets the business's prices", method: http.MethodPost, path: "/api.partner.market.yandex.ru/v2/businesses/7001/offer-prices/updates", writes: true},
		{name: "Яндекс Маркет confirms the business's prices", method: http.MethodPost, path: "/v2/businesses/7001/price-quarantine/confirm", writes: true},
		{name: "Яндекс Маркет confirms a shop's prices", method: http.MethodPost, path: "/v2/campaigns/5001/price-quarantine/confirm", writes: true},
		{name: "Яндекс Маркет reads the orders' statistics", method: http.MethodPost, path: "/v2/campaigns/5001/stats/orders"},
		{name: "Яндекс Маркет reads the returns", method: http.MethodGet, path: "/v2/campaigns/5001/returns"},
		{name: "Яндекс Маркет reads one return", method: http.MethodGet, path: "/v2/campaigns/5001/orders/77/returns/9"},
		{name: "Яндекс Маркет reads a return's decision page", method: http.MethodGet, path: "/v2/campaigns/5001/orders/77/returns/9/decision"},
		{name: "a path with an empty part", method: http.MethodPost, path: "/v2/campaigns//orders/77/returns/9/decision"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := writesSalesOrReturns(tc.method, tc.path); got != tc.writes {
				t.Fatalf("%s %s: written %v, want %v", tc.method, tc.path, got, tc.writes)
			}
		})
	}
}

// salesReadings are the ends of the paths the readings of the sales and the returns call at each marketplace.
var salesReadings = map[string][]string{
	"wildberries": {"/api/v1/supplier/sales"},
	"ozon":        {"/v4/posting/fbs/list", "/v1/returns/list"},
	"yandex":      {"/v2/campaigns/5001/stats/orders", "/v2/campaigns/5001/returns"},
}

// Rule R3, alone (Plan 10, section J): nothing is written to any marketplace's prices, discounts or returns. A made-up day of
// readings with an account at each of the three fakes, each holding a sale and a return, leaves no call of a writing method of
// them in any fake's call log and no such row in the journal; the day's readings of the sales did reach the fakes and kept what
// they read, so the look is made on calls that exist.
func TestNoSaleOrReturnIsWrittenToAnyMarketplace(t *testing.T) {
	t.Parallel()

	day := runAMadeUpDay(t, dayCase{wildberries: 1, ozon: 1, yandex: 1})

	for code, controls := range day.controls {
		for i, control := range controls {
			calls, err := control.Calls(t.Context())
			if err != nil {
				t.Fatalf("Calls of the %s fake: %v", code, err)
			}

			reads := 0

			for _, c := range calls {
				if writesSalesOrReturns(c.Method, c.Path) {
					t.Errorf("the wyo server called a writing method of the %s fake: %s %s", code, c.Method, c.Path)
				}

				if slices.ContainsFunc(salesReadings[code], func(end string) bool { return strings.HasSuffix(c.Path, end) }) {
					reads++
				}
			}

			kept, err := day.app.Store.Read().CountSalesOfAccount(t.Context(), day.accounts[code][i])
			if err != nil || reads == 0 || kept < 2 {
				t.Errorf("the %s account: %d readings of the sales, %d records kept (%v); want its sale and its return read", code, reads, kept, err)
			}
		}
	}

	for _, row := range day.rows {
		if writesSalesOrReturns(row.Method, row.Path) {
			t.Errorf("the journal holds a writing method of prices or returns: %s %s", row.Method, row.Path)
		}
	}

	if len(day.controls) != 3 {
		t.Fatalf("the day ran with %s; want an account at each of the three fakes", fmt.Sprint(day.accounts))
	}
}

// walkTheSalesAPI makes every call the wyo interface's page «Прибыль» and the card of «Обзор» make of the wyo server's own API:
// the period's totals, its products (all of them, and found by a word), its records, the cost prices, one price typed, a file's
// row loaded, the card and «Обновить». It fails unless an answer is refused or the period lists fewer than want records.
func walkTheSalesAPI(t *testing.T, call func(method, path, body string) apikit.Response, want int) {
	t.Helper()

	var records struct {
		Total int `json:"total"`
	}

	listed := call(http.MethodGet, "/api/v1/sales", "")
	if err := json.Unmarshal([]byte(listed.Body), &records); err != nil || listed.Status != http.StatusOK || records.Total < want {
		t.Fatalf("the records of the sales: %d %s, %v; want at least %d", listed.Status, listed.Body, err, want)
	}

	for _, c := range []struct{ method, path, body string }{
		{http.MethodGet, "/api/v1/profit", ""},
		{http.MethodGet, "/api/v1/profit/products?filter=all", ""},
		{http.MethodGet, "/api/v1/profit/products?q=SHIRT", ""},
		{http.MethodGet, "/api/v1/sales?kind=return", ""},
		{http.MethodGet, "/api/v1/cost-prices", ""},
		{http.MethodPut, "/api/v1/cost-prices", `{"product":"b:4600001","price":30000,"from":"2026-11-01"}`},
		{http.MethodPost, "/api/v1/cost-prices/import", `{"rows":[{"line":2,"barcodes":["4600001"],"article":"SHIRT","price":"310","from":""}]}`},
		{http.MethodGet, "/api/v1/overview/sales", ""},
	} {
		if got := call(c.method, c.path, c.body); got.Status != http.StatusOK {
			t.Fatalf("%s %s: %d %s", c.method, c.path, got.Status, got.Body)
		}
	}

	if got := call(http.MethodPost, "/api/v1/sales/refresh", ""); got.Status != http.StatusAccepted && got.Status != http.StatusTooManyRequests {
		t.Fatalf("«Обновить» of the sales: %d %s", got.Status, got.Body)
	}
}
