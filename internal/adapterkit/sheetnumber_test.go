package adapterkit_test

import (
	"fmt"
	"testing"

	"github.com/prankyman/wyo/internal/adapterkit"
)

func TestSheetWritesNumbersAsExcelKeepsThemAndKopecksReadsThem(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		written string
		want    string
		kopecks int64
	}{
		{name: "a 17-digit binary form of 5864.15", written: "5864.1499999999996", want: "5864.15", kopecks: 586415},
		{name: "a 17-digit binary form of 0.3", written: "0.30000000000000004", want: "0.3"},
		{name: "a number with two places stays", written: "5864.15", want: "5864.15", kopecks: 586415},
		{name: "a whole number stays", written: "100", want: "100", kopecks: 10000},
		{name: "a negative number", written: "-1234.5600000000001", want: "-1234.56", kopecks: -123456},
		{name: "zeros after the point are dropped", written: "12.500", want: "12.5", kopecks: 1250},
		{name: "a small exponent", written: "1.5E-3", want: "0.0015"},
		{name: "a lower-case exponent and a plus", written: "1.5e+3", want: "1500", kopecks: 150000},
		{name: "a large exponent", written: "1E+20", want: "100000000000000000000"},
		{name: "a long whole number is cut to 15 digits", written: "123456789012345678", want: "123456789012346000"},
		{name: "rounding carries through nines", written: "0.999999999999999999", want: "1", kopecks: 100},
		{name: "nines carry into a new digit before the point", written: "99999999999999999999", want: "100000000000000000000"},
		{name: "half rounds away from zero", written: "-1.2345678901234550", want: "-1.23456789012346"},
		{name: "a point with nothing before it", written: ".5", want: "0.5", kopecks: 50},
		{name: "negative zero", written: "-0.0", want: "0"},
		{name: "a leading plus", written: "+5", want: "5", kopecks: 500},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := read(t, book(t, `<row r="1"><c r="A1"><v>`+tc.written+`</v></c></row>`, nil))
			if len(got) != 1 || len(got[0].cells) != 1 || got[0].cells[0] != tc.want {
				t.Fatalf("a number written %q was read as %v; want %q", tc.written, got, tc.want)
			}

			if tc.kopecks == 0 {
				return
			}

			kopecks, err := adapterkit.Kopecks(got[0].cells[0])
			if err != nil || kopecks != tc.kopecks {
				t.Fatalf("Kopecks(%q) = %d, %v; want %d", got[0].cells[0], kopecks, err, tc.kopecks)
			}
		})
	}
}

const stylesXML = head + `<styleSheet ` + nsMain + `>` +
	`<numFmts count="4">` +
	`<numFmt numFmtId="164" formatCode="dd/mm/yyyy\ hh:mm"/>` +
	`<numFmt numFmtId="165" formatCode="0.00&quot; days&quot;"/>` +
	`<numFmt numFmtId="166" formatCode="[Red]#,##0.00\ &quot;d&quot;"/>` +
	`<numFmt numFmtId="167" formatCode="[$-419]d\ mmmm\ yyyy"/>` +
	`</numFmts>` +
	`<cellStyleXfs count="1"><xf numFmtId="14"/></cellStyleXfs>` +
	`<cellXfs count="7">` +
	`<xf numFmtId="0"/><xf numFmtId="14"/><xf numFmtId="164"/><xf numFmtId="165"/><xf numFmtId="166"/><xf numFmtId="167"/><xf numFmtId="22"/>` +
	`</cellXfs>` +
	`<dxfs count="1"><dxf><numFmt numFmtId="0" formatCode="yyyy"/></dxf></dxfs>` +
	`</styleSheet>`

func TestSheetTurnsDayNumbersOfDateStylesIntoDays(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		pr      string
		styles  string
		style   int
		written string
		want    string
	}{
		{name: "a built-in date format", style: 1, written: "45000", want: "2023-03-15"},
		{name: "a date with a time of day", style: 1, written: "45000.5", want: "2023-03-15 12:00:00"},
		{name: "a custom date and time format", style: 2, written: "45000.25", want: "2023-03-15 06:00:00"},
		{name: "a custom format with a month's name", style: 5, written: "45000", want: "2023-03-15"},
		{name: "a built-in date and time format with no fraction is a day", style: 6, written: "45000", want: "2023-03-15"},
		{name: "the fraction of a day is rounded to the second", style: 1, written: "45000.0006", want: "2023-03-15 00:00:52"},
		{name: "a fraction that rounds up to midnight is the next day", style: 1, written: "45000.9999999", want: "2023-03-16 00:00:00"},
		{name: "a 17-digit form of a day", style: 1, written: "45000.499999999993", want: "2023-03-15 12:00:00"},
		{name: "the style General is a number", style: 0, written: "45000", want: "45000"},
		{name: "a quoted letter is no date", style: 3, written: "45000", want: "45000"},
		{name: "a colour section and a quoted letter are no date", style: 4, written: "45000", want: "45000"},
		{name: "a style past the list is a number", style: 99, written: "45000", want: "45000"},
		{name: "the days of the 1900 system: 1 is the first of January", style: 1, written: "1", want: "1900-01-01"},
		{name: "the days of the 1900 system: 59 is the 28th of February", style: 1, written: "59", want: "1900-02-28"},
		{name: "Excel's 29th of February 1900 that never was is written as the 28th", style: 1, written: "60", want: "1900-02-28"},
		{name: "the days of the 1900 system: 61 is the first of March", style: 1, written: "61", want: "1900-03-01"},
		{name: "a time of day alone", style: 1, written: "0.75", want: "18:00:00"},
		{name: "zero is no day", style: 1, written: "0", want: "0"},
		{name: "a negative number is no day", style: 1, written: "-1", want: "-1"},
		{name: "a number past the last day of the calendar stays a number", style: 1, written: "3000000", want: "3000000"},
		{name: "the 1904 system", pr: `<workbookPr date1904="1"/>`, style: 1, written: "43538", want: "2023-03-15"},
		{name: "the 1904 system written as true", pr: `<workbookPr date1904="true"/>`, style: 1, written: "43538.5", want: "2023-03-15 12:00:00"},
		{name: "the 1904 system's day 0", pr: `<workbookPr date1904="1"/>`, style: 1, written: "0", want: "1904-01-01"},
		{name: "the 1900 system when the workbook says 0", pr: `<workbookPr date1904="0"/>`, style: 1, written: "45000", want: "2023-03-15"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			file := book(t, fmt.Sprintf(`<row r="1"><c r="A1" s="%d"><v>%s</v></c></row>`, tc.style, tc.written),
				map[string]string{"xl/styles.xml": stylesXML, "xl/workbook.xml": workbookXML(tc.pr)})

			if got := read(t, file); len(got) != 1 || got[0].cells[0] != tc.want {
				t.Fatalf("a number %s of style %d was read as %v; want %q", tc.written, tc.style, got, tc.want)
			}
		})
	}

	t.Run("a workbook without styles has no dates", func(t *testing.T) {
		t.Parallel()

		if got := read(t, book(t, `<row r="1"><c r="A1" s="1"><v>45000</v></c></row>`, nil)); got[0].cells[0] != "45000" {
			t.Fatalf("read %v", got)
		}
	})

	t.Run("a style on a text is no date", func(t *testing.T) {
		t.Parallel()

		file := book(t, `<row r="1"><c r="A1" s="1" t="inlineStr"><is><t>45000</t></is></c></row>`, map[string]string{"xl/styles.xml": stylesXML})
		if got := read(t, file); got[0].cells[0] != "45000" {
			t.Fatalf("read %v", got)
		}
	})
}
