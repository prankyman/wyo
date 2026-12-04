package sync_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
	fakemegamarket "github.com/prankyman/wyo/internal/fakes/megamarket"
	"github.com/prankyman/wyo/internal/marketplace/megamarket"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// TestALoadedMoneyFileCallsNoMarketplace proves rules R3 and R4 for a financial report the owner loads (Plan 16, section I): the
// wyo server reads the file's bytes and nothing else, sends no request to Мегамаркет or anywhere, and writes none of the file's
// contents to a log line or to the journal — the journal says only «загружен отчёт № …» with its number.
func TestALoadedMoneyFileCallsNoMarketplace(t *testing.T) {
	t.Parallel()

	var watch *watching

	kit := synckit.NewInProcess(t, func(clk *clock.Fixed) http.Handler {
		watch = &watching{next: fakemegamarket.New(fakemegamarket.Options{Clock: clk, Delay: fakekit.ClockDelayer{Clock: clk}}).Handler()}

		return watch
	})

	adapter := megamarket.New(megamarket.Options{TestBase: kit.URL, Clock: kit.Clock, Wait: fakekit.ClockDelayer{Clock: kit.Clock}.Wait})
	engine, _ := kit.Engine(t, adapter)
	account, _ := megamarketAccount(t, kit, adapter, "file")
	before := len(kit.Rows(t))

	report := fakemegamarket.FinancialReport{
		Number: "001", Date: "2024-09-11", Seller: "ООО «Тайный продавец»", Contract: "Договор оферта с ООО (№ 98765 от 12.01.2017)",
		PaymentNumber: "55012", PaymentDate: "2024-09-12", Paid: "5664.15",
		Rows: []fakemegamarket.FinancialRow{
			{Shipment: "804211150", SellerOrder: "SELLER-ORDER-31", Kind: "Товары продавцов", Company: "5864.15"},
			{Description: "Претензия №1, тикет №SS-1, заказ №1, лот №1, сумма 200,00", Shipment: "77001", Kind: "Претензия", Seller: "200"},
		},
	}

	loaded, err := engine.LoadMoneyFile(t.Context(), account.ID, report.File())
	if err != nil {
		t.Fatalf("LoadMoneyFile: %v", err)
	}

	if loaded.Outcome.Orders != 1 || watch.requests != 0 {
		t.Fatalf("the loading named %d orders and sent %d requests, want 1 order and none", loaded.Outcome.Orders, watch.requests)
	}

	rows := kit.Rows(t)[before:]
	if len(rows) != 1 || rows[0].ErrorText != "загружен отчёт № 001 от 11.09.2024" {
		t.Fatalf("the journal's rows of the loading: %+v, want only «загружен отчёт № 001 от 11.09.2024»", rows)
	}

	logged := kit.Logs.String()
	for _, value := range []string{"Тайный продавец", "98765", "55012", "5864.15", "5664.15", "SELLER-ORDER-31", "SS-1", "804211150"} {
		if strings.Contains(logged, value) || strings.Contains(rows[0].ErrorText+rows[0].Path, value) {
			t.Fatalf("a value of the file, %q, reached the log or the journal:\n%s", value, logged)
		}
	}
}
