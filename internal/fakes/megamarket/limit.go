package megamarket

import (
	"net/http"
	"time"
)

// The cautious limit of the fake: one request a second for a token, counted on the injected clock, and one request in flight.
//
// Мегамаркет's documents write no limit for the reading methods used here, except ten a second for store/find, and no profile or
// group of limits (the research's gaps J21 and J22). The wyo server therefore keeps to a stricter budget of its own, and the fake
// holds it to that budget: this is the fake's choice, not Мегамаркет's. The answer to going over either limit is Мегамаркет's
// tooManyRequests body with status 429, and no header that tells how long to wait, because the documents name none.
const (
	budgetInterval = time.Second
	budgetBurst    = 1
)

// admit counts a request of the token against its budget and answers 429 itself when the budget holds no request (and says so by
// returning false).
func (st *state) admit(w http.ResponseWriter) bool {
	if _, ok := st.budget.Take(st.clock.Now(), budgetInterval, budgetBurst); !ok {
		writeRefusal(w, refusalTooMany)

		return false
	}

	return true
}
