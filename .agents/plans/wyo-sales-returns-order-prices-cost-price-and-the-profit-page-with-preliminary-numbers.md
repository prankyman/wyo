# Sales and returns read from Wildberries, Ozon and Яндекс Маркет; the prices of orders on «Заказы»; the cost price typed or loaded from a file; the new page «Прибыль» with preliminary profit before and after tax

> **Plan 10** of the marketplace connector (product name **wyo**), repository `https://github.com/prankyman/wyo` (`~/projects/wyo`;
> paths without a prefix are from its root). **Part 1 of 3 of Stage 3** of the high-level plan
> `.agents/plans/Marketplace_connector_plan.md`, whose Stage 3 holds «Sales and money: sales and returns, the marketplaces'
> commissions, logistics and advertising spend read in; the cost price typed per product; profit per product and per marketplace»,
> and whose «How often it asks» says «every 30 minutes — orders, sales …; money rows once a day». Written 2026-12-02. It starts after
> the release of Plan 9 (0.0.15); its section «Today» is checked again on the day it starts. Part 2 is Plan 11
> (`.agents/plans/wyo-money-the-marketplaces-financial-reports-final-numbers-delivery-storage-fines-and-every-other-charge.md`), part 3
> is Plan 12 (`.agents/plans/wyo-advertising-spend-read-from-the-three-marketplaces-with-the-optional-ozon-advertising-key.md`).
>
> Research (each fact below is cited by its short name and section): **WSM** —
> `.agents/research/wildberries-sales-and-money-check-2026-12-02.md`; **OSM** — `.agents/research/ozon-sales-and-money-check-2026-12-02.md`;
> **YSM** — `.agents/research/yandex-market-sales-and-money-check-2026-12-02.md`. A gap of a research file is cited by its number in
> the file's list «Not documented» («WSM gap 4»).
>
> **Branch** `feat/sales-returns-cost-price-and-the-profit-page`. One plan = one branch = one squashed commit = one pull request. The
> commit is `feat:` — never `feat!:` and never a `BREAKING CHANGE:` footer: the plan only reads from the marketplaces and adds pages, and
> nothing a seller had changes. **One database migration**, the next free number at the start (0010 on the day of writing). Constitution:
> a new principle XIV «Sales and money», **MINOR**, the next free number at merge time.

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
  **the journal**, **the budget**, **a marketplace product**, **the catalogue** — as in Plans 2, 3 and 9.
- **A matched product** — the one product Plan 9's one matching rule (`internal/stock`, `Match`) makes of the marketplace products of
  every account: products that share a barcode are one product; a product without barcodes joins the product of its article. It has no
  number of its own: it is known by its barcodes and articles.
- **A sale** — units of a marketplace product that reached the buyer, as each marketplace says it: at Wildberries a row of its sales list
  whose `saleID` starts with `S` («`S**********` — продажа», WSM A); at Ozon a posting that reached the status `delivered`; at Яндекс
  Маркет an order of `getOrdersStats` in the status `DELIVERED` or `PARTIALLY_DELIVERED` (YSM A2), counted by its delivered units.
