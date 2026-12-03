package stock

import (
	"context"

	"github.com/prankyman/wyo/internal/store"
)

// Load reads what the views are made of, as the store holds it: «Остатки» and «Закупка» (Plan 13) read it the same way.
func Load(ctx context.Context, q *store.Queries) (Data, error) { return load(ctx, q, 0) }

// LoadAccount reads the same of one account alone (the real warehouses whole): the daily record of stock counts the units of an
// account's products in that account's places only.
func LoadAccount(ctx context.Context, q *store.Queries, accountID int64) (Data, error) {
	return load(ctx, q, accountID)
}

// load reads the data of every account, or of the account only when it is not 0.
func load(ctx context.Context, q *store.Queries, only int64) (Data, error) {
	d := Data{Warehouses: map[int64][]store.Warehouse{}}
	keep := func(account int64) bool { return only == 0 || account == only }

	accounts, err := q.Accounts(ctx)
	if err != nil {
		return d, err
	}

	for _, acc := range accounts {
		if !keep(acc.ID) {
			continue
		}

		d.Accounts = append(d.Accounts, acc)

		if d.Warehouses[acc.ID], err = q.Warehouses(ctx, acc.ID); err != nil {
			return d, err
		}
	}

	own, err := q.OwnWarehouses(ctx)
	if err != nil {
		return d, err
	}

	d.Own = filter(own, func(w store.OwnWarehouse) bool { return keep(w.AccountID) })

	if only == 0 {
		d.Products, err = q.AllProducts(ctx)
	} else {
		d.Products, err = q.Products(ctx, only)
	}

	if err != nil {
		return d, err
	}

	rows, err := q.AllStock(ctx)
	if err != nil {
		return d, err
	}

	d.Stock = filter(rows, func(r store.StockRow) bool { return keep(r.AccountID) })

	reads, err := q.StockReads(ctx)
	if err != nil {
		return d, err
	}

	d.Reads = filter(reads, func(r store.StockRead) bool { return keep(r.AccountID) })
	d.Reals, err = q.RealWarehouses(ctx)

	return d, err
}

// filter keeps the items of a list that answer keep.
func filter[T any](list []T, keep func(T) bool) []T {
	out := make([]T, 0, len(list))

	for _, item := range list {
		if keep(item) {
			out = append(out, item)
		}
	}

	return out
}
