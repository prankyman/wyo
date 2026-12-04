package megamarket_test

import (
	"testing"

	"github.com/prankyman/wyo/internal/marketplace/contracttest"
)

// salesFixture is the fake's control calls of the part of Plan 16 the contract suite drives (section B). Мегамаркет's API gives no
// return and no payout of a sale (MMC G1, B10), so the suite makes neither and asks that the record carries no payout; a sale is a
// delivered shipment, and its order is the shipment's number.
func (r *rig) salesFixture() contracttest.SalesFixture {
	return contracttest.SalesFixture{
		NoReturns: true,
		NoPayout:  true,
		Sell: func(t *testing.T, key map[string]string) string {
			return r.delivered(t, key, 300, salesLot("ART-1", 1001, 500, 450, "DELIVERED", nil))
		},
	}
}
