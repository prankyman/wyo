# Stock: the products and the stock of every warehouse read from Wildberries, Ozon and Яндекс Маркет; the new page «Остатки», which only shows and never writes; Wildberries product names in order lines

> **Plan 9** of the marketplace connector (product name **wyo**), repository `https://github.com/prankyman/wyo` (`~/projects/wyo`; paths
> without a prefix are from its root). The stock part of **Stage 2** of the high-level plan `.agents/plans/Marketplace_connector_plan.md`,
> whose Stage 2 holds «Stock: what lies in each marketplace's warehouses and in the seller's warehouses at it, read and shown, never
> written», and whose «How often it asks» says «every 30 minutes — … stock in the marketplaces' warehouses». Written 2026-11-21 as part 1
> of three stock plans; **rewritten 2026-11-29** when the maintainer switched the fulfilment-centre connection off (register item 44): the
> two later stock plans, which wrote stock, are dropped, and this plan no longer reads a fulfilment centre. It starts after the release of
> Plan 8a (`.agents/plans/wyo-plan-8a-fulfilment-centre-connection-switched-off-and-hidden-from-the-owner.md`); its section «Today» is
> checked again on the day it starts.
> Research: `.agents/research/marketplaces-stock-official-documents-check-2026-11-21.md` (cited «STK»: part W Wildberries, part O Ozon,
> part Y Яндекс Маркет); its parts about writing stock are no longer used.
>
> **Branch** `feat/stock-reading-products-and-the-stock-page`. One plan = one branch = one squashed commit = one pull request. The
> commit is `feat:` — never `feat!:` and never a `BREAKING CHANGE:` footer: the plan only reads, and nothing a seller had changes.
> **One database migration**, the next free number at the start (0009 on the day of writing). Constitution: a new principle XIII
> «Stock», **MINOR**, the next free number at merge time.

**Every AI agent implementing this plan follows the `AGENTS.md` principles, global (`~/.agents/AGENTS.md`) and project (`AGENTS.md`),
reads `.specify/memory/constitution.md` and `.agents/backlog.md` first, and uses the repository's testing skills for all test work:
`go-testing` (`.agents/skills/go-testing/SKILL.md`) for Go, `sveltekit-testing` (`.agents/skills/sveltekit-testing/SKILL.md`) for the
interface, `smoke-testing` (`.agents/skills/smoke-testing/SKILL.md`) for the smoke test.** Only the main agent runs `pnpm precommit`,
whole-codebase checks and full test suites; a subagent runs only its own test files and lints only its own changed files; at most
3 subagents at once; every subagent prompt repeats these two rules and the rule "everything is a component and is reused". **An issue
found on the way is fixed in this plan at once** (constitution, «Plan Implementation Workflow», step 2), and the report lists it under
«Found while implementing».

## Terms used below

- **The wyo server**, **the wyo interface**, **the owner**, **an account**, **an adapter**, **the adapter contract**, **the engine**,
  **the journal**, **the budget** — as in Plans 2 and 3.
- **A marketplace's own warehouse** — a warehouse the marketplace itself runs and ships from: Wildberries' warehouses, Ozon's FBO
  warehouses (Ozon stores and ships), Яндекс Маркет's FBY warehouses. The marketplace counts its stock itself; wyo only shows it.
- **A seller's warehouse at a marketplace** — the marketplace's record of a place the seller ships from (Wildberries' «склад
  продавца», Ozon's FBS and rFBS warehouses, Яндекс Маркет's FBS, Express and DBS warehouses). The marketplace sells as many units as it
  was told lie there; the seller, or the seller's warehouse's own program, tells it in the marketplace. wyo only reads that number and
  never writes it.
