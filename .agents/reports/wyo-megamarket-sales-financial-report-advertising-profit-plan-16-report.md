# Plan 16 report — Мегамаркет: sales, the financial report loaded by the owner, advertising and profit

Plan: `.agents/plans/wyo-megamarket-sales-the-financial-report-loaded-by-the-owner-advertising-and-profit.md`.
Research: `.agents/research/megamarket-official-documents-check-2026-12-04.md` (MMC).
Branch `feat/megamarket-sales-money-advertising`, one commit, pull request #27.

**Done:** every stage of the plan, the smoke test and the whole gate on the Mac mini. **Not Done:** nothing in this plan. The checks
on a real Мегамаркет cabinet wait for the maintainer (register item 64).

## What was built

- **The contract's part `money.file`** (`internal/marketplace/money.go`, `MoneyFileReader`): an adapter reads the bytes of a file the
  owner downloaded from the marketplace's cabinet, calling nothing. The wyo server stores and counts the document exactly as a read
  one: loaded again — into any account of the marketplace — it replaces itself whole; a final amount replaces the preliminary one; its
  control total marks it. The contract suite has the case `money.file`
  (`internal/marketplace/contracttest/moneyfile.go`), and Мегамаркет's adapter passes it.
- **One Excel reader and one report loop** (`internal/adapterkit`): `Sheet` reads the first sheet of an .xlsx file within fixed
  limits (30 MB, 512 MB unpacked, 64 MB of shared strings, 200 000 rows) and refuses whole what it cannot read; `Report` is the one
  «ask — look — fetch» loop of a marketplace's report, now used by Яндекс Маркет as well, whose report tests pass unchanged.
- **Мегамаркет's sales** (`internal/marketplace/megamarket/sales.go`): a lot of a shipment in `DELIVERED`; the quick reading every
  30 minutes over the shipments made in the last 30 days, the history 12 months back a month at a time. Revenue is the lots' `price`,
  «Цена для покупателя» their `finalPrice`; the loyalty and the seller's own discounts are shown in Мегамаркет's words; the lot
  «Доставка» is shown and counted nowhere. On «Заказы» the prices stand per unit.
- **The financial report** (`internal/marketplace/megamarket/moneyfile.go`): «Финансовый отчет» of one payment, its header found by
  its words, its table by the six column names; every «Классификатор» of the knowledge base in its group, an unknown one as «Прочее»
  and one journal row per word. The payout of a shipment is worked out (the goods less the charges of the shipment) and marked; the
  money of a shipment of several products is split between them by their prices to the kopeck (`money.Split`) and marked
  «Разделено wyo по ценам товаров в заказе»; a row of a shipment no account read, or of no shipment, goes to the account it was loaded
  into, counted in the marketplace's profit only. Removing a loaded report takes all its rows and makes its sales preliminary again.
- **The advertising** (`internal/marketplace/megamarket/advertising.go`, `advertising_read.go`; the generated client of
  `docs_report_openapi.yaml` in `mmapi/report`): one report a day through the one report loop, one report at a time, in the account's
  one budget of one request a second, with a wait of 5 seconds before each look at a report being made; the spend before and after
  1 August 2024; a product found by `goodsId`, then by `offerId`. The money of advertising is
  counted from the financial report; the report's sum is shown beside it.
- **Profit and coverage** (`internal/profit`, `Coverage`): a sale of a marketplace whose money comes only in a file is preliminary and
  without a payout until a loaded report covers it; a group of only uncovered sales has no profit and says why; a group of both counts
  the covered ones and says how many wait and since when. The bell names the sales older than 21 days no report covers
  (`internal/sync/moneyfile_notices.go`).
- **The wyo server's API** (`api/wyo.yaml`): `POST /api/v1/accounts/{id}/money/file` (the one call that takes a body up to 40 MB),
  `DELETE /api/v1/accounts/{id}/money/documents/{number}`; a document's source, contract, title, day and the orders it could not
  match; each group's `coverage` on «Прибыль» and on the card of «Обзор»; a sale record's `split`; the account's loaded reports.
- **The data:** one migration, `internal/store/migrations/0016_money_from_a_file.sql`; the upgrade test runs from the database of Plan
  15's release (`internal/store/testdata/0015.db`), and the snapshot writer writes a loaded document.
