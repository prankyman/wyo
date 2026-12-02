# Ozon for Stage 3 «sales and money»: which official method gives sales, returns, commission, logistics and other charges, and advertising spend (read 2026-12-02)

> Scope. For wyo Stage 3 the wyo server must read from Ozon, with the seller's own key and never writing: sales and returns, Ozon's
> commission, logistics and every other charge deducted from the seller, and advertising spend; the owner types a cost price per
> product and wyo shows profit per product and per marketplace. This file says, for each need A to I, which official Ozon method gives
> it and everything a plan needs to build the reading. Every fact is quoted from Ozon's own description file (OpenAPI, `info.version`
> 2.1, 497 methods, saved 2026-11-18) or Ozon's table of roles (a PDF dated by Ozon 15 August 2024), with the JSON place and the day
> read (2026-12-02). Anything the documents do not say is marked **not documented** and listed in section «Not documented». A reading
> that is not a quotation is marked **Inference**. Nothing was called at Ozon (no key was used); the only addresses fetched were
> public description files. Ozon refuses this server's automated downloads of its own site (see section I).

## Sources

| Cite | What | Address or path | Read | SHA-256 |
| ---- | ---- | --------------- | ---- | ------- |
| **[JSON]** | Ozon's own Seller API file, `info.version` 2.1, 497 methods, 4 378 503 bytes, saved by the maintainer from a browser on 2026-11-18 | `/home/igor/projects/wyo/api/ozon/seller-api.json` (Ozon's address `https://docs.ozon.ru/api/seller/swagger.json`); place written as method path + JSON place, e.g. `/v3/finance/transaction/list` `post.description` | 2026-12-02 | `57f27f1a08d09f75473601183b8ee2d0f2e3336c084ca295d41d4969a0be8b2f` |
| **[NEWS]** | Ozon's dated list of changes, inside [JSON] as the tag `News` (`tags[name=News].description`); cited by its day | same file | 2026-12-02 | (same) |
| **[JSON2]** | Ozon's own Seller API file, the newer copy: `info.version` 2.1, 500 methods, 4 429 779 bytes, saved by the maintainer from a browser on 2026-12-02 (10:26) | `/home/igor/projects/wyo/docs/marketplaces/ozon_swagger_dec_2_2026.json` (Ozon's address `https://docs.ozon.ru/api/seller/swagger.json`); Plan 10 moves it to `api/ozon/seller-api.json` | 2026-12-02 | `3ef3bedb5cf57c5a89caf52bcf6d08cc62a4074ba28ce89ef3ddc059bcb14ba2` |
| **[ROLES]** | Ozon's table of roles «Маппинг ролей и методов Seller API» (page `https://dev.ozon.ru/start/300-Mapping-rolei-i-metodov-Seller-API/`, dated by Ozon 15 August 2024), 24 pages; printed by the maintainer from that page on 2026-11-18 (the PDF's creation date `D:20261118154656`), so on 2026-11-18 Ozon's page still showed the table of 15 August 2024: no newer table exists to save; text pulled out of the PDF by a small stdlib script (no PDF tool is installed), page numbers are the PDF's | `/home/igor/projects/wyo/docs/marketplaces/Ozon - Маппинг ролей и методов Seller API – Ozon for dev.pdf` | 2026-12-02 | `f90ef12221a2bc76549516c4edb52d71c4b656d126c3700b7ec36555e962bb65` |
| **[GH]** | A newer copy of Ozon's file kept by a third party (NOT official), used only to see changes: `https://github.com/vispar-tech/ozon-seller-api-schema`, file `schemas/ozon-seller-api-openapi.json`; downloaded from `https://raw.githubusercontent.com/vispar-tech/ozon-seller-api-schema/main/schemas/ozon-seller-api-openapi.json` (HTTP 200); 4 399 284 bytes; the repository's newest commit read from the GitHub API straight after was `0c257e326d85`, 2026-11-26 06:26 UTC, «chore: update schema (2026-11-26)» | a copy kept for the day | 2026-12-02 | `648412a90aca7e4c95fbd271926947be080d44053efea3a85979e9b0190faa12` |
| **[PERF-3P]** | A THIRD PARTY's copy of Ozon's Performance API file (advertising) inside the repository `https://github.com/MissiaL/ozon-api` (latest commit `2f240188c7a6`, 2026-10-18), file `references/ozon-performance-openapi.json`, 319 140 bytes. Its `x-source` says it was taken from `https://docs.ozon.ru/api/performance/swagger.json` on 2026-10-18 with the original's SHA-256 `c0a023d3b3b221eba166aede9837754e573ab788303b6ae38841955db8e3b1c0`; the copy was «enriched» by its keeper (Russian tags, `x-ozon-section`), so it is NOT byte-identical to Ozon's file and is NOT official. Used only to see what the official file probably holds. | `https://raw.githubusercontent.com/MissiaL/ozon-api/main/references/ozon-performance-openapi.json` and `.../references/index-performance.md`; copies kept for the day | 2026-12-02 | json `08157c517207b87adf7921a4916f73b7576ba7af4b7841c346c9eb00e557ef7d`; index `75a0f31811c7d6363c9eb86ab468a3af12238a075be6789288fe66c646c1b47c` |
| **[RES1]** | `.agents/research/ozon-official-seller-api-check-2026-11-18.md` (limits, roles, `/v1/roles`) | repository | 2026-12-02 | n/a |
| **[RES2]** | `.agents/research/marketplaces-stock-official-documents-check-2026-11-21.md`, Part O (headers, sections 7 and 8) | repository | 2026-12-02 | n/a |
| **[REG]** | `.agents/backlog.md`, item 31 «Ozon's FBO orders older than 30 days» | repository | 2026-12-02 | n/a |

Two general facts of [JSON] used throughout: «Seller API работает по UTC» (`tags[name=Getting started]`); «Если лимит не указан в описании
метода, вы можете сделать не больше 50 запросов в секунду с одного Client ID» and `429 Too Many Requests` with the headers
`Ratelimit-Remaining` and `Retry-After` (`tags[name=Limits]`).

**The finance part of Ozon's API is moving, and the file the repository holds is already behind** (details in A, B and the comparison at
the end of this section):

- `/v3/finance/transaction/list` and `/v3/finance/transaction/totals` carry a warning: «Метод устаревает и будет отключён 8 сентября
  2026 года. Переключитесь на /v1/finance/accrual/postings, /v1/finance/accrual/types, /v1/finance/accrual/by-day» [JSON, both
  `post.description`; NEWS 14 July 2026; the date was earlier 6 July 2026, NEWS 6 May 2026]. The date is past (today is 2026-12-02);
  both methods are still in [JSON] (saved 2026-11-18) and in [GH] (2026-11-26). Whether they still answer: **not documented**.
- `/v2/finance/realization` and `/v1/finance/realization/posting` are marked `deprecated: true`: «17 января 2027 года отключим метод»
  [JSON; NEWS 17 November 2026]. Their replacements are three beta methods `/v1/report/finance/realization/list`,
  `/v1/report/finance/realization/number/create` and `/v1/report/finance/realization/number/posting/create`, read with
  `/v1/report/info`.
- The three replacement methods for transactions and the three for realization are all in the group «Бета-методы». Ozon on beta methods:
  «Такие методы могут работать нестабильно, а их запросы и ответы могут меняться. Об изменениях в работе бета-методов уведомляем за
  неделю в сообществе разработчиков Ozon for dev.» «Бета-методы доступны по API-ключам в зависимости от вашей роли.»
  [JSON, `tags[name=BetaIntro]`].

### Comparison of [JSON] with [GH] (both read as JSON, `$ref`s resolved, 2026-12-02)

Both have the same 497 paths, the same `info` and `servers`; the tags `Limits`, `Process`, `Auth`, `Getting started`, `BetaIntro`,
`Environment` are identical; the tags `News` and `Errors` differ (new entries below). Method by method (all selected methods compared;
`0` = identical):

| Method | Differences |
| ------ | ----------- |
| `/v3/finance/transaction/list`, `/v3/finance/transaction/totals`, `/v1/finance/accrual/types`, `/v2/finance/realization`, `/v1/finance/realization/posting`, `/v1/finance/realization/by-day`, `/v1/report/finance/realization/list`, `…/number/create`, `…/number/posting/create`, `/v1/finance/cash-flow-statement/list`, `/v1/finance/products/buyout`, `/v1/finance/compensation`, `/v1/finance/decompensation`, `/v1/finance/mutual-settlement`, `/v1/finance/balance`, `/v3/posting/fbs/get`, `/v4/posting/fbs/list`, `/v3/posting/fbs/list`, `/v2/posting/fbo/list`, `/v1/returns/list`, `/v2/returns/rfbs/list`, `/v1/analytics/data`, `/v1/roles`, `/v1/report/placement/by-products/create`, `…/by-supplies/create`, `/v1/report/marked-products-sales/create`, `/v1/finance/document-b2b-sales`, `/v3/product/info/list`, `/v1/seller/info` | none |
| `/v1/finance/accrual/postings` | [GH] description starts with «Чтобы получить полный список начислений, используйте вместе с методом /v1/finance/accrual/by-day.» |
| `/v1/finance/accrual/by-day` | [GH] description adds «Чтобы получить полный список начислений, используйте вместе с методом /v1/finance/accrual/postings.» and «Если вы запрашиваете информацию о начислениях за недавнюю дату, состав ответа может меняться из-за появления новых начислений.»; `last_id` of the answer adds «Если параметр пустой, начислений больше нет.» |
| `/v3/posting/fbo/list`, `/v2/posting/fbo/get` | [GH] adds `is_extra_packed` and `is_sealed` (booleans) to the answer (NEWS 23 November 2026) |
| `/v5/product/info/prices` | the switch-off of `total` moved from 23 November 2026 to 7 December 2026 (NEWS 23 November 2026); same for `/v4/product/info/stocks` and `/v3/product/list` |
| `/v1/report/info`, `/v1/report/list` | only example addresses (`ir.ozone.ru` → `ir-20.ozone.ru`) |

