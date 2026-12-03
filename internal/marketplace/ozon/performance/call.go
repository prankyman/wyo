package performance

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/ozon/performance/performanceapi"
)

// msk is Moscow's time, which the cabinet groups its dates by («Даты в отчётах рекламного кабинета группируются по московскому
// времени», OPA 3).
var msk = time.FixedZone("MSK", 3*60*60)

// origin is the address of the cabinet's host.
func (c *Cabinet) origin() string { return marketplace.Origin(c.opts.TestBase, Host) }

// client is the generated client, always built on the engine's Conn.
func (c *Cabinet) client(conn marketplace.Conn) (*performanceapi.ClientWithResponses, error) {
	return performanceapi.NewClientWithResponses(c.origin(), performanceapi.WithHTTPClient(conn.Doer))
}

// yesterday is yesterday in Moscow: the earliest day the pay-per-click products can be asked from (OPA 4.3).
func (c *Cabinet) yesterday() string {
	return c.opts.Clock.Now().In(msk).AddDate(0, 0, -1).Format(time.DateOnly)
}

// answer is what one request gave: its status, and its body.
type answer struct {
	status int
	body   []byte
}

// ask sends one request of the cabinet with the kept token. The cabinet's refusal of a token is not documented (OPA gap 1), so any
// 4xx answer but «not found» asks one new token, once, and repeats the request once; a second refusal is the request's own refusal
// with Ozon's words. A 429 or a server error never gets here: the caller makes them a limit or an error to come back later. method is
// the cabinet's method as the description file writes it.
func (c *Cabinet) ask(ctx context.Context, conn marketplace.Conn, method string, send func() (answer, error)) ([]byte, error) {
	if err := c.ensure(ctx, conn); err != nil {
		return nil, err
	}

	for repeated := false; ; repeated = true {
		used, _ := c.kept(conn.Second)

		got, err := send()
		if err != nil {
			return nil, readable(err, method)
		}

		switch {
		case adapterkit.Succeeded(got.status):
			return got.body, nil
		case !repeated && refusesToken(got.status):
			if err := c.renew(ctx, conn, used.value); err != nil {
				return nil, err
			}
		default:
			return nil, refused(method, got)
		}
	}
}

// refusesToken says an answer may be the cabinet's refusal of the token.
func refusesToken(status int) bool {
	return status >= http.StatusBadRequest && status < http.StatusInternalServerError &&
		status != http.StatusNotFound && status != http.StatusTooManyRequests
}

// refused is the refusal of a request: its status, its method and Ozon's words.
func refused(method string, got answer) *marketplace.Refusal {
	params := map[string]any{"status": got.status, "method": method}
	if words := ErrorWords(got.body); words != "" {
		params["text"] = adapterkit.Cut(words)
	}

	return &marketplace.Refusal{Code: CodeRequestRefused, Status: got.status, Params: params}
}

// unreadable is the refusal of an answer that is not the shape the description file gives.
func unreadable(method string) *marketplace.Refusal {
	return &marketplace.Refusal{Code: CodeAnswerUnreadable, Params: map[string]any{"method": method}}
}

// readable turns the generated client's failure to read an answer into a refusal naming the method; a failure of the call itself
// (no connection, a limit met, the end of the context) stays as it is.
func readable(err error, method string) error {
	var (
		syntax *json.SyntaxError
		kind   *json.UnmarshalTypeError
		moment *time.ParseError
	)

	if errors.As(err, &syntax) || errors.As(err, &kind) || errors.As(err, &moment) {
		return unreadable(method)
	}

	return err
}

// decode reads an answer's body as the shape the description file gives.
func decode[T any](body []byte, method string) (T, error) {
	var out T

	if err := json.Unmarshal(body, &out); err != nil {
		return out, unreadable(method)
	}

	return out, nil
}
