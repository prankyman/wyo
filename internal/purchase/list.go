package purchase

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/notices"
	"github.com/prankyman/wyo/internal/profit"
	"github.com/prankyman/wyo/internal/sales"
	"github.com/prankyman/wyo/internal/settings"
	"github.com/prankyman/wyo/internal/stock"
	"github.com/prankyman/wyo/internal/store"
)

// Why a product is not bought (Product.NotBoughtBy).
const (
	// ByOwner: the owner ticked «Не закупаю».
	ByOwner = "owner"
	// ByArchive: every marketplace product of it is archived at its marketplace, and the owner did not say otherwise.
	ByArchive = "archived"
)

// Input is what «Закупка» is counted from, as the store holds it: today and the owner's zone, the registry's defaults, the
// stock, the order lines and the record of days since the period's first day, the owner's numbers and the cost prices.
type Input struct {
	Today    string
	Zone     *time.Location
	Defaults settings.PurchaseDefaults
	Stock    stock.Data
	Lines    []store.OrderedLine
	Days     []store.StockDay
	// Since is the first day of the record of stock ("" while it holds none): the days before it are not known.
	Since    string
	Settings []store.PurchaseSetting
	Mine     []store.MyStock
	Orders   []store.SupplierOrder
	Prices   []store.CostPrice
	// Deliveries are every account's deliveries to the marketplaces' own warehouses (Plan 14), and OnTheWayCategories the category
	// of the key that opens them, by marketplace's code (CategoriesOf).
	Deliveries         []store.Delivery
	OnTheWayCategories map[string]string
}

// ReadAt is the time of the last reading of stock, zero when none was read.
func (in Input) ReadAt() time.Time {
	var last time.Time

	for _, r := range in.Stock.Reads {
		if r.ReadAt.After(last) {
			last = r.ReadAt
		}
	}

	return last
}

// Own says which of a product's settings are its own; the others are the registry's defaults.
type Own struct {
	Lead   bool
	Cover  bool
	Safety bool
	Pack   bool
}

// PlaceSpeed is a product in one place — a marketplace's own warehouse, a seller's warehouse or a real warehouse —: its units
// «Доступно» there (nil when the place does not give the number), the speed of the orders shipped from it, and «Хватит на».
type PlaceSpeed struct {
	ID          string
	Name        string
	AccountID   int64
	AccountName string
	Marketplace string
	Own         bool
	RealID      int64
	Available   *int64
	Sales       Sales
	Lasts       *int64
}

// Product is one matched product of «Закупка», counted: its speed over the period, its position, its settings — the product's
// own or the defaults —, the result of Count, the cost price of one unit today and the sum of «Купить» (nil without a cost
// price), the owner's numbers, its places with «Раньше всего кончится», and the units of the orders tied to no place.
type Product struct {
	sales.Product
	Result

	Period      Period
	Sales       Sales
	Position    Position
	Settings    Settings
	Own         Own
	Supplier    string
	NotBoughtBy string
	Price       *int64
	Sum         *int64
	Mine        *store.MyStock
	Orders      []store.SupplierOrder
	Places      []PlaceSpeed
	Earliest    *PlaceSpeed
	Unplaced    Sales
	Reals       []stock.RealNumbers
	// RealPlaces are the numbers each place of a real warehouse gives, shown when they differ.
	RealPlaces []stock.PlacedNumbers
	// OnTheWay is what the product has on its way to the marketplaces' own warehouses beside the units counted (Plan 14).
	OnTheWay OnTheWay
}

// Late counts the product's entries ordered from a supplier that are still open after their expected day.
func (p Product) Late(today string) int {
	n := 0

	for _, o := range p.Orders {
		if o.State == store.SupplierOrderOpen && o.ExpectedOn < today {
			n++
		}
	}

	return n
}

