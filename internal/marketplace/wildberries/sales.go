package wildberries

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/wildberries/wbapi/reports"
)

// salesHistory is how far back Wildberries keeps a sale: «Информация о заказе хранится 90 дней с момента оформления»
// (12-reports.yaml, getV1SupplierSales).
const salesHistory = 90 * 24 * time.Hour

// The first letter of a row's saleID: «S********** — продажа», «R********** — возврат (на склад WB)» (12-reports.yaml, SalesItem).
// Any other letter is not documented.
const (
	prefixSale   = "S"
	prefixReturn = "R"
)

// Sales implements marketplace.SalesReader (GET /api/v1/supplier/sales, the part sales.read). The rows whose lastChangeDate is
// later than dateFrom come, at most about 80 000 a call, oldest change first; the mark is the last row's lastChangeDate in full,
// which is the next dateFrom («используйте полное значение поля lastChangeDate из последней строки ответа на предыдущий
// запрос»), and «если в ответе отдаётся пустой массив [], все продажи и возвраты уже выгружены». An empty mark starts at since,
// in Moscow time. A sale whose amounts Wildberries changes later comes again with its new lastChangeDate, under the same number.
//
// The method has no sandbox («Тестовый токен работает только с песочницей») and needs the category «Статистика»: a test key and
// a key without it read an empty last page, and the account's card says what is not shown. A page whose last row names no change
// date cannot be read on from, so it ends the reading at the mark it was asked from.
func (a *Adapter) Sales(ctx context.Context, conn marketplace.Conn, mark string, since time.Time) (marketplace.SalesPage, error) {
	if conn.Test || conn.Lacks(categoryStatistics) {
		return marketplace.SalesPage{Mark: mark, Done: true}, nil
	}

	client, err := reportsClient(conn, a.origin(hostStatistics))
	if err != nil {
		return marketplace.SalesPage{}, err
	}

	from := mark
	if from == "" {
		from = since.In(moscow).Truncate(time.Second).Format(feedLayout)
	}

	res, err := client.GetV1SupplierSalesWithResponse(ctx, &reports.GetV1SupplierSalesParams{DateFrom: from})
	if err != nil {
		return marketplace.SalesPage{}, err
	}

	if res.StatusCode() != http.StatusOK || res.JSON200 == nil {
		return marketplace.SalesPage{}, RefusalWithWords(res.StatusCode(), res.Body, categoryStatistics)
	}

	rows := *res.JSON200
	if len(rows) == 0 {
		return marketplace.SalesPage{Mark: mark, Done: true}, nil
	}

	amounts, err := amountsOf(res.Body)
	if err != nil {
		return marketplace.SalesPage{}, err
	}

	page := marketplace.SalesPage{Sales: make([]marketplace.Sale, 0, len(rows)), Mark: adapterkit.Value(rows[len(rows)-1].LastChangeDate)}
	if page.Mark == "" {
		page.Mark, page.Done = mark, true
	}

	for i, row := range rows {
		if sale, ok := saleOf(row, amounts[i]); ok {
			page.Sales = append(page.Sales, sale)
		}
	}

	return page, nil
}

// saleOf turns a row into the connector's record, not a row without its own number. One row is one unit of goods. The order's
// number is the row's srid, the number a row of the orders feed and an assembly order's rid carry too («srid равен rid в ответах
// методов сборочных заданий»). The row has no number of the catalogue's size (chrtId), so the product is given by the card's
// number, the barcode and the size, which the wyo server matches to the catalogue. Revenue is «Цена со скидкой продавца, … от
// которой рассчитывается сумма к перечислению продавцу», Payout is «К перечислению продавцу», BuyerPrice is «Фактическая цена с
// учётом всех скидок (к взиманию с покупателя)», each empty when 0 or not exact. A row carries no commission or other charge.
// The status is the letter of the saleID, the only word of its own the row has.
func saleOf(row reports.SalesItem, amounts statisticsAmounts) (marketplace.Sale, bool) {
	id := adapterkit.Value(row.SaleID)
	if id == "" {
		return marketplace.Sale{}, false
	}

	sale := marketplace.Sale{
		Number: id, Kind: marketplace.SaleSold, Order: adapterkit.Value(row.Srid), Card: adapterkit.Number(row.NmId),
		Size: adapterkit.Value(row.TechSize), Barcode: adapterkit.Value(row.Barcode), Article: adapterkit.Value(row.SupplierArticle),
		Units: 1, At: momentOf(adapterkit.Value(row.Date)), Revenue: given(amounts.PriceWithDisc), Payout: given(amounts.ForPay),
		BuyerPrice: given(amounts.FinishedPrice), Currency: sellerCurrency, Status: id[:1],
	}

	switch {
	case strings.HasPrefix(id, prefixSale):
	case strings.HasPrefix(id, prefixReturn):
		sale.Kind = marketplace.SaleReturned
		sale.Revenue, sale.Payout, sale.BuyerPrice = absolute(sale.Revenue), absolute(sale.Payout), absolute(sale.BuyerPrice)
	default:
		// A prefix the file does not name: the row is listed in its letter and counted nowhere.
		sale.Waiting = true
	}

	return sale, true
}
