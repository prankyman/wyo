package megamarket

import (
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
)

const (
	// maxCards is the most a card/get page holds, and maxAttributeCards the most articles a getAttributes request names: the
	// Assortment file's maximum of limit and its maxItems of the filter.
	maxCards          = 10000
	maxAttributeCards = 100

	// fakeCategoryID is the category every card is written with by getAttributes: the file requires one, and the fake keeps no
	// categories.
	fakeCategoryID = 180110010101
)

// cardStatusNames are the words of the statuses the Assortment file lists for card/get, in the fake's own wording: the file lists
// the codes with a description each but gives no short name or longer description, so these words are the fake's choice, not
// Мегамаркет's. A status the table does not hold is written with its code as its name.
var cardStatusNames = map[string]string{
	"PROCESSING":       "Обрабатываем данные",
	"MODERATION":       "На модерации",
	"ACTIVE":           "Товар на витрине",
	"ERROR":            "Ошибка в карточке",
	"CHANGES_REJECTED": "Изменения не приняты",
	"BLOCKED":          "Карточка заблокирована",
}

type cardsRequest struct {
	Filter *struct {
		OfferID []string `json:"offerId"`
		GoodsID []int64  `json:"goodsId"`
		Status  string   `json:"status"`
	} `json:"filter"`
	SearchAfter string `json:"searchAfter"`
	Limit       int    `json:"limit"`
}

type cardsAnswer struct {
	Data cardsData `json:"data"`
}

type cardsData struct {
	TotalAmount int        `json:"totalAmount"`
	CardsInfo   []cardInfo `json:"cardsInfo"`
	SearchAfter string     `json:"searchAfter,omitempty"`
}

type cardInfo struct {
	OfferID       string         `json:"offerId"`
	GoodsID       int64          `json:"goodsId"`
	CardCreatedAt string         `json:"cardCreatedAt"`
	Status        cardStatusView `json:"status"`
	SearchAfter   string         `json:"searchAfter"`
}

type cardStatusView struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	UpdatedAt   string `json:"updatedAt"`
}

// cardGet answers card/get: the cards whatever their status, in the order setup gave them, by pages of limit. The token of a next
// page, searchAfter, is the fake's own number (a real marketplace's is opaque), and a last page has none. The filter by the
// creation date and the sorting are accepted and ignored.
func (c *call) cardGet() {
	var req cardsRequest
	if !c.body(&req) {
		return
	}

	if req.Limit < 1 || req.Limit > maxCards {
		badRequest(c.w, "limit is required and must be from 1 to "+strconv.Itoa(maxCards))

		return
	}

	var matching []indexed

	if req.Filter != nil && len(req.Filter.OfferID) > 0 && len(req.Filter.GoodsID) > 0 {
		badRequest(c.w, "filter.offerId and filter.goodsId cannot be given together")

		return
	}

	for i, cd := range c.st.cards {
		if cd.matches(req) {
			matching = append(matching, indexed{seq: i + 1, card: cd})
		}
	}

	page, next, err := fakekit.Paged(matching, func(x indexed) int { return x.seq }, req.SearchAfter, req.Limit)
	if err != nil {
		badRequest(c.w, "searchAfter: "+err.Error())

		return
	}

	infos := make([]cardInfo, len(page))
	for i, x := range page {
		infos[i] = cardInfo{
			OfferID: x.card.offerID, GoodsID: x.card.goodsID, CardCreatedAt: x.card.created.UTC().Format("2006-01-02T15:04:05Z"),
			Status: x.card.statusView(), SearchAfter: strconv.Itoa(x.seq),
		}
	}

	c.json(http.StatusOK, cardsAnswer{Data: cardsData{TotalAmount: len(matching), CardsInfo: infos, SearchAfter: next}})
}

// indexed is a card with its place in the list, which is what a page token remembers.
type indexed struct {
	seq  int
	card card
}

