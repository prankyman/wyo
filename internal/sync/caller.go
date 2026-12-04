package sync

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/journal"
	"github.com/prankyman/wyo/internal/logging"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/schedule"
	"github.com/prankyman/wyo/internal/version"
)

const (
	// callDeadline is the longest one call may last.
	callDeadline = 30 * time.Second
	// maxWaitInPlace is the longest the caller waits for a budget or a 429 before it gives up and the job comes back
	// at its next moment.
	maxWaitInPlace = 30 * time.Second
	// maxErrorBody is how much of a refusal's body is read for its code and text.
	maxErrorBody = 64 * 1024
	// redirectCode is the journal's error code of a redirect, which the caller refuses.
	redirectCode = "redirect"
	// hostNotDeclared is the journal's error code of a request an adapter refused before it left, for its host.
	hostNotDeclared = "host_not_declared"
	// fileLinkPath is how the journal names the path of a request to a file link (a route with NoKey): the link holds a
	// token, so neither its path nor its query is ever written. The journal page words it («файл по ссылке маркетплейса»,
	// src/routes/(app)/journal/+page.svelte), so it is kept as it is: the rows already written carry it.
	fileLinkPath = "{label file}"
	// programName is how a request names the program in a marketplace's own header (Description.ProgramHeader), before
	// its version; User-Agent names it the same way (internal/outbound).
	programName = "wyo"
)

// repeatDelays are the waits before the second and the third attempt of a reading that met no answer or a server error;
// each is shifted at random by up to a fifth either way.
var repeatDelays = []time.Duration{time.Second, 3 * time.Second}

// ErrNotDeclared is a request that matches none of its adapter's routes; it never leaves.
var ErrNotDeclared = errors.New("the request matches no route its adapter declared")

// ErrNoSecondKey is a request of a route that needs the account's second key (Plan 12) for an account that has none, or to an
// adapter that has no second key; it never leaves.
var ErrNoSecondKey = errors.New("the route needs the account's second key, and the account has none")

// Keys reads a key from the secret store; *secretbox.Vault does.
type Keys interface {
	Get(ctx context.Context, name string) (string, error)
}

// CallerOptions builds a Caller.
type CallerOptions struct {
	// Client is the marketplaces' client of internal/outbound: it names the program, refuses an address outside the list,
	// hands a redirect back and ends a call after 30 seconds.
	Client  marketplace.Doer
	Keys    Keys
	Journal *journal.Journal
	Clock   clock.Clock
	// Wait waits for the budget and between repeats; nil is a real timer.
	Wait schedule.Waiter
	// Random shifts the repeats; nil is the system's secure source.
	Random schedule.Random
	Log    *slog.Logger
}

// Caller is the one way a request reaches a marketplace.
type Caller struct {
	opts   CallerOptions
	budget *Budget
	places *places
}

// NewCaller returns the caller.
func NewCaller(o CallerOptions) *Caller {
	if o.Wait == nil {
		o.Wait = schedule.TimerWaiter
	}

	if o.Random == nil {
		o.Random = schedule.CryptoRandom{}
	}

	return &Caller{opts: o, budget: NewBudget(), places: newPlaces()}
}

// Endpoint is what the caller needs of the side it calls: the requests it may send, their limits, how the key goes into a
// request and how a refusal is read. Every marketplace adapter is one; the fulfilment-centre client's endpoint is the
// other (internal/fulfilment).
type Endpoint interface {
	Describe() marketplace.Description
	Routes() []marketplace.Route
	Limit(group string, test bool) (marketplace.LimitGroup, bool)
	Authorize(h http.Header, key marketplace.Key)
	ErrorOf(status int, body []byte) (code, text string)
}

