package httpapi

import (
	"errors"
	"net/http"

	"github.com/prankyman/wyo/internal/httpapi/gen"
	"github.com/prankyman/wyo/internal/money"
	"github.com/prankyman/wyo/internal/refusal"
	"github.com/prankyman/wyo/internal/store"
)

// ListMoneyDocuments answers GET /api/v1/money/documents: the money documents of a period's days by account, each with its
// control mark, and the control totals of the periods a marketplace gives them for, each compared with the sum of the
// documents of its days.
func (a *api) ListMoneyDocuments(w http.ResponseWriter, r *http.Request, params gen.ListMoneyDocumentsParams) {
	ctx := r.Context()
	from, to := a.days(params.From, params.To)
	q := a.deps.Store.Read()

	accounts, errAccounts := q.Accounts(ctx)
	docs, errDocs := q.MoneyDocumentsOfDays(ctx, from, to)
	controls, errControls := q.MoneyControlsOfDays(ctx, from, to)

	if err := errors.Join(errAccounts, errDocs, errControls); err != nil {
		a.fail(w, r, err)

		return
	}

	body := gen.MoneyDocumentList{From: dateOf(from), To: dateOf(to), Accounts: []gen.MoneyAccountDocuments{}}

	for _, acc := range accounts {
		item := gen.MoneyAccountDocuments{
			AccountId: acc.ID, AccountName: acc.Name, Marketplace: acc.Marketplace, Documents: []gen.MoneyDocumentRow{},
			Periods: []gen.MoneyPeriodRow{},
		}

		for _, d := range docs {
			if d.AccountID != acc.ID {
				continue
			}

			row, err := documentRow(r, q, d)
			if err != nil {
				a.fail(w, r, err)

				return
			}

			item.Documents = append(item.Documents, row)
		}

		for _, c := range controls {
			if c.AccountID != acc.ID {
				continue
			}

			row, err := a.periodRow(r, q, c)
			if err != nil {
				a.fail(w, r, err)

				return
			}

			item.Periods = append(item.Periods, row)
		}

		if len(item.Documents) > 0 || len(item.Periods) > 0 {
			body.Accounts = append(body.Accounts, item)
		}
	}

	writeJSON(w, http.StatusOK, body)
}

// documentRow is a money document as the list gives it; a loaded one (Plan 16) with its contract, its own number and day, and its
// orders the wyo server could not give to a sale.
func documentRow(r *http.Request, q *store.Queries, d store.MoneyDocument) (gen.MoneyDocumentRow, error) {
	source := gen.MoneyDocumentRowSource(d.Source)
	row := gen.MoneyDocumentRow{
		Number: d.Number, From: dateOf(d.From), To: dateOf(d.To), ReadAt: d.ReadAt, Control: d.Control, Total: d.Total,
		Mark: markBody(money.Compare(d.Control, d.Total)), Source: &source,
	}

	if d.Source != store.SourceFile {
		return row, nil
	}

	issued := dateOf(d.Issued)
	row.Contract, row.Title, row.Issued = &d.Contract, &d.Title, &issued

	orders, err := q.UnmatchedOrders(r.Context(), d.ID)
	if err != nil {
		return row, err
	}

	unmatched := make([]gen.UnmatchedOrder, 0, len(orders))
	for _, o := range orders {
		unmatched = append(unmatched, gen.UnmatchedOrder{Order: o.Order, How: gen.UnmatchedOrderHow(o.How)})
	}

	row.Unmatched = &unmatched

	return row, nil
}

// LoadMoneyFile answers POST /api/v1/accounts/{id}/money/file (Plan 16): the account's adapter reads the file, and the document
// is written as a read one; the one call whose body may be larger than a few lines of JSON.
func (a *api) LoadMoneyFile(w http.ResponseWriter, r *http.Request, id int64) {
	var body gen.MoneyFileUpload
	if !decodeUpTo(w, r, &body, maxFileBody) {
		return
	}

	loaded, err := a.deps.Refresher.LoadMoneyFile(r.Context(), id, body.Content)
	if err != nil {
		a.fail(w, r, err)

		return
	}

	row, err := documentRow(r, a.deps.Store.Read(), loaded.Document)
	if err != nil {
		a.fail(w, r, err)

		return
	}

	unknown := loaded.Unknown
	if unknown == nil {
		unknown = []string{}
	}

	writeJSON(w, http.StatusOK, gen.MoneyFileLoaded{Document: row, Orders: loaded.Outcome.Orders, Unknown: unknown})
}

// DeleteMoneyDocument answers DELETE /api/v1/accounts/{id}/money/documents/{number} (Plan 16): only a document loaded from a file.
func (a *api) DeleteMoneyDocument(w http.ResponseWriter, r *http.Request, id int64, number string) {
	found, err := a.deps.Refresher.RemoveMoneyFile(r.Context(), id, number)
	if err != nil {
		a.fail(w, r, err)

		return
	}

	if !found {
		refusal.Code(w, http.StatusNotFound, "not_found")

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// periodRow is a period's control total against the sum of the account's documents of its days.
func (a *api) periodRow(r *http.Request, q *store.Queries, c store.MoneyControl) (gen.MoneyPeriodRow, error) {
	total, documents, err := q.SumOfDocuments(r.Context(), c.AccountID, c.From, c.To)
	if err != nil {
		return gen.MoneyPeriodRow{}, err
	}

	return gen.MoneyPeriodRow{
		From: dateOf(c.From), To: dateOf(c.To), ReadAt: c.ReadAt, Control: c.Control, Total: total, Documents: documents,
		Mark: markBody(money.ComparePeriod(c.From, c.To, c.Control, total, documents)),
	}, nil
}

func markBody(m money.Mark) gen.ControlMark {
	return gen.ControlMark{State: gen.ControlMarkState(m.State), Difference: m.Difference}
}
