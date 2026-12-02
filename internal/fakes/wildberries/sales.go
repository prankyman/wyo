package wildberries

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// saleRow is a row of the sales list (GET /api/v1/supplier/sales, 12-reports.yaml, SalesItem): «1 строка = 1 заказ = 1
// сборочное задание = 1 единица товара». A sale's saleID starts with S, a return's with R. The amounts are kept in kopecks.
type saleRow struct {
	saleID        string
	srid          string
	gNumber       string
	date          time.Time
	lastChange    time.Time
	warehouseName string
	warehouseType string
	article       string
	nmID          int
	barcode       string
	techSize      string
	totalPrice    int64
	priceWithDisc int64
	finishedPrice int64
	forPay        int64
	returned      bool // a sale a return was made of
}

func (row *saleRow) when() time.Time    { return row.date }
func (row *saleRow) changed() time.Time { return row.lastChange.Truncate(time.Second) }

// rubles writes an amount of kopecks as Wildberries writes an amount of roubles in its examples («1284.01», «1145», «1284.1»):
// a decimal number without trailing zeros, and never a floating-point rounding of it.
func rubles(kopecks int64) json.Number {
	sign := ""
	if kopecks < 0 {
		sign, kopecks = "-", -kopecks
	}

	whole, fraction := kopecks/100, kopecks%100

	switch {
	case fraction == 0:
		return json.Number(fmt.Sprintf("%s%d", sign, whole))
	case fraction%10 == 0:
		return json.Number(fmt.Sprintf("%s%d.%d", sign, whole, fraction/10))
	}

	return json.Number(fmt.Sprintf("%s%d.%02d", sign, whole, fraction))
}

func (row *saleRow) json() map[string]any {
	return map[string]any{
		"date": row.date.In(moscow).Format(feedLayout), "lastChangeDate": row.changed().In(moscow).Format(feedLayout),
		"warehouseName": row.warehouseName, "warehouseType": row.warehouseType, "countryName": "Россия",
		"oblastOkrugName": "Центральный федеральный округ", "regionName": "Московская", "supplierArticle": row.article,
		"nmId": row.nmID, "barcode": row.barcode, "category": "Test category", "subject": "Test subject", "brand": "Test brand",
		"techSize": row.techSize, "incomeID": 0, "isSupply": false, "isRealization": true, "totalPrice": rubles(row.totalPrice),
		"discountPercent": 10, "spp": 5, "paymentSaleAmount": 0, "forPay": rubles(row.forPay), "finishedPrice": rubles(row.finishedPrice),
		"priceWithDisc": rubles(row.priceWithDisc), "saleID": row.saleID, "sticker": "", "gNumber": row.gNumber, "srid": row.srid,
	}
}

// GET /api/v1/supplier/sales?dateFrom=&flag=: the sales and the returns, one row for one unit, read as the orders feed is
// (statisticsPage): at most the page's rows, oldest change first, the next request naming the last row's lastChangeDate in
// full, an empty array at the end.
func (c *call) salesList() {
	rows, ok := statisticsPage(c, c.st.sales, c.s.salesPage())
	if !ok {
		return
	}

	out := make([]map[string]any, len(rows))
	for i, row := range rows {
		out[i] = row.json()
	}

	c.json(http.StatusOK, out)
}

// salesPage is how many rows one answer of the sales list holds: Wildberries' 80 000 unless a test asks for fewer.
func (s *Server) salesPage() int {
	if s.opts.SalesPage > 0 {
		return s.opts.SalesPage
	}

	return maxFeedRows
}

// saleOf finds a row of the sales list by its saleID.
func (st *state) saleOf(id string) *saleRow {
	for _, row := range st.sales {
		if row.saleID == id {
			return row
		}
	}

	return nil
}

// newSaleID makes the number of a sale (prefix S) or of a return (prefix R): the letter and ten digits, as «S9993700024».
func (st *state) newSaleID(prefix string) string {
	st.nextSale++

	return fmt.Sprintf("%s%010d", prefix, st.nextSale)
}
