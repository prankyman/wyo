package megamarket

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/fakes/fakekit"
)

// advertisingControlRoutes adds the control call of the advertising report.
//
//	POST /__control/campaigns   replaces the parts it names, each of them for every report asked after it: rows [{day (YYYY-MM-DD),
//	                            campaignId, campaignName, adId, adKind, productId, productName, categoryId, categoryName, query,
//	                            status, shows, clicks, toCart, salesCount, salesSum (roubles, a text such as "6000.00"), spend
//	                            («Расход», given by a report of a day before 1 August 2024), bonus, prepaid, offset (the three
//	                            payments of a day from it)}] — what one search phrase of one advertisement did on one day; seconds
//	                            (how long a report takes, at least 1, ten when never given); failed [day, ...] (a report whose days
//	                            hold one of them fails); oldest (the first day a report may start at, "" for any); omit [title, ...]
//	                            (the titles of the columns the file leaves out)
//	POST /__control/reports     (answers asked, most, refused) how many reports were asked, the most that were active together, and
//	                            how many asks the limit of five active reports refused: what a test of the budget reads
func (s *Server) advertisingControlRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/__control/campaigns", fakekit.ControlCall(s.kit, (*state).setCampaigns))
	mux.HandleFunc("/__control/reports", fakekit.ControlCall(s.kit, (*state).reportsSeen))
}

// reportsSeen answers the counts of the reports of the token.
func (st *state) reportsSeen(_ struct{}) (any, error) {
	ad := st.advertising

	return map[string]int{"asked": len(ad.reports), "most": ad.most, "refused": ad.refused}, nil
}

type campaignsRequest struct {
	Rows    *[]adRowSetup `json:"rows"`
	Seconds *int          `json:"seconds"`
	Failed  *[]string     `json:"failed"`
	Oldest  *string       `json:"oldest"`
	Omit    *[]string     `json:"omit"`
}

// adRowSetup is a row as a control call writes it; money is a decimal text of roubles.
type adRowSetup struct {
	Day          string `json:"day"`
	CampaignID   string `json:"campaignId"`
	CampaignName string `json:"campaignName"`
	AdID         string `json:"adId"`
	AdKind       string `json:"adKind"`
	ProductID    string `json:"productId"`
	ProductName  string `json:"productName"`
	CategoryID   string `json:"categoryId"`
	CategoryName string `json:"categoryName"`
	Query        string `json:"query"`
	Status       string `json:"status"`
	Shows        int64  `json:"shows"`
	Clicks       int64  `json:"clicks"`
	ToCart       int64  `json:"toCart"`
	SalesCount   int64  `json:"salesCount"`
	SalesSum     string `json:"salesSum"`
	Spend        string `json:"spend"`
	Bonus        string `json:"bonus"`
	Prepaid      string `json:"prepaid"`
	Offset       string `json:"offset"`
}

// setCampaigns checks the whole call before it changes anything, so that a call that is refused changes nothing.
func (st *state) setCampaigns(in campaignsRequest) (any, error) {
	var rows []adRow

	if in.Rows != nil {
		for i, setup := range *in.Rows {
			row, err := setup.row()
			if err != nil {
				return nil, fmt.Errorf("rows[%d]: %w", i, err)
			}

			rows = append(rows, row)
		}
	}

	if in.Seconds != nil && *in.Seconds < 1 {
		return nil, errors.New("seconds is how long a report takes and cannot be less than 1")
	}

	if in.Failed != nil {
		for _, day := range *in.Failed {
			if _, err := time.Parse(time.DateOnly, day); err != nil {
				return nil, fmt.Errorf("failed holds %q, which is no day (YYYY-MM-DD)", day)
			}
		}
	}

	if in.Oldest != nil && *in.Oldest != "" {
		if _, err := time.Parse(time.DateOnly, *in.Oldest); err != nil {
			return nil, fmt.Errorf("oldest is %q, which is no day (YYYY-MM-DD)", *in.Oldest)
		}
	}

	if in.Omit != nil {
		titles := everyTitle()

		for _, title := range *in.Omit {
			if !slices.Contains(titles, title) {
				return nil, fmt.Errorf("omit holds %q, which is no column of the file", title)
			}
		}
	}

	ad := &st.advertising

	if in.Rows != nil {
		ad.rows = rows
	}

	if in.Seconds != nil {
		ad.seconds = *in.Seconds
	}

	if in.Failed != nil {
		ad.failed = map[string]bool{}
		for _, day := range *in.Failed {
			ad.failed[day] = true
		}
	}

	if in.Oldest != nil {
		ad.oldest = *in.Oldest
	}

	if in.Omit != nil {
		ad.omit = map[string]bool{}
		for _, title := range *in.Omit {
			ad.omit[title] = true
		}
	}

	return nil, nil //nolint:nilnil // a control call that gives nothing answers {"status": "ok"}
}

// row checks a row of a control call and makes the row the report is made of.
func (s adRowSetup) row() (adRow, error) {
	if _, err := time.Parse(time.DateOnly, s.Day); err != nil {
		return adRow{}, fmt.Errorf("day is %q, which is no day (YYYY-MM-DD)", s.Day)
	}

	if s.CampaignID == "" || s.AdID == "" {
		return adRow{}, errors.New("a row names its campaign and its advertisement (campaignId, adId)")
	}

	for name, n := range map[string]int64{"shows": s.Shows, "clicks": s.Clicks, "toCart": s.ToCart, "salesCount": s.SalesCount} {
		if n < 0 {
			return adRow{}, fmt.Errorf("%s is %d, below nothing", name, n)
		}
	}

	row := adRow{
		day: s.Day, campaignID: s.CampaignID, campaignName: s.CampaignName, adID: s.AdID, adKind: s.AdKind, productID: s.ProductID,
		productName: s.ProductName, categoryID: s.CategoryID, categoryName: s.CategoryName, query: s.Query, status: s.Status,
		shows: s.Shows, clicks: s.Clicks, toCart: s.ToCart, salesCount: s.SalesCount,
	}

	for name, field := range map[string]struct {
		text string
		into *int64
	}{
		"salesSum": {s.SalesSum, &row.salesSum}, "spend": {s.Spend, &row.spend}, "bonus": {s.Bonus, &row.bonus},
		"prepaid": {s.Prepaid, &row.prepaid}, "offset": {s.Offset, &row.offset},
	} {
		if field.text == "" {
			continue
		}

		kopecks, err := adapterkit.Kopecks(field.text)
		if err != nil || kopecks < 0 {
			return adRow{}, fmt.Errorf("%s is %q, which is no amount of roubles and kopecks", name, field.text)
		}

		*field.into = kopecks
	}

	return row, nil
}
