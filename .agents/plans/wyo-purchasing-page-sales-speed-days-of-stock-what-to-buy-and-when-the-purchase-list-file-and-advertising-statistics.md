# «Закупка»: how fast each product sells, how many days its stock lasts, what to buy and by which day, the purchase list as a file — and the advertising statistics the readings already bring

> **Plan 13** of the marketplace connector (product name **wyo**), repository `https://github.com/prankyman/wyo` (`~/projects/wyo`; paths
> without a prefix are from its root). **Part 1 of 2 of Stage 4** of the high-level plan `.agents/plans/Marketplace_connector_plan.md`
> («Planning — the need to replenish the stock: how many days each product's stock will last at the present speed of sales, what to buy
> and when, a purchase list as a file»). Written 2026-12-03, after the release of Plan 12 (0.0.18, merge `60ac9ec`), which closed Stage 3.
> Part 2 is Plan 14
> (`.agents/plans/wyo-goods-on-the-way-to-the-marketplaces-warehouses-read-from-wildberries-ozon-and-yandex-market-for-the-purchase-list.md`):
> the goods on their way to the marketplaces' own warehouses, read from the three marketplaces; it starts after this plan is released.
> This plan also builds register item 53 (the advertising statistics) and the leftovers of Plan 12 (section J). Its section «Today» is
> checked again on the day it starts.
>
> Research: the money and advertising research of Stage 3 — **WSM** `.agents/research/wildberries-sales-and-money-check-2026-12-02.md`
> (section E), **OPA** `.agents/research/ozon-performance-advertising-check-2026-12-02.md`, **YSM**
> `.agents/research/yandex-market-sales-and-money-check-2026-12-02.md` (sections B0 and E) — and the stock research **STK**
> `.agents/research/marketplaces-stock-official-documents-check-2026-11-21.md`. The purchase counting itself reads nothing new from a
> marketplace: it is wyo's own arithmetic over the orders, the stock and the owner's numbers.
>
> **Branch** `feat/purchasing-page-and-the-purchase-list`. One plan = one branch = one squashed commit = one pull request. The commit is
> `feat:` — never `feat!:` and never a `BREAKING CHANGE:` footer: the plan adds a page, keeps everything a seller had, and only reads
> from the marketplaces. **One database migration**, the next free number at the start (`0013` on 2026-12-03). Constitution: a new
> principle **XV «Закупка»**, **MINOR** (1.14.0 → 1.15.0).

**Every AI agent implementing this plan follows the `AGENTS.md` principles, global (`~/.agents/AGENTS.md`) and project (`AGENTS.md`),
reads `.specify/memory/constitution.md` and `.agents/backlog.md` first, and uses the repository's testing skills for all test work:
`go-testing` (`.agents/skills/go-testing/SKILL.md`) for Go, `sveltekit-testing` (`.agents/skills/sveltekit-testing/SKILL.md`) for the
interface, `smoke-testing` (`.agents/skills/smoke-testing/SKILL.md`) for the smoke test.** Only the main agent runs `pnpm precommit`,
whole-codebase checks and full test suites; a subagent runs only its own test files and lints only its own changed files; at most
3 subagents at once; every subagent prompt repeats these two rules and the rule "everything is a component and is reused". **An issue
found on the way is fixed in this plan at once** (constitution, «Plan Implementation Workflow», step 2), and the report lists it under
«Found while implementing».

## Terms used below

