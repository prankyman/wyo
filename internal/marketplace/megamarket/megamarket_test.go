package megamarket_test

import (
	"testing"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/contracttest"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

func TestTheAdapterKeepsTheContractAgainstTheFake(t *testing.T) {
	t.Parallel()

	r := newRig(t)

	contracttest.RunAdapterContract(t, contracttest.Fixture{
		Adapter:          r.adapter,
		Now:              synckit.Noon(),
		ProfileFromCheck: true,
		NoProfile:        true,
		Key:              func(t *testing.T) map[string]string { return r.key(t) },
		Conn:             func(t *testing.T, key map[string]string) marketplace.Conn { return r.conn(t, key) },
		NewOrder:         func(t *testing.T, key map[string]string) string { return r.shipment(t, key, map[string]any{}) },
		CancelOrder: func(t *testing.T, key map[string]string, number string) {
			r.status(t, key, number, "CUSTOMER_CANCELED", "")
		},
		Stock: contracttest.StockFixture{
			PageSize: 100,
			NewProduct: func(t *testing.T, key map[string]string, p marketplace.Product) string {
				r.addCard(t, key, map[string]any{
					"offerId": p.Article, "goodsId": 5000 + int(r.keys.Add(1)), "name": p.Name, "brand": "Бренд", "barcodes": p.Barcodes, "status": "ACTIVE",
				})

				return p.Article
			},
			RemoveProduct: func(t *testing.T, key map[string]string, number string) { r.removeCard(t, key, number) },
			SetStock: func(t *testing.T, key map[string]string, own bool, warehouse, product string, count int64) {
				if own {
					t.Fatal("Мегамаркет keeps no goods of the seller's in a warehouse of its own")
				}

				r.control(t, key, "/__control/stock", map[string]any{
					"locationId": warehouse, "offerId": product, "remainQuantity": count, "sourceQuantity": count,
				})
			},
		},
		// The parts of Plan 16, each set up in its own file.
		Sales:       r.salesFixture(),
		Advertising: r.advertisingFixture(),
		MoneyFile:   r.moneyFileFixture(),
	})
}
