package sales

import (
	"cmp"
	"slices"
)

// share is one product's part of a card's advertising: the product and the units it sold in the period.
type share struct {
	product string
	units   int
}

// advertisingShares names the products an amount of advertising goes to (the maintainer's answer of 2026-12-03): its matched
// product, whole; for an amount that names only a card of several products — a marketplace's statistics may tie a campaign's
// spend to a card, not to a size — the card's products, each by the units it sold in the period; and no product ("") when nothing
// names one or no size of the card sold in the period, so there is nothing to split by.
func (c Catalogue) advertisingShares(account int64, product, card, size, barcode, article string) []share {
	if id := c.FindNumbers(account, product, card, size, barcode, article); id != "" ||
		product != "" || barcode != "" || article != "" || size != "" || card == "" {
		return []share{{product: id, units: 1}}
	}

	var out []share

	for _, id := range c.cards[numberKey(account, card)] {
		if units := c.sold[id]; units > 0 {
			out = append(out, share{product: id, units: units})
		}
	}

	if len(out) == 0 {
		return []share{{units: 1}}
	}

	return out
}

// divide splits an amount of kopecks between the shares in proportion to their units, so that the parts add up to the amount:
// each part rounded down, and a kopeck left by the rounding given to the share with the largest remainder first (then the one
// that sold more, then the smaller product id). A negative amount is split the same way, its sign kept.
func divide(amount int64, shares []share) []int64 {
	parts := make([]int64, len(shares))
	if len(shares) == 1 {
		parts[0] = amount

		return parts
	}

	sign, whole := int64(1), amount
	if amount < 0 {
		sign, whole = -1, -amount
	}

	total := int64(0)
	for _, s := range shares {
		total += int64(s.units)
	}

	rest := make([]int64, len(shares))
	left := whole

	for i, s := range shares {
		parts[i] = whole * int64(s.units) / total
		rest[i] = whole * int64(s.units) % total
		left -= parts[i]
	}

	order := make([]int, len(shares))
	for i := range order {
		order[i] = i
	}

	slices.SortFunc(order, func(a, b int) int {
		return cmp.Or(cmp.Compare(rest[b], rest[a]), cmp.Compare(shares[b].units, shares[a].units),
			cmp.Compare(shares[a].product, shares[b].product))
	})

	for _, i := range order[:left] {
		parts[i]++
	}

	for i := range parts {
		parts[i] *= sign
	}

	return parts
}
