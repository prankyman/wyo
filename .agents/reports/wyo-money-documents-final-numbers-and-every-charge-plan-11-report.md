# Plan 11 report — the marketplaces' money documents: final numbers, delivery, storage, fines and every other charge

Plan: `.agents/plans/wyo-money-the-marketplaces-financial-reports-final-numbers-delivery-storage-fines-and-every-other-charge.md`.
Branch `feat/money-financial-reports-and-every-charge`, one commit, pull request #22.

## Status

Done: every section of the plan (A to H), with two browser cases moved to Go tests (below, «Found while implementing», 12).

## What was built

- **The contract:** the part `money.read` (`internal/marketplace/money.go`): an adapter lists its recent documents and its history,
  and reads one document — its sales with their final amounts and every charge with its kind, its group and, when it names one, its
  product and order. Optional: the control totals given apart from the documents (`MoneyControlReader`) and the names of kinds a
  marketplace numbers (`MoneyNamer`). The contract suite's case `money.read` (a sale made final, a corrected document, a payout left
  out, the history, the refusal for age) runs for the three adapters against their fakes.
- **Wildberries:** the weekly realization report — the list `POST /api/finance/v1/sales-reports/list` and the rows
  `POST /api/finance/v1/sales-reports/detailed/{reportId}` on `finance-api.wildberries.ru`, the token category «Финансы», one request
  a minute for both; the reports of the last 35 days read each day, 12 months of history (never before 29 January 2024); each column
  of the plan's section B counted as its table says; `bankPaymentSum` is the control total; a row of a kind Wildberries does not
  document is listed in its words and counted nowhere.
- **Ozon:** the accruals of each day (`POST /v1/finance/accrual/by-day`, a day a document), the names of the accrual types
  (`/v1/finance/accrual/types`), the balance of a period as the control total (`/v1/finance/balance`); the last 14 days read again
  each day.
- **Яндекс Маркет:** the report «Отчет по стоимости услуг» generated for a span of days, its state looked at until it is done, its
  ZIP of JSON files fetched through the one gate without the key; a span of days replaces the charges of the older spans of its days;
  the payout is worked out (revenue less the charges inside it) and marked as wyo's; 90 days of history without «Медиум» and the
  marketplace's refusal ends the history in its own words.
- **The engine** (`internal/sync/money.go`): the job `money` wakes every 10 minutes; once a day it reads the recent documents whose
  version changed, the control totals and the names; each wake reads a few documents of the 12 months' history, listed once. It runs
  under a lock of its own per account and waits up to 3 minutes in place for a budget (`Target.MaxWait`), so its waits hold up no
  other reading. `POST /__test/money/run` reads at once in a test build.
- **The store:** migration `0011_money_documents.sql` (`money_documents`, `charges` with the role inside / beyond / shown,
  `money_controls`, `marketplace_names`; `sales.document_id`, `sales.row_kind`, `sale_charges.charge_group`), its checksum, the
  snapshot `0010.db` of release 0.0.16 and the upgrade test. A final amount replaces the preliminary one and the quick reading never
  undoes it; a document read again replaces its rows whole; a record the document made first takes the quick reading's number.
- **Profit** (`internal/profit`): the charges beyond the payouts are subtracted, each in its kind and group; a charge without a
  product counts in the marketplace's and the business's profit only. **`internal/money`** compares a control total with wyo's sum:
  agrees, differs by how much, none, or not compared while the period's days are not all read.
- **The wyo server's API:** the profit answers gained the kinds, `final`, `beyond`, `beyondTotal`, `withoutProduct`, the money
  readings and the names of the kinds; an account carries its money reading; `GET /api/v1/money/documents` lists the period's
  documents and control totals by account.
- **The interface:** «По маркетплейсам» — each card's «Удержано маркетплейсом» by kind (`ChargeBreakdown`), «Не относится к товару»,
  «Что учтено» rewritten, the section «Отчёты маркетплейса» (`MoneyDocumentList`, closed on arrival) with the marks
  (`ControlTotalMark`); the marks «окончательно» / «предварительно» (`SaleStageBadge`) and the note of a period half final; «По
  товарам» — a product's charges beyond the payout; «Продажи и возвраты» — a sale's charges by kind; «Маркетплейсы» — the line
  «Финансовые отчёты» (`money-state.ts`) and the notes of a missing category, method or level.
