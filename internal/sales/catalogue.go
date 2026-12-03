// Package sales holds what «Прибыль» shows from the sales the engine read (Plan 10): the matched product of every record by
// Plan 9's one rule, the owner's cost prices kept against the products' barcodes, the rows of a cost-price file, and a
// period counted by the one profit function. It names no marketplace and writes nothing to any.
package sales

import (
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/prankyman/wyo/internal/profit"
	"github.com/prankyman/wyo/internal/stock"
	"github.com/prankyman/wyo/internal/store"
)

// The kinds of a cost price's key (table cost_prices).
const (
	ByBarcode = "barcode"
	ByArticle = "article"
)

var (
	// ErrNoProduct is a row of a file whose barcodes and article name no product of any marketplace.
	ErrNoProduct = errors.New("no product has these barcodes or this article")
	// ErrTwoProducts is a row whose barcodes or article name more than one product.
	ErrTwoProducts = errors.New("the barcodes or the article name two products")
)

// Key is one key a cost price is kept by: a barcode, or the article of a product without barcodes (lower-case, without
// the spaces around it, as the matching rule compares it).
type Key struct {
	Kind  string
	Value string
}

// Product is one matched product: its id in the wyo server's own API ("b:" and its smallest barcode, "a:" and its
// article when it has no barcode), the marketplace products it is made of, its barcodes, its article and name as its first
// product gives them, and the keys its cost prices are kept by.
type Product struct {
	ID       string
	Members  []store.Product
	Barcodes []string
	Article  string
	Name     string
	Keys     []Key
}

// Catalogue is the matched products of every account.
type Catalogue struct {
	list      []Product
	at        map[string]int
	byNumber  map[string]string
	byBarcode map[string]string
	byCard    map[string]string
	cards     map[string][]string
	byArticle map[string][]string
	// sold is the units each matched product sold in the period (periodCatalogue): what a card's advertising is split by.
	sold map[string]int
}

// articleKey is an article as the matching rule compares it.
func articleKey(article string) string { return strings.ToLower(strings.TrimSpace(article)) }

func numberKey(account int64, number string) string {
	return strconv.FormatInt(account, 10) + "/" + number
}

// NewCatalogue matches the products of every account into one catalogue.
func NewCatalogue(products []store.Product) Catalogue {
	c := Catalogue{
		at: map[string]int{}, byNumber: map[string]string{}, byBarcode: map[string]string{}, byCard: map[string]string{},
		cards: map[string][]string{}, byArticle: map[string][]string{}, sold: map[string]int{},
	}

	for _, group := range stock.Match(products) {
		p := matched(group)
		c.at[p.ID] = len(c.list)
		c.list = append(c.list, p)

		for _, m := range group {
			c.byNumber[numberKey(m.AccountID, m.Number)] = p.ID
			if m.Card != "" {
				c.byCard[numberKey(m.AccountID, m.Card+"/"+m.Size)] = p.ID

				if card := numberKey(m.AccountID, m.Card); !slices.Contains(c.cards[card], p.ID) {
					c.cards[card] = append(c.cards[card], p.ID)
				}
			}

			if a := articleKey(m.Article); a != "" && !slices.Contains(c.byArticle[a], p.ID) {
				c.byArticle[a] = append(c.byArticle[a], p.ID)
			}
		}

		for _, code := range p.Barcodes {
			c.byBarcode[code] = p.ID
		}
	}

	return c
}

func matched(group []store.Product) Product {
	p := Product{Members: group}

	for _, m := range group {
		for _, code := range m.Barcodes {
			if !slices.Contains(p.Barcodes, code) {
				p.Barcodes = append(p.Barcodes, code)
			}
		}

		if p.Article == "" {
			p.Article = strings.TrimSpace(m.Article)
		}

		if p.Name == "" {
			p.Name = m.Name
		}
	}

	slices.Sort(p.Barcodes)

	switch {
	case len(p.Barcodes) > 0:
		p.ID = "b:" + p.Barcodes[0]
		for _, code := range p.Barcodes {
			p.Keys = append(p.Keys, Key{Kind: ByBarcode, Value: code})
		}
	case articleKey(p.Article) != "":
		p.ID = "a:" + articleKey(p.Article)
		p.Keys = []Key{{Kind: ByArticle, Value: articleKey(p.Article)}}
	default:
		p.ID = "n:" + numberKey(group[0].AccountID, group[0].Number)
	}

	return p
}

// Products lists the matched products in the order of the catalogue.
func (c Catalogue) Products() []Product { return c.list }