- **A return** — units a buyer gave back after receiving them: at Wildberries a row whose `saleID` starts with `R` («возврат (на склад
  WB)», WSM A); at Ozon an entry of `/v1/returns/list` of the type `ClientReturn` («клиентский возврат (после вручения)», OSM E); at
  Яндекс Маркет a return of `getReturns` of the type `RETURN` (YSM C1). An order the buyer refused before receiving it (Ozon's
  `Cancellation`, `FullReturn`, `PartialReturn`; Яндекс Маркет's `UNREDEEMED`, «невыкуп») never was a sale, so it takes nothing back; it
  is listed in its marketplace's words.
- **Revenue («выручка»)** — the price of the units sold as the marketplace gives it to the seller; **payout («выплата»)** — what the
  marketplace says it will pay the seller for them; **the marketplace's charges («удержания маркетплейса»)** — what the marketplace keeps,
  each kind in its own words where it names the kind.
- **Preliminary numbers («предварительно»)** — the money a marketplace shows for a sale soon after it (Wildberries' sales list, Ozon's
  `financial_data` of a posting, Яндекс Маркет's `getOrdersStats`). The marketplace may still change them, and they lack charges that come
  only in its financial reports (delivery at Wildberries and Ozon, storage, fines). **Final numbers** come from those reports and are
  Plan 11's work; in this plan every money number on «Прибыль» is preliminary and says so.
- **The cost price («себестоимость»)** — what one unit of goods cost the owner, typed by the owner for a matched product, with the day it
  starts on.
- **Profit («прибыль»)** — payout, minus the charges known, minus the cost price of the units sold, with returns taking their units
  back; **profit after tax («прибыль после налога»)** — profit minus the tax the owner's percentage gives (sections F and G).
- **Money** — always whole kopecks in the wyo server and its database (an integer, never a floating-point number), and a decimal text
  with two places («1234.50») in the wyo server's own API.

## The maintainer's request and answers — nothing is open

- 2026-11-17, register item 2: Stage 3 is «sales and returns, the marketplaces' commissions, logistics and advertising spend read in;
  the cost price typed per product; profit per product and per marketplace». 2026-11-29: wyo «only reads and analyzes»; the
  fulfilment centre's charges are dropped with the connection (register item 44).
- **2026-12-02, the answers to nine numbered questions** asked before this plan was written:
  1. Three plans by layer — this plan the sales, returns, prices, cost price and the preliminary profit page; Plan 11 the financial
     reports; Plan 12 advertising: «3».
  2. The cost price is typed once for a matched product (barcode, then article) and counts on every marketplace; each price has a day it
     starts on, so a new price changes profit from that day and leaves earlier days as they were: «yes».
  3. The cost price is typed, and also loaded from a spreadsheet (`.xlsx` or `.csv`) the owner downloads, fills and loads back; the
     file components are copied from the maintainer's other repository: «both».
  4. Profit is shown before and after tax, with one tax percentage set in «Настройки», of revenue or of profit: «with tax».
  5. The past is read back 12 months wherever the marketplace keeps it, when an account is added and once for each account after the
     update; «Заказы» stays at 90 days, and older sales show only on «Прибыль»: «12 months».
  6. Each order on «Заказы», in the list and in its details, shows what the buyer paid and what the marketplace says the seller will
     get (register item 20): «Yes».
  7. One page «Прибыль» with the tabs «По маркетплейсам», «По товарам» (where the cost price is typed) and «Продажи и возвраты» and a
     chosen period; «Прибыль» on the phone's strip in place of «Площадки», «Маркетплейсы» moving to «Ещё»; a card on «Обзор» with the
     last 30 days' sales and profit: «Agree».
  8. Ozon's advertising through a second, optional key (Plan 12): «Second key, optional, with explanation how to get it and what it is
     for».
  9. Ozon's newest Seller API file was saved by the maintainer on 2026-12-02 (`docs/marketplaces/ozon_swagger_dec_2_2026.json`); the
     table of Ozon's roles has no newer version than the PDF of 2026-11-18 (OSM, sources table, [ROLES]).
- 2026-11-17, still true: no real account — everything is built and tested against the fakes; the checks on real ones are listed in
  «After the release».

## Today (to be checked again on the day the plan starts)

- **The contract names the sales part and drives none of it:** `SalesRead Capability = "sales.read"` and `MoneyRead = "money.read"`
  are named «Stage 3 of the high-level plan: named, not supported by any adapter yet» (`internal/marketplace/contract.go:53-54`);
  `supportedNow` does not list them, so an adapter that claimed one would fail the contract suite.
- **No money is kept anywhere:** `orders` and `order_lines` have no price column (migrations 0002 and 0004); no adapter reads a price.
- **Wildberries:** the sales list `getV1SupplierSales` is already generated (`api/codegen/wildberries-reports.cfg.yaml`) and called by
  nothing; the token check reads the category «Статистика» (bit 5) and lists it among the categories a token may lack
  (`internal/marketplace/wildberries/token.go:38-55, 118-121`).
- **Ozon:** the FBO list is read for the last 30 days (`fboWindow`, `internal/marketplace/ozon/orders.go:21-23`) because what its
  `since` compares is not sourced (register item 31); `with.financial_data` is asked nowhere; `/v1/returns/list` and `/v4/posting/fbs/list`
  are not generated.
- **Яндекс Маркет:** `getOrdersStats`, `getReturns` and `getReturn` are not generated; the notifications other than the four order kinds
  are answered `200` and nothing of them is read (`internal/marketplace/yandex/notify.go:25-55`, register item 41).
- **The menu** (`src/lib/nav/nav-items-data.ts`): the phone's strip holds «Обзор» (1), «Заказы» (2), «Площадки» (3, the phone's label
  of «Маркетплейсы»), «Остатки» (4) and «Настройки» (5), and «Ещё».
- **The engine's jobs** (`internal/sync/engine.go:124-133`): `orders`, `orders.changes`, `warehouses`, `products`, `stock`,
  `key.check` and the journal's prune; `internal/testkit/synckit/synckit_test.go:84` lists them exactly.
- **Ozon's file:** `api/ozon/seller-api.json` is the copy of 2026-11-18 (sha256 `57f27f1a…`); the maintainer's copy of 2026-12-02 lies
  in `docs/marketplaces/ozon_swagger_dec_2_2026.json` (sha256 `3ef3bedb…`, 500 methods; OSM, «The official file of 2026-12-02»).
- **The component library** waits for `FilePicker` and `FileFormatButtons` (`docs/library-layout.md`, «What waits»; register item 8);
  wyo has no money formatter (`src/lib/i18n/format-number.ts` formats counts only).

## Stage 0 — Premises (before any code; each failure stops the stage and asks the maintainer)

1. `nproc` and `free -g` decide the test flow (`AGENTS.md`, "The test flow of every plan").
2. **Each marketplace's description is compared again on the day:** Wildberries' `12-reports.yaml` and `03-orders-fbs.yaml` with the live
   files (WSM 0.1); Яндекс Маркет's tree with the newest commit of `yandex-market-partner-api` (YSM, «Differences in the newest commit»).
   A difference in a method of sections B to D stops the stage and asks.
3. **Ozon's newest file goes in:** `git mv docs/marketplaces/ozon_swagger_dec_2_2026.json api/ozon/seller-api.json`; `api/ozon/README.md`
   gets the date and sha256 of the copy; the path in OSM's sources table is corrected; `pnpm generate` runs, and the generated code
   changes only in the nine methods OSM names (the three new marking methods are not generated). Ozon's notice «7 декабря 2026 года
   отключим параметр `total`» (`/v5/product/info/prices`) concerns a method this plan does not read.
4. **The generators read the methods of sections B to D**, each named by the architecture test of `internal/archtest/rules_test.go`:
   Ozon `PostingFbsList` (`/v4/posting/fbs/list`) and `returnsList` (`/v1/returns/list`); Яндекс Маркет `getOrdersStats`, `getReturns`,
   `getReturn`. Wildberries' `getV1SupplierSales` is already there. **No method that writes is generated** for sales, prices or returns
   (Яндекс Маркет's return decisions and Ozon's return actions among them).
5. **The spreadsheet libraries:** `read-excel-file` 9.3.10 and `write-excel-file` 4.1.1, the versions the maintainer's other repository
   pins. Both are MIT; their READMEs at those versions say «Read `.xlsx` files in a browser or Node.js» and «Write `.xlsx` files in a
   browser or Node.js», with the browser entry points `read-excel-file/browser` (`readSheet`) and `write-excel-file/browser`, which «uses
   Web Workers» (`node_modules/read-excel-file/README.md` lines 6, 19-33; `node_modules/write-excel-file/README.md` lines 3, 14-16, 173-175,
   read 2026-12-02). A browser test proves the worker is bundled into the wyo interface and fetched only from the wyo server (rule R3).

## A. The contract: `sales.read`, `sales.named`, prices of order lines

1. **`sales.read`** gives an account's sales and returns changed since a mark, and, for the history, those of a window of days. Each record
   carries: the marketplace's own number of the record (Wildberries `saleID`; Ozon the posting number with the product's `sku`, or the
   return's `id`; Яндекс Маркет the order number with the `shopSku`, or the return's `id`); whether it is a sale, a return or a refusal
   before receipt; the order's number when the marketplace gives it; the marketplace product's numbers as the marketplace gives them
   (Wildberries `nmId`, `barcode`, `techSize`; Ozon `sku`; Яндекс Маркет `shopSku`, `marketSku`); the units; the moment; the revenue, the
   payout and each charge in the marketplace's own words — **each only when the marketplace gives it, never worked out from the others**;
   the currency; the marketplace's own status words; and whether it is a test order. Money comes as whole kopecks from one function of
   `internal/adapterkit` that reads a decimal number or text without a floating-point step.
