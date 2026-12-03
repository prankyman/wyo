package performance

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strings"
	"time"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
)

// table is a CSV file of the cabinet as read: its first line as it was written (the refusals show it), and its lines split into
// cells, the empty lines left out.
type table struct {
	first string
	rows  [][]string
}

// maxDelimiterLines is how many lines the delimiter is counted over: a report may begin with a title line.
const maxDelimiterLines = 5

// readTable reads a CSV file of the cabinet. The description file does not say how the files are written (OPA gap 6), so the file is
// read as it comes: a byte order mark and empty lines are left out, and the delimiter is the one of «;», «,» and a tab that is the
// most frequent in its first lines («;» when they tie).
func readTable(body []byte) (table, error) {
	body = bytes.TrimPrefix(body, []byte("\xef\xbb\xbf"))

	var lines []string

	for line := range strings.SplitSeq(string(body), "\n") {
		if line = strings.TrimRight(line, "\r"); strings.TrimSpace(line) != "" {
			lines = append(lines, line)
		}
	}

	if len(lines) == 0 {
		return table{}, nil
	}

	head := strings.Join(lines[:min(len(lines), maxDelimiterLines)], "\n")
	comma := ';'

	for _, d := range []rune{',', '\t'} {
		if strings.Count(head, string(d)) > strings.Count(head, string(comma)) {
			comma = d
		}
	}

	reader := csv.NewReader(strings.NewReader(strings.Join(lines, "\n")))
	reader.Comma, reader.FieldsPerRecord, reader.LazyQuotes = comma, -1, true

	rows, err := reader.ReadAll()
	if err != nil {
		return table{}, fmt.Errorf("read the file: %w", err)
	}

	return table{first: strings.TrimSpace(lines[0]), rows: rows}, nil
}

// dayOf reads the day of a date the cabinet writes: «2026-11-17», «17.11.2026», or a moment with or without its zone (a moment is
// Moscow's day it falls on). The forms are not documented (OPA gap 6), so any other is not a day.
func dayOf(text string) (string, bool) {
	text = strings.TrimSpace(text)

	for _, layout := range []string{time.DateOnly, "02.01.2006", "2006-01-02 15:04:05", "2006-01-02T15:04:05"} {
		if t, err := time.ParseInLocation(layout, text, msk); err == nil {
			return t.Format(time.DateOnly), true
		}
	}

	if t, err := time.Parse(time.RFC3339, text); err == nil {
		return t.In(msk).Format(time.DateOnly), true
	}

	return "", false
}

// badHeader is the refusal of a file whose first line is not the shape the reading needs: it shows the line.
func badHeader(method string, t table) *marketplace.Refusal {
	return &marketplace.Refusal{Code: CodeHeader, Params: map[string]any{"method": method, "header": adapterkit.Cut(t.first)}}
}

// badCell is the refusal of a cell that is not what its column holds: the number of its line in the file (the header is line 1) and
// the cell as it was written.
func badCell(method string, line int, cell string) *marketplace.Refusal {
	return &marketplace.Refusal{
		Code: CodeReportUnreadable, Params: map[string]any{"method": method, "row": line, "text": adapterkit.Cut(strings.TrimSpace(cell))},
	}
}

// The columns of the file of the spend of campaigns, in the order the description file lists them (OPA 4.1): the campaign, the day,
// its name, the spend, the spend from the subscriber account, the spend by bonuses.
const (
	expenseColumns = 6
	colCampaign    = 0
	colDay         = 1
	colSpend       = 3
	colBonus       = 5
)

