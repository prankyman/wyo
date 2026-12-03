package httpapi

import (
	"context"
	"net/http"

	"github.com/prankyman/wyo/internal/httpapi/gen"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/profit"
	"github.com/prankyman/wyo/internal/sales"
	"github.com/prankyman/wyo/internal/store"
)

// Advertising (Plan 12): the campaigns of a period, the second key of an account, how far an account's advertising is read.
// Everything here only reads: no campaign is ever created, changed or stopped.

// ListAdvertisingCampaigns answers GET /api/v1/advertising/campaigns.
func (a *api) ListAdvertisingCampaigns(w http.ResponseWriter, r *http.Request, params gen.ListAdvertisingCampaignsParams) {
	ctx := r.Context()
	from, to := a.days(params.From, params.To)

	d, err := sales.Read(ctx, a.deps.Store.Read(), from, to, profit.Tax{}, a.advertisingRules())
	if err != nil {
		a.fail(w, r, err)

		return
	}

	names, err := a.deps.Store.Read().AdvertisingCampaigns(ctx)
	if err != nil {
		a.fail(w, r, err)

		return
	}

	var (
		account int64
		product string
	)

	if params.Account != nil {
		account = *params.Account
	}

	if params.Product != nil {
		product = *params.Product
	}

	accounts := map[int64]store.Account{}
	for _, acc := range d.Accounts {
		accounts[acc.ID] = acc
	}

	body := gen.AdvertisingCampaignList{From: dateOf(from), To: dateOf(to), Campaigns: []gen.AdvertisingCampaignRow{}}

	for _, c := range sales.Campaigns(d, names, account, product) {
		acc := accounts[c.Account]
		body.Campaigns = append(body.Campaigns, gen.AdvertisingCampaignRow{
			AccountId: c.Account, AccountName: acc.Name, Marketplace: acc.Marketplace, Number: c.Number, Name: c.Name, Kind: c.Kind,
			Currency: c.Currency, Beside: c.Beside, Billed: c.Billed, Bonus: c.Bonus, Attributed: c.Attributed,
			Stats: gen.AdvertisingStats{
				Shows: c.Stats.Shows, Clicks: c.Stats.Clicks, ToCart: c.Stats.ToCart, Orders: c.Stats.Orders, OrderSum: c.Stats.OrderSum,
				WholeCard: c.Stats.WholeCard,
			},
		})
	}

	writeJSON(w, http.StatusOK, body)
}

// SaveAccountSecondKey answers PUT /api/v1/accounts/{id}/second-key.
func (a *api) SaveAccountSecondKey(w http.ResponseWriter, r *http.Request, id int64) {
	var in gen.AccountKey
	if !decode(w, r, &in) {
		return
	}

	if in.Key == nil {
		BadRequest(w, r, nil)

		return
	}

	v, err := a.deps.Accounts.SaveSecondKey(r.Context(), id, in.Key)
	a.answerAccount(w, r, http.StatusOK, v, err)
}

// DeleteAccountSecondKey answers DELETE /api/v1/accounts/{id}/second-key.
func (a *api) DeleteAccountSecondKey(w http.ResponseWriter, r *http.Request, id int64) {
	v, err := a.deps.Accounts.DeleteSecondKey(r.Context(), id)
	a.answerAccount(w, r, http.StatusOK, v, err)
}

// secondKeyBody is an account's second key as the description shows it: its secret only by its last four characters.
func secondKeyBody(k *store.SecondKeyRow) *gen.SecondKey {
	if k == nil {
		return nil
	}

	body := &gen.SecondKey{
		Shown: k.Shown, Last4: k.Last4, State: gen.SecondKeyState(k.State), LastCheckAt: k.LastCheckAt, SavedAt: k.SavedAt,
		RefusalCode: text(k.RefusalCode), RefusalText: text(k.RefusalText),
	}

	if k.RefusalStatus != 0 {
		status := k.RefusalStatus
		body.RefusalStatus = &status
	}

	return body
}

// readsAdvertising says whether an account's advertising is read: its adapter claims advertising.read and is capable of it.
func (a *api) readsAdvertising(acc store.Account) (bool, marketplace.AdvertisingOf) {
	adapter, ok := a.deps.Marketplaces.Get(acc.Marketplace)
	if !ok {
		return false, marketplace.AdvertisingOf{}
	}

	d := adapter.Describe()

	return d.Supports(marketplace.AdvertisingRead) && adapter.Capable(marketplace.AdvertisingRead, acc.Test), d.Advertising
}

// advertisingReading says how far an account's advertising has been read, and whether it waits for its second key.
func (a *api) advertisingReading(ctx context.Context, acc store.Account) (gen.AdvertisingReading, error) {
	h, err := a.deps.Refresher.AdvertisingOf(ctx, acc.ID)
	if err != nil {
		return gen.AdvertisingReading{}, err
	}

	reads, of := a.readsAdvertising(acc)

	needs := false
	if reads && of.Second.Has() {
		_, found, err := a.deps.Store.Read().SecondKey(ctx, acc.ID)
		if err != nil {
			return gen.AdvertisingReading{}, err
		}

		needs = !found
	}

	body := gen.AdvertisingReading{
		AccountId: acc.ID, AccountName: acc.Name, Marketplace: acc.Marketplace, Reads: reads, NeedsSecondKey: needs,
		Categories: append([]string{}, of.Categories...),
		ReadAt:     moment(h.ReadAt), HistoryBegun: h.Begun, HistoryDone: h.Done,
	}

	if h.Stopped != nil {
		body.HistoryStoppedCode, body.HistoryStoppedText = text(h.Stopped.Code), text(h.Stopped.Text)
	}

	return body, nil
}

func advertisingBody(t profit.AdvertisingTotals) gen.AdvertisingTotals {
	return gen.AdvertisingTotals{Spent: t.Spent, WithoutProduct: t.WithoutProduct, Bonus: t.Bonus, Cabinet: t.Cabinet}
}
