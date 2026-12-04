package megamarket

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
)

// The words of a «Финансовый отчет» of Мегамаркет's cabinet, as its knowledge base and its picture write them (MMC G2): the title,
// the fields of the header block, the six columns of the table and the last row.
const (
	reportTitle         = "Финансовый отчет №"
	fieldSeller         = "Продавец"
	fieldContract       = "Договор"
	fieldPaymentNumber  = "Номер п/п"
	fieldPaymentDate    = "Дата п/п"
	fieldPaid           = "Перечислено"
	columnShipment      = "Отправление Маркетплейс / id задолженности"
	columnDescription   = "Описание (расшифровка)"
	columnSellerOrder   = "Заказ продавца"
	columnKind          = "Классификатор"
	columnCompany       = "Долг компании"
	columnSeller        = "Долг продавца"
	rowTotal            = "Итого"
	financialReportName = "Финансовый отчет"
)

// FinancialRow is one row of the table of a financial report: the shipment, or the id of a claim's debt; the description (a
// claim's words); the seller's own order number; the kind of operation («Классификатор»); and the two amounts in roubles with
// kopecks as written — Company what Мегамаркет owes the seller, Seller what the seller owes Мегамаркет — "" for none.
type FinancialRow struct {
	Shipment    string `json:"shipment"`
	Description string `json:"description"`
	SellerOrder string `json:"sellerOrder"`
	Kind        string `json:"kind"`
	Company     string `json:"company"`
	Seller      string `json:"seller"`
}

// FinancialReport is one «Финансовый отчет» of a payment in the layout of Мегамаркет's picture (MMC G2): its number and date,
// the seller, the contract, the payment's number and date (YYYY-MM-DD), the amount paid, and the rows of the table. Omit leaves out
// one field of the header block, one column of the table or the title («Финансовый отчет») by its words, so a test proves the
// reader names what is missing.
//
// It is the maker of every financial report a test loads: Мегамаркет's API gives no money (MMC G1), the cabinet gives this file, and
// no test file is made by hand.
type FinancialReport struct {
	Number        string         `json:"number"`
	Date          string         `json:"date"`
	Seller        string         `json:"seller"`
	Contract      string         `json:"contract"`
	PaymentNumber string         `json:"paymentNumber"`
	PaymentDate   string         `json:"paymentDate"`
	Paid          string         `json:"paid"`
	Rows          []FinancialRow `json:"rows"`
	Omit          string         `json:"omit"`
}

// reportFile is the control call /__control/financial-report: the file the maker writes for the report given, in base64 as JSON
// writes bytes. A browser test, which runs no Go, takes the file it loads from here; the call changes no state.
func reportFile(_ *state, r FinancialReport) (any, error) {
	return map[string][]byte{"file": r.File()}, nil
}

// plainNumber is an amount the maker writes as a number: digits with a point, as Excel keeps a number; anything else is written
// as the text given.
var plainNumber = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?$`)

// File writes the report as an .xlsx file: the title, the header block of five fields, «Итого» above the two amounts, the table's
// header and rows, and the row «Итого» with the sums of the two amounts.
func (r FinancialReport) File() []byte {
	title := []fakekit.Cell{fakekit.Text(reportTitle + r.Number + " от " + r.Date)}
	if r.Omit == financialReportName {
		title = []fakekit.Cell{}
	}

	rows := [][]fakekit.Cell{title, {}}

	for _, f := range []struct {
		name  string
		value fakekit.Cell
	}{
		{fieldSeller, fakekit.Text(r.Seller)},
		{fieldContract, fakekit.Text(r.Contract)},
		{fieldPaymentNumber, fakekit.Text(r.PaymentNumber)},
		{fieldPaymentDate, fakekit.Day(r.PaymentDate)},
		{fieldPaid, amountCell(r.Paid)},
	} {
		if f.name != r.Omit {
			rows = append(rows, []fakekit.Cell{fakekit.Text(f.name), f.value})
		}
	}

	columns := []string{columnShipment, columnDescription, columnSellerOrder, columnKind, columnCompany, columnSeller}
	kept := slices.DeleteFunc(slices.Clone(columns), func(c string) bool { return c == r.Omit })

	above := make([]fakekit.Cell, slices.Index(kept, columnCompany)+1)
	if len(above) > 0 {
		above[len(above)-1] = fakekit.Text(rowTotal)
	}

	header := make([]fakekit.Cell, 0, len(kept))
	for _, c := range kept {
		header = append(header, fakekit.Text(c))
	}

	rows = append(rows, []fakekit.Cell{}, above, header)

	var company, seller []string

	for _, row := range r.Rows {
		values := map[string]fakekit.Cell{
			columnShipment: fakekit.Text(row.Shipment), columnDescription: fakekit.Text(row.Description),
			columnSellerOrder: fakekit.Text(row.SellerOrder), columnKind: fakekit.Text(row.Kind), columnCompany: amountCell(row.Company),
			columnSeller: amountCell(row.Seller),
		}

		rows = append(rows, cellsOf(kept, values))
		company, seller = append(company, row.Company), append(seller, row.Seller)
	}

	totals := map[string]fakekit.Cell{columnShipment: fakekit.Text(rowTotal), columnCompany: amountCell(sum(company)), columnSeller: amountCell(sum(seller))}

	return fakekit.XLSX(financialReportName, append(rows, cellsOf(kept, totals)))
}

// cellsOf lays out a row's values in the columns kept.
func cellsOf(columns []string, values map[string]fakekit.Cell) []fakekit.Cell {
	out := make([]fakekit.Cell, 0, len(columns))
	for _, c := range columns {
		out = append(out, values[c])
	}

	return out
}

// amountCell writes an amount: a plain decimal as a number, "" as no cell, anything else as the text given.
func amountCell(text string) fakekit.Cell {
	switch {
	case text == "":
		return fakekit.Cell{}
	case plainNumber.MatchString(text):
		return fakekit.Number(text)
	default:
		return fakekit.Text(text)
	}
}

// sum adds amounts written as plain decimals of at most two places, exactly, and writes the sum the way Decimal does; an amount of
// another shape is left out, since the maker writes it only for a test of the reader's refusal.
func sum(list []string) string {
	var kopecks int64

	for _, text := range list {
		if !plainNumber.MatchString(text) {
			continue
		}

		whole, fraction, _ := strings.Cut(strings.TrimPrefix(text, "-"), ".")
		if len(fraction) > 2 {
			continue
		}

		units, err := strconv.ParseInt(whole+(fraction + "00")[:2], 10, 64)
		if err != nil {
			continue
		}

		if strings.HasPrefix(text, "-") {
			units = -units
		}

		kopecks += units
	}

	return fakekit.Decimal(kopecks)
}