- **Texts and documents:** `messages/ru.json` (the kinds of the three marketplaces, the groups, the marks, the notes, the key steps
  naming «Финансы», the accrual methods and «Просмотр финансовой информации и отчётности»); README sections «Прибыль» and the three
  «Подключение …»; `docs/wildberries.md`, `docs/ozon.md`, `docs/yandex.md` with each method, its period and its limit;
  `api/wildberries/README.md`, `api/yandex/README.md`; the smoke-testing skill's step 9; constitution 1.13.0 (principle XIV
  widened, principle X names `money.read`, `internal/money` in «Where code lives»).

## Components

Created, each once with its own test in every state: `src/lib/components/profit/` — `ChargeBreakdown`, `ControlTotalMark`,
`MoneyDocumentList`, `SaleStageBadge`; functions `groupCharges` and `chargeSum` (`charge-groups.ts`), `helpWithOwnWords`
(`profit-words.ts`, every «?» that may carry a marketplace's own sentence), `moneyStateOf` (`src/lib/marketplaces/money-state.ts`).
Reused: `ProfitTotals`, `ProfitFacts` (draws a breakdown through `ChargeBreakdown` for the card, the product and the sale),
`ProfitProductDetails`, `SalesTable`, `SaleDetails`, `MoneyAmount`, `StatusBadgeWithHelp`, `CollapsibleSection`, `DataList`,
`NoteBox`, `Stack`, `HelpTooltip`, `FactList`, `EmptyState`, `AccountCard`. In Go: the one caller (it gained `Conn.Refused` and
`Target.MaxWait`), budget, journal, contract suite, `adapterkit.Kopecks`, the one profit function, the one gate; the test kit gained
`memadapter.Paying`.

## Found while implementing

1. **A report-file link on a host the adapter does not declare could not be journaled:** the caller refuses an undeclared request
   with no journal row, and three tests keep that. `marketplace.Conn` gained `Refused`, which the caller fills: the Яндекс Маркет
   adapter refuses the link before anything leaves and the journal gets one refused row naming only the host
   (`TestAReportFileOnAHostOutsideTheListIsRefusedAndItsHostJournaled`, `TestARequestTheAdapterRefusedBeforeItLeftIsJournaledByItsHostAlone`).
2. **The caller waits at most 30 seconds in place, and Wildberries allows one request of its reports a minute,** so a report of two
   requests could never be read in one go. A target may wait longer (`Target.MaxWait`); the money job waits up to 3 minutes, under a
   lock of its own per account, so the orders and sales of the account never wait behind it.
3. **The Яндекс Маркет adapter waited for a report with a real timer** in the wyo server: a test build's made-up clock never moved, and
   the key canary hung. The server now gives the adapter its own waiter (`adapters` in `internal/server/adapters.go`).
4. **The contract suite took a new key at each step of a money case**, so a correction landed at another seller of the fake. It
   reuses the case's key now; the Ozon and Wildberries fixtures lost their workarounds.
5. **`api/wildberries/README.md` said four generated packages;** there were six since Plan 9 (analytics) and now with finances.
6. **The plan put the job and the replacement rules in `internal/money`;** they live where the code they need lives — the job in
   `internal/sync` beside the other jobs, the replacement rules in the store's one transaction (`internal/store/money.go`);
   `internal/money` holds the comparison of control totals and names no marketplace.
7. **A sale charged the same kind twice** (two delivery rows of one Яндекс Маркет order) would have stopped the list of its kinds
   from drawing; the kinds of a group are added into one row (`groupCharges`).
8. **The e2e fake Wildberries' default token lacked «Финансы»,** so every Wildberries account of the browser tests showed the note of
   a missing category; the default token holds every category the wyo server reads.
9. **Every made-up day and every key canary now carries money:** each fake's sale is settled into its document by the shared seeds,
   and the canaries require a finished money reading in the journal (`theReadingsAreInTheJournal`) and the report file fetched
   without a key.
10. **Two tests that compare a whole answer changed with the answer** (no check was loosened): a new database lists the four new
    tables; the key check of a Wildberries token with only «Маркетплейс» lists «finance» among the missing categories
    (`TestASavedKeyIsCheckedAgainItsFactsRewrittenAndItsWarehousesRead`); the account's answer carries its money reading; the jobs
    list holds `money`; the contract suite accepts Яндекс Маркет's worked-out payout.
11. **Decisions to check on the first real accounts** (register item 47): a Wildberries row of a kind other than «Продажа» is listed
    and counted nowhere, its charge columns counted; a «Продажа» row without `srid` is a sale of its own; `bankPaymentSum` is the
    control total; a list page shorter than asked ends the list; the file of a Яндекс Маркет report is fetched at most once a second
    (its limit is not documented).
12. **Two browser cases are Go tests instead:** «a report that does not agree» at Wildberries and «a Wildberries sale older than 90
    days». Wildberries allows one request a minute to its reports, so one reading takes over a minute of real time; a browser test
    cannot move the wyo server's clock, and each case would add that minute to every gate run. The mark «Не сходится на … ₽» is a
    browser test through Ozon's balance; the Wildberries report, its control total and its history are tested against the fake in
    `internal/marketplace/wildberries` and through the whole wyo server in `internal/server`.
13. **The Mac gate found what the focused runs on this machine cannot see:** the type check — the account card's text parameters had
    no single declared type, and a test's product list lacked the new required `chargeNames` (3 errors in 2 files); the architecture
    test of rule R6 — comments of `internal/marketplace/money.go`, the migration, `internal/store/sales.go` and
    `internal/sync/money.go` named marketplaces as examples; they say the same in neutral words now (the migration is new in this
    plan, so its comments changed with its checksum line).
14. **The smoke test** (`.agents/reports/wyo-plan-11-money-documents-smoke-test-report.md`, 10 of 10 claims passed) found:
    - «Журнал запросов» showed five readings by their raw names (`money.read`, and since Plans 9 and 10 `products.read`,
      `stock.read`, `sales.read`, `sales.named`): named in `messages/ru.json`, and `TestEveryReadingTheJournalNamesHasItsWordsInRussian`
      (`internal/archtest/jobs_test.go`) now fails for any capability the Go code journals without its Russian name — it failed on
      exactly these five first;
    - «Отчёты маркетплейса» listed every Ozon day apart, while the plan lists «Ozon's months with the balance»: `MoneyDocumentList`
      counts a document inside a listed month in that month's row and lists only the rest. The browser test of the section had
      encoded the listed days (`toBeVisible` of the documents' table); it now requires the month and no day apart, because the plan
      says months — the test was wrong about what the plan asks, not loosened;
    - the presets of «Прибыль» count the browser's day, the documents carry Moscow's days: Plan 10's deliberate choice, register
      item 52 asks the maintainer;
    - the marketplaces' own status words in «Продажи и возвраты» are as designed (Plan 10; the column's «?» says so).
15. **The marketplaces count their limits per seller, the wyo server per account,** and a second account of a seller already added is
    accepted: two such accounts may send twice what the seller may. Older than this plan; register item 51 asks the maintainer to
    choose.

## Tests

The whole gate (`pnpm remote:gate`) PASSED on the Mac mini M4 for commit `510989a` (run `20261202-170403`, 657 s), the
documents-only amends after it needing no new run:

| Step                                                                         | Result                                                                                       |
| ---------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| Commit messages                                                              | passed                                                                                       |
| `pnpm precommit` (generated code, lint, type checks, tests, coverage, build) | passed, 583 s                                                                                |
| Interface tests (Vitest)                                                     | 2 261 tests in 285 files passed                                                              |
| Go tests                                                                     | 74 packages passed (1 765 test functions in 368 files)                                       |
| Go coverage                                                                  | 92.9 % of 22 582 statements in 323 files; the floor is 84 % for the whole and for every file |
| Browser tests (Playwright)                                                   | 162 tests in 27 spec files passed, 1.1 min                                                   |
| Memory (`pnpm go:measure`)                                                   | peak 83 MB with 4 accounts and 10 120 orders                                                 |

Three earlier runs did not pass, each fixed in this branch: the type checks and the architecture test of rule R6 (finding 13); the
third run was stopped for the commit with the smoke test's fixes (finding 14).

The hour tests (`internal/sync/budget_hour_test.go`, `ozon_budget_test.go`, `yandex_budget_test.go`) read an hour of each marketplace's
money against its fake with the made-up clock: Wildberries 60 calls of its finance group (30 lists, 30 reports), never two within a
minute; Ozon 98 calls of the accruals of a day, 1 of the types and 3 of the balance, 84 documents kept; Яндекс Маркет 30 reports,
never two generated within 2 minutes, at most 100 looks at a report's state in a minute, 30 files fetched without the key. The Ozon
hour takes 98 s under the race detector.

The smoke test PASSED, 10 claims of 10 (its report is beside this one); its defect and one observation are fixed in this commit
(finding 14).

## Rule R1

Before the push the whole tree, the names of the 433 files this commit changes and the commit message not yet on `origin/main` were
searched, from outside the repository, for every word of the maintainer's list. This commit adds none of them, and its message holds
none; the only hits are bytes inside marketplace PDF files under `docs/marketplaces/`, the same files and the same bytes as on
`origin/main`. The secret scan (`gitleaks detect --redact --config .gitleaks.toml --log-opts origin/main..HEAD`) found no leaks.
