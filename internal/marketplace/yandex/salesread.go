package yandex

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/yandex/yandexapi"
)

// The three methods of Plan 10, all reading (YSM = .agents/research/yandex-market-sales-and-money-check-2026-12-02.md):
// getOrdersStats (§A2), getReturns and getReturn (§C1). The request goes through the generated client; the answer is read from its
// body here, by the one decoder of this file, for two reasons. The generated types declare every amount as a floating-point number,
// and money is read only as exact kopecks (adapterkit.Money, from a json.Number). And the moments «statusUpdateDate» are written
// «2017-11-21T00:00:00» in the description, with no offset, which the generated type would refuse — and an answer it refuses would
// stop the whole reading (YSM, «Not documented»: the form is checked on the first real account); momentOf reads both forms.

const (
	// statsPage is the largest page of getOrdersStats, 200 orders (PageLimit200).
	statsPage = 200
	// returnsPage is the largest page of getReturns, 100 returns (PageLimit100Truncate).
	returnsPage = 100
	// itemDelivery is the name of the pseudo-item that carries the delivery in an order's items: «Информация о доставке заказа
	// добавляется отдельным элементом в массиве items — параметр offerName со значением Доставка» (YSM A2).
	itemDelivery = "Доставка"
)

// statsOrder is an order of getOrdersStats, the fields the sales read, with the amounts as json.Number.
type statsOrder struct {
	ID          int64             `json:"id"`
	Status      string            `json:"status"`
	UpdatedAt   string            `json:"statusUpdateDate"`
	Fake        bool              `json:"fake"`
	Currency    string            `json:"currency"`
	Items       []statsItem       `json:"items"`
	Commissions []statsCommission `json:"commissions"`
}

type statsItem struct {
	Name      string        `json:"offerName"`
	ShopSku   string        `json:"shopSku"`
	MarketSku int64         `json:"marketSku"`
	Count     int           `json:"count"`
	Service   string        `json:"shopServiceType"`
	Prices    []statsPrice  `json:"prices"`
	Details   []statsDetail `json:"details"`
}

type statsPrice struct {
	Type        string       `json:"type"`
	Total       *json.Number `json:"total"`
	CostPerItem *json.Number `json:"costPerItem"`
}

type statsDetail struct {
	Status string `json:"itemStatus"`
	Count  int    `json:"itemCount"`
}

type statsCommission struct {
	Type   string       `json:"type"`
	Actual *json.Number `json:"actual"`
}

// returnRecord is a return or a refusal before receipt of getReturns and getReturn.
type returnRecord struct {
	ID             int64         `json:"id"`
	OrderID        int64         `json:"orderId"`
	CreatedAt      string        `json:"creationDate"`
	UpdatedAt      string        `json:"updateDate"`
	RefundStatus   string        `json:"refundStatus"`
	ShipmentStatus string        `json:"shipmentStatus"`
	Type           string        `json:"returnType"`
	Amount         *returnAmount `json:"amount"`
	Items          []returnItem  `json:"items"`
}

type returnAmount struct {
	Currency string       `json:"currencyId"`
	Value    *json.Number `json:"value"`
}

type returnItem struct {
	ShopSku   string `json:"shopSku"`
	MarketSku int64  `json:"marketSku"`
	Count     int    `json:"count"`
}

// paging is the part of an answer that names the page that follows.
type paging struct {
	NextPageToken string `json:"nextPageToken"`
}

// answerOf reads an answer of one of the methods that are read into a type of the adapter's own (its caller closes the body): the
// body of a success into out, and a failure into the account's state and a refusal (refusalOf), the level of category named when
// the key lacks it. An answer that is not JSON is the adapter's own refusal, with the method's name.
func answerOf(res *http.Response, method, category string, out any) error {
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	if res.StatusCode != http.StatusOK {
		return refusalOf(res.StatusCode, raw, category)
	}

	if json.Unmarshal(raw, out) != nil {
		return ownRefusal(codeAnswerUnreadable, map[string]any{"method": method})
	}

	return nil
}

// dayOf is a day as the description writes a date (ГГГГ-ММ-ДД) in the form its generated type takes.
func dayOf(at time.Time) openapi_types.Date { return openapi_types.Date{Time: at} }

