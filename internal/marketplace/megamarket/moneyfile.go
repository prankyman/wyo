package megamarket

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
)

// The money in a file (Plan 16, section C): Мегамаркет's API gives no money (MMC G1); its cabinet gives a «Финансовый отчет» of each
// payment as an Excel file (MMC G2), which the owner downloads and loads into wyo as it is. The adapter reads only the file's
// bytes — through adapterkit.Sheet, the one Excel reader — and calls nobody.

// describeMoney adds the part of the money in a file to the description.
func describeMoney(d *marketplace.Description) {
	d.Capabilities = append(d.Capabilities, marketplace.MoneyFile)
}

// The refusal codes of a file (texts: marketplace.megamarket.refusal.<code>). A refusal names a column, a field or a row by its
// number, never a value of the file.
const (
	codeNotAReport     = "not_a_report"
	codeReportTooLarge = "report_too_large"
	codeNoColumn       = "report_no_column"
	codeNoField        = "report_no_field"
	codeBadAmount      = "report_bad_amount"
	codeBadDate        = "report_bad_date"
)

// The words of the report, as Мегамаркет's knowledge base and its picture write them (MMC G2).
const (
	fieldSeller        = "Продавец"
	fieldContract      = "Договор"
	fieldPaymentNumber = "Номер п/п"
	fieldPaymentDate   = "Дата п/п"
	fieldPaid          = "Перечислено"
	columnShipment     = "Отправление Маркетплейс / id задолженности"
	columnDescription  = "Описание (расшифровка)"
	columnSellerOrder  = "Заказ продавца"
	columnKind         = "Классификатор"
	columnCompany      = "Долг компании"
	columnSeller       = "Долг продавца"
	rowTotal           = "Итого"
)

// reportColumns are the six columns of the table, in the order a refusal names the first one missing.
var reportColumns = []string{columnShipment, columnDescription, columnSellerOrder, columnKind, columnCompany, columnSeller}

// reportFields are the fields of the header block the document needs; headerFields are every field the block holds.
var (
	reportFields = []string{fieldContract, fieldPaymentDate, fieldPaid}
	headerFields = []string{fieldSeller, fieldContract, fieldPaymentNumber, fieldPaymentDate, fieldPaid}
)

// titlePattern is the title «Финансовый отчет №001 от 2024-09-11» in normal form (normalWords): its number and its date.
var titlePattern = regexp.MustCompile(`^финансовый отчет\s*№\s*(\S+)\s+от\s+(\S+)$`)

// headerAtLeast is how many of the six names make a row the table's header: fewer is a row of the header block.
const headerAtLeast = 3

// kindGoods is «Товары продавцов» in normal form: the goods' money of a shipment, not a charge.
const kindGoods = "товары продавцов"

// kindGroups are the groups of Мегамаркет's kinds of rows («Классификатор», MMC G3), in normal form. Where the knowledge base's
// explanations are cut, a kind is read from its words alone (plan section C marks those as an inference). A claim's row names the
// id of a debt, not a shipment.
var kindGroups = map[string]marketplace.ChargeGroup{
	"комиссия за товарную категорию":                                marketplace.GroupCommission,
	"комиссия за обработку платежей":                                marketplace.GroupCommission,
	"комиссия за доставку до покупателя":                            marketplace.GroupDelivery,
	"комиссия за логистику":                                         marketplace.GroupDelivery,
	"комиссия за логистику возврата":                                marketplace.GroupDelivery,
	"комиссия за обработку возврата":                                marketplace.GroupDelivery,
	"комиссия за приезд курьера":                                    marketplace.GroupDelivery,
	"комиссия за сортировку отправлений":                            marketplace.GroupDelivery,
	"комиссия за отмену до подтверждения":                           marketplace.GroupFines,
	"комиссия за отмену после подтверждения":                        marketplace.GroupFines,
	"комиссия за перенос даты отгрузки, не повлекший отмену заказа": marketplace.GroupFines,
	"комиссия за перенос даты отгрузки, повлекший отмену заказа":    marketplace.GroupFines,
	"комиссия за отсутствие эдо":                                    marketplace.GroupFines,
	"вознаграждение оператора пл":                                   marketplace.GroupLoyalty,
	"вознаграждение за предоставление поощрения":                    marketplace.GroupLoyalty,
	"услуги хранения (фф)":                                          marketplace.GroupStorage,
	"услуги складской обработки (фф)":                               marketplace.GroupAcceptance,
	"претензия": marketplace.GroupDeductions,
	"претензии": marketplace.GroupDeductions,
	"претензия в пользу мерчанта": marketplace.GroupDeductions,
	"услуги рекламодателю (лкр)":  marketplace.GroupAdvertising,
}

