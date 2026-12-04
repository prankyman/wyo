package sync

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/prankyman/wyo/internal/journal"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/store"
)

// The money documents the owner loads from a file (Plan 16, section C): a marketplace whose API gives no money gives a report in
// its cabinet, which the owner downloads and loads into an account. The adapter reads only the file's bytes; nothing calls the
// marketplace, and the journal writes only the report's number and the words of the kinds of rows the adapter does not know —
// never the file's contents.

// ErrNoMoneyFile is an account whose marketplace gives no money in a file (it does not claim money.file).
var ErrNoMoneyFile = errors.New("the account's marketplace gives no money document in a file")

// The journal's codes of a loading.
const (
	codeMoneyFileLoaded = "money_file_loaded"
	codeUnknownRowKind  = "unknown_row_kind"
)

// moneyFilePath is the route the journal names a loading by: the wyo server's own, since no marketplace is called.
const moneyFilePath = "/api/v1/accounts/{id}/money/file"

// LoadedMoney is what a loading wrote: the document as the store keeps it, its orders, and the words of the kinds of rows the
// adapter does not know, each once, in order.
type LoadedMoney struct {
	Document store.MoneyDocument
	Outcome  store.MoneyFileOutcome
	Unknown  []string
}

// LoadMoneyFile reads the money document of a file loaded into an account and writes it in one transaction, replacing the same
// report loaded into any account of the marketplace. A file the adapter refuses comes back as its *marketplace.Refusal, and
// nothing is written.
func (e *Engine) LoadMoneyFile(ctx context.Context, accountID int64, file []byte) (LoadedMoney, error) {
	row, reader, err := e.moneyFileReader(ctx, accountID)
	if err != nil {
		return LoadedMoney{}, err
	}

	doc, err := reader.ReadMoneyFile(file)
	if err != nil {
		return LoadedMoney{}, err
	}

	var loaded LoadedMoney

	now := e.opts.Clock.Now()
	err = e.apply(ctx, []change{func(ctx context.Context, q *store.Queries) error {
		out, err := q.PutMoneyFile(ctx, accountID, storedMoney(doc, false), now, e.opts.Zone.Location())
		if err != nil {
			return err
		}

		kept, _, err := q.MoneyDocumentByNumber(ctx, accountID, doc.Number)
		loaded = LoadedMoney{Document: kept, Outcome: out}

		return err
	}})
	if err != nil {
		return LoadedMoney{}, err
	}

	e.noteMoneyFile(ctx, row, "загружен отчёт № "+doc.Title+" от "+screenDay(doc.Issued), codeMoneyFileLoaded)

	unknown := slices.Clone(doc.Unknown)
	slices.Sort(unknown)
	loaded.Unknown = slices.Compact(unknown)

	for _, word := range loaded.Unknown {
		e.noteMoneyFile(ctx, row, word, codeUnknownRowKind)
	}

	return loaded, nil
}

// RemoveMoneyFile removes the loaded document of the number from an account, and says whether there was one.
func (e *Engine) RemoveMoneyFile(ctx context.Context, accountID int64, number string) (bool, error) {
	if _, _, err := e.moneyFileReader(ctx, accountID); err != nil {
		return false, err
	}

	var found bool

	err := e.apply(ctx, []change{func(ctx context.Context, q *store.Queries) error {
		var err error

		found, err = q.DeleteMoneyFile(ctx, accountID, number)

		return err
	}})

	return found, err
}

// moneyFileReader gives the account and its adapter's reader of files.
func (e *Engine) moneyFileReader(ctx context.Context, accountID int64) (store.Account, marketplace.MoneyFileReader, error) {
	row, err := e.opts.Store.Read().Account(ctx, accountID)
	if err != nil {
		return store.Account{}, nil, err
	}

	adapter, known := e.opts.Registry.Get(row.Marketplace)
	if !known || !adapter.Describe().Supports(marketplace.MoneyFile) {
		return store.Account{}, nil, ErrNoMoneyFile
	}

	reader, ok := adapter.(marketplace.MoneyFileReader)
	if !ok {
		return store.Account{}, nil, ErrNoMoneyFile
	}

	return row, reader, nil
}

// screenDay writes a day as every screen of wyo writes it, 03.12.2026; a value that is not a day stays as it is.
func screenDay(iso string) string {
	day, err := time.Parse(time.DateOnly, iso)
	if err != nil {
		return iso
	}

	return day.Format("02.01.2006")
}

// noteMoneyFile writes one journal row of a loading.
func (e *Engine) noteMoneyFile(ctx context.Context, row store.Account, text, code string) {
	if e.opts.Journal == nil {
		return
	}

	e.opts.Journal.Record(ctx, journal.Entry{
		AccountID: row.ID, Marketplace: row.Marketplace, Method: http.MethodPost, Path: moneyFilePath, Status: http.StatusOK,
		Outcome: journal.Done, ErrorCode: code, ErrorText: text, Job: string(marketplace.MoneyFile),
	})
}
