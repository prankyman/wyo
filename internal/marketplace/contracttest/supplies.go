package contracttest

import (
	"slices"
	"testing"

	"github.com/prankyman/wyo/internal/marketplace"
)

// DeliverySpec is a delivery the suite asks the fake to make: Units of the product numbered Product (as the catalogue gives it)
// to the marketplace's own warehouse Stock.OwnWarehouse, in the stage given (marketplace.StagePlanned or StageOnTheWay), planned
// for Day (YYYY-MM-DD).
type DeliverySpec struct {
	Product string
	Units   int64
	Stage   string
	Day     string
}

// SuppliesFixture holds the fake's control calls of the part of Plan 14 (supplies.read); an adapter that does not claim it needs
// none. Each call acts for the key's seller only.
type SuppliesFixture struct {
	// NewDelivery makes a delivery of the key's seller at the fake and returns its number as the adapter gives it (Delivery.Number);
	// nil for an adapter whose description says OnTheWayInStock.
	NewDelivery func(t *testing.T, key map[string]string, d DeliverySpec) string
	// Accept makes the marketplace accept units of the delivery; accepting all of them ends it.
	Accept func(t *testing.T, key map[string]string, number string, units int64)
	// SetOnTheWay sets the units on the way and planned of the product in the warehouse Stock.OwnWarehouse, for an adapter whose
	// description says OnTheWayInStock; nil for another.
	SetOnTheWay func(t *testing.T, key map[string]string, product string, onTheWay, planned int64)
	// Lacking gives the key form's fields of a working key of a fresh seller that lacks Description.OnTheWayCategory.
	Lacking func(t *testing.T) map[string]string
}

// The case of the part of Plan 14.
func suppliesCases() map[marketplace.Capability]func(t *testing.T, f Fixture) {
	return map[marketplace.Capability]func(t *testing.T, f Fixture){marketplace.SuppliesRead: suppliesRead}
}

func suppliesRead(t *testing.T, f Fixture) {
	desc := f.Adapter.Describe()
	s := f.Supplies

	expect(t, desc.OnTheWayCategory != "" && s.Lacking != nil, "the description names the key's category of supplies.read (%q) and "+
		"the fixture gives a key that lacks it", desc.OnTheWayCategory)
	expect(t, f.Stock.NewProduct != nil && f.Stock.OwnWarehouse != "", "the fixture gives no product or own warehouse at the fake")

	if desc.OnTheWayInStock {
		onTheWayInStock(t, f)

		return
	}

	r := implements[marketplace.SuppliesReader](t, f.Adapter, marketplace.SuppliesRead)
	expect(t, s.NewDelivery != nil && s.Accept != nil, "the fixture gives no way to make or accept a delivery at the fake")

	lacking := s.Lacking(t)
	list, err := r.Deliveries(t.Context(), f.Conn(t, lacking), nil, nil)
	expect(t, err == nil && len(list) == 0, "a key that lacks %s reads no delivery and no error: %v, %+v", desc.OnTheWayCategory, err, list)

	key := f.Key(t)
	conn := f.Conn(t, key)
	shirt := marketplace.Product{Article: "SUPPLY-SHIRT", Name: "Рубашка", Barcodes: []string{"4600000014001"}}
	shirt.Number = f.Stock.NewProduct(t, key, shirt)
	catalogue := []marketplace.Product{shirt}
	day := dayOf(f.Now, 2)

	going := s.NewDelivery(t, key, DeliverySpec{Product: shirt.Number, Units: 10, Stage: marketplace.StageOnTheWay, Day: day})
	planned := s.NewDelivery(t, key, DeliverySpec{Product: shirt.Number, Units: 4, Stage: marketplace.StagePlanned, Day: dayOf(f.Now, 9)})
	old := s.NewDelivery(t, key, DeliverySpec{Product: shirt.Number, Units: 3, Stage: marketplace.StageOnTheWay, Day: dayOf(f.Now, -40)})

	list, err = r.Deliveries(t.Context(), conn, catalogue, nil)
	expect(t, err == nil && len(list) == 3, "three deliveries made, three read: %v, %+v", err, list)
	expectDelivery(t, f, find(t, list, going), marketplace.StageOnTheWay, day, shirt, 10, 10)
	expectDelivery(t, f, find(t, list, planned), marketplace.StagePlanned, dayOf(f.Now, 9), shirt, 4, 4)
	expectDelivery(t, f, find(t, list, old), marketplace.StageOnTheWay, dayOf(f.Now, -40), shirt, 3, 3)

	known := map[string]string{}
	for _, d := range list {
		known[d.Number] = d.Updated
	}

	again, err := r.Deliveries(t.Context(), conn, catalogue, known)
	expect(t, err == nil && len(again) == 3 && !slices.ContainsFunc(again, func(d marketplace.Delivery) bool { return !d.Unchanged }),
		"a delivery whose mark is the one known is given Unchanged: %v, %+v", err, again)

	s.Accept(t, key, going, 6)
	s.Accept(t, key, old, 3)

	list, err = r.Deliveries(t.Context(), conn, catalogue, known)
	expect(t, err == nil, "the deliveries after the acceptance: %v", err)
	expectDelivery(t, f, find(t, list, going), marketplace.StageOnTheWay, day, shirt, 10, 4)
	expect(t, !slices.ContainsFunc(list, func(d marketplace.Delivery) bool { return d.Number == old && d.Stage != marketplace.StageNothing }),
		"a delivery accepted whole is no longer given, or counts nothing: %+v", list)
}

