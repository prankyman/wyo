# Plan 8a: the connection to a fulfilment centre switched off in every release and hidden from the owner — «Внешний API», the exchange and the hand-overs leave every screen and every text; their code and tests stay

> **Plan 8a** of the marketplace connector (product name **wyo**), repository `https://github.com/prankyman/wyo` (`~/projects/wyo`; paths
> without a prefix are from its root). Placed between Plan 8 (released 0.0.13) and Plan 9 (stock,
> `.agents/plans/wyo-stock-products-and-stock-read-from-the-marketplaces-stock-page-that-only-shows-wildberries-product-names.md`),
> which starts after this plan's release. Register item 44; the high-level plan `.agents/plans/Marketplace_connector_plan.md`, «The
> connection to a fulfilment centre — switched off (2026-11-29)». Written 2026-11-29 from `origin/main` at `4a06939`; its section
> «Today» is checked again on the day it starts.
>
> **Branch** `feat/fulfilment-centre-connection-switched-off`. One plan = one branch = one squashed commit = one pull request. The
> commit is `feat: the connection to a fulfilment centre switched off and hidden (Plan 8a)` — never `feat!:` and never a
> `BREAKING CHANGE:` footer; that the menu items «Передачи» and «Внешний API» are gone is said in the commit body as plain prose.
> **No database migration**: nothing stored is changed. Constitution: **MINOR**, the next free number at merge time (1.10.0 on the day
> of writing).

**Every AI agent implementing this plan follows the `AGENTS.md` principles, global (`~/.agents/AGENTS.md`) and project (`AGENTS.md`),
reads `.specify/memory/constitution.md` and `.agents/backlog.md` first, and uses the repository's testing skills for all test work:
`go-testing` (`.agents/skills/go-testing/SKILL.md`) for Go, `sveltekit-testing` (`.agents/skills/sveltekit-testing/SKILL.md`) for the
interface, `smoke-testing` (`.agents/skills/smoke-testing/SKILL.md`) for the smoke test.** Only the main agent runs `pnpm precommit`,
whole-codebase checks and full test suites; a subagent runs only its own test files and lints only its own changed files; at most
3 subagents at once; every subagent prompt repeats these two rules and the rule "everything is a component and is reused". **An issue
found on the way is fixed in this plan at once** (constitution, «Plan Implementation Workflow», step 2), and the report lists it under
«Found while implementing».

## Terms used below

- **The wyo server**, **the wyo interface**, **the owner**, **the fake fulfilment centre** — as in the constitution.
- **The connection** — everything Plans 4, 6, 6a and 8 built to work with a fulfilment centre's system: the setting «Внешний API», the
  one fulfilment-centre client (`internal/fulfilment`), the exchange (`internal/exchange`), the hand-overs (`internal/handover`), the
  fulfilment centre's notifications (`/hooks/fulfilment/{text}`), and their screens and texts.
- **The switch** — the one place that says whether the connection is on (section A). **Off** is the only state a release knows.
- **A release build** — the wyo server built without the Go build tag `wyotest`; **a test build** — built with it (the browser tests and
  the development runs use it).

## The maintainer's request and answers (2026-11-29) — nothing is open

- «there is no need to deal with the fulfillment center any longer. This feature will be, most probably - closed completely, but for
  now - just disabled and hidden from the user.»
- Asked whether hiding it is a plan of its own, done first: «Ok, do it first, create a new plan».
- «WYO -is only a window into the the marketplaces, a dashboard, an analytics tool, helping to see the sales picture, and necessity to
  replenish the stock»; the description sentence «can work with external fulfilment centres»: «No more, remove the sentence».
- The register items about a fulfilment centre stay open, marked on hold (done on 2026-11-29: items 5, 23, 24, 25, 27, 34, 35, 36, 37,
  38, 42, 43).
- **The choices this plan makes, each the cautious one:** the code and its tests stay and keep running, so the connection can be put back
  by one change and the complete removal is a later decision (item 44); nothing stored is deleted or changed, so a database that holds a
  filled «Внешний API» is upgraded untouched; the answers of the wyo server's own API keep their shapes, so only the interface hides.

