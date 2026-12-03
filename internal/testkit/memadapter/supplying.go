package memadapter

import (
	"context"
	"slices"
	"strconv"
	gosync "sync"

	"github.com/prankyman/wyo/internal/marketplace"
)

// Supplying is the marketplace in memory that also gives the seller's deliveries to its own warehouses (Plan 14): it claims
// supplies.read beside every part of Stocking, keeps the deliveries put into it, gives each one Unchanged whose mark is the one
// the reading was told is known, and records how many deliveries each reading read whole.
type Supplying struct {
	*Stocking

	dmu        gosync.Mutex
	deliveries []marketplace.Delivery
	marks      map[string]int
	tick       int
	whole      []int
}

// NewSupplying returns the delivery-reading marketplace in memory.
func NewSupplying() *Supplying {
	return &Supplying{Stocking: NewStocking(10, false), marks: map[string]int{}}
}

// Describe implements marketplace.Adapter: the parts of Stocking and the deliveries, behind the category "supplies".
func (s *Supplying) Describe() marketplace.Description {
	d := s.Stocking.Describe()
	d.Capabilities = append(d.Capabilities, marketplace.SuppliesRead)
	d.OnTheWayCategory = "supplies"

	return d
}

// Capable implements marketplace.Adapter.
func (s *Supplying) Capable(c marketplace.Capability, _ bool) bool { return s.Describe().Supports(c) }

// PutDelivery adds or changes a delivery; its mark moves.
func (s *Supplying) PutDelivery(d marketplace.Delivery) {
	s.dmu.Lock()
	defer s.dmu.Unlock()

	s.tick++
	s.marks[d.Number] = s.tick
	s.deliveries = slices.DeleteFunc(s.deliveries, func(old marketplace.Delivery) bool { return old.Number == d.Number })
	s.deliveries = append(s.deliveries, d)
}

// RemoveDelivery takes a delivery out: the marketplace no longer gives it.
func (s *Supplying) RemoveDelivery(number string) {
	s.dmu.Lock()
	defer s.dmu.Unlock()

	s.deliveries = slices.DeleteFunc(s.deliveries, func(d marketplace.Delivery) bool { return d.Number == number })
}

// Whole lists, for each reading, how many deliveries it read whole (not Unchanged).
func (s *Supplying) Whole() []int {
	s.dmu.Lock()
	defer s.dmu.Unlock()

	return slices.Clone(s.whole)
}

// Deliveries implements marketplace.SuppliesReader: every delivery kept, its mark the number of its last change; a key that
// lacks "supplies" reads nothing.
func (s *Supplying) Deliveries(_ context.Context, conn marketplace.Conn, _ []marketplace.Product, known map[string]string) ([]marketplace.Delivery, error) {
	if err := s.failure(); err != nil {
		return nil, err
	}

	if conn.Lacks("supplies") {
		return nil, nil
	}

	s.dmu.Lock()
	defer s.dmu.Unlock()

	out := make([]marketplace.Delivery, 0, len(s.deliveries))
	whole := 0

	for _, d := range s.deliveries {
		d.Updated = strconv.Itoa(s.marks[d.Number])
		if mark, ok := known[d.Number]; ok && mark == d.Updated {
			d.Unchanged, d.Warehouse, d.WarehouseName, d.Day, d.Units = true, "", "", "", nil
		} else {
			whole++
		}

		out = append(out, d)
	}

	s.whole = append(s.whole, whole)

	return out, nil
}
