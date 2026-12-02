package sales_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/profit"
	"github.com/prankyman/wyo/internal/sales"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/storekit"
)

var noon = time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)

// save keeps a product's price in one transaction and gives how many prices were written.
func save(t *testing.T, s *store.Store, keys []sales.Key, price int64, day string) int {
	t.Helper()

	var written int

	err := s.Do(t.Context(), func(q *store.Queries) error {
		var err error
		written, err = sales.SavePrice(t.Context(), q, keys, sales.Price{Price: price, From: day, Source: sales.Typed}, noon)

		return err
	})
	if err != nil {
		t.Fatalf("SavePrice: %v", err)
	}

	return written
}

func kept(t *testing.T, s *store.Store) []store.CostPrice {
	t.Helper()

	list, err := s.Read().CostPrices(t.Context())
	if err != nil {
		t.Fatalf("CostPrices: %v", err)
	}

	return list
}

func TestAPriceIsKeptAgainstEveryBarcodeAndAKeyThatJoinsLaterGetsTheHistory(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	shirt := []sales.Key{{Kind: sales.ByBarcode, Value: "4601"}, {Kind: sales.ByBarcode, Value: "4602"}}

	written := []int{save(t, s, shirt, 30000, "2026-11-01"), save(t, s, shirt, 30000, "2026-11-01")}

	// A barcode that joined the shirt later, without prices of its own, takes the shirt's history with the next price.
	joined := append(shirt, sales.Key{Kind: sales.ByBarcode, Value: "4603"})
	written = append(written, save(t, s, joined, 32000, "2026-11-15"))

	if !reflect.DeepEqual(written, []int{2, 0, 4}) {
		t.Fatalf("written %v, want both barcodes, nothing for the same price, the new price thrice and the old one once", written)
	}

	prices := sales.PricesOf(kept(t, s), map[string][]sales.Key{"b:4601": joined})
	want := profit.CostPrice{Prices: []profit.DayPrice{{From: "2026-11-01", Price: 30000}, {From: "2026-11-15", Price: 32000}}}

	if !reflect.DeepEqual(prices["b:4601"], want) {
		t.Fatalf("the shirt's prices %+v, want %+v", prices["b:4601"], want)
	}
}

func TestKeysWithDifferentHistoriesMakeDifferentPricesAndANewPriceReplacesThemAll(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	a, b := sales.Key{Kind: sales.ByBarcode, Value: "4601"}, sales.Key{Kind: sales.ByBarcode, Value: "4700"}

	save(t, s, []sales.Key{a}, 30000, "2026-11-01")
	save(t, s, []sales.Key{b}, 32000, "2026-11-01")

	both := map[string][]sales.Key{"b:4601": {a, b}}
	if got := sales.PricesOf(kept(t, s), both)["b:4601"]; !reflect.DeepEqual(got, profit.CostPrice{Different: []int64{30000, 32000}}) {
		t.Fatalf("two products joined with different prices: %+v", got)
	}

	if n := save(t, s, []sales.Key{a, b}, 31000, "2026-11-20"); n != 2 {
		t.Fatalf("written %d, want the one price under both barcodes", n)
	}

	want := profit.CostPrice{Prices: []profit.DayPrice{{From: "2026-11-20", Price: 31000}}}
	if got := sales.PricesOf(kept(t, s), both)["b:4601"]; !reflect.DeepEqual(got, want) || len(kept(t, s)) != 2 {
		t.Fatalf("after one price for both: %+v, kept %+v", got, kept(t, s))
	}

	if got := sales.PricesOf(kept(t, s), map[string][]sales.Key{"n:1/x": nil}); len(got["n:1/x"].Prices) != 0 {
		t.Fatalf("a product without keys has prices: %+v", got)
	}
}

func TestTheRowsOfAFileAreSavedAndEachRefusedRowSaysWhy(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	c := sales.NewCatalogue(products())

	rows := []sales.Row{
		{Line: 2, Barcodes: []string{"4601"}, Price: "300,50"},
		{Line: 3, Article: "scarf", Price: "1 200", From: "15.11.2026"},
		{Line: 4, Barcodes: []string{"0000"}, Price: "10"},
		{Line: 5, Barcodes: []string{"4603"}, Price: "много"},
		{Line: 6, Barcodes: []string{"4601", "4700"}, Price: "10"},
		{Line: 7, Article: "CAP", Price: "-5"},
		{Line: 8, Article: "CAP", Price: "5", From: "32.13.2026"},
		{Line: 9, Price: "5"},
		{Line: 10, Article: "CAP", Price: "5.555"},
	}

	answer := importRows(t, s, c, rows)

	wantRefused := []sales.Refused{
		{Line: 4, Code: sales.RowNotFound, Barcode: "0000"},
		{Line: 5, Code: sales.RowNotNumber, Barcode: "4603"},
		{Line: 6, Code: sales.RowTwoProducts, Barcode: "4601"},
		{Line: 7, Code: sales.RowNegative, Article: "CAP"},
		{Line: 8, Code: sales.RowBadDay, Article: "CAP"},
		{Line: 9, Code: sales.RowNotFound},
		{Line: 10, Code: sales.RowNotNumber, Article: "CAP"},
	}

	if answer.Saved != 2 || answer.Changed != 2 || !reflect.DeepEqual(answer.Refused, wantRefused) {
		t.Fatalf("the answer %+v", answer)
	}

	prices := sales.PricesOf(kept(t, s), map[string][]sales.Key{"b:4601": c.KeysOf("b:4601"), "b:4700": c.KeysOf("b:4700")})
	if prices["b:4601"].Prices[0] != (profit.DayPrice{From: "2026-11-18", Price: 30050}) ||
		prices["b:4700"].Prices[0] != (profit.DayPrice{From: "2026-11-15", Price: 120000}) {
		t.Fatalf("the prices kept %+v", prices)
	}

	if again := importRows(t, s, c, rows); again.Saved != 2 || again.Changed != 0 {
		t.Fatalf("the same file again: %+v, want the rows saved and nothing changed", again)
	}
}

func importRows(t *testing.T, s *store.Store, c sales.Catalogue, rows []sales.Row) sales.ImportAnswer {
	t.Helper()

	var answer sales.ImportAnswer

	err := s.Do(t.Context(), func(q *store.Queries) error {
		var err error
		answer, err = sales.Import(t.Context(), q, c, rows, "2026-11-18", noon)

		return err
	})
	if err != nil {
		t.Fatalf("Import: %v", err)
	}

	return answer
}
