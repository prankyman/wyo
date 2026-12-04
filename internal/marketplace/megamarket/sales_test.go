package megamarket_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/megamarket"
)

// The two adapter parts of the sales: the quick reading and the history's windows.
var (
	_ marketplace.SalesReader       = (*megamarket.Adapter)(nil)
	_ marketplace.SalesWindowReader = (*megamarket.Adapter)(nil)
)

// salesSearchBody is the part of an order/search request the sales tests read from the fake's call log.
type salesSearchBody struct {
	Data struct {
		DateFrom       string   `json:"dateFrom"`
		DateTo         string   `json:"dateTo"`
		Statuses       []string `json:"statuses"`
		ProcessSchemes []struct {
			Scheme string `json:"scheme"`
		} `json:"processSchemes"`
	} `json:"data"`
}

// salesLot is one lot of a shipment made for a sales test: the article and the goods number of the catalogue's cards, the lot's
// price and the price the buyer paid with the loyalty, and its own status.
func salesLot(article string, goods, price, final int, status string, more map[string]any) map[string]any {
	l := lot(article, goods, status)
	l["price"], l["finalPrice"] = price, final

	for name, value := range more {
		l[name] = value
	}

	return l
}

// delivered makes a delivered DBS shipment at the fake: the lots, and the delivery's price when it is above 0.
func (r *rig) delivered(t *testing.T, key marketplace.Key, delivery int, lots ...map[string]any) string {
	t.Helper()

	return r.shipment(t, key, map[string]any{"status": "DELIVERED", "items": lots, "deliveryPrice": delivery})
}

// salesOf reads the quick reading once from the mark and gives the page.
func (r *rig) salesOf(t *testing.T, key marketplace.Key, mark string) marketplace.SalesPage {
	t.Helper()

	page, err := r.adapter.Sales(t.Context(), r.conn(t, key), mark, r.kit.Clock.Now().Add(-time.Hour))
	if err != nil {
		t.Fatalf("Sales: %v", err)
	}

	if !page.Done {
		t.Fatalf("the reading gave a page that is not the last: %+v", page)
	}

	return page
}

// amount writes an amount of kopecks the way the tests compare them; nil is «nil».
func amount(p *int64) string {
	if p == nil {
		return "nil"
	}

	return strconv.FormatInt(*p, 10)
}

// shown writes the amounts a record only shows, as «words=kopecks», in the order they were given.
func shown(list []marketplace.Amount) string {
	parts := make([]string, len(list))
	for i, a := range list {
		parts[i] = fmt.Sprintf("%s=%d", a.Kind, a.Kopecks)
	}

	return strings.Join(parts, "; ")
}

// numbersOfGet are the shipment numbers each order/get of the token named, in order.
func (r *rig) numbersOfGet(t *testing.T, key marketplace.Key) [][]string {
	t.Helper()

	var parts [][]string

	for _, c := range r.calls(t, key, "/order/get") {
		body := decodeCall[struct {
			Data struct {
				Shipments []string `json:"shipments"`
			} `json:"data"`
		}](t, c)
		parts = append(parts, body.Data.Shipments)
	}

	return parts
}

func TestMegamarketClaimsTheSalesAndReadsAYearOfThem(t *testing.T) {
	t.Parallel()

	d := newRig(t).adapter.Describe()

	if !d.Supports(marketplace.SalesRead) || d.SalesHistory != 365*24*time.Hour {
		t.Fatalf("sales.read claimed: %v, history %v; want it claimed and 365 days", d.Supports(marketplace.SalesRead), d.SalesHistory)
	}

	if d.Supports(marketplace.SalesNamed) {
		t.Fatal("Мегамаркет sends no notification that names a sale, so sales.named is not claimed")
	}
}

