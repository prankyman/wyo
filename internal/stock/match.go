// Package stock holds what the page «Остатки» shows from the products and the stock the engine read (Plan 9): the one rule
// that makes the products of every account and marketplace one product, and the views the wyo server's own API serves. It
// names no marketplace and writes nothing to any.
package stock

import (
	"strings"

	"github.com/prankyman/wyo/internal/store"
)

// Match makes the products of every account one list of products (the maintainer, 2026-11-29: «across marketplaces,
// matched by barcode, then article»): products that share a barcode, directly or along a chain, are one product; a product
// with no barcode at all joins the one product whose article is its article — compared without the spaces around it and
// without regard to capital letters —, and products without barcodes of one article join one another. Products that both
// have barcodes and share none stay apart even when their articles are equal, because a marketplace may give every size of
// one card the card's article and a barcode of its own; an article that names more than one product joins none of them. The
// groups and their products keep the order the products were given in.
func Match(products []store.Product) [][]store.Product {
	parent := make([]int, len(products))
	for i := range parent {
		parent[i] = i
	}

	find := func(i int) int {
		for parent[i] != i {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}

		return i
	}

	join := func(a, b int) {
		if ra, rb := find(a), find(b); ra != rb {
			parent[max(ra, rb)] = min(ra, rb)
		}
	}

	byBarcode := map[string]int{}

	for i, p := range products {
		for _, code := range p.Barcodes {
			if first, ok := byBarcode[code]; ok {
				join(first, i)
			} else {
				byBarcode[code] = i
			}
		}
	}

	joinByArticle(products, find, join)

	order := []int{}
	groups := map[int][]store.Product{}

	for i, p := range products {
		root := find(i)
		if _, ok := groups[root]; !ok {
			order = append(order, root)
		}

		groups[root] = append(groups[root], p)
	}

	out := make([][]store.Product, 0, len(order))
	for _, root := range order {
		out = append(out, groups[root])
	}

	return out
}

// articleKey is an article as the rule compares it.
func articleKey(article string) string { return strings.ToLower(strings.TrimSpace(article)) }

// joinByArticle joins every product without barcodes to the products of its article: to the one product with barcodes of
// that article when exactly one exists, and to the other products without barcodes of the same article.
func joinByArticle(products []store.Product, find func(int) int, join func(a, b int)) {
	withCodes := map[string]map[int]bool{}
	without := map[string][]int{}

	for i, p := range products {
		key := articleKey(p.Article)
		if key == "" {
			continue
		}

		if len(p.Barcodes) == 0 {
			without[key] = append(without[key], i)

			continue
		}

		if withCodes[key] == nil {
			withCodes[key] = map[int]bool{}
		}

		withCodes[key][find(i)] = true
	}

	for key, list := range without {
		for _, i := range list[1:] {
			join(list[0], i)
		}

		if len(withCodes[key]) != 1 {
			continue
		}

		for root := range withCodes[key] {
			join(root, list[0])
		}
	}
}
