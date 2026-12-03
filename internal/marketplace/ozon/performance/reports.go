package performance

import (
	"context"
	"time"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/ozon/performance/performanceapi"
)

// reportKind says which of the two pay-per-order reports is made.
type reportKind int

const (
	// reportSelected is the report of the products the owner chose (OPA 4.6).
	reportSelected reportKind = iota
	// reportAll is the report of all products.
	reportAll
)

// The states of a report (OPA 5).
const (
	stateOK         = "OK"
	stateError      = "ERROR"
	stateNotStarted = "NOT_STARTED"
	stateRunning    = "IN_PROGRESS"
)

// report makes one pay-per-order report for the days of the window, from the first moment of the first day to the last second of the
// last, in Moscow time, waits for it, downloads it and reads it. The reports are asynchronous (OPA 5): the request gives a number,
// the number's state is looked at, with a wait before every look, until it is «OK» or «ERROR», and then the file is downloaded by the
// number — never by the link the answer gives, so that a link is never followed to another place.
func (c *Cabinet) report(ctx context.Context, conn marketplace.Conn, api *performanceapi.ClientWithResponses, kind reportKind, window marketplace.DaySpan) ([]orderLine, error) {
	begin, err := time.ParseInLocation(time.DateOnly, window.From, msk)
	if err != nil {
		return nil, badCell(pathSelected, 0, window.From)
	}

	end, err := time.ParseInLocation(time.DateOnly, window.To, msk)
	if err != nil {
		return nil, badCell(pathSelected, 0, window.To)
	}

	end = end.Add(24*time.Hour - time.Second)

	method := pathSelected
	if kind == reportAll {
		method = pathAll
	}

	body, err := c.ask(ctx, conn, method, func() (answer, error) {
		if kind == reportAll {
			r, err := api.GenerateAllSkuPromoOrdersReportWithResponse(ctx, &performanceapi.GenerateAllSkuPromoOrdersReportParams{
				TimeBoundsFrom: &begin, TimeBoundsTo: &end,
			})
			if err != nil {
				return answer{}, err
			}

			return answer{r.StatusCode(), r.Body}, nil
		}

		r, err := api.SearchPromoOrdersReportSubmitRequestWithResponse(ctx, performanceapi.SearchPromoOrdersReportSubmitRequestJSONRequestBody{
			From: &begin, To: &end,
		})
		if err != nil {
			return answer{}, err
		}

		return answer{r.StatusCode(), r.Body}, nil
	})
	if err != nil {
		return nil, err
	}

	made, err := decode[performanceapi.ExtstatStatisticsRequestID](body, method)
	if err != nil {
		return nil, err
	}

	uuid := adapterkit.Value(made.UUID)
	if uuid == "" {
		return nil, unreadable(method)
	}

	if err := c.until(ctx, conn, api, uuid); err != nil {
		return nil, err
	}

	file, err := c.ask(ctx, conn, pathDownload, func() (answer, error) {
		r, err := api.DownloadStatisticsWithResponse(ctx, &performanceapi.DownloadStatisticsParams{UUID: &uuid})
		if err != nil {
			return answer{}, err
		}

		return answer{r.StatusCode(), r.Body}, nil
	})
	if err != nil {
		return nil, err
	}

	return parseOrders(file, method, window)
}

// until looks at a report until it is done, waiting before every look. A report that ends in «ERROR» is a refusal with Ozon's words;
// one that is not done after the looks is a refusal that says so, and the reading ends, never loops.
func (c *Cabinet) until(ctx context.Context, conn marketplace.Conn, api *performanceapi.ClientWithResponses, uuid string) error {
	for range maxLooks {
		if err := c.opts.Wait(ctx, pollWait); err != nil {
			return err
		}

		body, err := c.ask(ctx, conn, pathStatus, func() (answer, error) {
			r, err := api.StatisticsCheckWithResponse(ctx, uuid)
			if err != nil {
				return answer{}, err
			}

			return answer{r.StatusCode(), r.Body}, nil
		})
		if err != nil {
			return err
		}

		state, err := decode[performanceapi.ExtstatStatisticsResponse](body, pathStatus)
		if err != nil {
			return err
		}

		switch adapterkit.Value((*string)(state.State)) {
		case stateOK:
			return nil
		case stateError:
			params := map[string]any{"method": pathStatus}
			if words := adapterkit.Value(state.Error); words != "" {
				params["text"] = adapterkit.Cut(words)
			}

			return &marketplace.Refusal{Code: CodeReportFailed, Params: params}
		case stateNotStarted, stateRunning:
		default:
			return unreadable(pathStatus)
		}
	}

	return &marketplace.Refusal{Code: CodeReportNotReady, Params: map[string]any{"method": pathStatus, "looks": maxLooks}}
}
