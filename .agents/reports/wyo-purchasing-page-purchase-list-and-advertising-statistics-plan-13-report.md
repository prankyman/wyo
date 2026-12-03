# Plan 13 report — the page «Закупка», the purchase list and the advertising statistics

Plan: `.agents/plans/wyo-purchasing-page-sales-speed-days-of-stock-what-to-buy-and-when-the-purchase-list-file-and-advertising-statistics.md`.
Branch `feat/purchasing-page-and-the-purchase-list`, one commit, pull request #24.

## Status

Done: every section of the plan (Stage 0 and A to L), with the deviations listed below. Register item 53 (the advertising statistics)
is closed by this plan; item 2 records the merge; the plan's «Not in this plan» items without an entry became items 57 and 58. Not
done here, by the plan's own words: «В пути» shows «—» until Plan 14 reads the goods on their way; the checks with the first real
accounts are register item 55.

## What was built

- **The daily record of stock** (section A; migration `0013_purchase.sql`, table `stock_days`): the stock job writes, in the same
  transaction as the stock it read, each marketplace product's units «Доступно» for today in the owner's time zone; the night job
  `stock.days.prune` keeps 61 days. A day is without stock only when every product of it was named with 0 available; a day not known
  counts as a day with stock.
- **The counting** (sections B, E, F; `internal/purchase/count.go`): one speed function (units of the period's order lines less the
  cancelled ones, over the days with stock), one purchase function (Хватит на, Заказать до, Купить rounded up to «Кратность»), the
  states and the red rule (below). Whole numbers only.
- **One real warehouse** (section C; `internal/stock/views.go`, tables `real_warehouses` and `real_warehouse_places`): seller's
  warehouses of several marketplaces joined under one name and counted once, by the largest number, on «Остатки», «Закупка» and the
  panel's places.
- **The owner's numbers** (section D): purchase settings per product and by default («Настройки» → «Закупка»), «На моём складе» with
  the day it was typed, «Заказано у поставщика» with «Заказал», «Пришло» (optionally added to «На моём складе») and «Удалить», and one
  file of purchase values (`ProductValuesFile`, the component that the cost-price file became).
- **The page «Закупка»** (section G): chips of the states with counts, a filter by supplier and text, the list (a card per product at
  390), a product's panel with every number and how it was counted, the places with «Раньше всего кончится», «Список закупки» as CSV
  or Excel, «Отметить всё как заказанное». It is the fifth tab of the phone strip; «Настройки» moved to «Ещё».
- **The bell and «Обзор»** (section H): `purchase.due` («Пора заказать N товаров», red when one is red) and `purchase.late` («Срок
  поставки прошёл у N заказов поставщику»); the card «Закупка» on «Обзор».
- **The advertising statistics** (section I, register item 53): shows, clicks, additions to the cart, orders and their sum as each
  marketplace gives them (Wildberries' `fullstats`, Ozon's `products/sku`, Яндекс Маркет's three statistics reports at one generation
  in 2 minutes), in table `advertising_stats`; «Прибыль» shows them with CTR, ДРР and «Доля рекламы в выручке», and «маркетплейс не
  даёт этих данных» where a marketplace gives none; a card of several sizes is counted whole and says so. Each marketplace now names
  the key categories its advertising needs (`AdvertisingOf.Categories`), so the note of a missing category is right for Яндекс Маркет too.
- **Plan 12's leftovers** (section J): the README's Ozon count, `docs/yandex.md` formatted, the made-up day counting each account of a
  job as a party (`daykit.Day.Fork`, with its test), the dated notes in the smoke reports of Plans 11 and 12, `MONEY_RUN_TIMEOUT_MS`
  for the browser tests that read the money of three marketplaces.
- **Documents:** README section 13 «Закупка» (sections 13–18 became 14–19), «Остатки» and «Прибыль» extended, the Яндекс Маркет table
  of requests now eighteen; `docs/purchase.md` (new); `docs/development.md`; the constitution 1.15.0 with principle XV «Закупка» and its
  tests; the smoke skill's step 12.

## Components

Created, each with its own test file: `purchase/PurchaseStateBadge`, `PurchaseTable`, `PurchaseDetails`, `PurchasePlaces`,
`PurchaseSettingsForm`, `MyStockForm`, `SupplierOrderForm`, `SupplierOrderItem`, `SupplierOrderList`, `PurchaseListFile`;
`stock/RealWarehouseSection`, `RealWarehouseForm`, `RealWarehouseItem`, `StockRealNumbers`; `overview/PurchaseOverviewCard`;
`profit/AdvertisingStatsFacts`; `files/ProductValuesFile` — the cost-price file turned into one component for both files of
per-product values, its test moved with it.

Reused from the library: `DataList`, `StatusBadgeWithHelp`, `CollapsibleSection`, `DisclosureForm`, `SectionForm`, `RowDetailsPanel`,
`ConfirmationModal`, `FileFormatButtons`, `FilePicker`, `FactList`, `Tabs`, `FilterSection`, `Pagination`, `NoteBox`, `EmptyState`,
`Stack` and the form controls; `buildSpreadsheet` for the Excel file.

## Deviations from the plan

