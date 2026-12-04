# Plan 15 report — Мегамаркет: the token, DBS and C&C orders, shops, products, stock and the fake Мегамаркет

Plan: `.agents/plans/wyo-megamarket-key-adapter-dbs-and-click-and-collect-orders-products-stock-fake-megamarket.md`.
Research: `.agents/research/megamarket-official-documents-check-2026-12-04.md`.
Branch `feat/megamarket-accounts-orders-stock`, one commit, pull request #26.

**Done:** every stage of the plan, the smoke test and the whole gate on the Mac mini. **Not Done:** nothing in this plan. The checks
on a real Мегамаркет cabinet wait for the maintainer (register item 60).

## What was built

- **The token.** «Маркетплейсы» adds a Мегамаркет account with one token.
  - Spaces and line breaks at the two ends are removed; one inside the token refuses it.
  - The check reads one card (`card/get`), one order (`order/search`) and the shops (`store/find`, the ones that work and the
    switched-off ones).
  - A `401` of either of the first two refuses the token with Мегамаркет's words. A `403` of the shop list only notes that the shops are
    not listed.
  - The token travels in the header `X-Merchant-Token` for the methods of products, stock and shops, and in the body field `data.token`
    for the two order methods (`Route.KeyField`, set by the one caller), and nowhere else.
- **The adapter only reads**, six methods: `order/search`, `order/get`, `store/find`, `card/get`, `card/getAttributes`, `stock/get`.
  `internal/archtest` proves that no method writing to Мегамаркет is generated.
- **Two new schemes of the connector**, `dbs` and `pickup`, each counted with the seller's own warehouses (`Base()` is `fbs`).
  - A DBS shipment (through CDEK too) and a C&C shipment are read with their states and deadlines.
  - A shipment of another scheme (`DELIVERY_BY_GOODS`) is left out though Мегамаркет gives it.
  - A shipment's lots are grouped into lines, its delivery lot dropped, a cancelled lot kept as cancelled.
  - No buyer's data is kept.
- **Learned warehouses.** Мегамаркет gives no list of warehouses, so a warehouse is learned from the first order that names it. It is
  kept with the moment of that order (`marketplace_warehouses.from_order`) through the daily reading of warehouses. A C&C order's place
  is joined to its shop.
- **Stock** is read per learned place (`stock/get`): «Доступно» from `remainQuantity`, «передано продавцом» from `sourceQuantity`.
  A place whose stock Мегамаркет refuses (a shop's) says «Мегамаркет не отдаёт остатки этого магазина», never 0. A blocked card shows
  «Карточка заблокирована».
- **Products** by pages of 100 (`card/get`), with their names, brands and barcodes (`card/getAttributes`).
- **The budget:** a cautious limit of one request a second, one at a time. An hour at full load (500 shipments, 2 000 products, 5
  places) needs 279 requests of the 3 600 allowed, with no refusal for too many requests.
- **The fake Мегамаркет** (`internal/fakes/megamarket`) answers the six methods with its own limit, faults and control calls
  (`setup`, `shipments`, `shipments/status`, `stock`, `calls`).
- **The interface:**
  - the mark of Мегамаркет (`rose`);
  - the two schemes' names, «?» and filter on «Заказы»;
  - the account card's notes: the two schemes, the warehouses learned from orders, and that sales, financial reports and advertising
    are not read;
  - «Склады, которые wyo узнал из заказов» on the card; a shop that waits for its first order to get stock;
  - the shop's place on «Остатки»; the blocked card's badge.
- **Documents:**
  - `README.md` section 10, «Подключение Мегамаркета» (old sections 10–19 became 11–20; all 113 references to a section checked);
  - `docs/megamarket.md`;
  - `api/megamarket/README.md`;
  - `docs/development.md`;
  - the constitution 1.17.0 (principles VI, X, XI, XIII);
  - the `smoke-testing` skill is unchanged: the smoke test followed the plan's own steps.

**Migration `0015_megamarket`:**

- `marketplace_warehouses.from_order`;
- `marketplace_shops.inactive` and `.address`;
- `marketplace_accounts.last_refusal_words`;
- `marketplace_products.state`;
- `marketplace_stock_reads.not_given`;
- `orders.scheme_name` remade to allow `dbs` and `pickup`.

The database of release 0.0.20 was written first (`internal/store/testdata/0014.db`), and the upgrade test runs from it.

## Components

- **Created:**
  - `LearnedWarehouseList`: the card's list of learned warehouses.
  - `StockProductCell`: a product's name, article, barcode and state badge. «Остатки» drew it in two tables, `StockTable` and
    `StockProductTable`; both now use this one component.
- **Reused:** `AccountCard` and its notes, the key form of «Маркетплейсы», `MarketplaceMark`, `ShopList`, `SchemeBadge`, the lists and
  filters of «Заказы», `StockPlaceCard`, `StockProductTable`, `StockTable`, `NoteBox`, `StatusBadgeWithHelp`, `FactList`. In Go: the one
  caller, budget, journal, contract suite and `stock.Match`.
- **Copies turned into one function:**
  - `fakekit.WithoutHost` and `fakekit.LimitInFlight`, now used by the fake Ozon, the fake Ozon advertising cabinet, the fake Яндекс
    Маркет and the fake Мегамаркет;
  - `fakeControl` and `fakeCalls` of the browser tests, used by all four fake marketplaces' helpers;
  - `addMarketplaceAccountThroughApi`, under the three older helpers;
  - one journal check `theReadingsAreInTheJournal` for the four canaries (the tests that a key never leaks).

## Deviations from the plan

- **Two components were created where the plan said none:** `LearnedWarehouseList` for the new list, and `StockProductCell`, which
  removed a copy.
- **Migration 0015 holds more than the plan named.** The plan named only `from_order` and said «the schemes are text already; nothing
  else changes». The scheme column had a CHECK that refused `dbs` and `pickup` (see below). The shops' state and address, the
  refusal's words, the product's state and the place not given are what the card and «Остатки» show.
- **`internal/specfix` reads no YAML.** The reader of YAML files, made with the maintainer's yes for Мегамаркет's FBO file, was removed
  with that file: none of the three committed files needs a correction.
- **Every test's database is now a copy** (the maintainer's decision, 2026-12-04: «(a)», «Implement faster test databases here and
  now»), made because the first gate failed on time; see «Found while implementing». New: `store.CreateFrom`; `storekit` makes the
  migrated copy once per test process.
