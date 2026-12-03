// Package purchase is «Закупка» (Plan 13): how fast each matched product sells, how many days what the seller has lasts, and how
// many units to buy from a supplier and by which day — wyo's own arithmetic over the orders the engine read, the stock it read and
// the owner's own numbers. One speed function (Speed) and one purchase function (Count) count every product, its places, the
// notices of the bell and the card of «Обзор». The package names no marketplace, orders nothing from a supplier and writes nothing
// to a marketplace.
package purchase

import (
	"time"

	"github.com/prankyman/wyo/internal/store"
)

// The states of a product on «Закупка», each a badge.
const (
	// StateDue is «Пора заказать»: what the seller has and has ordered lasts no longer than the delivery and the reserve.
	StateDue = "due"
	// StateSoon is «Скоро»: the day to order by comes within SoonDays.
	StateSoon = "soon"
	// StateEnough is «Хватает».
	StateEnough = "enough"
	// StateNoSales is «Нет продаж»: the speed is empty, so nothing is counted.
	StateNoSales = "noSales"
	// StateNotBought is «Не закупаю»: the owner no longer buys the product.
	StateNotBought = "notBought"
)

// The reasons a speed is empty (Sales.Why).
const (
	// NoSpeedNoSales: no unit was ordered on the period's days with stock (or every order was cancelled).
	NoSpeedNoSales = "noSales"
	// NoSpeedNoStock: every day of the period was a day without stock.
	NoSpeedNoStock = "noStock"
)

// SoonDays is how many days ahead a day to order by makes a product «Скоро».
const SoonDays = 7

// maxAhead bounds a day to order by: a product that sells one unit a year with a warehouse full of it orders by a day a century
// ahead, never by an overflowed date.
const maxAhead = 100 * 365

// Period is the days the speed of sales is counted over: the last Days whole days of the owner's zone, ending yesterday,
// because today is not over.
type Period struct {
	From string
	To   string
	Days int
}

// addDays gives the day n days after a day (YYYY-MM-DD).
func addDays(day string, n int) string {
	d, err := time.Parse(store.DayLayout, day)
	if err != nil {
		return day
	}

	return d.AddDate(0, 0, n).Format(store.DayLayout)
}

// PeriodOf gives the period of days whole days that ends the day before today.
func PeriodOf(today string, days int) Period {
	return Period{From: addDays(today, -days), To: addDays(today, -1), Days: days}
}

// Line is one order line of a product: the day its order was made in the owner's zone, its units, and whether its order was
// cancelled (whoever cancelled it).
type Line struct {
	Day       string
	Units     int
	Cancelled bool
}

// Sales is a product's speed of sales over a period: the period's days, how many of them were days without stock, and the
// units ordered on the other days — Cancelled of them in orders that were cancelled.
type Sales struct {
	Days      int
	NoStock   int
	Ordered   int
	Cancelled int
}

// Units is the units the buyers ordered and did not cancel on the counted days.
func (s Sales) Units() int64 { return int64(s.Ordered - s.Cancelled) }

// Counted is the period's days with stock: the speed's divisor.
func (s Sales) Counted() int64 { return int64(s.Days - s.NoStock) }

// Known says the speed can be counted: a day with stock and a unit ordered on it.
func (s Sales) Known() bool { return s.Why() == "" }

// Why says why the speed is empty: NoSpeedNoStock, NoSpeedNoSales, or "" when it is counted.
func (s Sales) Why() string {
	switch {
	case s.Counted() <= 0:
		return NoSpeedNoStock
	case s.Units() <= 0:
		return NoSpeedNoSales
	default:
		return ""
	}
}

