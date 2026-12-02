package yandex

import (
	"context"
	"net/http"
	"slices"
	"strconv"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/yandex/yandexapi"
)

// Products implements marketplace.ProductReader (the part products.read): the whole catalogue of the cabinet, a page of 100
// products at a time, read on from the mark the last page gave; an empty mark starts at the beginning. Яндекс Маркет gives no
// list of changes, so every reading is of the whole catalogue (the description says no ProductChanges) and the mark of the last
// page is empty. A key without the level of the products reads an empty last page and asks nobody.
//
// Archived products are not in it: a request without the filter «archived» gives the products that are not in the archive (the
// description of the filter), and wyo does not ask for the archive.
func (a *Adapter) Products(ctx context.Context, conn marketplace.Conn, mark string) (marketplace.ProductPage, error) {
	if conn.Lacks(categoryProducts) {
		return marketplace.ProductPage{Done: true}, nil
	}

	business, err := a.business(ctx, conn)
	if err != nil {
		return marketplace.ProductPage{}, err
	}

	offers, next, err := a.readOffers(ctx, conn, business, mark, nil)
	if err != nil {
		return marketplace.ProductPage{}, err
	}

	products := make([]marketplace.Product, 0, len(offers))

	for _, m := range offers {
		if p, ok := productOf(m); ok {
			products = append(products, p)
		}
	}

	return marketplace.ProductPage{Products: products, Mark: next, Done: next == ""}, nil
}

// readOffers is THE one function that asks Яндекс Маркет for products (getOfferMappings), used by the catalogue (Products) and by
// the barcodes of an order's lines (readBarcodes). With articles it asks for those articles (at most 100) and gets all of them
// whole, with no page token and no limit, as the description of offerIds says; without them it asks for the page of 100 that
// follows page ("" is the first), and gives the token of the next page ("" at the last).
func (a *Adapter) readOffers(ctx context.Context, conn marketplace.Conn, business int64, page string, articles []string) ([]yandexapi.GetOfferMappingDTO, string, error) {
	client, err := a.client(conn)
	if err != nil {
		return nil, "", err
	}

	params, body := &yandexapi.GetOfferMappingsParams{}, yandexapi.GetOfferMappingsRequest{}

	if articles != nil {
		body.OfferIds = &articles
	} else {
		limit := yandexapi.PageLimit100Truncate(offersPart)
		params.Limit = &limit

		if page != "" {
			params.PageToken = &page
		}
	}

	res, err := client.GetOfferMappingsWithResponse(ctx, business, params, body)
	if err != nil {
		return nil, "", err
	}

	if res.StatusCode() != http.StatusOK || res.JSON200 == nil || res.JSON200.Result == nil {
		return nil, "", refusalOf(res.StatusCode(), res.Body, categoryProducts)
	}

	result := res.JSON200.Result

	return result.OfferMappings, adapterkit.Value(nextToken(result.Paging)), nil
}

// nextToken is the token of the next page of an answer, nil at the last page.
func nextToken(p *yandexapi.PackagingForwardScrollingPagerDTO) *string {
	if p == nil {
		return nil
	}

	return p.NextPageToken
}

// productOf turns Яндекс Маркет's offer into the connector's product: the number the stock is kept by is the seller's article
// (offerId), the card's number is marketSku (none when the offer is not bound to a card). An answer without an offer is no product.
func productOf(m yandexapi.GetOfferMappingDTO) (marketplace.Product, bool) {
	if m.Offer == nil {
		return marketplace.Product{}, false
	}

	p := marketplace.Product{
		Number: m.Offer.OfferId, Article: m.Offer.OfferId, Name: adapterkit.Value(m.Offer.Name),
		Barcodes: slices.Clone(adapterkit.Value(m.Offer.Barcodes)), Archived: adapterkit.Value(m.Offer.Archived),
	}

	if m.Mapping != nil && m.Mapping.MarketSku != nil {
		p.Card = strconv.FormatInt(*m.Mapping.MarketSku, 10)
	}

	return p, true
}
