package megamarket

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
)

// The file of a report is an Excel workbook of one sheet, with the columns of «Состав отчета» of the description (MMC F3), one row
// for each advertisement and search phrase for the whole period asked. The file's sheet and the order of its columns are the fake's
// choice (MMC J15 says only that the file is Excel).

// adRow is what one search phrase of one advertisement did on one day, and what it cost: the numbers a test gives, money in kopecks.
type adRow struct {
	day          string
	campaignID   string
	campaignName string
	adID         string
	adKind       string
	productID    string
	productName  string
	categoryID   string
	categoryName string
	query        string
	status       string

	shows, clicks, toCart, salesCount int64
	salesSum                          int64

	// spend is «Расход», given by a report of a day before 1 August 2024; bonus, prepaid and offset are the three payments given
	// after it.
	spend, bonus, prepaid, offset int64
}

// The columns of the file, each by its title: what the title is and how a row fills it. paymentChange is the first day of the
// layout that has the three payments in place of «Расход».
const paymentChange = "2024-08-01"

// column is one column of the file: its title, and the cell a row (the sum of the phrase's days) gives under it.
type column struct {
	title string
	cell  func(row adRow) fakekit.Cell
}

func text(get func(adRow) string) func(adRow) fakekit.Cell {
	return func(row adRow) fakekit.Cell { return fakekit.Text(get(row)) }
}

// identifier is a cell of a number the marketplace gives a thing: a number when it is made of digits, else a text.
func identifier(get func(adRow) string) func(adRow) fakekit.Cell {
	return func(row adRow) fakekit.Cell {
		id := get(row)

		switch {
		case id == "":
			return fakekit.Cell{}
		case strings.Trim(id, "0123456789") == "":
			return fakekit.Number(id)
		default:
			return fakekit.Text(id)
		}
	}
}

func count(get func(adRow) int64) func(adRow) fakekit.Cell {
	return func(row adRow) fakekit.Cell { return fakekit.Number(strconv.FormatInt(get(row), 10)) }
}

func roubles(get func(adRow) int64) func(adRow) fakekit.Cell {
	return func(row adRow) fakekit.Cell { return fakekit.Number(rubles(get(row))) }
}

// rubles writes kopecks as a decimal number of roubles.
func rubles(kopecks int64) string { return fmt.Sprintf("%d.%02d", kopecks/100, kopecks%100) }

// ratio is a quotient of two numbers with two decimals, 0 when the divisor is 0: the numbers the description says the report holds
// and the wyo server never reads (CTR, ДРР, CR, CPM, CPC).
func ratio(numerator, divisor int64) string {
	if divisor == 0 {
		return "0.00"
	}

	return rubles(numerator * 100 / divisor)
}

// paid is what a row cost in the layout of its day.
func (r adRow) paid(old bool) int64 {
	if old {
		return r.spend
	}

	return r.bonus + r.prepaid + r.offset
}

