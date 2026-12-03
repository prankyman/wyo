package purchase

import (
	"context"
	"fmt"
	"time"

	"github.com/prankyman/wyo/internal/settings"
	"github.com/prankyman/wyo/internal/stock"
	"github.com/prankyman/wyo/internal/store"
)

// ArrivedDays is how long an entry ordered from a supplier stays in a product's panel after it arrived.
const ArrivedDays = 30

// Read reads what «Закупка» is counted from on the day today of the owner's zone: the stock, the order lines and the record of
// stock since the period's first day, the owner's numbers, the entries ordered from a supplier — open, or arrived in the last
// ArrivedDays days —, the cost prices and the deliveries to the marketplaces' own warehouses (Plan 14).
func Read(ctx context.Context, q *store.Queries, today string, zone *time.Location, d settings.PurchaseDefaults) (Input, error) {
	in := Input{Today: today, Zone: zone, Defaults: d}
	period := PeriodOf(today, d.Window)

	start, err := time.ParseInLocation(store.DayLayout, period.From, zone)
	if err != nil {
		return in, fmt.Errorf("the period's first day: %w", err)
	}

	steps := []func() error{
		func() (err error) { in.Stock, err = stock.Load(ctx, q); return err },
		func() (err error) { in.Lines, err = q.OrderedLinesSince(ctx, start); return err },
		func() (err error) { in.Days, err = q.StockDaysSince(ctx, period.From); return err },
		func() (err error) { in.Since, err = q.FirstStockDay(ctx); return err },
		func() (err error) { in.Settings, err = q.PurchaseSettings(ctx); return err },
		func() (err error) { in.Mine, err = q.MyStock(ctx); return err },
		func() (err error) {
			in.Orders, err = q.SupplierOrders(ctx, start.AddDate(0, 0, d.Window-ArrivedDays))
			return err
		},
		func() (err error) { in.Prices, err = q.CostPrices(ctx); return err },
		func() (err error) { in.Deliveries, err = q.Deliveries(ctx); return err },
	}

	for _, step := range steps {
		if err := step(); err != nil {
			return in, fmt.Errorf("read the inputs of the purchase list: %w", err)
		}
	}

	return in, nil
}
