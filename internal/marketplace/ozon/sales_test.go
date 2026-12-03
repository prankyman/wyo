package ozon_test

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
	fakeozon "github.com/prankyman/wyo/internal/fakes/ozon"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/ozon"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// The methods of Ozon the sales are read with.
const (
	pathFBSList  = "/v4/posting/fbs/list"
	pathFBOList  = "/v3/posting/fbo/list"
	pathReturns  = "/v1/returns/list"
	commissionOf = "Комиссия"
)

// finance is the money of one product of a posting at the fake, as its control call takes it: a price of 1000.10, the buyer's price
// 900.50, the commission 150.25 and the payout as given (an empty payout is left out, as Ozon leaves out what it has not filled in).
func finance(sku int, payout string) map[string]any {
	f := map[string]any{
		"sku": sku, "price": "1000.10", "old_price": "1500.00", "customer_price": "900.50", "commission": "150.25", "commission_percent": 15,
	}
	if payout != "" {
		f["payout"] = payout
	}

	return f
}

// sold makes an FBS posting at the fake that is delivered, with the money given; its status changed changedAgo ago and it was
// processed processedAgo ago. It gives the posting's number as it is written for the order.
func (r *rig) sold(t *testing.T, key marketplace.Key, number string, processedAgo, changedAgo time.Duration, money []map[string]any, products ...map[string]any) {
	t.Helper()

	r.control(t, key, "/__control/postings", map[string]any{
		"posting_number": number, "order_number": strings.Split(number, "-")[0], "warehouse_id": warehouseFBS, "status": "delivered",
		"in_process_at": synckit.Noon().Add(-processedAgo), "status_changed_at": synckit.Noon().Add(-changedAgo),
		"shipment_date": synckit.Noon().Add(5 * time.Hour), "products": products, "finance": money,
	})
}

// fboSold makes an FBO posting at the fake created createdAgo ago in the status given, with the money given.
func (r *rig) fboSold(t *testing.T, key marketplace.Key, number, status string, createdAgo time.Duration, money []map[string]any, products ...map[string]any) {
	t.Helper()

	r.control(t, key, "/__control/fbo-postings", map[string]any{
		"posting_number": number, "order_number": strings.Split(number, "-")[0], "status": status,
		"created_at": synckit.Noon().Add(-createdAgo), "products": products, "finance": money,
	})
}

// returned makes a return at the fake of a posting's product, its status changed changedAgo ago and given back returnedAgo ago.
func (r *rig) returned(t *testing.T, key marketplace.Key, number, kind string, quantity int, changedAgo, returnedAgo time.Duration) {
	t.Helper()

	r.control(t, key, "/__control/returns", map[string]any{
		"posting_number": number, "type": kind, "reason": "Не подошёл", "change_moment": synckit.Noon().Add(-changedAgo),
		"return_date": synckit.Noon().Add(-returnedAgo),
		"product": map[string]any{
			"sku": 2001, "offer_id": "SHIRT", "name": "Рубашка", "quantity": quantity, "price": "500.00", "price_without_commission": "425.00",
			"commission": "75.00",
		},
	})
}

// read reads the sales from the mark, the whole reading in one call.
func (r *rig) read(t *testing.T, conn marketplace.Conn, mark string) marketplace.SalesPage {
	t.Helper()

	page, err := r.adapter.Sales(t.Context(), conn, mark, synckit.Noon().Add(-24*time.Hour))
	if err != nil {
		t.Fatalf("Sales from %q: %v", mark, err)
	}

	return page
}

func ptr(n int64) *int64 { return &n }

// byNumber finds a record by its own number.
func byNumber(t *testing.T, list []marketplace.Sale, number string) marketplace.Sale {
	t.Helper()

	i := slices.IndexFunc(list, func(s marketplace.Sale) bool { return s.Number == number })
	if i < 0 {
		t.Fatalf("no record %s among %+v", number, list)
	}

	return list[i]
}

// is says two optional amounts are the same.
func same(a, b *int64) bool { return (a == nil) == (b == nil) && (a == nil || *a == *b) }