// Target is whom a Conn calls for: an endpoint, an account (0 for a key checked before it is saved, or for the fulfilment
// centre), whether its key is a test key, the job, and the key — by its name in the secret store, read at every call, or
// given for a check. Client, when given, is the outbound gate's client of another purpose (the fulfilment centre's); the
// caller's own client of the marketplaces is used otherwise.
type Target struct {
	Adapter    Endpoint
	AccountID  int64
	Test       bool
	Job        string
	SecretName string
	Key        logging.Secret
	Client     marketplace.Doer
	// Missing are the categories the account's key lacked at its last check (marketplace.Conn.Missing).
	Missing []string
	// Profile is the seller profile the account's key belongs to (marketplace.Conn.Profile).
	Profile string
	// MaxWait is the longest this target's requests wait in place for the budget or a 429 before the job comes back at its next
	// moment; zero is the caller's own 30 seconds. The money documents' job waits longer (Plan 11): a marketplace that allows
	// one request of them a minute would otherwise never read a document of two requests.
	MaxWait time.Duration
	// The account's second key (Plan 12), for a route that needs it (marketplace.KeySecond): by its name in the secret store, read at
	// every call, or given for a check before it is saved; Second is its field that is not secret (marketplace.Conn.Second).
	SecondSecretName string
	SecondKey        logging.Secret
	Second           string
}

// Conn gives an adapter the caller for one target.
func (c *Caller) Conn(t Target) marketplace.Conn {
	d := &doer{caller: c, target: t, desc: t.Adapter.Describe()}

	return marketplace.Conn{Doer: d, Test: t.Test, Missing: t.Missing, Profile: t.Profile, Second: t.Second, OnRefused: d.refused, OnNoted: d.noted}
}

// refused writes the journal's row of a request the adapter refused before it left: its method, that it was a file link,
// and its host; never its path or query, which hold the link's signature.
func (d *doer) refused(ctx context.Context, method, host string) {
	d.caller.opts.Journal.Record(ctx, journal.Entry{
		AccountID: d.target.AccountID, Marketplace: d.desc.Code, Method: method, Path: fileLinkPath, Outcome: journal.Refused,
		ErrorCode: hostNotDeclared, ErrorText: "refused before sending: the host " + host + " is not one the marketplace's adapter declares",
		Job: d.target.Job,
	})
}

// noted journals what the adapter left out of an answer it read (marketplace.Conn.Noted): a row of the account and the job, done,
// by the route's method and path, the adapter's code and the marketplace's word.
func (d *doer) noted(ctx context.Context, method, path, code, text string) {
	d.caller.opts.Journal.Record(ctx, journal.Entry{
		AccountID: d.target.AccountID, Marketplace: d.desc.Code, Method: method, Path: path, Outcome: journal.Done,
		ErrorCode: code, ErrorText: text, Job: d.target.Job,
	})
}

type doer struct {
	caller *Caller
	target Target
	// desc is the endpoint's description, asked once for the Conn and not at every request.
	desc marketplace.Description
}

// attempt is one request sent and what came of it.
type attempt struct {
	res      *http.Response
	status   int
	outcome  string
	code     string
	text     string
	retry429 time.Duration
}

// Do sends a request the way the contract promises: declared, within the budget, with the key, repeated when it may be.
func (d *doer) Do(req *http.Request) (*http.Response, error) {
	adapter := d.target.Adapter

	route, host, ok := marketplace.MatchRoute(adapter.Routes(), req.Method, req.URL)
	if !ok {
		return nil, fmt.Errorf("%w: %s %s", ErrNotDeclared, req.Method, journal.Placeholders(req.URL.Path))
	}

	if !listsHost(adapter, host) {
		return nil, fmt.Errorf("%w: %s %s goes to a host the adapter does not list", ErrNotDeclared, req.Method, journal.Placeholders(req.URL.Path))
	}

	limit, ok := adapter.Limit(route.Group, d.target.Test)
	if !ok {
		return nil, fmt.Errorf("%w: the limit group %q of %s is not declared", ErrNotDeclared, route.Group, route.Template)
	}

	if route.Key == marketplace.KeySecond && !d.hasSecondKey() {
		return nil, fmt.Errorf("%w: %s %s", ErrNoSecondKey, req.Method, route.Template)
	}

	key := d.budgetKey(limit, host)
	repeats := 0

	for {
		if err := d.caller.takeBudget(req.Context(), key, limit, d.maxWait()); err != nil {
			return nil, err
		}

		a, err := d.send(req, route, key, limit)
		if err != nil {
			return nil, err
		}

		next, err := d.decide(req, route, a, &repeats)
		if !next {
			return a.res, err
		}
	}
}

