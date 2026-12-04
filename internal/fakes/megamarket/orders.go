package megamarket

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	// defaultCount and maxCount are the count of order/search. The DBS file gives neither, so both are the fake's choice, not
	// Мегамаркет's: a request without a count is answered 100 shipments, and one that asks for more than 100 is refused.
	defaultCount = 100
	maxCount     = 100
)

type searchRequest struct {
	Data struct {
		DateFrom string   `json:"dateFrom"`
		DateTo   string   `json:"dateTo"`
		Count    int      `json:"count"`
		Offset   int      `json:"offset"`
		Statuses []string `json:"statuses"`
		// ProcessSchemes is read by nobody: the fake records it in the call log (the kit keeps every body) and does not filter by
		// it. The documents do not say which shipment each scheme takes (the research's gap J5), so every shipment is taken
		// whatever schemes are named; this is the fake's choice, not Мегамаркет's.
		ProcessSchemes []struct {
			Scheme           string `json:"scheme"`
			DeliveryOperator string `json:"deliveryOperator"`
		} `json:"processSchemes"`
	} `json:"data"`
}

type searchAnswer struct {
	Success int        `json:"success"`
	Meta    struct{}   `json:"meta"`
	Data    searchData `json:"data"`
}

type searchData struct {
	Shipments []string `json:"shipments"`
}

// parseMoment reads a date of a request: with an offset as it says, and, as the DBS file says of dateFrom and dateTo, a date
// without a time zone as UTC.
func parseMoment(text string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, text); err == nil {
		return t, nil
	}

	for _, layout := range []string{"2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, text, time.UTC); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("%q is not a date", text)
}

// orderSearch answers order/search: the numbers of the shipments created within dateFrom and dateTo (both inclusive) that have one
// of the statuses, sorted by their creation date and then by their number, by pages of count from offset.
func (c *call) orderSearch() {
	var req searchRequest
	if !c.body(&req) {
		return
	}

	in := req.Data

	from, to, ok := c.span(in.DateFrom, in.DateTo)
	if !ok {
		return
	}

	if depth := c.st.searchDepth; depth > 0 && !from.IsZero() && from.Before(c.st.clock.Now().AddDate(0, 0, -depth)) {
		badRequest(c.w, fmt.Sprintf("dateFrom is further back than the %d days a search may reach", depth))

		return
	}

	if in.Count < 0 || in.Count > maxCount || in.Offset < 0 {
		badRequest(c.w, fmt.Sprintf("count must be from 0 to %d and offset cannot be negative", maxCount))

		return
	}

	count := in.Count
	if count == 0 {
		count = defaultCount
	}

	var found []*shipment

	for _, s := range c.st.shipments {
		switch {
		case !from.IsZero() && s.created.Before(from), !to.IsZero() && s.created.After(to):
			continue
		case len(in.Statuses) > 0 && !slices.Contains(in.Statuses, s.status):
			continue
		}

		found = append(found, s)
	}

	slices.SortFunc(found, func(a, b *shipment) int {
		if byDate := a.created.Compare(b.created); byDate != 0 {
			return byDate
		}

		return strings.Compare(a.id, b.id)
	})

	numbers := []string{}

	for i := in.Offset; i < len(found) && i < in.Offset+count; i++ {
		numbers = append(numbers, found[i].id)
	}

	c.json(http.StatusOK, searchAnswer{Success: 1, Data: searchData{Shipments: numbers}})
}

// span reads dateFrom and dateTo, answering 400 itself for one that is not a date.
func (c *call) span(fromText, toText string) (from, to time.Time, ok bool) {
	for _, one := range []struct {
		name string
		text string
		into *time.Time
	}{{"dateFrom", fromText, &from}, {"dateTo", toText, &to}} {
		if one.text == "" {
			continue
		}

		moment, err := parseMoment(one.text)
		if err != nil {
			badRequest(c.w, one.name+": "+err.Error())

			return time.Time{}, time.Time{}, false
		}

		*one.into = moment
	}

	return from, to, true
}

type getRequest struct {
	Data struct {
		Shipments []string `json:"shipments"`
	} `json:"data"`
}

type getAnswer struct {
	Success int     `json:"success"`
	Data    getData `json:"data"`
}

type getData struct {
	Shipments []shipmentView `json:"shipments"`
}

// orderGet answers order/get: the shipments named that exist, in the order they were named; a number nobody knows is left out. When
// setup gave getLimit, a request that names more shipments than that is refused: the largest number order/get takes is not
// documented (the research's gap J6), so the limit is the fake's choice, not Мегамаркет's.
func (c *call) orderGet() {
	var req getRequest
	if !c.body(&req) {
		return
	}

	if req.Data.Shipments == nil {
		badRequest(c.w, "data.shipments is required")

		return
	}

	if limit := c.st.getLimit; limit > 0 && len(req.Data.Shipments) > limit {
		badRequest(c.w, "at most "+strconv.Itoa(limit)+" shipments can be asked for at once, "+strconv.Itoa(len(req.Data.Shipments))+" were named")

		return
	}

	views := []shipmentView{}

	for _, id := range req.Data.Shipments {
		if s := c.st.shipment(id); s != nil {
			views = append(views, s.view())
		}
	}

	c.json(http.StatusOK, getAnswer{Success: 1, Data: getData{Shipments: views}})
}

func (st *state) shipment(id string) *shipment {
	for _, s := range st.shipments {
		if s.id == id {
			return s
		}
	}

	return nil
}