- **The wyo interface:** on «Прибыль» Мегамаркет's card says why its profit is not counted and holds «Загрузить финансовый отчёт»,
  «Где взять отчёт» and the closed steps «Как получить точную прибыль Мегамаркета»; the line «Посчитано по … продажам из …»; the
  table «Загруженные вами финансовые отчёты» with «Удалить» and its confirmation; a sale's details with the split mark; the account's
  card on «Маркетплейсы» with the line «Финансовые отчёты» and its own button; the bell's notice; the card of «Обзор»; on «Журнал
  запросов» a note on a request that succeeded is opened as «Заметка», never listed under «Ошибка». The page decides by the wyo server's
  `loadsFile`, never by a marketplace's name.
- **The fake Мегамаркет:** the three report methods (`NEW` → `PROCESSING` → `DONE`, a sixth active report refused with `429`, a file
  older than 30 days `404`), the control calls `campaigns`, `reports` and `financial-report` (the maker of financial reports every Go
  and browser test takes its files from), the lots' `finalPrice`, `statusDate`, `discounts`, `priceAdjustments` and `searchDepthDays`.
- **Documents:** README sections 10 and 13; `docs/megamarket.md` (the nine requests, sales, advertising, the financial report with
  its table of «Классификатор», refusals, limits, the fake, «Не подтверждено» items 14–16); the constitution 1.18.0 (principle XIV
  widened, a MINOR change); the smoke-testing skill's step 14; the register: item 64 new, items 4, 49 and 50 updated.

## Components

- **Created:** `MoneyFileUpload` (the button, the chosen files, each file's answer under it — on «Прибыль» and on the account's card),
  `ProfitCoverage` (the line «Посчитано по …»), `UnmatchedOrders` (the orders of a report without a sale in wyo — under a loaded file
  and in the list); in Go `adapterkit.Sheet`, `adapterkit.Report`, `money.Split`; the shared helpers `fileBase64`, `dayMonthText`,
  `listText`, `formatIsoDayNumeric`.
- **Reused:** `FilePicker`, `ProfitNotCounted` (a new reason), `ProfitTotals`, `MoneyDocumentList`, `FactList`,
  `ConfirmationModal` with `ModalWindow` and `WindowButtons`, `NoteBox`, `StatusBadgeWithHelp`, `ControlTotalMark`, the bell's notice
  lines, the advertising views of Plans 12 and 13; in Go the one caller, budget, journal, contract suite, profit function,
  `adapterkit.Kopecks` and the store's one way of replacing a document.
- **Merged:** the two copies of the largest-remainder split (the tax's shares and the advertising's split by size) became
  `money.Split`, which the financial report uses too.

## Deviations from the plan

- **The contract suite's rule «advertising inside the money document»** now accepts `money.file` beside `money.read`: section H says a
  loaded document is stored and counted as a read one, so Мегамаркет's advertising is counted from it. The rule is widened, not
  loosened: an adapter that claims the advertising inside a money document must still claim a way to get that document.
- **Coverage** is on every group's numbers (each account, marketplace and the business), not only each account's as section J says,
  and also on the card of «Обзор», which otherwise could not say why its profit is not counted.
- **The button «Загрузить финансовый отчёт»** stands on the card always, not only while the profit is not counted: the owner loads a
  report after every payout.
- **The browser tests' list of the fake's allowed methods** (`FAKE_MEGAMARKET_READS`) holds nine methods: plan rule 7 allows
  `ads/create`, which asks for a report of the seller's own data.
- **`readSalesListThroughApi` and `readCatalogueThroughApi`** (`e2e/helpers/profit.ts`) take an optional wait, 30 seconds unless
  given: a new Мегамаркет account makes 20–30 requests a second apart before the asked reading's turn.

## Found while implementing

- **The upload block rendered `data-test="true"`** (`<Stack dataTest>` without braces is a boolean in Svelte, not the shorthand):
  the browser test could not find the button inside it. Fixed (`<Stack {dataTest}>`); the unit test now finds the button inside the
  block and failed on the old line first.
- **«Удалить» of a loaded report was 62 × 26 pixels on a phone**: `size="sm"` is no size of `Button`, so the 44-pixel minimum was
  lost. The phone sweep of the browser test found it; the prop is gone.
- **The card of «Обзор» could not say why Мегамаркет's profit is not counted**: the overview answer had no coverage. Added to the API
  with a test that failed first.
