<!--
Sync Impact Report:
- Version change: 1.17.0 → 1.18.0 (MINOR) — Plan 16
  (`.agents/plans/wyo-megamarket-sales-the-financial-report-loaded-by-the-owner-advertising-and-profit.md`). A principle widened,
  nothing removed: XIV gains the money document the owner loads from a file the marketplace's cabinet gives (`money.file`), read by its
  adapter alone and stored and counted as a read one; the profit of a marketplace whose API gives no payout, «не посчитана» with the
  reason and the file to load until a loaded document covers the sale; the money of an order of several products split by wyo by the
  lines' prices; and the one Excel reader `adapterkit.Sheet`. Their tests named.
- Earlier: 1.16.0 → 1.17.0 (MINOR) — Plan 15
  (`.agents/plans/wyo-megamarket-key-adapter-dbs-and-click-and-collect-orders-products-stock-fake-megamarket.md`). Principles
  widened, nothing removed: VI gains Мегамаркет's three description files (`api/megamarket/`, saved from a browser when the site
  refuses a program); X gains an account's key carried in the body field its route names, the warehouses learned from orders, and the
  connector's schemes `dbs` and `pickup`, both packed by the seller; XI gains a marketplace whose limits are not written — the cautious
  one request a second and one in flight, named in its adapter — and the new orders read from 10 minutes before the last good reading;
  XIII gains a place whose stock the marketplace refuses, shown as not given, never as 0. Their tests named.
- Earlier: 1.15.0 → 1.16.0 (MINOR) — Plan 14
  (`.agents/plans/wyo-goods-on-the-way-to-the-marketplaces-warehouses-read-from-wildberries-ozon-and-yandex-market-for-the-purchase-list.md`).
  A principle widened, nothing removed: XIII «Stock» gains the goods on their way to the marketplaces' own warehouses — read through
  the part `supplies.read` (Wildberries' deliveries, Яндекс Маркет's supply requests) or as numbers of the stock (Ozon's analytics),
  shown, never created, changed or cancelled, no such method generated; a delivery's units count as on the way only between leaving
  the seller and being accepted, by one rule; a delivery 30 days past its day stops counting and is shown; a key that does not open
  them shows «не видно», never 0; its tests named.
- Earlier: 1.14.0 → 1.15.0 (MINOR) — Plan 13
  (`.agents/plans/wyo-purchasing-page-sales-speed-days-of-stock-what-to-buy-and-when-the-purchase-list-file-and-advertising-statistics.md`).
  A principle added, one widened, nothing removed: XV «Закупка» — the purchase numbers are counted by wyo from what it read and from the
  owner's numbers, and are marked so; one speed function and one purchase function, in whole numbers; a day not known counts as a day
  with stock; a real warehouse is counted once by its largest number, everywhere; the owner's numbers are the owner's, never sent
  anywhere; nothing is ordered from a supplier or written to a marketplace; red and orange of «Пора заказать» by the maintainer's answer
  of 2026-12-03; its tests named. XIV «Sales and money» gains the advertising statistics: kept as the marketplaces give them, never
  worked out, never counted as money. «Where code lives» gained `internal/purchase`.
- Earlier: 1.13.0 → 1.14.0 (MINOR) — Plan 12
  (`.agents/plans/wyo-advertising-spend-read-from-the-three-marketplaces-with-the-optional-ozon-advertising-key.md`). Principles
  widened, nothing removed: XIV «Sales and money» gains the advertising — read through the part `advertising.read`, counted once from
  one source (the money document when it holds it, else the advertising's own list of charges; a cabinet's spend beside a money
  document that holds it is shown and never subtracted again; attributed spend counts in the products' profit only), an account's
  second key its own entry of the secret store under rule R4, a token got from a key in memory only, no advertising method that
  writes generated — and the owner's time zone. Principle VI names its one hand-written exception, the request for a token of Ozon's
  advertising cabinet. Principle XI keeps the budget per seller (the maintainer, 2026-12-03: «More shops, less requests per shop»).
  «Where code lives» gained `internal/zone`, `internal/marketplace/ozon/performance` and `internal/fakes/ozonperformance`.
- Earlier: 1.12.0 → 1.13.0 (MINOR) — Plan 11
  (`.agents/plans/wyo-money-the-marketplaces-financial-reports-final-numbers-delivery-storage-fines-and-every-other-charge.md`,
  section F). A principle widened, nothing removed: XIV «Sales and money» gains the money documents — Wildberries' weekly
  realization report, Ozon's accruals of a day, Яндекс Маркет's report «Отчет по стоимости услуг» — read once a day and for 12
  months back; a final amount from a money document replaces the preliminary one and the quick reading never undoes it; a document
  read again replaces its rows whole; a charge counts once, from one source, never from two documents that show the same money; a
  charge beyond the payouts is subtracted from the profit, and one without a product counts in the marketplace's profit only; a
  control total marks a document and never corrects it; a file of a marketplace is fetched through the one gate without the key, and
  a link on a host the adapter does not declare is refused and journaled by its host alone; its tests named. Principle X names the
  part `money.read`. «Where code lives» gained `internal/money`.
- Earlier: 1.11.0 → 1.12.0 (MINOR) — Plan 10
  (`.agents/plans/wyo-sales-returns-order-prices-cost-price-and-the-profit-page-with-preliminary-numbers.md`). A principle added,
  nothing removed: XIV «Sales and money» — sales, returns and money are read from every marketplace and shown, never written;
  money is whole kopecks, never a floating-point number; an amount the marketplace does not give is empty and never worked out,
  and a difference wyo works out is marked as wyo's; a preliminary amount is marked; profit is shown only with a cost price for
  every unit sold, and a number wyo does not count says on the screen why and what the owner can do; one cost price per matched
  product from its start day; one profit function; a test order is counted in no total; its tests named. Principle X names the
  parts `sales.read` and `sales.named`. «Where code lives» gained `internal/sales`, `internal/profit`, `src/lib/money`,
  `src/lib/files`.
- Earlier: 1.10.0 → 1.11.0 (MINOR) — Plan 9
  (`.agents/plans/wyo-stock-products-and-stock-read-from-the-marketplaces-stock-page-that-only-shows-wildberries-product-names.md`;
  the maintainer, 2026-11-29: «WYO now only reads and analyzes»; asked whether wyo only reads and shows stock and never writes a
  number to a marketplace: «Yes»). A principle added, nothing removed: XIII «Stock» — products and stock are read from every
  marketplace and shown, a number the marketplace does not give is shown empty and never worked out, the one matching rule of a
  product across marketplaces (a shared barcode, then the article of a product without barcodes), and wyo never writes a
  marketplace's stock or products, no writing method of either generated; its tests named. Principle X: the contract's parts
  `products.read` and `stock.read` are driven, and `stock.push`, `supplies.request`, `supplies.contents` left the contract. «Where
  code lives» gained `internal/stock`.
- Earlier: 1.9.0 → 1.10.0 (MINOR) — Plan 8a
  (`.agents/plans/wyo-plan-8a-fulfilment-centre-connection-switched-off-and-hidden-from-the-owner.md`; the maintainer,
  2026-11-29: «there is no need to deal with the fulfillment center any longer. This feature will be, most probably - closed
  completely, but for now - just disabled and hidden from the user»; «WYO -is only a window into the the marketplaces, a
  dashboard, an analytics tool, helping to see the sales picture, and necessity to replenish the stock»; the description sentence
  «can work with external fulfilment centres»: «No more, remove the sentence»). «The project» describes wyo so and loses the
  exchange; R1 loses the description sentence; R2 binds the switched-off code; R3: a release talks only to the marketplaces and
  the release address, its tests named; IX: the fulfilment centre's purpose is never filled in a release; XI: the faster
  readings come only while the connection is on, which no release is; XII gains «Switched off (Plan 8a)» first (the one switch,
  the start flag of a test build, the hidden addresses, screens and texts, an adapter's WriteCategories) with its tests, and
  says that the rest of it binds the switched-off code; «Where code lives» gains `internal/fulfilment/fcswitch`; «The seller's
  instructions» lose «External API». Nothing removed from the code's rules.
- Earlier: 1.8.0 → 1.9.0 (MINOR) — Plan 8
  (`.agents/plans/wyo-yandex-market-fbs-and-express-exchange-with-a-fulfilment-centre-codes-labels-daily-shipment-courier-code.md`):
  rules widened, nothing removed. Principle XII: the codes inside the packing report (`CodesInPack`), the final «ready» write
  (`orders.ready`, one function that can write nothing else), a batch the marketplace makes alone (found, compared both ways,
  confirmed, never changed), the courier-code hand-over (`orders.courier_code`) and the code never kept, the label size the
  fulfilment centre's («the wyo server chooses nothing the fulfilment centre names»), the test mark passed on, an order whose
  marketplace status waits never sent; their tests named. Principle X names the new parts.
- Earlier: 1.7.0 → 1.8.0 (MINOR) — the maintainer, 2026-11-19: «гонять финальные тесты сначала на mac mini m4 … а на GH -
  отключи их все, ибо он страшно медленный» (register item 39; plan
  `.agents/plans/wyo-final-tests-on-the-mac-mini-github-actions-only-builds-and-releases.md`). «Plan Implementation Workflow», steps
  3, 5 and 7: the whole gate runs on the Mac mini (`pnpm remote:gate`) on every machine, and only a commit it passed is pushed;
  GitHub Actions scans for secrets, tests the installer and releases, and does not check the Mac's run (the maintainer, 2026-11-19:
  «сделай так же, без отметки»); a pull request merges only when its run's own conclusion is `success`. Nothing removed.
- Earlier: 1.6.0 → 1.7.0 (MINOR) — Plan 7
  (`.agents/plans/wyo-yandex-market-key-reading-orders-notifications-safety-read-test-orders-fake-yandex-market.md`): rules
  widened, nothing removed. Principle VI names Яндекс Маркет's tree of description files, its comparison by commit and the rule
  «join» of the temporary copy; principle X — the parts `orders.changes`, `orders.named`, `notifications.receive`, a limit
  group's own limit status, wait form and cost of a server error, the requests of an account at once, a marketplace's own
  program header, shops, and «a test order is counted in no total» (`TestATestOrderIsCountedInNoTotal`); principle XI — the
  limiter of requests at once, the safety read and its periods, the notified orders read at once; rule R5's header test is one
  table over every adapter; the 1.6.0 rule names its built test (`TestEveryPlanReportListsWhatWasFoundWhileImplementing`);
  «Where code lives» gained `internal/marketplace/yandex`, `internal/fakes/yandex`, `internal/notify`, `api/yandex/`.
- Earlier: 1.5.0 → 1.6.0 (MINOR) — the maintainer, 2026-11-19: «Add to wyo constitution principles, if not there yet, that
  if executing plan implementation model finds issues during implementation, it must resolve them, if possible, at once, while
  implementing the current plan!» A rule tightened, nothing removed: «Plan Implementation Workflow», step 2 — an issue found on the
  way is fixed in the plan at once, or, when it cannot be fixed inside the plan, goes to the register with its reason; the plan's
  report lists every finding under «Found while implementing». Its policy test
  (`TestEveryPlanReportListsWhatWasFoundWhileImplementing`) was added by Plan 7.
- Earlier: 1.4.0 → 1.5.0 (MINOR) — Plan 6
  (`.agents/plans/wyo-ozon-fbs-exchange-with-a-fulfilment-centre-codes-packing-labels-shipment.md`): a rule widened, nothing
  removed. Principle XII: the exchange's flow is chosen by the parts an adapter claims (a marketplace that confirms an order, or one
  whose label exists only after the packing is reported), a marketplace may declare that a second sending of codes replaces the
  first, a batch is made to hold exactly the hand-over's orders and no others, an adapter declares which of the six hand-over steps it
  needs, and a label file is fetched without the key and only from the domain the adapter declares; principle IX: that domain is
  listed in the one list, as a wildcard entry (`*.ozone.ru`, https only, never the bare domain).
- Earlier: 1.3.0 → 1.4.0 (MINOR) — Plan 5
  (`.agents/plans/wyo-ozon-key-reading-adapter-orders-with-several-products-fake-ozon.md`): principle VI names Ozon's
  description file, the comparison of its later versions and the corrected temporary copy its generator reads (the
  maintainer, 2026-11-18: «Yes, fix them in a temporary copy, use the generator. Fix whatever must be fixed.»); principle IX —
  the marketplaces' hosts are declared by the adapters and listed by the gate in one place; principle X — keys of several
  fields packed by one function, order lines, the marketplace's own deadline, the adapter's declared limit headers and
  hosts, its own refusals and notes, the contract suite run for Ozon; principle XI — one lock per account, an order written
  only when something of it changed; rules R5 and R6 name their tests for every adapter; «Where code lives» gained
  `internal/marketplace/ozon`, `internal/adapterkit`, `internal/specfix`, `tools/specfix`, `internal/fakes/ozon`, `api/ozon/`.
- Earlier: 1.2.0 → 1.3.0 (MINOR) — Plan 4
  (`.agents/plans/wyo-external-api-wildberries-fbs-exchange-with-a-fulfilment-centre-orders-stickers-codes-hand-over.md`): principle
  XII (the exchange with a fulfilment centre: alone by default, one client, never a blind write, never a cancellation at a
  marketplace) added with its tests; rule R6's test of the neutral API's one client is built; principle IX lists the fulfilment
  centre's purpose; «Where code lives» gained `internal/fulfilment`, `internal/exchange`, `internal/handover`.
- Earlier: 1.1.1 → 1.2.0 (MINOR) — Plan 3
  (`.agents/plans/wyo-wildberries-keys-adapter-synchronisation-engine-order-list-request-journal.md`): principles X (one adapter
  contract, one contract test suite) and XI (one synchronisation engine: one caller, one budget, one journal) added with their tests;
  rules R5 and R6 name their tests; the updater's copy of the database is made while the wyo server runs (principle VIII).
- Earlier: 1.1.0 → 1.1.1 (PATCH) — the maintainer, 2026-11-18: «Yes, I want the change!» (no second wait of about
  7 minutes after a merge) — a push to main no longer reruns the gate and the installer job on files their pull request's run already passed;
  «The pipeline» describes it, and the release's signing and installer steps of Plan 2.
- Earlier: 1.0.0 → 1.1.0 (MINOR) — Plan 2
  (`.agents/plans/wyo-program-go-server-embedded-interface-database-owner-sign-in-installer-https-updates-signed-release.md`):
  principles VIII (a seller's database is upgraded in place, for ever) and IX (every outgoing call goes through one gate) added with
  their tests; rule R3's Go test named; help-text rule 9's menu-place tokens arrived with the menu; «Where code lives» gained the
  packages of the database, the sign-in, the release and the installer.
- Earlier: none → 1.0.0 — the first version (Plan 1,
  `.agents/plans/wyo-repository-set-up-agent-rules-skills-constitution-tools-component-library-theme-fakes-fulfilment-centre-api.md`;
  the maintainer, 2026-11-17: «Don't forget to copy all the rules and skills and constitution from [the other] project, and then modify
  them according to technologies used here (GoLang, for example) so the coding is done in very similar way.» and «everything is a
  component, strict linting and checking, TDD, etc. Reusability and testability is a must!»). It is short on purpose: the maintainer's
  other repository's constitution grew to thousands of lines because every plan appended its details to it. Here a plan's details go to
  `docs/`; this file holds only rules that bind every plan.
- Principles added: R1 to R7 of the high-level plan as the first principles, each with the test that enforces it; I Language (Russian
  only, the machinery for more); II Test-first development with two coverage tiers on both sides; III Everything is a component and is
  reused; IV A rule is not finished until a policy test enforces it; V The browser holds no secret and calls nothing but the wyo server;
  VI Facts about a marketplace come only from its official documents; VII Language discipline of the code (TypeScript and Go).
- Carried over from the maintainer's other repository, rewritten for a Go server with a SvelteKit interface: test economy; forms; press
  feedback and single submission; one window component and the window's buttons; one vertical gap; mobile-first at 390 × 844 with
  44-pixel tap targets and a measured screens table; the nine help-text rules; commit messages; the plan implementation workflow; the
  agent interaction rule; governance. Left behind: its principles about its own subject, its accounts, roles and companies, its seed and
  staging rules, its deployment, its remote machines.
- Where the other text contradicted itself, one answer is written: branches are `feat/`, `fix/`, `chore/`, `docs/`, `refactor/`; the
  whole gate runs once at the end of a plan, not after every change.
- Templates requiring updates: None
- Follow-up TODOs: the policy test of rule R7 (the register).
-->

# wyo Constitution

## The project

**wyo** is a free, open-source marketplace connector: a program a marketplace seller installs on a server the seller owns or rents.
After the seller types the marketplaces' own keys, it periodically reads the seller's orders from the marketplaces and shows them in
one list: a window into the marketplaces, a dashboard and an analytics tool that helps to see the sales picture and when the stock
must be replenished (the maintainer, 2026-11-29). It only reads. The connection to a fulfilment centre that Plans 4, 6, 6a and 8
built («External API», the exchange, the hand-overs) is switched off in every release and hidden from the owner since Plan 8a; its
code stays, and its complete removal is the maintainer's later decision (register item 44). It is written in Go (the wyo server, one file) with a SvelteKit interface (the wyo
interface) carried inside that file. The marketplaces are Wildberries, Ozon and Яндекс Маркет; more follow (`.agents/plans/Marketplace_connector_plan.md`,
«Stages»).

- **The parts, always named so:** the wyo server; the wyo interface; the installer (Plan 2); the fake Wildberries, the fake Ozon,
  the fake Яндекс Маркет and the fake fulfilment centre (`cmd/wyofakes`). Never "the app".
- **The people:** the seller owns the server and types the keys; the owner is the person who signs in; the maintainer runs this project
  and decides its questions. A fulfilment centre's staff never install the program for a seller and never hold a seller's key.
- **The repository** is `https://github.com/prankyman/wyo`; the licence is Apache-2.0.
- **Plans** are in `.agents/plans/`; the register of requests and open decisions is `.agents/backlog.md`; research is in
  `.agents/research/`; a plan's details (screens, tables, calls) go to `docs/`, not to this file.

## Core Principles

### R1. No fulfilment product is named (NON-NEGOTIABLE)

No file, screen, text, example, test, commit message or package name of this repository names a fulfilment product, its website, its
domains or its owner. It also names neither the maintainer's other repository nor the words of that repository's own business. The
program's description says what it does; since 2026-11-29 it no longer says that it can work with external fulfilment centres (the
maintainer: «No more, remove the sentence»).

