package wildberries

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/wildberries/wbapi/finances"
)

// docSale is the one kind of row the file names: «Тип документа» (docTypeName), example «Продажа» (13-finances.yaml). The other
// values are not documented (WSM gap 3), so a row of any other kind is listed in its own words and counted nowhere.
const docSale = "Продажа"

// reportRow is a row of a report's details.
type reportRow = finances.SalesReportsDetailedRes

// column is one money column of a row: its code word as the file names it (the key of the words of the charge,
// marketplace.wildberries.charge.<kind>), the group of the wyo server it is counted in, and where the text of its amount is.
// added says Wildberries adds the amount to what it pays («Корректировка Вознаграждения», «Компенсация скидки»): given as
// written, with its sign, it is money to the seller, so it is kept below nothing (a charge is positive when Wildberries keeps it).
type column struct {
	kind  string
	group marketplace.ChargeGroup
	added bool
	text  func(r *reportRow) string
}

// beyondColumns are the amounts Wildberries keeps beyond the payout of a sale, or adds besides it, counted on whatever row they
// stand because their columns name them (WSM C.2).
var beyondColumns = []column{
	{kind: "deliveryService", group: marketplace.GroupDelivery, text: func(r *reportRow) string { return r.DeliveryService }},
	{kind: "rebillLogisticCost", group: marketplace.GroupDelivery, text: func(r *reportRow) string { return r.RebillLogisticCost }},
	{kind: "paidStorage", group: marketplace.GroupStorage, text: func(r *reportRow) string { return r.PaidStorage }},
	{kind: "paidAcceptance", group: marketplace.GroupAcceptance, text: func(r *reportRow) string { return r.PaidAcceptance }},
	{kind: "penalty", group: marketplace.GroupFines, text: func(r *reportRow) string { return r.Penalty }},
	{kind: "deduction", group: marketplace.GroupDeductions, text: func(r *reportRow) string { return r.Deduction }},
	{kind: "cashbackAmount", group: marketplace.GroupLoyalty, text: func(r *reportRow) string { return r.CashbackAmount }},
	{kind: "cashbackCommissionChange", group: marketplace.GroupLoyalty, text: func(r *reportRow) string { return r.CashbackCommissionChange }},
	{kind: "additionalPayment", group: marketplace.GroupCommission, added: true, text: func(r *reportRow) string { return r.AdditionalPayment }},
	{kind: "cashbackDiscount", group: marketplace.GroupLoyalty, added: true, text: func(r *reportRow) string { return r.CashbackDiscount }},
}

// insideColumns are the amounts Wildberries keeps inside the payout of a sale (already taken from forPay, shown in «Удержано
// маркетплейсом» and never subtracted again): its own commission, the VAT of it and the payment services (the list gives no sum of
// the last, WSM C.1, so it being inside the payout is an inference the control total checks).
var insideColumns = []column{
	{kind: "vw", group: marketplace.GroupCommission, text: func(r *reportRow) string { return r.Vw }},
	{kind: "vwNds", group: marketplace.GroupCommission, text: func(r *reportRow) string { return r.VwNds }},
	{kind: "acquiringFee", group: marketplace.GroupCommission, text: func(r *reportRow) string { return r.AcquiringFee }},
}

// retailColumn is «Wildberries реализовал Товар (Пр)», the sale's revenue, and payoutColumn «К перечислению продавцу за реализованный
// товар», its payout.
var (
	retailColumn = column{kind: "retailAmount", text: func(r *reportRow) string { return r.RetailAmount }}
	payoutColumn = column{kind: "forPay", text: func(r *reportRow) string { return r.ForPay }}
)

// shownColumn is the one amount only shown in a sale's details and counted nowhere: the commission before the services of the
// agent, which the commission above is not made of (WSM C.2).
var shownColumn = column{kind: "ppvzSalesCommission", text: func(r *reportRow) string { return r.PpvzSalesCommission }}

// amountOf reads the text of an amount of roubles as kopecks: 0 for a column that is empty or not written, an error for one that
// cannot be read exactly, because a charge the wyo server cannot read is a charge it would not count, and a report that hides it
// is worse than one that is not read.
func amountOf(c column, r *reportRow) (int64, error) {
	text := c.text(r)
	if strings.TrimSpace(text) == "" {
		return 0, nil
	}

	kopecks, err := adapterkit.Kopecks(text)
	if err != nil {
		return 0, fmt.Errorf("the column %s of the report: %w", c.kind, err)
	}

	return kopecks, nil
}

// reportRows is the document being made of the rows of a report.
type reportRows struct {
	ref     marketplace.MoneyDocumentRef
	sales   []marketplace.MoneySale
	charges []marketplace.MoneyCharge
}