// find gives the delivery of a number in a reading.
func find(t *testing.T, list []marketplace.Delivery, number string) marketplace.Delivery {
	t.Helper()

	i := slices.IndexFunc(list, func(d marketplace.Delivery) bool { return d.Number == number })
	expect(t, i >= 0, "delivery %s is not in the reading %+v", number, list)

	return list[i]
}

// expectDelivery checks a delivery read whole: its stage, its own warehouse, its day, and one product found in the catalogue with
// the units planned and not yet accepted.
func expectDelivery(t *testing.T, f Fixture, d marketplace.Delivery, stage, day string, p marketplace.Product, planned, remaining int64) {
	t.Helper()

	expect(t, !d.Unchanged && d.Stage == stage && d.State != "" && d.Cabinet != "" && d.Updated != "" && d.Day == day &&
		d.Warehouse == f.Stock.OwnWarehouse && d.WarehouseName != "",
		"delivery %s: stage %s, a state, a cabinet's number, a mark, day %s, the own warehouse %s with its name: %+v",
		d.Number, stage, day, f.Stock.OwnWarehouse, d)
	expect(t, len(d.Units) == 1 && d.Units[0].Product == p.Number && d.Units[0].Planned == planned && d.Units[0].Remaining == remaining,
		"delivery %s holds product %s: %d planned, %d not accepted yet: %+v", d.Number, p.Number, planned, remaining, d.Units)
}

// onTheWayInStock is the case of a marketplace that gives the units on the way as numbers of its stock: its own warehouse's row
// carries them, and a key that lacks the category reads the stock without them.
func onTheWayInStock(t *testing.T, f Fixture) {
	s := f.Supplies
	expect(t, s.SetOnTheWay != nil, "the fixture gives no way to set the units on the way at the fake")

	r := implements[marketplace.StockReader](t, f.Adapter, marketplace.StockRead)
	_, isReader := f.Adapter.(marketplace.SuppliesReader)
	expect(t, !isReader, "an adapter that gives the units on the way in its stock reads no deliveries")

	for _, lacks := range []bool{false, true} {
		key := f.Key(t)
		if lacks {
			key = s.Lacking(t)
		}

		shirt := marketplace.Product{Article: "SUPPLY-SHIRT", Name: "Рубашка", Barcodes: []string{"4600000014002"}}
		shirt.Number = f.Stock.NewProduct(t, key, shirt)
		s.SetOnTheWay(t, key, shirt.Number, 50, 20)

		catalogue, _ := readCatalogue(t, implements[marketplace.ProductReader](t, f.Adapter, marketplace.ProductsRead), f.Conn(t, key), "")
		rows, err := r.OwnStock(t.Context(), f.Conn(t, key), catalogue)
		expect(t, err == nil, "the own stock: %v", err)

		i := slices.IndexFunc(rows, func(r marketplace.StockRow) bool {
			return r.Product == shirt.Number && r.Warehouse == f.Stock.OwnWarehouse
		})

		if lacks {
			expect(t, i < 0 || (rows[i].OnTheWay == nil && rows[i].Planned == nil),
				"a key that lacks %s reads no units on the way: %+v", f.Adapter.Describe().OnTheWayCategory, rows)

			continue
		}

		expect(t, i >= 0 && rows[i].OnTheWay != nil && *rows[i].OnTheWay == 50 && rows[i].Planned != nil && *rows[i].Planned == 20,
			"the own warehouse's row of the product carries 50 on the way and 20 planned: %+v", rows)
	}
}