// lastsOf is «Хватит на» of units at a speed: whole days, rounded down; nil without a speed or without the number of units.
func lastsOf(have *int64, s Sales) *int64 {
	if have == nil || !s.Known() {
		return nil
	}

	days := max(floorDiv(*have*s.Counted(), s.Units()), 0)

	return &days
}

// NoStockDays gives the days without stock of a matched product: the days on which every marketplace product of it was named by a
// reading and had nothing available. A day on which one of them was not named, or has no record, is not known, and a day not
// known counts as a day with stock: a number the marketplace does not give is never 0.
func NoStockDays(members []store.Product, days []store.StockDay) map[string]bool {
	of := map[string]bool{}
	for _, m := range members {
		of[keyOf(m.AccountID, m.Number)] = true
	}

	empty := map[string]int{}

	for _, d := range days {
		if of[keyOf(d.AccountID, d.Product)] && d.Named && d.Available == 0 {
			empty[d.Day]++
		}
	}

	out := map[string]bool{}

	for day, n := range empty {
		if n == len(members) {
			out[day] = true
		}
	}

	return out
}

func keyOf(account int64, number string) string { return strconv.FormatInt(account, 10) + "/" + number }

// keyed finds, of the rows kept by the keys of a product, the one changed last.
func keyed[T any](rows []T, keys []sales.Key, key func(T) sales.Key, changed func(T) time.Time) (T, bool) {
	var (
		best  T
		found bool
	)

	for _, r := range rows {
		if !slices.Contains(keys, key(r)) {
			continue
		}

		if !found || changed(r).After(changed(best)) {
			best, found = r, true
		}
	}

	return best, found
}

// settingsOf resolves a product's settings: its own values where the owner set them, the defaults elsewhere.
func settingsOf(p *Product, kept []store.PurchaseSetting, d settings.PurchaseDefaults) {
	p.Settings = Settings{Lead: int64(d.Lead), Cover: int64(d.Cover), Safety: int64(d.Safety), Pack: int64(d.Pack)}

	row, ok := keyed(kept, p.Keys,
		func(s store.PurchaseSetting) sales.Key { return sales.Key{Kind: s.KeyKind, Value: s.Key} },
		func(s store.PurchaseSetting) time.Time { return s.ChangedAt })

	archived := !slices.ContainsFunc(p.Members, func(m store.Product) bool { return !m.Archived })

	switch {
	case ok && row.NotBought != nil:
		if *row.NotBought {
			p.NotBoughtBy = ByOwner
		}
	case archived:
		p.NotBoughtBy = ByArchive
	}

	p.Settings.NotBought = p.NotBoughtBy != ""

	if !ok {
		return
	}

	for _, v := range []struct {
		own   *bool
		value *int64
		kept  *int64
	}{
		{&p.Own.Lead, &p.Settings.Lead, row.LeadDays},
		{&p.Own.Cover, &p.Settings.Cover, row.CoverDays},
		{&p.Own.Safety, &p.Settings.Safety, row.SafetyDays},
		{&p.Own.Pack, &p.Settings.Pack, row.Pack},
	} {
		if v.kept != nil {
			*v.own, *v.value = true, *v.kept
		}
	}

	if row.Supplier != nil {
		p.Supplier = *row.Supplier
	}
}

// places ties orders to places: a place by its account, kind and number, and the places of an account and kind by name.
type places struct {
	byNumber map[string]stock.Place
	byName   map[string][]stock.Place
}

func placeKey(account int64, own bool, s string) string {
	return keyOf(account, strconv.FormatBool(own)+"/"+s)
}

func newPlaces(list []stock.Place) places {
	p := places{byNumber: map[string]stock.Place{}, byName: map[string][]stock.Place{}}

	for _, pl := range list {
		p.byNumber[placeKey(pl.AccountID, pl.Own, pl.Warehouse)] = pl
		if pl.WarehouseName != "" {
			key := placeKey(pl.AccountID, pl.Own, pl.WarehouseName)
			p.byName[key] = append(p.byName[key], pl)
		}
	}

	return p
}