- **A marketplace product** — the thing a marketplace keeps one stock number for: at Wildberries **one size of a card** (its number
  `chrtId`, the card's number `nmID`, the seller's article `vendorCode`, the size, the barcodes `skus`, STK W§3); at Ozon **one
  product** (`product_id`, `sku`, the article `offer_id`, the barcodes, STK O§4); at Яндекс Маркет **one offer** (the seller's SKU
  `offerId`, the card's number `marketSku`, the barcodes, STK Y§4).
- **The catalogue** — the marketplace products of an account, as wyo last read them.

## The maintainer's request and answers — nothing is open

- 2026-11-17, register item 1, and 2026-11-18, register item 29: stock is the last open part of Stage 2. 2026-11-21: «Go ahead and
  create a plan».
- **2026-11-29 — no fulfilment centre and no writing:** «there is no need to deal with the fulfillment center any longer. This feature
  will be, most probably - closed completely, but for now - just disabled and hidden from the user»; «WYO now only reads and analyzes
  and based on that does the ordering of new stock»; «WYO -is only a window into the the marketplaces, a dashboard, an analytics tool,
  helping to see the sales picture, and necessity to replenish the stock». Asked whether wyo only reads and shows stock, never writes a
  number to a marketplace, and the two stock plans that wrote are dropped: «Yes». So the answers of 2026-11-21 about writing («Writing
  0», «Let's make a switch», the three modes, own warehouses, the first count) no longer apply.
- **Product names** (2026-11-21, still true): «Yes, include the names» — Wildberries order lines get the product's name (register item
  20).
- 2026-11-17, still true: no real account — everything is built and tested against the fakes; the checks on real ones are listed in
  «After the release».
- **2026-11-29, at the plan's start — three items of «Not in this plan» taken in:** one product in every place («где лежит этот
  товар») — «across marketplaces, matched by barcode, then article» (section G2); the phone's menu strip (register item 21) — «put
  «Остатки» on the strip in place of «Журнал запросов»», which moves the journal to «Ещё» (section G); Яндекс Маркет cabinets with
  groups of warehouses — «include» (section D).

## Today (to be checked again on the day the plan starts)

- **The contract names the stock parts and drives none of them:** `products.read`, `stock.read` and `stock.push` are named
  (`internal/marketplace/contract.go:49-53`) beside `supplies.request` and `supplies.contents`, and `supportedNow` does not list them,
  so an adapter that claimed one would fail the contract suite.
- **Order lines:** an Ozon line's name and barcodes come from `/v3/product/info/list` read for the order
  (`internal/marketplace/ozon/orders.go:418`), a Яндекс Маркет line's from `getOfferMappings`; a Wildberries line carries the kind,
  the brand and the size the orders feed gives, and **no name** (register item 20).
- **Warehouses:** `marketplace_warehouses` keeps a seller's warehouse's number and name (migration 0002); the marketplaces' own
  warehouses are kept nowhere.
- **The menu** (`src/lib/nav/nav-items-data.ts`, `NAV_ITEM_DATA`): the phone's strip holds «Обзор», «Заказы», «Маркетплейсы»,
  «Журнал запросов» and «Настройки» (phone tabs 1 to 5) and «Ещё»; register item 21 (long labels cut on the strip) is open. Plan 8a
  may have changed the menu: check it on the day.
- **Generated clients:** Wildberries `api/codegen/wildberries-items.cfg.yaml` lists only `getV3Warehouses` and `getV3Offices`; no
  analytics configuration exists; Ozon's and Яндекс Маркет's list no stock method (STK O, «What the wyo server has today»; STK Y§6).

## Stage 0 — Premises (before any code; each failure stops the stage and asks the maintainer)

1. `nproc` and `free -g` decide the test flow (`AGENTS.md`, "The test flow of every plan").
2. **Each marketplace's description is compared again on the day:** Wildberries' files `02-items.yaml` and `11-analytics.yaml` with
   the live ones (STK W§6), Ozon's file with the newest copy (STK O§7), Яндекс Маркет's tree with the newest commit (STK Y§6). A
   difference in a method of sections B to D stops the stage and asks. (Checked 2026-11-29 against Wildberries' live files, Ozon's
   copy of 2026-11-26 and Яндекс Маркет's commit `90957c96` of 2026-11-27: none of the methods changed; Ozon moved the switch-off of
   `result.total` of `/v3/product/list` to 2026-12-07, a field this plan never reads.)
3. **The generators read the methods of sections B to D**, each named by the architecture test of `internal/archtest/rules_test.go`:
   Wildberries `postV2GetCardsList`, `postV3StocksWarehouseId` (the reading `POST` only), and, in a new
   `api/codegen/wildberries-analytics.cfg.yaml`, `postV1StocksReportWbWarehouses`; Ozon `ProductAPI_GetProductList`,
   `ProductInfoWarehouseStocks`, `GetProductInfoStocksByWarehouseFbo` and the list of Ozon's warehouses `WarehouseOZONList`
   (`/v1/warehouse/ozon/list`); Яндекс Маркет `getStocksOnPartnerWarehouses`, `getStocks`, `getFulfillmentWarehouses`. **No writing
   method of stock or products is ever generated** — Wildberries' `PUT` and `DELETE` of `/api/v3/stocks/{warehouseId}`, Ozon's
   `/v2/products/stocks`, Яндекс Маркет's `updateStocksOnPartnerWarehouses` and `updateStocks`, and every method that creates or changes
   a product card (an architecture test, section J).