2. **`sales.named`** reads the returns a notification names (Яндекс Маркет, section D).
3. **Order lines gain prices** where a reading already made gives them: «Цена для покупателя» and «Ваша цена», each per unit and each only
   when given (section E).
4. Both parts go into `supportedNow`; the one contract suite (`RunAdapterContract`) gains their cases for the three adapters: a sale, a
   return, a refusal before receipt, a record changed twice (written once, then changed), a record of a test order, an amount absent from
   the answer kept empty.

## B. Wildberries

- **Sales and returns:** `GET statistics-api.wildberries.ru/api/v1/supplier/sales` (WSM A), every 30 minutes, from the mark
  `lastChangeDate` of the last row read; a page holds up to about 80 000 rows, and the next page starts at the last row's `lastChangeDate`
  until the answer is `[]`. **One request a minute** (WSM A, the limit of a Personal token), its own limit group. One row is one unit:
  «1 строка = 1 заказ = 1 сборочное задание = 1 единица товара» (WSM A).
- **The money of a row:** revenue `priceWithDisc` («Цена со скидкой продавца … от которой рассчитывается сумма к перечислению продавцу
  forPay»), payout `forPay` («К перечислению продавцу»); the difference is shown as «Удержано Wildberries» with «?» that says it is the
  price minus the payout as Wildberries' quick list gives them. Wildberries warns that `forPay` and `priceWithDisc` «рассчитываются по
  упрощённой логике» and «могут временно иметь значение 0 … актуализируются в течение 24 часов» (WSM A): **a row whose `forPay` or
  `priceWithDisc` is 0 keeps that amount empty**, shows «Wildberries ещё не прислал сумму», and is read again with its next change.
  `finishedPrice` is kept as the buyer's price. A row carries no commission, delivery or charge (WSM A), so Wildberries' delivery and
  storage are not in this plan's profit.
- **A return row (`R`):** the signs of its amounts are not documented (WSM gap 4). The cautious rule: a return takes back its unit and the
  absolute values of its `priceWithDisc` and `forPay`, whatever their sign, because a return reverses a sale; «After the release» checks the
  sign.
- **The product:** the row has no `chrtId`; the catalogue product is found by `barcode`, then by `nmId` with `techSize` (WSM A).
- **History:** Wildberries keeps 90 days («Информация о заказе хранится 90 дней с момента оформления», WSM A), so the first reading starts
  90 days back. The 12 months of question 5 come for Wildberries from its weekly financial reports in Plan 11.
- **The token:** «Статистика» opens the method (WSM H). A token without it is still accepted, as today; the account's card says «Без
  категории «Статистика» wyo не видит продажи и возвраты Wildberries и заказы с её складов — добавьте эту категорию токену в кабинете
  Wildberries». A test token reads nothing here, because Wildberries gives these methods no sandbox («Тестовый токен работает только с
  песочницей», WSM H): its card says «Тестовый токен не показывает продажи: у Wildberries для них нет тестового режима».

## C. Ozon

- **The prices of a posting:** the readings already made ask `with.financial_data: true` — `/v3/posting/fbs/get` (FBS) and
  `/v3/posting/fbo/list` (FBO) — and keep for each product `price` («Цена товара с учётом акций, кроме акций за счёт Ozon»), `old_price`,
  `customer_price` where given, the commission (`commission_amount` or `commission.amount`) and `payout` («Выплата продавцу») (OSM C). No
  new request is made for them. Whether these amounts are per unit or per line is not documented (OSM gap 9); the cautious reading is per
  unit, because `old_price` is the price «На карточке товара отображается зачёркнутой», and «After the release» checks it.
- **Sales:** a posting becomes a sale when a reading first sees `delivered`. Ozon's lists give no date of delivery to the buyer (only
  `fact_delivery_date` «Дата фактической передачи отправления в доставку», `/v3/posting/fbs/get`, read 2026-12-02), so the sale is dated by
  the day wyo first read `delivered`; a posting first read by the history reading is dated by its `in_process_at`. Plan 11's accruals give
  Ozon's own date and replace it.
- **FBO postings older than 30 days (register item 31):** once a day the sales reading reads the FBO postings of the last 90 days with
  `financial_data`, one page of up to 100 after another. Whatever `since` compares — the creation or the last change — every posting created
  or changed in those 90 days is read again, so a posting delivered or cancelled after its 30th day gets its state on «Заказы» and its sale
  on «Прибыль». An FBO order older than 90 days whose state is not final shows in its details: «Ozon больше не сообщает wyo состояние этого
  заказа: wyo читает заказы FBO за последние 90 дней, а этот заказ старше». Ozon's only stated limit is a period of at most a year
  (`PERIOD_IS_TOO_LONG`, OSM C).
- **Returns:** `/v1/returns/list` every 30 minutes, filtered by `visual_status_change_moment` from the mark (only one of the three date
  filters may be used, «иначе вернётся ошибка»), `limit` 500, `last_id` (OSM E). Each return keeps its `type`, `product` (`sku`, `quantity`,
  `price`, `price_without_commission`, `commission`), `visual.status` in Ozon's words and its `posting_number`. Only `ClientReturn` takes
  units back (terms).
- **History:** 12 months of FBS postings by `/v4/posting/fbs/list` (`filter.since`, `filter.to`, «не больше одного года», `limit` 1–100,
  `cursor`) and of FBO postings by `/v3/posting/fbo/list`, one calendar month a window, and 12 months of returns by
  `logistic_return_date`, one month a window; each window's end is kept as the history's mark, so a stopped reading goes on from it.
