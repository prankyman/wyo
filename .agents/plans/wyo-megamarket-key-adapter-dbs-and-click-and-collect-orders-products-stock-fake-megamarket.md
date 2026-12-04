# Мегамаркет in the marketplace connector, part 1 of 2: the Мегамаркет token, the adapter that only reads — the orders the seller delivers itself (DBS) and the orders buyers collect from its shops (C&C, P&C), the products, the stock in the seller's warehouses and shops — and the fake Мегамаркет

> **Plan 15** of the marketplace connector (product name **wyo**), repository `https://github.com/prankyman/wyo` (`~/projects/wyo`; paths
> without a prefix are from its root). **Part 1 of 2 of Stage 6** of the high-level plan `.agents/plans/Marketplace_connector_plan.md`
> («Мегамаркет»). Written 2026-12-04 from `origin/main` at `31315c5` (release 0.0.20, after Plan 14); **corrected the same day**: the
> first version read FBS and FBO orders, and Мегамаркет runs neither any more (MMC S1). Its section «Today» is checked again on the day
> it starts.
>
> Research: **MMC** — `.agents/research/megamarket-official-documents-check-2026-12-04.md` (Мегамаркет's API site, its description
> files and its knowledge base, read 2026-12-04; a gap is cited by its number in MMC section J).
>
> **The plan after it.** Plan 16, `.agents/plans/wyo-megamarket-sales-the-financial-report-loaded-by-the-owner-advertising-and-profit.md`,
> adds Мегамаркет's sales, its financial report loaded by the owner, its advertising and its profit. **This plan writes nothing to
> Мегамаркет.**
>
> **Branch** `feat/megamarket-accounts-orders-stock`. One plan = one branch = one squashed commit = one pull request. The commit is
> `feat:` — never `feat!:` and never a `BREAKING CHANGE:` footer: the release adds a marketplace and two order schemes, and every other
> account works as before. **One database migration**, the next free number at the start (`0015` on 2026-12-04). Constitution:
> principles VI, X, XI and XIII widened, **MINOR**.

**Every AI agent implementing this plan follows the `AGENTS.md` principles, global (`~/.agents/AGENTS.md`) and project (`AGENTS.md`),
reads `.specify/memory/constitution.md` and `.agents/backlog.md` first, and uses the repository's testing skills for all test work:
`go-testing` (`.agents/skills/go-testing/SKILL.md`) for Go, `sveltekit-testing` (`.agents/skills/sveltekit-testing/SKILL.md`) for the
interface, `smoke-testing` (`.agents/skills/smoke-testing/SKILL.md`) for the smoke test.** Only the main agent runs `pnpm precommit`,
whole-codebase checks and full test suites; a subagent runs only its own test files and lints only its own changed files; at most
3 subagents at once; every subagent prompt repeats these two rules and the rule "everything is a component and is reused". **An issue
found on the way is fixed in this plan at once** (constitution, «Plan Implementation Workflow», step 2), and the report lists it under
«Found while implementing».

## Terms used below

- **Мегамаркет** — the marketplace `megamarket.ru`; its API answers at `https://api.megamarket.tech` (MMC A4).
- **A token** («токен») — the one key of a Мегамаркет cabinet, made in «Иконка профиля → Интеграции по API» (MMC A1).
- **DBS** («Доставка от продавца») — the seller keeps the goods, packs the order and delivers it to the buyer itself, or hands it to
  CDEK for a pick-up point («CDEK до пункта выдачи», MMC S2). **C&C and P&C** («Выдача из магазина») — the buyer collects the order from
  the seller's shop (MMC S1). These are the only schemes Мегамаркет runs; it no longer runs **FBS** or **FBO** (MMC S1).
- **A shipment** («отправление») — what Мегамаркет's API calls an order: one number (`shipmentId`) with its lots. wyo shows it as an
  order on «Заказы», by that number.
- **A lot** («лот») — one unit of one product in a shipment: Мегамаркет always gives `quantity` 1 and gives three units of a product
  as three lots (MMC B4). The lot «Доставка» (`isDelivery: true`) is the price of the delivery, not a product (MMC S2).
- **A seller's warehouse** («склад оформления», MMC S2) — where a DBS order is packed; **a shop** («торговая точка») — where a C&C order
  is collected. Мегамаркет numbers each as a location (`locationId`).
- The terms of Plans 7, 9, 13 and 14 (an account, the one caller, the budget, the journal, a place, a matched product, «Доступно»).