func TestADeliveredFBSPostingIsOneSalePerProductWithItsAmountsTimesItsUnits(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.sold(t, key, "55555555-0001-1", time.Hour, time.Hour, []map[string]any{finance(2001, "850.50"), finance(2002, "70")}, product(2001, "SHIRT", 2), product(2002, "SOCKS", 1))

	page := r.read(t, r.conn(t, key), "")

	if len(page.Sales) != 2 || !page.Done {
		t.Fatalf("Sales = %+v; want the two products of the posting as two records, on a last page", page)
	}

	// Ozon does not say whether its amounts are for one unit or for the line (OSM gap 9): they are taken for one unit, so a product
	// of two units counts twice what Ozon wrote, and the amounts of a product of one unit are as written.
	shirt := byNumber(t, page.Sales, "55555555-0001-1/2001")
	want := marketplace.Sale{
		Number: "55555555-0001-1/2001", Kind: marketplace.SaleSold, Order: "55555555-0001-1", Card: "2001", Article: "SHIRT", Name: "Товар SHIRT",
		Units: 2, Revenue: ptr(200020), Payout: ptr(170100), Charges: []marketplace.Amount{{Kind: commissionOf, Kopecks: 30050, Group: marketplace.GroupCommission}},
		Currency: "RUB", Status: "delivered", BuyerPrice: ptr(180100),
	}

	if shirt.Kind != want.Kind || shirt.Order != want.Order || shirt.Card != want.Card || shirt.Product != "" || shirt.Article != want.Article ||
		shirt.Name != want.Name || shirt.Units != want.Units || !same(shirt.Revenue, want.Revenue) || !same(shirt.Payout, want.Payout) ||
		!slices.Equal(shirt.Charges, want.Charges) || shirt.Currency != want.Currency || shirt.Status != want.Status ||
		!same(shirt.BuyerPrice, want.BuyerPrice) || !shirt.At.IsZero() || shirt.Test || shirt.Waiting || shirt.PayoutWorkedOut {
		t.Fatalf("the record is %+v; want %+v with no moment: Ozon gives none for the delivery", shirt, want)
	}

	socks := byNumber(t, page.Sales, "55555555-0001-1/2002")
	if socks.Units != 1 || !same(socks.Revenue, ptr(100010)) || !same(socks.Payout, ptr(7000)) || socks.Article != "SOCKS" {
		t.Fatalf("the second record is %+v", socks)
	}
}

func TestAnAmountOzonDoesNotGiveIsKeptEmptyNeverWorkedOutFromTheOthers(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	// The first posting has no payout; the second has a price only; the third no financial data at all.
	r.sold(t, key, "1-1", time.Hour, time.Hour, []map[string]any{finance(2001, "")}, product(2001, "SHIRT", 1))
	r.sold(t, key, "2-1", time.Hour, time.Hour, []map[string]any{{"sku": 2001, "price": "300.00"}}, product(2001, "SHIRT", 1))
	r.sold(t, key, "3-1", time.Hour, time.Hour, nil, product(2001, "SHIRT", 1))

	page := r.read(t, r.conn(t, key), "")

	noPayout := byNumber(t, page.Sales, "1-1/2001")
	if noPayout.Payout != nil || !same(noPayout.Revenue, ptr(100010)) || len(noPayout.Charges) != 1 {
		t.Fatalf("a sale without a payout is %+v; want the payout empty and the rest as given", noPayout)
	}

	priceOnly := byNumber(t, page.Sales, "2-1/2001")
	if !same(priceOnly.Revenue, ptr(30000)) || priceOnly.Payout != nil || priceOnly.BuyerPrice != nil || len(priceOnly.Charges) != 0 {
		t.Fatalf("a sale with a price only is %+v", priceOnly)
	}

	bare := byNumber(t, page.Sales, "3-1/2001")
	if bare.Revenue != nil || bare.Payout != nil || bare.BuyerPrice != nil || len(bare.Charges) != 0 || bare.Units != 1 || bare.Currency == "" {
		t.Fatalf("a sale with no financial data is %+v; want its units and no amount", bare)
	}
}

func TestAnAmountTooLargeToKeepWhenTimesItsUnitsIsNotGiven(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	// 900 trillion roubles is under the largest amount kept (about 922 trillion), and 200 units of it are more than a whole number of
	// kopecks holds: the revenue is not given, and the payout, small enough, is.
	r.sold(t, key, "1-1", time.Hour, time.Hour, []map[string]any{{"sku": 2001, "price": "900000000000000.00", "payout": "1.00"}}, product(2001, "SHIRT", 200))

	sale := byNumber(t, r.read(t, r.conn(t, key), "").Sales, "1-1/2001")
	if sale.Revenue != nil || !same(sale.Payout, ptr(20000)) {
		t.Fatalf("the sale is %+v; want the revenue that cannot be kept left empty and the payout of 200 units", sale)
	}
}

