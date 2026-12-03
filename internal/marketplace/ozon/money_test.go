package ozon_test

import (
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/ozon"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// The methods of Ozon the money documents are read with.
const (
	pathAccrualsByDay = "/v1/finance/accrual/by-day"
	pathAccrualTypes  = "/v1/finance/accrual/types"
	pathBalance       = "/v1/finance/balance"
)

// theDay is the day the kit's clock stands at, the day of the accruals these tests make unless they name another.
const theDay = "2026-11-18"

// noonOfTheDay is midday UTC of theDay: the moment a day written without a time stands for.
var noonOfTheDay = time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)

// The accruals as the fake's control call takes them (the shapes of Ozon's file).

func amountOf(amount string) map[string]any { return map[string]any{"amount": amount} }

func service(typeID int, amount string) map[string]any {
	return map[string]any{"type_id": typeID, "accrued": amountOf(amount)}
}

func accruedProduct(sku, quantity int, sale, commission string, services ...map[string]any) map[string]any {
	p := map[string]any{"sku": sku, "quantity": quantity, "commission": map[string]any{"sale_amount": amountOf(sale), "commission": amountOf(commission)}}
	if len(services) > 0 {
		p["delivery"] = map[string]any{"services": services}
	}

	return p
}

func postingAccrual(date, unit string, products ...map[string]any) map[string]any {
	return map[string]any{"date": date, "unit_number": unit, "accrued_category": "POSTING", "posting": map[string]any{"products": products}}
}

func itemAccrual(date string, sku int, fees ...map[string]any) map[string]any {
	return map[string]any{
		"date": date, "unit_number": "item", "accrued_category": "ITEM",
		"item_fees": map[string]any{"fees": []map[string]any{{"sku": sku, "quantity": 1, "fees": fees}}},
	}
}

func nonItemAccrual(date string, fee map[string]any) map[string]any {
	return map[string]any{"date": date, "unit_number": "subscription", "accrued_category": "NON_ITEM", "non_item_fee": fee}
}

func (r *rig) accrue(t *testing.T, key marketplace.Key, accruals ...map[string]any) {
	t.Helper()
	r.control(t, key, "/__control/accruals", map[string]any{"accruals": accruals})
}

func (r *rig) dayOf(t *testing.T, key marketplace.Key, day string) marketplace.MoneyDocument {
	t.Helper()

	doc, err := r.adapter.ReadMoney(t.Context(), r.conn(t, key), marketplace.MoneyDocumentRef{Number: day, From: day, To: day})
	if err != nil {
		t.Fatalf("ReadMoney(%s): %v", day, err)
	}

	return doc
}

func TestTheLastFourteenDaysAreListedNewestFirstWithoutAnyRequest(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)

	refs, err := r.adapter.RecentMoney(t.Context(), r.conn(t, key), synckit.Noon())
	if err != nil || len(refs) != 14 {
		t.Fatalf("RecentMoney = %d documents, %v; want 14", len(refs), err)
	}

	for i, ref := range refs {
		day := time.Date(2026, 11, 18-i, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
		if ref.Number != day || ref.From != day || ref.To != day || ref.Version != "" || ref.Control != nil {
			t.Fatalf("the document %d is %+v; want the day %s read again whenever listed, with no control total", i, ref, day)
		}
	}

	if calls := r.callsTo(t, key, pathAccrualsByDay); calls != 0 {
		t.Fatalf("listing the days asked Ozon %d times; want none", calls)
	}
}

