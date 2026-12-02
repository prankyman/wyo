package ozon_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace/ozon/ozonapi"
)

// returnProduct is the product of a return as the control call takes it.
func returnProduct(sku int, quantity int, price, withoutCommission, commission string) map[string]any {
	return map[string]any{
		"sku": sku, "offer_id": "ART-1", "name": "Product one", "quantity": quantity,
		"price": price, "price_without_commission": withoutCommission, "commission": commission,
	}
}

// aReturn makes a return at the fake: its type, its posting and the hours ago its status changed and the buyer gave it back.
func (r *rig) aReturn(number, kind string, changedHoursAgo, returnedHoursAgo int, extra map[string]any) {
	r.t.Helper()

	spec := map[string]any{
		"posting_number": number, "type": kind, "product": returnProduct(5001, 2, "500.00", "425.00", "75.00"),
		"change_moment": r.hoursAgo(changedHoursAgo), "return_date": r.hoursAgo(returnedHoursAgo),
	}

	for k, v := range extra {
		spec[k] = v
	}

	r.control("returns", spec, nil)
}

// returned is what the list of returns answers: the money kept as the text Ozon wrote.
type returned struct {
	Returns []struct {
		ID            int64  `json:"id"`
		PostingNumber string `json:"posting_number"`
		OrderNumber   string `json:"order_number"`
		Schema        string `json:"schema"`
		Type          string `json:"type"`
		Reason        string `json:"return_reason_name"`
		Product       struct {
			SKU      int64  `json:"sku"`
			OfferID  string `json:"offer_id"`
			Name     string `json:"name"`
			Quantity int    `json:"quantity"`
			Price    struct {
				Code  string      `json:"currency_code"`
				Price json.Number `json:"price"`
			} `json:"price"`
			WithoutCommission struct {
				Price json.Number `json:"price"`
			} `json:"price_without_commission"`
			Commission struct {
				Price json.Number `json:"price"`
			} `json:"commission"`
		} `json:"product"`
		Logistic struct {
			ReturnDate time.Time `json:"return_date"`
		} `json:"logistic"`
		Visual struct {
			ChangeMoment time.Time `json:"change_moment"`
			Status       struct {
				ID          int    `json:"id"`
				DisplayName string `json:"display_name"`
				SysName     string `json:"sys_name"`
			} `json:"status"`
		} `json:"visual"`
	} `json:"returns"`
	HasNext bool `json:"has_next"`
}

func (l returned) postings() []string {
	out := make([]string, len(l.Returns))
	for i, x := range l.Returns {
		out[i] = x.PostingNumber
	}

	return out
}

// returns asks the list of returns with the filter named (a date filter's name and its ends) and what rest adds.
func (r *rig) returns(name string, fromHoursAgo, toHoursAgo int, rest map[string]any) returned {
	r.t.Helper()

	body := map[string]any{
		"filter": map[string]any{name: map[string]any{"time_from": r.hoursAgo(fromHoursAgo), "time_to": r.hoursAgo(toHoursAgo)}},
		"limit":  500,
	}
	for k, v := range rest {
		body[k] = v
	}

	var out returned

	r.answer(pathReturns, body, &out)

	return out
}

func TestTheListOfReturnsHoldsTheReturnsWhoseDateInsideThePeriodOfTheFilterAskedFor(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.aReturn("100-1", "ClientReturn", 2, 50, nil)
	r.aReturn("200-1", "Cancellation", 30, 100, nil)
	r.aReturn("300-1", "FullReturn", 10, 5, nil)

	sameStrings(t, "by the change of the status", r.returns("visual_status_change_moment", 12, 0, nil).postings(), []string{"100-1", "300-1"})
	sameStrings(t, "by the change of the status, both ends in", r.returns("visual_status_change_moment", 30, 10, nil).postings(), []string{"200-1", "300-1"})
	sameStrings(t, "by the day of the return", r.returns("logistic_return_date", 60, 0, nil).postings(), []string{"100-1", "300-1"})
	sameStrings(t, "by the day of the return, a wider period", r.returns("logistic_return_date", 200, 0, nil).postings(), []string{"100-1", "200-1", "300-1"})
	sameStrings(t, "by the start of the storage tariff, which no return has", r.returns("storage_tariffication_start_date", 200, 0, nil).postings(), nil)
}

