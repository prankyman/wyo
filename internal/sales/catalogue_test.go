package sales_test

import (
	"reflect"
	"testing"

	"github.com/prankyman/wyo/internal/sales"
	"github.com/prankyman/wyo/internal/store"
)

// products are the catalogues of three accounts: a shirt at Wildberries (account 1, two sizes of one card) that shares its
// barcode with the shirt at Ozon (account 2), a cap without barcodes at Яндекс Маркет (account 3), and a scarf.
func products() []store.Product {
	return []store.Product{
		{AccountID: 1, Number: "c1", Card: "100", Size: "M", Article: "SHIRT", Name: "Рубашка", Barcodes: []string{"4602", "4601"}},
		{AccountID: 1, Number: "c2", Card: "100", Size: "L", Article: "SHIRT", Name: "Рубашка", Barcodes: []string{"4603"}},
		{AccountID: 2, Number: "777", Article: "shirt-oz", Name: "Рубашка Ozon", Barcodes: []string{"4601"}},
		{AccountID: 3, Number: "CAP-1", Article: " Cap ", Name: "Кепка"},
		{AccountID: 3, Number: "SCARF", Article: "SCARF", Name: "Шарф", Barcodes: []string{"4700"}},
	}
}

func TestEveryRecordIsNamedByItsMatchedProductWhateverNumbersItGives(t *testing.T) {
	t.Parallel()

	c := sales.NewCatalogue(products())

	cases := []struct {
		name string
		sale store.Sale
		want string
	}{
		{name: "by the product's own number", sale: store.Sale{AccountID: 2, Product: "777"}, want: "b:4601"},
		{name: "by a barcode", sale: store.Sale{AccountID: 1, Barcode: "4602"}, want: "b:4601"},
		{name: "by the card and the size", sale: store.Sale{AccountID: 1, Card: "100", Size: "L"}, want: "b:4603"},
		{name: "by the article of a product without barcodes", sale: store.Sale{AccountID: 3, Article: "CAP"}, want: "a:cap"},
		{name: "a barcode the catalogue lacks", sale: store.Sale{AccountID: 1, Barcode: "4999", Article: "NEW"}, want: "b:4999"},
		{name: "an article the catalogue lacks", sale: store.Sale{AccountID: 1, Article: " New "}, want: "a:new"},
		{name: "only the marketplace's number", sale: store.Sale{AccountID: 1, Product: "x9"}, want: "n:1/x9"},
	}

	for _, tc := range cases {
		if got := c.Find(tc.sale); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}

	shirt, ok := c.Product("b:4601")
	if !ok || !reflect.DeepEqual(shirt.Barcodes, []string{"4601", "4602"}) || shirt.Article != "SHIRT" || shirt.Name != "Рубашка" ||
		len(shirt.Members) != 2 || !reflect.DeepEqual(shirt.Keys, []sales.Key{{Kind: sales.ByBarcode, Value: "4601"}, {Kind: sales.ByBarcode, Value: "4602"}}) {
		t.Fatalf("the shirt: %+v, %v", shirt, ok)
	}

	if cap, ok := c.Product("a:cap"); !ok || !reflect.DeepEqual(cap.Keys, []sales.Key{{Kind: sales.ByArticle, Value: "cap"}}) {
		t.Fatalf("the cap: %+v, %v", cap, ok)
	}

	if len(c.Products()) != 4 {
		t.Fatalf("%d products, want the shirt of M, the shirt of L, the cap and the scarf", len(c.Products()))
	}
}

func TestARowOfAFileFindsItsProductByItsBarcodesElseByItsArticle(t *testing.T) {
	t.Parallel()

	c := sales.NewCatalogue(products())

	cases := []struct {
		name     string
		barcodes []string
		article  string
		want     string
		err      error
	}{
		{name: "one barcode", barcodes: []string{"4602"}, want: "b:4601"},
		{name: "barcodes of one product and one unknown", barcodes: []string{"4601", "0000"}, want: "b:4601"},
		{name: "an article", article: "scarf", want: "b:4700"},
		{name: "not found", barcodes: []string{"0000"}, err: sales.ErrNoProduct},
		{name: "two products", barcodes: []string{"4601", "4700"}, err: sales.ErrTwoProducts},
		{name: "an article of two products", article: "SHIRT", err: sales.ErrTwoProducts},
		{name: "nothing", err: sales.ErrNoProduct},
	}

	for _, tc := range cases {
		got, err := c.ByRow(tc.barcodes, tc.article)
		if got != tc.want || err != tc.err { //nolint:errorlint // the errors are the package's own values, returned as they are
			t.Errorf("%s: %q, %v; want %q, %v", tc.name, got, err, tc.want, tc.err)
		}
	}
}

// TestAnAmountThatNamesOnlyACardIsTheCardsOneProduct: Wildberries' advertising statistics name a product by its card alone
// (`nmId`, Plan 12, section B), never by its size, barcode or article. Such an amount is the product of its card when that card has
// one product at its account; a card of several sizes, of another account or one the catalogue lacks names no product, and the
// amount stays no product's — never a product made up from an empty number.
func TestAnAmountThatNamesOnlyACardIsTheCardsOneProduct(t *testing.T) {
	t.Parallel()

	c := sales.NewCatalogue(append(products(),
		store.Product{AccountID: 1, Number: "d1", Card: "200", Size: "42", Article: "DRESS", Name: "Платье", Barcodes: []string{"4610"}}))

	cases := []struct {
		name       string
		account    int64
		card, size string
		want       string
	}{
		{name: "a card of one size", account: 1, card: "200", want: "b:4610"},
		{name: "a card and its size", account: 1, card: "100", size: "L", want: "b:4603"},
		{name: "a card of two sizes", account: 1, card: "100", want: ""},
		{name: "a card of another account", account: 2, card: "200", want: ""},
		{name: "a card the catalogue lacks", account: 1, card: "999", want: ""},
	}

	for _, tc := range cases {
		if got := c.FindNumbers(tc.account, "", tc.card, tc.size, "", ""); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}