## Today (to be checked again on the day the plan starts)

What the owner sees of the connection, read on 2026-11-29:

- **The menu** (`src/lib/nav/nav-items-data.ts:16,19`): «Передачи» (`/handovers`) and «Внешний API» (`/external-api`), shown always;
  neither has a phone tab.
- **The pages** `src/routes/(app)/external-api/` (components `src/lib/components/external-api/`) and `src/routes/(app)/handovers/`
  (components `src/lib/components/handovers/`), always reachable.
- **«Обзор»** (`src/routes/(app)/+page.svelte`): the card «Внешний API» (`src/lib/overview/external-api-card.ts`, from
  `GET /api/v1/overview/external-api`), always drawn; the fourth step «Внешний API (по желанию)» (`src/lib/overview/steps.ts:6,18-21`)
  and the next-step text `overview.nextApi`.
- **«Заказы»** (`src/routes/(app)/orders/+page.svelte`): the column «Обмен» (line 103) with `ExchangeStateBadge` or «не передаётся»
  (lines 369-377), always present — with «Внешний API» empty every FBS row shows «не передан»; the filter «Требуют внимания» (lines
  300-313, chip at line 159), which counts only rows of `exchange_orders` (`internal/store/queries/orders.sql:84-87,107-110`); the
  order's details draw `OrderExchangeDetails` (`src/lib/components/orders/OrderDetails.svelte:121-130`).
- **«Журнал запросов»** (`src/routes/(app)/journal/+page.svelte:89-99`): the filter «Куда» offers «Фулфилмент-центр» always;
  `journal.help` names the fulfilment centre and `{menu:nav-external-api}`.
- **«Маркетплейсы»**: the account card's fact «Доступ» (`src/lib/components/marketplaces/AccountCard.svelte:104-109`), shown for an
  adapter with the exchange's writing parts; it exists only because the exchange writes.
- **The bell** (`src/lib/notifications/notice-lines.ts:23-60`): the notices `fc_*` come only while «Внешний API» is filled
  (`internal/exchange/notify.go:161-169`).
- **Texts:** `messages/ru.json` holds about 470 keys of the connection (`externalApi.*` 115, `exchange.*` 161, `handovers.*` 67,
  `notices.fc_*` about 39, `problem.*` 53, `parcels.*` 14, and others); 36 places write the menu tokens `{menu:nav-external-api}` or
  `{menu:nav-handovers}`; keys shown on other screens that name the fulfilment centre: `journal.help`, `orders.filter.attention.help`,
  `accounts.fact.access.help`, and marketplace keys about write access.
- **The wyo server:** `internal/server/app.go:246-257` builds the exchange, `:341` starts it, `:370-372` adds its jobs;
  `internal/exchange/exchange.go:140-160` lists the fulfilment centre's address on the outbound gate when a connection is stored;
  `internal/sync/engine.go:54-55,295-310` reads faster while it is on. The addresses of the connection: `api/wyo.yaml:412-640`
  (`/api/v1/external-api*`, `/api/v1/handovers*`, `/api/v1/orders/{id}/exchange/retry`, `/api/v1/overview/external-api`,
  `/hooks/fulfilment/{text}`).
- **Documents:** `README.md` line 6 (English) and line 22 («Программа в том числе может работать с внешними фулфилмент-центрами»),
  line 28 («Не общается ни с кем, кроме маркетплейсов, пока настройка «Внешний API» не заполнена»), section 12 «Работа с
  фулфилмент-центром» (lines 1233-1721) and parts of sections 7, 8, 9 and 11; `docs/external-api.md`, `docs/fulfilment-centre-api.md`,
  parts of `docs/wildberries.md`, `docs/ozon.md`, `docs/yandex.md`, `docs/development.md`.
- **Tests that walk the connection:** Go — `internal/exchange` (39 files), `internal/handover`, `internal/fulfilment`,
  `internal/fakes/fulfilment`, and parts of `internal/httpapi`, `internal/store`, `internal/server` (the canaries of the walks),
  `internal/archtest`; interface — 40 test files, 22 of them in the three component folders; browser — `e2e/specs/external-api.spec.ts`,
  `handovers.spec.ts`, `exchange.spec.ts`, `exchange-ozon.spec.ts`, `exchange-yandex.spec.ts`, and the rows of `/handovers` and
  `/external-api` in `e2e/support/screens.ts:31,33`.

