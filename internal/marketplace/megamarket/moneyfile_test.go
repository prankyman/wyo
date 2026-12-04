package megamarket_test

import (
	"errors"
	"reflect"
	"testing"

	fakemegamarket "github.com/prankyman/wyo/internal/fakes/megamarket"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/megamarket"
)

const contract = "Договор оферта с ООО (№ 1234 от 12.01.2017)"

// aFinancialReport is a report of one payment: a shipment's goods with its commission and delivery, a return of another
// shipment's goods, a cancellation's fine of a shipment without goods, two claims, the loyalty, an advertising row and a kind of
// row the adapter does not know.
func aFinancialReport() fakemegamarket.FinancialReport {
	return fakemegamarket.FinancialReport{
		Number: "001", Date: "2024-09-11", Seller: "ООО «Продавец»", Contract: contract, PaymentNumber: "5501", PaymentDate: "2024-09-12",
		Paid: "4219.15",
		Rows: []fakemegamarket.FinancialRow{
			{Shipment: "804211150", SellerOrder: "S-1", Kind: "Товары продавцов", Company: "5864.15"},
			{Shipment: "804211150", SellerOrder: "S-1", Kind: "Комиссия за товарную категорию", Seller: "586.42"},
			{Shipment: "804211150", SellerOrder: "S-1", Kind: "Комиссия за доставку до покупателя", Seller: "199"},
			{Shipment: "804211151", Kind: "Товары продавцов", Seller: "1000"},
			{Shipment: "804211152", Kind: "Комиссия за отмену после подтверждения", Seller: "50"},
			{Shipment: "77001", Description: "Претензия №1, тикет №SS-1, заказ №1, лот №1, сумма 200,00", Kind: "Претензия", Seller: "200"},
			{Shipment: "77002", Kind: "Претензия в пользу мерчанта", Company: "300"},
			{Shipment: "804211150", Kind: "Вознаграждение оператора ПЛ", Seller: "58.58"},
			{Kind: "Услуги рекламодателю (ЛКР)", Seller: "120"},
			{Shipment: "804211150", Kind: "Новая услуга Мегамаркета", Seller: "31"},
		},
	}
}

func readReport(t *testing.T, r fakemegamarket.FinancialReport) (marketplace.MoneyDocument, error) {
	t.Helper()

	return megamarket.New(megamarket.Options{}).ReadMoneyFile(r.File())
}

func TestAFinancialReportIsReadIntoOneDocumentOfItsPaymentWithTheMoneyOfEachShipment(t *testing.T) {
	t.Parallel()

	doc, err := readReport(t, aFinancialReport())
	if err != nil {
		t.Fatalf("ReadMoneyFile: %v", err)
	}

	control, sum := int64(421915), int64(586415+30000-58642-19900-100000-5000-20000-5858-12000-3100)
	if doc.Number != contract+" №001 от 2024-09-11" || doc.From != "2024-09-12" || doc.To != "2024-09-12" || doc.Control == nil ||
		*doc.Control != control || doc.Sum == nil || *doc.Sum != sum || doc.Contract != contract || doc.Title != "001" ||
		doc.Issued != "2024-09-11" || !reflect.DeepEqual(doc.Unknown, []string{"Новая услуга Мегамаркета"}) {
		t.Fatalf("the document: %+v (sum %v, control %v), want sum %d and control %d", doc.MoneyDocumentRef, doc.Sum, doc.Control, sum, control)
	}

	rouble := marketplace.Rouble
	wantSales := []marketplace.MoneySale{
		{ByOrder: true, PayoutFrom: reportAmount(586415), Words: "Товары продавцов", Sale: marketplace.Sale{
			Kind: marketplace.SaleSold, Order: "804211150", Currency: rouble,
			Charges: []marketplace.Amount{
				{Kind: "Комиссия за товарную категорию", Kopecks: 58642, Group: marketplace.GroupCommission},
				{Kind: "Комиссия за доставку до покупателя", Kopecks: 19900, Group: marketplace.GroupDelivery},
				{Kind: "Вознаграждение оператора ПЛ", Kopecks: 5858, Group: marketplace.GroupLoyalty},
				{Kind: "Новая услуга Мегамаркета", Kopecks: 3100, Group: marketplace.GroupOther},
			},
		}},
		{ByOrder: true, Words: "Товары продавцов", Sale: marketplace.Sale{
			Kind: marketplace.SaleReturned, Order: "804211151", Currency: rouble, Payout: reportAmount(100000),
		}},
	}

	if !reflect.DeepEqual(doc.Sales, wantSales) {
		t.Fatalf("the money of the shipments:\n%+v\nwant\n%+v", doc.Sales, wantSales)
	}

	wantCharges := []marketplace.MoneyCharge{
		{Kind: "Комиссия за отмену после подтверждения", Group: marketplace.GroupFines, Kopecks: 5000, Day: "2024-09-12", Order: "804211152", Currency: rouble},
		{Kind: "Претензия", Group: marketplace.GroupDeductions, Kopecks: 20000, Day: "2024-09-12", Currency: rouble},
		{Kind: "Претензия в пользу мерчанта", Group: marketplace.GroupDeductions, Kopecks: -30000, Day: "2024-09-12", Currency: rouble},
		{Kind: "Услуги рекламодателю (ЛКР)", Group: marketplace.GroupAdvertising, Kopecks: 12000, Day: "2024-09-12", Currency: rouble},
	}

	if !reflect.DeepEqual(doc.Charges, wantCharges) {
		t.Fatalf("the charges beyond the shipments' goods:\n%+v\nwant\n%+v", doc.Charges, wantCharges)
	}

	again, err := readReport(t, aFinancialReport())
	if err != nil || !reflect.DeepEqual(again, doc) {
		t.Fatalf("the same file read twice is read differently: %v", err)
	}
}

