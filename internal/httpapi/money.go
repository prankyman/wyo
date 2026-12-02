package httpapi

import (
	"errors"
	"net/http"

	"github.com/prankyman/wyo/internal/httpapi/gen"
	"github.com/prankyman/wyo/internal/money"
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
			if d.AccountID == acc.ID {
				item.Documents = append(item.Documents, gen.MoneyDocumentRow{
					Number: d.Number, From: dateOf(d.From), To: dateOf(d.To), ReadAt: d.ReadAt, Control: d.Control, Total: d.Total,
					Mark: markBody(money.Compare(d.Control, d.Total)),
				})
			}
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