## Stage 0 — Premises (each failure stops the stage and asks the maintainer)

1. `nproc` and `free -g` decide the test flow (`AGENTS.md`, "The test flow of every plan").
2. «Today» is read again; a screen or text of the connection not listed there is added to this plan's lists before any code.

## A. The switch — one place, off in every release

1. **In Go, one function** in `internal/fulfilment` says whether the connection is on: in a release build it is always **off**
   (a file with the build tag `!wyotest` that returns `false` and reads nothing); in a test build it is on only when the wyo server was
   started with the start flag `--test-fulfilment-centre` (a file with the tag `wyotest`). Nothing else decides it, and no setting, file,
   variable of the environment or address of the wyo server's own API can turn it on in a release.
2. **The wyo server tells the wyo interface once:** `GET /api/v1/meta` gains the field `fulfilmentCentre` (a yes or no, required), read
   by the interface once at start into one store; one function, `fulfilmentCentreShown()`, is what every screen asks. The menu's data
   gains a rule for the two items (`needs: 'fulfilmentCentre'`), so the menu, the phone strip and the translation of menu tokens follow
   from the one list, as the list's own comment says.

## B. The wyo server with the switch off

1. **The exchange is not built and not started:** no job of `internal/exchange` or `internal/handover` is scheduled, the listener of
   the fulfilment centre's notifications is not started, the engine reads at the periods it uses while «Внешний API» is empty
   (`ExchangeOn` is false), and the outbound gate lists no fulfilment centre's address — **even when the database holds a filled
   «Внешний API»**, whose row stays as it is and is never read.
2. **The connection's addresses answer as addresses that do not exist:** `/api/v1/external-api` and its four sub-addresses,
   `/api/v1/handovers` and its sub-addresses, `/api/v1/orders/{id}/exchange/retry`, `/api/v1/overview/external-api` and
   `/hooks/fulfilment/{text}` answer `404` with `{"error":{"code":"not_found"}}`, exactly as an unknown `/api/…` address does.
3. **Every other answer keeps its shape:** the order list, an order's details and `GET /api/v1/marketplaces` carry their exchange fields
   as today; the interface does not draw them (section C). Nothing in `api/wyo.yaml` changes but `Meta.fulfilmentCentre`.
4. **Nothing stored changes:** no migration; no row is deleted; the fulfilment centre's key stays encrypted where it is.

## C. The wyo interface with the switch off

Each piece below is drawn only when `fulfilmentCentreShown()` is true:

- the menu items «Передачи» and «Внешний API»; their pages answer with the wyo interface's own «page not found» when opened by address;
- on «Обзор»: the card «Внешний API», the step «Внешний API (по желанию)» (the steps become three) and the next-step text
  `overview.nextApi`, with its links to «Требуют внимания» and «Передачи»;
- on «Заказы»: the column «Обмен» with its badges and its legend, the filter «Требуют внимания» with its chip, and the exchange part of
  an order's details (`OrderExchangeDetails`, «Повторить»);
- on «Журнал запросов»: the choice «Фулфилмент-центр» of the filter «Куда»;
- on «Маркетплейсы»: the account card's fact «Доступ».

**Texts:** every text the owner can see with the switch off names no fulfilment centre, no «Внешний API», no «Передачи» and no
«Обмен» — `journal.help`, `orders.filter.attention.help` (hidden with its filter), `accounts.fact.access.help` (hidden with its fact)
and every other key such a screen draws are rewritten by the help-text rules (constitution, «Help texts»), without the connection. The
keys that only the hidden screens draw stay as they are. A menu token of a hidden item (`{menu:nav-external-api}`,
`{menu:nav-handovers}`) stays only in texts of hidden screens.

## D. The description, the README and the documents

