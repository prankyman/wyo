package megamarket_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
	"github.com/prankyman/wyo/internal/marketplace"
)

func TestTheCatalogueIsReadByPagesOfAHundredWithTheNamesAndBarcodesOfEachPage(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	cards := make([]map[string]any, 0, 150)

	for i := range 150 {
		c := card(fmt.Sprintf("ART-%03d", i), 2000+i, fmt.Sprintf("Товар %d", i), fmt.Sprintf("46%05d", i))
		if i == 7 {
			c["status"] = "BLOCKED"
		}

		cards = append(cards, c)
	}

	key := r.key(t, func(s setup) { s["cards"] = cards })
	conn := r.conn(t, key)

	first, err := r.adapter.Products(t.Context(), conn, "")
	if err != nil || len(first.Products) != 100 || first.Done || first.Mark == "" {
		t.Fatalf("the first page: %d products, done %v, mark %q, %v", len(first.Products), first.Done, first.Mark, err)
	}

	second, err := r.adapter.Products(t.Context(), conn, first.Mark)
	if err != nil || len(second.Products) != 50 || !second.Done || second.Mark != "" {
		t.Fatalf("the second page: %d products, done %v, mark %q, %v", len(second.Products), second.Done, second.Mark, err)
	}

	all := append(first.Products, second.Products...)

	want := marketplace.Product{Number: "ART-007", Card: "2007", Article: "ART-007", Name: "Товар 7", Barcodes: []string{"4600007"}, State: "BLOCKED"}
	if got := all[7]; got.Number != want.Number || got.Card != want.Card || got.Article != want.Article || got.Name != want.Name ||
		!slices.Equal(got.Barcodes, want.Barcodes) || got.State != want.State {
		t.Fatalf("the blocked card read as %+v, want %+v", got, want)
	}

	if all[8].State != "" || all[149].Name != "Товар 149" {
		t.Fatalf("a card on sale %+v, the last one %+v", all[8], all[149])
	}

	var named []int

	for _, c := range r.calls(t, key, "/card/getAttributes") {
		var body struct {
			Filter struct {
				OfferID []string `json:"offerId"`
			} `json:"filter"`
			TargetFields string `json:"targetFields"`
		}

		if err := json.Unmarshal([]byte(c.Body), &body); err != nil || body.TargetFields != "masterAttributes" {
			t.Fatalf("card/getAttributes asked %s (%v)", c.Body, err)
		}

		named = append(named, len(body.Filter.OfferID))
	}

	if !slices.Equal(named, []int{100, 50}) || len(r.calls(t, key, "/card/get")) != 2 {
		t.Fatalf("card/getAttributes named %v articles a request, want 100 and 50 after two pages of card/get", named)
	}
}

func TestAnEmptyCatalogueIsOneDonePageWithoutTheAttributesCall(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	key := r.key(t, func(s setup) { s["cards"] = []map[string]any{} })

	page, err := r.adapter.Products(t.Context(), r.conn(t, key), "")
	if err != nil || len(page.Products) != 0 || !page.Done || len(r.calls(t, key, "/card/getAttributes")) != 0 {
		t.Fatalf("an empty catalogue: %+v, %v", page, err)
	}
}

func TestARefusalOfEitherCatalogueCallEndsTheReadingInMegamarketsWords(t *testing.T) {
	t.Parallel()

	for _, path := range []string{"/api/merchantIntegration/assortment/v1/card/get", "/api/merchantIntegration/assortment/v1/card/getAttributes"} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()

			r := newRig(t)
			key := r.key(t)
			r.fault(t, key, fakekit.Fault{
				Kind: fakekit.FaultRefuse, Status: http.StatusForbidden, PathPrefix: path, Body: `{"errors":[{"code":"forbidden","message":"Нет доступа к карточкам"}]}`,
			})

			_, err := r.adapter.Products(t.Context(), r.conn(t, key), "")

			var refusal *marketplace.Refusal
			if !errors.As(err, &refusal) || refusal.Code != "forbidden" || refusal.Words() != "Нет доступа к карточкам" {
				t.Fatalf("a refusal of %s: %v", path, err)
			}
		})
	}
}
