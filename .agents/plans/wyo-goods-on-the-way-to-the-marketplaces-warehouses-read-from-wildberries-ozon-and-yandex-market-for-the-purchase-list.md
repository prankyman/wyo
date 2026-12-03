# Goods on their way to the marketplaces' own warehouses: read from Wildberries, Ozon and Яндекс Маркет — only read — and counted on «Закупка», so the purchase list never asks to buy them again

> **Plan 14** of the marketplace connector (product name **wyo**), repository `https://github.com/prankyman/wyo` (`~/projects/wyo`; paths
> without a prefix are from its root). **Part 2 of 2 of Stage 4** of the high-level plan `.agents/plans/Marketplace_connector_plan.md`.
> Written 2026-12-03. It starts after the release of Plan 13
> (`.agents/plans/wyo-purchasing-page-sales-speed-days-of-stock-what-to-buy-and-when-the-purchase-list-file-and-advertising-statistics.md`),
> whose page «Закупка», purchase function and column «В пути» it fills. Its section «Today» is checked again on the day it starts.
>
> Research: **SOW** — `.agents/research/marketplaces-supplies-on-the-way-official-documents-check-2026-12-03.md` (part W Wildberries, O
> Ozon, Y Яндекс Маркет; a gap is cited by its number in the part's list «Not documented»); **STK** —
> `.agents/research/marketplaces-stock-official-documents-check-2026-11-21.md` (what wyo reads for stock).
>
> **Branch** `feat/goods-on-the-way-to-the-marketplaces-warehouses`. One plan = one branch = one squashed commit = one pull request. The
> commit is `feat:` — never `feat!:` and never a `BREAKING CHANGE:` footer: the plan only reads, the new key category and level are
> optional, and nothing a seller had changes. **One database migration**, the next free number at the start. Constitution: principle XIII
> «Stock» widened, **MINOR**.

**Every AI agent implementing this plan follows the `AGENTS.md` principles, global (`~/.agents/AGENTS.md`) and project (`AGENTS.md`),
reads `.specify/memory/constitution.md` and `.agents/backlog.md` first, and uses the repository's testing skills for all test work:
`go-testing` (`.agents/skills/go-testing/SKILL.md`) for Go, `sveltekit-testing` (`.agents/skills/sveltekit-testing/SKILL.md`) for the
interface, `smoke-testing` (`.agents/skills/smoke-testing/SKILL.md`) for the smoke test.** Only the main agent runs `pnpm precommit`,
whole-codebase checks and full test suites; a subagent runs only its own test files and lints only its own changed files; at most
3 subagents at once; every subagent prompt repeats these two rules and the rule "everything is a component and is reused". **An issue
found on the way is fixed in this plan at once** (constitution, «Plan Implementation Workflow», step 2), and the report lists it under
«Found while implementing».

## Terms used below

- The terms of Plans 9 and 13 (a place, a matched product, «Доступно», the stock position, «Закупка», «В пути»).
- **A delivery («поставка»)** — goods the seller sends to a marketplace's own warehouse to be stored and sold from there: Wildberries'
  «поставка» (FBW), Ozon's «заявка на поставку» with its supplies (FBO), Яндекс Маркет's «заявка на поставку» (FBY). Not the
  Wildberries FBS «поставка», which is a pack of orders the seller hands over (SOW W, the paragraph before §1).
- **Units on the way («в пути»)** — the units of a delivery that the marketplace has not yet put into the stock number wyo reads.
- **Planned («запланировано»)** — the units of a delivery that has not left the seller yet; they are still in the seller's own stock,
  so they are shown and never counted again.

## The maintainer's request and answers — nothing is open

- 2026-12-03, question 4 of Stage 4: «Goods on their way to a marketplace's warehouse … Should wyo read them (only read, never create or
  change one)?» — **«yes»**; question 10: **«2 plans»** — this is the second.
- 2026-11-29: «WYO now only reads and analyzes»; Stage 5 (supplies) dropped: wyo never creates, changes or cancels a delivery.
- 2026-11-17, still true: no real account — everything is built and tested against the fakes.

## Today (to be checked again on the day the plan starts)

- **After Plan 13:** «Закупка» counts «В пути» as 0 and says «появится в следующем выпуске wyo»; the purchase function (`internal/purchase`,
  `Count`) takes the position as «Есть сейчас» + «В пути» + «Заказано».
