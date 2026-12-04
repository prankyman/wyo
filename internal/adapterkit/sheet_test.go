package adapterkit_test

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/prankyman/wyo/internal/adapterkit"
)

const (
	nsMain = `xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"`
	head   = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n"
)

// xlsx writes a workbook of the given parts (name to XML), in the order of the names.
func xlsx(t testing.TB, parts map[string]string) []byte {
	t.Helper()

	var buf bytes.Buffer

	zw := zip.NewWriter(&buf)

	names := make([]string, 0, len(parts))
	for name := range parts {
		names = append(names, name)
	}

	slices.Sort(names)

	for _, name := range names {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}

		if _, err := w.Write([]byte(parts[name])); err != nil {
			t.Fatal(err)
		}
	}

	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	return buf.Bytes()
}

// sheetXML wraps rows into a worksheet.
func sheetXML(rows string) string {
	return head + `<worksheet ` + nsMain + `><sheetData>` + rows + `</sheetData></worksheet>`
}

func workbookXML(pr string) string {
	return head + `<workbook ` + nsMain + `>` + pr + `<sheets><sheet name="Data" sheetId="1" r:id="rId1"/><sheet name="Other" sheetId="2" r:id="rId2"/></sheets></workbook>`
}

func relsXML(target string) string {
	return head + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="` + target + `"/>` +
		`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet2.xml"/>` +
		`</Relationships>`
}

// book is a workbook whose first sheet is rows, with the extra parts (shared strings, styles) given.
func book(t testing.TB, rows string, extra map[string]string) []byte {
	t.Helper()

	parts := map[string]string{
		"xl/workbook.xml":            workbookXML(""),
		"xl/_rels/workbook.xml.rels": relsXML("worksheets/sheet1.xml"),
		"xl/worksheets/sheet1.xml":   sheetXML(rows),
		"xl/worksheets/sheet2.xml":   sheetXML(`<row r="1"><c r="A1" t="inlineStr"><is><t>the second sheet</t></is></c></row>`),
	}

	for name, part := range extra {
		parts[name] = part
	}

	return xlsx(t, parts)
}

type row struct {
	n     int
	cells []string
}

func read(t *testing.T, file []byte) []row {
	t.Helper()

	var got []row

	err := adapterkit.Sheet(file, func(n int, cells []string) error {
		got = append(got, row{n, slices.Clone(cells)})

		return nil
	})
	if err != nil {
		t.Fatalf("Sheet refused: %v", err)
	}

	return got
}

func refusal(t *testing.T, file []byte) *adapterkit.SheetError {
	t.Helper()

	err := adapterkit.Sheet(file, func(int, []string) error { return nil })

	var sheetErr *adapterkit.SheetError
	if !errors.As(err, &sheetErr) {
		t.Fatalf("Sheet gave %v; want a *SheetError", err)
	}

	return sheetErr
}

func sharedStrings(items ...string) string {
	return head + `<sst ` + nsMain + `>` + strings.Join(items, "") + `</sst>`
}

