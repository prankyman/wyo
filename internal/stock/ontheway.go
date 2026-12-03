package stock

import (
	"slices"
	"strconv"
	"time"

	"github.com/prankyman/wyo/internal/store"
)

// LongDays is how many days after its day a delivery still on its way stops counting (Plan 14, section A). No marketplace
// documents how long a delivery may take, so the number is wyo's own, and the «?» of «Давно в пути» names it.
const LongDays = 30

// Counted is what a delivery counts on a day: Counts — its units not yet accepted are on the way —, Planned — it has not left the
// seller, so it is shown and never counted —, and Long — it is still on its way LongDays after its day, so it counts nothing and
// is listed as long on its way.
type Counted struct {
	Counts  bool
	Planned bool
	Long    bool
}

// OnTheWay is the one rule of what a delivery counts on the day today (YYYY-MM-DD) of the owner's zone (Plan 14, section A): its
// units not yet accepted count as on the way from the stage in which the goods have left the seller until the marketplace has
// accepted them; a delivery not sent yet is planned — shown, never counted, because its units are still in the seller's own
// stock —; one that counts nothing counts nothing; and one still on its way LongDays after its day — its planned day, or the day a
// reading first found it on its way when the marketplace names none — stops counting and is long on its way, because wyo cannot
// know whether it was lost and must not count it for ever.
func OnTheWay(d store.Delivery, today string, zone *time.Location) Counted {
	switch d.Stage {
	case store.StagePlanned:
		return Counted{Planned: true}
	case store.StageOnTheWay:
	default:
		return Counted{}
	}

	day := d.Day
	if day == "" && !d.Since.IsZero() {
		day = d.Since.In(zone).Format(store.DayLayout)
	}

	if from, err := time.Parse(store.DayLayout, day); err == nil && today >= from.AddDate(0, 0, LongDays).Format(store.DayLayout) {
		return Counted{Long: true}
	}

	return Counted{Counts: true}
}

// WithDeliveries is the stock's view with the units of each delivery on its way added to the row of its product in the warehouse
// of the marketplace's own it goes to (Plan 14, «едет на этот склад»): a row is made when the product has none there, and the
// warehouse is named from the delivery when the marketplace's list lacks it. A delivery that does not count on the day today, a
// unit whose product the adapter did not find in the catalogue and a delivery that names no warehouse add nothing. The data given
// is not changed.
func WithDeliveries(d Data, deliveries []store.Delivery, today string, zone *time.Location) Data {
	d.Stock = slices.Clone(d.Stock)
	d.Own = slices.Clone(d.Own)

	rows := map[string]int{}
	for i, r := range d.Stock {
		if r.Own {
			rows[rowKey(r.AccountID, r.Warehouse, r.Product)] = i
		}
	}

	named := map[string]bool{}
	for _, w := range d.Own {
		named[rowKey(w.AccountID, w.Number, "")] = true
	}

	for _, del := range deliveries {
		if del.Warehouse == "" || !OnTheWay(del, today, zone).Counts {
			continue
		}

		if key := rowKey(del.AccountID, del.Warehouse, ""); !named[key] && del.WarehouseName != "" {
			named[key] = true
			d.Own = append(d.Own, store.OwnWarehouse{AccountID: del.AccountID, Number: del.Warehouse, Name: del.WarehouseName})
		}

		for _, u := range del.Units {
			if u.Product == "" {
				continue
			}

			key := rowKey(del.AccountID, del.Warehouse, u.Product)

			i, ok := rows[key]
			if !ok {
				i = len(d.Stock)
				rows[key] = i
				d.Stock = append(d.Stock, store.StockRow{AccountID: del.AccountID, Own: true, Warehouse: del.Warehouse, Product: u.Product, ReadAt: del.ReadAt})
			}

			sum := u.Remaining
			if d.Stock[i].OnTheWay != nil {
				sum += *d.Stock[i].OnTheWay
			}

			d.Stock[i].OnTheWay = &sum
		}
	}

	return d
}

func rowKey(account int64, warehouse, product string) string {
	return strconv.FormatInt(account, 10) + "\x00" + warehouse + "\x00" + product
}