// Product finds a matched product by its id.
func (c Catalogue) Product(id string) (Product, bool) {
	i, ok := c.at[id]
	if !ok {
		return Product{}, false
	}

	return c.list[i], true
}

// FindNumbers names the matched product of an amount by its product's numbers at its account (a charge, an amount of
// advertising) by the one rule of Find; an amount that names no product has none, "". An amount that names only a card
// (a marketplace's advertising statistics may name a product by its card alone, Plan 12) is named by findCard.
func (c Catalogue) FindNumbers(account int64, product, card, size, barcode, article string) string {
	if product == "" && barcode == "" && article == "" {
		return c.findCard(account, card, size)
	}

	return c.Find(store.Sale{AccountID: account, Product: product, Card: card, Size: size, Barcode: barcode, Article: article})
}

// periodCatalogue is the catalogue a period's amounts are named by: the matched products, the cards the period's records name,
// each with the product its record is named by, and the units each product sold in the period. A marketplace's accruals may name
// a product's fee by its card alone while a sale of it gives the card and the article, so the fee is the product the sales of
// that card are counted for even when no catalogue was read.
func periodCatalogue(d Data) Catalogue {
	c := NewCatalogue(d.Products)

	for _, list := range [][]store.Sale{d.Records, d.Sales} {
		for _, s := range list {
			if s.Card == "" {
				continue
			}

			if card, id := numberKey(s.AccountID, s.Card), c.Find(s); !slices.Contains(c.cards[card], id) {
				c.cards[card] = append(c.cards[card], id)
			}
		}
	}

	for _, s := range d.Records {
		if s.Kind == profit.Sold {
			c.sold[c.Find(s)] += s.Units
		}
	}

	return c
}

// findCard names the product of a card at its account: the card's product of the size given, else the card's only product;
// a card of several sizes, of another account or one the catalogue lacks names none, because the amount does not say whose
// it is.
func (c Catalogue) findCard(account int64, card, size string) string {
	if card == "" {
		return ""
	}

	if id, ok := c.byCard[numberKey(account, card+"/"+size)]; ok {
		return id
	}

	if ids := c.cards[numberKey(account, card)]; len(ids) == 1 {
		return ids[0]
	}

	return ""
}

// Find names a record's matched product: by the product's own number at its account, else by its barcode, else by its
// card and size, else by an article only one product has. A record of a product the catalogue lacks is named by its
// barcode, its article or its account and number, so that its cost price can still be kept by that key.
func (c Catalogue) Find(s store.Sale) string {
	if id, ok := c.byNumber[numberKey(s.AccountID, s.Product)]; ok && s.Product != "" {
		return id
	}

	if id, ok := c.byBarcode[s.Barcode]; ok && s.Barcode != "" {
		return id
	}

	if id, ok := c.byCard[numberKey(s.AccountID, s.Card+"/"+s.Size)]; ok && s.Card != "" {
		return id
	}

	a := articleKey(s.Article)
	if ids := c.byArticle[a]; len(ids) == 1 {
		return ids[0]
	}

	switch {
	case s.Barcode != "":
		return "b:" + s.Barcode
	case a != "":
		return "a:" + a
	default:
		return "n:" + numberKey(s.AccountID, s.Product)
	}
}

// KeysOf gives the keys of a product's cost prices: a catalogue product's own, or for a product only a record names, the
// barcode or the article of its id. A product named only by a marketplace's number has none.
func (c Catalogue) KeysOf(id string) []Key {
	if p, ok := c.Product(id); ok {
		return p.Keys
	}

	switch kind, value, _ := strings.Cut(id, ":"); kind {
	case "b":
		return []Key{{Kind: ByBarcode, Value: value}}
	case "a":
		return []Key{{Kind: ByArticle, Value: value}}
	}

	return nil
}

// ByRow finds the product of a row of a cost-price file: by its barcodes (every barcode the catalogue knows must name one
// product), else by an article only one product has.
func (c Catalogue) ByRow(barcodes []string, article string) (string, error) {
	found := ""

	for _, code := range barcodes {
		id, ok := c.byBarcode[strings.TrimSpace(code)]

		switch {
		case !ok:
		case found == "":
			found = id
		case found != id:
			return "", ErrTwoProducts
		}
	}

	if found != "" {
		return found, nil
	}

	switch ids := c.byArticle[articleKey(article)]; {
	case articleKey(article) == "" || len(ids) == 0:
		return "", ErrNoProduct
	case len(ids) > 1:
		return "", ErrTwoProducts
	default:
		return ids[0], nil
	}
}
