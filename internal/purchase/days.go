package purchase

import (
	"context"

	"github.com/prankyman/wyo/internal/stock"
	"github.com/prankyman/wyo/internal/store"
)

// KeptDays is how many days the record of stock keeps: the longest period of the speed of sales, 60 days, and today.
const KeptDays = 61

// RecordDay writes the record of a day of the owner's zone (Plan 13, section A) for every product of an account's catalogue, from
// the stock the store holds after a reading: its units «Доступно» at the account's places, counted by stock.Available (a real
// warehouse and a group of warehouses once), and whether a place named the number. The record keeps the day's largest; a reading
// that found no more writes nothing. It says how many rows it wrote.
func RecordDay(ctx context.Context, q *store.Queries, accountID int64, day string) (int, error) {
	d, err := stock.LoadAccount(ctx, q, accountID)
	if err != nil {
		return 0, err
	}

	units := stock.UnitsOfProducts(d)
	list := make([]store.StockDay, 0, len(units))

	for _, u := range units {
		row := store.StockDay{Product: u.Product, Named: u.Available != nil}
		if u.Available != nil {
			row.Available = max(*u.Available, 0)
		}

		list = append(list, row)
	}

	return q.PutStockDays(ctx, accountID, day, list)
}

// Prune deletes the days of the record older than KeptDays, today included, and says how many rows it deleted.
func Prune(ctx context.Context, q *store.Queries, today string) (int, error) {
	return q.PruneStockDays(ctx, addDays(today, -(KeptDays-1)))
}
