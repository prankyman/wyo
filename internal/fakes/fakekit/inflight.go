package fakekit

import (
	"net/http"
	"sync"
)

// LimitInFlight is a wall in front of a fake: at most max requests of one key are being answered at the same moment, and a
// request past that is refused by refuse and never reaches next. A request whose key is "" (a control call, a call without a
// key) is not counted and always goes through. The wall counts a request until next has answered it, so an answer held up by a
// queued slow fault still counts.
func LimitInFlight(max int, keyOf func(*http.Request) string, refuse func(http.ResponseWriter), next http.Handler) http.Handler {
	var (
		mu      sync.Mutex
		running = map[string]int{}
	)

	enter := func(key string) bool {
		mu.Lock()
		defer mu.Unlock()

		if running[key] >= max {
			return false
		}

		running[key]++

		return true
	}

	leave := func(key string) {
		mu.Lock()
		defer mu.Unlock()

		if running[key]--; running[key] <= 0 {
			delete(running, key)
		}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := keyOf(r)
		if key == "" {
			next.ServeHTTP(w, r)

			return
		}

		if !enter(key) {
			refuse(w)

			return
		}

		defer leave(key)

		next.ServeHTTP(w, r)
	})
}