- **The key:** Ozon's method list of the key (`/v1/roles`, Plan 5's rule «Метод разрешён, если…») decides each reading; a method the key
  lacks is a note on the account's card naming what will not be shown, never a refusal of the key. Which role opens `/v1/returns/list` and
  `/v4/posting/fbs/list` is not in Ozon's table of roles (OSM H, gap 7).
- Ozon's 50 requests a second for one Client ID applies; no method states a limit of its own (OSM, «General»).

## D. Яндекс Маркет

- **Sales with their prices and fees:** `getOrdersStats` (`POST /v2/campaigns/{campaignId}/stats/orders`) of each shop, every 30 minutes, by
  `updateFrom`/`updateTo` from the mark («за который были изменения в заказе (например, статуса или информации о платежах)»), 200 orders a
  page, 10 000 requests an hour; «Информация по созданным или обновленным заказам может появиться с задержкой до 40 минут» (YSM A2).
  - Revenue: the sum of an item's `prices[]` of the types `BUYER`, `CASHBACK` and `MARKETPLACE` — what the buyer paid, what Яндекс Плюс
    points paid and what Яндекс Маркет's coupons paid (YSM A2); that the three make the seller's price is an inference (YSM gap 17), so the
    «?» names the three parts.
  - Charges: every `commissions[]` element as `type` and `actual`, each shown in Яндекс Маркет's words of YSM A2's table («размещение товара
    на Маркете», «доставка покупателю (FBY, FBS)», «прием платежа покупателя» …). Payout: revenue minus the charges, marked as worked out
    by wyo, because `getOrdersStats` gives no payout (its `payments[]` are the buyer's money, YSM A2).
  - The pseudo-item «`offerName` со значением `Доставка`» is not a product and is never counted as one (YSM A2).
  - Units: an item's `count`; the delivered units of a `PARTIALLY_DELIVERED` order from `items[].details[]` (`itemStatus`, `itemCount`).
  - The sale's moment: `statusUpdateDate` of the order in `DELIVERED` or `PARTIALLY_DELIVERED`.
  - A test order: `fake` is kept, and the sale is counted in no total (constitution X, `TestATestOrderIsCountedInNoTotal`).
- **Returns:** `getReturns` (`GET /v2/campaigns/{campaignId}/returns`) every 30 minutes by `fromDate` from the mark («по дате
  обновления»), 100 a page, 5 000 requests an hour; `getReturn` for one return (7 000 an hour) (YSM C1). A return of the type `RETURN` takes
  back its items' units once its `refundStatus` is `REFUNDED` («деньги возвращены»), `REFUNDED_WITH_BONUSES` or `REFUNDED_BY_SHOP`, the
  statuses that say the money went back; until then it is listed in Яндекс Маркет's words and counted nowhere. Its `amount` («Сумма
  возврата») is shown; the units' price comes from the order by `orderId` and `shopSku`, because a return carries no unit price (YSM C1).
- **The notifications about returns (register item 41):** `ORDER_RETURN_CREATED` and `ORDER_RETURN_STATUS_UPDATED` are read — only
  `campaignId`, `orderId` and `returnId` of their bodies (YSM C2) — stored before they are answered, and the return they name is read at
  once by `getReturn` (`sales.named`), through the one store-then-kick of `internal/notify`. Their bodies carry no money (YSM C2). The other
  kinds stay answered `200` and unread.
- **History:** 12 months by `dateFrom`/`dateTo` («когда заказ был сформирован») one calendar month a window, and returns by
  `fromDate`/`toDate` one month a window. No lower bound and no maximum span is written (YSM gap 3): a window Яндекс Маркет refuses ends the
  history at that window, and the account's card says so in Яндекс Маркет's own words.
- **The key:** the level «Просмотр информации о заказах» (`inventory-and-order-processing:read-only`), which wyo already requires, opens
  all three methods (YSM G). No new note.

## E. Prices on «Заказы» (register item 20)

- **Each order line shows «Цена для покупателя» and «Ваша цена»** — per unit, from the readings already made: Wildberries' FBS new orders
  `finalPrice` («Сумма к оплате покупателем … с учетом всех скидок») and `salePrice` («Цена продавца … с учётом скидки продавца»), in
  kopecks; Wildberries' FBO orders `finishedPrice` and `priceWithDisc` (WSM B); Ozon's `customer_price` and `price` (section C); Яндекс
  Маркет's `getBusinessOrders` `items[].prices`: `payment` and `cashback` together are what the buyer paid for all units, «Если в заказе
  несколько единиц товаров, в параметрах возвращается суммарное значение» (YSM A1), so wyo divides by the count and says so in the «?».
  An amount a marketplace does not give is «—».
- **The order shows «Вам перечислят»** once its sale is read (sections B to D), marked «предварительно» with the same «?» as on «Прибыль»;
  before the sale: «Появится, когда заказ будет продан». Each price has «?» in the marketplace's own words.
- **Orders older than 90 days** (register item 20's last part) stay off «Заказы» — the maintainer's answer to question 5 — and their sales
  show on «Прибыль».

## F. The cost price

- **One price per matched product, with the day it starts on.** The owner types the price of one unit and «Действует с» (today by default).
  The price is kept against every barcode of the matched product (against its article when it has no barcode), so a marketplace product
  that later joins it by a shared barcode gets the price at once, by the same one matching rule. **The first price of a product also
  counts for every sale before its day**, because there was no earlier price; each later price counts from its day.
- **When two matched products merge** (a new barcode joins them) and their prices differ, the product shows «Разная себестоимость» with both
  prices, counts as a product without a cost price, and says why and asks the owner to type one (section G).
- **From a file** (the maintainer, question 3: «both»): on «По товарам», «Себестоимость из файла» offers «Скачать Excel» and «Скачать CSV» —
  a file of every matched product with «Артикул», «Название», «Штрихкоды», «Маркетплейсы», «Себестоимость, ₽», «Действует с», written in
  the browser from `GET /api/v1/cost-prices` — and «Загрузить файл» (`FilePicker`). The browser reads the file and sends its rows to the wyo
  server as JSON (constitution V: every write is a JSON call); the wyo server finds each row's product by the one matching rule (the row's
  barcodes, else its article), checks the price and the day, saves every valid row and answers each refused row with its number and reason:
  «Строка 14: товар со штрихкодом 4601234567890 не найден ни на одном маркетплейсе», «Строка 20: себестоимость не число», «Строка 31:
  штрихкоды строки относятся к двум разным товарам». Loading the same file again changes nothing. Limits: 5 MB, 10 000 rows, 25 MB
  unpacked (the copied guard against an `.xlsx` that unpacks to far more than its size).