- **The description loses «can work with external fulfilment centres»:** `README.md` line 6 (English) and line 22 (Russian); the line
  28 becomes «Не общается ни с кем, кроме маркетплейсов и адреса, с которого приходят обновления wyo».
- **`README.md`:** section 12 «Работа с фулфилмент-центром» is removed and the sections after it are renumbered with every reference to
  them; the parts of sections 7, 8, 9 and 11 about «Внешний API», the exchange, the hand-overs and the key's write access for them are
  removed; a token's or key's instructions ask only for what the readings need. The README names no hidden page or menu item
  (`readme-policy.test.ts` widened: an item hidden by the switch counts as not existing).
- **`docs/external-api.md` and `docs/fulfilment-centre-api.md`** keep their text for whoever works on the code and begin with one
  paragraph: the connection is switched off in every release since Plan 8a; the test build's start flag switches it on for its tests.
  `docs/wildberries.md`, `docs/ozon.md` and `docs/yandex.md` mark their sections of writing requests the same way;
  `docs/development.md` names the switch, the start flag and which browser specs use it.
- **The constitution (MINOR):** «The project» describes wyo as the maintainer did on 2026-11-29 (a window into the marketplaces, a
  dashboard, an analytics tool) and loses the exchange; R1 loses «The program's description says … that it «can work with external
  fulfilment centres»»; R2 says it binds the switched-off code; R3: in a release the program talks only to the marketplaces and the
  release address, with the tests of section E named; IX: the fulfilment centre's purpose is never filled in a release; XI: the faster
  readings happen only while the connection is on, which a release never is; XII gains, first, «Switched off (Plan 8a)» with the switch
  and its tests, and says that the rest of it binds the switched-off code. The Sync Impact Report records the amendment and the
  maintainer's words.
- **The skills:** `smoke-testing` — the step of rule R3 reads «no request leaves for anything but the fake marketplaces» and still checks
  that the fake fulfilment centre received nothing; any text of the three skills that describes the connection as working says it is
  switched off and how its tests switch it on. `AGENTS.md` is checked and changed only where it describes the connection as working.

## E. Tests (written before the code they check, failing first)

- **Go, the switch:** `TestTheConnectionToAFulfilmentCentreIsOffInEveryReleaseBuild` (the release file returns off, whatever the start
  flags say) and `TestATestBuildSwitchesTheConnectionOnOnlyByItsStartFlag` (`internal/fulfilment`).
- **Go, the released wyo server:** `TestAReleasedServerWithAStoredExternalApiStartsNoExchangeAndListsNoFulfilmentCentre`
  (`internal/server`: a database with a filled «Внешний API» and open orders; a made-up hour of the engine; the fake fulfilment centre
  receives nothing, the outbound gate lists no fulfilment centre, no job of the exchange ran, the stored row is unchanged) and
  `TestTheConnectionsAddressesAnswerNotFoundWhileTheSwitchIsOff` (`internal/httpapi`, one table of every address of section B.2);
  `GET /api/v1/meta` with `fulfilmentCentre` both ways.
- **The existing tests stay as they are** and keep proving the switched-off code: the Go tests of the exchange build it directly; every
  test that starts a wyo server to walk the connection (the canaries of `internal/server`, the browser specs of «Today») starts it with
  the switch on. A test changes only where it starts the server, never in what it checks.
- **Interface unit tests:** the menu, «Обзор», «Заказы», an order's details, «Журнал запросов» and the account card — each once with
  the switch off (the pieces of section C absent) beside its existing cases with it on; `fulfilmentCentreShown()` both ways; the
  policy tests green, `readme-policy` widened, `message-bundles` (no key left unused).
- **Browser tests:** the specs of the connection run against a test build started with `--test-fulfilment-centre`, every other spec
  against a test build without it, as a release is; a new spec `e2e/specs/fulfilment-centre-hidden.spec.ts` opens every row of
  `e2e/support/screens.ts` that exists with the switch off and finds no link to `/external-api` or `/handovers` and none of the words
  «фулфилмент», «Внешний API», «Передачи», «Обмен» on the screen; `/external-api` and `/handovers` opened by address show «page not
  found»; the screen sweep measures the two hidden pages with the switch on and every other page with it off.

