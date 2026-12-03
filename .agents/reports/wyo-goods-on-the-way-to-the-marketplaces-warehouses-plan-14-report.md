# Plan 14 report — «В пути»: the goods on their way to the marketplaces' own warehouses

Plan: `.agents/plans/wyo-goods-on-the-way-to-the-marketplaces-warehouses-read-from-wildberries-ozon-and-yandex-market-for-the-purchase-list.md`.
Research: `.agents/research/marketplaces-supplies-on-the-way-official-documents-check-2026-12-03.md` (parts W, O and Y).
Branch `feat/goods-on-the-way-to-the-marketplaces-warehouses`, one commit, pull request #25.

## Status

Done: every section of the plan (Stage 0 and A to H), with the deviations listed below, and what Plan 13 left for this plan (the
texts of «В пути» that said it comes in a later version: the details' value, the column's «?», the README's «13. Закупка»,
`docs/purchase.md`). Register item 2 (Stages 3 and 4) is closed: **Stage 4 is complete**. Item 56 holds the checks with the first real
accounts, with this plan's own findings added; the plan's «Not in this plan» readings became item 59. Not done here, by the plan's own
words: the checks with real accounts (item 56), which start after the release.

## What was built

- **The contract's part `supplies.read`** (section A; `internal/marketplace/supplies.go`): `SuppliesReader.Deliveries` gives a
  marketplace's deliveries to its own warehouses with their units, each with a mark that changes with it, so that a delivery whose
  mark did not move is given `Unchanged` and not read again; `Description.OnTheWayInStock` for a marketplace that gives the units on
  the way as numbers of its stock (Ozon); `Description.OnTheWayCategory`, the key category that opens them. The contract suite
  (`internal/marketplace/contracttest/supplies.go`) and the architecture test that no method making, changing or cancelling a delivery
  is generated (`internal/archtest/supplies_test.go`).
- **The one rule** (`internal/stock/ontheway.go`, `stock.OnTheWay`): a delivery's units count as on the way only between leaving the
  seller and being accepted; a planned delivery is shown and not counted; a delivery 30 days past its day stops counting and is
  marked «Давно в пути». `stock.WithDeliveries` adds the units on the way to the row of the marketplace's own warehouse on «Остатки».
- **Wildberries** (section B; `internal/marketplace/wildberries/supplies.go`, `wbapi/supplies` generated from `07-orders-fbw.yaml`):
  the list of deliveries by states and pages, the details and the goods only of a changed delivery, `quantity − readyForSaleQuantity`
  on the way, a virtual delivery left out, an order not yet a delivery (status 1) numbered by its `preorderID`; the limit group
  «supplies» (one request every 2 seconds, 10 at once).
- **Ozon** (section C; `internal/marketplace/ozon/ontheway.go`): `/v1/analytics/stocks` read with the stock of Ozon's own warehouses,
  100 SKUs a request: `transit_stock_count` on the way, `requested_stock_count` planned, `inbound_replenishment` not counted, and —
  found by the smoke test — `available_stock_count` as the warehouse's «Доступно» (below, «Found while implementing» 1).
- **Яндекс Маркет** (section D; `internal/marketplace/yandex/supplies.go`): the supply requests of the shops of FBY and LaaS and their
  items, `SUPPLY` only, `planCount − factCount` on the way, a multi-supply's parent and children counted once, a `PICKUP_POINT` left
  out; the limit groups of the two methods (one request every 3.8 seconds, 50 at once: at most 997 an hour).
- **The fakes**: Wildberries' deliveries with their states and goods, Ozon's analytics of stock, Яндекс Маркет's requests and items,
  each with control calls that move a delivery from state to state (`docs/development.md`).
- **The data** (migration `0014_supplies_on_the_way.sql`): tables `deliveries` and `delivery_units`, and the columns `on_the_way` and
  `planned` of `marketplace_stock`; the upgrade test from the snapshot of release 0.0.19 (`internal/store/testdata/0013.db`).
- **The engine** (section E): the job `supplies` every 30 minutes; «Обновить» on «Остатки» reads products, stock, then the goods on
  their way; an unknown state is written to the request journal as `unknown_state`.
- **The wyo server's own API**: `GET /api/v1/purchase` and `/purchase/products/{id}` give «В пути», the planned units, the deliveries
  long on their way, the hidden accounts and the deliveries; `GET /api/v1/stock/products` gives the units on the way per place.