- **The tax** (question 4): «Настройки» gains the section «Налог»: «Ставка налога, %» (0 to 100, two decimal places; empty — no tax is
  counted) and «С чего считается налог»: «С выручки» or «С прибыли». **The tax is counted once for the whole business in a period**, because
  a business pays one tax: of revenue — the percentage of all revenue; of profit — the percentage of all profit when it is above zero, and
  0 otherwise. Each marketplace and each product shows its share of that tax, in proportion to its revenue (or to its profit above zero),
  so the shares add up to the whole. wyo names no tax system and gives no tax advice, because no official source of tax law was read for
  this plan: the «?» says «Выберите, с чего считается ваш налог. Если не уверены, спросите вашего бухгалтера: wyo только умножает выбранную
  сумму на вашу ставку».

## G. Profit, and how each number is counted

- **One function** (`internal/profit`, new; names no marketplace) counts a period, in the installation's time zone (the one the readings
  use), for each account and marketplace, for each matched product and for the whole business: units sold, units returned, revenue, payout,
  the charges known by kind, the cost (units × the cost price on the sale's day; a return takes back its units at the price of its sale's
  day), profit, the tax share and profit after tax, and two flags — **preliminary** (any amount from a quick reading: every amount in this
  plan) and **without cost price** (the number of products sold without one).
- **Profit is not shown when a cost price is missing — and the screen always says why** (the maintainer, 2026-12-02: «You must explain
  why прибыль не посчитана, so the user knew why»). A profit that counts a missing cost price as 0 is larger than the real one and would
  mislead, so wyo does not count it, and wherever profit is missing the reason and the way to fix it stand right there, in full, never
  behind a «?» only (`ProfitNotCounted`, one component for every place):
  - a marketplace's card or the whole business's: «Прибыль не посчитана: у 12 проданных товаров нет себестоимости. Без неё wyo пришлось бы
    считать эти товары бесплатными, и прибыль вышла бы больше настоящей. Укажите себестоимость — прибыль появится сразу», with the link
    «Показать товары без себестоимости» to «По товарам» filtered to them; the card still shows «Выплата минус удержания»;
  - a product's row: «Не посчитана» in place of profit and, under it, «Нет себестоимости — укажите её», which opens the row's
    `CostPriceForm`;
  - a product whose barcodes joined two products with different prices (section F): «Не посчитана: у товара две разные
    себестоимости — 300 ₽ и 320 ₽. Так бывает, когда товары с разных маркетплейсов оказались одним товаром по общему штрихкоду. Укажите
    одну»;
  - the card on «Обзор», shorter but with its reason: «Прибыль не посчитана: у 12 проданных товаров нет себестоимости, а без неё прибыль
    вышла бы больше настоящей», with the link «Указать себестоимость».
- **What is counted, per marketplace, in this plan** — shown on each marketplace's card as «Что учтено» (`FactList`), so the owner sees why
  a preliminary profit is larger than the final one: Wildberries — the price and the payout of the quick list, no delivery, storage or
  fines; Ozon — the price, the commission and the payout of each posting, no delivery, storage or other services (the posting's services
  were removed from the posting lists on 11 April 2025, «Удалили устаревшие параметры», OSM C); Яндекс Маркет — the price and every fee of
  each order, no storage, subscriptions or fines (YSM F).
- **A test order** is counted in no total; **an amount in another currency** than the rouble is shown in its currency and left out of every
  total, and the note under the total says why: «Не вошло в итоги: 2 продажи в тенге. Маркетплейс не сообщает курс, по которому их
  пересчитать в рубли» (WSM B.3 `currencyCode`; YSM A1 «Все суммы указаны в валюте магазина»).

## H. How often, and the budget

| What | How often | Source of the period |
| --- | --- | --- |
| Sales and returns, all three marketplaces | every 30 minutes | the high-level plan; Wildberries refreshes its list every 30 minutes (WSM A) |
| Ozon's FBO postings of the last 90 days | once a day | this plan (register item 31) |
| Яндекс Маркет's notified returns | at once | register item 41 |
| History of 12 months (90 days at Wildberries) | once per account, a window at a time within the budget, after the update and when an account is added | the maintainer's answer to question 5 |
| «Обновить» on «Прибыль» | at most once in 5 minutes | the high-level plan |

Every timer is spread by a few random seconds (rule R5). The engine gains one job, **`sales`** (the 30-minute reading, the daily Ozon
reading and the history windows): `internal/testkit/synckit/synckit_test.go`, which lists the engine's jobs exactly, gains it. The hour
tests of rule R5 are widened: `TestAnHourAtFullLoadNeverExceedsWildberriesBudget` with the sales list at one request a minute beside
the orders; `TestAnHourOfReadingsOf500OzonPostingsNeverExceedsOzonsLimit` with the returns and a history window running;
`TestAnHourAtFullLoadOf500YandexMarketOrdersNeverExceedsItsLimits` with `getOrdersStats` (10 000 an hour), `getReturns` (5 000 an hour)
and the notified returns. A reading that changed nothing writes nothing but its record (constitution XI).

## I. The owner's view and the instructions

- **«Прибыль»** — a new menu item after «Остатки»; on the phone's strip it is tab 3 in place of «Площадки», and «Маркетплейсы» moves to
  «Ещё» (question 7). Its intro: «Здесь видно, сколько вы продали, сколько маркетплейсы вам перечислят и сколько вы заработали после
  себестоимости товара и налога. wyo только читает продажи у маркетплейсов и ничего у них не меняет». At the top: the period
  (`PeriodPicker`: «Вчера», «7 дней», «30 дней», «Этот месяц», «Прошлый месяц», «Свой период» with `DateRangeFields`) and «Обновить»
  (`RefreshButton`).
