package yandex

import (
	"slices"
	"strings"

	"github.com/prankyman/wyo/internal/marketplace"
)

// The sheets of the services report, 41 of them, one for each kind of service (YSM B1; Яндекс Маркет's page of the method lists
// every sheet with its file name, its title and its columns). The adapter reads a sheet by its file name and its columns by their
// names, never by their places, because «структура и содержание отчетов могут меняться без предварительного уведомления: может
// появиться новая колонка или измениться название листа» (YSM B0.5): a sheet it does not know is a charge of the group «other».

// sheetGroups says which group of the wyo server each sheet's charges belong to, as the maintainer's plan has it (Plan 11, section
// D): the placement, the sale's reward and the payment are the commission; the delivery, the handling and the logistics of orders
// and goods are delivery; the storage of goods and of returns is storage; the acceptance of goods is acceptance; the programme of
// loyalty is loyalty; the boost and the campaigns of advertising are advertising (Plan 12, section D: twelve sheets, YSM B1);
// everything else — the subscriptions, the instalment, the booking, the marking, the utilisation — is other. A sheet named
// paid_storage_<anything> is storage, whatever date Яндекс Маркет gives its next edition.
var sheetGroups = map[string]marketplace.ChargeGroup{
	"placement":         marketplace.GroupCommission,
	"sale_commission":   marketplace.GroupCommission,
	"expropriation":     marketplace.GroupCommission,
	"payment_accepting": marketplace.GroupCommission,
	"payment_transfer":  marketplace.GroupCommission,
	"money_withdraw":    marketplace.GroupCommission,

	"delivery":                       marketplace.GroupDelivery,
	"crossregional_delivery":         marketplace.GroupDelivery,
	"express_delivery":               marketplace.GroupDelivery,
	"delivery_from_abroad":           marketplace.GroupDelivery,
	"agency_commission_3pl":          marketplace.GroupDelivery,
	"intake_logistics":               marketplace.GroupDelivery,
	"export_from_warehouse":          marketplace.GroupDelivery,
	"order_processing":               marketplace.GroupDelivery,
	"order_processing_on_warehouse":  marketplace.GroupDelivery,
	"warehouse_processing":           marketplace.GroupDelivery,
	"delivery_via_transit_warehouse": marketplace.GroupDelivery,

	"storage_of_returns": marketplace.GroupStorage,

	"goods_acceptance":     marketplace.GroupAcceptance,
	"reception_of_surplus": marketplace.GroupAcceptance,

	"loyalty_and_reviews": marketplace.GroupLoyalty,

	"boost":           marketplace.GroupAdvertising,
	"shelf":           marketplace.GroupAdvertising,
	"cpm-boost":       marketplace.GroupAdvertising,
	"product-banners": marketplace.GroupAdvertising,
	"banners":         marketplace.GroupAdvertising,
	"pushes":          marketplace.GroupAdvertising,
	"popups":          marketplace.GroupAdvertising,
	"mailing":         marketplace.GroupAdvertising,
	"web":             marketplace.GroupAdvertising,
	"tv":              marketplace.GroupAdvertising,
	"yandex-market":   marketplace.GroupAdvertising,
	"pads":            marketplace.GroupAdvertising,
}

// advertisingKinds are the sheets of advertising (Plan 12, section D), the kinds of charge of the money document that are
// advertising: the wyo server counts them under «Реклама», the rows read before this plan under «Прочее» too.
func advertisingKinds() []string {
	var kinds []string

	for sheet, group := range sheetGroups {
		if group == marketplace.GroupAdvertising {
			kinds = append(kinds, sheet)
		}
	}

	slices.Sort(kinds)

	return kinds
}

// sheetGroup is the group of a sheet's charges.
func sheetGroup(sheet string) marketplace.ChargeGroup {
	if group, ok := sheetGroups[sheet]; ok {
		return group
	}

	if strings.HasPrefix(sheet, "paid_storage_") {
		return marketplace.GroupStorage
	}

	return marketplace.GroupOther
}

// saleSheets are the sheets whose rows are the money of a sale: the commission of an order, which Яндекс Маркет books on the day
// the order passes to the status «Доставлен» (YSM B1, «Which date means what»). A row with an order and a product on any other
// sheet is a charge of that order and product and says nothing of the order's sale: a delivery is booked for an order that was
// returned too.
var saleSheets = map[string]bool{"placement": true, "sale_commission": true}

// The columns of a sheet, by name. A column has one name in the CSV file (ORDER_ID) and another in the JSON one (orderId); both
// are read, as one name without its capitals, underscores and hyphens (columnName). A few columns differ from sheet to sheet:
// the order is ORDER_ID, and ORDER_NUMBER on «Вознаграждение за продажу»; the product SHOP_SKU, and SKU there; the day of the
// service SERVICE_DATE_TIME, SERVICE_DATE, and DATE_TIME there; and the amount of a service TOTAL_AMOUNT on the sheets of the
// order's placement, SERVICE_PRICE on most, PAID_STORAGE on the storage ones and FULL_PRICE on «Вознаграждение за продажу», each
// «Стоимость услуги» (or «Стоимость платного хранения») in its sheet's table.
var (
	columnsOrder  = columnNames("ORDER_ID", "ORDER_NUMBER")
	columnsSku    = columnNames("SHOP_SKU", "SKU")
	columnsDay    = columnNames("SERVICE_DATE_TIME", "SERVICE_DATE", "DATE_TIME")
	columnsAmount = columnNames("TOTAL_AMOUNT", "SERVICE_PRICE", "PAID_STORAGE", "FULL_PRICE")
	columnsPrice  = columnNames("PRICE")
	columnsCount  = columnNames("COUNT")

	// columnsViolations is the amount the surcharges for the seller's faults add to the placement fee: the quality index («Отмены по
	// вине продавца, отгрузка или доставка не вовремя»). The two columns beside it, LATE_ORDER_EXECUTION_FEE_TARIFF and
	// CANCELLATION_ORDER_FEE_TARIFF, are tariffs, not amounts (their names say so), and are not summed.
	columnsViolations = columnNames("QUALITY_INDEX_AMOUNT")
	// The campaign of a sheet of advertising, its number and its name, and the part of the row's amount paid with Яндекс Маркет's
	// bonuses (YSM B1: CAMPAIGN_ID, CAMPAIGN_NAME, BONUS_PAID).
	columnsCampaign     = columnNames("CAMPAIGN_ID")
	columnsCampaignName = columnNames("CAMPAIGN_NAME")
	columnsBonus        = columnNames("BONUS_PAID")
)

// kindViolations is the kind of the amount shown beside a sale for the surcharges for the seller's faults: «Надбавки за нарушения».
// It is inside the row's amount and counted nowhere on its own.
const kindViolations = "violations"

// columnNames are the names a column is read by.
func columnNames(names ...string) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = columnName(n)
	}

	return out
}

// columnName is a column's name as the adapter compares it: in lower case, without underscores, hyphens and spaces, so that
// ORDER_ID and orderId are one name.
func columnName(name string) string {
	return strings.NewReplacer("_", "", "-", "", " ", "").Replace(strings.ToLower(name))
}