- **Wildberries:** `api/wildberries/07-orders-fbw.yaml` is committed (copy of 2026-11-17) and nothing of it is generated; the token check
  knows the category «Поставки» (bit 10, `internal/marketplace/wildberries/token.go`, `categoryBits`) and does not ask for it; the
  instructions ask for six categories (README, step 4; `messages/ru.json`).
- **Ozon:** wyo reads its own warehouses with `/v1/product/info/stocks-by-warehouse/fbo` only (`internal/marketplace/ozon/stock.go`,
  `OwnStock`); `/v1/analytics/stocks` is not generated (SOW O, «What the wyo server has today»).
- **Яндекс Маркет:** the key's levels table (`internal/marketplace/yandex/yandex.go`, `levels`) has no supplies level; the stock is read
  for the shops of `placementType` FBY only (`internal/marketplace/yandex/stock.go`).

## Stage 0 — Premises (before any code; each failure stops the stage and asks the maintainer)

1. `nproc` and `free -g` decide the test flow.
2. **Wildberries:** `07-orders-fbw.yaml` is downloaded from its address (`api/wildberries/README.md`) and compared with the committed copy
   (sha256 of the live copy of 2026-12-02: `b6f09707…`, `.agents/research/wildberries-sales-and-money-check-2026-12-02.md`, line 32); a
   difference in a method of section B stops the stage and asks; the file of the day is committed with its row in the README.
3. **Ozon:** `/v1/analytics/stocks` in `api/ozon/seller-api.json` still has the fields of SOW O§3.1; if the maintainer saved a newer file,
   it is compared first by the rule of `api/ozon/README.md`.
4. **Яндекс Маркет:** the newest commit of its repository is compared with the committed tree for the two methods of section D and their
   schemas (`api/yandex/README.md`, «how a later version is taken»).

## A. The contract: `supplies.read` (only reading)

- **`supplies.read`** (a new capability, named and supported here) gives an account's units on the way to its marketplace's own
  warehouses: per product (the marketplace's own numbers and the barcode or the seller's article where given) and per destination
  warehouse, the units on the way, and for each delivery its number as the cabinet shows it, its state in the marketplace's words, its
  planned day and the units planned. An adapter whose marketplace gives the units on the way as a stock number says so
  (`Description.OnTheWayInStock`) and gives no deliveries.
- **The one rule of what counts** (`internal/stock`, `OnTheWay`, its table test): a delivery's units count as on the way from the state
  in which the goods have left the seller until the marketplace has accepted them; a delivery not sent yet is «Запланировано» —
  shown, never counted, because its units are still in the seller's own stock; an accepted, cancelled or refused one counts nothing.
- **A delivery that never arrives:** a delivery still on the way 30 days after its planned day stops counting and is listed as «Давно в
  пути — проверьте в кабинете маркетплейса» in the product's panel and behind the bell; wyo cannot know whether it was lost, so it says
  so rather than count it for ever. Nothing documents how long a delivery may take (SOW W gap 3, O gap 5, Y gap 12), so the 30 days are
  wyo's choice, named in the «?». The planned day is Wildberries' `supplyDate` and Яндекс Маркет's `targetLocation.requestedDate`;
  Ozon's counters (section C) carry no delivery and no day, and count as Ozon gives them.
- **No method that creates, changes or cancels a delivery is generated** for any marketplace
  (`TestNoMethodThatCreatesOrChangesADeliveryIsGeneratedInThisRepository`, `internal/archtest`): Wildberries' four draft methods
  (SOW W§5), Ozon's supply, draft, cargo and FBP methods (SOW O§5), and Яндекс Маркет's `generateBarcodesReport` (SOW Y6).
- The contract suite gains the cases: units on the way of each state, planned units, an accepted delivery, a partly accepted one, a
  delivery past its 30 days, an account without the category or level that opens it.

## B. Wildberries — its deliveries (SOW part W)