- **The owner's view** (section F): «В пути» on «Закупка» filled («не видно» where a key hides it, with the reason, never 0); a row's
  panel lists the deliveries with their badges («Едет — считается в «В пути»», «Запланировано — не считается», «Давно в пути —
  проверьте в кабинете маркетплейса»; Ozon's row «По данным остатков маркетплейса»); «Остатки» → «По товарам» shows «Едет на этот
  склад» and «В заявках на поставку»; the bell's information «N поставок давно в пути»; the notes of the three cards.
- **Documents**: README (the Wildberries category «Поставки», Ozon's analytics, the Яндекс Маркет level, «13. Закупка» with «В пути»,
  the table of numbers), `docs/purchase.md`, `docs/wildberries.md`, `docs/ozon.md`, `docs/yandex.md`, `docs/development.md`; the
  constitution 1.16.0 (principle XIII widened, principle X lists `supplies.read`); the smoke skill's step 13.

## Components

Created: `purchase/DeliveryList` (the deliveries of a product — marketplace and account, number, state, warehouse, day, units, the
badge; names no marketplace), with its own test. Shared functions: `onTheWayText` (`purchase-words.ts`), used by the table and its
cards; `ON_THE_WAY` of `stock-numbers.ts`, the two numbers on the way of a place.

Reused: Plan 13's `PurchaseTable` and `PurchaseDetails`, Plan 9's `StockProductTable` and `StockNumbers`, `AccountCard`'s notes,
`NoteBox`, `StatusBadgeWithHelp`, `FactList`, `HeadingWithHelp`, `RowDetailsPanel`; in Go the one caller, budget, journal, gate,
contract suite and the token's and levels' checks.

## Deviations from the plan

1. **Ozon's «Доступно» from the analytics of stock** — not in the plan; found by the smoke test and fixed here («Found while
   implementing» 1). Plan 9's test of Ozon's stock method (`TestOzonsOwnStockIsAskedForTheCataloguesSKUsInPartsOfAThousandAndGivesTotalAndReservedNeverAvailable`)
   now reads that method alone, through a key whose methods leave the analytics out: its point — the stock method gives no free number —
   holds; the numbers joined from the analytics are proved by the analytics test.
2. **Browser tests**: two tests in `e2e/specs/purchase.spec.ts` walk the flows with Wildberries' deliveries (on the way, planned, long
   on their way, a token without «Поставки», «Остатки», the bell). Ozon's and Яндекс Маркет's readings are proved by their adapters'
   tests against the fakes, by `TestNoDeliveryIsCreatedOrChangedOnAnyMarketplace` with all three, and by the smoke test; the screens
   are the same components for every marketplace, walked once per flow.
3. **Expected values that changed with the program**: «В пути» shows 0 where it showed «—» (`PurchaseTable.svelte.test.ts`,
   `PurchaseDetails.svelte.test.ts`), the column's «?» gives the plan's example in place of «появится в следующем выпуске wyo»; the
   tests that list the tables of the store, the categories a key may lack and the hosts of the adapters gained the new names, as the
   plan's rule 2 asks.
4. **Tests not seen red first**: the R3 test, the widened canaries and the widened hour tests are tests of a property the new code
   already kept, so they were green at once; two engine tests were written beside the code. Every other new test was seen to fail
   first (some only by not compiling before the code existed).
5. **The migration's comment** named a marketplace, which the architecture test of rule R6 refuses; migration 0014 is not released,
   so its comment was reworded and its line in `internal/store/migrations.sum` rewritten.

## Found while implementing

1. **Ozon's own warehouses counted nothing in «Есть сейчас»** (the smoke test). Ozon's stock method of its own warehouses gives no free
   number, so «Доступно» stayed empty and a product kept only at Ozon's warehouses came out «Пора заказать» too early. The analytics
   this plan reads gives `available_stock_count` («Доступно к продаже», research section 3.1). Fixed: the Ozon adapter puts it into the
   warehouse's «Доступно»; the card's note of the missing analytics, `docs/ozon.md`, `docs/purchase.md` and the README say so; a key
   without the analytics keeps it empty. Whether it matches the cabinet during an acceptance: register item 56.
2. **«не видно … (посчитано wyo)»** (the smoke test): the panel marked «не видно» as a number wyo counted. Fixed, test first.
3. **Wildberries' description file** of the day equals the live copy of 2026-12-02 (sha256 `b6f09707…`); against the committed copy of
   2026-11-17 it only adds `required` lists and the field `correctedQuantity` («Количество товара по Акту корректировки, которое не
   входит в acceptedQuantity»). The formula `quantity − readyForSaleQuantity` does not use it; the file was committed with its row in
   `api/wildberries/README.md`.
4. **Яндекс Маркет's generated types**: the new methods' types made the generator rename some existing enum constants (it prefixes a
   name when two values collide); the call sites follow the new names.
