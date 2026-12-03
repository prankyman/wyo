# Plan 12 report — advertising spend read from the three marketplaces, with the optional key of Ozon's advertising cabinet

Plan: `.agents/plans/wyo-advertising-spend-read-from-the-three-marketplaces-with-the-optional-ozon-advertising-key.md`.
Branch `feat/advertising-spend-and-the-ozon-advertising-key`, one commit, pull request #23.

## Status

Done: every section of the plan (A to K), with the deviations listed below. Register items 51 (one seller's limits) and 52 (the time
zone) are closed by this plan. Two answers of the maintainer of 2026-12-03 are built: «Часовой пояс» offers every zone of the world with a
search box, and the advertising of a card of several sizes is split between the sizes by the units each sold in the period.

## What was built

- **The contract** (`internal/marketplace/advertising.go`): the part `advertising.read` — campaigns, billed spend (what the marketplace
  charged) and attributed spend (what it ties to a product), read in windows of days, with a history that ends when the marketplace
  refuses older days; an account's optional **second key** (`marketplace.KeySecond`), its fields described by the adapter.
- **Wildberries** (`internal/marketplace/wildberries/advertising.go`, `wbapi/promotion` generated from `api/wildberries/08-promotion.yaml`):
  the campaign list, `/adv/v1/upd` (the charges, those paid with bonuses marked) and `/api/advert/v4/fullstats` (a product's `direct`
  rows summed); the category «Продвижение» is asked for on the account's card.
- **Ozon's advertising cabinet** (`internal/marketplace/ozon/performance/`): the token got from the second key and kept in memory only
  (rule R4), the campaigns, `expense`, yesterday's `products/sku`, the pay-per-order reports from generation to the CSV, the exports one
  at a time; the cabinet's spend is shown beside Ozon's accruals, never subtracted twice.
- **Яндекс Маркет**: the advertising sheets of the services report (`boost` and the eleven campaign sheets) move from «Прочее» to
  «Реклама»; nothing new is read.
- **The rule against counting twice** (`internal/profit`, `internal/sales`): advertising is counted from the money documents wherever they
  hold it, else from the billed spend; attributed spend goes to its product's profit and out of what is no product's.
- **A card of several sizes** (`internal/sales/split.go`): advertising tied to a card, not a size, is split between the card's sizes by
  the units each sold in the period, a kopeck left by the rounding to the larger part; with no size sold it is no product's. The profit,
  the column «Реклама» and «Реклама этого товара» all use the one split.
- **The job** (`internal/sync/advertising.go`): after 10:00 Moscow time the recent 7 days, and the history a window at a time; the
  second key saved, checked, replaced and removed through `PUT`/`DELETE /api/v1/accounts/{id}/second-key`.
- **The time zone** (register item 52): «Настройки» → «Часовой пояс», every zone of the world (the 418 rows of the IANA list
  `zone.tab`, from the west to the east) in a searchable list; Moscow's until one is chosen; the line under the top bar
  (`ZoneClock`); every date and time, the presets of «Прибыль», the first day of a cost price and the days of the sales follow it; an
  amount a marketplace names only for a whole day keeps its day.
- **One seller's limits** (register item 51): every budget of the caller is the seller's, so two accounts of one seller share it.
- **The interface:** «Реклама» on every card of «Прибыль» (with «из неё не относится к товару», «из неё оплачено бонусами», «по
  рекламному кабинету»), the section «Рекламные кампании», the column «Реклама» on «По товарам» and «Реклама этого товара» in a
  product's details; the card's line «Реклама», the note of a missing «Продвижение», the section «Ключ рекламного кабинета Ozon».
- **Documents:** README (sections 1, 6, 7, 8, 9, 12), `docs/yandex.md` (item 19 of its last section), the constitution 1.14.0, the help
  texts in `messages/ru.json`, the `smoke-testing` skill.

## Components

- **Copied from the maintainer's other repository** (as `docs/library-layout.md` says): `Combobox`, the searchable drop-down, with
  its test and the package `bits-ui`; `SettingChoiceField` draws a choice of more than 20 as it.
