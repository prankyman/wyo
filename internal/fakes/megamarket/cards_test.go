package megamarket_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/prankyman/wyo/internal/marketplace/megamarket/mmapi/assortment"
)

// cardPage reads one page of card/get and returns the articles on it, the total and the token of the next page.
func (r *rig) cardPage(request map[string]any) (articles []string, total int, next string) {
	r.t.Helper()

	var out assortment.GetListResponse

	got := r.answer(pathCards, request, &out)
	sameShape(r.t, got.body, &out)

	if out.Data == nil {
		r.t.Fatalf("the answer has no data: %s", got.body)
	}

	if out.Data.CardsInfo != nil {
		for _, card := range *out.Data.CardsInfo {
			articles = append(articles, card.OfferId)
		}
	}

	if out.Data.SearchAfter != nil {
		next = *out.Data.SearchAfter
	}

	return articles, out.Data.TotalAmount, next
}

func TestCardGetAnswersEveryCardWhateverItsStatusInTheShapeOfTheDescriptionFile(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	var out assortment.GetListResponse

	got := r.answer(pathCards, assortment.GetListRequest{Limit: 100}, &out)
	sameShape(t, got.body, &out)

	cards := *out.Data.CardsInfo

	same(t, "the cards answered", len(cards), 3)
	same(t, "totalAmount", out.Data.TotalAmount, 3)

	wantStatus := map[string]string{"A-1": "ACTIVE", "B-2": "BLOCKED", "C-3": "PROCESSING"}
	wantGoods := map[string]int{"A-1": 600000000001, "B-2": 600000000002, "C-3": 600000000003}

	for _, card := range cards {
		same(t, card.OfferId+" status", card.Status.Code, wantStatus[card.OfferId])
		same(t, card.OfferId+" goodsId", *card.GoodsId, wantGoods[card.OfferId])

		if card.Status.Name == "" || card.Status.UpdatedAt == "" || card.Status.Description == "" {
			t.Errorf("%s: the status %+v is not whole", card.OfferId, card.Status)
		}
	}

	if out.Data.SearchAfter != nil {
		t.Errorf("a last page carries the token %q of a next page", *out.Data.SearchAfter)
	}
}

func TestCardGetPagesBySearchAfterAndTheTokenOfOnePageOpensTheNext(t *testing.T) {
	t.Parallel()

	r := newRig(t)

	var cards []map[string]any

	for _, offer := range []string{"P-1", "P-2", "P-3", "P-4", "P-5"} {
		cards = append(cards, map[string]any{"offerId": offer, "goodsId": 700000000000 + int(offer[2]-'0'), "name": offer, "brand": "Б", "barcodes": []string{}})
	}

	r.control("setup", map[string]any{"cards": cards}, nil)

	first, total, next := r.cardPage(map[string]any{"limit": 2})
	same(t, "the first page", strings.Join(first, ","), "P-1,P-2")
	same(t, "the total on the first page", total, 5)

	if next == "" {
		t.Fatal("the first page has no token of the next")
	}

	second, total, next := r.cardPage(map[string]any{"limit": 2, "searchAfter": next})
	same(t, "the second page", strings.Join(second, ","), "P-3,P-4")
	same(t, "the total on the second page", total, 5)

	third, _, next := r.cardPage(map[string]any{"limit": 2, "searchAfter": next})
	same(t, "the last page", strings.Join(third, ","), "P-5")
	same(t, "the token after the last page", next, "")

	got := r.post(pathCards, map[string]any{"limit": 2, "searchAfter": "no-such-token"})
	if got.status != http.StatusBadRequest || !strings.Contains(got.body, `"code":"badRequest"`) {
		t.Errorf("a token the fake never gave answered %d %s, want 400 badRequest", got.status, got.body)
	}
}

func TestCardGetFiltersByArticleByGoodsNumberAndByStatus(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	cases := []struct {
		name   string
		filter map[string]any
		want   string
	}{
		{name: "an article", filter: map[string]any{"offerId": []string{"B-2", "Z-0"}}, want: "B-2"},
		{name: "a goods number", filter: map[string]any{"goodsId": []int{600000000003}}, want: "C-3"},
		{name: "a status", filter: map[string]any{"status": "BLOCKED"}, want: "B-2"},
		{name: "a status in lower case, as the description file writes its example", filter: map[string]any{"status": "processing"}, want: "C-3"},
		{name: "a status nobody has", filter: map[string]any{"status": "ERROR"}, want: ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			articles, total, _ := r.cardPage(map[string]any{"limit": 10, "filter": tc.filter})
			same(t, "the cards", strings.Join(articles, ","), tc.want)
			same(t, "the total counts the cards that match", total, len(articles))
		})
	}
}

