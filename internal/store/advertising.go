package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/prankyman/wyo/internal/store/db"
)

// Advertising (Plan 12, migration 0012): an account's advertising campaigns, what a marketplace charged for them per day and,
// where it says so, per product, and an account's optional second key.

// The sources of an amount of advertising spend (table advertising_spend, column source).
const (
	// SpendOfAccount: read with the account's own key.
	SpendOfAccount = "account"
	// SpendOfSecondKey: read with the account's second key (a marketplace's separate advertising cabinet).
	SpendOfSecondKey = "second"
)

// The states of a second key (table account_second_keys, column state).
const (
	SecondKeyChecked = "checked"
	SecondKeyRefused = "refused"
)

// AdvertisingCampaign is one advertising campaign of an account (table advertising_campaigns): the marketplace's number of it,
// its name and its kind, each in the marketplace's words.
type AdvertisingCampaign struct {
	AccountID int64
	Number    string
	Name      string
	Kind      string
	ReadAt    time.Time
}

// AdvertisingSpend is one amount of advertising spend (table advertising_spend): its role ("billed" or "attributed"), the
// marketplace's reading it comes from (Part), which key read it (Source), the campaign, the day, the order's and the product's
// numbers, the amount and its bonus part in kopecks, and the currency.
type AdvertisingSpend struct {
	ID        int64
	AccountID int64
	Role      string
	Part      string
	Source    string
	Campaign  string
	Day       string
	Order     string
	Product   string
	Card      string
	Size      string
	Barcode   string
	Article   string
	Amount    int64
	Bonus     int64
	Currency  string
	ReadAt    time.Time
}

// SpendSpan is a span of days (both included, YYYY-MM-DD) whose amounts of one role and one reading an advertising window gives
// whole.
type SpendSpan struct {
	Role string
	Part string
	From string
	To   string
}

// AdvertisingRows is one window of an account's advertising read whole: its campaigns, its spend and the spans of days it gives
// whole, and its statistics (Plan 13) with the spans of days whose statistics of a reading it gives whole.
type AdvertisingRows struct {
	Campaigns []AdvertisingCampaign
	Spend     []AdvertisingSpend
	Spans     []SpendSpan
	Stats     []AdvertisingStat
	StatSpans []StatSpan
}

// PutAdvertising keeps one window of an account's advertising: its campaigns replace the names kept of them, and its spend
// replaces the rows kept of every span it gives whole — the rows of that role, that reading and those days — and no other row,
// so that a window read again never counts twice and a reading that gives fewer days keeps the rest.
func (q *Queries) PutAdvertising(ctx context.Context, accountID int64, rows AdvertisingRows, readAt time.Time) error {
	for _, c := range rows.Campaigns {
		if err := q.q.UpsertAdvertisingCampaign(ctx, db.UpsertAdvertisingCampaignParams{
			AccountID: accountID, Number: c.Number, Name: c.Name, Kind: c.Kind, ReadAt: seconds(readAt),
		}); err != nil {
			return kind(err)
		}
	}

	for _, s := range rows.Spans {
		if err := q.q.DeleteAdvertisingSpendOfSpan(ctx, db.DeleteAdvertisingSpendOfSpanParams{
			AccountID: accountID, Role: s.Role, Part: s.Part, FromDay: s.From, ToDay: s.To,
		}); err != nil {
			return kind(err)
		}
	}

	for _, s := range rows.Spend {
		if err := q.q.InsertAdvertisingSpend(ctx, db.InsertAdvertisingSpendParams{
			AccountID: accountID, Role: s.Role, Part: s.Part, Source: s.Source, Campaign: s.Campaign, Day: s.Day, OrderNumber: s.Order,
			Product: s.Product, Card: s.Card, Size: s.Size, Barcode: s.Barcode, Article: s.Article, Amount: s.Amount, Bonus: s.Bonus,
			Currency: s.Currency, ReadAt: seconds(readAt),
		}); err != nil {
			return kind(err)
		}
	}

	return q.putAdvertisingStats(ctx, accountID, rows, readAt)
}

// AdvertisingCampaigns lists every account's campaigns, by account and number.
func (q *Queries) AdvertisingCampaigns(ctx context.Context) ([]AdvertisingCampaign, error) {
	rows, err := q.q.ListAdvertisingCampaigns(ctx)
	if err != nil {
		return nil, kind(err)
	}

	out := make([]AdvertisingCampaign, 0, len(rows))
	for _, r := range rows {
		out = append(out, AdvertisingCampaign{AccountID: r.AccountID, Number: r.Number, Name: r.Name, Kind: r.Kind, ReadAt: moment(r.ReadAt)})
	}

	return out, nil
}