// of finds the place an order line was shipped from: its warehouse's number at the account — a seller's warehouse for the
// seller's scheme, the marketplace's own for the other —, else the one place of that kind with the warehouse's name; none
// when neither names exactly one place.
func (p places) of(l store.OrderedLine) (stock.Place, bool) {
	own := l.Scheme == string(marketplace.SchemeFBO)

	if pl, ok := p.byNumber[placeKey(l.AccountID, own, l.WarehouseNumber)]; ok && l.WarehouseNumber != "" {
		return pl, true
	}

	if list := p.byName[placeKey(l.AccountID, own, l.WarehouseName)]; len(list) == 1 && l.WarehouseName != "" {
		return list[0], true
	}

	return stock.Place{}, false
}

// speedID is the id a product's place is counted under: a real warehouse's own, else the place's.
func speedID(pl stock.Place) string {
	if pl.RealID != 0 {
		return "r:" + strconv.FormatInt(pl.RealID, 10)
	}

	return pl.ID
}

// placesOf gives a product's places: those that hold it, in the order of the places, a real warehouse once by its largest number,
// then those that only shipped its orders; each with its speed and «Хватит на».
func placesOf(m stock.Matched, all []stock.Place, lines map[string][]Line, period Period, noStock map[string]bool) []PlaceSpeed {
	var out []PlaceSpeed

	at := map[string]int{}
	reals := map[int64]stock.RealNumbers{}

	for _, r := range m.Reals {
		reals[r.ID] = r
	}

	add := func(pl stock.Place, available *int64) {
		id := speedID(pl)
		if i, ok := at[id]; ok {
			if pl.RealID == 0 {
				out[i].Available = sum(out[i].Available, available)
			}

			return
		}

		ps := PlaceSpeed{
			ID: id, Name: pl.WarehouseName, AccountID: pl.AccountID, AccountName: pl.AccountName, Marketplace: pl.Marketplace, Own: pl.Own,
			RealID: pl.RealID, Available: available,
		}
		if pl.RealID != 0 {
			ps = PlaceSpeed{ID: id, Name: pl.RealName, RealID: pl.RealID, Available: reals[pl.RealID].Available}
		}

		if ps.Name == "" {
			ps.Name = pl.Warehouse
		}

		at[id] = len(out)
		out = append(out, ps)
	}

	for _, r := range m.Places {
		add(r.Place, r.Numbers.Available)
	}

	for _, pl := range all {
		if id := speedID(pl); len(lines[id]) > 0 {
			add(pl, nil)
		}
	}

	for i := range out {
		out[i].Sales = Speed(lines[out[i].ID], period, noStock)
		out[i].Lasts = lastsOf(out[i].Available, out[i].Sales)
	}

	return out
}

func sum(a, b *int64) *int64 {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	default:
		s := *a + *b

		return &s
	}
}

// earliest is the place with the fewest days of stock, the first of them on a tie; nil when no place has a number of days.
func earliest(list []PlaceSpeed) *PlaceSpeed {
	var best *PlaceSpeed

	for i := range list {
		if l := list[i].Lasts; l != nil && (best == nil || *l < *best.Lasts) {
			best = &list[i]
		}
	}

	return best
}

