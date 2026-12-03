# Advertising: what each marketplace charged for advertising, per campaign and per product, read once a day and taken off profit — with Ozon's advertising cabinet through a second, optional key

> **Plan 12** of the marketplace connector (product name **wyo**), repository `https://github.com/prankyman/wyo` (`~/projects/wyo`; paths
> without a prefix are from its root). **Part 3 of 3 of Stage 3** of the high-level plan `.agents/plans/Marketplace_connector_plan.md` («…
> logistics and advertising spend read in»). Written 2026-12-02. It starts after the release of Plan 11
> (`.agents/plans/wyo-money-the-marketplaces-financial-reports-final-numbers-delivery-storage-fines-and-every-other-charge.md`), whose money
> documents, kinds of charge and replacement rules it builds on; Plan 10
> (`.agents/plans/wyo-sales-returns-order-prices-cost-price-and-the-profit-page-with-preliminary-numbers.md`) holds the terms and the page
> «Прибыль». Its section «Today» is checked again on the day it starts.
>
> Research: **WSM** — `.agents/research/wildberries-sales-and-money-check-2026-12-02.md` (section E, advertising; section F, what is read
> twice); **OSM** — `.agents/research/ozon-sales-and-money-check-2026-12-02.md` (section I); **OPA** —
> `.agents/research/ozon-performance-advertising-check-2026-12-02.md` (Ozon's advertising cabinet, read from the page the maintainer saved
> on 2026-12-02; «p.N» is its page); **YSM** — `.agents/research/yandex-market-sales-and-money-check-2026-12-02.md` (sections E and F). A
> gap is cited by its number in the file's list «Not documented».
>
> **Branch** `feat/advertising-spend-and-the-ozon-advertising-key`. One plan = one branch = one squashed commit = one pull request. The
> commit is `feat:` — never `feat!:` and never a `BREAKING CHANGE:` footer: the plan only reads, the second key is optional, and nothing a
> seller had changes. **One database migration**, the next free number at the start. Constitution: principle XIV «Sales and money» widened,
> **MINOR**.

**Every AI agent implementing this plan follows the `AGENTS.md` principles, global (`~/.agents/AGENTS.md`) and project (`AGENTS.md`),
reads `.specify/memory/constitution.md` and `.agents/backlog.md` first, and uses the repository's testing skills for all test work:
`go-testing` (`.agents/skills/go-testing/SKILL.md`) for Go, `sveltekit-testing` (`.agents/skills/sveltekit-testing/SKILL.md`) for the
interface, `smoke-testing` (`.agents/skills/smoke-testing/SKILL.md`) for the smoke test.** Only the main agent runs `pnpm precommit`,
whole-codebase checks and full test suites; a subagent runs only its own test files and lints only its own changed files; at most
3 subagents at once; every subagent prompt repeats these two rules and the rule "everything is a component and is reused". **An issue
found on the way is fixed in this plan at once** (constitution, «Plan Implementation Workflow», step 2), and the report lists it under
«Found while implementing».

## Terms used below

- The terms of Plans 10 and 11 (a sale, revenue, payout, a charge, a charge without a product, a money document, preliminary and final,
  the cost price, profit, money in kopecks).