- **Created:** `SecondKeySection` (an account's second key: why, how, the form, the state, replace, remove — names no marketplace),
  `AdvertisingCampaignList` (the campaigns of a period or of one product), `TimeZoneSection`, `ZoneClock`; the functions
  `advertisingStateOf` and `advertisingCategoriesLacked` (`src/lib/marketplaces/advertising-state.ts`), `key-categories.ts`,
  `choice-label.ts`, `zone.ts`; `periodCatalogue` (`internal/sales/catalogue.go`), used by both the period's numbers and the campaigns.
- **Reused, extended without copies:** `KeyForm` and `KeyHelpSteps` (a prop `second`), `SettingChoiceField`, `ProfitFacts` through
  `totalsFacts`, `ChargeBreakdown`, `ProfitProductTable`, `ProfitProductDetails`, `DataList`, `CollapsibleSection`, `RowDetailsPanel`,
  `DisclosureForm`, `ConfirmationModal`, `FactList`, `StatusBadgeWithHelp`, `NoteBox`, `HelpLinkList`, `HeadingWithHelp`, `FormAnswer`,
  `ApiAction`; the settings registry for the zone (`PUT /api/v1/settings/time`).

## Deviations from the plan

1. The zone is saved through the settings registry, `PUT /api/v1/settings/time`, not a call of its own (`/settings/time-zone`).
2. The advertising job lives in `internal/sync`, beside the other readings and their locks, not in a package `internal/advertising`.
3. Яндекс Маркет's campaigns are kept on its charges (the campaign's number and name), not as rows of their own.
4. The advertising lines of a card are figures in `ProfitFacts`; «Рекламные кампании» is a section under the cards, not opened from
   `ChargeBreakdown`.
5. The note of an Ozon account without the second key uses Ozon's own texts (`marketplace.ozon.second_key.*`).
6. The interface's unit tests run in Moscow's zone (`vitest.config.ts`), so their times do not depend on the machine's zone.
7. Ozon's `Kinds` (accrual kinds regrouped as advertising) is empty: no document says which of Ozon's accrual kinds are advertising.

## Found while implementing

1. **The made-up day of the tests hung** (`internal/testkit/daykit`): a reading waiting for its account's lock, held by a reading that
   waited for the shared seller budget, was never counted as waiting, so the clock never moved. The day now has a lock of its own
   (`Day.NewLock`) that counts its waiters; the engine takes its account locks from `EngineOptions.NewLock`.
2. **A test counted stock readings one seller's budget no longer allows** (`internal/server/alone_wyotest_test.go`): with the seller's
   budget shared (item 51) two accounts of one seller read more slowly, and the scheduler counts its next run from the end of the last,
   so the day held 41–45 readings, not 47. Shown by experiment (two sellers: 6 runs out of 6 pass); the case now has two accounts of two
   sellers, as its name says, and still checks the exact counts.
3. **The Ozon token tests passed token renewals during 429 waits**; they were given a token of one day.
4. **Every page drew its dates before the zone was known**: the zone arrived after the pages were drawn, and a date drawn is not drawn
   again, so a fresh load showed Moscow's times and «7 дней» counted Moscow's day. The signed-in pages now wait for the zone
   (`src/routes/(app)/+layout.ts`). Found by the browser test of the zone.
5. **An amount that named only a card found no product, and landed on a made-up one.** Wildberries' advertising statistics and Ozon's
   accruals name a product by its card alone (`nmId`, the SKU). The matcher looked a card up only together with its size, and an amount
   it could not match was put on a product made of an empty number (`n:<account>/`): one nameless row of «По товарам» collected the
   advertising and the fees of every such card. Now a card names its one product — from the catalogue, or from the period's sales of that
   card (an Ozon sale gives the SKU and the article) — and a card of several sizes or one nobody names is no product's
   (`TestAnAmountThatNamesOnlyACardIsTheCardsOneProduct`, `TestAChargeThatNamesOnlyACardIsTheProductTheSalesOfThatCardAreCountedFor`).
   Plan 11's Ozon browser test passed before only through that made-up product; it passes now unchanged, for the right reason.
6. **The campaigns of a product opened by a press were never shown**: a press opens the details without loading the page again, so the
   page had no campaigns for the product. The page now reads them for the product pressed.
7. **The snapshot writer of a release left the newest tables empty**: the database of release 0.0.17 (`testdata/0011.db`) holds no row of
   Plan 11's tables. The writer now also writes a money document with a charge, a control total, a marketplace's name, a campaign with its
   spend and a second key, so the snapshot of this release and every later one holds them
   (`TestTheSnapshotMakerWritesRowsOfTheMoneyAndTheAdvertising`).
8. **The browser tests' Wildberries token lacked «Продвижение»**: every spec's Wildberries card would have shown the note of a missing
   category. The token now opens all six categories; a token without it is named in the one test about it.
9. **The fake Яндекс Маркет could not give advertising**: a control call `money/advertise` now puts a `boost` row and a campaign row into
   its services report, for the smoke test.
