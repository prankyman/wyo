# Plan 8a report — the connection to a fulfilment centre switched off in every release and hidden from the owner

Plan: `.agents/plans/wyo-plan-8a-fulfilment-centre-connection-switched-off-and-hidden-from-the-owner.md` (register item 44).
Branch `feat/fulfilment-centre-connection-switched-off`, one commit, one pull request. No migration; constitution 1.9.0 → 1.10.0.

## Status

Built and tested locally (limited machine: 4 cores, 15 GB): every Go package the plan changed (with and without the `wyotest` tag;
the walk of every address and method of `internal/httpapi` runs longer than two minutes here and runs on the Mac mini), the
interface's changed test files and the 29 policy test files, the browser specs of the connection with the start flag (36 tests in 6
files), the specs of the switched-off screens, the two new specs, and the smoke test (below). **The whole gate passed on the Mac mini** (`pnpm remote:gate`, run `20261129-180929` of
`6b6a4a5`, 456 s): the commit messages, `pnpm precommit` (generated code up to date, lint, type checks with 0 errors, 228 interface
test files and every Go package with the coverage floors, the build; 390 s), the whole browser suite (51 s) and the memory measure.

## What was built

- **The switch (section A):** `internal/fulfilment/fcswitch`, one function `On(startFlag)`: `buildinfo.TestBuild && startFlag`, so a
  release build is off whatever it is given; the start flag `--test-fulfilment-centre` exists only in a `wyotest` build
  (`internal/config`; a release refuses it as an unknown flag and does not list it in `--help`). `GET /api/v1/meta` answers the
  required field `fulfilmentCentre`.
- **The wyo server with the switch off (section B):** the exchange is not started (its address never joins the outbound gate, its
  notification listener does not run), none of its jobs is scheduled (`App.Jobs`), it is no source of the bell, the engine's
  `ExchangeOn` is false, `POST /__test/exchange/run` does not exist; the 18 calls at the 12 addresses of the connection answer
  `404 {"error":{"code":"not_found"}}` with every method, signed in or not (`internal/httpapi/connection.go`; an address of its list
  the description does not have stops the start). Every other answer keeps its shape. Nothing stored is changed.
- **The wyo interface (section C):** one store `src/lib/stores/meta.svelte.ts` reads `GET /api/v1/meta` once (the layout's version
  comes from it too); `fulfilmentCentreShown()` is what every screen asks; `requireFulfilmentCentre()` makes `/external-api` and
  `/handovers` the interface's own «page not found». The menu's rule `needs: 'fulfilmentCentre'` (`shownNavItems`) drops
  «Передачи» and «Внешний API» from the left menu and the phone's «Ещё» sheet. «Обзор» has three steps, no card «Внешний API» and
  never asks for it; «Заказы» has no column «Обмен», no filter «Требуют внимания» and drops `?attention=true` of an address;
  an order's details have no exchange; «Журнал запросов» offers only the marketplaces in «Куда» and drops `?target=fulfilment`;
  the account card has no fact «Права ключа».
- **Texts (section C):** 17 keys rewritten without the connection (the marketplaces' help and key steps, the notifications' periods,
  the journal's help texts, «Обзор»'s next steps).
- **Browser specs (section E):** a worker option `fulfilmentCentre` (`e2e/fixtures/test.ts`) starts the wyo server with the flag; the
  six specs of the connection set it for their file; `fulfilment-centre-hidden.spec.ts` (new) proves nothing of the connection is on
  any page with an account and an order, in the «Ещё» sheet, and that both pages are «page not found» — and fails, all three tests,
  when run with the switch on; `fulfilment-centre-pages.spec.ts` (new) runs the outside-requests and security-policy checks on the
  two hidden pages with the switch on (`e2e/helpers/screen-checks.ts` holds both checks once). The screen sweep measures the two
  hidden pages in their own specs (switch on) and every other page with it off.
