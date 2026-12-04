package megamarket_test

import (
	"strconv"
	"testing"

	fakemegamarket "github.com/prankyman/wyo/internal/fakes/megamarket"
	"github.com/prankyman/wyo/internal/marketplace/contracttest"
)

// moneyFileFixture gives the files of the part of Plan 16 the contract suite drives (section C), each made by the fake's maker of
// financial reports: the goods' money of each order sold with its commission, a claim, and the goods of a shipment of another shop.
func (r *rig) moneyFileFixture() contracttest.MoneyFileFixture {
	return contracttest.MoneyFileFixture{
		File: func(_ *testing.T, _ map[string]string, orders []string, agrees bool) ([]byte, string) {
			foreign := strconv.FormatInt(900000000+r.keys.Add(1), 10)
			report := fakemegamarket.FinancialReport{
				Number: "001", Date: "2024-09-11", Seller: "ООО «Продавец»", Contract: "Договор оферта (№ 1 от 01.01.2024)",
				PaymentNumber: "1", PaymentDate: "2024-09-12",
				Rows: []fakemegamarket.FinancialRow{
					{Shipment: foreign, Kind: "Товары продавцов", Company: "1000"},
					{Shipment: "77001", Kind: "Претензия", Seller: "100"},
				},
			}

			paid := int64(1000 - 100)

			for _, order := range orders {
				report.Rows = append(report.Rows,
					fakemegamarket.FinancialRow{Shipment: order, Kind: "Товары продавцов", Company: "500"},
					fakemegamarket.FinancialRow{Shipment: order, Kind: "Комиссия за товарную категорию", Seller: "50"},
				)
				paid += 500 - 50
			}

			if !agrees {
				paid++
			}

			report.Paid = strconv.FormatInt(paid, 10)

			return report.File(), foreign
		},
		Broken: func(*testing.T) map[string][]byte {
			made := func(omit, amount string) []byte {
				return fakemegamarket.FinancialReport{
					Number: "001", Date: "2024-09-11", Contract: "Договор", PaymentDate: "2024-09-12", Paid: "0", Omit: omit,
					Rows: []fakemegamarket.FinancialRow{{Shipment: "1", Kind: "Претензия", Seller: amount}},
				}.File()
			}

			return map[string][]byte{
				"not_a_report":      []byte("%PDF-1.4"),
				"report_no_column":  made("Долг продавца", "1"),
				"report_no_field":   made("Дата п/п", "1"),
				"report_bad_amount": made("", "1.005"),
			}
		},
	}
}
