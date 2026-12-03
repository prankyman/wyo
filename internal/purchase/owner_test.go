package purchase_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/prankyman/wyo/internal/issue"
	"github.com/prankyman/wyo/internal/purchase"
	"github.com/prankyman/wyo/internal/sales"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/storekit"
)

// catalogue is one shirt with two barcodes at one account, and one cap that has only an article.
func catalogue(t *testing.T, s *store.Store) sales.Catalogue {
	t.Helper()

	var products []store.Product

	err := s.Do(t.Context(), func(q *store.Queries) error {
		acc, err := q.InsertAccount(t.Context(), store.Account{
			Marketplace: "wildberries", Name: "Мой WB", State: "working", SecretName: "o.key", KeyLast4: "…1234", DeadlineHours: 48,
			CreatedAt: at("2026-12-04", 12),
		})
		if err != nil {
			return err
		}

		products = []store.Product{
			{AccountID: acc.ID, Number: "1", Article: "SHIRT", Barcodes: []string{"4601", "4602"}},
			{AccountID: acc.ID, Number: "2", Article: "CAP"},
		}
		_, err = q.PutProducts(t.Context(), acc.ID, products, at("2026-12-04", 12))

		return err
	})
	if err != nil {
		t.Fatalf("write: %v", err)
	}

	return sales.NewCatalogue(products)
}

// TestTheOwnersNumbersAreKeptByEveryKeyOfTheProductAndAnEntryArrives: a product's settings and «На моём складе» are kept against
// every key of it, so a marketplace product that later joins it by one barcode has them at once; a value out of its limits is
// refused naming the field; an entry ordered from a supplier is kept against the first key; «Пришло» closes it and, when asked,
// adds its units to «На моём складе».
func TestTheOwnersNumbersAreKeptByEveryKeyOfTheProductAndAnEntryArrives(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	c := catalogue(t, s)
	now, today := at("2026-12-05", 10), "2026-12-05"
	shirt, _ := c.Product("b:4601")

	err := s.Do(ctx, func(q *store.Queries) error {
		if err := purchase.SaveSettings(ctx, q, shirt.Keys, purchase.Values{Lead: units(21), Supplier: text("Текстиль")}, purchase.Typed, now); err != nil {
			return err
		}

		if err := purchase.SaveMine(ctx, q, shirt.Keys, units(30), today, purchase.Typed, now); err != nil {
			return err
		}

		o, err := purchase.AddOrder(ctx, q, shirt.Keys, purchase.Entry{Units: 144, ExpectedOn: "2026-12-19", Note: "счёт 15"}, now)
		if err != nil || o.KeyKind != sales.ByBarcode || o.Key != "4601" {
			t.Fatalf("the entry kept by the first key: %+v, %v", o, err)
		}

		return purchase.Arrived(ctx, q, c, o.ID, true, today, now)
	})
	if err != nil {
		t.Fatalf("write: %v", err)
	}

	q := s.Read()
	set, _ := q.PurchaseSettings(ctx)
	mine, _ := q.MyStock(ctx)
	entries, _ := q.SupplierOrders(ctx, now.AddDate(0, 0, -1))

	if len(set) != 2 || set[1].Key != "4602" || *set[1].LeadDays != 21 || set[1].CoverDays != nil || *set[1].Supplier != "Текстиль" {
		t.Fatalf("the settings by both barcodes: %+v", set)
	}

	if len(mine) != 2 || mine[0].Units != 174 || mine[1].Units != 174 || mine[1].SetOn != today {
		t.Fatalf("«На моём складе» 30 + 144 by both barcodes: %+v", mine)
	}

	if len(entries) != 1 || entries[0].State != store.SupplierOrderArrived {
		t.Fatalf("the entry arrived: %+v", entries)
	}

	for _, bad := range []purchase.Values{{Lead: units(366)}, {Cover: units(0)}, {Safety: units(-1)}, {Pack: units(100001)}} {
		err := purchase.SaveSettings(ctx, nil, shirt.Keys, bad, purchase.Typed, now)

		var refused *issue.Error
		if !errors.As(err, &refused) || refused.Issues[0].Code != issue.OutOfRange {
			t.Fatalf("%+v: refused out of range, got %v", bad, err)
		}
	}
}

