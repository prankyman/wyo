package sales

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/profit"
	"github.com/prankyman/wyo/internal/store"
)

// The sources of a cost price.
const (
	Typed = "typed"
	File  = "file"
)

// Price is a cost price of one unit from a day (YYYY-MM-DD), typed or loaded from a file.
type Price struct {
	Price  int64
	From   string
	Source string
}

// history is one key's prices by day.
type history []store.CostPrice

func (h history) same(o history) bool {
	return slices.EqualFunc(h, o, func(a, b store.CostPrice) bool { return a.StartsOn == b.StartsOn && a.Price == b.Price })
}

// histories gives the prices kept for each of the keys, each by day.
func histories(kept []store.CostPrice, keys []Key) map[Key]history {
	out := map[Key]history{}

	for _, p := range kept {
		k := Key{Kind: p.KeyKind, Value: p.Key}
		if slices.Contains(keys, k) {
			out[k] = append(out[k], p)
		}
	}

	for k, h := range out {
		slices.SortFunc(h, func(a, b store.CostPrice) int { return strings.Compare(a.StartsOn, b.StartsOn) })
		out[k] = h
	}

	return out
}

// productHistory is a product's prices: the one history its keys with prices share, or, when they differ, the latest
// price of each history (Different, without repeats, smallest first). A key without prices (a barcode that joined the
// product later) does not count.
func productHistory(byKey map[Key]history, keys []Key) (history, []int64) {
	var (
		one       history
		different []int64
		split     bool
	)

	for _, k := range keys {
		h := byKey[k]
		if len(h) == 0 {
			continue
		}

		if latest := h[len(h)-1].Price; !slices.Contains(different, latest) {
			different = append(different, latest)
		}

		if one == nil {
			one = h
		} else if !one.same(h) {
			split = true
		}
	}

	if !split {
		return one, nil
	}

	slices.Sort(different)

	return nil, different
}

// PricesOf gives the cost prices of each product, by its id and its keys, for the one profit function.
func PricesOf(kept []store.CostPrice, products map[string][]Key) map[string]profit.CostPrice {
	out := make(map[string]profit.CostPrice, len(products))

	for id, keys := range products {
		one, different := productHistory(histories(kept, keys), keys)
		if len(different) > 0 {
			out[id] = profit.CostPrice{Different: different}

			continue
		}

		var c profit.CostPrice
		for _, p := range one {
			c.Prices = append(c.Prices, profit.DayPrice{From: p.StartsOn, Price: p.Price})
		}

		out[id] = c
	}

	return out
}

// HistoryOf gives a product's prices by day as they are kept, and the different prices when its keys disagree.
func HistoryOf(kept []store.CostPrice, keys []Key) ([]store.CostPrice, []int64) {
	one, different := productHistory(histories(kept, keys), keys)

	return one, different
}

// SavePrice keeps a product's price from its day against each of its keys and gives how many prices were written; the
// same price from the same day again writes nothing. A key without prices first takes the product's history, so the keys
// stay alike; when the keys disagree («Разная себестоимость»), every price of every key is replaced by this one.
func SavePrice(ctx context.Context, q *store.Queries, keys []Key, p Price, at time.Time) (int, error) {
	kept, err := q.CostPrices(ctx)
	if err != nil {
		return 0, err
	}

	byKey := histories(kept, keys)
	one, different := productHistory(byKey, keys)
	written := 0

	for _, k := range keys {
		if len(different) > 0 {
			if err := q.DropCostPricesOfKey(ctx, k.Kind, k.Value); err != nil {
				return written, err
			}

			continue
		}

		if len(byKey[k]) > 0 {
			continue
		}

		for _, old := range one {
			n, err := q.PutCostPrice(ctx, store.CostPrice{KeyKind: k.Kind, Key: k.Value, StartsOn: old.StartsOn, Price: old.Price, Source: old.Source}, at)
			if err != nil {
				return written, err
			}

			written += n
		}
	}

	for _, k := range keys {
		n, err := q.PutCostPrice(ctx, store.CostPrice{KeyKind: k.Kind, Key: k.Value, StartsOn: p.From, Price: p.Price, Source: p.Source}, at)
		if err != nil {
			return written, err
		}

		written += n
	}

	return written, nil
}