- **Advertising spend («расходы на рекламу»)** — what a marketplace charged the seller for showing the seller's products or shop: per
  **campaign** (the marketplace's own unit of advertising, with its number and name) and, where the marketplace says so, per product.
- **Billed spend** — the amount the marketplace says it charged («Выставленная сумма», «Фактические расходы»); **attributed spend** — the
  part the marketplace ties to one product. Only billed spend is money; attributed spend says where it went.
- **Ozon's advertising cabinet** — Ozon's separate service for advertising, with its own address `api-performance.ozon.ru` and its own key
  (`client_id` and `client_secret` of a «сервисный аккаунт», OPA 2); **the advertising key** — that key, kept by wyo as a second, optional
  key of an Ozon account.

## The maintainer's request and answers — nothing is open

- 2026-11-17, register item 2: Stage 3 includes «advertising spend read in». 2026-11-17: no advertising bid management («Left out on
  purpose»); wyo only reads.
- 2026-12-02, the answers written in Plan 10: three plans by layer, this the third («3»); 12 months back wherever the marketplace keeps it
  («12 months»); **Ozon's advertising through a second, optional key: «Second key, optional, with explanation how to get it and what it is
  for»** (question 8); the page of Ozon's advertising cabinet saved by the maintainer (`docs/marketplaces/Ozon - Документация Ozon
  Performance API Dec 02 2026.pdf`, sha256 `0d98b717…`, OPA, «Sources»).
- 2026-11-17, still true: no real account — everything is built and tested against the fakes.
- **2026-12-03, at the plan's start** (asked before the first edit): the advertising statistics the readings bring — shows, clicks, orders
  from advertising, the share of advertising in revenue — «Leave them out, keep in register for next plans» (register item 53);
  Wildberries' banner campaigns (WB Медиа) — «Leave them out, keep in register for next plans» (register item 54).
- **2026-12-03, register item 52 settled and added to this plan (section J, the time zone):** «Actually, make the wyo user enter the time
  zone. If they don't - Moscow time zone is assumed (they must know). Show the time zone somewhere in the top header (inconspicuously,
  light color, probably under the logo, don't make the the header height larger, or, better, put it right under the header, aligned left,
  just 5-10px underneath, must contrast the background, but, again be light, 30% transparent (or similar approach) ).»; the line shows
  the time too: «Yes, time and time zone appears.»; the page: «Настройки is fine»; what follows the zone: «Every date and time».
- **2026-12-03, register item 51 settled and added to this plan (section K, one seller's limits):** «If you add another shop - (why
  not?), just split the requests between them. More shops, less requests per shop. Is that not clear?»

## Today (to be checked again on the day the plan starts)

- **After Plan 11:** `money.read` is supported; the money documents are read once a day; advertising charges found in them count under the
  marketplace's own names in «Прочее» (Plan 11, «Not in this plan»): Яндекс Маркет's sheets `boost`, `shelf`, `cpm-boost`,
  `product-banners`, `banners`, `pushes`, `popups`, `mailing`, `web`, `tv`, `yandex-market`, `pads` (YSM B1), and Ozon's accruals whose
  names Ozon gives.
- **Wildberries:** no advertising is in its weekly report («Not in the weekly report (no field in FIN): advertising spend», WSM F); the
  token check reads the category «Продвижение» (bit 6) and does not ask for it (`internal/marketplace/wildberries/token.go:38-55, 118-121`);
  `08-promotion.yaml` is not in `api/wildberries/`.
- **Ozon:** an account's key has two fields, «Client ID» and the key (`internal/marketplace/ozon/ozon.go:171`), packed into one secret
  (`internal/marketplace/key.go`, `PackKey`); the interface shows only the last four characters of the first secret field (`LastFour`). The
  secret store is the table `secrets` (`name`, `encrypted_value`, `last_four`; migration 0001). No Ozon advertising address is declared.
- **Ozon's advertising cabinet's description file** was saved by the maintainer from his browser on 2026-12-02:
  `docs/marketplaces/ozon_performance_swagger.json` (sha256 `fae1d1fb…`, 309 313 bytes, OpenAPI 3.0.0, «Документация Ozon Performance
  API» 2.0, server `https://api-performance.ozon.ru:443`, 47 paths and 48 methods, the newest change entry «5 октября 2026» — the same
  as the printed page; OPA, «The official file of 2026-12-02»). Two requests this plan needs are described in it only in text, not as
  methods: the token (section «Token») and the JSON form of the reports («добавьте в адрес метода /json»).
- **The engine's jobs** after Plan 11: `orders`, `orders.changes`, `warehouses`, `products`, `stock`, `sales`, `money`, `key.check` and the
  journal's prune (`internal/testkit/synckit/synckit_test.go`).

## Stage 0 — Premises (before any code; each failure stops the stage and asks the maintainer)

1. `nproc` and `free -g` decide the test flow.
2. **Wildberries' advertising file goes in:** `08-promotion.yaml` from `https://dev.wildberries.ru/api/swagger/yaml/ru/08-promotion.yaml` is
   downloaded on the day and compared with the copy WSM read (sha256 `ab01d941…`, 8 351 lines); a difference in a method of section B stops
   the stage and asks; the file is committed to `api/wildberries/` with a row of `api/wildberries/README.md`.
