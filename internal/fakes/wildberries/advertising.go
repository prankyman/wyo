package wildberries

import (
	"cmp"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The advertising of the seller (08-promotion.yaml, host advert-api.wildberries.ru, the category «Продвижение»): three methods that
// only read — the campaigns grouped by type and status (getV1PromotionCount), the list of what each campaign was billed
// (getV1Upd) and the flat statistics per product, day, placement and kind of conversion (getV4Fullstats). Each has a budget of its
// own (budget.go).
//
// What the files say and the fake keeps: the charges' `updSum` is a whole number; `updTime` is the moment of a charge and may be null;
// «Минимальный интервал 1 день, максимальный 31» of the charges, read in the cautious way — a window of at least two days that
// holds at most 31 days, both ends included (a window of one day is refused, a window of 32 days is refused); the statistics' «Максимальный
// период в запросе — 31 день», 1 to 50 campaigns, and only «Для кампаний в статусах 7, 9 и 11»; a row's `sum` is spend only for
// `conversionType` `direct`. What the files do not say: how far back the methods answer — a test chooses the day before which the
// fake refuses (refuse-before), in words of its own, because Wildberries' words are not documented.

const (
	// maxAdvertDays is the most days a window holds, both ends included.
	maxAdvertDays = 31
	// maxAdvertIDs is the most campaigns one request of the statistics names.
	maxAdvertIDs = 50
	// firstAdvertID is the number the fake gives its first campaign; a test never meets a smaller one.
	firstAdvertID = 10000000
	// wordsAdvertTooOld is what the fake says to a window before the day it refuses; Wildberries' own words are not documented.
	wordsAdvertTooOld = "Запрошенный период недоступен"
)

// The statuses of a campaign the file names («-1 — удалена, 4 — готова к запуску, 7 — завершена, 8 — отменена, 9 — активна, 11 — на
// паузе»), and the three the statistics are given for.
var (
	advertStatuses     = []int{-1, 4, 7, 8, 9, 11}
	statisticsStatuses = []int{7, 9, 11}
)

// The values of the fields of the statistics and of the charges (08-promotion.yaml).
var (
	advertPlacements  = []string{"search", "recommendation"}
	advertConversions = []string{"direct", "multicard", "associated"}
	advertPayments    = []string{"Баланс", "Бонусы", "Счёт", "Кэшбэк"}
)

// advertCampaign is a campaign of the seller.
type advertCampaign struct {
	id      int
	name    string
	kind    int
	status  int
	changed time.Time
}

// advertCharge is a charge of a campaign: its day (the day the fake lists it on), the text of its moment — nil when Wildberries writes
// null — and its sum in whole roubles.
type advertCharge struct {
	num      int
	campaign int
	day      string
	at       *string
	sum      int
	payment  string
}

// advertStat is a row of the statistics, its sum in kopecks.
type advertStat struct {
	campaign   int
	nmID       int
	day        string
	placement  string
	conversion string
	kopecks    int64
	views      int
	clicks     int
	toCart     int
	orders     int
	orderSum   int64
}

// advertisingState is the advertising of one key.
type advertisingState struct {
	campaigns    []*advertCampaign
	charges      []*advertCharge
	stats        []*advertStat
	refuseBefore string
	nextCampaign int
	nextCharge   int
}

func (a *advertisingState) campaignOf(id int) *advertCampaign {
	for _, c := range a.campaigns {
		if c.id == id {
			return c
		}
	}

	return nil
}

// addCampaign makes a campaign; a number of 0 takes the next one, a name left empty is made of the number.
func (a *advertisingState) addCampaign(id int, name string, kind, status int, changed time.Time) *advertCampaign {
	if id == 0 {
		a.nextCampaign = max(a.nextCampaign, firstAdvertID-1) + 1
		id = a.nextCampaign
	}

	if name == "" {
		name = "Test campaign " + strconv.Itoa(id)
	}

	c := &advertCampaign{id: id, name: name, kind: kind, status: status, changed: changed}
	a.campaigns = append(a.campaigns, c)

	return c
}

// addCharge gives the charge its number and puts it into the list.
func (a *advertisingState) addCharge(ch *advertCharge) *advertCharge {
	a.nextCharge++
	ch.num = a.nextCharge
	a.charges = append(a.charges, ch)

	return ch
}

// refusesWindow says whether a window that starts on the day is before the day the fake refuses.
func (a *advertisingState) refusesWindow(from string) bool {
	return a.refuseBefore != "" && from < a.refuseBefore
}

// window reads the days of a request and checks them: both are days, the end is not before the start, and at most 31 days lie between,
// both ends included. It gives the days and, when the window is no window, why.
func window(from, to string) (string, string, string) {
	start, errFrom := time.Parse(dayLayout, from)
	end, errTo := time.Parse(dayLayout, to)

	switch {
	case errFrom != nil || errTo != nil:
		return "", "", "the period is two days written YYYY-MM-DD"
	case end.Before(start):
		return "", "", "the end of the period is before its start"
	case int(end.Sub(start).Hours()/24)+1 > maxAdvertDays:
		return "", "", "the period holds more than 31 days"
	}

	return start.Format(dayLayout), end.Format(dayLayout), ""
}

// GET /adv/v1/promotion/count: the campaigns grouped by type and status, each group with its campaigns and their moments of
// change; «adverts» is null when the seller has none.
func (c *call) promotionCount() {
	campaigns := slices.Clone(c.st.advertising.campaigns)
	slices.SortFunc(campaigns, func(x, y *advertCampaign) int {
		return cmp.Or(cmp.Compare(x.kind, y.kind), cmp.Compare(x.status, y.status), cmp.Compare(x.id, y.id))
	})

	type listed struct {
		AdvertID   int    `json:"advertId"`
		ChangeTime string `json:"changeTime"`
	}

	type group struct {
		Type       int      `json:"type"`
		Status     int      `json:"status"`
		Count      int      `json:"count"`
		AdvertList []listed `json:"advert_list"`
	}

	var adverts []*group

	for _, camp := range campaigns {
		if n := len(adverts); n == 0 || adverts[n-1].Type != camp.kind || adverts[n-1].Status != camp.status {
			adverts = append(adverts, &group{Type: camp.kind, Status: camp.status})
		}

		last := adverts[len(adverts)-1]
		last.Count++
		last.AdvertList = append(last.AdvertList, listed{AdvertID: camp.id, ChangeTime: camp.changed.In(moscow).Format(time.RFC3339)})
	}

	c.json(http.StatusOK, map[string]any{"adverts": adverts, "all": len(campaigns)})
}

// textRefusal answers a refusal as plain text, as the list of charges does («Некорректный ID продавца»).
func (c *call) textRefusal(status int, text string) {
	c.w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	c.w.WriteHeader(status)

	_, _ = c.w.Write([]byte(text))
}

// GET /adv/v1/upd: the charges listed on the days of the window, oldest first.
func (c *call) promotionUpd() {
	query := c.r.URL.Query()

	from, to, why := window(query.Get("from"), query.Get("to"))
	if why == "" && from == to {
		why = "the least period is a day: the end is after the start"
	}

	if why != "" {
		c.textRefusal(http.StatusBadRequest, why)

		return
	}

	if c.st.advertising.refusesWindow(from) {
		c.textRefusal(http.StatusBadRequest, wordsAdvertTooOld)

		return
	}

	rows := []map[string]any{}

	for _, ch := range c.st.advertising.charges {
		if ch.day < from || ch.day > to {
			continue
		}

		camp := c.st.advertising.campaignOf(ch.campaign)

		rows = append(rows, map[string]any{
			"updNum": ch.num, "updTime": ch.at, "updSum": ch.sum, "advertId": ch.campaign, "campName": camp.name, "advertType": camp.kind,
			"paymentType": ch.payment, "advertStatus": camp.status,
		})
	}

	c.json(http.StatusOK, rows)
}

// batchError answers a refusal in the shape of StandardizedBatchError, which the statistics use for a 400.
func (c *call) batchError(detail string) {
	c.json(http.StatusBadRequest, map[string]any{
		"detail": detail, "origin": "fake-wildberries", "request_id": "fake-advert-400", "status": http.StatusBadRequest, "title": "bad request",
	})
}

// advertIDs reads the campaigns of a request: a list of numbers divided by commas, 1 to 50 of them.
func advertIDs(text string) ([]int, string) {
	var ids []int

	for part := range strings.SplitSeq(text, ",") {
		id, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			return nil, "Invalid format for parameter advertIds: " + err.Error()
		}

		ids = append(ids, id)
	}

	if len(ids) < 1 || len(ids) > maxAdvertIDs {
		return nil, "advertIds holds 1 to 50 campaigns"
	}

	return ids, ""
}

