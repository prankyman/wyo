package performance

import (
	"context"

	"github.com/prankyman/wyo/internal/marketplace"
)

// The cabinet's own functions and numbers, for its tests (package performance_test).
var (
	ReadTable = func(body []byte) (first string, rows [][]string, err error) {
		t, err := readTable(body)

		return t.first, t.rows, err
	}
	DayOf = dayOf
)

// MaxLooks is how many looks at a report the cabinet makes before it gives up.
const MaxLooks = maxLooks

// Ensure makes sure the cabinet holds a token for the account's second key that is not near its end.
func (c *Cabinet) Ensure(ctx context.Context, conn marketplace.Conn) error {
	return c.ensure(ctx, conn)
}
