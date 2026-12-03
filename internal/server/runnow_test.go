package server_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/prankyman/wyo/internal/buildinfo"
	"github.com/prankyman/wyo/internal/config"
	"github.com/prankyman/wyo/internal/server"
)

// Only a build for development and tests runs the exchange's jobs (POST /__test/exchange/run, while the connection to a
// fulfilment centre is switched on by its start flag), the readings of the orders (POST /__test/orders/run, without the
// 5 minutes «Обновить» waits), of the money documents (POST /__test/money/run, without the day the job waits, Plan 11) and of the
// advertising (POST /__test/advertising/run, Plan 12) on request; a released wyo server has no such address, whatever the start flag says, and
// the interface's fallback answers it with the start page's refusal, never with a run.
func TestTheExchangeAndTheReadingsRunOnRequestOnlyInATestBuild(t *testing.T) {
	t.Parallel()

	app := openApp(t, server.Options{Config: config.Config{Test: config.TestSettings{FulfilmentCentre: true}}})

	for _, path := range []string{"/__test/exchange/run", "/__test/orders/run", "/__test/money/run", "/__test/advertising/run"} {
		rec := httptest.NewRecorder()
		app.Handler().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, nil))

		if ran := rec.Code == http.StatusNoContent; ran != buildinfo.TestBuild {
			t.Fatalf("%s: status %d in a build where the test address exists: %v", path, rec.Code, buildinfo.TestBuild)
		}
	}
}
