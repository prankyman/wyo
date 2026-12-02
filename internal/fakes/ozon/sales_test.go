package ozon_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace/ozon/ozonapi"
)

// The two methods of Plan 10 the fake answers: the current list of FBS postings and the list of returns.
const (
	pathFBSList = "/v4/posting/fbs/list"
	pathReturns = "/v1/returns/list"
)

// hoursAgo is the moment the given number of hours before the clock's now, as Ozon's files write it.
func (r *rig) hoursAgo(hours int) string {
	return at(r.clock.Now().Add(-time.Duration(hours) * time.Hour))
}

// money is the finance of one product of a posting, as the control calls take it; the amounts are decimal texts.
func money(sku int, price, payout string) map[string]any {
	return map[string]any{
		"sku": sku, "price": price, "old_price": "1500.00", "customer_price": "900.50", "commission": "150.25", "commission_percent": 15,
		"payout": payout,
	}
}

// sold makes an FBS posting of one product that was processed hoursAgo hours ago and, when delivered is a number of hours,
// became delivered that many hours ago with the finance given.
func (r *rig) sold(number string, processedHoursAgo int, delivered int, finance ...map[string]any) {
	r.t.Helper()

	r.newPosting(number, 24, map[string]any{"in_process_at": r.hoursAgo(processedHoursAgo)})

	if delivered < 0 {
		return
	}

	status := map[string]any{"posting_number": number, "status": "delivered", "changed_at": r.hoursAgo(delivered)}
	if len(finance) > 0 {
		status["finance"] = finance
	}

	r.control("postings/status", status, nil)
}

// fbsListed is what the current list of FBS postings answers, the money kept as the text Ozon wrote.
type fbsListed struct {
	Postings []struct {
		PostingNumber string `json:"posting_number"`
		Status        string `json:"status"`
		Products      []struct {
			SKU      int64 `json:"sku"`
			Quantity int   `json:"quantity"`
		} `json:"products"`
		FinancialData *struct {
			Products []map[string]json.RawMessage `json:"products"`
		} `json:"financial_data"`
	} `json:"postings"`
	Cursor  string `json:"cursor"`
	HasNext bool   `json:"has_next"`
}

func (l fbsListed) numbers() []string {
	out := make([]string, len(l.Postings))
	for i, p := range l.Postings {
		out[i] = p.PostingNumber
	}

	return out
}

// fbsList asks the current list of FBS postings for a period of the creation, a limit of 100 and what rest adds.
func (r *rig) fbsList(sinceHoursAgo int, filter, rest map[string]any) fbsListed {
	r.t.Helper()

	f := map[string]any{"since": r.hoursAgo(sinceHoursAgo), "to": at(r.clock.Now())}
	for k, v := range filter {
		f[k] = v
	}

	body := map[string]any{"filter": f, "limit": 100}
	for k, v := range rest {
		body[k] = v
	}

	var out fbsListed

	r.answer(pathFBSList, body, &out)

	return out
}

func TestTheFBSListHoldsThePostingsProcessedInsideThePeriodChangedInsideTheOtherPeriodAndInTheStatusesAskedFor(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.sold("100-1", 240, 2)  // processed 10 days ago, delivered 2 hours ago
	r.sold("200-1", 72, 30)  // processed 3 days ago, delivered 30 hours ago
	r.sold("300-1", 24, -1)  // processed a day ago, still waits to be packed
	r.sold("400-1", 800, 20) // processed more than 30 days ago, delivered 20 hours ago

	const wide = 1000 // hours: the period holds every posting of the test

	sameStrings(t, "every posting", r.fbsList(wide, nil, nil).numbers(), []string{"100-1", "200-1", "300-1", "400-1"})
	sameStrings(t, "the last 5 days", r.fbsList(5*24, nil, nil).numbers(), []string{"200-1", "300-1"})
	sameStrings(t, "delivered only", r.fbsList(wide, map[string]any{"statuses": []string{"delivered"}}, nil).numbers(), []string{"100-1", "200-1", "400-1"})
	sameStrings(t, "two statuses", r.fbsList(wide, map[string]any{"statuses": []string{"delivered", "awaiting_packaging"}}, nil).numbers(),
		[]string{"100-1", "200-1", "300-1", "400-1"})

	changed := func(from, to string) map[string]any {
		period := map[string]any{}
		if from != "" {
			period["from"] = from
		}

		if to != "" {
			period["to"] = to
		}

		return map[string]any{"last_changed_status_date": period}
	}

	sameStrings(t, "changed in the last 3 hours", r.fbsList(wide, changed(r.hoursAgo(3), ""), nil).numbers(), []string{"100-1"})
	sameStrings(t, "changed between 48 and 26 hours ago", r.fbsList(wide, changed(r.hoursAgo(48), r.hoursAgo(26)), nil).numbers(), []string{"200-1"})
	sameStrings(t, "changed up to 22 hours ago", r.fbsList(wide, changed("", r.hoursAgo(22)), nil).numbers(), []string{"200-1", "300-1"})
	sameStrings(t, "both filters at once", r.fbsList(wide, map[string]any{
		"statuses": []string{"delivered"}, "last_changed_status_date": map[string]any{"from": r.hoursAgo(25)},
	}, nil).numbers(), []string{"100-1", "400-1"})

	// A posting that was not changed since it was made has the moment it was processed as the moment of its last change.
	sameStrings(t, "the waiting posting's change", r.fbsList(wide, changed(r.hoursAgo(25), r.hoursAgo(23)), nil).numbers(), []string{"300-1"})
}

