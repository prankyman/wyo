package ozon

import (
	"strconv"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
)

// The accruals of a day as the money of a document (Plan 11, section C of
// .agents/plans/wyo-money-the-marketplaces-financial-reports-final-numbers-delivery-storage-fines-and-every-other-charge.md; OSM A2 of
// .agents/research/ozon-sales-and-money-check-2026-12-02.md). Ozon says of every amount only «Значение может быть отрицательным»:
// its signs are not documented (OSM gap 3), so the amounts are taken as given and no sign is assumed. A commission and a service
// that Ozon accrues to the seller as a deduction are written with a minus, and a charge the marketplace keeps is a positive number
// of kopecks, so the amount of a charge is the accrued amount with its sign turned over. The generated client types every amount
// as text but reads nothing of what a number is, so this file decodes the answer's own text, as the lists of postings are.

// The accrued_category values (OSM A2).
const (
	accrualPosting   = "POSTING"
	accrualItem      = "ITEM"
	accrualNonItem   = "NON_ITEM"
	accrualContainer = "CONTAINER_FEES"
)

// The kinds of the amounts that are not an accrual type of Ozon's: the commission of a product, a type the accrual does not
// name, and the row of a return (a negative sale), each with its words in messages/ru.json as marketplace.ozon.charge.<kind>.
const (
	kindCommission  = "commission"
	kindUnspecified = "unspecified"
	rowKindReturn   = "return"
)

// moneyText is an amount of an accrual as Ozon wrote it, with its currency.
type moneyText struct {
	Amount   *amount `json:"amount"`
	Currency string  `json:"currency"`
}

// given is the amount in kopecks, false when Ozon did not give it or wrote something that is not an amount.
func (m *moneyText) given() (int64, bool) {
	if m == nil {
		return 0, false
	}

	kopecks := m.Amount.kopecks()
	if kopecks == nil {
		return 0, false
	}

	return *kopecks, true
}

// currency is the currency of the amount: the one Ozon names, else the rouble of the cabinet (see financeProduct.currency).
func (m *moneyText) currency() string {
	if m == nil {
		return marketplace.Rouble
	}

	return firstOf(m.Currency, marketplace.Rouble)
}

type rawService struct {
	TypeID  *int32     `json:"type_id"`
	Accrued *moneyText `json:"accrued"`
}

// kind is the number of the service's type as text: the kind of the charge, its words being the type's own name.
func (s rawService) kind() string {
	if s.TypeID == nil {
		return kindUnspecified
	}

	return strconv.FormatInt(int64(*s.TypeID), 10)
}

type rawAccrualProduct struct {
	SKU        int64 `json:"sku"`
	Quantity   int64 `json:"quantity"`
	Commission *struct {
		SaleAmount *moneyText `json:"sale_amount"`
		Commission *moneyText `json:"commission"`
	} `json:"commission"`
	Delivery *struct {
		Services []rawService `json:"services"`
	} `json:"delivery"`
}

type rawAccrual struct {
	AccrualID       int64      `json:"accrual_id"`
	Date            string     `json:"date"`
	UnitNumber      string     `json:"unit_number"`
	AccruedCategory string     `json:"accrued_category"`
	TotalAmount     *moneyText `json:"total_amount"`
	Posting         *struct {
		Products []rawAccrualProduct `json:"products"`
	} `json:"posting"`
	ItemFees *struct {
		Fees []struct {
			SKU  int64        `json:"sku"`
			Fees []rawService `json:"fees"`
		} `json:"fees"`
	} `json:"item_fees"`
	NonItemFee    *rawService `json:"non_item_fee"`
	ContainerFees *struct {
		Fees []rawService `json:"fees"`
	} `json:"container_fees"`
}

// rawAccruals is a page of the accruals of a day.
type rawAccruals struct {
	LastID   string       `json:"last_id"`
	Accruals []rawAccrual `json:"accruals"`
}

// accrualDay is the day of an accrual and, when its date says a moment, the moment. Ozon writes `date` without saying how
// (OSM gap 20, the time zone is not documented either): a moment with its zone is read in UTC; a day alone is the day, and the
// sale's moment is midday UTC of it, which is the same day in Moscow, and dayOnly says the moment is only that stand-in, so that the
// record keeps its day in every time zone the owner chooses (Sale.DayOnly, Plan 12 section J). A date that is neither is the day of
// the document, with no moment, and is not day-only either: it has no moment to keep.
func accrualDay(date, documentDay string) (day string, at time.Time, dayOnly bool) {
	if moment, err := time.Parse(time.RFC3339, date); err == nil {
		return moment.UTC().Format(dayLayout), moment.UTC(), false
	}

	if moment, err := time.Parse(dayLayout, date); err == nil {
		return date, moment.Add(12 * time.Hour), true
	}

	return documentDay, time.Time{}, false
}

// moneyBuilder collects the rows of a document from its accruals.
type moneyBuilder struct {
	document string
	sales    []marketplace.MoneySale
	charges  []marketplace.MoneyCharge
}