// budgetKey names the budget a request draws from: the seller's, when the account's key was found to belong to a seller —
// the marketplaces count their limits per seller, so every account of one seller draws from one budget (Plan 12, section K:
// «More shops, less requests per shop») — and the account's own otherwise (a key checked before it is saved).
// A group whose limit is one for every account (marketplace.LimitGroup.Global) draws from one budget of the marketplace.
func (d *doer) budgetKey(limit marketplace.LimitGroup, host string) BudgetKey {
	switch {
	case limit.Global:
		return BudgetKey{Seller: d.desc.Code + ":*", Group: limit.Name, Host: host}
	case d.target.Profile != "":
		return BudgetKey{Seller: d.desc.Code + ":" + d.target.Profile, Group: limit.Name, Host: host}
	default:
		return BudgetKey{AccountID: d.target.AccountID, Group: limit.Name, Host: host}
	}
}

// hasSecondKey says the target has a second key and its adapter can use one.
func (d *doer) hasSecondKey() bool {
	_, user := d.target.Adapter.(marketplace.SecondKeyUser)

	return user && d.desc.Advertising.Second.Has() && (d.target.SecondSecretName != "" || d.target.SecondKey.Reveal() != "")
}

// hostLister is an endpoint that lists the hosts it calls; every marketplace adapter does (marketplace.Adapter.Hosts). The
// fulfilment centre's endpoint does not: it is called through the client of its own purpose, at the owner's address.
type hostLister interface{ Hosts() []string }

// listsHost says whether a request may go to the host: every request goes only to a host its own adapter lists. The
// outbound gate's list is the union of the hosts of all the adapters, so a route that names no host would otherwise carry
// one adapter's key to another adapter's host; only this check keeps it off. An empty entry never counts. An endpoint that
// lists no hosts is not checked here; its own client's gate is.
func listsHost(e Endpoint, host string) bool {
	lister, ok := e.(hostLister)
	if !ok {
		return true
	}

	return slices.ContainsFunc(lister.Hosts(), func(pattern string) bool {
		return pattern != "" && marketplace.HostMatches(pattern, host)
	})
}

// decide says whether to send the request again, after waiting as needed, or what to hand back.
func (d *doer) decide(req *http.Request, route marketplace.Route, a attempt, repeats *int) (bool, error) {
	ctx := req.Context()

	switch a.outcome {
	case journal.Limited:
		retryAt := d.caller.opts.Clock.Now().Add(a.retry429)
		if route.Write || a.retry429 > d.maxWait() {
			return false, &marketplace.CallError{Outcome: journal.Limited, Status: a.status, Code: a.code, RetryAt: retryAt}
		}

		return true, d.caller.opts.Wait(ctx, a.retry429)
	case journal.NoConnection, journal.ServerError:
		if route.Write || *repeats >= len(repeatDelays) {
			return false, &marketplace.CallError{Outcome: a.outcome, Status: a.status, Code: a.code}
		}

		delay := d.caller.shifted(repeatDelays[*repeats])
		*repeats++

		return true, d.caller.opts.Wait(ctx, delay)
	case journal.Refused:
		if a.code == redirectCode {
			return false, &marketplace.CallError{Outcome: journal.Refused, Status: a.status, Code: redirectCode}
		}
	}

	return false, nil
}

// maxWait is the longest the target's requests wait in place.
func (d *doer) maxWait() time.Duration {
	if d.target.MaxWait > 0 {
		return d.target.MaxWait
	}

	return maxWaitInPlace
}

// takeBudget waits until the budget allows a call, or gives up when the wait is longer than the target waits in place.
func (c *Caller) takeBudget(ctx context.Context, key BudgetKey, limit marketplace.LimitGroup, maxWait time.Duration) error {
	for {
		wait := c.budget.Take(key, limit, c.opts.Clock.Now())
		if wait == 0 {
			return nil
		}

		if wait > maxWait {
			return &marketplace.CallError{Outcome: journal.Limited, RetryAt: c.opts.Clock.Now().Add(wait)}
		}

		if err := c.opts.Wait(ctx, wait); err != nil {
			return err
		}
	}
}

// shifted moves a delay at random by up to a fifth either way.
func (c *Caller) shifted(d time.Duration) time.Duration {
	fifth := int64(d / 5)

	return d - time.Duration(fifth) + time.Duration(c.opts.Random.Int64N(2*fifth+1))
}

