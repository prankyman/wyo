package megamarket_test

import (
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/fakes/megamarket"
)

// rowsOf reads a file's first sheet back as rows of text by their numbers, the empty cells at the end of a row cut and a row
// the file does not hold empty.
func rowsOf(t *testing.T, file []byte) [][]string {
	t.Helper()

	var rows [][]string

	err := adapterkit.Sheet(file, func(n int, cells []string) error {
		for len(rows) < n {
			rows = append(rows, []string{})
		}

		rows[n-1] = append([]string{}, cells...)

		return nil
	})
	if err != nil {
		t.Fatalf("Sheet: %v", err)
	}

	return rows
}

func aReport() megamarket.FinancialReport {
	return megamarket.FinancialReport{
		Number: "001", Date: "2024-09-11", Seller: "ООО «Продавец»", Contract: "Договор оферта с ООО (№ 1234 от 12.01.2017)",
		PaymentNumber: "5501", PaymentDate: "2024-09-11", Paid: "4664.15",
		Rows: []megamarket.FinancialRow{
			{Shipment: "804211150", SellerOrder: "S-1", Kind: "Товары продавцов", Company: "5864.15"},
			{Shipment: "804211150", SellerOrder: "S-1", Kind: "Комиссия за товарную категорию", Seller: "1000"},
			{Shipment: "77001", Description: "Претензия №1, тикет №SS-1, заказ №1, лот №1, сумма 200,00", Kind: "Претензия", Seller: "200"},
		},
	}
}

func TestAFinancialReportIsWrittenInTheLayoutOfMegamarketsOwnPicture(t *testing.T) {
	t.Parallel()

	rows := rowsOf(t, aReport().File())

	want := [][]string{
		{"Финансовый отчет №001 от 2024-09-11"},
		{},
		{"Продавец", "ООО «Продавец»"},
		{"Договор", "Договор оферта с ООО (№ 1234 от 12.01.2017)"},
		{"Номер п/п", "5501"},
		{"Дата п/п", "2024-09-11"},
		{"Перечислено", "4664.15"},
		{},
		{"", "", "", "", "Итого"},
		{"Отправление Маркетплейс / id задолженности", "Описание (расшифровка)", "Заказ продавца", "Классификатор", "Долг компании", "Долг продавца"},
		{"804211150", "", "S-1", "Товары продавцов", "5864.15"},
		{"804211150", "", "S-1", "Комиссия за товарную категорию", "", "1000"},
		{"77001", "Претензия №1, тикет №SS-1, заказ №1, лот №1, сумма 200,00", "", "Претензия", "", "200"},
		{"Итого", "", "", "", "5864.15", "1200"},
	}

	if !reflect.DeepEqual(rows, want) {
		t.Fatalf("the report's rows:\n%q\nwant\n%q", rows, want)
	}
}

func TestAFinancialReportCanLeaveOutAColumnOrAFieldAndWriteAnAmountAsText(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		edit  func(r *megamarket.FinancialReport)
		check func(rows [][]string) bool
	}{
		{"a column left out", func(r *megamarket.FinancialReport) { r.Omit = "Долг продавца" }, func(rows [][]string) bool {
			return len(rows[9]) == 5 && !strings.Contains(strings.Join(rows[9], "|"), "Долг продавца")
		}},
		{"a field left out", func(r *megamarket.FinancialReport) { r.Omit = "Дата п/п" }, func(rows [][]string) bool {
			for _, row := range rows {
				if len(row) > 0 && row[0] == "Дата п/п" {
					return false
				}
			}

			return true
		}},
		{"an amount that is not a number is written as text", func(r *megamarket.FinancialReport) { r.Rows[0].Company = "5 864,15" }, func(rows [][]string) bool {
			return rows[10][4] == "5 864,15"
		}},
		{"an amount of three decimal places is written as a number", func(r *megamarket.FinancialReport) { r.Rows[0].Company = "12.345" }, func(rows [][]string) bool {
			return rows[10][4] == "12.345"
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := aReport()
			tc.edit(&r)

			if rows := rowsOf(t, r.File()); !tc.check(rows) {
				t.Fatalf("the report's rows: %q", rows)
			}
		})
	}
}

// TestTheControlCallOfAFinancialReportAnswersTheFileTheMakerWrites: a browser test, which runs no Go, asks the fake for a report
// file (Plan 16, section G) and gets exactly the bytes the maker writes; a field the report does not have is refused.
func TestTheControlCallOfAFinancialReportAnswersTheFileTheMakerWrites(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	var answer struct {
		File []byte `json:"file"`
	}

	in := map[string]any{
		"number": "001", "date": "2024-09-11", "seller": "ООО «Продавец»", "contract": "Договор оферта с ООО (№ 1234 от 12.01.2017)",
		"paymentNumber": "5501", "paymentDate": "2024-09-11", "paid": "4664.15",
		"rows": []map[string]any{{"shipment": "804211150", "sellerOrder": "S-1", "kind": "Товары продавцов", "company": "5864.15"}},
	}

	if err := r.ctl.Do(t.Context(), http.MethodPost, "/__control/financial-report", in, &answer); err != nil {
		t.Fatalf("the control call: %v", err)
	}

	want := megamarket.FinancialReport{
		Number: "001", Date: "2024-09-11", Seller: "ООО «Продавец»", Contract: "Договор оферта с ООО (№ 1234 от 12.01.2017)",
		PaymentNumber: "5501", PaymentDate: "2024-09-11", Paid: "4664.15",
		Rows: []megamarket.FinancialRow{{Shipment: "804211150", SellerOrder: "S-1", Kind: "Товары продавцов", Company: "5864.15"}},
	}

	if !reflect.DeepEqual(rowsOf(t, answer.File), rowsOf(t, want.File())) {
		t.Fatalf("the file of the control call:\n%q\nwant\n%q", rowsOf(t, answer.File), rowsOf(t, want.File()))
	}

	r.controlRefused("financial-report", map[string]any{"no_such_field": 1})
}