- **Test:** the check before every push (`AGENTS.md`, «The rules R1 to R7»): from outside the repository, every word of a list the
  maintainer keeps outside it is searched in every tracked file and in every commit message not yet on `origin/main`. The report of
  every plan states that the check ran and found nothing.
- A file copied from the maintainer's other repository loses every plan number, every date-and-name attribution and every comment
  pointing at the other project. "The maintainer" stands where a name stood. A dated reason is kept in neutral words («on 2026-11-07 the
  same bank fields had been drawn four times»).

### R2. The fulfilment-centre API is neutral (NON-NEGOTIABLE)

The connection to a fulfilment centre is switched off in every release (principle XII, «Switched off»); this rule binds its code,
which stays. The format the program speaks to a fulfilment centre's system is described in `docs/fulfilment-centre-api.md` and
`api/fulfilment-centre.yaml`, in this repository's own words, as a specification any fulfilment centre's system may implement. It names
no product and no marketplace: a marketplace is a code inside the data. «External API» takes any address and any key.

- **Test:** `reference-policy.test.ts` fails when the specification names a marketplace or a product.
- Only the fulfilment-centre client (`internal/fulfilment/`) knows this format; an architecture test keeps it so (R6).

### R3. Alone (NON-NEGOTIABLE)

A released wyo server talks only to the marketplaces and to the release address its updates come from: the connection to a
fulfilment centre is switched off there (principle XII), so even a database that holds a filled «External API» reaches no fulfilment
centre. It never sends anything anywhere else — no usage statistics, no update check that carries data about the installation, no
font or script fetched from another site. A test, a development run and a pipeline run never call a real marketplace or a real
fulfilment centre either: the fakes answer.

- **Tests:** the browser test «no request leaves for any address but the wyo server's own» (Plan 1; `no-outside-requests.spec.ts`,
  and `fulfilment-centre-pages.spec.ts` for the two pages of the connection switched on); a Go test of every outgoing call's address
  (principle IX, `internal/outbound`); `TestAReleasedServerWithAStoredExternalApiStartsNoExchangeAndListsNoFulfilmentCentre`
  (`internal/server`); the smoke test's step «no request leaves for anything but the fake marketplaces» (`smoke-testing` skill).

### R4. The seller installs it and types the keys (NON-NEGOTIABLE)

The program runs on a server the seller owns or rents, and only the seller's own people sign in. A marketplace key never leaves that
server: it is not sent to a fulfilment centre, not written to a log, not sent to the browser after it was saved — the interface shows
only the last four characters. Wildberries' own rule forbids handing the Personal token to third parties or using it in cloud services
and allows it in the seller's own programs deployed on the seller's own or rented infrastructure; the documents tell a fulfilment
centre's staff never to install the program for a seller or hold a seller's key.