// secret is the key of the target a route needs, read now: the account's own, or its second key (marketplace.KeySecond).
func (d *doer) secret(ctx context.Context, route marketplace.Route) (string, error) {
	name, given, what := d.target.SecretName, d.target.Key, "key"
	if route.Key == marketplace.KeySecond {
		name, given, what = d.target.SecondSecretName, d.target.SecondKey, "second key"
	}

	if name == "" {
		return given.Reveal(), nil
	}

	value, err := d.caller.opts.Keys.Get(ctx, name)
	if err != nil {
		return "", fmt.Errorf("read the account's %s: %w", what, err)
	}

	return value, nil
}

// authorize puts the key a route needs into the request: the account's own key in its headers, the way its adapter wants it, or
// in the field of its body the route names (Route.KeyField);
// for a route of the second key, only what the second key gives (a token the adapter keeps), or, for the request for a token,
// the body the adapter makes of the second key. A route of a file link carries no key. It returns the key's secret fields.
func (d *doer) authorize(out *http.Request, route marketplace.Route, secret string) ([]string, error) {
	if route.Key != marketplace.KeySecond {
		fields := d.desc.KeyFields
		unpacked := marketplace.UnpackKey(fields, secret)

		switch {
		case route.KeyField != "" && len(fields) > 0:
			return unpacked.Secrets(fields), keyIntoField(out, route.KeyField, unpacked[fields[0].Name])
		case !route.NoKey:
			d.target.Adapter.Authorize(out.Header, unpacked)
		}

		return unpacked.Secrets(fields), nil
	}

	user, _ := d.target.Adapter.(marketplace.SecondKeyUser) // hasSecondKey said it is one
	fields := d.desc.Advertising.Second.Fields
	unpacked := marketplace.UnpackKey(fields, secret)
	secrets := unpacked.Secrets(fields)

	if !route.KeyBody {
		user.AuthorizeSecond(out.Header, unpacked)

		return secrets, nil
	}

	body, err := user.SecondKeyBody(unpacked)
	if err != nil {
		return secrets, fmt.Errorf("make the second key's body: %w", err)
	}

	out.Body, out.ContentLength = io.NopCloser(bytes.NewReader(body)), int64(len(body))
	out.Header.Set("Content-Type", "application/json")

	return secrets, nil
}

// keyIntoField puts the key into the field of the request's JSON body that path names (names joined by dots), making the objects
// on the way that the body lacks. A body that is not a JSON object, or a field on the way that is not one, stops the request
// before it leaves; the error never holds the key or the body.
func keyIntoField(out *http.Request, path, key string) error {
	var raw []byte

	if out.Body != nil && out.Body != http.NoBody {
		read, err := io.ReadAll(out.Body)
		_ = out.Body.Close()

		if err != nil {
			return fmt.Errorf("read the request's body to put the key into %s: %w", path, err)
		}

		raw = read
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()

	var body map[string]any
	if err := dec.Decode(&body); err != nil || body == nil {
		return fmt.Errorf("the request's body is not a JSON object, so the key cannot go into %s", path)
	}

	names := strings.Split(path, ".")
	at := body

	for _, name := range names[:len(names)-1] {
		next, has := at[name]
		if !has {
			made := map[string]any{}
			at[name], at = made, made

			continue
		}

		object, ok := next.(map[string]any)
		if !ok {
			return fmt.Errorf("the field %s of the request's body is not a JSON object, so the key cannot go into %s", name, path)
		}

		at = object
	}

	at[names[len(names)-1]] = key

	filled, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("write the request's body with the key in %s: %w", path, err)
	}

	out.Body, out.ContentLength = io.NopCloser(bytes.NewReader(filled)), int64(len(filled))
	out.Header.Set("Content-Type", "application/json")

	return nil
}