New [NEWS] entries in [GH] (not in [JSON]): 25 November 2026 «`/v1/finance/accrual/postings`, `/v1/finance/accrual/by-day` — Обновили
описание методов» and new error words for two methods outside this research; 24 November 2026 `/v1/posting/cutoff/set` to be switched
off 20 December 2026; 23 November 2026 as above; 19 November 2026 «`/v1/finance/accrual/by-day` — Обновили описание метода. Обновили
описание параметра `last_id` в ответе метода». **No method newly marked deprecated among the finance, returns, posting and price methods
of this research, and no new switch-off date among them** other than the `total` date moved to 7 December 2026.
**Consequence:** the repository's file lacks Ozon's descriptive updates of 19 and 25 November 2026 for the two accrual methods the
plan will most likely rest on; the maintainer should save Ozon's own newest file before the plan is written (section «Files»).

### The official file of 2026-12-02 ([JSON2]) against [JSON]

Done after the maintainer saved Ozon's newest file (both read as JSON, 2026-12-02). [JSON2] has 500 methods: the three added are
`/v1/product/marking/gtin/add`, `/v1/product/marking/gtin/delete` and `/v1/product/marking/info/list` (marking of products, outside
this research); none is removed. Nine methods changed, four of them in this research, and **exactly as [GH] showed**, so the
differences above are now Ozon's own:

- `/v1/finance/accrual/by-day` `post.description`: «Чтобы получить полный список начислений, используйте вместе с методом
  /v1/finance/accrual/postings.», «Если укажете `last_id` в запросе, передайте значение `date` из предыдущего запроса, иначе вернётся
  ошибка `400 Bad Request`.», «Если вы запрашиваете информацию о начислениях за недавнюю дату, состав ответа может меняться из-за
  появления новых начислений.»; its answer's `last_id`: «Идентификатор последнего значения на странице. Срок жизни идентификатора — 15
  минут. Если параметр пустой, начислений больше нет.» (`components.schemas.finance.v1.GetFinanceAccrualByDayResponse`).
- `/v1/finance/accrual/postings` `post.description`: «Чтобы получить полный список начислений, используйте вместе с методом
  /v1/finance/accrual/by-day.»
- `/v3/posting/fbo/list`: the answer's postings gain `is_extra_packed` and `is_sealed` (booleans; schema `v2FboPosting`).
- `/v5/product/info/prices`: «7 декабря 2026 года отключим параметр `total` в ответе метода. Переключитесь на `total_items`.»
- Unchanged in [JSON2]: the switch-off sentences of `/v3/finance/transaction/list` and `/totals` («Метод устаревает и будет отключён 8
  сентября 2026 года») and of `/v2/finance/realization` and `/v1/finance/realization/posting` («17 января 2027 года отключим метод»);
  the word «Performance» still does not occur in [JSON2].

Gap 4 below («состав ответа может меняться») is therefore Ozon's own statement now: a recent day's accruals may still change.

---

## A. Sales per posting with money

### A1. The old pair: `/v3/finance/transaction/list` and `/v3/finance/transaction/totals` (switch-off announced for 2026-09-08)

- `/v3/finance/transaction/list` — `operationId` `FinanceAPI_FinanceTransactionListV3`, summary «Список транзакций», tag `FinanceAPI`,
  `POST`. Its description: «Возвращает подробную информацию по всем начислениям. Максимальный период, за который можно получить
  информацию в одном запросе — 1 месяц. Если в запросе не указывать `posting_number`, то в ответе будут все отправления за указанный
  период или отправления определённого типа.» and, in the warning: «Используйте метод с последовательной отправкой запросов. Данные
  могут не соответствовать информации в личном кабинете.» [JSON, `post.description`]. `deprecated` is not set in the JSON; the
  switch-off is only in the text and in [NEWS].
- **Request** [JSON, `components.schemas.financev3FinanceTransactionListV3Request`, `FinanceTransactionListV3RequestFilter`]:
  `filter.date.from`, `filter.date.to` (date-time, «Формат: `YYYY-MM-DDTHH:mm:ss.sssZ`»), `filter.operation_type[]` (list in appendix 1),
  `filter.posting_number`, `filter.transaction_type` («`all` — все, `orders` — заказы, `returns` — возвраты и отмены, `services` —
  сервисные сборы, `compensation` — компенсация, `transferDelivery` — стоимость доставки, `other` — прочее»), `page` (required, int64,
  page number), `page_size` (required, int64, **maximum 1000**). About `transaction_type`: «Некоторые операции могут быть разделены во
  времени. Например, при приёме возврата от покупателя списывается стоимость товара и возвращается комиссия, а когда товар
  возвращается на склад, взимается стоимость услуга по обработке возврата.»
- **Answer** `result` [JSON, `FinanceTransactionListV3ResponseOperation`, `financev3FinanceTransactionListV3ResponseResult`]:
  `page_count` («Количество страниц. Если 0, страниц больше нет»), `row_count` («Количество транзакций на всех страницах. Если 0,
  транзакций больше нет»), `operations[]` with:

  | Field (`result.operations[]…`) | Ozon's meaning |
  | --- | --- |
  | `operation_id` (int64) | «Идентификатор операции» |
  | `operation_type` (string) | «Тип операции» — values in appendix 1 |
  | `operation_type_name` | «Название типа операции» |
  | `operation_date` | «Дата операции» (the example shows `"2021-11-01 00:00:00"`) |
  | `type` | «Тип начисления» — the `transaction_type` words above |
  | `accruals_for_sale` (double) | «Стоимость товаров с учётом скидок продавца» |
  | `sale_commission` (double) | «Комиссия за продажу или возврат комиссии за продажу» |
  | `amount` (double) | «Итоговая сумма операции» |
  | `delivery_charge` (double) | «Стоимость доставки для начислений по тарифам, которые действовали до 1 февраля 2021 года, а также начислений для крупногабаритных товаров» |
  | `return_delivery_charge` (double) | «Плата за возвраты и отмены для начислений по тарифам, которые действовали до 1 февраля 2021 года, а также начислений для крупногабаритных товаров» |
  | `posting.posting_number` | «Номер отправления» |
  | `posting.delivery_schema` | «Схема доставки: `FBO` — доставка со склада Ozon, `FBS` — доставка со своего склада, `CROSSBORDER` — доставка из-за рубежа, `RFBS` — доставка по выбору продавца, `FBP` — доставка с партнёрских складов Ozon, `FBOECONOMY` — доставка эконом-товаров со склада Ozon, `FBSECONOMY` — доставка эконом-товаров со своего склада» |
  | `posting.order_date` | «Дата принятия отправления в обработку» |
  | `posting.warehouse_id` | «Идентификатор склада» |
  | `items[].sku` (int64), `items[].name` | «Идентификатор товара в системе Ozon — SKU», «Название товара» |
  | `services[].name`, `services[].price` | `name`: the service names of appendix 2; `price`: «Цена» (double) |

- **What the answer's example shows** [JSON, `post.responses.200.content.application/json.example`]: an operation of type
  `MarketplaceMarketingActionCostOperation`, name «Услуги продвижения товаров», `type` `services`, `amount` `-6.46`, with an EMPTY posting
  (`posting_number` `""`, `warehouse_id` 0), `items: []`, `services: []`. So a promotion charge comes as its own operation with no
  posting and no product. A sale, a return and a delivery charge with a posting are not shown by any example.
- **The `services[].name` list** (appendix 2) holds: logistic services (`MarketplaceServiceItemDirectFlowLogistic` —
  «логистика», `MarketplaceServiceItemReturnFlowLogistic` — «обратная логистика», `…DelivToCustomer` — «последняя миля»,
  `…DirectFlowTrans` — «магистраль», `…ReturnFlowTrans` — «обратная магистраль», `…Fulfillment` — «сборка заказа»,
  `…DropoffFF|PVZ|SC|PPZ`, `…Pickup`, `…DeliveryKGT`, `…ReturnAfterDelivToCustomer` — «обработка возврата»,
  `…ReturnNotDelivToCustomer` — «обработка отмен», `…ReturnPartGoodsCustomer` — «обработка невыкупа»), acquiring
  (`MarketplaceRedistributionOfAcquiringOperation`), storage (`OperationMarketplaceServiceStorage` — «размещения товаров»,
  `MarketplaceReturnStorageService…FbsItem`), promotion (`MarketplaceMarketingActionCostItem`, `MarketplaceServicePremium…`,
  `MarketplaceServicePremiumCashbackIndividualPoints`, `ItemAgentServiceStarsMembership`, `MarketplaceSaleReviewsItem`), marking
  (`MarketplaceServiceItemMarkingItems`), instalment (`MarketplaceServiceItemInstallment`), flexible payments
  (`MarketplaceServiceItemFlexiblePaymentSchedule`), cross-docking (`ItemAdvertisementForSupplierLogistic`), withholding for
  undelivered goods (`OperationMarketplaceWithHoldingForUndeliverableGoods`) and more.
- **How far back the data is kept: not documented** for this method. **How often Ozon updates it: not documented** (only «Данные могут не
  соответствовать информации в личном кабинете»).
- `/v3/finance/transaction/totals` — `FinanceAPI_FinanceTransactionTotalV3`, «Суммы транзакций»: request `date.from`, `date.to`,
  `posting_number`, `transaction_type`; answer `result`: `accruals_for_sale` («Общая стоимость товаров и возвратов в заданный период»),
  `sale_commission` («Сумма комиссии, которая была удержана при продаже товара и возвращена при его возврате»),
  `processing_and_delivery` («Стоимость услуг обработки отправлений, сборки заказов, магистрали и последней мили, а также доставки до
  введения новых комиссий и тарифов с 1 февраля 2021 года»), `refunds_and_cancellations` («Стоимость обратной магистрали, обработки
  возвратов, отмен и невыкупа товара, а также возвратов до введения новых комиссий и тарифов с 1 февраля 2021 года»), `services_amount`
  («Стоимость дополнительных услуг, не связанных напрямую с доставками и возвратами товаров. Например, продвижения или размещения
  товаров»), `compensation_amount` («Компенсации»), `money_transfer` («Начисления за доставку и возвраты при работе по схеме «Доставка
  по выбору продавца»»), `others_amount` («Прочие начисления»). Its warning: «Если вы неправильно заполните номера отправлений, в ответе
  вернутся нулевые значения.»

### A2. The replacement (beta): `/v1/finance/accrual/postings`, `/v1/finance/accrual/types`, `/v1/finance/accrual/by-day`

