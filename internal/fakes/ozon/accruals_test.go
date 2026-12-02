package ozon_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

// The three methods of Plan 11 the fake answers.
const (
	pathAccrualsByDay = "/v1/finance/accrual/by-day"
	pathAccrualTypes  = "/v1/finance/accrual/types"
	pathBalance       = "/v1/finance/balance"
)

// today is the day the fake's clock stands at, as the accruals write it.
const today = "2026-10-01"

// accrualsOfDay is the answer of the accruals of a day: the pages are kept as the fake wrote them.
type accrualsOfDay struct {
	LastID   string `json:"last_id"`
	Accruals []struct {
		AccrualID       int64  `json:"accrual_id"`
		Date            string `json:"date"`
		UnitNumber      string `json:"unit_number"`
		AccruedCategory string `json:"accrued_category"`
		TotalAmount     struct {
			Amount   string `json:"amount"`
			Currency string `json:"currency"`
		} `json:"total_amount"`
		Posting *struct {
			Products []struct {
				SKU        int64 `json:"sku"`
				Quantity   int   `json:"quantity"`
				Commission struct {
					SaleAmount struct {
						Amount string `json:"amount"`
					} `json:"sale_amount"`
					Commission struct {
						Amount string `json:"amount"`
					} `json:"commission"`
				} `json:"commission"`
				Delivery struct {
					Services []struct {
						TypeID  int `json:"type_id"`
						Accrued struct {
							Amount string `json:"amount"`
						} `json:"accrued"`
					} `json:"services"`
				} `json:"delivery"`
			} `json:"products"`
		} `json:"posting"`
		ItemFees *struct {
			Fees []struct {
				SKU  int64 `json:"sku"`
				Fees []struct {
					TypeID int `json:"type_id"`
				} `json:"fees"`
			} `json:"fees"`
		} `json:"item_fees"`
		NonItemFee *struct {
			TypeID int `json:"type_id"`
		} `json:"non_item_fee"`
	} `json:"accruals"`
}

func (a accrualsOfDay) units() []string {
	out := make([]string, len(a.Accruals))
	for i, x := range a.Accruals {
		out[i] = x.UnitNumber
	}

	return out
}

// fee is an accrual of a seller's service without a product, as a control call takes it.
func fee(day, unit string, typeID int, amount string) map[string]any {
	return map[string]any{
		"date": day, "unit_number": unit, "accrued_category": "NON_ITEM",
		"non_item_fee": map[string]any{"type_id": typeID, "accrued": map[string]any{"amount": amount}},
	}
}

func (r *rig) addAccruals(accruals ...map[string]any) {
	r.t.Helper()
	r.control("accruals", map[string]any{"accruals": accruals}, nil)
}

func (r *rig) byDay(day, lastID string) reply {
	r.t.Helper()

	return r.call(pathAccrualsByDay, map[string]any{"date": day, "last_id": lastID})
}

func (r *rig) dayRead(day string) accrualsOfDay {
	r.t.Helper()

	var out accrualsOfDay

	r.answer(pathAccrualsByDay, map[string]any{"date": day, "last_id": ""}, &out)

	return out
}

func TestTheAccrualsOfADayArePagedByALastIdThatNeedsTheSameDateAndLivesFifteenMinutes(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.control("setup", map[string]any{"accrual_page": 2}, nil)
	r.addAccruals(fee(today, "a", 301, "-1.00"), fee(today, "b", 301, "-2.00"), fee(today, "c", 301, "-3.00"), fee(today, "d", 301, "-4.00"),
		fee(today, "e", 301, "-5.00"), fee("2026-09-30", "other-day", 301, "-9.00"))

	first := r.dayRead(today)
	sameStrings(t, "the first page", first.units(), []string{"a", "b"})

	var second accrualsOfDay

	r.answer(pathAccrualsByDay, map[string]any{"date": today, "last_id": first.LastID}, &second)
	sameStrings(t, "the second page", second.units(), []string{"c", "d"})

	var last accrualsOfDay

	r.answer(pathAccrualsByDay, map[string]any{"date": today, "last_id": second.LastID}, &last)
	sameStrings(t, "the last page", last.units(), []string{"e"})
	same(t, "the last_id of the last page is empty", last.LastID, "")

	sameStrings(t, "another day", r.dayRead("2026-09-30").units(), []string{"other-day"})
	sameStrings(t, "a day without accruals", r.dayRead("2026-09-29").units(), []string{})

	// «передайте значение date из предыдущего запроса, иначе вернётся ошибка 400 Bad Request».
	got := r.byDay("2026-09-30", first.LastID)
	same(t, "a last_id with another date", got.status, http.StatusBadRequest)

	// «Срок жизни идентификатора — 15 минут».
	r.clock.Advance(16 * time.Minute)
	got = r.byDay(today, first.LastID)
	same(t, "a last_id older than 15 minutes", got.status, http.StatusBadRequest)

	got = r.byDay(today, "not-an-id-of-this-method")
	same(t, "a last_id nobody gave", got.status, http.StatusBadRequest)
}