## The maintainer's request and answers (2026-12-04) — nothing is open

- «write the Мегамаркет plan»; asked how many plans: **«2 plans»** — this plan reads; Plan 16 counts money.
- Asked which of Мегамаркет's schemes to read, he took the agent's recommendation, FBS and FBO: **«Your recommendation for now. Make
  sure the next feature in backlog is to add DBS && CC to all marketplaces.»** The recommendation was wrong: Мегамаркет runs only DBS and
  C&C/P&C (MMC S1, confirmed by the knowledge-base page the maintainer saved). Asked whether to rewrite the plans for DBS and C&C/P&C and
  drop FBS, FBO stock and FBO deliveries, he answered **«Yes»**. So this plan reads Мегамаркет's DBS and C&C/P&C orders and adds the two
  schemes to the connector; register item 19 keeps the same work for Wildberries, Ozon and Яндекс Маркет, which then reuse the two
  schemes made here.
- He saved the documents the agent could not download (MMC «Sources»).
- 2026-11-29, still true: «WYO now only reads and analyzes» — nothing is written to a marketplace.
- 2026-11-17, still true: no real account — everything is built and tested against the fakes.

## Today (to be checked again on the day the plan starts)

- **Three adapters** (`internal/marketplace/wildberries`, `ozon`, `yandex`); the contract parts of `internal/marketplace/contract.go`;
  the engine's periods (`internal/sync/engine.go`): orders every 30 minutes, the catalogue every hour, stock every 30 minutes,
  warehouses and the key check once a day.
- **The order schemes** (`internal/marketplace/model.go`, `Scheme`; `api/wyo.yaml`, `OrderScheme`): `fbs`, `fbo`, `express`, `fby`. No
  scheme says the seller delivers the order itself or the buyer collects it from the seller's shop.
- **A key in a body:** `marketplace.Route.KeyBody` exists only for the request for a token of a second key (Plan 12,
  `SecondKeyBody`); every account's own key is put into a header.
- **The marks:** `plum`, `azure`, `yellow` (`src/app.css`, `--color-mark-*`).
- **Migrations** up to `0014_supplies_on_the_way.sql`; constitution 1.16.0.
- **Nothing of Мегамаркет exists** on `main`; its documents are in `docs/marketplaces/` (MMC «Sources»).
- **Work begun on the branch before this correction** (in the worktree `~/projects/wyo-plan15`, not committed): the preparation of the
  description files reads YAML (`internal/specfix`, with the maintainer's yes); `mmapi/orders`, `mmapi/assortment` and `mmapi/fbo`
  generated; migration `0015` with `marketplace_warehouses.from_order`; `Route.KeyField` putting the token into `data.token`. All of it
  stays except `mmapi/fbo` and its configuration, which are deleted: FBO is not read.

## Stage 0 — Premises (before any code; each failure stops the stage and asks the maintainer)

1. `nproc` and `free -g` decide the test flow (`AGENTS.md`, «The test flow of every plan»).
2. **Мегамаркет's files are committed as Мегамаркет's.** `api/megamarket/` receives, unchanged, three of the files of MMC «Sources»:
   `docs_dbs_openapi.yml` (its two order methods), `docs_cnc_openapi.yml` (its shop list) and `docs_assortment_openapi.yaml`;
   `api/megamarket/README.md` gives each one's address (`https://openapi.megamarket.ru/files/specs/<file>`), the day, its SHA-256, and
   how a later version is taken: the file of the day, saved from a browser when the site refuses a program (it did on 2026-12-04), is
   compared with the committed one, and every difference in a method the adapter calls is read before it is accepted. **On the day the
   plan starts** the three are saved again and compared with the copies of 2026-12-04; a difference in a method of section B stops the
   stage and asks.
3. **The generator reads them.** oapi-codegen v2.8.2 generates one package per file, because the files share type names (as for
   Wildberries): `internal/marketplace/megamarket/mmapi/orders` from the DBS file with `include-operation-ids` `post-order-search`,
   `post-order-get`; `mmapi/stores` from the C&C file with `post-api-merchant-integration-cc-v1-store-find`; `mmapi/assortment` with the
   operation ids of `card/get`, `card/getAttributes` and `stock/get` (MMC C1, C3, D1). If the generator refuses a file, the stage stops
   and asks — Мегамаркет's file is never edited.
4. **One shape reads both schemes' orders.** The C&C file describes the same `order/search` and `order/get` as the DBS file (MMC B9).
   Their answers are compared field by field; a field the adapter needs (section B) that the DBS file's answer lacks — `reserveExpirationDate`
   and `shippingPointInfo` are in both — stops the stage and asks.
5. **Every place that branches on an order's scheme** (`git grep` of `Scheme`, `SchemeFBS`, `.Base()` in Go and of `OrderScheme` in the
   wyo interface) is listed in the report and checked for the two new schemes of section A.3.
