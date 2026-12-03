package daykit_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/schedule"
	"github.com/prankyman/wyo/internal/testkit/daykit"
)

var moscow = time.FixedZone("MSK", 3*60*60)

func TestAScheduleRunsThroughAMadeUpDayInOrderAndStopsAtItsEnd(t *testing.T) {
	t.Parallel()

	start := time.Date(2026, 11, 18, 12, 0, 0, 0, moscow)
	clk := clock.NewFixed(start)
	day := daykit.New(clk, 2, start.Add(2*time.Hour))

	var (
		mu  sync.Mutex
		ran []string
	)

	job := func(name string, period time.Duration) schedule.Job {
		return schedule.Job{Name: name, Plan: schedule.Every{Period: period}, Run: func(ctx context.Context) error {
			mu.Lock()
			ran = append(ran, name+" "+clk.Now().Format("15:04"))
			mu.Unlock()

			// A job's own wait inside its run (a request budget's) moves the made-up time too; no wait is no time.
			if err := day.Wait(ctx, 0); err != nil {
				return err
			}

			return day.Wait(ctx, time.Minute)
		}}
	}

	if err := schedule.New(clk, nil, day.Wait, slog.New(slog.DiscardHandler)).Run(t.Context(), job("half-hour", 30*time.Minute), job("hour", time.Hour)); err != nil {
		t.Fatalf("Run: %v", err)
	}

	want := []string{"half-hour 12:30", "hour 13:00", "half-hour 13:01", "half-hour 13:32"}
	if !slices.Equal(ran, want) {
		t.Fatalf("ran %v, want %v", ran, want)
	}

	<-day.Done()

	if !day.Over() || !errors.Is(day.Wait(t.Context(), time.Minute), daykit.ErrDayOver) {
		t.Fatal("the day is not over after its end")
	}
}

func TestAWaitEndsWithItsContext(t *testing.T) {
	t.Parallel()

	start := time.Date(2026, 11, 18, 12, 0, 0, 0, moscow)
	day := daykit.New(clock.NewFixed(start), 2, start.Add(time.Hour))

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if err := day.Wait(ctx, time.Minute); !errors.Is(err, context.Canceled) {
		t.Fatalf("a wait whose context ended: %v", err)
	}

	if err := day.Wait(ctx, 0); !errors.Is(err, context.Canceled) {
		t.Fatalf("no wait, but the context ended: %v", err)
	}
}

// TestAPartyWaitingForALockHeldByAWaitingOneCountsAsWaiting: of two parties, one holds a lock of the day while it waits for a
// minute, and the other waits for that lock. The one blocked on the lock counts as waiting, so the clock moves on, the holder goes
// on and lets the lock go, and the blocked one takes it at that very moment: the holder's next wait of 30 minutes, made at once,
// does not move the clock past it, because the lock is handed over as it is let go. Both then wait past the day's end.
func TestAPartyWaitingForALockHeldByAWaitingOneCountsAsWaiting(t *testing.T) {
	t.Parallel()

	start := time.Date(2026, 11, 18, 12, 0, 0, 0, moscow)
	clk := clock.NewFixed(start)
	day := daykit.New(clk, 2, start.Add(time.Hour))
	lock := day.NewLock()

	var (
		group sync.WaitGroup
		took  time.Time
	)

	lock.Lock()

	held := make(chan struct{})

	group.Go(func() {
		close(held)

		if err := day.Wait(t.Context(), time.Minute); err != nil {
			t.Errorf("the holder's wait: %v", err)
		}

		lock.Unlock()

		if err := day.Wait(t.Context(), 30*time.Minute); err != nil {
			t.Errorf("the holder's next wait: %v", err)
		}

		if err := day.Wait(t.Context(), 2*time.Hour); !errors.Is(err, daykit.ErrDayOver) {
			t.Errorf("the holder's wait past the day's end: %v, want ErrDayOver", err)
		}
	})

	group.Go(func() {
		<-held
		lock.Lock()
		took = clk.Now()
		lock.Unlock()

		if err := day.Wait(t.Context(), 2*time.Hour); !errors.Is(err, daykit.ErrDayOver) {
			t.Errorf("a wait past the day's end: %v, want ErrDayOver", err)
		}
	})

	done := make(chan struct{})

	go func() {
		group.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("the day never moved: the party blocked on the lock was not counted as waiting")
	}

	if want := start.Add(time.Minute); !took.Equal(want) {
		t.Fatalf("the blocked party took the lock at %v, want %v, the moment the holder let it go", took, want)
	}
}

// TestALockOfTheDayLetGoUnheldPanics: as with a sync.Mutex, letting go a lock nobody holds is a mistake of the caller.
func TestALockOfTheDayLetGoUnheldPanics(t *testing.T) {
	t.Parallel()

	start := time.Date(2026, 11, 18, 12, 0, 0, 0, moscow)
	lock := daykit.New(clock.NewFixed(start), 1, start.Add(time.Hour)).NewLock()

	defer func() {
		if recover() == nil {
			t.Fatal("Unlock of a lock nobody holds did not panic")
		}
	}()

	lock.Unlock()
}

// TestTwoAccountsOfOneJobMoveTheClockAsTwoParties: a job that reads two accounts at the same time forks two parties, and the clock
// moves only when both wait: the account that waits 5 minutes, once it waits, wakes before the one that waits 10, at 5 minutes —
// not after it at 15, as it would if the job counted as one party while its second account was still reading.
func TestTwoAccountsOfOneJobMoveTheClockAsTwoParties(t *testing.T) {
	t.Parallel()

	start := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	clk := clock.NewFixed(start)
	day := daykit.New(clk, 1, start.Add(2*time.Hour))

	var (
		mu    sync.Mutex
		woke  []string
		group sync.WaitGroup
	)

	record := func(who string) {
		mu.Lock()
		defer mu.Unlock()

		woke = append(woke, fmt.Sprintf("%s +%v", who, clk.Now().Sub(start)))
	}

	release := make(chan struct{})
	done := day.Fork(2)

	group.Go(func() {
		defer done()

		if err := day.Wait(t.Context(), 10*time.Minute); err == nil {
			record("long")
		}
	})
	group.Go(func() {
		defer done()

		<-release // still reading: not a wait of the day

		if err := day.Wait(t.Context(), 5*time.Minute); err == nil {
			record("short")
		}
	})

	close(release)
	group.Wait()

	if want := []string{"short +5m0s", "long +10m0s"}; !slices.Equal(woke, want) {
		t.Fatalf("woke %v, want %v", woke, want)
	}
}
