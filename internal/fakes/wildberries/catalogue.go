package wildberries

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
)

// The paging of the list of cards (02-items.yaml, postV2GetCardsList): «settings.cursor.limit max 100 (default 10)».
const (
	defaultCardsLimit = 10
	maxCardsLimit     = 100
)

// CardsPageLimit is the most cards one answer of the list of cards holds.
const CardsPageLimit = maxCardsLimit

// before says the card comes before the point (updatedAt, nmID) in the list sorted by the time of change, ties broken by the
// article's number.
func (c *card) before(at time.Time, nmID int) bool {
	return c.updatedAt.Before(at) || (c.updatedAt.Equal(at) && c.nmID < nmID)
}

// after says the card comes after the point.
func (c *card) after(at time.Time, nmID int) bool {
	return c.updatedAt.After(at) || (c.updatedAt.Equal(at) && c.nmID > nmID)
}

// json is a card as the list of cards writes it, with the fields the connector reads and a few it ignores.
func (c *card) json() map[string]any {
	return map[string]any{
		"nmID": c.nmID, "imtID": c.imtID, "vendorCode": c.vendorCode, "brand": "Test brand", "title": c.title,
		"subjectID": 1, "subjectName": "Test subject",
		"sizes": []map[string]any{{
			"chrtID": c.chrtID, "techSize": c.techSize, "wbSize": c.techSize, "skus": slices.Clone(c.skus),
		}},
		"createdAt": c.createdAt.Format(time.RFC3339Nano), "updatedAt": c.updatedAt.Format(time.RFC3339Nano),
	}
}

// POST /content/v2/get/cards/list: the cards of the seller that are not in the trash, sorted by the time of change, a page
// from the cursor (updatedAt, nmID) of the last answer. The cursor of the answer is the last card returned and the number of
// cards returned; a page of fewer cards than the limit is the last one. Whether a card of the cursor's own time and number
// comes again is not documented; the fake does not repeat it.
func (c *call) cardsList() {
	var in struct {
		Settings struct {
			Sort struct {
				Ascending bool `json:"ascending"`
			} `json:"sort"`
			Cursor struct {
				Limit     int    `json:"limit"`
				UpdatedAt string `json:"updatedAt"`
				NmID      int    `json:"nmID"`
			} `json:"cursor"`
		} `json:"settings"`
	}

	if !c.body(&in, "IncorrectRequestBody") {
		return
	}

	limit := in.Settings.Cursor.Limit
	if limit == 0 {
		limit = defaultCardsLimit
	}

	if limit < 0 || limit > maxCardsLimit {
		c.fail(http.StatusBadRequest, "IncorrectRequestBody")

		return
	}

	var (
		from    time.Time
		hasFrom = in.Settings.Cursor.UpdatedAt != ""
	)

	if hasFrom {
		var err error
		if from, err = time.Parse(time.RFC3339Nano, in.Settings.Cursor.UpdatedAt); err != nil {
			c.fail(http.StatusBadRequest, "IncorrectRequestBody")

			return
		}
	}

	list := make([]*card, 0, len(c.st.cards))

	for _, card := range c.st.cards {
		switch {
		case card.trashed:
		case hasFrom && in.Settings.Sort.Ascending && !card.after(from, in.Settings.Cursor.NmID):
		case hasFrom && !in.Settings.Sort.Ascending && !card.before(from, in.Settings.Cursor.NmID):
		default:
			list = append(list, card)
		}
	}

	slices.SortFunc(list, func(a, b *card) int {
		switch {
		case a.before(b.updatedAt, b.nmID):
			return -1
		case b.before(a.updatedAt, a.nmID):
			return 1
		}

		return 0
	})

	if !in.Settings.Sort.Ascending {
		slices.Reverse(list)
	}

	if len(list) > limit {
		list = list[:limit]
	}

	out := make([]map[string]any, len(list))
	for i, card := range list {
		out[i] = card.json()
	}

	cursor := map[string]any{"total": len(list)}

	if len(list) > 0 {
		last := list[len(list)-1]
		cursor["updatedAt"], cursor["nmID"] = last.updatedAt.Format(time.RFC3339Nano), last.nmID
	}

	c.json(http.StatusOK, map[string]any{"cards": out, "cursor": cursor})
}

// cardOf finds the card of a size.
func (st *state) cardOf(chrtID uint64) *card {
	for _, card := range st.cards {
		if card.chrtID == chrtID {
			return card
		}
	}

	return nil
}

func (s *Server) controlProduct(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Article  string   `json:"article"`
		Title    string   `json:"title"`
		TechSize string   `json:"tech_size"`
		Skus     []string `json:"skus"`
	}

	if !fakekit.ControlBody(w, r, &in) {
		return
	}

	var made *card

	s.use(r, func(st *state) {
		st.nextNm++
		st.nextChrt++

		made = &card{
			nmID: st.nextNm, imtID: st.nextNm, chrtID: st.nextChrt, vendorCode: in.Article, title: in.Title, techSize: in.TechSize,
			skus: in.Skus, createdAt: st.now(), updatedAt: st.now(),
		}

		if made.techSize == "" {
			// «Товар без размеров» has one size, its techSize «0» (11-analytics.yaml, the text of the sizes method).
			made.techSize = "0"
		}

		st.cards = append(st.cards, made)
	})

	fakekit.JSON(w, http.StatusCreated, map[string]any{"chrt_id": made.chrtID, "nm_id": made.nmID})
}

func (s *Server) controlTrash(w http.ResponseWriter, r *http.Request) {
	chrtID, err := strconv.ParseUint(r.PathValue("chrtId"), 10, 64)
	if err != nil {
		fakekit.ControlError(w, http.StatusBadRequest, fmt.Sprintf("a size's number is a whole number, not %q", r.PathValue("chrtId")))

		return
	}

	s.use(r, func(st *state) {
		card := st.cardOf(chrtID)
		if card == nil {
			fakekit.ControlError(w, http.StatusNotFound, "no such product")

			return
		}

		card.trashed, card.updatedAt = true, st.now()
		fakekit.ControlOK(w)
	})
}
