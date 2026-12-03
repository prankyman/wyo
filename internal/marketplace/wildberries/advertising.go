package wildberries

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/wildberries/wbapi/promotion"
)

// The part advertising.read (Plan 12, section B): what Wildberries charged the seller for advertising, from advert-api.wildberries.ru
// (08-promotion.yaml, read 2026-12-03). Three methods, all of which only read (x-readonly-method: true) and need a token of the
// category «Продвижение»: the campaigns grouped by type and status, the list of what was billed (the money: Wildberries' weekly
// report holds no advertising), and the flat statistics per product and day (which product the money was spent on). Every fact below
// is from that file or from .agents/research/wildberries-sales-and-money-check-2026-12-02.md (section E, «WSM»); what neither says is
// marked «not sourced».

const (
	// advertWindowDays is the most days one reading asks: «Минимальный интервал 1 день, максимальный 31» of the list of charges,
	// «Максимальный период в запросе — 31 день» of the statistics.
	advertWindowDays = 31
	// advertRecentDays is how many recent days are read again every day: whether Wildberries changes a past day's statistics is not
	// documented (WSM E, «Refreshing the totals»).
	advertRecentDays = 7
	// maxAdvertIDs is the most campaigns one request of the statistics names («minItems: 1, maxItems: 50»).
	maxAdvertIDs = 50
	// paymentBonuses and paymentCashback are the sources of a charge that Wildberries pays itself («Бонусы», «Кэшбэк», the file's
	// «Источник списания»): their amount is the bonus part of the charge. Whether the owner counts them as a cost is not documented
	// (WSM E3); they are counted like the rest, as Wildberries bills them.
	paymentBonuses  = "Бонусы"
	paymentCashback = "Кэшбэк"
)

// The statuses of a campaign whose statistics the method gives: «Для кампаний в статусах 7, 9 и 11» (завершена, активна, на паузе).
var statisticsStatuses = []int{7, 9, 11}

var errAdvertWindow = errors.New("the days of a window of advertising are two days, at most 31 apart, the first not after the last")

// advertDays is a window of days of advertising: its first and last day as the caller names them.
type advertDays struct {
	from, to string
	first    time.Time
	last     time.Time
}

// advertDaysOf reads a window of days: both are days, the first is not after the last, and at most 31 days lie in it, both included.
func advertDaysOf(from, to string) (advertDays, error) {
	first, errFrom := time.Parse(dayLayout, from)
	last, errTo := time.Parse(dayLayout, to)

	if errFrom != nil || errTo != nil || last.Before(first) || int(last.Sub(first).Hours()/24)+1 > advertWindowDays {
		return advertDays{}, errAdvertWindow
	}

	return advertDays{from: from, to: to, first: first, last: last}, nil
}

// holds says whether a day (YYYY-MM-DD) is a day of the window.
func (d advertDays) holds(day string) bool { return day >= d.from && day <= d.to }

// askedLast is the last day the list of charges is asked for: the window's own, and the day after it for a window of one day, because
// «Минимальный интервал 1 день» may be read as a first day and a last day that differ. Not sourced: the cautious reading is asked, and
// a charge of the day after is left out (holds).
func (d advertDays) askedLast() time.Time {
	if d.first.Equal(d.last) {
		return d.last.AddDate(0, 0, 1)
	}

	return d.last
}

// spendKey tells the rows of the statistics that are one product's spend of one campaign on one day.
type spendKey struct {
	campaign, day, card, currency string
}

// statKey tells the rows of the statistics that are one product's numbers of one campaign on one day.
type statKey struct {
	campaign, day, card, currency string
}

// statNumbers are a product's numbers of a campaign and day, the direct rows of every placement added up.
type statNumbers struct {
	shows, clicks, toCart, orders, orderSum int64
}

// advertReading is the window being made of the answers of the three methods.
type advertReading struct {
	days       advertDays
	campaigns  map[string]*marketplace.Campaign
	billed     []marketplace.Spend
	attributed map[spendKey]int64
	stats      map[statKey]*statNumbers
}

// campaign is the campaign of a number the window names; one with no number is none (a charge that names no campaign).
func (r *advertReading) campaign(number string) *marketplace.Campaign {
	if number == "" {
		return &marketplace.Campaign{}
	}

	if r.campaigns[number] == nil {
		r.campaigns[number] = &marketplace.Campaign{Number: number}
	}

	return r.campaigns[number]
}

