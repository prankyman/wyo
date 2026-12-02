# Plan 9 report — stock: the products and the stock of every warehouse read from Wildberries, Ozon and Яндекс Маркет, the page «Остатки» that only shows, Wildberries product names in order lines

Plan: `.agents/plans/wyo-stock-products-and-stock-read-from-the-marketplaces-stock-page-that-only-shows-wildberries-product-names.md`.
Branch `feat/stock-reading-products-and-the-stock-page`, one commit, pull request #20.

## Status

Done: every section of the plan, with the three items of «Not in this plan» the maintainer took in at the start (2026-11-29): one
product across marketplaces («across marketplaces, matched by barcode, then article»), «Остатки» on the phone's strip in place of
«Журнал запросов», Яндекс Маркет cabinets with groups of warehouses («include»).

## What was built

- **The contract:** `products.read` and `stock.read` are driven (`internal/marketplace/stock.go`); `stock.push`, `supplies.request`
  and `supplies.contents` left the contract. The one contract suite gained their cases (`contracttest/stock.go`), run for the three
  adapters against their fakes. `Description.ProductChanges`; `Warehouse.Group`, `GroupName`, `Shop`.
- **Wildberries:** the cards list by changes from the reply's cursor (whole once a day), the stock of a seller's warehouse by the
  catalogue's sizes, a thousand a request, the report of Wildberries' own warehouses; the categories «Контент» and «Аналитика»;
  the hosts `content-api`, `content-api-sandbox`, `seller-analytics-api`.
- **Ozon:** the catalogue in two passes (active, then archived), the product details read by one function for the catalogue and
  for an order's lines (`productDetails`), the stock of FBS and rFBS warehouses, the FBO stock and Ozon's warehouse names; three
  method categories from the key's own method list (`product_list`, `stock_fbs`, `stock_fbo`).
- **Яндекс Маркет:** the catalogue and an order's lines through one function (`readOffers`), the stock of a warehouse without a
  group, of a warehouse in a group (`getStocks` of its shop) and of FBY warehouses with their names; `getPagedWarehouses` beside
  `getPartnerWarehouses`, joined by number, a warehouse's group kept.
- **The engine** (`internal/sync/stock.go`): the catalogue every hour, the stock of every place every 30 minutes, the names of the
  marketplaces' own warehouses once a day; «Обновить» on «Остатки» at most once in 5 minutes, by the one refresher both «Обновить»
  use. After each reading of a catalogue every order line without a name is named from it (one store function).
