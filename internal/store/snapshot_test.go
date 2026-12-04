package store_test

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/storekit"
)

// snapshotName, when given, makes the tests write testdata/<name>.db: the database of a version that is being released,
// made by that version's migrations, with rows in every table. It is run once at the release, by the plan that adds the
// next migration BEFORE it adds it, and the file is committed. An existing snapshot is never overwritten.
var snapshotName = flag.String("snapshot", "", "write testdata/<name>.db, the database of the version being released")

var moscow = time.FixedZone("MSK", 3*60*60)

// snapshotMoment is when the rows of a snapshot were made.
func snapshotMoment() time.Time { return time.Date(2026, 11, 17, 12, 0, 0, 0, moscow) }

// makeSnapshot writes a database file with the newest migrations applied and one row of every table.
func makeSnapshot(ctx context.Context, path string) error {
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%s exists: a snapshot is never overwritten", path)
	}

	s, err := store.Open(ctx, path)
	if err != nil {
		return err
	}

	at := snapshotMoment()

	err = s.Do(ctx, func(q *store.Queries) error {
		person, err := q.InsertPerson(ctx, store.Person{Login: "owner", PasswordHash: "hash", CreatedAt: at})
		if err != nil {
			return err
		}

		if err := q.InsertSession(ctx, store.Session{
			TokenHash: make([]byte, 32), PersonID: person.ID, CreatedAt: at, ActiveUntil: at.Add(time.Hour), Browser: "snapshot",
		}); err != nil {
			return err
		}

		if err := q.PutSetting(ctx, store.Setting{Key: "updates.auto", Value: "true", ChangedAt: at}); err != nil {
			return err
		}

		if err := q.PutSecret(ctx, store.Secret{Name: "snapshot", EncryptedValue: []byte("sealed"), LastFour: "…abcd"}); err != nil {
			return err
		}

		return snapshotMarketplaceRows(ctx, q, at)
	})
	if err != nil {
		_ = s.Close()

		return err
	}

	return s.Close()
}

// assertSnapshotContent checks that the rows makeSnapshot wrote survived an upgrade.
func assertSnapshotContent(t *testing.T, s *store.Store) {
	t.Helper()

	ctx := t.Context()
	q := s.Read()

	person, err := q.PersonByLogin(ctx, "owner")
	if err != nil || person.PasswordHash != "hash" {
		t.Fatalf("the owner did not survive: %+v, %v", person, err)
	}

	session, err := q.SessionByHash(ctx, make([]byte, 32))
	if err != nil || session.PersonID != person.ID || session.Browser != "snapshot" || !session.ActiveUntil.Equal(snapshotMoment().Add(time.Hour)) {
		t.Fatalf("the session did not survive: %+v, %v", session, err)
	}

	setting, err := q.Setting(ctx, "updates.auto")
	if err != nil || setting.Value != "true" {
		t.Fatalf("the setting did not survive: %+v, %v", setting, err)
	}

	secret, err := q.Secret(ctx, "snapshot")
	if err != nil || string(secret.EncryptedValue) != "sealed" || secret.LastFour != "…abcd" {
		t.Fatalf("the secret did not survive: %+v, %v", secret, err)
	}
}