// List counts every matched product of the catalogue (Plan 13, section F).
func List(in Input) []Product {
	c := sales.NewCatalogue(in.Stock.Products)
	period := PeriodOf(in.Today, in.Defaults.Window)
	all := stock.Places(in.Stock)
	tie := newPlaces(all)
	zone := in.Zone

	if zone == nil {
		zone = time.UTC
	}

	type tied struct {
		line  Line
		place string
	}

	byProduct := map[string][]tied{}

	for _, l := range in.Lines {
		first := ""
		if len(l.Barcodes) > 0 {
			first = l.Barcodes[0]
		}

		id := c.Find(store.Sale{AccountID: l.AccountID, Product: l.ProductID, Card: l.ProductID, Size: l.Size, Barcode: first, Article: l.Article})
		if _, ok := c.Product(id); !ok {
			continue
		}

		t := tied{line: Line{Day: l.CreatedAt.In(zone).Format(store.DayLayout), Units: l.Quantity, Cancelled: l.State == string(marketplace.StateCancelled)}}
		if pl, ok := tie.of(l); ok {
			t.place = speedID(pl)
		}

		byProduct[id] = append(byProduct[id], t)
	}

	prices := map[string][]sales.Key{}
	for _, p := range c.Products() {
		prices[p.ID] = p.Keys
	}

	costs := sales.PricesOf(in.Prices, prices)
	ways := onTheWayOf(in, c)

	var out []Product

	for _, m := range stock.Products(in.Stock, "") {
		id := c.Find(store.Sale{AccountID: m.Products[0].AccountID, Product: m.Products[0].Number})

		cp, ok := c.Product(id)
		if !ok {
			continue
		}

		p := Product{Product: cp, Period: period, Reals: m.Reals}
		for _, r := range m.Places {
			if r.Place.RealID != 0 {
				p.RealPlaces = append(p.RealPlaces, r)
			}
		}

		settingsOf(&p, in.Settings, in.Defaults)

		noStock := NoStockDays(cp.Members, in.Days)
		lines, placed := []Line{}, map[string][]Line{}
		unplaced := []Line{}

		for _, t := range byProduct[id] {
			lines = append(lines, t.line)
			if t.place == "" {
				unplaced = append(unplaced, t.line)
			} else {
				placed[t.place] = append(placed[t.place], t.line)
			}
		}

		p.Sales, p.Unplaced = Speed(lines, period, noStock), Speed(unplaced, period, noStock)
		p.Position.Marketplaces = m.Available

		if mine, ok := keyed(in.Mine, cp.Keys,
			func(s store.MyStock) sales.Key { return sales.Key{Kind: s.KeyKind, Value: s.Key} },
			func(s store.MyStock) time.Time { return s.ChangedAt }); ok {
			p.Mine, p.Position.Mine = &mine, mine.Units
		}

		for _, o := range in.Orders {
			if slices.Contains(cp.Keys, sales.Key{Kind: o.KeyKind, Value: o.Key}) {
				p.Orders = append(p.Orders, o)
				if o.State == store.SupplierOrderOpen {
					p.Position.Ordered += o.Units
				}
			}
		}

		countOnTheWay(&p, ways[id], in)
		p.Result = Count(p.Sales, p.Position, p.Settings, in.Today)
		p.Price = profit.CostOf(costs[id], in.Today, 1)
		p.Sum = profit.CostOf(costs[id], in.Today, int(p.Buy))
		p.Places = placesOf(m, all, placed, period, noStock)
		p.Earliest = earliest(p.Places)
		out = append(out, p)
	}

	slices.SortStableFunc(out, order)

	return out
}

// rank orders the states on the list: what to order first.
var rank = map[string]int{StateDue: 0, StateSoon: 1, StateEnough: 2, StateNoSales: 3, StateNotBought: 4}

// order sorts the list: «Пора заказать» first — the red ones first —, then by the day to order by, then by article.
func order(a, b Product) int {
	return cmp.Or(
		cmp.Compare(rank[a.State], rank[b.State]),
		-cmp.Compare(boolInt(a.Urgent), boolInt(b.Urgent)),
		cmp.Compare(a.OrderBy, b.OrderBy),
		cmp.Compare(strings.ToLower(a.Article), strings.ToLower(b.Article)),
		cmp.Compare(a.ID, b.ID),
	)
}

func boolInt(b bool) int {
	if b {
		return 1
	}

	return 0
}

// Filter is what the owner chose on «Закупка»: a state (empty: every state but «Не закупаю»), a supplier (empty: every one) and a
// search by article, name or barcode.
type Filter struct {
	State    string
	Supplier string
	Query    string
}

