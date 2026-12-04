package fakekit

import (
	"net/http"
	"strings"
)

// WithoutHost takes the host off the front of a path, so that a test addresses a fake as the wyo server of a test build does
// (<address>/<host>/path) or as the real host would be (<address>/path). A path that does not start with the host, and a path
// that is the host alone, go to next as they are. The request next sees is a copy; the caller's request is not changed.
func WithoutHost(host string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rest, found := strings.CutPrefix(r.URL.Path, "/"+host+"/")
		if !found {
			next.ServeHTTP(w, r)

			return
		}

		moved := r.Clone(r.Context())
		moved.URL.Path = "/" + rest
		moved.URL.RawPath = ""

		next.ServeHTTP(w, moved)
	})
}