func TestTheMarkOfASalesReadingIsTheMomentItWasMadeAndTheNextReadingTakesOnlyWhatChangedSince(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	conn := r.conn(t, key)
	r.sold(t, key, "1-1", 2*time.Hour, 2*time.Hour, []map[string]any{finance(2001, "850.50")}, product(2001, "SHIRT", 1))
	r.returned(t, key, "1-1", "ClientReturn", 1, 90*time.Minute, 90*time.Minute)

	first := r.read(t, conn, "")
	moment := synckit.Noon().UTC().Format(time.RFC3339)

	if first.Mark != moment+"|"+moment || !first.Done || len(first.Sales) != 2 {
		t.Fatalf("the first reading is %+v; want the mark %s|%s and the sale and its return", first, moment, moment)
	}

	// Nothing changed: nothing is read again, and the mark moves to the moment of the reading.
	r.kit.Clock.Advance(10 * time.Minute)

	next := synckit.Noon().Add(10 * time.Minute).UTC().Format(time.RFC3339)

	if again := r.read(t, conn, first.Mark); len(again.Sales) != 0 || again.Mark != next+"|"+next || !again.Done {
		t.Fatalf("the second reading is %+v; want nothing and the mark %s|%s", again, next, next)
	}

	// A posting delivered and a return changed after the mark are read, and only they.
	r.kit.Clock.Advance(10 * time.Minute)
	r.sold(t, key, "2-1", time.Hour, -15*time.Minute, []map[string]any{finance(2001, "850.50")}, product(2001, "SHIRT", 1))
	r.returned(t, key, "2-1", "ClientReturn", 1, -15*time.Minute, -15*time.Minute)

	third := r.read(t, conn, next+"|"+next)
	if len(third.Sales) != 2 || third.Sales[0].Order != "2-1" || third.Sales[1].Order != "2-1" {
		t.Fatalf("the third reading is %+v; want the new sale and the new return of 2-1 only", third.Sales)
	}

	if _, err := r.adapter.Sales(t.Context(), conn, "yesterday", synckit.Noon()); err == nil {
		t.Fatal("a mark this adapter never gave was read")
	}
}

func TestEveryPageOfEveryReadingOfTheSalesIsRead(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	conn := r.conn(t, key)

	for i := range 101 {
		r.sold(t, key, fmt.Sprintf("%d-1", 100+i), time.Hour, time.Hour, []map[string]any{finance(2001, "850.50")}, product(2001, "SHIRT", 1))
		r.fboSold(t, key, fmt.Sprintf("%d-1", 900+i), "delivered", time.Hour, []map[string]any{finance(2002, "70")}, product(2002, "SOCKS", 1))
	}

	for i := range 501 {
		r.returned(t, key, fmt.Sprintf("%d-1", 100+i%101), "ClientReturn", 1, time.Hour, time.Hour)
	}

	page := r.read(t, conn, "")

	counts := map[marketplace.SaleKind]int{}
	for _, s := range page.Sales {
		counts[s.Kind]++
	}

	if counts[marketplace.SaleSold] != 202 || counts[marketplace.SaleReturned] != 501 || len(page.Sales) != 703 {
		t.Fatalf("read %v; want 101 FBS sales, 101 FBO sales and 501 returns", counts)
	}

	for path, want := range map[string]int{pathFBSList: 2, pathFBOList: 2, pathReturns: 2} {
		if got := r.callsTo(t, key, path); got != want {
			t.Errorf("%s was asked %d times, want %d: the pages of 100 postings and of 500 returns", path, got, want)
		}
	}
}

func TestADeliveredFBOPostingOfTheLastThirtyDaysIsASaleWithItsQuantityFromThePosting(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.fboSold(t, key, "7-1", "delivered", 5*24*time.Hour, []map[string]any{finance(2001, "850.50")}, product(2001, "SHIRT", 3))
	r.fboSold(t, key, "8-1", "delivering", 5*24*time.Hour, []map[string]any{finance(2001, "850.50")}, product(2001, "SHIRT", 1))
	r.fboSold(t, key, "9-1", "delivered", 40*24*time.Hour, []map[string]any{finance(2001, "850.50")}, product(2001, "SHIRT", 1))

	page := r.read(t, r.conn(t, key), "")
	if len(page.Sales) != 1 {
		t.Fatalf("Sales = %+v; want the one delivered posting of the last 30 days", page.Sales)
	}

	// The FBO list gives no quantity in its financial data: the units are the posting's own.
	sale := page.Sales[0]
	if sale.Number != "7-1/2001" || sale.Order != "7-1" || sale.Units != 3 || !same(sale.Revenue, ptr(300030)) || !same(sale.Payout, ptr(255150)) ||
		!same(asPtr(sale.Charges[0]), ptr(45075)) || sale.BuyerPrice != nil || !sale.At.IsZero() || sale.Status != "delivered" {
		t.Fatalf("the sale is %+v; want 3 units at the amounts times 3, no buyer's price (the FBO list has none) and no moment", sale)
	}
}

