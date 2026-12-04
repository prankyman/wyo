package fakekit_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
)

// held is a handler that holds every request until release is closed, and says on entered that one has come in.
type held struct {
	entered chan struct{}
	release chan struct{}
}

func newHeld() *held { return &held{entered: make(chan struct{}, 16), release: make(chan struct{})} }

func (h *held) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	h.entered <- struct{}{}

	<-h.release

	w.WriteHeader(http.StatusOK)
}

func keyFromHeader(r *http.Request) string { return r.Header.Get("X-Key") }

func refuseWith429(w http.ResponseWriter) { w.WriteHeader(http.StatusTooManyRequests) }

// start sends a request of the key in its own goroutine and gives the channel its status comes back on.
func start(t *testing.T, handler http.Handler, key string) <-chan int {
	status := make(chan int, 1)

	go func() { status <- send(t, handler, key) }()

	return status
}

func send(t *testing.T, handler http.Handler, key string) int {
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/x", nil)
	if key != "" {
		req.Header.Set("X-Key", key)
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	return rec.Code
}

func TestLimitInFlightRefusesARequestPastTheMaximumOfOneKeyAndLetsItInOnceOneIsDone(t *testing.T) {
	t.Parallel()

	inner := newHeld()
	handler := fakekit.LimitInFlight(2, keyFromHeader, refuseWith429, inner)

	first := start(t, handler, "k")
	second := start(t, handler, "k")

	<-inner.entered
	<-inner.entered

	mustEqual(t, http.StatusTooManyRequests, send(t, handler, "k"))
	// a refused request must not reach the handler behind the wall
	mustEqual(t, 0, len(inner.entered))

	close(inner.release)
	mustEqual(t, http.StatusOK, <-first)
	mustEqual(t, http.StatusOK, <-second)

	mustEqual(t, http.StatusOK, send(t, handler, "k")) // the places are free again once the requests are answered
}

func TestLimitInFlightCountsEveryKeyOnItsOwn(t *testing.T) {
	t.Parallel()

	inner := newHeld()
	handler := fakekit.LimitInFlight(1, keyFromHeader, refuseWith429, inner)

	first := start(t, handler, "a")
	<-inner.entered

	second := start(t, handler, "b")
	<-inner.entered

	mustEqual(t, http.StatusTooManyRequests, send(t, handler, "a"))
	mustEqual(t, http.StatusTooManyRequests, send(t, handler, "b"))

	close(inner.release)
	mustEqual(t, http.StatusOK, <-first)
	mustEqual(t, http.StatusOK, <-second)
}

func TestLimitInFlightDoesNotCountARequestWithoutAKey(t *testing.T) {
	t.Parallel()

	inner := newHeld()
	handler := fakekit.LimitInFlight(1, keyFromHeader, refuseWith429, inner)

	statuses := []<-chan int{start(t, handler, ""), start(t, handler, ""), start(t, handler, "")}
	for range statuses {
		<-inner.entered
	}

	close(inner.release)

	for _, status := range statuses {
		mustEqual(t, http.StatusOK, <-status)
	}
}

func TestLimitInFlightLetsTheRefusalWriteTheAnswer(t *testing.T) {
	t.Parallel()

	inner := newHeld()
	refuse := func(w http.ResponseWriter) {
		w.Header().Set("Retry-After", "1")
		w.WriteHeader(420)
	}
	handler := fakekit.LimitInFlight(1, keyFromHeader, refuse, inner)

	first := start(t, handler, "k")
	<-inner.entered

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/x", nil)
	req.Header.Set("X-Key", "k")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	mustEqual(t, 420, rec.Code)
	mustEqual(t, "1", rec.Header().Get("Retry-After"))

	close(inner.release)
	mustEqual(t, http.StatusOK, <-first)
}
