package sync_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/sync"
	"github.com/prankyman/wyo/internal/testkit/memadapter"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

func newFilingRig(t *testing.T) (*salesRig, *memadapter.Filing) {
	t.Helper()

	filing := memadapter.NewFiling()

	return newSalesRig(t, filing.Adapter, filing, filing.SalesBook), filing
}

// aLoadedReport is the document of a report file: the goods' money of the order of sale a, an unknown kind of row and a claim.
func aLoadedReport() marketplace.MoneyDocument {
	control, sum := int64(110000), int64(110000)

	return marketplace.MoneyDocument{
		MoneyDocumentRef: marketplace.MoneyDocumentRef{Number: "Д-1 №001 от 2026-11-20", From: "2026-11-20", To: "2026-11-20", Control: &control},
		Contract:         "Д-1", Title: "001", Issued: "2026-11-20", Sum: &sum, Unknown: []string{"Новая услуга"},
		Sales: []marketplace.MoneySale{{ByOrder: true, PayoutFrom: one(130000), Sale: marketplace.Sale{
			Kind: marketplace.SaleSold, Order: "o-a", Currency: marketplace.Rouble,
			Charges: []marketplace.Amount{{Kind: "Комиссия за товарную категорию", Kopecks: 13000, Group: marketplace.GroupCommission}},
		}}},
		Charges: []marketplace.MoneyCharge{
			{Kind: "Новая услуга", Group: marketplace.GroupOther, Kopecks: 5000, Day: "2026-11-20", Currency: marketplace.Rouble},
			{Kind: "Претензия", Group: marketplace.GroupDeductions, Kopecks: 2000, Day: "2026-11-20", Currency: marketplace.Rouble},
		},
	}
}

func TestALoadedFileIsWrittenAsAFinalDocumentAndTheJournalSaysOnlyItsNumberAndItsUnknownWords(t *testing.T) {
	t.Parallel()

	r, filing := newFilingRig(t)
	filing.PutSale(sold("a", synckit.Noon().Add(-48*time.Hour), 120000))
	filing.PutFile("report-bytes", aLoadedReport())
	r.run(t)

	before := len(r.kit.Rows(t))

	loaded, err := r.engine.LoadMoneyFile(t.Context(), r.account.ID, []byte("report-bytes"))
	if err != nil {
		t.Fatalf("LoadMoneyFile: %v", err)
	}

	if loaded.Document.Title != "001" || loaded.Document.Total != 110000 || loaded.Document.Source != "file" || loaded.Outcome.Orders != 1 ||
		len(loaded.Outcome.Unmatched) != 0 {
		t.Fatalf("the loaded document: %+v", loaded)
	}

	list, err := r.kit.Store.Read().SalesOfOrder(t.Context(), r.account.ID, "o-a")
	if err != nil || len(list) != 1 || !list[0].Final || *list[0].Payout != 117000 || *list[0].Revenue != 150000 {
		t.Fatalf("the sale the report covers: %+v, %v", list, err)
	}

	rows := r.kit.Rows(t)[before:]
	want := map[string]string{"money_file_loaded": "загружен отчёт № 001 от 20.11.2026", "unknown_row_kind": "Новая услуга"}

	if len(rows) != len(want) {
		t.Fatalf("the journal's rows of the loading: %+v, want %v", rows, want)
	}

	for _, row := range rows {
		if row.ErrorText != want[row.ErrorCode] || row.Job != string(marketplace.MoneyFile) || row.AccountID != r.account.ID {
			t.Fatalf("a journal row of the loading: %+v, want %v", row, want)
		}
	}
}

func TestTheJournalWritesTheReportsDayAsTheScreensDoAndADayItCannotReadAsGiven(t *testing.T) {
	t.Parallel()

	for issued, want := range map[string]string{"2026-11-20": "20.11.2026", "ноябрь 2026": "ноябрь 2026"} {
		r, filing := newFilingRig(t)
		doc := aLoadedReport()
		doc.Issued = issued
		filing.PutFile("report-bytes", doc)
		r.run(t)

		before := len(r.kit.Rows(t))
		if _, err := r.engine.LoadMoneyFile(t.Context(), r.account.ID, []byte("report-bytes")); err != nil {
			t.Fatalf("LoadMoneyFile with the day %q: %v", issued, err)
		}

		lines := []string{}
		for _, row := range r.kit.Rows(t)[before:] {
			if row.ErrorCode == "money_file_loaded" {
				lines = append(lines, row.ErrorText)
			}
		}

		if len(lines) != 1 || lines[0] != "загружен отчёт № 001 от "+want {
			t.Fatalf("the journal's lines of a report of the day %q: %q, want only «загружен отчёт № 001 от %s»", issued, lines, want)
		}
	}
}

