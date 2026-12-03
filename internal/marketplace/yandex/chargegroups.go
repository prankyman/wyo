package yandex

import (
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/yandex/yandexapi"
)

// commissionGroups says which group of the wyo server each kind of fee of getOrdersStats (the schema OrdersStatsCommissionType)
// belongs to, so that the screens split what Яндекс Маркет keeps. It is the same grouping as the sheets of the services report
// have (sheetGroups): the placement, the payment and the sale's reward are the commission; the delivery, the sorting and the
// warehouse's handling of an order are delivery; the storage of returns is storage; the programme of loyalty is loyalty; the
// boost paid for by sales is advertising (Plan 12, section D); the instalment and the booking are other. A kind the table lacks is
// other.
var commissionGroups = map[yandexapi.OrdersStatsCommissionType]marketplace.ChargeGroup{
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

// commissionGroup is the group of a kind of fee of getOrdersStats; other for a kind the table does not know.
func commissionGroup(kind string) marketplace.ChargeGroup {
	if group, ok := commissionGroups[yandexapi.OrdersStatsCommissionType(kind)]; ok {
		return group
	}

	return marketplace.GroupOther
}
