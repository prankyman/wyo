package sync

import (
	"context"
	"fmt"

	"github.com/prankyman/wyo/internal/logging"
	"github.com/prankyman/wyo/internal/marketplace"
)

// SecondKeyJob names the requests of a check of a second key in the journal.
const SecondKeyJob = "second_key.check"

// CheckNewSecondKey reads a second key the owner typed for an account and asks the marketplace about it, before anything is
// saved (Plan 12): the key's fields as they are to be kept, or a *marketplace.Refusal naming the field — a field left empty, or
// a key the marketplace refused, on the form's secret field. The key goes to the marketplace only inside the request it is
// for, and nowhere else. ErrUnknownMarketplace when the account's adapter has no second key.
func (e *Engine) CheckNewSecondKey(ctx context.Context, accountID int64, fields marketplace.Key) (marketplace.Key, error) {
	row, adapter, _, err := e.Conn(ctx, accountID, SecondKeyJob)
	if err != nil {
		return nil, err
	}

	user, ok := adapter.(marketplace.SecondKeyUser)
	second := adapter.Describe().Advertising.Second

	if !ok || !second.Has() {
		return nil, fmt.Errorf("%w: %q has no second key", ErrUnknownMarketplace, row.Marketplace)
	}

	kept, err := user.ReadSecondKey(fields)
	if err != nil {
		return nil, err
	}

	target := targetOf(row, adapter, SecondKeyJob)
	target.SecondKey = logging.Secret(marketplace.PackKey(second.Fields, kept))
	target.Second = SecondShown(second, kept)

	if err := user.CheckSecondKey(ctx, e.opts.Caller.Conn(target)); err != nil {
		return nil, onSecretField(err, second.Fields)
	}

	return kept, nil
}

// SecondShown is the second key's field shown in full: its first field that is not secret (a client's number).
func SecondShown(second marketplace.SecondKey, key marketplace.Key) string {
	for _, f := range second.Fields {
		if !f.Secret {
			return key[f.Name]
		}
	}

	return ""
}

// onSecretField puts a refusal of the whole second key on the form's secret field, `second.<the first secret field>`.
func onSecretField(err error, fields []marketplace.KeyField) error {
	refusal, ok := err.(*marketplace.Refusal) //nolint:errorlint // only the refusal itself is placed, never a wrapped one
	if !ok || refusal.Field != "" {
		return err
	}

	placed := *refusal

	for _, f := range fields {
		if f.Secret {
			placed.Field = "second." + f.Name

			break
		}
	}

	return &placed
}