- The terms of Plans 9 to 12 (a place — a warehouse that holds stock —, a matched product, «Доступно», a sale, revenue, the cost
  price, a charge, advertising spend, a campaign, the owner's time zone).
- **The speed of sales («продаж в день»)** — how many units of a matched product the buyers ordered per day, cancelled orders and test
  orders left out, over the counted days of the period (section B).
- **A day without stock («день без остатка»)** — a day on which every reading of the stock found none of the product's units
  «Доступно» anywhere (section A); such a day is not counted in the speed, because nobody could order the product.
- **A real warehouse («один склад»)** — one physical warehouse of the seller that several marketplaces each list as a warehouse of
  their own («Ваши склады у маркетплейсов»); the owner joins those places into one real warehouse, and its units are counted once
  (section C).
- **The owner's numbers** — what only the owner knows and types: the units in a warehouse no marketplace knows («На моём складе»)
  and the units ordered from a supplier that have not arrived («Заказано у поставщика») (section D).
- **The five purchase settings** of a product — «Срок поставки», «Запас на», «Страховой запас», «Кратность», «Поставщик» — and «Не
  закупаю» (section E).
- **The stock position («всего с заказанным»)** — what the seller has or will have without buying more: the units «Доступно» at the
  marketplaces (a real warehouse once), «На моём складе», the units on their way to the marketplaces' warehouses (Plan 14) and
  «Заказано у поставщика».
- **Advertising statistics** — shows, clicks, additions to the cart and orders that the marketplaces tie to a campaign and a product
  (register item 53, section I).

## The maintainer's request and answers — nothing is open

- 2026-11-17, register item 2: Stage 4 is «how many days each product's stock will last at the present speed of sales, what to buy and
  when, a purchase list as a file». 2026-11-29: «WYO now only reads and analyzes and based on that does the ordering of new stock»;
  «helping to see the sales picture, and necessity to replenish the stock».
- **2026-12-03, before the plan was written** (ten numbered questions, his answers in his words):
  1. The speed of sales is counted from the units ordered, cancelled orders left out (not from the units the buyers kept): «yes».
  2. The period of the speed is the last 30 days by default, with a choice of 7, 14, 30 or 60, and the days without stock are left out
     of it, for which wyo starts keeping each product's stock once a day: «yes».
  3. The seller's warehouses of different marketplaces that are one physical warehouse are joined by the owner and counted once — the
     largest number — on «Закупка» and in «Доступно всего» of «Остатки»: «yes».
  4. The goods on their way to a marketplace's own warehouse are read from the marketplaces, only read: «yes» — Plan 14.
  5. The owner types, or loads from a file, the units in a warehouse no marketplace knows and the units ordered from a supplier that
     have not arrived: «yes, and don't forget to explain it to the user».
  6. The settings of a product: «You tell me» — this plan's choice is section E.
  7. «Пора заказать» on a product whose stock lasts no longer than its delivery time and reserve, a notice behind the bell and a card on
     «Обзор»: «Yes».
  8. The days of stock of every marketplace's warehouse too, only shown: «Yes».
  9. The page's name: «Может лучше - "Пополнение"? Или "Закупка" - общепринятое?» — told that «Закупка» is the usual word for buying
     from a supplier and fits the phone's strip, while «Пополнение» would probably be cut there: **«Закупка»**. The page takes the
     place of «Настройки» on the phone's strip, as proposed with the question; «Настройки» moves to «Ещё».
  10. «2 plans. Make sure you pick up whatever leftovers after the plan 12» — section J; the leftovers were asked of the session that
      implemented Plan 12 the same day.
- **2026-12-03, register item 53** (the advertising statistics, left out of Plan 12 with «Leave them out, keep in register for next
  plans»): asked whether it goes into this plan — **«include»** (section I).
- 2026-11-17, still true: no real account — everything is built and tested against the fakes.

## Today (to be checked again on the day the plan starts)

- **Orders:** `orders` (scheme `fbs`/`fbo`, `state` with `cancelled`, `test`, `warehouse_number`, `warehouse_name`, `created_at`) and
  `order_lines` (`quantity`, `product_id`, `barcodes`, `article`, `size`) of the three marketplaces; nothing deletes an order. A line's
  matched product is found by `sales.Catalogue.FindNumbers` (`internal/sales/catalogue.go`).
- **Stock:** `marketplace_stock` keeps only the last reading of each place (migration 0009); no history. **«По товарам» of «Остатки»
  adds «Доступно» of every place** (`internal/stock/views.go`, `Products`), a Яндекс Маркет group of warehouses once: one physical
  warehouse listed by three marketplaces is counted three times (question 3).
- **The owner's keys of a product:** a cost price is kept against every barcode of the matched product, or its article when it has
  none (`internal/sales`, `Key`, table `cost_prices`); its file is read in the browser (`CostPriceFile`, `cost-price-file.ts`,
  `src/lib/files/`) and saved by `sales.Import`.
- **The bell** asks every `notices.Source` on each read (`internal/notices`); **the settings registry** holds every setting in one list
  (`internal/settings`), and «Настройки» draws its groups from it.
- **The phone's strip** (`src/lib/nav/nav-items-data.ts`): «Обзор» 1, «Заказы» 2, «Прибыль» 3, «Остатки» 4, «Настройки» 5; «Ещё» holds
  «Маркетплейсы» and «Журнал запросов».
- **Advertising** (Plan 12): `advertising_spend` keeps the money of each campaign and product; the readings of Wildberries' `fullstats`
  and of Ozon's `products/sku` bring shows, clicks and orders, which are dropped (register item 53).
- **Leftovers of Plan 12** (its report, «Found while implementing» item 12; its smoke report; the answer of its session, 2026-12-03):
  section J.

## Stage 0 — Premises (before any code; each failure stops the stage and asks the maintainer)

1. `nproc` and `free -g` decide the test flow.
2. `main` holds release 0.0.18 or later; the next free migration number is read.
3. The facts of «Today» are true on the day; one that is not is fixed in this plan's text before the first edit.
4. Яндекс Маркет's three statistics reports of section I (`generateShowsBoostReport`, `generateBoostConsolidatedReport`,
   `generateShelfsStatisticsReport`) are in the committed tree `api/yandex/` with the fields YSM E1, E3 and E4 name; a missing method or
   field stops the stage and asks.

## A. The daily record of stock (question 2)

- **What is kept:** for every marketplace product of an account and every day in the owner's time zone, the **largest** units
  «Доступно» of that account's places seen by any reading of the day — a real warehouse (section C) and a Яндекс Маркет group counted
  once — and whether any reading of the day named the product at all. The stock job writes it after each reading of an account
  (`max(kept, read)`), in the same transaction as the reading, and only when it changed (principle XI: a reading that changed nothing
  writes nothing but its record).
- **A day without stock** of a matched product is a day on which every marketplace product of it was named by a reading and its
  largest «Доступно» was 0 on every account. A product's day with no reading, or a product no reading named that day, is **not
  known** and counts as a day with stock, because a number the marketplace does not give is never 0 (principle XIII); the «?» of the
  speed says so. Whether Wildberries leaves a sold-out size out of its answer or answers 0 is register item 45 (STK W§7 gap 5).
- **How long:** 61 days (the longest period, 60, and today); older days are deleted by the night's prune. The record starts the day
  this release is installed: the days before it are not known, and the panel of a product says «wyo ведёт историю остатков с 05.12.2026:
  дни до этого считаются днями с остатком».
- **A change of the owner's time zone** does not rewrite the record: a day already kept stays as it was counted (the record keeps
  whole days only), and the «?» of the period says so.

