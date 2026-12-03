// Package zone is the time zone the owner chose (Plan 12, section J; register item 52): one holder of the current zone, read by
// the engine when it cuts a record's day and by the API when it counts «today», and the list of zones the owner may choose. Until
// the owner chooses one, the wyo server counts in Moscow's time and says so. The zones' data are carried inside the wyo server
// (time/tzdata), so it never depends on the server's own files of zones.
package zone

import (
	"sync/atomic"
	"time"

	// The zones' data inside the program: a server without its own files of zones knows every zone too.
	_ "time/tzdata"
)

// Default is the zone counted in until the owner chooses one: Moscow's, the marketplaces' own.
const Default = "Europe/Moscow"

// Zone is a time zone: its IANA name, whether the owner chose it (false: the default, never chosen), and its location.
type Zone struct {
	Name     string
	Chosen   bool
	Location *time.Location
}

// Holder holds the current zone; it is safe to read and change from any goroutine. The zero Holder and a nil one hold the
// default.
type Holder struct {
	current atomic.Pointer[Zone]
}

// NewHolder holds the default zone, not chosen.
func NewHolder() *Holder { return &Holder{} }

// Current is the zone held now.
func (h *Holder) Current() Zone {
	if h != nil {
		if z := h.current.Load(); z != nil {
			return *z
		}
	}

	return Zone{Name: Default, Location: moscow}
}

// Location is the location of the zone held now.
func (h *Holder) Location() *time.Location { return h.Current().Location }

// Today is the day of a moment in the zone held now (YYYY-MM-DD).
func (h *Holder) Today(now time.Time) string { return now.In(h.Location()).Format(time.DateOnly) }

// Set holds a zone by its name; an unknown name is refused and the zone held stays.
func (h *Holder) Set(name string, chosen bool) error {
	loc, err := time.LoadLocation(name)
	if err != nil {
		return err
	}

	h.current.Store(&Zone{Name: name, Chosen: chosen, Location: loc})

	return nil
}

// Moscow is the location of Moscow's time: the marketplaces' own days (a day of advertising spend, a day of a money document)
// are Moscow's, whatever zone the owner chose.
func Moscow() *time.Location { return moscow }

// moscow is the default zone's location; the program carries the data of every zone, so loading it cannot fail.
var moscow = must(time.LoadLocation(Default))

func must(loc *time.Location, err error) *time.Location {
	if err != nil {
		panic(err)
	}

	return loc
}