func TestSheetReadsTheCellsOfTheFirstSheetAsText(t *testing.T) {
	t.Parallel()

	shared := map[string]string{"xl/sharedStrings.xml": sharedStrings(
		`<si><t>plain</t></si>`,
		`<si><r><rPr><b/></rPr><t>rich </t></r><r><t xml:space="preserve"> text</t></r></si>`,
		`<si><t xml:space="preserve">  two spaces  </t></si>`,
		`<si><t>base</t><rPh sb="0" eb="1"><t>phonetic</t></rPh></si>`,
		`<si><t>Тарифы &amp; сборы</t></si>`,
	)}

	cases := []struct {
		name  string
		rows  string
		extra map[string]string
		want  []row
	}{
		{
			name: "shared strings, rich text and preserved spaces", extra: shared,
			rows: `<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c><c r="C1" t="s"><v>2</v></c><c r="D1" t="s"><v>3</v></c><c r="E1" t="s"><v>4</v></c></row>`,
			want: []row{{1, []string{"plain", "rich  text", "  two spaces  ", "base", "Тарифы & сборы"}}},
		},
		{
			name: "inline strings, plain and in runs",
			rows: `<row r="1"><c r="A1" t="inlineStr"><is><t>inline</t></is></c><c r="B1" t="inlineStr"><is><r><t>in </t></r><r><t>runs</t></r></is></c></row>`,
			want: []row{{1, []string{"inline", "in runs"}}},
		},
		{
			name: "a formula's text, a boolean, an error and a number",
			rows: `<row r="1"><c r="A1" t="str"><f>A2&amp;"x"</f><v>made text</v></c><c r="B1" t="b"><v>1</v></c><c r="C1" t="e"><v>#DIV/0!</v></c><c r="D1"><v>42</v></c><c r="E1" t="n"><v>-7.5</v></c></row>`,
			want: []row{{1, []string{"made text", "1", "#DIV/0!", "42", "-7.5"}}},
		},
		{
			name: "a cell the row does not hold is empty and the row ends at its last cell with something",
			rows: `<row r="2"><c r="B2" t="inlineStr"><is><t>b</t></is></c><c r="E2" t="inlineStr"><is><t>e</t></is></c><c r="F2"/><c r="G2"><v></v></c></row>`,
			want: []row{{2, []string{"", "b", "", "", "e"}}},
		},
		{
			name: "rows and cells without references are taken in order",
			rows: `<row><c t="inlineStr"><is><t>a</t></is></c><c t="inlineStr"><is><t>b</t></is></c></row><row><c t="inlineStr"><is><t>c</t></is></c></row>`,
			want: []row{{1, []string{"a", "b"}}, {2, []string{"c"}}},
		},
		{
			name: "a row's number is the file's, and an empty row is given empty",
			rows: `<row r="5"/><row r="9"><c r="AA9" t="inlineStr"><is><t>far</t></is></c></row>`,
			want: []row{{5, []string{}}, {9, append(make([]string, 26), "far")}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := read(t, book(t, tc.rows, tc.extra))
			if fmt.Sprint(got) != fmt.Sprint(tc.want) || len(got) != len(tc.want) {
				t.Fatalf("Sheet read %v; want %v", got, tc.want)
			}
		})
	}
}

func TestSheetFindsTheFirstSheetThroughTheRelationships(t *testing.T) {
	t.Parallel()

	for _, target := range []string{"worksheets/data.xml", "/xl/worksheets/data.xml"} {
		t.Run(target, func(t *testing.T) {
			t.Parallel()

			file := xlsx(t, map[string]string{
				"xl/workbook.xml":            workbookXML(""),
				"xl/_rels/workbook.xml.rels": relsXML(target),
				"xl/worksheets/data.xml":     sheetXML(`<row r="1"><c r="A1" t="inlineStr"><is><t>first</t></is></c></row>`),
				"xl/worksheets/sheet1.xml":   sheetXML(`<row r="1"><c r="A1" t="inlineStr"><is><t>not the first sheet</t></is></c></row>`),
			})

			if got := read(t, file); fmt.Sprint(got) != "[{1 [first]}]" {
				t.Fatalf("Sheet read %v", got)
			}
		})
	}
}

// zipWithDeclared writes a ZIP whose entries named in declared say they unpack to a size they do not have (each holds an empty
// stream), so that a limit can be tried without a file of that size; the others are real.
func zipWithDeclared(t testing.TB, declared map[string]uint64, others map[string]string) []byte {
	t.Helper()

	var buf bytes.Buffer

	zw := zip.NewWriter(&buf)

	data := []byte{0x03, 0x00} // an empty deflate stream

	for name, size := range declared {
		w, err := zw.CreateRaw(&zip.FileHeader{Name: name, Method: zip.Deflate, CompressedSize64: uint64(len(data)), UncompressedSize64: size})
		if err != nil {
			t.Fatal(err)
		}

		if _, err := w.Write(data); err != nil {
			t.Fatal(err)
		}
	}

	for other, part := range others {
		w, err := zw.Create(other)
		if err != nil {
			t.Fatal(err)
		}

		if _, err := w.Write([]byte(part)); err != nil {
			t.Fatal(err)
		}
	}

	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	return buf.Bytes()
}