func TestEveryKindOfRowOfMegamarketsKnowledgeBaseIsCountedInItsGroup(t *testing.T) {
	t.Parallel()

	cases := []struct {
		kind  string
		group marketplace.ChargeGroup
	}{
		{"Комиссия за товарную категорию", marketplace.GroupCommission},
		{"Комиссия за обработку платежей", marketplace.GroupCommission},
		{"Комиссия за доставку до покупателя", marketplace.GroupDelivery},
		{"Комиссия за логистику", marketplace.GroupDelivery},
		{"Комиссия за логистику возврата", marketplace.GroupDelivery},
		{"Комиссия за обработку возврата", marketplace.GroupDelivery},
		{"Комиссия за приезд курьера", marketplace.GroupDelivery},
		{"Комиссия за сортировку отправлений", marketplace.GroupDelivery},
		{"Комиссия за отмену до подтверждения", marketplace.GroupFines},
		{"Комиссия за отмену после подтверждения", marketplace.GroupFines},
		{"Комиссия за перенос даты отгрузки, не повлёкший отмену заказа", marketplace.GroupFines},
		{"Комиссия за перенос даты отгрузки, повлёкший отмену заказа", marketplace.GroupFines},
		{"Комиссия за отсутствие ЭДО", marketplace.GroupFines},
		{"Вознаграждение оператора ПЛ", marketplace.GroupLoyalty},
		{"Вознаграждение за предоставление поощрения", marketplace.GroupLoyalty},
		{"Услуги хранения (ФФ)", marketplace.GroupStorage},
		{"Услуги складской обработки (ФФ)", marketplace.GroupAcceptance},
		{"Услуги рекламодателю (ЛКР)", marketplace.GroupAdvertising},
		{"Технические услуги по продвижению карточки товара на сайте", marketplace.GroupAdvertising},
		{"за доставку до покупателя", marketplace.GroupDelivery},
		{"КОМИССИЯ  ЗА  ЛОГИСТИКУ", marketplace.GroupDelivery},
	}

	for _, tc := range cases {
		t.Run(tc.kind, func(t *testing.T) {
			t.Parallel()

			r := aFinancialReport()
			r.Rows = []fakemegamarket.FinancialRow{{Shipment: "900", Kind: tc.kind, Seller: "10"}}
			r.Paid = "-10"

			doc, err := readReport(t, r)
			if err != nil || len(doc.Charges) != 1 || doc.Charges[0].Group != tc.group || doc.Charges[0].Kind != tc.kind ||
				doc.Charges[0].Kopecks != 1000 || len(doc.Unknown) != 0 {
				t.Fatalf("the row %q: %+v, %v", tc.kind, doc.Charges, err)
			}
		})
	}
}

func TestAnAmountWrittenAsTextAndADateWrittenAsTextAreRead(t *testing.T) {
	t.Parallel()

	r := aFinancialReport()
	r.Rows = []fakemegamarket.FinancialRow{{Shipment: "900", Kind: "Товары продавцов", Company: "5 864,15"}}
	r.Paid, r.Date = "5 864,15", "11.09.2024"

	doc, err := readReport(t, r)
	if err != nil || *doc.Sales[0].PayoutFrom != 586415 || *doc.Control != 586415 || doc.Issued != "2024-09-11" {
		t.Fatalf("a report of amounts and a date written as text: %+v, %v", doc, err)
	}
}

func TestAReportThatCannotBeReadWholeIsRefusedNamingWhatIsWrongAndNeverAValue(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		file   func() []byte
		code   string
		params map[string]any
	}{
		{"a file that is no Excel file", func() []byte { return []byte("%PDF-1.4") }, "not_a_report", nil},
		{"an Excel file without the report's title", func() []byte {
			r := aFinancialReport()
			r.Omit = "Финансовый отчет"

			return r.File()
		}, "not_a_report", nil},
		{
			"a column left out", func() []byte { r := aFinancialReport(); r.Omit = "Долг продавца"; return r.File() }, "report_no_column",
			map[string]any{"column": "Долг продавца"},
		},
		{
			"the payment's date left out", func() []byte { r := aFinancialReport(); r.Omit = "Дата п/п"; return r.File() }, "report_no_field",
			map[string]any{"field": "Дата п/п"},
		},
		{
			"the amount paid left out", func() []byte { r := aFinancialReport(); r.Omit = "Перечислено"; return r.File() }, "report_no_field",
			map[string]any{"field": "Перечислено"},
		},
		{"an amount of three decimal places", func() []byte {
			r := aFinancialReport()
			r.Rows[3].Seller = "1000.005"

			return r.File()
		}, "report_bad_amount", map[string]any{"row": 14}},
		{"an amount that is no number", func() []byte {
			r := aFinancialReport()
			r.Rows[0].Company = "пять тысяч"

			return r.File()
		}, "report_bad_amount", map[string]any{"row": 11}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := megamarket.New(megamarket.Options{}).ReadMoneyFile(tc.file())

			var refusal *marketplace.Refusal
			if !errors.As(err, &refusal) || refusal.Code != tc.code || !reflect.DeepEqual(refusal.Params, tc.params) {
				t.Fatalf("the refusal: %v (%+v), want %s %v", err, refusal, tc.code, tc.params)
			}
		})
	}
}

// reportAmount is an amount of a financial report, in kopecks.
func reportAmount(n int64) *int64 { return &n }