## B. The speed of sales (questions 1 and 2)

- **The one speed function** (`internal/purchase`, `Speed`): over the period's days — the chosen number of whole days ending
  **yesterday** in the owner's zone, because today is not over — the units of every order line of the matched product, by the day of the
  order's creation, **less** the lines of orders whose state is «cancelled» (whoever cancelled) and of test orders (constitution X, «A
  test order is counted in no total»), divided by the number of counted days: the period's days less the days without stock. The units
  of orders made on a day without stock are left out with that day.
- **Returns are not subtracted:** a unit a buyer gives back is counted by the stock readings when it is back in a warehouse; the «?» of
  «Продаж в день» says so with an example.
- **The period:** the setting «Период для скорости продаж» (registry key `purchase.window`, a choice of 7, 14, 30 and 60 days, 30 by
  default, group «Закупка» on «Настройки»), with its «?»: what a short period does (follows a recent change faster, jumps after one big
  order) and what a long period does (steadier, slower to notice a change), with numbers.
- **No counted day** (every day of the period without stock) or **no order** in the period: the speed is empty, never 0, and the row
  says why: «Нет продаж за 30 дней — wyo не может посчитать, на сколько дней хватит» or «Все 30 дней товара не было в наличии — wyo не
  знает, как быстро он продаётся». Such a product gets no quantity to buy and no «Пора заказать»; the owner may still mark it ordered.