// advertisingWords are the words of «технические услуги по продвижению карточки товара», which the picture shows inside a longer
// name (MMC G3): a kind that holds them is advertising.
const advertisingWords = "технические услуги по продвижению карточки товара"

// ReadMoneyFile implements marketplace.MoneyFileReader: one «Финансовый отчет» is one document of one payment. Its number is the
// contract with the report's number and date, so the same report loaded into any account replaces itself; its day is «Дата п/п»;
// its control total is «Перечислено», and its sum is Σ «Долг компании» − Σ «Долг продавца» (the picture adds up so, MMC G2). The
// goods' money of a shipment («Товары продавцов») is the money of its sale — its «Долг компании», of which the payout is worked out,
// with the shipment's other rows inside it — or, as its «Долг продавца», money taken back: a return (an inference, MMC J19). Every
// other row is a charge beyond the payouts; a claim names no shipment. The report names no product (MMC J19).
func (a *Adapter) ReadMoneyFile(file []byte) (marketplace.MoneyDocument, error) {
	r := reportReader{fields: map[string]string{}, columns: map[string]int{}, shipments: map[string]*shipmentMoney{}}

	if err := adapterkit.Sheet(file, r.row); err != nil {
		return marketplace.MoneyDocument{}, sheetRefusal(err)
	}

	return r.document()
}

// sheetRefusal turns the Excel reader's refusal into the adapter's; a refusal of the adapter's own comes back as it is.
func sheetRefusal(err error) error {
	var sheet *adapterkit.SheetError
	if !errors.As(err, &sheet) {
		return err
	}

	if sheet.Code == adapterkit.SheetTooLarge || sheet.Code == adapterkit.SheetTooManyRows {
		return &marketplace.Refusal{Code: codeReportTooLarge}
	}

	return &marketplace.Refusal{Code: codeNotAReport}
}

// reportReader reads the rows of a report one by one: the title and the header block, then the table from its header to «Итого».
type reportReader struct {
	number, date string
	fields       map[string]string
	columns      map[string]int
	best         []string
	ended        bool

	company, seller int64
	order           []string
	shipments       map[string]*shipmentMoney
	charges         []rowCharge
	unknown         []string
}

// shipmentMoney is what the report gives of one shipment: its goods' money paid and taken back, and its charges.
type shipmentMoney struct {
	words          string
	paid, back     int64
	isPaid, isBack bool
	charges        []rowCharge
}

// rowCharge is a row of a charge: its words, its group, its amount (what the seller owes less what Мегамаркет owes) and its
// shipment.
type rowCharge struct {
	words    string
	group    marketplace.ChargeGroup
	amount   int64
	shipment string
}

// row takes one row of the sheet.
func (r *reportReader) row(n int, cells []string) error {
	if r.ended {
		return nil
	}

	if len(r.columns) > 0 {
		return r.tableRow(n, cells)
	}

	words := normalCells(cells)

	if r.number == "" {
		for _, w := range words {
			if m := titlePattern.FindStringSubmatch(w); m != nil {
				r.number, r.date = m[1], m[2]

				return nil
			}
		}
	}

	names := namesIn(words)
	if len(names) > len(r.best) {
		r.best = names
	}

	if len(names) >= headerAtLeast {
		return r.header(words)
	}

	first, value := firstTwo(cells)
	for _, f := range headerFields {
		if normalWords(first) == normalWords(f) {
			r.fields[f] = value
		}
	}

	return nil
}

// header takes the table's header row, or refuses the file naming the first of the six columns it lacks.
func (r *reportReader) header(words []string) error {
	for _, c := range reportColumns {
		i := slices.Index(words, normalWords(c))
		if i < 0 {
			return &marketplace.Refusal{Code: codeNoColumn, Params: map[string]any{"column": c}}
		}

		r.columns[c] = i
	}

	return nil
}

