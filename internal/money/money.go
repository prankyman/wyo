// Package money compares a marketplace's control totals with the wyo server's own sums of its money documents (Plan 11,
// .agents/plans/wyo-money-the-marketplaces-financial-reports-final-numbers-delivery-storage-fines-and-every-other-charge.md,
// section F). A control total only marks: it never corrects a number. The package names no marketplace, reads nothing and
// writes nothing.
package money

import "time"

// The states of a mark, as «Отчёты маркетплейса» shows them.
const (
	// NoControl: the marketplace gives no control total to compare with.
	NoControl = "none"
	// Agrees: «Сходится».
	Agrees = "agrees"
	// Differs: «Не сходится на …»; Difference says by how much.
	Differs = "differs"
	// Partial: not every day of the period was read yet, so the period is not compared.
	Partial = "partial"
)

// Mark is a comparison: its state and, when it differs, the wyo server's sum less the control total, in kopecks.
type Mark struct {
	State      string
	Difference int64
}

// Compare marks a document's sum against its control total; nil is no control total.
func Compare(control *int64, total int64) Mark {
	switch {
	case control == nil:
		return Mark{State: NoControl}
	case total == *control:
		return Mark{State: Agrees}
	default:
		return Mark{State: Differs, Difference: total - *control}
	}
}

// ComparePeriod marks the sum of the documents of a period (from and to both included, YYYY-MM-DD) against the period's
// control total, once a document of every day of it was read.
func ComparePeriod(from, to string, control, total, documents int64) Mark {
	first, errFirst := time.Parse(time.DateOnly, from)
	last, errLast := time.Parse(time.DateOnly, to)

	if errFirst != nil || errLast != nil || documents < int64(last.Sub(first)/(24*time.Hour))+1 {
		return Mark{State: Partial}
	}

	return Compare(&control, total)
}