// AdvertisingSpendOfDays lists every account's spend of the days from to to (both included), by account and day.
func (q *Queries) AdvertisingSpendOfDays(ctx context.Context, from, to string) ([]AdvertisingSpend, error) {
	rows, err := q.q.ListAdvertisingSpendOfDays(ctx, db.ListAdvertisingSpendOfDaysParams{FromDay: from, ToDay: to})
	if err != nil {
		return nil, kind(err)
	}

	out := make([]AdvertisingSpend, 0, len(rows))
	for _, r := range rows {
		out = append(out, AdvertisingSpend{
			ID: r.ID, AccountID: r.AccountID, Role: r.Role, Part: r.Part, Source: r.Source, Campaign: r.Campaign, Day: r.Day,
			Order: r.OrderNumber, Product: r.Product, Card: r.Card, Size: r.Size, Barcode: r.Barcode, Article: r.Article, Amount: r.Amount,
			Bonus: r.Bonus, Currency: r.Currency, ReadAt: moment(r.ReadAt),
		})
	}

	return out, nil
}

// SecondKeyRow is what the wyo server keeps of an account's second key outside the secret store (table account_second_keys):
// the secret's name, the field shown in full (a client's number), the last four characters of its secret field, its state, its
// last check and, when refused, the marketplace's code, status and words.
type SecondKeyRow struct {
	AccountID     int64
	SecretName    string
	Shown         string
	Last4         string
	State         string
	LastCheckAt   time.Time
	RefusalCode   string
	RefusalStatus int
	RefusalText   string
	SavedAt       time.Time
}

// PutSecondKey keeps an account's second key's row, replacing the one kept.
func (q *Queries) PutSecondKey(ctx context.Context, k SecondKeyRow) error {
	return kind(q.q.UpsertSecondKey(ctx, db.UpsertSecondKeyParams{
		AccountID: k.AccountID, SecretName: k.SecretName, Shown: k.Shown, Last4: k.Last4, State: k.State, LastCheckAt: seconds(k.LastCheckAt),
		LastRefusalCode: k.RefusalCode, LastRefusalStatus: int64(k.RefusalStatus), LastRefusalText: k.RefusalText, SavedAt: seconds(k.SavedAt),
	}))
}

// SetSecondKeyCheck keeps the outcome of a check of an account's second key.
func (q *Queries) SetSecondKeyCheck(ctx context.Context, k SecondKeyRow) error {
	return kind(q.q.SetSecondKeyCheck(ctx, db.SetSecondKeyCheckParams{
		State: k.State, LastCheckAt: seconds(k.LastCheckAt), LastRefusalCode: k.RefusalCode, LastRefusalStatus: int64(k.RefusalStatus),
		LastRefusalText: k.RefusalText, AccountID: k.AccountID,
	}))
}

// SecondKey gives an account's second key's row, and false when the account has none.
func (q *Queries) SecondKey(ctx context.Context, accountID int64) (SecondKeyRow, bool, error) {
	row, err := q.q.GetSecondKey(ctx, accountID)
	if errors.Is(err, sql.ErrNoRows) {
		return SecondKeyRow{}, false, nil
	}

	if err != nil {
		return SecondKeyRow{}, false, kind(err)
	}

	return secondKeyOf(row), true, nil
}

// SecondKeys lists the second keys' rows of every account.
func (q *Queries) SecondKeys(ctx context.Context) ([]SecondKeyRow, error) {
	rows, err := q.q.ListSecondKeys(ctx)
	if err != nil {
		return nil, kind(err)
	}

	out := make([]SecondKeyRow, 0, len(rows))
	for _, r := range rows {
		out = append(out, secondKeyOf(r))
	}

	return out, nil
}

// DeleteSecondKey forgets an account's second key's row; the spend it read stays.
func (q *Queries) DeleteSecondKey(ctx context.Context, accountID int64) error {
	return kind(q.q.DeleteSecondKey(ctx, accountID))
}

func secondKeyOf(r db.AccountSecondKey) SecondKeyRow {
	return SecondKeyRow{
		AccountID: r.AccountID, SecretName: r.SecretName, Shown: r.Shown, Last4: r.Last4, State: r.State, LastCheckAt: moment(r.LastCheckAt),
		RefusalCode: r.LastRefusalCode, RefusalStatus: int(r.LastRefusalStatus), RefusalText: r.LastRefusalText, SavedAt: moment(r.SavedAt),
	}
}