// snapshotMarketplaceRows writes one row of every table of the second migration.
func snapshotMarketplaceRows(ctx context.Context, q *store.Queries, at time.Time) error {
	account, err := q.InsertAccount(ctx, store.Account{
		Marketplace: "snapshot", Name: "snapshot", State: "working", SecretName: "snapshot", KeyLast4: "…abcd", DeadlineHours: 48,
		CreatedAt: at,
	})
	if err != nil {
		return err
	}

	if err := q.ReplaceWarehouses(ctx, account.ID, []store.Warehouse{{Number: "1", Name: "snapshot"}}, at); err != nil {
		return err
	}

	// A warehouse the marketplace does not list but an order named (Plan 15).
	if err := q.LearnWarehouses(ctx, account.ID, []store.Warehouse{{Number: "3", Name: "learned"}}, at); err != nil {
		return err
	}

	if err := q.PutMark(ctx, account.ID, "orders.feed", "snapshot", at); err != nil {
		return err
	}

	id, _, err := q.InsertOrder(ctx, store.Order{
		AccountID: account.ID, Number: "1", Scheme: "fbs", CreatedAt: at, State: "new", UpdatedAt: at,
		Lines: []store.OrderLine{{ProductID: "p1", Article: "snapshot", Barcodes: []string{"4600000000001"}, Quantity: 1}},
	})
	if err != nil {
		return err
	}

	// A product, its stock and a notification, so that a later migration's change of those tables is upgraded from a
	// database that holds some.
	if _, err := q.PutProducts(ctx, account.ID, []store.Product{{Number: "p1", Article: "snapshot", Barcodes: []string{"4600000000001"}}}, at); err != nil {
		return err
	}

	stock, onTheWay := int64(3), int64(5)
	if err := q.ReplacePlaceStock(ctx, account.ID, false, "1", []store.StockRow{{Product: "p1", Available: &stock}}, at); err != nil {
		return err
	}

	// Plan 14: units on the way in a stock row of the marketplace's own warehouse, and a delivery with its units.
	if err := q.ReplacePlaceStock(ctx, account.ID, true, "2", []store.StockRow{{Product: "p1", OnTheWay: &onTheWay}}, at); err != nil {
		return err
	}

	if _, err := q.ReplaceDeliveries(ctx, account.ID, []store.Delivery{{
		Number: "1", Cabinet: "1", State: "3", Stage: store.StageOnTheWay, Warehouse: "2", Day: "2026-11-20", Updated: "snapshot",
		Units: []store.DeliveryUnits{{Product: "p1", Barcode: "4600000000001", Planned: 5, Remaining: 5}},
	}}, at); err != nil {
		return err
	}

	if _, err := q.InsertNotification(ctx, store.Notification{AccountID: account.ID, At: at, Kind: "snapshot", Numbers: []string{"1"}}); err != nil {
		return err
	}

	if err := q.InsertOrderEvent(ctx, store.OrderEvent{OrderID: id, At: at, State: "new", Source: "snapshot"}); err != nil {
		return err
	}

	// The order went to a fulfilment centre and has one parcel, so that a later migration's change of the exchange's own rows is
	// upgraded from a database that holds some.
	if err := q.SaveExchangeOrder(ctx, store.ExchangeOrder{OrderID: id, FcID: "fc-1", State: "reserved", SentAt: at, UpdatedAt: at}); err != nil {
		return err
	}

	if err := q.ReplaceParcels(ctx, id, []store.Parcel{{OrderID: id, Number: 1, MpNumber: "1"}}); err != nil {
		return err
	}

	// The order was sold, with an amount the marketplace kept, and its product has a cost price (Plan 10), so that a later
	// migration's change of the sales' own rows is upgraded from a database that holds some.
	revenue, payout := int64(100000), int64(85000)
	if _, err := q.PutSales(ctx, account.ID, []store.Sale{{
		Number: "S1", Kind: "sale", Order: "1", Card: "p1", Units: 1, At: at, Revenue: &revenue, Payout: &payout, Currency: "RUB",
		Charges: []store.SaleAmount{{Kind: "snapshot", Amount: 15000}},
	}}, at, moscow); err != nil {
		return err
	}

	if _, err := q.PutCostPrice(ctx, store.CostPrice{KeyKind: "barcode", Key: "4600000000001", StartsOn: "2026-11-01", Price: 50000, Source: "typed"}, at); err != nil {
		return err
	}

	if err := snapshotMoneyAndAdvertising(ctx, q, account.ID, at); err != nil {
		return err
	}

	if err := snapshotPurchase(ctx, q, account.ID, at); err != nil {
		return err
	}

	if err := snapshotMoneyFile(ctx, q, account.ID, at); err != nil {
		return err
	}

	return q.InsertJournalEntry(ctx, store.JournalEntry{
		At: at, AccountID: account.ID, Marketplace: "snapshot", Method: "GET", Path: "/", Outcome: "done", Job: "snapshot",
	})
}