// GET /api/advert/v4/fullstats: the rows of the campaigns named, whose status allows the statistics, on the days of the window, in the
// order of campaign, day, product, placement and kind.
func (c *call) promotionFullstats() {
	query := c.r.URL.Query()

	ids, why := advertIDs(strings.Join(query["advertIds"], ","))
	if why != "" {
		c.batchError(why)

		return
	}

	from, to, why := window(query.Get("beginDate"), query.Get("endDate"))
	if why != "" {
		c.batchError(why)

		return
	}

	if c.st.advertising.refusesWindow(from) {
		c.batchError(wordsAdvertTooOld)

		return
	}

	var found []*advertStat

	for _, row := range c.st.advertising.stats {
		camp := c.st.advertising.campaignOf(row.campaign)
		if slices.Contains(ids, row.campaign) && slices.Contains(statisticsStatuses, camp.status) && row.day >= from && row.day <= to {
			found = append(found, row)
		}
	}

	slices.SortStableFunc(found, func(x, y *advertStat) int {
		return cmp.Or(cmp.Compare(x.campaign, y.campaign), cmp.Compare(x.day, y.day), cmp.Compare(x.nmID, y.nmID),
			cmp.Compare(x.placement, y.placement), cmp.Compare(x.conversion, y.conversion))
	})

	rows := make([]map[string]any, len(found))
	for i, row := range found {
		rows[i] = row.json()
	}

	c.json(http.StatusOK, map[string]any{"rows": rows})
}

// json is the row as V4FullStatsRow writes it: every field, the sum a number of roubles with its kopecks, which is spend only for a
// row of the kind direct.
func (row *advertStat) json() map[string]any {
	return map[string]any{
		"advertId": row.campaign, "nmId": row.nmID, "date": row.day, "placement": row.placement, "conversionType": row.conversion,
		"currency": "RUB", "views": row.views, "clicks": row.clicks, "ctr": 0, "cpc": 0, "sum": rubles(row.kopecks), "atbs": row.toCart,
		"orders": row.orders, "cr": 0, "shks": row.orders, "sumPrice": rubles(row.orderSum), "canceled": 0,
	}
}
