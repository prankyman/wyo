package fakekit

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"strconv"
	"strings"
	"time"
)

// Cell is one cell of a sheet the fakes write: Text is written as a shared string, Number as a number exactly as given
// ("5864.15", "-120"), Day as a date (YYYY-MM-DD) with a date style. Exactly one of them is set; an empty Cell is no
// cell.
type Cell struct{ Text, Number, Day string }

// Text makes a cell that holds a text.
func Text(s string) Cell { return Cell{Text: s} }

// Number makes a cell that holds a number, written exactly as given.
func Number(s string) Cell { return Cell{Number: s} }

// Day makes a cell that holds a date, given as YYYY-MM-DD. Only tests call it, so a day that cannot be read stops the
// test with a panic.
func Day(s string) Cell {
	excelSerial(s)

	return Cell{Day: s}
}

// excelSerial turns a day into Excel's serial number in the 1900 date system: the days since 1899-12-30, which is right
// for every day from 1900-03-01 on, the only days the fakes write.
func excelSerial(day string) int {
	parsed, err := time.Parse(time.DateOnly, day)
	if err != nil {
		panic("fakekit: the day " + strconv.Quote(day) + " is not YYYY-MM-DD")
	}

	epoch := time.Date(1899, time.December, 30, 0, 0, 0, 0, time.UTC)

	return int(parsed.Sub(epoch).Hours() / 24)
}

// XLSX writes a workbook of one sheet named sheetName holding the rows: shared strings, a date style, the 1900 date
// system. Excel and LibreOffice open the file. It never fails on valid input; a fake has nobody to tell about an
// impossible error of its own, so one stops it with a panic.
func XLSX(sheetName string, rows [][]Cell) []byte {
	shared := &sharedStrings{index: map[string]int{}}
	sheet := sheetXML(rows, shared)

	var out bytes.Buffer

	archive := zip.NewWriter(&out)

	parts := []struct{ name, body string }{
		{"[Content_Types].xml", contentTypesXML},
		{"_rels/.rels", rootRelsXML},
		{"xl/workbook.xml", workbookXML(sheetName)},
		{"xl/_rels/workbook.xml.rels", workbookRelsXML},
		{"xl/sharedStrings.xml", shared.xml()},
		{"xl/styles.xml", stylesXML},
		{"xl/worksheets/sheet1.xml", sheet},
	}
	for _, part := range parts {
		file, err := archive.Create(part.name)
		if err != nil {
			panic("fakekit: " + err.Error())
		}

		if _, err := file.Write([]byte(part.body)); err != nil {
			panic("fakekit: " + err.Error())
		}
	}

	if err := archive.Close(); err != nil {
		panic("fakekit: " + err.Error())
	}

	return out.Bytes()
}

// sharedStrings collects every distinct text of a sheet once, in the order the texts first appear.
type sharedStrings struct {
	index map[string]int
	list  []string
	count int
}

// add returns the place of a text in the list, adding the text when it is new.
func (s *sharedStrings) add(text string) int {
	s.count++

	if at, ok := s.index[text]; ok {
		return at
	}

	s.index[text] = len(s.list)
	s.list = append(s.list, text)

	return len(s.list) - 1
}

// xml writes the shared strings part.
func (s *sharedStrings) xml() string {
	var b strings.Builder

	b.WriteString(xmlHeader)
	b.WriteString(`<sst xmlns="` + spreadsheetNS + `" count="` + strconv.Itoa(s.count) +
		`" uniqueCount="` + strconv.Itoa(len(s.list)) + `">`)

	for _, text := range s.list {
		if text != strings.TrimSpace(text) {
			b.WriteString(`<si><t xml:space="preserve">` + escapeXML(text) + `</t></si>`)
		} else {
			b.WriteString(`<si><t>` + escapeXML(text) + `</t></si>`)
		}
	}

	b.WriteString(`</sst>`)

	return b.String()
}