func TestAReturnIsAnsweredWithItsProductsAmountsItsTypeAndItsStatusInOzonsWords(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.aReturn("100-1", "ClientReturn", 2, 3, map[string]any{
		"reason": "Не подошёл размер", "schema": "FBO", "currency": "RUB",
		"status": map[string]any{"id": 7, "display_name": "Деньги возвращены", "sys_name": "MoneyReturned"},
	})
	r.aReturn("200-1", "PartialReturn", 2, 3, map[string]any{"product": returnProduct(5001, 1, "99.90", "80.00", "19.90")})

	got := r.returns("visual_status_change_moment", 5, 0, nil)
	if len(got.Returns) != 2 {
		t.Fatalf("%d returns, want 2", len(got.Returns))
	}

	one := got.Returns[0]

	if one.ID <= 0 || one.PostingNumber != "100-1" || one.OrderNumber != "100" || one.Schema != "FBO" || one.Type != "ClientReturn" ||
		one.Reason != "Не подошёл размер" || one.Product.SKU != 5001 || one.Product.OfferID != "ART-1" || one.Product.Quantity != 2 ||
		one.Product.Price.Price != "500.00" || one.Product.Price.Code != "RUB" || one.Product.WithoutCommission.Price != "425.00" ||
		one.Product.Commission.Price != "75.00" || !one.Logistic.ReturnDate.Equal(midday.Add(-3*time.Hour)) ||
		!one.Visual.ChangeMoment.Equal(midday.Add(-2*time.Hour)) || one.Visual.Status.SysName != "MoneyReturned" || one.Visual.Status.DisplayName != "Деньги возвращены" ||
		one.Visual.Status.ID != 7 {
		t.Fatalf("the first return is %+v", one)
	}

	// What a control call leaves out takes the fake's default: the FBS scheme, and a status of the kind Ozon's file names.
	other := got.Returns[1]
	if other.Schema != "FBS" || other.Visual.Status.SysName == "" || other.Visual.Status.DisplayName == "" || other.Product.Price.Price != "99.90" || other.ID == one.ID {
		t.Fatalf("the second return is %+v", other)
	}

	body := r.call(pathReturns, map[string]any{
		"filter": map[string]any{"visual_status_change_moment": map[string]any{"time_from": r.hoursAgo(5), "time_to": r.hoursAgo(0)}}, "limit": 500,
	})
	strictInto(t, body.body, &ozonapi.V1GetReturnsListResponse{})
}

func TestTheListOfReturnsIsPagedByTheLastIDInTheOrderOfTheNumbers(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	for i := 1; i <= 5; i++ {
		r.aReturn(fmt.Sprintf("%d00-1", i), "ClientReturn", 2, 3, nil)
	}

	first := r.returns("visual_status_change_moment", 5, 0, map[string]any{"limit": 2})
	sameStrings(t, "the first page", first.postings(), []string{"100-1", "200-1"})
	same(t, "has_next of the first page", first.HasNext, true)

	second := r.returns("visual_status_change_moment", 5, 0, map[string]any{"limit": 2, "last_id": first.Returns[1].ID})
	sameStrings(t, "the second page", second.postings(), []string{"300-1", "400-1"})

	last := r.returns("visual_status_change_moment", 5, 0, map[string]any{"limit": 2, "last_id": second.Returns[1].ID})
	sameStrings(t, "the last page", last.postings(), []string{"500-1"})
	same(t, "has_next of the last page", last.HasNext, false)

	// A page that ends exactly where the list does says so.
	exact := r.returns("visual_status_change_moment", 5, 0, map[string]any{"limit": 5})
	same(t, "has_next of a page that holds all", exact.HasNext, false)
}

