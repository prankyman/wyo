package yandex_test

import (
	"archive/zip"
	"bytes"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/yandex"
)

// zipOf makes the file of a report from sheets: a name and the text of its JSON file.
func zipOf(t *testing.T, sheets ...[2]string) []byte {
	t.Helper()

	var buf bytes.Buffer

	w := zip.NewWriter(&buf)

	for _, s := range sheets {
		f, err := w.Create(s[0])
		if err != nil {
			t.Fatal(err)
		}

		if _, err := f.Write([]byte(s[1])); err != nil {
			t.Fatal(err)
		}
	}

	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	return buf.Bytes()
}

var span = marketplace.MoneyDocumentRef{Number: "2026-10-10..2026-11-18", From: "2026-10-10", To: "2026-11-18"}

func rubles(kopecks int64) *int64 { return &kopecks }

func TestTheRowsOfASheetAreReadByTheNamesOfTheirColumnsInEitherSpelling(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		sheet string
		want  []marketplace.MoneyCharge
	}{
		{
			name:  "camel case names, numbers",
			sheet: `[{"orderId": 55, "shopSku": "A1", "serviceDateTime": "2026-11-03T10:00:00", "servicePrice": 12.5}]`,
			want:  []marketplace.MoneyCharge{{Kind: "delivery", Group: marketplace.GroupDelivery, Kopecks: 1250, Day: "2026-11-03", Order: "55", Product: "A1", Article: "A1", Currency: marketplace.Rouble}},
		},
		{
			name:  "upper case names, amounts as text, a whole number written with a zero decimal",
			sheet: `[{"ORDER_ID": "55.0", "SHOP_SKU": "A1", "SERVICE_DATE_TIME": "03.11.2026 10:00", "SERVICE_PRICE": "12.50"}]`,
			want:  []marketplace.MoneyCharge{{Kind: "delivery", Group: marketplace.GroupDelivery, Kopecks: 1250, Day: "2026-11-03", Order: "55", Product: "A1", Article: "A1", Currency: marketplace.Rouble}},
		},
		{
			name:  "the total amount comes before the price of the service",
			sheet: `[{"totalAmount": "100.00", "servicePrice": "7.00", "serviceDate": "2026-11-04"}]`,
			want:  []marketplace.MoneyCharge{{Kind: "delivery", Group: marketplace.GroupDelivery, Kopecks: 10000, Day: "2026-11-04", Currency: marketplace.Rouble}},
		},
		{
			name:  "the amount of a storage row is in its own column",
			sheet: `{"rows": [{"paidStorage": "12.30", "shopSku": "A1"}], "total": [{"x": 1}]}`,
			want:  []marketplace.MoneyCharge{{Kind: "delivery", Group: marketplace.GroupDelivery, Kopecks: 1230, Day: span.To, Product: "A1", Article: "A1", Currency: marketplace.Rouble}},
		},
		{
			name:  "a row with no amount, an empty one and a zero make no charge",
			sheet: `[{"orderId": 1}, {"servicePrice": ""}, {"servicePrice": null}, {"servicePrice": "0.00"}, {"servicePrice": -3}]`,
			want:  []marketplace.MoneyCharge{{Kind: "delivery", Group: marketplace.GroupDelivery, Kopecks: -300, Day: span.To, Currency: marketplace.Rouble}},
		},
		{
			name:  "a day that is none of the forms is the last day of the document",
			sheet: `[{"servicePrice": 1, "serviceDate": "yesterday"}]`,
			want:  []marketplace.MoneyCharge{{Kind: "delivery", Group: marketplace.GroupDelivery, Kopecks: 100, Day: span.To, Currency: marketplace.Rouble}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			doc, err := yandex.DocumentOf(zipOf(t, [2]string{"delivery.json", tc.sheet}), span)
			if err != nil || !reflect.DeepEqual(doc.Charges, tc.want) || len(doc.Sales) != 0 {
				t.Fatalf("the document is %+v, %v; want the charges %+v and no sale", doc, err, tc.want)
			}
		})
	}
}