// window is what the readings made: the campaigns by their numbers, the billed spend as the list gave it, the attributed spend by
// campaign, day and product, and both spans — the window's days whole, because every day the methods were asked for is given whole,
// charges and statistics alike.
func (r *advertReading) window() marketplace.AdvertisingWindow {
	out := marketplace.AdvertisingWindow{Spend: r.billed}

	for _, c := range r.campaigns {
		out.Campaigns = append(out.Campaigns, *c)
	}

	slices.SortFunc(out.Campaigns, func(x, y marketplace.Campaign) int { return compareNumbers(x.Number, y.Number) })

	keys := make([]spendKey, 0, len(r.attributed))
	for key := range r.attributed {
		keys = append(keys, key)
	}

	slices.SortFunc(keys, func(x, y spendKey) int {
		return cmp.Or(compareNumbers(x.campaign, y.campaign), strings.Compare(x.day, y.day), compareNumbers(x.card, y.card), strings.Compare(x.currency, y.currency))
	})

	for _, key := range keys {
		out.Spend = append(out.Spend, marketplace.Spend{
			Role: marketplace.SpendAttributed, Campaign: key.campaign, Day: key.day, Card: key.card, Kopecks: r.attributed[key], Currency: key.currency,
		})
	}

	span := marketplace.DaySpan{From: r.days.from, To: r.days.to}
	out.Spans = []marketplace.SpendSpan{{DaySpan: span, Role: marketplace.SpendBilled}, {DaySpan: span, Role: marketplace.SpendAttributed}}
	out.Stats, out.StatSpans = r.statistics(), []marketplace.StatSpan{{DaySpan: span}}

	return out
}

// statistics are the rows of the statistics of the window, by campaign, day and product: each number as Wildberries gave it, added
// over the placements, never worked out. A row of nothing at all is not one.
func (r *advertReading) statistics() []marketplace.Stat {
	keys := make([]statKey, 0, len(r.stats))
	for key := range r.stats {
		keys = append(keys, key)
	}

	slices.SortFunc(keys, func(x, y statKey) int {
		return cmp.Or(compareNumbers(x.campaign, y.campaign), strings.Compare(x.day, y.day), compareNumbers(x.card, y.card), strings.Compare(x.currency, y.currency))
	})

	var out []marketplace.Stat

	for _, key := range keys {
		n := *r.stats[key]
		if n == (statNumbers{}) {
			continue
		}

		out = append(out, marketplace.Stat{
			Campaign: key.campaign, Day: key.day, Card: key.card, Shows: &n.shows, Clicks: &n.clicks, ToCart: &n.toCart, Orders: &n.orders,
			OrderSum: &n.orderSum, Currency: key.currency,
		})
	}

	return out
}

// compareNumbers orders two numbers written as text: the shorter is the smaller, else by their digits.
func compareNumbers(x, y string) int {
	return cmp.Or(cmp.Compare(len(x), len(y)), strings.Compare(x, y))
}

// Advertising implements marketplace.AdvertisingReader: the days from to to (both included, at most 31). A test key and a key without
// «Продвижение» read an empty window and ask nobody: the account's card says what is not shown. The list of charges is asked first,
// then the campaigns, then the statistics of the campaigns whose status allows them, fifty at a time.
func (a *Adapter) Advertising(ctx context.Context, conn marketplace.Conn, from, to string) (marketplace.AdvertisingWindow, error) {
	if conn.Test || conn.Lacks(categoryPromotion) {
		return marketplace.AdvertisingWindow{}, nil
	}

	days, err := advertDaysOf(from, to)
	if err != nil {
		return marketplace.AdvertisingWindow{}, err
	}

	client, err := promotionClient(conn, a.origin(hostPromotion))
	if err != nil {
		return marketplace.AdvertisingWindow{}, err
	}

	reading := &advertReading{
		days: days, campaigns: map[string]*marketplace.Campaign{}, attributed: map[spendKey]int64{}, stats: map[statKey]*statNumbers{},
	}

	if err := reading.readCharges(ctx, client); err != nil {
		return marketplace.AdvertisingWindow{}, err
	}

	ids, err := statisticsCampaigns(ctx, client)
	if err != nil {
		return marketplace.AdvertisingWindow{}, err
	}

	err = adapterkit.EachPart(ids, maxAdvertIDs, func(part []int64) error { return reading.readStatistics(ctx, client, part) })
	if err != nil {
		return marketplace.AdvertisingWindow{}, err
	}

	return reading.window(), nil
}