// matches says whether a product answers the supplier and the search of a filter.
func (f Filter) matches(p Product) bool {
	if f.Supplier != "" && p.Supplier != f.Supplier {
		return false
	}

	q := strings.ToLower(strings.TrimSpace(f.Query))
	if q == "" {
		return true
	}

	if strings.Contains(strings.ToLower(p.Article), q) || strings.Contains(strings.ToLower(p.Name), q) {
		return true
	}

	return slices.ContainsFunc(p.Barcodes, func(b string) bool { return strings.Contains(b, q) })
}

// Select gives the products a filter shows and the count of each state among the products that answer its supplier and search.
func Select(list []Product, f Filter) ([]Product, map[string]int) {
	counts := map[string]int{}

	var shown []Product

	for _, p := range list {
		if !f.matches(p) {
			continue
		}

		counts[p.State]++

		if p.State == f.State || (f.State == "" && p.State != StateNotBought) {
			shown = append(shown, p)
		}
	}

	return shown, counts
}

// Suppliers lists the suppliers the owner named, sorted.
func Suppliers(list []Product) []string {
	var out []string

	for _, p := range list {
		if p.Supplier != "" && !slices.Contains(out, p.Supplier) {
			out = append(out, p.Supplier)
		}
	}

	slices.Sort(out)

	return out
}

// Overview is the card «Закупка» of «Обзор» and the bell's count: the products «Пора заказать» — Urgent of them red —, «Скоро»,
// the nearest day to order by, the sum of «Купить» at the cost prices and the products to buy without a cost price, and the
// entries ordered from a supplier past their day. A product not bought is in none of them.
type Overview struct {
	Due          int
	Urgent       int
	Soon         int
	Nearest      string
	Sum          int64
	WithoutPrice int
	Late         int
	// Long counts the deliveries still on their way 30 days after their day (Plan 14).
	Long int
}

// OverviewOf counts the card of «Обзор» of a list.
func OverviewOf(list []Product, today string) Overview {
	o := Overview{Long: longOf(list)}

	for _, p := range list {
		o.Late += p.Late(today)

		if p.State == StateNotBought || p.State == StateNoSales {
			continue
		}

		switch p.State {
		case StateDue:
			o.Due++
			if p.Urgent {
				o.Urgent++
			}
		case StateSoon:
			o.Soon++
		}

		if o.Nearest == "" || p.OrderBy < o.Nearest {
			o.Nearest = p.OrderBy
		}

		switch {
		case p.Buy == 0:
		case p.Sum == nil:
			o.WithoutPrice++
		default:
			o.Sum += *p.Sum
		}
	}

	return o
}

// The codes of the notices of «Закупка» (`notices.<code>` in messages/ru.json).
const (
	NoticeDue  = "purchase.due"
	NoticeLate = "purchase.late"
)

// NoticesOf gives the bell's notices of «Закупка»: how many products it is time to order — red when one of them runs out before a
// delivery ordered today arrives, orange otherwise — and how many entries ordered from a supplier are past their day. Each lasts
// as long as its cause; and how many deliveries are long on their way to the marketplaces' own warehouses (Plan 14).
func NoticesOf(o Overview) []notices.Notice {
	var out []notices.Notice

	if o.Due > 0 {
		tone := notices.ToneWarn
		if o.Urgent > 0 {
			tone = notices.ToneStop
		}

		out = append(out, notices.Notice{ID: NoticeDue, Source: notices.SourcePurchase, Code: NoticeDue, Tone: tone, Params: map[string]any{"count": o.Due}})
	}

	if o.Late > 0 {
		out = append(out, notices.Notice{
			ID: NoticeLate, Source: notices.SourcePurchase, Code: NoticeLate, Tone: notices.ToneInfo, Params: map[string]any{"count": o.Late},
		})
	}

	if o.Long > 0 {
		out = append(out, longNotice(o.Long))
	}

	return out
}