func TestTheDailyReadingFindsAnFBOPostingDeliveredOnItsFortiethDayAndGivesEveryPostingAsAnOrder(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	conn := r.conn(t, key)
	r.fboSold(t, key, "9-1", "delivered", 40*24*time.Hour, []map[string]any{finance(2001, "850.50")}, product(2001, "SHIRT", 2))
	r.fboSold(t, key, "10-1", "delivering", 41*24*time.Hour, nil, product(2002, "SOCKS", 1))
	r.fboSold(t, key, "11-1", "delivered", 95*24*time.Hour, []map[string]any{finance(2001, "850.50")}, product(2001, "SHIRT", 1))

	if quick := r.read(t, conn, ""); len(quick.Sales) != 0 {
		t.Fatalf("the quick reading found %+v; it reads 30 days", quick.Sales)
	}

	page, err := r.adapter.DailySales(t.Context(), conn)
	if err != nil || !page.Done {
		t.Fatalf("DailySales = %+v, %v", page, err)
	}

	if len(page.Sales) != 1 || page.Sales[0].Number != "9-1/2001" || page.Sales[0].Units != 2 || !same(page.Sales[0].Revenue, ptr(200020)) || page.Sales[0].Kind != marketplace.SaleSold {
		t.Fatalf("the sales of the daily reading are %+v; want the sale of the 40th day only: the 95th day is beyond 90", page.Sales)
	}

	// Every posting of the 90 days is an order of the feed, as the reading of the feed makes it, with its status in Ozon's words.
	rows := map[string]marketplace.FeedRow{}
	for _, row := range page.Orders {
		rows[row.Number] = row
	}

	if len(rows) != 2 || rows["9-1"].Status.State != marketplace.StateReceived || rows["10-1"].Status.State != marketplace.StateInDelivery ||
		rows["10-1"].Scheme != marketplace.SchemeFBO || rows["9-1"].Lines[0].Quantity != 2 {
		t.Fatalf("the orders of the daily reading are %+v", page.Orders)
	}

	feed, err := r.adapter.Feed(t.Context(), conn, "", synckit.Noon())
	if err != nil || len(feed.Rows) != 0 {
		t.Fatalf("the feed holds %+v, %v; the postings of 40 days ago are beyond its 30 days", feed.Rows, err)
	}
}

func TestAReturnTakesBackItsUnitsAtItsAmountsAndARefusalBeforeReceiptTakesBackNothing(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.returned(t, key, "1-1", "ClientReturn", 2, time.Hour, 3*time.Hour)

	for i, kind := range []string{"Cancellation", "FullReturn", "PartialReturn", "Unknown"} {
		r.returned(t, key, fmt.Sprintf("%d-1", 2+i), kind, 1, time.Hour, time.Hour)
	}

	page := r.read(t, r.conn(t, key), "")
	if len(page.Sales) != 5 {
		t.Fatalf("Sales = %+v; want the five returns", page.Sales)
	}

	// The amounts of a return are taken for one unit as well: 2 units at 500.00, 425.00 and 75.00. The number is the return's own.
	back := page.Sales[0]
	if back.Kind != marketplace.SaleReturned || !strings.HasPrefix(back.Number, "return/") || back.Order != "1-1" || back.Units != 2 ||
		!same(back.Revenue, ptr(100000)) || !same(back.Payout, ptr(85000)) || !slices.Equal(back.Charges, []marketplace.Amount{{Kind: commissionOf, Kopecks: 15000, Group: marketplace.GroupCommission}}) ||
		back.Currency != "RUB" || back.Card != "2001" || back.Article != "SHIRT" || back.Name != "Рубашка" || back.Status == "" ||
		!back.At.Equal(synckit.Noon().Add(-3*time.Hour)) || back.Waiting || back.Test {
		t.Fatalf("the return is %+v", back)
	}

	for _, refusal := range page.Sales[1:] {
		if refusal.Kind != marketplace.SaleRefused || refusal.Revenue != nil || refusal.Payout != nil || len(refusal.Charges) != 0 || refusal.Status == "" ||
			refusal.Units != 1 || refusal.Order == "" {
			t.Fatalf("the refusal %+v; want a refusal that takes nothing back, with Ozon's words", refusal)
		}
	}

	numbers := map[string]bool{}
	for _, s := range page.Sales {
		numbers[s.Number] = true
	}

	if len(numbers) != 5 {
		t.Fatalf("the five returns have %d numbers of their own", len(numbers))
	}
}

