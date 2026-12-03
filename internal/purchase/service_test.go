package purchase_test

import (
	"context"
	"strings"
	"testing"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/purchase"
	"github.com/prankyman/wyo/internal/settings"
	"github.com/prankyman/wyo/internal/testkit/storekit"
	"github.com/prankyman/wyo/internal/zone"
)

// TestTheServiceCountsTheBellsNoticesAndSaysWhenItCannotRead: an empty database gives the bell no notice of «Закупка»; a
// reading that fails is an error that says it was the purchase notices', never an empty bell that hides it.
func TestTheServiceCountsTheBellsNoticesAndSaysWhenItCannotRead(t *testing.T) {
	t.Parallel()

	s := storekit.Open(t)
	clk := clock.NewFixed(at("2026-12-05", 10))
	zones := zone.NewHolder()
	service := purchase.Service{Store: s, Settings: settings.NewService(s, clk, zones), Zone: zones, Clock: clk}

	if service.Today() != "2026-12-05" {
		t.Fatalf("today %s, want 2026-12-05 in Moscow", service.Today())
	}

	list, err := service.Notices(t.Context())
	if err != nil || len(list) != 0 {
		t.Fatalf("the notices of an empty database: %+v, %v", list, err)
	}

	ended, cancel := context.WithCancel(t.Context())
	cancel()

	if _, err := service.Notices(ended); err == nil || !strings.Contains(err.Error(), "count the purchase notices") {
		t.Fatalf("a reading that fails: %v", err)
	}
}