5. **`docs/ozon.md` said «Четыре запроса»** while its table had five; it now counts six with the analytics.
6. **Checks left to the real accounts** (register item 56): Wildberries — a delivery's `nmID` and `techSize` are not compared with the
   catalogue's, and a delivery that answers 404 between the list and its details is left out of that reading; Ozon — the analytics and
   the stock are matched by `warehouse_id`, which the documents do not state as one numbering, and a key that does not open Ozon's
   warehouses' stock (`stock_fbo`) reads no goods on the way either; Яндекс Маркет — a state the list is not asked for never reaches
   wyo, so an unknown state shows only if Яндекс Маркет ignores the filter; a request to an `XDOC` target is counted; a request seen
   under two shops of one cabinet would be given twice.
7. **The R3 test** first matched no call of the fake Ozon: Ozon's routes name no host. The test's lookup now takes the host it was
   given when a route names none.
8. **Яндекс Маркет's hour test**: the new assertion first expected 60 minutes of readings; the loop runs 59, because its first minute
   reads the 500 orders, as the test's own comment says. The assertion now counts the minutes the loop ran.
9. **A browser test of two shops of one seller took 24.9 s**: one seller's accounts share the seller's limits (Plan 12), so the second
   shop's readings waited. The second shop now has a seller of its own (`setUpFake` takes `seller`): 4.8 s; no assertion changed.
10. **`DeliveryList`'s test** first expected the day as «01.12.2026»; the project's one formatter writes «01 дек. 2026 г.», and the
    test now expects that.
11. **The first Mac run** (20261203-143629 of ae7d82e) stopped at
    `TestAMadeUpDayOfOzonAndWildberriesOrdersWithExternalApiEmptySendsNothingToTheFulfilmentCentreAndOzonOnlyReadings`
    (`internal/exchange/ozon_alone_test.go`): it lists exactly the readings the fake Ozon may receive while the connection to a
    fulfilment centre is off, and the new reading `POST /v1/analytics/stocks` was not in the list. The list gained it, as the plan's
    rule 2 asks of every exact list; the test still refuses any call that is not a listed reading and any writing call. It was not run
    locally before the commit: the package takes 340 s on the Mac.
12. **The table of «Закупка» at 1280 scrolls sideways** (Plan 13's eleven columns in 1 000 px; this plan adds none). Noted in the smoke
    report, not changed.

## Tests

- Go: the contract suite and each adapter against its fake; the rule (`internal/stock`); «В пути» in the purchase count
  (`internal/purchase/ontheway_test.go`); the store's deliveries and the upgrade from 0.0.19; the job; the API; the fakes' control
  calls. The coverage of each new Go file is 84 % or more (from 84.7 % for `internal/sync/stock.go` to 100 % for
  `internal/stock/ontheway.go`).
- The interface: `DeliveryList` (6 tests), `PurchaseDetails` (16), `PurchaseTable`, `purchase-words`, `StockNumbers`, the notices' lines,
  the message bundles.
- Browser: `e2e/specs/purchase.spec.ts`, 8 tests, two of them new.
- The smoke test: passed, 88 checks in two parts at 390 × 844 and 1280 × 800
  (`.agents/reports/wyo-goods-on-the-way-to-the-marketplaces-warehouses-smoke-test-report.md`).
- The whole run on the Mac mini (`pnpm remote:gate`): see «The gate» below.

## Rules R1, R3, R4, R5 and the secret scan

- **R3**: `TestNoDeliveryIsCreatedOrChangedOnAnyMarketplace` (`internal/server/supplies_readonly_wyotest_test.go`) — every call the
  three fakes received is a declared route that does not write; the smoke test's call logs hold no `PUT`, `PATCH` or `DELETE`.
- **R4**: the three canaries read the new readings with the canary key, and it appears nowhere.
- **R5**: Wildberries' hour test reads the deliveries every 6 seconds (1 800 requests in the hour) within the group's limit; Ozon's hour
  test counts `/v1/analytics/stocks`; Яндекс Маркет's hour test stays at or under 1 000 requests of the supply requests.

## The gate

- **The whole run on the Mac mini** (`pnpm remote:gate`, run 20261203-144759 of 71192af, the second; the first is «Found while
  implementing» 11): PASSED in 840 s — the commit messages; `pnpm precommit` with 2 746 interface tests in 323 files, every Go package,
  the Go coverage 93.3 % of 27 013 statements in 381 files with every file at 84 % or more; 186 browser tests; the memory measurement.
  The commit amended afterwards changed only this report.
- **Secret scan**: `gitleaks detect --redact --config .gitleaks.toml --log-opts origin/main..HEAD` — no leaks found.
- **Rule R1**: the 13 entries of the maintainer's list (the words, the owner's name and e-mail address) searched in every tracked file
  and in the commit message before the push: nothing found.