All three: tag `BetaMethod`, `POST`, `deprecated` not set, no own limit stated (the general 50 per second applies) [JSON]. Ozon's comment
channel: `https://dev.ozon.ru/community/2008-Novye-beta-metody-dlia-polucheniia-nachislenii/` (not read: Ozon refuses this server). Added
6 May 2026: «Добавили бета-метод для получения начислений по отправлениям» / «…справочника начислений по отправлениям» /
«…начислений по отправлению за день» [NEWS 6 May 2026].

- **`/v1/finance/accrual/types`** (`GetFinanceAccrualTypes`, «Получить справочник начислений») — no request fields; the answer
  `accrual_types[]`: `id` (int32, «Идентификатор начисления»), `name` («Название начисления»), `description` («Описание начисления»).
  **The list of types is not in the file** (only a call returns it) — a check on the first real account. Every accrual of the two other
  methods refers to it by `type_id`.
- **`/v1/finance/accrual/postings`** (`GetFinanceAccrualPostings`, «Получить начисления по отправлениям») — request: `posting_numbers[]`
  (required, «Номера отправлений»; a maximum number of numbers: **not documented**). Answer `posting_accruals[]`: `posting_number`;
  `accruals[]`: `accrual_date` («Дата начисления»), `sku`, `quantity`, `type_id` («Идентификатор типа начисления. Можно получить методом
  /v1/finance/accrual/types»), `accrued.amount` (STRING, «Сумма. Значение может быть отрицательным») and `accrued.currency`
  («Начислено за услугу»), `seller_price.amount` (STRING) and `.currency` («Цена за единицу. Значение может быть отрицательным, если
  начисляется комиссия за продажу»). No paging and no period fields.
- **`/v1/finance/accrual/by-day`** (`GetFinanceAccrualByDay`, «Получить начисления за день») — request: `date` (required, «Дата начислений.
  Самая ранняя — 1 января 2022 года»; with `last_id` pass the previous request's `date`), `last_id` (required but «При первом запросе
  оставьте это поле пустым»; «Срок жизни идентификатора — 15 минут»; «Если укажете `last_id` в запросе, передайте значение `date` из
  предыдущего запроса, иначе вернётся ошибка `400 Bad Request`»). **One request covers one calendar day**; how far back: from 2022-01-01.
  Answer `last_id` (continue when not empty; [GH] only: «Если параметр пустой, начислений больше нет») and `accruals[]`:

  | Field (`accruals[]…`) | Ozon's meaning |
  | --- | --- |
  | `accrual_id` (int64) | «Идентификатор начисления» (NEWS 9 June 2026: renamed from `type_id`) |
  | `date` | «Дата начислений» |
  | `unit_number` | «Идентификатор заказа или услуги. Например, номер отправления или номер рекламного договора.» |
  | `accrued_category` | enum `UNSPECIFIED`, `POSTING`, `ITEM`, `NON_ITEM`, `CONTAINER_FEES`: «`POSTING` — начисление по отправлению; `ITEM` — начисление по товару; `NON_ITEM` — начисление по продавцу без привязки к товару; `CONTAINER_FEES` — начисление по контейнеру» |
  | `total_amount.amount` / `.currency` | «Общая сумма начислений» (amount is a string) |
  | `posting.delivery_schema` | «Схема продаж» (its values are not listed) |
  | `posting.delivery_speed` | «Скорость доставки» (int32) |
  | `posting.products[].sku`, `.quantity` | SKU and number of units |
  | `posting.products[].commission.sale_price` | «Цена покупателя» |
  | `…commission.seller_price` | «Цена за единицу. Значение может быть отрицательным, если начисляется комиссия за продажу» |
  | `…commission.sale_amount` | «Реализовано на сумму» |
  | `…commission.sale_commission` | «Комиссия по прайс-листу» |
  | `…commission.commission` | «Итоговая комиссия с учётом скидок и наценки» |
  | `…commission.commission_ratio` | «Доля комиссии за продажу по категории» |
  | `…commission.bonus` | «Начислено баллов за скидки» |
  | `…commission.coinvestment` | «Начислено по программе партнёров» |
  | `posting.products[].delivery.total_accrued` | «Общая сумма начислений за услугу» |
  | `posting.products[].delivery.services[].type_id`, `.accrued` | «Начисления по услугам доставки» |
  | `item_fees.fees[].sku`, `.quantity`, `.fees[].type_id`, `.fees[].accrued` | «Начисления по товарам» |
  | `non_item_fee.type_id`, `.accrued` | «Начисление по продавцу без привязки к товару» |
  | `container_fees.fees[].type_id`, `.accrued` | «Начисления по контейнеру» |

  Amounts are strings with currency; sign conventions beyond «Значение может быть отрицательным»: not documented. News on it: 21 July
  2026 («Обновили описание параметра `accruals.posting.products.delivery.services`»), 30 July 2026 (container fees added; `date` and
  `last_id` descriptions), 10 November 2026 (`quantity` added to `item_fees` and `posting.products`), 19 and 25 November 2026
  (descriptions; only in [GH], see above).
