package store

import (
	"context"
	"time"

	"github.com/prankyman/wyo/internal/store/db"
)

// RecutDays writes again the day of every record whose marketplace gave its moment: the moment's day in loc, the time zone the
// owner chose (Plan 12, section J), and the day of every amount kept inside a record's payout or shown with it follows its
// record. A record whose marketplace gave only its day (day_only) keeps it, and so does every amount a marketplace gives for a
// whole day: a charge of a money document beyond the payouts and a day of advertising spend. It gives how many records changed
// their day. Run it inside the transaction that keeps the zone, so that no reading sees the days half cut.
func (q *Queries) RecutDays(ctx context.Context, loc *time.Location) (int, error) {
	rows, err := q.q.ListSaleMoments(ctx)
	if err != nil {
		return 0, kind(err)
	}

	changed := 0

	for _, r := range rows {
		day := dayOf(moment(r.At), false, loc)
		if day == r.Day {
			continue
		}

		if err := q.q.SetSaleDay(ctx, db.SetSaleDayParams{Day: day, ID: r.ID}); err != nil {
			return changed, kind(err)
		}

		changed++
	}

	if changed == 0 {
		return 0, nil
	}

	return changed, kind(q.q.SetChargeDaysOfSales(ctx))
}