- **The snapshot command:** the plan's `-snapshot=14` writes `testdata/14.db`; the files are named with four digits, so
  `-snapshot=0014` was used and the stray file deleted.

## Premise 5 — every place that branches on an order's scheme

Each was checked for `dbs` and `pickup`, stored as the scheme `fbs` with the scheme name `dbs` or `pickup`, the way `express` already is.

- **Go:**
  - `internal/marketplace/model.go` `Base()`;
  - `internal/sync/intake.go`: `storedOrder` (the scheme name), `takeStates` (the open orders of `fbs` include them), the FBO feed rows;
  - `internal/httpapi/orders.go` `schemeOf` (the scheme name first), and the FBO-only branch;
  - `internal/exchange/send.go` and `views.go`, which serve the connection to a fulfilment centre, switched off;
  - `internal/purchase/list.go`, where only `fbo` counts as the marketplace's own;
  - `internal/marketplace/contracttest`: `changes.go` checks `Base()`; `contracttest.go` compared `Scheme == fbs` exactly and was
    widened to `Base()`.
- **SQL:** `exchange.sql` (the fulfilment centre, off); `orders.sql`: the open orders by scheme, the filter by scheme or scheme name,
  the `fbs` counts; `purchase.sql`.
- **Interface:** `SchemeBadge`; `scheme.ts` `sellerPacks` (true only for `fbs` and `express`: the seller does not pack a DBS or C&C
  order for a marketplace's courier); `WarehouseCell` and `OrderDetails` through it; `ORDER_SCHEMES` of the list filters; the filter's
  options on «Заказы»; `ShopList`; the texts `orders.scheme.*`.

## Found while implementing

- **The first Mac gate failed on time** (run `20261204-081134`, commit `872c858`):
  - The Go test package `internal/httpapi` hit Go's 10-minute limit for one package; it was cut off at 602 seconds, inside
    `TestWalkEveryPathWithEveryMethod`. That test sends every method to each of the API's 63 addresses, 567 sub-tests, each with
    a database of its own.
  - The package had taken 499–509 seconds on Plan 14's runs (2026-12-03) and 230 seconds on 2026-11-20.
  - Migration 0015 adds 0.63 seconds to each new test database under the race detector. SQLite re-reads the whole schema on every
    change: an added column costs about 35 ms, and remaking the scheme column 342 ms. A new test database took 2.47 seconds in all,
    about nine tenths of a walk sub-test's preparation. Every package that opens test databases ran 18–36 % slower than on Plan
    14's run.
  - **The fix:** each test database is now a copy of one migrated once per test process (`store.CreateFrom`,
    `internal/testkit/storekit`). The copy is opened as any database is, so every migration's checksum is still compared, and it
    still reports itself as new. The migrated copy is made in a temporary folder that is removed before the kit uses it. No test's
    checks changed. Locally the walk test went down to 69 seconds for its 567 sub-tests, and `internal/settings` to 4.6 seconds (34
    seconds on the Mac before).
- **No Мегамаркет order could be stored.** Migration `0007` (released) allows the scheme name to be only `''`, `express` or `fby`, so
  every `dbs` and `pickup` order was refused when written, and no warehouse was learned and no stock read. A store test failed with
  exactly that error first. The fix is in the unreleased `0015`: it remakes that one column. SQLite cannot change a CHECK
  (https://www.sqlite.org/lang_altertable.html), and remaking the whole orders table would have deleted the order lines through
  «delete with the order».
- **The order answers were read wrongly in two cases:**
  - The generated client leaves the answer unread when its Content-Type does not name JSON, so `order/search` and `order/get` are now
    read from their bodies.
  - An answer to `order/get` that is not JSON was taken for Мегамаркет's refusal; it is now a failure, which never quotes the answer.
  - A `200` with `success: 0` is the refusal `get_refused`.
- **Adding a Мегамаркет account takes about 5 seconds** (5 013 ms measured): four requests one second apart within the cautious limit.
  The browser test now waits up to 15 seconds for that answer.
- **An answer `408` is not repeated at once**, because the one caller repeats only 5xx answers; the next reading asks again. Register
  item 60 checks it on a real cabinet.
- **The order of the first readings is not fixed:** on the first tick the orders and the stock may run in either order, so a warehouse
  learned from an order gets its stock at the next reading of the stock.
- **The account card's refusal texts.** On `main` the card passed only the status to a refusal's text, so a text that quotes the
  marketplace's words (`{message}`, `{text}`) would have printed the placeholder itself. Now the words are passed for every marketplace,
  and a text without words uses its `.noWords` twin.
- **The card's three lines had no note.** «Продажи» and «Финансовые отчёты» said «почему, написано ниже» with nothing below, and
  «Реклама» cited the financial reports, which Мегамаркет's API does not give. The card now has the note `account-note-no-sales`, and
  «Реклама» points to it.
- **Wrong advice about spaces in the token.** The token's step and the refusal `key_unreadable` told the owner to remove spaces at the
  ends, which the wyo server already removes; both now speak only of a space or line break inside the token.
- **`docs/development.md`** did not list the fake Ozon advertising cabinet (`ozonperformance/`) among the fakes; it does now.
- **The R1 search** (no fulfilment product named) finds a chance letter sequence inside the compressed, base64-encoded copy of the
  wyo server's API description in `internal/httpapi/gen/server.gen.go`, the file `pnpm generate` writes. `main` has the same kind of
  chance hit twice; this commit has it once. It names nothing.
- **`docs/megamarket.md` is in Russian**, like `docs/yandex.md`, the page beside it.

## Tests

Written first and failing first.

- **Go:** 109 new tests in 42 files:
  - the adapter: 25, with `TestTheAdapterKeepsTheContractAgainstTheFake`;
  - the fake Мегамаркет: 53;
  - `fakekit`: 6;
  - the store: 6, with the upgrade from release 0.0.20;
  - `internal/sync`: 7, with the hour of 500 shipments;
  - `internal/archtest`: 2;
  - the copied test databases: 3 in `internal/store`, 3 in `internal/testkit/storekit`;
  - the canary and the shared tests.
  The adapter's coverage is 92.4 %, every file at least 84 %.
- **Interface:** 34 new tests in 15 files; `readme-policy` and `message-bundles` pass.
- **Browser:** `e2e/specs/megamarket.spec.ts`, 3 tests:
  - the whole flow: account, orders by scheme, states, learned places, stock, blocked card;
  - «Маркетплейсы» swept at every width;
  - the refused token.
  `yandex.spec.ts` and `stock.spec.ts`, whose helpers changed, pass: 17 tests in 2 files.
- **Rules R3, R4 and R5:**
  - R3: the wyo server calls only the fakes, and the fake fulfilment centre receives nothing;
  - R4: the token and the buyer's data reach no log line, journal row, answer or error;
  - R5: every request names the program and carries the key only where its route says.
  These tests were widened to Мегамаркет and pass.
- **Smoke test:** passed, 134 checks
  (`.agents/reports/wyo-megamarket-key-adapter-dbs-and-click-and-collect-orders-products-stock-fake-megamarket-smoke-test-report.md`).

## The rules and the secret scan

- **R1:** searched over the whole tree and the commit message for each word of the maintainer's list. The only hit is the chance
  sequence in `server.gen.go` above, already on `main` in kind. It names nothing.
- **Secret scan:** `gitleaks detect --redact --config .gitleaks.toml --log-opts origin/main..HEAD`: no leaks.
- No `feat!:` and no `BREAKING CHANGE:`.

## The gate

- `pnpm remote:gate` run `20261204-081134` of `872c858`: FAILED in `pnpm precommit` (`internal/httpapi` past Go's 10-minute
  limit; «Found while implementing»).
- `pnpm remote:gate` run `20261204-090619` of `baedb98` (the fix of the test databases): **PASSED in 541 s**. Steps: the commit
  messages; `pnpm precommit` in 411 s; the browser tests in 120 s; the memory measurement in 8 s. On the Mac, `internal/httpapi`
  took 60 s (602 s before, cut off), the three older adapters 15–17 s (228–251 s), `internal/store` 38 s (154 s) and
  `internal/sync` 101 s (263 s).
- The amend after it added only this report's gate section: documents only, so no new run.
- Secret scan: `gitleaks detect --redact --config .gitleaks.toml --log-opts origin/main..HEAD` found no leaks.
