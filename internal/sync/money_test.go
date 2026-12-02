package sync_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/memadapter"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

func newMoneyRig(t *testing.T, perReading int) (*salesRig, *memadapter.Paying) {
	t.Helper()

	paying := memadapter.NewPaying(perReading)

	return newSalesRig(t, paying.Adapter, paying, paying.SalesBook), paying
}

func (r *salesRig) runMoney(t *testing.T) {
	t.Helper()

	if err := r.engine.RunMoney(t.Context()); err != nil {
		t.Fatalf("RunMoney: %v", err)
	}
}

// aMoneyDocument is a document of one week: the money of sale number, a charge of its product and one without a product.
func aMoneyDocument(number, version, from, to string, sale string) marketplace.MoneyDocument {
	return marketplace.MoneyDocument{
		MoneyDocumentRef: marketplace.MoneyDocumentRef{Number: number, From: from, To: to, Version: version},
		Sales: []marketplace.MoneySale{{Sale: marketplace.Sale{
			Number: sale, Kind: marketplace.SaleSold, Order: "o-" + sale, Product: "p1", Units: 1, Revenue: one(150000), Payout: one(118000),
			Currency: marketplace.Rouble,
			Charges:  []marketplace.Amount{{Kind: "Вознаграждение", Kopecks: 32000, Group: marketplace.GroupCommission}},
		}}},
		Charges: []marketplace.MoneyCharge{
			{Kind: "Логистика", Group: marketplace.GroupDelivery, Kopecks: 9000, Day: to, Order: "o-" + sale, Product: "p1", Currency: marketplace.Rouble},
			{Kind: "Штраф", Group: marketplace.GroupFines, Kopecks: 1000, Day: to, Currency: marketplace.Rouble},
		},
	}
}

func (r *salesRig) documents(t *testing.T) []store.MoneyDocument {
	t.Helper()

	list, err := r.kit.Store.Read().MoneyDocumentsOfAccount(t.Context(), r.account.ID)
	if err != nil {
		t.Fatalf("MoneyDocumentsOfAccount: %v", err)
	}

	return list
}

func TestTheRecentDocumentsAreReadOnceADayAndOnlyTheChangedOnesAreReadAgain(t *testing.T) {
	t.Parallel()

	r, paying := newMoneyRig(t, 1)
	paying.PutSale(sold("a", synckit.Noon().Add(-48*time.Hour), 120000))
	paying.PutDocument(aMoneyDocument("501", "v1", "2026-11-09", "2026-11-15", "a"), true)
	paying.PutDocument(aMoneyDocument("2026-11-17", "", "2026-11-17", "2026-11-17", "b"), true)
	paying.SetControls([]marketplace.MoneyControl{{From: "2026-11-01", To: "2026-11-30", Kopecks: 107000}})
	paying.SetNames([]marketplace.MoneyName{{Number: "42", Name: "Логистика", Description: "Доставка покупателю"}})

	r.run(t)
	r.runMoney(t)
	r.runMoney(t)

	if reads := paying.Reads(); paying.RecentReads() != 1 || !reflect.DeepEqual(reads, []string{"501", "2026-11-17"}) {
		t.Fatalf("listed %d times and read %v in one day, want once and each document once", paying.RecentReads(), reads)
	}

	list, err := r.kit.Store.Read().SalesOfOrder(t.Context(), r.account.ID, "o-a")
	if err != nil || len(list) != 1 || !list[0].Final || *list[0].Payout != 118000 || list[0].Charges[0].Group != "commission" {
		t.Fatalf("the sale made final: %+v, %v", list, err)
	}

	controls, err := r.kit.Store.Read().MoneyControlsOfDays(t.Context(), "2026-11-01", "2026-11-30")
	names, errNames := r.kit.Store.Read().MarketplaceNames(t.Context())

	if err != nil || errNames != nil || len(controls) != 1 || controls[0].Control != 107000 || len(names) != 1 {
		t.Fatalf("the controls %+v and the names %+v: %v %v", controls, names, err, errNames)
	}

	// A day later the report's sums changed: it is read again; the day without a version is read again each time it is listed.
	paying.PutDocument(aMoneyDocument("501", "v2", "2026-11-09", "2026-11-15", "a"), true)
	r.kit.Clock.Advance(24 * time.Hour)
	r.runMoney(t)

	if reads := paying.Reads(); !reflect.DeepEqual(reads, []string{"501", "2026-11-17", "501", "2026-11-17"}) {
		t.Fatalf("read %v", reads)
	}

	// The same lists again: the report kept with its version is not read.
	r.kit.Clock.Advance(24 * time.Hour)
	r.runMoney(t)

	if reads := paying.Reads(); len(reads) != 5 || reads[4] != "2026-11-17" {
		t.Fatalf("read %v, want only the day without a version read again", reads)
	}

	if docs := r.documents(t); len(docs) != 2 {
		t.Fatalf("the documents %+v", docs)
	}
}