func TestTheHistoryListsEveryDayOfTheWindowNewestFirstAndNeverBeforeTheFirstOf2022(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	conn := r.conn(t, r.key(t))
	utc := func(y int, m time.Month, d, h int) time.Time { return time.Date(y, m, d, h, 0, 0, 0, time.UTC) }

	cases := []struct {
		name     string
		from, to time.Time
		want     []string
	}{
		{name: "days up to midnight", from: utc(2026, 10, 30, 0), to: utc(2026, 11, 2, 0), want: []string{"2026-11-01", "2026-10-31", "2026-10-30"}},
		{name: "a window that ends in the middle of a day holds that day", from: utc(2026, 10, 31, 15), to: utc(2026, 11, 1, 12), want: []string{"2026-11-01", "2026-10-31"}},
		{name: "nothing before the first of 2022", from: utc(2021, 12, 30, 0), to: utc(2022, 1, 3, 0), want: []string{"2022-01-02", "2022-01-01"}},
		{name: "a window that ends before 2022", from: utc(2021, 1, 1, 0), to: utc(2021, 12, 31, 0), want: nil},
		{name: "an empty window", from: utc(2026, 5, 5, 0), to: utc(2026, 5, 5, 0), want: nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			refs, err := r.adapter.MoneyHistory(t.Context(), conn, tc.from, tc.to)
			if err != nil {
				t.Fatalf("MoneyHistory: %v", err)
			}

			var got []string
			for _, ref := range refs {
				if ref.From != ref.Number || ref.To != ref.Number || ref.Version != "" || ref.Control != nil {
					t.Fatalf("the document %+v is not a day read again whenever listed", ref)
				}

				got = append(got, ref.Number)
			}

			if !slices.Equal(got, tc.want) {
				t.Fatalf("the days are %v; want %v", got, tc.want)
			}
		})
	}
}

func TestAKeyWithoutTheAccrualMethodListsNoDaysNamesNoTypesAndAsksNothing(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	conn := r.conn(t, key, "accruals", "balance")

	recent, errRecent := r.adapter.RecentMoney(t.Context(), conn, synckit.Noon())
	history, errHistory := r.adapter.MoneyHistory(t.Context(), conn, synckit.Noon().AddDate(0, 0, -30), synckit.Noon())
	names, errNames := r.adapter.MoneyNames(t.Context(), conn)
	controls, errControls := r.adapter.MoneyControls(t.Context(), conn, synckit.Noon())

	if len(recent)+len(history)+len(names)+len(controls) != 0 || errRecent != nil || errHistory != nil || errNames != nil || errControls != nil {
		t.Fatalf("a key without the methods got %v %v %v %v and the errors %v %v %v %v; want nothing and no error", recent, history, names, controls,
			errRecent, errHistory, errNames, errControls)
	}

	for _, path := range []string{pathAccrualsByDay, pathAccrualTypes, pathBalance} {
		if calls := r.callsTo(t, key, path); calls != 0 {
			t.Fatalf("%s was asked %d times; want none", path, calls)
		}
	}
}

func TestAPostingAccrualWithASaleIsTheMoneyOfThatSaleWithTheCommissionAndTheServicesInsideItsPayout(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.accrue(t, key,
		postingAccrual(theDay, "100-1", accruedProduct(2001, 2, "2000.20", "-300.50", service(101, "-60.00"), service(102, "-15.25"))),
		postingAccrual(theDay+"T07:30:00+03:00", "101-1", accruedProduct(2002, 1, "100.00", "-15.00")),
	)

	doc := r.dayOf(t, key, theDay)

	if doc.Number != theDay || len(doc.Sales) != 2 || len(doc.Charges) != 0 {
		t.Fatalf("the document is %+v; want the days' two sales and no charge beyond them", doc)
	}

	got := doc.Sales[0]
	wantCharges := []marketplace.Amount{
		{Kind: "commission", Kopecks: 30050, Group: marketplace.GroupCommission},
		{Kind: "101", Kopecks: 6000, Group: marketplace.GroupDelivery},
		{Kind: "102", Kopecks: 1525, Group: marketplace.GroupDelivery},
	}

	if got.Number != "100-1/2001" || got.Kind != marketplace.SaleSold || got.Order != "100-1" || got.Card != "2001" || got.Units != 2 ||
		got.Currency != "RUB" || !got.At.Equal(noonOfTheDay) || !same(got.Revenue, ptr(200020)) || !same(got.Payout, ptr(162445)) ||
		!slices.Equal(got.Charges, wantCharges) || got.ByOrder || got.RowKind != "" || got.Waiting || got.PayoutWorkedOut || len(got.Shown) != 0 {
		t.Fatalf("the money of the sale is %+v; want revenue 2000.20, payout 1624.45 and the commission and both services kept inside it", got)
	}

	// A day written as a moment is that moment in UTC; the sale without a service has the commission alone.
	second := doc.Sales[1]
	if second.Number != "101-1/2002" || !second.At.Equal(time.Date(2026, 11, 18, 4, 30, 0, 0, time.UTC)) || !same(second.Payout, ptr(8500)) ||
		len(second.Charges) != 1 {
		t.Fatalf("the second sale is %+v", second)
	}
}

