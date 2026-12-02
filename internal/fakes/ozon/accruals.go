package ozon

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/prankyman/wyo/internal/adapterkit"
)

// The money documents of Plan 11 (OSM A2 and B of .agents/research/ozon-sales-and-money-check-2026-12-02.md): the accruals of one
// day, /v1/finance/accrual/by-day, the names of the accrual types, /v1/finance/accrual/types, and the balance of a period,
// /v1/finance/balance. All three are beta methods with no limit of their own, so the one limit of 50 requests a second serves them.
//
// What the fake keeps of Ozon's words: one request is one calendar day, the earliest one 2022-01-01 («Самая ранняя — 1 января
// 2022 года»); the pages go by `last_id`, which lives 15 minutes and must be asked with the same `date` as the request that gave it
// («иначе вернётся ошибка 400 Bad Request»); an empty `last_id` of the answer says there are no more accruals; the balance asks for
// a period between `date_from` and `date_to` of at most 30 days. What the documents do not say, the fake chooses and says so: the
// signs of the amounts (OSM gap 3: here a commission and a service are deductions, written with a minus), the size of a page, the
// time zone of the days (UTC), and whether both ends of the balance's period count (both do, and the fake refuses 31 days, the
// stricter of the two readings of «30 дней»). The fake's types of accruals are made up.

const (
	// accrualLayout is how a day is written: «Дата начислений» of the request and `date` of an accrual.
	accrualLayout = "2006-01-02"
	// earliestAccrualDay is «Самая ранняя — 1 января 2022 года».
	earliestAccrualDay = "2022-01-01"
	// lastIDLife is «Срок жизни идентификатора — 15 минут».
	lastIDLife = 15 * time.Minute
	// defaultAccrualPage is the number of accruals a page holds unless a setup says otherwise: the documents give none.
	defaultAccrualPage = 500
	// largestBalancePeriod is «Максимальный период между date_from и date_to — 30 дней», with both ends counted.
	largestBalancePeriod = 30
	// accrualCurrency is the currency of an amount that names none.
	accrualCurrency = "RUB"
)

// The categories of an accrual: `accrued_category`.
const (
	categoryPostingAccrual = "POSTING"
	categoryItemAccrual    = "ITEM"
	categoryNonItem        = "NON_ITEM"
	categoryContainer      = "CONTAINER_FEES"
	categoryUnspecified    = "UNSPECIFIED"
)

var accrualCategories = []string{categoryUnspecified, categoryPostingAccrual, categoryItemAccrual, categoryNonItem, categoryContainer}

// wireMoney is an amount of an accrual: a text with its currency.
type wireMoney struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency,omitempty"`
}

type (
	// wireService is a service of an accrual: its type and the amount accrued for it.
	wireService struct {
		TypeID  int32     `json:"type_id"`
		Accrued wireMoney `json:"accrued"`
	}
	wireCommissionParts struct {
		SalePrice      *wireMoney `json:"sale_price,omitempty"`
		SellerPrice    *wireMoney `json:"seller_price,omitempty"`
		SaleAmount     *wireMoney `json:"sale_amount,omitempty"`
		SaleCommission *wireMoney `json:"sale_commission,omitempty"`
		Commission     *wireMoney `json:"commission,omitempty"`
	}
	wireDelivery struct {
		TotalAccrued *wireMoney    `json:"total_accrued,omitempty"`
		Services     []wireService `json:"services"`
	}
	wirePostingProduct struct {
		SKU        int64                `json:"sku"`
		Quantity   int                  `json:"quantity"`
		Commission *wireCommissionParts `json:"commission,omitempty"`
		Delivery   *wireDelivery        `json:"delivery,omitempty"`
	}
	wireAccrualPosting struct {
		DeliverySchema string               `json:"delivery_schema,omitempty"`
		Products       []wirePostingProduct `json:"products"`
	}
	wireItemFee struct {
		SKU      int64         `json:"sku"`
		Quantity int           `json:"quantity"`
		Fees     []wireService `json:"fees"`
	}
	wireFees[T any] struct {
		Fees []T `json:"fees"`
	}
)

// wireAccrual is an accrual as the method answers it, and as a control call gives it (a control call leaves out the accrual's
// number, which the fake gives, and its total, which the fake works out as the sum of the parts).
type wireAccrual struct {
	AccrualID       int64                  `json:"accrual_id"`
	Date            string                 `json:"date"`
	UnitNumber      string                 `json:"unit_number"`
	AccruedCategory string                 `json:"accrued_category"`
	TotalAmount     *wireMoney             `json:"total_amount,omitempty"`
	Posting         *wireAccrualPosting    `json:"posting,omitempty"`
	ItemFees        *wireFees[wireItemFee] `json:"item_fees,omitempty"`
	NonItemFee      *wireService           `json:"non_item_fee,omitempty"`
	ContainerFees   *wireFees[wireService] `json:"container_fees,omitempty"`

	// day is the calendar day of the accrual, the first ten characters of its date.
	day string
}

