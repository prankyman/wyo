package wildberries

import (
	"encoding/json"
	"strconv"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
)

// statisticsAmounts are the money fields of one row of the statistics lists (the sales list and the orders feed,
// 12-reports.yaml), read as the text Wildberries wrote them: the generated types declare them as floating-point numbers, and an
// amount of money is never read through one. They are in roubles with at most two decimal places.
type statisticsAmounts struct {
	ForPay        *json.Number `json:"forPay"`
	FinishedPrice *json.Number `json:"finishedPrice"`
	PriceWithDisc *json.Number `json:"priceWithDisc"`
}

// amountsOf reads the money fields of every row of an answer's body, in the rows' order: the one reading of the statistics'
// money, so that the rows of the generated types and their amounts are matched by their place.
func amountsOf(body []byte) ([]statisticsAmounts, error) {
	var rows []statisticsAmounts

	if err := json.Unmarshal(body, &rows); err != nil {
		return nil, err
	}

	return rows, nil
}

// given is an amount of roubles as whole kopecks, nil when the amount is absent, is not an amount that can be read exactly or
// is 0: Wildberries writes 0 for an amount it has not filled in yet («Поля finishedPrice, priceWithDisc, forPay могут
// временно иметь значение 0», 12-reports.yaml), which is no price and no payout of nothing.
func given(n *json.Number) *int64 {
	kopecks := adapterkit.Money(n)
	if kopecks == nil || *kopecks == 0 {
		return nil
	}

	return kopecks
}

// absolute is an amount without its sign: a return takes back what the sale gave, whatever sign Wildberries writes the
// return's amounts with (not documented).
func absolute(kopecks *int64) *int64 {
	if kopecks == nil || *kopecks >= 0 {
		return kopecks
	}

	positive := -*kopecks

	return &positive
}

// sellerCurrency is the currency of the statistics' amounts: the rows name none, and their amounts are the seller's («возможны
// округления цен из-за конвертации валют», 12-reports.yaml). A seller of another country is outside the first release.
const sellerCurrency = marketplace.Rouble

// roubleCode is the rouble's number in ISO 4217, which Wildberries' orders give as their currency code.
const roubleCode = 643

// kopecksOf is an amount of an assembly order, which Wildberries gives as a whole number «умноженная на 100» (kopecks), nil
// when the order gives none or gives 0.
func kopecksOf(amount *int) *int64 {
	if amount == nil || *amount <= 0 {
		return nil
	}

	kopecks := int64(*amount)

	return &kopecks
}

// currencyOf is the currency of an assembly order's amounts from its «Код валюты продажи»: RUB for the rouble, any other
// code as its number, empty when the order names none.
func currencyOf(code *int) string {
	switch {
	case code == nil || *code == 0:
		return ""
	case *code == roubleCode:
		return marketplace.Rouble
	}

	return strconv.Itoa(*code)
}

// currencyNamed is the currency a row of a money list names: the rouble when it names none or names RUB, else the code as written.
func currencyNamed(code string) string {
	if code == "" || code == "RUB" {
		return marketplace.Rouble
	}

	return code
}

// withPrices gives a line its prices and the currency they are in, when one of the prices is given.
func withPrices(line marketplace.Line, buyer, seller *int64, currency string) marketplace.Line {
	if buyer == nil && seller == nil {
		return line
	}

	line.BuyerPrice, line.SellerPrice, line.Currency = buyer, seller, currency

	return line
}
