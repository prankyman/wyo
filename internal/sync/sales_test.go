package sync_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/sync"
	"github.com/prankyman/wyo/internal/testkit/memadapter"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// salesRig is the engine in Moscow's time in front of a selling marketplace in memory.
type salesRig struct {
	*memoryRig

	book *memadapter.SalesBook
}

func newSalesRig(t *testing.T, adapter *memadapter.Adapter, registered marketplace.Adapter, book *memadapter.SalesBook) *salesRig {
	t.Helper()

	r := newMemoryRigOf(t, adapter, registered)
	r.engine = sync.NewEngine(sync.EngineOptions{
		Store: r.kit.Store, Caller: r.kit.Caller, Registry: registeredOnly(t, registered), Journal: r.kit.Journal, Clock: r.kit.Clock,
		Log: r.kit.Logger(), Location: synckit.Noon().Location(),
	})

	return &salesRig{memoryRig: r, book: book}
}

func registeredOnly(t *testing.T, a marketplace.Adapter) *marketplace.Registry {
	t.Helper()

	registry := marketplace.NewRegistry()
	if err := registry.Register(a); err != nil {
		t.Fatalf("Register: %v", err)
	}

	return registry
}

func (r *salesRig) run(t *testing.T) {
	t.Helper()

	if err := r.engine.RunSales(t.Context()); err != nil {
		t.Fatalf("RunSales: %v", err)
	}
}

// numbers lists the records the store keeps of the days around noon, by number.
func (r *salesRig) numbers(t *testing.T) []string {
	t.Helper()

	list, err := r.kit.Store.Read().SalesOfDays(t.Context(), "2000-01-01", "2100-01-01")
	if err != nil {
		t.Fatalf("SalesOfDays: %v", err)
	}

	var out []string
	for _, s := range list {
		out = append(out, s.Number)
	}

	slices.Sort(out)

	return out
}

func (r *salesRig) mark(t *testing.T, feed string) string {
	t.Helper()

	mark, err := r.kit.Store.Read().Mark(t.Context(), r.account.ID, feed)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("Mark: %v", err)
	}

	return mark
}

func sold(number string, at time.Time, payout int64) marketplace.Sale {
	return marketplace.Sale{
		Number: number, Kind: marketplace.SaleSold, Order: "o-" + number, Product: "p1", Barcode: "4601", Article: "SHIRT", Units: 1,
		At: at, Revenue: one(150000), Payout: one(payout), Currency: marketplace.Rouble, Status: "Продажа",
		Charges: []marketplace.Amount{{Kind: "Комиссия", Kopecks: 150000 - payout}},
	}
}

func TestTheSalesAreReadOnFromTheMarkAndTheFirstReadingReachesBackToTheStartOfTheHistory(t *testing.T) {
	t.Parallel()

	selling := memadapter.NewSelling(2)
	r := newSalesRig(t, selling.Adapter, selling, selling.SalesBook)
	noon := synckit.Noon()

	for i, at := range []time.Time{noon.Add(-time.Hour), noon.Add(-48 * time.Hour), noon.Add(-89 * 24 * time.Hour), noon.Add(-91 * 24 * time.Hour)} {
		selling.PutSale(sold(string(rune('a'+i)), at, 120000))
	}

	r.run(t)

	if got, want := r.numbers(t), []string{"a", "b", "c"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("kept %v, want %v: the record older than the history is not read", got, want)
	}

	if since := selling.Since(); len(since) != 1 || !since[0].Equal(noon.Add(-90*24*time.Hour)) {
		t.Fatalf("the first reading started at %v, want 90 days back", since)
	}

	changed := sold("a", noon.Add(-time.Hour), 119000)
	selling.PutSale(changed)
	r.run(t)

	marks := selling.Marks()
	if want := []string{"", "0:2", "4:0"}; !reflect.DeepEqual(marks, want) || r.mark(t, "sales") != "5:0" {
		t.Fatalf("read from %v, kept %q; want %v: each page from the last one's mark, the next reading from the kept mark", marks,
			r.mark(t, "sales"), want)
	}

	list, err := r.kit.Store.Read().SalesOfOrder(t.Context(), r.account.ID, "o-a")
	if err != nil || len(list) != 1 || *list[0].Payout != 119000 || list[0].Charges[0].Amount != 31000 || list[0].Day != "2026-11-18" {
		t.Fatalf("the changed record: %+v, %v", list, err)
	}
}

func TestAReadingOfSalesThatChangedNothingWritesNothingAndAFailedOneKeepsTheMark(t *testing.T) {
	t.Parallel()

	selling := memadapter.NewSelling(5)
	r := newSalesRig(t, selling.Adapter, selling, selling.SalesBook)
	selling.PutSale(sold("a", synckit.Noon(), 120000))

	r.run(t)
	kept := r.mark(t, "sales")

	selling.Fail(errors.New("no connection"))
	r.run(t)

	if r.mark(t, "sales") != kept {
		t.Fatalf("a failed reading moved the mark from %q to %q", kept, r.mark(t, "sales"))
	}

	selling.Fail(nil)
	r.run(t)

	list, err := r.kit.Store.Read().SalesOfOrder(t.Context(), r.account.ID, "o-a")
	if err != nil || len(list) != 1 || !list[0].ReadAt.Equal(synckit.Noon()) {
		t.Fatalf("the record was written again by a reading that changed nothing: %+v, %v", list, err)
	}
}

