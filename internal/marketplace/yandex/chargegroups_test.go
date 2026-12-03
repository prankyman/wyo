package yandex_test

import (
	"testing"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/yandex"
	"github.com/prankyman/wyo/internal/marketplace/yandex/yandexapi"
)

// TestEveryKindOfFeeOfTheStatsHasItsGroup walks every kind of fee of Яндекс Маркет's schema OrdersStatsCommissionType: each has a
// group of its own in the table, so that a kind the description file gains later and the table lacks fails here and is not
// counted as «other» unseen.
func TestEveryKindOfFeeOfTheStatsHasItsGroup(t *testing.T) {
	t.Parallel()

	want := map[yandexapi.OrdersStatsCommissionType]marketplace.ChargeGroup{
		yandexapi.FEE:                       marketplace.GroupCommission,
		yandexapi.SHOPSERVICEPLACEMENT:      marketplace.GroupCommission,
		yandexapi.AGENCY:                    marketplace.GroupCommission,
		yandexapi.PAYMENTTRANSFER:           marketplace.GroupCommission,
		yandexapi.ILLIQUIDGOODSSALE:         marketplace.GroupCommission,
		yandexapi.DELIVERYTOCUSTOMER:        marketplace.GroupDelivery,
		yandexapi.EXPRESSDELIVERYTOCUSTOMER: marketplace.GroupDelivery,
		yandexapi.CROSSREGIONALDELIVERY:     marketplace.GroupDelivery,
		yandexapi.AGENCYCOMMISSION3PL:       marketplace.GroupDelivery,
		yandexapi.SORTING:                   marketplace.GroupDelivery,
		yandexapi.INTAKESORTING:             marketplace.GroupDelivery,
		yandexapi.RETURNPROCESSING:          marketplace.GroupDelivery,
		yandexapi.FULFILLMENT:               marketplace.GroupDelivery,
		yandexapi.FULFILLMENTWITHDRAW:       marketplace.GroupDelivery,
		yandexapi.RETURNEDORDERSSTORAGE:     marketplace.GroupStorage,
		yandexapi.LOYALTYPARTICIPATIONFEE:   marketplace.GroupLoyalty,
		yandexapi.AUCTIONPROMOTION:          marketplace.GroupAdvertising,
		yandexapi.INSTALLMENT:               marketplace.GroupOther,
		yandexapi.ITEMBOOKING:               marketplace.GroupOther,
	}

	for kind, group := range want {
		if !kind.Valid() {
			t.Errorf("%s is no kind of fee of the schema", kind)
		}

		if got := yandex.CommissionGroup(string(kind)); got != group {
			t.Errorf("the group of %s is %q, want %q", kind, got, group)
		}
	}

	if got := yandex.CommissionGroup("A_KIND_YANDEX_MARKET_ADDS_LATER"); got != marketplace.GroupOther {
		t.Errorf("the group of a kind that is unknown is %q, want other", got)
	}
}
