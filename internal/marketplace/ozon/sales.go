package ozon

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/ozon/ozonapi"
)

// The sales, returns and refusals before receipt of an account (Plan 10, section C of
// .agents/plans/wyo-sales-returns-order-prices-cost-price-and-the-profit-page-with-preliminary-numbers.md; OSM of
// .agents/research/ozon-sales-and-money-check-2026-12-02.md). Three parts, each read from its own method and each decided by the
// key's own list of methods (a category of its own):
//   - the FBS postings that became «delivered», from /v4/posting/fbs/list (category sales_fbs);
//   - the FBO postings that are «delivered», from /v3/posting/fbo/list (category posting_fbo, the one of the reading of the orders);
//   - the returns and the refusals before receipt, from /v1/returns/list (category returns).
//
// Ozon's lists give no date of the delivery to the buyer (only `fact_delivery_date`, «Дата фактической передачи отправления в
// доставку»), so a record the quick reading finds has no moment and the wyo server dates it by the moment it first read it. A
// posting first read by the history is dated by the moment Ozon processed it (`in_process_at`), a return by the day the buyer gave
// it back (`logistic.return_date`).
const (
	// salesHistory is how far back the history of sales is read: Ozon's only stated limit is a period of at most a year
	// (PERIOD_IS_TOO_LONG, OSM C), and the maintainer asked for 12 months (2026-12-02).
	salesHistory = 365 * 24 * time.Hour
	// ownOrdersWindow is how far back the FBO postings are read again once a day (register item 31): 90 days.
	ownOrdersWindow = 90 * 24 * time.Hour
	// createdWindow is the period of «since» and «to» of the quick reading of the FBS postings, which Ozon asks for besides the
	// period of the last change: a little less than the year its period may be at most («он должен быть не больше одного года»).
	// A posting delivered now was processed within weeks, so nothing is missed.
	createdWindow = 360 * 24 * time.Hour
	// returnsPage is «Максимальное значение — 500» of the field `limit` of /v1/returns/list.
	returnsPage = 500

	statusDelivered = "delivered"
)

// part is one part of a reading of sales: the category of the key it needs, how it reads, and what is done when it was read.
type part struct {
	category string
	read     func() ([]marketplace.Sale, error)
	done     func()
}

// readParts reads each part the key allows, in order. A key without the category of a part reads nothing of it, as does one whose
// list of methods Ozon refuses the method of after all (the journal holds the refused call); any other failure ends the reading.
func readParts(conn marketplace.Conn, parts []part) ([]marketplace.Sale, error) {
	var all []marketplace.Sale

	for _, p := range parts {
		if conn.Lacks(p.category) {
			continue
		}

		sales, err := p.read()

		switch {
		case err == nil:
			all = append(all, sales...)

			if p.done != nil {
				p.done()
			}
		case !levelMissing(err):
			return nil, err
		}
	}

	return all, nil
}

// salesMark is the mark of the quick reading of the sales: the moment the FBS postings are read from and the moment the returns are
// read from, «<moment>|<moment>» in RFC 3339. A part the key could not read keeps the moment it had, so that a key that gets the
// part back reads from there.
func salesMark(postings, returns time.Time) string {
	return postings.UTC().Format(time.RFC3339) + markCut + returns.UTC().Format(time.RFC3339)
}

// parseSalesMark reads a mark; an empty mark is the moment to start at, for both parts.
func parseSalesMark(mark string, since time.Time) (postings, returns time.Time, err error) {
	if mark == "" {
		return since.UTC(), since.UTC(), nil
	}

	first, second, found := strings.Cut(mark, markCut)
	if !found {
		return time.Time{}, time.Time{}, fmt.Errorf("ozon: %q is not a mark this adapter gave for the sales", mark)
	}

	if postings, err = time.Parse(time.RFC3339, first); err == nil {
		returns, err = time.Parse(time.RFC3339, second)
	}

	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("ozon: %q is not a mark this adapter gave for the sales: %w", mark, err)
	}

	return postings, returns, nil
}

