package adapterkit

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// The reading of the numbers of a sheet (Sheet, in sheet.go): which formats are dates, a number written as Excel keeps it, and a day
// number turned into the day it means.

// isBuiltInDate says a format number is one of Excel's built-in date and time formats.
func isBuiltInDate(id int) bool {
	return id >= 14 && id <= 22 || id >= 27 && id <= 36 || id >= 45 && id <= 47 || id >= 50 && id <= 58
}

// isDateFormat says a custom format code shows a date or a time: it holds a letter of a year, month, day, hour, minute or second
// outside quoted text, outside a character that a backslash, an underscore or a star escapes and outside a section in brackets
// (a colour, a locale, an elapsed time's brackets). «General» is no date.
func isDateFormat(code string) bool {
	if strings.EqualFold(strings.TrimSpace(code), "General") {
		return false
	}

	quoted, bracketed, skip := false, false, false

	for _, r := range code {
		switch {
		case skip:
			skip = false
		case quoted:
			quoted = r != '"'
		case bracketed:
			bracketed = r != ']'
		case r == '"':
			quoted = true
		case r == '[':
			bracketed = true
		case r == '\\' || r == '_' || r == '*':
			skip = true
		case strings.ContainsRune("ydhmsYDHMS", r):
			return true
		}
	}

	return false
}

// maxPoint is how far from the first digit the point of a number may be written out: Excel's numbers go to 10 to the 308th.
const maxPoint = 400

// decimal writes a number from the text a file gives it, in plain decimal text: rounded to 15 significant digits (half away from
// zero), without trailing zeros, the exponent written out. It is string arithmetic from end to end. It says false for a text that
// is no number and for one whose exponent is beyond what Excel writes.
func decimal(text string) (string, bool) {
	text, negative := strings.CutPrefix(text, "-")
	text = strings.TrimPrefix(text, "+")

	mantissa, exponent, hasExponent := strings.Cut(strings.ToLower(text), "e")

	shift := 0

	if hasExponent {
		var err error
		if shift, err = strconv.Atoi(exponent); err != nil || len(exponent) > 6 {
			return "", false
		}
	}

	whole, fraction, _ := strings.Cut(mantissa, ".")
	if whole+fraction == "" || !digits(whole) || !digits(fraction) {
		return "", false
	}

	all := whole + fraction
	point := len(whole) + shift
	trimmed := strings.TrimLeft(all, "0")
	point -= len(all) - len(trimmed)
	all = strings.TrimRight(trimmed, "0")

	if len(all) > significantDigits {
		all, point = roundDigits(all, point)
	}

	switch {
	case all == "":
		return "0", true
	case point < -maxPoint || point > maxPoint:
		return "", false
	}

	var out strings.Builder

	if negative {
		out.WriteByte('-')
	}

	switch {
	case point <= 0:
		out.WriteString("0." + strings.Repeat("0", -point) + all)
	case point >= len(all):
		out.WriteString(all + strings.Repeat("0", point-len(all)))
	default:
		out.WriteString(all[:point] + "." + all[point:])
	}

	return out.String(), true
}

// significantDigits is how many digits of a number Excel keeps.
const significantDigits = 15

// roundDigits cuts digits (more than significantDigits of them, no zero at either end) to significantDigits, half away from zero,
// and gives them without the zeros the rounding leaves at the end, with the point moved when a carry adds a digit.
func roundDigits(digits string, point int) (string, int) {
	up := digits[significantDigits] >= '5'
	kept := []byte(digits[:significantDigits])

	if up {
		i := len(kept) - 1
		for ; i >= 0 && kept[i] == '9'; i-- {
			kept[i] = '0'
		}

		if i < 0 {
			return "1", point + 1
		}

		kept[i]++
	}

	return strings.TrimRight(string(kept), "0"), point
}

// lastDaySerial is the day number of the 31st of December 9999.
const lastDaySerial = 2_958_465

// dayOf turns a day number, as decimal text from decimal, into the day it means by the workbook's date system. The fraction is
// worked out in integers: the digits of the day after the point, to the thirteenth, times the seconds of a day, rounded half up.
func dayOf(number string, is1904 bool) string {
	whole, fraction, hasFraction := strings.Cut(number, ".")
	if strings.HasPrefix(whole, "-") || len(whole) > 7 {
		return number
	}

	days, _ := strconv.Atoi(whole)
	seconds := 0

	if hasFraction {
		const places, perDay = 13, 86_400

		scaled, _ := strconv.ParseInt((fraction + strings.Repeat("0", places))[:places], 10, 64)
		seconds = int((scaled*perDay + 5*pow10(places-1)) / pow10(places))

		if seconds == perDay {
			days, seconds = days+1, 0
		}
	}

	if days > lastDaySerial {
		return number
	}

	clock := fmt.Sprintf("%02d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)

	var day time.Time

	switch {
	case is1904:
		day = time.Date(1904, 1, 1+days, 12, 0, 0, 0, time.UTC)
	case days == 0 && hasFraction:
		return clock
	case days == 0:
		return number
	case days == 60: // Excel's 29th of February 1900 never was
		day = time.Date(1900, 2, 28, 12, 0, 0, 0, time.UTC)
	case days < 60:
		day = time.Date(1899, 12, 31+days, 12, 0, 0, 0, time.UTC)
	default:
		day = time.Date(1899, 12, 30+days, 12, 0, 0, 0, time.UTC)
	}

	if day.Year() > 9999 {
		return number
	}

	if hasFraction {
		return day.Format(time.DateOnly) + " " + clock
	}

	return day.Format(time.DateOnly)
}

// pow10 is ten to the power n, for the small n of dayOf.
func pow10(n int) int64 {
	p := int64(1)
	for range n {
		p *= 10
	}

	return p
}