// windowRefusal is the refusal of a method that was asked a window. The request's own days were checked before it left, so a 400 can
// only be Wildberries refusing the days asked for: it ends the history, in Wildberries' own words. How Wildberries words a refusal for
// age is not documented (WSM E: how far back the methods answer is «Not documented»); this reading is not sourced, and the account's
// card shows Wildberries' words for the person to judge. Any other answer is the refusal of every other reading.
func windowRefusal(status int, body []byte) *marketplace.Refusal {
	if status != http.StatusBadRequest {
		return RefusalWithWords(status, body, categoryPromotion)
	}

	_, text := (&Adapter{}).ErrorOf(status, body)

	return &marketplace.Refusal{Code: marketplace.AdvertisingTooOld, Status: status, Params: map[string]any{"text": adapterkit.Cut(text)}}
}

// readCharges reads the list of what was billed (GET /adv/v1/upd). A row is one charge of one campaign: `updSum` «Выставленная сумма»
// is a whole number whose unit the file does not write (not sourced); the cautious reading is roubles, as the file words its other
// amounts «в базовых единицах валюты профиля продавца». The day of a charge is the Moscow day of `updTime`, «Время списания»; a row whose
// `updTime` is null (the file's own example has one) cannot be put on a day, so its money is kept on the window's last day (not
// sourced: the day is Wildberries' unknown). A charge on a day outside the window cannot be given whole with the window and is left
// out; a charge of nothing holds no money; a charge below nothing is not documented, so it is an error and not a guess.
func (r *advertReading) readCharges(ctx context.Context, client *promotion.ClientWithResponses) error {
	res, err := client.GetV1UpdWithResponse(ctx, &promotion.GetV1UpdParams{
		From: openapi_types.Date{Time: r.days.first}, To: openapi_types.Date{Time: r.days.askedLast()},
	})
	if err != nil {
		return err
	}

	if res.StatusCode() != http.StatusOK || res.JSON200 == nil {
		return windowRefusal(res.StatusCode(), res.Body)
	}

	for _, row := range *res.JSON200 {
		day, err := r.chargeDay(adapterkit.Value(row.UpdTime), row.UpdTime == nil)
		if err != nil {
			return err
		}

		sum := adapterkit.Value(row.UpdSum)

		kopecks, err := adapterkit.Kopecks(strconv.Itoa(sum))
		if err != nil || sum < 0 {
			return fmt.Errorf("the charge %s of the campaign %s is not an amount of money: %d", adapterkit.Number(row.UpdNum), adapterkit.Number(row.AdvertId), sum)
		}

		if !r.days.holds(day) {
			continue
		}

		campaign := r.campaign(adapterkit.Number(row.AdvertId))
		campaign.Name = cmp.Or(campaign.Name, adapterkit.Value(row.CampName))
		campaign.Kind = cmp.Or(campaign.Kind, adapterkit.Number(row.AdvertType))

		if kopecks == 0 {
			continue
		}

		spend := marketplace.Spend{
			Role: marketplace.SpendBilled, Campaign: campaign.Number, Day: day, Kopecks: kopecks, Currency: sellerCurrency,
		}

		if payment := strings.TrimSpace(adapterkit.Value(row.PaymentType)); strings.EqualFold(payment, paymentBonuses) || strings.EqualFold(payment, paymentCashback) {
			spend.Bonus = kopecks
		}

		r.billed = append(r.billed, spend)
	}

	return nil
}

// chargeDay is the day a charge is on: the Moscow day of its time, or the window's last day for a time Wildberries writes as null.
func (r *advertReading) chargeDay(text string, none bool) (string, error) {
	if none {
		return r.days.to, nil
	}

	at, err := time.Parse(time.RFC3339, text)
	if err != nil {
		return "", fmt.Errorf("the time of a charge, %q, is not a moment written as RFC 3339: %w", text, err)
	}

	return at.In(moscow).Format(dayLayout), nil
}

// statisticsCampaigns lists the campaigns of the seller whose status allows their statistics (GET /adv/v1/promotion/count), by their
// numbers, each once. A seller with no campaign answers a null list.
func statisticsCampaigns(ctx context.Context, client *promotion.ClientWithResponses) ([]int64, error) {
	res, err := client.GetV1PromotionCountWithResponse(ctx)
	if err != nil {
		return nil, err
	}

	if res.StatusCode() != http.StatusOK || res.JSON200 == nil {
		return nil, RefusalWithWords(res.StatusCode(), res.Body, categoryPromotion)
	}

	var ids []int64

	for _, group := range adapterkit.Value(res.JSON200.Adverts) {
		if !slices.Contains(statisticsStatuses, adapterkit.Value(group.Status)) {
			continue
		}

		for _, campaign := range adapterkit.Value(group.AdvertList) {
			if campaign.AdvertId != nil {
				ids = append(ids, int64(*campaign.AdvertId))
			}
		}
	}

	slices.Sort(ids)

	return slices.Compact(ids), nil
}