// Sales implements marketplace.SalesReader. One call reads every page of each part, from the mark: the FBS postings that changed
// status since it (the filter «last_changed_status_date») and are delivered, the delivered FBO postings of the last 30 days (Ozon
// does not say what «since» compares, so the whole window is read again, as the reading of the orders does), and the returns whose
// status changed since it. A record read twice is the same record: its number is its own. The mark afterwards is the moment of this
// reading, so a record Ozon changes later is read by the next one.
//
// Amounts that Ozon gives for a posting are read as the amounts of one unit (OSM gap 9) and counted for the units of the record.
// A change of the amounts of a posting that is already delivered (Ozon fills in `payout` later) does not move «last_changed_status_date»
// as far as the documents say, so this reading does not see it; the plan's money readings (Plan 11) give the final amounts.
func (a *Adapter) Sales(ctx context.Context, conn marketplace.Conn, mark string, since time.Time) (marketplace.SalesPage, error) {
	postingsFrom, returnsFrom, err := parseSalesMark(mark, since)
	if err != nil {
		return marketplace.SalesPage{}, err
	}

	now := a.opts.Clock.Now().UTC()

	sales, err := readParts(conn, []part{
		{
			category: categorySalesFBS,
			read: func() ([]marketplace.Sale, error) {
				return a.fbsSales(ctx, conn, now.Add(-createdWindow), now, &ozonapi.PostingV4PostingFbsListRequestFilterLastChangedStatusDate{From: &postingsFrom}, false)
			},
			done: func() { postingsFrom = now },
		},
		{
			category: categoryPostingFBO,
			read:     func() ([]marketplace.Sale, error) { return a.fboSales(ctx, conn, now.Add(-fboWindow), now, false) },
		},
		{
			category: categoryReturns,
			read: func() ([]marketplace.Sale, error) {
				return a.returnSales(ctx, conn, ozonapi.GetReturnsListRequestFilter{
					VisualStatusChangeMoment: &ozonapi.V1TimeRangeVisualStatus{TimeFrom: &returnsFrom, TimeTo: &now},
				})
			},
			done: func() { returnsFrom = now },
		},
	})
	if err != nil {
		return marketplace.SalesPage{}, err
	}

	return marketplace.SalesPage{Sales: sales, Mark: salesMark(postingsFrom, returnsFrom), Done: true}, nil
}

// SalesWindow implements marketplace.SalesWindowReader: the records of the window [from, to) for the history, one request after
// another, every page: the FBS postings processed inside it, the FBO postings created inside it (each delivered one is a sale,
// dated by the moment Ozon processed it) and the returns given back inside it (`logistic_return_date`). The page's mark is the end of
// the window. A window Ozon refuses is refused in Ozon's own words, as PERIOD_IS_TOO_LONG for a window of more than a year, and
// nothing of it is given.
func (a *Adapter) SalesWindow(ctx context.Context, conn marketplace.Conn, from, to time.Time) (marketplace.SalesPage, error) {
	from, to = from.UTC(), to.UTC()

	sales, err := readParts(conn, []part{
		{category: categorySalesFBS, read: func() ([]marketplace.Sale, error) { return a.fbsSales(ctx, conn, from, to, nil, true) }},
		{category: categoryPostingFBO, read: func() ([]marketplace.Sale, error) { return a.fboSales(ctx, conn, from, to, true) }},
		{category: categoryReturns, read: func() ([]marketplace.Sale, error) {
			return a.returnSales(ctx, conn, ozonapi.GetReturnsListRequestFilter{
				LogisticReturnDate: &ozonapi.V1TimeRangeReturnDate{TimeFrom: &from, TimeTo: &to},
			})
		}},
	})
	if err != nil {
		return marketplace.SalesPage{}, err
	}

	return marketplace.SalesPage{Sales: sales, Mark: to.Format(time.RFC3339), Done: true}, nil
}

