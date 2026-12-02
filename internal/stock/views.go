package stock

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/prankyman/wyo/internal/store"
)

// Data is what the views are made of, as the store holds it: the accounts, the seller's warehouses of each, the
// marketplaces' own warehouses, the products, the stock and the times of the readings.
type Data struct {
	Accounts   []store.Account
	Warehouses map[int64][]store.Warehouse
	Own        []store.OwnWarehouse
	Products   []store.Product
	Stock      []store.StockRow
	Reads      []store.StockRead
}

// The numbers of a product's stock, in the order the page shows their columns.
var columns = []string{"available", "reserved", "total", "toBuyers", "fromBuyers"}

// Place is one warehouse that holds an account's stock: Own for a warehouse the marketplace runs itself. Columns are the
// numbers its rows give; Products counts the products with a number here, Available sums «Доступно» (nil when no row gives
// it), and ReadAt is zero while it was not read.
type Place struct {
	ID             string
	AccountID      int64
	AccountName    string
	Marketplace    string
	Own            bool
	Warehouse      string
	WarehouseName  string
	SellerDelivers bool
	// Group is the number of the group of warehouses the place belongs to, which shares one stock; empty for none.
	Group     string
	GroupName string
	Columns   []string
	Products  int
	Available *int64
	ReadAt    time.Time
}

// placeID names a place in the wyo server's own API: the account, o (the marketplace's own) or s (the seller's), the
// warehouse's number.
func placeID(account int64, own bool, warehouse string) string {
	side := "s"
	if own {
		side = "o"
	}

	return fmt.Sprintf("%d.%s.%s", account, side, warehouse)
}

// numberOf gives one of the numbers of a row by its column's name.
func numberOf(row store.StockRow, column string) *int64 {
	switch column {
	case "available":
		return row.Available
	case "reserved":
		return row.Reserved
	case "total":
		return row.Total
	case "toBuyers":
		return row.ToBuyers
	default:
		return row.FromBuyers
	}
}

// add sums two numbers that may be absent: the sum is absent only when both are.
func add(a, b *int64) *int64 {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	default:
		sum := *a + *b

		return &sum
	}
}

// Places lists every place: the marketplaces' own warehouses first — the ones named, then the ones only the stock names —,
// then the seller's warehouses, each account in turn.
func Places(d Data) []Place {
	names := map[int64]store.Account{}
	for _, a := range d.Accounts {
		names[a.ID] = a
	}

	var list []Place

	seen := map[string]bool{}
	place := func(account int64, own bool, warehouse, name string) *Place {
		id := placeID(account, own, warehouse)
		if seen[id] {
			return nil
		}

		seen[id] = true
		a := names[account]
		list = append(list, Place{
			ID: id, AccountID: account, AccountName: a.Name, Marketplace: a.Marketplace, Own: own, Warehouse: warehouse,
			WarehouseName: name, Columns: []string{},
		})

		return &list[len(list)-1]
	}

	for _, w := range d.Own {
		if _, ok := names[w.AccountID]; ok {
			place(w.AccountID, true, w.Number, w.Name)
		}
	}

	for _, row := range d.Stock {
		if _, ok := names[row.AccountID]; ok && row.Own {
			place(row.AccountID, true, row.Warehouse, row.Warehouse)
		}
	}

	for _, a := range d.Accounts {
		for _, w := range d.Warehouses[a.ID] {
			if p := place(a.ID, false, w.Number, w.Name); p != nil {
				p.SellerDelivers, p.Group, p.GroupName = w.SellerDelivers, w.Group, w.GroupName
			}
		}
	}

	return fill(list, d)
}

// fill gives each place its columns, its totals and its reading time.
func fill(list []Place, d Data) []Place {
	at := map[string]int{}
	for i, p := range list {
		at[p.ID] = i
	}

	for _, row := range d.Stock {
		i, ok := at[placeID(row.AccountID, row.Own, row.Warehouse)]
		if !ok {
			continue
		}

		list[i].Products++
		list[i].Available = add(list[i].Available, row.Available)

		for _, c := range columns {
			if numberOf(row, c) != nil && !slices.Contains(list[i].Columns, c) {
				list[i].Columns = append(list[i].Columns, c)
			}
		}
	}

	for i := range list {
		slices.SortFunc(list[i].Columns, func(a, b string) int { return slices.Index(columns, a) - slices.Index(columns, b) })
	}

	for _, r := range d.Reads {
		if i, ok := at[placeID(r.AccountID, r.Own, r.Warehouse)]; ok {
			list[i].ReadAt = r.ReadAt
		}
	}

	return list
}