// accrualType is a kind of accrual with its name and description: an element of `accrual_types`.
type accrualType struct {
	ID          int32  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// The made-up types of accruals the fake's own day uses, and the ones a setup can replace them with.
const (
	typeDelivery     = 101
	typeItemFee      = 201
	typeNonItemFee   = 301
	typeContainerFee = 401
)

var defaultAccrualTypes = []accrualType{
	{ID: typeDelivery, Name: "Доставка отправления", Description: "Стоимость доставки отправления до покупателя."},
	{ID: typeItemFee, Name: "Размещение товара", Description: "Стоимость размещения товара на складе."},
	{ID: typeNonItemFee, Name: "Подписка", Description: "Абонентская плата за подписку продавца."},
	{ID: typeContainerFee, Name: "Услуга контейнера", Description: "Начисление по контейнеру."},
}

// parts lists every amount of an accrual that adds up to its total.
func (a *wireAccrual) parts() []*wireMoney {
	var list []*wireMoney

	if a.Posting != nil {
		for i := range a.Posting.Products {
			p := &a.Posting.Products[i]

			if p.Commission != nil {
				list = append(list, p.Commission.SaleAmount, p.Commission.Commission)
			}

			if p.Delivery != nil {
				for j := range p.Delivery.Services {
					list = append(list, &p.Delivery.Services[j].Accrued)
				}
			}
		}
	}

	if a.ItemFees != nil {
		for i := range a.ItemFees.Fees {
			for j := range a.ItemFees.Fees[i].Fees {
				list = append(list, &a.ItemFees.Fees[i].Fees[j].Accrued)
			}
		}
	}

	if a.NonItemFee != nil {
		list = append(list, &a.NonItemFee.Accrued)
	}

	if a.ContainerFees != nil {
		for i := range a.ContainerFees.Fees {
			list = append(list, &a.ContainerFees.Fees[i].Accrued)
		}
	}

	return slices.DeleteFunc(list, func(m *wireMoney) bool { return m == nil })
}

// kopecksText writes an amount of kopecks as a text with two decimal places.
func kopecksText(kopecks int64) string {
	sign := ""
	if kopecks < 0 {
		sign, kopecks = "-", -kopecks
	}

	return fmt.Sprintf("%s%d.%02d", sign, kopecks/100, kopecks%100)
}

// numberText writes an amount of kopecks as a JSON number with the fewest decimals, as a floating-point number is written.
func numberText(kopecks int64) json.Number {
	text := strings.TrimRight(kopecksText(kopecks), "0")

	return json.Number(strings.TrimSuffix(text, "."))
}

// ready fills in what a control call left out: the currency of every amount, the day, and the total.
func (a *wireAccrual) ready() error {
	if len(a.Date) < len(accrualLayout) {
		return fmt.Errorf("the date %q is not a day", a.Date)
	}

	if _, err := time.Parse(accrualLayout, a.Date[:len(accrualLayout)]); err != nil {
		return fmt.Errorf("the date %q is not a day", a.Date)
	}

	if !slices.Contains(accrualCategories, a.AccruedCategory) {
		return fmt.Errorf("accrued_category is one of %q, got %q", accrualCategories, a.AccruedCategory)
	}

	a.day = a.Date[:len(accrualLayout)]

	var total int64

	for _, m := range a.parts() {
		if m.Currency == "" {
			m.Currency = accrualCurrency
		}

		if kopecks, err := adapterkit.Kopecks(m.Amount); err == nil {
			total += kopecks
		}
	}

	if a.TotalAmount == nil {
		a.TotalAmount = &wireMoney{Amount: kopecksText(total)}
	}

	if a.TotalAmount.Currency == "" {
		a.TotalAmount.Currency = accrualCurrency
	}

	return nil
}

// add keeps the accruals, each with the next number.
func (st *state) addAccruals(list []wireAccrual) error {
	for i := range list {
		if err := list[i].ready(); err != nil {
			return err
		}
	}

	for _, a := range list {
		st.nextAccrual++
		a.AccrualID = st.nextAccrual
		st.accruals = append(st.accruals, a)
	}

	return nil
}

// accrualsOf are the accruals of a day, in the order they were made.
func (st *state) accrualsOf(day string) []wireAccrual {
	return slices.DeleteFunc(slices.Clone(st.accruals), func(a wireAccrual) bool { return a.day != day })
}

// lastID is the `last_id` that goes on after an accrual of a day: it carries the day it was asked with and the moment it was made,
// so that a later request can be refused for another day or for its age.
func (st *state) lastID(day string, after int64) string {
	return strings.Join([]string{"acc", day, strconv.FormatInt(after, 10), strconv.FormatInt(st.now().Unix(), 10)}, "|")
}

var errBadLastID = errors.New("last_id is not one this method gave for this date")

// afterOf reads a `last_id` of a request for the day: the number of the accrual the page goes on after. The `last_id` of another
// day, or of one this method never gave, or one older than 15 minutes, is an error.
func (st *state) afterOf(day, lastID string) (int64, error) {
	parts := strings.Split(lastID, "|")
	if len(parts) != 4 || parts[0] != "acc" || parts[1] != day {
		return 0, errBadLastID
	}

	after, errAfter := strconv.ParseInt(parts[2], 10, 64)
	made, errMade := strconv.ParseInt(parts[3], 10, 64)

	if errAfter != nil || errMade != nil || st.now().Sub(time.Unix(made, 0)) > lastIDLife {
		return 0, errBadLastID
	}

	return after, nil
}

// /v1/finance/accrual/by-day (GetFinanceAccrualByDay): the accruals of one calendar day, a page a request.
func (c *call) accrualsByDay() {
	var req struct {
		Date   string `json:"date"`
		LastID string `json:"last_id"`
	}

	if !c.body(&req) {
		return
	}

	_, err := time.Parse(accrualLayout, req.Date)

	switch {
	case err != nil:
		badRequest(c.w, "date is required, as a day: YYYY-MM-DD")

		return
	case req.Date < earliestAccrualDay:
		badRequest(c.w, "the earliest date is "+earliestAccrualDay)

		return
	}

	var after int64

	if req.LastID != "" {
		if after, err = c.st.afterOf(req.Date, req.LastID); err != nil {
			badRequest(c.w, err.Error())

			return
		}
	}

	size := cmpOr(c.st.accrualPage, defaultAccrualPage)
	rest := slices.DeleteFunc(c.st.accrualsOf(req.Date), func(a wireAccrual) bool { return a.AccrualID <= after })
	out := struct {
		LastID   string        `json:"last_id"`
		Accruals []wireAccrual `json:"accruals"`
	}{Accruals: []wireAccrual{}}

	if len(rest) > size {
		rest = rest[:size]
		out.LastID = c.st.lastID(req.Date, rest[size-1].AccrualID)
	}

	out.Accruals = append(out.Accruals, rest...)

	c.json(http.StatusOK, out)
}

// cmpOr is the value, or the fallback when it is zero.
func cmpOr(value, fallback int) int {
	if value == 0 {
		return fallback
	}

	return value
}

// /v1/finance/accrual/types (GetFinanceAccrualTypes): «Получить справочник начислений»; no request fields.
func (c *call) accrualTypes() {
	types := defaultAccrualTypes
	if c.st.accrualKinds != nil {
		types = c.st.accrualKinds
	}

	c.json(http.StatusOK, map[string]any{"accrual_types": types})
}

// balanceDay reads an end of a period: a day, or the moment of a day as the generated client writes it.
func balanceDay(text string) (time.Time, error) {
	if len(text) < len(accrualLayout) {
		return time.Time{}, errors.New("not a day")
	}

	return time.Parse(accrualLayout, text[:len(accrualLayout)])
}

// /v1/finance/balance (GetFinanceBalanceV1): «Получить отчёт о балансе», «Соответствует разделу Финансы → Баланс». The fake answers
// the part the wyo server reads, `total.accrued`: the sum of the totals of the accruals of the days of the period, both ends
// counted, and the shift a control call gave it. The amount is a number, as the description file types it.
func (c *call) balance() {
	var req struct {
		DateFrom string `json:"date_from"`
		DateTo   string `json:"date_to"`
	}

	if !c.body(&req) {
		return
	}

	from, errFrom := balanceDay(req.DateFrom)
	to, errTo := balanceDay(req.DateTo)

	switch {
	case errFrom != nil || errTo != nil:
		badRequest(c.w, "date_from and date_to are required, as days: YYYY-MM-DD")

		return
	case to.Before(from) || to.Sub(from) >= largestBalancePeriod*24*time.Hour:
		badRequest(c.w, "the period between date_from and date_to is at most "+strconv.Itoa(largestBalancePeriod)+" days, date_to not before date_from")

		return
	}

	total := c.st.balanceShift

	for _, a := range c.st.accruals {
		if a.day >= from.Format(accrualLayout) && a.day <= to.Format(accrualLayout) {
			kopecks, _ := adapterkit.Kopecks(a.TotalAmount.Amount)
			total += kopecks
		}
	}

	c.json(http.StatusOK, map[string]any{"total": map[string]any{
		"accrued": map[string]any{"value": numberText(total), "currency_code": accrualCurrency},
	}})
}