- **Per place (question 8):** the same function counts a place's speed from the orders shipped from it — an order is tied to a place by
  its warehouse's number at the account, else by the warehouse's name (Wildberries' FBO orders give only a name), and an order tied to no
  place counts in the product's total only. The panel says which orders were tied to no place.

## C. One real warehouse, counted once (question 3)

- **«Остатки» → «По складам»** gains the section «Один склад у нескольких маркетплейсов» (`RealWarehouseSection`): when the owner's
  accounts list seller's warehouses at two or more marketplaces, a note teaches the problem — «Если вы продаёте с одного своего склада на
  нескольких маркетплейсах, каждый маркетплейс показывает те же самые единицы товара. Например, на складе лежит 10 единиц, и вы сообщили
  это число Wildberries, Ozon и Яндекс Маркету: без объединения wyo сложит 10 + 10 + 10 = 30 и решит, что товара втрое больше. Объедините
  такие склады — тогда wyo посчитает их один раз» — and the form «Объединить склады» (a name, the places ticked from «Ваши склады у
  маркетплейсов»), «Изменить», «Разъединить» (`ConfirmationModal`).
- **The counting:** a real warehouse's units of a product are **the largest «Доступно»** of its places, because each marketplace was
  told the same physical units and a smaller number is only older or held back; when its places name different numbers the panel shows
  them all and says «Маркетплейсы называют разные числа: wyo берёт наибольшее, 10. Обычно разница значит, что одному маркетплейсу число
  ещё не сообщили». A Яндекс Маркет group of warehouses stays counted once inside it.
- **Where it counts:** «Доступно всего» of «Остатки» → «По товарам» (`stock.Products`, its «?» rewritten), the record of section A,
  and «Закупка». One function (`internal/stock`, `Available`) counts a product's units for all three.
- A place joined into a real warehouse that a later reading no longer lists leaves the real warehouse by itself; a real warehouse left
  with one place is kept (it still names the place) and counts it as a plain place.

## D. The owner's numbers: what wyo cannot see (question 5, «don't forget to explain it to the user»)

- **«На моём складе»** — the units of a product in a warehouse no marketplace knows (a back room, a store, a warehouse whose stock is
  never told to a marketplace), typed per product or loaded from the file of section E, with the day it was typed. Its explanation, on
  the field's «?», in the page's intro and in the README: «Маркетплейсы знают только то, что лежит на их складах и на складах, остатки
  которых вы им сообщаете. Если у вас есть товар, который ни один маркетплейс не видит, — впишите его сюда, иначе wyo предложит купить
  его ещё раз. Например, на маркетплейсах 20 единиц, а в подсобке ещё 30: впишите 30, и wyo будет считать 50. Если склад уже объединён в
  «Один склад» или его остатки вы сообщаете маркетплейсу, сюда его не вписывайте — wyo уже видит эти единицы, и они посчитаются
  дважды». A number typed more than 30 days ago is marked «введено 01.11.2026 — проверьте, верно ли оно сейчас», because wyo cannot
  know when those units are sold.
- **«Заказано у поставщика»** — the units ordered from a supplier that have not arrived: a list per product of entries (units, the
  expected day, a note), added by «Заказал» on the product's row or by «Отметить всё как заказанное» on the list (section G), each
  with «Пришло» and «Удалить». Their explanation: «Пока товар едет от поставщика, wyo считает его вашим, чтобы не предлагать купить
  его снова. Когда товар пришёл, нажмите «Пришло»: wyo перестанет считать эти единицы заказанными и будет видеть их там, куда вы их
  положили — на складе маркетплейса, на складе, остатки которого вы сообщаете маркетплейсу, или в «На моём складе»». The window
  «Пришло» offers «Прибавить к «На моём складе»» (unticked, with its «?»: tick it only when the units went to a warehouse no marketplace
  knows). An entry whose expected day has passed stays counted and is marked «Срок прошёл 3 дня назад — товар пришёл? Нажмите
  «Пришло» или измените срок», and the bell's notice of section H counts it.
- Both are the owner's numbers, never a marketplace's: they are shown marked «ваши данные», and wyo never sends them anywhere (rule
  R3). They are kept against the product's keys by the keying of the cost prices (`internal/sales`, `Key`), so a marketplace product
  that later joins the product by a shared barcode has them at once.

## E. The settings of a product (question 6 — this plan's choice)

| Setting | Default | What it does (the «?» says it with numbers) |
| --- | --- | --- |
| «Срок поставки, дней» | 14 | the days from ordering from the supplier to the goods being on sale — delivery to the seller and on to the marketplaces' warehouses included |
| «Запас на, дней» | 30 | how many days of sales one purchase should cover |
| «Страховой запас, дней» | 7 | the days of sales kept in reserve against a late delivery or a sudden rise of orders |
| «Кратность, единиц товара» | 1 | the supplier sells only in packs of this many units; the quantity to buy is rounded up to it |
| «Поставщик» | empty | the supplier's name; the list and its file are grouped by it |
| «Не закупаю» | off | the product is no longer bought: it leaves the list, the notices and the card, and stays findable under «Не закупаю» |

- **The defaults** of the first four are settings of the registry (`purchase.leadDays`, `purchase.coverDays`, `purchase.safetyDays`,
  `purchase.pack`, group «Закупка» on «Настройки», beside `purchase.window`); a product's own value, when set, wins, and the panel
  shows which is used («14 — по умолчанию» or «21 — для этого товара»).
- **A product's values** are typed in its panel (`SectionForm` «Настройки закупки», each number a `NumberField`) or **loaded from a
  file**: one file for the purchase settings and «На моём складе» — columns «Штрихкод», «Артикул», «Срок поставки», «Запас на»,
  «Страховой запас», «Кратность», «Поставщик», «На моём складе», «Не закупаю»; an empty cell leaves the value as it is, «-» clears it
  back to the default; a template to download (`FileFormatButtons`). It is read and checked by the same machinery as the cost-price
  file (section L: the cost-price file becomes one component for a file of per-product values, and the cost prices use it too).
- The products archived at their marketplace (`marketplace_products.archived`) count as «Не закупаю» unless the owner turns it off.

## F. The counting of a product (questions 1, 7 and 8)

**One purchase function** (`internal/purchase`, `Count`), with every number marked as counted by wyo:

- **Есть сейчас** = «Доступно» at the marketplaces (section C) + «На моём складе».
- **В пути** = the units on their way to the marketplaces' warehouses — 0 in this plan, and the column says «появится в следующем
  выпуске wyo» until Plan 14 fills it.
- **Заказано** = the open entries of «Заказано у поставщика».
- **Продаж в день** = section B. **Хватит на** = Есть сейчас ÷ Продаж в день, in whole days, rounded down, «больше 365 дней» above a
  year.
- **Всего с заказанным** = Есть сейчас + В пути + Заказано.
- **Пора заказать** when Всего с заказанным ÷ Продаж в день ≤ Срок поставки + Страховой запас. **Заказать до** = today + (Всего с
  заказанным ÷ Продаж в день − Срок поставки − Страховой запас), rounded down, never before today («сегодня»).
- **Купить** = Продаж в день × (Срок поставки + Запас на + Страховой запас) − Всего с заказанным, rounded up to a whole unit and then
  up to «Кратность»; 0 when it is not above 0.
- **Сумма** = Купить × the product's cost price of today (Plan 10); empty when it has none, saying «нет себестоимости — укажите её на
  странице «Прибыль»», never a guessed price.
- **The worked example** (README, the «?» of «Купить»): продаётся 4 единицы товара в день; на маркетплейсах 30, на моём складе 10,
  заказано 20 — всего с заказанным 60, хватит на 60 ÷ 4 = 15 дней. Срок поставки 14 и страховой запас 7 дней — 21 день больше 15, значит
  пора заказать. Купить 4 × (14 + 30 + 7) − 60 = 144 единицы товара; при кратности 12 — 144 (уже кратно 12).
- **The states** of a product, each a badge (`PurchaseStateBadge`, status tones): «Пора заказать» (`stop` when Заказать до is today,
  `warn` otherwise within the state), «Скоро» (Заказать до within 7 days), «Хватает», «Нет продаж» (`off`), «Не закупаю» (`off`).
- **Per place (question 8):** every place that holds the product or shipped its orders — a marketplace's own warehouse, a seller's
  warehouse, a real warehouse — with its «Доступно», its speed and «Хватит на», in the panel; the row's column «Раньше всего
  кончится» names the place with the fewest days («Коледино — 3 дня»). Only shown: wyo makes no delivery to a warehouse (the high-level
  plan, Stage 5 dropped on 2026-11-29); the «?» says so.

## G. The page «Закупка» (questions 7, 8, 9)

- **The menu:** «Закупка» (`/purchase`, a new icon) after «Остатки»; on the phone's strip it is tab 5 in place of «Настройки», which
  moves to «Ещё». The strip's browser test (Plan 9) fails when a label is cut.
- **Its intro** (`PageHeading` with «?»): «Здесь wyo считает, как быстро продаётся каждый товар, на сколько дней хватит того, что у вас
  есть, и сколько купить у поставщика и до какого дня. wyo только считает: он ничего не заказывает у поставщиков и ничего не меняет у
  маркетплейсов. Числа о том, что лежит на ваших складах без маркетплейса и что вы уже заказали, знаете только вы — впишите их, иначе
  wyo предложит купить лишнее».
- **Filters:** the states (chips with counts, «Пора заказать» first), «Поставщик», a search by article, name or barcode; a **list**
  (`PurchaseTable` on `DataList`, `Pagination`): the product (`ProductCell`), the state, «Продаж в день», «Есть сейчас», «В пути»,
  «Заказано», «Хватит на», «Заказать до», «Купить», «Сумма», «Раньше всего кончится» — each column heading with its «?», written by the
  help-text rules; at 390 × 844 a row is a card with the same facts.
- **A row's panel** (`PurchaseDetails` in `RowDetailsPanel`): every number of section F with how it was counted («за 30 дней заказано
  96 единиц товара, отменено 6, дней без остатка 3: (96 − 6) ÷ 27 = 3,3 в день»), the places of question 8, «Настройки закупки»,
  «На моём складе», «Заказано у поставщика» with «Заказал» (units — «Купить» filled in —, the expected day — today + «Срок поставки»
  filled in —, a note).
