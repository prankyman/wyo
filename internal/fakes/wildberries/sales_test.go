package wildberries_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/fakes/wildberries"
)

// saleRow is a row of GET /api/v1/supplier/sales as the test reads it: the amounts as the text Wildberries wrote, so that a
// test sees «1284.01» and «1145» as they are and not as floating-point numbers.
type saleRow struct {
	Date            string      `json:"date"`
	LastChangeDate  string      `json:"lastChangeDate"`
	WarehouseType   string      `json:"warehouseType"`
	SupplierArticle string      `json:"supplierArticle"`
	NmID            int         `json:"nmId"`
	Barcode         string      `json:"barcode"`
	TechSize        string      `json:"techSize"`
	TotalPrice      json.Number `json:"totalPrice"`
	ForPay          json.Number `json:"forPay"`
	FinishedPrice   json.Number `json:"finishedPrice"`
	PriceWithDisc   json.Number `json:"priceWithDisc"`
	SaleID          string      `json:"saleID"`
	GNumber         string      `json:"gNumber"`
	Srid            string      `json:"srid"`
}

func (r *rig) sales(query string) []saleRow {
	r.t.Helper()

	var rows []saleRow

	r.rawJSON(http.MethodGet, "/api/v1/supplier/sales?"+query, "", http.StatusOK, &rows)

	return rows
}

// sell makes the fake sell one unit and gives the row's sale number and its srid.
func (r *rig) sell(spec map[string]any) (string, string) {
	r.t.Helper()

	var out struct {
		SaleID string `json:"sale_id"`
		Srid   string `json:"srid"`
	}

	r.control(http.MethodPost, "/__control/sales", spec, &out)

	return out.SaleID, out.Srid
}

// oneRequestAMinute moves the clock past the one request a minute of the sales list and of the finance reports after every call.
func (r *rig) oneRequestAMinute() *rig {
	*r.pace = time.Minute

	return r
}

func TestASoldUnitIsARowOfTheSalesListWithTheAmountsAsWildberriesWritesThem(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	id, srid := r.sell(map[string]any{
		"article": "ART-7", "nm_id": 555, "barcode": "4600000000017", "tech_size": "42", "total_price": 188700,
		"price_with_disc": 154700, "finished_price": 114500, "for_pay": 128401,
	})

	if !strings.HasPrefix(id, "S") || len(id) > 15 || srid == "" {
		t.Fatalf("sale number %q, srid %q: «S**********» of at most 15 characters, and an srid", id, srid)
	}

	rows := r.sales("dateFrom=2026-01-01")
	same(t, "one row", len(rows), 1)

	row := rows[0]
	same(t, "the sale", [3]string{row.SaleID, row.Srid, row.WarehouseType}, [3]string{id, srid, "Склад продавца"})
	same(t, "the product", [4]any{row.SupplierArticle, row.NmID, row.Barcode, row.TechSize}, [4]any{"ART-7", 555, "4600000000017", "42"})
	// An amount is written as a roubles number without trailing zeros, as the example of the file writes it («1284.01»,
	// «1145»), not as a floating-point number.
	same(t, "the amounts", [4]string{row.TotalPrice.String(), row.PriceWithDisc.String(), row.FinishedPrice.String(), row.ForPay.String()},
		[4]string{"1887", "1547", "1145", "1284.01"})
	same(t, "the moments", [2]string{row.Date, row.LastChangeDate}, [2]string{"2026-10-01T12:00:00", "2026-10-01T12:00:00"})
}

func TestAnAmountWithOneDecimalPlaceIsWrittenWithoutATrailingZero(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	r.sell(map[string]any{"for_pay": 128410})

	same(t, "forPay", r.sales("dateFrom=2026-01-01")[0].ForPay.String(), "1284.1")
}

func TestTheSalesListIsReadByPagesAndEndsWithAnEmptyArray(t *testing.T) {
	t.Parallel()

	r := newRigWith(t, func(o *wildberries.Options) { o.SalesPage = 2 })
	r.oneRequestAMinute()

	var ids []string

	for i := range 5 {
		id, _ := r.sell(map[string]any{"last_change_date": time.Date(2026, 9, 30, 10, i, 0, 0, time.FixedZone("MSK", 3*3600))})
		ids = append(ids, id)
	}

	first := r.sales("dateFrom=2026-01-01")
	same(t, "the first page: the two oldest changes", [2]string{first[0].SaleID, first[1].SaleID}, [2]string{ids[0], ids[1]})

	second := r.sales("dateFrom=" + url.QueryEscape(first[1].LastChangeDate))
	same(t, "the second page", [2]string{second[0].SaleID, second[1].SaleID}, [2]string{ids[2], ids[3]})

	third := r.sales("dateFrom=" + url.QueryEscape(second[1].LastChangeDate))
	same(t, "the last page", len(third), 1)
	same(t, "the last sale", third[0].SaleID, ids[4])

	end := r.sales("dateFrom=" + url.QueryEscape(third[0].LastChangeDate))
	same(t, "after the last: an empty array", len(end), 0)
}