func TestADeliveredShipmentIsOneRecordForEachProductWithItsUnitsAndTheMoneyAsGiven(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	spasibo := []map[string]any{{"discountType": "SPASIBO", "discountDescription": "Оплата баллами Спасибо", "discountAmount": 50}}
	number := r.delivered(t, key, 300,
		salesLot("ART-2", 1002, 700, 700, "DELIVERED", map[string]any{"statusDate": "2026-11-17T09:00:00+03:00"}),
		salesLot("ART-1", 1001, 500, 450, "DELIVERED", map[string]any{"statusDate": "2026-11-17T10:00:00+03:00", "discounts": spasibo}),
		salesLot("ART-1", 1001, 500, 470, "DELIVERED", map[string]any{
			"statusDate": "2026-11-17T11:00:00+03:00",
			"discounts":  []map[string]any{{"discountType": "SPASIBO", "discountDescription": "Оплата баллами Спасибо", "discountAmount": 30}},
			"priceAdjustments": []map[string]any{
				{"priceAdjustmentType": "SELLER", "priceAdjustmentDescription": "Скидка продавца", "priceAdjustmentAmount": 20},
			},
		}),
	)

	page := r.salesOf(t, key, "")

	type want struct {
		number, product, card, name, at, revenue, buyer, shown string
		units                                                  int
	}

	wants := []want{
		{
			number: number + "/ART-1", product: "ART-1", card: "1001", name: "Товар ART-1", units: 2, at: "2026-11-17T11:00:00+03:00",
			revenue: "100000", buyer: "92000",
			shown: "Оплата баллами Спасибо=8000; Скидка продавца=2000; Доставка, оплаченная покупателем=30000",
		},
		{
			number: number + "/ART-2", product: "ART-2", card: "1002", name: "Товар ART-2", units: 1, at: "2026-11-17T09:00:00+03:00",
			revenue: "70000", buyer: "70000", shown: "",
		},
	}

	if len(page.Sales) != len(wants) {
		t.Fatalf("%d records, want %d: %+v", len(page.Sales), len(wants), page.Sales)
	}

	for i, w := range wants {
		got := page.Sales[i]

		if got.Number != w.number || got.Kind != marketplace.SaleSold || got.Order != number || got.Product != w.product || got.Article != w.product ||
			got.Card != w.card || got.Name != w.name || got.Units != w.units || got.Currency != "RUB" || got.Status != "DELIVERED" ||
			got.Test || got.Waiting || got.DayOnly {
			t.Errorf("record %d is %+v, want %+v", i, got, w)
		}

		if got.At.Format(time.RFC3339) != w.at || amount(got.Revenue) != w.revenue || amount(got.BuyerPrice) != w.buyer ||
			shown(got.Shown) != w.shown || got.Payout != nil || len(got.Charges) != 0 || got.PayoutWorkedOut {
			t.Errorf("record %d: at %s, revenue %s, buyer %s, shown [%s], payout %s, charges %v; want %+v",
				i, got.At.Format(time.RFC3339), amount(got.Revenue), amount(got.BuyerPrice), shown(got.Shown), amount(got.Payout), got.Charges, w)
		}
	}
}

func TestTheDeliveryLotIsNeverAProductOrRevenueAndIsShownOnceOnTheFirstRecord(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name           string
		delivery       int
		cancelDelivery bool
		lots           []map[string]any
		want           []string
	}{
		{
			name: "two products: the delivery is on the one whose article comes first", delivery: 250,
			lots: []map[string]any{salesLot("ART-2", 1002, 400, 400, "DELIVERED", nil), salesLot("ART-1", 1001, 100, 100, "DELIVERED", nil)},
			want: []string{"ART-1 revenue 10000 shown Доставка, оплаченная покупателем=25000", "ART-2 revenue 40000 shown "},
		},
		{
			name: "no delivery lot, nothing shown", delivery: 0,
			lots: []map[string]any{salesLot("ART-1", 1001, 100, 100, "DELIVERED", nil)},
			want: []string{"ART-1 revenue 10000 shown "},
		},
		{
			name: "a delivery that was cancelled is not paid by the buyer", delivery: 250, cancelDelivery: true,
			lots: []map[string]any{salesLot("ART-1", 1001, 100, 100, "DELIVERED", nil)},
			want: []string{"ART-1 revenue 10000 shown "},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newRig(t)
			key := r.key(t)
			number := r.delivered(t, key, tc.delivery, tc.lots...)

			if tc.cancelDelivery {
				r.status(t, key, number, "CUSTOMER_CANCELED", strconv.Itoa(len(tc.lots)+1))
			}

			var got []string
			for _, s := range r.salesOf(t, key, "").Sales {
				got = append(got, fmt.Sprintf("%s revenue %s shown %s", s.Product, amount(s.Revenue), shown(s.Shown)))
			}

			if !slices.Equal(got, tc.want) {
				t.Fatalf("records %q, want %q", got, tc.want)
			}
		})
	}
}

