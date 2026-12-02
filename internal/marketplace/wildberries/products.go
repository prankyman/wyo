package wildberries

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
)

// cardsPageSize is how many cards one request of the list of cards asks for: «settings.cursor.limit» is at most 100
// (02-items.yaml, postV2GetCardsList; STK W§3).
const cardsPageSize = 100

// cardsRequest is the body of the list of cards: the cards that are not in the trash, sorted by the time of change
// ascending, as the file asks for a reading of «только карточки, созданные или обновлённые после предыдущей выгрузки», from
// the cursor of the last answer.
type cardsRequest struct {
	Settings struct {
		Sort struct {
			Ascending bool `json:"ascending"`
		} `json:"sort"`
		Cursor struct {
			Limit     int    `json:"limit"`
			UpdatedAt string `json:"updatedAt,omitempty"`
			NmID      int    `json:"nmID,omitempty"`
		} `json:"cursor"`
	} `json:"settings"`
}

// The mark of a page is the cursor of Wildberries' answer: the time of the last card's change as Wildberries wrote it, a
// separator, and the card's number («Скопируйте "updatedAt","nmID" из cursor ответа и вставьте в cursor запроса»).
const markSeparator = "#"

func packMark(updatedAt string, nmID int) string {
	return updatedAt + markSeparator + strconv.Itoa(nmID)
}

// unpackMark reads a mark back; one the adapter did not make, or an empty one, is no cursor: the reading starts at the
// beginning.
func unpackMark(mark string) (string, int, bool) {
	at, number, found := strings.Cut(mark, markSeparator)
	nmID, err := strconv.Atoi(number)

	return at, nmID, found && at != "" && err == nil
}

// contentOrigin is the host of the catalogue for an account: the sandbox for a test key (02-items.yaml gives the list of cards
// a sandbox host).
func (a *Adapter) contentOrigin(test bool) string {
	if test {
		return a.origin(hostContentSandbox)
	}

	return a.origin(hostContent)
}

// Products implements marketplace.ProductReader (POST /content/v2/get/cards/list, 100 cards a page, the oldest change first).
// One product is one size of a card: its number is the size's chrtID, the card's number nmID is the other number, the
// article is the seller's vendorCode, the name is the card's title, and the barcodes are the size's skus. A card in the trash
// is not in the answer (02-items.yaml), so a whole reading drops it. A page of fewer cards than asked is the last, and its
// mark is the cursor a reading of changes starts from; an answer without a cursor (nothing left) keeps the mark it was
// asked from. A key without the category «Контент» reads an empty last page.
func (a *Adapter) Products(ctx context.Context, conn marketplace.Conn, mark string) (marketplace.ProductPage, error) {
	if conn.Lacks(categoryContent) {
		return marketplace.ProductPage{Mark: mark, Done: true}, nil
	}

	client, err := itemsClient(conn, a.contentOrigin(conn.Test))
	if err != nil {
		return marketplace.ProductPage{}, err
	}

	var request cardsRequest

	request.Settings.Sort.Ascending = true
	request.Settings.Cursor.Limit = cardsPageSize

	if at, nmID, ok := unpackMark(mark); ok {
		request.Settings.Cursor.UpdatedAt, request.Settings.Cursor.NmID = at, nmID
	}

	raw, err := json.Marshal(request)
	if err != nil {
		return marketplace.ProductPage{}, err
	}

	res, err := client.PostV2GetCardsListWithBodyWithResponse(ctx, nil, "application/json", bytes.NewReader(raw))
	if err != nil {
		return marketplace.ProductPage{}, err
	}

	if res.StatusCode() != http.StatusOK || res.JSON200 == nil {
		return marketplace.ProductPage{}, Refusal(res.StatusCode(), res.Body, categoryContent)
	}

	cards := adapterkit.Value(res.JSON200.Cards)
	page := marketplace.ProductPage{Products: make([]marketplace.Product, 0, len(cards)), Mark: mark}

	for _, card := range cards {
		for _, size := range adapterkit.Value(card.Sizes) {
			if size.ChrtID == nil {
				continue
			}

			page.Products = append(page.Products, marketplace.Product{
				Number: adapterkit.Number(size.ChrtID), Card: adapterkit.Number(card.NmID), Article: adapterkit.Value(card.VendorCode),
				Name: adapterkit.Value(card.Title), Size: adapterkit.Value(size.TechSize), Barcodes: adapterkit.Value(size.Skus),
			})
		}
	}

	returned := len(cards)
	if res.JSON200.Cursor != nil {
		returned = adapterkit.Value(res.JSON200.Cursor.Total)

		if at := adapterkit.Value(res.JSON200.Cursor.UpdatedAt); at != "" {
			page.Mark = packMark(at, adapterkit.Value(res.JSON200.Cursor.NmID))
		}
	}

	// «Повторяйте … пока значение total в ответе не станет меньше, чем значение limit в запросе».
	page.Done = returned < cardsPageSize

	return page, nil
}
