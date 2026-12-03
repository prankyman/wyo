package performance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
)

// token is a token the cabinet gave and when it ends. margin is the time before its end at which a new one is asked: a tenth of its
// life.
type token struct {
	value   string
	expires time.Time
	margin  time.Duration
}

// ReadSecondKey reads the second key's form without calling anybody: the two fields without the spaces around them, or a refusal
// naming the field that is empty or holds a space or a line break inside (a value copied with its neighbours).
func (c *Cabinet) ReadSecondKey(key marketplace.Key) (marketplace.Key, error) {
	read := marketplace.Key{}

	for _, f := range []struct{ name, path string }{{fieldClientID, pathClientID}, {fieldClientSecret, pathClientSecret}} {
		value := strings.TrimSpace(key[f.name])

		switch {
		case value == "":
			return nil, &marketplace.Refusal{Code: CodeRequired, Field: f.path}
		case strings.ContainsFunc(value, func(r rune) bool { return r <= ' ' || r == 0x7f }):
			return nil, &marketplace.Refusal{Code: CodeSecondKeyUnreadable, Field: f.path}
		}

		read[f.name] = value
	}

	return read, nil
}

// SecondKeyBody is the body of the request for a token (OPA 2): the client's number, its secret and the grant «client_credentials».
func (c *Cabinet) SecondKeyBody(key marketplace.Key) ([]byte, error) {
	if key[fieldClientID] == "" || key[fieldClientSecret] == "" {
		return nil, errors.New("the second key lacks a field")
	}

	return json.Marshal(map[string]string{
		"client_id": key[fieldClientID], "client_secret": key[fieldClientSecret], "grant_type": "client_credentials",
	})
}

// AuthorizeSecond puts the kept token of the key's client into a request: nothing when none is kept. The secret is never put.
func (c *Cabinet) AuthorizeSecond(h http.Header, key marketplace.Key) {
	if t, ok := c.kept(key[fieldClientID]); ok {
		h.Set("Authorization", "Bearer "+t.value)
	}
}

// CheckSecondKey asks a new token with the account's second key, whatever token is kept: a key whose secret was replaced is never
// passed by an old token. A key the cabinet refuses is a refusal with Ozon's words.
func (c *Cabinet) CheckSecondKey(ctx context.Context, conn marketplace.Conn) error {
	if conn.Second == "" {
		return &marketplace.Refusal{Code: CodeRequired, Field: pathClientID}
	}

	c.fetchMu.Lock()
	defer c.fetchMu.Unlock()

	return c.fetch(ctx, conn)
}

func (c *Cabinet) kept(id string) (token, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	t, ok := c.tokens[id]

	return t, ok
}

func (c *Cabinet) forget(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.tokens, id)
}

// fresh says the client's token is kept and is not near its end.
func (c *Cabinet) fresh(id string) bool {
	t, ok := c.kept(id)

	return ok && t.expires.Sub(c.opts.Clock.Now()) > t.margin
}

// ensure makes sure a token is kept that is not near its end: two readings at once ask one.
func (c *Cabinet) ensure(ctx context.Context, conn marketplace.Conn) error {
	if c.fresh(conn.Second) {
		return nil
	}

	c.fetchMu.Lock()
	defer c.fetchMu.Unlock()

	if c.fresh(conn.Second) {
		return nil
	}

	return c.fetch(ctx, conn)
}

// renew asks a new token because the cabinet refused the token that was used; when another reading has already replaced it, there is
// nothing to ask.
func (c *Cabinet) renew(ctx context.Context, conn marketplace.Conn, used string) error {
	c.fetchMu.Lock()
	defer c.fetchMu.Unlock()

	if t, ok := c.kept(conn.Second); ok && t.value != used {
		return nil
	}

	return c.fetch(ctx, conn)
}

// fetch asks the token (OPA 2). The caller puts the second key's body into the request; this function never sees the secret. The
// caller holds fetchMu.
func (c *Cabinet) fetch(ctx context.Context, conn marketplace.Conn) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.origin()+pathToken, nil)
	if err != nil {
		return fmt.Errorf("make the request for a token: %w", err)
	}

	resp, err := conn.Doer.Do(req)
	if err != nil {
		return err
	}

	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxAnswer))
	if err != nil {
		return fmt.Errorf("read the answer to the request for a token: %w", err)
	}

	if !adapterkit.Succeeded(resp.StatusCode) {
		c.forget(conn.Second)

		params := map[string]any{"status": resp.StatusCode}
		if words := ErrorWords(body); words != "" {
			params["text"] = adapterkit.Cut(words)
		}

		return &marketplace.Refusal{Code: CodeSecondKeyRefused, Field: pathClientSecret, Status: resp.StatusCode, Params: params}
	}

	var given struct {
		AccessToken string      `json:"access_token"`
		ExpiresIn   json.Number `json:"expires_in"`
	}

	var seconds int64

	err = json.Unmarshal(body, &given)
	if err == nil {
		seconds, err = given.ExpiresIn.Int64()
	}

	if err != nil || given.AccessToken == "" || seconds <= 0 {
		c.forget(conn.Second)

		return &marketplace.Refusal{Code: CodeTokenUnreadable, Field: pathClientSecret, Status: resp.StatusCode}
	}

	life := time.Duration(seconds) * time.Second

	c.mu.Lock()
	c.tokens[conn.Second] = token{value: given.AccessToken, expires: c.opts.Clock.Now().Add(life), margin: life / 10}
	c.mu.Unlock()

	return nil
}