func TestARowOfASheetOfAdvertisingKeepsItsCampaignAndThePartPaidWithBonuses(t *testing.T) {
	t.Parallel()

	file := zipOf(t,
		[2]string{"shelf.json", `[{"CAMPAIGN_ID": 9001, "CAMPAIGN_NAME": "Полка осени", "SERVICE_DATE": "2026-11-05", "BONUS_PAID": "40.00",
			"SERVICE_PRICE": "250.00"}]`},
		[2]string{"boost.json", `[{"ORDER_ID": 77, "SHOP_SKU": "A1", "SERVICE_DATE": "2026-11-06", "BONUS_PAID": 0, "SERVICE_PRICE": 30}]`},
	)

	doc, err := yandex.DocumentOf(file, span)

	// The sheets are read in the order of their names.
	want := []marketplace.MoneyCharge{
		{
			Kind: "boost", Group: marketplace.GroupAdvertising, Kopecks: 3000, Day: "2026-11-06", Order: "77", Product: "A1", Article: "A1",
			Currency: marketplace.Rouble,
		},
		{
			Kind: "shelf", Group: marketplace.GroupAdvertising, Kopecks: 25000, Bonus: 4000, Day: "2026-11-05", Campaign: "9001",
			CampaignName: "Полка осени", Currency: marketplace.Rouble,
		},
	}
	if err != nil || !reflect.DeepEqual(doc.Charges, want) {
		t.Fatalf("the charges %+v, %v\nwant %+v", doc.Charges, err, want)
	}

	if _, err := yandex.DocumentOf(zipOf(t, [2]string{"shelf.json", `[{"SERVICE_PRICE": 1, "BONUS_PAID": "много"}]`}), span); err == nil {
		t.Fatal("a sheet whose bonuses are no amount was read")
	}
}

func TestASaleIsMadeOnlyOfTheSheetsOfTheCommissionOnceForOneOrderAndProduct(t *testing.T) {
	t.Parallel()

	file := zipOf(t,
		[2]string{"placement.json", `[{"orderId": 9, "shopSku": "A1", "count": 3, "price": "10.00", "totalAmount": "5.00", "qualityIndexAmount": "0.40"}]`},
		[2]string{"sale_commission.json", `[{"ORDER_NUMBER": "9", "SKU": "A1", "count": 3, "price": "99.00", "fullPrice": "2.00"}]`},
		// A delivery is booked for an order that was returned too: it is a charge, never a sale.
		[2]string{"delivery.json", `[{"orderId": 8, "shopSku": "B2", "count": 1, "price": "50.00", "servicePrice": "4.00"}]`},
	)

	doc, err := yandex.DocumentOf(file, span)
	if err != nil {
		t.Fatalf("DocumentOf: %v", err)
	}

	want := marketplace.MoneySale{Sale: marketplace.Sale{
		Number: "9/A1", Kind: marketplace.SaleSold, Order: "9", Product: "A1", Article: "A1", Units: 3, Revenue: rubles(3000), PayoutWorkedOut: true,
		Currency: marketplace.Rouble,
		Shown:    []marketplace.Amount{{Kind: "violations", Kopecks: 40}},
	}}

	if len(doc.Sales) != 1 || !reflect.DeepEqual(doc.Sales[0], want) {
		t.Fatalf("the sales are %+v, want the one %+v: the first row that gives the price and the units", doc.Sales, want)
	}

	if len(doc.Charges) != 3 {
		t.Fatalf("the charges are %+v, want one for each row with an amount", doc.Charges)
	}
}

func TestASheetThatIsNotKnownIsAChargeOfTheGroupOtherAndAFileThatIsNotASheetIsLeftAlone(t *testing.T) {
	t.Parallel()

	file := zipOf(t,
		[2]string{"folder/brand_new_sheet.json", `[{"servicePrice": "1.00", "someNewColumn": 5}]`},
		[2]string{"readme.txt", `not json`},
		[2]string{"paid_storage_after_01-09-26.json", `[{"paidStorage": "2.00"}]`},
	)

	doc, err := yandex.DocumentOf(file, span)
	if err != nil {
		t.Fatalf("DocumentOf: %v", err)
	}

	got := map[string]marketplace.ChargeGroup{}
	for _, c := range doc.Charges {
		got[c.Kind] = c.Group
	}

	want := map[string]marketplace.ChargeGroup{"brand_new_sheet": marketplace.GroupOther, "paid_storage_after_01-09-26": marketplace.GroupStorage}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("the groups are %v, want %v", got, want)
	}
}

