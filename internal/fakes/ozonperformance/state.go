package ozonperformance

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/prankyman/wyo/internal/clock"
)

// The numbers the fake chooses where Ozon's documents give none (OPA 2 and 6): the end of a token is the example's 1800 seconds
// («expires_in» = 1800, OPA 2); a report is looked at three times before it is done (not started, in progress, done); a page of the
// list of campaigns holds at most a hundred (the largest page is «Not documented», OPA gap 14).
const (
	defaultTokenSeconds = 1800
	defaultLooks        = 3
	defaultCampaignPage = 100
)

// The limits of an export (OPA 3, the table of p.4): 62 days and 10 campaigns in one export.
const (
	maxExportDays      = 62
	maxExportCampaigns = 10
)

// The states of a report (OPA 5).
const (
	stateNotStarted = "NOT_STARTED"
	stateInProgress = "IN_PROGRESS"
	stateError      = "ERROR"
	stateOK         = "OK"
)

// campaign is a campaign of the cabinet: its number, name, state, kind and how it is paid (OPA 6).
type campaign struct {
	id          string
	title       string
	state       string
	objectType  string
	paymentType string
}

// expenseRow is the spend of a campaign on a day, in kopecks: all of it, the part paid from the subscriber account and the part paid
// with the bonuses (OPA 4.1).
type expenseRow struct {
	campaign   string
	day        string
	kopecks    int64
	subscriber int64
	bonus      int64
}

// clickRow is the spend and the statistics of a pay-per-click campaign on a product on a day, in kopecks (OPA 4.3).
type clickRow struct {
	campaign string
	day      string
	sku      string
	kopecks  int64

	// The statistics of the row (OPA 4.3): shows, clicks, additions to the cart, orders and the sum of the orders in kopecks. A row
	// whose control call named none has the fake's own (defaultViews and the others).
	views, clicks, toCart, orders, sales int64
}

// orderRow is the spend of a pay-per-order campaign on an order, in kopecks (OPA 4.6): the report it is in (selected products,
// all products, or both), the day, the order, the SKU of the product the owner advertised and the article of that product.
type orderRow struct {
	report  string
	day     string
	order   string
	sku     string
	article string
	kopecks int64
}

// report is a report of the asynchronous kind (OPA 5): its file is made at once, and what the cabinet says of it is its state, which
// moves a step at every look until the last one.
type report struct {
	uuid    string
	csv     string
	failure string
	looked  int
	looks   int
}

// finished says the report has been looked at as often as it takes: its state is OK or ERROR.
func (r *report) finished() bool { return r.looked >= r.looks }

// state is everything the fake keeps for one client ID.
type state struct {
	clock clock.Clock

	secret  string
	refused bool

	tokenSeconds int
	looks        int
	campaignPage int
	// failure is what the next reports end in ERROR with; empty means they end in OK.
	failure string

	campaigns []*campaign
	expenses  []expenseRow
	clicks    []clickRow
	orders    []orderRow

	// tokens are the tokens given to the client, with the moment each ends.
	tokens map[string]time.Time

	reports     map[string]*report
	reportsMade int
	campaignsID int

	// exports counts the exports that were started, and overlaps the ones that were started while another was still going.
	exports  int
	overlaps int
}

func newState(clk clock.Clock) *state {
	return &state{
		clock: clk, tokenSeconds: defaultTokenSeconds, looks: defaultLooks, campaignPage: defaultCampaignPage,
		tokens: map[string]time.Time{}, reports: map[string]*report{},
	}
}

func (st *state) now() time.Time { return st.clock.Now() }

// today and yesterday are the cabinet's days, in Moscow time (OPA 4).
func (st *state) today() string { return st.now().In(msk).Format(time.DateOnly) }

func (st *state) yesterday() string { return st.now().In(msk).AddDate(0, 0, -1).Format(time.DateOnly) }

// valid says the token was given to the client and has not reached its end.
func (st *state) valid(token string) bool {
	until, ok := st.tokens[token]

	return ok && st.now().Before(until)
}

// campaignOf finds a campaign by its number.
func (st *state) campaignOf(id string) *campaign {
	i := slices.IndexFunc(st.campaigns, func(c *campaign) bool { return c.id == id })
	if i < 0 {
		return nil
	}

	return st.campaigns[i]
}

// nextCampaignID gives the number of a campaign made without one: the fake's own numbers, kept apart from any a test names.
func (st *state) nextCampaignID() string {
	for {
		st.campaignsID++

		id := strconv.Itoa(13880000 + st.campaignsID)
		if st.campaignOf(id) == nil {
			return id
		}
	}
}

// busy says an export is going: a report that has not been looked at as often as it takes. Ozon allows one export at a time for a
// client (OPA 3).
func (st *state) busy() bool {
	for _, r := range st.reports {
		if !r.finished() {
			return true
		}
	}

	return false
}

// startExport counts an export and says whether it may go: one that starts while another is going is an overlap, and is refused.
func (st *state) startExport() bool {
	st.exports++

	if st.busy() {
		st.overlaps++

		return false
	}

	return true
}

// daysOf lists the days from..to, both included; an error says the span is not one the cabinet gives (OPA 3: 62 days).
func daysOf(from, to string) ([]string, error) {
	first, err := time.ParseInLocation(time.DateOnly, from, msk)
	if err != nil {
		return nil, fmt.Errorf("the day %q is not YYYY-MM-DD", from)
	}

	last, err := time.ParseInLocation(time.DateOnly, to, msk)
	if err != nil {
		return nil, fmt.Errorf("the day %q is not YYYY-MM-DD", to)
	}

	var days []string

	for d := first; !d.After(last); d = d.AddDate(0, 0, 1) {
		days = append(days, d.Format(time.DateOnly))
	}

	switch {
	case len(days) == 0:
		return nil, fmt.Errorf("the span %s to %s ends before it begins", from, to)
	case len(days) > maxExportDays:
		return nil, fmt.Errorf("the span %s to %s holds %d days, and an export holds at most %d", from, to, len(days), maxExportDays)
	}

	return days, nil
}