- **The database:** migration `0009_products_stock_reading.sql` (products, the marketplaces' own warehouses, stock, the readings'
  times, a warehouse's group); the upgrade test runs from the new snapshot `testdata/0008.db` of release 0.0.14.
- **`internal/stock`:** the one matching rule (`Match`) and the views of «Остатки». The wyo server's own API: `GET
  /api/v1/stock/places`, `GET /api/v1/stock/places/{place}/products`, `GET /api/v1/stock/products`, `POST /api/v1/stock/refresh`.
- **The wyo interface:** the page «Остатки» with the views «По складам» and «По товарам», the notes of a missing category or level
  on the account cards, the menu (the phone's strip: «Обзор», «Заказы», «Площадки», «Остатки», «Настройки»; «Площадки» is the
  strip's own short label of «Маркетплейсы», `phoneLabelKey`).
- **Documents:** README section «11. Остатки» (the sections after it renumbered), the Wildberries token's four categories,
  `docs/wildberries.md`, `docs/ozon.md`, `docs/yandex.md`, `docs/development.md`; constitution 1.11.0, principle XIII «Stock».

Two places where the work follows the plan's intent in another form: the stock's jobs live in the engine (`internal/sync`), which
owns the one caller, the one budget and the account's lock, and `internal/stock` holds the matching rule and the views; the lists
of the wyo server's own API are paged by number, 50 a page, as the order list, not by a cursor.

## Components

Created, each once with its own test in every state (`src/lib/components/stock/`): `StockPlaceList`, `StockPlaceCard`,
`StockTable`, `StockNumbers`, `StockProductTable`. Reused: `PageHeading`, `RefreshButton` (gained a scope: orders or stock),
`Tabs`, `DataList`, `ProductCell`, `FactList`, `CollapsibleSection`, `FilterSection`, `Field`, `TextBox`, `Pagination`,
`RowDetailsPanel`, `EmptyState`, `NoteBox`, `StatusBadgeWithHelp`, `MarketplaceMark`, `Stack`. In Go: the one caller, budget,
journal and contract suite; the in-memory marketplace of the test kit gained a stock-reading variant (`memadapter.Stocking`).

## Found while implementing

1. **SQLite's side files of a snapshot were committed** (`internal/store/testdata/0007.db-wal`, `0007.db-shm`, Plan 8; the log was
   empty, so no row was lost). Removed; `TestEveryDatabaseOfAReleasedVersionIsOneFile` fails on such a file, and the snapshot
   maker's test checks it leaves none.
2. **Яндекс Маркет's reading of an order's product details sent `limit=100` with `offerIds`,** which its description forbids. The one
   function sends neither `limit` nor `pageToken` with a list of articles now.
3. **Ozon's default product list leaves archived products out;** the catalogue reads a second pass of the archived ones.
4. **Texts that said Wildberries' product names come from «Статистика»** (the token's help, step 3, the note of a missing
   «Статистика») — the names come from «Контент» now; corrected, and the README's list of the token's categories names four.
5. **The outbound gate's test used `content-api.wildberries.ru` as a host the connector does not use** — it uses it now; the case
   takes `discounts-prices-api.wildberries.ru`.
6. **Comments of the new shared files named marketplaces** (rule R6) — reworded before the commit.
7. **The fakes of Ozon and Яндекс Маркет searched their stock rows one by one,** so an hour test of 10 000 products ran over two
   minutes; they keep the rows by key now.
8. **Яндекс Маркет's warehouses are read before the orders when the list is older than an hour** (Plan 7's rule), so
   `getPagedWarehouses` is asked up to 24 times a day, not only once; it stays far inside its 100 an hour, and `docs/yandex.md` says so.
9. **Found by the smoke test and fixed, each with its test written first:** «Доступно» of a product in «По товарам» counted the one
   stock of a Яндекс Маркет group once per warehouse of the group (63 shown, 57 right) — counted once now
   (`TestTheStockOfAGroupOfWarehousesIsCountedOnceInAProductsUnitsAvailableEverywhere`); a Wildberries order line that arrived after
   the catalogue was read stayed without a name until the next reading — a line is named as it is written
   (`TestALineWrittenAfterTheCatalogueWasReadIsNamedAtOnce`); «Обновить» on «Остатки» did not read the catalogue, though its help
   says so — it reads it before the stock (`TestTheStocksRefreshReadsTheCatalogueAgainBeforeTheStock`); Яндекс Маркет's further
   kinds were shown as bare English words — they carry their Russian names from Яндекс Маркет's own description beside the word;
   a «?» in the heading of a folded section (the filters of «Заказы» and «Остатки») was a 22 × 14 pixel target in a 44-pixel row,
   so a press beside it opened the section — the «?» takes the whole height of the row (`CollapsibleSection`, a browser test).
   «Маркетплейсы» on the phone's strip was cut (71 px in 57 px at 390 × 844); the maintainer chose «Площадки» (2026-12-02,
   register item 21), and the strip's browser test now fails on any cut label.
10. **The account card draws the notes of a missing category without a heading «Товары и остатки»** (plan, section G): a
   heading would need the wyo server to tell which notes are about stock; the notes themselves say what is not shown.
11. **Not documented, the cautious choice taken, checked on the first real accounts (register item 45):** whether Wildberries
   leaves out a size without a record or answers 0; whether «Контент» alone opens Wildberries' warehouses report; which Ozon role
   opens each new method, and how the end of `/v3/product/list` is shown; which of Яндекс Маркет's kinds an FBS warehouse returns,
   whether `getPagedWarehouses` lists warehouses without a group, which warehouse's number `getStocks` carries for a group.
12. **The Mac mini's gate found three things the local runs had not run** (2026-12-02): two interface tests of
   `StockPlaceList` and `StockProductTable` passed their list of marketplaces as a read-only list (`as const`), which the type
   check refuses — the tests pass a plain list now; the test kit's test counted the engine's 5 jobs, written before this plan
   added the catalogue and the stock — it now names all 7 jobs in order; the made-up Ozon day of the exchange listed the
   readings Ozon may be asked without this plan's four (the catalogue, the stock of the seller's and of Ozon's warehouses, Ozon's
   warehouse names) — they are on its list now, and every writing call still fails it. Three new files were under the floor of 84 %
   of their statements tested: the Ozon adapter's `stock.go` (76.8 %) and `products.go` (79.3 %) and the fake Яндекс Маркет's
   `control_stock.go` (83.8 %). The tests added prove what those lines do: a method Ozon refuses for the key's role reads nothing
   and is no error, for each stock reading and for the catalogue; a key Ozon deactivated ends each reading in Ozon's refusal, not in
   an empty stock or catalogue; a warehouse number that is not a number and a catalogue mark the adapter never gave are refused
   before Ozon is asked; a product removed from the fake Яндекс Маркет leaves every warehouse, an empty list of numbers takes a
   record away, and the control of Яндекс Маркет's own warehouses refuses what it cannot set. Now 87.8 %, 86.6 % and 93.8 %.
13. **The pull request's secret scan found one line it took for a key** (2026-12-02): a line of the compressed API description
   that the generator embeds in `internal/httpapi/gen/server.gen.go` follows a line ending in «OApiVtt», and gitleaks' rule of
   generic keys read it as an API key. It is no secret: `.gitleaks.toml` now allows that exact value with its reason, as it allows
   the same kind of line of `internal/fulfilment/fcapi/fcapi.gen.go`. The value changes when `api/wyo.yaml` changes.

## Rule R1

The check of rule R1 ran before the push over every tracked file and every commit message not yet on `origin/main`, and found nothing.