6. **The database of the release before is written first:** `go test ./internal/store -run TestWriteTheSnapshotOfTheVersionBeingReleased
   -snapshot=14` before migration `0015` is added (`docs/development.md`, «The database, the commands, the installer»).
7. **How a seller makes the token is taken from Мегамаркет's own text** (MMC A1); no cabinet page is committed beyond the knowledge
   base's pages: the repository is public.

## A. The shared parts made neutral

Each change keeps the other three adapters working exactly as before; their tests stay as they are and must pass unchanged.

1. **The account's key in a body.** `Route` gains `KeyField` — the name of a JSON field of the request's body that carries the account's
   own key (Мегамаркет's order methods: `data.token`, MMC A2). The adapter makes the body without the key; the one caller sets the key
   into that field just before the request leaves, as it sets a header today, and never anywhere else. The journal already keeps no body
   (principle XI), and a test proves the key is in no log line, journal row or answer.
   `TestEveryRequestNamesTheProgramAndCarriesTheKeyOnlyInItsHeader` becomes «…carries the key only where its route says — its header or
   the body field its route names», one row per adapter.
2. **A warehouse learned from an order.** `Description.WarehousesFromOrders` says the marketplace gives no list of the seller's
   warehouses, and an order names its warehouse (number and name): the order's intake adds a warehouse it does not know to the account's
   warehouses as a seller's one, with the moment of the first order that named it, and the daily reading of warehouses never drops it.
   Its stock is then read with the others. The account's card says why the list grows only with orders (section E).
3. **Two new order schemes,** the connector's own, for every marketplace (register item 19 reuses them for the other three):
   - `dbs` — «Доставка продавцом (DBS)»: the seller packs the order and delivers it itself or through a delivery service it chose;
   - `pickup` — «Выдача из магазина (C&C)»: the seller packs the order and the buyer collects it from the seller's shop.

   Both have `Base()` = `fbs` (the seller packs; every reading goes by it, as for `express`). `api/wyo.yaml`'s `OrderScheme` gains
   them; «Заказы» shows each by its name, in its filter of schemes and in the order's card; `messages/ru.json` gains their names and
   their «?» («Этот заказ вы доставляете покупателю сами …», «Этот заказ покупатель забирает в вашем магазине …»).
4. **The architecture lists** gain the row of `megamarket`: its three generated packages' owner, the folders allowed to name it (its
   adapter, its fake, `cmd/wyofakes`, `internal/server/adapters.go`), and the methods never generated — every writing method of MMC I
   (among them `order/confirm`, `order/packing`, `order/close`, `order/reject`, `order/return`, `store/import`, `store/edit`,
   `store/state/edit`), read from `api/codegen/megamarket-*.cfg.yaml` by `TestNoWritingMethodOfStockOrProductsIsGeneratedInThisRepository`
   and a new `TestNoWritingMethodOfAnOrderOrAShopIsGeneratedForMegamarket` (`internal/archtest`).
5. **The colour mark of Мегамаркет,** `rose`: one theme token (`--color-mark-rose`, with its dark variant) and one entry of
   `MarketplaceMark`, under the contrast rules of `src/app.css`.

## B. The Мегамаркет adapter that only reads

`internal/marketplace/megamarket`, the only package that knows Мегамаркет; `mmapi/` is generated (Stage 0, premise 3).

- **What it says about itself:** code `megamarket`, mark `rose`, one key field `token` (secret), the capabilities `key.check`,
  `warehouses.read`, `orders.new`, `orders.states`, `products.read`, `stock.read`; `GivesDeadline`; `WarehousesFromOrders`; its host
  `api.megamarket.tech`. **The limits of the reading methods are not written** (MMC J21, J22), so the cautious choice: one limit group
  for every method of an account, **one request a second**, at most **one request in flight** (the words «Запросы должны отправляться
  последовательно» of the writing methods, MMC H1, taken for every method) — well under the one written limit of a reading method,
  `store/find`'s ten a second (MMC B9). `429` is the limit status, with no wait header, so the wait doubles as for any group without one; a
  server error is repeated after 1 and 3 seconds, as Мегамаркет itself recommends (MMC B8). No seller profile is documented (MMC J3):
  each account draws from its own budget (principle XI).
