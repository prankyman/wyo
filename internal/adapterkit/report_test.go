package adapterkit_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/adapterkit"
)

var (
	errNotReady = errors.New("not ready")
	errCall     = errors.New("a call failed")
)

// reportRun is the calls of one report that a test counts.
type reportRun struct {
	waits   []time.Duration
	looks   int
	fetched []string
	calls   adapterkit.ReportCalls
}

func after(d time.Duration) *time.Duration { return &d }

// newRun makes a report whose looks answer by the given list, one for each look.
func newRun(estimate time.Duration, answers ...adapterkit.ReportLook) *reportRun {
	run := &reportRun{}
	run.calls = adapterkit.ReportCalls{
		Start: func(context.Context) (string, time.Duration, error) { return "report-1", estimate, nil },
		Look: func(_ context.Context, id string) (adapterkit.ReportLook, error) {
			run.looks++

			if id != "report-1" {
				return adapterkit.ReportLook{}, errors.New("a look at another report: " + id)
			}

			return answers[run.looks-1], nil
		},
		Fetch: func(_ context.Context, file string) ([]byte, error) {
			run.fetched = append(run.fetched, file)

			return []byte("the file " + file), nil
		},
		Wait: func(_ context.Context, d time.Duration) error {
			run.waits = append(run.waits, d)

			return nil
		},
		Looks:    5,
		MinWait:  2 * time.Second,
		MaxWait:  time.Minute,
		NotReady: errNotReady,
	}

	return run
}

func TestReportWaitsBeforeEachLookAsLongAsTheReportSaysWithinTheBounds(t *testing.T) {
	t.Parallel()

	run := newRun(10*time.Second,
		adapterkit.ReportLook{},
		adapterkit.ReportLook{Estimate: after(0)},
		adapterkit.ReportLook{Estimate: after(time.Hour)},
		adapterkit.ReportLook{Estimate: after(20 * time.Second)},
		adapterkit.ReportLook{Done: true, File: "link"},
	)

	got, err := adapterkit.Report(t.Context(), run.calls)
	if err != nil || string(got) != "the file link" {
		t.Fatalf("Report gave %q, %v", got, err)
	}

	want := []time.Duration{10 * time.Second, 10 * time.Second, 2 * time.Second, time.Minute, 20 * time.Second}
	if !slices.Equal(run.waits, want) || run.looks != 5 || !slices.Equal(run.fetched, []string{"link"}) {
		t.Fatalf("waits %v, %d looks, fetched %v; want waits %v, 5 looks, fetched [link]", run.waits, run.looks, run.fetched, want)
	}
}

func TestReportKeepsTheLastEstimateWhenALookGivesNone(t *testing.T) {
	t.Parallel()

	run := newRun(30*time.Second, adapterkit.ReportLook{Estimate: after(40 * time.Second)}, adapterkit.ReportLook{}, adapterkit.ReportLook{Done: true, File: "x"})

	if _, err := adapterkit.Report(t.Context(), run.calls); err != nil {
		t.Fatal(err)
	}

	if want := []time.Duration{30 * time.Second, 40 * time.Second, 40 * time.Second}; !slices.Equal(run.waits, want) {
		t.Fatalf("waits %v; want %v", run.waits, want)
	}
}

func TestReportGivesNothingAndFetchesNothingWhenItIsDoneWithoutAFile(t *testing.T) {
	t.Parallel()

	run := newRun(0, adapterkit.ReportLook{Done: true})

	got, err := adapterkit.Report(t.Context(), run.calls)
	if err != nil || got != nil || len(run.fetched) != 0 {
		t.Fatalf("Report gave %q, %v and fetched %v", got, err, run.fetched)
	}
}

func TestReportGivesALooksErrorAsItIsAndFetchesNothing(t *testing.T) {
	t.Parallel()

	run := newRun(0)
	run.calls.Look = func(context.Context, string) (adapterkit.ReportLook, error) {
		return adapterkit.ReportLook{Done: true, File: "x"}, errCall
	}

	got, err := adapterkit.Report(t.Context(), run.calls)
	if err != errCall || got != nil || len(run.fetched) != 0 { //nolint:errorlint // the error must be given as it is
		t.Fatalf("Report gave %q, %v and fetched %v", got, err, run.fetched)
	}
}

func TestReportRefusesAfterTheMostLooksWithoutAFinishedReport(t *testing.T) {
	t.Parallel()

	run := newRun(0, adapterkit.ReportLook{}, adapterkit.ReportLook{}, adapterkit.ReportLook{})
	run.calls.Looks = 3

	got, err := adapterkit.Report(t.Context(), run.calls)
	if err != errNotReady || got != nil || run.looks != 3 || len(run.fetched) != 0 { //nolint:errorlint // the error must be given as it is
		t.Fatalf("Report gave %q, %v after %d looks, fetched %v; want %v after 3", got, err, run.looks, run.fetched, errNotReady)
	}
}

func TestReportGivesTheErrorOfStartAndOfFetchAsTheyAre(t *testing.T) {
	t.Parallel()

	t.Run("start", func(t *testing.T) {
		t.Parallel()

		run := newRun(0)
		run.calls.Start = func(context.Context) (string, time.Duration, error) { return "", 0, errCall }

		if _, err := adapterkit.Report(t.Context(), run.calls); err != errCall || len(run.waits) != 0 || run.looks != 0 { //nolint:errorlint // given as it is
			t.Fatalf("Report gave %v after %d waits and %d looks", err, len(run.waits), run.looks)
		}
	})

	t.Run("fetch", func(t *testing.T) {
		t.Parallel()

		run := newRun(0, adapterkit.ReportLook{Done: true, File: "x"})
		run.calls.Fetch = func(context.Context, string) ([]byte, error) { return []byte("half"), errCall }

		if got, err := adapterkit.Report(t.Context(), run.calls); err != errCall || got != nil { //nolint:errorlint // given as it is
			t.Fatalf("Report gave %q, %v", got, err)
		}
	})
}

func TestReportStopsWhenTheContextEndsDuringAWait(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	run := newRun(0, adapterkit.ReportLook{}, adapterkit.ReportLook{Done: true, File: "x"})
	run.calls.Wait = func(ctx context.Context, d time.Duration) error {
		run.waits = append(run.waits, d)
		cancel()

		return ctx.Err()
	}

	if _, err := adapterkit.Report(ctx, run.calls); !errors.Is(err, context.Canceled) || run.looks != 0 || len(run.waits) != 1 {
		t.Fatalf("Report gave %v after %d waits and %d looks", err, len(run.waits), run.looks)
	}
}

func TestPollWaitHoldsTheEstimateWithinTheBounds(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		estimate time.Duration
		want     time.Duration
	}{
		{name: "nothing", estimate: 0, want: 2 * time.Second},
		{name: "below the least", estimate: time.Second, want: 2 * time.Second},
		{name: "the least", estimate: 2 * time.Second, want: 2 * time.Second},
		{name: "between", estimate: 17 * time.Second, want: 17 * time.Second},
		{name: "the most", estimate: time.Minute, want: time.Minute},
		{name: "above the most", estimate: time.Hour, want: time.Minute},
		{name: "negative", estimate: -time.Second, want: 2 * time.Second},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := adapterkit.PollWait(tc.estimate, 2*time.Second, time.Minute); got != tc.want {
				t.Fatalf("PollWait(%v) = %v; want %v", tc.estimate, got, tc.want)
			}
		})
	}
}
