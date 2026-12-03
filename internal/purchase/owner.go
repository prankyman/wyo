package purchase

import (
	"context"
	"errors"
	"time"
	"unicode/utf8"

	"github.com/prankyman/wyo/internal/issue"
	"github.com/prankyman/wyo/internal/sales"
	"github.com/prankyman/wyo/internal/store"
)

// The sources of the owner's numbers: typed on the page, or loaded from a file (the cost prices' words).
const (
	Typed    = sales.Typed
	FromFile = sales.File
)

// ErrNoKeys is a product with neither a barcode nor an article: the owner's numbers have no key to be kept by.
var ErrNoKeys = errors.New("the product has neither a barcode nor an article")

// The limits of the owner's numbers (the columns' checks of migration 0013).
var (
	limitLead   = [2]int64{0, 365}
	limitCover  = [2]int64{1, 365}
	limitSafety = [2]int64{0, 365}
	limitPack   = [2]int64{1, 100_000}
	limitUnits  = [2]int64{0, 10_000_000}
	limitEntry  = [2]int64{1, 10_000_000}
)

// maxText is the longest supplier's name or note, in characters.
const maxText = 200

// Values are a product's purchase settings as the owner gives them: a nil value is «по умолчанию», the registry's setting; a nil
// NotBought follows the archive of the product's marketplaces.
type Values struct {
	Lead      *int64
	Cover     *int64
	Safety    *int64
	Pack      *int64
	Supplier  *string
	NotBought *bool
}

// outside gives an issue when a number is outside its limits.
func outside(path string, v *int64, limit [2]int64) []issue.Issue {
	if v == nil || (*v >= limit[0] && *v <= limit[1]) {
		return nil
	}

	return []issue.Issue{{Path: path, Code: issue.OutOfRange, Params: map[string]any{"min": limit[0], "max": limit[1]}}}
}

// tooLong gives an issue when a text is longer than maxText characters.
func tooLong(path string, v *string) []issue.Issue {
	if v == nil || utf8.RuneCountInString(*v) <= maxText {
		return nil
	}

	return []issue.Issue{{Path: path, Code: issue.OutOfRange, Params: map[string]any{"max": maxText}}}
}

// check refuses the values outside their limits, each by its field.
func (v Values) check() error {
	var list []issue.Issue

	list = append(list, outside("leadDays", v.Lead, limitLead)...)
	list = append(list, outside("coverDays", v.Cover, limitCover)...)
	list = append(list, outside("safetyDays", v.Safety, limitSafety)...)
	list = append(list, outside("pack", v.Pack, limitPack)...)
	list = append(list, tooLong("supplier", v.Supplier)...)

	if len(list) > 0 {
		return &issue.Error{Issues: list}
	}

	return nil
}

// same says whether two settings hold the same values.
func (v Values) same(o Values) bool {
	eq := func(a, b *int64) bool { return (a == nil) == (b == nil) && (a == nil || *a == *b) }

	return eq(v.Lead, o.Lead) && eq(v.Cover, o.Cover) && eq(v.Safety, o.Safety) && eq(v.Pack, o.Pack) &&
		(v.Supplier == nil) == (o.Supplier == nil) && (v.Supplier == nil || *v.Supplier == *o.Supplier) &&
		(v.NotBought == nil) == (o.NotBought == nil) && (v.NotBought == nil || *v.NotBought == *o.NotBought)
}

// valuesOf reads the values of a kept row.
func valuesOf(s store.PurchaseSetting) Values {
	return Values{Lead: s.LeadDays, Cover: s.CoverDays, Safety: s.SafetyDays, Pack: s.Pack, Supplier: s.Supplier, NotBought: s.NotBought}
}

// SaveSettings keeps a product's purchase settings against every key of it, so that a marketplace product that later joins the
// product by one of its barcodes has them at once. A value outside its limits is refused with an *issue.Error naming its field.
func SaveSettings(ctx context.Context, q *store.Queries, keys []sales.Key, v Values, source string, at time.Time) error {
	if err := v.check(); err != nil {
		return err
	}

	if len(keys) == 0 {
		return ErrNoKeys
	}

	for _, k := range keys {
		row := store.PurchaseSetting{
			KeyKind: k.Kind, Key: k.Value, LeadDays: v.Lead, CoverDays: v.Cover, SafetyDays: v.Safety, Pack: v.Pack, Supplier: v.Supplier,
			NotBought: v.NotBought, Source: source,
		}
		if err := q.PutPurchaseSetting(ctx, row, at); err != nil {
			return err
		}
	}

	return nil
}