## Components and functions

**Created:** the switch's one function in Go (section A.1) and `fulfilmentCentreShown()` in the interface (section A.2), each with its
test. **Reused:** the one menu list `NAV_ITEM_DATA` and its rules, `menuPlaceText`, the steps of «Обзор», `DataList` and
`ColumnHeading` of «Заказы», `FilterSection`, `AccountCard`, the outbound gate, the engine, the wyo interface's «page not found». No
component is copied.

## Stages, smoke test, gate

1. Stage 0, the premises. 2. The switch in Go and its tests. 3. The wyo server with the switch off (section B) and its tests. 4.
   `Meta.fulfilmentCentre`, `fulfilmentCentreShown()` and the menu's rule. 5. The screens of section C and their tests. 6. The texts of
   section C. 7. The browser specs: the start flag for the connection's specs, the new hidden spec, the screen sweep. 8. The README,
   `docs/`, the constitution, the skills, `AGENTS.md`. 9. The smoke test, then the gate.

- A progress checklist naming each stage's work is printed after every stage.
- **Smoke test** (the `smoke-testing` skill; locally, the built wyo server in test mode WITHOUT the start flag, with the fakes): every
  page at a computer's width and at 390 × 844 with screenshots — no menu item, card, column, filter, step, fact or text of the
  connection; `/external-api` and `/handovers` by address show «page not found»; a Wildberries, an Ozon and a Яндекс Маркет account read
  their orders; the console, the raw-key check and the outside-request check after every screen; the fake fulfilment centre's call
  list is empty. Then once with the start flag: «Внешний API» and «Передачи» are there as before.
- **Gate:** the test flow of `AGENTS.md` (`pnpm remote:gate` on the Mac mini); the check of rule R1; squash; push; the pull request;
  the merge by the agent; the release run watched to its end; `main` pulled; the report, with «Found while implementing». At the merge
  item 44 says that the connection is switched off and hidden and that its complete removal stays open.

## Not in this plan

- **Removing the connection's code completely** — the maintainer's later decision («most probably - closed completely»), register
  item 44. Until then its tests keep running on the Mac mini.
- **The register items on hold** (5, 23, 24, 25, 27, 34, 35, 36, 37, 38, 42, 43) — they wait while the connection is switched off.
- **Anything of Plan 9** — it starts after this plan's release.

## Rules for every AI agent implementing this plan

1. Follow `~/.agents/AGENTS.md` and `AGENTS.md`; read `.specify/memory/constitution.md` and `.agents/backlog.md` before the first
   edit.
2. Use `go-testing`, `sveltekit-testing` and `smoke-testing`; tests first, failing first; never change what a test checks to make it
   pass — an existing test changes only in how it starts the wyo server (section E).
3. `pnpm` and the scripts of `package.json` only; no command over 2 minutes except a run in GitHub Actions; heavy checks only by the
   main agent; at most 3 subagents, each told these rules.
4. No migration; no stored row changed or deleted; no key in a log, a journal row, an answer or an error.
5. Everything is a component and is reused: one switch in Go, one function in the interface, the one menu list; search before writing.
   Every subagent prompt repeats this rule.
6. No fulfilment product named anywhere (rule R1) — the check before every push; this plan removes words, it never adds a name.
7. A release build can never switch the connection on.
8. No test, no development run and no pipeline run calls a real marketplace or a real fulfilment centre.
9. An issue found on the way is fixed in this plan at once, or goes to the register with its reason when it cannot be; the report lists
   every finding under «Found while implementing».
10. Every visible text is a key of `messages/ru.json`, written by the help-text rules; name the program every time; code is written
    mobile-first (390 × 844 first).
11. One branch, one commit, no `!` and no `BREAKING CHANGE:` without the maintainer's yes; a progress checklist after each stage; the
    final report starts with Done / Not Done.

## Estimate (inference, not a sourced fact)

Two small switch functions, one field of `Meta`, six screens taught to hide a piece, about a dozen texts rewritten, one README section
removed and four trimmed, two new Go tests, one new browser spec. The largest work is the browser specs' start flag and the README.