// tableRow takes one row of the table: the goods' money of a shipment, or a charge.
func (r *reportReader) tableRow(n int, cells []string) error {
	cell := func(c string) string {
		if i := r.columns[c]; i < len(cells) {
			return strings.TrimSpace(cells[i])
		}

		return ""
	}

	shipment, kind := cell(columnShipment), cell(columnKind)
	if normalWords(firstOf(cells)) == normalWords(rowTotal) {
		r.ended = true

		return nil
	}

	if shipment == "" && kind == "" && cell(columnCompany) == "" && cell(columnSeller) == "" {
		return nil
	}

	company, errCompany := amountOf(cell(columnCompany))
	seller, errSeller := amountOf(cell(columnSeller))

	if errCompany != nil || errSeller != nil {
		return &marketplace.Refusal{Code: codeBadAmount, Params: map[string]any{"row": n}}
	}

	r.company += company
	r.seller += seller

	normal := normalWords(kind)
	if normal == kindGoods && shipment != "" {
		s := r.shipment(shipment)
		s.words = kind
		s.paid, s.back = s.paid+company, s.back+seller
		s.isPaid, s.isBack = s.isPaid || company != 0, s.isBack || seller != 0

		return nil
	}

	group, known := groupOf(normal)
	if !known {
		r.unknown = append(r.unknown, kind)
	}

	c := rowCharge{words: kind, group: group, amount: seller - company}
	if group != marketplace.GroupDeductions && group != marketplace.GroupAdvertising {
		c.shipment = shipment
	}

	if c.shipment == "" {
		r.charges = append(r.charges, c)

		return nil
	}

	s := r.shipment(c.shipment)
	s.charges = append(s.charges, c)

	return nil
}

// shipment gives the money of a shipment, kept in the order the report first names it.
func (r *reportReader) shipment(number string) *shipmentMoney {
	s, ok := r.shipments[number]
	if !ok {
		s = &shipmentMoney{}
		r.shipments[number] = s
		r.order = append(r.order, number)
	}

	return s
}

// document checks that the report was read whole and gives its document.
func (r *reportReader) document() (marketplace.MoneyDocument, error) {
	if r.number == "" {
		return marketplace.MoneyDocument{}, &marketplace.Refusal{Code: codeNotAReport}
	}

	if len(r.columns) == 0 {
		for _, c := range reportColumns {
			if !slices.Contains(r.best, normalWords(c)) {
				return marketplace.MoneyDocument{}, &marketplace.Refusal{Code: codeNoColumn, Params: map[string]any{"column": c}}
			}
		}
	}

	for _, f := range reportFields {
		if strings.TrimSpace(r.fields[f]) == "" {
			return marketplace.MoneyDocument{}, &marketplace.Refusal{Code: codeNoField, Params: map[string]any{"field": f}}
		}
	}

	issued, okIssued := dayOf(r.date)
	day, okDay := dayOf(r.fields[fieldPaymentDate])

	if !okIssued || !okDay {
		return marketplace.MoneyDocument{}, &marketplace.Refusal{Code: codeBadDate}
	}

	paid, err := amountOf(r.fields[fieldPaid])
	if err != nil {
		return marketplace.MoneyDocument{}, &marketplace.Refusal{Code: codeNoField, Params: map[string]any{"field": fieldPaid}}
	}

	contract := strings.TrimSpace(r.fields[fieldContract])
	sum := r.company - r.seller
	doc := marketplace.MoneyDocument{
		MoneyDocumentRef: marketplace.MoneyDocumentRef{Number: contract + " №" + r.number + " от " + issued, From: day, To: day, Control: &paid},
		Contract:         contract, Title: r.number, Issued: issued, Sum: &sum,
	}

	for _, number := range r.order {
		doc.Sales, doc.Charges = r.shipmentRows(doc.Sales, doc.Charges, number, day)
	}

	for _, c := range r.charges {
		doc.Charges = append(doc.Charges, moneyCharge(c, day))
	}

	if len(r.unknown) > 0 {
		slices.Sort(r.unknown)
		doc.Unknown = slices.Compact(r.unknown)
	}

	return doc, nil
}