func TestTheHistoryIsReadACalendarMonthAReadingBackToItsStartAndThenNoMore(t *testing.T) {
	t.Parallel()

	selling := memadapter.NewWindowSelling(10)
	r := newSalesRig(t, selling.Adapter, selling, selling.SalesBook)
	noon := synckit.Noon() // 2026-11-18 12:00 in Moscow
	msk := noon.Location()

	selling.PutSale(sold("october", time.Date(2026, 10, 5, 10, 0, 0, 0, msk), 120000))

	for range 5 {
		r.run(t)
	}

	want := [][2]time.Time{
		{time.Date(2026, 11, 1, 0, 0, 0, 0, msk), noon},
		{time.Date(2026, 10, 1, 0, 0, 0, 0, msk), time.Date(2026, 11, 1, 0, 0, 0, 0, msk)},
		{time.Date(2026, 9, 1, 0, 0, 0, 0, msk), time.Date(2026, 10, 1, 0, 0, 0, 0, msk)},
		{noon.Add(-90 * 24 * time.Hour), time.Date(2026, 9, 1, 0, 0, 0, 0, msk)},
	}

	got := selling.Windows()
	if len(got) != len(want) {
		t.Fatalf("windows %v, want %v", got, want)
	}

	for i := range want {
		if !got[i][0].Equal(want[i][0]) || !got[i][1].Equal(want[i][1]) {
			t.Fatalf("window %d is %v, want %v", i, got[i], want[i])
		}
	}

	if since := selling.Since(); len(since) != 1 || !since[0].Equal(noon) {
		t.Fatalf("the quick reading of a marketplace read by windows started at %v, want now", since)
	}

	state, err := r.engine.SalesHistory(t.Context(), r.account.ID)
	if err != nil || !state.Done || state.Stopped != nil || !reflect.DeepEqual(r.numbers(t), []string{"october"}) {
		t.Fatalf("the history %+v, %v; kept %v", state, err, r.numbers(t))
	}
}

func TestAWindowTheMarketplaceRefusesEndsTheHistoryWithItsWordsAndLeavesTheAccountWorking(t *testing.T) {
	t.Parallel()

	selling := memadapter.NewWindowSelling(10)
	r := newSalesRig(t, selling.Adapter, selling, selling.SalesBook)
	msk := synckit.Noon().Location()
	selling.RefuseWindowsBefore(time.Date(2026, 10, 1, 0, 0, 0, 0, msk))

	r.run(t)

	state, err := r.engine.SalesHistory(t.Context(), r.account.ID)
	if err != nil || state.Done || !state.ReadBackTo.Equal(time.Date(2026, 11, 1, 0, 0, 0, 0, msk)) {
		t.Fatalf("after one window the history is %+v, %v; want read back to 1 November", state, err)
	}

	for range 3 {
		r.run(t)
	}

	if n := len(selling.Windows()); n != 3 {
		t.Fatalf("%d windows asked, want November, October and the refused September", n)
	}

	state, err = r.engine.SalesHistory(t.Context(), r.account.ID)
	if err != nil || !state.Done || state.Stopped == nil || state.Stopped.Code != memadapter.CodeWindowRefused ||
		state.Stopped.Text != "Период слишком старый" || !state.ReadBackTo.Equal(time.Date(2026, 10, 1, 0, 0, 0, 0, msk)) {
		t.Fatalf("the history %+v, %v", state, err)
	}

	accounts, err := r.kit.Store.Read().Accounts(t.Context())
	if err != nil || accounts[0].State != "working" || accounts[0].LastRefusal.Code != "" {
		t.Fatalf("the account %+v, %v", accounts, err)
	}
}

func TestTheDailyReadingIsReadOnceADayAndWritesTheOrdersItSawAsTheFeedDoes(t *testing.T) {
	t.Parallel()

	selling := memadapter.NewWindowSelling(10)
	r := newSalesRig(t, selling.Adapter, selling, selling.SalesBook)
	noon := synckit.Noon()

	selling.SetDaily([]marketplace.Sale{sold("fbo", noon.Add(-40*24*time.Hour), 110000)}, []marketplace.FeedRow{{
		JoinKey: "fbo-1", Number: "fbo-1", Scheme: marketplace.SchemeFBO, CreatedAt: noon.Add(-45 * 24 * time.Hour),
		Status: marketplace.Status{State: marketplace.StateReceived, Marketplace: "delivered"},
		Lines:  []marketplace.Line{{ProductID: "p1", Article: "SHIRT", Quantity: 1}},
	}})

	r.run(t)
	r.run(t)

	if selling.DailyReads() != 1 {
		t.Fatalf("read %d times in one day, want once", selling.DailyReads())
	}

	r.kit.Clock.Advance(24 * time.Hour)
	r.run(t)

	if selling.DailyReads() != 2 {
		t.Fatalf("read %d times after a day, want twice", selling.DailyReads())
	}

	o, err := r.kit.Store.Read().OrderByNumber(t.Context(), r.account.ID, "fbo-1")
	if err != nil || o.State != string(marketplace.StateReceived) || !slices.Contains(r.numbers(t), "fbo") {
		t.Fatalf("the order %+v, %v; the records %v", o, err, r.numbers(t))
	}
}

