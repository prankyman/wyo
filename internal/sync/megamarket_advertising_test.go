package sync_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
	fakemegamarket "github.com/prankyman/wyo/internal/fakes/megamarket"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/megamarket"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// megamarketCampaigns is how many campaigns the made-up advertising of Мегамаркет has, and megamarketDaysEach how many days each of
// them spent on, a month apart across the year.
const (
	megamarketCampaigns = 5
	megamarketDaysEach  = 12
)

// TestADayOfMegamarketAdvertisingAsksOneReportAtATime is rule R5's budget test for Мегамаркет's advertising report (Plan 16, sections
// D and F): the advertising job wakes every 10 minutes through a made-up day — the recent seven days once, and the history of a year a
// window of a week at a time — for an account with 5 campaigns that spent on days across the year, against the fake Мегамаркет. A
// report is made for each of the 365 days (one report asks for one day), and never more than one report of the account is active:
// each is asked, looked at until it is done and fetched before the next is asked, so the sixth-report limit of five (MMC F2) is
// never met and the fake never answers 429. The three methods of the report spend the account's one budget, one request a second
// (section F), and the adapter waits five seconds before each look at a report that is being made; no reading fails, and the history
// of a year is done.
func TestADayOfMegamarketAdvertisingAsksOneReportAtATime(t *testing.T) {
	t.Parallel()

	kit := synckit.NewInProcess(t, func(clk *clock.Fixed) http.Handler {
		return fakemegamarket.New(fakemegamarket.Options{Clock: clk, Delay: fakekit.ClockDelayer{Clock: clk}}).Handler()
	})

	adapter := megamarket.New(megamarket.Options{TestBase: kit.URL, Clock: kit.Clock, Wait: fakekit.ClockDelayer{Clock: kit.Clock}.Wait})
	engine, _ := kit.Engine(t, adapter)
	account, key := megamarketAccount(t, kit, adapter, "advertising")
	control := megamarketControl(kit, key)

	megamarketCatalogue(t, control, 3)

	// Each campaign spent on 12 days, 30 days apart, the first of them a day before the made-up moment, through an advertisement tied
	// to the product of goodsId 1000: no two campaigns on one day.
	var rows []map[string]any

	for n := range megamarketCampaigns {
		id := fmt.Sprint(5001 + n)

		for month := range megamarketDaysEach {
			day := kit.Clock.Now().AddDate(0, 0, -1-n-30*month).Format(time.DateOnly)

			rows = append(rows, map[string]any{
				"day": day, "campaignId": id, "campaignName": "Кампания " + id, "adId": id + "1", "adKind": "Поиск", "productId": "1000",
				"productName": "Товар 0", "query": "запрос", "shows": 1000, "clicks": 50, "toCart": 10, "salesCount": 4, "salesSum": "6000.00",
				"bonus": "10.50", "prepaid": "100.00", "offset": "20.25",
			})
		}
	}

	controlDo(t, control, "/__control/campaigns", map[string]any{"rows": rows}, nil)

	end := kit.Clock.Now().Add(14 * time.Hour)
	wakes := 0

	for kit.Clock.Now().Before(end) {
		if err := engine.RunAdvertising(t.Context()); err != nil {
			t.Fatalf("RunAdvertising at %v: %v", kit.Clock.Now(), err)
		}

		wakes++

		kit.Clock.Advance(10 * time.Minute)
	}

	state, err := engine.AdvertisingOf(t.Context(), account.ID)
	if err != nil {
		t.Fatalf("AdvertisingOf: %v", err)
	}

	if !state.Done || state.Stopped != nil || state.ReadAt.IsZero() {
		t.Errorf("after %d wakes the advertising state is %+v, want the recent days read and the history of a year done", wakes, state)
	}

	calls, err := control.Calls(t.Context())
	if err != nil {
		t.Fatalf("Calls: %v", err)
	}

	checkReportsOneAtATime(t, calls)

	var seen struct {
		Asked   int `json:"asked"`
		Most    int `json:"most"`
		Refused int `json:"refused"`
	}

	controlDo(t, control, "/__control/reports", map[string]any{}, &seen)

	// 365 days: the recent 7 and the 358 before them, one report each; never two active at once, and none refused for the limit.
	if seen.Asked != 365 || seen.Most != 1 || seen.Refused != 0 {
		t.Errorf("the fake counts %+v, want 365 reports asked, at most 1 active at once and none refused", seen)
	}

	checkAdvertisingStored(t, kit, megamarketCampaigns*megamarketDaysEach)

	t.Logf("%d wakes, %d report calls, %d reports", wakes, len(reportCalls(calls)), seen.Asked)
}

