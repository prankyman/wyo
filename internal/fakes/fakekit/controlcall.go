package fakekit

import "net/http"

// ControlCall makes the handler of a control call from the change it makes to the state of the key that sent it: only a POST is
// taken; the body is read into the change's request (a field the request does not have is refused, ControlBody); the change runs
// with the key's state locked (Use). A request or a change that cannot be done is answered with 400 and the change's own words;
// otherwise the answer is what the change gives (as JSON), or {"status": "ok"} when it gives nothing.
func ControlCall[S, In any](k *Kit[S], change func(*S, In) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			ControlError(w, http.StatusMethodNotAllowed, "method not allowed")

			return
		}

		var in In
		if !ControlBody(w, r, &in) {
			return
		}

		var (
			answer any
			err    error
		)

		k.Use(k.KeyOf(r), func(st *S) { answer, err = change(st, in) })

		if err != nil {
			ControlError(w, http.StatusBadRequest, err.Error())

			return
		}

		if answer == nil {
			ControlOK(w)

			return
		}

		JSON(w, http.StatusOK, answer)
	}
}
