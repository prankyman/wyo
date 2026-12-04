package adapterkit

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"
)

// SheetCode says why Sheet refused a file.
type SheetCode string

// The reasons Sheet refuses a file.
const (
	// SheetNotXLSX is a file that is not a workbook: it is not a ZIP, or it holds no workbook, or no first sheet.
	SheetNotXLSX SheetCode = "not_xlsx"

	// SheetTooLarge is a file that goes over one of the limits of size below.
	SheetTooLarge SheetCode = "too_large"

	// SheetTooManyRows is a first sheet with more rows than SheetMaxRows.
	SheetTooManyRows SheetCode = "too_many_rows"

	// SheetUnreadable is a file whose parts hold broken XML, a shared string that is not in the list, or a cell the reader cannot
	// read.
	SheetUnreadable SheetCode = "unreadable"
)

// The limits of Sheet, so that a file that is made to swell cannot fill the memory: the file's own size, all its parts together
// once unpacked, the list of shared strings once unpacked, the rows of the sheet, and the entries of the ZIP (a workbook holds a
// dozen). The limits of the size and of the rows are the ones the Яндекс Маркет report reader keeps.
const (
	SheetMaxFileBytes          = 30 << 20
	SheetMaxUnpackedBytes      = 512 << 20
	SheetMaxSharedStringsBytes = 64 << 20
	SheetMaxRows               = 200_000
	SheetMaxEntries            = 10_000

	// maxPartBytes is the most a small part (the workbook, its relationships and its styles) may unpack to.
	maxPartBytes = 16 << 20

	// maxColumns is the number of columns of a sheet (A to XFD); a cell beyond it is no cell.
	maxColumns = 16384
)

// SheetError is the refusal of Sheet. It names the code and, when a single row is at fault, the row's number: never a value of a
// cell, because the contents of a file must not reach a log.
type SheetError struct {
	Code SheetCode

	// Row is the number of the row at fault, as the file numbers it; 0 when the fault is not one row's.
	Row int
}

// Error says what was refused and in which row, and never what a cell held.
func (e *SheetError) Error() string {
	if e.Row > 0 {
		return fmt.Sprintf("the spreadsheet is refused (%s) in row %d", e.Code, e.Row)
	}

	return fmt.Sprintf("the spreadsheet is refused (%s)", e.Code)
}

// errUnpacked is what the reading of a part gives when the part unpacks to more than it may.
var errUnpacked = errors.New("a part unpacks to more than it may")

// errStopped is what the reading of the sheet gives when the function given to Sheet returned an error.
var errStopped = errors.New("the reading was stopped by the caller")

// Sheet is the one Excel reader of the wyo server. It calls each for every row of the first sheet of an .xlsx file, in the
// file's order: n is the row's number as the file numbers it (1 for the first row), cells the row's values as text by column (A
// is cells[0]); a cell the row does not hold is "", a row ends at its last cell that holds something, and a row with no cells is
// given with an empty list. The list belongs to the caller. An error that each returns stops the reading and is returned as it is.
// A file that is refused is a *SheetError.
//
// An .xlsx is a ZIP of XML files, read with Go's standard library, the sheet as a stream. The first sheet is the first one of
// the workbook, found through the workbook's relationships (not taken to be sheet1.xml). A cell is read as it is written:
// shared and inline strings (rich text joined, spaces kept as written), a formula's text, a boolean as 0 or 1 and an error's text.
// A number is written as it is written in the file, with one correction. Excel keeps only 15 significant digits («Excel stores
// numbers using double-precision» and «it can only do so within 15 digits of precision», Microsoft Learn, «Floating-point
// arithmetic may give inaccurate result in Excel»,
// https://learn.microsoft.com/en-us/troubleshoot/microsoft-365-apps/excel/floating-point-arithmetic-inaccurate-result, read
// 2026-12-04), and writes some numbers in their 17-digit binary form («5864.1499999999996»). So a number is rounded to 15
// significant digits in its decimal text, half away from zero, without a floating-point step, and its trailing zeros after the
// point are dropped («5864.15»); an exponent («1.5E-3») is written out in full («0.0015»). The text is then read by Kopecks
// as it is.
//
// A number cell whose style is a date format (one of Excel's built-in date and time formats, or a custom format with a day,
// month, year, hour, minute or second letter outside quotes, escapes and brackets) is turned into the day it means by the
// workbook's date system: «2023-03-15», and «2023-03-15 12:00:00» when it has a fraction of a day, rounded to the second. In the
// 1900 system, Excel counts a 29th of February 1900 that never was (serial 60): it is written as the 28th, as serial 59 is, so that
// every day written is a real one; serial 0 with a fraction is a time of day alone («18:00:00»), and a serial that is zero,
// negative or past the year 9999 stays the number it is.
func Sheet(file []byte, each func(n int, cells []string) error) error {
	b, err := openBook(file)
	if err != nil {
		return err
	}

	wb, err := b.workbook()
	if err != nil {
		return err
	}

	sheet := &sheetReader{each: each, wb: wb}

	f, ok := b.parts[wb.sheetPart]
	if !ok {
		return &SheetError{Code: SheetNotXLSX}
	}

	err = b.with(f, SheetMaxUnpackedBytes, sheet.run)
	if sheet.stop != nil {
		return sheet.stop
	}

	return refused(err, sheet.row)
}