func TestADateOzonDoesNotTakeIsRefusedAndTheEarliestDayIsTheFirstOf2022(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	for _, tc := range []struct{ name, date string }{{"none", ""}, {"not a date", "yesterday"}, {"before 2022", "2021-12-31"}} {
		same(t, tc.name, r.byDay(tc.date, "").status, http.StatusBadRequest)
	}

	same(t, "the first day of 2022", r.byDay("2022-01-01", "").status, http.StatusOK)
}

func TestSettlingAPostingMakesItsAccrualOfTheDayWithTheCommissionAndAServiceAnItemFeeAndAFeeWithoutAProduct(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.sold("100-1", 10, 5, money(5001, "1000.10", "850.5"))
	r.control("accruals/settle", map[string]any{"posting_number": "100-1"}, nil)

	day := r.dayRead(today)
	if len(day.Accruals) != 3 {
		t.Fatalf("the day holds %d accruals, want the posting's, the item fee and the fee without a product: %+v", len(day.Accruals), day)
	}

	posting := day.Accruals[0]
	if posting.AccruedCategory != "POSTING" || posting.UnitNumber != "100-1" || posting.Date != today || posting.AccrualID == 0 || posting.Posting == nil {
		t.Fatalf("the first accrual is %+v", posting)
	}

	p := posting.Posting.Products[0]
	// The sale of 1 unit at 1000.10, the commission as a deduction, one delivery service as a deduction, and their sum as the total.
	if p.SKU != 5001 || p.Quantity != 1 || p.Commission.SaleAmount.Amount != "1000.10" || p.Commission.Commission.Amount != "-150.25" ||
		len(p.Delivery.Services) != 1 || p.Delivery.Services[0].Accrued.Amount != "-60.00" || posting.TotalAmount.Amount != "789.85" {
		t.Fatalf("the posting accrual is %+v", p)
	}

	item, nonItem := day.Accruals[1], day.Accruals[2]
	if item.AccruedCategory != "ITEM" || item.ItemFees == nil || item.ItemFees.Fees[0].SKU != 5001 || item.TotalAmount.Amount != "-15.00" ||
		nonItem.AccruedCategory != "NON_ITEM" || nonItem.NonItemFee == nil || nonItem.TotalAmount.Amount != "-100.00" {
		t.Fatalf("the other two accruals are %+v and %+v", item, nonItem)
	}

	r.control("accruals/correct", map[string]any{"posting_number": "100-1"}, nil)

	corrected := r.dayRead(today)
	if len(corrected.Accruals) != 4 || corrected.Accruals[3].AccruedCategory != "ITEM" || corrected.Accruals[3].TotalAmount.Amount != "-5.00" {
		t.Fatalf("a corrected day is %+v; want one more item fee of -5.00", corrected)
	}
}

func TestSettlingAPostingTheFakeDoesNotHaveOrWithoutAPriceIsRefused(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.newPosting("200-1", 24, nil)
	r.controlRefused("accruals/settle", map[string]any{"posting_number": "nobody-1"})
	r.controlRefused("accruals/settle", map[string]any{"posting_number": "200-1"})
	r.controlRefused("accruals/correct", map[string]any{"posting_number": "nobody-1"})
}

func TestAnAccrualAControlCallGivesIsKeptAsGivenWithATotalWorkedOutWhenNoneIsGiven(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.addAccruals(
		map[string]any{
			"date": today + "T00:00:00Z", "unit_number": "container-1", "accrued_category": "CONTAINER_FEES",
			"container_fees": map[string]any{"fees": []map[string]any{
				{"type_id": 401, "accrued": map[string]any{"amount": "-7.50"}}, {"type_id": 402, "accrued": map[string]any{"amount": "-2.50"}},
			}},
		},
		map[string]any{"date": today, "unit_number": "x", "accrued_category": "UNSPECIFIED", "total_amount": map[string]any{"amount": "33.33", "currency": "USD"}},
	)

	day := r.dayRead(today)
	if len(day.Accruals) != 2 || day.Accruals[0].Date != today+"T00:00:00Z" || day.Accruals[0].TotalAmount.Amount != "-10.00" ||
		day.Accruals[0].TotalAmount.Currency != "RUB" || day.Accruals[1].TotalAmount.Amount != "33.33" || day.Accruals[1].TotalAmount.Currency != "USD" {
		t.Fatalf("the day is %+v", day)
	}

	for name, bad := range map[string]map[string]any{
		"no day":                {"unit_number": "x", "accrued_category": "NON_ITEM"},
		"a day that is not one": {"date": "tomorrow", "accrued_category": "NON_ITEM"},
		"an unknown kind":       {"date": today, "accrued_category": "WHATEVER"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			rr := newReadyRig(t)
			rr.controlRefused("accruals", map[string]any{"accruals": []map[string]any{bad}})
		})
	}
}