- **Мегамаркет's refusals,** turned into the account's state and a sentence by ONE function of the adapter, with a table-driven test.
  The bodies are `{ errors: [{ code, message }] }` and `{ success: 0, error: { code, message, description } }` (MMC A3); a `200` with
  `success: 0` is a refusal in Мегамаркет's words:

    | Мегамаркет's answer | The account |
    | --- | --- |
    | `401` (`unauthorized`) | «Ключ не принят»; its readings stop |
    | `403` (`forbidden`) of `store/find` | the account works; the shops are not listed, and the card says «Мегамаркет не даёт этому токену список ваших магазинов» |
    | `403` of any other method | the part that needs it stops, and the card names it in Мегамаркет's words |
    | `429` | a limit met: the reading comes back by the budget's rules |
    | `5xx`, `408` | a reading is repeated after 1 and 3 seconds (principle XI) |

- **`key.check`.** Without calling anybody: the token is one line without spaces. Then: `card/get` with `limit` 1 (the token in
  `X-Merchant-Token`) and `order/search` with `count` 1 (the token in `data.token`); a `401` of either refuses the key («Мегамаркет не
  принял токен — проверьте, что он скопирован целиком»); then `store/find` with `limit` 1, whose `403` only notes that the shops are not
  listed. No method names the cabinet or the shop a token belongs to (MMC J3, J4), so a token already saved in another account is refused
  by comparing the stored keys, as today, and nothing else.
- **`warehouses.read`**, once a day: the seller's **shops** from `store/find` (pages of `limit` 100 by `offset`, active and inactive
  alike), each by its `id` (the seller's own), its name and address as the answer gives them, an inactive one marked «магазин выключен в
  кабинете Мегамаркета». The seller's **DBS warehouses** come from orders (section A.2): Мегамаркет gives no list of them (MMC J13). A
  C&C order's location is joined to its shop by `shippingPointInfo.externalId` = the shop's `id` (inference, MMC J24); an order whose
  location matches no listed shop adds it as a warehouse learned from an order, like a DBS one, so nothing is lost if the inference is
  wrong.
- **`orders.new`** — `order/search` with `processSchemes` `DBS` and `CC`, `dateFrom` 10 minutes before the last good reading (with its
  offset; Мегамаркет reads a date without one as UTC, MMC B2), `dateTo` now, pages of `count` 100 by `offset` until a shorter page; the
  first reading of an account asks for the last 30 days, Мегамаркет's own default (MMC B2). The new numbers are read by `order/get`, **50
  a request** — the largest number is not written (MMC J6), so the cautious choice, with a test that a refusal of 50 is journaled in
  Мегамаркет's words. **The scheme of a shipment** is its own `serviceScheme`: `DELIVERY_BY_MERCHANT` → `dbs` (whatever its
  `deliveryOperator`, CDEK among them, MMC S2), `COLLECT_BY_CUSTOMER` → `pickup`; any other (`DELIVERY_BY_GOODS`, the schemes Мегамаркет
  no longer runs) is dropped at the edge with one journal note of the word — whether the filter lets one through is MMC J5's check.
- **`orders.states`** — `order/get` for the account's open orders, 50 a request, every 30 minutes: Мегамаркет has no filter by the time
  of a change (MMC B2), so an open order is read again until it is final.
- **A shipment becomes a wyo order:** `shipmentId` is the order's number; `creationDate` its creation time; **its deadline** — the
  limit of the step it is at, with its offset: `confirmedTimeLimit` while «Новый», `packingTimeLimit` while «На сборке», then for `dbs`
  the end of the delivery interval (`deliveryDateTo`, else `deliveryDate` — «когда нужно вручить его покупателю», MMC S2) and for
  `pickup` the end of the reserve in the shop (`reserveExpirationDate`, MMC B9); a field not given leaves no deadline; the warehouse or
  shop: `shippingPointInfo` (section A.2 and `warehouses.read`); **the lines:** the lots grouped by `offerId`, each line's units the
  number of its lots, its name `goodsData.name`, its article `offerId`, Мегамаркет's number `goodsId`, whether a marking code is
  required `goodsData.isDigitalMarkRequired`; the lot «Доставка» is no line. A lot whose own `status` is `MERCHANT_CANCELED` or
  `CUSTOMER_CANCELED` is a cancelled unit of its line, as the other adapters give cancelled lines (a lot's statuses are not listed, MMC
  J8: any other word keeps the unit). Prices are Plan 16's.
