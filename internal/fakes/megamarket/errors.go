package megamarket

import (
	"net/http"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
)

// refusal is an error the fake answers: the HTTP status, the code and the words of the error body. The body is Мегамаркет's own,
// {"errors": [{"code", "message"}]} (the schemas authorizedError, forbiddenError, tooManyRequests, internalServerError and
// badRequest of the description files in api/megamarket/), and the codes and words of the first four are the examples the files
// give. The files give no words for an unknown address or a wrong HTTP method: those are the fake's choice, not Мегамаркет's.
type refusal struct {
	status  int
	code    string
	message string
}

var (
	refusalUnauthorized = refusal{http.StatusUnauthorized, "unauthorized", "Ошибка авторизации"}
	refusalForbidden    = refusal{http.StatusForbidden, "forbidden", "Доступ запрещён"}
	refusalTooMany      = refusal{http.StatusTooManyRequests, "tooManyRequests", "Превышено допустимое количество запросов, попробуйте повторить запрос позже"}
	refusalInternal     = refusal{http.StatusInternalServerError, "internalError", "Сервис недоступен, попробуйте повторить запрос позже"}

	// The fake's choice, not Мегамаркет's.
	refusalNotFound         = refusal{http.StatusNotFound, "notFound", "Метод не найден"}
	refusalMethodNotAllowed = refusal{http.StatusMethodNotAllowed, "methodNotAllowed", "Метод запроса не поддерживается"}
)

type refusalBody struct {
	Errors []refusalItem `json:"errors"`
}

type refusalItem struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeRefusal(w http.ResponseWriter, r refusal) {
	fakekit.JSON(w, r.status, refusalBody{Errors: []refusalItem{{Code: r.code, Message: r.message}}})
}

// badRequest answers 400 for a request the fake cannot use, with the code the Assortment file gives its 400 (badRequest). The
// words are the fake's own.
func badRequest(w http.ResponseWriter, message string) {
	writeRefusal(w, refusal{http.StatusBadRequest, "badRequest", message})
}

// notFoundLocation is the answer of stock/get to a warehouse it does not know: the 422 of the Assortment file, with its example's
// code and words («Склад с id <имя_склада> не найден»).
func notFoundLocation(w http.ResponseWriter, location string) {
	writeRefusal(w, refusal{http.StatusUnprocessableEntity, "validationError", "Склад с id " + location + " не найден"})
}