func TestTheFBSListIsPagedByTheCursorInTheOrderThePostingsCameAndKeepsItsFiltersOnTheNextPage(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	for _, n := range []string{"101-1", "102-1", "103-1", "104-1", "105-1"} {
		r.sold(n, 10, 5)
	}

	r.sold("106-1", 10, -1)

	filter := map[string]any{"statuses": []string{"delivered"}}
	first := r.fbsList(48, filter, map[string]any{"limit": 2})
	sameStrings(t, "the first page", first.numbers(), []string{"101-1", "102-1"})
	same(t, "has_next of the first page", first.HasNext, true)

	second := r.fbsList(48, filter, map[string]any{"limit": 2, "cursor": first.Cursor})
	sameStrings(t, "the second page", second.numbers(), []string{"103-1", "104-1"})

	last := r.fbsList(48, filter, map[string]any{"limit": 2, "cursor": second.Cursor})
	sameStrings(t, "the last page", last.numbers(), []string{"105-1"})
	same(t, "has_next of the last page", last.HasNext, false)
	same(t, "the cursor of the last page", last.Cursor, "")
}

func TestTheFBSListGivesTheFinancialDataOnlyWhenAskedAndEachAmountAsOzonWritesIt(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.sold("100-1", 10, 5, money(5001, "1000.10", "850.5"))
	r.sold("200-1", 10, 5, map[string]any{"sku": 5001, "price": "700.00"})

	without := r.call(pathFBSList, map[string]any{"filter": map[string]any{"since": r.hoursAgo(48), "to": at(r.clock.Now())}, "limit": 100})
	if strings.Contains(without.body, "financial_data") {
		t.Fatalf("a request that did not ask for the financial data got it: %s", without.body)
	}

	asked := r.call(pathFBSList, map[string]any{
		"filter": map[string]any{"since": r.hoursAgo(48), "to": at(r.clock.Now())}, "limit": 100, "with": map[string]any{"financial_data": true},
	})

	// The amounts are numbers written as given, never rounded; the customer's price is a text with its currency.
	for _, want := range []string{
		`"product_id":5001`, `"quantity":1`, `"price":1000.10`, `"old_price":1500.00`, `"payout":850.5`,
		`"customer_price":{"amount":"900.50","currency":"RUB"}`, `"commission":{"amount":150.25,"currency":"RUB","percent":15}`,
	} {
		if !strings.Contains(asked.body, want) {
			t.Errorf("the financial data lacks %s: %s", want, asked.body)
		}
	}

	// The second posting gave a price only: the other amounts are not in its answer.
	var list fbsListed

	decode(t, asked.body, &list)

	second := list.Postings[1].FinancialData.Products[0]
	if _, has := second["payout"]; has || second["price"] == nil || second["commission"] != nil || second["customer_price"] != nil {
		t.Fatalf("a posting whose control call gave a price only has %v", second)
	}
}

