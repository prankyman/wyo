package fakekit_test

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
)

// mustContain stops the test when the text does not hold the wanted piece.
func mustContain(t *testing.T, text, want string) {
	t.Helper()

	if !strings.Contains(text, want) {
		t.Fatalf("want %q in %q", want, text)
	}
}

// xlsxParts opens the workbook bytes and returns every part by its name.
func xlsxParts(t *testing.T, raw []byte) map[string]string {
	t.Helper()

	archive, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}

	parts := map[string]string{}

	for _, file := range archive.File {
		reader, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}

		body, err := io.ReadAll(reader)
		if err != nil {
			t.Fatal(err)
		}
		if err := reader.Close(); err != nil {
			t.Fatal(err)
		}

		parts[file.Name] = string(body)
	}

	return parts
}

func TestXLSXHasEveryPartOfAWorkbook(t *testing.T) {
	t.Parallel()

	parts := xlsxParts(t, fakekit.XLSX("Отчёт", [][]fakekit.Cell{{fakekit.Text("a")}}))

	for _, name := range []string{
		"[Content_Types].xml",
		"_rels/.rels",
		"xl/workbook.xml",
		"xl/_rels/workbook.xml.rels",
		"xl/sharedStrings.xml",
		"xl/styles.xml",
		"xl/worksheets/sheet1.xml",
	} {
		if _, ok := parts[name]; !ok {
			t.Fatalf("part %s is missing", name)
		}
	}

	mustContain(t, parts["xl/workbook.xml"], `<sheet name="Отчёт" sheetId="1" r:id="rId1"`)
	mustContain(t, parts["xl/_rels/workbook.xml.rels"], `Id="rId1"`)
	mustContain(t, parts["xl/_rels/workbook.xml.rels"], `Target="worksheets/sheet1.xml"`)
	mustContain(t, parts["xl/styles.xml"], `numFmtId="14"`)
	mustContain(t, parts["xl/styles.xml"], `<cellXfs count="2">`)
}

func TestXLSXWritesCells(t *testing.T) {
	t.Parallel()

	wide := make([]fakekit.Cell, 27)
	wide[26] = fakekit.Text("far")

	cases := []struct {
		name string
		rows [][]fakekit.Cell
		want string
	}{
		{
			name: "a number is written exactly as given with no type",
			rows: [][]fakekit.Cell{{fakekit.Number("5864.15")}},
			want: `<c r="A1"><v>5864.15</v></c>`,
		},
		{
			name: "a negative number keeps its sign",
			rows: [][]fakekit.Cell{{fakekit.Number("-120")}},
			want: `<c r="A1"><v>-120</v></c>`,
		},
		{
			name: "a text is a shared string",
			rows: [][]fakekit.Cell{{fakekit.Text("hello")}},
			want: `<c r="A1" t="s"><v>0</v></c>`,
		},
		{
			name: "a day is a serial with the date style",
			rows: [][]fakekit.Cell{{fakekit.Day("2024-09-11")}},
			want: `<c r="A1" s="1"><v>45546</v></c>`,
		},
		{
			name: "the first day of the 1900 system after the leap-day mistake",
			rows: [][]fakekit.Cell{{fakekit.Day("1900-03-01")}},
			want: `<c r="A1" s="1"><v>61</v></c>`,
		},
		{
			name: "the column after Z is AA",
			rows: [][]fakekit.Cell{wide},
			want: `<c r="AA1" t="s"><v>0</v></c>`,
		},
		{
			name: "rows are numbered from one and an empty cell is skipped",
			rows: [][]fakekit.Cell{{fakekit.Text("x")}, {{}, fakekit.Number("2")}},
			want: `<row r="2"><c r="B2"><v>2</v></c></row>`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			sheet := xlsxParts(t, fakekit.XLSX("S", tc.rows))["xl/worksheets/sheet1.xml"]
			mustContain(t, sheet, tc.want)
		})
	}
}

func TestXLSXSharedStringsHoldEachTextOnceEscaped(t *testing.T) {
	t.Parallel()

	parts := xlsxParts(t, fakekit.XLSX("S", [][]fakekit.Cell{
		{fakekit.Text("a<b & \"c\""), fakekit.Text(" padded "), fakekit.Text("a<b & \"c\"")},
		{fakekit.Text("plain")},
	}))

	strs := parts["xl/sharedStrings.xml"]
	mustContain(t, strs, `count="4" uniqueCount="3"`)
	mustEqual(t, 1, strings.Count(strs, "a&lt;b &amp; "))
	mustContain(t, strs, `<t xml:space="preserve"> padded </t>`)
	mustContain(t, strs, `<t>plain</t>`)

	sheet := parts["xl/worksheets/sheet1.xml"]
	mustContain(t, sheet, `<c r="C1" t="s"><v>0</v></c>`)
	mustContain(t, sheet, `<c r="A2" t="s"><v>2</v></c>`)
}

func TestXLSXRefusesADayThatIsNotADay(t *testing.T) {
	t.Parallel()

	defer func() {
		if recover() == nil {
			t.Fatal("want a panic")
		}
	}()

	fakekit.Day("11.09.2024")
}