// snapshotMoneyAndAdvertising writes a money document with a charge of advertising beyond its payouts, its control total and a
// name of the marketplace's (Plan 11), and the advertising of a campaign with the account's second key (Plan 12), so that a later
// migration's change of their rows is upgraded from a database that holds some.
func snapshotMoneyAndAdvertising(ctx context.Context, q *store.Queries, accountID int64, at time.Time) error {
	if err := q.PutMoneyDocument(ctx, accountID, store.MoneyRows{
		MoneyDocument: store.MoneyDocument{Number: "M1", From: "2026-11-10", To: "2026-11-16", Version: "snapshot"},
		Charges: []store.Charge{{
			Kind: "snapshot", Group: "advertising", Amount: 12000, Day: "2026-11-12", Product: "p1", Currency: "RUB", Bonus: 2000,
			Campaign: "501", CampaignName: "Осень",
		}},
	}, at, moscow); err != nil {
		return err
	}

	if err := q.PutMoneyControl(ctx, store.MoneyControl{AccountID: accountID, From: "2026-11-10", To: "2026-11-16", Control: 0, ReadAt: at}); err != nil {
		return err
	}

	if err := q.PutMarketplaceNames(ctx, accountID, []store.MarketplaceName{{Number: "snapshot", Name: "Снимок"}}, at); err != nil {
		return err
	}

	if err := q.PutAdvertising(ctx, accountID, store.AdvertisingRows{
		Campaigns: []store.AdvertisingCampaign{{Number: "501", Name: "Осень", Kind: "auction"}},
		Spend: []store.AdvertisingSpend{{
			Role: "billed", Source: store.SpendOfAccount, Campaign: "501", Day: "2026-11-12", Amount: 12000, Currency: "RUB",
		}},
	}, at); err != nil {
		return err
	}

	return q.PutSecondKey(ctx, store.SecondKeyRow{
		AccountID: accountID, SecretName: "snapshot.second", Shown: "1@advertising.performance.ozon.ru", Last4: "abcd",
		State: store.SecondKeyChecked, LastCheckAt: at, SavedAt: at,
	})
}

// snapshotMoneyFile loads a money document from a file (Plan 16): the goods' money of the snapshot's sold order, which makes its
// sale final with a payout worked out, and of an order no account read.
func snapshotMoneyFile(ctx context.Context, q *store.Queries, accountID int64, at time.Time) error {
	control, goods, foreign := int64(95000), int64(90000), int64(10000)

	_, err := q.PutMoneyFile(ctx, accountID, store.MoneyRows{
		MoneyDocument: store.MoneyDocument{
			Number: "Договор №001 от 2026-11-17", From: "2026-11-17", To: "2026-11-17", Control: &control, Total: control,
			Contract: "Договор", Title: "001", Issued: "2026-11-17",
		},
		Sales: []store.MoneySale{
			{ByOrder: true, PayoutFrom: &goods, Words: "Товары продавцов", Sale: store.Sale{
				Kind: "sale", Order: "1", Currency: "RUB", Charges: []store.SaleAmount{{Kind: "Комиссия", Amount: 5000, Group: "commission"}},
			}},
			{ByOrder: true, PayoutFrom: &foreign, Words: "Товары продавцов", Sale: store.Sale{Kind: "sale", Order: "999", Currency: "RUB"}},
		},
	}, at, moscow)

	return err
}