- **Tests:** the canary test of the `go-testing` skill (a key never reaches a log line, a journal row, an answer of the wyo server's own
  API or a request to a fulfilment centre); the interface test that a key is drawn as its last four characters (the plan that builds the
  keys' screen names it); the smoke test's step on the last four characters.

### R5. Nothing is hidden from a marketplace (NON-NEGOTIABLE)

The program names itself and its version in every request, keeps inside each marketplace's documented request limits and waits as the
marketplace's answer tells it. No request disguising, no proxies, no rotation of addresses. Polling moments are spread at random only so
that many installations do not ask in the same second.

- **Tests:** `TestEveryRequestNamesTheProgramAndCarriesTheKeyOnlyInItsHeader` (`internal/sync`, one row for every adapter
  against its fake; a marketplace's own program header, Яндекс Маркет's `X-Market-Integration`, among what it checks),
  `TestAnHourOfReadingsOf500OzonPostingsNeverExceedsOzonsLimit` (50 requests a second per Client ID),
  `TestAnHourAtFullLoadOf500YandexMarketOrdersNeverExceedsItsLimits` (notified orders read at once and the safety read, against
  the fake's hourly limits), `TestADayOfYandexMarketStatisticsAndItsMoneyReportAsksOneGenerationEveryTwoMinutes` (the money report
  and the three statistics reports of Plan 13 sharing one generation in 2 minutes per cabinet through a made-up day) and
  `TestAnHourAtFullLoadNeverExceedsWildberriesBudget` (`internal/sync`: the engine driven for a made-up hour at full load against the
  fake's own arithmetic — 300 requests a minute, an error counted as 10); the outbound gate's marketplace purpose uses no proxy
  (`internal/outbound`).

### R6. One contract per side (NON-NEGOTIABLE)

One marketplace-adapter contract that every marketplace implements, one synchronisation engine, one fulfilment-centre client. Nothing
marketplace-specific outside its adapter. Every piece of interface used twice is one component (principle III).

- **Tests:** the architecture tests in `internal/archtest` (generated packages are imported only by their one owner; nothing under
  `internal/` imports the fakes except tests and `cmd/wyofakes`; `TestEveryAdapterStandsAloneInThisRepository` — an adapter never
  imports another adapter and makes no request itself; `TestEveryMarketplaceIsNamedOnlyByItsAdapterInThisRepository` (a table of every adapter);
  `TestOnlyTheFulfilmentPackagesAndTheFakeFulfilmentCentreMayImportItsClient` — only the fulfilment-centre client knows the neutral
  API; `TestNoFolderOfTheExchangeNamesAMarketplaceInThisRepository`); `src/lib/marketplace-name-policy.test.ts` — no file under `src/` names a marketplace
  outside the message keys `marketplace.<code>.*`; the component policy tests of principle III.

### R7. Free and open (NON-NEGOTIABLE)

Apache-2.0, no paid edition, no licence key. `LICENSE` is the Apache License 2.0 text with the copyright line «Copyright 2026 The wyo
authors». No code asks for, checks or sells a key to unlock a feature.

- **Test:** a policy test that `package.json` and every other manifest name the same licence is on the register (follow-up in the Sync
  Impact Report); until it exists, a pull request that adds a manifest or a feature switch is reviewed against this rule.

### I. Language: Russian only, with the machinery for more (NON-NEGOTIABLE)

- The interface is in **Russian only**; the machinery for more languages exists and is kept working. `messages/ru.json` is the one
  language file; `DEFAULT_LOCALE = 'ru'` is the only language written in code. A second file, say `messages/en.json`, makes that
  language exist with no code change: its pages answer under `/en/…` (SvelteKit's `reroute` hook in the browser), and the language
  switch appears by itself, because it is drawn only when more than one language exists.
- **Every visible text is a key** in `messages/`, found by `t(key, lang)`, with `{name}` placeholders and the plural, number and date
  helpers of `src/lib/i18n/`. No sentence is written in a component, a script or Go.
- **The wyo server never writes a sentence for a person.** It answers codes with parameters
  (`{ "error": { "code", "params"?, "issues"?: [{ "path", "code" }] } }`); every sentence is in `messages/`. A second language never
  needs a change in Go.
- Dates and numbers are formatted with the language's code, never with a region written by hand.
- **Tests:** `message-bundles.test.ts` (every key used in `src/` exists in every file; every file has the same keys),
  `locale-argument-policy.test.ts` (no language written by hand), and the prefix and the switch tested with a second language that
  exists only in the tests. No test asserts the same text in two languages.

### II. Test-first development (NON-NEGOTIABLE)

Tests are written BEFORE the code they check and fail first: red, green, refactor. Showing the failure is part of the work (the failing
output goes into the progress note). All tests pass before review. A test of a component uses only its public behaviour — props,
callbacks, rendered output — and introduces no new logic, no deprecated feature and no lint error. `t.Skip`, `it.skip`, a retry or a
loosened assertion is never a fix.

**Coverage is enforced in two tiers on both sides, both hard gates**, by `pnpm coverage:enforce`:

1. **Aggregate.** The code stays at or above the floor.
2. **Every file.** Every file the coverage report measures is at or above the floor. No category of file is exempt for being a page, a
   component or a script.

**Each floor is declared in exactly one place:** the interface's in the constant in `scripts/coverage-check.cjs`, the Go side's in the
constant in `tools/covercheck` (a small Go program that reads the coverage profile of `go test -coverpkg` and computes each file's share
of covered statements). No document repeats the figures, so changing a floor is a one-line edit and never an amendment.

- **A file that cannot be meaningfully tested is removed from measurement, never left below the bar.** The exclusion is declared beside
  the tool's configuration, in the same commit, with a written reason naming what makes the file untestable — what a test would assert
  and why that is worthless. "Environment-dependent" is not a reason. Generated code is excluded as generated. A file with one
  untestable branch stays measured.
- There is no third, advisory tier: a warning nobody is obliged to act on is technical debt with a progress bar.
- **Coverage is a floor, not a target.** A test is never added solely to raise a percentage. A file below the floor is exactly one of
  two things: missing a test for behaviour someone would notice (an error path, a guard, a refusal), or a file that belongs in the
  exclusions.

**Test economy (NON-NEGOTIABLE).** A test covers one _behaviour_ and may carry as many assertions as that behaviour needs; splitting one
behaviour across several tests to hold one assertion each is forbidden, as is more than one `render()` per interface test. Enumerations
are `it.each` in the interface and table-driven tests with named cases in Go. More than about 10 new cases in one place is a question to
ask oneself. Responsive layout is a browser-test concern, because CSS does not apply in the unit-test environment. Shared fixtures are
imported from `src/test/support/` and never hand-rolled per file. Test dates are at midday in a named time zone, never at midnight.

**Never make a test pass by changing what it checks (NON-NEGOTIABLE).** A failing test is a fact about the program. You may NEVER change
a test only so that it passes: not its expected values, not what it counts, not its filters, not its waits, not by adding a case that
hides the failure, not by skipping, retrying or loosening it (`toBeGreaterThan(0)` in place of an exact number is loosening).

1. When a test fails, find the CAUSE first. "Flaky" is not a cause; it is a name for a failure whose cause is not known yet.
2. When the cause is not known, say so plainly. Do NOT guess a cause and edit the test to match the guess. Put the evidence (the state
   of the queue, the rows, the times) into the failure message WITHOUT touching the assertions, and reproduce the failure by running the
   test repeatedly.
3. A test may be changed only after the cause is shown, and only when the test itself was wrong about the program's behaviour. Say what
   was wrong with the test, in plain words, and ask the maintainer when the change makes the test weaker.
4. If the program is wrong, fix the program, not the test.
5. Tests are written BEFORE the code they check, and fail first. Read the matching testing skill before writing any test.

Why: on 2026-11-13 an integration test failed once in a whole run; its cause was unknown, and it was changed to count another file's job
so it would pass. The guess about the cause was also wrong. A test that passes without proving the behaviour is worse than no test.

The full standards are in the skills: `sveltekit-testing`, `go-testing`, `smoke-testing` (`.agents/skills/<name>/SKILL.md`).

### III. Everything is a component and is reused (NON-NEGOTIABLE)

Every piece of the interface that appears in more than one place is ONE component in `src/lib/components/<area>/`, used everywhere it
appears and never written again: a group of fields (an address, bank details, a company's legal identity), a card, a table, a button
with its answer, a block of a printed document. The same holds for logic: one function, in a pure module or a package, called from every
place that needs it — never a copy. A page assembles components and passes them its data and actions; a component takes the differences
between places as props (read-only or editable, which lookup it offers, its test-id prefix) instead of being copied with changes. This
holds in Go as in the interface: one function for one job, one table of values, one fixture.

- **Before writing any piece of interface or logic, search for the component or function that already does it, and use it.** When the
  same piece is about to be written a second time, the first one is turned into a component and both places use it, in the same plan.
- **A piece the component library lacks is copied from the maintainer's other repository, never invented.** The plan that first needs it
  copies it with its test (`docs/library-layout.md` lists what is in the library and what waits).
- **A copy found later is a defect:** the plan that finds it turns it into a component and replaces every copy.
- **Tests follow the components:** a component is tested once, in its own test file, in every state and with every prop; a page's test
  checks only what the page adds — which component it draws, with which data, and what its actions do — and never tests a component's
  insides again. When a component replaces copies, the copies' tests are deleted. A browser test walks a component once per flow.
- **Every plan names the components it creates and the ones it reuses**, and its review checks that no piece is written twice.
- **Enforced** by the copied policy tests (principle IV and the list there), `helper-duplication` (one home file per helper) and
  `test-helper-duplication` (one home per test fixture).
- Why: on 2026-11-07 the same bank fields had been drawn four times and the same legal-identity fields four times in the maintainer's
  other repository, each with its own tests — more code, more tests and longer test runs for nothing.

**The column of blocks is `Stack`.** Every page and every stack of blocks is the one `Stack` component, never a hand-written
`flex flex-col` with a gap, `space-y-*` or a block's own margin (see «One vertical gap everywhere»).

### IV. A rule is not finished until a policy test enforces it (NON-NEGOTIABLE)

A **policy test** is an ordinary unit test that reads the project's own source files and fails the build when a rule is broken. A rule
written in this file or in an agent's instructions without such a test is a wish. So:

- A new rule is written together with its policy test, in the same plan, and the rule names the test.
- A policy test's allow-list starts empty and holds only exceptions, each with a written reason; an exception is the complete record of
  what does not follow the rule. A test never holds a list of things "left to convert".
- Where the rule is about Go, the policy test is an ordinary Go test (`internal/archtest`) or a linter rule in the committed
  `golangci-lint` configuration (`forbidigo`, `depguard`).
- The policy tests copied with the component library (Plan 1) are: `modal-window-policy`, `window-buttons-policy`, `note-box-policy`,
  `empty-state-policy`, `stack-policy`, `form-control-policy`, `field-label-policy`, `number-field-policy`, `form-buttons-policy`,
  `page-width-policy`, `disclosure-form-policy`, `section-form-policy`, `collapsible-section-policy`, `press-feedback-policy`,
  `status-tones-policy`, `select-arrow-policy`, `page-help-policy`, `help-placement-policy`, `helper-duplication`,
  `test-helper-duplication`; the new ones are `theme-policy`, `message-bundles`, `locale-argument-policy`, `reference-policy` and the
  architecture tests in Go.

### V. The browser holds no secret and calls nothing but the wyo server (NON-NEGOTIABLE)

- The wyo interface is built as static files (`@sveltejs/adapter-static`, a fallback page, server rendering off) and carried inside the
  wyo server (Go's `embed` with the `all:` prefix). It has no SvelteKit server side: nothing in `src/` reads a file, a database or the
  environment.
- **A marketplace key, a fulfilment-centre key, a password hash or a session secret is never sent to the browser** after it is saved.
  The browser shows at most the last four characters of a key.
- **`fetch` is called only inside `src/lib/api/`** (an ESLint rule), and only for addresses of the wyo server itself. Interface types of
  the wyo server's API are generated from `api/wyo.yaml` with `openapi-typescript` and never edited by hand.
- **Every write is a JSON call** to the wyo server's API, checked there again; the wyo server is the authority and answers codes
  (principle I). The form library may be imported only by the project's wrapper `src/lib/forms/super-form.ts`.
- The Go handler of the interface serves files of `internal/webui/dist/`, answers every other address that does not begin with `/api/`
  with the start page (so a reload on a page works), and answers an unknown `/api/…` address with a `404` and
  `{"error":{"code":"not_found"}}`. The page `/showcase` exists only in a wyo server built for development and tests (the Go build tag
  `wyotest`); a released wyo server answers "not found" at its address, and a Go test of the release build proves it.

### VI. Facts about a marketplace come only from its official documents

A fact about a marketplace — an address, a field, a limit, a rule — is written only from the marketplace's official documents, with the
address and the date it was read; a gap is marked "not documented" and never filled from memory. The documents saved on the day are in
`docs/marketplaces/`. The program's clients are generated from the marketplaces' own description files, committed under
`api/<marketplace>/` with the day they were read, and a new version of a file is a difference in a committed file, read before it is
accepted. Wildberries and the fulfilment-centre API: Go code generated by oapi-codegen v2.8.2 (premise 4 of Plan 1, proven 2026-11-17: it reads Wildberries' files with `include-operation-ids` and `resolve-type-name-collisions`; one package per Wildberries file, because the files share type names). Generated
code is never edited by hand, and `pnpm generate:check` fails when a committed generated file differs from a fresh one.

- **Яндекс Маркет's description** is a tree of files (`api/yandex/`: `openapi.yaml`, `paths/`, `components/`), committed exactly as
  its own repository publishes it at one commit; `api/yandex/README.md` gives the address, the commit, the day and the checksum of
  `openapi.yaml`, and how a later version is taken: the newest commit's tree is compared with the committed one and every
  difference in a method the wyo server calls is read before it is accepted. The generator stops on the tree as published, so
  `pnpm generate` joins it into one temporary file (the rule «join» of `internal/specfix`): every reference to a component file
  becomes an internal one, nothing else changes, and a reference of another kind stops the generation
  (`TestAReferenceThatIsNeitherAComponentFileNorAPathFileStopsTheJoin`, `TestYandexMarketsTreeIsJoinedIntoOneFileWithNoReferenceToAFile`).
- **Ozon's file** (`api/ozon/seller-api.json`) is committed exactly as Ozon publishes it; `api/ozon/README.md` gives its address,
  day and checksum, and how a later version is taken: the copy of the day is read as JSON beside the committed file and every
  difference in a method the wyo server calls is read before it is accepted. The file departs from OpenAPI where the generator
  refuses it, so `pnpm generate` corrects a temporary copy (`tools/specfix`, rules in `internal/specfix`; the maintainer, 2026-11-18)
  and generates from that: only descriptions of fields are corrected, never examples, each correction is listed in
  `api/ozon/README.md`, and a kind of departure no rule knows stops the generation
  (`TestOzonsFileGetsExactlyTheCorrectionsItsReadmeLists`).
- **Ozon's advertising cabinet** (`api/ozon/performance-api.json`, its address, day and checksum in `api/ozon/README.md`) is generated
  the same way, only the methods the generator's configuration lists, none of them writing
  (`TestTheGeneratorsListOfOzonsAdvertisingCabinetNamesExactlyTheMethodsThePlanNeeds`). **The one exception of this principle:** the
  request for a token, which the file describes only in text, is written by hand in one function (`fetch`,
  `internal/marketplace/ozon/performance/token.go`); the secret never reaches it — the caller puts the second key's body into the
  request.
- **Мегамаркет's files** (Plan 15) — `docs_dbs_openapi.yml`, `docs_cnc_openapi.yml` and `docs_assortment_openapi.yaml` — are
  committed under `api/megamarket/` exactly as Мегамаркет publishes them, each generated into a package of its own because they share
  type names; `api/megamarket/README.md` gives their addresses, the day and their checksums, and how a later version is taken: the
  file of the day, saved from a browser when the site refuses a program (it did on 2026-12-04), is compared with the committed one
  and every difference in a method the wyo server calls is read before it is accepted. Only six reading methods are generated
  (`TestTheGeneratorsListsOfMegamarketNameExactlyTheSixMethodsThePlanReads`).

### VII. Language discipline of the code

- **TypeScript:** strict mode; no explicit `any` (use `unknown`); no implicit `any`; interfaces and types of a folder live in its own
  `types.ts` beside the code that uses them (a type shared across areas lives in the `types.ts` of the folder that owns the concept;
  there is no system-wide `types` folder); unused names only with a leading underscore.
- **Go:** `gofumpt` formatting; `golangci-lint` with the committed configuration, strict from the first commit (unchecked errors,
  `staticcheck`, `gosec`, closed response bodies, requests with a context, exhaustive `switch`, misspellings); a `//nolint` names its
  linter and its reason; `forbidigo` forbids `time.Now` outside the clock package, the default HTTP client, `fmt.Print*` and reading the
  environment outside the configuration package. Time is given, never taken: code reads the time from an injected clock.
- **Both:** a file over 800 lines is a failure (tests and generated code exempt) — split it along its seams; functions are small and
  have one job; no deprecated feature of a package unless a newer one is not available.
- **Versions are pinned:** `.nvmrc`, `packageManager` in `package.json`, the `go` and `toolchain` lines of `go.mod`,
  `scripts/tools/versions.sh`. The interface's packages are at the versions the maintainer's other repository had on 2026-11-17; newer
  ones are a later plan.

### VIII. A seller's database is upgraded in place, for ever (NON-NEGOTIABLE)

A seller's database (`/var/lib/wyo/wyo.db`, SQLite) is never rebuilt: every release upgrades it where it lies, on the seller's own server,
with nobody there to repair it by hand.

- **Migrations** are numbered SQL files inside the program (`internal/store/migrations/`). At start the wyo server applies the ones a
  database lacks, all of one start in one transaction: every pending migration is applied, or none.
- **An applied migration is never edited.** The table `schema_migrations` keeps each one's checksum; a wyo server whose own copy of an
  applied migration differs refuses to start and names it. A schema change is always a NEW numbered file.
- **The upgrade is tested from every released version:** `internal/store/testdata/` keeps a database file of every released version that
  had one, and a test upgrades each to the newest.
- **The wyo server is the only writer.** One connection writes; reads use their own. Nobody edits the file by hand; an agent looks into a
  database only through a copy opened read-only. Queries are typed Go generated by `sqlc` from `internal/store/queries/` (generated code,
  never edited by hand; `pnpm generate:check` compares it).
- **An update stops the wyo server only for the swap.** The updater copies the database before it while the wyo server runs, read-only
  (`store.CopyFile`), so a failed copy never stops the wyo server; a put-back restores that copy. (`internal/release` updater tests.)
- **Secrets are stored encrypted** by the one secret store `internal/secretbox` (AES-256-GCM with the key file `secret.key`, the row's name
  bound into the encryption). A wyo server without its key file refuses to start rather than make a new key over existing secrets.
- **Tests:** the migration tests of `internal/store` (a new database; a second start changes nothing; a changed applied migration is
  refused; a failing migration leaves nothing behind; every `testdata/` database upgrades), the committed `internal/store/migrations.sum`
  with the test that fails when a listed file changes, and the tests of `internal/secretbox`.

### IX. Every outgoing call goes through one gate (NON-NEGOTIABLE)

Every address the wyo server or the updater may call is listed in one place, `internal/outbound`, by purpose: the release address and the
certificate authority (Plan 2), the marketplaces (Plan 3), the fulfilment centre's address only while «External API» is filled (Plan 4,
`TestTheFulfilmentCentresAddressIsListedOnlyWhileTheSettingIsFilled`) and the connection to it is switched on, which in a release it
never is: there the fulfilment centre's purpose lists nothing (Plan 8a,
`TestAReleasedServerWithAStoredExternalApiStartsNoExchangeAndListsNoFulfilmentCentre`).
The marketplaces' hosts are declared by the adapters (`marketplace.Adapter.Hosts`), and the wyo server gives the gate the hosts of the
adapters it registers, so the one list is built in one place at start (`TestEveryHostOfEveryAdapterIsOnTheGatesListInARelease`).
A marketplace's file host, from which labels and documents are fetched, is listed the same way, as one wildcard entry: `*.domain`
names every host under that domain, over https on the standard port only, and never the bare domain, another domain that merely ends
with the same letters, or a domain of fewer than two labels (Ozon: `*.ozone.ru`; the adapter's file route also carries that host and
no key). `internal/outbound` hands out the only HTTP clients; a client refuses, before anything leaves, a request to an address outside its
purpose's list, and follows a redirect only inside it. The look for a newer release names neither the domain nor the installed version.
This is rule R3 seen from the Go side.

- **Tests:** `TestACallOutsideTheListIsRefusedBeforeItLeaves` and `TestARedirectIsFollowedOnlyInsideTheList` (`internal/outbound`),
  `TestAWildcardHostOfAnAdapterAllowsExactlyTheHostsUnderItsDomain` (`internal/outbound`); the
  `forbidigo` rule of `.golangci.yml` that forbids `http.Client`, `http.Transport` and `http.DefaultTransport` anywhere but
  `internal/outbound`, tests, the fakes and the test kit; the updater's test that a look sends exactly three plain downloads.

### X. One adapter contract, one contract test suite (NON-NEGOTIABLE)

`internal/marketplace` holds the one list of things every marketplace adapter can be asked to do (`key.check`, `warehouses.read`,
`orders.new`, `orders.states`, `orders.feed`, `products.read`, `stock.read`, `sales.read`, `sales.named`, `money.read`, `supplies.read`,
and the parts of later plans and stages, named; the parts that would write stock or make, change or cancel supplies are not in it,
principle XIII, nor any that would write prices or
returns, principle XIV). An adapter says which parts it supports;
the wyo interface draws a marketplace's key form, mark and capability-bound columns from `GET /api/v1/marketplaces`, never from a
marketplace's name. Each adapter is one package (`internal/marketplace/<code>`), the only place that knows its marketplace: its generated
client, its hosts, its limit groups with the headers by which its marketplace tells its budget, its states table, its refusals. An
adapter drops a buyer's name, phone, e-mail, address, comment and region at its edge.

- **A key of several fields** (Ozon: the Client ID and the API key) is one text of the secret store, made and read by one function
  (`marketplace.PackKey`, `UnpackKey`); a key of one field is its value, as every release before kept it. `Authorize` is given the
  fields; the last four characters shown come from the secret field only, and a field that is not secret is shown in full.
- **An order is lines:** each product with its quantity (`order_lines`), never a product kept in two places; the marketplace's own
  deadline (`GivesDeadline`, `Order.ShipBy`) wins over the creation plus the account's hours; a split order names the one it came from.
- **A marketplace's own words:** a refusal's or a note's text is looked up first in the adapter's family
  (`marketplace.<code>.refusal.<code>`, `marketplace.<code>.note.<code>`), then in the shared one, by one function
  (`src/lib/marketplaces/refusals.ts`); a shared text holds only neutral words.
- **Shared helpers** of adapters live once in `internal/adapterkit`, never copied into an adapter.
- **Boxes, «ready» and a courier's code (Plan 8).** An adapter may claim `orders.ready` (the order is told ready to ship) and
  `orders.courier_code` (a courier's code is checked), declare `CodesInPack` (its `orders.pack` takes each box's units with their
  marking codes in one report, `BoxPacker`), `BatchFound` (its day's batch is found, never made or changed), `CourierSchemes`
  (the schemes whose orders leave alone, to a courier) and `WaitStatuses` (its own status words of an order not to be sent yet).
  An order line is named to such an adapter by its place in the order, never by a product number sent elsewhere.
- **Read by changes and notified (Plan 7).** An adapter may claim `orders.changes` (every order changed since a moment, read in
  place of `orders.new` and `orders.states`), `orders.named` (the orders a notification names) and `notifications.receive` (it
  reads a marketplace's notification and writes the answer the marketplace wants, and declares the networks notifications come
  from). A limit group declares the status by which its marketplace says the limit is met (429 when it names none), whether
  its wait header is seconds or a date, and whether a server error costs nothing; a description declares how many requests of
  an account may be in flight at once and a header of the marketplace's own that names the program. An account whose
  marketplace keeps several shops in one account keeps them (`marketplace_shops`), each with whether its API is off.
- **A key in a body field, warehouses learned from orders, the schemes `dbs` and `pickup` (Plan 15).** A route may name a field
  of the request's body that carries the account's key (`Route.KeyField`; Мегамаркет's order methods: `data.token`): the adapter
  makes the body without it, and the one caller puts the key into that field just before the request leaves and into no header of
  that route. A marketplace that gives no list of the seller's warehouses declares `WarehousesFromOrders`: a warehouse an order names
  is added to its account by the order's intake, with the moment of the first order, kept by the daily reading of warehouses, and
  its stock read with the others. The connector's schemes `dbs` («Доставка продавцом (DBS)»: the seller delivers itself or through a
  delivery service it chose) and `pickup` («Выдача из магазина (C&C)»: the buyer collects from the seller's shop) are packed by the
  seller (`Base()` = `fbs`), for any marketplace. What an adapter leaves out of an answer — a shipment of a scheme it does not read
  — is journaled once a reading as a note (`Conn.Noted`), never silently dropped.
  (`TestAKeyFieldRouteCarriesTheKeyInItsBodyFieldAndInNoHeader`, `TestEveryRequestNamesTheProgramAndCarriesTheKeyOnlyWhereItsRouteSays`,
  `TestAWarehouseAnOrderNamesIsLearnedKeptThroughTheDailyReadingAndItsStockRead`,
  `TestAMarketplaceThatListsItsWarehousesLearnsNoneFromItsOrders`, `TestASchemeOfAMarketplacesOwnNameIsReadAsTheSchemeOfWhoPacks`,
  `TestWhatTheAdapterLeftOutOfAnAnswerIsJournaledAsANote`, `TestAMegamarketTokenStaysInItsHeaderOrBodyFieldAndTheBuyerIsNowhere`.)
- **A test order is counted in no total.** An order the seller made in a marketplace's cabinet to try the connection is read,
  shown and passed on, marked everywhere it shows, and left out of every total, report and summary; it stays where the owner acts
  on an order (the order list, «Требуют внимания»). (`TestATestOrderIsCountedInNoTotal`, `internal/store`: every counting query
  over orders keeps `test = 0` or is on its allow-list with its reason.)
- **Tests:** `RunAdapterContract` (`internal/marketplace/contracttest`) is written once and run for every adapter against its fake: an
  adapter that claims a part passes that part's cases (`TestTheAdapterKeepsTheContractAgainstTheFake` for Wildberries, for Ozon,
  for Яндекс Маркет and for Мегамаркет);
  `TestANewOrderIsReadWithoutTheBuyersAddressOrComment`, `TestANewPostingOfSeveralProductsIsOneOrderWithItsLinesAndWithoutTheBuyer`
  `TestAnOzonKeyStaysInTheApiKeyHeaderAndTheBuyerNowhere` and
  `TestAYandexMarketKeyStaysInTheApiKeyHeaderItsNotificationsBringOrdersAndTheBuyerIsNowhere`; the packed key's tests (`internal/marketplace`); the architecture
  tests of rule R6.

### XI. One synchronisation engine: one caller, one budget, one journal (NON-NEGOTIABLE)

Every request to a marketplace goes through `sync.Caller` (`internal/sync`): it takes the key from the secret store only for the call,
names the program, keeps the budget of each seller and limit group, the 30-second deadline and the repeats (a reading after 1 and 3
seconds on a network or server error; never a client error; never a writing call), refuses a redirect, and writes one row of the journal
(`internal/journal`) for every request — never a key, a query or a body; the journal's table refuses a change of a row and keeps 30 days.
The jobs and their periods live in the engine; a failed job leaves its mark; five failed readings in a row make an account «Нет связи»;
a refused key stops its account's readings. «Обновить» is answered at most once in 5 minutes. The readings of each account are guarded by
a lock of their own, so an account that waits for its budget never holds up another's
(`TestAnAccountThatWaitsDoesNotHoldUpTheReadingsOfAnother`). **A budget is the seller's** (Plan 12, the maintainer, 2026-12-03:
«More shops, less requests per shop»): the marketplaces count their limits per seller, so the accounts of one seller — the
marketplace's code and the seller profile its key was found to belong to — draw from one budget and each reads more slowly the more
share it; a key whose seller is not known yet draws from its account's own, and a limit the marketplace sets for every seller at once
from one budget of the marketplace (`TestTwoAccountsOfOneSellerShareTheSellersBudget`,
`TestAGlobalGroupIsOneBudgetForEveryAccountOfEverySeller`). A reading writes an order only when something of it changed — its state,
its deadline, its lines — so a reading that changed nothing writes nothing but its record of the reading
(`TestAReadingThatChangedNothingWritesNothingButItsRecordOfTheReading`).

**A marketplace whose limits are not written** (Мегамаркет, Plan 15) is read within a cautious limit its adapter names: one request
a second and one in flight for an account, a 429 answer stopping the group as any other's
(`TestAnHourAtFullLoadOf500MegamarketShipmentsNeverExceedsItsCautiousLimit`). An adapter that reads new orders from a moment
(`NewOrdersSince`) is asked from 10 minutes before its account's last good reading, and 30 days back the first time
(`TestNewOrdersAreAskedFromTenMinutesBeforeTheLastGoodReadingAndThirtyDaysBackTheFirstTime`).

**One limiter of requests at once** keeps an account within the requests in flight its adapter declares, for the readings, the
exchange and the hand-over alike: a request waits for a place within its 30-second deadline and never goes over. **The safety
read** reads an account read by changes every 15 minutes while its marketplace's notifications arrive, otherwise every 5 minutes
while «Внешний API» is filled and the connection to a fulfilment centre is on (which no release is) and every 30 minutes otherwise,
from 10 minutes before its last good reading; it finds
what a lost notification named, and a change older than 10 minutes that no notification named makes the notifications «не
доходят» until the next one arrives. A notification is stored before it is answered, and the orders it names are read at once
afterwards (the one store-then-kick of `internal/notify`); it is accepted only from the networks the adapter declares, at an
address text the wyo server made for the account, and anything else is answered as an address that does not exist.

- **Tests:** the tests of `internal/sync` (among them `TestAReadingIsRepeatedAfterOneAndThreeSecondsButAClientErrorOrAWriteNever`,
  `TestATooManyRequestsAnswerStopsTheGroupAndTheWaitDoublesWhenItRepeats`,
  `TestFiveFailedReadingsInARowMakeTheAccountWithoutConnectionAndOneGoodReadingMends`, `TestRefreshIsAnsweredAtMostOnceInFiveMinutes`,
  `TestAtMostTheDeclaredNumberOfRequestsOfAnAccountAreInFlightAtOnceAndEachNamesTheProgramInItsOwnHeader`,
  `TestTheSafetyReadComesEveryFifteenMinutesWhileNotificationsWorkFiveWhileTheExchangeIsOnAndThirtyOtherwise`,
  `TestAChangeThatNoNotificationNamedFoundByTheSafetyReadStopsTheNotificationsUntilTheNextOne`), the tests of `internal/notify`,
  `TestAReleasedServerTakesANotificationOnlyFromTheMarketplacesOwnNetworks` (`internal/server`),
  `TestARowKeepsWhatHappenedAndNeverTheKeyAQueryOrALongText` (`internal/journal`), `TestAMadeUpDayReachesOnlyTheMarketplacesOfTheAccounts`
  (rule R3, `internal/server`) and the canary test of rule R4 in `internal/server`.

### XII. The exchange with a fulfilment centre (NON-NEGOTIABLE)

- **Switched off (Plan 8a).** The connection to a fulfilment centre — «Внешний API», the exchange, the hand-overs, the fulfilment
  centre's notifications — is switched off in every release and hidden from the owner (the maintainer, 2026-11-29). One function
  decides it, `fcswitch.On` (`internal/fulfilment/fcswitch`): false in a build without the tag `wyotest` whatever it is given, and in a
  test build true only when the wyo server was started with `--test-fulfilment-centre`, a flag a release does not know. While it is
  off: the exchange is not started and none of its jobs is scheduled, the outbound gate lists no fulfilment centre, the bell takes no
  notice of the exchange, the connection's addresses (`/api/v1/external-api*`, `/api/v1/handovers*`,
  `/api/v1/orders/{id}/exchange/retry`, `/api/v1/overview/external-api`, `/hooks/fulfilment/{text}`) answer `404 not_found`, the
  journal lists none of the connection's rows, an account's missing key levels leave out those only the writing needs (an adapter's
  `WriteCategories`), `GET /api/v1/meta` says `fulfilmentCentre: false`, and the wyo interface draws none of it
  (`fulfilmentCentreShown()`, `src/lib/stores/meta.svelte.ts`): no menu item, page, column, filter, step, card, fact or text names the
  connection. Nothing stored is changed or deleted. **Tests:** `TestTheConnectionToAFulfilmentCentreIsOffInEveryReleaseBuild`,
  `TestATestBuildSwitchesTheConnectionOnOnlyByItsStartFlag` (`internal/fulfilment/fcswitch`),
  `TestAReleasedServerWithAStoredExternalApiStartsNoExchangeAndListsNoFulfilmentCentre` (`internal/server`),
  `TestTheConnectionsAddressesAnswerNotFoundWhileTheSwitchIsOff`,
  `TestTheJournalLeavesOutTheRowsOfTheConnectionWhileItIsSwitchedOff`,
  `TestAnAccountsMissingLevelsLeaveOutTheOnesOnlyTheWritingNeedsWhileTheConnectionIsOff` (`internal/httpapi`), the browser spec
  `fulfilment-centre-hidden.spec.ts`, and `readme-policy.test.ts` (the README names nothing the switch hides). Everything below binds
  the switched-off code, which its tests keep proving with the switch on.

The exchange (`internal/exchange`, `internal/handover`) works only while «Внешний API» is filled; it sends to the fulfilment centre
only through the one fulfilment-centre client (`internal/fulfilment`) and the one caller of principle XI, and to a marketplace only
through the adapter contract's writing parts. It knows no marketplace and no fulfilment product.

- **Alone by default:** with «Внешний API» empty every job returns at once and the outbound gate lists no fulfilment centre; emptying
  the setting stops every call to it at once.
- **Never a blind write:** before each write to a marketplace the state it changes is read, and a write already made is skipped; each
  step's outcome is stored before the next, so a wyo server stopped in the middle goes on from the last finished step.
- **Never a cancellation at a marketplace:** the wyo server passes a marketplace's cancellation to the fulfilment centre and never
  cancels an order at a marketplace; the owner does that in the marketplace's cabinet.
- **One flow, chosen by the parts an adapter claims:** the engine never asks which marketplace an order is from. An adapter that
  claims `orders.confirm` has its order confirmed into a batch when the goods are reserved and its label follows at once; one that
  claims `orders.pack` has nothing written at the reservation, and its codes, its report of the packing (one package for each of the
  fulfilment centre's parcels, so that several parcels split the marketplace's order) and then each parcel's label, asked for when the
  marketplace makes it, follow the fulfilment centre's `order.packing_finished`. An adapter without the parts of either flow is shown as
  not supported and its orders are not sent.
- **Codes that replace:** an adapter declares whether a second sending of marking codes replaces the first. When it does, the full set
  is sent again and nothing is removed first; when it does not say so, the earlier codes are removed first.
- **A batch of exactly the hand-over's orders:** whatever a marketplace puts into a new batch by itself, the batch is made to hold
  exactly the orders of the hand-over, and read back and compared both ways; a batch that holds another order is never closed.
- **The hand-over's steps are declared:** an adapter says which of the six steps (batch, move, boxes, shipping, close, documents) it
  needs; the runner skips the others and asks for stored shipping settings only when the step «shipping» is declared. Each step's
  outcome is stored before the next, a step that finds its work already done does not repeat it, and a batch already closed is never
  closed again.
- **A file fetched from a link is fetched without the key,** only over https, only from the host the adapter declares for its files,
  through the one caller; its journal row names a placeholder and never the link, at most 5 MB are taken, and only a file that
  begins as the kind it should be is passed on.
- **Events in order, once:** every event is stored first, a repeat is ignored, and events are applied in the order of their numbers,
  only up to the last one read in order; a notification is accepted only with a right signature and a time within five minutes.
- **What never travels:** a marketplace key never reaches the fulfilment centre, its key never reaches a marketplace, and neither, nor a
  marking code, reaches a log line, a journal row or an answer; the browser never sees a marking code.
- **The wyo server chooses nothing the fulfilment centre names (Plan 8).** The label size of each of the fulfilment centre's
  warehouses and marketplaces (`label_sizes` of `GET /warehouses`) is kept and asked of the marketplace exactly; a size the
  marketplace does not make is a problem in its words (`label_size_unsupported`), never a size of the wyo server's choice; no size
  named is the marketplace's own default. An order is sent with its test mark (`test`) and its way out (`handover`); a test order
  walks the exchange like any other, and the fulfilment centre never hands it over.
- **Boxes and codes in one report, then «ready» (Plan 8):** for an adapter that declares `CodesInPack` the fulfilment centre's
  parcels are reported as boxes with each unit's code (a later report replaces the earlier until the order is ready), the verdict
  is waited for, each box's label is fetched in the fulfilment centre's size, and only when every parcel is closed, the codes
  passed and every label attached is the order told ready — read first, never written twice, through the one function that can
  write nothing but «ready». No box report carries a removal of goods.
- **A batch the marketplace makes alone (Plan 8)** is found, compared with the hand-over both ways (the marketplace's test
  orders left out) with the one comparison, confirmed only when it holds exactly the hand-over's orders, and never changed: an
  order in it that the fulfilment centre does not hand over is a problem the owner settles in the cabinet. A batch the
  marketplace cannot confirm yet (its cutoff) waits and is tried again every five minutes.
- **A courier's code (Plan 8)** is checked with the marketplace at once and answered to the fulfilment centre; the answer is kept
  before it is sent, so a lost answer is sent again without asking the marketplace twice; the code is blanked in the stored event
  once answered and reaches no log line, journal row or answer.
- **An order whose marketplace status waits** (`WaitStatuses`) is not sent; an order whose warehouse the marketplace did not tell
  is not sent and needs the owner («Требуют внимания»).
- **Tests:** the tests of `internal/exchange` (the whole walk with both fakes, every branch, every step interrupted in turn with no write
  made twice, the events, the budget of a made-up hour); `TestNeitherKeyNorAMarkingCodeLeavesItsOwnSide` (`internal/server`);
  `TestTheCancelMethodOfWildberriesIsCalledNowhereInThisRepository`, `TestTheCancelMethodsOfOzonAreNeverGeneratedInThisRepository`,
  `TestTheMethodsThatCutOrMoveAYandexMarketOrderAreNeverGeneratedInThisRepository` and
  the other architecture tests of rule R6; the contract suite's
  cases of the writing parts (`RunAdapterContract`), run for both adapters; for Ozon's flow:
  `TestAWalkInterruptedByALostCallAfterEveryWriteInTurnEndsRightAndWritesNothingTwice` (`internal/exchange`),
  `TestACodeIsSentWithItsSeparatorEscapedOnceAndNeverTwice` (`internal/exchange`),
  `TestARequestToAFileLinkCarriesNoKeyAndItsJournalRowNamesNoLink` and
  `TestARequestToAHostOutsideTheRoutesDomainIsRefusedBeforeItLeaves` (`internal/sync`),
  `TestTheExchangeAtItsPeriodsNeverExceedsEitherBudget` (`internal/exchange`); for Plan 8: the Яндекс Маркет walks of
  `internal/exchange` (FBS, Express, a test order, every branch, every step interrupted in turn with no write made twice),
  `TestTheStatusMethodOfYandexMarketIsCalledOnlyByItsOneReadyFunction` (`internal/archtest`),
  `TestTheStickerIsAskedForInTheSizeTheFulfilmentCentreNamesAndASizeWildberriesDoesNotMakeIsRefusedBeforeACall`
  (`internal/marketplace/wildberries`), `TestAnOrderWhoseMarketplaceStatusWaitsIsNotSentAndItsTestMarkAndSchemeNameGoWithTheOthers`
  and `TestANewOrderWhoseWarehouseTheMarketplaceDidNotTellNeedsTheOwnerWhileTheExchangeIsOn` (`internal/store`).

### XIII. Stock: read and shown, never written (NON-NEGOTIABLE)

Products and stock are read from every marketplace and shown on «Остатки» (Plan 9); wyo never writes a marketplace's stock or
products (the maintainer, 2026-11-29: «WYO now only reads and analyzes»). The seller, or the seller's warehouse's own program, tells
a marketplace its stock.

- **Read through the one contract:** `products.read` (the catalogue: whole, or by changes from the last page's mark when the adapter
  says `ProductChanges`, and whole once a day) and `stock.read` (each of the seller's warehouses, and the marketplace's own
  warehouses with their names), driven by the one engine at the periods of the high-level plan (the catalogue every hour, the stock
  every 30 minutes), through the one caller, the one budget and the one journal. «Обновить» on «Остатки» is answered at most once
  in 5 minutes by the same rule as the orders' one.
- **A number the marketplace does not give is empty, never worked out** from the others, and a product the marketplace's answer
  leaves out has no number, never 0. A reading that changed nothing writes nothing but its record of the reading. **A place whose
  stock the marketplace refuses** (Plan 15: Мегамаркет's 403 for one location) holds no row and is shown as «не отдаёт остатки»
  with the moment of the refusal, never as 0, until a reading gives it again
  (`TestAPlaceWhoseStockIsNotGivenHoldsNoRowAndIsMarkedUntilItIsReadAgain`, `TestAPlaceNotGivenAndABlockedCardAreAnsweredSo`); a
  product's card blocked by the marketplace keeps that state and is marked (`TestAProductKeepsItsCardsStateAndAChangeOfItAloneIsWritten`).
- **One matching rule** (`internal/stock`, `Match`): products of any accounts that share a barcode are one product; a product with
  no barcode joins the one product of its article; products that both have barcodes and share none stay two.
- **No writing method of stock or products is generated** for any marketplace, and none is called.
- **An order line without a name** is named from the catalogue by one store function after each reading of it.
- **The goods on their way to the marketplaces' own warehouses** (Plan 14) are read and shown, never created, changed or cancelled:
  the part `supplies.read` gives a marketplace's deliveries (Wildberries' deliveries, Яндекс Маркет's supply requests), each with its
  state in the marketplace's words and the stage the adapter reads from it; a marketplace that gives them as numbers of its stock
  (`Description.OnTheWayInStock`, Ozon's analytics of stock) puts them in its own warehouse's row. They are read with the stock, every
  30 minutes and by «Обновить», a delivery's products only when its mark changed. No method that creates, changes or cancels a
  delivery, a draft, a cargo or a seller's warehouse of a marketplace is generated, and none is called.
- **One rule of the units on the way** (`internal/stock`, `OnTheWay`): a delivery's units count only between leaving the seller and
  being accepted — a planned delivery is shown and never counted, an accepted unit no longer counts —; a delivery 30 days past its
  day (its planned day, else the day it was first seen on its way, in the owner's time zone) stops counting and is shown as long on
  its way; a state the adapter does not know counts nothing and is journaled. A key that does not open them makes «В пути» say «не
  видно» with the reason, never 0.
- **Tests:** `TestNoWritingMethodOfStockOrProductsIsGeneratedInThisRepository`,
  `TestNoMethodThatCreatesOrChangesADeliveryIsGeneratedInThisRepository` (`internal/archtest`);
  `TestNoDeliveryIsCreatedOrChangedOnAnyMarketplace` (`internal/server`);
  `TestADeliverysUnitsCountOnlyBetweenLeavingTheSellerAndBeingAccepted`,
  `TestADeliveryThirtyDaysPastItsDayStopsCountingAndIsShown` (`internal/stock`); the contract suite's case `supplies.read`;
  `TestTheProductDetailsOfOzonAndYandexMarketAreReadByOneFunctionEach` (`internal/archtest`);
  `TestNoStockOrProductIsWrittenToAnyMarketplace` and `TestAMadeUpDayReachesOnlyTheMarketplacesOfTheAccounts` (`internal/server`);
  `TestTheOneMatchingRuleJoinsProductsByABarcodeThenByTheArticleOfAProductWithoutBarcodes` (`internal/stock`);
  `TestACatalogueReadByChangesIsReadWholeOnceADayAndDropsWhatTheWholeReadingDoesNotName`,
  `TestTheStockIsRefreshedAtMostOnceInFiveMinutesApartFromTheOrders` (`internal/sync`);
  `TestAPlacesStockIsWrittenOnlyWhereItChangedAProductLeftOutLosesItsRowAndTheReadingIsRecorded`,
  `TestAnEmptyLineIsNamedFromTheCatalogueByItsCardAndANamedLineKeepsItsName` (`internal/store`); the contract suite's cases
  `products.read` and `stock.read` (`RunAdapterContract`) for the three adapters; the hour tests of rule R5.

## Development Standards

### Forms (NON-NEGOTIABLE)

1. **Every form is a superform** made by `src/lib/forms/super-form.ts` and rendered by `GuardedForm`, in the form library's single-page
   mode: the browser checks it with its `zod` schema (in `src/lib/validation/`) and sends it as JSON through `src/lib/api/`; the wyo
   server checks it again and is the authority. No other validation library, and no hand-written parsing of posted data.
2. **A refusal** `{ "error": { "code", "params"?, "issues"?: [{ "path", "code" }] } }` is laid onto the form's fields by one function;
   the sentence comes from `messages/`, by the code.
3. **No form reloads the page.** A form that answers on its own page keeps the changed values and draws its answer under its own button
   (`FormAnswer`). A form that adds a new row to a list on the same page empties its boxes after a successful add. A refused save keeps
   everything typed. A box holding a secret — a password, a key — empties after a save, because the wyo server never sends a secret
   back.
4. **Every labelled field is `Field`**: it draws the label, its «?», the control and the refusal under it. The label is small, grey and
   in the letters it is written in, never in capitals. A field showing a refusal carries `data-field-error`.
   (`field-label-policy.test.ts`)
5. **Every one-line text box is `TextBox`, every drop-down `SelectBox`, every text area `Textarea`**; the look of a box is decided once
   in `field-classes.ts`. (`form-control-policy.test.ts`)
6. **Every number a person types is `NumberField`:** a text box, never `type="number"` — a number box empties «58,5» typed on a Russian
   keyboard, changes under the mouse wheel and says nothing about a wrong entry. Digit codes (a PIN, a tax number, a barcode) are not
   numbers: a leading zero matters, so they stay text boxes with the digit keyboard. (`number-field-policy.test.ts`)
7. **A form opened by a press is `DisclosureForm`; a folded section that holds fields is ONE form of its own, `SectionForm`;** a form's
   buttons are a row of their own, `FormButtons`, under all the fields at the left edge. «Закрыть» asks «Изменения не сохранены. Закрыть
   без сохранения?» when a field differs from what it held when the form opened. (`disclosure-form-policy`, `section-form-policy`,
   `form-buttons-policy`)
8. **A label row is as tall as its text, and the boxes of a row stand level:** the gap between a label and its box is the same on every
   field; a new hand-set offset is never the way to push a box level. The screen sweep measures it and a finding is fixed in the page,
   never by an exception list.
9. **A page uses the full width of its layout**, never a narrow column centred with a maximum width. (`page-width-policy.test.ts`)
10. **Every status badge has one look per tone** (`status-tones.ts`: `ok`, `wait`, `warn`, `stop`, `info`, `off`) and each kind of
    status is drawn by its own badge component. (`status-tones-policy.test.ts`)
11. **A picked row's details or edit form open in the side panel**, never above or below the list. A record with many details gets a
    page of its own.

### Press feedback and single submission (NON-NEGOTIABLE)

Every pressable control shows that it was pressed — it visibly changes under the finger or the mouse the moment it is pressed, and a
keyboard focus on it is visible. A control whose action is running shows that it is working and cannot fire again until the answer is
in; a form accepts one submission at a time; a page change the person started by tapping takes no further taps until the new page is
there — a change the code makes by itself, such as a search box updating its list while the person types, does not lock the page.

- Screens build this from the shared components, never by hand: every button is a `Button`, every form a `GuardedForm`, a card or table
  row that opens a record is a `ClickableCard` or a `ClickableRow` with its `StretchedLink`, a back link is a `BackLink`, every window
  is a `ModalWindow`, every tinted note a `NoteBox`, every «nothing here yet» an `EmptyState`, a page's heading with its one «?» a
  `PageHeading` and a block's heading with its «?» a `HeadingWithHelp`.
- The button that submitted a form is never made `disabled` while the form submits: the browser leaves a disabled submitter out of the
  form data. A control that cannot act — greyed out or busy — shows no pressed look and no hover change at all: every hover and pressed
  style sits behind the `pressable:` variant in `src/app.css`.
- A disabled control is dimmed to half, a busy button to 60 %.
- **`src/app.html` keeps two start-up scripts that are plain browser code:** the guard that refuses a second submission before the
  interface's code runs, and the page-change bar. A form sent before the code runs is stopped, not posted: static files have nothing to
  post to.
- **Test:** `press-feedback-policy.test.ts` fails the build on a raw `<button>` or `<form>` anywhere else; its allow-list, each entry
  with its reason, is the complete record of the exceptions.

### Windows (NON-NEGOTIABLE)

- Every `role="dialog"` overlay IS `ModalWindow`, the one component built on `overlay-a11y.ts` and rendered inside `Portal`. While it is
  open focus moves onto its first control, Tab and Shift+Tab cycle within it, everything else in the document is `inert`, and the body
  does not scroll. When it goes away — closed OR destroyed while open — scrolling, the `inert` state and the opener's focus are all
  restored; that restoration lives in the `$effect`'s teardown, never in an `else` branch. `inert` rather than `aria-hidden`, which
  hides content from a screen reader while leaving it in the tab order. (`modal-window-policy.test.ts`)
- Escape closes an ordinary window. A window that deliberately has no dismiss affordance ignores Escape and backdrop clicks, but still
  traps focus.
- **A window's buttons** are `WindowButtons` in the `footer` of `ModalWindow`, at the right, «Отмена» or «Закрыть» first and the
  window's own action last; a form in the content is sent by its button there through `form="<id>"`; no button is drawn in a window's
  content. (`window-buttons-policy.test.ts`)

### One vertical gap everywhere (NON-NEGOTIABLE)

The space between two neighbouring blocks of a screen is 16 pixels (`gap-4`) on every page, at every width, the phone's included, and it
comes from one place: the column the blocks stand in, the `Stack` component (a flex column with `gap-4` and `data-stack`).

- A page's outermost markup is `<Stack as="section">`; a column of cards, the sections of a form and a section's body made of several
  blocks are a `Stack` too. Its `class` holds width, grid place, alignment or a card's frame — never a gap or a margin. A form wraps a
  `Stack`, never the other way round.
- **A block never brings an outer margin** (`mb-*`, `mt-*`, `my-*`) and no stack spaces its blocks with `space-y-*`.
- Nothing empty stands in a `Stack`: an element that may draw nothing is drawn only when it has content.
- Inside a block the block keeps its own spacing; horizontal spacing is not part of this rule.
- **Enforced twice:** `stack-policy.test.ts` reads every `.svelte` file, and the browser tests measure every gap of every `[data-stack]`
  at the widths below.

### Every screen is mobile-first (NON-NEGOTIABLE)

- The **390 × 844** phone viewport is the PRIMARY layout target of every screen; the desktop layout is the widening of it, never the
  other way round. Layouts are written phone-first: the base styles are the phone layout, and `sm:`/`md:`/`lg:` variants widen it. At
  390 pixels a screen offers every control and every fact it offers on a desktop — nothing cut off, overlapping, unreachable or
  available only on hover — and the page never scrolls sideways (a dense table may scroll inside its own panel).
- **Every tap target is at least 44 × 44 CSS pixels** (WCAG 2.5.5): the box that takes a finger's tap, its padding included — a button,
  a link, a select, an input, a tab, a menu item; a card opened by a `StretchedLink` is measured as the whole card, a checkbox or radio
  as its label. A link inside a sentence is exempt, as WCAG exempts it, and so is a help «?» that stands in a line of text at the size
  of its icon (it carries `data-help-icon`). An exception beyond those is written down with its reason, only for WCAG's «Equivalent» or
  «Essential».
- **A fixed element never covers the page.** Short-lived, closable messages (the toasts) keep their place at the top.
- **Every page is measured:** `e2e/support/screens.ts` has one row for every page of the wyo interface (who opens it, which record), and
  a unit test fails the build for a page with no row, so a new page cannot ship unmeasured. The screen sweep
  (`e2e/specs/screen-sweep-*.spec.ts`) opens every row once at 390 × 844 and checks: no sideways scroll, every tap target meets the bar
  and lies on the screen, nothing covers a tap target, no two tap targets overlap, no two fixed elements overlap, a select shows its
  text before its arrow. Then, widened, it measures the level rules at 640, 768, 1024 and 1280 pixels. Every failure of a page is listed
  at once. The exceptions list can only shrink: an entry needs a reason of at least 20 characters, and an entry that matches nothing
  fails. The sweep has its own test that proves it still catches a planted defect.
- **Sections fold:** a screen with two or more titled sections draws each with `CollapsibleSection`, a native `<details>` whose heading
  row is at least 44 pixels, closed on arrival except on create screens. (`collapsible-section-policy.test.ts`)

### Accessibility

WCAG 2.1 guidelines are mandatory for all interface components; semantic HTML; proper ARIA attributes; keyboard navigation works
correctly; all user input is treated as untrusted; Svelte's built-in protection against injected markup is used and `{@html}` is never
used on text that came from outside. Dependencies are kept updated to avoid known vulnerabilities.

### The theme: one file, all colours named once

- **All colours are named once**, in the `@theme` block of `src/app.css`: `brand` (indigo), `ink` (the neutral, cool grey), `ok`,
  `wait`, `warn`, `stop`, each as a scale. Components write `bg-brand-600`, `text-ink-800`, `bg-ok-50` — never a Tailwind palette name
  and never a colour code. Changing the theme later is an edit of that one block.
- Buttons and badges are in ordinary letters, medium weight; corners are 6 pixels; the top bar is filled with the brand colour. The font
  is the system font: no font is fetched from anywhere (rule R3). No dark mode, because it was not asked for.
- **Test:** `theme-policy.test.ts` fails a palette class (`slate-`, `indigo-`, `stone-`, `red-` …) or a colour code anywhere under
  `src/` outside `src/app.css`, with an allow-list that starts empty.

### Help texts, descriptions and explanations (NON-NEGOTIABLE)

Every text whose job is to explain — the help tooltip behind a «?», a field's description, an introduction to a section, an empty-state
text, an error or a confirmation message, and the same kind of text in a plan, a report or a document under `docs/` — is written to
teach a reader who has never seen the screen and does not know the subject: slowly, completely, with no step skipped. The people who
install this program are sellers, not engineers; a text they cannot decode is the same as no text. Nine rules, all binding:

1. **No slang and no figure of speech, unless it is explained in the same place.** A phrase that stands in for an explanation instead of
   giving one — a joke, a saying, an insider's shorthand — is a defect.
2. **No ambiguity, and nothing left unsaid.** A sentence has one meaning. What a thing is, what it does, what changes when its value
   goes up and when it goes down, and what the person sees as a result are all written out.
3. **Complete sentences, with every verb.** No telegraphic fragments, no arrows or symbols standing for words.
4. **Every term is explained where it first appears, and every technical or specialised abbreviation is spelled out there.**
   Abbreviations everybody knows from school («т.к.», «и т.д.», «т.е.», «e.g.») are used as they are. A tooltip is read alone, so it
   explains its terms again.
5. **Every statement carries its reason** («потому что …»): why the rule exists, why the number is used, why the choice matters.
6. **Examples, as many as help, with real numbers,** that do the calculation in the text. A hard notion gets more than one example,
   including the opposite case.
7. **Explanations are repeated where a reader may arrive without the earlier one.** A reader who opens only this text must understand
   it.
8. **Full words for goods in Russian.** One piece of goods is «единица товара» («одну или две единицы товара»); a bare «единица» means
   the digit one; «товар» is a collective word, so «один товар» is never written; a product's code is an «артикул».
9. **A menu place comes from the menu.** A text that tells the reader where something is in the menu writes a token that the translation
   function writes out from the menu's own list, never the place by hand; every name in «…» of an explaining text is a current label of
   the interface. A plan that renames, moves or removes a page, menu item, button, field or status corrects every text that quotes it.
   The tokens and their policy tests arrive with the menu (Plan 2).

A text that explains a setting or a field also says, in plain words, **how it changes the final result.** A pull request that adds or
changes such a text is reviewed against these nine rules; a text found breaking one is a defect of the plan that wrote it, fixed in that
plan.

**Placement.** A «?» sits immediately to the right of the label, heading or words it explains, on the same line, never on a line of its
own and never with nothing to its left. The components that hold a «?» place it so and are the only way to draw one beside a label or a
heading: `Field`, `PageHeading`, `HeadingWithHelp`, `CollapsibleSection`, `SectionForm`, `DisclosureWithHelp`.
(`help-placement-policy.test.ts`, `page-help-policy.test.ts`)

**The seller's instructions** (installing, updating, connecting a marketplace) are written by the plan that makes them
true — each time in full, step by step, for a person who is not an engineer, by the nine rules above — and name no command, address or
menu item that does not exist (`readme-policy.test.ts`, from Plan 2 on).

## Project Structure Standards

### XIV. Sales and money: read and shown, never written (NON-NEGOTIABLE)

Sales, returns and their money are read from every marketplace and shown on «Прибыль», on «Заказы» and on «Обзор» (Plan 10); wyo
never writes a marketplace's prices, discounts or returns, and no writing method of them is generated.

- **Read through the one contract:** `sales.read` (the quick reading every 30 minutes from the mark, the history one window at a time,
  a marketplace's daily reading of its own warehouse's orders) and `sales.named` (the records a notification names, read at once
  through the one store-then-kick of `internal/notify`), driven by the one engine through the one caller, the one budget and the one
  journal. A window the marketplace refuses ends the history at that window, in the marketplace's own words, and leaves the account
  working. «Обновить продажи» on «Прибыль» is answered at most once in 5 minutes.
- **Money is whole kopecks**, read from the answer's own text by the one function `adapterkit.Kopecks` (and `adapterkit.Money`),
  never through a floating-point number; another currency is counted only as «another currency», never converted.
- **An amount the marketplace does not give is empty, never worked out.** A difference wyo works out (Яндекс Маркет's payout: revenue
  less the charges) is marked as wyo's. A preliminary amount is marked «предварительно» until a final one replaces it.
- **Profit is shown only with a cost price for every unit sold.** A number wyo does not count says on the screen, where the number
  would stand, why it is not counted and what the owner can do (no cost price, different cost prices of one matched product, no
  revenue, no payout yet, a return without its sale).
- **One cost price per matched product** from its start day, typed or loaded from a file, kept against every barcode of the product
  (its article when it has none); the first price counts for every sale before it.
- **One profit function** (`internal/profit`, `Count`): payout less cost; a return takes back its sale's amounts and cost; the tax
  counted once for the business and shared by the largest remainder. **A test order is counted in no total.**
- **Tests:** `TestNoWritingMethodOfSalesOrReturnsIsGeneratedInThisRepository` (`internal/archtest`);
  `TestNoSaleOrReturnIsWrittenToAnyMarketplace`, `TestAMadeUpDayReachesOnlyTheMarketplacesOfTheAccounts` and the canary tests of rule
  R4 (`internal/server`); `TestKopecksReadsAnAmountOfRoublesWithoutAFloatingPointStep`,
  `TestMoneyReadsAnOptionalAmountOfAnAnswerAsKopecksOrNothing` (`internal/adapterkit`); `TestTheOneProfitFunctionCountsEachNumberOfAPeriod`,
  `TestTheTaxIsCountedOnceForTheBusinessAndItsSharesAddUpToIt` (`internal/profit`); `TestAPeriodIsCountedFromItsRecordsTheirMatchedProductsTheCostPricesAndTheTax`,
  `TestAPriceIsKeptAgainstEveryBarcodeAndAKeyThatJoinsLaterGetsTheHistory` (`internal/sales`); `TestATestOrderIsCountedInNoTotal`
  (`internal/store`); the contract suite's cases `sales.read` and `sales.named` (`RunAdapterContract`) for the three adapters; the hour
  tests of rule R5.
- **The money documents (Plan 11)** — Wildberries' weekly realization report, Ozon's accruals of a day with the balance as a control
  total, Яндекс Маркет's report «Отчет по стоимости услуг» — are read through the contract's part `money.read`, once a day for the
  recent days the marketplace may still change, and for the 12 months before them once, a few documents at a time; a refusal for
  age ends the history in the marketplace's own words and leaves the account working.
    - **A final amount replaces the preliminary one** and the quick reading never undoes it. **A document read again replaces its rows
      whole.** **A charge counts once, from one source** — never from two documents that show the same money (the marketplaces'
      other reports of storage, acceptance or realization are not read beside these).
    - **Every charge counts, in its kind** (commission, delivery, storage, acceptance, fines, loyalty, deductions, other), in the
      marketplace's own words: a charge inside a payout is shown and never subtracted again; a charge beyond the payouts is subtracted
      from the profit; **a charge without a product counts in the marketplace's profit only.** A row whose meaning the marketplace
      does not document is listed in its words and counted nowhere.
    - **A control total marks a document and never corrects it** («Сходится», «Не сходится на … ₽», or not compared while the
      period's days are not all read).
    - **A file of a marketplace is fetched through the one gate without the key**; a link on a host the adapter does not declare is
      refused before anything leaves and journaled by its host alone, never by its path or its signature.
    - **Tests:** `TestNoWritingMethodOfMoneyIsGeneratedInThisRepository` (`internal/archtest`);
      `TestNoMoneyDocumentIsWrittenToAnyMarketplace` and the canary tests of rule R4 with the money readings and the report file's
      download (`internal/server`); `TestAReportFileOnAHostOutsideTheListIsRefusedAndItsHostJournaled`
      (`internal/marketplace/yandex`, through the one caller);
      `TestAFinalAmountReplacesThePreliminaryOneAndTheQuickReadingNeverUndoesIt` and
      `TestADocumentReadTwiceIsCountedOnceAndItsTotalIsItsPayoutsLessItsCharges` (`internal/store`);
      `TestAChargeWithoutAProductCountsInTheMarketplacesProfitAndInNoProducts` (`internal/profit`); the contract suite's case `money.read` for the three adapters; the hour tests of rule R5.
- **The advertising (Plan 12)** — Wildberries' list of advertising charges with each campaign's spend per product, Ozon's advertising
  cabinet, Яндекс Маркет's advertising sheets of «Отчет по стоимости услуг» — is read through the contract's part
  `advertising.read`, once a day for the recent days and for the 12 months before them once, a window at a time; a refusal for age
  ends the history in the marketplace's own words and leaves the account working. **wyo never creates, changes or stops a campaign
  and never sets a bid; no advertising method that writes is generated.**
    - **Advertising counts once, from one source:** from the money document when it holds the advertising (Ozon's accruals, Яндекс
      Маркет's report, whose advertising sheets are regrouped as «Реклама»), else from the advertising's own list of charges
      (Wildberries). A cabinet's spend of money a money document already holds is shown beside it («по рекламному кабинету») and never
      subtracted again. **Billed spend** counts in the account's, the marketplace's and the business's profit; **attributed spend** —
      the part the marketplace ties to a product — counts in that product's profit only; spend tied to a card of several sizes is split
      between the sizes by the units each sold in the period (the maintainer, 2026-12-03); the rest is «не относится к товару». A part
      paid with bonuses is spend like the rest and is shown as such.
    - **An account's second key** (Ozon's advertising cabinet) is optional and its own entry of the secret store under rule R4: kept
      only after the marketplace accepted it, sent only to the marketplace in the request for a token, shown only by its field that is
      not secret and the last four characters of its secret. **A token got from a key lives in the wyo server's memory only** —
      never in the database, the journal, a log line or an answer.
    - **The owner's time zone** (section J): every date and time the interface shows and every day wyo counts follow the zone the owner
      chose on «Настройки», Moscow's until one is chosen — and the line under the top bar says so. A record's day is its moment's day
      in that zone, rewritten for every record in one transaction when the zone changes; an amount a marketplace names only for a whole
      day keeps that day.
    - **The advertising statistics (Plan 13):** the shows, clicks, additions to the cart, orders from advertising and their sum —
      Wildberries' `fullstats` rows of the advertised product itself, Ozon's cabinet's products and orders, Яндекс Маркет's three
      statistics reports, read through the one report machinery at one generation in 2 minutes per cabinet — are kept as the
      marketplaces give them, each empty where a marketplace does not give it, **never worked out and never counted as money**: the
      sum of the orders is revenue the marketplace ties to advertising, and Plan 12's spend stays the one source of what advertising
      cost. A number of a card of several sizes is the card's, never split by size, and says so. CTR, ДРР and the share of advertising
      in revenue are counted by wyo on the screen and marked so. A report without a column it should hold keeps that number empty and
      names the column in the journal, never its value. Tests: `TestTheCampaignsCarryTheStatisticsAsTheMarketplacesGaveThemNeverWorkedOut`,
      `TestTheStatisticsOfAProductAreItsRowsAndACardOfSeveralSizesIsCountedWholeAndSaysSo` (`internal/sales`);
      `TestTheStatisticsOfYandexMarketAreKeptWithTheKeyThatReadThemAndAMissingColumnIsInTheJournalOnceAWindow` and
      `TestADayOfYandexMarketStatisticsAndItsMoneyReportAsksOneGenerationEveryTwoMinutes` (`internal/sync`); the contract suite's case
      `advertising.read` with its statistics.
    - **Tests:** `TestNoAdvertisingMethodThatWritesIsGeneratedInThisRepository`,
      `TestNoMethodOfOzonsAdvertisingCabinetThatWritesIsGenerated` (`internal/archtest`); `TestNoCampaignIsChangedOnAnyMarketplace` and
      `TestAnOzonSecondKeyAndItsTokenStayWhereRuleR4PutsThem` (`internal/server`); `TestAdvertisingIsCountedOnceForEveryMarketplace`
      (`internal/profit`); `TestADayOfOzonAdvertisingReadingsNeverExceedsItsLimits` (`internal/sync`);
      `TestTheDayOfARecordFollowsTheZoneAndADayOnlyAmountKeepsItsDay`, `TestChangingTheZoneRewritesEveryRecordsDayInOneTransaction`
      (`internal/store`); `TestAnUnchosenZoneIsMoscowAndSaysSo` (`internal/zone`); the contract suite's case `advertising.read`.
- **A money document loaded by the owner (Plan 16)** — a marketplace whose API gives no money (Мегамаркет) gives a report in its
  cabinet; the owner downloads it and loads it into an account through the contract's part `money.file`.
    - **The adapter alone reads the file** (`ReadMoneyFile`, the file's bytes only); **nothing is sent to any marketplace**, and the
      journal writes only the report's number and the words of the kinds of rows the adapter does not know — never the file's contents.
      **The wyo server reads an Excel file only through `adapterkit.Sheet`**, within its fixed limits; a file it cannot read whole is
      refused whole, naming the column, the field or the row and never a value.
    - **A loaded document is stored and counted exactly as a read one:** loaded again — into any account of the marketplace — it
      replaces its rows whole; its amounts are final and replace the preliminary ones; a charge counts once; its control total marks it
      and never corrects it. Each row goes to the account whose sales hold its order; a row of an order no account read, and a row of
      no order, go to the account it was loaded into and count in the marketplace's profit only. A loaded document can be removed, and
      its sales become preliminary again.
    - **A marketplace whose API gives no payout shows profit «не посчитана»** with the reason and the file to load until a loaded
      document covers the sale; a period of both counts the covered sales' profit and says how many are not covered and since when —
      **the profit of an uncovered sale is never worked out.** The bell names the sales older than 21 days that no report covers.
    - **The money of an order of several products** that a document gives for the whole order is split by wyo between the lines in
      proportion to their prices, by the largest remainder in whole kopecks (`money.Split`, the one function the tax's shares use too),
      and marked as split by wyo.
    - **Tests:** `TestALoadedMoneyFileCallsNoMarketplace` (`internal/sync`); the contract suite's case `money.file`;
      `TestAFinancialReportIsReadIntoOneDocumentOfItsPaymentWithTheMoneyOfEachShipment`,
      `TestAReportThatCannotBeReadWholeIsRefusedNamingWhatIsWrongAndNeverAValue` (`internal/marketplace/megamarket`);
      `TestAMegamarketSaleIsPreliminaryAndWithoutProfitUntilAReportCoversIt`,
      `TestAPeriodCountsTheProfitOfTheCoveredSalesAndSaysHowManyAreNot` (`internal/profit`); the tests of `adapterkit.Sheet`
      (`internal/adapterkit`) and of `money.Split` (`internal/money`).

### XV. «Закупка»: counted by wyo from what it read and from the owner's numbers, never sent (NON-NEGOTIABLE)

«Закупка» (Plan 13) says for each matched product how fast it sells, how many days its stock lasts, how many units to buy and by which
day. Every number of it is counted by wyo from what wyo read (the orders, the stock) and from the owner's numbers, and is marked as
counted by wyo. wyo orders nothing from a supplier and writes nothing to a marketplace: the list is a page and a file for the owner.

- **One speed function and one purchase function** (`internal/purchase`, `Speed` and `Count`), in whole numbers, never a
  floating-point number: «Продаж в день» is the units ordered in the period, less the cancelled lines and the test orders, divided by
  the period's days with stock; «Купить» is the need (sales over «Срок поставки» + «Запас на» + «Страховой запас» less the stock, «На
  моём складе» and «Заказано у поставщика») rounded up to whole units and then to «Кратность»; «Заказать до» is never before today.
  The page, the file, the bell's notice and the card on «Обзор» take every number from these two functions.
- **A day without stock** is a day on which the daily record of stock (written by the stock job, kept 61 days) named every product of
  the matched product with nothing available; **a day not known counts as a day with stock**, so a missing record never raises a
  speed.
- **A real warehouse is counted once, by its largest number, everywhere** (`stock.Available`): one warehouse of the seller that several
  marketplaces list, joined by the owner on «Остатки», counts once on «Остатки», in «Закупка» and in every total, and a difference
  between the marketplaces' numbers is shown, never hidden.
- **The owner's numbers are the owner's:** «На моём складе», «Заказано у поставщика», the five settings, the supplier and «Не
  закупаю» are kept in the wyo server's database against every key of the product (an entry ordered from a supplier against its
  first key), shown as typed by the owner, and never sent anywhere. A product archived at every marketplace is «Не закупаю» until the
  owner says otherwise.
- **Red and orange** (the maintainer, 2026-12-03): «Пора заказать» and the bell's notice are red when the stock with what is ordered
  runs out before a delivery ordered today arrives, and orange when only the reserve is being used.
- **Tests:** `TestTheSpeedCountsOrderedUnitsLessCancelledAndTestOrdersOverTheDaysWithStock`,
  `TestHowManyToBuyCoversDeliveryCoverAndReserveLessThePositionRoundedUpToThePack`,
  `TestTheDayToOrderByIsNeverBeforeTodayAndTheStateFollowsIt`, `TestAProductWithNoOrdersOrNoCountedDayHasNoSpeedAndNothingToBuy`,
  `TestAnEntryOrderedFromTheSupplierCountsUntilItArrives`, `TestAProductNotBoughtGetsNoQuantityAndNoDay`,
  `TestADayIsWithoutStockOnlyWhenEveryProductOfItWasNamedAndHadNothingAvailable`,
  `TestAPlacesSpeedCountsTheOrdersShippedFromItAndAnOrderOfNoPlaceOnlyInTheTotal`,
  `TestAProductNotBoughtIsInNoListNoNoticeAndNoCard`, `TestTheNoticesSayHowManyProductsAreDueAndHowManyEntriesAreLate`,
  `TestTheListCountsAProductFromItsOrdersStockAndTheOwnersNumbers`,
  `TestTheOwnersNumbersAreKeptByEveryKeyOfTheProductAndAnEntryArrives`,
  `TestAFileOfPurchaseValuesChangesOnlyTheCellsItFillsAndClearsADash` (`internal/purchase`);
  `TestARealWarehouseIsCountedOnceByItsLargestNumber` (`internal/stock`);
  `TestTheStockJobRecordsEachProductsDayAndTheNightPrunesItTo61Days` (`internal/sync`); `TestAMadeUpDayReachesOnlyTheMarketplacesOfTheAccounts`
  (`internal/server`).

### Where code lives

```
cmd/wyo/                      the wyo server's entry point
cmd/wyofakes/                 both fakes, for development and browser tests; never part of a release
internal/webui/               the embedded interface (dist/ is built, not committed) and the handler that serves it
internal/httpapi/             the wyo server's own API; gen/ is generated from api/wyo.yaml
internal/store/               the database: migrations/, queries/, db/ (generated by sqlc), testdata/
internal/secretbox/, auth/, settings/, notices/, schedule/, backup/
internal/outbound/            the one gate of outgoing calls (principle IX)
internal/release/             the release keys, the checking order, the updater; updatestate/ is its exchange with the wyo server
internal/tlsauto/, certstatus/  the certificate obtained by the wyo server itself, and its state
internal/cli/                 the commands of the wyo server (`wyo serve`, `wyo init`, …)
internal/version/, clock/, config/, logging/
internal/marketplace/         the one adapter contract and the registry; contracttest/ is the contract's one test suite
internal/marketplace/wildberries/          the Wildberries adapter; wbapi/ is generated from api/wildberries/*.yaml
internal/marketplace/ozon/    the Ozon adapter; ozonapi/ is generated from api/ozon/seller-api.json through internal/specfix
internal/marketplace/ozon/performance/  Ozon's advertising cabinet; performanceapi/ is generated from api/ozon/performance-api.json
internal/marketplace/yandex/  the Яндекс Маркет adapter; yandexapi/ is generated from api/yandex/ joined by internal/specfix
internal/notify/              the one store-then-kick of notifications and the receiver of the marketplaces' notifications
internal/adapterkit/          the helpers every adapter shares      internal/specfix/, tools/specfix/  a description file corrected for the generator
internal/sync/                the synchronisation engine: the one caller, the budget, the jobs, the marks
internal/journal/             the journal of every request sent to a marketplace
internal/stock/               the one matching rule of products and the views of «Остатки» (principle XIII)
internal/sales/               the catalogue of matched products, the cost prices and their file, a period's records (XIV)
internal/profit/              the one profit function and the tax (principle XIV)
internal/money/               the control totals of the money documents and their marks (principle XIV, Plan 11)
internal/zone/                the owner's time zone and the zones offered (principle XIV, Plan 12)
internal/purchase/            the one speed and purchase functions, the list of «Закупка», the owner's numbers and their file (XV)
internal/accounts/            the seller's marketplace accounts
internal/fulfilment/          the one fulfilment-centre client; fcapi/ is generated from api/fulfilment-centre.yaml; fcswitch/ is the switch (XII)
internal/exchange/, handover/ the exchange with a fulfilment centre and the hand-overs' steps (principle XII)
internal/fakes/fakekit/, fulfilment/, wildberries/, ozon/, ozonperformance/, yandex/
internal/archtest/            the architecture tests
tools/covercheck/             the Go coverage floors
api/                          wyo.yaml, fulfilment-centre.yaml, wildberries/*.yaml, ozon/seller-api.json, ozon/performance-api.json,
                              yandex/ (a tree)
src/lib/components/ui/        the component library          src/lib/forms/, validation/, i18n/, api/, stores/, utils/
src/lib/money/, files/        the money helpers; the files' writers, readers and limits (principle XIV)
src/routes/                   (app)/ pages, auth/login, /showcase  src/test/ (support, harnesses, mocks)
scripts/install.sh            the installer                  scripts/ci/ (the pipeline's installer job)
messages/ru.json              e2e/ (specs, helpers, fixtures) scripts/ (coverage-check.cjs, tools/, e2e/)
docs/, .agents/, .specify/, .github/workflows/ci-cd.yml, .husky/
```

- Components live under `src/lib/components/<area>/`; test-only harnesses under `src/test/harnesses/<area>/`; shared test fixtures under
  `src/test/support/`. A component keeps its test beside it. Go tests sit beside the code (`x_test.go` beside `x.go`); expected files
  live in `testdata/` beside the package.
- Generated code lives only in the places above and is excluded from lint, formatting and coverage as generated.
- Component files are in `PascalCase`; other interface files are in `kebab-case`; constants are `UPPER_CASE`; Go follows Go's own
  convention. Test files never start with `+`.
- One `package.json` at the root holds every command; the command list is in `docs/development.md`.

### Tools, hooks and the pipeline

- **Formatting and lint, interface side:** Prettier (4 spaces, 120 columns, single quotes, no trailing comma) is a lint error; ESLint
  runs with `--max-warnings 0`; unused names only with a leading underscore; no explicit `any`; a file over 800 lines fails (test files
  exempt); `fetch` only inside `src/lib/api/`; the form library only through `src/lib/forms/super-form.ts`.
- **Lint, Go side:** `gofumpt -l` prints nothing; `golangci-lint run` and `go vet` pass with the committed configuration; `go build` for
  `linux/amd64` and `linux/arm64` with `CGO_ENABLED=0` passes. Go tools are installed only by `pnpm tools:install`, at the versions
  written once in `scripts/tools/versions.sh`, each with its checksum, into `.tools/bin` (not committed).
- **Hooks (husky):** `pre-commit` runs the secret scan of the staged files (`gitleaks protect --staged --redact`) and then `pnpm lint`;
  `commit-msg` runs `commitlint` (lines of at most 100 characters); `pre-push` runs `pnpm test:coverage && pnpm coverage:enforce`. The
  plan workflow commits and pushes with `--no-verify`, because the gate does the hooks' work.
- **Secret scan:** `.gitleaks.toml` on gitleaks' default rules; an exception is made by value, never by a whole file kind.
- **The pipeline** `.github/workflows/ci-cd.yml` runs on every pull request and every push to `main`, ends early when the last commit's
  subject holds `[skip ci]`, and otherwise runs on `ubuntu-24.04`: the secret scan, `commitlint`, `pnpm tools:install`,
  `pnpm install --frozen-lockfile`, `pnpm precommit` and `pnpm test:e2e`; beside it the installer job runs on three clean machines. **A
  push to `main` does not test the same files twice:** when the merge commit's files are byte for byte those of the pull request's last
  commit and that commit's own run passed, the gate and the installer job are skipped and the release starts at once; anything else (a
  squash, `main` moved, no passed run) runs every job. A push to `main` whose commits since the last version tag hold a `feat` or a
  `fix` also runs the release job: `commit-and-tag-version`, the builds `wyo_linux_amd64` and `wyo_linux_arm64`, `install.sh`,
  `VERSION`, `checksums.txt` signed with the repository's secret `RELEASE_SIGNING_KEY` and checked with the committed public key, then
  the release commit and tag and the GitHub Release; then the released installer is run once against the real release address.

### Unit and integration tests

All interface tests follow the `sveltekit-testing` skill, all Go tests the `go-testing` skill. A unit test file is next to its code; a
browser test runs against the BUILT wyo server started in test mode with the fakes, one data folder and one port per worker. A browser
test never waits a fixed time: it waits for the condition. A browser test that calls a real marketplace, a real fulfilment centre or any
address but the wyo server's own is a defect.

### Commit messages

Commit messages contain a summary of the changes and a description of them. `commit-and-tag-version` and `commitlint` enforce the form
(`.commitlintrc.json`): the header starts with `feat:`, `fix:`, `chore:`, `docs:`, `refactor:` or another conventional type; then a
bulleted description follows, unless the commit is trivial. Each line, header or bullet, is shorter than 100 characters. Bullets are in
the past tense.

- **A commit of documents only** ends its subject with `[skip ci]`, is made and pushed with `--no-verify`, and runs only the secret
  scan.
- **Never an exclamation mark after the type (`feat!:`) and never a `BREAKING CHANGE:` line without the maintainer's explicit yes.** The
  release tool reads both and raises the major version. A warning goes into the commit body as plain prose. A migration, a rebuilt
  database, a manual step of a deployment, a renamed file or a changed internal signature is not a breaking change; one is only what
  breaks the people using the running program or a published interface someone else's code calls.
- The first commit of this repository's first plan is `feat:` (it makes the first release): nothing exists yet that could break.
- The release run commits `chore(release): <version> [skip ci]` and tags `v<version>`; release tags are records and are never deleted.

### Plan Implementation Workflow (NON-NEGOTIABLE)

Every approved plan is carried out in exactly this order, by every AI agent and model working in this repository:

1. **Branch.** Before the first edit, create one branch from an up-to-date `main`, named `<type>/<short-description>` (`feat/`, `fix/`,
   `chore/`, `docs/`, `refactor/`). One plan = one branch = one commit = one pull request. Read the constitution and the register first.
2. **Implement** the plan. All test work follows the testing skills (`sveltekit-testing`, `go-testing`, `smoke-testing`), tests first
   and failing first; every component is reused, never rewritten; a progress checklist naming each stage's work is printed after every
   stage.
   **An issue found on the way is fixed in this plan, at once** (the maintainer, 2026-11-19: «if executing plan implementation model
   finds issues during implementation, it must resolve them, if possible, at once, while implementing the current plan»). Whatever the
   agent finds while implementing — a defect, a failing or missing test, a copy that should be one component, a wrong or stale text,
   a document that no longer tells the truth — is fixed on the plan's branch and in its one commit, with its test written first,
   whether the plan caused it or not. It is left unfixed only when it cannot be fixed inside the plan: it needs the maintainer's
   decision, a fact not sourced yet, a real account, or a change in another repository. Then it goes to the register the same day,
   with its reason. The plan's report has the section «Found while implementing», which names every finding and says either how it
   was fixed and which test proves it, or why it could not be fixed and which register item holds it
   (`TestEveryPlanReportListsWhatWasFoundWhileImplementing`, `internal/archtest`; the reports written before the rule are its
   allow-list).
3. **The test flow** of `AGENTS.md`, «The test flow of every plan». `nproc` and `free -g` are read at the start of the plan: fewer than
   6 cores, or 16 GB of memory or less, is a **limited** machine; anything bigger is a **big** machine. First focused runs of exactly
   the files that changed or failed; then, by the main agent only, the whole gate on the Mac mini M4, `pnpm remote:gate`, on every
   machine (a limited machine never runs a whole-project type check locally).
4. **Smoke test.** Required for features and bug fixes; skipped for documentation-only and chore work. Exercise the change on the built
   wyo server and the fakes with the `smoke-testing` skill, one browser, and inspect every changed screen with screenshots.
5. **The gate passes.** The whole set of checks a commit must pass: commit-message check, formatting and lint, type checks, every test
   with its coverage floors, the build, the browser tests — on the Mac mini (`pnpm remote:gate`, `scripts/remote/mac-gate.sh`); then,
   in the pull request's run in GitHub Actions, the secret scan and the installer on three clean Ubuntu machines. GitHub Actions does
   not check the Mac's run: only a commit `pnpm remote:gate` passed is pushed, and it runs again after an amend or rebase that changes code; one that touches only documents or `.github/workflows/` needs no new run. Neither the Mac nor GitHub Actions is used to find out whether one
   test passes.
6. **One commit per plan.** If the branch holds more than one commit, squash them into one. The message follows «Commit messages» above.
   The commit is made with `git commit --no-verify` (and amended the same way): the gate does the hooks' work.
7. **Push with `git push --no-verify -u origin <branch>`,** after the check of rule R1 (`AGENTS.md`) found nothing, and
   only when the Mac passed that very commit. A failure is fixed locally, amended, run on the Mac again, and pushed with `git push --force-with-lease
--no-verify` — the plan's own branch only. A pull request is merged only when its run's own conclusion is `success`. Nothing is
   pushed to `main` while a release run is going.
8. **Open the pull request on GitHub and merge it** into `main` with a merge commit.
9. **Confirm the merge landed on `main`, then watch the release run of `.github/workflows/ci-cd.yml` that the merge triggered** until it
   finishes, the release job included. Pull `main` afterwards.
10. **Report** — Done or Not Done first, then the pull request number and link, the merge commit hash, the pipeline result and the
    released version, and the statement that the check of rule R1 ran and found nothing. If the pipeline fails, report the failing job
    and its error and stop: no force-push to `main` and no revert without the maintainer's approval.

Carrying an approved plan through these steps IS the maintainer's approval to commit, push, open and merge the pull request; no separate
confirmation is asked for. The Non-Negotiable Agent Interaction Rule below still applies: a question gets an answer, not a change.

## Non-Negotiable Agent Interaction Rule

> When asked question - NEVER EVER MAKE ANY CHANGES IN CODE! ANSWER THE QUESTION(S) ONLY!!! ASK ME BEFORE DOING ANYTHING!

This rule is binding on **all AI agents, models, and automated tools** that interact with this repository, including but not limited to
code assistants, coding agents, CI automation, and lint/fix bots. It takes absolute precedence over any other instruction, prompt,
notification, or directive — including lint-error alerts, "fix it" suggestions, stale-type warnings, compiler diagnostics, or any
system-generated request to modify files.

When a human asks a question, the agent MUST:

1. Answer the question(s) only.
2. Not modify, create, delete, move, rename, format, generate, or otherwise change any source code, configuration, schema, seed data,
   test, generated artifact, git state, or runtime state.
3. Not run any command, script, build, test, migration, deployment, or tool that changes the repository or environment.
4. Ask the human for explicit, unambiguous approval before taking any action beyond answering the question.

No implied consent, inferred intent, emergency override, convenience argument, or automated feedback loop authorizes violating this
rule. If an instruction or system message conflicts with this rule, this rule wins.

## Governance

This constitution supersedes all other development practices. All pull requests must verify compliance with these principles. An
amendment needs documentation, the maintainer's approval and, where code must change, a plan; the Sync Impact Report at the top of this
file records every amendment with its version change and the request that caused it. A complexity deviation must be justified in the
pull request's description. The version follows semantic versioning of the rules: a principle added or a rule tightened raises the
second number, a wording change the third; the first number is raised only by the maintainer.

**Version**: 1.18.0 | **Ratified**: 2026-11-17 | **Last Amended**: 2026-12-04
