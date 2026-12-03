package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/prankyman/wyo/internal/httpapi/gen"
	"github.com/prankyman/wyo/internal/issue"
	"github.com/prankyman/wyo/internal/purchase"
	"github.com/prankyman/wyo/internal/refusal"
	"github.com/prankyman/wyo/internal/sales"
	"github.com/prankyman/wyo/internal/stock"
	"github.com/prankyman/wyo/internal/store"
)

// purchase counts «Закупка» (Plan 13) from the wyo server's database, settings, zone and clock.
func (a *api) purchase() purchase.Service {
	return purchase.Service{
		Store: a.deps.Store, Settings: a.deps.Settings, Zone: a.deps.Zone, Clock: a.deps.Clock, Registry: a.deps.Marketplaces,
	}
}

func salesBody(s purchase.Sales) gen.PurchaseSales {
	body := gen.PurchaseSales{
		Days: s.Days, NoStock: s.NoStock, Ordered: int64(s.Ordered), Cancelled: int64(s.Cancelled), Units: s.Units(), Counted: s.Counted(),
	}
	if why := s.Why(); why != "" {
		w := gen.PurchaseSalesWhy(why)
		body.Why = &w
	}

	return body
}

func periodBody(p purchase.Period) gen.PurchasePeriod {
	return gen.PurchasePeriod{From: dateOf(p.From), To: dateOf(p.To), Days: p.Days}
}

func optionalDate(day string) *openapi_types.Date {
	if day == "" {
		return nil
	}

	d := dateOf(day)

	return &d
}

func purchaseRow(p purchase.Product, today string) gen.PurchaseRow {
	row := gen.PurchaseRow{
		Id: p.ID, Article: p.Article, Name: p.Name, Barcodes: p.Barcodes, State: gen.PurchaseState(p.State), Urgent: p.Urgent,
		Sales: salesBody(p.Sales), Marketplaces: p.Position.Marketplaces, Have: p.Position.Have(), OnTheWay: p.Position.OnTheWay,
		Planned: p.OnTheWay.Planned, Long: p.OnTheWay.Long, Hidden: []gen.PurchaseHidden{}, Ordered: p.Position.Ordered, Total: p.Position.Total(), Lasts: p.Lasts, OrderBy: optionalDate(p.OrderBy), Buy: p.Buy,
		Price: p.Price, Sum: p.Sum, Supplier: p.Supplier, LeadDays: p.Settings.Lead, Late: p.Late(today),
	}

	if row.Barcodes == nil {
		row.Barcodes = []string{}
	}

	for _, h := range p.OnTheWay.Hidden {
		row.Hidden = append(row.Hidden, gen.PurchaseHidden{AccountName: h.AccountName, Marketplace: h.Marketplace, Category: h.Category})
	}

	if p.Mine != nil {
		row.Mine = &p.Mine.Units
	}

	if p.Earliest != nil && p.Earliest.Lasts != nil {
		row.Earliest = &gen.PurchaseEarliest{Name: p.Earliest.Name, Lasts: *p.Earliest.Lasts}
	}

	if p.NotBoughtBy != "" {
		by := gen.PurchaseRowNotBoughtBy(p.NotBoughtBy)
		row.NotBoughtBy = &by
	}

	return row
}

// ListPurchase answers GET /api/v1/purchase.
func (a *api) ListPurchase(w http.ResponseWriter, r *http.Request, params gen.ListPurchaseParams) {
	if params.State != nil && !params.State.Valid() {
		BadRequest(w, r, nil)

		return
	}

	page := 0
	if params.Page != nil {
		var ok bool
		if page, ok = pageOf(params.Page); !ok {
			BadRequest(w, r, nil)

			return
		}
	}

	in, list, err := a.purchase().List(r.Context())
	if err != nil {
		a.fail(w, r, err)

		return
	}

	f := purchase.Filter{Supplier: valueOf(params.Supplier), Query: valueOf(params.Q)}
	if params.State != nil {
		f.State = string(*params.State)
	}

	shown, counts := purchase.Select(list, f)
	body := gen.PurchaseList{
		Products: []gen.PurchaseRow{}, Suppliers: purchase.Suppliers(list), Total: len(shown), Page: max(page, 1),
		PageSize: store.DefaultPageSize, Period: periodBody(purchase.PeriodOf(in.Today, in.Defaults.Window)),
		Accounts: len(in.Stock.Accounts), Since: optionalDate(in.Since),
		Counts: gen.PurchaseCounts{
			Due: counts[purchase.StateDue], Soon: counts[purchase.StateSoon], Enough: counts[purchase.StateEnough],
			NoSales: counts[purchase.StateNoSales], NotBought: counts[purchase.StateNotBought],
		},
	}

	if body.Suppliers == nil {
		body.Suppliers = []string{}
	}

	if last := in.ReadAt(); !last.IsZero() {
		body.ReadAt = &last
	}

	if page > 0 {
		shown = pageOfList(shown, page)
	} else {
		body.PageSize = max(len(shown), 1)
	}

	for _, p := range shown {
		body.Products = append(body.Products, purchaseRow(p, in.Today))
	}

	writeJSON(w, http.StatusOK, body)
}

