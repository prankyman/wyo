package ozon

import (
	"context"
	"net/http"

	"github.com/prankyman/wyo/internal/marketplace"
)

// The advertising cabinet of Ozon (Plan 12, section C) is read by the package performance, with the account's optional second key,
// and never with the account's own key. The adapter hands the contract's calls over to it.

var (
	_ marketplace.AdvertisingReader = (*Adapter)(nil)
	_ marketplace.SecondKeyUser     = (*Adapter)(nil)
)

// Advertising implements marketplace.AdvertisingReader: the campaigns of the cabinet and their spend for the window of days.
func (a *Adapter) Advertising(ctx context.Context, conn marketplace.Conn, from, to string) (marketplace.AdvertisingWindow, error) {
	return a.cabinet.Advertising(ctx, conn, from, to)
}

// ReadSecondKey implements marketplace.SecondKeyUser.
func (a *Adapter) ReadSecondKey(key marketplace.Key) (marketplace.Key, error) {
	return a.cabinet.ReadSecondKey(key)
}

// CheckSecondKey implements marketplace.SecondKeyUser: it asks one token with the second key.
func (a *Adapter) CheckSecondKey(ctx context.Context, conn marketplace.Conn) error {
	return a.cabinet.CheckSecondKey(ctx, conn)
}

// AuthorizeSecond implements marketplace.SecondKeyUser.
func (a *Adapter) AuthorizeSecond(h http.Header, key marketplace.Key) {
	a.cabinet.AuthorizeSecond(h, key)
}

// SecondKeyBody implements marketplace.SecondKeyUser.
func (a *Adapter) SecondKeyBody(key marketplace.Key) ([]byte, error) {
	return a.cabinet.SecondKeyBody(key)
}