func TestACancelledLotIsNoSaleAndAShipmentOfNothingButCancelledLotsOrOfADeliveryIsNoRecord(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	kept := r.delivered(t, key, 0,
		salesLot("ART-1", 1001, 500, 500, "DELIVERED", nil),
		salesLot("ART-1", 1001, 500, 500, "CUSTOMER_CANCELED", nil),
		salesLot("ART-2", 1002, 700, 700, "MERCHANT_CANCELED", nil),
	)
	r.delivered(t, key, 0, salesLot("ART-1", 1001, 500, 500, "MERCHANT_CANCELED", nil))
	r.delivered(t, key, 300, salesLot("ART-1", 1001, 500, 500, "CUSTOMER_CANCELED", nil))

	page := r.salesOf(t, key, "")
	if len(page.Sales) != 1 || page.Sales[0].Number != kept+"/ART-1" || page.Sales[0].Units != 1 || amount(page.Sales[0].Revenue) != "50000" {
		t.Fatalf("records %+v, want one unit of ART-1 of %s", page.Sales, kept)
	}
}

func TestOnlyTheDeliveredShipmentsOfBothSchemesAreAskedForAndAShipmentOfAnotherSchemeIsNoSale(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	sold := r.delivered(t, key, 0, salesLot("ART-1", 1001, 500, 500, "DELIVERED", nil))
	r.shipment(t, key, map[string]any{"status": "DELIVERED", "serviceScheme": "DELIVERY_BY_GOODS"})
	collected := r.shipment(t, key, map[string]any{
		"status": "DELIVERED", "serviceScheme": "COLLECT_BY_CUSTOMER",
		"location": map[string]any{"locationId": placeShop, "name": "Магазин на Ленина", "externalId": placeShopExt},
		"items":    []map[string]any{salesLot("ART-2", 1002, 700, 650, "DELIVERED", nil)},
	})

	// The reading is asked to start from a later moment than 30 days back: it still asks for the last 30 days of creation, because
	// Мегамаркет gives no list of what changed, and a shipment made before the first reading may be delivered after it.
	began := r.kit.Clock.Now()

	page, err := r.adapter.Sales(t.Context(), r.conn(t, key), "", r.kit.Clock.Now().Add(-time.Hour))
	if err != nil {
		t.Fatalf("Sales: %v", err)
	}

	var orders []string
	for _, s := range page.Sales {
		orders = append(orders, s.Order)
	}

	if !slices.Equal(orders, []string{sold, collected}) {
		t.Fatalf("the records are of %v, want %v", orders, []string{sold, collected})
	}

	searches := r.calls(t, key, "/order/search")
	if len(searches) != 1 {
		t.Fatalf("%d searches, want one", len(searches))
	}

	asked := decodeCall[salesSearchBody](t, searches[0]).Data

	var schemes []string
	for _, s := range asked.ProcessSchemes {
		schemes = append(schemes, s.Scheme)
	}

	from, err := time.Parse(time.RFC3339, asked.DateFrom)
	if err != nil || !from.Equal(began.Add(-30*24*time.Hour)) ||
		!slices.Equal(asked.Statuses, []string{"DELIVERED"}) || !slices.Equal(schemes, []string{"DBS", "CC"}) {
		t.Fatalf("the search asked %+v (%v), want the last 30 days of DELIVERED shipments of DBS and CC", asked, err)
	}
}

