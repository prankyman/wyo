# Plan 10 report — sales and returns read from Wildberries, Ozon and Яндекс Маркет, the prices of orders, the cost price and the page «Прибыль» with preliminary numbers

Plan: `.agents/plans/wyo-sales-returns-order-prices-cost-price-and-the-profit-page-with-preliminary-numbers.md`.
Branch `feat/sales-returns-cost-price-and-the-profit-page`, one commit, pull request #21.

## Status

Done: every section of the plan (A to K).

## What was built

- **The contract:** two new parts, `sales.read` (the quick reading every 30 minutes from the mark, the history a calendar month at a
  time back 12 months, a marketplace's daily reading of its own warehouse's orders) and `sales.named` (the records a notification
  names, read at once) (`internal/marketplace/sales.go`); order lines carry «Цена для покупателя» and «Ваша цена». The one contract
  suite gained their cases (`contracttest/sales.go`), run for the three adapters against their fakes. Money is whole kopecks, read
  from the answer's own text by the one function `adapterkit.Kopecks` / `adapterkit.Money`, never through a floating-point number.
- **Wildberries:** the sales list `GET /api/v1/supplier/sales` (sales «S…» and returns «R…», one unit a row), 90 days back, the
  amounts `priceWithDisc`, `forPay`, `finishedPrice`; an amount Wildberries writes as 0 for up to 24 hours stays empty and marked
  «Wildberries ещё не прислал сумму»; the category «Статистика» opens it, a test token reads no sales; the order prices from the
  new orders (`finalPrice`, `salePrice`) and the orders feed (`finishedPrice`, `priceWithDisc`).
- **Ozon:** `POST /v4/posting/fbs/list` and `/v3/posting/fbo/list` with `financial_data` (price, commission, payout, customer
  price), `POST /v1/returns/list` (`ClientReturn` takes a unit back, the other kinds are refusals before receipt); the FBO postings
  of the last 90 days read again once a day (register item 31), and an older FBO order not in a final state says in its details
  that Ozon no longer reports it; the methods are judged from the key's own method list.