func TestAProductWhoseSaleIsZeroGivesItsPartsAsChargesBeyondThePayoutAndANegativeSaleIsAWaitingRowCountedNowhere(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.accrue(t, key,
		postingAccrual(theDay, "200-1", accruedProduct(2002, 1, "0.00", "30.00", service(101, "-20.00"), service(103, "0.00"))),
		// The sign of a return's money is not documented (gap 3): whatever it is, the row is listed and counted nowhere.
		postingAccrual(theDay, "300-1", accruedProduct(2001, 1, "-500.00", "75.00", service(101, "-40.00"))),
	)

	doc := r.dayOf(t, key, theDay)

	wantCharges := []marketplace.MoneyCharge{
		{Kind: "commission", Group: marketplace.GroupCommission, Kopecks: -3000, Day: theDay, Order: "200-1", Card: "2002", Currency: "RUB"},
		{Kind: "101", Group: marketplace.GroupDelivery, Kopecks: 2000, Day: theDay, Order: "200-1", Card: "2002", Currency: "RUB"},
	}

	if !slices.Equal(doc.Charges, wantCharges) {
		t.Fatalf("the charges are %+v; want the commission (-30.00 as given) and the service, the zero service left out", doc.Charges)
	}

	if len(doc.Sales) != 1 {
		t.Fatalf("the sales are %+v; want the one waiting row", doc.Sales)
	}

	row := doc.Sales[0]
	// Accrual 2 is the second accrual the key made.
	if row.Number != "accrual/2/2001" || row.RowKind != "return" || !row.Waiting || row.Order != "300-1" || row.Card != "2001" || row.Units != 1 ||
		!same(row.Revenue, ptr(-50000)) || row.Payout != nil || len(row.Charges) != 0 || row.Currency != "RUB" {
		t.Fatalf("the row is %+v; want a waiting return row of accrual 2, with the sale as given and nothing else", row)
	}
}

func TestTheFeesOfItemsOfTheSellerAndOfContainersAreChargesAndAnAccrualOfNoKnownCategoryIsItsTotal(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.accrue(t, key,
		itemAccrual(theDay, 2001, service(201, "-15.00"), service(202, "10.00"), service(203, "0.00")),
		nonItemAccrual(theDay, service(301, "-100.00")),
		map[string]any{
			"date": theDay, "unit_number": "box", "accrued_category": "CONTAINER_FEES",
			"container_fees": map[string]any{"fees": []map[string]any{service(401, "-7.50"), service(402, "-2.50")}},
		},
		map[string]any{"date": theDay, "unit_number": "x", "accrued_category": "UNSPECIFIED", "total_amount": amountOf("-8.00")},
		map[string]any{"date": theDay, "unit_number": "y", "accrued_category": "UNSPECIFIED", "total_amount": amountOf("0.00")},
	)

	doc := r.dayOf(t, key, theDay)

	charge := func(kind string, kopecks int64, card string) marketplace.MoneyCharge {
		return marketplace.MoneyCharge{Kind: kind, Group: marketplace.GroupOther, Kopecks: kopecks, Day: theDay, Card: card, Currency: "RUB"}
	}

	want := []marketplace.MoneyCharge{
		charge("201", 1500, "2001"), charge("202", -1000, "2001"), charge("301", 10000, ""), charge("401", 750, ""), charge("402", 250, ""),
		charge("unspecified", 800, ""),
	}

	if len(doc.Sales) != 0 || !slices.Equal(doc.Charges, want) {
		t.Fatalf("the document is %+v; want the item's fees of its product (a payment to the seller is negative), the others without a product", doc)
	}
}