// purchaseProduct finds one product of «Закупка», counted; store.ErrNotFound when the catalogue has none of that id.
func (a *api) purchaseProduct(ctx context.Context, id string) (purchase.Input, purchase.Product, error) {
	in, list, err := a.purchase().List(ctx)
	if err != nil {
		return in, purchase.Product{}, err
	}

	for _, p := range list {
		if p.ID == id {
			return in, p, nil
		}
	}

	return in, purchase.Product{}, store.ErrNotFound
}

func settingValue(v int64, own bool) gen.PurchaseSettingValue {
	return gen.PurchaseSettingValue{Value: v, Own: own}
}

func detailsBody(in purchase.Input, p purchase.Product) gen.PurchaseDetails {
	body := gen.PurchaseDetails{
		Product: purchaseRow(p, in.Today), Period: periodBody(p.Period), Since: optionalDate(in.Since), Places: []gen.PurchasePlace{},
		Unplaced: salesBody(p.Unplaced), RealPlaces: []gen.PurchaseRealPlace{}, Orders: []gen.SupplierOrder{}, HasKeys: len(p.Keys) > 0,
		Deliveries: deliveriesBody(p.OnTheWay.Deliveries),
		Settings: gen.PurchaseSettingsView{
			LeadDays: settingValue(p.Settings.Lead, p.Own.Lead), CoverDays: settingValue(p.Settings.Cover, p.Own.Cover),
			SafetyDays: settingValue(p.Settings.Safety, p.Own.Safety), Pack: settingValue(p.Settings.Pack, p.Own.Pack),
			Supplier: p.Supplier, NotBought: p.NotBoughtBy != "", NotBoughtOwn: p.NotBoughtBy == purchase.ByOwner,
		},
	}

	for _, pl := range p.Places {
		place := gen.PurchasePlace{Id: pl.ID, Name: pl.Name, Own: pl.Own, Available: pl.Available, Sales: salesBody(pl.Sales), Lasts: pl.Lasts}
		if pl.RealID != 0 {
			place.RealId = &pl.RealID
		} else {
			place.AccountName, place.Marketplace = text(pl.AccountName), text(pl.Marketplace)
		}

		body.Places = append(body.Places, place)
	}

	for _, r := range p.RealPlaces {
		body.RealPlaces = append(body.RealPlaces, gen.PurchaseRealPlace{
			RealId: r.Place.RealID, AccountName: r.Place.AccountName, Marketplace: r.Place.Marketplace,
			WarehouseName: firstText(r.Place.WarehouseName, r.Place.Warehouse), Available: r.Numbers.Available,
		})
	}

	if p.Mine != nil {
		body.Mine = &gen.MyStock{Units: p.Mine.Units, SetOn: dateOf(p.Mine.SetOn), Source: gen.MyStockSource(p.Mine.Source)}
	}

	for _, o := range p.Orders {
		entry := gen.SupplierOrder{
			Id: o.ID, Units: o.Units, ExpectedOn: dateOf(o.ExpectedOn), Note: o.Note, State: gen.SupplierOrderState(o.State), CreatedAt: o.CreatedAt,
		}
		if !o.ClosedAt.IsZero() {
			closed := o.ClosedAt
			entry.ClosedAt = &closed
		}

		body.Orders = append(body.Orders, entry)
	}

	return body
}

// deliveriesBody is what each delivery to the marketplaces' own warehouses carries of a product (Plan 14).
func deliveriesBody(list []purchase.Delivery) []gen.PurchaseDelivery {
	out := make([]gen.PurchaseDelivery, 0, len(list))

	for _, d := range list {
		counts := gen.OnTheWay
		switch {
		case d.Counted.Long:
			counts = gen.Long
		case d.Counted.Planned:
			counts = gen.Planned
		}

		out = append(out, gen.PurchaseDelivery{
			AccountName: d.AccountName, Marketplace: d.Marketplace, Number: d.Number, State: d.State, Warehouse: d.Warehouse,
			Day: optionalDate(d.Day), Units: d.Units, Planned: d.Planned, Counts: counts, InStock: d.InStock,
		})
	}

	return out
}