// parseExpense reads the file of the billed spend of campaigns, by the position of its columns: the file names none (OPA gap 6), so
// a header of fewer than the six columns stops the reading (more cells in the header are a name that holds the delimiter, such as
// «Расход, ₽»). A line must hold exactly the six cells; a day or an amount that is none is a refusal naming the line. Days outside
// the window are left out.
func parseExpense(body []byte, window marketplace.DaySpan) ([]marketplace.Spend, error) {
	t, err := readTable(body)
	if err != nil {
		return nil, badCell(pathExpense, 0, "")
	}

	if len(t.rows) == 0 {
		return nil, nil
	}

	if len(t.rows[0]) < expenseColumns {
		return nil, badHeader(pathExpense, t)
	}

	var spend []marketplace.Spend

	for i, row := range t.rows[1:] {
		line := i + 2

		if len(row) != expenseColumns {
			return nil, badCell(pathExpense, line, "")
		}

		day, ok := dayOf(row[colDay])
		if !ok {
			return nil, badCell(pathExpense, line, row[colDay])
		}

		kopecks, err := adapterkit.Kopecks(row[colSpend])
		if err != nil {
			return nil, badCell(pathExpense, line, row[colSpend])
		}

		bonus, err := adapterkit.Kopecks(row[colBonus])
		if err != nil {
			return nil, badCell(pathExpense, line, row[colBonus])
		}

		if day < window.From || day > window.To {
			continue
		}

		spend = append(spend, marketplace.Spend{
			Role: marketplace.SpendBilled, Campaign: strings.TrimSpace(row[colCampaign]), Day: day, Kopecks: kopecks,
			Bonus: max(0, min(bonus, kopecks)), Currency: currency,
		})
	}

	return spend, nil
}

// orderLine is the spend of one order's promoted product on a day, as a pay-per-order report gives it.
type orderLine struct {
	day, order, sku, article string
	kopecks                  int64
}

// The columns of a pay-per-order report that are read, by their names: the description file lists the columns of both reports in
// words (OPA 4.6) but not the file's own header, so a name is compared without its case and its spaces around, and the report's
// first lines are searched for the line that holds them all (a title line may come first).
var (
	namesDay     = []string{"дата"}
	namesOrder   = []string{"номер заказа"}
	namesSKU     = []string{"sku продвигаемого товара"}
	namesArticle = []string{"артикул"}
	namesSpend   = []string{"расход, ₽", "расход"}
)

// column finds the index of the first cell whose name is one of names, or -1.
func column(header []string, names []string) int {
	for i, cell := range header {
		cell = strings.ToLower(strings.TrimSpace(cell))

		for _, name := range names {
			if cell == name {
				return i
			}
		}
	}

	return -1
}

// parseOrders reads a pay-per-order report: the spend of every order's promoted product (OPA gap 16: the SKU «продвигаемого товара»,
// the one the owner advertised), the lines of one order and product on a day added up, days outside the window and lines with no
// spend left out, in the order the lines come.
func parseOrders(body []byte, method string, window marketplace.DaySpan) ([]orderLine, error) {
	t, err := readTable(body)
	if err != nil {
		return nil, badCell(method, 0, "")
	}

	if len(t.rows) == 0 {
		return nil, nil
	}

	var day, order, sku, article, spend, header int

	found := false

	for header = 0; header < min(len(t.rows), maxDelimiterLines); header++ {
		cells := t.rows[header]
		day, order, sku, article, spend = column(cells, namesDay), column(cells, namesOrder), column(cells, namesSKU), column(cells, namesArticle), column(cells, namesSpend)

		if found = day >= 0 && order >= 0 && sku >= 0 && spend >= 0; found {
			break
		}
	}

	if !found {
		return nil, badHeader(method, t)
	}

	var (
		lines []orderLine
		at    = map[[3]string]int{}
	)

	for i := header + 1; i < len(t.rows); i++ {
		row, line := t.rows[i], i+1

		if len(row) <= max(day, order, sku, article, spend) {
			return nil, badCell(method, line, "")
		}

		d, ok := dayOf(row[day])
		if !ok {
			return nil, badCell(method, line, row[day])
		}

		kopecks, err := adapterkit.Kopecks(row[spend])
		if err != nil {
			return nil, badCell(method, line, row[spend])
		}

		if d < window.From || d > window.To || kopecks == 0 {
			continue
		}

		l := orderLine{day: d, order: strings.TrimSpace(row[order]), sku: strings.TrimSpace(row[sku]), kopecks: kopecks}
		if article >= 0 {
			l.article = strings.TrimSpace(row[article])
		}

		key := [3]string{l.day, l.order, l.sku}
		if n, again := at[key]; again {
			lines[n].kopecks += kopecks

			continue
		}

		at[key] = len(lines)
		lines = append(lines, l)
	}

	return lines, nil
}
