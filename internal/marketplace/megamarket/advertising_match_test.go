package megamarket_test

import (
	"testing"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/sales"
	"github.com/prankyman/wyo/internal/store"
)

// TestAProductOfTheReportIsFoundByItsGoodsIdFirstAndByItsOfferIdAfterAndAnUnknownOneIsNoProductOfTheCatalogue proves what the wyo
// server's own matching of the advertising does with the one number «ID товара из объявления» gives (MMC J18: Мегамаркет does not say
// whether it is the card's number or the seller's article): the adapter gives it as both, and the catalogue finds the product by the
// card's number first and by the article after.
func TestAProductOfTheReportIsFoundByItsGoodsIdFirstAndByItsOfferIdAfterAndAnUnknownOneIsNoProductOfTheCatalogue(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t)
	// A card whose article is the number of another card (ART-1 is the card 1001): the number 1001 names the card 1001 first.
	r.addCard(t, key, card("1001", 2002, "Чашка", "4600009"))

	r.campaigns(t, key, map[string]any{"rows": []map[string]any{
		adsRow(adsDay, "5001", "7001", "1001", "", nil),
		adsRow(adsDay, "5001", "7002", "ART-2", "", nil),
		adsRow(adsDay, "5001", "7003", "9999", "", nil),
		adsRow(adsDay, "5001", "7004", "2002", "", nil),
	}})

	conn := r.conn(t, key)

	var products []store.Product

	for mark, done := "", false; !done; {
		page, err := r.adapter.Products(t.Context(), conn, mark)
		if err != nil {
			t.Fatalf("Products: %v", err)
		}

		for _, p := range page.Products {
			products = append(products, store.Product{AccountID: 1, Number: p.Number, Card: p.Card, Article: p.Article, Name: p.Name, Barcodes: p.Barcodes})
		}

		mark, done = page.Mark, page.Done
	}

	window, err := r.adapter.Advertising(t.Context(), conn, adsDay, adsDay)
	if err != nil {
		t.Fatalf("Advertising: %v", err)
	}

	catalogue := sales.NewCatalogue(products)

	found := map[string]string{}

	for _, s := range window.Spend {
		if s.Role == marketplace.SpendAttributed {
			found[s.Card] = catalogue.FindNumbers(1, s.Product, s.Card, s.Size, s.Barcode, s.Article)
		}
	}

	want := map[string]string{
		// 1001 is the goodsId of ART-1 and the offerId of the card «Чашка»: the goodsId is tried first.
		"1001": "b:4600001",
		// ART-2 is no goodsId of any card, and the offerId of the second.
		"ART-2": "b:4600002",
		// 2002 is the goodsId of «Чашка», whose own article is 1001.
		"2002": "b:4600009",
		// 9999 is neither: the catalogue has no such product and the matching names it by the number alone.
		"9999": "a:9999",
	}

	for number, id := range want {
		if found[number] != id {
			t.Errorf("the number %s is found as %q, want %q", number, found[number], id)
		}
	}

	if _, known := catalogue.Product(found["9999"]); known {
		t.Errorf("the number 9999 names the catalogue's product %q", found["9999"])
	}
}
