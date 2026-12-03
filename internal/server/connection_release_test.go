//go:build !wyotest

package server_test

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/outbound"
	"github.com/prankyman/wyo/internal/server"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/testkit/daykit"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// Plan 8a, section B: a released wyo server whose database holds a filled «Внешний API» — saved before the connection to a
// fulfilment centre was switched off — and new orders runs through a made-up hour and starts no exchange. No job of the
// exchange is scheduled, the fulfilment centre's address is not on the outbound gate's list and nothing connects to it,
// the stored row is unchanged, the meta says the connection is off, and «Внешний API» answers as an address that does not
// exist.
func TestAReleasedServerWithAStoredExternalApiStartsNoExchangeAndListsNoFulfilmentCentre(t *testing.T) {
	t.Parallel()

	// The fulfilment centre of the stored row: every connection made to it is counted, whatever is sent over it.
	var connections atomic.Int32

	fc := httptest.NewUnstartedServer(http.NotFoundHandler())
	fc.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			connections.Add(1)
		}
	}
	fc.StartTLS()
	t.Cleanup(fc.Close)

	clk := clock.NewFixed(synckit.Noon())

	gate, err := outbound.New(outbound.Options{Version: "9.9.9"})
	if err != nil {
		t.Fatalf("outbound.New: %v", err)
	}

	var day *daykit.Day

	app := openApp(t, server.Options{
		Clock: clk, Gate: gate, Random: synckit.Middle{}, Location: synckit.Noon().Location(),
		Wait:    func(ctx context.Context, d time.Duration) error { return day.Wait(ctx, d) },
		NewLock: locksOf(&day), Fork: forksOf(&day),
	})

	storeFilledExternalAPIAndNewOrders(t, app, fc.URL, clk.Now())

	before, err := app.Store.Read().Connection(t.Context())
	if err != nil {
		t.Fatalf("Connection before: %v", err)
	}

	exchangeJobs := map[string]bool{}
	for _, job := range app.Exchange.Jobs() {
		exchangeJobs[job.Name] = true
	}

	// A scheduled job of the exchange would run against the made-up clock and call the fulfilment centre: the test stops here.
	for _, job := range app.Jobs() {
		if exchangeJobs[job.Name] {
			t.Fatalf("the job %q of the exchange is scheduled", job.Name)
		}
	}

	day = daykit.New(clk, len(app.Jobs()), clk.Now().Add(time.Hour))

	if err := app.RunWith(t.Context(), func(ctx context.Context) error {
		select {
		case <-day.Done():
		case <-ctx.Done():
		}

		return nil
	}); err != nil {
		t.Fatalf("RunWith: %v", err)
	}

	if n := connections.Load(); n != 0 {
		t.Errorf("the fulfilment centre was connected to %d times", n)
	}

	address, err := url.Parse(fc.URL + "/account")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	if err := gate.Check(outbound.PurposeFulfilment, address); err == nil {
		t.Errorf("the outbound gate lists the fulfilment centre's address %s", fc.URL)
	}

	after, err := app.Store.Read().Connection(t.Context())
	if err != nil {
		t.Fatalf("Connection after: %v", err)
	}

	if !reflect.DeepEqual(before, after) {
		t.Errorf("the stored «Внешний API» changed:\nbefore %+v\nafter  %+v", before, after)
	}

	if status, body := get(t, app.Handler(), "/api/v1/meta"); status != http.StatusOK || !strings.Contains(body, `"fulfilmentCentre":false`) {
		t.Errorf("GET /api/v1/meta: %d %s; want the connection off", status, body)
	}

	if status, body := get(t, app.Handler(), "/api/v1/external-api"); status != http.StatusNotFound || body != `{"error":{"code":"not_found"}}` {
		t.Errorf("GET /api/v1/external-api: %d %s; want an address that does not exist", status, body)
	}
}

// storeFilledExternalAPIAndNewOrders writes what a release before Plan 8a left: «Внешний API» filled with the address
// and its key, and two new FBS orders of a Wildberries account the owner switched off (so that nothing reads it).
func storeFilledExternalAPIAndNewOrders(t *testing.T, app *server.App, address string, now time.Time) {
	t.Helper()

	if err := app.Vault.Put(t.Context(), "fulfilment.key", "fc-key-0000abcd"); err != nil {
		t.Fatalf("Put: %v", err)
	}

	if err := app.Store.Do(t.Context(), func(q *store.Queries) error {
		//nolint:gosec // the name of a secret in the secret store and a made-up key's last four characters, not a secret
		if err := q.PutConnection(t.Context(), store.Connection{
			Address: address, SecretName: "fulfilment.key", KeyLast4: "abcd", State: "working", SellerName: "Продавец",
			CheckedAt: now.Add(-time.Hour),
		}); err != nil {
			return err
		}

		account, err := q.InsertAccount(t.Context(), store.Account{
			Marketplace: "wildberries", Name: "Склад", State: "disabled", SecretName: "account.w.key", KeyLast4: "wxyz",
			DeadlineHours: 48, CreatedAt: now,
		})
		if err != nil {
			return err
		}

		for _, number := range []string{"5001", "5002"} {
			if _, _, err := q.InsertOrder(t.Context(), store.Order{
				AccountID: account.ID, Number: number, Scheme: "fbs", CreatedAt: now, State: "new", UpdatedAt: now,
			}); err != nil {
				return err
			}
		}

		return nil
	}); err != nil {
		t.Fatalf("store the filled «Внешний API» and the orders: %v", err)
	}
}