- **No buyer data is stored.** `order/get` carries `customerFullName`, `customerAddress`, `customer` and `access` (MMC B3), and a DBS
  order the delivery address. The adapter drops them at its edge, and a test proves none of them reaches the database, the journal or
  a log.
- **Мегамаркет's statuses on the connector's own states** (Мегамаркет's words shown beside, from its description files, MMC B5, B9):

    | State | On the screen | Мегамаркет's status |
    | --- | --- | --- |
    | `new` | «Новый» | `NEW` «ожидание подтверждения» |
    | `assembling` | «На сборке» | `CONFIRMED` «подтверждено продавцом», `PACKED` «скомплектовано продавцом» (for `pickup`: waiting for the buyer in the shop), `PACKING_EXPIRED` «просрочена комплектация» |
    | `in_delivery` | «В доставке» | `SHIPPED` «отгружено продавцом» (`dbs` only) |
    | `received` | «Получен покупателем» | `DELIVERED` «исполнение заказа» |
    | `cancelled` | «Отменён» with whom | `MERCHANT_CANCELED` → the seller; `CUSTOMER_CANCELED` → the buyer |
    | `unknown` | the received words | any status the table does not hold |

- **Test orders** are not documented (MMC J10): none is marked.
- **`products.read`** — `card/get`, pages of `limit` 100 by `searchAfter` (MMC C1), every card whatever its status; then
  `card/getAttributes` with `targetFields` `masterAttributes`, **100 articles a request** (the number is not written, MMC J12 — the
  cautious choice): `name`, `barcodes`, `brand`. A product is `Number` = `offerId` (the stock is read by it), `Card` = `goodsId`,
  `Article` = `offerId`, its name and barcodes; a card `BLOCKED` is shown with Мегамаркет's words «карточка заблокирована». The whole
  catalogue every hour: no reading of changes exists (MMC J11).
- **`stock.read`** — `SellerStock` only: `stock/get` of each location an order named (DBS warehouses and C&C shops alike), pages by
  `lastId` (MMC D1): «Доступно» is `remainQuantity` «Доступный остаток»; `sourceQuantity` «Остаток, который передал продавец» is shown
  under its own words, never as «Всего», because Мегамаркет does not say how the two differ. Whether a shop's stock is read so is MMC
  J25: a refusal for a shop's location is journaled once and the shop's stock shows «Мегамаркет не отдаёт остатки этого магазина» in
  its words. A listed shop no order has named yet shows «Остатки появятся после первого заказа из этого магазина: Мегамаркет сообщает
  номер магазина для остатков только в заказе». A product a location's answer leaves out has no row there, never 0 (principle XIII).

## C. The fake Мегамаркет

`internal/fakes/megamarket`, on `127.0.0.1:8791` with the other fake marketplaces, in the shapes of the committed files; the state per
token, like the other fakes.

- **It answers** the six methods of section B (`order/search`, `order/get`, `store/find`, `card/get`, `card/getAttributes`,
  `stock/get`), the token in `X-Merchant-Token` for the Assortment and C&C methods and in `data.token` for the two order methods — and
  refuses a token in the wrong place with `401`, so the caller's placement is proven against it.
- **It keeps the cautious limit** of section B (one request a second per token, one in flight) on the injected clock and answers `429`
  with Мегамаркет's `tooManyRequests` body: the fake's choice where the documents say nothing (MMC J21), written in its code.
- **It puts a made-up buyer** (`megamarket.BuyerValues()`: a name, an address, a telephone, an e-mail, a comment, an intercom) into
  every shipment, so that the dropping is proven.
- **The control calls** (`POST /__control/…`): `setup` (the token, the cards with their statuses, barcodes and names, the seller's DBS
  warehouses and its shops, active or not, whether the shop list is open); `shipments` (a new shipment of any `serviceScheme` — DBS with
  or without CDEK, C&C, and `DELIVERY_BY_GOODS` to prove its dropping — with lots and a delivery lot); `shipments/status` (a shipment's
  or a lot's new status); `stock` (a location's numbers); and the shared `health`, `reset`, `calls`, `faults` of `internal/fakes/fakekit`.
  `docs/development.md`, «The fakes», gains it.

## D. How often, and the budget

| What | How often | Source of the period |
| --- | --- | --- |
| New shipments and the states of open ones | every 30 minutes, and by «Обновить» | the engine's orders job (`ordersPeriod`) |
| The catalogue | every hour | the high-level plan |
| Stock of every warehouse and shop | every 30 minutes | the high-level plan |
| The shops; the key check | once a day | the engine |

At one request a second an account of 500 open shipments, 2 000 products and 5 locations needs about 10 + 40 + 100 requests in a
half-hour — far under the 1 800 a half-hour allows. `TestAnHourAtFullLoadOf500MegamarketShipmentsNeverExceedsItsCautiousLimit`
(`internal/sync`) drives a made-up hour against the fake.

## E. The owner's view and the instructions

- **«Маркетплейсы» → «Добавить аккаунт»:** Мегамаркет appears by itself from `GET /api/v1/marketplaces`; its form has one field «Токен»
  with its «?»: «Токен — это ключ, по которому Мегамаркет узнаёт ваш кабинет. Его создают в кабинете Мегамаркета: значок профиля →
  «Интеграции по API». wyo только читает: заказы, товары, остатки и магазины; он ничего не меняет в кабинете и не подтверждает заказы».
- **The account's card:** the schemes read («Доставка продавцом (DBS) и выдача из магазина (C&C)»); the shops by name, an inactive one
  marked; the DBS warehouses with the note «Мегамаркет не даёт списка ваших складов, поэтому склад появляется в wyo после первого заказа
  с него. Например, если со склада «Север» ещё не было заказов, его остатков в wyo пока нет»; the shop list not open, where so; the
  refusals of section B.
- **«Заказы», «Остатки», «Закупка»:** Мегамаркет's orders and stock in the existing lists, through the existing components; the two
  schemes of section A.3 by name; its statuses in the table above. Мегамаркет has no deliveries to its own warehouses, so «Закупка»
  shows none for it.
- **`README.md`** gains the section «Подключение Мегамаркета» after «Подключение Яндекс Маркета», for a person who is not an engineer,
  step by step: what the token is, where it is made (MMC A1), how it is added, what the card shows, what wyo reads (DBS and C&C orders,
  products, stock, shops), why the DBS warehouses appear with orders and a shop's stock with its first order, what wyo sends Мегамаркет
  (only reading calls, the token in the header or the body as Мегамаркет asks, the program's name in `User-Agent`). «Заказы» explains the
  two new schemes. Every later section's number moves by one, and every text that quotes a moved section is corrected (constitution,
  help texts, rule 9). `docs/megamarket.md` is new: each method with its period, its cautious limit and its gap of MMC J;
  `docs/development.md` gains the fake.
- **The constitution (MINOR):** principle VI gains Мегамаркет's files (`api/megamarket/`, saved from a browser when the site refuses a
  program); principle X gains the key carried in a body field its route names, the warehouses learned from orders, and the schemes
  `dbs` and `pickup`; principle XI gains a marketplace whose reading limits are not written: the cautious one a second and one in
  flight, named in its adapter; principle XIII gains a location whose stock is not given shown as not read, never as 0. Their tests are
  named.

