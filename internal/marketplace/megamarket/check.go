package megamarket

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/megamarket/mmapi/assortment"
	"github.com/prankyman/wyo/internal/marketplace/megamarket/mmapi/orders"
)

// ReadKey implements marketplace.KeyChecker: the token is one line without spaces. Мегамаркет tells nothing more of a token
// without a call: no end date, no owner (MMC A5).
func (a *Adapter) ReadKey(fields marketplace.Key, _ time.Time) (marketplace.KeyFacts, marketplace.Key, error) {
	token := strings.TrimSpace(fields[fieldToken])

	switch {
	case token == "":
		return marketplace.KeyFacts{}, nil, &marketplace.Refusal{Code: codeRequired, Field: fieldPathToken}
	case strings.IndexFunc(token, unicode.IsSpace) >= 0:
		return marketplace.KeyFacts{}, nil, &marketplace.Refusal{Code: codeKeyUnreadable, Field: fieldPathToken}
	}

	return marketplace.KeyFacts{}, marketplace.Key{fieldToken: token}, nil
}

// CheckKey implements marketplace.KeyChecker:
//
//  1. card/get with limit 1 (the token in X-Merchant-Token) and order/search with count 1 (the token in data.token): a 401 of
//     either refuses the key, «Ключ не принят».
//  2. store/find, every page: the shops. Its 403 only notes that the shops are not listed (the category shops is missing); the
//     account works. The check reads them whole, because the account's shops become what the check gives.
//
// No method names the cabinet or the shop a token belongs to (MMC J3, J4): the profile stays empty, and a token already saved in
// another account is refused by comparing the stored keys, as for any marketplace.
func (a *Adapter) CheckKey(ctx context.Context, conn marketplace.Conn, facts marketplace.KeyFacts) (marketplace.CheckedKey, error) {
	if err := a.probeCards(ctx, conn); err != nil {
		return marketplace.CheckedKey{}, err
	}

	if err := a.probeOrders(ctx, conn); err != nil {
		return marketplace.CheckedKey{}, err
	}

	facts.Categories, facts.MissingCategories = []string{categoryShops}, nil

	shops, err := a.Shops(ctx, conn)

	var refusal *marketplace.Refusal

	switch {
	case errors.As(err, &refusal) && refusal.Status == http.StatusForbidden:
		facts.Categories, facts.MissingCategories, shops = nil, []string{categoryShops}, []marketplace.Shop{}
	case err != nil:
		return marketplace.CheckedKey{}, err
	}

	return marketplace.CheckedKey{KeyFacts: facts, Shops: shops}, nil
}

// probeCards asks card/get for one card.
func (a *Adapter) probeCards(ctx context.Context, conn marketplace.Conn) error {
	client, err := a.assortmentClient(conn)
	if err != nil {
		return err
	}

	res, err := client.PostApiMerchantIntegrationAssortmentV1CardGetWithResponse(ctx, assortment.GetListRequest{Limit: 1})
	if err != nil {
		return err
	}

	if res.StatusCode() != http.StatusOK {
		return refusalOf(res.StatusCode(), res.Body, pathCards)
	}

	return nil
}

// probeOrders asks order/search for one shipment of the two schemes.
func (a *Adapter) probeOrders(ctx context.Context, conn marketplace.Conn) error {
	client, err := a.ordersClient(conn)
	if err != nil {
		return err
	}

	var body orders.OrderSearchRequest

	count := 1
	body.Data.Count, body.Data.ProcessSchemes = &count, processSchemes()

	_, err = searchOnce(ctx, client, body)

	return err
}