func TestTheHistoryIsReadByWindowsOfTheThreeSourcesAndDatedByTheMomentThePostingWasProcessed(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	conn := r.conn(t, key)
	day := 24 * time.Hour

	r.sold(t, key, "1-1", 100*day, 100*day, []map[string]any{finance(2001, "850.50")}, product(2001, "SHIRT", 1))
	r.sold(t, key, "2-1", 10*day, 10*day, []map[string]any{finance(2001, "850.50")}, product(2001, "SHIRT", 1))
	r.fboSold(t, key, "3-1", "delivered", 100*day, []map[string]any{finance(2002, "70")}, product(2002, "SOCKS", 1))
	r.fboSold(t, key, "4-1", "delivered", 10*day, []map[string]any{finance(2002, "70")}, product(2002, "SOCKS", 1))
	r.returned(t, key, "5-1", "ClientReturn", 1, 100*day, 100*day)
	r.returned(t, key, "6-1", "ClientReturn", 1, 10*day, 10*day)

	from, to := synckit.Noon().Add(-120*day), synckit.Noon().Add(-60*day)

	old, err := r.adapter.SalesWindow(t.Context(), conn, from, to)
	if err != nil || !old.Done || old.Mark != to.UTC().Format(time.RFC3339) {
		t.Fatalf("SalesWindow = %+v, %v; want the window's end as the mark", old, err)
	}

	orders := []string{}
	for _, s := range old.Sales {
		orders = append(orders, s.Order)
	}

	slices.Sort(orders)

	if !slices.Equal(orders, []string{"1-1", "3-1", "5-1"}) {
		t.Fatalf("the window holds the orders %v; want the three of 100 days ago", orders)
	}

	// A posting first read by the history is dated by the moment it was processed; a return by the day it was given back.
	if got := byNumber(t, old.Sales, "1-1/2001").At; !got.Equal(synckit.Noon().Add(-100 * day)) {
		t.Errorf("the FBS sale is dated %v, want the moment it was processed", got)
	}

	if got := byNumber(t, old.Sales, "3-1/2002").At; !got.Equal(synckit.Noon().Add(-100 * day)) {
		t.Errorf("the FBO sale is dated %v, want the moment it was created", got)
	}

	if got := old.Sales[len(old.Sales)-1]; got.Kind != marketplace.SaleReturned || !got.At.Equal(synckit.Noon().Add(-100*day)) {
		t.Errorf("the return is %+v; want it dated by the day it was given back", got)
	}

	recent, err := r.adapter.SalesWindow(t.Context(), conn, synckit.Noon().Add(-30*day), synckit.Noon())
	if err != nil || len(recent.Sales) != 3 {
		t.Fatalf("the last 30 days: %+v, %v; want the three of 10 days ago", recent.Sales, err)
	}
}

func TestEveryPageOfAWindowOfTheHistoryIsRead(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)

	for i := range 101 {
		r.sold(t, key, fmt.Sprintf("%d-1", 100+i), time.Hour, time.Hour, nil, product(2001, "SHIRT", 1))
		r.fboSold(t, key, fmt.Sprintf("%d-1", 900+i), "delivered", time.Hour, nil, product(2002, "SOCKS", 1))
	}

	page, err := r.adapter.SalesWindow(t.Context(), r.conn(t, key), synckit.Noon().Add(-24*time.Hour), synckit.Noon().Add(time.Hour))
	if err != nil || len(page.Sales) != 202 || r.callsTo(t, key, pathFBSList) != 2 || r.callsTo(t, key, pathFBOList) != 2 {
		t.Fatalf("SalesWindow read %d records, %v; want 202 in two pages of each list", len(page.Sales), err)
	}
}

func TestAWindowOzonRefusesIsRefusedInOzonsWordsAndNothingIsKept(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.sold(t, key, "1-1", time.Hour, time.Hour, nil, product(2001, "SHIRT", 1))

	// A window of more than a year is the one thing Ozon states a limit for (PERIOD_IS_TOO_LONG).
	page, err := r.adapter.SalesWindow(t.Context(), r.conn(t, key), synckit.Noon().AddDate(-2, 0, 0), synckit.Noon())

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != "PERIOD_IS_TOO_LONG" || refusal.Params["text"] != "PERIOD_IS_TOO_LONG" || len(page.Sales) != 0 {
		t.Fatalf("SalesWindow = %+v, %v; want Ozon's word PERIOD_IS_TOO_LONG as the refusal's code and its words", page, err)
	}
}

// salesReading is one of the readings of sales: the category of the key it needs, the method of Ozon it asks and the records it
// reads. Each reads the three records of prepareParts, one of each part.
type salesReading struct {
	name    string
	missing string
	path    string
	read    func(t *testing.T, r *rig, conn marketplace.Conn) ([]marketplace.Sale, error)
}

// prepareParts makes the one record each part of the sales finds inside the last day: a delivered FBS posting, a delivered FBO
// posting and a return.
func prepareParts(t *testing.T, r *rig, key marketplace.Key) {
	t.Helper()

	r.sold(t, key, "1-1", time.Hour, time.Hour, nil, product(2001, "SHIRT", 1))
	r.fboSold(t, key, "2-1", "delivered", time.Hour, nil, product(2002, "SOCKS", 1))
	r.returned(t, key, "3-1", "ClientReturn", 1, time.Hour, time.Hour)
}