// refused turns the error of a part's reading into the refusal it is; the row is the one being read, or 0.
func refused(err error, row int) error {
	var already *SheetError

	switch {
	case err == nil:
		return nil
	case errors.As(err, &already):
		return already
	case errors.Is(err, errUnpacked):
		return &SheetError{Code: SheetTooLarge}
	default:
		return &SheetError{Code: SheetUnreadable, Row: row}
	}
}

// book is the opened ZIP of a workbook: its parts by name, and how many bytes the reading may still unpack.
type book struct {
	parts map[string]*zip.File
	left  int64
}

// openBook opens the ZIP and holds it to the limits of its size before anything is unpacked.
func openBook(file []byte) (*book, error) {
	if len(file) > SheetMaxFileBytes {
		return nil, &SheetError{Code: SheetTooLarge}
	}

	archive, err := zip.NewReader(bytes.NewReader(file), int64(len(file)))
	if err != nil {
		return nil, &SheetError{Code: SheetNotXLSX}
	}

	if len(archive.File) > SheetMaxEntries {
		return nil, &SheetError{Code: SheetTooLarge}
	}

	b := &book{parts: make(map[string]*zip.File, len(archive.File)), left: SheetMaxUnpackedBytes}

	var unpacked uint64

	for _, f := range archive.File {
		// Each size is under the limit before it is added, so that the sum cannot wrap round.
		if f.UncompressedSize64 > SheetMaxUnpackedBytes {
			return nil, &SheetError{Code: SheetTooLarge}
		}

		if unpacked += f.UncompressedSize64; unpacked > SheetMaxUnpackedBytes {
			return nil, &SheetError{Code: SheetTooLarge}
		}

		if name := strings.TrimPrefix(f.Name, "/"); b.parts[name] == nil {
			b.parts[name] = f
		}
	}

	return b, nil
}

// limited reads a part and fails with errUnpacked when it gives more than the part may or than the whole reading may still
// unpack, whatever the part's header said.
type limited struct {
	r    io.Reader
	part int64
	all  *int64
}

// Read reads at most one byte past what is left, so that a part exactly at its limit is told from one over it.
func (l *limited) Read(p []byte) (int, error) {
	room := min(l.part, *l.all)
	if room < 0 {
		return 0, errUnpacked
	}

	if int64(len(p)) > room+1 {
		p = p[:room+1]
	}

	n, err := l.r.Read(p)
	l.part -= int64(n)
	*l.all -= int64(n)

	if l.part < 0 || *l.all < 0 {
		return n, errUnpacked
	}

	return n, err
}

// with opens one part and gives fn its bytes, at most limit of them.
func (b *book) with(f *zip.File, limit int64, fn func(r io.Reader) error) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}

	defer func() { _ = rc.Close() }()

	return fn(&limited{r: rc, part: limit, all: &b.left})
}

// decode reads a small part whole into v; a part that is not there leaves v as it is, and says so.
func (b *book) decode(name string, v any) (found bool, err error) {
	f, ok := b.parts[name]
	if !ok {
		return false, nil
	}

	err = b.with(f, maxPartBytes, func(r io.Reader) error { return xml.NewDecoder(r).Decode(v) })

	return true, refused(err, 0)
}

type xmlWorkbook struct {
	Properties struct {
		Date1904 string `xml:"date1904,attr"`
	} `xml:"workbookPr"`
	Sheets []struct {
		ID string `xml:"id,attr"`
	} `xml:"sheets>sheet"`
}

type xmlRelationships struct {
	List []struct {
		ID     string `xml:"Id,attr"`
		Type   string `xml:"Type,attr"`
		Target string `xml:"Target,attr"`
		Mode   string `xml:"TargetMode,attr"`
	} `xml:"Relationship"`
}

// workbook is what the sheet's reading needs to know of the workbook.
type workbook struct {
	sheetPart string
	date1904  bool
	shared    []string
	dates     []bool
}

