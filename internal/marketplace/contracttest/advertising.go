package contracttest

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
)

// AdvertisingFixture holds the fake's control calls of the part of Plan 12 (advertising.read); an adapter that does not claim it
// needs none. Each call acts for the key's seller only.
type AdvertisingFixture struct {
	// Advertise makes a campaign of the key's seller run on the day (YYYY-MM-DD): the marketplace charges it an amount, part of it
	// paid by the marketplace's bonuses where the marketplace has bonuses, and ties a part of it, less than all, to one product of
	// the seller. It returns the campaign's number as the marketplace gives it.
	Advertise func(t *testing.T, key map[string]string, day string) string
	// Second gives the second key's fields of a working second key of the key's seller; nil for an adapter without a second key.
	Second func(t *testing.T, key map[string]string) map[string]string
	// Conn gives the Conn of an account that holds both keys; nil for an adapter without a second key.
	Conn func(t *testing.T, key, second map[string]string) marketplace.Conn
	// RefuseSecond makes the marketplace refuse that second key; nil for an adapter without a second key.
	RefuseSecond func(t *testing.T, second map[string]string)
	// Lacking gives a key of a fresh seller that the marketplace accepts but that lacks what the readings of advertising need (a
	// category of the key); nil for an adapter whose readings need the second key instead.
	Lacking func(t *testing.T) map[string]string
	// RefuseOld makes the marketplace refuse the windows before the day it gives; nil for a marketplace that refuses none of the
	// history.
	RefuseOld func(t *testing.T, key map[string]string) time.Time
	// StatsOnly says the marketplace's advertising reading gives statistics and no spend (Яндекс Маркет: its money is in its money
	// document, Plan 13 section I): Advertise then makes a campaign that has statistics on the day and no spend is expected.
	StatsOnly bool
}

// The case of the part of Plan 12.
func advertisingCases() map[marketplace.Capability]func(t *testing.T, f Fixture) {
	return map[marketplace.Capability]func(t *testing.T, f Fixture){marketplace.AdvertisingRead: advertisingRead}
}

// maxAdvertisingWindow is the longest window of days one reading of advertising may ask of a marketplace (the longest any of them
// documents, 62 days).
const maxAdvertisingWindow = 62

func advertisingRead(t *testing.T, f Fixture) {
	r := implements[marketplace.AdvertisingReader](t, f.Adapter, marketplace.AdvertisingRead)
	a := f.Advertising
	expect(t, a.Advertise != nil, "the fixture gives no way to make a campaign run at the fake")

	of := f.Adapter.Describe().Advertising
	expect(t, of.WindowDays >= 1 && of.WindowDays <= maxAdvertisingWindow && of.History > 0 && of.History <= maxHistory &&
		of.RecentDays >= 1 && of.RecentDays <= of.WindowDays,
		"a window of advertising is 1 to 62 days, the history more than nothing and at most a year, and the recent days fit a window: %+v", of)
	checkSecondKeyRoutes(t, f.Adapter, of.Second)

	key := f.Key(t)
	conn := f.Conn(t, key)

	if of.Second.Has() {
		expect(t, a.Second != nil && a.Conn != nil && a.RefuseSecond != nil, "the fixture gives no second key of a seller")

		window, err := r.Advertising(t.Context(), conn, dayOf(f.Now, -7), dayOf(f.Now, -1))
		expect(t, err == nil && len(window.Spend) == 0 && len(window.Spans) == 0 && len(window.Stats) == 0 && len(window.StatSpans) == 0,
			"an account without the second key reads an empty window and no error: %v, %+v", err, window)

		second := a.Second(t, key)
		secondKey(t, f, second)

		conn = a.Conn(t, key, second)
	}

	if a.Lacking != nil {
		lacking := a.Lacking(t)
		window, err := r.Advertising(t.Context(), f.Conn(t, lacking), dayOf(f.Now, -7), dayOf(f.Now, -1))
		expect(t, err == nil && len(window.Spend) == 0 && len(window.Stats) == 0,
			"a key that lacks what the readings need reads an empty window: %v, %+v", err, window)
	}

	day := dayOf(f.Now, -1)
	campaign := a.Advertise(t, key, day)
	from := dayOf(f.Now, -of.RecentDays)

	window, err := r.Advertising(t.Context(), conn, from, day)
	expect(t, err == nil, "the window %s to %s is read: %v", from, day, err)

	if a.StatsOnly {
		expect(t, len(window.Spend) == 0 && len(window.Spans) == 0, "a reading of statistics only gives no spend: %+v", window)
	} else {
		checkWindow(t, window, from, day)
		checkCampaignSpend(t, window, campaign, day)
	}

	checkStats(t, window, campaign, from, day)

	again, err := r.Advertising(t.Context(), conn, from, day)
	expect(t, err == nil && reflect.DeepEqual(again, window), "the window read twice is read the same: %v\n%+v\n%+v", err, window, again)

	advertisingTooOld(t, f, r, conn, key)
}

