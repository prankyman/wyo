package contracttest

import (
	"fmt"
	"slices"
	"testing"

	"github.com/prankyman/wyo/internal/marketplace"
)

// StockFixture holds the fake's control calls of the parts of Plan 9 (products.read, stock.read); an adapter that claims
// neither needs none.
type StockFixture struct {
	// PageSize is how many products one page of the catalogue holds at the fake, so a case makes one more and reads two.
	PageSize int
	// NewProduct makes a product in the seller's catalogue at the fake, with the article, the name and the barcodes given,
	// and returns its number as the adapter gives it (marketplace.Product.Number).
	NewProduct func(t *testing.T, key map[string]string, p marketplace.Product) string
	// RemoveProduct takes the product out of the seller's catalogue (a card put into the trash, a product deleted).
	RemoveProduct func(t *testing.T, key map[string]string, number string)
	// SetStock sets the one number the fake keeps of a product in a warehouse: in one of the seller's warehouses (own false,
	// warehouse as warehouses.read gives it) or in the marketplace's own warehouse OwnWarehouse (own true).
	SetStock func(t *testing.T, key map[string]string, own bool, warehouse, product string, count int64)
	// OwnWarehouse is the number of a warehouse the marketplace runs itself at the fake, as OwnStock names it; empty for a
	// marketplace that runs none (Plan 15), whose OwnStock reads nothing.
	OwnWarehouse string
	// OwnGivesTotal says the marketplace's own warehouses give «Всего» and not «Доступно», so the number SetStock
	// set is read as Total there.
	OwnGivesTotal bool
}

// The cases of the parts of Plan 9.
func stockCases() map[marketplace.Capability]func(t *testing.T, f Fixture) {
	return map[marketplace.Capability]func(t *testing.T, f Fixture){
		marketplace.ProductsRead: productsRead,
		marketplace.StockRead:    stockRead,
	}
}

// maxProductPages bounds the pages of one reading of a catalogue in a case: a catalogue that never ends is a defect.
const maxProductPages = 20

// readCatalogue reads the catalogue on from mark to its last page, and gives the products and the last page's mark.
func readCatalogue(t *testing.T, r marketplace.ProductReader, conn marketplace.Conn, mark string) ([]marketplace.Product, string) {
	t.Helper()

	var all []marketplace.Product

	for range maxProductPages {
		page, err := r.Products(t.Context(), conn, mark)
		expect(t, err == nil, "a page of the catalogue from %q: %v", mark, err)

		all = append(all, page.Products...)
		mark = page.Mark

		if page.Done {
			return all, mark
		}
	}

	t.Fatalf("the catalogue did not end in %d pages", maxProductPages)

	return nil, ""
}

// byNumber finds the product of a number.
func byNumber(list []marketplace.Product, number string) (marketplace.Product, int) {
	var (
		found marketplace.Product
		n     int
	)

	for _, p := range list {
		if p.Number == number {
			found = p
			n++
		}
	}

	return found, n
}

func productsRead(t *testing.T, f Fixture) {
	r := implements[marketplace.ProductReader](t, f.Adapter, marketplace.ProductsRead)
	expect(t, f.Stock.NewProduct != nil && f.Stock.RemoveProduct != nil && f.Stock.PageSize > 0,
		"the fixture gives no way to make a product at the fake")

	key := f.Key(t)
	conn := f.Conn(t, key)

	made := make([]string, 0, f.Stock.PageSize+1)

	for i := range f.Stock.PageSize + 1 {
		made = append(made, f.Stock.NewProduct(t, key, marketplace.Product{
			Article: fmt.Sprintf("ART-%03d", i), Name: fmt.Sprintf("Товар %d", i), Barcodes: []string{fmt.Sprintf("46000000%05d", i)},
		}))
	}

	all, mark := readCatalogue(t, r, conn, "")

	for i, number := range made {
		p, n := byNumber(all, number)
		expect(t, n == 1 && p.Article == fmt.Sprintf("ART-%03d", i) && p.Name == fmt.Sprintf("Товар %d", i) &&
			slices.Equal(p.Barcodes, []string{fmt.Sprintf("46000000%05d", i)}) && !p.Archived,
			"the product %s once, with its article, name and barcode, over every page: %+v (%d times)", number, p, n)
	}

	f.Stock.RemoveProduct(t, key, made[0])

	all, _ = readCatalogue(t, r, conn, "")
	_, n := byNumber(all, made[0])
	expect(t, n == 0, "the removed product %s is still in the whole catalogue", made[0])

	if !f.Adapter.Describe().ProductChanges {
		return
	}

	added := f.Stock.NewProduct(t, key, marketplace.Product{Article: "ART-NEW", Name: "Новый товар", Barcodes: []string{"4600000099999"}})

	changed, _ := readCatalogue(t, r, conn, mark)
	_, n = byNumber(changed, added)
	_, old := byNumber(changed, made[1])
	expect(t, n == 1 && old == 0, "read by changes: the new product %s once (%d) and the unchanged %s not at all (%d)", added, n, made[1], old)
}

