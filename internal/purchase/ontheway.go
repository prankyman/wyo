package purchase

import (
	"cmp"
	"slices"
	"strconv"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/notices"
	"github.com/prankyman/wyo/internal/sales"
	"github.com/prankyman/wyo/internal/stock"
	"github.com/prankyman/wyo/internal/store"
)

// NoticeLong is the code of the bell's notice of the deliveries long on their way (Plan 14, section F).
const NoticeLong = "purchase.long"

// Delivery is what one delivery carries of one product, as «Закупка» lists it: the account and its marketplace, the delivery's
// number as the marketplace's cabinet shows it, its state in the marketplace's words, the warehouse it goes to, its planned day,
// the units not yet accepted and the units planned, and what it counts by the one rule. InStock marks the units on the way a
// marketplace gives as numbers of its stock (Description.OnTheWayInStock), which carry no delivery, no state and no day.
type Delivery struct {
	AccountID   int64
	AccountName string
	Marketplace string
	Number      string
	State       string
	Warehouse   string
	Day         string
	Units       int64
	Planned     int64
	Counted     stock.Counted
	InStock     bool
}

// Hidden is an account of a product whose key lacks the category that opens the goods on their way: «В пути» says «не видно» for
// its marketplace and gives the reason (the card's note of the category), never 0.
type Hidden struct {
	AccountID   int64
	AccountName string
	Marketplace string
	Category    string
}

// OnTheWay is what a product has on its way to the marketplaces' own warehouses beside the units counted (Position.OnTheWay): the
// units planned — shown, never counted —, how many of its deliveries are long on their way, the deliveries, and the accounts
// whose key hides them.
type OnTheWay struct {
	Planned    int64
	Long       int
	Deliveries []Delivery
	Hidden     []Hidden
}

// onTheWayOf finds, for every product of the catalogue, the units of the deliveries and of the stock rows that carry units on the
// way, counted by the one rule on the day today, and the accounts whose key lacks the category that opens them.
func onTheWayOf(in Input, c sales.Catalogue) map[string]*OnTheWay {
	out := map[string]*OnTheWay{}
	names := map[int64]store.Account{}

	for _, a := range in.Stock.Accounts {
		names[a.ID] = a
	}

	of := func(id string) *OnTheWay {
		if out[id] == nil {
			out[id] = &OnTheWay{}
		}

		return out[id]
	}

	for _, d := range in.Deliveries {
		counted := stock.OnTheWay(d, in.Today, in.Zone)
		if counted == (stock.Counted{}) {
			continue
		}

		for _, u := range d.Units {
			id := c.Find(store.Sale{AccountID: d.AccountID, Product: u.Product, Card: u.Card, Size: u.Size, Barcode: u.Barcode, Article: u.Article})
			if _, ok := c.Product(id); !ok {
				continue
			}

			acc := names[d.AccountID]
			of(id).Deliveries = append(of(id).Deliveries, Delivery{
				AccountID: d.AccountID, AccountName: acc.Name, Marketplace: acc.Marketplace, Number: firstOf(d.Cabinet, d.Number), State: d.State,
				Warehouse: firstOf(d.WarehouseName, d.Warehouse), Day: d.Day, Units: u.Remaining, Planned: u.Planned, Counted: counted,
			})
		}
	}

	ownNames := map[string]string{}
	for _, w := range in.Stock.Own {
		ownNames[strconv.FormatInt(w.AccountID, 10)+"/"+w.Number] = w.Name
	}

	for _, r := range in.Stock.Stock {
		if !r.Own || (r.OnTheWay == nil && r.Planned == nil) {
			continue
		}

		id := c.Find(store.Sale{AccountID: r.AccountID, Product: r.Product})
		if _, ok := c.Product(id); !ok {
			continue
		}

		acc := names[r.AccountID]
		units, planned := valueOr0(r.OnTheWay), valueOr0(r.Planned)
		of(id).Deliveries = append(of(id).Deliveries, Delivery{
			AccountID: r.AccountID, AccountName: acc.Name, Marketplace: acc.Marketplace, InStock: true, Units: units, Planned: planned,
			Warehouse: firstOf(ownNames[strconv.FormatInt(r.AccountID, 10)+"/"+r.Warehouse], r.Warehouse),
			Counted:   stock.Counted{Counts: units > 0, Planned: units == 0 && planned > 0},
		})
	}

	for _, w := range out {
		slices.SortStableFunc(w.Deliveries, func(a, b Delivery) int {
			return cmp.Or(cmp.Compare(boolInt(a.InStock), boolInt(b.InStock)), cmp.Compare(a.AccountID, b.AccountID),
				cmp.Compare(a.Number, b.Number), cmp.Compare(a.Warehouse, b.Warehouse))
		})
	}

	return out
}

// countOnTheWay fills a product's units on the way and the rest of OnTheWay from what onTheWayOf found, and names the accounts of
// the product whose key hides the goods on their way.
func countOnTheWay(p *Product, found *OnTheWay, in Input) {
	if found != nil {
		p.OnTheWay = *found
	}

	p.OnTheWay.Planned, p.OnTheWay.Long, p.Position.OnTheWay = 0, 0, 0

	for _, d := range p.OnTheWay.Deliveries {
		switch {
		case d.InStock:
			p.Position.OnTheWay += d.Units
			p.OnTheWay.Planned += d.Planned
		case d.Counted.Counts:
			p.Position.OnTheWay += d.Units
		case d.Counted.Planned:
			p.OnTheWay.Planned += d.Planned
		case d.Counted.Long:
			p.OnTheWay.Long++
		}
	}

	members := map[int64]bool{}
	for _, m := range p.Members {
		members[m.AccountID] = true
	}

	for _, a := range in.Stock.Accounts {
		category := in.OnTheWayCategories[a.Marketplace]
		if members[a.ID] && category != "" && slices.Contains(a.MissingCategories, category) {
			p.OnTheWay.Hidden = append(p.OnTheWay.Hidden, Hidden{AccountID: a.ID, AccountName: a.Name, Marketplace: a.Marketplace, Category: category})
		}
	}
}

// longOf counts the deliveries long on their way in a list, each once however many products it carries.
func longOf(list []Product) int {
	seen := map[string]bool{}

	for _, p := range list {
		for _, d := range p.OnTheWay.Deliveries {
			if d.Counted.Long {
				seen[strconv.FormatInt(d.AccountID, 10)+"/"+d.Number] = true
			}
		}
	}

	return len(seen)
}

// longNotice is the bell's information of the deliveries long on their way.
func longNotice(count int) notices.Notice {
	return notices.Notice{ID: NoticeLong, Source: notices.SourcePurchase, Code: NoticeLong, Tone: notices.ToneInfo, Params: map[string]any{"count": count}}
}

// CategoriesOf gives, by marketplace's code, the category of the key that opens the goods on their way of each marketplace whose
// adapter reads them (supplies.read).
func CategoriesOf(r *marketplace.Registry) map[string]string {
	out := map[string]string{}
	if r == nil {
		return out
	}

	for _, a := range r.All() {
		if d := a.Describe(); d.Supports(marketplace.SuppliesRead) && d.OnTheWayCategory != "" {
			out[d.Code] = d.OnTheWayCategory
		}
	}

	return out
}

func valueOr0(n *int64) int64 {
	if n == nil {
		return 0
	}

	return *n
}

func firstOf(list ...string) string {
	for _, s := range list {
		if s != "" {
			return s
		}
	}

	return ""
}