func TestTheTypesOfAccrualsAreListedAndASetOfTypesReplacesThem(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	var types struct {
		AccrualTypes []struct {
			ID          int    `json:"id"`
			Name        string `json:"name"`
			Description string `json:"description"`
		} `json:"accrual_types"`
	}

	r.answer(pathAccrualTypes, nil, &types)

	if len(types.AccrualTypes) < 3 || types.AccrualTypes[0].ID == 0 || types.AccrualTypes[0].Name == "" || types.AccrualTypes[0].Description == "" {
		t.Fatalf("the default types are %+v; want the ones the made-up day uses, each with its name and description", types)
	}

	r.control("accrual-types", map[string]any{"types": []map[string]any{{"id": 9, "name": "Тип девять", "description": "Описание"}}}, nil)
	r.answer(pathAccrualTypes, nil, &types)

	if len(types.AccrualTypes) != 1 || types.AccrualTypes[0].ID != 9 || types.AccrualTypes[0].Name != "Тип девять" {
		t.Fatalf("the types are %+v after a set of one", types)
	}

	r.controlRefused("accrual-types", map[string]any{"types": []map[string]any{{"id": 0, "name": "x"}}})
}

// balance asks the balance of a period and gives the amount of «total.accrued» as the text the fake wrote.
func (r *rig) balance(from, to string) (string, reply) {
	r.t.Helper()

	got := r.call(pathBalance, map[string]any{"date_from": from, "date_to": to})
	if got.status != http.StatusOK {
		return "", got
	}

	var out struct {
		Total struct {
			Accrued struct {
				Value        json.Number `json:"value"`
				CurrencyCode string      `json:"currency_code"`
			} `json:"accrued"`
		} `json:"total"`
	}

	decode(r.t, got.body, &out)

	if out.Total.Accrued.CurrencyCode != "RUB" {
		r.t.Fatalf("the balance is in %q", out.Total.Accrued.CurrencyCode)
	}

	// The number as the fake wrote it, with nothing rounded.
	text := out.Total.Accrued.Value.String()

	return text, got
}

func TestTheBalanceOfAPeriodIsTheSumOfTheTotalsOfItsDaysAndAShiftMakesItDisagree(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.addAccruals(fee("2026-09-01", "a", 301, "-100.00"), fee("2026-09-30", "b", 301, "-20.50"), fee("2026-10-01", "c", 301, "50.25"),
		fee("2026-08-31", "outside", 301, "-1000.00"))

	for _, tc := range []struct{ name, from, to, want string }{
		{"September", "2026-09-01", "2026-09-30", "-120.5"},
		{"the days of the month so far", "2026-10-01", "2026-10-01", "50.25"},
		{"a year-long gap of nothing", "2025-01-01", "2025-01-10", "0"},
		{"the days as the generated client writes them", "2026-09-01T00:00:00Z", "2026-09-30T00:00:00Z", "-120.5"},
	} {
		got, _ := r.balance(tc.from, tc.to)
		same(t, tc.name, got, tc.want)
	}

	r.control("balance", map[string]any{"shift": "10.00"}, nil)

	got, _ := r.balance("2026-09-01", "2026-09-30")
	same(t, "a balance shifted by 10 roubles", got, "-110.5")

	// Both ends count, and a period of 31 days is more than the 30 days Ozon allows.
	_, thirty := r.balance("2026-09-01", "2026-09-30")
	same(t, "30 days", thirty.status, http.StatusOK)

	for _, tc := range []struct{ name, from, to string }{
		{"31 days", "2026-08-31", "2026-09-30"}, {"an end before the start", "2026-09-30", "2026-09-01"}, {"no dates", "", ""}, {"not dates", "a", "b"},
	} {
		_, got := r.balance(tc.from, tc.to)
		same(t, tc.name, got.status, http.StatusBadRequest)
	}

	r.controlRefused("balance", map[string]any{"shift": "ten"})
}

func TestAKeyWhoseRolesLackTheAccrualMethodsIsRefusedThemAsOzonRefusesAMissingRole(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	r.control("setup", map[string]any{"roles": []map[string]any{{"name": "Custom", "methods": []string{"/v1/finance/accrual"}}}}, nil)

	same(t, "the accruals of a day", r.byDay(today, "").status, http.StatusOK)
	same(t, "the types", r.call(pathAccrualTypes, nil).status, http.StatusOK)
	refused(t, r.call(pathBalance, map[string]any{"date_from": today, "date_to": today}), http.StatusForbidden, "Api-Key is missing a required role for a method")

	r.control("setup", map[string]any{"roles": []map[string]any{{"name": "Custom", "methods": []string{"/v1/finance/balance"}}}}, nil)
	refused(t, r.byDay(today, ""), http.StatusForbidden, "Api-Key is missing a required role for a method")
}