- **«Список закупки»:** `FileFormatButtons` (CSV and Excel), written in the browser from the rows shown with «Купить» above 0, sorted by
  supplier: «Поставщик», «Артикул», «Название», «Штрихкод», «Купить, единиц товара», «Себестоимость единицы, ₽», «Сумма, ₽», «Заказать
  до», «Продаж в день», «Хватит на, дней». **«Отметить всё как заказанное»** (`ConfirmationModal`: «wyo запишет каждому товару списка
  «Заказано у поставщика» с количеством «Купить» и сроком поставки товара. Отменить можно у каждого товара кнопкой «Удалить»»).
- **Empty states that teach:** no account; no orders yet («wyo считает скорость по заказам за последние 30 дней — они появятся после
  первых чтений»); nothing to buy («Сейчас покупать ничего не нужно: …»).
- **«Обновить»** is not needed: the page counts from what the engine already read; the time of the last stock reading is shown
  (`ReadTime`).

## H. «Пора заказать» behind the bell and on «Обзор» (question 7)

- **A notice source** `purchase` (`internal/purchase`, a `notices.Source`): «Пора заказать 5 товаров — откройте «Закупка»» (`warn`;
  `stop` when one of them is due today) and «Срок поставки прошёл у 2 заказов поставщику» (`info`); each lasts as long as its cause
  (the bell's model) and links to «Закупка» with the state chosen.
- **«Обзор»** gains the card «Закупка» (`PurchaseOverviewCard`): «Пора заказать», «Скоро», the nearest «Заказать до» and the sum of
  «Купить» at the cost prices («без 3 товаров без себестоимости»), with a link.

## I. The advertising statistics (register item 53)

- **What is kept** (a new table, section L): per account, campaign, product and day — or per period where the marketplace gives only a
  period — the **shows**, **clicks**, **additions to the cart** and **orders** (units and their sum) as each marketplace gives them,
  never worked out, each empty where the marketplace does not give it.
- **Wildberries:** the `fullstats` rows Plan 12 already reads (WSM E1: `views`, `clicks`, `atbs`, `orders`, `shks`, `sumPrice` per
  `nmId`, day and placement): the rows of `conversionType` `direct` — the advertised product itself —, summed over the placements, as
  Plan 12 sums their spend. Its 12 months of history come with the spend's history.
- **Ozon's advertising cabinet** (with the second key): the `products/sku` rows Plan 12 already reads (OPA 4.3: `views`, `clicks`,
  `toCart`, `orders`, `sales`), yesterday each day; the pay-per-order reports' rows count as orders from advertising of «SKU
  продвигаемого товара» (OPA 4.6), as Plan 12 gives them their spend.
- **Яндекс Маркет:** its statistics are in reports of their own (YSM E1, E3, E4): «Отчет по бусту показов» (`generateShowsBoostReport`,
  per campaign and day: `SHOWS`, `CLICKS`, `ORDERED_COUNT`, `ORDERED_AMOUNT`; per product over the period), «Отчет по бусту продаж»
  (`generateBoostConsolidatedReport`, per product over the period: `SHOWS`, `CLICKS`, `ORDER_ITEMS`) and the shelves' statistics
  (`generateShelfsStatisticsReport`, per campaign and day: `IMPRESSIONS`, `CLICKS`, `TO_CART`, `ORDERED`, `ORDERED_AMOUNT`). They open to
  `finance-and-accounting`, the level Plan 11 already asks for (YSM E1, E3, E4). Read once a day after 10:00 Moscow time: the campaign
  sheets for the last 7 days, the product sheets **for yesterday alone** (a report of one day gives a product's day), each report at most
  once in 2 minutes per cabinet (YSM E1: «1 in 2 minutes»), through the one report machinery of Plan 11 (generation, status, the file
  from the declared host); history of the campaign sheets 90 days back in windows (YSM E1: «90 days / 400 days with «Медиум»»), the
  product days from this release on. The money of these reports is never counted: Plan 12's money stays the one source (YSM F, «Read
  twice»). The generator lists the three methods; the column names are read by name, and a report without a named column keeps that
  number empty and notes it in the journal.