// statisticsSums are the `sum` (spend) and `sumPrice` (the sum of the orders) fields of the rows of an answer of the statistics, read
// as the text Wildberries wrote them: the generated type declares them floating-point numbers, and an amount of money is never read
// through one.
type statisticsSums struct {
	Rows []struct {
		Sum      *json.Number `json:"sum"`
		SumPrice *json.Number `json:"sumPrice"`
	} `json:"rows"`
}

// readStatistics reads the statistics of some campaigns (GET /api/advert/v4/fullstats). A product's spend of a campaign on a day is the
// sum of its rows of the kind `direct` (any placement): `sum` is «Только для "conversionType":"direct"», so the rows of `multicard` and
// `associated`, which are orders of other products, are not spend and are ignored. The product is the card's number `nmId`, as in the
// sales. A row on a day outside the window is left out; an amount that cannot be read exactly or lies below nothing is an error.
func (r *advertReading) readStatistics(ctx context.Context, client *promotion.ClientWithResponses, ids []int64) error {
	res, err := client.GetV4FullstatsWithResponse(ctx, &promotion.GetV4FullstatsParams{
		AdvertIds: ids, BeginDate: openapi_types.Date{Time: r.days.first}, EndDate: openapi_types.Date{Time: r.days.last},
	})
	if err != nil {
		return err
	}

	if res.StatusCode() != http.StatusOK || res.JSON200 == nil {
		return windowRefusal(res.StatusCode(), res.Body)
	}

	var sums statisticsSums
	if err := json.Unmarshal(res.Body, &sums); err != nil || len(sums.Rows) != len(res.JSON200.Rows) {
		return errors.New("the rows of the statistics cannot be matched to their sums")
	}

	for i, row := range res.JSON200.Rows {
		day := row.Date.Format(dayLayout)
		if !r.days.holds(day) {
			continue
		}

		campaign := r.campaign(strconv.FormatInt(row.AdvertId, 10))

		if row.ConversionType != promotion.Direct {
			continue
		}

		if err := r.addNumbers(campaign.Number, day, row, sums.Rows[i].SumPrice); err != nil {
			return err
		}

		if sums.Rows[i].Sum == nil {
			continue
		}

		kopecks, err := adapterkit.Kopecks(sums.Rows[i].Sum.String())
		if err != nil || kopecks < 0 {
			return fmt.Errorf("the spend of the card %d of the campaign %s on %s is not an amount of money: %s", row.NmId, campaign.Number, day, sums.Rows[i].Sum)
		}

		if kopecks > 0 {
			r.attributed[spendKey{campaign: campaign.Number, day: day, card: strconv.FormatInt(row.NmId, 10), currency: currencyNamed(row.Currency)}] += kopecks
		}
	}

	return nil
}

// addNumbers adds the statistics of a direct row — the shows, clicks, additions to the cart and orders as Wildberries counts them and
// the sum of the orders, `sumPrice` — to the product's numbers of its campaign and day (Plan 13, section I). The orders are `orders`,
// «Количество заказов»; `shks`, the ordered pieces, is not read. A number below nothing and a sum that is no amount are errors and not
// guesses; a row that gives no sum adds no sum.
func (r *advertReading) addNumbers(campaign, day string, row promotion.V4FullStatsRow, sumPrice *json.Number) error {
	var orderSum int64

	if sumPrice != nil {
		kopecks, err := adapterkit.Kopecks(sumPrice.String())
		if err != nil || kopecks < 0 {
			return fmt.Errorf("the sum of the orders of the card %d of the campaign %s on %s is not an amount of money: %s", row.NmId, campaign, day, sumPrice)
		}

		orderSum = kopecks
	}

	if row.Views < 0 || row.Clicks < 0 || row.Atbs < 0 || row.Orders < 0 {
		return fmt.Errorf("the statistics of the card %d of the campaign %s on %s hold a number below nothing", row.NmId, campaign, day)
	}

	key := statKey{campaign: campaign, day: day, card: strconv.FormatInt(row.NmId, 10), currency: currencyNamed(row.Currency)}
	if r.stats[key] == nil {
		r.stats[key] = &statNumbers{}
	}

	n := r.stats[key]
	n.shows += row.Views
	n.clicks += row.Clicks
	n.toCart += int64(row.Atbs)
	n.orders += int64(row.Orders)
	n.orderSum += orderSum

	return nil
}