func TestSheetRefusesWhatIsTooLargeBeforeReadingMore(t *testing.T) {
	t.Parallel()

	good := map[string]string{
		"xl/workbook.xml":            workbookXML(""),
		"xl/_rels/workbook.xml.rels": relsXML("worksheets/sheet1.xml"),
		"xl/worksheets/sheet1.xml":   sheetXML(`<row r="1"><c r="A1"><v>1</v></c></row>`),
	}

	many := maps(good)
	for i := range adapterkit.SheetMaxEntries {
		many[fmt.Sprintf("docs/%d.txt", i)] = ""
	}

	cases := []struct {
		name string
		file []byte
	}{
		{name: "a file over 30 MB", file: make([]byte, adapterkit.SheetMaxFileBytes+1)},
		{name: "parts that unpack to over 512 MB all together", file: zipWithDeclared(t, map[string]uint64{"docs/big.bin": adapterkit.SheetMaxUnpackedBytes + 1}, good)},
		{name: "two parts that are each under it and together over it", file: zipWithDeclared(t, map[string]uint64{"docs/a.bin": adapterkit.SheetMaxUnpackedBytes/2 + 1, "docs/b.bin": adapterkit.SheetMaxUnpackedBytes/2 + 1}, good)},
		{name: "shared strings over 64 MB", file: zipWithDeclared(t, map[string]uint64{"xl/sharedStrings.xml": adapterkit.SheetMaxSharedStringsBytes + 1}, good)},
		{name: "more entries than a workbook has", file: xlsx(t, many)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := refusal(t, tc.file); got.Code != adapterkit.SheetTooLarge {
				t.Fatalf("Sheet refused with %v; want %v", got, adapterkit.SheetTooLarge)
			}
		})
	}
}

func maps(from map[string]string) map[string]string {
	out := make(map[string]string, len(from))
	for k, v := range from {
		out[k] = v
	}

	return out
}

func TestSheetKeepsAtMostTwoHundredThousandRows(t *testing.T) {
	t.Parallel()

	rows := func(n int) []byte {
		var b strings.Builder
		for i := 1; i <= n; i++ {
			fmt.Fprintf(&b, `<row r="%d"><c r="A%d"><v>%d</v></c></row>`, i, i, i)
		}

		return book(t, b.String(), nil)
	}

	t.Run("the last row that is kept", func(t *testing.T) {
		t.Parallel()

		count := 0
		if err := adapterkit.Sheet(rows(adapterkit.SheetMaxRows), func(int, []string) error { count++; return nil }); err != nil || count != adapterkit.SheetMaxRows {
			t.Fatalf("read %d rows, %v", count, err)
		}
	})

	t.Run("the next row is refused before its cells are given", func(t *testing.T) {
		t.Parallel()

		count := 0
		err := adapterkit.Sheet(rows(adapterkit.SheetMaxRows+1), func(int, []string) error { count++; return nil })

		var got *adapterkit.SheetError
		if !errors.As(err, &got) || got.Code != adapterkit.SheetTooManyRows || got.Row != adapterkit.SheetMaxRows+1 || count != adapterkit.SheetMaxRows {
			t.Fatalf("Sheet gave %v after %d rows; want %v at row %d after %d rows", err, count, adapterkit.SheetTooManyRows, adapterkit.SheetMaxRows+1, adapterkit.SheetMaxRows)
		}
	})
}

func TestSheetRefusesAFileThatIsNoWorkbook(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		file []byte
	}{
		{name: "text", file: []byte("not a workbook")},
		{name: "nothing", file: nil},
		{name: "a ZIP with no workbook", file: xlsx(t, map[string]string{"readme.txt": "x"})},
		{name: "a workbook with no sheets", file: xlsx(t, map[string]string{"xl/workbook.xml": head + `<workbook ` + nsMain + `><sheets/></workbook>`})},
		{name: "a first sheet the relationships do not name", file: xlsx(t, map[string]string{
			"xl/workbook.xml":            workbookXML(""),
			"xl/_rels/workbook.xml.rels": head + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"/>`,
		})},
		{name: "a first sheet that is not in the ZIP", file: xlsx(t, map[string]string{
			"xl/workbook.xml":            workbookXML(""),
			"xl/_rels/workbook.xml.rels": relsXML("worksheets/sheet1.xml"),
		})},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := refusal(t, tc.file); got.Code != adapterkit.SheetNotXLSX {
				t.Fatalf("Sheet refused with %v; want %v", got, adapterkit.SheetNotXLSX)
			}
		})
	}
}