3. **Ozon's advertising cabinet's description file goes in:** `git mv docs/marketplaces/ozon_performance_swagger.json
   api/ozon/performance-api.json`; `api/ozon/README.md` gets its address (`https://docs.ozon.ru/api/performance/swagger.json`, saved from
   the maintainer's browser because Ozon's site refuses this server, OSM I2), date and sha256, and how a later version is taken (as for
   Ozon's Seller API file); a new `api/codegen/ozon-performance.cfg.yaml` generates one more package. A departure the generator refuses is
   corrected by the rules of `internal/specfix`, each listed in `api/ozon/README.md`. If Ozon's file of the day can be saved, it is compared
   first, and a difference in a method of section C stops the stage and asks.
   **The token request is the one call written by hand:** the file describes it only in its section «Token» (`POST /api/client/token`,
   the fields, the answer), not as a method, so no generator can make it. It is one function of the advertising-cabinet package, with that
   section quoted above it and a test against the fake; constitution VI names this one exception. Every other call is generated.
4. **The generators read the methods of sections B and C**, each named by the architecture tests that list the generated methods exactly
   (`TestTheGeneratorsListOfOzonMethodsNamesExactlyTheMethodsThePlansNeed` and a new one for Ozon's advertising cabinet, and the Wildberries
   configuration's own list): Wildberries `getV1PromotionCount`, `getV4Fullstats`, `getV1Upd`; Ozon's advertising cabinet `ListCampaigns`,
   `GetCampaignExpense`, `SearchPromoProductsSKUStatistics2`, `SearchPromoOrdersReportSubmitRequest`, `GenerateAllSkuPromoOrdersReport`,
   `StatisticsCheck` and `DownloadStatistics` (the names the file gives them). **No method that creates, changes or stops a
   campaign or sets a bid is generated** (`TestNoAdvertisingMethodThatWritesIsGeneratedInThisRepository`, section F).

## A. The contract: `advertising.read`, and an account's second key

1. **`advertising.read`** (a new capability, named and supported here) lists an account's advertising for a window of days: **billed spend**
   — per campaign per day, with the campaign's number and name, the amount in kopecks, and the part paid by the marketplace's bonuses where
   the marketplace says so — and **attributed spend** — per product per day (or per order), with the campaign, the product's numbers as the
   marketplace gives them and the amount. An adapter whose marketplace's money document already holds the billed spend says so
   (`Description.AdvertisingInMoneyDocument`), and its billed spend is then not counted again (section E).
2. **A second, optional key:** `Description` gains `AdvertisingKey` — the fields of a second key (empty for an adapter that has none), its
   form's texts and the steps to get it. The second key is **its own entry of the secret store**, with its own last four characters, saved,
   checked, replaced and removed on its own; the account's first key and every account without a second key are untouched. Rule R4 holds for
   it: it never leaves the server and is shown only by its last four characters.
3. `advertising.read` goes into `supportedNow`; the one contract suite gains its cases for the three adapters: a campaign's billed spend
   over days, attributed spend that adds up to less than the billed spend, a bonus part, a window read again replacing its rows, a refused
   window, an account without the category, the level or the second key that needs it.

## B. Wildberries — the advertising account

- **Campaigns:** `GET advert-api.wildberries.ru/adv/v1/promotion/count` — the campaign numbers grouped by type and status, with each
  campaign's `changeTime` (WSM E5); read-only (`x-readonly-method: true`). `GET /api/advert/v3/adverts` is not used: it has no
  `x-readonly-method` mark, so whether a read-only token passes it is not documented (WSM E); a campaign's name comes from the charge list
  below (`campName`).
- **Billed spend:** `GET /adv/v1/upd` — «Метод формирует список фактических затрат на рекламные кампании за заданный период», `from` and
  `to`, «Минимальный интервал 1 день, максимальный 31»; each row `updNum`, `updTime` «Время списания», `updSum` «Выставленная сумма»,
  `advertId`, `campName`, `advertType`, `paymentType` (`Баланс`, `Бонусы`, `Счёт`, `Кэшбэк`) (WSM E3). Its limit is one request a second
  with a burst of five (`08-promotion.yaml`, read 2026-12-02). **This is the money**, because Wildberries' weekly report holds no
  advertising (WSM F). The unit of the integer `updSum` is not written; the cautious reading is roubles, «Затраты в базовых единицах валюты
  профиля продавца» being how the same file states its other amounts (WSM E1), and «After the release» checks it.
- **Attributed spend:** `GET /api/advert/v4/fullstats` — «Плоская статистика кампаний», «Максимальный период в запросе — 31 день. Для
  кампаний в статусах 7, 9 и 11», 1 to 50 campaigns a request, three requests a minute with a 20-second interval (WSM E1). A row's `sum` is
  «Затраты в базовых единицах валюты профиля продавца. Только для "conversionType":"direct"» per campaign, `nmId`, `date` and `placement`:
  the product's spend of a day is the sum of its `direct` rows. The product is found in the catalogue by `nmId`.
- **What profit counts:** a product's profit counts its attributed spend; the marketplace's and the business's profit count the billed spend
  of `upd` by the day of `updTime`, and the part of it no product is given shows as «Реклама, не относится к товару». Spend tied to a
  card of several sizes is split between the sizes by the units each sold in the period, a kopeck left by the rounding to the larger
  part; when no size sold in the period it is no product's (the maintainer, 2026-12-03).
- **Bonuses:** `paymentType` `Бонусы` and `Кэшбэк` are counted like the rest, as Wildberries bills them, and shown as «из них оплачено
  бонусами и кэшбэком Wildberries»: whether the owner counts them as a cost is not documented (WSM E3), and counting them keeps profit from
  being shown larger than it may be.
- **Once a day** the last 7 days are read again, because whether a past day's figures change is not documented (WSM E, «Refreshing the
  totals»); **history**: 12 months back, 31 days a window, a window at a time within the budget; how far back Wildberries answers is not
  documented, so a refused window ends the history and the card says so in Wildberries' words.
- **The token:** «Продвижение» opens the three methods («Для доступа к методам используйте токен для категории Продвижение», WSM E). A token
  without it is still accepted; the card says «Без категории «Продвижение» wyo не видит расходы на рекламу Wildberries, и прибыль считается
  без них — добавьте эту категорию токену в кабинете Wildberries». The host `advert-api.wildberries.ru` joins the adapter's declared hosts.
  A test token reads nothing here: Wildberries gives these methods no sandbox (WSM E).

## C. Ozon — the advertising cabinet, through the second key

- **What the second key is, how it is got, and what it is for** — the texts of the account's card, written from OPA 2 (p.1):
  - «Ключ рекламного кабинета Ozon — необязательный второй ключ. С ним wyo видит, сколько стоила реклама Ozon по каждой кампании и каждому
    товару, и вычитает расходы на рекламу из прибыли товара. Без него wyo считает прибыль Ozon по начислениям Ozon, но не знает, на какие
    товары ушли деньги за рекламу. Ключ только для чтения статистики: wyo не создаёт кампаний и не меняет ставок».
  - The steps (`KeyHelpSteps`), in Ozon's words: «В личном кабинете Ozon перейдите на страницу Настройки → API-ключи» (the link
    `https://seller.ozon.ru/app/settings/api-keys?currentTab=performanceApi`); «При необходимости создайте сервисный аккаунт: нажмите
    Создать новый аккаунт»; «Нажмите на название сервисного аккаунта»; «Нажмите Добавить новый ключ»; then copy «client_id» and
    «client_secret» into the two fields. The «?» of «Client ID рекламного кабинета» says it looks like «…@advertising.performance.ozon.ru»
    (the example of p.2).
  - What OPA does not document is said plainly where it matters: who may create a service account and whether a key can be limited to
    reading are not described by Ozon (OPA gap 3), so the card does not promise either.
