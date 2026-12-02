package ozon

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
)

// The money Ozon writes in its lists of postings and of returns (Plan 10; OSM C and E of
// .agents/research/ozon-sales-and-money-check-2026-12-02.md). The generated client types every amount as a floating-point
// number, and the wyo server never counts money with one (rule of the constitution, principle XIV), so the amounts are read
// from the answer's own text: this file is the ONE place that decodes them, into whole kopecks, and the one place that works out
// what an amount is for the units of a record.
//
// Ozon's financial data of a posting is written in three shapes (OSM C): the lists of FBS postings write `commission` as an
// object and `customer_price` as an object with its text amount and its currency; /v3/posting/fbs/get writes `customer_price`
// as a number, `commission_amount` flat and the currencies as `currency_code`, `customer_currency_code` and
// `commissions_currency_code`; /v3/posting/fbo/list writes `commission` as an object and has no `customer_price`. rawFinanceProduct
// reads all three.

// amount is a money field of an answer as Ozon wrote it: a number, or a text that holds one. It keeps the text, so that nothing
// is rounded on the way in; a null or an empty text is no amount.
type amount string

// UnmarshalJSON keeps the text of a number or of a string.
func (a *amount) UnmarshalJSON(raw []byte) error {
	text := strings.Trim(strings.TrimSpace(string(raw)), `"`)
	if text == "null" {
		text = ""
	}

	*a = amount(text)

	return nil
}

// kopecks is the amount in whole kopecks: nil when it is absent or is not an amount of at most two decimal places.
func (a *amount) kopecks() *int64 {
	if a == nil {
		return nil
	}

	n := json.Number(*a)

	return adapterkit.Money(&n)
}

// customerPrice is `customer_price`: a number in /v3/posting/fbs/get, an object holding the amount's text and its currency in the
// lists of FBS postings.
type customerPrice struct {
	amount   amount
	currency string
}

// UnmarshalJSON reads either shape.
func (c *customerPrice) UnmarshalJSON(raw []byte) error {
	raw = bytes.TrimSpace(raw)

	if len(raw) > 0 && raw[0] == '{' {
		var object struct {
			Amount   *amount `json:"amount"`
			Currency string  `json:"currency"`
		}

		if err := json.Unmarshal(raw, &object); err != nil {
			return err
		}

		if object.Amount != nil {
			c.amount = *object.Amount
		}

		c.currency = object.Currency

		return nil
	}

	return c.amount.UnmarshalJSON(raw)
}

// rawFinanceProduct is one product of `financial_data.products` in any of the three shapes.
type rawFinanceProduct struct {
	ProductID     int64          `json:"product_id"`
	Price         *amount        `json:"price"`
	Payout        *amount        `json:"payout"`
	CustomerPrice *customerPrice `json:"customer_price"`
	// CommissionAmount is the flat commission of /v3/posting/fbs/get; Commission the object of the other lists.
	CommissionAmount *amount `json:"commission_amount"`
	Commission       *struct {
		Amount   *amount `json:"amount"`
		Currency string  `json:"currency"`
	} `json:"commission"`
	CurrencyCode            string `json:"currency_code"`
	CustomerCurrencyCode    string `json:"customer_currency_code"`
	CommissionsCurrencyCode string `json:"commissions_currency_code"`
}

// financeProduct is the money of one product of a posting as the adapter keeps it: whole kopecks as Ozon wrote them, each nil when
// Ozon did not give it. Ozon does not say whether its amounts are for one unit or for the whole line (OSM gap 9): they are read
// as for ONE unit, the cautious reading of the plan (section C), and times() is the only place that multiplies them.
type financeProduct struct {
	Price      *int64
	Payout     *int64
	Commission *int64
	BuyerPrice *int64
	// Currency is the currency of the seller's amounts as Ozon names it, BuyerCurrency that of the buyer's price; each is empty
	// when Ozon names none.
	Currency      string
	BuyerCurrency string
}

