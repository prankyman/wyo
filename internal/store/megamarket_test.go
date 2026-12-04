package store_test

import (
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/storekit"
)

// Plan 15: the marketplace's own words of an account's last refusal are kept for its card, and a later refusal without words
// leaves none.
func TestAnAccountKeepsTheMarketplacesWordsOfItsLastRefusal(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	id := insertAccount(t, s, anAccount("words.1.key")).ID

	if err := s.Do(ctx, func(q *store.Queries) error {
		return q.RecordAccountRefusal(ctx, id, "", "forbidden", 403, "Доступ запрещён", noon())
	}); err != nil {
		t.Fatalf("RecordAccountRefusal: %v", err)
	}

	got, err := s.Read().Account(ctx, id)
	if err != nil || got.LastRefusal.Words != "Доступ запрещён" || got.LastRefusal.Code != "forbidden" || got.LastRefusal.Status != 403 {
		t.Fatalf("the last refusal %+v, %v", got.LastRefusal, err)
	}

	if err := s.Do(ctx, func(q *store.Queries) error {
		return q.RecordAccountRefusal(ctx, id, "key_refused", "key_refused", 401, "", noon().Add(time.Hour))
	}); err != nil {
		t.Fatalf("RecordAccountRefusal: %v", err)
	}

	if got, err := s.Read().Account(ctx, id); err != nil || got.LastRefusal.Words != "" || got.LastRefusal.Code != "key_refused" {
		t.Fatalf("the next refusal %+v, %v; want no words", got.LastRefusal, err)
	}
}

// Plan 15: a product keeps the marketplace's code of its card's state (Мегамаркет's BLOCKED), and a change of it alone is
// written.
func TestAProductKeepsItsCardsStateAndAChangeOfItAloneIsWritten(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	account := insertAccount(t, s, anAccount("state.1.key")).ID
	card := store.Product{Number: "ART-1", Card: "100", Article: "ART-1", Name: "Кружка", State: "BLOCKED"}

	var written [2]int

	err := s.Do(ctx, func(q *store.Queries) error {
		var err error
		if written[0], err = q.PutProducts(ctx, account, []store.Product{card}, noon()); err != nil {
			return err
		}

		card.State = ""
		written[1], err = q.PutProducts(ctx, account, []store.Product{card}, noon().Add(time.Hour))

		return err
	})
	if err != nil || written != [2]int{1, 1} {
		t.Fatalf("written %v, want the product and then its change of state: %v", written, err)
	}

	list, err := s.Read().Products(ctx, account)
	if err != nil || len(list) != 1 || list[0].State != "" {
		t.Fatalf("the product %+v, %v; want it on sale again", list, err)
	}

	card.State = "BLOCKED"

	if err := s.Do(ctx, func(q *store.Queries) error {
		_, err := q.PutProducts(ctx, account, []store.Product{card}, noon().Add(2*time.Hour))
		return err
	}); err != nil {
		t.Fatal(err)
	}

	if list, err := s.Read().Products(ctx, account); err != nil || len(list) != 1 || list[0].State != "BLOCKED" {
		t.Fatalf("the product %+v, %v; want it blocked", list, err)
	}
}

// Plan 15: a place whose stock the marketplace does not give loses the rows of an earlier reading and is marked so, with the
// moment of the refusal; a later good reading takes the mark away. Principle XIII: never 0.
func TestAPlaceWhoseStockIsNotGivenHoldsNoRowAndIsMarkedUntilItIsReadAgain(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	account := insertAccount(t, s, anAccount("given.1.key")).ID

	err := s.Do(ctx, func(q *store.Queries) error {
		if err := q.ReplacePlaceStock(ctx, account, false, "77", []store.StockRow{{Product: "ART-1", Available: ptr(4)}}, noon()); err != nil {
			return err
		}

		return q.MarkPlaceNotGiven(ctx, account, false, "77", noon().Add(time.Hour))
	})
	if err != nil {
		t.Fatalf("MarkPlaceNotGiven: %v", err)
	}

	rows, _ := s.Read().PlaceStock(ctx, account, false, "77")
	reads, err := s.Read().StockReads(ctx)

	if err != nil || len(rows) != 0 || len(reads) != 1 || !reads[0].NotGiven || !reads[0].ReadAt.Equal(noon().Add(time.Hour)) {
		t.Fatalf("rows %+v, reads %+v, %v; want no row and the place marked at the refusal", rows, reads, err)
	}

	if err := s.Do(ctx, func(q *store.Queries) error {
		return q.ReplacePlaceStock(ctx, account, false, "77", []store.StockRow{{Product: "ART-1", Available: ptr(2)}}, noon().Add(2*time.Hour))
	}); err != nil {
		t.Fatal(err)
	}

	if reads, err := s.Read().StockReads(ctx); err != nil || len(reads) != 1 || reads[0].NotGiven {
		t.Fatalf("reads %+v, %v; want the mark gone after a good reading", reads, err)
	}
}

// Plan 15: an order of the connector's schemes dbs and pickup is kept with that name beside its scheme fbs, and is found by it;
// the names kept before stay as they were.
func TestAnOrderOfTheSchemesDbsAndPickupIsKeptWithItsNameAndFoundByIt(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	account := insertAccount(t, s, anAccount("schemes.1.key")).ID

	for number, name := range map[string]string{"600": "dbs", "601": "pickup", "602": "express", "603": ""} {
		o := anOrder(account, number, "fbs", noon())
		o.SchemeName = name
		insertOrder(t, s, o)
	}

	for number, name := range map[string]string{"600": "dbs", "601": "pickup", "602": "express", "603": ""} {
		if o, err := s.Read().OrderByNumber(ctx, account, number); err != nil || o.SchemeName != name || o.Scheme != "fbs" {
			t.Errorf("the order %s read back as %+v, %v; want the name %q", number, o, err, name)
		}
	}

	for name, want := range map[string]string{"dbs": "600", "pickup": "601"} {
		views, err := s.Read().OrderViews(ctx, store.OrderFilter{Scheme: name})
		if err != nil || len(views) != 1 || views[0].Number != want {
			t.Errorf("the orders of %s: %+v, %v; want %s", name, views, err, want)
		}
	}
}