func TestTheFinancialDataOfAPostingWithNoneGivenHoldsEachProductWithItsQuantityOnly(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.newPosting("100-1", 24, map[string]any{"products": []map[string]any{line(5001, "ART-1", "One", 2), line(5002, "ART-2", "Two", 1)}})

	var list fbsListed

	r.answer(pathFBSList, map[string]any{
		"filter": map[string]any{"since": r.hoursAgo(48), "to": at(r.clock.Now())}, "limit": 100, "with": map[string]any{"financial_data": true},
	}, &list)

	products := list.Postings[0].FinancialData.Products
	if len(products) != 2 || string(products[0]["quantity"]) != "2" || string(products[1]["product_id"]) != "5002" || len(products[1]) != 2 {
		t.Fatalf("the financial data is %v", products)
	}
}

func TestTheOtherPostingMethodsGiveTheFinancialDataInTheirOwnShapesWhenAsked(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.sold("100-1", 10, 5, money(5001, "1000.10", "850.5"))

	t.Run("the unfulfilled list uses the shape of the list", func(t *testing.T) {
		t.Parallel()

		got := r.forTest(t).call(pathUnfulfilled, map[string]any{
			"filter": map[string]any{
				"cutoff_from": r.hoursAgo(48), "cutoff_to": at(r.clock.Now().Add(100 * time.Hour)), "statuses": []string{"delivered"},
			},
			"with": map[string]any{"financial_data": true},
		})
		if got.status != http.StatusOK || !strings.Contains(got.body, `"customer_price":{"amount":"900.50","currency":"RUB"}`) {
			t.Fatalf("answered %d %s", got.status, got.body)
		}
	})

	t.Run("one posting uses flat names and its currencies", func(t *testing.T) {
		t.Parallel()

		got := r.forTest(t).call(pathGet, map[string]any{"posting_number": "100-1", "with": map[string]any{"financial_data": true}})

		for _, want := range []string{
			`"price":1000.10`, `"customer_price":900.50`, `"commission_amount":150.25`, `"commission_percent":15`, `"commissions_currency_code":"RUB"`,
			`"currency_code":"RUB"`, `"customer_currency_code":"RUB"`, `"payout":850.5`,
		} {
			if !strings.Contains(got.body, want) {
				t.Errorf("one posting lacks %s: %s", want, got.body)
			}
		}

		strictInto(t, got.body, &ozonapi.V3GetFbsPostingResponseV3{})

		if without := r.forTest(t).call(pathGet, map[string]any{"posting_number": "100-1"}); strings.Contains(without.body, "financial_data") {
			t.Fatalf("one posting not asked for its financial data gave it: %s", without.body)
		}
	})

	t.Run("an FBO posting has no quantity and no customer price", func(t *testing.T) {
		t.Parallel()

		rr := r.forTest(t)
		rr.control("fbo-postings", map[string]any{
			"posting_number": "900-1", "order_number": "900", "status": "delivered", "created_at": rr.hoursAgo(1000),
			"products": []map[string]any{line(5001, "ART-1", "One", 3)}, "finance": []map[string]any{money(5001, "300.00", "250.00")},
		}, nil)

		got := rr.call(pathFBO, map[string]any{
			"filter": map[string]any{"since": rr.hoursAgo(2000), "to": at(rr.clock.Now())}, "limit": 10, "with": map[string]any{"financial_data": true},
		})

		for _, want := range []string{`"price":300.00`, `"payout":250.00`, `"commission":{"amount":150.25,"currency":"RUB","percent":15}`} {
			if !strings.Contains(got.body, want) {
				t.Errorf("the FBO posting lacks %s: %s", want, got.body)
			}
		}

		var shaped ozonapi.PostingV3PostingFboListResponse

		strictInto(t, got.body, &shaped)

		if strings.Contains(got.body, "customer_price") {
			t.Fatalf("an FBO posting has no customer price in Ozon's list: %s", got.body)
		}

		withoutAsking := rr.call(pathFBO, map[string]any{"filter": map[string]any{"since": rr.hoursAgo(2000), "to": at(rr.clock.Now())}, "limit": 10})
		if strings.Contains(withoutAsking.body, "financial_data") {
			t.Fatalf("an FBO list not asked for the financial data gave it: %s", withoutAsking.body)
		}
	})
}