10. `check.go`'s targets lacked the seller's profile; `money.sql.go` was missing from the list of generated files — both fixed.
11. **Found by the smoke test, fixed:** on «Обзор» at 1280 pixels the card «Продажи за 30 дней» let an amount run past its border (the
    figures' label column took the room its amount needed; the amount column is now never narrower than its amount, `ProfitFacts`);
    «Журнал запросов» named every request for a file by its link «{label file}», a report's file too (the page now says «файл по ссылке
    маркетплейса», and the «?» of «Запрос» says why the link's address is not written). Both older than this plan.
12. **Left as they are:** README «Подключение Ozon» says «семь видов запросов» while its table has twelve (before this plan);
    `docs/yandex.md` on `main` is not formatter-clean (its Plan 11 table is kept as `main` has it); the made-up day counts one party per
    job while a job's accounts run in parallel.

## Choices no document sources

Each is marked in a code comment and listed in register item 48, to be checked on the first real accounts. Wildberries: `updSum` read as
whole roubles; a charge without `updTime` on its window's last day; a charge's day the Moscow day of `updTime`; a zero `updSum` skipped,
a negative one refused; any `400` of `upd` or `fullstats` taken as the refusal for age; a window of one day asked as two; every campaign in
the statuses 7, 9 and 11 asked in `fullstats`. Ozon's cabinet: a new token asked when a tenth of its life is left; a call refused with any
`4xx` but `404` and `429` asks one new token and is repeated once; pages of 100; the `expense` file's columns by place, the pay-per-order
reports' by name; a report looked at every 5 seconds for at most 5 minutes; both limits counted for every account together, with
`expense` and both pay-per-order reports counted as exports; no refusal for age recognised. Яндекс Маркет: `BONUS_PAID` taken as part of
`SERVICE_PRICE`.

## Tests

- **Changed, with their cause:**
    - `internal/server/alone_wyotest_test.go` — two accounts of two sellers (cause: «Found while implementing», 2).
    - The Ozon token tests — a token of one day («Found», 3).
    - `internal/httpapi/advertising_test.go` (`TestTheCampaignsOfAPeriodAndTheProfitsAdvertisingAreAnswered`) — the account now has a
      product of the card 100. The test put spend on a card no catalogue held and expected it to be a product's; that held only through the
      made-up product («Found», 5). Its checks are unchanged.
    - `internal/settings/zone_test.go` (`TestAZoneOutsideTheListIsRefusedAndChangesNothing`) — the zone refused was New York's, which
      the list now holds on purpose; it is now `US/Eastern`, a name Go knows and the list does not, so the test still proves the refusal.
    - `src/lib/i18n/zone.test.ts` — a zone without wyo's text is named by the browser's short name (the country, or the city in a
      country of several zones: «Германия», not «Центральная Европа»), so the 418 zones' names differ; Tokyo's stays «Япония».
    - `e2e/specs/time-zone.spec.ts` — the zone is chosen through the search box, not a plain drop-down.
    - `e2e/specs/time-zone.spec.ts` — a journal entry is found by its table row: the journal draws each entry twice, as a table row and as
      a phone's card, so the bare attribute matched both.
- **The browser test of «Реклама» on «Прибыль»** has a limit of 60 seconds: one advertising reading asks Wildberries' statistics twice,
  and Wildberries takes one such request in 20 seconds (the journal showed the second request 20 seconds after the first).

- **Added to an existing test:** `e2e/specs/profit.spec.ts`, the «Обзор» test, checks that nothing runs past the card «Продажи за 30
  дней» (it failed before the fix, «Found», 11).

## Smoke test

Passed, 83 steps and checks: the three marketplaces with advertising, the Ozon second key added, refused and removed, «Реклама» on both
tabs (a product opened by a press too), the time zone before and after a choice, every page at 390 × 844 and 1280 × 800, no console
error, no raw key, no foreign request, no key or token of the cabinet in any page or answer, and no writing method in the fakes' call logs.
Report: `.agents/reports/wyo-advertising-spend-read-from-the-three-marketplaces-with-the-optional-ozon-advertising-key-smoke-test-report.md`.

## Rule R1

Before the push the whole tree, the names of the 267 files this commit changes and the commit message not yet on `origin/main` were
searched, from outside the repository, for every word of the maintainer's list. This commit adds none of them, and its message holds
none; the only hits are in files that hold them on `origin/main` too (marketplace PDF files under `docs/marketplaces/`, generated API
descriptions, the lock file, the register), with no more lines than there. The secret scan (`gitleaks detect --redact --config
.gitleaks.toml --log-opts origin/main..HEAD`) found no leaks once three made-up values were added to `.gitleaks.toml` by their exact
value: a control path of the fake Wildberries, a made-up second key of a test, and the new line of the compressed API description the
generator embeds (the old one is gone with the change of `api/wyo.yaml`).