// Row is one product with its numbers in one place.
type Row struct {
	Product store.Product
	Numbers store.StockRow
}

// productKey finds a product of an account.
func productKey(account int64, number string) string { return fmt.Sprintf("%d/%s", account, number) }

// found says a product answers a search: its article, name or a barcode holds the text, capitals ignored; an empty search
// finds every product.
func found(p store.Product, q string) bool {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return true
	}

	if strings.Contains(strings.ToLower(p.Article), q) || strings.Contains(strings.ToLower(p.Name), q) {
		return true
	}

	return slices.ContainsFunc(p.Barcodes, func(code string) bool { return strings.Contains(code, q) })
}

// PlaceRows lists the products of one place that answer the search, by article and size; false for a place that does not
// exist. A row whose product the catalogue does not hold is shown by its number only.
func PlaceRows(d Data, id, q string) ([]Row, bool) {
	if !slices.ContainsFunc(Places(d), func(p Place) bool { return p.ID == id }) {
		return nil, false
	}

	products := map[string]store.Product{}
	for _, p := range d.Products {
		products[productKey(p.AccountID, p.Number)] = p
	}

	var rows []Row

	for _, s := range d.Stock {
		if placeID(s.AccountID, s.Own, s.Warehouse) != id {
			continue
		}

		p, ok := products[productKey(s.AccountID, s.Product)]
		if !ok {
			p = store.Product{AccountID: s.AccountID, Number: s.Product}
		}

		if found(p, q) {
			rows = append(rows, Row{Product: p, Numbers: s})
		}
	}

	slices.SortStableFunc(rows, func(a, b Row) int {
		return strings.Compare(a.Product.Article+"\x00"+a.Product.Size, b.Product.Article+"\x00"+b.Product.Size)
	})

	return rows, true
}

// Matched is one product made of the marketplace products the matching rule joined, with its numbers in every place.
type Matched struct {
	Products  []store.Product
	Places    []PlacedNumbers
	Available *int64
}

// PlacedNumbers are a product's numbers in one place.
type PlacedNumbers struct {
	Place   Place
	Numbers store.StockRow
}

// Products lists the matched products that answer the search — one of their marketplace products does —, with every place
// that holds one of them, in the order of the places. The units available everywhere count the one stock of a group of
// warehouses once, however many of its warehouses list it.
func Products(d Data, q string) []Matched {
	places := Places(d)
	at := map[string]int{}

	for i, p := range places {
		at[p.ID] = i
	}

	stockOf := map[string][]store.StockRow{}
	for _, s := range d.Stock {
		key := productKey(s.AccountID, s.Product)
		stockOf[key] = append(stockOf[key], s)
	}

	var out []Matched

	for _, group := range Match(d.Products) {
		if !slices.ContainsFunc(group, func(p store.Product) bool { return found(p, q) }) {
			continue
		}

		m := Matched{Products: group}
		counted := map[string]bool{}

		for _, p := range group {
			for _, s := range stockOf[productKey(p.AccountID, p.Number)] {
				i, ok := at[placeID(s.AccountID, s.Own, s.Warehouse)]
				if !ok {
					continue
				}

				m.Places = append(m.Places, PlacedNumbers{Place: places[i], Numbers: s})

				if g := places[i].Group; g != "" {
					key := productKey(s.AccountID, s.Product) + "/" + g
					if counted[key] {
						continue
					}

					counted[key] = true
				}

				m.Available = add(m.Available, s.Available)
			}
		}

		slices.SortStableFunc(m.Places, func(a, b PlacedNumbers) int { return at[a.Place.ID] - at[b.Place.ID] })
		out = append(out, m)
	}

	return out
}