func TestEveryPostingOfTheFBSListIsInTheShapeOfOzonsOwnDescriptionFile(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.sold("100-1", 10, 5, money(5001, "1000.10", "850.5"))
	r.newPosting("200-1", 24, nil)
	r.control("postings/status", map[string]any{"posting_number": "200-1", "status": "cancelled", "cancellation_type": "client"}, nil)

	got := r.call(pathFBSList, map[string]any{
		"filter": map[string]any{"since": r.hoursAgo(48), "to": at(r.clock.Now())}, "limit": 100, "with": map[string]any{"financial_data": true},
	})
	if got.status != http.StatusOK {
		t.Fatalf("answered %d %s", got.status, got.body)
	}

	var whole struct {
		Postings json.RawMessage `json:"postings"`
		Cursor   string          `json:"cursor"`
		HasNext  bool            `json:"has_next"`
	}

	decode(t, got.body, &whole)
	strictInto(t, got.body, &ozonapi.PostingV4PostingFbsListResponse{})

	var postings []ozonapi.PostingV4PostingFbsListResponsePostings

	strictInto(t, string(whole.Postings), &postings)

	if len(postings) != 2 {
		t.Fatalf("%d postings, want 2", len(postings))
	}
}

func TestTheFBSListRefusesARequestItCannotUse(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	now := r.clock.Now()
	period := map[string]any{"since": at(now.Add(-time.Hour)), "to": at(now)}

	cases := []struct {
		name    string
		body    map[string]any
		message string
	}{
		{name: "no filter", body: map[string]any{"limit": 10}},
		{name: "one end of the period", body: map[string]any{"filter": map[string]any{"since": at(now)}, "limit": 10}},
		{name: "a period that ends before it begins", body: map[string]any{"filter": map[string]any{"since": at(now), "to": at(now.Add(-time.Hour))}, "limit": 10}},
		{name: "a period longer than a year", body: map[string]any{"filter": map[string]any{"since": at(now.AddDate(-1, 0, -1)), "to": at(now)}, "limit": 10}, message: "PERIOD_IS_TOO_LONG"},
		{name: "no limit", body: map[string]any{"filter": period}},
		{name: "a limit of 0", body: map[string]any{"filter": period, "limit": 0}},
		{name: "more than 100 in a page", body: map[string]any{"filter": period, "limit": 101}},
		{name: "a status that does not exist", body: map[string]any{"filter": map[string]any{"since": at(now), "to": at(now), "statuses": []string{"sold"}}, "limit": 10}},
		{name: "a cursor that is not one", body: map[string]any{"filter": period, "limit": 10, "cursor": "x"}},
		{name: "a body that is not JSON", body: nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var body any = tc.body
			if tc.body == nil {
				body = "{"
			}

			got := r.forTest(t).call(pathFBSList, body)
			if got.status != http.StatusBadRequest {
				t.Fatalf("answered %d %s, want 400", got.status, got.body)
			}

			if tc.message != "" {
				refused(t, got, http.StatusBadRequest, tc.message)
			}
		})
	}

	same(t, "a year, to the day", r.call(pathFBSList, map[string]any{"filter": map[string]any{"since": at(now.AddDate(-1, 0, 0)), "to": at(now)}, "limit": 10}).status, http.StatusOK)
}

func TestTheControlCallsOfTheMoneyOfAPostingRefuseWhatAPostingCannotHave(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.newPosting("100-1", 24, nil)
	r.control("fbo-postings", map[string]any{
		"posting_number": "900-1", "order_number": "900", "status": "delivering", "created_at": r.hoursAgo(1), "products": []map[string]any{line(5001, "ART-1", "One", 1)},
	}, nil)

	foreign := []map[string]any{{"sku": 9999, "price": "1.00"}}
	twice := []map[string]any{{"sku": 5001, "price": "1.00"}, {"sku": 5001, "price": "2.00"}}

	cases := []struct {
		name string
		path string
		body map[string]any
	}{
		{name: "a posting made with the money of a product it has not", path: "postings", body: map[string]any{
			"posting_number": "200-1", "order_number": "200", "warehouse_id": 1001, "shipment_date": r.hoursAgo(-5),
			"products": []map[string]any{line(5001, "ART-1", "One", 1)}, "finance": foreign,
		}},
		{name: "a status given the money of a product the posting has not", path: "postings/status", body: map[string]any{"posting_number": "100-1", "status": "delivered", "finance": foreign}},
		{name: "a status given the money of a product twice", path: "postings/status", body: map[string]any{"posting_number": "100-1", "status": "delivered", "finance": twice}},
		{name: "an amount that is not a number", path: "postings/status", body: map[string]any{"posting_number": "100-1", "status": "delivered", "finance": []map[string]any{{"sku": 5001, "price": "cheap"}}}},
		{name: "an FBO posting made with the money of a product it has not", path: "fbo-postings", body: map[string]any{
			"posting_number": "901-1", "order_number": "901", "status": "delivered", "created_at": r.hoursAgo(1),
			"products": []map[string]any{line(5001, "ART-1", "One", 1)}, "finance": foreign,
		}},
		{name: "the status of an FBO posting that is not there", path: "fbo-postings/status", body: map[string]any{"posting_number": "nobody-1", "status": "delivered"}},
		{name: "a status the FBO list does not have", path: "fbo-postings/status", body: map[string]any{"posting_number": "900-1", "status": "awaiting_approve"}},
		{name: "the money of an FBO posting for a product it has not", path: "fbo-postings/status", body: map[string]any{"posting_number": "900-1", "status": "delivered", "finance": foreign}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r.forTest(t).controlRefused(tc.path, tc.body)
		})
	}
}

