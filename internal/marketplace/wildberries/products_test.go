package wildberries_test

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/wildberries"
)

// newProduct makes a card with one size at the fake and returns its numbers as the adapter gives them: the size's number
// (chrtId) and the card's (nmID).
func (r *rig) newProduct(t *testing.T, token string, spec map[string]any) (chrt, nm string) {
	t.Helper()

	var made struct {
		ChrtID uint64 `json:"chrt_id"`
		NmID   int    `json:"nm_id"`
	}

	r.control(t, token, http.MethodPost, "/__control/products", spec, &made)
	r.kit.Clock.Advance(time.Second) // the cards differ in the time of their change

	return fmt.Sprint(made.ChrtID), fmt.Sprint(made.NmID)
}

func TestACardsSizeIsOneProductWithItsNumbersArticleNameSizeAndBarcodes(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	chrt, nm := r.newProduct(t, token, map[string]any{
		"article": "ART-7", "title": "Куртка", "tech_size": "XL", "skus": []string{"4601", "4602"},
	})

	page, err := r.adapter.Products(t.Context(), r.conn(t, token, false), "")
	if err != nil {
		t.Fatalf("Products: %v", err)
	}

	want := []marketplace.Product{{Number: chrt, Card: nm, Article: "ART-7", Name: "Куртка", Size: "XL", Barcodes: []string{"4601", "4602"}}}
	if !reflect.DeepEqual(page.Products, want) || !page.Done || page.Mark == "" {
		t.Fatalf("page %+v\nwant products %+v, the last page, with a mark", page, want)
	}
}

func TestTheCatalogueIsAskedAHundredCardsAPageOldestChangeFirstFromTheMarkOfThePageBefore(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)

	for i := range 101 {
		r.newProduct(t, token, map[string]any{"article": fmt.Sprintf("ART-%03d", i)})
	}

	conn := r.conn(t, token, false)

	first, err := r.adapter.Products(t.Context(), conn, "")
	if err != nil || len(first.Products) != 100 || first.Done || first.Mark == "" {
		t.Fatalf("the first page: %d products, done %v, mark %q, %v; want 100, not done, a mark", len(first.Products), first.Done, first.Mark, err)
	}

	second, err := r.adapter.Products(t.Context(), conn, first.Mark)
	if err != nil || len(second.Products) != 1 || !second.Done || second.Products[0].Article != "ART-100" {
		t.Fatalf("the second page: %+v, %v; want the last card, the last page", second, err)
	}

	asked := r.callsTo(t, token, http.MethodPost, "/content/v2/get/cards/list")
	if len(asked) != 2 {
		t.Fatalf("%d requests of the list of cards, want 2", len(asked))
	}

	if !strings.Contains(asked[0].Body, `"limit":100`) || !strings.Contains(asked[0].Body, `"ascending":true`) || strings.Contains(asked[0].Body, `"updatedAt"`) {
		t.Fatalf("the first request %s: want a hundred cards, ascending, no cursor", asked[0].Body)
	}

	if !strings.Contains(asked[1].Body, `"updatedAt"`) || !strings.Contains(asked[1].Body, `"nmID"`) {
		t.Fatalf("the second request %s carries no cursor", asked[1].Body)
	}
}

func TestAnEmptyPageKeepsTheMarkItWasAskedFrom(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	r.newProduct(t, token, map[string]any{"article": "ART-1"})

	conn := r.conn(t, token, false)

	all, err := r.adapter.Products(t.Context(), conn, "")
	if err != nil {
		t.Fatalf("Products: %v", err)
	}

	again, err := r.adapter.Products(t.Context(), conn, all.Mark)
	if err != nil || len(again.Products) != 0 || !again.Done || again.Mark != all.Mark {
		t.Fatalf("a reading of changes with none: %+v, %v; want no products, the last page, the same mark %q", again, err, all.Mark)
	}
}

func TestAMarkThatIsNotOneOfTheAdaptersStartsTheReadingAtTheBeginning(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	r.newProduct(t, token, map[string]any{"article": "ART-1"})

	page, err := r.adapter.Products(t.Context(), r.conn(t, token, false), "a mark nobody made")
	if err != nil || len(page.Products) != 1 {
		t.Fatalf("Products from a strange mark: %+v, %v; want the whole catalogue", page, err)
	}
}

func TestAKeyWithoutTheContentCategoryReadsAnEmptyLastPageAndAsksNobody(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	r.newProduct(t, token, map[string]any{"article": "ART-1"})

	page, err := r.adapter.Products(t.Context(), r.connLacking(t, token, false, "content"), "the mark")
	if err != nil || len(page.Products) != 0 || !page.Done || page.Mark != "the mark" {
		t.Fatalf("Products without the category: %+v, %v; want nothing, the last page, the mark as it was", page, err)
	}

	if n := len(r.callsTo(t, token, http.MethodPost, "/content/v2/get/cards/list")); n != 0 {
		t.Fatalf("%d requests were sent without the category", n)
	}
}

func TestACatalogueRefusedForItsCategoryIsARefusalThatStopsNothing(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	r.control(t, token, http.MethodPost, "/__control/setup", map[string]any{"denied": []string{"content"}}, nil)

	_, err := r.adapter.Products(t.Context(), r.conn(t, token, false), "")
	refusal := refusalOf(t, err)

	if refusal.Code != "category_missing" || refusal.Params["category"] != "content" || refusal.StopsJobs {
		t.Fatalf("the refusal %+v; want category_missing for content, stopping nothing", refusal)
	}
}

func TestTheCatalogueIsReadInTheSandboxForATestKeyAtTheSandboxsLimit(t *testing.T) {
	t.Parallel()

	a := wildberries.New(wildberries.Options{})

	real, _ := a.Limit("content", false)
	sandbox, _ := a.Limit("content", true)

	if real.Interval.Milliseconds() != 750 || real.Burst != 5 || sandbox.Interval.Seconds() != 1 || sandbox.Burst != 1 {
		t.Fatalf("limits of the catalogue: real %+v, sandbox %+v; want 750 ms and 5, a second and 1", real, sandbox)
	}
}
