package sales_test

import (
	"reflect"
	"testing"

	"github.com/prankyman/wyo/internal/profit"
	"github.com/prankyman/wyo/internal/sales"
	"github.com/prankyman/wyo/internal/store"
)

// aPeriodOfCampaigns is two accounts: «apart» reads its campaigns apart from its money documents, «docs» holds them in them.
func aPeriodOfCampaigns() (sales.Data, []store.AdvertisingCampaign) {
	spend := func(account int64, role, campaign string, amount, bonus int64, card, currency string) store.AdvertisingSpend {
		return store.AdvertisingSpend{
			AccountID: account, Role: role, Campaign: campaign, Day: "2026-11-20", Amount: amount, Bonus: bonus, Card: card, Currency: currency,
		}
	}

	d := sales.Data{
		Accounts: []store.Account{{ID: 1, Marketplace: "apart"}, {ID: 2, Marketplace: "docs"}},
		Products: []store.Product{
			{AccountID: 1, Number: "c1", Card: "100", Barcodes: []string{"4601"}},
			{AccountID: 1, Number: "c2", Card: "200", Barcodes: []string{"4602"}},
		},
		Advertising: []store.AdvertisingSpend{
			spend(1, "billed", "501", 10000, 2000, "", "RUB"),
			spend(1, "billed", "501", 5000, 0, "", "RUB"),
			spend(1, "attributed", "501", 6000, 0, "100", "RUB"),
			spend(1, "attributed", "501", 3000, 0, "200", "RUB"),
			spend(1, "billed", "502", 4000, 0, "", "RUB"),
			spend(2, "billed", "77", 20000, 0, "", "RUB"),
			spend(2, "billed", "77", 900, 0, "", "KZT"),
		},
		Rules: map[string]sales.AdvertisingRule{"docs": {InMoneyDocument: true}},
	}

	names := []store.AdvertisingCampaign{
		{AccountID: 1, Number: "501", Name: "Осень", Kind: "auction"},
		{AccountID: 2, Number: "77", Name: "Полка", Kind: "shelf"},
	}

	return d, names
}

func TestTheCampaignsOfAPeriodSumTheirSpendByAccountCampaignAndCurrencyLargestBillFirst(t *testing.T) {
	t.Parallel()

	d, names := aPeriodOfCampaigns()

	want := []sales.CampaignRow{
		{Account: 2, Number: "77", Name: "Полка", Kind: "shelf", Currency: "RUB", Beside: true, Billed: 20000},
		{Account: 1, Number: "501", Name: "Осень", Kind: "auction", Currency: "RUB", Billed: 15000, Bonus: 2000, Attributed: 9000},
		{Account: 1, Number: "502", Currency: "RUB", Billed: 4000},
		{Account: 2, Number: "77", Name: "Полка", Kind: "shelf", Currency: "KZT", Beside: true, Billed: 900},
	}
	if got := sales.Campaigns(d, names, 0, ""); !reflect.DeepEqual(got, want) {
		t.Fatalf("campaigns\n got %+v\nwant %+v", got, want)
	}

	if got := sales.Campaigns(d, names, 1, ""); len(got) != 2 || got[0].Number != "501" || got[1].Number != "502" {
		t.Fatalf("the campaigns of account 1: %+v", got)
	}
}

func TestTheCampaignsOfAProductAreTheOnesThatSpentOnItWithOnlyItsPartAttributed(t *testing.T) {
	t.Parallel()

	d, names := aPeriodOfCampaigns()

	want := []sales.CampaignRow{{Account: 1, Number: "501", Name: "Осень", Kind: "auction", Currency: "RUB", Billed: 15000, Bonus: 2000, Attributed: 6000}}
	if got := sales.Campaigns(d, names, 0, "b:4601"); !reflect.DeepEqual(got, want) {
		t.Fatalf("the campaigns of the product\n got %+v\nwant %+v", got, want)
	}

	if got := sales.Campaigns(d, names, 0, "b:9999"); len(got) != 0 {
		t.Fatalf("the campaigns of a product nothing spent on: %+v", got)
	}
}

func TestAChargeOfASaleWhoseKindIsAdvertisingIsCountedUnderAdvertising(t *testing.T) {
	t.Parallel()

	revenue, payout := int64(100000), int64(80000)
	d := sales.Data{
		Accounts: []store.Account{{ID: 1, Marketplace: "docs"}},
		Records: []store.Sale{{
			AccountID: 1, Kind: profit.Sold, Order: "o1", Product: "c1", Units: 1, Day: "2026-11-20", Revenue: &revenue, Payout: &payout,
			Currency: "RUB", Charges: []store.SaleAmount{{Kind: "boost", Amount: 2500, Group: "other"}, {Kind: "fee", Amount: 1000, Group: "commission"}},
		}},
		Rules: map[string]sales.AdvertisingRule{"docs": {InMoneyDocument: true, Kinds: []string{"boost"}}},
	}

	got := sales.Count(d).Result.Marketplaces["docs"]
	if got.Advertising.Spent != 2500 || len(got.Charges) != 2 || got.Charges[0].Group != "advertising" && got.Charges[1].Group != "advertising" {
		t.Fatalf("the marketplace's charges %+v, advertising %+v", got.Charges, got.Advertising)
	}
}

func TestTheCampaignsOfAMoneyDocumentAreListedByCampaignAndTheBoostOfSalesByItsKind(t *testing.T) {
	t.Parallel()

	revenue, payout := int64(100000), int64(80000)
	d := sales.Data{
		Accounts: []store.Account{{ID: 3, Marketplace: "docs"}},
		Products: []store.Product{{AccountID: 3, Number: "A1", Article: "A1", Barcodes: []string{"4603"}}},
		Records: []store.Sale{{
			AccountID: 3, Kind: profit.Sold, Order: "77", Product: "A1", Article: "A1", Units: 1, Day: "2026-11-06", Revenue: &revenue,
			Payout: &payout, Currency: "RUB", Charges: []store.SaleAmount{{Kind: "boost", Amount: 3000, Group: "other"}},
		}},
		Charges: []store.Charge{
			{
				AccountID: 3, Kind: "shelf", Group: "advertising", Amount: 25000, Bonus: 4000, Day: "2026-11-05", Campaign: "9001",
				CampaignName: "Полка осени", Currency: "RUB",
			},
			{AccountID: 3, Kind: "shelf", Group: "advertising", Amount: 5000, Day: "2026-11-06", Campaign: "9001", CampaignName: "Полка осени", Currency: "RUB"},
			{AccountID: 3, Kind: "Штраф", Group: "fines", Amount: 500, Day: "2026-11-06", Currency: "RUB"},
		},
		Rules: map[string]sales.AdvertisingRule{"docs": {InMoneyDocument: true, Kinds: []string{"boost", "shelf"}}},
	}

	want := []sales.CampaignRow{
		{Account: 3, Number: "9001", Name: "Полка осени", Kind: "shelf", Currency: "RUB", Billed: 30000, Bonus: 4000},
		{Account: 3, Kind: "boost", Currency: "RUB", Billed: 3000, Attributed: 3000},
	}
	if got := sales.Campaigns(d, nil, 0, ""); !reflect.DeepEqual(got, want) {
		t.Fatalf("campaigns\n got %+v\nwant %+v", got, want)
	}

	if got := sales.Campaigns(d, nil, 0, "b:4603"); len(got) != 1 || got[0].Kind != "boost" || got[0].Attributed != 3000 {
		t.Fatalf("the campaigns of the product: %+v", got)
	}
}