## F. Rules R3, R4 and R5, proven here

- **R3:** `TestAMadeUpDayReachesOnlyTheMarketplacesOfTheAccounts` gains a Мегамаркет account; the fake's call log of the smoke test holds
  only reading methods.
- **R4:** the canary test of the `go-testing` skill covers Мегамаркет's token in its header and in its body field: never in a log line, a
  journal row, an answer of the wyo server's own API or an error.
- **R5:** `TestEveryRequestNamesTheProgramAndCarriesTheKeyOnlyWhereItsRouteSays` gains the Мегамаркет row; the hour test of section D.

## G. Data, code, tests

**Data — one migration, `0015_megamarket`:** `marketplace_warehouses.from_order` (the moment of the first order that named a warehouse
the marketplace does not list; NULL for every warehouse a marketplace lists), so the daily reading of warehouses keeps it. The schemes
are text already; nothing else changes. The upgrade test runs from the snapshot of release 0.0.20, and the snapshot writer writes a
warehouse learned from an order.

**The wyo server's own API** (`api/wyo.yaml`): `OrderScheme` gains `dbs` and `pickup`; `GET /api/v1/marketplaces` lists Мегамаркет with
its key field and parts; a warehouse in the account's answer gains `fromOrder`.

**Code:** `internal/marketplace` (`Route.KeyField`, `WarehousesFromOrders`, the two schemes), `internal/sync` (the caller's body
field; the intake's warehouse), `internal/marketplace/megamarket` (the adapter: `megamarket.go`, `refusal.go`, `check.go`, `orders.go`,
`states.go`, `shops.go`, `products.go`, `stock.go`, each under 800 lines) with `mmapi/` generated, `internal/fakes/megamarket`,
`cmd/wyofakes`, `internal/server/adapters.go`, `api/codegen/megamarket-orders.cfg.yaml`, `-stores.cfg.yaml`, `-assortment.cfg.yaml`,
`src/app.css` and `MarketplaceMark`, `messages/ru.json` (`marketplace.megamarket.*` and the two schemes).

