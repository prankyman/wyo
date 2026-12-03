package sales_test

import (
	"reflect"
	"testing"

	"github.com/prankyman/wyo/internal/sales"
	"github.com/prankyman/wyo/internal/store"
)

func n(v int64) *int64 { return &v }

// aPeriodOfStatistics is aPeriodOfCampaigns with the statistics the marketplaces gave (Plan 13, section I): account 1 by
// product — the cards 100 and 200 in campaign 501, the card 300 of two sizes in campaign 502, and orders of the card 100 that no
// campaign names —; account 2 by campaign, with a row of a product beside its campaign's own.
func aPeriodOfStatistics() (sales.Data, []store.AdvertisingCampaign) {
	d, names := aPeriodOfCampaigns()

	d.Products = append(d.Products,
		store.Product{AccountID: 1, Number: "c3", Card: "300", Size: "S", Barcodes: []string{"4603"}},
		store.Product{AccountID: 1, Number: "c4", Card: "300", Size: "M", Barcodes: []string{"4604"}},
	)

	d.Stats = []store.AdvertisingStat{
		{AccountID: 1, Campaign: "501", Day: "2026-11-20", Card: "100", Shows: n(1000), Clicks: n(50), Orders: n(5), OrderSum: n(500000), Currency: "RUB"},
		{AccountID: 1, Campaign: "501", Day: "2026-11-21", Card: "200", Shows: n(400), Clicks: n(10), Currency: "RUB"},
		{AccountID: 1, Campaign: "502", Day: "2026-11-20", Card: "300", Shows: n(700)},
		{AccountID: 1, Day: "2026-11-20", Card: "100", Orders: n(2)},
		{AccountID: 2, Campaign: "77", Day: "2026-11-20", DayTo: "2026-11-21", Shows: n(3000), Clicks: n(90), Currency: "RUB"},
		{AccountID: 2, Campaign: "77", Day: "2026-11-20", Article: "X", Shows: n(2500), Currency: "RUB"},
		{AccountID: 2, Campaign: "88", Day: "2026-11-21", Shows: n(60), Currency: "RUB"},
		{AccountID: 3, Campaign: "90", Day: "2026-11-21", Shows: n(800), Clicks: n(8), Currency: "RUB"},
	}

	// Account 3 holds its advertising in its money documents, its campaign 90 a row of the document's kind «shelf».
	d.Accounts = append(d.Accounts, store.Account{ID: 3, Marketplace: "docs"})
	d.Charges = append(d.Charges, store.Charge{
		AccountID: 3, Day: "2026-11-21", Kind: "shelf", Group: "advertising", Campaign: "90", Amount: 3000, Currency: "RUB",
	})

	return d, names
}

// TestTheCampaignsCarryTheStatisticsAsTheMarketplacesGaveThemNeverWorkedOut: a campaign's statistics are its own rows when the
// marketplace gives the campaign's totals, else the sum of its products' rows; a number no row gives stays empty; a row that names
// no campaign is in no campaign of the list; a campaign of a money document is found whatever its kind, and a campaign that
// billed nothing in the period is listed with its statistics.
func TestTheCampaignsCarryTheStatisticsAsTheMarketplacesGaveThemNeverWorkedOut(t *testing.T) {
	t.Parallel()

	d, names := aPeriodOfStatistics()

	got := map[string]sales.AdvertisingStats{}
	for _, row := range sales.Campaigns(d, names, 0, "") {
		got[row.Number+" "+row.Currency] = row.Stats
	}

	want := map[string]sales.AdvertisingStats{
		"77 RUB":  {Shows: n(3000), Clicks: n(90)},
		"77 KZT":  {},
		"501 RUB": {Shows: n(1400), Clicks: n(60), Orders: n(5), OrderSum: n(500000)},
		"502 RUB": {Shows: n(700)},
		"88 RUB":  {Shows: n(60)},
		"90 RUB":  {Shows: n(800), Clicks: n(8)},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("the statistics of the campaigns\n got %+v\nwant %+v", got, want)
	}
}

// TestTheStatisticsOfAProductAreItsRowsAndACardOfSeveralSizesIsCountedWholeAndSaysSo: a product's campaigns carry only the rows
// tied to it, a row of no campaign goes to its account's row of no campaign, and a row that names only a card of several sizes is
// counted whole — never split by size — and marked so.
func TestTheStatisticsOfAProductAreItsRowsAndACardOfSeveralSizesIsCountedWholeAndSaysSo(t *testing.T) {
	t.Parallel()

	d, names := aPeriodOfStatistics()

	want := []sales.CampaignRow{
		{
			Account: 1, Number: "501", Name: "Осень", Kind: "auction", Currency: "RUB", Billed: 15000, Bonus: 2000, Attributed: 6000,
			Stats: sales.AdvertisingStats{Shows: n(1000), Clicks: n(50), Orders: n(5), OrderSum: n(500000)},
		},
		{Account: 1, Stats: sales.AdvertisingStats{Orders: n(2)}},
	}
	if got := sales.Campaigns(d, names, 0, "b:4601"); !reflect.DeepEqual(got, want) {
		t.Fatalf("the campaigns of the card 100\n got %+v\nwant %+v", got, want)
	}

	want = []sales.CampaignRow{{Account: 1, Number: "502", Currency: "RUB", Billed: 4000, Stats: sales.AdvertisingStats{Shows: n(700), WholeCard: true}}}
	if got := sales.Campaigns(d, names, 0, "b:4603"); !reflect.DeepEqual(got, want) {
		t.Fatalf("the campaigns of a size of the card 300\n got %+v\nwant %+v", got, want)
	}
}