- **Shown:** «Прибыль» → «Рекламные кампании» (`AdvertisingCampaignList`) and a product's «Реклама этого товара» gain «Показы», «Клики»,
  «CTR» (клики ÷ показы), «Заказы из рекламы», «Сумма заказов из рекламы», «ДРР» (расход ÷ сумма заказов из рекламы) and «Доля рекламы в
  выручке» (расход ÷ the product's revenue of the period, Plan 10); CTR, ДРР and the share are marked as counted by wyo, and each «?» gives
  a worked example. A marketplace that gives no such number shows it empty with «маркетплейс не даёт этих данных».
- **The tests:** each adapter against its fake (the fakes give the fields: Wildberries' `fullstats` with `views` and the rest, Ozon's
  `products/sku`, Яндекс Маркет's three reports with a control call that fills them); the hour test of rule R5 gains Яндекс Маркет's
  report generations; the contract suite's case `advertising.read` gains the statistics.

## J. The leftovers of Plan 12 (question 10)

From Plan 12's report (`.agents/reports/wyo-advertising-spend-and-the-ozon-advertising-key-plan-12-report.md`, «Found while
implementing» item 12), its smoke report and the answer of its session on 2026-12-03 — none needs anything from outside:

1. `README.md`, «Подключение Ozon» (line 720 on 2026-12-03), says «семь видов запросов» while its table has twelve: the sentence
   counts the table.
2. `docs/yandex.md` is not formatter-clean: Prettier is run on that file alone, and the content is kept.
3. The made-up day of the tests (`internal/testkit/daykit`) counts one party per job while a job's accounts run in parallel: each account's
   reading counts as a party of its own, with a test of the kit that proves two accounts of one job move the clock as two parties.
4. Register item 48 pointed at the report's section «Not sourced», which is named «Choices no document sources», and said «the checks
   start after its release» although 0.0.18 is out: both were corrected in the register when this plan was written (2026-12-03);
   nothing is left to do.
5. The smoke report of Plan 12 says «(11 zones offered)» from a run made before the maintainer's answer, and the smoke reports of Plans 11
   and 12 point their «Screenshots» at scratchpad folders that the clean-up deleted: each gets a dated line saying so — the zones offered
   are now 418, and the screenshots were not kept —, the record of the run itself unchanged.
6. The test-only route `POST /__test/money/run` takes 130–175 seconds with three accounts (the smoke report, item 3): the browser tests
   that call it with three marketplaces give it a timeout of its own, named in the browser-test helper, so no spec waits with a client
   timeout shorter than the run.
7. Not leftovers for this plan: item 54 (Wildberries' banner campaigns) waits for a real account (item 48); the deviations 1–7 of
   Plan 12's report are built and recorded.

## K. Rules R3, R4 and R5, proven here

- **R3:** nothing of this plan is sent anywhere: the purchase numbers, the owner's numbers and the list are counted and written by wyo
  and the browser alone; the made-up day reaches only the fakes, and the fakes' call logs hold no writing method
  (`TestAMadeUpDayReachesOnlyTheMarketplacesOfTheAccounts`, `TestNoCampaignIsChangedOnAnyMarketplace` widened to the reports of section I).
- **R4:** the canary test covers the new readings of section I (Яндекс Маркет's reports through the one report machinery, the file
  fetched without the key).
- **R5:** `TestAnHourAtFullLoadOf500YandexMarketOrdersNeverExceedsItsLimits` and the day test of the reports gain the three statistics
  reports at one generation in 2 minutes per cabinet; nothing else new is read.

## L. Data, code, tests

**Data — one migration, `<next>_purchase`:**

- `stock_days` (`account_id`, `product`, `day`, `available` — the day's largest, `named` 0/1), primary key (`account_id`, `product`,
  `day`), pruned to 61 days;
- `real_warehouses` (`id`, `name`) and `real_warehouse_places` (`real_id`, `account_id`, `warehouse`), a place in at most one;
- `purchase_settings` (`key_kind`, `key`, `lead_days`, `cover_days`, `safety_days`, `pack`, `supplier`, `not_bought`, `source`
  typed/file, `changed_at`), each value NULL for «по умолчанию»;
- `my_stock` (`key_kind`, `key`, `units`, `set_on`, `source`, `changed_at`);
- `supplier_orders` (`id`, `key_kind`, `key`, `units`, `expected_on`, `note`, `state` open/arrived, `created_at`, `closed_at`); a
  deleted entry is deleted;
- `advertising_stats` (`account_id`, `part`, `campaign`, `day`, `day_to` — the period's last day where the marketplace gives a period —,
  the product's numbers as in `advertising_spend`, `shows`, `clicks`, `to_cart`, `orders`, `order_sum`, `currency`, `read_at`), each
  number NULL when not given; a window read again replaces its rows, as `advertising_spend` does.

The upgrade test runs from the snapshot of release 0.0.18 (`internal/store/testdata/`, written first if missing), and the snapshot
writer writes rows of every new table (Plan 12's lesson, its report item 7).

**The wyo server's own API** (`api/wyo.yaml`): `GET /api/v1/purchase` (state, supplier, search, cursor; the counts per state), `GET
/api/v1/purchase/products/{id}`, `PUT /api/v1/purchase/products/{id}/settings`, `PUT /api/v1/purchase/products/{id}/my-stock`, `POST
/api/v1/purchase/products/{id}/orders`, `POST /api/v1/purchase/orders` (the whole list at once), `POST
/api/v1/purchase/orders/{id}/arrived`, `DELETE /api/v1/purchase/orders/{id}`, `POST /api/v1/purchase/file` (the rows of section E's file,
answered as the cost-price file is: saved, changed, refused rows), `GET`, `POST`, `PUT` and `DELETE /api/v1/stock/real-warehouses…`,
`GET /api/v1/overview/purchase`; the settings of the registry through `PUT /api/v1/settings/purchase`; `GET /api/v1/advertising/campaigns`
and `/profit/products/{id}` gain the statistics.

**Code:** `internal/purchase` (new: `Speed`, `Count`, the day record's writing and prune, the notice source; names no marketplace),
`internal/stock` (`Available` with real warehouses; `Products` uses it), `internal/sync` (the stock job writes the day record; the
advertising job keeps the statistics), `internal/marketplace/wildberries` and `…/ozon/performance` (the statistics fields kept),
`internal/marketplace/yandex` (the three reports), `internal/settings` (five keys), `internal/sales` (the keying reused; the file of
per-product values), `internal/fakes/*` (the statistics fields; Яндекс Маркет's three reports).

**Components created:** `PurchaseTable`, `PurchaseDetails`, `PurchaseStateBadge`, `PurchaseSettingsForm`, `MyStockForm`,
`SupplierOrderList` (with «Заказал», «Пришло», «Удалить»), `PurchaseOverviewCard`, `RealWarehouseSection`, `AdvertisingStatsFacts`
(the statistics of a campaign or a product, used by `AdvertisingCampaignList` and the product's details), and **`ProductValuesFile`** —
the cost-price file component turned into one component for a file of per-product values, given its columns and its saving call;
`CostPriceFile` is replaced by it, and its test with it (principle III: a copy is never written). **Components reused:** `DataList`,
`ProductCell`, `RowDetailsPanel`, `SectionForm`, `DisclosureForm`, `NumberField`, `Field`, `TextBox`, `FileFormatButtons`, `FilePicker`,
`ConfirmationModal`, `NoteBox`, `EmptyState`, `StatusBadgeWithHelp`, `CollapsibleSection`, `PageHeading`, `HeadingWithHelp`,
`Pagination`, `ReadTime`, `MoneyAmount`, `FactList`, `AdvertisingCampaignList`, `ProfitProductDetails`, `SettingChoiceField`; in Go the
one caller, budget, journal, gate, report machinery, kopecks function, catalogue and keying, settings registry and notice model.

**Tests** (written first, failing first):

- **Go, `internal/purchase`:** `TestTheSpeedCountsOrderedUnitsLessCancelledAndTestOrdersOverTheDaysWithStock`,
  `TestADayIsWithoutStockOnlyWhenEveryProductOfItWasNamedAndHadNothingAvailable`, `TestAProductWithNoOrdersOrNoCountedDayHasNoSpeedAndNothingToBuy`,
  `TestHowManyToBuyCoversDeliveryCoverAndReserveLessThePositionRoundedUpToThePack`, `TestTheDayToOrderByIsNeverBeforeToday`,
  `TestAnEntryOrderedFromTheSupplierCountsUntilItArrives`, `TestAProductNotBoughtIsInNoListNoNoticeAndNoCard`,
  `TestAPlacesSpeedCountsTheOrdersShippedFromItAndAnOrderOfNoPlaceOnlyInTheTotal`; the notice source's cases.
- **Go, `internal/stock`:** `TestARealWarehouseIsCountedOnceByItsLargestNumber` (and «Доступно всего» of «По товарам» with it).
- **Go, `internal/store` and `internal/sync`:** the day record kept as the largest of the day, written only when it changed, pruned to 61
  days, in the owner's zone; the upgrade test; the hour tests of rule R5; the reports of section I against the fake.
- **Go, `internal/testkit/daykit`:** the kit's own test of section J, item 3.
- **Interface unit tests:** each new component once in every state; `ProductValuesFile` with the cost prices' columns and the purchase
  columns (the cost-price tests move into it); the policy tests (`readme-policy`, the marketplace-name policy, `page-help-policy`); no
  `as const` list in a test (the Mac gate's `svelte-check` fails it).
- **Browser tests:** «Закупка» with the three marketplaces — the states, a row's panel, settings typed and from a file, «На моём складе»,
  «Заказал» then «Пришло», «Отметить всё как заказанное», the file's rows; a real warehouse joined on «Остатки» and «Доступно всего»
  counting it once; the bell's notice and the card on «Обзор»; the statistics on «Прибыль»; the phone's strip with «Закупка», no label
  cut; every new page and state in `e2e/support/screens.ts` and swept at 390 × 844 and the wider widths.

## Help in the interface (the help-text rules; the maintainer: «don't forget to explain it to the user»)

- Every column, state, setting and number of «Закупка» has its «?» with a worked example in whole numbers; the page's intro and every
  empty state teach; a number wyo does not count says on the screen why and what to do (the rule of 2026-12-02).
- The owner's numbers (section D) are explained three times where a reader may arrive: the page's intro, the field's «?», and the
  README.
- **`README.md`** gains the section «Закупка»: what the page counts and from what, every formula of section F with the worked example,
  the period and the days without stock, the real warehouse with the 10 + 10 + 10 example, «На моём складе» and «Заказано у
  поставщика» step by step (when to type, when to press «Пришло», what happens if you forget), the five settings, the file, what wyo
  never does (orders nothing from a supplier, sends nothing to a marketplace); «Прибыль» gains the advertising statistics.
  `docs/purchase.md` (new) holds the formulas, the tables and the API for developers; `docs/yandex.md` gains the three reports.
- **The constitution (MINOR, 1.15.0):** principle **XV «Закупка»**: the purchase numbers are counted by wyo from what it read and from
  the owner's numbers, and are marked so; one speed function and one purchase function; a day not known counts as a day with stock; a
  real warehouse is counted once by its largest number, everywhere; the owner's numbers are the owner's, never sent anywhere; nothing is
  ordered from a supplier or written to a marketplace; the tests named. Principle XIV gains the statistics: kept as the marketplaces give
  them, never counted as money. «Where code lives» gains `internal/purchase`.

## Stages, smoke test, gate

1. Stage 0, the premises. 2. The migration and the snapshot writer. 3. The day record (A) and the real warehouses (C) with «Доступно
   всего». 4. The speed and the purchase function (B, F). 5. The owner's numbers and the settings (D, E) with `ProductValuesFile`. 6. The
   wyo server's own API. 7. The page «Закупка», the menu and the strip (G). 8. The bell and «Обзор» (H). 9. The advertising statistics (I).
   10. The leftovers of Plan 12 (J). 11. The tests of section K and the hour tests. 12. The README, `docs/`, the help texts, the
   constitution. 13. `go test ./internal/archtest` locally (Plan 12's lesson), the smoke test, then the gate.

- A progress checklist naming each stage's work is printed after every stage.
- **Smoke test** (the `smoke-testing` skill; locally, the built wyo server with the fakes): three marketplaces with a month of orders
  and stock readings, a day without stock among them; «Закупка» at 390 × 844 first, then at a computer's width — each state, a panel, a
  setting typed and a file loaded, «На моём складе», «Заказал» and «Пришло», the list downloaded in both formats and opened; a real
  warehouse joined on «Остатки»; the bell and «Обзор»; the statistics on «Прибыль»; the console, the raw-key check and the
  outside-request check after every screen; the fakes' call logs hold no writing method.
- **Gate:** focused runs first; `pnpm remote:gate` on the Mac mini once for the committed HEAD; a failure fixed with focused runs and the
  gate again; the smoke test; **before the push** `gitleaks detect --redact --config .gitleaks.toml --log-opts origin/main..HEAD`; the check
  of rule R1; squash; push; the pull request; the merge when the run's own conclusion is `success`; the release watched; `main` pulled; the
  report with «Found while implementing»; the register updated (item 53 closed, item 2 updated).

## After the release — the checks with the first real accounts (register item 55)

Only reading calls: whether Wildberries leaves a sold-out size out of its stock answer or answers 0 (register item 45; it decides whether a
day without stock is ever seen for Wildberries); whether the warehouse names of Wildberries' FBO orders match those of its stock report
(the places' speed); how much the numbers of one real warehouse differ between the marketplaces; Яндекс Маркет's three statistics reports
— their columns, a one-day window, the limit, whether `finance-and-accounting` opens them —; whether Wildberries' `fullstats` orders and
Ozon's `orders` agree with the orders wyo read.

## Not in this plan (each goes to the register at the merge, with its reason)

- **The goods on their way to the marketplaces' warehouses** — Plan 14 (question 10: «2 plans»).
- **Ordering from a supplier, or sending anything to one:** rule R3 — wyo only counts; the list is a file the owner sends himself.
- **Moving goods between the marketplaces' warehouses** — supplies, Stage 5, dropped by the maintainer on 2026-11-29; the days per place
  are only shown.
- **A forecast with seasons or a trend:** not asked; the speed is the period's average, and the «?» of the period says how to follow a
  change.
- **The marketplaces' own days of stock** (Ozon's `idc` of `/v1/analytics/stocks` and `/v1/analytics/turnover/stocks`, Яндекс Маркет's
  `turnoverDays`): not asked; a later plan may show them beside wyo's for comparison.
- **Wildberries' banner campaigns** — register item 54, waiting for a real account (item 48).
- **A new register item 55, «The checks of Plan 13 on the first real accounts»,** holds «After the release».

## Rules for every AI agent implementing this plan

1. Follow `~/.agents/AGENTS.md` and `AGENTS.md`; read the constitution and the register before the first edit.
2. Use `go-testing`, `sveltekit-testing` and `smoke-testing`; tests first, failing first; never change what a test checks to make it pass;
   the tests that list the engine's jobs, the generated methods and the screens exactly gain the new names in the same change.
3. `pnpm` and the scripts of `package.json` only; no command over 2 minutes except a run in GitHub Actions; heavy checks only by the main
   agent; at most 3 subagents, each told these rules.
4. ONE new migration; no applied migration edited; no key and no buyer datum in a log, a journal row, an answer or an error.
5. Everything is a component and is reused: one speed function, one purchase function, one counting of a product's units
   (`stock.Available`), one keying of a product's owner values, one file component of per-product values, the one caller, budget, journal,
   report machinery and notice model. Every subagent prompt repeats this rule.
6. Nothing marketplace-specific outside `internal/marketplace/<code>`, its fake and the message keys `marketplace.<code>.*`; no fulfilment
   product named anywhere (rule R1) — the check before every push.
7. **Nothing is written to a marketplace and nothing is sent to a supplier, ever.**
8. No test, no development run and no pipeline run calls a real marketplace. A fact about a marketplace is written only from its official
   documents (WSM, OPA, YSM, STK); a gap is marked "not sourced", gets the cautious choice, and goes to «After the release». The description
   files are never edited.
9. An issue found on the way is fixed in this plan at once, or goes to the register with its reason; the report lists every finding.
10. Every visible text is a key of `messages/ru.json`, written by the help-text rules; no sentence in Go. Name the program every time. Code
    is written mobile-first (390 × 844 first); a disabled control is dimmed to half.
11. One branch, one commit, no `!` and no `BREAKING CHANGE:` without the maintainer's yes; a progress checklist after each stage; the final
    report starts with Done / Not Done.

## Estimate (inference, not a sourced fact)

Six tables, one new package, about ten components (one of them made from an existing one), three generated Яндекс Маркет report
methods, two kept field sets of existing readings. The counting is small; the page, its help texts and the owner's numbers are the
largest work.