**Components created:** none — Мегамаркет and the two schemes are drawn by the components every marketplace uses. **Components
reused:** `AccountCard` and its notes, the key form of «Маркетплейсы», `MarketplaceMark`, the lists and filters of «Заказы»,
`StockProductTable`, `PurchaseTable`, `PurchaseDetails`, `NoteBox`, `StatusBadgeWithHelp`, `FactList`; in Go the one caller, budget,
journal, gate, contract suite and the one matching rule (`stock.Match`).

**Tests** (written first, failing first):

- **Go, the adapter against its fake:** `TestTheAdapterKeepsTheContractAgainstTheFake` for Мегамаркет (`RunAdapterContract`, every part it
  claims); the refusals' table; the key check's three calls and its refusals; `order/search` by pages and the first 30 days; `order/get` by
  50; a DBS shipment, a DBS shipment through CDEK and a C&C shipment read with their schemes and deadlines; a `DELIVERY_BY_GOODS` shipment
  dropped though given; the lots grouped into lines, the delivery lot dropped, a cancelled lot;
  `TestAMegamarketTokenStaysInItsHeaderOrBodyFieldAndTheBuyerIsNowhere`; the statuses' table for both schemes; the shops listed, an
  inactive one, a `403` of the shop list; a C&C order joined to its shop and one whose location matches no shop; the catalogue's two calls
  by 100; the stock by `remainQuantity`, `sourceQuantity` in its words, a shop's location refused.
- **Go, the shared parts:** the key set into its body field by the caller and nowhere else (`internal/sync`); a warehouse learned from an
  order kept through the daily reading (`internal/sync`, `internal/store`); `Base()` of the two schemes; the architecture tests of
  section A.4; the tests of section F; the upgrade test.
- Every new Go file keeps the coverage floor; the error paths (a `200` with `success: 0`, an answer that is not JSON, a page that never
  ends) are planned as test cases from the start.
- **Interface unit tests:** `MarketplaceMark` with `rose`; the two schemes' names and «?» where «Заказы» shows a scheme; the account
  card's notes of Мегамаркет; `readme-policy`; `message-bundles`.
- **Browser tests:** a Мегамаркет account added and refused; its DBS and C&C orders on «Заказы» in every state, filtered by scheme; its
  stock on «Остатки» with a learned warehouse, a shop and a shop without stock yet; swept at 390 × 844 and the wider widths.

## Stages, smoke test, gate

1. Stage 0, the premises. 2. The migration. 3. The shared parts of section A. 4. The generated packages and the fake. 5. The key check
   and the refusals. 6. Shops, orders and states. 7. Products and stock. 8. The budget and the hour test. 9. The account card, the lists,
   the mark, the schemes on screen. 10. The tests of section F. 11. The README, `docs/`, the help texts, the constitution. 12. `go test
   ./internal/archtest` locally, the smoke test, then the gate.

- A progress checklist naming each stage's work is printed after every stage.
- **Smoke test** (the `smoke-testing` skill; locally, the built wyo server with the fakes): a Мегамаркет account added with a token,
  one refused; DBS, DBS-through-CDEK, C&C and `DELIVERY_BY_GOODS` shipments made by the fake's control calls — the first three on
  «Заказы» with their schemes, moved through their states, the last absent; stock in a learned warehouse and in a shop; every changed
  screen at 390 × 844 first, then at a computer's width; the console, the raw-key check and the outside-request check after every
  screen; the fake's call log holds no writing method.
