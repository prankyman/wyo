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
		yandexapi.OrdersStatsCommissionTypeFEE:                       marketplace.GroupCommission,
		yandexapi.OrdersStatsCommissionTypeSHOPSERVICEPLACEMENT:      marketplace.GroupCommission,
		yandexapi.OrdersStatsCommissionTypeAGENCY:                    marketplace.GroupCommission,
		yandexapi.OrdersStatsCommissionTypePAYMENTTRANSFER:           marketplace.GroupCommission,
		yandexapi.OrdersStatsCommissionTypeILLIQUIDGOODSSALE:         marketplace.GroupCommission,
		yandexapi.OrdersStatsCommissionTypeDELIVERYTOCUSTOMER:        marketplace.GroupDelivery,
		yandexapi.OrdersStatsCommissionTypeEXPRESSDELIVERYTOCUSTOMER: marketplace.GroupDelivery,
		yandexapi.OrdersStatsCommissionTypeCROSSREGIONALDELIVERY:     marketplace.GroupDelivery,
		yandexapi.OrdersStatsCommissionTypeAGENCYCOMMISSION3PL:       marketplace.GroupDelivery,
		yandexapi.OrdersStatsCommissionTypeSORTING:                   marketplace.GroupDelivery,
		yandexapi.OrdersStatsCommissionTypeINTAKESORTING:             marketplace.GroupDelivery,
		yandexapi.OrdersStatsCommissionTypeRETURNPROCESSING:          marketplace.GroupDelivery,
		yandexapi.OrdersStatsCommissionTypeFULFILLMENT:               marketplace.GroupDelivery,
		yandexapi.OrdersStatsCommissionTypeFULFILLMENTWITHDRAW:       marketplace.GroupDelivery,
		yandexapi.OrdersStatsCommissionTypeRETURNEDORDERSSTORAGE:     marketplace.GroupStorage,
		yandexapi.OrdersStatsCommissionTypeLOYALTYPARTICIPATIONFEE:   marketplace.GroupLoyalty,
		yandexapi.OrdersStatsCommissionTypeAUCTIONPROMOTION:          marketplace.GroupAdvertising,
		yandexapi.OrdersStatsCommissionTypeINSTALLMENT:               marketplace.GroupOther,
		yandexapi.OrdersStatsCommissionTypeITEMBOOKING:               marketplace.GroupOther,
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