- **Documents (section D):** README section 12 removed and 13–17 renumbered with every reference, the description and sections 1,
  7–11 without the connection (1 830 → 1 253 lines); `readme-policy.test.ts` widened; notes in `docs/external-api.md`,
  `docs/fulfilment-centre-api.md`, `docs/wildberries.md`, `docs/ozon.md`, `docs/yandex.md`; `docs/development.md` names the switch,
  the flag and the specs; the constitution's amendment (Sync Impact Report 1.10.0); the `smoke-testing` skill's R3 step;
  `AGENTS.md`'s R3.

## Components

Created: `fcswitch.On` (Go), `httpapi.hideConnection`, `MetaState`/`meta`, `fulfilmentCentreShown()`, `requireFulfilmentCentre()`,
`shownNavItems()`, the test fixture `metaAnswer` (`src/test/support/meta.ts`), `expectEveryRequestToGoToTheWyoServer` and
`expectThePolicyToRefuseNothing` (`e2e/helpers/screen-checks.ts`, moved out of their two specs, not copied), the constant
`FULFILMENT_TARGET` (one place for the journal's load and page). Reused: `NAV_ITEM_DATA`, `buildinfo.TestBuild`, the API's access
table and `refusal.Code`, `DataList`, `Field`, `AccountCard`'s facts, SvelteKit's `error()` and the root `+error.svelte`, the screens
table, `visitScreen`, the fakes' helpers.

## Tests

New: `TestTheConnectionToAFulfilmentCentreIsOffInEveryReleaseBuild`, `TestATestBuildSwitchesTheConnectionOnOnlyByItsStartFlag`,
`TestAReleasedServerWithAStoredExternalApiStartsNoExchangeAndListsNoFulfilmentCentre`,
`TestTheConnectionsAddressesAnswerNotFoundWhileTheSwitchIsOff`, `TestTheJournalLeavesOutTheRowsOfTheConnectionWhileItIsSwitchedOff`,
`TestAnAccountsMissingLevelsLeaveOutTheOnesOnlyTheWritingNeedsWhileTheConnectionIsOff`, `TestTheLevelOnlyTheWritingNeedsIsPostingFBS`,
`TestTheLevelOnlyTheWritingNeedsIsTheProcessingOfOrders`, two cases of `TestLoad` (the flag), a case of `TestMeta`; interface: the
store's 5 tests, `shownNavItems` (2), the shell (2), «Обзор» (1) and its steps (1), the loads of «Заказы», «Журнал запросов»,
«Передачи» and «Внешний API» (one switched-off case each, 2 for «Внешний API»), «Заказы» (1), an order's details (1), the journal
page (1), the account card (1), `readme-policy` (1). Each was seen failing first.

**Tests changed only in how they start the wyo server** (the switch on, as the plan says): the canaries of the walks of
`internal/server` (`Config.Test.FulfilmentCentre = true`), `runnow_test.go`, the API's test kit (`apikit`: on by default), the
interface tests of «Обзор», «Заказы», the journal, the account card, an order's details, the loads (`meta` switched on in their
set-up), the six browser specs (`test.use({ fulfilmentCentre: true })`). Three tests counted the scheduled jobs as
`1+len(Engine.Jobs())+len(Exchange.Jobs())` for the made-up clock; they now count `len(app.Jobs())`, the jobs actually scheduled.

**Tests whose expected texts changed because the plan rewrote the text** (section D: the key instructions ask only for what the
readings need; the periods of the exchange are gone): `KeyHelpSteps.svelte.test.ts` (Яндекс Маркет's step no longer asks for
«Обработка заказов и учёт товаров»), `NotificationAddressCard.svelte.test.ts` and `notice-lines.test.ts` (30 minutes instead of
«5 minutes, or 30 while «Внешний API» is empty»).

## Smoke test

The built test build with the fakes, one browser (`smoke-testing` skill), twice on one data folder:

