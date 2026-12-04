package megamarket_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/prankyman/wyo/internal/fakes/megamarket"
	"github.com/prankyman/wyo/internal/marketplace/megamarket/mmapi/orders"
)

func TestEveryShipmentCarriesTheMadeUpBuyerInEveryField(t *testing.T) {
	t.Parallel()

	values := megamarket.BuyerValues()
	if len(values) < 6 {
		t.Fatalf("BuyerValues lists %d values, want at least a name, an address, a telephone, an e-mail, a comment and an intercom code", len(values))
	}

	seen := map[string]bool{}

	for _, value := range values {
		if len(value) < 5 || seen[value] {
			t.Errorf("the value %q is too short to be distinctive or is listed twice", value)
		}

		seen[value] = true
	}

	r := newReadyRig(t)

	for _, scheme := range []string{"DELIVERY_BY_MERCHANT", "COLLECT_BY_CUSTOMER", "DELIVERY_BY_GOODS"} {
		number := r.shipment(map[string]any{"serviceScheme": scheme})

		var out orders.OrderGetResponse

		got := r.answer(pathGet, map[string]any{"data": map[string]any{"shipments": []string{number}}}, &out)

		for _, value := range values {
			if !strings.Contains(got.body, value) {
				t.Errorf("%s: the answer lacks the buyer's value %q", scheme, value)
			}
		}

		s := out.Data.Shipments[0]
		for name, field := range map[string]string{
			"customerFullName": s.CustomerFullName, "customerAddress": s.CustomerAddress,
			"customer.phone": deref(s.Customer.Phone), "customer.email": deref(s.Customer.Email), "customer.comment": deref(s.Customer.Comment),
			"access.intercom": s.Access.Intercom, "access.comment": s.Access.Comment,
		} {
			if !slices.Contains(values, field) {
				t.Errorf("%s: %s is %q, which BuyerValues does not list", scheme, name, field)
			}
		}
	}
}

func deref(p *string) string {
	if p == nil {
		return ""
	}

	return *p
}