// sheetXML writes the sheet part; an empty Cell is left out, and the rows and columns are numbered from A1.
func sheetXML(rows [][]Cell, shared *sharedStrings) string {
	var b strings.Builder

	b.WriteString(xmlHeader)
	b.WriteString(`<worksheet xmlns="` + spreadsheetNS + `"><sheetData>`)

	for r, row := range rows {
		b.WriteString(`<row r="` + strconv.Itoa(r+1) + `">`)

		for c, cell := range row {
			ref := columnName(c) + strconv.Itoa(r+1)

			switch {
			case cell.Text != "":
				b.WriteString(`<c r="` + ref + `" t="s"><v>` + strconv.Itoa(shared.add(cell.Text)) + `</v></c>`)
			case cell.Number != "":
				b.WriteString(`<c r="` + ref + `"><v>` + escapeXML(cell.Number) + `</v></c>`)
			case cell.Day != "":
				b.WriteString(`<c r="` + ref + `" s="1"><v>` + strconv.Itoa(excelSerial(cell.Day)) + `</v></c>`)
			}
		}

		b.WriteString(`</row>`)
	}

	b.WriteString(`</sheetData></worksheet>`)

	return b.String()
}

// columnName turns a column's place (0 for A) into its letters: A to Z, then AA, AB and so on.
func columnName(place int) string {
	name := ""

	for place++; place > 0; place = (place - 1) / 26 {
		name = string(rune('A'+(place-1)%26)) + name
	}

	return name
}

// escapeXML makes a text safe to put into an XML element or attribute.
func escapeXML(s string) string {
	var b bytes.Buffer

	if err := xml.EscapeText(&b, []byte(s)); err != nil {
		panic("fakekit: " + err.Error())
	}

	return b.String()
}

// workbookXML writes the workbook part: one sheet, reached through relationship rId1.
func workbookXML(sheetName string) string {
	return xmlHeader + `<workbook xmlns="` + spreadsheetNS + `" xmlns:r="` + relationsNS + `"><sheets>` +
		`<sheet name="` + escapeXML(sheetName) + `" sheetId="1" r:id="rId1"/></sheets></workbook>`
}

const (
	xmlHeader     = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n"
	spreadsheetNS = "http://schemas.openxmlformats.org/spreadsheetml/2006/main"
	relationsNS   = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"
	packageRelsNS = "http://schemas.openxmlformats.org/package/2006/relationships"

	contentTypesXML = xmlHeader + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
		`<Default Extension="xml" ContentType="application/xml"/>` +
		`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>` +
		`<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>` +
		`<Override PartName="/xl/sharedStrings.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sharedStrings+xml"/>` +
		`<Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>` +
		`</Types>`

	rootRelsXML = xmlHeader + `<Relationships xmlns="` + packageRelsNS + `">` +
		`<Relationship Id="rId1" Type="` + relationsNS + `/officeDocument" Target="xl/workbook.xml"/></Relationships>`

	workbookRelsXML = xmlHeader + `<Relationships xmlns="` + packageRelsNS + `">` +
		`<Relationship Id="rId1" Type="` + relationsNS + `/worksheet" Target="worksheets/sheet1.xml"/>` +
		`<Relationship Id="rId2" Type="` + relationsNS + `/sharedStrings" Target="sharedStrings.xml"/>` +
		`<Relationship Id="rId3" Type="` + relationsNS + `/styles" Target="styles.xml"/></Relationships>`

	stylesXML = xmlHeader + `<styleSheet xmlns="` + spreadsheetNS + `">` +
		`<fonts count="1"><font><sz val="11"/><name val="Calibri"/></font></fonts>` +
		`<fills count="2"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill></fills>` +
		`<borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders>` +
		`<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>` +
		`<cellXfs count="2"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>` +
		`<xf numFmtId="14" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/></cellXfs>` +
		`<cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles></styleSheet>`
)
