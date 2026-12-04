package megamarket_test

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
)

func TestASecondRequestWithinASecondAnswers429AndOneASecondLaterIsAnswered(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)
	body := map[string]any{"limit": 10}

	same(t, "the first call", r.postNow(pathCards, body).status, http.StatusOK)

	got := r.postNow(pathCards, body)
	refused(t, got, http.StatusTooManyRequests, bodyTooMany)

	// Мегамаркет's documents give no header that tells how long to wait, so the fake sends none.
	for name := range got.header {
		if strings.Contains(strings.ToLower(name), "retry") || strings.Contains(strings.ToLower(name), "ratelimit") {
			t.Errorf("the 429 carries the header %s", name)
		}
	}

	r.clock.Advance(999 * time.Millisecond)
	same(t, "a call 999 ms after the first", r.postNow(pathCards, body).status, http.StatusTooManyRequests)

	r.clock.Advance(time.Millisecond)
	same(t, "a call a second after the first", r.postNow(pathCards, body).status, http.StatusOK)
}

func TestTheLimitIsOneBudgetForEveryMethodOfAToken(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	same(t, "the first method", r.postNow(pathCards, map[string]any{"limit": 10}).status, http.StatusOK)
	refused(t, r.postNow(pathStores, map[string]any{"data": map[string]any{"filter": map[string]any{"isActive": true}}}), http.StatusTooManyRequests, bodyTooMany)
	refused(t, r.postNow(pathSearch, map[string]any{"data": map[string]any{}}), http.StatusTooManyRequests, bodyTooMany)
}

func TestEveryTokenHasABudgetOfItsOwn(t *testing.T) {
	t.Parallel()

	first := newReadyRig(t)
	second := &rig{t: t, clock: first.clock, srv: first.srv, token: first.token + "-second", ctl: fakekit.NewControl(first.srv.URL, first.token+"-second", first.srv.Client())}
	second.control("setup", map[string]any{}, nil)

	same(t, "the first token", first.postNow(pathCards, map[string]any{"limit": 10}).status, http.StatusOK)
	same(t, "the first token again", first.postNow(pathCards, map[string]any{"limit": 10}).status, http.StatusTooManyRequests)
	same(t, "the second token", second.postNow(pathCards, map[string]any{"limit": 10}).status, http.StatusOK)
}

func TestAQueuedFaultAnswersInMegamarketsWordsAndTheNextCallIsAnswered(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	if err := r.ctl.QueueFault(t.Context(), fakekit.Fault{Kind: fakekit.FaultRateLimited, RetryAfterSeconds: 7}); err != nil {
		t.Fatalf("queue: %v", err)
	}

	got := r.post(pathCards, map[string]any{"limit": 10})
	refused(t, got, http.StatusTooManyRequests, bodyTooMany)

	if got.header.Get("Retry-After") != "" {
		t.Errorf("a queued rate limit carries Retry-After %q, but Мегамаркет sends no header", got.header.Get("Retry-After"))
	}

	if err := r.ctl.QueueFault(t.Context(), fakekit.Fault{Kind: fakekit.FaultServerError}); err != nil {
		t.Fatalf("queue: %v", err)
	}

	refused(t, r.post(pathCards, map[string]any{"limit": 10}), http.StatusInternalServerError,
		`{"errors":[{"code":"internalError","message":"Сервис недоступен, попробуйте повторить запрос позже"}]}`)

	same(t, "the call after the faults", r.post(pathCards, map[string]any{"limit": 10}).status, http.StatusOK)
}

// blockingDelayer holds every slow answer until the test lets it go, and says when one is held.
type blockingDelayer struct {
	entered chan struct{}
	release chan struct{}
}

func (b blockingDelayer) Wait(ctx context.Context, _ time.Duration) error {
	b.entered <- struct{}{}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-b.release:
		return nil
	}
}

func TestASecondRequestWhileOneIsInFlightAnswers429EvenWhenTheSecondHasPassed(t *testing.T) {
	t.Parallel()

	delay := blockingDelayer{entered: make(chan struct{}, 1), release: make(chan struct{})}
	r := newRigWith(t, func(*clock.Fixed) fakekit.Delayer { return delay })
	r.control("setup", map[string]any{}, nil)

	if err := r.ctl.QueueFault(t.Context(), fakekit.Fault{Kind: fakekit.FaultSlow, DelayMS: 1}); err != nil {
		t.Fatalf("queue: %v", err)
	}

	var (
		wg     sync.WaitGroup
		status int
	)

	wg.Go(func() {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, r.srv.URL+pathCards, strings.NewReader(`{"limit":10}`))
		if err != nil {
			return
		}

		req.Header.Set(headerToken, r.token)

		res, err := r.srv.Client().Do(req)
		if err != nil {
			return
		}

		_ = res.Body.Close()
		status = res.StatusCode
	})

	<-delay.entered

	// A long time has passed on the clock, so the budget would allow the call; only the one in flight stops it.
	r.clock.Advance(time.Hour)
	refused(t, r.postNow(pathCards, map[string]any{"limit": 10}), http.StatusTooManyRequests, bodyTooMany)

	// A control call is not held up by the request in flight.
	same(t, "a control call", r.send(http.MethodGet, "/__control/health", nil, "").status, http.StatusOK)

	close(delay.release)
	wg.Wait()

	same(t, "the call that was in flight", status, http.StatusOK)

	r.tick()
	same(t, "a call after it ended", r.postNow(pathCards, map[string]any{"limit": 10}).status, http.StatusOK)
}