func TestAnAmountOzonDoesNotGiveOrWritesUnreadablyIsLeftOutAndTheSaleKeepsNoPayout(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	usd := map[string]any{"amount": "-5.00", "currency": "USD"}
	r.accrue(t, key,
		// The commission is not an amount, so the payout cannot be told: it stays empty, never 0, and the rest is as given.
		postingAccrual(theDay, "400-1", accruedProduct(2001, 1, "1000.00", "minus ten", service(101, "-60.00"))),
		// A service in another currency than the sale's cannot be added to its payout either.
		postingAccrual(theDay, "401-1", accruedProduct(2001, 1, "1000.00", "-100.00", map[string]any{"type_id": 101, "accrued": usd})),
		// No commission at all: the payout is not the sale.
		postingAccrual(theDay, "402-1", map[string]any{"sku": 2001, "quantity": 1, "commission": map[string]any{"sale_amount": amountOf("1000.00")}}),
		// A product without its SKU cannot be keyed.
		postingAccrual(theDay, "403-1", accruedProduct(0, 1, "1000.00", "-100.00")),
		// A sale that is not an amount is no sale: its parts are charges.
		postingAccrual(theDay, "404-1", accruedProduct(2002, 1, "1000,50", "-100.00")),
	)

	doc := r.dayOf(t, key, theDay)

	if len(doc.Sales) != 3 {
		t.Fatalf("the sales are %+v; want the three that can be keyed", doc.Sales)
	}

	first, second, third := doc.Sales[0], doc.Sales[1], doc.Sales[2]

	if first.Number != "400-1/2001" || first.Payout != nil || !same(first.Revenue, ptr(100000)) ||
		!slices.Equal(first.Charges, []marketplace.Amount{{Kind: "101", Kopecks: 6000, Group: marketplace.GroupDelivery}}) {
		t.Fatalf("a sale whose commission is unreadable is %+v", first)
	}

	if second.Number != "401-1/2001" || second.Payout != nil || len(second.Charges) != 1 || second.Charges[0].Kind != "commission" {
		t.Fatalf("a sale with a service in another currency is %+v", second)
	}

	if third.Number != "402-1/2001" || third.Payout != nil || len(third.Charges) != 0 || !same(third.Revenue, ptr(100000)) {
		t.Fatalf("a sale without a commission is %+v", third)
	}

	if len(doc.Charges) != 1 || doc.Charges[0].Order != "404-1" || doc.Charges[0].Kopecks != 10000 || doc.Charges[0].Kind != "commission" {
		t.Fatalf("the charges are %+v; want the commission of the posting whose sale is no amount", doc.Charges)
	}
}

func TestMoreAccrualsThanAPageAreReadByTheirLastIdAndASecondPageOfAnotherDayOrAnAgedLastIdIsAnError(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, func(s setup) { s["accrual_page"] = 2 })

	for i := range 5 {
		r.accrue(t, key, nonItemAccrual(theDay, service(301, fmt.Sprintf("-%d.00", i+1))))
	}

	doc := r.dayOf(t, key, theDay)
	if len(doc.Charges) != 5 || doc.Charges[4].Kopecks != 500 || r.callsTo(t, key, pathAccrualsByDay) != 3 {
		t.Fatalf("the day is %+v after %d requests; want its 5 fees in 3 pages", doc.Charges, r.callsTo(t, key, pathAccrualsByDay))
	}

	// Ozon's last_id lives 15 minutes: the clock moves on after the first page, so the second request is refused as Ozon refuses it.
	conn := r.conn(t, key)
	conn.Doer = &afterFirstCall{inner: conn.Doer, after: func() { r.kit.Clock.Advance(16 * time.Minute) }}

	_, err := r.adapter.ReadMoney(t.Context(), conn, marketplace.MoneyDocumentRef{Number: theDay, From: theDay, To: theDay})

	refusal := asRefusal(t, err)
	if refusal.Code != "request_refused" || refusal.Status != http.StatusBadRequest {
		t.Fatalf("ReadMoney = %+v; want the 400 of a last_id that is too old, as Ozon's refusal", refusal)
	}
}