func TestARefusedFileWritesNothingAndAMarketplaceWithoutFilesIsRefusedBeforeReading(t *testing.T) {
	t.Parallel()

	r, filing := newFilingRig(t)

	_, err := r.engine.LoadMoneyFile(t.Context(), r.account.ID, []byte("a photo"))

	var refusal *marketplace.Refusal
	if !errors.As(err, &refusal) || refusal.Code != memadapter.CodeNotAReport || len(r.documents(t)) != 0 {
		t.Fatalf("a file that is not the report: %v, documents %+v", err, r.documents(t))
	}

	paying, _ := newMoneyRig(t, 1)
	if _, err := paying.engine.LoadMoneyFile(t.Context(), paying.account.ID, []byte("report-bytes")); !errors.Is(err, sync.ErrNoMoneyFile) {
		t.Fatalf("a marketplace whose money is read, not loaded: %v", err)
	}

	if _, err := r.engine.LoadMoneyFile(t.Context(), r.account.ID+100, []byte("report-bytes")); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("an account that does not exist: %v", err)
	}

	if filing.FileReads() != 1 {
		t.Fatalf("the adapter read %d files, want only the one of the account that gives money in a file", filing.FileReads())
	}
}

func TestARemovedFileMakesItsSalesPreliminaryAgain(t *testing.T) {
	t.Parallel()

	r, filing := newFilingRig(t)
	filing.PutSale(sold("a", synckit.Noon().Add(-48*time.Hour), 120000))
	filing.PutFile("report-bytes", aLoadedReport())
	r.run(t)

	if _, err := r.engine.LoadMoneyFile(t.Context(), r.account.ID, []byte("report-bytes")); err != nil {
		t.Fatalf("LoadMoneyFile: %v", err)
	}

	for _, want := range []bool{true, false} {
		found, err := r.engine.RemoveMoneyFile(t.Context(), r.account.ID, "Д-1 №001 от 2026-11-20")
		if err != nil || found != want {
			t.Fatalf("RemoveMoneyFile: %v, %v, want found %v", found, err, want)
		}
	}

	list, err := r.kit.Store.Read().SalesOfOrder(t.Context(), r.account.ID, "o-a")
	if err != nil || len(list) != 1 || list[0].Final || len(r.documents(t)) != 0 {
		t.Fatalf("the sale after its report was removed: %+v, %v", list, err)
	}
}

// TestTheBellNamesOnlyTheMarketplacesWhoseMoneyComesInAFileAndAFailedReadingIsAnError: a marketplace whose money the wyo server
// does not take from a file the owner loads (here one that is not registered) never gets the notice of a missing report, however
// old its sales without money; and a reading of the store that fails is the bell's error, never an empty list.
func TestTheBellNamesOnlyTheMarketplacesWhoseMoneyComesInAFileAndAFailedReadingIsAnError(t *testing.T) {
	t.Parallel()

	r, _ := newFilingRig(t)
	old := synckit.Noon().AddDate(0, 0, -30)

	err := r.kit.Store.Do(t.Context(), func(q *store.Queries) error {
		other, err := q.InsertAccount(t.Context(), store.Account{
			Marketplace: "wildberries", Name: "Другой магазин", State: "working", SecretName: "other.key", KeyLast4: "…abcd",
			DeadlineHours: 48, CreatedAt: old,
		})
		if err != nil {
			return err
		}

		for _, a := range []int64{r.account.ID, other.ID} {
			if _, err := q.PutSales(t.Context(), a, []store.Sale{{
				Number: "o-old/a", Kind: "sale", Order: "o-old", Product: "a", Units: 1, At: old, Revenue: one(100000), Currency: "RUB",
			}}, old, old.Location()); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		t.Fatalf("write: %v", err)
	}

	list, err := r.engine.Notices(t.Context())
	if err != nil || len(list) != 1 || list[0].Params["marketplace"] != r.account.Marketplace || list[0].Params["sales"] != 1 {
		t.Fatalf("the bell's notices: %+v, %v; want one, of %s's one sale", list, err, r.account.Marketplace)
	}

	ended, cancel := context.WithCancel(t.Context())
	cancel()

	if list, err := r.engine.Notices(ended); err == nil {
		t.Fatalf("a reading that fails gave the notices %+v and no error", list)
	}
}
