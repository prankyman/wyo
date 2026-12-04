package marketplace

import (
	"context"
	"errors"
)

// Product is one marketplace product (the part products.read): the thing a marketplace keeps one stock number for — one
// size of a card, one product or one offer, as each adapter says.
type Product struct {
	// Number is the number the marketplace keeps the product's stock by.
	Number string
	// Card is the marketplace's other number of the product (its card's, its SKU's); empty when none.
	Card     string
	Article  string
	Name     string
	Size     string
	Barcodes []string
	Archived bool
	// State is the marketplace's own code of the card's state that the owner must see (Plan 15: Мегамаркет's BLOCKED, «карточка
	// заблокирована»); empty for a card on sale.
	State string
}

// ProductPage is one page of an account's catalogue, read on from a mark: an empty mark starts at the beginning, and Mark
// is where the next page starts. Done says this was the last page; its Mark is then where a reading of changes starts.
type ProductPage struct {
	Products []Product
	Mark     string
	Done     bool
}

// ProductReader is the part products.read. Read from an empty mark it gives the whole catalogue, page by page; an adapter
// whose description says ProductChanges gives, read from the mark of a last page, only the products changed since.
// A key that lacks what the catalogue needs reads an empty last page.
type ProductReader interface {
	Products(ctx context.Context, conn Conn, mark string) (ProductPage, error)
}

// Amounts are a product's numbers in one warehouse, each nil when the marketplace does not give it there — never worked
// out from the others: Available is what buyers may order now («Доступно»), Reserved «В резерве», Total «Всего»,
// ToBuyers «Едет к покупателям», FromBuyers «Едет обратно». Other holds further kinds in the marketplace's own words.
// OnTheWay and Planned (Plan 14) are given only by a marketplace whose description says OnTheWayInStock: the units of the
// seller's deliveries on their way to this warehouse of the marketplace's own, and the units of its deliveries not sent yet.
type Amounts struct {
	Available  *int64
	Reserved   *int64
	Total      *int64
	ToBuyers   *int64
	FromBuyers *int64
	OnTheWay   *int64
	Planned    *int64
	Other      map[string]int64
}

// StockRow is one product's numbers in one warehouse, as the marketplace answered them. A product the answer leaves out has
// no row, never a row of zeros. WarehouseName is the warehouse's name when the answer names it.
type StockRow struct {
	Product       string
	Warehouse     string
	WarehouseName string
	Amounts
}

// ErrPlaceNotGiven is what SellerStock answers for a place whose stock the marketplace does not give (Plan 15: Мегамаркет may
// refuse a shop's location): the reading goes on with the other places, and that place stays not read, never 0.
var ErrPlaceNotGiven = errors.New("the marketplace does not give this place's stock")

// StockReader is the part stock.read. SellerStock reads one of the seller's warehouses at the marketplace (one that
// warehouses.read gave); OwnStock reads every warehouse the marketplace itself runs, each row naming its warehouse; and
// OwnWarehouses names those warehouses where the stock's answer does not (an empty list when it does). products is the
// account's catalogue, for a marketplace that is asked by its numbers. A key that lacks what a reading needs reads nothing.
type StockReader interface {
	SellerStock(ctx context.Context, conn Conn, warehouse Warehouse, products []Product) ([]StockRow, error)
	OwnStock(ctx context.Context, conn Conn, products []Product) ([]StockRow, error)
	OwnWarehouses(ctx context.Context, conn Conn) ([]Warehouse, error)
}