// TestAFileOfPurchaseValuesChangesOnlyTheCellsItFillsAndClearsADash: a row of the file finds its product as a cost-price row does;
// an empty cell leaves the value as it is, «-» clears it back to the default (or removes «На моём складе»), a cell that is not a
// value is refused with its line; loading the same file again changes nothing.
func TestAFileOfPurchaseValuesChangesOnlyTheCellsItFillsAndClearsADash(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	c := catalogue(t, s)
	now, today := at("2026-12-05", 10), "2026-12-05"
	shirt, _ := c.Product("b:4601")

	load := func(rows []purchase.FileRow) purchase.FileAnswer {
		t.Helper()

		var answer purchase.FileAnswer

		err := s.Do(ctx, func(q *store.Queries) (err error) {
			answer, err = purchase.Import(ctx, q, c, rows, today, now)

			return err
		})
		if err != nil {
			t.Fatalf("Import: %v", err)
		}

		return answer
	}

	err := s.Do(ctx, func(q *store.Queries) error {
		return purchase.SaveSettings(ctx, q, shirt.Keys, purchase.Values{Lead: units(21), Cover: units(40), Supplier: text("Текстиль")}, purchase.Typed, now)
	})
	if err != nil {
		t.Fatalf("SaveSettings: %v", err)
	}

	rows := []purchase.FileRow{
		{Line: 2, Barcodes: []string{"4602"}, Cover: "-", Pack: "12", Mine: "30", NotBought: "нет"},
		{Line: 3, Article: "cap", Safety: "10", Supplier: "Шапки"},
		{Line: 4, Barcodes: []string{"9999"}, Lead: "5"},
		{Line: 5, Article: "CAP", Lead: "пять"},
		{Line: 6, Article: "CAP", Pack: "0"},
		{Line: 7, Article: "CAP", NotBought: "может быть"},
	}

	first := load(rows)
	if first.Saved != 2 || first.Changed != 2 || len(first.Refused) != 4 || first.Refused[0].Code != sales.RowNotFound ||
		first.Refused[1].Code != purchase.RowNotNumber || first.Refused[2].Code != purchase.RowOutOfRange ||
		first.Refused[3].Code != purchase.RowNotYesNo {
		t.Fatalf("the first load: %+v", first)
	}

	if again := load(rows); again.Saved != 2 || again.Changed != 0 {
		t.Fatalf("the same file again changes nothing: %+v", again)
	}

	set, _ := s.Read().PurchaseSettings(ctx)
	mine, _ := s.Read().MyStock(ctx)

	byKey := map[string]store.PurchaseSetting{}
	for _, r := range set {
		byKey[r.Key] = r
	}

	got := byKey["4601"]
	if *got.LeadDays != 21 || got.CoverDays != nil || *got.Pack != 12 || *got.Supplier != "Текстиль" || *got.NotBought ||
		got.Source != purchase.FromFile || *byKey["cap"].SafetyDays != 10 || *byKey["cap"].Supplier != "Шапки" {
		t.Fatalf("the settings after the file: %+v", byKey)
	}

	if len(mine) != 2 || mine[0].Units != 30 {
		t.Fatalf("«На моём складе» by both barcodes: %+v", mine)
	}

	load([]purchase.FileRow{{Line: 2, Barcodes: []string{"4601"}, Mine: "-", Supplier: "-"}})

	set, _ = s.Read().PurchaseSettings(ctx)
	mine, _ = s.Read().MyStock(ctx)

	for _, r := range set {
		if r.Key == "4601" && r.Supplier != nil {
			t.Fatalf("«-» clears the supplier: %+v", r)
		}
	}

	if len(mine) != 0 {
		t.Fatalf("«-» removes «На моём складе»: %+v", mine)
	}
}