4. **Methods Ozon marks as ending are not used:** the field `total` of `/v3/product/list` (switched off 2026-12-07), the methods
   `/v1/product/info/stocks-by-warehouse/fbs` and `/v1/warehouse/list` (switched off 2026-04-07), `/v1/analytics/manage/stocks`
   (STK O§7a).

## A. The contract: two parts made real, three dropped

1. **`products.read`** gives an account's marketplace products: each one's number (the one its stock is kept by: Wildberries
   `chrtId`, Ozon `product_id`, Яндекс Маркет `offerId`), its other numbers (Wildberries `nmID`; Ozon `sku`; Яндекс Маркет
   `marketSku`), the article, the name, the size (Wildberries' `techSize`), the barcodes, and whether it is archived. An adapter
   declares whether it can read **only the changed products** after a mark (Wildberries, by `updatedAt`, STK W§3) or only the whole
   list (Ozon, Яндекс Маркет). Both `products.read` and `stock.read` go into `supportedNow`.
2. **`stock.read`** gives, for one warehouse, a row per product: **«Доступно»** (what buyers may order now), **«В резерве»**,
   **«Всего»**, **«Едет к покупателям»**, **«Едет обратно»** — each only when the marketplace gives it, never worked out from the
   others — and the marketplace's own words for any further kind (Яндекс Маркет's `QUARANTINE`, `DEFECT`, `EXPIRED`,
   `UTILIZATION`). An adapter declares which of its warehouses are its own and which are the seller's; a reading of a seller's
   warehouse is asked for the catalogue's numbers where the marketplace wants them named (Wildberries).
3. **A product absent from the marketplace's answer has no number** («—» on the page), never 0: whether a marketplace omits a product
   without a record or answers 0 is not documented (STK W§7 gap 5, O§8 gap 10).
4. **The parts nobody will build leave the contract:** `stock.push` (wyo never writes stock, the maintainer, 2026-11-29),
   `supplies.request` and `supplies.contents` (Stage 5, supplies to marketplace warehouses, was dropped the same day). The contract's
   list, `AllCapabilities` and its tests lose them; `GET /api/v1/marketplaces` never named them as supported.
5. The one contract suite (`RunAdapterContract`) gains the two parts' cases, run for the three adapters.

## B. Wildberries

- **The catalogue:** `POST content-api.wildberries.ru/content/v2/get/cards/list`, 100 cards a page, sorted by `updatedAt` ascending,
  the reply's cursor kept as the mark for the next reading of changes (STK W§3); a card in the trash is not returned, so a whole
  reading once a day drops the products no longer listed. Limit 80 requests a minute, 750 ms apart (STK W§3).
- **A seller's warehouse:** `POST marketplace-api.wildberries.ru/api/v3/stocks/{warehouseId}` with up to 1000 `chrtIds` of the
  catalogue a request; the answer's `amount` is «Доступно» (STK W§1.3, §5: «Заказы поступают на каждый склад в соответствии с
  остатками, которые вы указали для него»). It shares the 300-a-minute pool of the category «Маркетплейс» with the orders, an answer
  with an error counted as 10 (STK W§1.1).
- **Wildberries' own warehouses:** `POST seller-analytics-api.wildberries.ru/api/analytics/v1/stocks-report/wb-warehouses`, up to
  250 000 rows a request, 3 requests a minute, refreshed by Wildberries every 30 minutes (STK W§4.1): `quantity` is «Доступно»,
  `inWayToClient` «Едет к покупателям», `inWayFromClient` «Едет обратно»; the warehouse's number and name come in each row and are kept.