func TestAnFBOPostingChangesItsStatusAndItsMoneyByControlCall(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.control("fbo-postings", map[string]any{
		"posting_number": "900-1", "order_number": "900", "status": "delivering", "created_at": r.hoursAgo(1000),
		"products": []map[string]any{line(5001, "ART-1", "One", 1)},
	}, nil)

	r.control("fbo-postings/status", map[string]any{"posting_number": "900-1", "status": "delivered", "finance": []map[string]any{money(5001, "300.00", "250.00")}}, nil)

	got := r.call(pathFBO, map[string]any{
		"filter": map[string]any{"since": r.hoursAgo(2000), "to": at(r.clock.Now()), "statuses": []string{"delivered"}}, "limit": 10,
		"with": map[string]any{"financial_data": true},
	})
	if !strings.Contains(got.body, `"posting_number":"900-1"`) || !strings.Contains(got.body, `"payout":250.00`) {
		t.Fatalf("the FBO posting after the change: %s", got.body)
	}

	// A change without money keeps the money the posting had.
	r.control("fbo-postings/status", map[string]any{"posting_number": "900-1", "status": "cancelled"}, nil)

	if again := r.call(pathFBO, map[string]any{
		"filter": map[string]any{"since": r.hoursAgo(2000), "to": at(r.clock.Now()), "statuses": []string{"cancelled"}}, "limit": 10, "with": map[string]any{"financial_data": true},
	}); !strings.Contains(again.body, `"payout":250.00`) {
		t.Fatalf("the cancelled FBO posting lost its money: %s", again.body)
	}
}

func TestTheTwoMethodsOfPlan10AreOpenedByAnExactPathAndRefusedToAKeyThatLacksThem(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		roles []map[string]any
		path  string
		body  any
		open  bool
	}{
		{name: "the list of FBS postings by its path", roles: []map[string]any{{"name": "Custom", "methods": []string{pathFBSList}}}, path: pathFBSList, open: true},
		{name: "the list of returns by its path", roles: []map[string]any{{"name": "Custom", "methods": []string{pathReturns}}}, path: pathReturns, open: true},
		{name: "the list of FBS postings left out", roles: []map[string]any{{"name": "Custom", "methods": []string{pathReturns, pathGet}}}, path: pathFBSList, open: false},
		{name: "a beginning of the path of the list of returns", roles: []map[string]any{{"name": "Custom", "methods": []string{pathFBSList, "/v1/returns"}}}, path: "/v1/returns/list", open: true},
		{name: "the list of returns left out of a list of other methods", roles: []map[string]any{{"name": "Custom", "methods": []string{pathFBSList, pathGet}}}, path: pathReturns, open: false},
		{name: "Admin opens both", roles: []map[string]any{{"name": "Admin", "methods": []string{}}}, path: pathReturns, open: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newReadyRig(t)
			r.control("setup", map[string]any{"roles": tc.roles}, nil)

			body := map[string]any{"limit": 10, "filter": map[string]any{"since": r.hoursAgo(1), "to": at(r.clock.Now())}}
			if tc.path == pathReturns {
				body = map[string]any{"limit": 10, "filter": map[string]any{"logistic_return_date": map[string]any{"time_from": r.hoursAgo(1), "time_to": at(r.clock.Now())}}}
			}

			got := r.call(tc.path, body)
			if tc.open && got.status != http.StatusOK {
				t.Fatalf("answered %d %s, want 200", got.status, got.body)
			}

			if !tc.open {
				refused(t, got, http.StatusForbidden, "Api-Key is missing a required role for a method")
			}
		})
	}
}
