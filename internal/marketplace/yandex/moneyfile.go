package yandex

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"path"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
)

// The file of a report: a ZIP of JSON files, one for each sheet (the format JSON of the method, YSM B0.5). The adapter reads what it
// is given and no more than it can hold: a ZIP of at most maxSheets files, none larger than maxSheetBytes once unpacked and all
// together at most maxReportUnpacked, so that a file that is made to swell cannot fill the memory.
const (
	maxSheets         = 200
	maxSheetBytes     = 256 << 20
	maxReportUnpacked = 512 << 20
)

// documentOf turns the ZIP of a report into the document of the span ref names: the money of each sale and the charges of every
// row, read by the names of the columns of each sheet (moneysheets.go). A file that is not a ZIP, a sheet that is not a list of
// rows and an amount that is not exact kopecks are a refusal naming the sheet and never the value: an amount that cannot be read
// exactly is never guessed at, and a document that is wrong in one row is not taken for the days it covers.
func documentOf(file []byte, ref marketplace.MoneyDocumentRef) (marketplace.MoneyDocument, error) {
	b := &reportBuilder{ref: ref, at: map[string]int{}}

	err := eachSheet(file, func(sheet string, f *zip.File) error {
		group := sheetGroup(sheet)

		return eachRowOf(sheet, f, func(r row) error { return b.row(sheet, group, r) })
	})
	if err != nil {
		return marketplace.MoneyDocument{}, err
	}

	return marketplace.MoneyDocument{MoneyDocumentRef: ref, Sales: b.sales, Charges: b.charges}, nil
}

// eachSheet unpacks the ZIP of a report and calls fn for each of its sheets, by their names: the file's name without its extension,
// in lower case. The one place the file's size is held to its limits, whatever report it is.
func eachSheet(file []byte, fn func(sheet string, f *zip.File) error) error {
	archive, err := zip.NewReader(bytes.NewReader(file), int64(len(file)))
	if err != nil || len(archive.File) > maxSheets {
		return unreadable("")
	}

	files := slices.Clone(archive.File)
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })

	var unpacked uint64

	for _, f := range files {
		name := strings.ToLower(path.Base(f.Name))

		sheet, isSheet := strings.CutSuffix(name, ".json")
		if f.FileInfo().IsDir() || !isSheet || sheet == "" {
			continue
		}

		if unpacked += f.UncompressedSize64; f.UncompressedSize64 > maxSheetBytes || unpacked > maxReportUnpacked {
			return unreadable(sheet)
		}

		if err := fn(sheet, f); err != nil {
			return err
		}
	}

	return nil
}

// unreadable is the refusal of a report that cannot be read; the sheet is named when it is one sheet's fault.
func unreadable(sheet string) error {
	return ownRefusal(codeReportUnreadable, map[string]any{"sheet": adapterkit.Cut(sheet)})
}

// reportBuilder collects the sales and the charges of a document, sheet by sheet.
type reportBuilder struct {
	ref     marketplace.MoneyDocumentRef
	sales   []marketplace.MoneySale
	at      map[string]int
	charges []marketplace.MoneyCharge
}

// eachRowOf reads the rows of one sheet's file and calls fn for each; a sheet that cannot be read is the refusal that names it.
func eachRowOf(name string, f *zip.File, fn func(row) error) error {
	rc, err := f.Open()
	if err != nil {
		return unreadable(name)
	}

	defer func() { _ = rc.Close() }()

	err = eachRow(io.LimitReader(rc, maxSheetBytes+1), fn)
	if err != nil {
		var refusal *marketplace.Refusal
		if errors.As(err, &refusal) {
			return err
		}

		return unreadable(name)
	}

	return nil
}

// row turns one row of a sheet into its charge and, on a sheet of the sale's commission, into the money of its sale.
func (b *reportBuilder) row(sheet string, group marketplace.ChargeGroup, r row) error {
	amount, found, err := r.amount(columnsAmount)
	if err != nil {
		return unreadable(sheet)
	}

	bonus, _, err := r.amount(columnsBonus)
	if err != nil {
		return unreadable(sheet)
	}

	order, product := r.id(columnsOrder), r.text(columnsSku...)

	if found && amount != 0 {
		b.charges = append(b.charges, marketplace.MoneyCharge{
			Kind: sheet, Group: group, Kopecks: amount, Bonus: bonus, Day: r.day(b.ref.To), Order: order, Product: product, Article: product,
			Campaign: r.id(columnsCampaign), CampaignName: r.text(columnsCampaignName...), Currency: marketplace.Rouble,
		})
	}

	if saleSheets[sheet] && order != "" && product != "" {
		return b.sale(sheet, order, product, r)
	}

	return nil
}