// columns lists the columns of a report whose last day is to: the layout before 1 August 2024 has «Расход», the one from it has the
// three payments.
func columns(to string) []column {
	old := to < paymentChange

	spend := func(row adRow) int64 { return row.paid(old) }

	list := []column{
		{"Название кампании", text(func(r adRow) string { return r.campaignName })},
		{"Тип объявления", text(func(r adRow) string { return r.adKind })},
		{"Название товара", text(func(r adRow) string { return r.productName })},
		{"Название категории", text(func(r adRow) string { return r.categoryName })},
		{"Поисковый запрос", text(func(r adRow) string { return r.query })},
		{"Показы", count(func(r adRow) int64 { return r.shows })},
		{"Клики", count(func(r adRow) int64 { return r.clicks })},
		{"CTR, %", func(r adRow) fakekit.Cell { return fakekit.Number(ratio(r.clicks*100, r.shows)) }},
		{"Добавление в корзину", count(func(r adRow) int64 { return r.toCart })},
		{"Продажи", roubles(func(r adRow) int64 { return r.salesSum })},
		{"Продажи (шт)", count(func(r adRow) int64 { return r.salesCount })},
		{"ДРР", func(r adRow) fakekit.Cell { return fakekit.Number(ratio(spend(r)*100, r.salesSum)) }},
		{"CR, %", func(r adRow) fakekit.Cell { return fakekit.Number(ratio(r.salesCount*100, r.clicks)) }},
		{"CPM", func(r adRow) fakekit.Cell { return fakekit.Number(ratio(spend(r)*1000, r.shows*100)) }},
		{"CPC", func(r adRow) fakekit.Cell { return fakekit.Number(ratio(spend(r), r.clicks*100)) }},
		{"CR Корзина, %", func(r adRow) fakekit.Cell { return fakekit.Number(ratio(r.toCart*100, r.clicks)) }},
	}

	if old {
		list = append(list, column{"Расход", roubles(func(r adRow) int64 { return r.spend })})
	} else {
		list = append(list,
			column{"Оплата бонусами, ₽", roubles(func(r adRow) int64 { return r.bonus })},
			column{"Предоплата, ₽", roubles(func(r adRow) int64 { return r.prepaid })},
			column{"Оплата по взаимозачету, ₽", roubles(func(r adRow) int64 { return r.offset })},
		)
	}

	return append(list,
		column{"Текущий статус объявления", text(func(r adRow) string { return r.status })},
		column{"ID товара из объявления", identifier(func(r adRow) string { return r.productID })},
		column{"ID категории", identifier(func(r adRow) string { return r.categoryID })},
		column{"ID объявления", identifier(func(r adRow) string { return r.adID })},
		column{"ID кампании", identifier(func(r adRow) string { return r.campaignID })},
	)
}

// everyTitle lists the title of every column either layout has, so that a control call can name the ones a file leaves out.
func everyTitle() []string {
	var titles []string

	for _, to := range []string{"2024-07-31", paymentChange} {
		for _, c := range columns(to) {
			if !slices.Contains(titles, c.title) {
				titles = append(titles, c.title)
			}
		}
	}

	return append(titles, "Период от", "Период до")
}

// phrases sums the days of a report into one row for each advertisement and search phrase, in the order of the campaign, the
// advertisement and the phrase.
func phrases(rows []adRow) []adRow {
	type key struct{ campaign, ad, query string }

	sums := map[key]*adRow{}

	for _, row := range rows {
		k := key{row.campaignID, row.adID, row.query}

		sum, ok := sums[k]
		if !ok {
			first := row
			sums[k], sum = &first, &first

			continue
		}

		sum.shows += row.shows
		sum.clicks += row.clicks
		sum.toCart += row.toCart
		sum.salesCount += row.salesCount
		sum.salesSum += row.salesSum
		sum.spend += row.spend
		sum.bonus += row.bonus
		sum.prepaid += row.prepaid
		sum.offset += row.offset
	}

	out := make([]adRow, 0, len(sums))
	for _, sum := range sums {
		out = append(out, *sum)
	}

	slices.SortFunc(out, func(a, b adRow) int {
		return cmp.Or(cmp.Compare(a.campaignID, b.campaignID), cmp.Compare(a.adID, b.adID), cmp.Compare(a.query, b.query))
	})

	return out
}

// file writes the report's workbook: a header row of the columns the test did not leave out, then a row for each advertisement and
// phrase, each ending with the period of the report.
func (r *report) file() []byte {
	var kept []column

	for _, c := range columns(r.to) {
		if !r.omit[c.title] {
			kept = append(kept, c)
		}
	}

	header := make([]fakekit.Cell, 0, len(kept)+2)
	for _, c := range kept {
		header = append(header, fakekit.Text(c.title))
	}

	header = append(header, fakekit.Text("Период от"), fakekit.Text("Период до"))
	rows := [][]fakekit.Cell{header}

	for _, row := range phrases(r.rows) {
		cells := make([]fakekit.Cell, 0, len(header))
		for _, c := range kept {
			cells = append(cells, c.cell(row))
		}

		rows = append(rows, append(cells, fakekit.Day(r.from), fakekit.Day(r.to)))
	}

	return fakekit.XLSX("Отчет", rows)
}