func TestASaleWhoseAmountsAreNotFilledYetShowsZeroAndIsFilledLaterWithANewChangeDate(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	id, _ := r.sell(map[string]any{"for_pay": 0, "price_with_disc": 0, "finished_price": 0})

	row := r.sales("dateFrom=2026-01-01")[0]
	same(t, "the amounts are 0", [3]string{row.ForPay.String(), row.PriceWithDisc.String(), row.FinishedPrice.String()}, [3]string{"0", "0", "0"})

	r.clock.Advance(time.Hour)
	r.control(http.MethodPost, "/__control/sales/"+id+"/amounts", map[string]any{"for_pay": 128401, "price_with_disc": 154700}, nil)

	// The row is read again from the mark of the first reading: the same sale, changed, with its amounts.
	rows := r.sales("dateFrom=" + url.QueryEscape(row.LastChangeDate))
	same(t, "one changed row", len(rows), 1)
	same(t, "the same sale", rows[0].SaleID, id)
	same(t, "its amounts", [3]string{rows[0].ForPay.String(), rows[0].PriceWithDisc.String(), rows[0].FinishedPrice.String()},
		[3]string{"1284.01", "1547", "0"})
	same(t, "its new change date", rows[0].LastChangeDate, "2026-10-01T13:00:00")
}

func TestAReturnIsARowOfItsOwnWithTheSaleSOrderAndItsAmountsOfEitherSign(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	sold, srid := r.sell(map[string]any{"article": "ART-7", "for_pay": 128401, "finished_price": 114500})
	r.clock.Advance(time.Hour)

	var back struct {
		SaleID string `json:"sale_id"`
	}

	r.control(http.MethodPost, "/__control/sales/"+sold+"/return", nil, &back)

	if !strings.HasPrefix(back.SaleID, "R") || len(back.SaleID) > 15 || back.SaleID == sold {
		t.Fatalf("the return's number %q: «R**********»", back.SaleID)
	}

	rows := r.sales("dateFrom=2026-01-01")
	same(t, "the sale and its return", len(rows), 2)
	same(t, "the sale is kept", rows[0].SaleID, sold)
	same(t, "the return", [3]string{rows[1].SaleID, rows[1].Srid, rows[1].SupplierArticle}, [3]string{back.SaleID, srid, "ART-7"})
	same(t, "a return's amounts are positive unless a test asks otherwise", [2]string{rows[1].ForPay.String(), rows[1].FinishedPrice.String()},
		[2]string{"1284.01", "1145"})
	same(t, "the return's own moment", rows[1].LastChangeDate, "2026-10-01T13:00:00")

	r.clock.Advance(time.Minute) // the sales list is asked once a minute

	// Whether Wildberries writes a return's amounts below nothing is not documented, so a test can ask for either.
	other, _ := r.sell(map[string]any{"for_pay": 50000, "price_with_disc": 60000})
	r.control(http.MethodPost, "/__control/sales/"+other+"/return", map[string]any{"negative": true}, &back)

	for _, row := range r.sales("dateFrom=2026-01-01") {
		if row.SaleID == back.SaleID {
			same(t, "the return with negative amounts", [2]string{row.ForPay.String(), row.PriceWithDisc.String()}, [2]string{"-500", "-600"})

			return
		}
	}

	t.Fatalf("the return %s is not in the list", back.SaleID)
}

func TestAUnitOfAnOrderOfTheFakeIsSoldByItsSrid(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	r.newOrder(map[string]any{})

	rows := r.feed("dateFrom=2026-01-01")
	id, srid := r.sell(map[string]any{"srid": rows[0].Srid})

	same(t, "the sale of that order", srid, rows[0].Srid)
	same(t, "the list", r.sales("dateFrom=2026-01-01")[0].SaleID, id)
}