func TestCardGetRefusesARequestTheDescriptionFileRefuses(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	cases := map[string]map[string]any{
		"no limit":                          {},
		"a limit of zero":                   {"limit": 0},
		"a limit above 10000":               {"limit": 10001},
		"an article and a goods number":     {"limit": 10, "filter": map[string]any{"offerId": []string{"A-1"}, "goodsId": []int{600000000001}}},
		"a limit that is not a number":      {"limit": "ten"},
		"a goods number that is not number": {"limit": 10, "filter": map[string]any{"goodsId": []string{"abc"}}},
	}

	for name, body := range cases {
		got := r.post(pathCards, body)
		if got.status != http.StatusBadRequest || !strings.Contains(got.body, `"code":"badRequest"`) {
			t.Errorf("%s: answered %d %s, want 400 badRequest", name, got.status, got.body)
		}
	}
}

func TestCardGetAttributesAnswersTheNameTheBrandAndTheBarcodesOfTheArticlesNamed(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	var out assortment.GetAttributesResponse

	got := r.answer(pathAttributes, map[string]any{"filter": map[string]any{"offerId": []string{"B-2", "A-1", "Z-0"}}, "targetFields": "masterAttributes"}, &out)
	sameShape(t, got.body, &out)

	cards := out.Data.Cards
	same(t, "the cards answered, the unknown article left out", len(cards), 2)

	same(t, "the first card, in the order of the request", cards[0].OfferId, "B-2")
	same(t, "name", *cards[0].Name, "Кружка")
	same(t, "brand", *cards[0].Brand, "Бренд-2")
	same(t, "barcodes", strings.Join(*cards[0].Barcodes, ","), "4600000000028,4600000000035")
	same(t, "goodsId", *cards[0].GoodsId, 600000000002)

	same(t, "the second card", cards[1].OfferId, "A-1")
	same(t, "its name", *cards[1].Name, "Чайник")
}

func TestCardGetAttributesFindsCardsByGoodsNumberAndAnswersContentAttributesWithoutTheMasterOnes(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	var out assortment.GetAttributesResponse

	r.answer(pathAttributes, map[string]any{"filter": map[string]any{"goodsId": []int{600000000003}}, "targetFields": "all"}, &out)
	same(t, "the card found by its goods number", out.Data.Cards[0].OfferId, "C-3")
	same(t, "its name with every attribute asked", *out.Data.Cards[0].Name, "Ложка")

	var content assortment.GetAttributesResponse

	r.answer(pathAttributes, map[string]any{"filter": map[string]any{"offerId": []string{"A-1"}}, "targetFields": "contentAttributes"}, &content)

	if content.Data.Cards[0].Name != nil || content.Data.Cards[0].Brand != nil || content.Data.Cards[0].Barcodes != nil {
		t.Errorf("a request for content attributes only answered master attributes: %+v", content.Data.Cards[0])
	}
}

func TestCardGetAttributesRefusesARequestTheDescriptionFileRefuses(t *testing.T) {
	t.Parallel()

	r := newReadyRig(t)

	many := make([]string, 101)
	for i := range many {
		many[i] = "A-1"
	}

	cases := map[string]map[string]any{
		"no targetFields":           {"filter": map[string]any{"offerId": []string{"A-1"}}},
		"targetFields of no kind":   {"filter": map[string]any{"offerId": []string{"A-1"}}, "targetFields": "everything"},
		"neither articles nor ids":  {"targetFields": "masterAttributes"},
		"an article and an id":      {"filter": map[string]any{"offerId": []string{"A-1"}, "goodsId": []int{600000000001}}, "targetFields": "masterAttributes"},
		"more than 100 articles":    {"filter": map[string]any{"offerId": many}, "targetFields": "masterAttributes"},
		"an empty list of articles": {"filter": map[string]any{"offerId": []string{}}, "targetFields": "masterAttributes"},
	}

	for name, body := range cases {
		got := r.post(pathAttributes, body)
		if got.status != http.StatusBadRequest || !strings.Contains(got.body, `"code":"badRequest"`) {
			t.Errorf("%s: answered %d %s, want 400 badRequest", name, got.status, got.body)
		}
	}

	// 100 articles are within the limit the description file gives.
	hundred := slices.Repeat([]string{"A-1"}, 100)
	same(t, "a hundred articles", r.post(pathAttributes, map[string]any{"filter": map[string]any{"offerId": hundred}, "targetFields": "masterAttributes"}).status, http.StatusOK)
}