func (rows *reportRows) document(doc marketplace.MoneyDocument) marketplace.MoneyDocument {
	doc.Sales, doc.Charges = rows.sales, rows.charges

	return doc
}

// product is what a row names of the product and the order: the order's srid, the card's number (nmId), the size, the barcode
// (sku) and the seller's article (vendorCode). A row with none of the card, the barcode and the article is a row without a product.
type product struct {
	order, card, size, barcode, article string
}

func productOf(r *reportRow) product {
	p := product{order: r.Srid, size: r.TechSize, barcode: r.Sku, article: r.VendorCode}
	if r.NmId != 0 {
		p.card = strconv.Itoa(r.NmId)
	}

	return p
}

func (p product) named() bool { return p.card != "" || p.barcode != "" || p.article != "" }

// dayOf is the day of a row: the day of the operation, else the day of the sale in Moscow time, else the last day of the report.
func (rows *reportRows) dayOf(r *reportRow) string {
	switch {
	case !r.RrDate.IsZero():
		return r.RrDate.Format(dayLayout)
	case !r.SaleDt.IsZero():
		return r.SaleDt.In(moscow).Format(dayLayout)
	}

	return rows.ref.To
}

// reportCurrency is the currency of a row's amounts: the rouble when the row names none or names RUB.
func reportCurrency(r *reportRow) string {
	if r.Currency == "" || r.Currency == "RUB" {
		return marketplace.Rouble
	}

	return r.Currency
}

// add reads one row: each of its charge columns, and the sale it makes when it makes one.
func (rows *reportRows) add(r reportRow) error {
	p, day, currency := productOf(&r), rows.dayOf(&r), reportCurrency(&r)

	for _, c := range beyondColumns {
		kopecks, err := amountOf(c, &r)
		if err != nil {
			return err
		}

		if kopecks == 0 {
			continue
		}

		if c.added {
			kopecks = -kopecks
		}

		rows.charges = append(rows.charges, marketplace.MoneyCharge{
			Kind: c.kind, Group: c.group, Kopecks: kopecks, Day: day, Order: p.order, Card: p.card, Size: p.size, Barcode: p.barcode,
			Article: p.article, Currency: currency,
		})
	}

	return rows.addSale(&r, p, currency)
}

// addSale adds the money of the row's sale. A row of «Продажа» that names a product is a sale: the report has no saleID, so it is
// matched by its order (srid) and product, and a record the quick reading never saw is kept under «srid/<srid>». A row of any other
// kind with units, and a row of «Продажа» with units and no product, is listed in the report's own words and counted nowhere, under a
// number made of the report and the row.
func (rows *reportRows) addSale(r *reportRow, p product, currency string) error {
	counted := strings.EqualFold(strings.TrimSpace(r.DocTypeName), docSale) && p.named()
	if !counted && r.Quantity <= 0 {
		return nil
	}

	revenue, err := givenAmount(r, retailColumn)
	if err != nil {
		return err
	}

	payout, err := givenAmount(r, payoutColumn)
	if err != nil {
		return err
	}

	sale := marketplace.MoneySale{Sale: marketplace.Sale{
		Number: "report/" + rows.ref.Number + "/" + strconv.Itoa(r.RrdId), Kind: marketplace.SaleSold, Order: p.order, Card: p.card, Size: p.size,
		Barcode: p.barcode, Article: p.article, Units: r.Quantity, At: r.SaleDt.UTC(), Revenue: revenue, Payout: payout, Currency: currency,
	}}

	if !counted {
		sale.Waiting, sale.RowKind = true, r.DocTypeName
	} else {
		if p.order != "" {
			sale.Number, sale.ByOrder = "srid/"+p.order, true
		}

		if sale.Charges, err = keptAmounts(r, insideColumns); err != nil {
			return err
		}

		if sale.Shown, err = keptAmounts(r, []column{shownColumn}); err != nil {
			return err
		}
	}

	rows.sales = append(rows.sales, sale)

	return nil
}

// givenAmount is an amount the row gives as kopecks, nil when it gives none or gives 0: Wildberries writes 0 for an amount it has not
// filled in, which is no price and no payout of nothing.
func givenAmount(r *reportRow, c column) (*int64, error) {
	kopecks, err := amountOf(c, r)
	if err != nil || kopecks == 0 {
		return nil, err
	}

	return &kopecks, nil
}

// keptAmounts lists the non-zero amounts of the columns of a row, each as the amount of the column's code word.
func keptAmounts(r *reportRow, columns []column) ([]marketplace.Amount, error) {
	var amounts []marketplace.Amount

	for _, c := range columns {
		kopecks, err := amountOf(c, r)
		if err != nil {
			return nil, err
		}

		if kopecks != 0 {
			amounts = append(amounts, marketplace.Amount{Kind: c.kind, Kopecks: kopecks, Group: c.group})
		}
	}

	return amounts, nil
}