func salesReadings() []salesReading {
	reads := map[string]func(t *testing.T, r *rig, conn marketplace.Conn) ([]marketplace.Sale, error){
		"quick": func(t *testing.T, r *rig, conn marketplace.Conn) ([]marketplace.Sale, error) {
			page, err := r.adapter.Sales(t.Context(), conn, "", synckit.Noon().Add(-24*time.Hour))

			return page.Sales, err
		},
		"window": func(t *testing.T, r *rig, conn marketplace.Conn) ([]marketplace.Sale, error) {
			page, err := r.adapter.SalesWindow(t.Context(), conn, synckit.Noon().Add(-24*time.Hour), synckit.Noon().Add(time.Hour))

			return page.Sales, err
		},
	}

	var list []salesReading

	for _, which := range []string{"quick", "window"} {
		list = append(list,
			salesReading{name: which + " FBS sales", missing: "sales_fbs", path: pathFBSList, read: reads[which]},
			salesReading{name: which + " FBO sales", missing: "posting_fbo", path: pathFBOList, read: reads[which]},
			salesReading{name: which + " returns", missing: "returns", path: pathReturns, read: reads[which]},
		)
	}

	return list
}

func TestAReadingOfSalesThatTheKeyMayNotMakeReadsNothingOfThatPartAndAsksNobodyForIt(t *testing.T) {
	t.Parallel()

	r := newRig(t)

	for _, tc := range salesReadings() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			key := r.key(t)
			prepareParts(t, r, key)

			// Each reading finds a record of each of the three parts; the key lacks one part, so the other two are read.
			list, err := tc.read(t, r, r.conn(t, key, tc.missing))
			if err != nil || len(list) != 2 {
				t.Fatalf("read %d records, %v; want the two of the other parts and no error", len(list), err)
			}

			if got := r.callsTo(t, key, tc.path); got != 0 {
				t.Errorf("%s was asked %d times by a key that lacks %s", tc.path, got, tc.missing)
			}
		})
	}
}

func TestAKeyWithNoPartOfTheSalesReadsAnEmptyLastPageWithTheMarkItHad(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.sold(t, key, "1-1", time.Hour, time.Hour, nil, product(2001, "SHIRT", 1))

	conn := r.conn(t, key, "sales_fbs", "posting_fbo", "returns")
	earlier := synckit.Noon().Add(-24 * time.Hour).UTC().Format(time.RFC3339)

	page, err := r.adapter.Sales(t.Context(), conn, "", synckit.Noon().Add(-24*time.Hour))
	if err != nil || len(page.Sales) != 0 || !page.Done || page.Mark != earlier+"|"+earlier {
		t.Fatalf("Sales = %+v, %v; want an empty last page that keeps the mark it started at, so that a key that gets the parts back reads from there", page, err)
	}

	daily, err := r.adapter.DailySales(t.Context(), conn)
	if err != nil || len(daily.Sales) != 0 || len(daily.Orders) != 0 || !daily.Done {
		t.Fatalf("DailySales = %+v, %v; want an empty last page", daily, err)
	}

	if calls := r.callsTo(t, key, pathFBSList) + r.callsTo(t, key, pathFBOList) + r.callsTo(t, key, pathReturns); calls != 0 {
		t.Errorf("Ozon was asked %d times by a key that lacks every part", calls)
	}
}

func TestAKeyOzonRefusesAMethodForAfterItsRolesAllowedItReadsNothingOfThatPart(t *testing.T) {
	t.Parallel()

	r := newRig(t)

	for _, tc := range salesReadings() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			key := r.key(t)
			prepareParts(t, r, key)

			// The connection says nothing is missing, so the reading asks; Ozon's refusal «missing a required role» ends that part with
			// no records and no error, and the other parts are read.
			if err := fakekit.NewControl(r.kit.URL, key["api_key"], r.kit.HTTP).QueueFault(t.Context(), fakekit.Fault{
				Kind: fakekit.FaultRefuse, PathPrefix: tc.path, Status: http.StatusForbidden,
				Body: `{"code":7,"message":"Api-Key is missing a required role for a method","details":[]}`,
			}); err != nil {
				t.Fatalf("QueueFault: %v", err)
			}

			list, err := tc.read(t, r, r.conn(t, key))
			if err != nil || len(list) != 2 {
				t.Fatalf("read %d records, %v; want the two of the other parts and no error", len(list), err)
			}
		})
	}
}

