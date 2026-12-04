package money_test

import (
	"math"
	"slices"
	"testing"

	"github.com/prankyman/wyo/internal/money"
)

func TestSplitGivesEachWeightItsWholeKopecksAndTheLeftOnesToTheLargestRemainders(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		amount  int64
		weights []int64
		want    []int64
	}{
		{"one weight takes the whole amount", 1001, []int64{7}, []int64{1001}},
		{"even weights split evenly", 1000, []int64{1, 1}, []int64{500, 500}},
		{"a kopeck left goes to the largest remainder", 100, []int64{1, 2}, []int64{33, 67}},
		{"two kopecks left go to the two largest remainders", 200, []int64{1, 1, 1}, []int64{67, 67, 66}},
		{"equal remainders: the earlier weight first", 2, []int64{1, 3}, []int64{1, 1}},
		{"a negative amount keeps its sign and is split the same way", -100, []int64{1, 2}, []int64{-33, -67}},
		{"a weight of nothing gets nothing", 999, []int64{0, 3, 0}, []int64{0, 999, 0}},
		{"a weight below nothing counts as nothing", 10, []int64{-5, 5}, []int64{0, 10}},
		{"no weight at all: nothing is given", 500, []int64{0, 0}, []int64{0, 0}},
		{"nothing to split", 0, []int64{2, 5}, []int64{0, 0}},
		{"prices of an order's products", 586415, []int64{129900, 349000, 129900}, []int64{125124, 336167, 125124}},
		{
			"amounts and weights too large for a product of two int64", math.MaxInt64 / 2,
			[]int64{math.MaxInt64 / 3, math.MaxInt64 / 3},
			[]int64{math.MaxInt64/4 + 1, math.MaxInt64 / 4},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := money.Split(tc.amount, tc.weights)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("Split(%d, %v) = %v, want %v", tc.amount, tc.weights, got, tc.want)
			}
		})
	}
}

func TestSplitPartsAddUpToTheAmountWheneverAWeightIsGiven(t *testing.T) {
	t.Parallel()

	for _, amount := range []int64{1, 7, 100, 586415, -586415, 99999999} {
		for _, weights := range [][]int64{{1}, {3, 3, 3}, {1, 2, 3, 4, 5}, {129900, 349000, 129900}, {0, 1}} {
			var sum int64
			for _, p := range money.Split(amount, weights) {
				sum += p
			}

			if sum != amount {
				t.Fatalf("Split(%d, %v) adds up to %d", amount, weights, sum)
			}
		}
	}
}