// DailySales implements marketplace.DailySalesReader: once a day, the FBO postings of the last 90 days with their financial data,
// every page, whatever their status (register item 31: a posting delivered or cancelled after its 30th day is not in the reading of
// the orders). Its sales are the delivered ones; its orders are every posting, made by the same function as the orders of the feed.
func (a *Adapter) DailySales(ctx context.Context, conn marketplace.Conn) (marketplace.SalesPage, error) {
	page := marketplace.SalesPage{Done: true}
	if conn.Lacks(categoryPostingFBO) {
		return page, nil
	}

	now := a.opts.Clock.Now().UTC()

	postings, err := a.fboPostings(ctx, conn, now.Add(-ownOrdersWindow), now, nil)
	if err != nil {
		if levelMissing(err) {
			return page, nil
		}

		return marketplace.SalesPage{}, err
	}

	if page.Orders, err = a.fboRows(ctx, conn, postings); err != nil {
		return marketplace.SalesPage{}, err
	}

	for _, p := range postings {
		if adapterkit.Value(p.Status) == statusDelivered {
			page.Sales = append(page.Sales, soldOf(soldFromFBO(p, false))...)
		}
	}

	return page, nil
}

// soldPosting is a delivered posting of either scheme, as the sales are made from it: its number, its status in Ozon's words, the
// moment it was processed when the sales are to be dated by it, and its products with their money.
type soldPosting struct {
	number string
	status string
	at     time.Time
	lines  []soldLine
}

type soldLine struct {
	sku      int64
	article  string
	name     string
	quantity int64
	money    financeProduct
}

// soldOf makes the sales of a posting: one record for each product, numbered «<posting>/<sku>» as the plan says. The posting's
// number is the number of the order it belongs to (Order.Number of the readings of the orders, FBS and FBO alike). The amounts are
// for the product's units.
func soldOf(p soldPosting) []marketplace.Sale {
	sales := make([]marketplace.Sale, 0, len(p.lines))

	for _, l := range p.lines {
		if l.sku == 0 {
			continue
		}

		sales = append(sales, marketplace.Sale{
			Number: p.number + "/" + number(l.sku), Kind: marketplace.SaleSold, Order: p.number, Card: number(l.sku), Article: l.article, Name: l.name,
			Units: int(l.quantity), At: p.at, Revenue: times(l.money.Price, l.quantity), Payout: times(l.money.Payout, l.quantity),
			Charges: chargesOf(times(l.money.Commission, l.quantity)), Currency: l.money.currency(), Status: p.status,
			BuyerPrice: times(l.money.buyerPrice(), l.quantity),
		})
	}

	return sales
}

// soldFromRaw makes the sold posting of a posting of the list of FBS postings; dated says the sales are dated by the moment it was
// processed.
func soldFromRaw(p rawPosting, dated bool) soldPosting {
	sold := soldPosting{number: p.PostingNumber, status: p.Status}
	if dated && p.InProcessAt != nil {
		sold.at = p.InProcessAt.UTC()
	}

	money := p.moneyOf()

	for _, l := range p.Products {
		sold.lines = append(sold.lines, soldLine{sku: l.SKU, article: l.OfferID, name: l.Name, quantity: l.Quantity, money: money[l.SKU]})
	}

	return sold
}

// soldFromFBO makes the sold posting of an FBO posting: the financial data of the FBO list has no quantity, so the units are the
// posting's own; dated says the sales are dated by the moment it was processed, or created when no moment of processing is given.
func soldFromFBO(p fboPosting, dated bool) soldPosting {
	sold := soldPosting{number: adapterkit.Value(p.PostingNumber), status: adapterkit.Value(p.Status)}
	if dated {
		sold.at = firstMoment(utc(p.InProcessAt), utc(p.CreatedAt))
	}

	for _, l := range adapterkit.Value(p.Products) {
		sku := adapterkit.Value(l.Sku)
		sold.lines = append(sold.lines, soldLine{
			sku: sku, article: adapterkit.Value(l.OfferId), name: adapterkit.Value(l.Name), quantity: adapterkit.Value(l.Quantity), money: p.money[sku],
		})
	}

	return sold
}

// firstMoment is the first moment that is not zero.
func firstMoment(moments ...time.Time) time.Time {
	for _, m := range moments {
		if !m.IsZero() {
			return m
		}
	}

	return time.Time{}
}