func TestSheetRefusesAFileItCannotReadAndNamesTheRowNeverTheValue(t *testing.T) {
	t.Parallel()

	const secret = "SECRET-VALUE"

	cases := []struct {
		name  string
		rows  string
		extra map[string]string
		row   int
	}{
		{name: "broken XML in the sheet", rows: `<row r="1"><c r="A1"><v>1</v></c></row><row r="2"><c r="A2"><v>` + secret + `</c></row>`},
		{name: "a shared string that is not in the list", rows: `<row r="1"><c r="A1" t="s"><v>3</v></c></row>`, row: 1},
		{name: "a shared string index that is no number", rows: `<row r="1"><c r="A1" t="s"><v>` + secret + `</v></c></row>`, row: 1, extra: map[string]string{"xl/sharedStrings.xml": sharedStrings(`<si><t>a</t></si>`)}},
		{name: "a number that is no number", rows: `<row r="1"/><row r="2"><c r="A2"><v>` + secret + `</v></c></row>`, row: 2},
		{name: "an exponent no number of a sheet has", rows: `<row r="1"><c r="A1"><v>1E99999</v></c></row>`, row: 1},
		{name: "a cell reference that is no column", rows: `<row r="4"><c r="` + secret + `"><v>1</v></c></row>`, row: 4},
		{name: "a column past the last one", rows: `<row r="1"><c r="XFE1"><v>1</v></c></row>`, row: 1},
		{name: "broken styles", rows: `<row r="1"><c r="A1"><v>1</v></c></row>`, extra: map[string]string{"xl/styles.xml": `<styleSheet><cellXfs>`}},
		{name: "a style number that is no number", rows: `<row r="1"><c r="A1"><v>1</v></c></row>`, extra: map[string]string{"xl/styles.xml": head + `<styleSheet ` + nsMain + `><cellXfs><xf numFmtId="` + secret + `"/></cellXfs></styleSheet>`}},
		{name: "broken shared strings", rows: `<row r="1"><c r="A1"><v>1</v></c></row>`, extra: map[string]string{"xl/sharedStrings.xml": `<sst><si>`}},
		{name: "broken workbook", rows: `<row r="1"><c r="A1"><v>1</v></c></row>`, extra: map[string]string{"xl/workbook.xml": `<workbook>`}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := refusal(t, book(t, tc.rows, tc.extra))
			if err.Code != adapterkit.SheetUnreadable && err.Code != adapterkit.SheetNotXLSX {
				t.Fatalf("Sheet refused with %v; want an unreadable file", err)
			}

			if strings.Contains(err.Error(), secret) {
				t.Fatalf("the refusal %q holds a value of the file", err.Error())
			}

			if err.Code == adapterkit.SheetUnreadable && tc.row != 0 && (err.Row != tc.row || !strings.Contains(err.Error(), fmt.Sprint(tc.row))) {
				t.Fatalf("the refusal %q names row %d; want row %d", err.Error(), err.Row, tc.row)
			}
		})
	}
}

func TestSheetStopsAtTheErrorOfEachAndGivesItAsItIs(t *testing.T) {
	t.Parallel()

	stop := errors.New("stop here")
	calls := 0

	err := adapterkit.Sheet(book(t, `<row r="1"><c r="A1"><v>1</v></c></row><row r="2"><c r="A2"><v>2</v></c></row>`, nil), func(int, []string) error {
		calls++

		return stop
	})
	if err != stop || calls != 1 { //nolint:errorlint // the error must be given as it is, not wrapped
		t.Fatalf("Sheet gave %v after %d calls; want %v after 1", err, calls, stop)
	}
}

func FuzzSheet(f *testing.F) {
	f.Add(book(f, `<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" s="1"><v>45000.5</v></c></row>`, map[string]string{
		"xl/sharedStrings.xml": sharedStrings(`<si><t>a</t></si>`), "xl/styles.xml": stylesXML,
	}))
	f.Add([]byte("PK\x03\x04"))
	f.Add([]byte("not a workbook"))

	f.Fuzz(func(t *testing.T, file []byte) {
		err := adapterkit.Sheet(file, func(n int, cells []string) error {
			if n <= 0 || len(cells) > 16384 {
				t.Fatalf("row %d with %d cells", n, len(cells))
			}

			return nil
		})

		var refused *adapterkit.SheetError
		if err != nil && !errors.As(err, &refused) {
			t.Fatalf("Sheet gave %v, which is no *SheetError", err)
		}
	})
}
