package megamarket

import (
	"context"
	"net/http"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/megamarket/mmapi/assortment"
)

// cardsPage is how many cards one card/get page asks for, and how many articles one card/getAttributes names: the largest
// number of the second is not written (MMC J12), so the adapter's cautious choice serves both.
const cardsPage = 100

// stateBlocked is the card status Мегамаркет shows the owner as «карточка заблокирована» (MMC C2): the product keeps it as its
// state. Every other status is read as a card on sale or on its way to it, without a state.
const stateBlocked = "BLOCKED"

// targetMaster asks card/getAttributes for the card's main attributes: its name, its barcodes and its brand (MMC C3).
const targetMaster assortment.GetAttributesRequestTargetFields = "masterAttributes"

// Products implements marketplace.ProductReader (the part products.read): the whole catalogue, every card whatever its status,
// a page of cardsPage cards by card/get (searchAfter, MMC C1), with the name and the barcodes of the page's cards by
// card/getAttributes. Мегамаркет gives no list of changes (MMC J11), so every reading is of the whole catalogue. A product's
// number is the seller's article (offerId), by which the stock is read; its card is Мегамаркет's number (goodsId); a blocked card
// keeps the state BLOCKED.
func (a *Adapter) Products(ctx context.Context, conn marketplace.Conn, mark string) (marketplace.ProductPage, error) {
	client, err := a.assortmentClient(conn)
	if err != nil {
		return marketplace.ProductPage{}, err
	}

	body := assortment.GetListRequest{Limit: cardsPage}
	if mark != "" {
		body.SearchAfter = &mark
	}

	res, err := client.PostApiMerchantIntegrationAssortmentV1CardGetWithResponse(ctx, body)
	if err != nil {
		return marketplace.ProductPage{}, err
	}

	if res.StatusCode() != http.StatusOK || res.JSON200 == nil {
		return marketplace.ProductPage{}, refusalOf(res.StatusCode(), res.Body, pathCards)
	}

	var (
		products []marketplace.Product
		articles []string
		next     string
	)

	if data := res.JSON200.Data; data != nil {
		next = adapterkit.Value(data.SearchAfter)

		for _, c := range adapterkit.Value(data.CardsInfo) {
			if c.OfferId == "" {
				continue
			}

			p := marketplace.Product{Number: c.OfferId, Article: c.OfferId, Card: adapterkit.Number(c.GoodsId)}
			if c.Status != nil && c.Status.Code == stateBlocked {
				p.State = stateBlocked
			}

			articles = append(articles, c.OfferId)
			products = append(products, p)
		}
	}

	if err := a.addAttributes(ctx, client, products, articles); err != nil {
		return marketplace.ProductPage{}, err
	}

	if len(articles) < cardsPage {
		next = ""
	}

	return marketplace.ProductPage{Products: products, Mark: next, Done: next == ""}, nil
}

// addAttributes fills the name, the barcodes and Мегамаркет's number of the products from card/getAttributes, one request for
// the page's articles.
func (a *Adapter) addAttributes(ctx context.Context, client *assortment.ClientWithResponses, products []marketplace.Product, articles []string) error {
	if len(articles) == 0 {
		return nil
	}

	body := assortment.GetAttributesRequest{TargetFields: targetMaster}
	body.Filter = &struct {
		GoodsId *[]int    `json:"goodsId,omitempty"`
		OfferId *[]string `json:"offerId,omitempty"`
	}{OfferId: &articles}

	res, err := client.PostApiMerchantIntegrationAssortmenV1ProductGetAttributeWithResponse(ctx,
		&assortment.PostApiMerchantIntegrationAssortmenV1ProductGetAttributeParams{}, body)
	if err != nil {
		return err
	}

	if res.StatusCode() != http.StatusOK || res.JSON200 == nil {
		return refusalOf(res.StatusCode(), res.Body, pathAttributes)
	}

	at := make(map[string]int, len(products))
	for i, p := range products {
		at[p.Article] = i
	}

	if res.JSON200.Data == nil {
		return nil
	}

	for _, c := range res.JSON200.Data.Cards {
		i, ok := at[c.OfferId]
		if !ok {
			continue
		}

		products[i].Name = adapterkit.Value(c.Name)
		products[i].Barcodes = append([]string{}, adapterkit.Value(c.Barcodes)...)

		if products[i].Card == "" {
			products[i].Card = adapterkit.Number(c.GoodsId)
		}
	}

	return nil
}
