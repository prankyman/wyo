package marketplace

import (
	"context"
	"net/http"
	"time"
)

// The part advertising.read (Plan 12, the advertising plan in .agents/plans/):
// what a marketplace charged the seller for advertising — per campaign and day, the billed spend, and the part of it the
// marketplace ties to a product, the attributed spend — read for windows of days. Nothing is ever written: no campaign is created,
// changed or stopped, and no bid is set.

// AdvertisingTooOld is the code of the refusal of a window of advertising further back than the marketplace gives: it ends the
// account's history of advertising there, and the account's card says so in the marketplace's words.
const AdvertisingTooOld = "advertising.too_old"

// The roles of an amount of advertising spend.
const (
	// SpendBilled is what the marketplace charged for a campaign on a day: the money.
	SpendBilled = "billed"
	// SpendAttributed is the part of it the marketplace ties to one product (or one order): it says whose profit carries the money
	// and never adds money.
	SpendAttributed = "attributed"
)

// The keys of an account a route needs (Route.Key).
const (
	// KeyAccount is the account's own key, the one its key form holds: every route that names no key needs it.
	KeyAccount = ""
	// KeySecond is the account's optional second key (Description.AdvertisingKey): the caller puts what it gives into the
	// request (SecondKeyUser), never the account's own key.
	KeySecond = "second"
)

// Campaign is one advertising campaign of an account: the marketplace's number of it, its name and its kind, each in the
// marketplace's own words, empty when not given.
type Campaign struct {
	Number string
	Name   string
	Kind   string
}

// Spend is one amount of advertising spend: its role (SpendBilled or SpendAttributed), the reading of the marketplace it comes
// from (Part, the adapter's own word, empty when the adapter has one reading of the role), the campaign's number (empty when the
// marketplace names none), its day (YYYY-MM-DD, the marketplace's own day), the order's and the product's numbers as the
// marketplace gives them (each empty when not given), the amount in kopecks, the part of it paid by the marketplace's bonuses
// where the marketplace says so, and the currency.
type Spend struct {
	Role     string
	Part     string
	Campaign string
	Day      string
	Order    string
	Product  string
	Card     string
	Size     string
	Barcode  string
	Article  string
	Kopecks  int64
	Bonus    int64
	Currency string
}

// DaySpan is a span of days, From and To both included (YYYY-MM-DD); an empty span holds no day.
type DaySpan struct {
	From string
	To   string
}

// Empty says the span holds no day.
func (s DaySpan) Empty() bool { return s.From == "" || s.To == "" || s.From > s.To }

// SpendSpan is a span of days whose amounts of one role and one reading (Part) a window gives whole.
type SpendSpan struct {
	DaySpan

	Role string
	Part string
}

// Stat is one row of advertising statistics (Plan 13, section I): what the marketplace says an advertising campaign — or, where it
// gives the numbers per product, a product — did on a day: its shows, clicks, additions to the cart, orders and the sum of those
// orders (in kopecks), each exactly as the marketplace gives it and nil where the marketplace does not give it: a number is never
// worked out, never taken from another reading and never guessed. Part is the reading of the marketplace it comes from (the adapter's
// own word, which a StatSpan names too), Campaign the campaign's number (empty when the row is not of one campaign), Day the
// marketplace's own day (YYYY-MM-DD) and DayTo the last day of the period where the marketplace gives only a period for the row
// (empty for a row of one day), Product, Card, Size, Barcode and Article the product's numbers as the marketplace gives them (each
// empty when not given), and Currency the currency of the sum. The money of a row is never counted as money: Spend is the one
// source of what advertising cost.
type Stat struct {
	Part     string
	Campaign string
	Day      string
	DayTo    string
	Product  string
	Card     string
	Size     string
	Barcode  string
	Article  string
	Shows    *int64
	Clicks   *int64
	ToCart   *int64
	Orders   *int64
	OrderSum *int64
	Currency string
}

// Empty says the row gives no number above nothing: every number it has is nil or zero. A row that tells nothing is not kept.
func (s Stat) Empty() bool {
	for _, n := range []*int64{s.Shows, s.Clicks, s.ToCart, s.Orders, s.OrderSum} {
		if n != nil && *n > 0 {
			return false
		}
	}

	return true
}

// StatSpan is a span of days whose statistics of one reading (Part) a window gives whole, as SpendSpan is for spend.
type StatSpan struct {
	DaySpan

	Part string
}