- **Tab «По маркетплейсам»** (`ProfitTotals`): one card per marketplace and one for the whole business: «Продано», «Возвращено», «Выручка»,
  «Удержано маркетплейсом» (the kinds in its words), «Выплата», «Себестоимость», «Прибыль», «Налог», «Прибыль после налога», each through
  `MoneyAmount`; «Что учтено» (section G); the mark «Предварительно» with «?»: «Так маркетплейс показывает продажу сразу после неё. Позже он
  уточняет суммы в своём финансовом отчёте и добавляет расходы, которых здесь нет: доставку, хранение, штрафы. Поэтому прибыль здесь может
  быть больше настоящей. Например, если Wildberries показал выплату 1 000 ₽, а потом удержал 120 ₽ за доставку, настоящая выплата — 880 ₽».
- **Tab «По товарам»** (`ProfitProductTable`): one row per matched product sold in the period (filter «Все товары» shows the whole
  catalogue, filter «Без себестоимости» the ones without), named by `ProductCell`; «Продано», «Возвращено», «Выручка», «Выплата»,
  «Себестоимость», «Прибыль», «Прибыль после налога». A row opens `RowDetailsPanel` with each marketplace's numbers, the cost price form
  (`CostPriceForm`: «Себестоимость одной единицы товара, ₽», «Действует с») and the list of earlier prices (`CostPriceHistory`). The «?» of
  «Себестоимость»: «Сколько вам стоила одна единица этого товара: закупка, доставка до вас, упаковка — всё, что вы платите до отправки
  маркетплейсу. wyo умножает её на число проданных единиц. Например, при себестоимости 300 ₽ и 4 проданных единицах себестоимость продаж —
  1 200 ₽». The «?» of «Действует с»: «С этого дня wyo считает прибыль по новой цене; продажи до этого дня остаются по прежней. Первая цена
  товара действует и для всех продаж до неё, потому что более ранней цены нет». The section «Себестоимость из файла» (`CostPriceFile`,
  closed on arrival) with the steps: download, fill the column «Себестоимость, ₽» (and «Действует с», or leave it empty for today), load,
  read the answer.
- **Tab «Продажи и возвраты»** (`SalesTable`): every sale, return and refusal before receipt of the period, newest first: the moment, the
  marketplace and account, `ProductCell`, the units, the kind («Продажа», «Возврат», «Отказ до получения»), the marketplace's status words,
  «Выручка», «Выплата», each through `MoneyAmount`; search by article, name, barcode or order number; `Pagination`; a row opens
  `RowDetailsPanel` with every amount and status in the marketplace's own words and the link to the order.
- **«Заказы»** — the prices of section E in `OrderLines` and `OrderDetails` (`OrderPrices`).
- **«Обзор»** — a card «Продажи за 30 дней» (`SalesOverviewCard`): units sold, revenue, profit — or «Прибыль не посчитана» with its reason
  and link, as in section G —, the mark «предварительно», a link to «Прибыль».
- **«Настройки»** — the section «Налог» (`TaxSection`, a superform with zod).
- **«Маркетплейсы»** — the account's card gains a line «Продажи» with the notes of sections B to D.
- **Empty states that teach:** no account; an account whose sales were not read yet — «Ещё не прочитано: wyo читает продажи раз в 30 минут,
  или нажмите «Обновить»»; a period without sales; the history still being read — «wyo читает продажи за прошлые месяцы: прочитаны месяцы до
  мая 2026 года. Это займёт несколько часов, потому что маркетплейсы разрешают читать понемногу».
- **`README.md`** gains a section «Прибыль» after «Остатки»: what each number means in each marketplace's words; what «предварительно» means
  and what is not counted yet; why profit may show «Прибыль не посчитана» and how to make it appear (every reason of section G); the cost
  price — typing it, its start day, the file step by step with an example row; the tax setting; how
  far back each marketplace is read and why; what each key needs (Wildberries «Статистика»; Ozon — the methods its key's list must hold;
  Яндекс Маркет — nothing new). Sections «Заказы» (the prices), «Подключение Wildberries» (the category «Статистика» for sales),
  «Подключение Ozon», «Подключение Яндекс Маркета» (the return notifications) and «Настройки» are corrected. `docs/wildberries.md`,
  `docs/ozon.md`, `docs/yandex.md` gain each method with its period and limit; `docs/library-layout.md` moves `FilePicker` and
  `FileFormatButtons` to the library and lists the money and file helpers.
- **The constitution (MINOR):** a new principle **XIV «Sales and money»**: sales, returns and money are read from every marketplace and
  shown, never written; money is whole kopecks, never a floating-point number; an amount the marketplace does not give is empty and never
  worked out (a difference wyo works out, such as Яндекс Маркет's payout, is marked as wyo's); a preliminary amount is marked until a final
  one replaces it; profit is shown only with a cost price for every unit sold, and **a number wyo does not count says on the screen, where
  the number would stand, why it is not counted and what the owner can do**; one cost price per matched product with its start day; one
  profit function; a test order is counted in no total; the tests named.

## J. Rules R3, R4 and R5, proven here

- **R3, alone:** a made-up day of readings reaches only the fakes of the accounts' marketplaces
  (`TestAMadeUpDayReachesOnlyTheMarketplacesOfTheAccounts` widened); `TestNoSaleOrReturnIsWrittenToAnyMarketplace`: the fakes' call logs
  hold no writing method; the architecture test `TestNoWritingMethodOfSalesOrReturnsIsGeneratedInThisRepository`; the browser test of
  outside requests covers the file worker.
- **R4, the keys stay:** the canary test is widened to every new reading and to the notified returns.
- **R5, the limits:** section H's hour tests.

## K. Data, code, tests