func TestTheHistoryIsListedOnceAndReadAFewDocumentsAtATimeBackTo12Months(t *testing.T) {
	t.Parallel()

	r, paying := newMoneyRig(t, 2)
	for _, n := range []string{"h1", "h2", "h3"} {
		paying.PutDocument(aMoneyDocument(n, "v1", "2026-01-05", "2026-01-11", n), false)
	}

	r.runMoney(t)

	if h := paying.Histories(); len(h) != 1 || !h[0][1].Equal(synckit.Noon()) || !h[0][0].Equal(synckit.Noon().Add(-365*24*time.Hour)) {
		t.Fatalf("the history was listed for %v, want the 365 days before now", h)
	}

	state, err := r.engine.MoneyHistory(t.Context(), r.account.ID)
	if err != nil || !state.Begun || state.Left != 1 || state.Done || !reflect.DeepEqual(paying.Reads(), []string{"h1", "h2"}) {
		t.Fatalf("after one reading the history is %+v, %v, read %v", state, err, paying.Reads())
	}

	r.runMoney(t)
	r.runMoney(t)

	state, err = r.engine.MoneyHistory(t.Context(), r.account.ID)
	if err != nil || !state.Done || state.Stopped != nil || len(paying.Histories()) != 1 || len(paying.Reads()) != 3 {
		t.Fatalf("the history %+v, %v; listed %d times, read %v", state, err, len(paying.Histories()), paying.Reads())
	}

	if docs := r.documents(t); len(docs) != 3 {
		t.Fatalf("the documents %+v", docs)
	}
}

func TestADocumentRefusedForItsAgeEndsTheHistoryWithItsWordsAndLeavesTheAccountWorking(t *testing.T) {
	t.Parallel()

	r, paying := newMoneyRig(t, 1)
	for _, n := range []string{"h1", "h2", "h3"} {
		paying.PutDocument(aMoneyDocument(n, "v1", "2026-01-05", "2026-01-11", n), false)
	}

	paying.RefuseFrom("h2")

	for range 3 {
		r.runMoney(t)
	}

	state, err := r.engine.MoneyHistory(t.Context(), r.account.ID)
	if err != nil || !state.Done || state.Stopped == nil || state.Stopped.Code != marketplace.MoneyTooOld ||
		state.Stopped.Text != "Данные старше 90 дней недоступны" || !reflect.DeepEqual(paying.Reads(), []string{"h1", "h2"}) {
		t.Fatalf("the history %+v, %v, read %v", state, err, paying.Reads())
	}

	accounts, err := r.kit.Store.Read().Accounts(t.Context())
	if err != nil || accounts[0].State != "working" || accounts[0].LastRefusal.Code != "" {
		t.Fatalf("the account %+v, %v", accounts, err)
	}
}

func TestAFailedReadingOfMoneyKeepsNothingAndIsMadeAgainAtTheNextWake(t *testing.T) {
	t.Parallel()

	r, paying := newMoneyRig(t, 1)
	paying.PutDocument(aMoneyDocument("501", "v1", "2026-11-09", "2026-11-15", "a"), true)
	paying.Fail(errors.New("the marketplace is away"))

	if err := r.engine.RunMoney(t.Context()); err != nil {
		t.Fatalf("RunMoney: %v", err)
	}

	if r.mark(t, "money.daily") != "" || len(r.documents(t)) != 0 {
		t.Fatalf("a failed reading kept the mark %q and %d documents", r.mark(t, "money.daily"), len(r.documents(t)))
	}

	paying.Fail(nil)
	r.runMoney(t)

	if r.mark(t, "money.daily") == "" || len(r.documents(t)) != 1 {
		t.Fatalf("the reading made again kept the mark %q and %d documents", r.mark(t, "money.daily"), len(r.documents(t)))
	}

	if state, err := r.engine.MoneyHistory(t.Context(), r.account.ID); err != nil || !state.Begun || !state.Done {
		t.Fatalf("an empty history %+v, %v", state, err)
	}
}

func TestReadingMoneyNowReadsTheRecentDocumentsWhateverTheDaysMarkSays(t *testing.T) {
	t.Parallel()

	r, paying := newMoneyRig(t, 1)
	paying.PutDocument(aMoneyDocument("2026-11-17", "", "2026-11-17", "2026-11-17", "b"), true)

	r.runMoney(t)

	if err := r.engine.ReadMoneyNow(t.Context()); err != nil {
		t.Fatalf("ReadMoneyNow: %v", err)
	}

	r.runMoney(t)

	if paying.RecentReads() != 2 {
		t.Fatalf("listed %d times, want the job's once and the one asked at once", paying.RecentReads())
	}
}