func TestASecondReadingAsksOrderGetOnlyForTheShipmentsItHasNotReadAndNothingWhenThereIsNone(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	first := r.delivered(t, key, 0, salesLot("ART-1", 1001, 500, 500, "DELIVERED", nil))
	undelivered := r.shipment(t, key, map[string]any{"status": "SHIPPED"})
	noProduct := r.delivered(t, key, 300, salesLot("ART-1", 1001, 500, 500, "CUSTOMER_CANCELED", nil))

	one := r.salesOf(t, key, "")
	if len(one.Sales) != 1 || one.Sales[0].Order != first || one.Mark == "" {
		t.Fatalf("the first reading: %+v", one)
	}

	second := r.delivered(t, key, 0, salesLot("ART-2", 1002, 700, 700, "DELIVERED", nil))
	two := r.salesOf(t, key, one.Mark)

	if len(two.Sales) != 1 || two.Sales[0].Order != second {
		t.Fatalf("the second reading gave %+v, want only the sale of %s", two.Sales, second)
	}

	// Nothing new: only the searches are asked.
	three := r.salesOf(t, key, two.Mark)
	if len(three.Sales) != 0 || three.Mark != two.Mark {
		t.Fatalf("the third reading gave %+v with the mark %q, want no record and the mark as it was %q", three.Sales, three.Mark, two.Mark)
	}

	// A shipment that was on its way is delivered: it is read now.
	r.status(t, key, undelivered, "DELIVERED", "")
	r.status(t, key, undelivered, "DELIVERED", "1")

	four := r.salesOf(t, key, three.Mark)
	if len(four.Sales) != 1 || four.Sales[0].Order != undelivered {
		t.Fatalf("the fourth reading gave %+v, want the sale of %s", four.Sales, undelivered)
	}

	want := [][]string{{first, noProduct}, {second}, {undelivered}}
	if got := r.numbersOfGet(t, key); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("order/get named %v, want %v", got, want)
	}

	// A search the fake's own limit of a request a second refused is asked again by the caller; only the answered ones are readings.
	var statuses []int
	for _, c := range r.calls(t, key, "/order/search") {
		statuses = append(statuses, c.Status)
	}

	if answered := len(slices.DeleteFunc(slices.Clone(statuses), func(status int) bool { return status != http.StatusOK })); answered != 4 {
		t.Fatalf("searches answered %v, want four answered for the four readings", statuses)
	}
}

func TestTheMarkHoldsTheShipmentsReadWithTheirCreationDayAndForgetsTheOnesThatLeftThe30Days(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	created := r.kit.Clock.Now().Unix()
	first := r.delivered(t, key, 0, salesLot("ART-1", 1001, 500, 500, "DELIVERED", nil))
	second := r.delivered(t, key, 0, salesLot("ART-2", 1002, 700, 700, "DELIVERED", nil))

	one := r.salesOf(t, key, "")

	var mark struct {
		Read map[string]int64 `json:"read"`
	}

	if err := json.Unmarshal([]byte(one.Mark), &mark); err != nil || len(mark.Read) != 2 || mark.Read[first] != created || mark.Read[second] != created {
		t.Fatalf("the mark %q (%v), want the two shipments with their creation moment %d", one.Mark, err, created)
	}

	// 31 days later the two are older than the 30 days the reading asks for: they are searched no more and the mark forgets them.
	r.kit.Clock.Advance(31 * 24 * time.Hour)

	later := r.salesOf(t, key, one.Mark)
	if len(later.Sales) != 0 || later.Mark != `{"read":{}}` {
		t.Fatalf("31 days later: %+v with the mark %q, want no record and an empty mark", later.Sales, later.Mark)
	}

	if got := r.numbersOfGet(t, key); len(got) != 1 {
		t.Fatalf("order/get was asked %d times, want once, for the first reading only", len(got))
	}
}

func TestAMarkThatIsNotOursIsReadAsNoMarkAndEverythingIsReadAgain(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	number := r.delivered(t, key, 0, salesLot("ART-1", 1001, 500, 500, "DELIVERED", nil))

	page := r.salesOf(t, key, "2026-11-17T12:00:00Z")
	if len(page.Sales) != 1 || page.Sales[0].Order != number {
		t.Fatalf("records %+v, want the sale of %s", page.Sales, number)
	}
}

