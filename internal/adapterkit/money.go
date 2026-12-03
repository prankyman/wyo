package adapterkit

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
)

// errAmount is the refusal of a text that is not an amount of money.
var errAmount = errors.New("not an amount of money with at most two decimal places")

// maxKopecks is the largest amount taken, about 92 billion roubles: a larger one is no amount a sale carries.
const maxKopecks = math.MaxInt64 / 100

// Kopecks reads an amount of money, written as a decimal number or as its text («1234», «1234.5», «-12.30»), into whole
// kopecks — hundredths of the currency's unit — digit by digit, without a floating-point step, so an amount is kept
// exactly. A sign may lead and spaces may stand around it; more than two decimal places are refused unless they are zeros,
// and so are an exponent, a comma and an amount too large to keep.
func Kopecks(text string) (int64, error) {
	text = strings.TrimSpace(text)

	negative := strings.HasPrefix(text, "-")
	text = strings.TrimLeft(text, "+-")

	whole, fraction, _ := strings.Cut(text, ".")
	fraction = strings.TrimRight(fraction, "0")

	if whole == "" && fraction == "" || len(fraction) > 2 || !digits(whole) || !digits(fraction) {
		return 0, errAmount
	}

	var kopecks int64

	for _, d := range whole + (fraction + "00")[:2] {
		if kopecks > (maxKopecks-int64(d-'0'))/10 {
			return 0, errAmount
		}

		kopecks = kopecks*10 + int64(d-'0')
	}

	if negative {
		kopecks = -kopecks
	}

	return kopecks, nil
}

// digits says a text holds only the digits 0 to 9 (an empty text does).
func digits(text string) bool {
	return !strings.ContainsFunc(text, func(r rune) bool { return r < '0' || r > '9' })
}

// Money reads an optional amount of a marketplace's answer — a field decoded as json.Number, from a number or a text — as
// kopecks: nil when the field is absent or is not an amount, because an amount the wyo server cannot read exactly is not
// given, and is never worked out from the others.
func Money(n *json.Number) *int64 {
	if n == nil {
		return nil
	}

	kopecks, err := Kopecks(n.String())
	if err != nil {
		return nil
	}

	return &kopecks
}

// Count reads a number a marketplace gives as a count — shows, clicks, orders — written as digits, or as digits with a decimal
// part of zeros only («12», «12.0»), into a whole number without a floating-point step. It gives nil for an empty or absent
// text, for anything that is not such a number and for one too large: a count that cannot be read exactly is not given and is never
// worked out from the others.
func Count(text string) *int64 {
	whole, fraction, _ := strings.Cut(strings.TrimSpace(text), ".")

	if whole == "" || !digits(whole) || strings.Trim(fraction, "0") != "" {
		return nil
	}

	var n int64

	for _, d := range whole {
		if n > (math.MaxInt64-int64(d-'0'))/10 {
			return nil
		}

		n = n*10 + int64(d-'0')
	}

	return &n
}