// shipmentRows gives the money of one shipment: its sale with its charges inside the payout, its return, or — a shipment without
// goods' money paid — its charges beyond the payouts.
func (r *reportReader) shipmentRows(
	sales []marketplace.MoneySale, charges []marketplace.MoneyCharge, number, day string,
) ([]marketplace.MoneySale, []marketplace.MoneyCharge) {
	s := r.shipments[number]

	if s.isPaid {
		sale := marketplace.MoneySale{ByOrder: true, PayoutFrom: &s.paid, Words: s.words, Sale: marketplace.Sale{
			Kind: marketplace.SaleSold, Order: number, Currency: marketplace.Rouble,
		}}

		for _, c := range s.charges {
			sale.Charges = append(sale.Charges, marketplace.Amount{Kind: c.words, Kopecks: c.amount, Group: c.group})
		}

		sales = append(sales, sale)
	} else {
		for _, c := range s.charges {
			charges = append(charges, moneyCharge(c, day))
		}
	}

	if s.isBack {
		sales = append(sales, marketplace.MoneySale{ByOrder: true, Words: s.words, Sale: marketplace.Sale{
			Kind: marketplace.SaleReturned, Order: number, Currency: marketplace.Rouble, Payout: &s.back,
		}})
	}

	return sales, charges
}

// moneyCharge is a charge beyond the payouts, on the payment's day.
func moneyCharge(c rowCharge, day string) marketplace.MoneyCharge {
	return marketplace.MoneyCharge{Kind: c.words, Group: c.group, Kopecks: c.amount, Day: day, Order: c.shipment, Currency: marketplace.Rouble}
}

// groupOf is the group of a kind of row in normal form, and whether the adapter knows it; one it does not know counts as other.
// The knowledge base writes the commissions without their first word («за доставку до покупателя»), the picture with it.
func groupOf(normal string) (marketplace.ChargeGroup, bool) {
	if g, ok := kindGroups[normal]; ok {
		return g, true
	}

	if g, ok := kindGroups["комиссия "+normal]; ok && strings.HasPrefix(normal, "за ") {
		return g, true
	}

	if strings.Contains(normal, advertisingWords) {
		return marketplace.GroupAdvertising, true
	}

	return marketplace.GroupOther, false
}

// amountOf reads an amount of the report in kopecks: a number as Excel keeps it («5864.15») or a text as a person writes it
// («5 864,15», spaces between the thousands); empty is nothing. More than two decimal places, or no number, is an error.
func amountOf(text string) (int64, error) {
	text = strings.Map(func(r rune) rune {
		switch r {
		case ' ', ' ', ' ':
			return -1
		case ',':
			return '.'
		default:
			return r
		}
	}, text)

	if text == "" {
		return 0, nil
	}

	return adapterkit.Kopecks(text)
}

// dayOf reads a date of the report: YYYY-MM-DD as the Excel reader gives a date cell (a time after it is left out), or DD.MM.YYYY
// as a text.
func dayOf(text string) (string, bool) {
	text, _, _ = strings.Cut(strings.TrimSpace(text), " ")

	for _, layout := range []string{time.DateOnly, "02.01.2006"} {
		if t, err := time.Parse(layout, text); err == nil {
			return t.Format(time.DateOnly), true
		}
	}

	return "", false
}

// normalWords writes words in one form for comparing: lower case, «ё» as «е», single spaces.
func normalWords(s string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(strings.ToLower(s), "ё", "е")), " ")
}

// normalCells writes a row's cells in normal form.
func normalCells(cells []string) []string {
	out := make([]string, len(cells))
	for i, c := range cells {
		out[i] = normalWords(c)
	}

	return out
}

// namesIn lists the table's column names a row holds, in normal form.
func namesIn(words []string) []string {
	var out []string

	for _, c := range reportColumns {
		if slices.Contains(words, normalWords(c)) {
			out = append(out, normalWords(c))
		}
	}

	return out
}

// firstTwo gives a row's first cell that holds something and the next one that does.
func firstTwo(cells []string) (string, string) {
	var found []string

	for _, c := range cells {
		if strings.TrimSpace(c) != "" {
			found = append(found, strings.TrimSpace(c))
		}

		if len(found) == 2 {
			break
		}
	}

	found = append(found, "", "")

	return found[0], found[1]
}

// firstOf gives a row's first cell that holds something.
func firstOf(cells []string) string {
	first, _ := firstTwo(cells)

	return first
}
