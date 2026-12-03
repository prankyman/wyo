package purchase

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/prankyman/wyo/internal/sales"
	"github.com/prankyman/wyo/internal/store"
)

// The codes of a refused row of the file of purchase values (Plan 13, section E), beside the cost-price file's codes of a row
// whose product is not found or is two (sales.RowNotFound, sales.RowTwoProducts); the interface words them.
const (
	RowNotNumber  = "purchase.row.notNumber"
	RowOutOfRange = "purchase.row.outOfRange"
	RowNotYesNo   = "purchase.row.notYesNo"
)

// clearCell is the cell that clears a value back to its default.
const clearCell = "-"

// FileRow is a row of the file of purchase values as the browser read it: its line, the product's barcodes and article, and each
// value as written; an empty cell leaves the value as it is, «-» clears it.
type FileRow struct {
	Line      int
	Barcodes  []string
	Article   string
	Lead      string
	Cover     string
	Safety    string
	Pack      string
	Supplier  string
	Mine      string
	NotBought string
}

// FileAnswer says how many rows were saved, how many of them changed a value, and every refused row: the cost-price file's answer.
type FileAnswer = sales.ImportAnswer

// cell is a read cell: whether it says anything, and its value (nil: cleared).
type cell[T any] struct {
	set   bool
	value *T
}

// apply gives the value after the cell.
func (c cell[T]) apply(kept *T) *T {
	if !c.set {
		return kept
	}

	return c.value
}

// readNumber reads a cell of a whole number within its limits.
func readNumber(text string, limit [2]int64) (cell[int64], string) {
	text = strings.TrimSpace(text)

	switch text {
	case "":
		return cell[int64]{}, ""
	case clearCell:
		return cell[int64]{set: true}, ""
	}

	n, err := strconv.ParseInt(strings.NewReplacer(" ", "", " ", "", " ", "").Replace(text), 10, 64)
	switch {
	case err != nil:
		return cell[int64]{}, RowNotNumber
	case n < limit[0] || n > limit[1]:
		return cell[int64]{}, RowOutOfRange
	}

	return cell[int64]{set: true, value: &n}, ""
}

// readYesNo reads «Не закупаю»: «да» or «нет» (or 1 and 0), case ignored.
func readYesNo(text string) (cell[bool], string) {
	switch strings.ToLower(strings.TrimSpace(text)) {
	case "":
		return cell[bool]{}, ""
	case clearCell:
		return cell[bool]{set: true}, ""
	case "да", "1":
		yes := true

		return cell[bool]{set: true, value: &yes}, ""
	case "нет", "0":
		no := false

		return cell[bool]{set: true, value: &no}, ""
	}

	return cell[bool]{}, RowNotYesNo
}

// readText reads the supplier's name.
func readText(text string) (cell[string], string) {
	text = strings.TrimSpace(text)

	switch {
	case text == "":
		return cell[string]{}, ""
	case text == clearCell:
		return cell[string]{set: true}, ""
	case len([]rune(text)) > maxText:
		return cell[string]{}, RowOutOfRange
	}

	return cell[string]{set: true, value: &text}, ""
}

// fileCells are the read cells of a row.
type fileCells struct {
	lead, cover, safety, pack, mine cell[int64]
	supplier                        cell[string]
	notBought                       cell[bool]
}

// readCells reads a row's cells, or gives the code of the first that is not a value.
func readCells(r FileRow) (fileCells, string) {
	var (
		c    fileCells
		code string
		all  []string
	)

	c.lead, code = readNumber(r.Lead, limitLead)
	all = append(all, code)
	c.cover, code = readNumber(r.Cover, limitCover)
	all = append(all, code)
	c.safety, code = readNumber(r.Safety, limitSafety)
	all = append(all, code)
	c.pack, code = readNumber(r.Pack, limitPack)
	all = append(all, code)
	c.mine, code = readNumber(r.Mine, limitUnits)
	all = append(all, code)
	c.supplier, code = readText(r.Supplier)
	all = append(all, code)
	c.notBought, code = readYesNo(r.NotBought)
	all = append(all, code)

	for _, code := range all {
		if code != "" {
			return c, code
		}
	}

	return c, ""
}

// Import saves the rows of a file of purchase values: each row's product found as a cost-price row finds it (its barcodes, else
// its article), its cells read, and only what its cells say changed; a refused row says why. Loading the same file again changes
// nothing.
func Import(ctx context.Context, q *store.Queries, c sales.Catalogue, rows []FileRow, today string, at time.Time) (FileAnswer, error) {
	var answer FileAnswer

	settings, err := q.PurchaseSettings(ctx)
	if err != nil {
		return answer, err
	}

	mine, err := q.MyStock(ctx)
	if err != nil {
		return answer, err
	}

	for _, r := range rows {
		refuse := func(code string) {
			out := sales.Refused{Line: r.Line, Code: code, Article: strings.TrimSpace(r.Article)}
			if len(r.Barcodes) > 0 {
				out.Barcode = strings.TrimSpace(r.Barcodes[0])
			}

			answer.Refused = append(answer.Refused, out)
		}

		id, err := c.ByRow(r.Barcodes, r.Article)

		keys := c.KeysOf(id)
		switch {
		case errors.Is(err, sales.ErrTwoProducts):
			refuse(sales.RowTwoProducts)

			continue
		case err != nil || len(keys) == 0:
			refuse(sales.RowNotFound)

			continue
		}

		cells, code := readCells(r)
		if code != "" {
			refuse(code)

			continue
		}

		changed, err := saveRow(ctx, q, keys, cells, settings, mine, today, at)
		if err != nil {
			return answer, err
		}

		answer.Saved++
		if changed {
			answer.Changed++

			if settings, err = q.PurchaseSettings(ctx); err != nil {
				return answer, err
			}

			if mine, err = q.MyStock(ctx); err != nil {
				return answer, err
			}
		}
	}

	return answer, nil
}

// saveRow writes what a row's cells change of a product's settings and «На моём складе», and says whether anything changed.
func saveRow(ctx context.Context, q *store.Queries, keys []sales.Key, c fileCells, settings []store.PurchaseSetting,
	mine []store.MyStock, today string, at time.Time,
) (bool, error) {
	var kept Values
	if row, ok := keyed(settings, keys, settingKey, settingChanged); ok {
		kept = valuesOf(row)
	}

	next := Values{
		Lead: c.lead.apply(kept.Lead), Cover: c.cover.apply(kept.Cover), Safety: c.safety.apply(kept.Safety), Pack: c.pack.apply(kept.Pack),
		Supplier: c.supplier.apply(kept.Supplier), NotBought: c.notBought.apply(kept.NotBought),
	}

	changed := false

	if !next.same(kept) {
		changed = true

		if err := SaveSettings(ctx, q, keys, next, FromFile, at); err != nil {
			return false, err
		}
	}

	var units *int64
	if row, ok := keyed(mine, keys, mineKey, mineChanged); ok {
		units = &row.Units
	}

	after := c.mine.apply(units)
	if (after == nil) != (units == nil) || (after != nil && *after != *units) {
		changed = true

		if err := SaveMine(ctx, q, keys, after, today, FromFile, at); err != nil {
			return false, err
		}
	}

	return changed, nil
}
