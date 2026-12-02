package wildberries

import (
	"net/http"
	"sort"
	"time"
)

const (
	maxFeedRows       = 80000
	feedLayout        = "2006-01-02T15:04:05"
	warehouseOfSeller = "Склад продавца"
	warehouseOfWB     = "Склад WB"
)

// dateFrom reads the moment of the statistics' dateFrom: RFC3339, or a date with or without a time, which then is Moscow
// time ([REP]: «Время передаётся в часовом поясе Москва (UTC+3)»; the examples are 2019-06-20, 2019-06-20T23:59:59 and
// 2019-06-20T00:00:00.12345).
func dateFrom(text string) (time.Time, bool) {
	if t, err := time.Parse(time.RFC3339, text); err == nil {
		return t, true
	}

	for _, layout := range []string{"2006-01-02T15:04:05.999999999", feedLayout, "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, text, moscow); err == nil {
			return t, true
		}
	}

	return time.Time{}, false
}

// changed is the row's lastChangeDate as it is written: in whole seconds, as Wildberries writes it ([REP], the examples of
// lastChangeDate). The feed is filtered and ordered by this moment, so the written value named in full as the next
// dateFrom is never earlier than the row itself.
func (row *feedRow) changed() time.Time { return row.lastChange.Truncate(time.Second) }

func (row *feedRow) json() map[string]any {
	cancelDate := "0001-01-01T00:00:00"
	if row.cancelled {
		cancelDate = row.cancelDate.In(moscow).Format(feedLayout)
	}

	region := row.region
	if region == "" {
		region = "Московская"
	}

	return map[string]any{
		"srid": row.srid, "gNumber": row.gNumber, "date": row.date.In(moscow).Format(feedLayout),
		"lastChangeDate": row.changed().In(moscow).Format(feedLayout), "warehouseName": row.warehouseName,
		"warehouseType": row.warehouseType, "supplierArticle": row.article, "nmId": row.nmID, "barcode": row.barcode,
		"category": "Test category", "subject": "Test subject", "brand": "Test brand", "techSize": "0",
		"incomeID": 0, "isSupply": false, "isRealization": true, "totalPrice": 1000, "discountPercent": 10, "spp": 5,
		"finishedPrice": rubles(row.finishedPrice), "priceWithDisc": rubles(row.priceWithDisc), "isCancel": row.cancelled, "cancelDate": cancelDate, "sticker": "",
		"countryName": "Россия", "oblastOkrugName": "Центральный федеральный округ", "regionName": region,
	}
}

// stamped is a row of a statistics list (the orders feed, the sales list): it has the moment it is dated by and the moment it
// was last changed at.
type stamped interface {
	when() time.Time
	changed() time.Time
}

func (row *feedRow) when() time.Time { return row.date }

// statisticsPage is the one reading of the statistics lists' dateFrom and flag. Without flag (or flag=0) it gives the rows whose
// lastChangeDate is later than dateFrom, at most `most`, oldest change first; the next request names the last row's
// lastChangeDate in full, and an empty array means everything was read. With flag=1 it gives the rows of the day of dateFrom.
// A request that cannot be read is answered 400 here and false is given.
func statisticsPage[R stamped](c *call, all []R, most int) ([]R, bool) {
	text := c.r.URL.Query().Get("dateFrom")
	if text == "" {
		c.json(http.StatusBadRequest, map[string]any{"errors": []string{"dateFrom: field required"}})

		return nil, false
	}

	from, ok := dateFrom(text)
	if !ok {
		c.json(http.StatusBadRequest, map[string]any{"errors": "dateFrom: Value not validated"})

		return nil, false
	}

	byDay := c.r.URL.Query().Get("flag") == "1"
	day := from.In(moscow).Format("2006-01-02")

	var rows []R

	for _, row := range all {
		switch {
		case byDay && row.when().In(moscow).Format("2006-01-02") == day:
			rows = append(rows, row)
		case !byDay && row.changed().After(from):
			rows = append(rows, row)
		}
	}

	sort.SliceStable(rows, func(i, j int) bool { return rows[i].changed().Before(rows[j].changed()) })

	if len(rows) > most {
		rows = rows[:most]
	}

	return rows, true
}

// GET /api/v1/supplier/orders?dateFrom=&flag=: the orders of every scheme, one row for one unit (see statisticsPage).
func (c *call) feedOrders() {
	rows, ok := statisticsPage(c, c.st.feed, maxFeedRows)
	if !ok {
		return
	}

	out := make([]map[string]any, len(rows))
	for i, row := range rows {
		out[i] = row.json()
	}

	c.json(http.StatusOK, out)
}