// workbook reads the workbook's own parts: where the first sheet is, the date system, the shared strings and which styles are
// dates.
func (b *book) workbook() (*workbook, error) {
	var parsed xmlWorkbook

	if found, err := b.decode("xl/workbook.xml", &parsed); err != nil || !found || len(parsed.Sheets) == 0 {
		return nil, notAWorkbook(err)
	}

	var rels xmlRelationships

	if found, err := b.decode("xl/_rels/workbook.xml.rels", &rels); err != nil || !found {
		return nil, notAWorkbook(err)
	}

	wb := &workbook{date1904: isTrue(parsed.Properties.Date1904)}
	sharedPart, stylesPart := "xl/sharedStrings.xml", "xl/styles.xml"

	for _, rel := range rels.List {
		if rel.Mode == "External" {
			continue
		}

		switch target := partName(rel.Target); {
		case rel.ID == parsed.Sheets[0].ID:
			wb.sheetPart = target
		case strings.HasSuffix(rel.Type, "/sharedStrings"):
			sharedPart = target
		case strings.HasSuffix(rel.Type, "/styles"):
			stylesPart = target
		}
	}

	if wb.sheetPart == "" {
		return nil, &SheetError{Code: SheetNotXLSX}
	}

	var err error
	if wb.shared, err = b.sharedStrings(sharedPart); err != nil {
		return nil, err
	}

	if wb.dates, err = b.dateStyles(stylesPart); err != nil {
		return nil, err
	}

	return wb, nil
}

// notAWorkbook is the refusal of a workbook part that is missing or empty, or the reason it could not be read.
func notAWorkbook(err error) error {
	if err != nil {
		return err
	}

	return &SheetError{Code: SheetNotXLSX}
}

// partName is the name in the ZIP of a part a relationship targets: absolute from the root of the ZIP, or relative to xl/.
func partName(target string) string {
	if root, ok := strings.CutPrefix(target, "/"); ok {
		return path.Clean(root)
	}

	return path.Join("xl", target)
}

func isTrue(attribute string) bool {
	return attribute == "1" || strings.EqualFold(attribute, "true")
}

// xmlText is a string of a workbook: a text of its own, or runs of rich text, each with its own text; the phonetic guides beside
// them are not part of it.
type xmlText struct {
	Text []string `xml:"t"`
	Runs []struct {
		Text []string `xml:"t"`
	} `xml:"r"`
}

// text joins the text as written.
func (x xmlText) text() string {
	var b strings.Builder

	for _, t := range x.Text {
		b.WriteString(t)
	}

	for _, run := range x.Runs {
		for _, t := range run.Text {
			b.WriteString(t)
		}
	}

	return b.String()
}

// sharedStrings reads the list of shared strings, at most SheetMaxSharedStringsBytes once unpacked; a workbook may have none.
func (b *book) sharedStrings(name string) ([]string, error) {
	f, ok := b.parts[name]
	if !ok {
		return nil, nil
	}

	if f.UncompressedSize64 > SheetMaxSharedStringsBytes {
		return nil, &SheetError{Code: SheetTooLarge}
	}

	var list []string

	err := b.with(f, SheetMaxSharedStringsBytes, func(r io.Reader) error {
		d := xml.NewDecoder(r)

		for {
			tok, err := d.Token()
			if errors.Is(err, io.EOF) {
				return nil
			}

			if err != nil {
				return err
			}

			if start, ok := tok.(xml.StartElement); ok && start.Name.Local == "si" {
				var item xmlText
				if err := d.DecodeElement(&item, &start); err != nil {
					return err
				}

				list = append(list, item.text())
			}
		}
	})

	return list, refused(err, 0)
}

type xmlStyles struct {
	Formats []struct {
		ID   int    `xml:"numFmtId,attr"`
		Code string `xml:"formatCode,attr"`
	} `xml:"numFmts>numFmt"`
	Styles []struct {
		Format int `xml:"numFmtId,attr"`
	} `xml:"cellXfs>xf"`
}

// dateStyles says, for each style of the workbook by its number, whether a number of that style is a day. A workbook without
// styles has no dates.
func (b *book) dateStyles(name string) ([]bool, error) {
	var styles xmlStyles

	if found, err := b.decode(name, &styles); err != nil || !found {
		return nil, err
	}

	custom := make(map[int]string, len(styles.Formats))
	for _, format := range styles.Formats {
		custom[format.ID] = format.Code
	}

	dates := make([]bool, len(styles.Styles))

	for i, style := range styles.Styles {
		if code, ok := custom[style.Format]; ok {
			dates[i] = isDateFormat(code)
		} else {
			dates[i] = isBuiltInDate(style.Format)
		}
	}

	return dates, nil
}