**Data — one migration, `<next>_sales_cost_prices`:**
- `sales` (the account, the record's own number — unique per account —, the kind, the order's number, the marketplace product's numbers,
  the units, the moment and the day, revenue, payout and charges in kopecks — each empty when not given —, the currency, preliminary or
  final, the marketplace's status words, test, when read);
- `sale_charges` (the sale, the marketplace's kind in its own words, the amount in kopecks);
- `cost_prices` (the key's kind — barcode or article —, the key, the day it starts on, the price in kopecks, typed or loaded, when);
- `order_lines` gains `buyer_price` and `seller_price` in kopecks and `currency`, each empty when not given;
- the readings' marks and the history's windows in `sync_marks`; the tax in the settings group `tax`.
The upgrade test runs from the database snapshot of the last release before this plan (0.0.15), written first if `internal/store/testdata/`
lacks it, as Plans 5 and 7 did.

**The wyo server's own API** (`api/wyo.yaml`): `GET /api/v1/profit` (the period's totals per marketplace and for the business), `GET
/api/v1/profit/products` (period, search, filter, cursor), `GET /api/v1/sales` (period, kind, search, cursor), `GET /api/v1/cost-prices`
(every matched product with its prices, cursor), `PUT /api/v1/cost-prices` (one product's price and day), `POST /api/v1/cost-prices/import`
(the file's rows; an answer per refused row), `GET /api/v1/overview/sales`, `POST /api/v1/sales/refresh` (the answer names when it may be
asked again); `GET`/`PUT /api/v1/settings/tax`. A change to `api/wyo.yaml` regenerates `internal/httpapi/gen/server.gen.go`; a line of it
that looks like a key to the secret scan is allowed in `.gitleaks.toml` by its exact value, as Plan 9 did.

**Code — where things live:** `internal/marketplace` (the parts of section A), `internal/marketplace/wildberries`, `…/ozon`, `…/yandex`
(each its readings), `internal/adapterkit` (the one kopecks function), `internal/sales` (new: the jobs and the store's queries; names no
marketplace), `internal/profit` (new: the one profit function and the tax), `internal/notify` (the notified returns), the fakes
`internal/fakes/wildberries`, `…/ozon`, `…/yandex` (the sales, postings with `financial_data`, returns and notification routes, with control
calls that sell, return and refuse a unit), the interface's `src/lib/components/profit/`, `src/lib/money/`, `src/lib/files/` and the route
`src/routes/(app)/profit/`.

**Components created** (each once, with its test file in every state): `ProfitTotals` (a marketplace's or the business's card),
`ProfitProductTable`, `SalesTable`, `MoneyAmount` (one amount: formatted, «—» when empty, the mark «предварительно», another currency),
`PeriodPicker`, `CostPriceForm`, `CostPriceHistory`, `CostPriceFile`, `OrderPrices`, `SalesOverviewCard`, `TaxSection`,
`ProfitNotCounted` (profit that is not counted: the reason, how many products, the link that fixes it). **Copied from the
maintainer's other repository** with their tests (`docs/library-layout.md`, «How a piece is added»): `FilePicker`, `FileFormatButtons` —
which gains one named change, a choice handler beside its links, because the file is written in the browser —, the money helpers
(`format.ts`, `round.ts`, `types.ts` → `src/lib/money/`), the CSV writer and reader (`csv.ts`, `csv-parse.ts`), the spreadsheet writer, the
guard of an `.xlsx`'s unpacked size and the import limits (→ `src/lib/files/`, on the browser entry points of the two libraries).
**Components reused:** `ProductCell`, `OrderLines`, `OrderDetails`, `RefreshButton`, `DataList`, `ColumnHeading`, `ColumnLegend`,
`Pagination`, `RowDetailsPanel`, `PageHeading`, `HeadingWithHelp`, `HelpTooltip`, `StatusBadge`, `NoteBox`, `EmptyState`, `FactList`,
`Tabs`, `DateRangeFields`, `SelectBox`, `FilterSection`, `Field`, `NumberField`, `SectionForm`, `CollapsibleSection`, `SettingsSection`,
`Stack`, `MarketplaceMark`, `AccountCard`; in Go the one caller, the one budget, the one journal, the one contract suite, Plan 9's one
matching rule, the one store-then-kick of notifications.

**Tests** (written before the code they check, failing first):

- **Go, each adapter against its fake:** every page of each reading and its mark; a sale, a return and a refusal; an amount 0 or absent kept
  empty (Wildberries' 24-hour fill); a return's amounts taken back whatever their sign; Ozon's `financial_data` per unit; the daily FBO
  reading that finds a posting delivered on its 40th day; Яндекс Маркет's pseudo-item «Доставка» left out, a partly delivered order, a
  return counted only after `REFUNDED`, a notified return read at once; each history window and a refused window; each missing category,
  method or level giving its note and nothing else; each documented refusal in the marketplace's words; the contract suite's new cases for
  the three adapters.
- **Go, money and profit:** the kopecks function (texts, numbers, more than two decimal places refused, no floating-point step); the one
  profit function's table test — sales and returns across a price change, the first price counting backwards, a product without a cost
  price, merged products with different prices, a test order, another currency, the tax of revenue and of profit with shares that add up and
  a loss that makes the tax 0; the import of rows (found by barcode, by article, not found, two products, not a number, the same file
  twice).
- **Go, store:** `TestATestOrderIsCountedInNoTotal` covers every new counting query; the upgrade test.
- **The tests of section J; the hour tests of section H.** `internal/exchange/ozon_alone_test.go`, which lists the Ozon calls allowed, gains
  `/v4/posting/fbs/list` and `/v1/returns/list`. **Every new Go file has at least 84 % of its statements tested** (the gate's floor per
  file): the error paths of each reading — a refusal, a broken answer, a stopped history window, a failed write — are planned as test cases
  from the start, not added after the gate fails.
- **Interface unit tests:** each new and copied component once in every state; the page only for what it adds; the policy tests green, the
  marketplace-name policy among them; `readme-policy`. A list declared `as const` in a test fails the Mac gate's type check
  (`svelte-check`): test data is typed with an interface instead.
- **Browser tests** (the built wyo server in test mode with the fakes, each worker with its own data): «Прибыль» with sales of the three
  marketplaces; a cost price typed and the profit changing; a price with a later start day; the file downloaded, filled and loaded with a
  refused row; the tax set and profit after tax; a product without a cost price and «Прибыль не посчитана» with its reason, its link
  followed and the profit appearing once the price is typed; two prices of one product and their reason; «Продажи и возвраты» with a
  return; an order's prices on «Заказы»; the card on «Обзор»; «Прибыль» on the phone's strip and «Маркетплейсы» in «Ещё»; every new state
  in `e2e/support/screens.ts` and swept at 390 × 844 and the wider widths.

## Stages, smoke test, gate

1. Stage 0, the premises. 2. The migration. 3. The contract's parts and the contract suite. 4. The generated readings and the fakes' routes. 5.
   The Wildberries, Ozon and Яндекс Маркет readings and the notified returns. 6. The prices on «Заказы». 7. The cost price and the tax. 8.
   The profit function. 9. The wyo server's own API. 10. The copied components and helpers. 11. The page «Прибыль», the card on «Обзор», the
   menu. 12. The tests of section J and the hour tests. 13. The README, `docs/`, the help texts, the constitution. 14. The smoke test, then
   the gate.

- A progress checklist naming each stage's work is printed after every stage.
- **Smoke test** (the `smoke-testing` skill; locally, the built wyo server with the fakes): one account of each marketplace; sell and return
  a unit in each fake and see it on «Прибыль» after «Обновить»; type a cost price and load a file; set the tax; an order's prices on
  «Заказы»; the card on «Обзор»; a Wildberries token without «Статистика» and its note; every page at a computer's width and at 390 × 844
  with screenshots; the console, the raw-key check and the outside-request check after every screen; the fakes' call logs hold no writing
  method.
- **Gate:** the test flow of `AGENTS.md`: focused runs first (the changed Go packages with `pnpm go:test <package>`, one interface test file
  with `pnpm test:headless <file>`, one browser file with `pnpm test:e2e e2e/specs/<file>.spec.ts`, at most 2–3 files at a time); then `pnpm
  remote:gate` on the Mac mini once for the committed HEAD; a failure is fixed with focused runs and the gate runs again; then the smoke
  test. **Before the push**, `gitleaks detect --redact --config .gitleaks.toml --log-opts origin/main..HEAD`, because the Mac gate does not
  scan for secrets; then the check of rule R1; squash; push; the pull request; the merge by the agent when the run's own conclusion is
  `success`; the release run watched to its end; `main` pulled; the report, with «Found while implementing». At the merge the register is
  updated as «Not in this plan» and «After the release» say.

## After the release — the checks with the first real accounts (register item 46)

Only reading calls, so safe on a working shop: the signs of a Wildberries return row's amounts (WSM gap 4) and how long `forPay` stays 0
(gap 13); whether Ozon's `financial_data` amounts are per unit or per line and when they are final (OSM gap 9); which role opens
`/v1/returns/list` and `/v4/posting/fbs/list` (gap 7) and how far back the returns list reads (gap 11); how far back and how wide a window
`getOrdersStats` and `getReturns` accept (YSM gap 3), whether `getOrdersStats` returns test orders (gap 4), whether `BUYER`, `CASHBACK` and
`MARKETPLACE` make the seller's price (gap 17); the real limit headers against the budget.

## Not in this plan (each goes to the register at the merge, with its reason)

- **The financial reports** — final amounts, Wildberries' and Ozon's delivery, storage, fines and every other charge, Wildberries' sales
  older than 90 days: Plan 11.
- **Advertising spend** and the second Ozon key: Plan 12.
- **The marketplaces' rate lists** (Wildberries' `10-rates.yaml`, Ozon's `commissions` of a product, Яндекс Маркет's `getGoodsStats` and
  `calculateTariffs`): profit counts what a marketplace actually charged, and the rates only estimate it (WSM D, OSM D, YSM D).
- **Яндекс Маркет's cancellation requests, reviews and chats** (the rest of register item 41): cancellation requests are DBS's (register
  item 19); reviews and chats were not asked for.
- **A new register item 46, «The checks of Plan 10 on the first real accounts»,** holds «After the release».

## Rules for every AI agent implementing this plan

1. Follow `~/.agents/AGENTS.md` and `AGENTS.md`; read `.specify/memory/constitution.md` and `.agents/backlog.md` before the first edit.
2. Use `go-testing`, `sveltekit-testing` and `smoke-testing`; tests first, failing first; never change what a test checks to make it pass —
   the existing tests stay as they are, and the two tests that list the engine's jobs and Ozon's calls exactly gain the new names in the
   same change that adds them.
3. `pnpm` and the scripts of `package.json` only; no command over 2 minutes except a run in GitHub Actions; heavy checks only by the main
   agent; at most 3 subagents, each told these rules.
4. ONE new migration; no applied migration edited; no key and no buyer datum in a log, a journal row, an answer or an error.
5. Everything is a component and is reused: one caller, one budget, one journal, one contract suite, one matching rule, one profit function,
   one kopecks function, one amount component; a piece the library lacks is copied from the maintainer's other repository, never invented;
   search before writing; the components section K names are created once. Every subagent prompt repeats this rule.
6. Nothing marketplace-specific outside `internal/marketplace/<code>`, its fake and the message keys `marketplace.<code>.*`; no fulfilment
   product named anywhere (rule R1) — the check before every push.
7. **Nothing is written to a marketplace, ever**: no return decided, no price changed.
8. No test, no development run and no pipeline run calls a real marketplace. A fact about a marketplace is written only from its official
   documents (WSM, OSM, YSM), with the address and the date; a gap is marked "not sourced", gets the cautious choice, and goes to «After the
   release». The marketplaces' description files are never edited.
9. An issue found on the way is fixed in this plan at once, or goes to the register with its reason when it cannot be; the report lists
   every finding under «Found while implementing».
10. Every visible text is a key of `messages/ru.json`, written by the help-text rules; a marketplace's words are shown as it gives them
    beside wyo's sentence; no sentence in Go. Name the program every time. Code is written mobile-first (390 × 844 first).
11. One branch, one commit, no `!` and no `BREAKING CHANGE:` without the maintainer's yes; a progress checklist after each stage; the final
    report starts with Done / Not Done.

## Estimate (inference, not a sourced fact)

Two contract parts in three adapters, five generated reading methods, three tables and three columns, nine addresses of the wyo server's own
API, one page of three tabs with eleven new components and two copied ones, the copied money and file helpers. The profit function's table
test and the three widened hour tests are the largest test work.