// checkSecondKeyRoutes says the routes of the second key are routes of an adapter that has one, and none writes, and that each
// category of the key the advertising needs (AdvertisingOf.Categories) is the category of one of the adapter's routes.
func checkSecondKeyRoutes(t *testing.T, adapter marketplace.Adapter, second marketplace.SecondKey) {
	t.Helper()

	categories := map[string]bool{}
	for _, route := range adapter.Routes() {
		categories[route.Category] = true
	}

	for _, c := range adapter.Describe().Advertising.Categories {
		expect(t, c != "" && categories[c], "the advertising needs the key's category %q, which no route of the adapter has", c)
	}

	_, user := adapter.(marketplace.SecondKeyUser)
	expect(t, second.Has() == user, "an adapter has a second key exactly when it can use one: %v, %v", second.Has(), user)

	for _, route := range adapter.Routes() {
		if route.Key != marketplace.KeySecond {
			expect(t, !route.KeyBody, "the route %s %s carries a key in its body but needs no second key", route.Method, route.Template)

			continue
		}

		expect(t, second.Has() && !route.Write, "the route %s %s of the second key needs an adapter with one and never writes",
			route.Method, route.Template)
	}
}

// secondKey checks the second key's form and check: a field left empty is refused on that field, a working key passes the
// marketplace's check, and a refused one is a refusal.
func secondKey(t *testing.T, f Fixture, second map[string]string) {
	t.Helper()

	user := implements[marketplace.SecondKeyUser](t, f.Adapter, marketplace.AdvertisingRead)
	fields := f.Adapter.Describe().Advertising.Second.Fields

	empty := marketplace.Key{}
	_, err := user.ReadSecondKey(empty)

	var refusal *marketplace.Refusal
	expect(t, errors.As(err, &refusal) && refusal.Field != "", "an empty second key is refused on one of its fields: %v", err)

	kept, err := user.ReadSecondKey(second)
	expect(t, err == nil && len(kept) == len(fields), "a working second key is read: %v, %d fields", err, len(kept))

	conn := f.Advertising.Conn(t, f.Key(t), second)
	expect(t, user.CheckSecondKey(t.Context(), conn) == nil, "a working second key passes the marketplace's check")

	refused := f.Advertising.Second(t, f.Key(t))
	f.Advertising.RefuseSecond(t, refused)
	err = user.CheckSecondKey(t.Context(), f.Advertising.Conn(t, f.Key(t), refused))
	expect(t, errors.As(err, &refusal), "a second key the marketplace refuses is a refusal: %v", err)
}

// checkWindow checks the window's spans — inside the window, a billed one among them — and every amount of it: its role, a day
// its role's and reading's span gives whole, its currency, an amount and a bonus part that are not below zero, and a bonus part
// not above the amount.
func checkWindow(t *testing.T, w marketplace.AdvertisingWindow, from, to string) {
	t.Helper()

	billed := false

	for _, s := range w.Spans {
		expect(t, !s.Empty() && s.From >= from && s.To <= to && (s.Role == marketplace.SpendBilled || s.Role == marketplace.SpendAttributed),
			"a span of the window lies inside %s to %s and names a role: %+v", from, to, s)

		billed = billed || s.Role == marketplace.SpendBilled
	}

	expect(t, billed, "the window says which days of billed spend it gives whole: %+v", w.Spans)

	for _, s := range w.Spend {
		expect(t, w.Covers(s.Role, s.Part, s.Day) && s.Currency != "" && s.Kopecks >= 0 && s.Bonus >= 0 && s.Bonus <= s.Kopecks,
			"an amount of advertising lies in a span of its role and reading, has a currency and a bonus part within it: %+v", s)
	}
}