func firstText(list ...string) string {
	for _, s := range list {
		if s != "" {
			return s
		}
	}

	return ""
}

// answerProduct answers one product of «Закупка» as it is counted now.
func (a *api) answerProduct(w http.ResponseWriter, r *http.Request, id string, status int) {
	in, p, err := a.purchaseProduct(r.Context(), id)
	if err != nil {
		a.fail(w, r, err)

		return
	}

	writeJSON(w, status, detailsBody(in, p))
}

// GetPurchaseProduct answers GET /api/v1/purchase/products/{id}.
func (a *api) GetPurchaseProduct(w http.ResponseWriter, r *http.Request, id string) {
	a.answerProduct(w, r, id, http.StatusOK)
}

// ownerKeys gives the keys a product's owner numbers are kept by; it answers the refusal itself when there are none.
func (a *api) ownerKeys(w http.ResponseWriter, r *http.Request, id string) ([]sales.Key, bool) {
	c, _, _, err := a.catalogue(r.Context())
	if err != nil {
		a.fail(w, r, err)

		return nil, false
	}

	if _, ok := c.Product(id); !ok {
		refusal.Code(w, http.StatusNotFound, "not_found")

		return nil, false
	}

	keys := c.KeysOf(id)
	if len(keys) == 0 {
		refusal.Code(w, http.StatusConflict, "purchase_no_keys")

		return nil, false
	}

	return keys, true
}

// writeOwner runs a change of the owner's numbers in one transaction and answers the product as counted after it.
func (a *api) writeOwner(w http.ResponseWriter, r *http.Request, id string, status int, change func(q *store.Queries) error) {
	if err := a.deps.Store.Do(r.Context(), change); err != nil {
		a.fail(w, r, err)

		return
	}

	a.answerProduct(w, r, id, status)
}

// SavePurchaseSettings answers PUT /api/v1/purchase/products/{id}/settings.
func (a *api) SavePurchaseSettings(w http.ResponseWriter, r *http.Request, id string) {
	var in gen.PurchaseSettingsInput
	if !decode(w, r, &in) {
		return
	}

	keys, ok := a.ownerKeys(w, r, id)
	if !ok {
		return
	}

	v := purchase.Values{Lead: in.LeadDays, Cover: in.CoverDays, Safety: in.SafetyDays, Pack: in.Pack, NotBought: in.NotBought}
	if s := strings.TrimSpace(valueOf(in.Supplier)); s != "" {
		v.Supplier = &s
	}

	a.writeOwner(w, r, id, http.StatusOK, func(q *store.Queries) error {
		return purchase.SaveSettings(r.Context(), q, keys, v, purchase.Typed, a.deps.Clock.Now())
	})
}

// SaveMyStock answers PUT /api/v1/purchase/products/{id}/my-stock.
func (a *api) SaveMyStock(w http.ResponseWriter, r *http.Request, id string) {
	var in gen.MyStockInput
	if !decode(w, r, &in) {
		return
	}

	keys, ok := a.ownerKeys(w, r, id)
	if !ok {
		return
	}

	a.writeOwner(w, r, id, http.StatusOK, func(q *store.Queries) error {
		return purchase.SaveMine(r.Context(), q, keys, in.Units, a.purchase().Today(), purchase.Typed, a.deps.Clock.Now())
	})
}

func entryOf(units int64, expected openapi_types.Date, note *string) purchase.Entry {
	return purchase.Entry{Units: units, ExpectedOn: expected.Format(store.DayLayout), Note: strings.TrimSpace(valueOf(note))}
}

// AddSupplierOrder answers POST /api/v1/purchase/products/{id}/orders.
func (a *api) AddSupplierOrder(w http.ResponseWriter, r *http.Request, id string) {
	var in gen.SupplierOrderInput
	if !decode(w, r, &in) {
		return
	}

	keys, ok := a.ownerKeys(w, r, id)
	if !ok {
		return
	}

	a.writeOwner(w, r, id, http.StatusCreated, func(q *store.Queries) error {
		_, err := purchase.AddOrder(r.Context(), q, keys, entryOf(in.Units, in.ExpectedOn, in.Note), a.deps.Clock.Now())

		return err
	})
}