// snapshotPurchase writes a day of the stock record, a real warehouse of the account's warehouse, a product's purchase settings,
// «На моём складе», an entry ordered from a supplier and a row of advertising statistics (Plan 13), so that a later migration's
// change of their rows is upgraded from a database that holds some.
func snapshotPurchase(ctx context.Context, q *store.Queries, accountID int64, at time.Time) error {
	if _, err := q.PutStockDays(ctx, accountID, "2026-11-17", []store.StockDay{{Product: "p1", Available: 3, Named: true}}); err != nil {
		return err
	}

	if _, err := q.PutRealWarehouse(ctx, store.RealWarehouse{
		Name: "Снимок", Places: []store.RealPlace{{AccountID: accountID, Warehouse: "1"}},
	}, at); err != nil {
		return err
	}

	lead, supplier := int64(21), "Снимок"
	if err := q.PutPurchaseSetting(ctx, store.PurchaseSetting{
		KeyKind: "barcode", Key: "4600000000001", LeadDays: &lead, Supplier: &supplier, Source: "typed",
	}, at); err != nil {
		return err
	}

	if err := q.PutMyStock(ctx, store.MyStock{KeyKind: "barcode", Key: "4600000000001", Units: 10, SetOn: "2026-11-17", Source: "typed"}, at); err != nil {
		return err
	}

	if _, err := q.AddSupplierOrder(ctx, store.SupplierOrder{
		KeyKind: "barcode", Key: "4600000000001", Units: 12, ExpectedOn: "2026-12-01", Note: "снимок",
	}, at); err != nil {
		return err
	}

	shows := int64(1000)

	return q.PutAdvertising(ctx, accountID, store.AdvertisingRows{
		Stats:     []store.AdvertisingStat{{Source: store.SpendOfAccount, Campaign: "501", Day: "2026-11-12", Product: "p1", Shows: &shows}},
		StatSpans: []store.StatSpan{{From: "2026-11-12", To: "2026-11-12"}},
	}, at)
}

// assertSnapshotMarketplaceRows checks the rows snapshotMarketplaceRows wrote; a snapshot made before the second
// migration has none.
func assertSnapshotMarketplaceRows(t *testing.T, s *store.Store) {
	t.Helper()

	ctx := t.Context()
	q := s.Read()

	accounts, err := q.Accounts(ctx)
	if err != nil || len(accounts) != 1 || accounts[0].Name != "snapshot" {
		t.Fatalf("the account did not survive: %+v, %v", accounts, err)
	}

	id := accounts[0].ID

	// The listed warehouse and, since Plan 15, the one an order named; sorted by name.
	if w, err := q.Warehouses(ctx, id); err != nil || len(w) != 2 || w[0].Number != "3" || !w[0].FromOrder.Equal(snapshotMoment()) ||
		w[1].Number != "1" || !w[1].FromOrder.IsZero() {
		t.Fatalf("the warehouses did not survive: %+v, %v", w, err)
	}

	if mark, err := q.Mark(ctx, id, "orders.feed"); err != nil || mark != "snapshot" {
		t.Fatalf("the mark did not survive: %q, %v", mark, err)
	}

	o, err := q.OrderByNumber(ctx, id, "1")
	if err != nil {
		t.Fatalf("the order did not survive: %v", err)
	}

	if events, err := q.OrderEvents(ctx, o.ID); err != nil || len(events) != 1 {
		t.Fatalf("the order's event did not survive: %+v, %v", events, err)
	}

	if n, err := q.CountJournalEntries(ctx, store.JournalFilter{}); err != nil || n != 1 {
		t.Fatalf("the journal row did not survive: %d, %v", n, err)
	}
}

// copyOfSnapshot copies a database of testdata/ into the test's own folder and returns the copy's path.
func copyOfSnapshot(t *testing.T, name string) string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("testdata", name)) //nolint:gosec // G304: a file of testdata/
	if err != nil {
		t.Fatalf("read the snapshot: %v", err)
	}

	path := filepath.Join(t.TempDir(), "wyo.db")
	if err := os.WriteFile(path, data, 0o600); err != nil { //nolint:gosec // G703: the test's own folder
		t.Fatalf("write the copy: %v", err)
	}

	return path
}

