package yandex

import "github.com/prankyman/wyo/internal/adapterkit"

// readPages is THE one function that reads a list Яндекс Маркет pages by a token (shops, warehouses, the stock of a warehouse or
// of a shop): fetch asks for the page that follows the token (nil for the first) and gives the page's items and the token of the
// next page, nil or empty at the last. The items of every page are given back in order.
func readPages[T any](fetch func(token *string) ([]T, *string, error)) ([]T, error) {
	var (
		all   []T
		token *string
	)

	for {
		items, next, err := fetch(token)
		if err != nil {
			return nil, err
		}

		all = append(all, items...)

		if adapterkit.Value(next) == "" {
			return all, nil
		}

		token = next
	}
}