// fbsSales reads the delivered FBS postings processed inside [since, to] (and, when changed is given, whose status changed inside
// it) and makes their sales.
func (a *Adapter) fbsSales(ctx context.Context, conn marketplace.Conn, since, to time.Time, changed *ozonapi.PostingV4PostingFbsListRequestFilterLastChangedStatusDate, dated bool) ([]marketplace.Sale, error) {
	postings, err := a.fbsPostings(ctx, conn, since, to, changed)
	if err != nil {
		return nil, err
	}

	var sales []marketplace.Sale
	for _, p := range postings {
		sales = append(sales, soldOf(soldFromRaw(p, dated))...)
	}

	return sales, nil
}

// fbsPostings reads every page of /v4/posting/fbs/list for the delivered postings, with their financial data: «Возвращает список
// отправлений за указанный период времени — он должен быть не больше одного года», `limit` of 1 to 100, `cursor`, `has_next`. What
// «since» and «to» compare is not documented (OSM gap 8). The answer's `postings` is untyped in Ozon's file, so the postings are read
// from the body with rawPosting, which also keeps the amounts as text.
func (a *Adapter) fbsPostings(ctx context.Context, conn marketplace.Conn, since, to time.Time, changed *ozonapi.PostingV4PostingFbsListRequestFilterLastChangedStatusDate) ([]rawPosting, error) {
	client, err := a.client(conn)
	if err != nil {
		return nil, err
	}

	var (
		list     []rawPosting
		cursor   *string
		statuses = []string{statusDelivered}
		money    = true
	)

	for {
		res, err := client.PostingFbsListWithResponse(ctx, &ozonapi.PostingFbsListParams{}, ozonapi.PostingV4PostingFbsListRequest{
			Cursor: cursor, Limit: postingsPage,
			Filter: ozonapi.PostingV4PostingFbsListRequestFilter{Since: since, To: to, Statuses: &statuses, LastChangedStatusDate: changed},
			With:   &ozonapi.PostingV4PostingFbsListRequestWith{FinancialData: &money},
		})
		if err != nil {
			return nil, err
		}

		if res.StatusCode() != http.StatusOK || res.JSON200 == nil {
			return nil, wordRefusal(res.StatusCode(), res.Body, categorySalesFBS)
		}

		var page rawPostings
		if err := json.Unmarshal(res.Body, &page); err != nil {
			return nil, fmt.Errorf("ozon: the list of FBS postings cannot be read: %w", err)
		}

		list = append(list, page.Postings...)

		if !page.HasNext || page.Cursor == "" {
			return list, nil
		}

		cursor = &page.Cursor
	}
}

// fboSales reads the delivered FBO postings created inside [since, to] and makes their sales.
func (a *Adapter) fboSales(ctx context.Context, conn marketplace.Conn, since, to time.Time, dated bool) ([]marketplace.Sale, error) {
	postings, err := a.fboPostings(ctx, conn, since, to, []string{statusDelivered})
	if err != nil {
		return nil, err
	}

	var sales []marketplace.Sale
	for _, p := range postings {
		sales = append(sales, soldOf(soldFromFBO(p, dated))...)
	}

	return sales, nil
}

// returnsMoney reads the amounts of every return of a page by the return's number, from the answer's own text: Ozon's file types
// each as a floating-point number.
func returnsMoney(body []byte) (map[int64]financeProduct, error) {
	var page struct {
		Returns []struct {
			ID      int64 `json:"id"`
			Product *struct {
				Price *struct {
					Price    *amount `json:"price"`
					Currency string  `json:"currency_code"`
				} `json:"price"`
				PriceNoCommission *struct {
					Price *amount `json:"price"`
				} `json:"price_without_commission"`
				Commission *struct {
					Price *amount `json:"price"`
				} `json:"commission"`
			} `json:"product"`
		} `json:"returns"`
	}

	if err := json.Unmarshal(body, &page); err != nil {
		return nil, fmt.Errorf("ozon: the amounts of the returns cannot be read: %w", err)
	}

	out := make(map[int64]financeProduct, len(page.Returns))

	for _, r := range page.Returns {
		if r.Product == nil {
			continue
		}

		var money financeProduct

		if r.Product.Price != nil {
			money.Price, money.Currency = r.Product.Price.Price.kopecks(), r.Product.Price.Currency
		}

		if r.Product.PriceNoCommission != nil {
			money.Payout = r.Product.PriceNoCommission.Price.kopecks()
		}

		if r.Product.Commission != nil {
			money.Commission = r.Product.Commission.Price.kopecks()
		}

		out[r.ID] = money
	}

	return out, nil
}