// AddSupplierOrders answers POST /api/v1/purchase/orders: «Отметить всё как заказанное», all or nothing.
func (a *api) AddSupplierOrders(w http.ResponseWriter, r *http.Request) {
	var in gen.SupplierOrdersInput
	if !decode(w, r, &in) {
		return
	}

	if len(in.Entries) > sales.MaxRows {
		BadRequest(w, r, nil)

		return
	}

	ctx := r.Context()

	c, _, _, err := a.catalogue(ctx)
	if err != nil {
		a.fail(w, r, err)

		return
	}

	err = a.deps.Store.Do(ctx, func(q *store.Queries) error {
		for _, e := range in.Entries {
			if _, ok := c.Product(e.ProductId); !ok {
				return store.ErrNotFound
			}

			if _, err := purchase.AddOrder(ctx, q, c.KeysOf(e.ProductId), entryOf(e.Units, e.ExpectedOn, e.Note), a.deps.Clock.Now()); err != nil {
				return err
			}
		}

		return nil
	})

	switch {
	case errors.Is(err, purchase.ErrNoKeys):
		refusal.Code(w, http.StatusConflict, "purchase_no_keys")
	case err != nil:
		a.fail(w, r, err)
	default:
		writeJSON(w, http.StatusCreated, gen.SupplierOrdersAnswer{Added: len(in.Entries)})
	}
}