// Gap is a number a report should hold by the description of its marketplace but whose column the report lacks: the number stays
// empty (nil) and the gap is written in the journal, once for each sheet and column of a reading, so that a report whose structure
// changed without notice is seen and not guessed at. Path is the template of the route that made the report.
type Gap struct {
	Path   string
	Sheet  string
	Column string
}

// AdvertisingWindow is what one reading of an account's advertising gives: the campaigns it names, the spend, and the spans of
// days whose rows of a role and a reading it gives whole — the rows kept of those days, that role and that reading are replaced
// by the window's, and every other row is kept. A marketplace that gives one reading for fewer days than the window (a product's
// spend only for yesterday) says so in that reading's span. Its statistics (Stats) are given the same way: the statistics kept of a
// reading and the days of one of its StatSpans are replaced by the window's. Gaps are the columns of the reports it was made of
// that the reports lacked.
type AdvertisingWindow struct {
	Campaigns []Campaign
	Spend     []Spend
	Spans     []SpendSpan
	Stats     []Stat
	StatSpans []StatSpan
	Gaps      []Gap
}

// CoversStat says whether the window gives whole the statistics of a reading on a day.
func (w AdvertisingWindow) CoversStat(part, day string) bool {
	for _, s := range w.StatSpans {
		if s.Part == part && !s.Empty() && day >= s.From && day <= s.To {
			return true
		}
	}

	return false
}

// Covers says whether the window gives whole the rows of a role and a reading on a day.
func (w AdvertisingWindow) Covers(role, part, day string) bool {
	for _, s := range w.Spans {
		if s.Role == role && s.Part == part && !s.Empty() && day >= s.From && day <= s.To {
			return true
		}
	}

	return false
}

// AdvertisingReader is the part advertising.read: the window of days from..to (YYYY-MM-DD, both included). A key that lacks what
// the reading needs — a category, a level, the second key — reads an empty window, and the account's card says what is not shown.
// A window the marketplace refuses for its age answers a *Refusal with the code AdvertisingTooOld.
type AdvertisingReader interface {
	Advertising(ctx context.Context, conn Conn, from, to string) (AdvertisingWindow, error)
}

// SecondKey is an adapter's optional second key of an account (a marketplace's separate advertising cabinet with a key of its
// own): the fields of its form, whose texts are marketplace.<code>.second_key.<name>.label and .help, and whose steps, purpose
// and link are marketplace.<code>.second_key.*. A field that is not secret is shown in full (a client's number); only the last
// four characters of the first secret field are ever shown otherwise.
type SecondKey struct {
	Fields []KeyField
}

// Has says the adapter has a second key.
func (k SecondKey) Has() bool { return len(k.Fields) > 0 }

// SecondKeyUser is an adapter with a second key. ReadSecondKey reads its form's fields without calling anybody: the fields as
// they are kept, or a *Refusal naming the field. CheckSecondKey asks the marketplace whether the key works; a refused key is a
// *Refusal. AuthorizeSecond puts what the key gives (a token got with it, kept in the adapter's memory only) into a request's
// headers, and SecondKeyBody is the body of a route that carries the key itself (Route.KeyBody) — the request for a token.
type SecondKeyUser interface {
	ReadSecondKey(key Key) (Key, error)
	CheckSecondKey(ctx context.Context, conn Conn) error
	AuthorizeSecond(h http.Header, key Key)
	SecondKeyBody(key Key) ([]byte, error)
}

// AdvertisingOf is the description's part of advertising: how many days one window reads (the longest span the marketplace
// gives in one request), how far back the history is read, how many recent days are read again every day, and whether the
// marketplace's money document already holds the billed spend (InMoneyDocument): its billed spend is then shown beside the
// document's money and never counted again. Kinds are the marketplace's own words (MoneyCharge.Kind, Amount.Kind) of the charges
// of its money documents that are advertising: the profit counts them under the group advertising, whatever group they were read
// under. Second is the second key, when the readings need one. DailyAfter is the moment of Moscow's day before which the daily
// reading of the recent days waits, for a marketplace whose figures of a day are read only later (0: any moment). Categories are
// the categories of the account's key (KeyFacts.MissingCategories) without which no advertising is read: the interface says the
// advertising is not read when the key lacks one of them.
type AdvertisingOf struct {
	WindowDays      int
	History         time.Duration
	RecentDays      int
	InMoneyDocument bool
	Kinds           []string
	Second          SecondKey
	DailyAfter      time.Duration
	Categories      []string
}