- **The split mark was kept in the database but shown nowhere.** The plan (section C) asks for it on screen: the sale record's `split`
  and the badge in a sale's details, each with a test that failed first.
- **«Журнал запросов» listed every successful loading under «Ошибка»** (found by the smoke test): the code `money_file_loaded` stood in
  the column whose help says it holds the code of a request that failed, and the row's details called the line «Текст ошибки» beside
  the badge «Выполнен». Now a request that succeeded keeps the column empty, and its details call the code and the line «Заметка» and
  «Текст заметки». The same holds for the two older notes written on a successful reading: an unknown supply state and a column missing
  from an advertising report. A test of the page failed first; README section 15 and `docs/megamarket.md` say so.
- **The loading's line wrote its day as 2026-12-03**; it now writes 03.12.2026, as every screen does, and keeps a value that is not a
  day as given. The two Go tests of the line failed first.
- **The help of the charge group «Деньги за товар без продажи в wyo»** named Мегамаркет in a key every marketplace shares; rewritten
  without a marketplace's name.
- **Writing the database of Plan 15's release** (`internal/store/testdata/0015.db`, which the upgrade test starts from) left SQLite's
  side files `0015.db-shm` and `0015.db-wal` beside it; `TestEveryDatabaseOfAReleasedVersionIsOneFile` refused them, and they were
  deleted: the database is one file.
- **Excel's day 1900-02-29** (serial 60, a day that never was, which Excel counts for compatibility) is written as the 28th, so
  every day read is a real one; a workbook of the 1904 day system is read from its own start.
- **The tests of `Sheet` with 200 000 rows take about 10 seconds** each; they stay, since the limit is the one a big seller's report
  meets.
- **A product id of the advertising report that matches no card** is named by the number alone (`a:<id>`), as a sale of an unknown
  article is: its spend counts in the marketplace's advertising, in no product of the catalogue. MMC J18 is in register item 64.