// checkStats checks the window's statistics (Plan 13, section I): every row lies in a span of its reading that the window gives whole,
// holds a day or a period inside the window, gives no number below nothing and a currency with its sum, and the campaign that ran on
// the day has a row of that day with at least one number given. Every number the marketplace does not give is nil.
func checkStats(t *testing.T, w marketplace.AdvertisingWindow, campaign, from, to string) {
	t.Helper()

	for _, s := range w.StatSpans {
		expect(t, !s.Empty() && s.From >= from && s.To <= to, "a statistics span lies inside %s to %s: %+v", from, to, s)
	}

	found := false

	for _, s := range w.Stats {
		last := s.DayTo
		if last == "" {
			last = s.Day
		}

		expect(t, s.Day >= from && last <= to && s.Day <= last && w.CoversStat(s.Part, s.Day) && w.CoversStat(s.Part, last),
			"a row of statistics lies in a span of its reading and inside the window: %+v", s)

		for _, n := range []*int64{s.Shows, s.Clicks, s.ToCart, s.Orders, s.OrderSum} {
			expect(t, n == nil || *n >= 0, "a number of statistics is not below nothing: %+v", s)
		}

		expect(t, s.OrderSum == nil || s.Currency != "", "a sum of orders has its currency: %+v", s)

		if s.Campaign == campaign && s.Day == to {
			found = found || s.Shows != nil || s.Clicks != nil || s.ToCart != nil || s.Orders != nil || s.OrderSum != nil
		}
	}

	expect(t, found, "the window has statistics of the campaign %s on %s: %+v", campaign, to, w.Stats)
}

// checkCampaignSpend checks the campaign's spend of the day: billed, named among the window's campaigns, and the part of it tied
// to a product less than all of it.
func checkCampaignSpend(t *testing.T, w marketplace.AdvertisingWindow, campaign, day string) {
	t.Helper()

	expect(t, slices.ContainsFunc(w.Campaigns, func(c marketplace.Campaign) bool { return c.Number == campaign && c.Name != "" }),
		"the window names the campaign %s with its name: %+v", campaign, w.Campaigns)

	var billed, attributed int64

	for _, s := range w.Spend {
		if s.Campaign != campaign || s.Day != day {
			continue
		}

		switch s.Role {
		case marketplace.SpendBilled:
			billed += s.Kopecks
		case marketplace.SpendAttributed:
			expect(t, s.Product != "" || s.Card != "" || s.Barcode != "" || s.Article != "", "an attributed amount names its product: %+v", s)

			attributed += s.Kopecks
		}
	}

	expect(t, billed > 0 && attributed > 0 && attributed < billed,
		"the campaign %s was billed for %s (%d) and part of it, less than all, tied to a product (%d)", campaign, day, billed, attributed)
}

// advertisingTooOld checks that a window the marketplace refuses for its age is the refusal that ends the history.
func advertisingTooOld(t *testing.T, f Fixture, r marketplace.AdvertisingReader, conn marketplace.Conn, key map[string]string) {
	t.Helper()

	if f.Advertising.RefuseOld == nil {
		return
	}

	before := f.Advertising.RefuseOld(t, key)
	_, err := r.Advertising(t.Context(), conn, dayOf(before, -31), dayOf(before, -1))

	var refusal *marketplace.Refusal
	expect(t, errors.As(err, &refusal) && refusal.Code == marketplace.AdvertisingTooOld,
		"a window before %v is refused for its age: %v", before, err)
}

// dayOf is the day so many days from a moment.
func dayOf(at time.Time, days int) string { return at.AddDate(0, 0, days).Format(dayLayout) }