// rowOf finds the row of a product in a warehouse.
func rowOf(rows []marketplace.StockRow, warehouse, product string) (marketplace.StockRow, int) {
	var (
		found marketplace.StockRow
		n     int
	)

	for _, row := range rows {
		if row.Product == product && (warehouse == "" || row.Warehouse == warehouse) {
			found = row
			n++
		}
	}

	return found, n
}

// sellerWarehouse is a warehouse of the seller's: the first the marketplace lists, or, for one that gives no list (Plan 15,
// Description.WarehousesFromOrders), the warehouse a new order names.
func sellerWarehouse(t *testing.T, f Fixture, w marketplace.WarehouseReader, key map[string]string, conn marketplace.Conn) marketplace.Warehouse {
	t.Helper()

	if !f.Adapter.Describe().WarehousesFromOrders {
		warehouses, err := w.Warehouses(t.Context(), conn)
		expect(t, err == nil && len(warehouses) > 0, "the seller's warehouses: %+v, %v", warehouses, err)

		return warehouses[0]
	}

	r := implements[marketplace.NewOrderReader](t, f.Adapter, marketplace.OrdersNew)
	number := f.NewOrder(t, key)

	list, err := r.NewOrders(t.Context(), conn)
	expect(t, err == nil, "NewOrders: %v", err)

	for _, o := range list {
		if o.Number == number {
			expect(t, o.WarehouseNumber != "" && o.WarehouseName != "", "the order %s names no warehouse: %+v", number, o)

			return marketplace.Warehouse{Number: o.WarehouseNumber, Name: o.WarehouseName}
		}
	}

	t.Fatalf("the new order %s was not read", number)

	return marketplace.Warehouse{}
}

// is says a number was given and equals want.
func is(n *int64, want int64) bool { return n != nil && *n == want }

func stockRead(t *testing.T, f Fixture) {
	r := implements[marketplace.StockReader](t, f.Adapter, marketplace.StockRead)
	w := implements[marketplace.WarehouseReader](t, f.Adapter, marketplace.WarehousesRead)
	p := implements[marketplace.ProductReader](t, f.Adapter, marketplace.ProductsRead)
	expect(t, f.Stock.NewProduct != nil && f.Stock.SetStock != nil, "the fixture gives no way to set stock at the fake")

	key := f.Key(t)
	conn := f.Conn(t, key)

	stocked := f.Stock.NewProduct(t, key, marketplace.Product{Article: "STOCKED", Name: "С остатком", Barcodes: []string{"4600000011111"}})
	absent := f.Stock.NewProduct(t, key, marketplace.Product{Article: "ABSENT", Name: "Без записи", Barcodes: []string{"4600000022222"}})

	seller := sellerWarehouse(t, f, w, key, conn)
	f.Stock.SetStock(t, key, false, seller.Number, stocked, 5)
	if f.Stock.OwnWarehouse != "" {
		f.Stock.SetStock(t, key, true, f.Stock.OwnWarehouse, stocked, 7)
	}

	catalogue, _ := readCatalogue(t, p, conn, "")

	rows, err := r.SellerStock(t.Context(), conn, seller, catalogue)
	row, n := rowOf(rows, "", stocked)
	_, none := rowOf(rows, "", absent)
	expect(t, err == nil && n == 1 && is(row.Available, 5) && none == 0,
		"the seller's warehouse %s: the product %s once with 5 available (%+v, %d times), the product without a record not at all (%d): %v",
		seller.Number, stocked, row, n, none, err)

	rows, err = r.OwnStock(t.Context(), conn, catalogue)

	// A marketplace that runs no warehouse of its own (Plan 15: Мегамаркет no longer runs FBO) reads none.
	if f.Stock.OwnWarehouse == "" {
		expect(t, err == nil && len(rows) == 0, "a marketplace without warehouses of its own gave their stock: %+v, %v", rows, err)

		return
	}

	row, n = rowOf(rows, f.Stock.OwnWarehouse, stocked)
	given := row.Available
	if f.Stock.OwnGivesTotal {
		given = row.Total
	}

	expect(t, err == nil && n == 1 && is(given, 7), "the marketplace's own warehouse %s: the product %s once with 7 (%+v, %d times): %v",
		f.Stock.OwnWarehouse, stocked, row, n, err)

	if row.WarehouseName != "" {
		return
	}

	own, err := r.OwnWarehouses(t.Context(), conn)
	named := slices.ContainsFunc(own, func(w marketplace.Warehouse) bool { return w.Number == f.Stock.OwnWarehouse && w.Name != "" })
	expect(t, err == nil && named, "the stock names no warehouse, so OwnWarehouses names %s: %+v, %v", f.Stock.OwnWarehouse, own, err)
}
