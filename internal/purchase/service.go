package purchase

import (
	"context"
	"fmt"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/notices"
	"github.com/prankyman/wyo/internal/settings"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/zone"
)

// Service counts «Закупка» from a database: for the wyo server's own API, the card of «Обзор» and the bell (a notices.Source).
type Service struct {
	Store    *store.Store
	Settings *settings.Service
	Zone     *zone.Holder
	Clock    clock.Clock
	// Registry gives the category of the key that opens each marketplace's goods on their way (Plan 14); nil reads none.
	Registry *marketplace.Registry
}

// Today is today in the owner's zone.
func (s Service) Today() string { return s.Zone.Today(s.Clock.Now()) }

// List reads and counts every product of «Закупка».
func (s Service) List(ctx context.Context) (Input, []Product, error) {
	d, err := s.Settings.Purchase(ctx)
	if err != nil {
		return Input{}, nil, err
	}

	in, err := Read(ctx, s.Store.Read(), s.Today(), s.Zone.Location(), d)
	if err != nil {
		return in, nil, err
	}

	in.OnTheWayCategories = CategoriesOf(s.Registry)

	return in, List(in), nil
}

// Notices implements notices.Source: the products it is time to order and the entries ordered from a supplier past their day.
func (s Service) Notices(ctx context.Context) ([]notices.Notice, error) {
	in, list, err := s.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("count the purchase notices: %w", err)
	}

	return NoticesOf(OverviewOf(list, in.Today)), nil
}