- **The three report methods had a budget of their own** (one request in 5 seconds, apart from the account's one request a second),
  against section F's «All through Plan 15's one budget of the account». A call of the orders could therefore leave less than a
  second after a call of the report. The fake Мегамаркет, which holds a token to one budget across every method, answered it 429
  once in the made-up day of `TestAMadeUpDayReachesOnlyTheMarketplacesOfTheAccounts`. The Mac's first gate found it; the local
  runs had not run `internal/server`. Fixed: the nine methods spend the account's one budget, and the adapter waits 5 seconds
  before each look at a report through an injected wait, as Яндекс Маркет's does, which the wyo server gives on its own clock.
  `TestMegamarketsAdvertisingAndOrdersSpendTheAccountsOneBudget` (`internal/sync`) and the adapter's route test failed first. The
  day test's rule «no two report calls within 5 seconds» described the removed group; it now checks the plan's: no two calls within
  the account's second, and a look at least 5 seconds after the call before it.
- **The rule tests of R3 and R4 in `internal/server` knew only Мегамаркет's six reading methods** and 47 searches of shipments a day.
  They now list the nine (the token test also proves the token of the three report methods stays in their header), and the made-up
  day's `order/search` count is 47 + 47 + 13: the readings of the orders, the quick readings of the sales, and 13 monthly windows of
  the history (a year back from the 18th is the last 12 days of a month, 11 whole months and 18 days). Each number was traced to its
  calls before it was written.
- **The fake's `order/search` took any `dateFrom`**; it gained `searchDepthDays` so a refused month of the history can be tested.
- **`gofumpt -l` lists generated files when they are named one by one**, but the lint script walks folders, and then they are
  skipped; nothing to change.
- **Three files were under the coverage floor of 84 %** (the Mac's second gate): `advertising.go` of the Мегамаркет adapter at
  79.8 %, the store's writer of a loaded report `internal/store/moneyfile.go` at 76.6 %, and the bell's notice of a missing report
  `internal/sync/moneyfile_notices.go` at 81.8 %. The untested statements were real behaviours no test reached:
  - a refusal of each of the three report methods, and an answer of `status/get` without data or with a state the adapter does not
    know;
  - a window of more than 62 days, refused before any call;
  - money that names one product of an order, which goes to that product's record alone;
  - an order whose records have no price, whose money is split by units;
  - a kopeck of a charge that falls to no record and writes no charge;
  - money of no order, a return no record holds, and a charge without a day, all beyond every payout on the report's day;
  - a report loaded into an account that is not there;
  - a marketplace whose money does not come in a file, which never gets the bell's notice;
  - a failed reading of the bell's notice, which is an error.

  Six tests now cover them:
  - `TestEveryAnswerOfTheReportThatIsNoSuccessIsARefusalAndGivesNoWindow`, with six cases;
  - four tests in `internal/store/moneyfile_test.go`;
  - `TestTheBellNamesOnlyTheMarketplacesWhoseMoneyComesInAFileAndAFailedReadingIsAnError`.

  The files are now at 88.8 %, 84.6 % and 100 %. Writing these tests also showed that the scripted answers of an existing test had
  no JSON content type: the generated client read no JSON from them, and the adapter answered `report_unreadable` before the call the
  test is about. Now each case proves that the refusal comes from the call it answers.
- **The whole `internal/sync` package with the race detector takes over 2 minutes** on this 4-core machine; locally its Plan 16 tests
  and every test of Яндекс Маркет, Мегамаркет, money and notices ran (109 s); the Mac runs the whole package.

## Tests

Written first and failing first, except the six tests of behaviour already written that the second gate's coverage floor asked for
(«Found while implementing»): they passed at once.

- **Go:** 99 new tests in 22 files: the Мегамаркет adapter 31, the fake Мегамаркет 18, `adapterkit` 18 (`Sheet`, `Report`),
  `internal/store` 8 (with the upgrade from 0015), `internal/sync` 8, `internal/httpapi` 5, `fakekit` 4, `internal/archtest` 3,
  `internal/profit` 2, `internal/money` 2; the contract suite's case `money.file`.
- **Interface:** 44 new tests in 15 files; `readme-policy`, `message-bundles` and `marketplace-name-policy` pass.
- **Browser:** `e2e/specs/megamarket-profit.spec.ts`, 2 tests: «Прибыль» before a report, two reports loaded (one with a shipment of
  another shop), a report removed, swept at every width; the bell, «Обзор» and the account's card with a report loaded from it, swept.
  `e2e/specs/megamarket.spec.ts`, whose helper changed, passes: 3 tests; `e2e/specs/journal.spec.ts`, whose page changed, passes: 3
  tests.
- **Rules R3, R4 and R5:** `TestALoadedMoneyFileCallsNoMarketplace` (no request, no value of the file in a log line or the journal);
  `TestADayOfMegamarketAdvertisingAsksOneReportAtATime`; `TestMegamarketsAdvertisingAndOrdersSpendTheAccountsOneBudget`; the made-up
  day and the token test of `internal/server` with the nine methods; the archtests of the report file.
- **Smoke test:** PASSED, 55 checks, in a real browser against the test build and the fakes
  (`.agents/reports/wyo-megamarket-sales-the-financial-report-loaded-by-the-owner-advertising-and-profit-smoke-test-report.md`). It
  found the journal's two defects above, fixed in this plan.

## The rules and the secret scan

- **R1:** the maintainer's list of words was searched over every tracked file and the commit message before the push. The commit
  adds none of them; the one new match is three letters by chance inside the API description the code generator packs into
  `internal/httpapi/gen/server.gen.go` as encoded text, where `main` has a match of the same kind. The other matches are on `main`
  already, unchanged.
- **Secret scan:** `gitleaks detect --redact --config .gitleaks.toml --log-opts origin/main..HEAD` — 1 commit scanned, no leaks found.
- No `feat!:` and no `BREAKING CHANGE:`.

## The gate

`pnpm remote:gate` on the Mac mini M4 runs the commit messages, `pnpm precommit`, the whole browser suite and `pnpm go:measure`.

1. Run `20261204-111331`: FAILED in `pnpm precommit` after 420 s. The rule tests of R3 and R4 in `internal/server` knew six methods
   of Мегамаркет, and the report's own budget caused a 429 («Found while implementing»). Both were fixed, tests first.
2. Run `20261204-113415` of `cc275ef`: FAILED in `pnpm precommit` after 406 s. Every test passed, but three files were under the
   coverage floor of 84 % («Found while implementing»). Six tests were added.
3. Run `20261204-115245` of `2f96731`: PASSED in 551 s:
   - the commit messages;
   - `pnpm precommit`, 409 s, with the coverage floor;
   - the whole browser suite, 134 s;
   - the memory measurement, 8 s.