// normal makes the product's money. The currency of the seller's amounts is `currency_code` («Валюта ваших цен»), else the
// currency of the commission («Код валюты, в которой рассчитывалась комиссия»); the lists of FBS postings name no other.
func (p rawFinanceProduct) normal() financeProduct {
	out := financeProduct{
		Price: p.Price.kopecks(), Payout: p.Payout.kopecks(), Commission: p.CommissionAmount.kopecks(), BuyerCurrency: p.CustomerCurrencyCode,
	}

	commissionCurrency := p.CommissionsCurrencyCode

	if p.Commission != nil {
		out.Commission, commissionCurrency = p.Commission.Amount.kopecks(), firstOf(p.Commission.Currency, commissionCurrency)
	}

	if p.CustomerPrice != nil {
		out.BuyerPrice, out.BuyerCurrency = p.CustomerPrice.amount.kopecks(), firstOf(p.CustomerPrice.currency, out.BuyerCurrency)
	}

	out.Currency = firstOf(p.CurrencyCode, commissionCurrency)

	return out
}

// currency is the currency of the product's records: the one Ozon names for the seller's amounts, else the rouble. Ozon's cabinet
// keeps its prices in the currency of its settings, which is the rouble unless the seller changed it («Cовпадает с валютой, которая
// установлена в настройках личного кабинета»); a record whose amounts name no currency is taken as in it (not documented what Ozon
// does then). A record never takes the buyer's currency: the buyer's is not the seller's.
func (f financeProduct) currency() string { return firstOf(f.Currency, marketplace.Rouble) }

// buyerPrice is the buyer's price when it is in the currency of the record, nil otherwise: a line and a sale carry one currency.
func (f financeProduct) buyerPrice() *int64 {
	if f.BuyerCurrency != "" && f.BuyerCurrency != f.currency() {
		return nil
	}

	return f.BuyerPrice
}

// rawPosting is a posting of any list of postings as the sales reading takes it: its numbers, its status, the moments, its
// products and the money of them. The list of FBS postings has no usable generated type (its `postings` is left untyped by the
// description file), so its postings are read from the answer's own text with this.
type rawPosting struct {
	PostingNumber string     `json:"posting_number"`
	OrderNumber   string     `json:"order_number"`
	Status        string     `json:"status"`
	InProcessAt   *time.Time `json:"in_process_at"`
	Products      []struct {
		SKU      int64  `json:"sku"`
		OfferID  string `json:"offer_id"`
		Name     string `json:"name"`
		Quantity int64  `json:"quantity"`
	} `json:"products"`
	FinancialData *struct {
		Products []rawFinanceProduct `json:"products"`
	} `json:"financial_data"`
}

// rawPostings is a page of a list of postings.
type rawPostings struct {
	Postings []rawPosting `json:"postings"`
	Cursor   string       `json:"cursor"`
	HasNext  bool         `json:"has_next"`
}

// moneyOf is the money of each product of the posting by its SKU.
func (p rawPosting) moneyOf() map[int64]financeProduct {
	out := map[int64]financeProduct{}

	if p.FinancialData == nil {
		return out
	}

	for _, product := range p.FinancialData.Products {
		out[product.ProductID] = product.normal()
	}

	return out
}

// moneyOfPostings reads the money of every posting of a page of a list, by the posting's number and the product's SKU, from the
// answer's own text; it is how the readings of the orders (whose postings are read with the generated types) get their prices.
func moneyOfPostings(body []byte) (map[string]map[int64]financeProduct, error) {
	var page rawPostings
	if err := json.Unmarshal(body, &page); err != nil {
		return nil, fmt.Errorf("ozon: the financial data of the postings cannot be read: %w", err)
	}

	out := make(map[string]map[int64]financeProduct, len(page.Postings))
	for _, p := range page.Postings {
		out[p.PostingNumber] = p.moneyOf()
	}

	return out, nil
}

// times is an amount for a number of units, nil when the amount is not given or the whole is more than a whole number of kopecks
// can hold: an amount that cannot be kept exactly is not given.
func times(kopecks *int64, units int64) *int64 {
	if kopecks == nil || units < 0 || (units != 0 && (*kopecks > math.MaxInt64/units || *kopecks < math.MinInt64/units)) {
		return nil
	}

	whole := *kopecks * units

	return &whole
}

// commissionKind is the name of the charge of the sales and of the returns: Ozon's «commission» of a product («Размер комиссии за
// товар», «Информация о комиссии»), in the words of the interface's «Комиссия».
const commissionKind = "Комиссия"

// chargesOf is the charges of a record: the commission, when Ozon gives it.
func chargesOf(commission *int64) []marketplace.Amount {
	if commission == nil {
		return nil
	}

	return []marketplace.Amount{{Kind: commissionKind, Kopecks: *commission, Group: marketplace.GroupCommission}}
}
