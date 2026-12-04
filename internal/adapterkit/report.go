package adapterkit

import (
	"context"
	"time"
)

// ReportLook is what one look at a report says: Done when it is finished; File what Fetch is given to download it (a link, or the
// report's number), empty when it finished without data; and Estimate how long the marketplace now says it takes, nil when it says
// nothing and the last estimate stands (an estimate of zero is an estimate, and the shortest wait follows it).
type ReportLook struct {
	Done     bool
	File     string
	Estimate *time.Duration
}

// ReportCalls are one marketplace's calls of a report it makes on request, and the rule of the waits between its looks. A look that
// finds the report failed, too large or unreadable returns the adapter's own refusal, and Report gives it as it is.
type ReportCalls struct {
	// Start asks for the report and says its number and how long the marketplace says it takes.
	Start func(ctx context.Context) (id string, estimate time.Duration, err error)

	// Look asks how far the report is.
	Look func(ctx context.Context, id string) (ReportLook, error)

	// Fetch downloads the file a finished look names, through the same caller as every other call.
	Fetch func(ctx context.Context, file string) ([]byte, error)

	// Wait waits for d, or for the end of the context.
	Wait func(ctx context.Context, d time.Duration) error

	// Looks is the most looks Report makes before it gives up with NotReady.
	Looks int

	// MinWait and MaxWait hold the wait before each look: see PollWait.
	MinWait, MaxWait time.Duration

	// NotReady is what Report returns when the report is not done after Looks looks.
	NotReady error
}

// Report makes one report the marketplace makes on request: it asks for it, then, before each look, waits as long as the report says
// it takes, held within MinWait and MaxWait, until a look says it is done, and fetches the file that look names; a report done without
// a file has no data and gives nil bytes, and nothing is fetched. A report that is not done after Looks looks is NotReady. Every
// error of a call is given as it is, and the end of the context ends the waits.
func Report(ctx context.Context, c ReportCalls) ([]byte, error) {
	id, estimate, err := c.Start(ctx)
	if err != nil {
		return nil, err
	}

	for range c.Looks {
		if err := c.Wait(ctx, PollWait(estimate, c.MinWait, c.MaxWait)); err != nil {
			return nil, err
		}

		look, err := c.Look(ctx, id)
		if err != nil {
			return nil, err
		}

		if look.Done {
			if look.File == "" {
				return nil, nil
			}

			file, err := c.Fetch(ctx, look.File)
			if err != nil {
				return nil, err
			}

			return file, nil
		}

		if look.Estimate != nil {
			estimate = *look.Estimate
		}
	}

	return nil, c.NotReady
}

// PollWait is the wait before a look at a report that says it takes estimate: that long, but never less than least, so that a report
// that says «nothing» is not asked about in a hurry, and never more than most, so that one that says «an hour» is looked at.
func PollWait(estimate, least, most time.Duration) time.Duration {
	return min(max(estimate, least), most)
}