// xmlCell is one cell of a row.
type xmlCell struct {
	Ref    string   `xml:"r,attr"`
	Type   string   `xml:"t,attr"`
	Style  string   `xml:"s,attr"`
	Value  string   `xml:"v"`
	Inline *xmlText `xml:"is"`
}

// sheetReader reads the rows of the sheet one at a time.
type sheetReader struct {
	each func(n int, cells []string) error
	wb   *workbook
	stop error // what each returned
	row  int   // the row being read, 0 between rows
	last int   // the number of the last row read
	rows int   // how many rows have been read
}

// run reads the sheet's XML as a stream.
func (s *sheetReader) run(r io.Reader) error {
	d := xml.NewDecoder(r)

	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			return nil
		}

		if err != nil {
			return err
		}

		if start, ok := tok.(xml.StartElement); ok && start.Name.Local == "row" {
			if err := s.readRow(d, start); err != nil {
				return err
			}
		}
	}
}

// readRow reads the cells of one row and gives the row to each.
func (s *sheetReader) readRow(d *xml.Decoder, start xml.StartElement) error {
	n := s.last + 1

	for _, a := range start.Attr {
		if v, err := strconv.Atoi(a.Value); a.Name.Local == "r" && err == nil && v > 0 {
			n = v
		}
	}

	s.last, s.row = n, n

	if s.rows++; s.rows > SheetMaxRows {
		return &SheetError{Code: SheetTooManyRows, Row: n}
	}

	cells := []string{}
	index := -1

	for {
		tok, err := d.Token()
		if err != nil {
			return err
		}

		switch t := tok.(type) {
		case xml.StartElement:
			if t.Name.Local != "c" {
				if err := d.Skip(); err != nil {
					return err
				}

				continue
			}

			var cell xmlCell
			if err := d.DecodeElement(&cell, &t); err != nil {
				return err
			}

			if index, err = columnOf(cell.Ref, index); err != nil {
				return err
			}

			text, err := s.wb.value(cell)
			if err != nil {
				return err
			}

			for len(cells) <= index {
				cells = append(cells, "")
			}

			cells[index] = text
		case xml.EndElement:
			return s.give(n, cells)
		}
	}
}

// give hands one row to each, without its empty cells at the end.
func (s *sheetReader) give(n int, cells []string) error {
	for len(cells) > 0 && cells[len(cells)-1] == "" {
		cells = cells[:len(cells)-1]
	}

	if err := s.each(n, cells); err != nil {
		s.stop = err

		return errStopped
	}

	s.row = 0

	return nil
}

// columnOf gives the zero-based column of a cell reference («C7» is 2); a cell without a reference follows the one before it.
func columnOf(ref string, before int) (int, error) {
	index := before + 1

	if ref != "" {
		letters := strings.TrimRight(ref, "0123456789")
		column := 0

		for _, r := range strings.ToUpper(letters) {
			if r < 'A' || r > 'Z' || column > maxColumns {
				return 0, errNoColumn
			}

			column = column*26 + int(r-'A'+1)
		}

		index = column - 1
	}

	if index < 0 || index >= maxColumns {
		return 0, errNoColumn
	}

	return index, nil
}

// errNoColumn is a cell whose reference is no column of a sheet.
var errNoColumn = errors.New("a cell that is in no column of a sheet")

// value reads a cell as text by its kind.
func (wb *workbook) value(c xmlCell) (string, error) {
	switch c.Type {
	case "s":
		i, err := strconv.Atoi(strings.TrimSpace(c.Value))
		if err != nil || i < 0 || i >= len(wb.shared) {
			return "", errors.New("a shared string that is not in the list")
		}

		return wb.shared[i], nil
	case "inlineStr":
		if c.Inline == nil {
			return "", nil
		}

		return c.Inline.text(), nil
	case "", "n":
		return wb.number(c)
	default: // a formula's text, a boolean, an error, a date as text: as written
		return c.Value, nil
	}
}

// number reads a number cell: as Excel keeps it, and as a day when its style is a date.
func (wb *workbook) number(c xmlCell) (string, error) {
	written := strings.TrimSpace(c.Value)
	if written == "" {
		return "", nil
	}

	number, ok := decimal(written)
	if !ok {
		return "", errors.New("a number that is no number")
	}

	if style, err := strconv.Atoi(c.Style); err == nil && style >= 0 && style < len(wb.dates) && wb.dates[style] {
		return dayOf(number, wb.date1904), nil
	}

	return number, nil
}