func TestAFileThatCannotBeReadIsRefusedNamingTheSheetAndNeverTheValue(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		file  []byte
		sheet string
	}{
		{name: "not a ZIP", file: []byte("PK nothing"), sheet: ""},
		{name: "a sheet that is not JSON", file: zipOf(t, [2]string{"delivery.json", `{"servicePrice": `}), sheet: "delivery"},
		{name: "a sheet that is a number", file: zipOf(t, [2]string{"delivery.json", `5`}), sheet: "delivery"},
		{name: "an amount with a comma", file: zipOf(t, [2]string{"delivery.json", `[{"servicePrice": "12,5"}]`}), sheet: "delivery"},
		{name: "an amount with an exponent", file: zipOf(t, [2]string{"delivery.json", `[{"servicePrice": 1e2}]`}), sheet: "delivery"},
		{name: "an amount of a third decimal place", file: zipOf(t, [2]string{"delivery.json", `[{"servicePrice": "1.005"}]`}), sheet: "delivery"},
		{name: "a price that is none", file: zipOf(t, [2]string{"placement.json", `[{"orderId": 1, "shopSku": "A", "price": "abc"}]`}), sheet: "placement"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := yandex.DocumentOf(tc.file, span)

			refusal := refusalOfMoney(t, err, "report_unreadable")
			if refusal.Params["sheet"] != tc.sheet || strings.Contains(refusal.Error(), "12,5") {
				t.Fatalf("the refusal %+v names the sheet %q and no value", refusal, tc.sheet)
			}
		})
	}
}

func TestEverySheetOfTheReportHasItsGroup(t *testing.T) {
	t.Parallel()

	cases := map[string]marketplace.ChargeGroup{
		"placement": marketplace.GroupCommission, "sale_commission": marketplace.GroupCommission, "payment_transfer": marketplace.GroupCommission,
		"delivery": marketplace.GroupDelivery, "crossregional_delivery": marketplace.GroupDelivery, "order_processing": marketplace.GroupDelivery,
		"storage_of_returns": marketplace.GroupStorage, "paid_storage_before_01-09-26": marketplace.GroupStorage,
		"goods_acceptance": marketplace.GroupAcceptance, "loyalty_and_reviews": marketplace.GroupLoyalty,
		"business_subscription": marketplace.GroupOther, "a_sheet_of_tomorrow": marketplace.GroupOther,
	}

	// The sheets of advertising (Plan 12, section D; YSM B1): the boost paid for by sales, and the campaigns.
	for _, sheet := range []string{
		"boost", "shelf", "cpm-boost", "product-banners", "banners", "pushes", "popups", "mailing", "web", "tv", "yandex-market", "pads",
	} {
		cases[sheet] = marketplace.GroupAdvertising
	}

	for sheet, want := range cases {
		if got := yandex.SheetGroup(sheet); got != want {
			t.Errorf("the sheet %s is of the group %q, want %q", sheet, got, want)
		}
	}
}

func TestTheWaitBeforeALookAtAReportIsWhatItSaysItTakesWithinTwoSecondsAndAMinute(t *testing.T) {
	t.Parallel()

	for ms, want := range map[int64]time.Duration{0: 2 * time.Second, 5000: 5 * time.Second, 3_600_000: time.Minute, -4: 2 * time.Second} {
		if got := yandex.PollWait(ms); got != want {
			t.Errorf("a report that says %d ms is waited %v, want %v", ms, got, want)
		}
	}
}

func TestTheDescriptionNamesEveryKindOfAdvertisingItsMoneyDocumentHolds(t *testing.T) {
	t.Parallel()

	ads := yandex.New(yandex.Options{}).Describe().Advertising
	if !ads.InMoneyDocument || len(ads.Kinds) != 13 || ads.Second.Has() {
		t.Fatalf("the advertising of the description %+v: twelve sheets and the boost of a sale, in the money document", ads)
	}

	for _, kind := range ads.Kinds {
		if yandex.SheetGroup(kind) != marketplace.GroupAdvertising && yandex.CommissionGroup(kind) != marketplace.GroupAdvertising {
			t.Errorf("the kind %s is named as advertising, yet read under another group", kind)
		}
	}
}
