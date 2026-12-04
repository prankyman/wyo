package megamarket

import (
	"net/http"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
)

// The refusal codes of the adapter. A code's text is marketplace.megamarket.refusal.<code> of messages/ru.json when it is
// Мегамаркет's own, otherwise accounts.refusal.<code>.
const (
	codeRequired       = "required"
	codeKeyUnreadable  = "key_unreadable"
	codeKeyRefused     = "key_refused"
	codeForbidden      = "forbidden"
	codeGetRefused     = "get_refused"
	codeRequestRefused = "request_refused"
)

// fieldPathToken is the form field a refusal of the key lies on (api/wyo.yaml, createAccount: `key.<field>`).
const fieldPathToken = "key." + fieldToken

// The journal's words of a call that met a limit and of one that met a server error (journal.Limited, journal.ServerError).
const (
	limitedOutcome     = "limited"
	serverErrorOutcome = "server_error"
)

// refusalOf is THE one function that turns an answer of Мегамаркет that is not a success into the account's state and a refusal
// code, or into a call that comes back later (Plan 15, section B, the table of refusals; MMC A3, B8):
//
//   - 401 — «Ключ не принят»; its readings stop.
//   - 403 — the part that needs the method stops this time, and the card names it in Мегамаркет's words; the account works (a 403 of
//     store/find at the key's check is no refusal: the shops are not listed, check.go).
//   - 429 — a limit met: the reading comes back by the budget's rules.
//   - 5xx — a server error: the caller has already repeated it after 1 and 3 seconds.
//   - 408 — Мегамаркет's «requestTimeout»: the caller does not repeat a 4xx, so the reading comes back at its next period.
//   - a refused order/get — Мегамаркет's words, and the orders are read again at the next reading.
//   - anything else, a 200 with success 0 among them — the request itself was refused, with Мегамаркет's words; the state stays.
func refusalOf(status int, body []byte, path string) error {
	code, message := (&Adapter{}).ErrorOf(status, body)

	switch {
	case status == http.StatusTooManyRequests:
		return &marketplace.CallError{Outcome: limitedOutcome, Status: status, Code: code}
	case status >= http.StatusInternalServerError, status == http.StatusRequestTimeout:
		return &marketplace.CallError{Outcome: serverErrorOutcome, Status: status, Code: code}
	case status == http.StatusUnauthorized:
		return &marketplace.Refusal{
			Code: codeKeyRefused, Field: fieldPathToken, Status: status, State: marketplace.AccountKeyRefused, StopsJobs: true,
		}
	case status == http.StatusForbidden:
		return &marketplace.Refusal{Code: codeForbidden, Status: status, Params: map[string]any{"message": adapterkit.Cut(message)}}
	case path == pathGet:
		return &marketplace.Refusal{Code: codeGetRefused, Status: status, Params: map[string]any{"message": adapterkit.Cut(message)}}
	default:
		return &marketplace.Refusal{
			Code: codeRequestRefused, Status: status, Params: map[string]any{"status": status, "text": adapterkit.Cut(message)},
		}
	}
}

// answered says whether an answer is a success: a 2xx whose body does not say success 0 (the order methods' own refusal, MMC A3).
func answered(status int, success *int) bool {
	return adapterkit.Succeeded(status) && (success == nil || *success != 0)
}
