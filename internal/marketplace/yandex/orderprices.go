package yandex

import (
	"encoding/json"

	"github.com/prankyman/wyo/internal/adapterkit"
)

// linePrice is the price of one unit of an order's line and the currency it is in; the zero value is no price.
type linePrice struct {
	buyer    *int64
	currency string
}

// priceAnswer is the part of a getBusinessOrders answer that holds the lines' prices, with the amounts as json.Number: the
// generated type declares them as floating-point numbers, and money is read only as exact kopecks (adapterkit.Money).
type priceAnswer struct {
	Orders []struct {
		ID    int64 `json:"orderId"`
		Items []struct {
			Count  int `json:"count"`
			Prices *struct {
				Payment  *priceValue `json:"payment"`
				Cashback *priceValue `json:"cashback"`
			} `json:"prices"`
		} `json:"items"`
	} `json:"orders"`
}

type priceValue struct {
	Currency string       `json:"currencyId"`
	Value    *json.Number `json:"value"`
}

// pricesOf reads the lines' prices of an answer of getBusinessOrders: for each order, for each line in the order the answer lists
// them, the buyer's price of one unit. «Стоимость всех единиц товара складывается из параметров payment и cashback», and with
// several units «в параметрах возвращается суммарное значение» (the schema BusinessOrderItemDTO), so the price of one unit is the two
// amounts together divided by the units, the kopeck that does not divide dropped. The coupons («subsidy») are not the buyer's money
// and are not in it. A line with no payment, or an amount that is not an exact amount of kopecks, has no price; so a seller's
// price («Ваша цена») is never given, as the answer holds no field of that name. An answer that cannot be read gives no prices.
func pricesOf(body []byte) map[int64][]linePrice {
	var in priceAnswer
	if json.Unmarshal(body, &in) != nil {
		return nil
	}

	out := make(map[int64][]linePrice, len(in.Orders))

	for _, o := range in.Orders {
		prices := make([]linePrice, len(o.Items))

		for i, it := range o.Items {
			if it.Prices == nil || it.Prices.Payment == nil {
				continue
			}

			paid := adapterkit.Money(it.Prices.Payment.Value)
			if paid == nil {
				continue
			}

			total := *paid

			if c := it.Prices.Cashback; c != nil {
				points := adapterkit.Money(c.Value)
				if points == nil {
					continue
				}

				total += *points
			}

			each := total / int64(max(1, it.Count))
			prices[i] = linePrice{buyer: &each, currency: currencyOf(it.Prices.Payment.Currency)}
		}

		out[o.ID] = prices
	}

	return out
}