// MarkSupplierOrderArrived answers POST /api/v1/purchase/orders/{id}/arrived.
func (a *api) MarkSupplierOrderArrived(w http.ResponseWriter, r *http.Request, id int64) {
	var in gen.ArrivedInput
	if !decode(w, r, &in) {
		return
	}

	ctx := r.Context()

	c, _, _, err := a.catalogue(ctx)
	if err != nil {
		a.fail(w, r, err)

		return
	}

	err = a.deps.Store.Do(ctx, func(q *store.Queries) error {
		return purchase.Arrived(ctx, q, c, id, in.AddToMine, a.purchase().Today(), a.deps.Clock.Now())
	})
	if err != nil {
		a.fail(w, r, err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// DeleteSupplierOrder answers DELETE /api/v1/purchase/orders/{id}.
func (a *api) DeleteSupplierOrder(w http.ResponseWriter, r *http.Request, id int64) {
	err := a.deps.Store.Do(r.Context(), func(q *store.Queries) error { return q.DeleteSupplierOrder(r.Context(), id) })
	if err != nil {
		a.fail(w, r, err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ImportPurchaseFile answers POST /api/v1/purchase/file.
func (a *api) ImportPurchaseFile(w http.ResponseWriter, r *http.Request) {
	var in gen.PurchaseFileImport
	if !decode(w, r, &in) {
		return
	}

	if len(in.Rows) > sales.MaxRows {
		BadRequest(w, r, nil)

		return
	}

	ctx := r.Context()

	c, _, _, err := a.catalogue(ctx)
	if err != nil {
		a.fail(w, r, err)

		return
	}

	rows := make([]purchase.FileRow, 0, len(in.Rows))
	for _, row := range in.Rows {
		rows = append(rows, purchase.FileRow{
			Line: row.Line, Barcodes: valueOf(row.Barcodes), Article: valueOf(row.Article), Lead: valueOf(row.LeadDays),
			Cover: valueOf(row.CoverDays), Safety: valueOf(row.SafetyDays), Pack: valueOf(row.Pack), Supplier: valueOf(row.Supplier),
			Mine: valueOf(row.MyStock), NotBought: valueOf(row.NotBought),
		})
	}

	var answer purchase.FileAnswer

	err = a.deps.Store.Do(ctx, func(q *store.Queries) error {
		var err error
		answer, err = purchase.Import(ctx, q, c, rows, a.purchase().Today(), a.deps.Clock.Now())

		return err
	})
	if err != nil {
		a.fail(w, r, err)

		return
	}

	writeJSON(w, http.StatusOK, importAnswerBody(answer))
}

// importAnswerBody is the answer of a file of per-product values: the cost prices' and the purchase values' alike.
func importAnswerBody(answer sales.ImportAnswer) gen.CostPriceImportAnswer {
	body := gen.CostPriceImportAnswer{Saved: answer.Saved, Changed: answer.Changed, Refused: []gen.CostPriceRefusedRow{}}
	for _, refused := range answer.Refused {
		body.Refused = append(body.Refused, gen.CostPriceRefusedRow{
			Line: refused.Line, Code: refused.Code, Barcode: text(refused.Barcode), Article: text(refused.Article),
		})
	}

	return body
}

// GetOverviewPurchase answers GET /api/v1/overview/purchase.
func (a *api) GetOverviewPurchase(w http.ResponseWriter, r *http.Request) {
	in, list, err := a.purchase().List(r.Context())
	if err != nil {
		a.fail(w, r, err)

		return
	}

	o := purchase.OverviewOf(list, in.Today)
	writeJSON(w, http.StatusOK, gen.PurchaseOverview{
		Due: o.Due, Urgent: o.Urgent, Soon: o.Soon, Nearest: optionalDate(o.Nearest), Sum: o.Sum, WithoutPrice: o.WithoutPrice, Late: o.Late,
		Long: o.Long,
	})
}

func realBody(rw store.RealWarehouse) gen.RealWarehouse {
	body := gen.RealWarehouse{Id: rw.ID, Name: rw.Name, Places: []gen.RealWarehousePlace{}}
	for _, p := range rw.Places {
		body.Places = append(body.Places, gen.RealWarehousePlace{AccountId: p.AccountID, Warehouse: p.Warehouse})
	}

	return body
}

// ListRealWarehouses answers GET /api/v1/stock/real-warehouses.
func (a *api) ListRealWarehouses(w http.ResponseWriter, r *http.Request) {
	list, err := a.deps.Store.Read().RealWarehouses(r.Context())
	if err != nil {
		a.fail(w, r, err)

		return
	}

	body := gen.RealWarehouseList{Warehouses: []gen.RealWarehouse{}}
	for _, rw := range list {
		body.Warehouses = append(body.Warehouses, realBody(rw))
	}

	writeJSON(w, http.StatusOK, body)
}

// maxRealName is the longest name of a real warehouse, in characters.
const maxRealName = 100

// putReal checks a real warehouse and keeps it: a name, two places or more, each a seller's warehouse an account lists.
func (a *api) putReal(w http.ResponseWriter, r *http.Request, id int64, in gen.RealWarehouseInput, status int) {
	ctx := r.Context()
	rw := store.RealWarehouse{ID: id, Name: strings.TrimSpace(in.Name)}

	var issues []issue.Issue
	if rw.Name == "" || utf8.RuneCountInString(rw.Name) > maxRealName {
		issues = append(issues, issue.Issue{Path: "name", Code: issue.Required})
	}

	d, err := stock.Load(ctx, a.deps.Store.Read())
	if err != nil {
		a.fail(w, r, err)

		return
	}

	listed := map[store.RealPlace]bool{}
	for account, list := range d.Warehouses {
		for _, wh := range list {
			listed[store.RealPlace{AccountID: account, Warehouse: wh.Number}] = true
		}
	}

	seen := map[store.RealPlace]bool{}

	for _, p := range in.Places {
		place := store.RealPlace{AccountID: p.AccountId, Warehouse: p.Warehouse}
		if !listed[place] || seen[place] {
			issues = append(issues, issue.Issue{Path: "places", Code: issue.WrongKind})

			break
		}

		seen[place] = true
		rw.Places = append(rw.Places, place)
	}

	if len(in.Places) < 2 {
		issues = append(issues, issue.Issue{Path: "places", Code: issue.OutOfRange, Params: map[string]any{"min": 2}})
	}

	if len(issues) > 0 {
		a.fail(w, r, &issue.Error{Issues: issues})

		return
	}

	err = a.deps.Store.Do(ctx, func(q *store.Queries) error {
		var err error
		rw.ID, err = q.PutRealWarehouse(ctx, rw, a.deps.Clock.Now())

		return err
	})

	switch {
	case errors.Is(err, store.ErrExists):
		refusal.Code(w, http.StatusConflict, "exists")
	case err != nil:
		a.fail(w, r, err)
	default:
		writeJSON(w, status, realBody(rw))
	}
}

// AddRealWarehouse answers POST /api/v1/stock/real-warehouses.
func (a *api) AddRealWarehouse(w http.ResponseWriter, r *http.Request) {
	var in gen.RealWarehouseInput
	if decode(w, r, &in) {
		a.putReal(w, r, 0, in, http.StatusCreated)
	}
}

// SaveRealWarehouse answers PUT /api/v1/stock/real-warehouses/{id}.
func (a *api) SaveRealWarehouse(w http.ResponseWriter, r *http.Request, id int64) {
	var in gen.RealWarehouseInput
	if decode(w, r, &in) {
		a.putReal(w, r, id, in, http.StatusOK)
	}
}

// DeleteRealWarehouse answers DELETE /api/v1/stock/real-warehouses/{id}.
func (a *api) DeleteRealWarehouse(w http.ResponseWriter, r *http.Request, id int64) {
	err := a.deps.Store.Do(r.Context(), func(q *store.Queries) error { return q.DeleteRealWarehouse(r.Context(), id) })
	if err != nil {
		a.fail(w, r, err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}