// returnSales reads every page of /v1/returns/list for the filter given (exactly one of the three date filters: «иначе вернётся
// ошибка»), `limit` 500, `last_id`, `has_next`, and makes a record of each return.
func (a *Adapter) returnSales(ctx context.Context, conn marketplace.Conn, filter ozonapi.GetReturnsListRequestFilter) ([]marketplace.Sale, error) {
	client, err := a.client(conn)
	if err != nil {
		return nil, err
	}

	var (
		sales  []marketplace.Sale
		lastID *int64
	)

	for {
		res, err := client.ReturnsListWithResponse(ctx, ozonapi.V1GetReturnsListRequest{Filter: &filter, LastId: lastID, Limit: returnsPage})
		if err != nil {
			return nil, err
		}

		if res.StatusCode() != http.StatusOK || res.JSON200 == nil {
			return nil, wordRefusal(res.StatusCode(), res.Body, categoryReturns)
		}

		money, err := returnsMoney(res.Body)
		if err != nil {
			return nil, err
		}

		items := adapterkit.Value(res.JSON200.Returns)

		for _, item := range items {
			if item.Id != nil {
				sales = append(sales, returnSale(item, money[*item.Id]))
			}
		}

		// The next page goes on after the last return of this one; a page that does not move on ends the reading, so that an answer
		// that says «has_next» for ever cannot hold it.
		if len(items) == 0 || !adapterkit.Value(res.JSON200.HasNext) || items[len(items)-1].Id == nil || (lastID != nil && *items[len(items)-1].Id <= *lastID) {
			return sales, nil
		}

		lastID = items[len(items)-1].Id
	}
}

// returnKind is what a return of a type is. Only «ClientReturn — клиентский возврат (после вручения)» takes units back; the others
// are an order the buyer refused before receiving it («Cancellation — отмена (до вручения); FullReturn — полный отказ при вручении;
// PartialReturn — частичный отказ при вручении») or a technical return («Unknown»), which never was a sale and takes nothing back.
func returnKind(kind string) marketplace.SaleKind {
	if kind == "ClientReturn" {
		return marketplace.SaleReturned
	}

	return marketplace.SaleRefused
}

// returnSale makes the record of a return. The record of a return that takes units back has Revenue («product.price»), Payout
// («price_without_commission») and the charge «Комиссия» («commission»), each for the return's units (as one unit's, OSM gap 9) and
// as positive numbers, the numbers of what it takes back. A refusal before receipt carries none.
func returnSale(item ozonapi.GetReturnsListResponseReturnsItem, money financeProduct) marketplace.Sale {
	var (
		product  ozonapi.GetReturnsListResponseProduct
		logistic ozonapi.GetReturnsListResponseLogistic
		status   ozonapi.GetReturnsListResponseVisualStatus
	)

	if item.Product != nil {
		product = *item.Product
	}

	if item.Logistic != nil {
		logistic = *item.Logistic
	}

	if item.Visual != nil && item.Visual.Status != nil {
		status = *item.Visual.Status
	}

	units := int64(adapterkit.Value(product.Quantity))
	sale := marketplace.Sale{
		Number: "return/" + number(adapterkit.Value(item.Id)), Kind: returnKind(adapterkit.Value(item.Type)), Order: adapterkit.Value(item.PostingNumber),
		Card: adapterkit.Number(product.Sku), Article: adapterkit.Value(product.OfferId), Name: adapterkit.Value(product.Name),
		Units: int(units), At: utc(logistic.ReturnDate), Currency: money.currency(), Status: adapterkit.Value(status.DisplayName),
	}

	if sale.Kind == marketplace.SaleReturned {
		sale.Revenue, sale.Payout, sale.Charges = times(money.Price, units), times(money.Payout, units), chargesOf(times(money.Commission, units))
	}

	return sale
}