// Speed is the one speed function (Plan 13, section B): over the period's days, the units of every line of the product by the day
// of its order, less those of cancelled orders, on the days that are not days without stock. A test order never reaches it: the
// store leaves it out. The speed is Units ÷ Counted units a day.
func Speed(lines []Line, p Period, noStock map[string]bool) Sales {
	s := Sales{Days: p.Days}

	for day := p.From; day <= p.To; day = addDays(day, 1) {
		if noStock[day] {
			s.NoStock++
		}
	}

	for _, l := range lines {
		if l.Day < p.From || l.Day > p.To || noStock[l.Day] {
			continue
		}

		s.Ordered += l.Units
		if l.Cancelled {
			s.Cancelled += l.Units
		}
	}

	return s
}

// Settings are the purchase settings a product is counted with: the days from ordering to being on sale (Lead), the days one
// purchase covers (Cover), the days kept in reserve (Safety), the units a supplier sells in one pack, and «Не закупаю».
type Settings struct {
	Lead      int64
	Cover     int64
	Safety    int64
	Pack      int64
	NotBought bool
}

// Position is what the seller has or will have without buying more: the units «Доступно» at the marketplaces (counted by
// stock.Available, nil when no place gives the number), «На моём складе», the units on their way to the marketplaces' warehouses
// and «Заказано у поставщика».
type Position struct {
	Marketplaces *int64
	Mine         int64
	OnTheWay     int64
	Ordered      int64
}

// Have is «Есть сейчас»: the units at the marketplaces and «На моём складе».
func (p Position) Have() int64 {
	have := p.Mine
	if p.Marketplaces != nil {
		have += *p.Marketplaces
	}

	return have
}

// Total is «Всего с заказанным»: Have, the units on the way and the units ordered from a supplier.
func (p Position) Total() int64 { return p.Have() + p.OnTheWay + p.Ordered }

// Result is a product counted: its state; Urgent — «Пора заказать» while what the seller has and has ordered lasts fewer days
// than the delivery, so even an order placed today arrives after the stock runs out (the maintainer, 2026-12-03); «Хватит на» in
// whole days (nil without a speed); «Заказать до» (empty without a speed or when not bought); and «Купить» in units.
type Result struct {
	State   string
	Urgent  bool
	Lasts   *int64
	OrderBy string
	Buy     int64
}

// floorDiv divides rounding down, for a negative number too.
func floorDiv(a, b int64) int64 {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}

	return q
}

// ceilDiv divides a number that is not negative by a positive one, rounding up.
func ceilDiv(a, b int64) int64 { return (a + b - 1) / b }

// Count is the one purchase function (Plan 13, section F), in whole numbers so that nothing is lost to rounding: with the speed
// Units ÷ Counted units a day,
//   - «Хватит на» = Есть сейчас ÷ speed, rounded down;
//   - «Пора заказать» when Всего с заказанным ÷ speed ≤ Lead + Safety;
//   - «Заказать до» = today + (Всего с заказанным ÷ speed − Lead − Safety), rounded down, never before today;
//   - «Купить» = speed × (Lead + Cover + Safety) − Всего с заказанным, rounded up to a whole unit and then up to the pack, 0 when it
//     is not above 0.
func Count(s Sales, pos Position, set Settings, today string) Result {
	if set.NotBought {
		return Result{State: StateNotBought}
	}

	if !s.Known() {
		return Result{State: StateNoSales}
	}

	units, days := s.Units(), s.Counted()
	lasts := max(floorDiv(pos.Have()*days, units), 0)
	total := pos.Total() * days
	beyond := total - (set.Lead+set.Safety)*units
	ahead := min(max(floorDiv(beyond, units), 0), maxAhead)

	r := Result{Lasts: &lasts, OrderBy: addDays(today, int(ahead))}

	switch {
	case beyond <= 0:
		r.State, r.Urgent = StateDue, total < set.Lead*units
	case ahead <= SoonDays:
		r.State = StateSoon
	default:
		r.State = StateEnough
	}

	if need := units*(set.Lead+set.Cover+set.Safety) - total; need > 0 {
		pack := max(set.Pack, 1)
		r.Buy = ceilDiv(ceilDiv(need, days), pack) * pack
	}

	return r
}