func TestEveryReadingOfSalesPassesOnOzonsRefusalsAndFailures(t *testing.T) {
	t.Parallel()

	deactivated := `{"code":7,"message":"Api-key is deactivated, use another one or generate a new one","details":[]}`

	cases := []struct {
		name  string
		fault fakekit.Fault
		check func(t *testing.T, err error)
	}{
		{
			name:  "the key is deactivated",
			fault: fakekit.Fault{Kind: fakekit.FaultRefuse, Status: http.StatusForbidden, Body: deactivated},
			check: func(t *testing.T, err error) {
				t.Helper()

				var refusal *marketplace.Refusal
				if !errors.As(err, &refusal) || refusal.Code != "key_deactivated" || !refusal.StopsJobs {
					t.Fatalf("error %v; want the key deactivated", err)
				}
			},
		},
		{
			name:  "a limit is met that lasts",
			fault: fakekit.Fault{Kind: fakekit.FaultRateLimited, RetryAfterSeconds: 3600},
			check: func(t *testing.T, err error) {
				t.Helper()

				var call *marketplace.CallError
				if !errors.As(err, &call) || call.Outcome != "limited" || call.RetryAt.IsZero() {
					t.Fatalf("error %v; want the limit with the moment to come back at", err)
				}
			},
		},
		{
			name:  "Ozon keeps failing",
			fault: fakekit.Fault{Kind: fakekit.FaultServerError, Count: 10},
			check: func(t *testing.T, err error) {
				t.Helper()

				var call *marketplace.CallError
				if !errors.As(err, &call) || call.Outcome != "server_error" {
					t.Fatalf("error %v; want Ozon's failure", err)
				}
			},
		},
		{
			name:  "Ozon refuses the request in its words",
			fault: fakekit.Fault{Kind: fakekit.FaultRefuse, Status: http.StatusBadRequest, Body: `{"code":3,"message":"PERIOD_IS_TOO_LONG","details":[]}`},
			check: func(t *testing.T, err error) {
				t.Helper()

				var refusal *marketplace.Refusal
				if !errors.As(err, &refusal) || refusal.Code != "PERIOD_IS_TOO_LONG" || refusal.Params["text"] != "PERIOD_IS_TOO_LONG" {
					t.Fatalf("error %v; want Ozon's word as the refusal's code", err)
				}
			},
		},
		{
			name:  "Ozon refuses the request in other words",
			fault: fakekit.Fault{Kind: fakekit.FaultRefuse, Status: http.StatusBadRequest, Body: `{"code":3,"message":"the period is wrong","details":[]}`},
			check: func(t *testing.T, err error) {
				t.Helper()

				var refusal *marketplace.Refusal
				if !errors.As(err, &refusal) || refusal.Code != "request_refused" || refusal.Params["text"] != "the period is wrong" || refusal.Params["status"] != http.StatusBadRequest {
					t.Fatalf("error %v; want the request refused with Ozon's words and its status", err)
				}
			},
		},
	}

	r := newRig(t)

	for _, reading := range salesReadings() {
		for _, tc := range cases {
			t.Run(reading.name+": "+tc.name, func(t *testing.T) {
				t.Parallel()

				key := r.key(t)
				prepareParts(t, r, key)

				fault := tc.fault
				fault.PathPrefix = reading.path

				if err := fakekit.NewControl(r.kit.URL, key["api_key"], r.kit.HTTP).QueueFault(t.Context(), fault); err != nil {
					t.Fatalf("QueueFault: %v", err)
				}

				list, err := reading.read(t, r, r.conn(t, key))
				tc.check(t, err)

				if len(list) != 0 {
					t.Errorf("the failed reading gave %+v", list)
				}
			})
		}
	}
}

// newGarbledRig is the fake Ozon with one method answering 200 with a body of the test's own, which Ozon never writes.
func newGarbledRig(t *testing.T, path, body string) *rig {
	t.Helper()

	kit := synckit.NewFor(t, func(clk *clock.Fixed) http.Handler {
		fake := fakeozon.New(fakeozon.Options{Clock: clk, Delay: fakekit.ClockDelayer{Clock: clk}}).Handler()

		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if req.Method == http.MethodPost && strings.HasSuffix(req.URL.Path, path) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, body)

				return
			}

			fake.ServeHTTP(w, req)
		})
	})

	return &rig{kit: kit, adapter: ozon.New(ozon.Options{TestBase: kit.URL, Clock: kit.Clock})}
}

func TestAnAnswerThatIsNotWhatOzonWritesIsAnErrorAndNotAnEmptyList(t *testing.T) {
	t.Parallel()

	for _, reading := range salesReadings() {
		for name, body := range map[string]string{
			"JSON that is cut short":  `{"postings": [`,
			"JSON of another shape":   `{"postings": "none", "returns": 7}`,
			"an amount that is a lie": `{"postings": [{"posting_number": 5}], "returns": [{"id": "x"}]}`,
		} {
			t.Run(reading.name+": "+name, func(t *testing.T) {
				t.Parallel()

				r := newGarbledRig(t, reading.path, body)
				key := r.key(t)
				prepareParts(t, r, key)

				list, err := reading.read(t, r, r.conn(t, key))
				if err == nil || len(list) != 0 {
					t.Fatalf("read %+v, %v; want an error and nothing of it", list, err)
				}
			})
		}
	}
}

func TestADailyReadingPassesOnOzonsRefusalAndKeepsItsOrdersOut(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.fboSold(t, key, "9-1", "delivered", 40*24*time.Hour, nil, product(2001, "SHIRT", 1))

	if err := fakekit.NewControl(r.kit.URL, key["api_key"], r.kit.HTTP).QueueFault(t.Context(), fakekit.Fault{
		Kind: fakekit.FaultServerError, PathPrefix: pathFBOList, Count: 10,
	}); err != nil {
		t.Fatalf("QueueFault: %v", err)
	}

	page, err := r.adapter.DailySales(t.Context(), r.conn(t, key))
	if err == nil || len(page.Sales) != 0 || len(page.Orders) != 0 {
		t.Fatalf("DailySales = %+v, %v; want Ozon's failure and nothing read", page, err)
	}
}