- **Inference** (not Ozon's statement): the shape of `by-day` — one day, split into posting, per-item, per-seller (`NON_ITEM`) and
  per-container rows — matches the old transaction list's «orders / services / other» split; the `unit_number` text «номер рекламного
  договора» shows that an advertising charge is delivered as a `NON_ITEM` or `ITEM` accrual identified by an advertising contract number
  (see I3). Which `type_id` is which charge: only `/v1/finance/accrual/types` can tell.

## B. The realization reports and the other finance documents

| Method | What it gives | Period and availability |
| --- | --- | --- |
| `/v2/finance/realization` (`FinanceAPI_GetRealizationReportV2`, `deprecated: true`) | «Отчёт о реализации доставленных и возвращённых товаров за месяц. Отмены и невыкупы не включаются. Соответствует разделу **Финансы → Документы → Отчёты о реализации → Отчёт о реализации товара**» | request `month`, `year` (both required); «Метод позволяет получить отчёт за период не раньше августа 2023 года. Отчёты за более ранние периоды доступны в личном кабинете.»; «Отчёт придёт не позднее 5-го числа следующего месяца.»; «17 января 2027 года отключим метод»; «недоступен для продавцов, которые заключили договор с ТОО «ОЗОН Маркетплейс Казахстан»» |
| `/v1/finance/realization/posting` (`FinanceAPI_GetRealizationReportV1`, `deprecated: true`) | the same «с детализацией по каждому заказу» (adds `rows[].order.posting_number`, `.created_date`; `rows[].legal_entity_document`) | request `month`, `year`; «Отчёт доступен с настоящего времени по август 2023 года включительно»; off 17 January 2027 |
| `/v1/finance/realization/by-day` (`FinanceAPI_GetRealizationByDayReportV1`, tag `Premium`) | the same figures for one day | request `day`, `month`, `year`; «Доступно для продавцов с подпиской Premium Plus или Premium Pro»; «Данные доступны не более чем за 32 календарных дня от текущей даты» |
| `/v1/report/finance/realization/list` (`ReportFinanceRealizationList`, beta) | «Получить список номеров отчётов о реализации товаров»: `reports[]` `{number, from, to}` | request `from`, `to` (strings), «Максимальный период — 31 день»; «Отчёты доступны с настоящего времени по сентябрь 2023 года включительно» |
| `/v1/report/finance/realization/number/create` and `…/number/posting/create` (beta) | take a report `number` and return `code` («Идентификатор отчёта. Получите отчёт методом /v1/report/info») for the report or the per-order report | — |
| `/v1/report/info` (`ReportAPI_ReportInfo`) and `/v1/report/list` | by `code`: `status` (`waiting`, `processing`, `success`, `failed`), `file` («Ссылка на XLSX-файл»; the example link ends in `.csv`), `expires_at` («Дата и время, до которых отчёт доступен по ссылке. Поле вернётся пустым, если отчёт сформирован до 14 октября 2025»), `error`, `report_type` incl. `FINANCE_REALIZATION_NUMBER`, `FINANCE_REALIZATION_NUMBER_POSTING` (added 17 November 2026) | `/v1/report/list`: `page`, `page_size` (default 100, max 1000), `report_type` filter. **The columns of the new XLSX realization files: not documented in [JSON]** |
| `/v1/finance/cash-flow-statement/list` (`FinanceAPI_FinanceCashFlowStatementList`) | «финансового отчёта за периоды с 01 по 15 и с 16 по 31. Запросить отчёт за отдельные дни не получится. Соответствует разделу **Финансы → Баланс → Доходы и расходы**» | request `date.from`, `date.to`, `page`, `page_size` (required), `with_details` |
| `/v1/finance/balance` (`GetFinanceBalanceV1`, beta, «Получить отчёт о балансе», «Соответствует разделу **Финансы → Баланс**») | per period: `cashflows.sales|returns` `{amount, amount_details{revenue, points_for_discounts, partner_programs}, fee}`, `cashflows.services[]` `{name, amount}`, `total` `{opening_balance, closing_balance, accrued, payments[]}` | `date_from`, `date_to` (YYYY-MM-DD), «Максимальный период между `date_from` и `date_to` — 30 дней» |
| `/v1/finance/products/buyout` (`GetFinanceProductsBuyout`) | «отчёт о товарах, которые выкупил Ozon» (УПД по выкупленным товарам; the help page is about «Продажи товаров в ЕАЭС и другие страны»): `products[]` `{posting_number, sku, offer_id, quantity, buyout_price, seller_price_per_instance, amount, vat_percent, deduction_by_category_percent}` | `date_from`, `date_to`, «Максимальный период — 31 день». **Inference: not the ordinary sales of a Russian seller, a different flow (Ozon buys the goods).** |
| `/v1/finance/compensation`, `/v1/finance/decompensation` (`ReportAPI_GetCompensationReport`, `…DecompensationReport`) | «отчёт о компенсациях» / «о декомпенсациях», «Финансы → Документы → Компенсации и прочие начисления» | request `date` as `YYYY-MM`, `language` (`RU`, `EN`); the answer is a `code`, the file comes from `/v1/report/info`; columns: **not documented** |
| `/v1/finance/mutual-settlement` (`ReportAPI_CreateMutualSettlementReport`) | «отчёт о взаиморасчетах», «Финансы → Документы → Аналитические отчеты → Отчет о взаиморасчетах» | `date` `YYYY-MM`, `language`; «По нему вы можете получить отчёт в течение 3 дней после запроса»; columns not documented |
| `/v1/finance/document-b2b-sales` (and `/json`) | sales to legal entities | `date` `YYYY-MM`; not a Stage 3 need |

Realization row fields [JSON, `/v2/finance/realization` answer `result.rows[]`]: `rowNumber`, `item` `{sku, name, offer_id, barcode}`,
`seller_price_per_instance` («Цена продавца с учётом скидки»), `commission_ratio` («Доля комиссии за продажу по категории»),
`delivery_commission` and `return_commission` each `{quantity, price_per_instance, amount, standard_fee («Базовое вознаграждение
Ozon»), bonus («Баллы за скидки»), bank_coinvestment («Выплаты по механикам лояльности партнёров: зелёные цены»), stars («…звёзды»),
pick_up_point_coinvestment («…АПВЗ»), total («Итого к начислению»), commission and compensation («Для отчётов до 30 апреля 2024 года»)}`;
`result.header` (contract, payer, receiver, period). `header.doc_amount` and `vat_amount` were removed (NEWS 25 December 2025). The
report is **per month and per SKU** (the old pair) or per posting (the posting variant): **Inference:** it is Ozon's final month-end figure (the help page of the report is `https://seller-edu.ozon.ru/docs/finances-documents/calculations-documents/otchet-o-realizacii-tovarov.html`, not read).
`cash-flow-statement` answer fields: `result.cash_flows[]` `{period, orders_amount («Сумма цен реализованных товаров»), returns_amount
(«Сумма цен возвращённых товаров»), commission_amount («Комиссия Ozon за реализацию товаров»), services_amount («Сумма дополнительных
услуг»), item_delivery_and_return_amount («Сумма услуг логистики»), currency_code}`, `result.details[]` (balances, `delivery`, `return`,
`services`, `others`, `rfbs`, `payments`, `invoice_transfer`, `loan`) whose `name` lists are in appendix 3, `result.page_count`.

## C. Prices and money inside the posting lists (`financial_data`)

All are asked with `with.financial_data: true` and are absent otherwise [JSON, request `with`].

| Method | Paging, period | `financial_data` fields (place `…postings[].financial_data` or `result.financial_data`) |
| --- | --- | --- |
| `/v4/posting/fbs/list` (`PostingFbsList`, the current list; not called by the repository today) | «за указанный период времени — он должен быть не больше одного года»; `filter.since`, `filter.to` (required), `filter.last_changed_status_date{from,to}`, `filter.statuses[]` (incl. `delivered`, `cancelled`), `limit` 1–100, `cursor`, `has_next` | `cluster_from`, `cluster_to`, `products[]` `{product_id (the SKU), quantity, price («Цена товара с учётом акций, кроме акций за счёт Ozon»), old_price («Цена до учёта скидок. На карточке товара отображается зачёркнутой»), customer_price{amount string, currency}, commission{amount, currency, percent}, payout («Выплата продавцу»), total_discount_percent, total_discount_value, actions[]}` |
| `/v3/posting/fbs/get` (`PostingAPI_GetFbsPostingV3`, already generated) | one posting by `posting_number`; `with.financial_data` | `products[]` `{product_id (SKU), quantity, price, old_price, customer_price (number: «Цена товара для покупателя с учётом скидок продавца и Ozon»), commission_amount, commission_percent, commissions_currency_code, currency_code, customer_currency_code, payout, total_discount_percent, total_discount_value, actions[]}` |
| `/v3/posting/fbo/list` (`PostingFboList`, already generated) | «за указанный период времени. Если период больше года, вернётся ошибка `PERIOD_IS_TOO_LONG`»; `filter.since`, `filter.to`, `filter.statuses[]` (`awaiting_packaging`, `awaiting_deliver`, `delivering`, `delivered`, `cancelled`), `limit` 1–100, `cursor`, `has_next` | `products[]` `{product_id (SKU), price, old_price, commission{amount, currency, percent}, payout, total_discount_percent, total_discount_value, actions[]}` — **no `quantity`, no `customer_price`** here |
| `/v2/posting/fbo/get` (`PostingAPI_GetFboPosting`) | one posting | like `/v3/posting/fbs/get`: with `quantity`, `commission_amount`, `commission_percent`, `customer_price`, `currency_code` |
| `/v3/posting/fbs/list`, `/v2/posting/fbo/list` | `deprecated: true`; «С 31 августа 2026 года метод будет отключён» (FBO v2; the FBS v3 list the same date; NEWS 10 July 2026, earlier 1 June 2026) | do not build on them |

- **Removed:** `financial_data.posting_services` and `financial_data.products.item_services` were deleted from `/v2/posting/fbo/get`,
  `/v2/posting/fbo/list`, `/v3/posting/fbs/get`, `/v2/posting/fbs/get-by-barcode` on 11 April 2025 («Удалили устаревшие параметры») [NEWS].
  The question's `item_services` therefore does not exist in the current file: the posting lists give price, discount, commission and
  payout, but NOT the logistics and other services — those come from A.
- **Other fields useful beside the money**, same lists: `status` (FBS: `delivered`, `cancelled`, …), `in_process_at`; FBO also `created_at`
  («Дата и время создания отправления»), `cancellation`, `order_number`, `posting_number`; FBS also `delivering_date`, `shipment_date`,
  `tariffication` / `tariffication_steps` («Информация по тарификации отгрузки»: `current_tariff_rate`, `current_tariff_charge`,
  `current_tariff_type` — «Скидка или надбавка», with the start of the next tariff; the sentence on `shipment_date`: «По истечении этого
  времени начнёт применяться новый тариф») and `products[].is_marketplace_buyout`.
- **Are they filled reliably, and when:** **not documented.** The file does not say at which status `financial_data` becomes final, whether
  `payout` already has logistics and services subtracted, or whether `price` is per unit or per line (the FBO v3 list gives no `quantity`).
  [JSON] never uses the word «окончательн…» for it.
- **How far back FBO postings can be read, and what `since` compares** (register item 31 [REG]): **no document settles it.** The only
  statements are «Возвращает список отправлений за указанный период времени. Если период больше года, вернётся ошибка
  `PERIOD_IS_TOO_LONG`» and the field texts «Начало периода», «Конец периода» (`filter.since`, `filter.to`); the answer carries both
  `created_at` and `in_process_at`, so the file does not say which one `since` filters on. For the FBS list the extra filter
  `last_changed_status_date` («Период, в который последний раз изменялся статус у отправлений») is separate, which makes it an
  **Inference only** that `since`/`to` there are not the last-change dates. The project's 30-day FBO window stays a decision of the plan;
  a year is the only limit the file states.

## D. Commission rates

There is no tariff method in [JSON] (no method path, summary or description names a tariff list; a search of every method's summary and
description for «тариф» and «комисс» finds no rate-list method). The rates are fields of two product-reading methods:

- **`/v5/product/info/prices`** (`ProductAPI_GetProductInfoPrices`, tag `Prices&StocksAPI`) — request `filter.offer_id[]` (up to 1000),
  `filter.product_id[]` (up to 1000), `filter.visibility`, `limit` (1–1000, required), `cursor`; answer `items[]`, `cursor`, `total`
  (`deprecated`, off 7 December 2026 per [GH] / 23 November 2026 per [JSON]), `total_items`. Per item [JSON]:
  `commissions.sales_percent_fbo|fbs|rfbs|fbp` («Процент комиссии за продажу (FBO)» …), `commissions.fbo_deliv_to_customer_amount`
  («Последняя миля (FBO)»), `fbo_direct_flow_trans_min_amount` / `…_max_amount` («Магистраль от / до (FBO)»), `fbo_return_flow_amount`
  («Комиссия за возврат и отмену (FBO)»), `fbs_deliv_to_customer_amount`, `fbs_direct_flow_trans_min_amount` / `…_max_amount`,
  `fbs_first_mile_min_amount` / `…_max_amount` («Минимальная / Максимальная комиссия за обработку отправления (FBS)»),
  `fbs_return_flow_amount`; `acquiring` («Максимальная комиссия за эквайринг»; the unit is not stated); `price.price`, `price.old_price`,
  `price.min_price`, `price.net_price` («Себестоимость товара» — a cost price field that Ozon holds per product; whether sellers fill it:
  not documented), `price.retail_price`, `price.vat`, `price.currency_code`; `marketing_actions`; `volume_weight`; `price_indexes`.
  The warning: «Вы можете посмотреть историю обновления цен только в личном кабинете продавца» — no price history by API.
- **`/v3/product/info/list`** (already generated; ≤ 1000 identifiers) — `items[].commissions[]` `{sale_schema («Схема продажи»), percent
  («Процент комиссии»), value («Сумма комиссии»), delivery_amount («Стоимость доставки»), return_amount («Стоимость возврата»)}`.
- **Inference:** these are the CURRENT rates of a product (a list price), good for an estimate before the sale is settled; the amounts
  actually charged are in A and B. Ozon does not say that the rate read today equals the rate applied to an older sale.

## E. Returns

- **`/v1/returns/list`** (`returnsList`, tag `ReturnsAPI`, «Информация о возвратах FBO и FBS»): request `filter` (use only ONE of
  `logistic_return_date`, `storage_tariffication_start_date`, `visual_status_change_moment`, each `{time_from, time_to}`: «иначе вернётся
  ошибка»), `filter.order_id`, `posting_numbers[]` (≤ 50), `offer_id`, `product_name`, `visual_status_name` (33 statuses, e.g.
  `ReturnMoneyApproved`, `MoneyReturned`, `ReceivedBySeller`, `Utilized`), `warehouse_id`, `barcode`, `return_schema` («`FBS` или `FBO`»),
  `compensation_status_id` (1 sent, 2 received, 3 cancelled, 4 decompensation done); `limit` (**maximum 500**, required), `last_id`
  (int64); answer `returns[]`, `has_next`. **A longest period and how far back: not documented.** Per return [JSON]: `id`,
  `posting_number`, `order_id`, `order_number`, `schema` (`FBS`/`FBO`), `type` («`Cancellation` — отмена (до вручения); `FullReturn`
  — полный отказ при вручении; `PartialReturn` — частичный отказ при вручении; `ClientReturn` — клиентский возврат (после вручения);
  `Unknown` — технический возврат»), `return_reason_name`, `product` `{sku, offer_id, name, quantity, price{currency_code,price},
  price_without_commission, commission_percent, commission{currency_code,price}}`, `logistic` `{return_date, final_moment,
  technical_return_moment, cancelled_with_compensation_moment, barcode}`, `visual.status` `{id, display_name, sys_name}` and
  `visual.change_moment`, `compensation_status`, `storage` `{sum{currency_code,price} («Стоимость хранения»), tariffication_first_date,
  tariffication_start_date, arrived_moment, days, utilization_sum, utilization_forecast_date}`, `place`, `target_place`,
  `additional_info`, `courier_delivery`.
- **rFBS returns:** `/v2/returns/rfbs/list` (`RFBSReturnsAPI_ReturnsRfbsListV2`): filter `offer_id`, `posting_number`, `group_state[]`
  (`All`, `New`, `Delivering`, `Checkout`, `Arbitration`, `Approved`, `Rejected`), `created_at{from,to}`; `last_id`, `limit`; answer has
  `product.price` (int32), `state.money_return_state_name`, no commission.
- **A returns report as a file:** `/v2/report/returns/create` (`delivery_schema` `FBS`/`FBO`/`ALL`; «Доступно только за последние три
  месяца»), file read with `/v1/report/info`.
- **How returns appear in the finance rows** (A): as operations of the types `ClientReturnAgentOperation` («получение возврата, отмены,
  невыкупа от покупателя»), `OperationItemReturn` («доставка и обработка возврата, отмены, невыкупа»), `OperationReturnGoodsFBSofRMS`,
  `ReturnAgentOperationRFBS`, `MarketplaceServiceItemReturnFlowLogistic`, with `type` `returns` and service names such as
  `MarketplaceServiceItemReturnAfterDelivToCustomer`, `…ReturnNotDelivToCustomer`, `…ReturnPartGoodsCustomer`; the sale's commission comes
  back as a negative `sale_commission` («Комиссия за продажу или возврат комиссии за продажу») — the sign itself is **not documented**.
  The two lists have no common key but `posting_number` (and `sku`).

## F. Other charges deducted from the seller

Ozon's own lists give these kinds. Where the same charge is a row of the finance list (A or its replacement), reading the separate report
or method too would **double-count** it for the profit figure; the separate sources are for per-product allocation or cross-checks only.

| Kind | Where it is named in [JSON] | Already a row of A? |
| --- | --- | --- |
| Commission for a sale | `sale_commission` of the transaction row; `commission.*` of the accrual; `commissions` of the price list | yes |
| Logistics: last mile, trunk (магистраль), direct and return logistics, KGT, drop-off, pick-up, assembly, processing of returns/cancels/non-redemption | service names `MarketplaceServiceItemDelivToCustomer`, `…DirectFlowTrans`, `…DirectFlowLogistic`, `…ReturnFlowLogistic`, `…DeliveryKGT`, `…Dropoff…`, `…Pickup`, `…Fulfillment`, `…ReturnAfterDelivToCustomer`, … (appendix 2); operation types `MarketplaceServiceItemDirectFlowLogistic`, `…ReturnFlowLogistic`, `…DeliveryKGT`, `…DirectFlowLogisticVDC`, `…DropoffPPZ`, `OperationItemReturn`, `OperationAgentDeliveredToCustomer`… (appendix 1) | yes |
| Storage (размещение) of goods at Ozon | operation `OperationMarketplaceServiceStorage` — «услуга размещения товаров на складе»; service `OperationMarketplaceServiceStorage` — «размещения товаров» | yes. The separate report `/v1/report/placement/by-products/create` and `…/by-supplies/create` («Соответствует разделу FBO → Стоимость размещения»; `date_from`, `date_to`, «Максимальный период — 31 день»; «Отчёт можно получить не больше 5 раз в день»; the file's columns not documented) is a per-product / per-supply split of the same cost — **Inference**, Ozon does not say the two are equal |
| Storage of FBS returns | `MarketplaceReturnStorageServiceAtThePickupPointFbsItem` («краткосрочное размещение возврата FBS»), `…InTheWarehouseFbsItem` («долгосрочное…»); `/v1/returns/list` `storage.sum` | yes (rows); `storage.sum` is the same thing seen from the return — do not add |
| Acquiring (эквайринг) | operation and service `MarketplaceRedistributionOfAcquiringOperation` — «оплата эквайринга»; `acquiring` (maximum) in `/v5/product/info/prices` | yes |
| Acceptance (приёмка) | **no operation type or service is named «приёмка»**; the nearest names are `…Dropoff…` («обработка отправления»), `ItemAdvertisementForSupplierLogistic` («доставка товаров на склад Ozon — кросс-докинг»), `OperationMarketplaceCrossDockServiceWriteOff`, `MarketplaceServiceProcessingSpoilage` («обработка брака»), `…ProcessingIdentifiedSurplus`, `…ProcessingIdentifiedDiscrepancies` (the last three only in the cash-flow names, appendix 3) | partly |
| Penalties / fines | **not documented as a kind**: no operation type or service is called a fine («штраф» occurs in [JSON] only as the seller-rating field `penalty_score_exceeded`). Closest: `OperationClaim` («начисление по претензии»), `OperationMarketplaceWithHoldingForUndeliverableGoods` («удержание за недовложение товара»), `OperationCorrectionSeller` («инвентаризация взаиморасчетов»), `MarketplaceSellerCorrectionOperation` («корректировка стоимости услуг») | these rows exist; whether a late-shipment surcharge is one of them: not documented (the posting's `tariffication` shows a discount or surcharge percent for a late FBS shipment) |
| Compensations and write-offs to the seller | `MarketplaceSellerCompensationOperation` («прочие компенсации»), `OperationDefectiveWriteOff` («компенсация за повреждённый на складе товар»), `OperationLackWriteOff` («компенсация за утерянный на складе товар»), `MarketplaceSellerCompensationLossOfGoodsOperation`, `MarketplaceSellerShippingCompensationReturnOperation`, `OperationSetOff` («взаимозачёт с другими договорами контрагента»); reports `/v1/finance/compensation` and `/decompensation` | yes (rows); the two reports overlap with them — **Inference** |
| Promotion and other paid services | `MarketplaceMarketingActionCostOperation` («услуги продвижения товаров»), `OperationElectronicServiceStencil` («Трафареты»), `OperationElectronicServicesPromotionInSearch` («Продвижение в поиске»), `OperationMarketplaceServiceItemElectronicServicesBrandShelf` («Брендовая полка»), `OperationMarketplaceServicePremiumCashback` and `MarketplaceServicePremiumCashback` («услуга продвижения Premium»), `MarketplaceServicePremiumPromotion`, `MarketplaceServicePremiumCashbackIndividualPoints` («Бонусы продавца»), `MarketplaceSaleReviewsOperation` («приобретение отзывов на платформе»), `ItemAgentServiceStarsMembership` («Звёздные товары»), `OperationSubscriptionPremium` («подписка Premium»), `MarketplaceServiceItemMarkingItems` («обязательная маркировка товаров»), `MarketplaceServiceItemInstallment` («продвижениe и продажа в рассрочку»), `MarketplaceServiceItemFlexiblePaymentSchedule` («гибкий график выплат»), `OperationMarketplaceAgencyFeeAggregator3PLGlobal`; cash-flow only: `MarketplaceServiceBrandPromotion`, `MarketplaceServiceBrandCommission` («Продвижение бренда»), `MarketplaceServiceItemMarketingServices` («маркетинговые услуги»), `MarketplaceServiceItemInternetSiteAdvertising` («реклама на сайте Ozon»), `MarketplaceServiceStockDisposal`, `MarketplaceReturnDisposalServiceFbsItem` | yes |

The same charges appear a second time in the half-monthly `cash-flow-statement` (`details.services`, `details.others`,
`details.delivery`, `details.return`) and in `/v1/finance/balance` `cashflows.services[]`, and the sales and commission again in the
realization reports (B). **Inference:** all of B's money documents total what A lists; use ONE of them per figure.

## G. Analytics: `/v1/analytics/data`

- `AnalyticsAPI_AnalyticsGetData`, tag `Premium`, «Данные аналитики», «Соответствует разделу **Аналитика → Продажи моих товаров**».
  Limits [JSON, `post.description`]: «Метод можно использовать не больше 1 раза в минуту.» Without Premium Plus: «доступны данные за
  последние 3 месяца; есть ограничения по способам группировки данных и метрикам; есть лимит на 50 запросов в сутки». Metrics open to
  every seller: **only** `revenue` («заказано на сумму») and `ordered_units` («заказано товаров»); `returns`, `cancellations`,
  `delivered_units` and the rest need Premium Plus. `dimension`: `sku`, `spu`, `day`, `week`, `month` for all; `limit` ≤ 1000 (required),
  `metrics` up to 14; answer `result.data[]` `{dimensions[]{id,name}, metrics[]}`, `result.totals[]`, `timestamp`. `date_from`: «Если у вас нет Premium-подписки, укажите дату в пределах последних трёх месяцев.»
- **Verdict:** not useful for profit — `revenue` is what was ORDERED, not what was sold or paid out, and returns are behind a subscription.
  Not marked as ending in [JSON] or [NEWS] (a «Обновили описание методов» on 7 October 2025 only).

## H. Roles a key needs

[ROLES] is dated 15 August 2024 (still the page's table when it was printed on 2026-11-18) and names methods that have since gone; the key's own `/v1/roles` answer (`AccessAPI_RolesByToken`,
`expires_at`, `roles[].name`, `roles[].methods[]`) is the only proof for a given key ([RES1] section 2). What the table says:

| Method | Roles that list it in [ROLES] (page) |
| --- | --- |
| `/v3/finance/transaction/list`, `/v3/finance/transaction/totals`, `/v1/finance/cash-flow-statement/list` | `Admin read only` only (p. 4); `Admin` opens all |
| `/v2/finance/realization` | `Сервис Бухгалтерия` — «Только для метода /v2/finance/realization при подключении сервиса Бухгалтерия» (p. 23); `Admin`. It is NOT in `Admin read only`'s list (the removed `/v1/finance/realization` is) |
| `/v1/analytics/data`, `/v1/report/info`, `/v1/report/list`, `/v1/report/postings/create` | `Report` («Позволяет получать отчеты», p. 20–21) and `Admin read only` (p. 2, 6–7) |
| `/v2/posting/fbo/get`, `/v2/posting/fbo/list` (the repository uses the v3 list) | `Posting FBO` (p. 11) and `Admin read only` (p. 4) |
| `/v3/posting/fbs/get`, `/v3/posting/fbs/list` | `Posting FBS` (p. 13), `Posting FBS read-only` (p. 15), `Admin read only` (p. 5) |
| `/v4/product/info/prices` (the v5 is not in the table) | `Product` (p. 18), `Product read-only` (p. 19–20), `Admin read only` (p. 6) |
| `/v2/returns/company/fbo`, `/v2/returns/company/fbs`, `/v3/returns/company/…` (removed methods; `/v1/returns/list` is not in the table) | `Returns` (p. 21–22), `Returns read-only` (p. 22), `Admin read only` (p. 7–8) |
| **Not in the table at all:** `/v1/finance/accrual/postings|types|by-day`, `/v1/finance/balance`, `/v1/finance/products/buyout`, `/v1/finance/compensation`, `/v1/finance/decompensation`, `/v1/finance/mutual-settlement`, `/v1/finance/realization/posting`, `/v1/finance/realization/by-day`, `/v1/report/finance/realization/*`, `/v1/returns/list`, `/v2/report/returns/create`, `/v1/report/placement/*`, `/v4/posting/fbs/list`, `/v5/product/info/prices`, `/v3/product/info/list` | **not documented** which role opens them |

Ozon's description of the role `Admin read only` (p. 2): «Позволяет оперировать всеми информационными методами Seller API без внесения
изменений»; of `Admin`: «Позволяет оперировать всеми методами Seller API». **Inference:** one key with `Admin read only` is the simplest
key for all of Stage 3 (and the project's rule «Метод разрешён, если…» of Plan 5 reads each method from `/v1/roles`); the beta
methods «доступны по API-ключам в зависимости от вашей роли» [JSON, `BetaIntro`], so the first real key must show whether `Admin read
only` carries them. Subscription limits are separate from roles: `/v1/finance/realization/by-day` (Premium Plus or Pro),
`/v1/analytics/data` (most metrics, Premium Plus).

## I. Advertising

### I1. Whether [JSON] mentions the Performance API
No. The word «Performance» does not occur in [JSON] (0 hits, case-insensitive); neither does `api-performance.ozon.ru`; no tag of
[JSON] is about advertising. [JSON] does mention advertising only inside the finance names (I3). Its `tags[name=OAuth-token]` is about
Seller API OAuth tokens (a private or public Ozon application; `Authorization: Bearer ACCESS_TOKEN`), not about advertising.

### I2. Is there an official description file
- **Address (not reachable from this server):** the Seller API file's sibling is `https://docs.ozon.ru/api/performance/` (the page) and,
  by analogy with `https://docs.ozon.ru/api/seller/swagger.json`, `https://docs.ozon.ru/api/performance/swagger.json`. The second address
  is named as Ozon's source by [PERF-3P]'s `x-source` and README; nothing official in the repository confirms it.
- **Tried once each, 2026-12-02 10:25 GMT, `curl` without cookies:**
  1. `https://docs.ozon.ru/api/performance/` → `HTTP/2 307`, `location: https://docs.ozon.ru/api/performance/?__rr=1`, body «307 Temporary
     Redirect» (164 bytes), a `set-cookie: __Secure-ETC=…`. The redirect was not followed here (following it ended in `403` with `ozon-antibot: 1` in the earlier attempt recorded in [RES1] and in
     `/home/igor/projects/wyo/api/ozon/README.md`; a second call that would have carried the challenge cookie by hand was refused by
     the session's permission check and is not retried: it would be getting round Ozon's refusal).
  2. `https://docs.ozon.ru/api/performance/swagger.json` → `HTTP/2 307`, `location: https://docs.ozon.ru/api/performance/swagger.json?__rr=1`
     (same as above).
  3. `https://api-performance.ozon.ru/` (the API host) → `HTTP/2 404`, `content-type: text/plain`, body `404 page not found`. (The host
     answers; it has no page at its root. No API method was called.)
- **Ozon's own GitHub:** the two organisations of «Ozon Tech» found through the GitHub API, `ozonru` (18 public repositories) and
  `ozontech` (29: `file.d`, `seq-db`, `insane-json`, `allure-go`, `pgx`, `testo`, …), hold infrastructure and testing tools and no
  Ozon marketplace API description (repository names read; the files inside were not searched, GitHub code search needs a login).
  Organisations `ozon`, `ozon-tech`, `ozon-ru`, `ozon-dev`, `ozon-seller`, `ozonsellers`, `ozon-api`, `ozonoss` do not exist (`Not
  Found`). **No copy of either API file was found on Ozon's own GitHub** (the check covers the repository names only).
- **Third-party copies, not official:** [PERF-3P] (above) and others found by the GitHub repository search for «ozon performance»
  (`DragonSigh/ozon-performance-api-docs`, `QuoVadis86/go-ozon-performance`, `PCDCK/ozon-mcp`, …); not read beyond [PERF-3P].
- **Therefore: the official file must be saved by the maintainer from his browser** (see «Files»). [PERF-3P]'s README advises adding a
  cache-busting parameter (`?` plus the current time in milliseconds) because a bare address «может вернуть устаревшую CDN-копию».
- **Saved on 2026-12-02:** the maintainer printed Ozon's page to a PDF (sources table, «Files»); what it says is in
  `.agents/research/ozon-performance-advertising-check-2026-12-02.md`, which replaces section I4 below wherever the two differ.

### I3. Can part of the advertising spend be read from the Seller API
Yes, part of it — the services «paid by deduction from the balance». Exact names in [JSON] (appendices 1–3):

- operation types (A): `MarketplaceMarketingActionCostOperation` — «услуги продвижения товаров» (the answer's own example is this type,
  `amount` `-6.46`, no posting, no product); `OperationElectronicServiceStencil` — «услуга «Трафареты»»;
  `OperationElectronicServicesPromotionInSearch` — «услуга «Продвижение в поиске»»; `OperationMarketplaceServiceItemElectronicServicesBrandShelf`
  — «услуга «Брендовая полка»»; `MarketplaceServicePremiumCashbackIndividualPoints` — «услуга продвижения «Бонусы продавца»»;
  `OperationMarketplaceServicePremiumCashback` and `MarketplaceServicePremiumCashback` — «услуга продвижения Premium»;
  `MarketplaceServicePremiumPromotion` — «услуга продвижения Premium, фиксированная комиссия»; `MarketplaceSaleReviewsOperation` —
  «приобретение отзывов на платформе»; `ItemAgentServiceStarsMembership` — «Звёздные товары»; `OperationSubscriptionPremium` —
  «подписка Premium».
- service names (A, `services[].name`): `MarketplaceMarketingActionCostItem` — «продвижение товаров»; `MarketplaceSaleReviewsItem`;
  `MarketplaceServicePremiumCashbackIndividualPoints`; `MarketplaceServicePremiumPromotion`.
- half-monthly cash-flow names (B): `MarketplaceServiceItemElectronicServiceStencil` — «Трафареты»;
  `…ElectronicServicesPromotionInSearch` — «Продвижение в поиске»; `…ElectronicServicesBrandShelf` — «Брендовая полка»;
  `MarketplaceServiceBrandPromotion` and `MarketplaceServiceBrandCommission` — «Продвижение бренда»;
  `MarketplaceServiceItemMarketingServices` — «маркетинговые услуги»; `MarketplaceServiceItemOtherElectronicServices` — «иные
  электронные услуги»; `MarketplaceServiceItemInternetSiteAdvertising` — «реклама на сайте Ozon»;
  `MarketplaceServicePremiumCashbackIndividualPoints` — «Бонусы продавца».
- by-day accruals (A2): `unit_number` — «например, номер отправления или номер рекламного договора».
- **Not named anywhere in [JSON]:** «Оплата за клик», «Pay-per-click», «Оплата за заказ» (0 hits each). So whether the spend of a
  pay-per-click or pay-per-order campaign (which the Performance API manages) shows up in these finance rows: **not documented**. The
  Seller API cannot tell the spend per campaign or per product; the finance rows give spend only as a charge.

### I4. What the Performance API is (from [PERF-3P], a third party's copy of Ozon's file; to be confirmed against Ozon's own file)
- Host `https://api-performance.ozon.ru:443`; title «Документация Ozon Performance API», `info.version` 2.0; «интерфейс для работы с рекламным
  кабинетом для обмена информацией между системой продавца и Ozon»; 47 paths / 48 operations in six sections (Statistics 17, Search-Promo
  12, Campaign 5, Ad 5, Product 5, Vendor 4).
- **Own credentials, not the Seller API key** [PERF-3P, `tags[name=Intro]`]: «получите `client_id` и `client_secret` в вашем личном
  кабинете: 1. … **Настройки → API-ключи** (`https://seller.ozon.ru/app/settings/api-keys?currentTab=performanceApi`). 2. При необходимости
  создайте сервисный аккаунт … 4. Нажмите **Добавить новый ключ**.» Then [`tags[name=Token]`]: `POST /api/client/token` with
  `{"client_id":…, "client_secret":…, "grant_type":"client_credentials"}` answers `access_token`, `expires_in` (the example: 1800 seconds)
  and `token_type` `Bearer`. An OAuth alternative: «Доступно только продавцам из России» (`tags[name=OAuth-token]`).
- **Limits** [PERF-3P, `tags[name=Limits]`]: «Общий лимит на количество запросов в сутки — 100 000.» Statistics exports: 62 days per export,
  10 campaigns per report, 1 simultaneous export per account, 2000 exports per 24 hours per account and per organisation; «Одна рекламная
  кампания = одна выгрузка»; «количество активных кампаний × 240» a day. «Даты в отчётах рекламного кабинета группируются по московскому
  времени» (Statistics tag).
- **Methods that carry spend** [PERF-3P]: `GET /api/client/campaign` (campaigns, `paymentType` CPC/CPM/CPO, `advObjectType` `SKU`,
  `BANNER`, `SEARCH_PROMO`, `VIDEO_BANNER`, budgets in millionths of a rouble); `GET /api/client/statistics/expense` («Статистика по
  расходу кампаний»: campaign id, date, name, spend, spend from the subscriber account, spend of bonuses; CSV, `/json` suffix for JSON;
  `campaignIds`, `dateFrom`, `dateTo`; default last 7 days); `GET /api/client/statistics/daily` (impressions, clicks, spend, orders);
  `POST /api/client/statistics/products/sku` («Получить статистику по товарам в оплате за клик»: per `sku` and `date`: `expense`,
  `clicks`, `views`, `orders`, `sales`, `drr`, …; «Не расходует лимиты Performance API»; `dateFrom` «не раньше предыдущего дня»);
  `POST /api/client/statistics` (asynchronous report, `UUID`, then `GET /api/client/statistics/{UUID}` and `…/report`). Per-product
  spend therefore exists only for pay-per-click products in this copy; other campaign kinds give spend per campaign. Whether spend per
  product can be allocated for every kind: **not documented**.
- **What wyo would need:** a separate key pair (`client_id`, `client_secret`) from the seller's cabinet tab «Performance API»; a token step
  every 30 minutes; the official file saved by the maintainer. R4 (a key is shown only by its last four characters) applies to the secret.

## Chosen method for each need (proposal for the plan; marked where it is a choice, not a fact)

| Need | Method | Why, and what it leaves open |
| --- | --- | --- |
| A sales and charges per posting | `/v1/finance/accrual/by-day` (one day per request, from 2022-01-01) with `/v1/finance/accrual/types` for the names; `/v1/finance/accrual/postings` for a given posting list | Ozon's named replacement of the pair announced for switch-off on 2026-09-08. Beta — shape may change; `type_id` meanings only from a call. The old pair stays as a fallback only if a real key shows it still answers. |
| B month-end figures | `/v1/report/finance/realization/list` + `…/number/create` / `…/number/posting/create` + `/v1/report/info` (beta, XLSX) — the old JSON `/v2/finance/realization` works until 2027-01-17 | the old JSON is easier to read now but ends in six weeks |
| C estimate at order time | `financial_data` of `/v4/posting/fbs/list` and `/v3/posting/fbo/list` | no services; settlement status unknown |
| D rates | `/v5/product/info/prices` `commissions`; `/v3/product/info/list` `commissions[]` (already generated) | current rates only |
| E returns | `/v1/returns/list` (and the finance rows) | period limits not documented |
| F other charges | the same finance rows (A); placement report for per-product storage only | do not add the reports to the rows |
| G | not used | `revenue` = ordered, not sold |
| H | key with `Admin read only` (inference) | beta methods' role not documented |
| I | Performance API (separate key), plus the finance rows' promotion charges | file must be saved by the maintainer |

---

## Not documented — each one is a check on the first real account

1. Whether `/v3/finance/transaction/list` and `/totals` still answer after the announced switch-off of 2026-09-08 (the file still lists them).
2. The list of accrual types: `/v1/finance/accrual/types` `id` → `name`/`description`; which ids are commission, each logistics step, storage, acquiring, promotion, compensation, penalties; the mapping to the old operation types.
3. The sign of amounts (sale, commission, return, deduction) in `accrued.amount`, `seller_price.amount`, `total_amount`; whether a return is a negative `quantity` or a negative amount; the number format of the strings; the currency when the cabinet is not in roubles.
4. How soon after delivery accruals appear in `/v1/finance/accrual/by-day` / `/postings`, whether older days change afterwards («состав ответа может меняться» is only in [GH]), and how often Ozon updates the accrual data.
5. The maximum number of `posting_numbers` of `/v1/finance/accrual/postings`; whether it pages; whether it returns postings that are not yet delivered.
6. How far back `/v3/finance/transaction/list` reads (only `by-day`'s «Самая ранняя — 1 января 2022 года» is stated).
7. Which role opens each method not in the 2024 table (the list under H), and whether `Admin read only` includes the beta methods.
8. What `filter.since` / `filter.to` of `/v3/posting/fbo/list` and `/v4/posting/fbs/list` compare (creation or last change), and how far back FBO postings can be read beyond «не больше года» (register item 31).
9. When `financial_data` is filled and final; whether `payout` is after logistics and services; whether `price`, `old_price`, `payout` are per unit or per line; why the FBO v3 list has no `quantity` in `financial_data.products[]`.
10. Whether `commissions` of `/v5/product/info/prices` / `/v3/product/info/list` equal what an older sale was charged; the unit of `acquiring`; whether `price.net_price` («Себестоимость товара») is filled by sellers and may be read as the owner's cost price.
11. The longest period and how far back `/v1/returns/list` reads; the sign and timing of the commission refund of a return; how a return in `/v1/returns/list` is tied to its finance rows.
12. The columns, the file format and the link lifetime of the new realization reports (`FINANCE_REALIZATION_NUMBER`, `FINANCE_REALIZATION_NUMBER_POSTING`), of `/v1/finance/compensation`, `/decompensation`, `/mutual-settlement` and of the placement reports; why `file` is described as XLSX but the example ends in `.csv`.
13. Penalties (fines): which operation type or service carries them; whether a late-FBS-shipment surcharge (`tariffication`) is a finance row.
14. Acceptance (приёмка) fees: which operation type or service carries them.
15. Whether the placement reports equal `OperationMarketplaceServiceStorage` rows (double-counting), and whether the cash-flow and balance methods total the same rows as the transaction list.
16. Whether the spend of pay-per-click and pay-per-order campaigns appears in the Seller API finance rows (no «Оплата за клик»/«Оплата за заказ» name exists in [JSON]); the meaning of `unit_number` «номер рекламного договора» in practice.
17. The official Performance API file: its real address, its content, the HTTP status codes and error words, whether spend can be given per product for every campaign type, and its token step (all read only from a third party's copy).
18. The own limits of each finance and report method (none is stated; only 50 requests a second per Client ID, `/v1/analytics/data` 1 a minute, placement reports 5 a day apply).
19. The values of `posting.delivery_schema` in `/v1/finance/accrual/by-day` (only «Схема продаж» is written).
20. The format of `operation_date` of the transaction list (the example shows a space-separated local-looking time, while Seller API works in UTC) and the time zone of `accrual_date` / `date` of the accrual methods.

## Files the repository would need

| Name (suggested) | Address | How to obtain |
| --- | --- | --- |
| `api/ozon/seller-api.json` — newest copy (replace the file saved 2026-11-18) | `https://docs.ozon.ru/api/seller/swagger.json` | **Saved by the maintainer on 2026-12-02** as `docs/marketplaces/ozon_swagger_dec_2_2026.json` ([JSON2]); Plan 10 moves it to `api/ozon/seller-api.json` by the procedure of `api/ozon/README.md`. |
| Ozon's Performance API description (advertising) | page `https://docs.ozon.ru/api/performance/` | **Saved by the maintainer on 2026-12-02** as a PDF of the page, `docs/marketplaces/Ozon - Документация Ozon Performance API Dec 02 2026.pdf` (135 pages, sha256 `0d98b717641a748453df02911f0b99cfabf1d7307a479dcd237eaefadb3783ba`); read in `.agents/research/ozon-performance-advertising-check-2026-12-02.md`. A JSON file of it was not saved. |
| `docs/marketplaces/Ozon - Маппинг ролей и методов Seller API – Ozon for dev.pdf` | `https://dev.ozon.ru/start/300-Mapping-rolei-i-metodov-Seller-API/` | **Nothing newer exists**: the committed PDF was printed from this page on 2026-11-18, and the page then still showed Ozon's table of 15 August 2024. Which role opens the new methods stays gap 7; for a given key `/v1/roles` names its methods. |
| Pages the finance methods point to (to explain the figures in the wyo interface and to settle the columns): the realization report page `https://seller-edu.ozon.ru/docs/finances-documents/calculations-documents/otchet-o-realizacii-tovarov.html`; Ozon's community posts on the accrual methods `https://dev.ozon.ru/community/2008-Novye-beta-metody-dlia-polucheniia-nachislenii/`, on the new realization reports `https://dev.ozon.ru/community/2481-Novye-metody-dlia-polucheniia-otcheta-o-realizatsii-i-pozakaznnogo-otchet-o-realizatsii/`, on the balance method `https://dev.ozon.ru/community/1732-Novyi-metod-polucheniia-dannykh-po-balansu/`; the Performance API example report archives named in its `/api/client/statistics` description (`cdn.ozone.ru/s3/ozon-disk-api/techdoc/performance/api/report-examples/*.zip`) | as listed | **Maintainer, browser** (`dev.ozon.ru` and `seller-edu.ozon.ru` are refused to this server; the `cdn.ozone.ru` archives were not tried). |
| The cabinet page «Настройки → API-ключи», tab «Performance API» (shows the client id's look) | `https://seller.ozon.ru/app/settings/api-keys?currentTab=performanceApi` | **Maintainer**, from a cabinet; delete anything that shows real numbers, as was done for the Seller API page. |
| Answers of `/v1/finance/accrual/types` and a sample `/v1/finance/accrual/by-day` for one real day | — | the first real account (gaps 2–5, 16). |

---

## Appendix 1. `operation_type` values of `/v3/finance/transaction/list` (`filter.operation_type`) [JSON, `components.schemas.FinanceTransactionListV3RequestFilter.properties.operation_type.description`], read 2026-12-02

Тип операции:
  - `ClientReturnAgentOperation` — получение возврата, отмены, невыкупа от покупателя;
  - `MarketplaceMarketingActionCostOperation` — услуги продвижения товаров;
  - `MarketplaceSaleReviewsOperation` — приобретение отзывов на платформе;
  - `MarketplaceSellerCompensationOperation` — прочие компенсации;
  - `OperationAgentDeliveredToCustomer` — доставка покупателю;
  - `OperationAgentDeliveredToCustomerCanceled` — доставка покупателю — исправленное начисление;
  - `OperationAgentStornoDeliveredToCustomer` — доставка покупателю — отмена начисления;
  - `OperationClaim` — начисление по претензии;
  - `OperationCorrectionSeller` — инвентаризация взаиморасчетов;
  - `OperationDefectiveWriteOff` — компенсация за повреждённый на складе товар;
  - `OperationItemReturn` — доставка и обработка возврата, отмены, невыкупа;
  - `OperationLackWriteOff` — компенсация за утерянный на складе товар;
  - `OperationMarketplaceCrossDockServiceWriteOff` — доставка товаров на склад Ozon (кросс-докинг);
  - `OperationMarketplaceServiceStorage` — услуга размещения товаров на складе;
  - `OperationSetOff` — взаимозачёт с другими договорами контрагента;
  - `MarketplaceSellerReexposureDeliveryReturnOperation` — перечисление за доставку от покупателя;
  - `OperationReturnGoodsFBSofRMS` — доставка и обработка возврата, отмены, невыкупа;
  - `ReturnAgentOperationRFBS` — возврат перечисления за доставку покупателю;
  - `ItemAgentServiceStarsMembership` — вознаграждение за услугу [«Звёздные товары»](https://s.ozon.ru/e7NlR6b);
  - `MarketplaceSellerShippingCompensationReturnOperation` — компенсация перечисления за доставку;
  - `OperationMarketplaceServicePremiumCashback` — услуга продвижения Premium;
  - `MarketplaceServicePremiumPromotion` — услуга продвижения Premium, фиксированная комиссия;
  - `MarketplaceRedistributionOfAcquiringOperation` — оплата эквайринга;
  - `MarketplaceReturnStorageServiceAtThePickupPointFbsItem` — краткосрочное размещение возврата FBS;
  - `MarketplaceReturnStorageServiceInTheWarehouseFbsItem` — долгосрочное размещение возврата FBS;
  - `MarketplaceServiceItemDeliveryKGT` — доставка КГТ;
  - `MarketplaceServiceItemDirectFlowLogistic` — логистика;
  - `MarketplaceServiceItemReturnFlowLogistic` — обратная логистика;
  - `MarketplaceServicePremiumCashbackIndividualPoints` — услуга продвижения «Бонусы продавца»;
  - `OperationMarketplaceWithHoldingForUndeliverableGoods` — удержание за недовложение товара;
  - `MarketplaceServiceItemDirectFlowLogisticVDC` — логистика вРЦ;
  - `MarketplaceServiceItemDropoffPPZ` — услуга drop-off в пункте приёма заказов;
  - `MarketplaceServicePremiumCashback` — услуга продвижения Premium;
  - `MarketplaceServiceItemRedistributionReturnsPVZ` — перевыставление возвратов на пункте выдачи;
  - `OperationElectronicServiceStencil` — услуга «Трафареты»;
  - `OperationElectronicServicesPromotionInSearch` — услуга «Продвижение в поиске»;
  - `OperationMarketplaceServiceItemElectronicServicesBrandShelf` — услуга «Брендовая полка»;
  - `OperationSubscriptionPremium` — подписка Premium.


## Appendix 2. `services[].name` values of the same list [JSON, `components.schemas.OperationService.properties.name.description`]

  - `MarketplaceNotDeliveredCostItem` — возврат невостребованного товара от покупателя на склад.
  - `MarketplaceReturnAfterDeliveryCostItem` — возврат от покупателя на склад после доставки.
  - `MarketplaceDeliveryCostItem` — доставка товара до покупателя.
  - `MarketplaceSaleReviewsItem` — приобретение отзывов на платформе.
  - `ItemAdvertisementForSupplierLogistic` — доставка товаров на склад Ozon — кросс-докинг.
  - `OperationMarketplaceServiceStorage` — размещения товаров.
  - `MarketplaceMarketingActionCostItem` — продвижение товаров.
  - `MarketplaceServiceItemInstallment` — продвижениe и продажа в рассрочку.
  - `MarketplaceServiceItemMarkingItems` — обязательная маркировка товаров.
  - `MarketplaceServiceItemFlexiblePaymentSchedule` — гибкий график выплат.
  - `MarketplaceServiceItemReturnFromStock` — комплектация товаров для вывоза продавцом.
  - `ItemAdvertisementForSupplierLogisticSeller` — транспортно-экспедиционные услуги.
  - `ItemAgentServiceStarsMembership` — вознаграждение за услугу [«Звёздные товары»](https://s.ozon.ru/e7NlR6b).
  - `MarketplaceServiceItemDelivToCustomer` — последняя миля.
  - `MarketplaceServiceItemDirectFlowTrans` — магистраль.
  - `MarketplaceServiceItemDropoffFF` — обработка отправления.
  - `MarketplaceServiceItemDropoffPVZ` — обработка отправления.
  - `MarketplaceServiceItemDropoffSC` — обработка отправления.
  - `MarketplaceServiceItemFulfillment` — сборка заказа.
  - `MarketplaceServiceItemPickup` — выезд транспортного средства по адресу продавца для забора отправлений — Pick-up.
  - `MarketplaceServiceItemReturnAfterDelivToCustomer` — обработка возврата.
  - `MarketplaceServiceItemReturnFlowTrans` — обратная магистраль.
  - `MarketplaceServiceItemReturnNotDelivToCustomer` — обработка отмен.
  - `MarketplaceServiceItemReturnPartGoodsCustomer` — обработка невыкупа.
  - `MarketplaceRedistributionOfAcquiringOperation` — оплата эквайринга.
  - `MarketplaceReturnStorageServiceAtThePickupPointFbsItem` — краткосрочное размещение возврата FBS.
  - `MarketplaceReturnStorageServiceInTheWarehouseFbsItem` — долгосрочное размещение возврата FBS.
  - `MarketplaceServiceItemDeliveryKGT` — доставка крупногабаритного товара (КГТ).
  - `MarketplaceServiceItemDirectFlowLogistic` — логистика.
  - `MarketplaceServiceItemReturnFlowLogistic` — обратная логистика.
  - `MarketplaceServicePremiumCashbackIndividualPoints` — услуга продвижения «Бонусы продавца».
  - `MarketplaceServicePremiumPromotion` — услуга продвижение Premium, фиксированная комиссия.
  - `OperationMarketplaceWithHoldingForUndeliverableGoods` — удержание за недовложение товара.
  - `MarketplaceServiceItemDropoffPPZ` — услуга drop-off в пункте приёма заказов.
  - `MarketplaceServiceItemRedistributionReturnsPVZ` — перевыставление возвратов на ПВЗ.
  - `OperationMarketplaceAgencyFeeAggregator3PLGlobal` — тарификация агентской услуги Agregator 3PL Global.
  - `MarketplaceServiceItemDirectFlowLogisticVDC` — логистика вРЦ.


## Appendix 3. Names inside `/v1/finance/cash-flow-statement/list` `result.details` [JSON, `components.schemas.FinanceCashFlowStatementListResponse*`, `…Service.name`]

- `details.delivery.delivery_services.items[].name`: `MarketplaceServiceItemDirectFlowLogisticSum` — логистика; `MarketplaceServiceItemDirectFlowLogisticDC` — логистика РЦ; `MarketplaceServiceItemDropoff` — обработка отправления Drop-off; `MarketplaceServiceItemDirectFlowTrans` — магистраль; `MarketplaceServiceDCFlowTrans` — магистраль РЦ; `MarketplaceServiceItemFulfillment` — сборка заказа; `MarketplaceServiceItemDelivToCustomer` — последняя миля.
- `details.return.return_services.items[].name`: `MarketplaceServiceItemReturnAfterDelivToCustomer` — обработка возвратов; `MarketplaceServiceItemReturnPartGoodsCustomer` — обработка частичного невыкупа; `MarketplaceServiceItemReturnNotDelivToCustomer` — обработка отменённых и невостребованных товаров; `MarketplaceServiceItemReturnFlowLogistic` — обратная логистика.
- `details.services.items[].name`: `MarketplaceServiceItemElectronicServiceStencil` — «Трафареты»; `…ElectronicServicesPromotionInSearch` — «Продвижение в поиске»; `…ElectronicServicesBrandShelf` — «Брендовая полка»; `MarketplaceServiceBrandPromotion` and `MarketplaceServiceBrandCommission` — «Продвижение бренда»; `MarketplaceServiceItemMarketingServices` — маркетинговые услуги; `MarketplaceServiceItemTechnicalServicesAndOtherServices` — технические и иные услуги; `MarketplaceServiceItemOtherElectronicServices` — иные электронные услуги; `ItemAgentServiceStarsMembership` — звёздные товары; `MarketplaceReturnStorageServiceAtThePickupPointFbsItem` — краткосрочное размещение возврата FBS; `MarketplaceSaleReviewsItem` — приобретение отзывов на платформе; `MarketplaceServicePremiumCashbackIndividualPoints` — «Бонусы продавца»; `OperationMarketplaceServiceStorage` — услуга размещения товаров; `MarketplaceServiceStockDisposal` — утилизация со стока; `MarketplaceReturnDisposalServiceFbsItem` — утилизация FBS; `MarketplaceServiceItemFlexiblePaymentSchedule` — «Гибкий график выплат»; `MarketplaceServiceProcessingSpoilage` — обработка брака; `MarketplaceServiceProcessingIdentifiedSurplus` — обработка опознанных излишков; `MarketplaceServiceProcessingIdentifiedDiscrepancies` — бронирование места для размещения на складе; `MarketplaceServiceItemInternetSiteAdvertising` — реклама на сайте Ozon; `MarketplaceServiceItemSubscribtionPremium` — премиум-подписка; `MarketplaceAgencyFeeAggregator3PLGlobalItem` — агентское вознаграждение Ozon.
- `details.others.items[].name`: `MarketplaceRedistributionOfAcquiringOperation` — оплата эквайринга; `MarketplaceSellerCompensationLossOfGoodsOperation` — компенсация за уничтоженный товар; `MarketplaceSellerCorrectionOperation` — корректировка стоимости услуг; `OperationCorrectionSeller` — инвентаризация взаиморасчётов; `OperationMarketplaceWithHoldingForUndeliverableGoods` — компенсация за недовложение товаров; `OperationClaim` — начисления по претензиям.
- `details.rfbs`: `transfer_delivery` — перечисления от покупателей; `transfer_delivery_return` — возврат перечислений покупателям; `compensation_delivery_return` — компенсация перечислений за доставку; `partial_compensation` — перечисления частичных компенсаций покупателям; `partial_compensation_return` — возврат частичных компенсаций.
