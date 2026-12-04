package megamarket_test

import (
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace/contracttest"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// advertisingFixture is the fake's control calls of the part of Plan 16 the contract suite drives (section D). A campaign runs on a
// day: two advertisements, the first tied to the product of goodsId 1001 (the first card of every token) and billed 130.75
// roubles, the second tied to no product and billed 50, so that the part of the campaign's spend tied to a product is less than all
// of it. Мегамаркет has no second key and gives every key its advertising, so the fixture has neither; a window that starts
// before the day the fake gives is refused for its age.
func (r *rig) advertisingFixture() contracttest.AdvertisingFixture {
	return contracttest.AdvertisingFixture{
		Advertise: func(t *testing.T, key map[string]string, day string) string {
			t.Helper()

			r.campaigns(t, key, map[string]any{"rows": []map[string]any{
				adsRow(day, "5001", "7001", "1001", "чайник", nil),
				adsRow(day, "5001", "7002", "", "", map[string]any{"bonus": "0", "prepaid": "50.00", "offset": "0"}),
			}})

			return "5001"
		},
		RefuseOld: func(t *testing.T, key map[string]string) time.Time {
			t.Helper()

			before := synckit.Noon().AddDate(0, 0, -30)
			r.campaigns(t, key, map[string]any{"oldest": before.Format(time.DateOnly)})

			return before
		},
	}
}