// SaveMine keeps «На моём складе» of a product against every key of it, typed on the day today; nil removes it.
func SaveMine(ctx context.Context, q *store.Queries, keys []sales.Key, units *int64, today, source string, at time.Time) error {
	if list := outside("units", units, limitUnits); len(list) > 0 {
		return &issue.Error{Issues: list}
	}

	if len(keys) == 0 {
		return ErrNoKeys
	}

	for _, k := range keys {
		var err error
		if units == nil {
			err = q.DropMyStock(ctx, k.Kind, k.Value)
		} else {
			err = q.PutMyStock(ctx, store.MyStock{KeyKind: k.Kind, Key: k.Value, Units: *units, SetOn: today, Source: source}, at)
		}

		if err != nil {
			return err
		}
	}

	return nil
}

// Entry is one entry of «Заказано у поставщика» as the owner gives it: the units, the day expected (YYYY-MM-DD) and a note.
type Entry struct {
	Units      int64
	ExpectedOn string
	Note       string
}

// check refuses an entry with units outside their limits, a day that is not a day, or a note too long.
func (e Entry) check() error {
	list := outside("units", &e.Units, limitEntry)

	if _, err := time.Parse(store.DayLayout, e.ExpectedOn); err != nil {
		list = append(list, issue.Issue{Path: "expectedOn", Code: issue.WrongKind})
	}

	list = append(list, tooLong("note", &e.Note)...)

	if len(list) > 0 {
		return &issue.Error{Issues: list}
	}

	return nil
}

// AddOrder keeps an entry ordered from a supplier against the product's first key; the product finds every entry of any of its
// keys.
func AddOrder(ctx context.Context, q *store.Queries, keys []sales.Key, e Entry, at time.Time) (store.SupplierOrder, error) {
	if err := e.check(); err != nil {
		return store.SupplierOrder{}, err
	}

	if len(keys) == 0 {
		return store.SupplierOrder{}, ErrNoKeys
	}

	return q.AddSupplierOrder(ctx, store.SupplierOrder{
		KeyKind: keys[0].Kind, Key: keys[0].Value, Units: e.Units, ExpectedOn: e.ExpectedOn, Note: e.Note,
	}, at)
}

// keysOfEntry gives the keys of the product an entry was kept for: the catalogue's product of its key, or the key alone when
// the catalogue no longer has it.
func keysOfEntry(c sales.Catalogue, o store.SupplierOrder) []sales.Key {
	var (
		id  string
		err error
	)

	if o.KeyKind == sales.ByBarcode {
		id, err = c.ByRow([]string{o.Key}, "")
	} else {
		id, err = c.ByRow(nil, o.Key)
	}

	if keys := c.KeysOf(id); err == nil && len(keys) > 0 {
		return keys
	}

	return []sales.Key{{Kind: o.KeyKind, Value: o.Key}}
}

// Arrived is «Пришло»: the entry stops counting as ordered; with addToMine its units are added to «На моём складе» of its product,
// typed today. An entry that is not open answers store.ErrNotFound.
func Arrived(ctx context.Context, q *store.Queries, c sales.Catalogue, id int64, addToMine bool, today string, at time.Time) error {
	o, err := q.SupplierOrder(ctx, id)
	if err != nil {
		return err
	}

	if err := q.MarkSupplierOrderArrived(ctx, id, at); err != nil {
		return err
	}

	if !addToMine {
		return nil
	}

	keys := keysOfEntry(c, o)

	kept, err := q.MyStock(ctx)
	if err != nil {
		return err
	}

	units := o.Units
	if mine, ok := keyed(kept, keys, mineKey, mineChanged); ok {
		units += mine.Units
	}

	return SaveMine(ctx, q, keys, &units, today, Typed, at)
}

func mineKey(s store.MyStock) sales.Key            { return sales.Key{Kind: s.KeyKind, Value: s.Key} }
func mineChanged(s store.MyStock) time.Time        { return s.ChangedAt }
func settingKey(s store.PurchaseSetting) sales.Key { return sales.Key{Kind: s.KeyKind, Value: s.Key} }

func settingChanged(s store.PurchaseSetting) time.Time { return s.ChangedAt }