- **The token:** the category «Контент» opens the catalogue and the category «Аналитика» Wildberries' own warehouses; Plan 3's token
  check reads the categories from the token itself. A token without «Контент» is still accepted: the account's card says «Без категории
  «Контент» wyo не видит товары и остатки ваших складов на Wildberries — добавьте её токену» (the stock of a seller's warehouse can be
  read only by the catalogue's numbers); without «Аналитика»: «Без категории «Аналитика» wyo не видит остатки на складах Wildberries».
- **The hosts** `content-api.wildberries.ru` and `seller-analytics-api.wildberries.ru` join the adapter's declared hosts, so the one
  caller lets them through (principle IX).

## C. Ozon

- **The catalogue:** `/v3/product/list` (up to 1000 a page, `last_id`) for the numbers, then `/v3/product/info/list` (up to 1000
  numbers a request) for the name, the barcodes, `sku` and `is_archived` (STK O§4) — **the same adapter function** that names an
  order's lines today, so there is one reading of Ozon's product details.
- **A seller's warehouse (FBS, rFBS):** `/v1/product/info/warehouse/stocks`, one warehouse, up to 1000 rows a page, by cursor (STK
  O§2.2): `free_stock` is «Доступно», `reserved` «В резерве», `present` «Всего».
- **Ozon's own warehouses (FBO):** `/v1/product/info/stocks-by-warehouse/fbo` by up to 1000 `sku` of the catalogue (STK O§5.2):
  `present` is «Всего», `reserved` «В резерве»; «Доступно» stays empty, because Ozon does not give it there (present minus reserved
  is not stated by Ozon). The warehouses' names from `/v1/warehouse/ozon/list` (STK O§3.3).
- **The key:** Ozon's method list of the key (`/v1/roles`, Plan 5's rule «Метод разрешён, если…») decides each reading; a method
  the key lacks is a note on the account's card naming what will not be shown and Ozon's own refusal words, never a refusal of the
  key. Which role opens each of these methods is not documented (STK O§8 gap 1).
- No method states a limit of its own; Ozon's 50 requests a second for one Client ID applies (STK O, «General limits»).

## D. Яндекс Маркет

- **The catalogue:** `getOfferMappings` (`POST /v2/businesses/{businessId}/offer-mappings`), 100 a page, 100 requests a minute
  (STK Y§4) — the method Plan 7 already reads for an order's lines, through the same adapter function.
- **A seller's warehouse (FBS, Express, DBS) in a cabinet without groups of warehouses:** `getStocksOnPartnerWarehouses`
  (`POST /v3/businesses/{businessId}/offers/stocks`, `partnerWarehouseId`, 100 a page, 500 requests a minute; STK Y§2.1): `AVAILABLE`
  is «Доступно», `FREEZE` «В резерве», `FIT` «Всего» (STK Y§2.2), the other kinds in their own words in the row's details.
- **Яндекс Маркет's own warehouses (FBY):** `getStocks` (`POST /v2/campaigns/{campaignId}/offers/stocks`) of each FBY shop, counted
  by the products returned (100 000 a minute), with each warehouse's number; the names from `getFulfillmentWarehouses`
  (`GET /v2/warehouses`, 100 requests an hour), read once a day (STK Y§2.3, §3).
- **The key:** the level «Просмотр товаров и карточек» or a higher one opens the catalogue and both stock readings (STK Y§2.1, §4) —
  the level Plan 7 already notes for barcodes; a key without it gets the same note, widened to the stock.
- **A cabinet with groups of warehouses** (the maintainer, 2026-11-29: «include»). In such a cabinet several of the seller's
  warehouses share one stock: Яндекс Маркет: «Для группы складов передавайте остатки только для одного любого склада». The list of
  Plan 7, `getPartnerWarehouses`, «возвращает только отдельные склады и не возвращает группы складов»; for a cabinet with groups
  Яндекс Маркет names `getPagedWarehouses` (`POST /v2/businesses/{businessId}/warehouses`,
  `api/yandex/paths/v2_businesses_businessId_warehouses.yaml`, read 2026-11-29: «Метод актуален для кабинетов с группами складов»;
  30 a page, `pageToken`, **100 requests an hour**; access `all-methods`, `inventory-and-order-processing` and their `:read-only`):
  each warehouse with `id`, `name`, `campaignId`, `express` and, only for a warehouse in a group, `groupInfo` {`id`, `name`}. So
  `warehouses.read` reads `getPagedWarehouses` beside `getPartnerWarehouses`, once a day and when an account is added: a warehouse
  it names that the other list lacks is kept, and a warehouse with `groupInfo` keeps its group's number and name (the orders of
  Plan 7 then find such a warehouse too). The stock of a warehouse in a group is read by `getStocks` of its shop (`campaignId`;
  «для моделей FBS, DBS и Экспресс, если в кабинете есть группы складов», STK Y§2.1), the stock of a warehouse without a group by
  `getStocksOnPartnerWarehouses` as above. On «Остатки» each warehouse of a group is its own place, marked «в группе «<name>»» with
  «?»: «Склады этой группы продают из одного общего остатка: Яндекс Маркет хранит одно число для всех складов группы, поэтому у
  каждого склада группы здесь одинаковые числа». Whether `getPagedWarehouses` also lists a cabinet's warehouses without groups is
  not documented: wyo joins both lists by the warehouse's number and never drops a warehouse one of them names («After the
  release»). The fake Яндекс Маркет gains the method and a cabinet with a group; `docs/yandex.md`, «Склады без групп», is
  rewritten.