// afterFirstCall passes every request on and runs after once, when the first answer has come.
type afterFirstCall struct {
	inner marketplace.Doer
	after func()
	done  atomic.Bool
}

func (d *afterFirstCall) Do(req *http.Request) (*http.Response, error) {
	res, err := d.inner.Do(req)
	if err == nil && d.done.CompareAndSwap(false, true) {
		d.after()
	}

	return res, err
}

// answering is a Doer that answers every request of the path with the body that next gives and passes every other one on.
type answering struct {
	inner marketplace.Doer
	path  string
	next  func() string
	calls atomic.Int64
}

func (d *answering) Do(req *http.Request) (*http.Response, error) {
	if !strings.HasSuffix(req.URL.Path, d.path) {
		return d.inner.Do(req)
	}

	d.calls.Add(1)

	return &http.Response{
		StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}}, Request: req,
		Body: io.NopCloser(strings.NewReader(d.next())),
	}, nil
}

func TestAnAccrualsListThatNeverEndsOrNeverMovesOnEndsTheReadingWithAnErrorAndNeverLoopsForEver(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	ref := marketplace.MoneyDocumentRef{Number: theDay, From: theDay, To: theDay}

	cases := []struct {
		name string
		next func() string
	}{
		{name: "the same last_id again", next: func() string { return `{"accruals":[],"last_id":"same"}` }},
	}

	var n atomic.Int64

	cases = append(cases, struct {
		name string
		next func() string
	}{name: "a last_id that is new every time", next: func() string { return fmt.Sprintf(`{"accruals":[],"last_id":"id-%d"}`, n.Add(1)) }})

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			conn := r.conn(t, key)
			stub := &answering{inner: conn.Doer, path: pathAccrualsByDay, next: tc.next}
			conn.Doer = stub

			if _, err := r.adapter.ReadMoney(t.Context(), conn, ref); err == nil || !strings.Contains(err.Error(), "do not end") {
				t.Fatalf("ReadMoney = %v after %d requests; want the error that the accruals of the day do not end", err, stub.calls.Load())
			}

			if stub.calls.Load() > 1001 {
				t.Fatalf("the reading asked %d times before it gave up", stub.calls.Load())
			}
		})
	}
}

func TestTheNamesOfTheTypesOfAccrualsAreReadAsOzonGivesThem(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.control(t, key, "/__control/accrual-types", map[string]any{"types": []map[string]any{
		{"id": 101, "name": "Доставка", "description": "Доставка до покупателя"}, {"id": 7, "name": "Подписка"},
	}})

	names, err := r.adapter.MoneyNames(t.Context(), r.conn(t, key))
	want := []marketplace.MoneyName{{Number: "101", Name: "Доставка", Description: "Доставка до покупателя"}, {Number: "7", Name: "Подписка"}}

	if err != nil || !slices.Equal(names, want) {
		t.Fatalf("MoneyNames = %+v, %v; want %+v", names, err, want)
	}
}