func TestAMonthOfTheHistoryIsAskedByCreationDatesAndGivesOnlyTheShipmentsMadeInIt(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	moscowZone := time.FixedZone("MSK", 3*60*60)
	in := func(day string) map[string]any {
		return map[string]any{
			"status": "DELIVERED", "creationDate": day,
			"items": []map[string]any{salesLot("ART-1", 1001, 500, 500, "DELIVERED", nil)},
		}
	}

	september := r.shipment(t, key, in("2026-09-15T10:00:00+03:00"))
	october := r.shipment(t, key, in("2026-10-10T10:00:00+03:00"))
	r.shipment(t, key, in("2026-11-10T10:00:00+03:00"))

	from, to := time.Date(2026, 10, 1, 0, 0, 0, 0, moscowZone), time.Date(2026, 11, 1, 0, 0, 0, 0, moscowZone)

	page, err := r.adapter.SalesWindow(t.Context(), r.conn(t, key), from, to)
	if err != nil || !page.Done || page.Mark != "" || len(page.Sales) != 1 || page.Sales[0].Order != october {
		t.Fatalf("the month of October: %+v, %v; want only the sale of %s, done, with no mark", page, err, october)
	}

	searches := r.calls(t, key, "/order/search")
	if len(searches) != 1 {
		t.Fatalf("%d searches, want one", len(searches))
	}

	asked := decodeCall[salesSearchBody](t, searches[0]).Data
	if asked.DateFrom != from.Format(time.RFC3339) || asked.DateTo != to.Format(time.RFC3339) || !slices.Equal(asked.Statuses, []string{"DELIVERED"}) {
		t.Fatalf("the window asked %+v, want %s to %s of DELIVERED shipments", asked, from.Format(time.RFC3339), to.Format(time.RFC3339))
	}

	earlier, err := r.adapter.SalesWindow(t.Context(), r.conn(t, key), time.Date(2026, 9, 1, 0, 0, 0, 0, moscowZone), from)
	if err != nil || len(earlier.Sales) != 1 || earlier.Sales[0].Order != september {
		t.Fatalf("the month of September: %+v, %v; want only the sale of %s", earlier.Sales, err, september)
	}
}

func TestAMonthMegamarketRefusesEndsTheHistoryInItsOwnWordsAndTheReadingOfNewSalesGoesOn(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, func(s setup) { s["searchDepthDays"] = 60 })
	number := r.delivered(t, key, 0, salesLot("ART-1", 1001, 500, 500, "DELIVERED", nil))
	now := r.kit.Clock.Now()

	page, err := r.adapter.SalesWindow(t.Context(), r.conn(t, key), now.AddDate(0, 0, -100), now.AddDate(0, 0, -70))

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != "request_refused" || refusal.Status != http.StatusBadRequest || len(page.Sales) != 0 ||
		refusal.StopsJobs || !strings.Contains(fmt.Sprint(refusal.Params["text"]), "60") {
		t.Fatalf("the refused month: %+v, %v; want a refusal of the request with Мегамаркет's words, that stops nothing", page, err)
	}

	again := r.salesOf(t, key, "")
	if len(again.Sales) != 1 || again.Sales[0].Order != number {
		t.Fatalf("after the refusal the quick reading gave %+v, want the sale of %s", again.Sales, number)
	}
}