// The codes of a refused row of a cost-price file; the interface words them.
const (
	RowNotFound    = "costPrice.row.notFound"
	RowTwoProducts = "costPrice.row.twoProducts"
	RowNotNumber   = "costPrice.row.notNumber"
	RowNegative    = "costPrice.row.negative"
	RowBadDay      = "costPrice.row.badDay"
)

// MaxRows is how many rows one cost-price file may hold (Plan 10, section F).
const MaxRows = 10_000

// Row is a row of a cost-price file as the browser read it: its line in the file, the product's barcodes and article,
// the price as written («300», «300,50», «1 200») and the day it starts on («2026-11-15» or «15.11.2026»; empty is today).
type Row struct {
	Line     int
	Barcodes []string
	Article  string
	Price    string
	From     string
}

// Refused is a row that was not saved: its line, the reason's code, and the barcode or article it named.
type Refused struct {
	Line    int
	Code    string
	Barcode string
	Article string
}

// ImportAnswer says how many rows were saved, how many of them changed a price, and every refused row.
type ImportAnswer struct {
	Saved   int
	Changed int
	Refused []Refused
}

// Import saves the rows of a cost-price file: each row's product found by the matching rule (its barcodes, else its
// article), its price checked and its day read; a refused row says why. Loading the same file again changes nothing.
func Import(ctx context.Context, q *store.Queries, c Catalogue, rows []Row, today string, at time.Time) (ImportAnswer, error) {
	var answer ImportAnswer

	for _, r := range rows {
		p, refused := readRow(c, r, today)
		if refused != nil {
			answer.Refused = append(answer.Refused, *refused)

			continue
		}

		n, err := SavePrice(ctx, q, c.KeysOf(p.id), p.price, at)
		if err != nil {
			return answer, err
		}

		answer.Saved++
		if n > 0 {
			answer.Changed++
		}
	}

	return answer, nil
}

type rowPrice struct {
	id    string
	price Price
}

func readRow(c Catalogue, r Row, today string) (rowPrice, *Refused) {
	refuse := func(code string) (rowPrice, *Refused) {
		out := &Refused{Line: r.Line, Code: code, Article: strings.TrimSpace(r.Article)}
		if len(r.Barcodes) > 0 {
			out.Barcode = strings.TrimSpace(r.Barcodes[0])
		}

		return rowPrice{}, out
	}

	id, err := c.ByRow(r.Barcodes, r.Article)
	switch {
	case errors.Is(err, ErrTwoProducts):
		return refuse(RowTwoProducts)
	case err != nil || len(c.KeysOf(id)) == 0:
		return refuse(RowNotFound)
	}

	price, err := ReadPrice(r.Price)
	switch {
	case err != nil:
		return refuse(RowNotNumber)
	case price < 0:
		return refuse(RowNegative)
	}

	day, ok := ReadDay(r.From, today)
	if !ok {
		return refuse(RowBadDay)
	}

	return rowPrice{id: id, price: Price{Price: price, From: day, Source: File}}, nil
}

// ReadPrice reads a price in roubles as a person writes it — «300», «300,50», «1 200.5» — into kopecks: the spaces between
// thousands are dropped and a comma is the decimal point; more than two places after it is not a price.
func ReadPrice(text string) (int64, error) {
	clean := strings.NewReplacer(" ", "", " ", "", " ", "", ",", ".").Replace(strings.TrimSpace(text))

	return adapterkit.Kopecks(clean)
}

// ReadDay reads the day a price starts on: «2026-11-15» or «15.11.2026», today when empty.
func ReadDay(text, today string) (string, bool) {
	text = strings.TrimSpace(text)
	if text == "" {
		return today, true
	}

	for _, layout := range []string{store.DayLayout, "02.01.2006"} {
		if d, err := time.Parse(layout, text); err == nil {
			return d.Format(store.DayLayout), true
		}
	}

	return "", false
}
