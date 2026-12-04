package megamarket

import (
	"encoding/base64"
	"net/http"
	"slices"
	"strconv"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
)

// maxStockRows is the most a stock/get page holds: the Assortment file's maximum of limit.
const maxStockRows = 1000

type stockRequest struct {
	Data struct {
		LocationID locationRef `json:"locationId"`
		LastID     *string     `json:"lastId"`
		Limit      int         `json:"limit"`
	} `json:"data"`
}

type stockAnswer struct {
	Data stockData `json:"data"`
}

type stockData struct {
	LocationID string      `json:"locationId"`
	Items      []stockItem `json:"items"`
	LastID     string      `json:"lastId,omitempty"`
}

type stockItem struct {
	OfferID        string `json:"offerId"`
	GoodsID        int64  `json:"goodsId"`
	SourceQuantity int    `json:"sourceQuantity"`
	RemainQuantity int    `json:"remainQuantity"`
}

// stockGet answers stock/get: the numbers of one location, by article, in the order of the articles, by pages of limit after
// lastId. A location setup refused is 403 in Мегамаркет's words; a location no shipment and no control call ever named is 422
// with the words of the Assortment file's example. The location is the text the request gave: the seller's own id of a warehouse
// or shop, or Мегамаркет's number of a location a shipment tied to it.
func (c *call) stockGet() {
	var req stockRequest
	if !c.body(&req) {
		return
	}

	in := req.Data
	asked := string(in.LocationID)

	if asked == "" || in.Limit < 1 || in.Limit > maxStockRows {
		badRequest(c.w, "locationId is required and limit must be from 1 to "+strconv.Itoa(maxStockRows))

		return
	}

	if c.st.refused(asked) {
		writeRefusal(c.w, refusalForbidden)

		return
	}

	rows, known := c.st.locations[c.st.name(asked)]
	if !known {
		notFoundLocation(c.w, asked)

		return
	}

	token := ""

	if in.LastID != nil && *in.LastID != "" {
		raw, err := base64.StdEncoding.DecodeString(*in.LastID)
		if err != nil {
			badRequest(c.w, "lastId is not one this method gave")

			return
		}

		token = string(raw)
	}

	page, next, err := fakekit.Paged(c.st.stockRows(rows), func(x numbered) int { return x.seq }, token, in.Limit)
	if err != nil {
		badRequest(c.w, "lastId: "+err.Error())

		return
	}

	items := make([]stockItem, len(page))
	for i, x := range page {
		items[i] = x.item
	}

	last := ""
	if next != "" {
		last = base64.StdEncoding.EncodeToString([]byte(next))
	}

	c.json(http.StatusOK, stockAnswer{Data: stockData{LocationID: asked, Items: items, LastID: last}})
}

// numbered is a row of stock with its place in the list, which is what a page token remembers.
type numbered struct {
	seq  int
	item stockItem
}

// stockRows lists the rows of a location in the order of their articles, each with its goods number from the card of the article
// (0 when no card has it).
func (st *state) stockRows(rows map[string]stockRow) []numbered {
	articles := make([]string, 0, len(rows))
	for offerID := range rows {
		articles = append(articles, offerID)
	}

	slices.Sort(articles)

	out := make([]numbered, len(articles))

	for i, offerID := range articles {
		out[i] = numbered{seq: i + 1, item: stockItem{
			OfferID: offerID, GoodsID: st.goodsOf(offerID), SourceQuantity: rows[offerID].source, RemainQuantity: rows[offerID].remain,
		}}
	}

	return out
}

func (st *state) goodsOf(offerID string) int64 {
	for _, cd := range st.cards {
		if cd.offerID == offerID {
			return cd.goodsID
		}
	}

	return 0
}