// shopOrders reads every page of getOrdersStats of a shop.
func (a *Adapter) shopOrders(ctx context.Context, conn marketplace.Conn, shop int64, req yandexapi.GetOrdersStatsRequest) ([]statsOrder, error) {
	client, err := a.client(conn)
	if err != nil {
		return nil, err
	}

	return readPages(func(token *string) ([]statsOrder, *string, error) {
		limit := yandexapi.PageLimit200(statsPage)

		res, err := client.GetOrdersStats(ctx, shop, &yandexapi.GetOrdersStatsParams{PageToken: token, Limit: &limit}, req)
		if err != nil {
			return nil, nil, err
		}
		defer func() { _ = res.Body.Close() }()

		var page struct {
			Result struct {
				Orders []statsOrder `json:"orders"`
				Paging *paging      `json:"paging"`
			} `json:"result"`
		}

		if err := answerOf(res, "getOrdersStats", categoryOrders, &page); err != nil {
			return nil, nil, err
		}

		return page.Result.Orders, tokenOf(page.Result.Paging), nil
	})
}

// shopReturns reads every page of getReturns of a shop, by the days of the returns' update.
func (a *Adapter) shopReturns(ctx context.Context, conn marketplace.Conn, shop int64, from openapi_types.Date, to *openapi_types.Date) ([]returnRecord, error) {
	client, err := a.client(conn)
	if err != nil {
		return nil, err
	}

	return readPages(func(token *string) ([]returnRecord, *string, error) {
		limit := yandexapi.PageLimit100Truncate(returnsPage)

		res, err := client.GetReturns(ctx, shop, &yandexapi.GetReturnsParams{PageToken: token, Limit: &limit, FromDate: &from, ToDate: to})
		if err != nil {
			return nil, nil, err
		}
		defer func() { _ = res.Body.Close() }()

		var page struct {
			Result struct {
				Returns []returnRecord `json:"returns"`
				Paging  *paging        `json:"paging"`
			} `json:"result"`
		}

		if err := answerOf(res, "getReturns", categoryOrders, &page); err != nil {
			return nil, nil, err
		}

		return page.Result.Returns, tokenOf(page.Result.Paging), nil
	})
}

// oneReturn reads getReturn: the return, and false when Яндекс Маркет has none of that number (404, or 400 for a request it
// cannot use), which is no failure for a number a notification named.
func (a *Adapter) oneReturn(ctx context.Context, conn marketplace.Conn, shop, order, id int64) (returnRecord, bool, error) {
	client, err := a.client(conn)
	if err != nil {
		return returnRecord{}, false, err
	}

	res, err := client.GetReturn(ctx, shop, order, id)
	if err != nil {
		return returnRecord{}, false, err
	}

	defer func() { _ = res.Body.Close() }()

	if res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusBadRequest {
		return returnRecord{}, false, nil
	}

	var one struct {
		Result *returnRecord `json:"result"`
	}

	if err := answerOf(res, "getReturn", categoryOrders, &one); err != nil || one.Result == nil {
		if err == nil {
			err = ownRefusal(codeAnswerUnreadable, map[string]any{"method": "getReturn"})
		}

		return returnRecord{}, false, err
	}

	return *one.Result, true, nil
}

// tokenOf is the token of the next page, nil at the last.
func tokenOf(p *paging) *string {
	if p == nil || p.NextPageToken == "" {
		return nil
	}

	return &p.NextPageToken
}

// momentOf reads a moment Яндекс Маркет wrote: «2017-11-21T00:00:00+03:00» (ISO 8601 with an offset), or without an offset, which
// is the cabinet's Moscow time (the description: «Часовой пояс — UTC+03:00 (Москва)»), or a day alone. A text that is none of them
// is the zero moment.
func momentOf(text string) time.Time {
	if at, err := time.Parse(time.RFC3339, text); err == nil {
		return at
	}

	for _, layout := range []string{"2006-01-02T15:04:05", "2006-01-02"} {
		if at, err := time.ParseInLocation(layout, text, moscow); err == nil {
			return at
		}
	}

	return time.Time{}
}

// currencyOf is the ISO code of a currency Яндекс Маркет names: its «RUR» is the rouble (the schema CurrencyType); another is kept
// as it is.
func currencyOf(code string) string {
	if code == "RUR" {
		return marketplace.Rouble
	}

	return code
}
