# The marketplace connector: a free, open-source web program a marketplace seller installs on its own server — a window into the seller's marketplaces with the seller's own keys: one order list, the stock in every warehouse, sales and money, and what to buy and when — the high-level plan

> A high-level plan, without a plan number. Written 2026-11-17; the first plan of this repository (`https://github.com/prankyman/wyo`).
> **Rewritten 2026-11-29**, when the maintainer switched the connection to a fulfilment centre off (section «The maintainer's answers
> of 2026-11-29»; register item 44). The research it cites by short names — «MC» (similar software, marketplace terms, stack), «FA»
> (fulfilment systems' public APIs), «WBA» (Wildberries tokens), «WBF» (Wildberries FBS orders, supplies, stickers, codes), «WBP»
> (Wildberries products, stock, returns) — is kept by the maintainer outside this repository; the marketplaces' own pages it relies on
> are in `docs/marketplaces/`.
>
> **This is not an implementation plan.** Each stage below becomes a detailed plan of this repository, written here, with its own
> research check, before any code of that stage.

**Every AI agent that writes a stage's plan or implements it follows the `AGENTS.md` principles — global (`~/.agents/AGENTS.md`) and
this repository's own — and uses this repository's testing skills for all test work.** Only the main agent runs whole-codebase checks
and full test suites; a subagent runs only its own test files; at most 3 subagents at once; every subagent prompt repeats these rules
and the rule "everything is a component and is reused".

## Terms used below

- **The marketplace connector** (short: the connector) — the program this plan describes. Its product name is **wyo**.
- **The seller** — the company that sells on marketplaces and installs the connector. **The owner** — the person who signs in to it.
- **The maintainer** — the person who runs this project and decides its questions.
- **A marketplace key** — the seller's own key or token of a marketplace, typed by the owner into the connector.
- **FBS** — the seller-warehouse scheme (the order is packed outside the marketplace and handed to it). **FBO** — the
  marketplace-warehouse scheme (the goods lie in the marketplace's warehouse).
- **A fulfilment centre** — an outside warehouse company that stores, packs and hands over the seller's goods. It works with the
  marketplaces directly; the connector does not talk to it (2026-11-29).
- **«External API»** (on the screens «Внешний API») — the setting the first stages built to connect a fulfilment centre's system;
  switched off and hidden by Plan 8a (section «The connection to a fulfilment centre — switched off»).

## The maintainer's request and answers (2026-11-16 and 2026-11-17)

Kept as they were said. Every part about a fulfilment centre was withdrawn on 2026-11-29 (next section).

- "Let's call the 'intermediary system' … a 'marketplace connector'."
- "It must be some free OpenSource web software written in probably GO and SvelteKit, that could be easily installed on any linux OS
  (some VPS|VDS or similar) with some script that just installs the whole thing, and only, probably asks the domain name and couple other
  settings (such as, I guess, the username|password of the owner). The website (software) itself upon the first log-in just asks for the
  marketplaces (WB, OZON, YM, Megamarket, Avito (don't know if Avito is needed, you advise), Lemana Pro (not sure, either)) seller API
  keys and then just works. It periodically, like once in half hour pulls the data for the software itself (or can do it on demand by
  button click … but allow it not too often), and then it serves as a channel between the marketplaces … and [a fulfilment centre's
  system]." — the channel was withdrawn on 2026-11-29.
- "The connector must not communicate with [a fulfilment centre's system] unless another setting is selected inside it - 'external
  API', which the user of the connector must be instructed to point to [that system's] API with the key created inside [it]." —
  withdrawn on 2026-11-29.
- The connector names no fulfilment product, "but must say in its description what it does, and mention, among other things, that it
  can work with external fulfillment centers." — the mention was withdrawn on 2026-11-29; the naming rule stays (R1).
- The feature list of an earlier conversation is what matters; its technical and legal claims are not taken for granted ("take only
  the gist … think for yourself, and research the available similar software").
- Licence: "Apache-2.0 for now". First version: as recommended (section «Stages»). "Don't forget the step where a separate repo must be
  created and set up for development. The agents rules and skills must come (or at least be based on) from [the maintainer's other]
  repo."
- The name: «wyo - is the name». No domain: "I am not planning to have a website". The trade mark: "Let's forget about the trademark,
  so far". No marketplace keys yet: "Right now you'll have to do all work pretty much blindly".

## The maintainer's answers of 2026-11-29

- «there is no need to deal with the fulfillment center any longer. This feature will be, most probably - closed completely, but for
  now - just disabled and hidden from the user. In other words, this software (WYO) will be everything as planned in the grand plan, but
  not the connector to [the fulfilment software], as it is no longer needed.»
- «WYO now only reads and analyzes and based on that does the ordering of new stock, and so on.»
- «WYO no longer will work with them. FOs work with marketplaces directly. WYO -is only a window into the the marketplaces, a dashboard,
  an analytics tool, helping to see the sales picture, and necessity to replenish the stock.» — the description loses «can work with
  external fulfilment centres».
- Asked whether wyo only reads and shows stock and never writes a number to a marketplace: «Yes». Asked whether Stage 5 (supplies to
  marketplace warehouses through the fulfilment centre) is dropped completely: «Yes».
- The register items about a fulfilment centre stay open, marked as on hold while the connection is switched off.

## The rules that bind every stage

- **R1. No fulfilment product is named.** No file, screen, text, example, test, commit message or package name of the connector
  names a fulfilment product, its website, its domains or its owner. The list of words searched for before every push is kept by the
  maintainer outside this repository.
- **R2. The fulfilment-centre API is neutral** — withdrawn for every new stage on 2026-11-29. While the switched-off code of the
  connection exists, the constitution keeps this rule for that code: its documents describe the format in their own words, as a
  specification any fulfilment centre's system may implement, and name no product.
- **R3. Alone.** The connector talks only to the marketplaces and to its own release address. It never sends anything anywhere
  else — no usage statistics, no update check that carries data about the installation, nothing to a fulfilment centre.
- **R4. The seller installs it and types the keys.** The connector runs on a server the seller owns or rents, and only the seller's
  own people sign in. A marketplace key never leaves that server and is not written to a log. Wildberries' rule reads «Персональный
  токен … нельзя передавать третьим лицам или использовать в облачных сервисах» and allows the Personal token for the seller's own
  programs «развёрнутым на собственной или арендованной инфраструктуре» (WBA §1.1, §1.5 and its addendum; MC §4.1).
- **R5. Nothing is hidden from a marketplace.** The connector names itself and its version in every request, keeps inside each
  marketplace's documented request limits, and waits as the marketplace's answer tells it. No request disguising, no proxies, no
  rotation of addresses. Polling moments are spread at random only so that many installations do not ask in the same second.
- **R6. One contract.** One marketplace-adapter contract that every marketplace implements, one synchronisation engine; nothing
  marketplace-specific outside its adapter; every piece of interface used twice is one component. (The switched-off fulfilment-centre
  client stays the only one of its kind while its code exists.)
- **R7. Free and open:** Apache-2.0, no paid edition, no licence key.

## What the research found (2026-11-17)

- **Nothing like it can be installed today.** The nearest, BormoStats (GPL-3.0, Python, six services under Docker Compose), shows
  profit, money and advertising for three marketplaces and has no joint order list and no simple installer (MC §1). The cloud products
  it would stand beside cost a small seller from about 2 200 to 13 000 ₽ a month (MC §2).
- **The marketplaces change their interfaces about every 2–3 days:** 88 official change notices from Wildberries, 74 from Ozon and 23
  from Яндекс Маркет in six months (MC §8). A program that is not updated breaks.
- **Keys expire:** a Wildberries token after 180 days, an Ozon key after 3 months since 2026-09-03; a Яндекс Маркет key does not (MC §4).
- **Ready clients in Go exist** for Wildberries (generated nightly from the official description files) and Ozon; Яндекс Маркет
  publishes its own description file; none was found for Мегамаркет and Авито (MC §5).
- **The marketplaces' own terms allow the connector** (read 2026-11-17 from the pages saved in `docs/marketplaces/`):
  - **Wildberries** — «Облачный сервис или локальное решение: как отличить и какой токен выбрать» (updated 16.09.2026) names «Программа
    на арендованном VPS/VDS — вы арендуете сервер и сами устанавливаете ПО» a local version that takes the **Personal token**. «Как
    подключиться по API через токен» (updated 28.05.2026) forbids only passing that token to third parties or using it in cloud
    services, which R4 already excludes. Its **test token** works against the WB API sandbox with generated data — the first safe check
    once the maintainer has a Wildberries account. The platform agreement concerns services of WB's catalogue, which the connector is
    not; the saved copy holds only its contents.
  - **Ozon** — the seller contract («Договор для продавцов», 111 pages) has no clause against the seller's own program using Seller API;
    it names Seller API as an ordinary way of sending data.
  - **Яндекс Маркет** — the seller contract (in force from 2026-10-04, 63 pages) has no such clause; 6.42 makes the seller answer for
    every action under its own access. «Передача информации третьим лицам запрещена» is on the page for IT partners, companies listed
    in Yandex's catalogue; the connector does not apply to be one. That page also asks integrations to identify themselves — R5 does.
- What FA found about fulfilment systems' public APIs is no longer used (2026-11-29).

## What it is built of

- **One program.** A Go server with the interface built by SvelteKit as static files and embedded in the binary (`adapter-static`,
  Go `embed` with the `all:` prefix for the `_app` folder — MC §6). One file to install, one service to run.
- **One database file** (SQLite) beside the program, with a daily dump kept for 7 days. Postgres is not offered in the first stages.
- **The marketplace-adapter contract:** check a key and say when it expires; read orders since a mark; read an order's state; read
  stock in the marketplace's own warehouses and in the seller's warehouses at it; read product cards; read sales, money and
  advertising rows. Each adapter says which of these it supports; the screens ask the adapter, never the marketplace's name. Clients
  are generated from the marketplaces' description files where they exist, so a change arrives as a difference in a file. **Nothing new
  writes to a marketplace:** the writing parts the first stages built for the exchange with a fulfilment centre (confirming an order,
  its label, marking codes, the hand-over) are switched off with it, and no stage writes stock, products or supplies.
- **The synchronisation engine:** a scheduler with one request budget per marketplace and seller account read from the marketplace's
  own limit headers, marks of what was read, retries with growing pauses, and a journal of every request (method, path, status,
  duration — never a key or a body).
- **Keys at rest:** every marketplace key encrypted with a key file only the service's user can read; the screens show the last four
  characters and the expiry date.
- **Sign-in:** one owner created by the installer, more people added by the owner; passwords hashed; sessions in the database.
- **HTTPS by itself:** the program obtains and renews its certificate for the domain the installer was given (the CertMagic library, or
  Caddy in front — chosen in Stage 1 by a test on a bare server).
- **The installer:** one script that downloads the signed release, checks its signature and checksum, asks for the domain and the
  owner's login and password, creates the service and starts it. **Updates:** the program checks for a new signed release once a day
  and installs it by itself (the owner can turn this off and update by a button); the check sends nothing about the installation.
- **Size:** a server of 1 processor core and 1 GB of memory is the target (about 1 920 ₽ a month at the cheapest provider read, MC §6);
  the real use is measured in Stage 1, not assumed.

## The marketplaces, in order

1. **Wildberries, Ozon, Яндекс Маркет** — the three with the most sellers and with usable description files.
2. **Мегамаркет** — after its documents are read (`docs/marketplaces/` holds its API descriptions).
3. **Авито and Лемана ПРО** — last, and only on demand: no ready client exists, and Лемана ПРО issues keys only after an application.
   The advice given to the maintainer is to leave both out of the first stages.

## What the seller sees — the features, by stage

| Stage                        | What it adds                                                                                                                                                                                                                                                       |
| ---------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 0                            | The repository and its development set-up (below).                                                                                                                                                                                                                 |
| 1 — the first usable version | Installation; the owner's sign-in; the keys of Wildberries with their health and expiry dates; one order list (FBS orders with their state; FBO orders read-only); the journal of requests; updates.                                                            |
| 2                            | Ozon and Яндекс Маркет: keys and the order list. Stock: what lies in each marketplace's own warehouses and in the seller's warehouses at it, read and shown, never written (Plan 9).                                                                             |
| 3                            | Sales and money: sales and returns, the marketplaces' commissions, logistics and advertising spend read in; the cost price typed per product; profit per product and per marketplace (Plans 10, 11 and 12).                                                        |
| 4                            | Planning — the need to replenish the stock: how many days each product's stock will last at the present speed of sales, what to buy and when, a purchase list as a file.                                                                                           |
| 5                            | **Dropped on 2026-11-29** (it was supplies to marketplace warehouses through a fulfilment centre).                                                                                                                                                                 |
| 6                            | Мегамаркет; Авито and Лемана ПРО on demand.                                                                                                                                                                                                                        |

Stages 1 and 2 also built «External API» and the exchange of orders, labels, statuses, marking codes and hand-overs with a fulfilment
centre for all three marketplaces (Plans 4, 6, 6a and 8); Plan 8a switches it off and hides it.

Left out on purpose (other products do them, each adds a risky write to a marketplace): automatic price changes, advertising bid
management, automatic answers to reviews, competitor tracking (MC §9). Left out on 2026-11-29 by the maintainer: anything that writes
to a marketplace for packing, stock or supplies, and anything that talks to a fulfilment centre.

## The connection to a fulfilment centre — switched off (2026-11-29)

Stages 1 and 2 built it: «External API», the one fulfilment-centre client speaking the neutral API of `docs/fulfilment-centre-api.md`,
the exchange of orders, labels, statuses and marking codes, and the hand-overs with their documents, for Wildberries, Ozon and Яндекс
Маркет (Plans 4, 6, 6a and 8; the step-by-step exchange is in Plan 4). **Plan 8a**
(`.agents/plans/wyo-plan-8a-fulfilment-centre-connection-switched-off-and-hidden-from-the-owner.md`) switches it off and hides it from
the owner: no setting, no screen and no text shows it, and the wyo server calls no fulfilment centre. Its code and its tests stay until
the maintainer decides whether it is removed completely (register item 44). No stage builds on it.

## How often it asks

- **For its own screens:** every 30 minutes — orders, sales, stock in the marketplaces' warehouses and in the seller's warehouses at
  them; product cards every hour; money rows once a day; Яндекс Маркет's orders also by its own notifications where the connector's
  address is public; «Обновить» by a button, answered at most once in 5 minutes.
- A few seconds of random shift on every timer (R5).

## Stage 0 — the repository and its development set-up

Done 2026-11-17 (Plan 1); kept as a record. Steps 4 and 5 built the fake fulfilment centre and the neutral specification, which are
switched off with the connection (Plan 8a).

1. **Decided (2026-11-17):** the name **wyo**; the repository `https://github.com/prankyman/wyo`. No domain: the connector has no
   website of its own — each seller opens it at the address of its own server, and development runs on `localhost`. The trade-mark
   check is set aside; a web search on 2026-11-17 found no software product named «WYO».
2. **The premises — done 2026-11-17** (research section). The marketplaces' saved pages are committed in `docs/marketplaces/`, to be
   read again whenever a rule is in doubt.
3. **The repository** is set up with: `LICENSE` (Apache-2.0); a `README` saying what the program does; `AGENTS.md` based on the
   maintainer's existing rules for AI agents — the register of requests, the rule to name the program, the rule about reading long
   files, one plan = one branch = one commit, tests first and never rigged, everything is a component, heavy checks only by the main
   agent — rewritten for a Go server with a SvelteKit interface and stripped of everything R1 forbids; `.agents/skills/` with a testing
   skill for the interface, a smoke-testing skill and a new skill for Go tests; `.agents/plans/`, `.agents/research/`,
   `.agents/backlog.md`; a short constitution (R2–R7, the adapter contract, where code lives, the test rules).
4. **The tools:** Go and Node versions pinned; linting and formatting for both; unit tests for both; a build that embeds the
   interface; fake marketplaces (and the fake fulfilment centre, switched off with the connection) for tests — no test ever calls a
   real marketplace; continuous integration that runs all of it and, on a tag, builds and signs the release.
5. **The neutral specification** `docs/fulfilment-centre-api.md` and its description file — switched off with the connection.
6. **The check of R1 before every push:** a search of the whole tree and of the commit messages for the maintainer's list of words,
   run by the agent from outside this repository.

## Stages 1–6

Each is one plan of this repository, written when the stage before it is released (terms, the request and answers, today, premises,
lettered sections, data, code, tests, stages and gate, not in the plan, rules for agents). Each is developed and tested against the fake
marketplaces.

**The detailed plans written on 2026-11-17, and what the maintainer decided that day:**

- Stage 0 is **Plan 1**,
  `.agents/plans/wyo-repository-set-up-agent-rules-skills-constitution-tools-component-library-theme-fakes-fulfilment-centre-api.md`.
- Stage 1 is **three plans** (the maintainer: «3»), each releasable alone: **Plan 2**, the program itself,
  `.agents/plans/wyo-program-go-server-embedded-interface-database-owner-sign-in-installer-https-updates-signed-release.md`;
  **Plan 3**, Wildberries read-only, `.agents/plans/wyo-wildberries-keys-adapter-synchronisation-engine-order-list-request-journal.md`;
  **Plan 4**, «External API» and the exchange,
  `.agents/plans/wyo-external-api-wildberries-fbs-exchange-with-a-fulfilment-centre-orders-stickers-codes-hand-over.md` (switched off
  by Plan 8a).
- The interface is in Russian only, with the machinery for more languages kept («Russian only. But do create the languages
  capability.»).
- One owner signs in; "more people added by the owner" of «What it is built of» waits in the register («What more people? … Is this
  a sought-after functionality?»).
- The whole set of checks runs in GitHub Actions, the installer's and the certificate's tests included («If the GH Actions passes
  fine for you - not a problem!»); the choice between CertMagic and Caddy in front is made there, not on a bare server. (Since
  2026-11-19 the whole gate runs on the Mac mini; register item 39.)
- The signature of a release is made by Plan 2, together with the installer and the updater that check it, not by Stage 0.

**Stage 2 so far:** Ozon is Plans 5, 6 and 6a, Яндекс Маркет Plans 7 and 8 (their exchanges switched off by Plan 8a). **2026-11-29:**
Plan 8a switches the connection to a fulfilment centre off and hides it; **Plan 9**
(`.agents/plans/wyo-stock-products-and-stock-read-from-the-marketplaces-stock-page-that-only-shows-wildberries-product-names.md`) reads
and shows the stock and closes Stage 2. The two stock plans written on 2026-11-21 that wrote stock to the marketplaces were dropped
the same day.

**Stage 3, written on 2026-12-02:** three plans by layer (the maintainer: «3»), each releasable alone. **Plan 10**,
`.agents/plans/wyo-sales-returns-order-prices-cost-price-and-the-profit-page-with-preliminary-numbers.md`: sales and returns of the three
marketplaces, the prices of orders on «Заказы», the cost price per matched product with its start day — typed or loaded from a file —,
the tax, and the page «Прибыль» with preliminary numbers. **Plan 11**,
`.agents/plans/wyo-money-the-marketplaces-financial-reports-final-numbers-delivery-storage-fines-and-every-other-charge.md`: the
marketplaces' financial reports once a day — final numbers, and delivery, storage, acceptance, fines and every other charge. **Plan 12**,
`.agents/plans/wyo-advertising-spend-read-from-the-three-marketplaces-with-the-optional-ozon-advertising-key.md`: advertising spend per
campaign and per product, Ozon's through a second, optional key of its advertising cabinet. The maintainer's answers of 2026-12-02: the
cost price is typed once for a product matched by barcode, then article, and counts on every marketplace, each price from its day
(«yes»); typed and loaded from a file («both»); profit before and after one tax percentage, of revenue or of profit («with tax»); the
past read 12 months back where the marketplace keeps it, «Заказы» staying at 90 days («12 months»); each order shows what the buyer paid
and what the seller gets («Yes»); one page «Прибыль» with three tabs, on the phone's strip in place of «Площадки», and a card on «Обзор»
(«Agree»); Ozon's advertising through a second key («Second key, optional, with explanation how to get it and what it is for»). The
research they rely on is in `.agents/research/*-check-2026-12-02.md`; what the documents leave open is checked on the first real
accounts (register items 46, 47 and 48). Plan 12 was released as 0.0.18 on 2026-12-03, which closed Stage 3.

**Stage 4, written on 2026-12-03:** two plans (the maintainer: «2 plans»), each releasable alone. **Plan 13**,
`.agents/plans/wyo-purchasing-page-sales-speed-days-of-stock-what-to-buy-and-when-the-purchase-list-file-and-advertising-statistics.md`:
the page «Закупка» — the speed of sales from the units ordered, cancelled and test orders left out, over 30 days by default (7, 14, 30 or
60) without the days without stock, which wyo starts recording once a day; how many days the stock lasts, also per warehouse; «Пора
заказать», what to buy and by which day, from five settings per product; the purchase list as a CSV or Excel file; one physical warehouse
listed by several marketplaces counted once, on «Остатки» too; the owner's own numbers — units in a warehouse no marketplace knows and
units ordered from a supplier —, explained on the screen; a notice behind the bell and a card on «Обзор»; also the advertising
statistics (register item 53) and the leftovers of Plan 12. **Plan 14**,
`.agents/plans/wyo-goods-on-the-way-to-the-marketplaces-warehouses-read-from-wildberries-ozon-and-yandex-market-for-the-purchase-list.md`:
the goods on their way to the marketplaces' own warehouses, only read — Wildberries' deliveries, Ozon's counters of its stock analytics,
Яндекс Маркет's supply requests — and counted on «Закупка». The maintainer's answers of 2026-12-03 are in Plan 13's «The maintainer's
request and answers»; the research is `.agents/research/marketplaces-supplies-on-the-way-official-documents-check-2026-12-03.md`; the
checks on real accounts are register items 55 and 56.

**Stage 6, written on 2026-12-04:** Мегамаркет in two plans (the maintainer: «2 plans»), each releasable alone. **Plan 15**,
`.agents/plans/wyo-megamarket-key-adapter-dbs-and-click-and-collect-orders-products-stock-fake-megamarket.md`: the token, the adapter
that only reads the orders the seller delivers itself (DBS) and those buyers collect from its shops (C&C, P&C) — the only schemes
Мегамаркет runs; FBS and FBO are gone (corrected the same day, the maintainer: «Yes») — with the connector's two new schemes `dbs` and
`pickup`, which register item 19 reuses for the other three marketplaces (the maintainer: «Make sure the next feature in backlog is to
add DBS && CC to all marketplaces»), the shops, the products, the stock in the seller's warehouses and shops, and the fake Мегамаркет. **Plan 16**,
`.agents/plans/wyo-megamarket-sales-the-financial-report-loaded-by-the-owner-advertising-and-profit.md`: the sales and prices from the
orders; the financial report, which Мегамаркет gives only in its cabinet, loaded by the owner as a file — profit is «не посчитана» with
the reason and the file to load until a report covers the sale (the maintainer: «(a), if the seller did not upload the report …, and
(b), if the seller did upload it. It must be clear to the seller what to do»); the advertising report read through the API. The research
is `.agents/research/megamarket-official-documents-check-2026-12-04.md`. Авито and Лемана ПРО stay last and on demand.

## Not in this plan

- A cloud edition hosted for many sellers: Wildberries' Personal token may not be used in a cloud service (R4), so it would need
  registration with the marketplaces — a different product.
- A desktop edition for a seller's own computer: the readings every 30 minutes and the marketplaces' notifications need a program that
  is always on.
- Packing orders, writing stock and making supplies — the maintainer, 2026-11-29: «WYO now only reads and analyzes».
- Anything of R5's list, in any stage.

## Developed without marketplace keys

The maintainer holds no Wildberries, Ozon or Яндекс Маркет key yet. Every stage is built and tested only against the fake marketplaces
of Stage 0, step 4, made from the marketplaces' official description files and documents. The maintainer tests each release with real
keys once they are available; what that test finds becomes the next plan's premises.

## Rules for every AI agent working on the connector

1. Follow `~/.agents/AGENTS.md` and this repository's `AGENTS.md`; read its constitution and register before the first edit.
2. R1–R7 bind every file. Before every push run the check of Stage 0, step 6.
3. Use the repository's testing skills; tests first, failing first; never change what a test checks to make it pass; no test calls a
   real marketplace or a real fulfilment centre.
4. Everything is a component and is reused: one adapter contract, one engine, one component per repeated piece of interface; every
   subagent prompt repeats this rule.
5. Only the main agent runs whole-codebase checks; at most 3 subagents at once.
6. One plan = one branch = one commit = one pull request; never `!` or `BREAKING CHANGE:` without the maintainer's yes.
7. A fact about a marketplace is written only from its official documents, with the address and the date read; a gap is marked "not
   sourced" and goes to the first real account's checks.
8. Every report starts with Done / Not Done.