func TestTheSnapshotMakerWritesADatabaseThatKeepsItsRows(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "made.db")
	if err := makeSnapshot(t.Context(), path); err != nil {
		t.Fatalf("makeSnapshot: %v", err)
	}

	for _, side := range []string{path + "-wal", path + "-shm"} {
		if _, err := os.Stat(side); err == nil {
			t.Fatalf("%s is left beside the snapshot: a snapshot is one file", filepath.Base(side))
		}
	}

	made := storekit.OpenAt(t, path)
	assertSnapshotContent(t, made)
	assertSnapshotMarketplaceRows(t, made)
}

// TestTheSnapshotMakerWritesRowsOfTheMoneyAndTheAdvertising: a snapshot holds rows in the tables of the money documents (Plan 11),
// of the advertising (Plan 12) and of «Закупка» with the advertising statistics (Plan 13), so that a later migration's change of
// them is upgraded from a database that holds some.
func TestTheSnapshotMakerWritesRowsOfTheMoneyAndTheAdvertising(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "made.db")
	if err := makeSnapshot(t.Context(), path); err != nil {
		t.Fatalf("makeSnapshot: %v", err)
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}

	defer func() { _ = db.Close() }()

	var empty []string

	for _, table := range []string{
		"sales", "sale_charges", "cost_prices", // Plan 10
		"money_documents", "charges", "money_controls", "marketplace_names", // Plan 11
		"advertising_campaigns", "advertising_spend", "account_second_keys", // Plan 12
		"stock_days", "real_warehouses", "real_warehouse_places", "purchase_settings", "my_stock", "supplier_orders", // Plan 13
		"advertising_stats", // Plan 13
	} {
		var n int
		if err := db.QueryRowContext(t.Context(), "SELECT count(*) FROM "+table).Scan(&n); err != nil {
			t.Fatalf("count %s: %v", table, err)
		}

		if n == 0 {
			empty = append(empty, table)
		}
	}

	if len(empty) > 0 {
		t.Fatalf("the snapshot's tables without a row: %v", empty)
	}
}

func TestASnapshotIsNeverOverwritten(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "made.db")
	if err := os.WriteFile(path, []byte("released"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	if err := makeSnapshot(t.Context(), path); err == nil {
		t.Fatal("a snapshot of a released version must never be overwritten")
	}
}

// TestWriteTheSnapshotOfTheVersionBeingReleased does its work only when -snapshot=<name> is given.
func TestWriteTheSnapshotOfTheVersionBeingReleased(t *testing.T) {
	if *snapshotName == "" {
		return
	}

	if err := makeSnapshot(t.Context(), filepath.Join("testdata", *snapshotName+".db")); err != nil {
		t.Fatalf("makeSnapshot: %v", err)
	}
}

// TestTheSnapshotMakerWritesADocumentLoadedFromAFile: a snapshot holds a money document the owner loaded from a file, a sale it made
// final with its payout worked out, and the money of an order no account read (Plan 16, migration 0016), so that a later migration's
// change of them is upgraded from a database that holds some.
func TestTheSnapshotMakerWritesADocumentLoadedFromAFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "made.db")
	if err := makeSnapshot(t.Context(), path); err != nil {
		t.Fatalf("makeSnapshot: %v", err)
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}

	defer func() { _ = db.Close() }()

	for _, query := range []string{
		"SELECT count(*) FROM money_documents WHERE source = 'file' AND contract != '' AND title != '' AND issued != ''",
		"SELECT count(*) FROM sales WHERE payout_base IS NOT NULL AND final = 1",
		"SELECT count(*) FROM charges WHERE unmatched = 'no_account'",
	} {
		var n int
		if err := db.QueryRowContext(t.Context(), query).Scan(&n); err != nil || n == 0 {
			t.Errorf("%s: %d rows, %v", query, n, err)
		}
	}
}
