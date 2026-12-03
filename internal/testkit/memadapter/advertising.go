package memadapter

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	stdsync "sync"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
)

// advertisingHistory is how far back the advertising of the marketplace in memory reaches.
const advertisingHistory = 365 * 24 * time.Hour

// Advertiser is the marketplace in memory that gives its advertising (Plan 12): the campaigns and the spend put into it, read for
// windows of days, each window recorded. With a second key its readings need the account's second key, as a marketplace's
// separate advertising cabinet does: an account without one reads nothing.
type Advertiser struct {
	*Adapter

	mu           stdsync.Mutex
	second       bool
	campaigns    []marketplace.Campaign
	spend        []marketplace.Spend
	windows      [][2]string
	seconds      []string
	refuseBefore string
	refuseSecond bool
}

// NewAdvertiser returns the advertising marketplace in memory, with a second key or not.
func NewAdvertiser(second bool) *Advertiser { return &Advertiser{Adapter: New(10), second: second} }

// secondFields are the second key's fields: a client's number shown in full and its secret.
var secondFields = []marketplace.KeyField{{Name: "client_id"}, {Name: "client_secret", Secret: true}}

// Describe implements marketplace.Adapter: windows of 31 days, a year of history, the last 7 days read again.
func (a *Advertiser) Describe() marketplace.Description {
	d := a.Adapter.Describe()
	d.Capabilities = append(d.Capabilities, marketplace.AdvertisingRead)
	d.Advertising = marketplace.AdvertisingOf{WindowDays: 31, History: advertisingHistory, RecentDays: 7, Categories: []string{"promotion"}}

	if a.second {
		d.Advertising.Second = marketplace.SecondKey{Fields: secondFields}
	}

	return d
}

// Capable implements marketplace.Adapter: a test key reads no advertising, as at a marketplace without a test mode.
func (a *Advertiser) Capable(c marketplace.Capability, test bool) bool {
	return a.Describe().Supports(c) && (c != marketplace.AdvertisingRead || !test)
}

// Campaign keeps a campaign the marketplace names.
func (a *Advertiser) Campaign(c marketplace.Campaign) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.campaigns = append(a.campaigns, c)
}

// Spend keeps an amount of spend.
func (a *Advertiser) Spend(s marketplace.Spend) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.spend = append(a.spend, s)
}

// RefuseBefore makes every window that begins before the day refused for its age.
func (a *Advertiser) RefuseBefore(day string) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.refuseBefore = day
}

// RefuseSecond makes the marketplace refuse the second key, or accept it again.
func (a *Advertiser) RefuseSecond(refuse bool) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.refuseSecond = refuse
}

// Windows lists the windows read, in order, each as its first and last day.
func (a *Advertiser) Windows() [][2]string {
	a.mu.Lock()
	defer a.mu.Unlock()

	return slices.Clone(a.windows)
}

// Seconds lists the second key's client numbers the readings were made with, in order.
func (a *Advertiser) Seconds() []string {
	a.mu.Lock()
	defer a.mu.Unlock()

	return slices.Clone(a.seconds)
}

// Advertising implements marketplace.AdvertisingReader: the campaigns and the spend of the days from..to, billed spend given
// whole for every day of the window.
func (a *Advertiser) Advertising(_ context.Context, conn marketplace.Conn, from, to string) (marketplace.AdvertisingWindow, error) {
	if err := a.failure(); err != nil {
		return marketplace.AdvertisingWindow{}, err
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	if a.second && conn.Second == "" {
		return marketplace.AdvertisingWindow{}, nil
	}

	a.windows = append(a.windows, [2]string{from, to})
	a.seconds = append(a.seconds, conn.Second)

	if err := a.refusal(); err != nil {
		return marketplace.AdvertisingWindow{}, err
	}

	if a.refuseBefore != "" && from < a.refuseBefore {
		return marketplace.AdvertisingWindow{}, &marketplace.Refusal{
			Code: marketplace.AdvertisingTooOld, Params: map[string]any{"text": "Статистика доступна за последние 90 дней"},
		}
	}

	w := marketplace.AdvertisingWindow{
		Campaigns: slices.Clone(a.campaigns),
		Spans:     []marketplace.SpendSpan{{DaySpan: marketplace.DaySpan{From: from, To: to}, Role: marketplace.SpendBilled}},
	}

	for _, s := range a.spend {
		if s.Day >= from && s.Day <= to {
			w.Spend = append(w.Spend, s)
		}
	}

	return w, nil
}

// refusal is the refusal of a second key the marketplace refuses.
func (a *Advertiser) refusal() error {
	if !a.refuseSecond {
		return nil
	}

	return &marketplace.Refusal{Code: "second_key_refused", Status: http.StatusUnauthorized, Params: map[string]any{"text": "invalid_client"}}
}

// ReadSecondKey implements marketplace.SecondKeyUser: both fields are needed.
func (a *Advertiser) ReadSecondKey(key marketplace.Key) (marketplace.Key, error) {
	for _, f := range secondFields {
		if key[f.Name] == "" {
			return nil, &marketplace.Refusal{Code: "second_key_empty", Field: "second." + f.Name}
		}
	}

	return marketplace.Key{"client_id": key["client_id"], "client_secret": key["client_secret"]}, nil
}

// CheckSecondKey implements marketplace.SecondKeyUser.
func (a *Advertiser) CheckSecondKey(context.Context, marketplace.Conn) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	return a.refusal()
}

// AuthorizeSecond implements marketplace.SecondKeyUser.
func (a *Advertiser) AuthorizeSecond(h http.Header, key marketplace.Key) {
	h.Set("Authorization", "Bearer token-of-"+key["client_id"])
}

// SecondKeyBody implements marketplace.SecondKeyUser.
func (a *Advertiser) SecondKeyBody(key marketplace.Key) ([]byte, error) {
	return json.Marshal(map[string]string{"client_id": key["client_id"], "client_secret": key["client_secret"]})
}