// TestMegamarketsAdvertisingAndOrdersSpendTheAccountsOneBudget is rule R5's test of the account's one budget (Plan 16, section F:
// «All through Plan 15's one budget of the account (one request a second, one in flight)»): the advertising reading of a wake and the
// reading of the orders right after it spend one budget, so no two calls of the account come within a second of each other and the
// fake Мегамаркет, which holds a token to that budget across every method, never answers 429.
func TestMegamarketsAdvertisingAndOrdersSpendTheAccountsOneBudget(t *testing.T) {
	t.Parallel()

	kit := synckit.NewInProcess(t, func(clk *clock.Fixed) http.Handler {
		return fakemegamarket.New(fakemegamarket.Options{Clock: clk, Delay: fakekit.ClockDelayer{Clock: clk}}).Handler()
	})

	adapter := megamarket.New(megamarket.Options{TestBase: kit.URL, Clock: kit.Clock, Wait: fakekit.ClockDelayer{Clock: kit.Clock}.Wait})
	engine, _ := kit.Engine(t, adapter)
	_, key := megamarketAccount(t, kit, adapter, "one budget")
	control := megamarketControl(kit, key)

	megamarketCatalogue(t, control, 1)
	megamarketShipmentsAt(t, kit, key, 3, kit.Clock.Now().Add(-2*time.Hour))
	controlDo(t, control, "/__control/campaigns", map[string]any{"rows": []map[string]any{{
		"day": kit.Clock.Now().AddDate(0, 0, -1).Format(time.DateOnly), "campaignId": "5001", "campaignName": "Кампания", "adId": "50011",
		"adKind": "Поиск", "productId": "1000", "productName": "Товар 0", "query": "запрос", "shows": 100, "clicks": 5, "toCart": 1,
		"salesCount": 1, "salesSum": "1000.00", "bonus": "0", "prepaid": "10.00", "offset": "0",
	}}}, nil)

	for range 3 {
		if err := engine.RunAdvertising(t.Context()); err != nil {
			t.Fatalf("RunAdvertising at %v: %v", kit.Clock.Now(), err)
		}

		if err := engine.RunOrders(t.Context()); err != nil {
			t.Fatalf("RunOrders at %v: %v", kit.Clock.Now(), err)
		}

		kit.Clock.Advance(10 * time.Minute)
	}

	calls, err := control.Calls(t.Context())
	if err != nil {
		t.Fatalf("Calls: %v", err)
	}

	var before time.Time

	reports, orders := 0, 0

	for _, c := range calls {
		if c.Status == http.StatusTooManyRequests {
			t.Errorf("%s at %v was answered 429: the account's one budget was not kept", c.Path, c.At)
		}

		if !before.IsZero() && c.At.Sub(before) < time.Second {
			t.Errorf("%s at %v came %v after the call before it, want at least the account's one second", c.Path, c.At, c.At.Sub(before))
		}

		before = c.At

		switch {
		case strings.Contains(c.Path, "/report/v1/"):
			reports++
		case strings.Contains(c.Path, "/orderService/"):
			orders++
		}
	}

	if reports == 0 || orders == 0 {
		t.Fatalf("%d calls of the report and %d of the orders: the test did not make both readings", reports, orders)
	}
}

// reportCalls are the calls of the three methods of the advertising report, in order.
func reportCalls(calls []fakekit.Call) []fakekit.Call {
	var out []fakekit.Call

	for _, c := range calls {
		if strings.Contains(c.Path, "/report/v1/") {
			out = append(out, c)
		}
	}

	return out
}

// checkReportsOneAtATime walks the calls of the report: each report is asked, looked at once or more and fetched before the next is
// asked, no call is refused, no two come within the account's one second, and a look comes at least the adapter's five seconds after
// the call before it.
func checkReportsOneAtATime(t *testing.T, calls []fakekit.Call) {
	t.Helper()

	const (
		asking = iota
		looking
		fetched
	)

	state, asked, fetches := fetched, 0, 0

	var before time.Time

	for _, c := range reportCalls(calls) {
		step := c.Path[strings.LastIndex(c.Path, "/report/v1/")+len("/report/v1/"):]

		if c.Status != http.StatusOK {
			t.Fatalf("%s was answered %d at %v, want 200", c.Path, c.Status, c.At)
		}

		if !before.IsZero() && c.At.Sub(before) < time.Second {
			t.Fatalf("%s at %v came %v after the call before it, want at least the account's one second", c.Path, c.At, c.At.Sub(before))
		}

		if step == "status/get" && c.At.Sub(before) < 5*time.Second {
			t.Fatalf("the look %s at %v came %v after the call before it, want at least the adapter's five seconds", c.Path, c.At, c.At.Sub(before))
		}

		before = c.At

		switch {
		case step == "ads/create" && state == fetched:
			state = asking
			asked++
		case step == "status/get" && (state == asking || state == looking):
			state = looking
		case step == "file/get" && state == looking:
			state = fetched
			fetches++
		default:
			t.Fatalf("%s at %v came while the report before was in the state %d: a report is asked, looked at and fetched before the next", c.Path, c.At, state)
		}
	}

	if state != fetched || asked != fetches || asked == 0 {
		t.Errorf("%d reports asked and %d fetched, the last in the state %d, want as many and all fetched", asked, fetches, state)
	}
}

// checkAdvertisingStored checks what the engine kept of the reports: the billed spend of each campaign and each day, and the part of
// it tied to the product, 130.75 roubles each.
func checkAdvertisingStored(t *testing.T, kit *synckit.Kit, want int) {
	t.Helper()

	spend, err := kit.Store.Read().AdvertisingSpendOfDays(t.Context(), "2000-01-01", "2100-01-01")
	if err != nil {
		t.Fatalf("AdvertisingSpendOfDays: %v", err)
	}

	billed, attributed := 0, 0

	for _, s := range spend {
		if s.Amount != 13075 || s.Bonus != 1050 || s.Currency != "RUB" {
			t.Errorf("the amount %+v is not 130.75 roubles with 10.50 of bonuses", s)
		}

		switch s.Role {
		case marketplace.SpendBilled:
			billed++
		case marketplace.SpendAttributed:
			attributed++

			if s.Card != "1000" || s.Article != "1000" {
				t.Errorf("the attributed amount %+v does not name its product by the number the report gave", s)
			}
		}
	}

	if billed != want || attributed != want {
		t.Errorf("%d billed and %d attributed amounts kept, want %d of each", billed, attributed, want)
	}
}