// sale adds the money of the sale of an order and product, once however many rows of however many sheets name it: its units and
// its price are the first row's that gives them. The revenue is the price of one unit times the units, when both are given; the
// payout is not given, because the wyo server works it out from the charges of the order (PayoutWorkedOut); and the surcharges
// for the seller's faults, which are inside the row's amount, are shown beside the sale and subtracted from nothing.
func (b *reportBuilder) sale(sheet, order, product string, r row) error {
	number := order + "/" + product

	i, seen := b.at[number]
	if !seen {
		i = len(b.sales)
		b.at[number] = i
		b.sales = append(b.sales, marketplace.MoneySale{Sale: marketplace.Sale{
			Number: number, Kind: marketplace.SaleSold, Order: order, Product: product, Article: product,
			PayoutWorkedOut: true, Currency: marketplace.Rouble,
		}})
	}

	sale := &b.sales[i].Sale

	if units, ok := r.integer(columnsCount); ok && sale.Units == 0 {
		sale.Units = units
	}

	if price, found, err := r.amount(columnsPrice); err != nil {
		return unreadable(sheet)
	} else if found && sale.Revenue == nil && sale.Units > 0 && price <= math.MaxInt64/int64(sale.Units) {
		revenue := price * int64(sale.Units)
		sale.Revenue = &revenue
	}

	if violations, found, err := r.amount(columnsViolations); err != nil {
		return unreadable(sheet)
	} else if found && violations != 0 && len(sale.Shown) == 0 {
		sale.Shown = []marketplace.Amount{{Kind: kindViolations, Kopecks: violations}}
	}

	return nil
}

// row is one row of a sheet: its cells by the name of their column (columnName), each as it was written.
type row map[string]json.RawMessage

// eachRow reads the rows of a sheet's JSON file: an array of objects, or an object that holds such an array (the shape is not
// written in Яндекс Маркет's documents, YSM «Not documented» 7), and calls fn for each.
func eachRow(r io.Reader, fn func(row) error) error {
	dec := json.NewDecoder(r)

	first, err := dec.Token()
	if err != nil {
		return err
	}

	switch first {
	case json.Delim('['):
		for dec.More() {
			var cells map[string]json.RawMessage
			if err := dec.Decode(&cells); err != nil {
				return err
			}

			if err := fn(named(cells)); err != nil {
				return err
			}
		}

		_, err := dec.Token()

		return err
	case json.Delim('{'):
		var lists []json.RawMessage

		for dec.More() {
			if _, err := dec.Token(); err != nil {
				return err
			}

			var value json.RawMessage
			if err := dec.Decode(&value); err != nil {
				return err
			}

			if bytes.HasPrefix(bytes.TrimSpace(value), []byte("[")) {
				lists = append(lists, value)
			}
		}

		for _, list := range lists {
			if err := eachRow(bytes.NewReader(list), fn); err != nil {
				return err
			}
		}

		return nil
	default:
		return errors.New("a sheet is a list of rows")
	}
}

// named is a row with its columns' names made comparable.
func named(cells map[string]json.RawMessage) row {
	out := make(row, len(cells))
	for name, value := range cells {
		out[columnName(name)] = value
	}

	return out
}

// text is the first of the columns that holds something, as text: a text as it is written, a number as its own digits (never
// through a floating-point number), and nothing for an empty cell, a null and a cell that holds a list or an object.
func (r row) text(columns ...string) string {
	for _, column := range columns {
		raw, ok := r[column]
		if !ok {
			continue
		}

		if t := cellText(raw); t != "" {
			return t
		}
	}

	return ""
}

func cellText(raw json.RawMessage) string {
	s := bytes.TrimSpace(raw)

	switch {
	case len(s) == 0 || string(s) == "null" || s[0] == '{' || s[0] == '[':
		return ""
	case s[0] == '"':
		var t string
		if json.Unmarshal(s, &t) != nil {
			return ""
		}

		return strings.TrimSpace(t)
	default:
		return string(s)
	}
}

// id is a number of an order as text: an integer written with a zero decimal («1000000001.0») is the same number.
func (r row) id(columns []string) string {
	t := r.text(columns...)

	if whole, fraction, found := strings.Cut(t, "."); found && strings.Trim(fraction, "0") == "" {
		return whole
	}

	return t
}

// integer is a count: a whole number, written with a zero decimal or not.
func (r row) integer(columns []string) (int, bool) {
	t := r.text(columns...)

	if whole, fraction, found := strings.Cut(t, "."); found && strings.Trim(fraction, "0") == "" {
		t = whole
	}

	n, err := strconv.Atoi(t)

	return n, err == nil && n >= 0
}

// amount is the amount of the first of the columns that holds one, in whole kopecks (adapterkit.Kopecks: a JSON number or a text
// of one, digit by digit); found is false when none holds anything, and an error says a cell holds what is no amount.
func (r row) amount(columns []string) (kopecks int64, found bool, err error) {
	t := r.text(columns...)
	if t == "" {
		return 0, false, nil
	}

	kopecks, err = adapterkit.Kopecks(t)
	if err != nil {
		return 0, false, err
	}

	return kopecks, true, nil
}

// dayLayouts are the forms a day is written in, which the documents do not say (YSM «Not documented» 7): the first ten characters
// of an ISO date or date and time, or the Russian «ДД.ММ.ГГГГ».
var dayLayouts = []string{dayLayout, "02.01.2006"}

// day is the day of the row's service, as the report writes it (no zone is applied: it is the day Яндекс Маркет gives), or fallback
// when the row has none or it is none of the forms.
func (r row) day(fallback string) string {
	t := r.text(columnsDay...)

	for _, layout := range dayLayouts {
		if len(t) >= len(layout) {
			if at, err := time.Parse(layout, t[:len(layout)]); err == nil {
				return at.Format(dayLayout)
			}
		}
	}

	return fallback
}