// TestTheOwnersNumbersThatCannotBeKeptAreRefusedNamingTheField: a product with no key keeps nothing; a supplier's name or a
// note longer than 200 characters, «На моём складе» below 0, an entry of no unit or of a day that is no day are refused by
// their field.
func TestTheOwnersNumbersThatCannotBeKeptAreRefusedNamingTheField(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	now := at("2026-12-05", 10)
	long := strings.Repeat("я", 201)
	shirt := []sales.Key{{Kind: sales.ByBarcode, Value: "4601"}}

	err := s.Do(ctx, func(q *store.Queries) error {
		if err := purchase.SaveSettings(ctx, q, nil, purchase.Values{Lead: units(3)}, purchase.Typed, now); !errors.Is(err, purchase.ErrNoKeys) {
			t.Errorf("settings without a key: %v", err)
		}

		if err := purchase.SaveMine(ctx, q, nil, units(3), "2026-12-05", purchase.Typed, now); !errors.Is(err, purchase.ErrNoKeys) {
			t.Errorf("«На моём складе» without a key: %v", err)
		}

		if _, err := purchase.AddOrder(ctx, q, nil, purchase.Entry{Units: 1, ExpectedOn: "2026-12-19"}, now); !errors.Is(err, purchase.ErrNoKeys) {
			t.Errorf("an entry without a key: %v", err)
		}

		for path, err := range map[string]error{
			"supplier":   purchase.SaveSettings(ctx, q, shirt, purchase.Values{Supplier: &long}, purchase.Typed, now),
			"units":      purchase.SaveMine(ctx, q, shirt, units(-1), "2026-12-05", purchase.Typed, now),
			"expectedOn": second(purchase.AddOrder(ctx, q, shirt, purchase.Entry{Units: 1, ExpectedOn: "2026-13-40"}, now)),
			"note":       second(purchase.AddOrder(ctx, q, shirt, purchase.Entry{Units: 1, ExpectedOn: "2026-12-19", Note: long}, now)),
		} {
			var refused *issue.Error
			if !errors.As(err, &refused) || refused.Issues[0].Path != path {
				t.Errorf("%s: refused by its field, got %v", path, err)
			}
		}

		if second(purchase.AddOrder(ctx, q, shirt, purchase.Entry{Units: 0, ExpectedOn: "2026-12-19"}, now)) == nil {
			t.Error("an entry of no unit is kept")
		}

		return nil
	})
	if err != nil {
		t.Fatalf("write: %v", err)
	}
}

// TestAnEntryArrivesByTheKeyItWasKeptByEvenWhenTheCatalogueLostIt: «Пришло» of an unknown entry is not found; without «Прибавить к
// «На моём складе»» it only closes the entry; an entry of a product known by its article adds to that product, and one whose key
// the catalogue no longer has adds to that key alone.
func TestAnEntryArrivesByTheKeyItWasKeptByEvenWhenTheCatalogueLostIt(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	ctx := t.Context()
	c := catalogue(t, s)
	now, today := at("2026-12-05", 10), "2026-12-05"
	capOf, _ := c.Product("a:cap")
	gone := []sales.Key{{Kind: sales.ByArticle, Value: "gone"}}

	err := s.Do(ctx, func(q *store.Queries) error {
		if err := purchase.Arrived(ctx, q, c, 999, true, today, now); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("an unknown entry: %v", err)
		}

		kept := func(keys []sales.Key, n int64) int64 {
			o, err := purchase.AddOrder(ctx, q, keys, purchase.Entry{Units: n, ExpectedOn: "2026-12-19"}, now)
			if err != nil {
				t.Fatalf("AddOrder: %v", err)
			}

			return o.ID
		}

		if err := purchase.Arrived(ctx, q, c, kept(capOf.Keys, 5), false, today, now); err != nil {
			return err
		}

		if err := purchase.Arrived(ctx, q, c, kept(capOf.Keys, 7), true, today, now); err != nil {
			return err
		}

		return purchase.Arrived(ctx, q, c, kept(gone, 4), true, today, now)
	})
	if err != nil {
		t.Fatalf("write: %v", err)
	}

	mine, _ := s.Read().MyStock(ctx)

	got := map[string]int64{}
	for _, m := range mine {
		got[m.Key] = m.Units
	}

	if len(got) != 2 || got["cap"] != 7 || got["gone"] != 4 {
		t.Fatalf("«На моём складе» after the entries arrived: %v; want 7 of the cap (the 5 not added) and 4 of the lost key", got)
	}
}

// second gives the error of a call that answers a value and an error.
func second[T any](_ T, err error) error { return err }