func TestARefusedOrderGetOfTheHistoryEndsItInTheWordsOfMegamarketToo(t *testing.T) {
	t.Parallel()

	adapter, conn := scripted(t, func(w http.ResponseWriter, req *http.Request) {
		if strings.HasSuffix(req.URL.Path, "/order/search") {
			_, _ = w.Write([]byte(`{"success":1,"data":{"shipments":["1000000001"]}}`))

			return
		}

		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"success":0,"error":{"code":"BAD","message":"Слишком старое отправление"}}`))
	})

	now := time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)

	_, err := adapter.SalesWindow(t.Context(), conn, now.AddDate(0, -1, 0), now)

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Params["text"] != "Слишком старое отправление" {
		t.Fatalf("SalesWindow: %v, want a refusal that carries Мегамаркет's words in its text", err)
	}
}

func TestEveryAmountOfALotIsReadAsExactKopecksOrNotGivenNeverWorkedOutOrRounded(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name, price, final string
		revenue, buyer     string
	}{
		{name: "whole roubles", price: `550`, final: `500`, revenue: "55000", buyer: "50000"},
		{name: "roubles and kopecks", price: `1234.56`, final: `1234.5`, revenue: "123456", buyer: "123450"},
		{name: "a text with an amount in it", price: `"99.90"`, final: `"100"`, revenue: "9990", buyer: "10000"},
		{name: "a price with a fraction of a kopeck is not an amount", price: `10.123`, final: `10`, revenue: "nil", buyer: "1000"},
		{name: "an exponent is not an amount", price: `1e3`, final: `"abc"`, revenue: "nil", buyer: "nil"},
		{name: "an amount that is null", price: `null`, final: `null`, revenue: "nil", buyer: "nil"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			adapter, conn := scripted(t, func(w http.ResponseWriter, req *http.Request) {
				if strings.HasSuffix(req.URL.Path, "/order/search") {
					_, _ = w.Write([]byte(`{"success":1,"data":{"shipments":["1000000001"]}}`))

					return
				}

				_, _ = fmt.Fprintf(w, `{"success":1,"data":{"shipments":[{"shipmentId":"1000000001","status":"DELIVERED","creationDate":"2026-11-18T10:00:00+03:00",`+
					`"serviceScheme":"DELIVERY_BY_MERCHANT","items":[{"status":"DELIVERED","offerId":"ART-1","goodsId":"1001","statusDate":"2026-11-18T11:00:00+03:00",`+
					`"price":%s,"finalPrice":%s,"discounts":[],"priceAdjustments":[],"goodsData":{"name":"Кружка","isDelivery":false}}]}]}}`, tc.price, tc.final)
			})

			page, err := adapter.Sales(t.Context(), conn, "", time.Time{})
			if err != nil || len(page.Sales) != 1 || amount(page.Sales[0].Revenue) != tc.revenue || amount(page.Sales[0].BuyerPrice) != tc.buyer {
				t.Fatalf("%+v, %v; want revenue %s and the buyer's %s", page.Sales, err, tc.revenue, tc.buyer)
			}
		})
	}
}

func TestOneLotWhosePriceCannotBeReadTakesTheWholeRecordsRevenueAwayAndKeepsItsUnits(t *testing.T) {
	t.Parallel()

	adapter, conn := scripted(t, func(w http.ResponseWriter, req *http.Request) {
		if strings.HasSuffix(req.URL.Path, "/order/search") {
			_, _ = w.Write([]byte(`{"success":1,"data":{"shipments":["1000000001"]}}`))

			return
		}

		lotJSON := func(price string) string {
			return `{"status":"DELIVERED","offerId":"ART-1","goodsId":"1001","price":` + price + `,"finalPrice":` + price + `,"discounts":[],"priceAdjustments":[],"goodsData":{"name":"Кружка"}}`
		}

		_, _ = fmt.Fprintf(w, `{"success":1,"data":{"shipments":[{"shipmentId":"1000000001","status":"DELIVERED","serviceScheme":"DELIVERY_BY_MERCHANT","items":[%s,%s]}]}}`,
			lotJSON(`500`), lotJSON(`"x"`))
	})

	page, err := adapter.Sales(t.Context(), conn, "", time.Time{})
	if err != nil || len(page.Sales) != 1 || page.Sales[0].Units != 2 || page.Sales[0].Revenue != nil || page.Sales[0].BuyerPrice != nil {
		t.Fatalf("%+v, %v; want two units and no revenue and no buyer's price, never half of them", page.Sales, err)
	}
}

func TestARefusedOrderGetEndsTheQuickReadingAndLeavesTheMarkWhereItWas(t *testing.T) {
	t.Parallel()

	adapter, conn := scripted(t, func(w http.ResponseWriter, req *http.Request) {
		if strings.HasSuffix(req.URL.Path, "/order/search") {
			_, _ = w.Write([]byte(`{"success":1,"data":{"shipments":["1000000001"]}}`))

			return
		}

		_, _ = w.Write([]byte(`{"success":0,"error":{"code":"BAD","message":"Отправление недоступно"}}`))
	})

	page, err := adapter.Sales(t.Context(), conn, `{"read":{}}`, time.Time{})

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != "get_refused" || page.Mark != "" || len(page.Sales) != 0 {
		t.Fatalf("%+v, %v; want the refusal of order/get and no page", page, err)
	}
}