func TestTheListOfReturnsRefusesARequestItCannotUse(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	now := r.clock.Now()
	period := map[string]any{"time_from": at(now.Add(-time.Hour)), "time_to": at(now)}

	cases := []struct {
		name string
		body map[string]any
	}{
		{name: "no filter", body: map[string]any{"limit": 10}},
		{name: "a filter with no date", body: map[string]any{"filter": map[string]any{"offer_id": "ART-1"}, "limit": 10}},
		{name: "two date filters, which Ozon answers with an error", body: map[string]any{
			"filter": map[string]any{"logistic_return_date": period, "visual_status_change_moment": period}, "limit": 10,
		}},
		{name: "three date filters", body: map[string]any{
			"filter": map[string]any{"logistic_return_date": period, "visual_status_change_moment": period, "storage_tariffication_start_date": period}, "limit": 10,
		}},
		{name: "one end of the period", body: map[string]any{"filter": map[string]any{"logistic_return_date": map[string]any{"time_from": at(now)}}, "limit": 10}},
		{name: "a period that ends before it begins", body: map[string]any{
			"filter": map[string]any{"logistic_return_date": map[string]any{"time_from": at(now), "time_to": at(now.Add(-time.Hour))}}, "limit": 10,
		}},
		{name: "no limit", body: map[string]any{"filter": map[string]any{"logistic_return_date": period}}},
		{name: "more than 500 in a page", body: map[string]any{"filter": map[string]any{"logistic_return_date": period}, "limit": 501}},
		{name: "a limit that is negative", body: map[string]any{"filter": map[string]any{"logistic_return_date": period}, "limit": -1}},
		{name: "a last_id that is negative", body: map[string]any{"filter": map[string]any{"logistic_return_date": period}, "limit": 10, "last_id": -5}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := r.forTest(t).call(pathReturns, tc.body); got.status != http.StatusBadRequest {
				t.Fatalf("answered %d %s, want 400", got.status, got.body)
			}
		})
	}

	two := r.call(pathReturns, map[string]any{"filter": map[string]any{"logistic_return_date": period, "visual_status_change_moment": period}, "limit": 10})
	if !strings.Contains(two.body, "only one") {
		t.Fatalf("two date filters were refused with %s, want the words «only one»", two.body)
	}

	// A period longer than a year is allowed here: Ozon's file states no longest period of the returns.
	long := map[string]any{"time_from": at(now.AddDate(-3, 0, 0)), "time_to": at(now)}
	same(t, "three years", r.call(pathReturns, map[string]any{"filter": map[string]any{"logistic_return_date": long}, "limit": 10}).status, http.StatusOK)
}

func TestTheControlCallOfAReturnRefusesWhatAReturnCannotHave(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	cases := []struct {
		name string
		body map[string]any
	}{
		{name: "no posting", body: map[string]any{"type": "ClientReturn", "product": returnProduct(5001, 1, "1.00", "1.00", "0.00")}},
		{name: "a type Ozon has not", body: map[string]any{"posting_number": "100-1", "type": "Sale", "product": returnProduct(5001, 1, "1.00", "1.00", "0.00")}},
		{name: "a scheme Ozon has not", body: map[string]any{"posting_number": "100-1", "type": "ClientReturn", "schema": "DBS", "product": returnProduct(5001, 1, "1.00", "1.00", "0.00")}},
		{name: "no product", body: map[string]any{"posting_number": "100-1", "type": "ClientReturn"}},
		{name: "a product with no units", body: map[string]any{"posting_number": "100-1", "type": "ClientReturn", "product": returnProduct(5001, 0, "1.00", "1.00", "0.00")}},
		{name: "an amount that is not a number", body: map[string]any{"posting_number": "100-1", "type": "ClientReturn", "product": returnProduct(5001, 1, "dear", "1.00", "0.00")}},
		{name: "a number already used", body: map[string]any{"id": 1, "posting_number": "100-1", "type": "ClientReturn", "product": returnProduct(5001, 1, "1.00", "1.00", "0.00")}},
	}

	r.control("returns", map[string]any{"id": 1, "posting_number": "000-1", "type": "ClientReturn", "product": returnProduct(5001, 1, "1.00", "1.00", "0.00")}, nil)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r.forTest(t).controlRefused("returns", tc.body)
		})
	}
}

func TestAReturnWhoseAmountsWereNotGivenLeavesThemOutOfTheAnswer(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.aReturn("100-1", "Cancellation", 2, 3, map[string]any{"product": map[string]any{"sku": 5001, "offer_id": "ART-1", "name": "One", "quantity": 1}})

	got := r.call(pathReturns, map[string]any{
		"filter": map[string]any{"visual_status_change_moment": map[string]any{"time_from": r.hoursAgo(5), "time_to": r.hoursAgo(0)}}, "limit": 500,
	})
	if got.status != http.StatusOK || strings.Contains(got.body, `"price"`) || strings.Contains(got.body, `"commission"`) {
		t.Fatalf("a return without amounts answered %d %s", got.status, got.body)
	}
}