// send sends one attempt and writes its journal row.
func (d *doer) send(req *http.Request, route marketplace.Route, key BudgetKey, limit marketplace.LimitGroup) (attempt, error) {
	secret, err := d.secret(req.Context(), route)
	if err != nil {
		return attempt{}, err
	}

	ctx, cancelDeadline := context.WithTimeout(req.Context(), callDeadline)

	free, err := d.place(req.Context(), ctx)
	if err != nil {
		cancelDeadline()

		return attempt{}, err
	}

	// The attempt ends, and its place among the account's requests in flight is free, when its answer is read.
	cancel := func() {
		free()
		cancelDeadline()
	}

	out, err := prepared(ctx, req)
	if err != nil {
		cancel()

		return attempt{}, err
	}

	if header := d.desc.ProgramHeader; header != "" {
		out.Header.Set(header, programName+"/"+version.Version)
	}

	// The secret store keeps one text per key; the adapter is given the key's fields (marketplace.UnpackKey), and the
	// journal is told every secret field, so that none of them is ever written.
	secrets, err := d.authorize(out, route, secret)
	if err != nil {
		cancel()

		return attempt{}, err
	}

	clk := d.caller.opts.Clock
	started := clk.Now()
	client := d.caller.opts.Client
	if d.target.Client != nil {
		client = d.target.Client
	}

	res, err := client.Do(out)
	elapsed := clk.Now().Sub(started)

	entry := journal.Entry{
		AccountID: d.target.AccountID, Marketplace: d.desc.Code, Method: req.Method, Path: journalPath(route),
		Duration: elapsed, Job: d.target.Job,
	}

	if err != nil {
		cancel()

		entry.Outcome, entry.ErrorText = journal.NoConnection, failureText(err, route)
		d.caller.opts.Journal.Record(req.Context(), entry, secrets...)

		if ctxErr := req.Context().Err(); ctxErr != nil {
			return attempt{}, ctxErr
		}

		return attempt{outcome: journal.NoConnection}, nil
	}

	a := d.read(res, limit, cancel)
	a.retry429 = d.caller.budget.Observe(key, limit, clk.Now(), res.StatusCode, res.Header)

	entry.Status, entry.Outcome, entry.ErrorCode, entry.ErrorText = a.status, a.outcome, a.code, a.text
	d.caller.opts.Journal.Record(req.Context(), entry, secrets...)

	if a.outcome == journal.ServerError || a.outcome == journal.Limited || a.code == redirectCode {
		_ = res.Body.Close()
		a.res = nil
	}

	return a, nil
}

// journalPath is the path the journal names for a route: the route's template, or, for a request to a file link, only
// that it was one.
func journalPath(route marketplace.Route) string {
	if route.NoKey {
		return fileLinkPath
	}

	return route.Template
}

// failureText is what the journal keeps of a request that got no answer. The client's error repeats the address it was
// asked for, and the address of a file link holds a token, so for such a route only the cause is kept.
func failureText(err error, route marketplace.Route) string {
	var addressed *url.Error

	if route.NoKey && errors.As(err, &addressed) {
		return addressed.Err.Error()
	}

	return err.Error()
}

// read classifies an answer. A success keeps its body for the adapter (the call's deadline ends when the adapter closes
// it); anything else has its body read for the refusal's code and text and handed on as read.
func (d *doer) read(res *http.Response, limit marketplace.LimitGroup, cancel context.CancelFunc) attempt {
	a := attempt{res: res, status: res.StatusCode, outcome: journal.OutcomeOf(res.StatusCode, limit.LimitStatus)}

	if res.StatusCode < http.StatusMultipleChoices {
		res.Body = &cancelOnClose{ReadCloser: res.Body, cancel: cancel}

		return a
	}

	body, _ := io.ReadAll(io.LimitReader(res.Body, maxErrorBody)) // a body cut short still has its code and text
	_ = res.Body.Close()

	cancel()

	res.Body = io.NopCloser(bytes.NewReader(body))

	if res.StatusCode < http.StatusBadRequest {
		a.code = redirectCode
	} else {
		a.code, a.text = d.target.Adapter.ErrorOf(res.StatusCode, body)
	}

	return a
}

// prepared is the request of one attempt: the same method, address, headers and body, under the attempt's deadline.
func prepared(ctx context.Context, req *http.Request) (*http.Request, error) {
	out := req.Clone(ctx)

	if req.Body != nil && req.Body != http.NoBody {
		if req.GetBody == nil {
			return nil, errors.New("a request with a body that cannot be read twice")
		}

		body, err := req.GetBody()
		if err != nil {
			return nil, fmt.Errorf("read the request's body again: %w", err)
		}

		out.Body = body
	}

	return out, nil
}

// cancelOnClose ends an attempt's deadline when the adapter has read and closed the answer.
type cancelOnClose struct {
	io.ReadCloser

	cancel context.CancelFunc
}

func (c *cancelOnClose) Close() error {
	err := c.ReadCloser.Close()
	c.cancel()

	return err
}
