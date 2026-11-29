package httpapi

import (
	"fmt"
	"net/http"

	"github.com/prankyman/wyo/internal/refusal"
)

// connectionPaths are the addresses of the connection to a fulfilment centre, as api/wyo.yaml writes them: «Внешний API»
// and its four sub-addresses, the hand-overs, «Передать заново» of an order, the card «Внешний API» of «Обзор» and the
// fulfilment centre's notifications (Plan 8a, section B.2).
var connectionPaths = []string{
	"/api/v1/external-api",
	"/api/v1/external-api/check",
	"/api/v1/external-api/warehouses",
	"/api/v1/external-api/marketplaces",
	"/api/v1/external-api/events",
	"/api/v1/handovers",
	"/api/v1/handovers/{id}",
	"/api/v1/handovers/{id}/retry",
	"/api/v1/handovers/{id}/shipping-point",
	"/api/v1/orders/{id}/exchange/retry",
	"/api/v1/overview/external-api",
	"/hooks/fulfilment/{text}",
}

// hideConnection answers every address of the connection, with every method, as an address that does not exist, before
// anything else looks at the call: the connection is switched off (Info.FulfilmentCentre). described are the addresses
// of api/wyo.yaml; an address of the list the description does not have stops the start, so a mistyped one can never
// leave its call open.
func hideConnection(next http.Handler, described map[string][]string) (http.Handler, error) {
	hidden := http.NewServeMux()

	for _, path := range connectionPaths {
		if _, ok := described[path]; !ok {
			return nil, fmt.Errorf("the connection's address %q is not in api/wyo.yaml", path)
		}

		hidden.HandleFunc(path, func(w http.ResponseWriter, _ *http.Request) {
			refusal.Code(w, http.StatusNotFound, "not_found")
		})
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if h, pattern := hidden.Handler(r); pattern != "" {
			h.ServeHTTP(w, r)

			return
		}

		next.ServeHTTP(w, r)
	}), nil
}
