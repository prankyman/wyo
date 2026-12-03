package fakekit

import "fmt"

// Decimal writes an amount of kopecks as the amount of the currency's unit with two decimal places («12.50», «-0.05»), the way a
// marketplace writes an amount as text, without a floating-point step: adapterkit.Kopecks reads it back exactly.
func Decimal(kopecks int64) string {
	sign := ""
	if kopecks < 0 {
		sign, kopecks = "-", -kopecks
	}

	return fmt.Sprintf("%s%d.%02d", sign, kopecks/100, kopecks%100)
}