func (cd card) matches(req cardsRequest) bool {
	f := req.Filter
	if f == nil {
		return true
	}

	switch {
	case len(f.OfferID) > 0 && !slices.Contains(f.OfferID, cd.offerID):
		return false
	case len(f.GoodsID) > 0 && !slices.Contains(f.GoodsID, cd.goodsID):
		return false
	case f.Status != "" && !strings.EqualFold(f.Status, cd.status):
		return false
	}

	return true
}

func (cd card) statusView() cardStatusView {
	name, ok := cardStatusNames[cd.status]
	if !ok {
		name = cd.status
	}

	return cardStatusView{Code: cd.status, Name: name, Description: name, UpdatedAt: cd.created.UTC().Format("2006-01-02T15:04:05Z")}
}

type attributesRequest struct {
	Filter *struct {
		OfferID []string `json:"offerId"`
		GoodsID []int64  `json:"goodsId"`
	} `json:"filter"`
	TargetFields string `json:"targetFields"`
}

type attributesAnswer struct {
	Data attributesData `json:"data"`
}

type attributesData struct {
	Cards []attributeCard `json:"cards"`
}

// attributeCard is a card as getAttributes writes it. The master attributes (name, brand, barcodes) are left out when the request
// asked for the content attributes only.
type attributeCard struct {
	CategoryID        int         `json:"categoryId"`
	OfferID           string      `json:"offerId"`
	GoodsID           int64       `json:"goodsId"`
	Brand             *string     `json:"brand,omitempty"`
	Name              *string     `json:"name,omitempty"`
	Barcodes          *[]string   `json:"barcodes,omitempty"`
	ContentAttributes *[]struct{} `json:"contentAttributes,omitempty"`
}

// cardGetAttributes answers card/getAttributes: the cards named by article or by goods number, in the order of the request; one
// nobody has is left out. The fake keeps no content attributes, so a request for them is answered with an empty list.
func (c *call) cardGetAttributes() {
	var req attributesRequest
	if !c.body(&req) {
		return
	}

	switch req.TargetFields {
	case "all", "masterAttributes", "contentAttributes":
	default:
		badRequest(c.w, "targetFields must be all, masterAttributes or contentAttributes")

		return
	}

	f := req.Filter
	if f == nil || (len(f.OfferID) == 0) == (len(f.GoodsID) == 0) {
		badRequest(c.w, "name either filter.offerId or filter.goodsId, and not both")

		return
	}

	if len(f.OfferID) > maxAttributeCards || len(f.GoodsID) > maxAttributeCards {
		badRequest(c.w, "filter holds at most "+strconv.Itoa(maxAttributeCards)+" items")

		return
	}

	cards := []attributeCard{}
	seen := map[int]bool{}

	for _, id := range f.OfferID {
		cards = c.appendCard(cards, seen, func(cd card) bool { return cd.offerID == id }, req.TargetFields)
	}

	for _, id := range f.GoodsID {
		cards = c.appendCard(cards, seen, func(cd card) bool { return cd.goodsID == id }, req.TargetFields)
	}

	c.json(http.StatusOK, attributesAnswer{Data: attributesData{Cards: cards}})
}

// appendCard adds the first card that suits and has not been added yet.
func (c *call) appendCard(cards []attributeCard, seen map[int]bool, suits func(card) bool, target string) []attributeCard {
	for i, cd := range c.st.cards {
		if !suits(cd) || seen[i] {
			continue
		}

		seen[i] = true

		return append(cards, cd.attributes(target))
	}

	return cards
}

func (cd card) attributes(target string) attributeCard {
	out := attributeCard{CategoryID: fakeCategoryID, OfferID: cd.offerID, GoodsID: cd.goodsID}

	if target != "contentAttributes" {
		barcodes := append([]string{}, cd.barcodes...)
		out.Brand, out.Name, out.Barcodes = &cd.brand, &cd.name, &barcodes
	}

	if target != "masterAttributes" {
		out.ContentAttributes = &[]struct{}{}
	}

	return out
}