## E. How often, and the budget

| What | How often | Source of the period |
| --- | --- | --- |
| The marketplace's catalogue | every hour (Wildberries by its changes, the whole list once a day; Ozon and Яндекс Маркет whole) | this plan |
| Stock in the marketplaces' own warehouses | every 30 minutes | the high-level plan; Wildberries refreshes it every 30 minutes (STK W§4.1) |
| Stock in the seller's warehouses at the marketplaces | every 30 minutes | the high-level plan |
| «Обновить» on «Остатки» | at most once in 5 minutes, then the answer says when it may be pressed again | the high-level plan |

Every timer is spread by a few random seconds (rule R5). The hour tests of rule R5 are widened: `TestAnHourAtFullLoadNeverExceedsWildberriesBudget`
with 10 000 sizes on three warehouses beside its orders (300 a minute, an error counted as 10; the catalogue's 80 a minute; the
analytics 3 a minute), `TestAnHourOfReadingsOf500OzonPostingsNeverExceedsOzonsLimit` with 10 000 products, and
`TestAnHourAtFullLoadOf500YandexMarketOrdersNeverExceedsItsLimits` with 10 000 offers (100 and 500 a minute, `getFulfillmentWarehouses`
100 an hour). A reading that changed nothing writes nothing but its record (register item 28's rule).

## F. Product names in order lines (register item 20)

- **Wildberries:** a line is named from the catalogue by its `chrtId` (the card's `title`); a line whose product the catalogue does not
  have yet is named after the next reading of the catalogue.
- **One store function** names every line with an empty name from the catalogue after each reading, for the three marketplaces; the
  Ozon and Яндекс Маркет readings for an order go through the same adapter functions as the catalogue (sections C and D), so no second
  copy of either exists.
- `OrderLines` and `ProductCell` show the name as they already do for Ozon; the Wildberries order list's kind, brand and size stay.
- Without the token's category «Контент» the names stay empty, and the account's card says why (section B).

## G. The owner's view and the instructions

- **«Остатки»** — a new menu item after «Заказы»; on the phone's strip it is tab 4 in place of «Журнал запросов», which moves to
  «Ещё» (the maintainer, 2026-11-29, register item 21). The labels of the strip are measured at 390 × 844 by the smoke test; a label
  still cut there («Маркетплейсы») is asked of the maintainer at once. **2026-12-02:** it was cut (71 px in 57 px); the maintainer
  chose «Use "Площадки"» — the strip writes the short label «Площадки» (`phoneLabelKey` of the menu item, text
  `nav.marketplacesPhone`), every other place keeps «Маркетплейсы», and a browser test fails when a label of the strip is cut. Its intro: «Здесь
  видно, сколько товара лежит на складах маркетплейсов и на ваших складах у маркетплейсов. wyo здесь только показывает числа и ничего
  не меняет у маркетплейсов: остатки ваших складов маркетплейсу сообщаете вы сами в его кабинете или программа вашего склада».
- **The list of places** (`StockPlaceList`), in two groups, each card naming the account, the place, how many products have a number,
  the units «Доступно» in all and when it was read (`ReadTime`):
  - «Склады маркетплейсов» — Wildberries', Ozon's FBO and Яндекс Маркет's FBY warehouses, with «?»: «Этим складом управляет сам
    маркетплейс: он сам считает остатки, wyo их только показывает»;
  - «Ваши склады у маркетплейсов» — with «?»: «Здесь маркетплейс продаёт столько единиц товара, сколько ему сообщили для этого склада:
    вы сами в кабинете маркетплейса или программа вашего склада. wyo это число только читает и никогда не меняет, поэтому оно здесь
    такое же, как в кабинете маркетплейса»; a DBS or rFBS warehouse is marked «доставляет продавец», as Plans 5 and 7 mark it.
- **A place's products** (`StockTable`, one component for every kind of place, its columns given by what the place has): the product
  (`ProductCell`: article, name, size, barcodes), «Доступно», «В резерве», «Всего», «Едет к покупателям», «Едет обратно» — a column
  shown only when the place has it, each with «?» in the marketplace's own words (STK W§4.1, O§2.2, Y§2.2). Search by article, name or
  barcode; `Pagination`; a row opens `RowDetailsPanel` with every number the marketplace gave in its own words.
- **Empty states that teach:** no account — «Добавьте аккаунт маркетплейса в разделе «Маркетплейсы»»; a token without «Контент» — the
  card's sentence of section B; a place not read yet — «Ещё не прочитано: wyo читает остатки раз в 30 минут, или нажмите «Обновить»».
- **«Обновить»** (`RefreshButton`, Plan 3) reads every place again at once, at most once in 5 minutes.
- **G2. «Где лежит этот товар»** (the maintainer, 2026-11-29: «across marketplaces, matched by barcode, then article»). «Остатки»
  has two views, «По складам» (the list of places above) and «По товарам»: one row per product, named by `ProductCell`, with every
  place that holds it — the account, the marketplace, the place and its numbers — and the units «Доступно» in all places together.
  **The one matching rule** (`internal/stock`, one function, its table test): two marketplace products of any accounts are one
  product when they share a barcode; a product with no barcode at all is joined to a product with the same article (the article
  compared without the spaces around it and without regard to capital letters); two products that both have barcodes and share none
  are two products even when their articles are equal, because Wildberries gives every size of one card the card's article
  (`vendorCode`) and a barcode of its own (STK W§3). A product that matches nothing is a row of its own. Its «?»: «wyo считает
  товары разных маркетплейсов одним товаром, когда у них общий штрихкод. Если у товара нет штрихкода, wyo сравнивает артикулы.
  Например, у товара на Wildberries и на Ozon штрихкод 4601234567890 — это одна строка с двумя складами.» Search by article, name or
  barcode; `Pagination`. The wyo server's own API: `GET /api/v1/stock/products` (search, cursor).
- **«Маркетплейсы»** — each account's card gains a line «Товары и остатки» with the notes of sections B to D.
- **`README.md`** gains a section «Остатки»: what each kind of place is; what each number means in each marketplace's words; that wyo
  only shows stock and never changes it at a marketplace; what the token or key needs for it (Wildberries «Контент» and «Аналитика»,
  Ozon's roles as the key's own list shows them, Яндекс Маркет «Просмотр товаров и карточек»); how often each number is read.
  `docs/wildberries.md`, `docs/ozon.md`, `docs/yandex.md` gain each method with its period and limit.
- **The constitution (MINOR):** a new principle **XIII «Stock»**: products and stock are read from every marketplace and shown; a number
  the marketplace does not give is shown empty and never worked out; **wyo never writes a marketplace's stock or products** — no writing
  method of either is generated (the maintainer, 2026-11-29); the tests named.

## H. Rules R3, R4 and R5, proven here

- **R3, alone:** a made-up day of readings reaches only the fakes of the accounts' marketplaces
  (`TestAMadeUpDayReachesOnlyTheMarketplacesOfTheAccounts` widened to the new readings); nothing is written to any marketplace's stock
  or products (`TestNoStockOrProductIsWrittenToAnyMarketplace`: the fakes' call logs hold no writing method of stock or products; and
  the architecture test `TestNoWritingMethodOfStockOrProductsIsGeneratedInThisRepository` over the three generators' configurations).
- **R4, the keys stay:** the canary test is widened to every new reading — the marketplaces' keys in no log line, journal row or answer.
- **R5, the limits:** section E's hour tests.

## I. Data, code, tests

**Data — one migration, `<next>_products_stock_reading`:**
- `marketplace_products` (the account, the product's number, its other numbers, article, name, size, barcodes, archived, when read);
- `marketplace_own_warehouses` (the account, the marketplace's number and name of its own warehouse, when read) — kept apart from
  `marketplace_warehouses`, so the reading of the seller's warehouses never touches them;
- `marketplace_stock` (the account, whose warehouse it is — the seller's or the marketplace's —, the warehouse's number, the product's
  number, «Доступно», «В резерве», «Всего», «Едет к покупателям», «Едет обратно», each empty when not given, the other kinds as
  JSON, when read);
- the readings' marks (Wildberries' cursor) in `sync_marks`.
The upgrade test runs from the database snapshot of the last release before this plan (0.0.13, or Plan 8a's release if it brought a
snapshot), written first, as Plans 5 and 7 did.

**The wyo server's own API** (`api/wyo.yaml`): `GET /api/v1/stock/places` (the places with their totals and read times),
`GET /api/v1/stock/places/{place}/products` (search, cursor), `GET /api/v1/stock/products` (the products matched across places,
section G2; search, cursor), `POST /api/v1/stock/refresh` (the answer names when it may be asked again).

**Code — where things live:** `internal/marketplace` (the two parts), `internal/marketplace/wildberries`, `…/ozon`, `…/yandex` (each
its readings), `internal/stock` (new: the readings' jobs and the store's queries; names no marketplace), `internal/fakes/wildberries`,
`…/ozon`, `…/yandex` (the catalogue and stock routes, with control calls that set a product's numbers), the interface's
`src/lib/components/stock/` and the route `src/routes/(app)/stock/`.

**Components created** (each once, with its test file in every state): `StockPlaceList` (the two groups of places),
`StockPlaceCard` (one place: account, totals, read time), `StockTable` (a place's products, columns from what the place gives),
`StockNumbers` (one product's numbers with their «?» in the marketplace's words), `StockProductTable` (view «По товарам»: one
matched product per row with its places, section G2). **Components reused:** `ProductCell`, `OrderLines`,
`WarehouseCell`, `RefreshButton`, `DataList`, `ColumnHeading`, `ColumnLegend`, `Pagination`, `RowDetailsPanel`, `PageHeading`,
`HeadingWithHelp`, `HelpTooltip`, `StatusBadge` with the tones, `NoteBox`, `EmptyState`, `FactList`, `MarketplacesSection`; in Go the
one caller, the one budget, the one journal, the one contract suite, the one reading of a wait header.

**Tests** (written before the code they check, failing first):

- **Go, each adapter against its fake:** the catalogue read whole and by changes, every page, a card in the trash dropped by the whole
  reading; each stock reading of each kind of warehouse, every page; a product absent from an answer kept without a number; each
  missing category, role or level giving its note and nothing else; each documented refusal (STK W§1.3, O§2, Y§2.1) in the
  marketplace's words; the contract suite's new cases for the three adapters; the contract without the three dropped parts.
- **Go, matching (G2):** one table test of the one matching rule — a shared barcode joins across accounts and marketplaces, a product
  without barcodes joins by its article with spaces and capitals ignored, two products with barcodes and none shared stay two even
  with one article (the sizes of one Wildberries card), a chain of shared barcodes makes one product.
- **Go, Яндекс Маркет groups (D):** a cabinet with a group — its warehouses read from `getPagedWarehouses` and kept with the group,
  their stock read by `getStocks` of the shop, a warehouse without a group by `getStocksOnPartnerWarehouses`; both lists joined by
  number, none dropped; `getPagedWarehouses` within its 100 an hour.
- **Go, names:** a Wildberries line named after the catalogue reading; Ozon's and Яндекс Маркет's lines unchanged; the architecture test
  that the product details of Ozon and Яндекс Маркет are read by one function each.
- **The tests of section H; the hour tests of section E; the upgrade test.**
- **Interface unit tests:** each new component once in every state; the page only for what it adds; the policy tests green, the
  marketplace-name policy among them; `readme-policy`.
- **Browser tests** (the built wyo server in test mode with the fakes, each worker with its own data): «Остатки» with a place of each
  kind of each marketplace; search and a row's details; a token without «Контент» and its notes; «Обновить» pressed twice; a
  Wildberries order's line with its name; «По товарам» with one product found in two marketplaces; a warehouse of a Яндекс Маркет
  group; «Остатки» on the phone's strip and «Журнал запросов» in «Ещё»; every new state swept at 390 × 844 and the wider widths.

## Stages, smoke test, gate

1. Stage 0, the premises. 2. The migration. 3. The contract's two parts, the three dropped parts and the contract suite. 4. The
   generated readings and the fakes' routes. 5. The Wildberries, Ozon and Яндекс Маркет readings. 6. The names of order lines. 7. The
   wyo server's own API. 8. The page «Остатки» and the cards. 9. The tests of section H and the hour tests. 10. The README, `docs/`,
   the help texts, the constitution. 11. The smoke test, then the gate.

- A progress checklist naming each stage's work is printed after every stage.
- **Smoke test** (the `smoke-testing` skill; locally, the built wyo server with the fakes): one account of each marketplace; «Остатки»
  with every kind of place; change a number in a fake marketplace, press «Обновить» and see it; a Wildberries order's line named; a
  token without «Контент» and its notes; every page at a computer's width and at 390 × 844 with screenshots; the console, the raw-key
  check and the outside-request check after every screen; the fakes' call logs hold no writing method of stock or products.
- **Gate:** the test flow of `AGENTS.md` (`pnpm remote:gate` on the Mac mini); the check of rule R1; squash; push; the pull request;
  the merge by the agent; the release run watched to its end; `main` pulled; the report, with «Found while implementing». At the merge
  the register is updated as «Not in this plan» and «After the release» say.

## After the release — the checks with the first real accounts (register)

Only reading calls, so safe on a working shop: whether Wildberries' stock reading omits a size without a record or answers 0 (STK W§7
gap 5); which token types reach `wb-warehouses` (gap 11); which Ozon role opens each new method (STK O§8 gap 1) and whether a row exists
for a product never stocked (gap 10); which of Яндекс Маркет's seven kinds an FBS warehouse returns (STK Y§7 gap 4); the real limit
headers against the budget; whether `getPagedWarehouses` lists a cabinet's warehouses without a group too, and what `getStocks`
returns for a warehouse in a group.

## Not in this plan (each goes to the register at the merge, with its reason)

- **Writing any stock or any product to a marketplace** — never (the maintainer, 2026-11-29: «WYO now only reads and analyzes»);
  section A drops `stock.push`, and section H's architecture test keeps it so.
- **Prices of orders and orders older than 90 days** (register item 20's other parts) — Stage 3 and not asked.
- **A new register item, «The checks of Plan 9 on the first real accounts»,** holds «After the release».

## Rules for every AI agent implementing this plan

1. Follow `~/.agents/AGENTS.md` and `AGENTS.md`; read `.specify/memory/constitution.md` and `.agents/backlog.md` before the first
   edit.
2. Use `go-testing`, `sveltekit-testing` and `smoke-testing`; tests first, failing first; never change what a test checks to make it
   pass — the existing tests stay as they are.
3. `pnpm` and the scripts of `package.json` only; no command over 2 minutes except a run in GitHub Actions; heavy checks only by the
   main agent; at most 3 subagents, each told these rules.
4. ONE new migration; no applied migration edited; no key and no buyer datum in a log, a journal row, an answer or an error.
5. Everything is a component and is reused: one caller, one budget, one journal, one contract suite, one reading of each marketplace's
   product details, one table component for every place; search before writing; the components section I names are created once.
   Every subagent prompt repeats this rule.
6. Nothing marketplace-specific outside `internal/marketplace/<code>`, its fake and the message keys `marketplace.<code>.*`; no
   fulfilment product named anywhere (rule R1) — the check before every push.
7. **Nothing is written to a marketplace's stock or products, ever**, and nothing is sent to a fulfilment centre.
8. No test, no development run and no pipeline run calls a real marketplace. A fact about a marketplace is written only from its
   official documents (STK), with the address and the date; a gap is marked "not sourced", gets the cautious choice, and goes to
   «After the release». The marketplaces' description files are never edited.
9. An issue found on the way is fixed in this plan at once, or goes to the register with its reason when it cannot be; the report lists
   every finding under «Found while implementing».
10. Every visible text is a key of `messages/ru.json`, written by the help-text rules; a marketplace's words are shown as it gives them
    beside wyo's sentence; no sentence in Go. Name the program every time. Code is written mobile-first (390 × 844 first).
11. One branch, one commit, no `!` and no `BREAKING CHANGE:` without the maintainer's yes; a progress checklist after each stage; the
    final report starts with Done / Not Done.

## Estimate (inference, not a sourced fact)

Two contract parts in three adapters and three parts dropped, ten generated reading methods, three tables, three addresses of the wyo
server's own API, one page with four components. The three widened hour tests are the largest test work.