// add turns one accrual into rows. A POSTING accrual's products are sales (or, when Ozon gives no sale, charges), an ITEM fee is a
// charge of its product, the others are charges without a product. An accrual of a category the file does not describe
// (UNSPECIFIED, «не определён», or one that comes later) is kept whole as one charge without a product: its total is Ozon's own
// sum of it, and dropping it would drop money.
func (b *moneyBuilder) add(a rawAccrual) {
	day, at, dayOnly := accrualDay(a.Date, b.document)

	switch a.AccruedCategory {
	case accrualPosting:
		if a.Posting != nil {
			for _, p := range a.Posting.Products {
				b.product(a, p, day, at, dayOnly)
			}
		}
	case accrualItem:
		if a.ItemFees != nil {
			for _, item := range a.ItemFees.Fees {
				for _, fee := range item.Fees {
					b.fee(fee, day, marketplace.MoneyCharge{Card: skuText(item.SKU)})
				}
			}
		}
	case accrualNonItem:
		if a.NonItemFee != nil {
			b.fee(*a.NonItemFee, day, marketplace.MoneyCharge{})
		}
	case accrualContainer:
		if a.ContainerFees != nil {
			for _, fee := range a.ContainerFees.Fees {
				b.fee(fee, day, marketplace.MoneyCharge{})
			}
		}
	default:
		b.fee(rawService{Accrued: a.TotalAmount}, day, marketplace.MoneyCharge{})
	}
}

// skuText is the SKU as the product's card number; a product without a SKU has none.
func skuText(sku int64) string {
	if sku == 0 {
		return ""
	}

	return number(sku)
}

// fee adds a charge for a service: the accrued amount with its sign turned over, nothing when the amount is not given or is zero.
// The charge holds what its product and order are (base).
func (b *moneyBuilder) fee(s rawService, day string, base marketplace.MoneyCharge) {
	accrued, ok := s.Accrued.given()
	if !ok || accrued == 0 {
		return
	}

	base.Kind, base.Group, base.Kopecks, base.Day, base.Currency = s.kind(), marketplace.GroupOther, -accrued, day, s.Accrued.currency()
	b.charges = append(b.charges, base)
}

// product adds the rows of one product of a posting's accrual.
func (b *moneyBuilder) product(a rawAccrual, p rawAccrualProduct, day string, at time.Time, dayOnly bool) {
	if p.SKU == 0 {
		return // it cannot be keyed to any product or sale; the balance shows what is missing
	}

	var sale, commission *moneyText

	if p.Commission != nil {
		sale, commission = p.Commission.SaleAmount, p.Commission.Commission
	}

	var services []rawService
	if p.Delivery != nil {
		services = p.Delivery.Services
	}

	revenue, hasSale := sale.given()

	switch {
	case hasSale && revenue > 0:
		b.sold(a, p, sale, commission, services, at, dayOnly)
	case hasSale && revenue < 0:
		// Ozon does not say what a negative sale is (a return's money?): the row is listed in its own words and counted nowhere,
		// as a return of Plan 10 takes its own units back.
		b.sales = append(b.sales, marketplace.MoneySale{
			Sale: marketplace.Sale{
				Number: "accrual/" + number(a.AccrualID) + "/" + number(p.SKU), Kind: marketplace.SaleSold, Order: a.UnitNumber, Card: number(p.SKU),
				Units: max(0, int(p.Quantity)), At: at, DayOnly: dayOnly, Revenue: &revenue, Currency: sale.currency(), Waiting: true,
			},
			RowKind: rowKindReturn,
		})
	default:
		// Ozon gives no sale for the product on this day (its services are accrued on another day): the parts are charges of the
		// posting's product, beyond any payout.
		base := marketplace.MoneyCharge{Order: a.UnitNumber, Card: number(p.SKU)}

		if value, ok := commission.given(); ok && value != 0 {
			b.charges = append(b.charges, withAmount(base, kindCommission, marketplace.GroupCommission, -value, day, commission.currency()))
		}

		for _, s := range services {
			if value, ok := s.Accrued.given(); ok && value != 0 {
				b.charges = append(b.charges, withAmount(base, s.kind(), marketplace.GroupDelivery, -value, day, s.Accrued.currency()))
			}
		}
	}
}

func withAmount(base marketplace.MoneyCharge, kind string, group marketplace.ChargeGroup, kopecks int64, day, currency string) marketplace.MoneyCharge {
	base.Kind, base.Group, base.Kopecks, base.Day, base.Currency = kind, group, kopecks, day, currency

	return base
}

// sold adds the money of a sale: revenue is the sale amount, the payout the signed sum of the sale amount, the commission and every
// delivery service as given, and the commission and the services are what is kept inside the payout. A part that is not given, is
// not an amount, or is in another currency than the sale's is left out, and then the payout is not told: it is empty, never worked
// out from the rest.
func (b *moneyBuilder) sold(a rawAccrual, p rawAccrualProduct, sale, commission *moneyText, services []rawService, at time.Time, dayOnly bool) {
	revenue, _ := sale.given()
	currency := sale.currency()
	payout, payoutKnown := revenue, true

	var charges []marketplace.Amount

	keep := func(amountText *moneyText, kind string, group marketplace.ChargeGroup) {
		value, ok := amountText.given()
		if !ok || amountText.currency() != currency {
			payoutKnown = false

			return
		}

		payout += value

		if value != 0 {
			charges = append(charges, marketplace.Amount{Kind: kind, Kopecks: -value, Group: group})
		}
	}

	keep(commission, kindCommission, marketplace.GroupCommission)

	for _, s := range services {
		keep(s.Accrued, s.kind(), marketplace.GroupDelivery)
	}

	row := marketplace.Sale{
		Number: a.UnitNumber + "/" + number(p.SKU), Kind: marketplace.SaleSold, Order: a.UnitNumber, Card: number(p.SKU), Units: max(0, int(p.Quantity)),
		At: at, DayOnly: dayOnly, Revenue: &revenue, Charges: charges, Currency: currency,
	}

	if payoutKnown {
		row.Payout = &payout
	}

	b.sales = append(b.sales, marketplace.MoneySale{Sale: row})
}