func TestADailyReadingOfAKeyThatLacksTheProductsLevelGivesItsOrdersWithoutBarcodes(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.fboSold(t, key, "9-1", "delivered", 40*24*time.Hour, nil, product(2001, "SHIRT", 1))

	page, err := r.adapter.DailySales(t.Context(), r.conn(t, key, "product"))
	if err != nil || len(page.Orders) != 1 || page.Orders[0].Lines[0].Barcodes != nil || len(page.Sales) != 1 {
		t.Fatalf("DailySales = %+v, %v; want the order without barcodes and its sale", page, err)
	}
}

func TestNothingOfTheBuyerReachesARecordOfTheSales(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	r.sold(t, key, "1-1", time.Hour, time.Hour, []map[string]any{finance(2001, "850.50")}, product(2001, "SHIRT", 1))

	text := fmt.Sprintf("%+v", r.read(t, r.conn(t, key), "").Sales)
	for _, buyer := range fakeozon.BuyerValues() {
		if strings.Contains(text, buyer) {
			t.Fatalf("the buyer's %q reached a record: %s", buyer, text)
		}
	}
}

func TestTheDescriptionClaimsTheSalesAndSaysHowFarBackTheyAreRead(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	d := r.adapter.Describe()

	if !d.Supports(marketplace.SalesRead) || !r.adapter.Capable(marketplace.SalesRead, false) || d.SalesHistory != 365*24*time.Hour ||
		d.OwnOrdersWindow != 90*24*time.Hour {
		t.Fatalf("the description is %+v; want sales.read, a history of 365 days and the own orders of 90", d)
	}

	for _, claimed := range []marketplace.Capability{marketplace.SalesNamed} {
		if d.Supports(claimed) {
			t.Errorf("the adapter claims %s", claimed)
		}
	}

	categories := map[string]string{pathFBSList: "sales_fbs", pathReturns: "returns"}

	for _, route := range r.adapter.Routes() {
		if want, has := categories[route.Template]; has && (route.Category != want || route.Write || route.Method != http.MethodPost) {
			t.Errorf("%s is %+v; want a read of the category %s", route.Template, route, want)
		}
	}
}

// asPtr is the kopecks of an amount, for a comparison with an optional one.
func asPtr(a marketplace.Amount) *int64 { return &a.Kopecks }

// The two readings of Plan 10 (the list of FBS postings that gives the sales, the list of returns) are each decided by the key's own
// list of methods: a key that lacks one is accepted, and that category is a note. Which role opens either is not documented (OSM
// gap 7), so none names a level to add.
func TestTheKeyCheckNotesTheSalesAndTheReturnsTheKeyMayNotRead(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	base := []string{
		"/v4/posting/fbs/unfulfilled/list", "/v3/posting/fbs/get", "/v2/warehouse/list", "/v3/posting/fbo/list", "/v3/product/info/list",
		"/v1/seller/info", "/v3/product/list", "/v1/product/info/warehouse/stocks", "/v1/product/info/stocks-by-warehouse/fbo", "/v1/warehouse/ozon/list",
	}

	cases := []struct {
		name    string
		methods []string
		want    []string
	}{
		{name: "neither", methods: base, want: []string{"posting_fbs_write", "sales_fbs", "returns", "accruals", "balance", "stock_transit"}},
		{name: "the list of FBS postings only", methods: append(slices.Clone(base), pathFBSList), want: []string{"posting_fbs_write", "returns", "accruals", "balance", "stock_transit"}},
		{name: "the list of returns only", methods: append(slices.Clone(base), pathReturns), want: []string{"posting_fbs_write", "sales_fbs", "accruals", "balance", "stock_transit"}},
		{name: "both", methods: append(slices.Clone(base), pathFBSList, pathReturns), want: []string{"posting_fbs_write", "accruals", "balance", "stock_transit"}},
		{name: "the beginnings of both paths", methods: append(slices.Clone(base), "/v4/posting/fbs", "/v1/returns"), want: []string{"posting_fbs_write", "accruals", "balance", "stock_transit"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			key := r.key(t, rolesOf(tc.methods...))
			facts, _, _ := r.adapter.ReadKey(key, synckit.Noon())

			checked, err := r.adapter.CheckKey(t.Context(), r.conn(t, key), facts)
			if err != nil || !slices.Equal(checked.MissingCategories, tc.want) {
				t.Fatalf("CheckKey = %v, %v; want missing %v", checked.MissingCategories, err, tc.want)
			}
		})
	}
}