- **Without the flag, as a release:** a Wildberries, an Ozon and a Яндекс Маркет account added, their three orders read; «Обзор»,
  «Заказы», «Маркетплейсы», «Журнал запросов», «Настройки», «Мой профиль» at 1280 × 800 and 390 × 844 with screenshots — no console
  error, no raw text key, no sideways scroll at 390, no request but the wyo server's own, no key in a page, no link to the two pages
  and none of «фулфилмент», «Внешний API», «Передачи», «Обмен»; an order's details without the exchange; `/external-api` and
  `/handovers` are «page not found»; `GET /api/v1/external-api` is `404 not_found`; the journal holds no request to a fulfilment
  centre. 127 checks passed.
- **With `--test-fulfilment-centre`:** meta says `true`; every page passes the same four checks; «Внешний API» and «Передачи» are
  drawn and in the menu as before. 59 checks passed.

## Found while implementing

1. **«Обзор» said the keys could not be entered yet** (`overview.next`: «Этой возможности в программе пока нет»), stale since Plan 3:
   rewritten to send the owner to «Маркетплейсы» → «Добавить аккаунт»; `src/routes/(app)/page.svelte.test.ts`.
2. **The journal would still list the connection's rows** a database holds from before (requests to the fulfilment centre, and the
   exchange's own requests to a marketplace, jobs `exchange.*` and `external_api.*`) for up to 30 days, naming «Фулфилмент-центр»
   and «Обмен: …»: the journal's queries take the connection's place to leave out while the switch is off;
   `TestTheJournalLeavesOutTheRowsOfTheConnectionWhileItIsSwitchedOff`.
3. **The account card asked for writing levels** («нет уровня доступа «Posting FBS»» … «не доходят до фулфилмент-центра», and
   Яндекс Маркет's «Обработка заказов и учёт товаров»): each adapter declares `WriteCategories` (Ozon `posting_fbs_write`, Яндекс
   Маркет `orders_write`), and an account's answer leaves them out of its missing levels while the switch is off;
   `TestAnAccountsMissingLevelsLeaveOutTheOnesOnlyTheWritingNeedsWhileTheConnectionIsOff` and the two adapter tests.
4. **The key steps of Ozon and Яндекс Маркет asked for the writing level**, and four texts of the notifications gave the exchange's
   5-minute period; the smoke test's phone screenshot showed a fifth, `marketplace.yandex.notifications.intro` («раз в 5 минут или
   реже»): all rewritten (30 minutes without notifications).
5. **An address kept `?attention=true` or `?target=fulfilment`** would still filter the list with no chip on the screen: the loads
   drop them while the switch is off; the load tests of «Заказы» and «Журнал запросов».
6. **Playwright refuses a worker option inside a group of tests** («Cannot use({ fulfilmentCentre }) in a describe group, because it
   forces a new worker»): the two pages of the connection got `fulfilment-centre-pages.spec.ts`, and the two checks moved into one
   helper file instead of being written twice.
7. **The new spec's first run failed on its own selector** (`nav-more-sheet`): the slide-over panel writes its test id as
   `<id>-panel` (`src/lib/components/ui/SlideOverPanel.svelte:151`); the spec now asks for `nav-more-sheet-panel`.

## Deviations from the plan's words, and why

- **The switch reads `buildinfo.TestBuild`** instead of a pair of files with build tags in `internal/fulfilment`: `internal/buildinfo`
  is the one place that reads the tag, and a package with tagged files makes every package whose tests hold it run twice — the
  exchange's 39 test files among them. `fcswitch` is a package of its own for the same reason; it is the only new entry of
  `scripts/go/test-tag-packages.txt`.
- **The exchange's object is still made** while the switch is off — never started, no job scheduled — because «Заказы» and an
  order's details read the exchange states a database already holds through it, so those answers keep their shape (section B.3).
- **Two answers' contents follow the switch on the wyo server**, not only in the interface: the journal (finding 2) and an account's
  missing levels (finding 3); their shapes are unchanged and `api/wyo.yaml` changed only by `Meta.fulfilmentCentre`.

## Rule R1

Before the push, every word of the list the maintainer keeps outside the repository was searched in every tracked file and in the
commit message not yet on `origin/main`; nothing was found.
