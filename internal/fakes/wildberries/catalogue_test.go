package wildberries_test

import (
	"net/http"
	"strconv"
	"testing"
	"time"
)

// madeProduct is the numbers /__control/products gives a new product.
type madeProduct struct {
	ChrtID uint64 `json:"chrt_id"`
	NmID   int    `json:"nm_id"`
}

// newProduct makes a card with one size at the fake, a second after the one before it, and returns its numbers.
func (r *rig) newProduct(spec map[string]any) madeProduct {
	r.t.Helper()

	var made madeProduct

	r.control(http.MethodPost, "/__control/products", spec, &made)
	r.clock.Advance(time.Second)

	return made
}

func TestTheCardsListGivesTheCardsInPagesByTheCursorAndLeavesTheTrashOut(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	first := r.newProduct(map[string]any{"article": "ART-1", "title": "Первый", "tech_size": "M", "skus": []string{"4600000000011", "4600000000012"}})
	trashed := r.newProduct(map[string]any{"article": "ART-2", "title": "Второй"})
	third := r.newProduct(map[string]any{"article": "ART-3", "title": "Третий"})
	r.control(http.MethodPost, "/__control/products/"+strconv.FormatUint(trashed.ChrtID, 10)+"/trash", nil, nil)

	type reply struct {
		Cards []struct {
			NmID       int    `json:"nmID"`
			VendorCode string `json:"vendorCode"`
			Title      string `json:"title"`
			UpdatedAt  string `json:"updatedAt"`
			Sizes      []struct {
				ChrtID   uint64   `json:"chrtID"`
				TechSize string   `json:"techSize"`
				Skus     []string `json:"skus"`
			} `json:"sizes"`
		} `json:"cards"`
		Cursor struct {
			UpdatedAt string `json:"updatedAt"`
			NmID      int    `json:"nmID"`
			Total     int    `json:"total"`
		} `json:"cursor"`
	}

	var one reply

	r.rawJSON(http.MethodPost, "/content/v2/get/cards/list", `{"settings":{"sort":{"ascending":true},"cursor":{"limit":1}}}`, http.StatusOK, &one)
	same(t, "the first page holds the oldest card", len(one.Cards), 1)
	same(t, "its nmID", one.Cards[0].NmID, first.NmID)
	same(t, "its article", one.Cards[0].VendorCode, "ART-1")
	same(t, "its name", one.Cards[0].Title, "Первый")
	same(t, "its one size", one.Cards[0].Sizes[0].ChrtID, first.ChrtID)
	same(t, "the size's name", one.Cards[0].Sizes[0].TechSize, "M")
	same(t, "its barcodes", one.Cards[0].Sizes[0].Skus, []string{"4600000000011", "4600000000012"})
	same(t, "the cursor is the card's own", one.Cursor.NmID, first.NmID)
	same(t, "the cursor's time is the card's", one.Cursor.UpdatedAt, one.Cards[0].UpdatedAt)
	same(t, "the cursor counts the cards returned", one.Cursor.Total, 1)

	var next reply

	body := `{"settings":{"sort":{"ascending":true},"cursor":{"limit":10,"updatedAt":"` + one.Cursor.UpdatedAt + `","nmID":` + strconv.Itoa(one.Cursor.NmID) + `}}}`
	r.rawJSON(http.MethodPost, "/content/v2/get/cards/list", body, http.StatusOK, &next)
	same(t, "the next page holds the card after the cursor and not the one in the trash", len(next.Cards), 1)
	same(t, "it is the third card", next.Cards[0].NmID, third.NmID)
	same(t, "and the cursor counts one card, fewer than the limit: the last page", next.Cursor.Total, 1)
}

func TestTheCardsListFromTheCursorOfTheLastPageGivesOnlyWhatChangedSince(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	r.newProduct(map[string]any{"article": "ART-1"})

	var all struct {
		Cursor struct {
			UpdatedAt string `json:"updatedAt"`
			NmID      int    `json:"nmID"`
		} `json:"cursor"`
	}

	r.rawJSON(http.MethodPost, "/content/v2/get/cards/list", `{"settings":{"sort":{"ascending":true},"cursor":{"limit":100}}}`, http.StatusOK, &all)

	since := `{"settings":{"sort":{"ascending":true},"cursor":{"limit":100,"updatedAt":"` + all.Cursor.UpdatedAt + `","nmID":` + strconv.Itoa(all.Cursor.NmID) + `}}}`

	var none struct {
		Cards  []any `json:"cards"`
		Cursor struct {
			Total int `json:"total"`
		} `json:"cursor"`
	}

	r.rawJSON(http.MethodPost, "/content/v2/get/cards/list", since, http.StatusOK, &none)
	same(t, "nothing changed: no cards", len(none.Cards), 0)
	same(t, "and a cursor that counts none", none.Cursor.Total, 0)

	added := r.newProduct(map[string]any{"article": "ART-NEW"})

	var changed struct {
		Cards []struct {
			NmID int `json:"nmID"`
		} `json:"cards"`
	}

	r.rawJSON(http.MethodPost, "/content/v2/get/cards/list", since, http.StatusOK, &changed)
	same(t, "one card changed since", len(changed.Cards), 1)
	same(t, "it is the new one", changed.Cards[0].NmID, added.NmID)
}

func TestTheCardsListHoldsTenCardsWithoutALimitAndRefusesMoreThanAHundred(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	for i := range 12 {
		r.newProduct(map[string]any{"article": "ART-" + strconv.Itoa(i)})
	}

	var out struct {
		Cards []any `json:"cards"`
	}

	r.rawJSON(http.MethodPost, "/content/v2/get/cards/list", `{"settings":{"cursor":{}}}`, http.StatusOK, &out)
	same(t, "the default limit is ten", len(out.Cards), 10)

	status, _, body := r.raw(http.MethodPost, "/content/v2/get/cards/list", `{"settings":{"cursor":{"limit":101}}}`)
	if status != http.StatusBadRequest {
		t.Fatalf("a limit of 101 answered %d %s", status, body)
	}
}

func TestTheCardsListSortsDescendingWhenAsked(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	r.newProduct(map[string]any{"article": "OLD"})
	newest := r.newProduct(map[string]any{"article": "NEW"})

	var out struct {
		Cards []struct {
			NmID int `json:"nmID"`
		} `json:"cards"`
	}

	r.rawJSON(http.MethodPost, "/content/v2/get/cards/list", `{"settings":{"sort":{"ascending":false},"cursor":{"limit":100}}}`, http.StatusOK, &out)
	same(t, "the newest card is first", out.Cards[0].NmID, newest.NmID)
}

func TestAProductWithoutASizeNameHasTheSizeZero(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	r.newProduct(map[string]any{"article": "ART-1"})

	var out struct {
		Cards []struct {
			Sizes []struct {
				TechSize string `json:"techSize"`
			} `json:"sizes"`
		} `json:"cards"`
	}

	r.rawJSON(http.MethodPost, "/content/v2/get/cards/list", `{"settings":{"cursor":{"limit":100}}}`, http.StatusOK, &out)
	same(t, "the size of a product without sizes", out.Cards[0].Sizes[0].TechSize, "0")
}