- **The calls** (host `supplies-api.wildberries.ru`, which joins the adapter's declared hosts): `POST /api/v1/supplies` with
  `statusIDs` 1, 2, 3, 4 and 6, `limit` 1000, `offset` until a shorter page (SOW W§1.1; the body only filters, `x-readonly-method:
  true`); for each delivery whose `updatedDate` changed since the last reading, `GET /api/v1/supplies/{ID}` (the warehouse,
  SOW W§1.2) and `GET /api/v1/supplies/{ID}/goods` by pages of 1000 (the units per barcode, SOW W§1.3); a delivery of status 1 is read by
  its `preorderID` with `isPreorderID=true` (SOW W§1.2). Generated from `07-orders-fbw.yaml`: `postV1Supplies`, `getV1SuppliesId`,
  `getV1SuppliesIdGoods` only.
- **The states** (SOW W§2): 3 «Отгрузка разрешена», 4 «Идёт приёмка» and 6 «Отгружено на воротах» are on the way; 1 «Не
  запланировано» and 2 «Запланировано» are planned; 5 «Принято» counts nothing. A virtual delivery (`boxTypeID` 0, «Перенос остатков»
  and the rest) is not goods travelling and is left out (SOW W§2, gap 5).
- **The units on the way** of a product: `quantity` less `readyForSaleQuantity` of its goods' row (SOW W§1.3), the cautious reading of
  when a unit enters «Доступно» (gap 1); the product is found by `barcode` in the catalogue (the size's `skus`), with `nmID` and
  `techSize` as a check (SOW W§1.3); a barcode no product of the account has is kept and shown by its barcode.
- **The limits** (SOW W§3): 30 requests a minute per seller profile for the three methods, counted as one group (whether they share a
  pool is not documented, gap 7); the limit headers of `01-general.yaml`.
- **The token:** «Поставки» (bit 10, SOW W§3) becomes the seventh optional category: the instructions, the README and the token's
  check ask for it; a token without it is accepted, and the card says «Без категории «Поставки» wyo не видит товар, который едет на
  склады Wildberries, и может предложить купить его ещё раз — добавьте эту категорию, создав токен заново в кабинете Wildberries».
  A test token reads nothing here: no sandbox host serves these methods (SOW W§1).

## C. Ozon — the units on the way are in its stock analytics (SOW part O)

- **The call:** `POST /v1/analytics/stocks` (SOW O§3.1), by 100 SKUs a request (`skus` is required, at most 100), every SKU of the
  catalogue: per SKU and warehouse, **`transit_stock_count`** «Количество единиц товара в поставках в пути» — the units on the way — and
  **`requested_stock_count`** «Количество единиц товара в заявках на поставку» — the planned units. Ozon itself names this method «чтобы
  планировать поставки товаров» (SOW O§3.1). The adapter says `OnTheWayInStock`; its deliveries are not read.
- **Why not the supply orders** (`/v3/supply-order/list` → `/get` → `/v1/supply-order/bundle`, SOW O§1): they give no accepted
  quantity — only the acts of a beta method do (SOW O§1.4) —, and a virtual order and its real supplies may be counted twice (SOW O§7,
  gap 9). Ozon's own counters avoid both. Whether they overlap «Доступно» during an acceptance is not documented (gap 1) and is the
  first check after the release.
- **`inbound_replenishment`** «Количество товаров в перемещении» is goods moving between Ozon's own warehouses (SOW O§3.1, inference from
  the older method's words): not counted, because they are already Ozon's stock.
- **The limits:** no limit of its own is written, so Ozon's general 50 requests a second per Client ID applies (SOW O§4); the reading
  runs with the stock, a page of 100 SKUs at a time, in the one budget.
- **The role:** Ozon's table of roles names no role for this method (SOW O§4, gap 8); the key's own `/v1/roles` decides, as for every
  Ozon method (Plan 5): a key without it is accepted, and the card says «Ключ не открывает /v1/analytics/stocks — wyo не видит товар в
  пути на склады Ozon».

## D. Яндекс Маркет — its supply requests (SOW part Y)

- **The calls** (FBY shops, as the stock is read; a LaaS shop is not read, as today): `getSupplyRequests`
  (`POST /v2/campaigns/{campaignId}/supply-requests`, `limit` 100, `pageToken`) with `requestTypes` `SUPPLY` (only `SUPPLY` is a delivery
  into a warehouse, SOW Y3.2) and the statuses below; for each request whose `updatedAt` changed, `getSupplyRequestItems` by pages
  (SOW Y2.2; the page size is read from the answer, gap 9). The body only filters (SOW Y2.1). Generated: these two methods only.
- **The states** (SOW Y3.1, the inference written there): on the way — `REGISTERED_IN_ELECTRONIC_QUEUE`, `ARRIVED_TO_SERVICE`,
  `ARRIVED_TO_XDOC_SERVICE`, `SHIPPED_TO_SERVICE`, `WAREHOUSE_HANDLING`, `WAREHOUSE_SIGNED_ACT`; planned — `CREATED`, `VALIDATED`,
  `PUBLISHED`, `ACCEPTED_BY_WAREHOUSE_SYSTEM`, `NEED_PREPARATION`; counting nothing — `FINISHED`, `CANCELLED`, `INVALID`. A request in
  `CANCELLATION_REQUESTED` or `CANCELLATION_REJECTED` keeps counting as the state it had before (it lives until `CANCELLED`, SOW Y3.1),
  so the stored delivery keeps its last counting state. A state not in the list is shown in its words and counts nothing, with a
  journal note.
- **The units on the way** of a product: `planCount` less `factCount` of its item (SOW Y2.2, Y3.4), the product found by `offerId` (the
  seller's SKU; no barcode is given). **A multi-supply:** a parent request (`VIRTUAL_DISTRIBUTION_CENTER`) with children counts nothing
  and its children count; a parent without children yet counts itself — the cautious reading of gap 4, so no unit counts twice.
- **The destination:** `targetLocation` (`FULFILLMENT`; a `PICKUP_POINT` is not a storage warehouse and is left out, SOW Y7); its
  `serviceId` is matched to the warehouses' numbers, and one not matched is shown by its name (gap 5).
- **The limits:** 1 000 requests an hour for each method (SOW Y5), counted per cabinet — the cautious reading, since the files do not
  say whether per shop (gap 7).
- **The level:** `supplies-management:read-only` (or `all-methods`, `all-methods:read-only`) opens them (SOW Y5); it joins the levels
  table as optional, and the card says «Без доступа «Получение информации по заявкам на поставку» wyo не видит товар, который едет на
  склады Яндекс Маркета» — the cabinet's own name of the level is not documented (gap 8), so the text quotes the level's description and
  «After the release» checks its name on the cabinet.

## E. How often, and the budget

| What | How often | Source of the period |
| --- | --- | --- |
| Deliveries and units on the way | every 30 minutes, after the stock reading of the account | the high-level plan («stock … every 30 minutes») |
| A delivery's details and units | only when its update time changed | SOW W§1.1, Y2.1 |

The engine gains one job, **`supplies`**; `internal/testkit/synckit/synckit_test.go` gains it. «Обновить» of «Остатки» also reads the
units on the way, at most once in 5 minutes by the stock's rule.

## F. The owner's view and the instructions

- **«Закупка»:** «В пути» is filled; its «?»: «Товар, который уже едет на склады маркетплейсов, но ещё не принят и поэтому не виден в
  остатках. wyo считает его вашим, чтобы не предлагать купить его снова. Например, на складе 20 единиц, ещё 50 в пути: wyo считает 70».
  A row's panel lists the deliveries: the marketplace, the delivery's number as its cabinet shows it, the state in the marketplace's
  words, the warehouse, the planned day, the units on the way and the units planned; «Давно в пути» marked. A marketplace whose key
  lacks the category or level shows «не видно — …» in place of a number, with the reason, never 0.
- **«Остатки» → «По товарам»:** a row's places show «едет на этот склад: 50» where the marketplace gives it.
- **The bell:** a notice «2 поставки давно в пути» (`info`) from the source of Plan 13.
- **«Маркетплейсы»:** the Wildberries card's note of «Поставки»; the Ozon card's note of the method; the Яндекс Маркет card's note of the
  level.
- **`README.md`:** «Подключение Wildberries» adds «Поставки» to the categories, «Подключение Яндекс Маркета» adds the level, and
  «Закупка» gains «В пути» with the example; `docs/wildberries.md`, `docs/ozon.md`, `docs/yandex.md` gain each method with its period
  and limit; `docs/purchase.md` gains «В пути».
- **The constitution (MINOR):** principle XIII gains: deliveries to the marketplaces' warehouses are read and shown, never created,
  changed or cancelled — no such method generated —; a delivery's units count as on the way only between leaving the seller and
  being accepted, by one rule; a delivery past its 30 days stops counting and is shown; the tests named.

## G. Rules R3, R4 and R5, proven here

- **R3:** the made-up day reaches only the fakes; `TestNoDeliveryIsCreatedOrChangedOnAnyMarketplace` — the fakes' call logs hold no
  writing method; the architecture test of section A.
- **R4:** the canary test covers the three new readings.
- **R5:** `TestAnHourAtFullLoadNeverExceedsWildberriesBudget` gains the supplies group at 30 a minute; Ozon's hour test gains
  `/v1/analytics/stocks`; Яндекс Маркет's hour test gains the two methods at 1 000 an hour per cabinet.

## H. Data, code, tests

**Data — one migration, `<next>_supplies_on_the_way`:** `deliveries` (`account_id`, the marketplace's number, the cabinet's number, the
state in its words, `counts` on the way / planned / nothing, the warehouse's number and name, the planned day, the update time, the
first time seen on the way, `read_at`) and `delivery_units` (the delivery, the product's numbers and barcode or article as given, the
units planned, the units on the way); Ozon's counters go to `marketplace_stock` as two new columns `on_the_way` and `planned` of its own
warehouses' rows, NULL where not given, so its stock and its units on the way are one row of one reading. The upgrade test runs from the
snapshot of Plan 13's release, and the snapshot writer writes rows of the new tables.

**The wyo server's own API** (`api/wyo.yaml`): `GET /api/v1/purchase` and `/purchase/products/{id}` gain «В пути» and the deliveries;
`GET /api/v1/stock/products` gains the units on the way per place.

**Code:** `internal/marketplace` (`supplies.read`, `OnTheWayInStock`), the three adapters and their generated packages
(`wbapi/supplies` new from `07-orders-fbw.yaml`), `internal/stock` (`OnTheWay`, the one rule), `internal/sync` (the job), `internal/purchase`
(«В пути» in `Count`), the fakes (Wildberries' deliveries with their states and goods; Ozon's `/v1/analytics/stocks`; Яндекс Маркет's
requests and items, a multi-supply among them; control calls that move a delivery from state to state).

**Components created:** `DeliveryList` (the deliveries of a product: marketplace, number, state, warehouse, day, units — names no
marketplace). **Components reused:** Plan 13's `PurchaseTable`, `PurchaseDetails`; Plan 9's `StockProductTable`; `AccountCard` notes,
`NoteBox`, `StatusBadgeWithHelp`, `FactList`, `RowDetailsPanel`; in Go the one caller, budget, journal, gate, contract suite and the
token's and levels' checks.

**Tests** (written first, failing first):

- **Go, each adapter against its fake:** Wildberries — the list by states and pages, the details and goods only for a changed
  delivery, status 1 by its `preorderID`, `quantity − readyForSaleQuantity`, a virtual delivery left out, a token without «Поставки»;
  Ozon — 100 SKUs a request, the two counters per warehouse, `inbound_replenishment` not counted, a key without the method; Яндекс
  Маркет — `SUPPLY` only, the states, `planCount − factCount`, a parent and its children counted once, a `PICKUP_POINT` left out, a key
  without the level; the contract suite's cases.
- **Go, the rule:** `TestADeliverysUnitsCountOnlyBetweenLeavingTheSellerAndBeingAccepted`,
  `TestADeliveryThirtyDaysPastItsDayStopsCountingAndIsShown` (`internal/stock`); «В пути» in the purchase function
  (`internal/purchase`).
- **The tests of section G; the upgrade test.** Every new Go file keeps the coverage floor; the error paths (a refused page, a goods
  answer that is not JSON — SOW W§1.3 —, an unknown state) are planned as test cases from the start.
- **Interface unit tests:** `DeliveryList` in every state; the notes; `readme-policy`.
- **Browser tests:** «Закупка» with deliveries of the three marketplaces — «В пути» counted, «Запланировано» shown and not counted,
  «Давно в пути»; a key without the category or level; «Остатки» with «едет на этот склад»; swept at 390 × 844 and the wider widths.

## Stages, smoke test, gate

1. Stage 0, the premises. 2. The migration. 3. The contract's part, the rule and the contract suite. 4. The generated readings and the
   fakes. 5. Wildberries. 6. Ozon. 7. Яндекс Маркет. 8. The job and the budget. 9. The wyo server's own API. 10. «Закупка», «Остатки»,
   the cards, the bell. 11. The tests of section G. 12. The README, `docs/`, the help texts, the constitution. 13. `go test
   ./internal/archtest` locally, the smoke test, then the gate.

- A progress checklist naming each stage's work is printed after every stage.
- **Smoke test** (the `smoke-testing` skill; locally, the built wyo server with the fakes): deliveries of the three marketplaces moved
  through their states by the fakes' control calls; «Закупка» and «Остатки» at 390 × 844 first, then at a computer's width; keys without
  the category or level; the console, the raw-key check and the outside-request check after every screen; the fakes' call logs hold no
  writing method.
- **Gate:** focused runs first; `pnpm remote:gate` on the Mac mini once for the committed HEAD; a failure fixed with focused runs and the
  gate again; the smoke test; **before the push** `gitleaks detect --redact --config .gitleaks.toml --log-opts origin/main..HEAD`; the
  check of rule R1; squash; push; the pull request; the merge when the run's own conclusion is `success`; the release watched; `main`
  pulled; the report with «Found while implementing»; the register updated (item 2: Stage 4 complete).

## After the release — the checks with the first real accounts (register item 56)

Only reading calls, on a real delivery of each marketplace followed through its states: at which state its units enter «Доступно» (SOW
W gap 1, O gaps 1–2, Y gap 2 — the double count during an acceptance); Wildberries — statuses 3 and 6, a cancelled delivery, how far back
the list reaches, a read-only token, the limit pool (W gaps 3, 6–8); Ozon — what `transit_stock_count` and `requested_stock_count`
count, the role that opens the method (O gaps 1, 8); Яндекс Маркет — the real state at each stage, a multi-supply's counters, whether
`serviceId` is the warehouse's number, the level's name in the cabinet, the limit per shop or per cabinet (Y gaps 1, 4, 5, 7, 8).

## Not in this plan (each goes to the register at the merge, with its reason)

- **Creating, changing or cancelling a delivery** — dropped with Stage 5 on 2026-11-29; never generated (section A).
- **Ozon's supply orders, their acts and Wildberries' differences found at acceptance** (`/api/supplies/v1/discrepancies`): not needed to
  count the units on the way (sections B and C).
- **A new register item 56, «The checks of Plan 14 on the first real accounts»,** holds «After the release».

## Rules for every AI agent implementing this plan

1. Follow `~/.agents/AGENTS.md` and `AGENTS.md`; read the constitution and the register before the first edit.
2. Use `go-testing`, `sveltekit-testing` and `smoke-testing`; tests first, failing first; never change what a test checks to make it pass;
   the tests that list the engine's jobs, the adapters' hosts and the generated methods exactly gain the new names in the same change.
3. `pnpm` and the scripts of `package.json` only; no command over 2 minutes except a run in GitHub Actions; heavy checks only by the main
   agent; at most 3 subagents, each told these rules.
4. ONE new migration; no applied migration edited; no key and no buyer datum in a log, a journal row, an answer or an error.
5. Everything is a component and is reused: one rule of what counts as on the way, one purchase function, the one caller, budget,
   journal, gate and contract suite; Plan 13's components. Every subagent prompt repeats this rule.
6. Nothing marketplace-specific outside `internal/marketplace/<code>`, its fake and the message keys `marketplace.<code>.*`; no fulfilment
   product named anywhere (rule R1) — the check before every push.
7. **Nothing is written to a marketplace, ever**: no delivery created, changed or cancelled.
8. No test, no development run and no pipeline run calls a real marketplace. A fact about a marketplace is written only from its official
   documents (SOW, STK); a gap is marked "not sourced", gets the cautious choice, and goes to «After the release». The description files
   are never edited.
9. An issue found on the way is fixed in this plan at once, or goes to the register with its reason; the report lists every finding.
10. Every visible text is a key of `messages/ru.json`, written by the help-text rules; a marketplace's words are shown as it gives them;
    no sentence in Go. Name the program every time. Code is written mobile-first (390 × 844 first).
11. One branch, one commit, no `!` and no `BREAKING CHANGE:` without the maintainer's yes; a progress checklist after each stage; the final
    report starts with Done / Not Done.

## Estimate (inference, not a sourced fact)

One contract part, one rule, five generated reading methods and one more field set of an existing Ozon reading, two tables, one
component. Wildberries' three-step reading and Яндекс Маркет's multi-supplies are the largest work.