func TestTheControlTotalsAreTheBalanceOfTheLastFullMonthAndOfTheMonthSoFarAndAMonthOf31DaysIsAskedInTwoParts(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	// The clock stands on 18 November 2026: the last full month is October (31 days), the month so far is 1 to 18 November.
	r.accrue(t, key,
		nonItemAccrual("2026-10-01", service(301, "-100.00")), nonItemAccrual("2026-10-31", service(301, "-20.50")),
		nonItemAccrual("2026-09-30", service(301, "-9999.00")), nonItemAccrual("2026-11-01", service(301, "50.25")),
		nonItemAccrual("2026-11-18", service(301, "10.00")), nonItemAccrual("2026-11-19", service(301, "-9999.00")),
	)

	controls, err := r.adapter.MoneyControls(t.Context(), r.conn(t, key), synckit.Noon())
	want := []marketplace.MoneyControl{
		{From: "2026-10-01", To: "2026-10-31", Kopecks: -12050}, {From: "2026-11-01", To: "2026-11-18", Kopecks: 6025},
	}

	if err != nil || !slices.Equal(controls, want) {
		t.Fatalf("MoneyControls = %+v, %v; want %+v", controls, err, want)
	}

	// October in two requests (1 to 30, and 31), November in one.
	if calls := r.callsTo(t, key, pathBalance); calls != 3 {
		t.Fatalf("the balance was asked %d times; want 3", calls)
	}

	// A balance that disagrees with the days is told as Ozon gives it: the control total is not corrected.
	r.control(t, key, "/__control/balance", map[string]any{"shift": "1.00"})

	controls, err = r.adapter.MoneyControls(t.Context(), r.conn(t, key), synckit.Noon())
	if err != nil || len(controls) != 2 || controls[0].Kopecks != -12050+200 || controls[1].Kopecks != 6025+100 {
		t.Fatalf("MoneyControls = %+v, %v; want the shift added once to each request (twice for October's two parts)", controls, err)
	}
}

func TestAPeriodWhoseBalanceOzonDoesNotGiveAsAnAmountHasNoControlTotal(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	conn := r.conn(t, key)
	// The first request (October's first part) has no accrued amount; the others do.
	var n atomic.Int64

	conn.Doer = &answering{inner: conn.Doer, path: pathBalance, next: func() string {
		if n.Add(1) == 1 {
			return `{"total":{}}`
		}

		return `{"total":{"accrued":{"value":12.5,"currency_code":"RUB"}}}`
	}}

	controls, err := r.adapter.MoneyControls(t.Context(), conn, synckit.Noon())
	if err != nil || len(controls) != 1 || controls[0].From != "2026-11-01" || controls[0].Kopecks != 1250 {
		t.Fatalf("MoneyControls = %+v, %v; want the month so far alone, October left without a total", controls, err)
	}
}

func TestEveryNewMethodIsARouteOfItsOwnCategoryAndNoneWrites(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	want := map[string]string{pathAccrualsByDay: "accruals", pathAccrualTypes: "accruals", pathBalance: "balance"}

	found := 0

	for _, route := range r.adapter.Routes() {
		if category, ok := want[route.Template]; ok {
			found++

			if route.Category != category || route.Write || route.Method != http.MethodPost || route.Group != "ozon" {
				t.Errorf("the route %+v; want a reading POST of the category %s in the one limit group", route, category)
			}
		}
	}

	desc := r.adapter.Describe()
	if found != 3 || !desc.Supports(marketplace.MoneyRead) || desc.MoneyHistory != 365*24*time.Hour || desc.MoneyPerReading != 14 || desc.MoneyByDays {
		t.Fatalf("%d routes found; the description is %+v: want money.read, 365 days of history, 14 days a reading", found, desc)
	}
}