1. **The red mark of «Пора заказать».** The plan said «stop when Заказать до is today», which every `due` product is, so it could never
   be orange. The maintainer's answer before the first edit (2026-12-03): red when «Всего с заказанным» ÷ «Продаж в день» < «Срок
   поставки» — the stock runs out before a delivery ordered today arrives —, orange otherwise. Built so, in the badge, the bell and
   `docs/purchase.md`.
2. **The hour test of rule R5** (`TestAnHourAtFullLoadOf500YandexMarketOrdersNeverExceedsItsLimits`) was not widened: the statistics
   reports are read once a day, after 10:00, never within an hour of load; the day test
   (`TestADayOfYandexMarketStatisticsAndItsMoneyReportAsksOneGenerationEveryTwoMinutes`) proves the spacing.
3. **Tests written beside the code, not seen red first**: the API tests of «Закупка» and the owner's numbers, some statistics tests of
   the adapters and `internal/sales/campaign_stats_test.go`. The tests added later for coverage (the refusals of the API and of the
   owner's numbers, `internal/purchase/service_test.go`) test code that already worked.
4. **An expected text changed with the text**: `AccountCard.svelte.test.ts` expected «wyo ещё читает прошлые месяцы»; the text became
   «…прошлые дни — так далеко назад, как их отдаёт маркетплейс», because the statistics are read by days. Two exact descriptions
   learned the new field `categories` (`internal/marketplace/wildberries/advertising_test.go`, `internal/httpapi/marketplaces_test.go`).
5. **A tab «Все»** on «Закупка» beside the states: the list without a state (every state but «Не закупаю») needed a name.

## Found while implementing

1. The README's Яндекс Маркет table lacked the money report requests of Plan 11; it now lists all eighteen.
2. The interface had one fixed list of the categories advertising needs (Wildberries' «Продвижение»); with Яндекс Маркет reading its
   statistics with the access «Просмотр финансовой информации и отчётности», the note was wrong for it. Each adapter now names its own categories.
3. «Прибыль» judged the advertising categories from the account's reading instead of the profit answer's; fixed, with a test.
4. A browser test made its orders before the account was added, so the wyo server read only some of them: Wildberries' order list is
   asked for the rows changed after the account was added. The test now makes them afterwards; no assertion changed.
5. The first Mac run (of 11bfe07) stopped at the type check: 18 errors in `ProductValuesFile.svelte.test.ts`, all one cause —
   the component is generic over its file's row, `render` cannot infer the row from the props, and the config's `save(rows)` did not
   fit a row of `unknown`. Each `render` now names the row type, as `RowDetailsPanel.svelte.test.ts` does; nothing the test checks
   changed.
6. The second Mac run stopped at `TestEveryPlanReportListsWhatWasFoundWhileImplementing`: the smoke report had «Defects» where every
   report needs «Found while implementing». The section was renamed.
7. The third Mac run stopped at the coverage floor of each file: `internal/sync/stock.go` at 83.97 % (110 of 131), because writing
   the day of the record split one tested statement into a check whose failure branch had no test. The new test
   `TestAWriteOfTheStockTheDatabaseRefusesKeepsNoDayOfTheRecord` makes the database refuse the write of the marketplace's own
   warehouses: the reading is a failure, and neither their stock nor the day is kept (84.73 %). Its first version also expected the
   seller's warehouses to keep nothing; that was wrong about the program — they are written in a step of their own before the own
   warehouses, as since Plan 9 —, and the test now says exactly that.

## Tests

- Go: new packages `internal/purchase` (counting, the list, the day record, the owner's numbers, the file, the service), the store's
  purchase tables, the API of «Закупка» and of the real warehouses, the statistics of the three adapters and their fakes, the made-up
  day's parties. Every new file is above the 84 % coverage floor of each file.
- The wyo interface: the components above, the page, the menu, «Настройки», the validation of the forms.
- Browser: `e2e/specs/purchase.spec.ts` (6 tests) and one test in `e2e/specs/settings.spec.ts`; the screen sweep has `/purchase`.
- The whole run on the Mac mini (`pnpm remote:gate`, run 20261203-130820 of f4e8fa7, the fourth; the three before are «Found while
  implementing» 5–7): PASSED in 798 s — the commit messages; `pnpm precommit` with 2735 interface tests in 322 files, every Go package,
  the Go coverage 93.2 % of 25 883 statements in 367 files with every file at 84 % or more, the interface's 96.84 %; 184 browser tests;
  the memory measurement.
- The smoke test: passed, 24 steps at 390 and 1280 and the bell
  (`.agents/reports/wyo-purchasing-page-sales-speed-days-of-stock-what-to-buy-and-when-the-purchase-list-file-and-advertising-statistics-smoke-test-report.md`).

## Rules R1, R3, R4 and the secret scan

- **R1**: the 13 words of the maintainer's list searched in every tracked and new file and in the commit message before the push:
  nothing found.
- **R3 and R4**: the Go tests of section K pass; the smoke test saw the browser call only the wyo server, the fakes receive only
  readings and the fake fulfilment centre nothing, and no key in the page or the accounts' answer.
- **Secret scan**: `gitleaks detect --redact --config .gitleaks.toml --log-opts origin/main..HEAD` — no leaks found.