- **The token:** `POST https://api-performance.ozon.ru/api/client/token` with `client_id`, `client_secret` and `grant_type`
  `client_credentials` answers `access_token` and `expires_in` (the example: 1800 seconds) (OPA 2). wyo asks a token only when it reads,
  keeps it **in memory only** — never in the database, a log, the journal or an answer —, and asks a new one when `expires_in` is near its
  end or the token is refused. The refusal's status is not documented (OPA gap 1): any refusal of a call with a token asks one new token,
  once; a refusal of the token request itself marks the second key «не принят» on the card with Ozon's answer. Saving the second key asks
  one token, which is the key's check. The address `api-performance.ozon.ru` joins the Ozon adapter's declared hosts; the route table marks
  the token request as reading (`ozonReadings` of `internal/exchange/ozon_alone_test.go` gains it with the other paths of this section).
- **Campaigns:** `GET /api/client/campaign`, page by page («Пагинация начинается с единицы») — `id`, `title`, `state`, `paymentType`,
  `advObjectType`, `placement` (OPA 6).
- **Billed spend per campaign per day:** `GET /api/client/statistics/expense` (`GetCampaignExpense`; `campaignIds`, `dateFrom`, `dateTo`) —
  «Формат отчёта — CSV», «Отчёт содержит: идентификатор кампании, дата, название, расход, расход с абонентского счёта, расход бонусов»
  (OPA 4.1). Its JSON form `/json` is not a method of the file, so the CSV form is read. The file names no column of it (OPA gap 6; its
  answer's schema holds only `contentType`), so the six columns are read in the order the file lists them, the header's number of columns is
  checked, and a header of another shape stops the reading with a note on the card and Ozon's header in the journal row; «After the
  release» checks the real header.
- **Attributed spend:** pay-per-click — `POST /api/client/statistics/products/sku` per `sku` per day (`expense` «Расход в рублях»), «Не
  расходует лимиты Performance API»; its `dateFrom` is «не раньше предыдущего дня» (OPA 4.3), so wyo reads yesterday each day and keeps it,
  and the history of this part starts on the day the second key is saved (OPA gap 7). Pay-per-order — `POST
  /api/client/statistic/orders/generate` (the chosen products) and `GET /api/client/statistics/all_sku_promo/orders/generate` (all
  products): asynchronous reports, then `GET /api/client/statistics/{UUID}` until `state` is `OK` or `ERROR`, then `GET
  /api/client/statistics/report?UUID=…` (OPA 5), a CSV read by its column names — «дату; ID заказа; номер заказа; SKU; SKU продвигаемого
  товара; …; расход, ₽» (OPA 4.6). Which of the two SKUs the spend belongs to is not documented (OPA gap 16): wyo gives it to «SKU
  продвигаемого товара», the product the owner advertised. Banners and video banners give spend per campaign only (OPA 4.7): no product.
- **What profit counts — once:** Ozon's money is counted from its accruals (Plan 11), and those hold advertising paid from the balance under
  Ozon's own names (OSM I3: «услуги продвижения товаров», «Трафареты», «Продвижение в поиске» …). Whether everything the advertising cabinet
  shows — the spend «с абонентского счёта» and «бонусов» among it — is in the accruals is not documented (OPA gap 15, OPA 10). **The
  cautious choice: the marketplace's and the business's profit keep counting Ozon's accruals only, so no rouble counts twice; the
  advertising cabinet's billed spend is shown beside them as «по рекламному кабинету Ozon», and a product's profit counts its attributed
  spend.** «After the release» checks a real month; if the cabinet's spend is not in the accruals, a follow-up counts it, by the same rule
  as Wildberries.
- **Limits** (OPA 3): «Общий лимит на количество запросов в сутки — 100 000» — whose it is is not documented (gap 5), so wyo counts every
  call of every Ozon account against one 100 000; exports: 62 days, 10 campaigns, **one at a time per account**, 2 000 in 24 hours — and
  since whether `expense` counts as an export is not documented (gap 6), every request of this section except `products/sku` and the token
  is counted as one export per campaign it names, one at a time.
- **Once a day** after 10:00 Moscow time the last 7 days are read again (when a day's figures are final is not documented, OPA gap 11);
  **history**: 12 months back for `expense` and the pay-per-order reports, 62 days a window, one export at a time; a refused window ends the
  history.

## D. Яндекс Маркет — nothing new to read

- Яндекс Маркет's money document (Plan 11's «Отчет по стоимости услуг») already holds its advertising: the sheet `boost` («Буст продаж,
  оплата за продажи») per order with `ORDER_ID` and `SHOP_SKU`, and the sheets `shelf`, `cpm-boost`, `product-banners`, `banners`, `pushes`,
  `popups`, `mailing`, `web`, `tv`, `yandex-market`, `pads` per campaign with `CAMPAIGN_ID`, `CAMPAIGN_NAME`, `SERVICE_DATE` and
  `BONUS_PAID` (YSM B1). The statistics reports of boost, shelves and banners show the same money again (YSM F, «Read twice»), so none is
  read. Plan 10's preliminary `commissions[]` of the type `AUCTION_PROMOTION` («буст продаж с оплатой за продажи», YSM E2) is the same spend
  before the report.
- This plan **moves those rows from «Прочее» to «Реклама»**: the `boost` rows and `AUCTION_PROMOTION` are a product's attributed spend and
  its billed spend at once; the campaign sheets are billed spend per campaign with no product.
- The level «Просмотр финансовой информации и отчётности» (Plan 11) is what it needs; Plan 11's note on the card gains «и расходы на
  рекламу».

## E. Profit, and the one rule against counting twice

- **One rule, in the profit function:** advertising money is counted from the marketplace's money document wherever the document holds it
  (Яндекс Маркет, Ozon); where it does not (Wildberries), from the advertising account's own list of charges. Attributed spend never adds
  money: it only says which product's profit carries it. Constitution XIV states the rule; `TestAdvertisingIsCountedOnceForEveryMarketplace`
  proves it with a made-up month of all three.
- **«Реклама»** becomes a kind of charge of Plan 11's list: on a marketplace's card, «Реклама» with «из них не относится к товару» and «из
  них оплачено бонусами»; for Ozon with the second key, the line «по рекламному кабинету Ozon» beside it.
- **A product's profit** counts its attributed spend; the tax of profit (Plan 10) is counted after advertising.

## F. Rules R3, R4 and R5, proven here

- **R3:** the made-up day reaches only the fakes, the fake Ozon advertising cabinet among them;
  `TestNoAdvertisingMethodThatWritesIsGeneratedInThisRepository` (`internal/archtest`) — no generated method of the three files' advertising
  parts creates, changes, stops a campaign or sets a bid; `TestNoCampaignIsChangedOnAnyMarketplace` — the fakes' call logs hold no writing
  method.
- **R4:** the canary test covers the second key and the token: neither appears in a log, the journal, an answer, an error or the database
  outside the secret store (the token nowhere at all); the second key is shown only by its last four characters.
- **R5:** the hour test of Wildberries gains the advertising group at three requests a minute beside the orders, sales and reports;
  `TestADayOfOzonAdvertisingReadingsNeverExceedsItsLimits` — one export at a time, at most 10 campaigns and 62 days an export, within 2 000
  a day and 100 000 requests; every timer spread by a few random seconds.

## G. How often, and the budget

| What | How often | Source of the period |
| --- | --- | --- |
| Advertising of Wildberries and Ozon, the last 7 days | once a day | the high-level plan («money rows once a day»); WSM E, OPA gap 11 |
| Ozon's pay-per-click spend per product | once a day, yesterday | OPA 4.3 («не раньше предыдущего дня») |
| History of 12 months | once per account (for Ozon, once the second key is saved), a window at a time within the budget | the maintainer's answer to question 5 |

The engine gains one job, **`advertising`**; `internal/testkit/synckit/synckit_test.go` gains it.

## H. The owner's view and the instructions

- **«Прибыль» → «По маркетплейсам»:** each card's «Реклама» (`ChargeBreakdown`) opens «Рекламные кампании» (`AdvertisingCampaignList`): each
  campaign with its marketplace's name of it, its billed spend in the period and the part paid by bonuses; for Ozon with the second key, the
  cabinet's spend beside the accruals, with the «?»: «Деньги Ozon wyo считает по начислениям Ozon, и расходы на рекламу с вашего баланса уже
  в них. Рекламный кабинет показывает, на какие кампании и товары они ушли, поэтому второй раз они не вычитаются».
- **«По товарам»:** a column «Реклама» (attributed spend), with the «?»: «Сколько маркетплейс списал за рекламу этого товара в выбранном
  периоде. Реклама кампании, которую маркетплейс не относит к товарам, — например, баннер магазина, — уменьшает прибыль маркетплейса, но не
  прибыль товара»; the row's details list the campaigns.
- **«Маркетплейсы»:** the Wildberries card's note of section B; the Ozon card gains the section «Ключ рекламного кабинета Ozon»
  (`SecondKeySection`): the texts and steps of section C, the two fields (`KeyForm`), «Сохранить», and once saved its state
  (`AccountStateBadge`), its last four characters, «Заменить» and «Удалить ключ» (`ConfirmationModal`: «wyo перестанет читать рекламный
  кабинет Ozon; уже прочитанные расходы останутся»). An Ozon account without the second key shows on «Прибыль» one note, not an error:
  «Чтобы видеть рекламу Ozon по товарам, добавьте ключ рекламного кабинета на карточке аккаунта Ozon» with a link to the card.
- **`README.md`**, section «Прибыль»: advertising at each marketplace — where wyo reads it, what counts once and why, bonuses, what «не
  относится к товару» means, with a worked example; section «Подключение Ozon» gains «Ключ рекламного кабинета» step by step (what it is,
  how to get it, what it is for, how to remove it); «Подключение Wildberries» gains the category «Продвижение». `docs/wildberries.md`,
  `docs/ozon.md` (the advertising cabinet: address, token, limits, methods), `docs/yandex.md` gain what this plan reads or regroups.
- **The constitution (MINOR):** principle XIV gains the rule of section E and: an account's second key is its own entry of the secret store
  under rule R4; a token got from a key lives in memory only; no advertising method that writes is generated. Principle VI names its one
  exception: the token request of Ozon's advertising cabinet, which its file describes only in text, is written by hand in one function.

## I. Data, code, tests

**Data — one migration, `<next>_advertising`:** `advertising_campaigns` (the account, the marketplace's number, the name, the kind in the
marketplace's words); `advertising_spend` (the account, the campaign, the day, billed or attributed, the product's numbers when given, the
amount and the bonus part in kopecks, when read); `account_second_keys` (the account, the secret's name in `secrets`, its shown field —
Ozon's advertising client ID —, its state, its last check and refusal, when saved); `sales.day_only` (section J: a record whose marketplace
gave only its day keeps that day in every zone). Plan 11's `charges` rows of Яндекс Маркет's advertising
sheets get the kind «Реклама» by the profit function, not by a change of stored rows. The upgrade test runs from the snapshot of Plan 11's
release, written first if missing.

**The wyo server's own API** (`api/wyo.yaml`): `GET /api/v1/profit` and `/profit/products` gain «Реклама»; `GET
/api/v1/advertising/campaigns` (period, account); `PUT` and `DELETE /api/v1/accounts/{id}/second-key` (the answer names the key only by its
last four characters).

**Code:** `internal/marketplace` (`advertising.read`, `AdvertisingKey`, `AdvertisingInMoneyDocument`), `internal/marketplace/wildberries`
(the advertising readings), `internal/marketplace/ozon` (a sub-package for the advertising cabinet: the token, the readings, the reports),
the generated package of `api/ozon/performance-api.json`, `internal/accounts` (the second key: save, check, replace, remove),
`internal/advertising` (new: the job; names no marketplace), `internal/profit` (the kind and the rule of section E), the fakes
(`internal/fakes/wildberries`: the campaign lists, `upd`, `fullstats`; a fake Ozon advertising cabinet beside the fake Ozon, on its own
address: the token with its expiry, the campaigns, `expense`, `products/sku`, the reports from generation to the CSV, with control calls
that add spend and refuse a token).

**Components created:** `AdvertisingCampaignList`, `SecondKeySection` (an account's optional second key: why, how, the form, the state,
replace, remove — drawn from `Description.AdvertisingKey`, never from a marketplace's name). **Components reused:** Plan 11's
`ChargeBreakdown`, `MoneyDocumentList`; Plan 10's `ProfitTotals`, `ProfitProductTable`, `MoneyAmount`, `PeriodPicker`; `KeyForm`,
`KeyHelpSteps`, `AccountCard`, `AccountStateBadge`, `ConfirmationModal`, `HelpTooltip`, `NoteBox`, `CollapsibleSection`, `RowDetailsPanel`,
`DataList`, `EmptyState`, `StatusBadge`; in Go the one caller, budget, journal, gate, contract suite, secret store, kopecks function, profit
function.

**Tests** (written first, failing first):

- **Go, each adapter against its fake:** Wildberries' campaign list, `upd` and `fullstats` windows, a product's `direct` rows summed and
  other rows ignored, the bonus types, a refused window, the token without «Продвижение»; Ozon's token got, expired and refused, the second
  key saved, checked, replaced and removed, `expense` with its three columns, `products/sku` for yesterday, a pay-per-order report from
  `NOT_STARTED` to the CSV and to `ERROR`, the exports kept one at a time, a column missing from the answer; Яндекс Маркет's sheets moved to
  «Реклама»; the contract suite's cases.
- **Go, profit:** `TestAdvertisingIsCountedOnceForEveryMarketplace`; attributed spend in a product's profit; spend with no product in the
  marketplace's profit only; the tax after advertising.
- **The tests of section F; the upgrade test.** `internal/exchange/ozon_alone_test.go`'s `ozonReadings` gains the advertising cabinet's
  paths; every new Go file keeps at least 84 % of its statements tested — the error paths (a refused token, a report in `ERROR`, a broken
  CSV, a window refused, the second key's failed save) are planned as test cases from the start.
- **Interface unit tests:** each new component once in every state; no `as const` list in a test (the Mac gate's `svelte-check` fails it);
  the policy tests (the marketplace-name policy: `SecondKeySection` names no marketplace) and `readme-policy`.
- **Browser tests:** the second key added, refused, replaced and removed on the Ozon card; «Реклама» on «По маркетплейсам» with campaigns;
  «Реклама» on «По товарам»; the note of an Ozon account without the second key; a Wildberries token without «Продвижение»; every new state
  swept at 390 × 844 and the wider widths.

## J. The time zone the owner chooses (register item 52, the maintainer, 2026-12-03)

- **The setting:** «Настройки» gains the section «Часовой пояс» (`SectionForm`, one `SelectBox`): the zones offered are the maintainer's
  answer of 2026-12-03 (below, «The list»). Until the owner saves one, wyo counts in Moscow's time (`Europe/Moscow`) and says so: on the
  line under the header and in the section («Часовой пояс не выбран: wyo считает по московскому времени»). The zone is kept in `settings`
  (`time_zone`, an IANA name such as `Asia/Novosibirsk`); the wyo server carries the zones' data inside it (`time/tzdata`), so it never
  depends on the server's own files of zones.
- **The line under the header** (`ZoneClock`, new component): directly under the top bar, at the left, 5–10 pixels below it, in small
  letters of a light tone at about 70 % opacity that still contrasts the page's background; it shows the current time and the zone
  («14:05 · Новосибирск, UTC+7»), changes with the minute, and does not make the top bar taller. It is drawn on every page of the signed-in
  part, at every width, the phone's included.
- **Every date and time the wyo interface shows follows the zone** (the maintainer: «Every date and time»): the one formatting module
  (`src/lib/i18n/format-date.ts`) writes every moment in the chosen zone; «Прибыль»'s presets («7 дней», «Этот месяц» …) and the first day
  of a new cost price are counted in the zone's today (`src/lib/profit/period.ts`); the journal, the orders, their deadlines, «Обзор» and
  every other page follow by that module. A calendar day (`YYYY-MM-DD`) stays the day it is.
- **The days of the sales follow the zone:** a record whose marketplace gives its moment is counted on the day of that moment in the chosen
  zone; when the owner changes the zone, the wyo server rewrites the day of every such record from its moment, in the same transaction that
  keeps the new zone (and once at the first start after the upgrade, from the days the records were cut in before). **An amount a
  marketplace gives only for a whole day** — a charge of a money document (Wildberries' weekly report and Яндекс Маркет's report of
  services name days, not hours), a day of advertising spend, an Ozon accrual that names only its day (`Sale.DayOnly`, kept as
  `sales.day_only`) — **stays on that day** whatever zone is chosen, because the marketplace does not say at which hour of the day it
  counted it, so it cannot be moved to another day; these days are Moscow's (the marketplaces' own). The «?» of the period on «Прибыль» says
  so with an example.
- **The wyo server's own days follow the zone too:** «today» of «Прибыль»'s default period, of a new cost price and of the orders'
  deadlines is the zone's today (`internal/zone`, one holder of the current zone read by the engine and the API). The night jobs of the
  wyo server (copies, the journal's prune, the look for updates) keep their own times: they are no date the interface shows.
- **API:** `GET /api/v1/meta` gains `timeZone` (`{ name, chosen }`); `PUT /api/v1/settings/time-zone` (`{ zone }`, a zone of the list,
  else `422 time_zone_unknown`).
- **Tests:** `TestTheDayOfARecordFollowsTheZoneAndADayOnlyAmountKeepsItsDay`, `TestChangingTheZoneRewritesEveryRecordsDayInOneTransaction`
  (`internal/store`); `TestAnUnchosenZoneIsMoscowAndSaysSo` (`internal/zone`); the API's cases; `format-date.test.ts`, `period.test.ts`,
  `ZoneClock` and the settings section in their own tests; the browser test: the zone chosen on «Настройки» moves the line, a journal
  time and «7 дней»; the screen sweep at 390 × 844 with the line.
- **The list:** every zone of the world — the 418 rows of the IANA list `zone.tab`, one per country and zone — from the west to the
  east, with a search box (the maintainer, 2026-12-03; `internal/zone/list.go`, the copied `Combobox`). A zone is named by wyo's own
  text (Russia's 11 main zones) or by the browser's short name of it: the country, or the city in a country of several zones.

## K. One seller's accounts share the seller's limits (register item 51, the maintainer, 2026-12-03)

- A second account of a seller already added is accepted, as today (`internal/accounts/accounts.go`, `Create`). The marketplaces count
  their limits per seller (Wildberries per seller profile, Ozon per Client ID, Яндекс Маркет per cabinet), so **every budget of the
  caller is kept per seller** — the marketplace's code and the seller profile the key was found to belong to (`SellerProfileID`) — and per
  account only for a key whose seller is not known yet: the accounts of one seller draw from one budget, so together they never send more
  than the marketplace allows that seller, and each reads more slowly the more accounts share it (the maintainer: «More shops, less
  requests per shop»). Rule R5 holds for them.
- **Test:** `TestTwoAccountsOfOneSellerShareTheSellersBudget` (`internal/sync`), with a made-up hour of two accounts of one seller
  against the fake's own arithmetic; README «Подключение»: two accounts of one seller read more slowly.

## Stages, smoke test, gate

1. Stage 0, the premises. 2. The migration. 3. The contract's part, the second key and the contract suite. 4. The generated readings and the
   fakes. 5. Wildberries' readings. 6. Ozon's advertising cabinet and the second key. 7. Яндекс Маркет's regrouping. 8. The profit
   function's rule.
   9. The wyo server's own API. 10. The page, the card section, the notes. 11. The tests of section F and the budget tests. 12. The time
   zone (section J) and one seller's budget (section K). 13. The README, `docs/`, the help texts, the constitution. 14. The smoke test,
   then the gate.

- A progress checklist naming each stage's work is printed after every stage.
- **Smoke test** (the `smoke-testing` skill; locally, the built wyo server with the fakes): an account of each marketplace with a month of
  advertising; the Ozon second key added, then a refused one, then removed; «Реклама» on both tabs; the line under the header before a
zone is chosen (Moscow, «не выбран»), then a zone chosen on «Настройки» and the line, a journal time and «7 дней» following it; every page at a computer's width and at
  390 × 844 with screenshots; the console, the raw-key check (the second key and the token too) and the outside-request check after every
  screen; the fakes' call logs hold no writing method.
- **Gate:** focused runs first; `pnpm remote:gate` on the Mac mini once for the committed HEAD; a failure fixed with focused runs and the
  gate again; the smoke test; **before the push** `gitleaks detect --redact --config .gitleaks.toml --log-opts origin/main..HEAD`; the check
  of rule R1; squash; push; the pull request; the merge when the run's own conclusion is `success`; the release watched; `main` pulled; the
  report with «Found while implementing»; the register updated.

## After the release — the checks with the first real accounts (register item 48)

Only reading calls: Wildberries — the unit of `updSum`, what `Бонусы` and `Кэшбэк` are, whether a past day's `fullstats` changes, how far
back `upd` and `fullstats` answer, whether the sum of `fullstats` agrees with `upd` (WSM E); Ozon's advertising cabinet — the token's
refusals and `expires_in` (OPA gaps 1–2), who may create the key (gap 3), the answer at a limit and whose the 100 000 are (gaps 4–5),
whether `expense` counts as an export and its CSV header (gap 6), what «не раньше предыдущего дня» refuses (gap 7), VAT in «расход» (gap
8), how the three spend columns add up (gap 10), when a day is final (gap 11), the report's `link` (gap 12), **whether the cabinet's spend
is in the accruals** (gap 15) and which SKU carries pay-per-order spend (gap 16); Яндекс Маркет — whether `SERVICE_PRICE` of an advertising
sheet includes `BONUS_PAID`.

## Not in this plan (each goes to the register at the merge, with its reason)

- **Changing advertising** — campaigns, budgets, bids: «Left out on purpose» (2026-11-17).
- **Advertising statistics** — shows, clicks, orders from advertising, the share of advertising in revenue — the maintainer, 2026-12-03:
  «Leave them out, keep in register for next plans» (register item 53); the readings of this plan bring some of it and nothing of it is
  shown.
- **Wildberries' media campaigns** (banners, `advert-media-api.wildberries.ru`, WSM E6): per banner, not per product; the maintainer,
  2026-12-03: «Leave them out, keep in register for next plans» (register item 54); the card's «?» says they are not counted. Ozon's search phrases («Метод находится на стадии тестирования», OPA 4.6) and the OAuth alternative
  of Ozon's advertising cabinet (OPA 2).
- **A new register item 48, «The checks of Plan 12 on the first real accounts»,** holds «After the release».

## Rules for every AI agent implementing this plan

1. Follow `~/.agents/AGENTS.md` and `AGENTS.md`; read the constitution and the register before the first edit.
2. Use `go-testing`, `sveltekit-testing` and `smoke-testing`; tests first, failing first; never change what a test checks to make it pass;
   the tests that list the engine's jobs, Ozon's readings and the generated methods exactly gain the new names in the same change.
3. `pnpm` and the scripts of `package.json` only; no command over 2 minutes except a run in GitHub Actions; heavy checks only by the main
   agent; at most 3 subagents, each told these rules.
4. ONE new migration; no applied migration edited; no key, no token and no buyer datum in a log, a journal row, an answer or an error.
5. Everything is a component and is reused: one caller, budget, journal, gate, secret store, contract suite, kopecks function, profit
   function; Plans 10 and 11's components; `SecondKeySection` drawn from the adapter's description. Every subagent prompt repeats this rule.
6. Nothing marketplace-specific outside `internal/marketplace/<code>`, its fake and the message keys `marketplace.<code>.*`; no fulfilment
   product named anywhere (rule R1) — the check before every push.
7. **Nothing is written to a marketplace, ever**: no campaign created, changed or stopped, no bid set.
8. No test, no development run and no pipeline run calls a real marketplace. A fact about a marketplace is written only from its official
   documents (WSM, OSM, OPA, YSM); a gap is marked "not sourced", gets the cautious choice, and goes to «After the release». The description
   files are never edited.
9. An issue found on the way is fixed in this plan at once, or goes to the register with its reason; the report lists every finding.
10. Every visible text is a key of `messages/ru.json`, written by the help-text rules; a marketplace's words are shown as it gives them; no
    sentence in Go. Name the program every time. Code is written mobile-first (390 × 844 first).
11. One branch, one commit, no `!` and no `BREAKING CHANGE:` without the maintainer's yes; a progress checklist after each stage; the final
    report starts with Done / Not Done.

## Estimate (inference, not a sourced fact)

One contract part and a second key in the contract, three generated Wildberries methods, one new generated package of about eight methods
for Ozon's advertising cabinet and its token written by hand, one fake service, three tables, two components. Ozon's advertising cabinet —
the token, the asynchronous reports and their limits — is the largest work.