func TestAKeyOzonRefusesTheMoneyMethodsAfterAllReadsNothingOfThemAndTheAccrualsOfADayAreRefusedAsTheyAre(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	missing := `{"code":7,"message":"Api-Key is missing a required role for a method","details":[]}`

	cases := []struct {
		name    string
		path    string
		read    func(conn marketplace.Conn) (int, error)
		wantErr bool
	}{
		{name: "the names", path: pathAccrualTypes, read: func(c marketplace.Conn) (int, error) {
			list, err := r.adapter.MoneyNames(t.Context(), c)

			return len(list), err
		}},
		{name: "the balance", path: pathBalance, read: func(c marketplace.Conn) (int, error) {
			list, err := r.adapter.MoneyControls(t.Context(), c, synckit.Noon())

			return len(list), err
		}},
		{name: "a day's accruals", path: pathAccrualsByDay, wantErr: true, read: func(c marketplace.Conn) (int, error) {
			doc, err := r.adapter.ReadMoney(t.Context(), c, marketplace.MoneyDocumentRef{Number: theDay, From: theDay, To: theDay})

			return len(doc.Sales), err
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			key := r.key(t)
			if err := fakekit.NewControl(r.kit.URL, key["api_key"], r.kit.HTTP).QueueFault(t.Context(), fakekit.Fault{
				Kind: fakekit.FaultRefuse, PathPrefix: tc.path, Status: http.StatusForbidden, Body: missing,
			}); err != nil {
				t.Fatalf("QueueFault: %v", err)
			}

			count, err := tc.read(r.conn(t, key))

			if tc.wantErr {
				// A day that is not read must never look like an empty day, which would replace the day's rows with none.
				if refusal := asRefusal(t, err); refusal.Code != "access_level_missing" {
					t.Fatalf("the refusal is %+v; want access_level_missing", refusal)
				}

				return
			}

			if err != nil || count != 0 {
				t.Fatalf("%d rows and the error %v; want nothing and no error: the journal holds the refused call", count, err)
			}
		})
	}
}

func TestASaleWhoseDateIsADayAloneIsDayOnlyAndOneWithAMomentIsNot(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.accrue(t, key,
		postingAccrual(theDay, "400-1", accruedProduct(2001, 1, "100.00", "-10.00")),
		postingAccrual(theDay+"T07:30:00+03:00", "401-1", accruedProduct(2002, 1, "100.00", "-10.00")),
		// A negative sale is a row of its own kind; its day alone is day-only as well.
		postingAccrual(theDay, "403-1", accruedProduct(2001, 1, "-500.00", "75.00")),
	)

	doc := r.dayOf(t, key, theDay)

	byOrder := map[string]marketplace.Sale{}
	for _, s := range doc.Sales {
		byOrder[s.Order] = s.Sale
	}

	cases := []struct {
		order   string
		dayOnly bool
		at      time.Time
	}{
		{order: "400-1", dayOnly: true, at: noonOfTheDay},
		{order: "401-1", dayOnly: false, at: time.Date(2026, 11, 18, 4, 30, 0, 0, time.UTC)},
		{order: "403-1", dayOnly: true, at: noonOfTheDay},
	}

	for _, tc := range cases {
		got, found := byOrder[tc.order]
		if !found || got.DayOnly != tc.dayOnly || !got.At.Equal(tc.at) {
			t.Errorf("the record of %s is %+v (found %v), want day-only %v at %v", tc.order, got, found, tc.dayOnly, tc.at)
		}
	}
}

func TestTheDayOfAnAccrualIsReadFromItsDateAndOnlyADayAloneIsDayOnly(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		date    string
		day     string
		at      time.Time
		dayOnly bool
	}{
		{name: "a day alone", date: "2026-11-17", day: "2026-11-17", at: time.Date(2026, 11, 17, 12, 0, 0, 0, time.UTC), dayOnly: true},
		{name: "a moment with its zone", date: "2026-11-17T01:30:00+03:00", day: "2026-11-16", at: time.Date(2026, 11, 16, 22, 30, 0, 0, time.UTC)},
		{name: "a date that is neither is the day of the document, with no moment", date: "soon", day: "2026-11-18"},
		{name: "no date", date: "", day: "2026-11-18"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			day, at, dayOnly := ozon.AccrualDay(tc.date, "2026-11-18")
			if day != tc.day || !at.Equal(tc.at) || dayOnly != tc.dayOnly {
				t.Fatalf("accrualDay(%q) = %s, %v, %v; want %s, %v, %v", tc.date, day, at, dayOnly, tc.day, tc.at, tc.dayOnly)
			}
		})
	}
}
