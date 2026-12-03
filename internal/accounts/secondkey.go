package accounts

import (
	"context"
	"fmt"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/sync"
)

// SaveSecondKey keeps an account's second key (Plan 12) after the marketplace accepted it: the key itself in the secret store
// only, sealed, and the rest — its field shown in full, the last four characters of its secret, its state — with the account.
// A key saved before is replaced, under the same name in the secret store. A field left empty or a key the marketplace refused
// is a *marketplace.Refusal naming its field, and nothing is saved.
func (s *Service) SaveSecondKey(ctx context.Context, id int64, key marketplace.Key) (View, error) {
	row, err := s.opts.Store.Read().Account(ctx, id)
	if err != nil {
		return View{}, err
	}

	kept, err := s.opts.Engine.CheckNewSecondKey(ctx, id, key)
	if err != nil {
		return View{}, err
	}

	adapter, _ := s.opts.Registry.Get(row.Marketplace) // the engine found it
	second := adapter.Describe().Advertising.Second

	before, found, err := s.opts.Store.Read().SecondKey(ctx, id)
	if err != nil {
		return View{}, err
	}

	name := before.SecretName
	if !found {
		if name, err = secretName(); err != nil {
			return View{}, err
		}
	}

	if err := s.opts.Keys.Put(ctx, name, marketplace.PackKey(second.Fields, kept)); err != nil {
		return View{}, fmt.Errorf("keep the second key: %w", err)
	}

	now := s.opts.Clock.Now()
	saved := store.SecondKeyRow{
		AccountID: id, SecretName: name, Shown: sync.SecondShown(second, kept), Last4: marketplace.LastFour(second.Fields, kept),
		State: store.SecondKeyChecked, LastCheckAt: now, SavedAt: now,
	}

	if err := s.opts.Store.Do(ctx, func(q *store.Queries) error { return q.PutSecondKey(ctx, saved) }); err != nil {
		return View{}, err
	}

	return s.Get(ctx, id)
}

// DeleteSecondKey forgets an account's second key: the key leaves the secret store, and its marketplace's advertising cabinet
// is read no more. The spend already read stays. An account without one is answered as it is.
func (s *Service) DeleteSecondKey(ctx context.Context, id int64) (View, error) {
	row, found, err := s.opts.Store.Read().SecondKey(ctx, id)
	if err != nil || !found {
		if err != nil {
			return View{}, err
		}

		return s.Get(ctx, id)
	}

	if err := s.opts.Store.Do(ctx, func(q *store.Queries) error { return q.DeleteSecondKey(ctx, id) }); err != nil {
		return View{}, err
	}

	if err := s.opts.Keys.Delete(ctx, row.SecretName); err != nil {
		return View{}, fmt.Errorf("delete the second key: %w", err)
	}

	return s.Get(ctx, id)
}