func TestTheRecordsANotificationNamesAreReadAtOnceAndTheNotificationIsMarkedRead(t *testing.T) {
	t.Parallel()

	selling := memadapter.NewNotifyingSelling(5)
	r := newSalesRig(t, selling.Adapter, selling, selling.SalesBook)
	ctx := t.Context()
	noon := synckit.Noon()

	back := sold("return/1", noon, 0)
	back.Kind, back.Revenue, back.Payout, back.Charges = marketplace.SaleReturned, nil, nil, nil
	selling.PutSale(back)

	err := r.kit.Store.Do(ctx, func(q *store.Queries) error {
		for _, numbers := range [][]string{{"return/1", "return/2"}, {"return/1", "return/3"}} {
			if _, err := q.InsertNotification(ctx, store.Notification{AccountID: r.account.ID, At: noon, Kind: "ORDER_RETURN_CREATED", Sales: numbers}); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := r.engine.ReadNotified(ctx); err != nil {
		t.Fatalf("ReadNotified: %v", err)
	}

	if calls := selling.NamedCalls(); !reflect.DeepEqual(calls, [][]string{{"return/1", "return/2"}, {"return/3"}}) {
		t.Fatalf("named readings %v: each record once, at most two a call", calls)
	}

	unread, err := r.kit.Store.Read().UnreadNotifications(ctx, r.account.ID, 10)
	if err != nil || len(unread) != 0 || !reflect.DeepEqual(r.numbers(t), []string{"return/1"}) {
		t.Fatalf("unread %+v, %v; kept %v", unread, err, r.numbers(t))
	}
}

func TestANamedReadingOfSalesThatFailsKeepsNothingAndLeavesTheNotificationUnread(t *testing.T) {
	t.Parallel()

	selling := memadapter.NewNotifyingSelling(5)
	r := newSalesRig(t, selling.Adapter, selling, selling.SalesBook)
	ctx := t.Context()

	back := sold("return/1", synckit.Noon(), 0)
	back.Kind, back.Revenue, back.Payout, back.Charges = marketplace.SaleReturned, nil, nil, nil
	selling.PutSale(back)

	err := r.kit.Store.Do(ctx, func(q *store.Queries) error {
		_, err := q.InsertNotification(ctx, store.Notification{AccountID: r.account.ID, At: synckit.Noon(), Kind: "ORDER_RETURN_CREATED", Sales: []string{"return/1"}})

		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	selling.Fail(errors.New("the marketplace is away"))
	_ = r.engine.ReadNotified(ctx) // the failure is the account's, recorded as such; the call itself goes on to the next account

	unread, err := r.kit.Store.Read().UnreadNotifications(ctx, r.account.ID, 10)
	if err != nil || len(unread) != 1 || len(r.numbers(t)) != 0 {
		t.Fatalf("after a failed reading: unread %+v, %v; kept %v", unread, err, r.numbers(t))
	}

	selling.Fail(nil)

	if err := r.engine.ReadNotified(ctx); err != nil {
		t.Fatalf("ReadNotified: %v", err)
	}

	if unread, err := r.kit.Store.Read().UnreadNotifications(ctx, r.account.ID, 10); err != nil || len(unread) != 0 || !reflect.DeepEqual(r.numbers(t), []string{"return/1"}) {
		t.Fatalf("read again: unread %+v, %v; kept %v", unread, err, r.numbers(t))
	}
}

func TestRefreshOfTheSalesIsAnsweredAtMostOnceInFiveMinutes(t *testing.T) {
	t.Parallel()

	selling := memadapter.NewSelling(5)
	r := newSalesRig(t, selling.Adapter, selling, selling.SalesBook)
	selling.PutSale(sold("a", synckit.Noon(), 120000))

	if _, err := r.engine.RefreshSales(t.Context()); err != nil {
		t.Fatalf("RefreshSales: %v", err)
	}

	r.engine.Wait()

	state, err := r.engine.RefreshSales(t.Context())
	if !errors.Is(err, sync.ErrTooSoon) || !state.NextAllowedAt.Equal(synckit.Noon().Add(sync.RefreshEvery)) ||
		!r.engine.SalesRefreshState().NextAllowedAt.Equal(state.NextAllowedAt) {
		t.Fatalf("a second press: %+v, %v", state, err)
	}

	if !reflect.DeepEqual(r.numbers(t), []string{"a"}) {
		t.Fatalf("kept %v", r.numbers(t))
	}
}
