package money

import (
	"math/big"
	"slices"
)

// Split divides an amount of kopecks between weights in proportion to them, so that the parts add up to the amount: each part is
// rounded down first, and each kopeck the rounding left goes, one at a time, to the part with the largest remainder — of equal
// remainders, to the earlier weight (the largest remainder method). A negative amount is split the same way and keeps its sign;
// a weight below nothing counts as nothing; when no weight is above nothing, every part is nothing and the amount is not given.
// The arithmetic is exact for any amount and weights of int64.
//
// It is the one split of money of the wyo server: a tax between the groups of «Прибыль», advertising between a card's products,
// and the money of an order between its products (Plan 16).
func Split(amount int64, weights []int64) []int64 {
	parts := make([]int64, len(weights))

	sum := new(big.Int)
	for _, w := range weights {
		sum.Add(sum, big.NewInt(max(w, 0)))
	}

	if sum.Sign() == 0 || amount == 0 {
		return parts
	}

	whole := new(big.Int).Abs(big.NewInt(amount))
	rests := make([]*big.Int, len(weights))
	left := new(big.Int).Set(whole)

	for i, w := range weights {
		q, r := new(big.Int).QuoRem(new(big.Int).Mul(whole, big.NewInt(max(w, 0))), sum, new(big.Int))
		parts[i], rests[i] = q.Int64(), r
		left.Sub(left, q)
	}

	order := make([]int, len(weights))
	for i := range order {
		order[i] = i
	}

	slices.SortStableFunc(order, func(a, b int) int { return rests[b].Cmp(rests[a]) })

	// left is below the number of weights above nothing, since each remainder is below sum.
	for _, i := range order[:left.Int64()] {
		parts[i]++
	}

	if amount < 0 {
		for i := range parts {
			parts[i] = -parts[i]
		}
	}

	return parts
}