- **Яндекс Маркет:** `getOrdersStats` (`POST /v2/campaigns/{campaignId}/stats/orders`), `getReturns` and `getReturn`; the
  notifications `ORDER_RETURN_CREATED` and `ORDER_RETURN_STATUS_UPDATED` are stored before they are answered and the return is read
  at once (register item 41's returns part); the payout is worked out (revenue less the charges) and marked as wyo's; the order
  prices from `items[].prices` (the buyer's total divided by the units).
- **The engine** (`internal/sync/sales.go`): the quick reading every 30 minutes, the history one window a reading, the daily FBO
  reading, the named reading through the one store-then-kick of `internal/notify`; «Обновить» on «Прибыль» at most once in 5
  minutes, by the one refresher. A window a marketplace refuses ends the history there and the account's card says so in the
  marketplace's words.
- **The database:** migration `0010_sales_cost_prices.sql` (the sales records, the cost prices by key and day, the prices of order
  lines, the records a notification names); the upgrade test runs from the new snapshot `testdata/0009.db` of release 0.0.15.
- **`internal/sales`:** the catalogue of matched products (the one matching rule of Plan 9: barcode, then article), the cost prices
  kept against every key of a product, the rows of a cost-price file, a period's records. **`internal/profit`:** the one profit
  function `Count` — units, revenue, payout, charges by kind, cost, profit, the tax counted once for the business and shared by the
  largest remainder, profit after tax, the flags «preliminary» and «without cost price», and the reason a number is not counted.
- **The wyo server's own API:** `GET /api/v1/profit`, `GET /api/v1/profit/products`, `GET /api/v1/sales`, `POST /api/v1/sales/refresh`,
  `GET` and `PUT /api/v1/cost-prices`, `POST /api/v1/cost-prices/import`, `GET /api/v1/overview/sales`; the settings group `tax`
  (`tax.rate` in hundredths of a percent, `tax.base` «revenue» or «profit»); an order carries its «Вам перечислят» in the list and in
  its details; an account carries how far its sales are read.
- **The wyo interface:** the page «Прибыль» with the period, «Обновить» and the tabs «По маркетплейсам», «По товарам» and «Продажи и
  возвраты»; the cost price typed in a product's row and loaded from an Excel or CSV file; «Прибыль не посчитана» with its reason
  and what to do wherever profit is missing; the card «Продажи за 30 дней» on «Обзор»; the prices and «Вам перечислят» on «Заказы»;
  the section «Налог» on «Настройки»; the line «Продажи» on the account card; the menu (the phone's strip: «Обзор», «Заказы»,
  «Прибыль», «Остатки», «Настройки»; «Маркетплейсы» in «Ещё»).
- **Documents:** README section «12. Прибыль» (the sections after it renumbered), corrected «Подключение Wildberries»
  («Статистика»), «Подключение Ozon» (FBO 90 days), «Подключение Яндекс Маркета» (the return notifications), «Заказы» (prices and
  payout), and the three tables «Что wyo отправляет …»; `docs/wildberries.md`, `docs/ozon.md`, `docs/yandex.md`,
  `docs/development.md`, `docs/library-layout.md`; constitution 1.12.0, principle XIV «Sales and money».

Three places where the work follows the plan's intent in another form: the sales jobs live in the engine (`internal/sync`), which
owns the one caller, the one budget and the account's lock, and `internal/sales` holds the catalogue, the cost prices and the
period's records; the lists of the wyo server's own API are paged by number, 50 a page, as the order list, not by a cursor; the
order's «Вам перечислят» moved from the order's details into the order itself, so the list row shows it too.

## Components

Created, each once with its own test in every state: `src/lib/components/profit/` — `MoneyAmount`, `ProfitFacts`,
`ProfitNotCounted`, `ProfitTotals`, `CostPriceForm`, `CostPriceHistory`, `CostPriceFile`, `ProfitProductTable`,
`ProfitProductDetails`, `SaleKindBadge`, `SalesTable`, `SaleDetails`, `PeriodPicker`, `SalesOverviewCard`;
`src/lib/components/orders/` — `OrderPrices`, `OrderPayout`, `OrderPayoutValue` (the amount both of them draw), `OrderMoneyCell`;
`src/lib/components/settings/` — `TaxSection`, `SettingChoiceField`. Copied from the maintainer's other repository with their tests:
`FilePicker`, `FileFormatButtons` (register item 8). Functions: `marketplaceName` (`src/lib/marketplaces/marketplace-name.ts`, it
replaced six copies), `missingCategoryText` (`src/lib/marketplaces/refusals.ts`, the sentence of a category a key lacks, which the
account card and «Прибыль» both say), `salesCategoriesLacked` (`src/lib/marketplaces/sales-state.ts`), `kopecksToText` (`src/lib/money/kopecks.ts`), `src/lib/money/roubles.ts`, `src/lib/profit/period.ts`, the file
writers, readers and limits (`src/lib/files/`), `salesStateOf` and `historyMonthOf`, `costPriceTable` and `readCostPriceFile`, the
checks of a cost price and a tax rate (`src/lib/validation/`). Reused: `DataList`, `Tabs`, `RowDetailsPanel`, `CollapsibleSection`,
`HelpTooltip`, `GuardedForm`, `Field`, `DateRangeFields`, `RefreshButton` (gained the scope `sales`), `Pagination`, `NoteBox`,
`ProductCell`, `FactList` (an item may carry its own drawing of the value, so money sits inside the one fact list), `DataList` (a custom
first column is now the row's link in the table, as a plain one was). In Go: the one
caller, budget, journal, contract suite and store-then-kick of notifications; the in-memory marketplace of the test kit gained a
selling variant (`memadapter.Selling`, `memadapter.NotifyingSelling`).

## Found while implementing

1. **The maintainer's answer 6 says «in the list and in its details»,** but the plan's section I named only the order's details.
   The list row shows the first product's «Цена для покупателя» and «Вам перечислят» too (`OrderMoneyCell`); «Вам перечислят»
   moved from the order's details into the order itself, so the list gets it without a second call.
2. **The account card's line «Продажи» needs how far the account's sales are read** (not read yet, the months read back, the
   marketplace's refusal of a month). The account's answer carries it now (`Account.sales`); the card says the refusal in the
   marketplace's own words.
3. **The downloaded cost-price file lacked the column «Маркетплейсы»** the plan names (section F) — added. The column «Текущая
   себестоимость, ₽» (today's price) stays: «Себестоимость, ₽» is downloaded empty, so a file loaded back unchanged writes nothing.
4. **Six copies of «a marketplace's name, or its code»** — three new (`ProfitTotals`, `SalesTable`, `SaleDetails`) and three older
   (`MarketplaceMark`, the journal page, the page «Маркетплейсы») — are one function now, `marketplaceName`, used by the file's new
   column too.
5. **The README's tables «Что wyo отправляет …» had not listed Plan 9's catalogue and stock requests,** and their counts («шесть»,
   «семь», «пять») were wrong since Plan 9. They list every request now, the sales ones included: 10, 12 and 12.
6. **`docs/yandex.md` sent readers to README section 12 for the exchange with a fulfilment centre,** hidden since Plan 8a —
   corrected.
7. **The list of a period's products answered nothing without a filter** (`GET /api/v1/profit/products` with no `filter`): found
   by the linter's rule that a switch names every choice; «Проданные за период» is the default now.
8. **The copied `FilePicker` draws the labels of its hidden file boxes,** which the field-label rule forbids; the rule's exception
   is copied from the other repository with its reason.
9. **Found by the browser tests and fixed in the program:** the period strip made the page 102 px wider than a 640 px screen; a
   product's details opened from «Без себестоимости» closed once its price was saved; the «?» of «Продано» on «Обзор» said returns
   were taken off the units, which they are not.
10. **Two tests that compare a whole answer changed with the answer** (no check was loosened): the settings list holds the group
    «Налог» (`TestTheSettingsAreListedByGroupWithTheirLimits`), an added account carries its sales reading
    (`TestAnAddedAccountIsAnsweredWithItsKeysLastFourCharactersOnly`); `OrderPayout`'s test of its waiting and other-currency states
    moved to `OrderPayoutValue`, which draws them now.
11. **Decisions to check on the first real accounts** (register item 46): Wildberries' sales list is read one page a reading (its
    limit is one request a minute); Ozon's amounts are taken as those of one unit; Яндекс Маркет's charges of an order are shared
    among its lines by their revenue, and Яндекс Маркет gives no «Ваша цена» in an order. The fake Яндекс Маркет keeps amounts as
    numbers of single precision, as its description's type says, so the tests use amounts of at most seven digits.
12. **The hour tests of rule R5 take about 93 seconds under the race detector** on this machine (the three marketplaces' sales
    added); the Mac's run stays inside its limit.
13. **Ozon's newer description file** (saved by the maintainer on 2026-12-02) replaced `api/ozon/seller-api.json`, as the research
    `.agents/research/ozon-sales-and-money-check-2026-12-02.md` records; the download's copy under `docs/marketplaces/` is removed.

14. **The Mac gate's type check found four faults** the focused runs cannot see on this machine: the copied `FileFormatButtons`
    named its format type where its type parameter could not see it (the type now lives in `src/lib/files/types.ts`);
    `CostPriceForm` gave the number field a property it does not take; `TaxSection` read the language once without saying so (it
    reads it through `untrack` now, as the form is made once); a test's zip bytes were of a type a `Blob` refuses. Its unit tests
    found two more: `CostPriceFile`'s download test still expected the file without «Маркетплейсы» (the reading tests keep a file
    without it, which the reader accepts by the columns' names); the copied `csv-parse` test's sample text held colour codes, which
    the theme rule forbids outside the theme file — the sample is product data now, with the same delimiters.
15. **The smoke test found four defects, fixed here** (the smoke report,
    `.agents/reports/wyo-sales-returns-order-prices-cost-price-and-the-profit-page-with-preliminary-numbers-smoke-test-report.md`):
    the fake Wildberries' orders feed gave an FBS order its own default prices, not the order's; «По товарам» ran past its box at
    1280 px when a row said why its profit was not counted — the article moved from a column of its own into the product's cell, as
    on «Остатки»; «Прибыль» told an account whose token lacks «Статистика» to press «Обновить продажи», which never reads anything for
    that key — it now says what the key lacks, in the account card's words; the history note ended with a doubled full stop — it
    now says the month as the card does.
16. **Tests changed with the program, none loosened:** `ProfitProductTable`'s test reads the article in the product's cell and the
    row's link around it; `profitProductLines` lost its option to leave the article out, and its test of that option went with it;
    the page's test reads the history month in the card's words; `CostPriceFile`'s download test expects the column
    «Маркетплейсы»; `csv-parse`'s delimiter test reads product data in place of colour codes. New tests: `DataList`'s custom
    first column as the row's link, `missingCategoryText`, `salesCategoriesLacked`, the page's note of a key that lacks a
    category of sales, and the fake Wildberries' feed row with the order's own prices.
17. **The tools step of the Mac gate downloaded sqlc on every run** (about 7 minutes; one run failed when the download slowed
    below curl's limit): `scripts/tools/install.sh` asked `sqlc --version`, which sqlc refuses — it answers only `sqlc version` —
    so the installed copy was never recognised. The script now asks each archived tool with its own argument; a run of it here
    prints «sqlc v1.31.1 is installed» without a download. No test covers the script; shellcheck finds nothing in it.
18. **The Mac gate's coverage floor found `internal/httpapi/orders.go` at 82.9 %, under its 84 %**: no test asked for an old
    order of the marketplace's own warehouse (the days its state is read back, `ownWindowDays`), and none for an order whose
    products or sales cannot be read. Two tests in `internal/httpapi/orders_test.go` now do; the first was seen failing when
    «cancelled» was left out of the final states. The file is at 89.9 % in its own package's run.

## Tests

The whole gate (`pnpm remote:gate`) PASSED on the Mac mini M4 for commit `bae3693` (run `20261202-144005`, 596 s), the
documents-only amends after it needing no new run:

| Step | Result |
| ---- | ------ |
| Commit messages | passed |
| `pnpm precommit` (generated code, lint, type checks, tests, coverage, build) | passed, 526 s |
| Interface tests (Vitest) | 2 193 tests in 279 files passed |
| Go tests | 73 packages passed (1 653 test functions in 329 files) |
| Go coverage | 92.8 % of 20 810 statements in 301 files; the floor is 84 % for the whole and for every file |
| Browser tests (Playwright) | 155 tests in 27 spec files passed, 1.0 min |
| Memory (`pnpm go:measure`) | peak 84 MB with 4 accounts and 10 120 orders |

Five earlier runs failed, each fixed in this branch: the type checks (finding 14); two unit tests (finding 16); the smoke
report's section, which the test of reports (`internal/archtest/reports_test.go`) requires to be named «Found while
implementing»; the tools step's download of sqlc (finding 17); the coverage of `internal/httpapi/orders.go` (finding 18).

The smoke test PASSED (its report is beside this one).

## Rule R1

Before the push the whole tree and the commit message not yet on `origin/main` were searched, from outside the repository, for every
word of the maintainer's list. This commit adds none of them, and its message holds none. The search found words that were already on
`origin/main`: the owner's name in absolute home-folder paths of five research files under `.agents/research/` — those paths are
now relative to the repository; and, left as they are, the bot identity in `.github/workflows/ci-cd.yml` (the GitHub Actions bot, not
the owner) and a three-letter word used as the general name of a warehouse system in Wildberries' own description file (Plan 1's
report), inside the downloaded PDFs and in the maintainer's quoted words in the register.
