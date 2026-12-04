package sync

import (
	"context"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/notices"
	"github.com/prankyman/wyo/internal/store"
)

// UncoveredDays is how many days after its day a sale of a marketplace whose money comes in a file may wait for its report
// before the bell names it (Plan 16, section E; the wyo server's choice): two weeks of the schedule of payments seen in
// Мегамаркет's cabinet, the three days it takes to make the report, and a few more.
const UncoveredDays = 21

// codeMoneyFileMissing is the bell's notice of the sales no loaded report covers.
const codeMoneyFileMissing = "money_file_missing"

// Notices implements notices.Source: for each marketplace whose money comes only in a file the owner loads (money.file), the
// sales older than UncoveredDays that no loaded report covers yet — how many, and the day of the oldest.
func (e *Engine) Notices(ctx context.Context) ([]notices.Notice, error) {
	before := e.opts.Clock.Now().In(e.opts.Zone.Location()).AddDate(0, 0, -UncoveredDays).Format(store.DayLayout)

	list, err := e.opts.Store.Read().UncoveredSalesBefore(ctx, before)
	if err != nil {
		return nil, err
	}

	out := []notices.Notice{}

	for _, u := range list {
		adapter, ok := e.opts.Registry.Get(u.Marketplace)
		if !ok || !adapter.Describe().Supports(marketplace.MoneyFile) {
			continue
		}

		out = append(out, notices.Notice{
			ID: codeMoneyFileMissing + ":" + u.Marketplace, Source: notices.SourceMoney, Code: codeMoneyFileMissing, Tone: notices.ToneInfo,
			Params: map[string]any{"marketplace": u.Marketplace, "sales": u.Sales, "since": u.Since, "days": UncoveredDays},
		})
	}

	return out, nil
}