func TestFlagOneAsksForTheSalesOfOneDay(t *testing.T) {
	t.Parallel()

	r := newRig(t).oneRequestAMinute()
	r.sell(map[string]any{})
	r.clock.Advance(24 * time.Hour)
	r.sell(map[string]any{})

	same(t, "the second day", len(r.sales("dateFrom=2026-10-02T23:59:59&flag=1")), 1)
	same(t, "the first day", len(r.sales("dateFrom=2026-10-01&flag=1")), 1)
	same(t, "a day with no sales", len(r.sales("dateFrom=2026-10-05&flag=1")), 0)
}

func TestTheSalesListIsCountedInABudgetOfItsOwnOfOneRequestAMinute(t *testing.T) {
	t.Parallel()

	r := newRig(t)

	// The orders feed has a burst of ten; the sales list has one, refilled in a minute.
	for range 3 {
		r.feed("dateFrom=2026-01-01")
	}

	r.sales("dateFrom=2026-01-01")

	status, header, _ := r.raw(http.MethodGet, "/api/v1/supplier/sales?dateFrom=2026-01-01", "")
	if status != http.StatusTooManyRequests || header.Get("X-Ratelimit-Retry") != "60" {
		t.Fatalf("a second request at once: %d, X-Ratelimit-Retry %q; want 429 and 60 seconds", status, header.Get("X-Ratelimit-Retry"))
	}

	r.clock.Advance(time.Minute)
	r.sales("dateFrom=2026-01-01")

	// What the sales list used does not touch the orders feed's burst.
	r.feed("dateFrom=2026-01-01")
}

func TestABadSalesRequestIsRefusedAndAKeyWithoutStatisticsIsDenied(t *testing.T) {
	t.Parallel()

	r := newRig(t).oneRequestAMinute()

	for name, query := range map[string]string{"no date": "", "a date nobody can read": "dateFrom=yesterday"} {
		status, _, body := r.raw(http.MethodGet, "/api/v1/supplier/sales?"+query, "")
		if status != http.StatusBadRequest || !strings.Contains(body, "errors") {
			t.Errorf("%s: %d %s", name, status, body)
		}
	}

	r.control(http.MethodPost, "/__control/setup", map[string]any{"denied": []string{"statistics"}}, nil)

	status, _, body := r.raw(http.MethodGet, "/api/v1/supplier/sales?dateFrom=2026-01-01", "")
	if status != http.StatusForbidden || !strings.Contains(body, "scope is not allowed") {
		t.Fatalf("a key without «Статистика»: %d %s", status, body)
	}
}

func TestABadSalesControlCallIsRefused(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		method string
		path   string
		body   any
	}{
		{name: "a sale with an unknown field", method: http.MethodPost, path: "/__control/sales", body: map[string]any{"colour": "red"}},
		{name: "a sale with an amount below nothing", method: http.MethodPost, path: "/__control/sales", body: map[string]any{"for_pay": -1}},
		{name: "a return of a sale that is not there", method: http.MethodPost, path: "/__control/sales/S999/return"},
		{name: "amounts of a sale that is not there", method: http.MethodPost, path: "/__control/sales/S999/amounts", body: map[string]any{"for_pay": 1}},
		{name: "amounts with an unknown field", method: http.MethodPost, path: "/__control/sales/S999/amounts", body: map[string]any{"colour": "red"}},
		{name: "a return with an unknown field", method: http.MethodPost, path: "/__control/sales/S999/return", body: map[string]any{"colour": "red"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newRig(t)
			r.sell(map[string]any{})

			if err := r.ctl.Do(r.ctx(), tc.method, tc.path, tc.body, nil); err == nil {
				t.Fatal("the control call was accepted")
			}
		})
	}
}

func TestASaleIsReturnedOnceAndAReturnIsNotReturned(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	sold, _ := r.sell(map[string]any{})

	var back struct {
		SaleID string `json:"sale_id"`
	}

	r.control(http.MethodPost, "/__control/sales/"+sold+"/return", nil, &back)

	for name, id := range map[string]string{"the same sale again": sold, "the return itself": back.SaleID} {
		if err := r.ctl.Do(r.ctx(), http.MethodPost, "/__control/sales/"+id+"/return", nil, nil); err == nil {
			t.Errorf("%s was returned", name)
		}
	}

	// The amounts of any row, a return's too, may be filled later.
	if err := r.ctl.Do(r.ctx(), http.MethodPost, "/__control/sales/"+back.SaleID+"/amounts", map[string]any{"for_pay": 1}, nil); err != nil {
		t.Errorf("the amounts of a return are filled like a sale's: %v", err)
	}
}