- **Gate:** focused runs first; `pnpm remote:gate` on the Mac mini once for the committed HEAD; a failure fixed with focused runs and the
  gate again; the smoke test; **before the push** `gitleaks detect --redact --config .gitleaks.toml --log-opts origin/main..HEAD`; the
  check of rule R1; squash; push; the pull request; the merge when the run's own conclusion is `success`; the release watched; `main`
  pulled; the report with «Found while implementing»; the register updated.

## After the release — the checks with the first real Мегамаркет cabinet (a new register item)

Only reading calls, on a working cabinet (MMC J): whether one token reads one shop or the contract (J4); whether `processSchemes` filters
DBS and C&C and how far back `order/search` reaches (J5); whether DBS includes the orders through CDEK (J26); how many shipments one
`order/get` takes (J6); the unit of the prices (J7); a lot's statuses (J8); how a return shows (J9); how many articles
`card/getAttributes` takes (J12); where the cabinet shows a warehouse's `locationId` (J13); whether a P&C order differs from a C&C one
(J23); whether an order's `externalId` is its shop's `id` (J24); whether `stock/get` reads a shop (J25); the real limits and a wait
header (J21, J22); whether a read-only token exists (J2).

## Not in this plan (each goes to the register at the merge, with its reason)

- **DBS and C&C of Wildberries, Ozon and Яндекс Маркет** — register item 19, which reuses this plan's two schemes.
- **FBS and FBO of Мегамаркет** — Мегамаркет no longer runs them (MMC S1). If it starts again, a plan adds them.
- **Sales, prices of orders, the financial report, advertising and profit** — Plan 16.
- **Мегамаркет's notifications** (`order/new`, `order/cancel`): Мегамаркет sends them to the seller's own system, which must then confirm,
  pack and hand over by writing calls (MMC B6); wyo writes nothing, so the address stays the seller's system's. The orders are read every
  30 minutes instead.
- **Мегамаркет's test environment** (`api-test.megamarket.tech`): how a seller gets a test token is not documented (MMC J1); a token of
  it is refused like any token the working environment refuses.
- **Авито and Лемана ПРО** — last, and only on demand (register item 4).
- **A new register item, «The checks of Plan 15 on the first real Мегамаркет cabinet»,** holds «After the release».

## Rules for every AI agent implementing this plan

1. Follow `~/.agents/AGENTS.md` and `AGENTS.md`; read the constitution and the register before the first edit.
2. Use `go-testing`, `sveltekit-testing` and `smoke-testing`; tests first, failing first; never change what a test checks to make it pass;
   the tests that list the adapters, their hosts, the schemes, the engine's jobs and the generated methods exactly gain the new names in
   the same change.
3. `pnpm` and the scripts of `package.json` only; no command over 2 minutes except a run in GitHub Actions; heavy checks only by the main
   agent; at most 3 subagents, each told these rules.
4. ONE new migration; no applied migration edited; no key and no buyer datum in a log, a journal row, an answer or an error.
5. Everything is a component and is reused: the components every marketplace uses, the one caller, budget, journal, gate, contract suite
   and matching rule; the two new schemes are the connector's, never Мегамаркет's. Every subagent prompt repeats this rule.
6. Nothing marketplace-specific outside `internal/marketplace/megamarket`, its fake and the message keys `marketplace.megamarket.*`; no
   fulfilment product named anywhere (rule R1) — the check before every push.
7. **Nothing is written to Мегамаркет, ever**: no order confirmed, packed, handed over, rejected or returned, no shop, stock, price or
   card.
8. No test, no development run and no pipeline run calls the real Мегамаркет. A fact about Мегамаркет is written only from its official
   documents (MMC); a gap is marked "not documented", gets the cautious choice, and goes to «After the release». The description files
   are never edited.
9. An issue found on the way is fixed in this plan at once, or goes to the register with its reason; the report lists every finding.
10. Every visible text is a key of `messages/ru.json`, written by the help-text rules; Мегамаркет's words are shown as it gives them; no
    sentence in Go. Name the program every time. Code is written mobile-first (390 × 844 first).
11. One branch, one commit, no `!` and no `BREAKING CHANGE:` without the maintainer's yes; a progress checklist after each stage; the final
    report starts with Done / Not Done.

## Estimate (inference, not a sourced fact)

One adapter of six reading methods from three description files, one fake, three small shared changes (the key in a body field, the
warehouses learned from orders, two schemes), one column. The adapter and its fake are the largest work; the screens need only texts.
