package stock_test

import (
	"reflect"
	"strconv"
	"testing"

	"github.com/prankyman/wyo/internal/stock"
	"github.com/prankyman/wyo/internal/store"
)

func product(account int64, number, article string, barcodes ...string) store.Product {
	return store.Product{AccountID: account, Number: number, Article: article, Barcodes: barcodes}
}

// numbers gives each group as the account/number pairs of its products.
func numbers(groups [][]store.Product) [][]string {
	out := make([][]string, 0, len(groups))
	for _, g := range groups {
		var names []string
		for _, p := range g {
			names = append(names, strconv.FormatInt(p.AccountID, 10)+"/"+p.Number)
		}

		out = append(out, names)
	}

	return out
}

func TestTheOneMatchingRuleJoinsProductsByABarcodeThenByTheArticleOfAProductWithoutBarcodes(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		products []store.Product
		want     [][]string
	}{
		{
			name:     "a shared barcode joins two marketplaces",
			products: []store.Product{product(1, "11", "SHIRT-M", "4601"), product(2, "ozon-7", "shirt-m", "4601", "4602")},
			want:     [][]string{{"1/11", "2/ozon-7"}},
		},
		{
			name: "the sizes of one card share the article and keep their own barcodes: two products",
			products: []store.Product{
				product(1, "11", "SHIRT", "4601"), product(1, "12", "SHIRT", "4602"),
			},
			want: [][]string{{"1/11"}, {"1/12"}},
		},
		{
			name:     "a product without barcodes joins by its article, spaces and capitals ignored",
			products: []store.Product{product(1, "11", "CAP-1", "4601"), product(3, "cap", " cap-1 ")},
			want:     [][]string{{"1/11", "3/cap"}},
		},
		{
			name: "an article that names two products joins neither",
			products: []store.Product{
				product(1, "11", "SHIRT", "4601"), product(1, "12", "SHIRT", "4602"), product(3, "x", "shirt"),
			},
			want: [][]string{{"1/11"}, {"1/12"}, {"3/x"}},
		},
		{
			name:     "products without barcodes join one another by the article",
			products: []store.Product{product(1, "a", "MUG"), product(2, "b", "mug")},
			want:     [][]string{{"1/a", "2/b"}},
		},
		{
			name: "a chain of shared barcodes makes one product",
			products: []store.Product{
				product(1, "11", "A", "4601"), product(2, "21", "B", "4601", "4602"), product(3, "31", "C", "4602"),
			},
			want: [][]string{{"1/11", "2/21", "3/31"}},
		},
		{
			name:     "a product without an article and without barcodes stays alone",
			products: []store.Product{product(1, "a", ""), product(2, "b", "")},
			want:     [][]string{{"1/a"}, {"2/b"}},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			if got := numbers(stock.Match(c.products)); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("Match gave %v, want %v", got, c.want)
			}
		})
	}
}
