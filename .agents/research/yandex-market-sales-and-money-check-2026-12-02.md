# Яндекс Маркет, Stage 3 «sales and money»: which official method gives what (read 2026-12-02)

> Read-only research for Stage 3 of the wyo server (sales and returns, Яндекс Маркет's fees, delivery and other charges, advertising spend; the owner types
> a cost price; wyo shows profit per product and per marketplace; wyo never writes to Яндекс Маркет). Nothing was sent to the API: only the description
> files, the official documentation pages (`.md` versions) and two Яндекс Маркет help pages were read. A fact is quoted from a source with its place; **Inference**
> marks a reading of sourced text that is not a quotation; **NOT DOCUMENTED** marks a gap (each becomes a check on the first real account, list in the section
> «Not documented»). Copies of the pages were kept only for the day (not in the repository).

## Sources

| Short name | What | Commit / address | Read |
| --- | --- | --- | --- |
| **T** | the committed description tree `/home/igor/projects/wyo/api/yandex/` (`paths/*.yaml`, `components/schemas/*.yaml`) | `9be9f98e111133efdb31f7260bdb27358b378b29` of 2026-11-10 (`api/yandex/README.md`); server `https://api.partner.market.yandex.ru` (`T openapi.yaml:26-27`) | 2026-12-02 |
| **N** | the newest commit of `https://github.com/yandex-market/yandex-market-partner-api` (read from a shallow clone kept for the day) | `dc4cadb881585f1b450096bfe32d754a3cea9200` of 2026-12-02 10:02:29 +0300 | 2026-12-02 |
| **D** | Яндекс Маркет's documentation pages `https://yandex.ru/dev/market/partner-api/doc/ru/<page>.md` (all answered HTTP 200, none refused); cited `D <page with / as _>.md:<line>`, the line of the `.md` page as served that day | revision `r22418138` (`llms.txt?revision=r22418138`) | 2026-12-02 |
| **H** | Яндекс Маркет's «Справка для продавцов»: `https://yandex.ru/support/marketplace/ru/accounting/transactions` («Финансовые отчеты», HTTP 200) and `…/marketing/subscription` («Подписка», HTTP 200); cited `support_transactions.txt:<line>` and `support_subscription.txt:<line>`, the lines of their text as read that day | — | 2026-12-02 |
| **R1** | `/home/igor/projects/wyo/.agents/research/yandex-market-official-partner-api-check-2026-11-19.md` (key, limits, notifications, numbers) | — | 2026-12-02 |
| **R2** | `/home/igor/projects/wyo/.agents/research/marketplaces-stock-official-documents-check-2026-11-21.md`, Part Y (reports, access levels) | — | 2026-12-02 |

Paths of T are cited from `/home/igor/projects/wyo/api/yandex/` (so `T paths/v2_reports_info_reportId.yaml:12-26`); schemas from `T components/schemas/`.
The access level names below are the `x-auth-scopes` of a method (`T paths/<file>:<line>`); `all-methods` and `all-methods:read-only` are on every method listed and are
not repeated. The limit is `x-resource-limit-config` (`none` = no subscription, `medium` = subscription «Медиум»), also written on the method's page as «Лимит без
подписки … Лимит с подпиской Медиум» (D). Rules that hold for every method: `420` when a limit is met; four requests at once (R1 §4; D `concepts_limits.md:32-37`).

## Short answer (the method chosen for each need; **Inference** where it is a choice)

| Need | Chosen method | Access level the key needs | One line why |
| --- | --- | --- | --- |
| A orders and prices | `getBusinessOrders` (`POST /v1/businesses/{businessId}/orders`) for the order, its prices and statuses; `getOrdersStats` (`POST /v2/campaigns/{campaignId}/stats/orders`) for **fees per order** and payments | orders level `inventory-and-order-processing:read-only` («Просмотр информации о заказах») — the level wyo already requires | `getBusinessOrders` has no fees; `getOrdersStats` has `commissions[]` per order, not deprecated |
| B services (fees) | report `generateUnitedMarketplaceServicesReport` (`POST /v2/reports/united-marketplace-services/generate`); cross-check by report «Отчет по заказам» sheet `services_and_orders_margin` | `finance-and-accounting` (a new level for wyo); the orders report also opens with the orders level | the only place that lists every kind of charge, including storage and subscriptions |
| B payments (cash) | `generateUnitedNettingReport` (`POST /v2/reports/united-netting/generate`) | `finance-and-accounting` | what Яндекс Маркет paid or withheld, by payment order |
| B realization | `generateGoodsRealizationReport` (per shop and month) | `finance-and-accounting` | monthly accounting view; not needed for profit if A and B are read |
| C returns | `getReturns` (`GET /v2/campaigns/{campaignId}/returns`), `getReturn`; notifications `ORDER_RETURN_CREATED`, `ORDER_RETURN_STATUS_UPDATED` only say that something changed | orders level | list with refund status, amount, goods; no per-unit price |
| D fee rates | `getGoodsStats` (`POST /v2/campaigns/{campaignId}/stats/skus`: price, category and `tariffs[]` per SKU) first; `calculateTariffs` (`POST /v2/tariffs/calculate`) for a what-if | products level `offers-and-cards-management:read-only` (wyo already asks) for `getGoodsStats`; `finance-and-accounting` or `pricing(:read-only)` for `calculateTariffs` | the actual charges come from A/B; rates are only an estimate |
| E advertising | per order: `AUCTION_PROMOTION` in `getOrdersStats`, sheet `boost` of the services report; per SKU and period: `generateBoostConsolidatedReport`; per campaign and day: services sheets `shelf` etc., `generateShelfsStatisticsReport`, `generateBannersStatisticsReport`, `generateShowsBoostReport`, `generateMarketingDetalizationReport` | `promotion:read-only` or `finance-and-accounting` | no method gives spend per SKU per day for shelves and banners |
| F other charges | the services report (41 sheets), plus `getOrdersStats.commissions[]` | see B | overlaps listed in F |
| G access | `finance-and-accounting` (+ the two levels wyo already asks for), or `all-methods:read-only` alone | see G | the orders and products levels cover A, C, D(getGoodsStats) and two of the reports |
| H scope | business: `getBusinessOrders`, nearly every report; shop (campaign): `getOrdersStats`, `getReturns`, `getReturn`, `getGoodsStats`, realization report | — | see H |

---

## A. Orders with prices

### A1. `getBusinessOrders` — `POST /v1/businesses/{businessId}/orders`

- **Access levels:** `all-methods`, `all-methods:read-only`, `inventory-and-order-processing`, `inventory-and-order-processing:read-only`,
  **`finance-and-accounting`** (`T paths/v1_businesses_businessId_orders.yaml:12-20`; D `reference_orders_getBusinessOrders.md:36-37`). **Limit** 10 000 requests an hour
  (the same with and without subscription), at most 6 at once (`:21-28`; D `reference_orders_getBusinessOrders.md` limit block). Not deprecated.
- **Pagination:** `pageToken` / `nextPageToken`, `limit` default 50, maximum 50 («автоматически уменьшают»; `T components/parameters/PageLimit50Truncate.yaml:7-12`,
  D `concepts_pagination.md`). Filters: `orderIds` ≤ 50, `campaignIds` ≤ 50, `programTypes`, `statuses`, `substatuses`, `dates`, `fake`, `sourcePlatforms`
  (`T components/schemas/GetBusinessOrdersRequest.yaml:4-85`).
- **Period:** `dates.creationDateFrom/To` and `dates.shipmentDateFrom/To`: «Между начальной и конечной датой … должно быть не больше 30 дней»; default 30 days back;
  `creationDateTo` is not included (`T components/schemas/OrderDatesFilterDTO.yaml:5-43, 44-79`). `dates.updateDateFrom/To` (ISO date-time) has **no maximum written**
  (`:80-87`). The page says «Максимальный диапазон дат за один запрос — 30 дней (передается в параметрах `fromDate` и `toDate`). Если их не передать, возвращается
  информация за последние 30 дней» (D `reference_orders_getBusinessOrders.md:78`) — those two parameter names do not exist in this method (copied from `getOrders`).
- **How far back:** NOT DOCUMENTED (no lower bound is written for any filter).
- **Money fields of an order** (`T components/schemas/BusinessOrderDTO.yaml:15-88`): `prices` (`OrderPriceDTO`), `items[].prices` (`ItemPriceDTO`), `paymentType`
  (`PREPAID` / `POSTPAID` / `UNKNOWN`, `OrderPaymentType.yaml:4-8`), `paymentMethod` (`OrderPaymentMethodType.yaml`).
  - `prices.payment` — «Сумма платежа покупателя»; `prices.subsidy` — «Общая сумма вознаграждений продавцу»; `prices.cashback` — «Сумма, которая оплачена баллами Плюса»;
    `prices.delivery.payment` — «Платеж покупателя за доставку»; `prices.delivery.subsidy` — «Вознаграждение Маркета за доставку» (`OrderPriceDTO.yaml:26-42`,
    `DeliveryPriceDTO.yaml:11-17`).
  - `items[].prices.payment` — «Общая стоимость всех единиц товара»; `.subsidy`, `.cashback`, `.vat` the same per line; «Стоимость всех единиц товара складывается из
    параметров `payment` и `cashback`»; «Если в заказе несколько единиц товаров, в параметрах возвращается суммарное значение»; «Значение `payment`, `cashback` и `subsidy`
    может отличаться от стоимости в каталоге, потому что информация об акциях магазина не возвращается» (`ItemPriceDTO.yaml:5-40`; `OrderPriceDTO.yaml:5-23`).
  - Each value is `{ value, currencyId }` (`CurrencyValueDTO.yaml:1-12`); «Все суммы указаны в валюте магазина».
  - **There is no commissions field in this method** (checked: the 19 properties of `BusinessOrderDTO.yaml` are `orderId, campaignId, programType, externalOrderId, status,
    substatus, creationDate, updateDate, paymentType, paymentMethod, fake, items, prices, delivery, services, buyerType, notes, cancelRequested, sourcePlatform`).
  - Line key: `items[].offerId` (the seller's SKU, `ShopSku`), `items[].id` (the line's number in the order), `count`.
- **Subsidy meaning — Inference:** `subsidy` is the money Яндекс Маркет pays the seller to cover its own discounts («Компенсация за скидку» in the payments report, H
  `support_transactions.txt:118`); the documents do not define it more exactly. Whether `payment + subsidy + cashback` equals the buyer-visible price: NOT DOCUMENTED.
- **How often it updates:** the page of `getOrdersStats` says `getBusinessOrders` gives data «без задержки» (D `reference_orders-stats_getOrdersStats.md:47-51`); the
  best-practice poll rates are in R1 §7.

### A2. `getOrdersStats` — `POST /v2/campaigns/{campaignId}/stats/orders` (name «Детальная информация по заказам»)

- **Access levels:** `inventory-and-order-processing`, `inventory-and-order-processing:read-only` (and the two `all-methods`); **not** `finance-and-accounting`
  (`T paths/v2_campaigns_campaignId_stats_orders.yaml:11-18`; D `reference_orders-stats_getOrdersStats.md:35-41`). **Limit** 10 000 requests an hour, no subscription
  difference (`:19-28`; D `:56`). Models: `fby, fbs, dbs, express` (no `laas`, `:5-10`). **Not deprecated** (no `deprecated`, no `x-deprecation-config` in the file; D page
  has no deprecation note; `N` the same).
- **Request** (`GetOrdersStatsRequest.yaml:3-92`): `dateFrom`/`dateTo` («когда заказ был сформирован», `ГГГГ-ММ-ДД`) **or** `updateFrom`/`updateTo` («за который были
  изменения в заказе (например, статуса или информации о платежах)»); the two pairs «нельзя использовать вместе» (error text «Periods "orderDate" and "orderUpdate" can't be
  specified simultaneously!», D `concepts_error-codes.md:390`); `orders[]` (ids), `statuses[]`, `hasCis`. **No maximum span and no lower bound is written**
  (NOT DOCUMENTED). There is no `fake` filter (the answer has a `fake` flag per order, `OrdersStatsOrderDTO.yaml:37-44`); whether test orders are returned: NOT DOCUMENTED.
- **Pagination:** `pageToken` / `nextPageToken` (`PackagingForwardScrollingPagerDTO.yaml`), `limit` default 100, maximum 200 (`T components/parameters/PageLimit200.yaml:9-11`);
  «В одном запросе можно получить информацию не более чем по 200 заказам» (D `reference_orders-stats_getOrdersStats.md:53`).
- **Freshness:** «Информация по созданным или обновленным заказам может появиться с задержкой до 40 минут» (D `:47-51`).
- **The order** (`OrdersStatsOrderDTO.yaml:1-104`): `id`, `creationDate`, `statusUpdateDate` (UTC+03:00), `status` (`OrderStatsStatusType.yaml`: `CANCELLED_BEFORE_PROCESSING`,
  `CANCELLED_IN_DELIVERY`, `CANCELLED_IN_PROCESSING`, `DELIVERY`, `DELIVERED`, `PARTIALLY_DELIVERED`, `PARTIALLY_RETURNED`, `PENDING`, `PICKUP`, `PROCESSING`, `RESERVED`,
  `RETURNED`, `UNKNOWN`, `UNPAID`, `LOST`), `partnerOrderId`, `paymentType` (`POSTPAID`/`PREPAID`/`UNKNOWN`), `fake`, `deliveryRegion`, `items[]`, `initialItems[]`,
  `payments[]`, `commissions[]`, `subsidies[]`, `currency`.
  - **`items[]`** (`OrdersStatsItemDTO.yaml`): `offerName`, `shopSku`, `marketSku`, `count`, `initialCount`, `prices[]`, `warehouse`, `details[]`, `bidFee`
    («Списанная ставка ближайшего конкурента … ставка 5% обозначается как 500», `:89-100`), `cofinanceThreshold`, `cofinanceValue` («Скидка с Маркетом», `:101-116`).
    «Информация о доставке заказа добавляется отдельным элементом в массиве `items` — параметр `offerName` со значением `Доставка`» (`OrdersStatsOrderDTO.yaml:56-57`) —
    that pseudo-item must not be counted as a product. DBS services (installation, assembly, disposal) are items with `shopServiceType` (`OrdersStatsItemDTO.yaml:5-14`).
  - **`items[].prices[]`** (`OrdersStatsPriceDTO.yaml`): `type` ∈ `BUYER` («цена товара с учетом скидок, в том числе купонов»), `CASHBACK` («баллы Плюса»), `MARKETPLACE`
    («купоны»; `OrdersStatsPriceType.yaml:3-5`); `costPerItem` («Цена или скидка на единицу товара в заказе … Включает НДС») and `total` (all units).
  - **`commissions[]`** (`OrdersStatsCommissionDTO.yaml`): `type` and `actual` («Сумма начисления или корректировки … Точность — два знака»; corrections of
    `SHOP_SERVICE_PLACEMENT` «могут быть отрицательными»). **The types and their meaning** (`OrdersStatsCommissionType.yaml:5-48`):

    | `type` | Яндекс Маркет's wording |
    | --- | --- |
    | `FEE` | «размещение товара на Маркете» |
    | `FULFILLMENT` | «складская обработка. Не возвращается с 1 января 2024 года» |
    | `LOYALTY_PARTICIPATION_FEE` | «участие в программе лояльности и отзывы за баллы» |
    | `AUCTION_PROMOTION` | «буст продаж с оплатой за продажи» |
    | `INSTALLMENT` | «рассрочка. Не возвращается с 24 февраля 2022 года» |
    | `DELIVERY_TO_CUSTOMER` | «доставка покупателю (FBY, FBS). Для DBS и Экспресс — если заказ возвращается через логистику Маркета» |
    | `EXPRESS_DELIVERY_TO_CUSTOMER` | «экспресс-доставка покупателю (Экспресс)» |
    | `AGENCY` | «прием платежа покупателя» |
    | `AGENCY_COMMISSION_3PL` | «услуги перевозки и ТЭО» |
    | `PAYMENT_TRANSFER` | «перевод платежа покупателя» |
    | `RETURNED_ORDERS_STORAGE` | «хранение невыкупов и возвратов (FBS). Для DBS и Экспресс — если заказ возвращается через логистику Маркета» |
    | `SORTING` | «обработка заказа (FBS)» |
    | `INTAKE_SORTING` | «организация забора заказов со склада продавца (FBS)» |
    | `RETURN_PROCESSING` | «обработка заказов на складе (FBS). Для DBS и Экспресс — если заказ возвращается через логистику Маркета» |
    | `ILLIQUID_GOODS_SALE` | «вознаграждение за продажу невывезенных товаров» |
    | `CROSSREGIONAL_DELIVERY` | «доставка средней мили» |
    | `FULFILLMENT_WITHDRAW` | «вывоз со склада» |
    | `ITEM_BOOKING` | «бронирование товара (только для продавцов Market Yandex Go)» |
    | `SHOP_SERVICE_PLACEMENT` | «размещение услуг магазина (DBS)»; accruals and corrections come as separate elements, several per order |
  - **`payments[]`** (`OrdersStatsPaymentDTO.yaml`): `id`, `date`, `type` (`PAYMENT` — оплата, `REFUND` — возврат), `source` (`BUYER`, `MARKET_CESSION` «уступка задолженности
    покупателя»; old: `CASHBACK`, `MARKETPLACE`, `SPLIT`), `total`, `paymentOrder{id,date}`. «Возвращается пустым, если заказ: только начали обрабатывать (даже если он оплачен);
    отменили до момента передачи в доставку. Окончательная информация о расчетах по заказу вернется после его финальной обработки (например, после перехода в статус `DELIVERED`)»
    (`OrdersStatsOrderDTO.yaml:74-83`). These are money **paid in by the buyer / refunded**, not Яндекс Маркет's payout to the seller.
  - **`subsidies[]`** (`OrdersStatsSubsidyDTO.yaml`): `operationType` (`ACCRUAL` начисление, `DEDUCTION` списание), `type` (`YANDEX_CASHBACK` — «скидка по подписке Яндекс Плюс»,
    `SUBSIDY` — «скидка Маркета (по акции, промокоду, купону и т. д.)», `DELIVERY` — «скидка за доставку (DBS)»; `OrdersStatsSubsidyType.yaml:4-8`), `amount` — these are
    «баллы, которые используются для уменьшения стоимости размещения» (points that reduce the placement fee), i.e. an offset against `FEE`, **not** a payment to the seller
    (`OrdersStatsSubsidyDTO.yaml:1-5`). Whether the points are already inside `commissions[].actual`: NOT DOCUMENTED.
- **Returns inside an order:** `items[].details[]` (`itemStatus` `REJECTED` — added to the order but not paid, `RETURNED`; `itemCount`; FBY only: `updateDate`, `stockType`;
  `OrdersStatsDetailsDTO.yaml`, `OrdersStatsItemStatusType.yaml`).

### A3. `getOrders` / `getOrder` (per shop)

`deprecated: true`, `degradation-start-date: 2027-01-18`, `shutdown-date: 2027-04-12`, `replacement-operation-id: getBusinessOrders`
(`T paths/v2_campaigns_campaignId_orders.yaml:36-39, 43`; the same for `getOrder`). Not to be used.

### A4. The report «Отчет по заказам» as a per-order profit source

`generateUnitedOrdersReport`, see B6. It is the only report whose own help text says: «Отчет поможет узнать информацию о платежах от покупателей, стоимости оказанных услуг,
посчитать вашу выручку и прибыль по каждому заказу» (H `support_transactions.txt:246`).

---

## B. Reports (asynchronous)

### B0. How every report works (applies to B1–B9, E, F)

1. `POST …/generate` answers `{ "status", "result": { "reportId" (string), "estimatedGenerationTime" (ms) } }` (`T components/schemas/GenerateReportDTO.yaml:5-17`).
2. `GET /v2/reports/info/{reportId}` (`getReportInfo`): **limit 100 requests a minute** (both tiers), `T paths/v2_reports_info_reportId.yaml:31-40`; access levels: `all-methods`,
   `all-methods:read-only`, `settings-management`, `finance-and-accounting`, `offers-and-cards-management(:read-only)`, `pricing(:read-only)`,
   `inventory-and-order-processing(:read-only)`, `promotion(:read-only)`, `communication`, `supplies-management:read-only` (`:12-26`) — **a key that was allowed to start a
   report can read it back, including the two levels wyo already asks for**. Optional query `sourceType` `SELLER` (default) / `ADVERTISER` (`T components/parameters/SourceType.yaml`).
3. Answer `result` (`ReportInfoDTO.yaml:1-43`): `status` ∈ `PENDING`, `PROCESSING`, `FAILED`, `DONE` (`ReportStatusType.yaml`); `subStatus` ∈ `NO_DATA` («для такого отчета или
   документа нет данных»), `TOO_LARGE` («отчет или документ превысил допустимый размер — укажите меньший период времени или уточните условия запроса»), `RESOURCE_NOT_FOUND`
   (`ReportSubStatusType.yaml:1-15`); `generationRequestedAt`, `generationFinishedAt`, `estimatedGenerationTime` (ms), `file`.
   (The step-by-step page writes «status = FAILED или status = NODATA», D `step-by-step_reports.md:66` — no such status in the schema: NOT DOCUMENTED which is right.)
4. **The file link:** «Ссылка актуальна **60 минут** с момента получения ответа. При каждом запросе `GET /v2/reports/info/{reportId}` генерируется новая ссылка, срок действия
   которой ограничен. Рекомендация для интеграций: сразу после получения ссылки скачайте отчет и сохраните его у себя» (`ReportInfoDTO.yaml:19-36`); «новая подписанная ссылка»
   (D `step-by-step_reports.md:121`). **The host of that link is NOT documented** (the schema type is `string`; examples show `"file": "example"`, D `reference_reports_getReportInfo.md:187`).
   How long the **report itself** lives on Яндекс Маркет's side: NOT DOCUMENTED.
5. **Formats** (query `format`, `T components/schemas/ReportFormatType.yaml:4-12`): `FILE` (default) — «файл с электронной таблицей (XLSX)»; `CSV` — «ZIP-архив с CSV-файлами на
   каждый лист отчета»; `JSON` — «ZIP-архив с JSON-файлами на каждый лист отчета». **Language** (query `language`, `ReportLanguageType.yaml:1-9`) `RU` / `EN` exists only on some
   reports (services, payments, orders — see the table). Each report's page lists for every sheet the file name (`файл **placement**`) and per column three names: CSV
   (`BUSINESS_ID`), JSON (`businessId`), XLSX (`Информация о бизнесе/ID бизнес-аккаунта`) and a type (`integer`, `string`, `number`). The tables are in D, quoted below in part.
   **Inference:** CSV or JSON is the readable choice for a program (stable names); the XLSX header is localized and, in one place, shows an unexpanded template
   (`Заказы/${mbi.reports.statistics:mbi.reports.statistics.column.shop.sku}` for `SHOP_SKU`, D `reference_reports_generateGoodsRealizationReport.md`, sheets `transferred_to_delivery`, `delivered`).
   «Учитывайте, что структура и содержание отчетов могут меняться без предварительного уведомления: может появиться новая колонка или измениться название листа»
   (D `concepts_best-practices.md:136`).
6. **Limits of generation:** every generate method below (except `closure-documents`): **«1 запрос в 2 минуты», with subscription «Медиум» «1 запрос в минуту»**
   (`x-resource-limit-config`, `T paths/<file>:<line>` in B1–B9; D pages). «Количество одновременно генерируемых отчетов зависит от вашего тарифного плана» (D `concepts_limits.md:92`);
   on the pages with the note: «**Без подписки или тариф «Лайт»** — доступны данные за последние 90 дней, одновременно может генерироваться 1 отчет; **Тариф «Медиум»** — доступны данные за
   последние 400 дней, одновременно может генерироваться до 10 отчетов» (e.g. D `reference_reports_generateBoostConsolidatedReport.md:92-102`). The error table: «Without subscription, you
   cannot request data older than 90 days. The dateFrom ('dateFrom') is too far in the past.» / «You cannot request data older than 400 days» — «Встречается в методах генерации отчетов»;
   «Active reports limit exceeded, limit='limit'» (D `concepts_error-codes.md:392, 394, 629`). Subscription «Медиум»: «Возможность скачивать статистику и данные через API за длительные периоды —
   до 400 дней» (H `support_subscription.txt:194`). **A way to read the seller's tier through the API: NOT DOCUMENTED** (a wyo plan can only learn it from the error above).
7. **Scope of the request:** a report is asked for a business (`businessId` in the body) with an optional list `campaignIds`, except where noted (H).
8. **In the newest commit** every report generate method has `x-resource-limit-config.subject: business` (the limit counts per business), see «Differences in the newest commit».

### B1. «Отчет по стоимости услуг» — `generateUnitedMarketplaceServicesReport` — `POST /v2/reports/united-marketplace-services/generate`

- **Access levels:** `finance-and-accounting` (and the two `all-methods`) only (`T paths/v2_reports_united-marketplace-services_generate.yaml:12-15`; D `reference_reports_generateUnitedMarketplaceServicesReport.md:41-43`).
  **Limit** 1 in 2 minutes / 1 a minute with «Медиум» (`:19-28`; D `:1835`). Models: all (`fby, dbs, fbs, express, laas`). Not deprecated.
- **Query:** `format`, `language`. **Body** (`GenerateUnitedMarketplaceServicesReportRequest.yaml`): `businessId` (required); two kinds of report chosen by which fields are filled (D `:50-58`):
  by **date of the service** — `dateFrom` + `dateTo` («Максимальный период — 3 месяца», `YYYY-MM-DD`, `:40-48`), by **date of the act** — `yearFrom`, `monthFrom`, `yearTo`, `monthTo`
  (`:49-60`); «Заказать отчеты обоих типов одним запросом нельзя». The page's table names the act fields `year` и `month`, the schema has the four `…From`/`…To` ones (NOT DOCUMENTED
  which is right; the schema is what the generated client uses). Filters: `placementPrograms` (`FBS` = «FBS или Экспресс», `FBY`, `DBS`, `LAAS`; `PlacementType.yaml`), `inns`,
  `campaignIds`. Parameters `dateTimeFrom`/`dateTimeTo` were «устарел … будет отключен 12.10.2026» (`x-deprecation-config.shutdown-date: '2026-10-12'`, `:10-39`) — **already
  past; use `dateFrom`/`dateTo`**.
- **What it contains:** 41 sheets, one per kind of service (list and columns below, D `:62-1830`; sheet line numbers in D). Common to every sheet: `BUSINESS_ID`, `PLACEMENT_MODEL`
  (`placementModel`), `PARTNER_ID` (the shop), `PARTNER_NAME`, `INN`, `PLACEMENT_CONTRACT`, `PROMOTION_CONTRACT`. The columns that matter for profit:
  - Order sheets: `ORDER_ID`, `ORDER_CREATION_DATE_TIME`, `SHOP_SKU` («Ваш SKU»), `OFFER_NAME`, `PRICE` («Ваша цена за шт.»), `COUNT`, `SERVICE_NAME` («Услуга»), `TARIFF`, `UNIT`,
    `SERVICE_DATE_TIME` («Дата и время оказания услуги»), `ACT_DATE` («Дата формирования акта»), `SERVICE_PRICE` / `TOTAL_AMOUNT` («Стоимость услуги»). On `placement` and `sale_commission`
    also `AMOUNT_WITHOUT_BONUSES` («Стоимость услуги без скидок и наценок») and the modifiers: `FEE_BENEFIT_TARIFF` / `FEE_BENEFIT_DISCOUNT` («Вызовы и награды»), `DAYS_OF_DELAY`,
    `LATE_ORDER_EXECUTION_FEE_TARIFF`, `CANCELLATION_ORDER_FEE_TARIFF`, `QUALITY_INDEX_MIN_TARIFF`, `QUALITY_INDEX_MAX_TARIFF`, `QUALITY_INDEX_AMOUNT` («Отмены по вине продавца, отгрузка или
    доставка не вовремя»), `DECOUPLING_TARIFF`, `DECOUPLING_PRICE_CHANGE` («Умное предложение»), `INDIVIDUAL_DISCOUNT`, `LOYALTY_DISCOUNT`, `NETTING` («Скидка за участие в совместных акциях»).
  - Sheets (file name — title): `placement` Размещение товаров и услуг; `sale_commission` Поручение на продажу; `warehouse_processing` Складская обработка; `goods_acceptance` Приемка поставки;
    `loyalty_and_reviews` Программа лояльности и отзывы; `boost` Буст продаж, оплата за продажи; `installment_plan` Рассрочка; `shelf` Полки; `cpm-boost` Буст продаж, оплата за показы;
    `product-banners` Товарные баннеры; `banners` Баннеры; `pushes` Пуш-уведомления; `popups` Поп-ап уведомления; `delivery` Доставка покупателю; `crossregional_delivery` Доставка (средняя миля);
    `express_delivery` Экспресс-доставка покупателю; `delivery_from_abroad` Доставка из-за рубежа; `agency_commission_3pl` Перевозка и ТЭО; `payment_accepting` Приём платежа; `payment_transfer`
    Перевод платежа; `money_withdraw` Поручение на перевод платежа; `item_booking` Бронирование товара; `paid_storage_before_31-05-22`, `paid_storage_after_01-06-22`, `paid_storage_after_01-09-26`
    Платное хранение; `delivery_via_transit_warehouse` Поставка через транзитный склад; `reception_of_surplus` Приём излишков на складе; `product_marking` Нанесение знака маркировки;
    `export_from_warehouse` Вывоз со склада, СЦ, ПВЗ; `intake_logistics` Организация забора заказов; `order_processing` Обработка заказов в СЦ или ПВЗ; `order_processing_on_warehouse` Обработка заказов на
    складе; `storage_of_returns` Хранение невыкупов и возвратов; `expropriation` Вознаграждение за продажу; `utilization` Организация утилизации; `extended_service_access` Расширенный доступ к сервисам;
    `business_subscription` Подписки; `personal_manager` Персональный менеджер; `mailing` Рассылки; `web` Реклама на внешних площадках; `tv` ТВ реклама; `yandex-market` Реклама на Маркете; `pads`
    Видеобаннеры в такси.
  - Not tied to an order: advertising sheets carry `CAMPAIGN_ID`/`CAMPAIGN_NAME`, `SERVICE_DATE`, `EVENTS_COUNT`, `SURFACE_TYPE`, `DAILY_LIMIT`, `PAYMENT`, `BONUS_PAID`, `NETTING`, `SERVICE_PRICE`
    (sheets `shelf`, `cpm-boost`, `product-banners`, `banners`, `pushes`, `popups`, `mailing`, `web`, `tv`, `yandex-market`, `pads`); storage sheets carry `SHOP_SKU`, `WAREHOUSE`,
    `TARIFF`, `STORAGE_PERIOD`, `SERVICE_DATE`, `PAID_STORAGE` (`paid_storage_after_01-06-22`) and `CLUSTER`, `FIRST_SEEN_AT`, `FREE_DAYS`, `IS_KGT`, `PAID_STORAGE` (`paid_storage_after_01-09-26`);
    subscription sheets carry `SERVICE_NAME`, `TARIFF`, `SERVICE_DATE`, `SERVICE_PRICE`, `COMMENTARY`.
  - **Which date means what** (H `support_transactions.txt:165-185`): «Комиссия за заказ» — «дата перехода заказа в статус Доставлен»; «Продвижение ставками» — «дата перехода заказа в статус
    Доставлен»; the processing of a unit — «дата передачи товара со склада в службу доставки или в сортировочный центр»; the return's processing and delivery are **added to** the order's processing and
    delivery cost (the example 25 ₽ + 50 ₽ = 75 ₽).
  - The values of `SERVICE_NAME`, `RECORD_TYPE`, `PAYMENT_TYPE`, `TRANSACTION_TYPE`: NOT DOCUMENTED (the columns are typed `string` only). How `placement` differs from `sale_commission`: NOT DOCUMENTED.
  - Date and number formats inside the CSV/JSON cells (`SERVICE_DATE_TIME` is `string`): NOT DOCUMENTED.
- **Does it cover every shop of the business:** the body names `businessId` and optional `campaignIds` («Список идентификаторов кампании тех магазинов, которые нужны в отчете»); every row carries `PARTNER_ID`
  — **Inference:** without `campaignIds` it covers the whole business.
- **How often it updates / how long it takes:** NOT DOCUMENTED (`estimatedGenerationTime` is returned per request).

### B2. «Отчет по платежам» — `generateUnitedNettingReport` — `POST /v2/reports/united-netting/generate`

- **Access levels:** `finance-and-accounting` (`T paths/v2_reports_united-netting_generate.yaml:11-14`). **Limit** 1 in 2 minutes / 1 a minute (`:18-27`; D `reference_reports_generateUnitedNettingReport.md:306`). Query `format`, `language`.
- **Body** (`GenerateUnitedNettingReportRequest.yaml`): `businessId` (required) and one of three types (D `:50-66`): **payments for a period** — `dateFrom`+`dateTo` («Максимальный период — 3 месяца»; «В отчет попадают все
  платежи, которые были выплачены и начислены в выбранный период. Пример: если перевод выполнен 31 августа и зачислен 1 сентября, он попадет в отчет за оба месяца»); **a payment order** — `bankOrderId` +
  `bankOrderDateTime`; **Market points** («баллы Маркета») — `monthOfYear{year,month}`. «Заказать отчеты нескольких типов одним запросом нельзя». Filters `placementPrograms`, `inns`, `campaignIds`.
  `dateTimeFrom`/`dateTimeTo`: shut down 2026-10-12 (as B1).
- **Sheets:** `transaction_date` «Отчёт о платежах» (33 columns); `netting_report_accruals`, `netting_report_returns_and_compensations`, `netting_report_retentions` «Отчёт о платежном поручении»; `netting_bonuses`
  «Отчёт по баллам». Main columns of `transaction_date`: `TRANSACTION_DATE`, `TRANSACTION_ID`, `ORDER_ID`, `SHOP_ORDER_ID`, `ORDER_CREATION_DATE`, `ORDER_DELIVERY_DATE`, `CLAIM_NUMBER` («Номер и дата претензии»),
  `ORDER_TYPE`, `SHOP_SKU`, `ACT_ID`, `ACT_DATE`, `OFFER_OR_SERVICE_NAME` («Название товара (к начислению) или услуги (к удержанию)»), `COUNT`, `TRANSACTION_SUM`, `VAT_RATE`, `VAT_SUM`, `TRANSACTION_TYPE`,
  `TRANSACTION_SOURCE`, `PAYMENT_STATUS`, `BONUS_ACCOUNT_YEAR_MONTH`, `BANK_ORDER_DATE`, `BANK_ORDER_ID`, `BANK_SUM` («Сумма платежного поручения или удерживаемая за услуги сумма»), `COMMENTS`.
- **Meaning of the lines** (H `support_transactions.txt:96-104`): «Начисление» — Маркет перечисляет средства за заказы и компенсирует скидки; «Удержание» — Маркет удерживает средства за услуги, возврат платежей
  покупателю, компенсации за скидки; «Возврат» — Маркет удерживает перечисленные средства при возврате или отмене. «Оплату по акту … за текущий месяц Маркет удерживает из платежа покупателя».
  The sources of a transaction (`Платеж покупателя`, `Компенсация за скидку`, `Компенсация за оплату бонусами Спасибо` / `Яндекс Плюса`, `Возврат платежа покупателя`, `Возврат компенсации за скидку` …,
  `Компенсация расходов покупателя при возврате брака`, H `support_transactions.txt:116-133`) are the values of «Источник транзакции» as named in the help; the **exact strings** that arrive in
  `TRANSACTION_SOURCE`/`TRANSACTION_TYPE`: NOT DOCUMENTED.
- Use for wyo: cash actually received, by payment order. **Inference.**

### B3. «Отчет по реализации» — `generateGoodsRealizationReport` — `POST /v2/reports/goods-realization/generate`

- **Access levels:** `finance-and-accounting` (`T paths/v2_reports_goods-realization_generate.yaml:11-14`). **Limit** 1 in 2 minutes / 1 a minute (`:18-27`; D `…GoodsRealizationReport.md:1398`). Query `format` only (no language).
- **Body** (`GenerateGoodsRealizationReportRequest.yaml:5-40`): **`campaignId`** (a shop, required), `year`, `month` (required), `inns`, `placementPrograms`, `placementContracts`. **One shop and one calendar month per request.**
- **Sheets for FBY, FBS, Экспресс** (D `…:54-805`): `transferred_to_delivery`, `delivered`, `unredeemed`, `returned`, `lost_items`; **for DBS** (D `:805-1500`): `transferred_to_delivery`, `delivered`, `unredeemed`, `returned`.
  Columns of a goods sheet: `ORDER_ID`, `YOUR_ORDER_ID`, `ORDER_TYPE`, `OFFER_NAME`, `YOUR_SKU`, `SHOP_SKU`, `*_COUNT` (`TRANSFERRED_TO_DELIVERY_COUNT`, `DELIVERED_COUNT`, `UNREDEEMED_COUNT`, `RETURNED_COUNT`),
  `ORDER_CREATION_DATE`, `TRANSFERRED_TO_DELIVERY_DATE`, `DELIVERY_DATE`, `*_WAREHOUSE_OR_SC_ACCEPT_DATE`, `PAYMENT_TYPE`, `VAT`, `PRICE_WITH_VAT_AND_NO_DISCOUNT` («Цена c НДС без учёта скидок за шт.»),
  `SHOP_MARKETPLACE_DISCOUNT` («Ваша скидка по акции маркетплейса на 1 шт.»), `SPASIBO_DISCOUNT`, `YANDEX_PLUS_DISCOUNT`, `PRICE_WITH_VAT_AND_ALL_DISCOUNTS` («Цена с НДС с учётом всех скидок за шт.»), and totals
  `DELIVERED_PRICE_SUM_WITH_VAT_AND_DISCOUNTS`, `RETURN_PRICE_SUM_WITH_VAT_AND_DISCOUNTS`, `UNREDEEMED_PRICE_SUM_WITH_VAT_AND_DISCOUNTS` etc.; `lost_items` has `COMPENSATION_DATE`, `DECOMPENSATION_DATE`
  («Компенсации/Дата автокомпенсации»). **It holds no fees.** Receipts and УПД columns also exist.
- The help: «Отчет показывает статус заказов в том месяце, который вы выбрали … который также формируется ежемесячно» (H `support_transactions.txt:207`). The help explains why the revenue differs from the orders report:
  orders can be placed in one period and delivered in another (H `support_transactions.txt:332-336`).

### B4. «Отчет по бусту продаж» — `generateBoostConsolidatedReport` — `POST /v2/reports/boost-consolidated/generate`

See E1.

### B5. Marketing and promotion reports

See E2–E5 (`generateShelfsStatisticsReport`, `generateBannersStatisticsReport`, `generateShowsBoostReport`, `generateMarketingDetalizationReport`).

### B6. «Отчет по заказам» — `generateUnitedOrdersReport` — `POST /v2/reports/united-orders/generate`

- **Access levels:** `finance-and-accounting`, `promotion`, `promotion:read-only`, **`inventory-and-order-processing`, `inventory-and-order-processing:read-only`** (`T paths/v2_reports_united-orders_generate.yaml:11-21`;
  D `reference_reports_generateUnitedOrdersReport.md:42`) — the orders level wyo already requires is enough. **Limit** 1 in 2 minutes / 1 a minute (`:22-34`; D `:681`). Query `format`, `language`.
- **Body** (`GenerateUnitedOrdersRequest.yaml:5-31`): `businessId`, `dateFrom`, `dateTo` («Максимальный период — 1 год»), `campaignIds`, `promoId` («Идентификатор акции, товары из которой нужны в отчете»).
  Data window: «Без подписки … доступны данные за последние 90 дней, одновременно может генерироваться 1 отчет; Тариф «Медиум» — одновременно может генерироваться до 10 отчетов» (D `:668-670`; the page for this
  report does not say 400 days).
- **Sheets** (D `…UnitedOrdersReport.md:59-700`): `orders_and_offers_transactions` «Транзакции по заказам и товарам» (77 columns, one row per order line: `ORDER_ID`, `PARTNER_ORDER_ID`, `CREATION_DATE`, `SHOP_SKU`, `OFFER_NAME`,
  `PARTNER_PRICE_FOR_DELIVERY` «Ваша цена (за шт.)», `BILLING_PRICE` «Цена продажи (за шт.)», `COFINANCE_TRESHOLD`, `COFINANCE_VALUE`, `COFINANCE_SUBSIDY` «Скидка Маркета, если товар участвовал в софинансировании»,
  `MARKETPLACE_SUBSIDY` «Другие скидки Маркета (за шт.)», `SPASIBO`, `YANDEX_PLUS`, `TRANSFERRED_FOR_DELIVERY`, `DELIVERED_OR_RETURNED`, `DELIVERY_DATE`, `OFFER_STATUS`, `STATUS_CHANGED`, `PAYMENT_TYPE`, the buyer
  payment `BUYER_PAYMENT_AMOUNT` with its bank order, and the groups «Платёж за скидку Маркета», «…Спасибо», «…Яндекс Плюс», «Возврат платежа покупателя» (`REFUND_*`), «Выплата расходов покупателю при возврате товара
  ненадлежащего качества» (`DEFECT_REFUND_*`), `NETTING_AMOUNT`, `NETTING_TRANSACTION_STATUS`); **`services_and_orders_margin` «Услуги и маржа по заказам»** (34 columns, **one row per order**: `SUMMARY_COMMISSION`
  «Все услуги Маркета за заказы», `SUM_BILLING_PRICE_OF_ITEMS` «Цена продажи (за шт.)», `INCOME_WITHOUT_SERVICES` «Доход за вычетом услуг Маркета», `BUYER_PAYMENT`, `BUYER_PAYMENT_STATUS`, `BANK_ORDER_ID` and the
  split of services: `SALE_COMMISSION` «Размещение товаров на витрине», `WAREHOUSE_PROCESSING`, `LOYALTY_PROGRAM`, `BOOST`, `INSTALLMENT`, `BUYER_DELIVERY`, `CROSSREGIONAL_DELIVERY`, `BUYER_EXPRESS_DELIVERY`,
  `CROSSBORDER_DELIVERY`, `BUYER_PAYMENT_ACCEPT`, `BUYER_PAYMENT_TRANSFER`, `ORDER_INTAKE`, `ORDER_PROCESSING`, `RESUPPLY_HANDLING`, `RETURN_RESUPPLY`, `EXPROPRIATION_RESALE`); `services_with_decoupling`
  «Заказы с умн.ценообразованием» (37 columns, per order line: `SHOP_PRICE`, `SELLING_PRICE`, `EXTRA_INCOME` «Разница между вашей ценой и ценой продажи», `SUMMARY_COMMISSION`, `INCOME_WITHOUT_SERVICES`,
  `EXTRA_DECOUPLING_MARGIN`, `NET_DECOUPLING_GAIN`, the same split of services).
- **Why it matters:** it gives, per order, the fees already split by kind — the same numbers as `getOrdersStats.commissions[]` in another form (see F) — and is reachable with the orders level. **Inference.**

### B7. «Отчет по невыкупам и возвратам» — `generateUnitedReturnsReport` — `POST /v2/reports/united-returns/generate`

- **Access levels:** `finance-and-accounting`, `inventory-and-order-processing(:read-only)` (`T paths/v2_reports_united-returns_generate.yaml:12-20`). **Limit** 1 in 2 minutes / 1 a minute. Query `format` only.
- **Body** (`GenerateUnitedReturnsRequest.yaml:5-37`): `businessId`, `dateFrom`, `dateTo`, `campaignIds`, `returnType` (`UNREDEEMED`/`RETURN`), `returnStatusTypes` (shipment statuses). Window: 90 days without subscription (D
  `reference_reports_generateUnitedReturnsReport.md:229`); the period maximum is not written.
- **Sheets** `returns_ready_for_pickup` (28 columns), `returns_for_selected_range` (33): `ORDER_ID`, `SHOP_SKU`, `PRODUCT_NAME`, `PRICE` («Ваша цена (за шт.)»), `MARKETPLACE_DISCOUNT`, `SPASIBO_DISCOUNT`, `YANDEX_PLUS_DISCOUNT`, `TYPE`, `COUNT`,
  `COUNT_OF_FIT`, `RETURN_NUMBER`, `STATUS`, `DATE_OF_RETURN_CREATION`, `RETURN_PICKED_DATE`, `RETURN_LOST_DATE`, `RETURN_REASON`, `CHARGEABLE_STORAGE_DAYS_NUMBER`. **No refund amount.**

### B8. Other money-related reports (read; not chosen)

- `generateKeyIndicatorsReport` (`POST /v2/reports/key-indicators/generate`, `T paths/v2_reports_key-indicators_generate.yaml:11-19`): scopes `finance-and-accounting`, `promotion`, `promotion:read-only`; body `businessId` **or** `campaignId`, and
  `detalizationLevel` `WEEK` / `MONTH` (`GenerateKeyIndicatorsRequest.yaml:3-17`). Sheets `key_indicators_summary` / `_revenue` / `_sales` / `_expenses` / `_full`: `PERIOD`, `GMV` («Выручка, ₽»), `TOTAL_SUBSIDY`,
  `SERVICES_WITHOUT_PROMOTION`, `FEE`, `PAYMENT_ACCEPTANCE_AND_TRANSFER`, `LOGISTIC_SERVICES`, `WAREHOUSE_SERVICES`, `PROMOTION_SERVICES`, `BOOST`, `PROMOTION_WITH_SHOWS`, `LOYALTY_PARTICIPATION_FEE`,
  `EXTENDED_ACCESS_PAYMENT`. Totals by week or month — a cross-check for a month, not a source per product. Window 90/400 days (D `reference_reports_generateKeyIndicatorsReport.md:474-475`).
- `generateShowsSalesReport` («Аналитика продаж», `POST /v2/reports/shows-sales/generate`): limit **1 in 10 minutes** / 1 in 6 (`T paths/v2_reports_shows-sales_generate.yaml`); sheet `sales_funnel_report` per day and `OFFER_ID` with
  shows, clicks, carts, ordered and delivered amounts (`ORDER_ITEMS_DELIVERED_TOTAL_AMOUNT`, `…_COUNT`), returned counts — **no costs**.
- `generateClosureDocumentsDetalizationReport` («схождение с закрывающими документами», `POST /v2/reports/closure-documents/detalization/generate`): body `campaignId`, `monthOfYear`, `contractType` (`INCOME` договор на
  размещение / `OUTCOME` на продвижение / `MARKETING`; `GenerateClosureDocumentsDetalizationRequest.yaml`, `ClosureDocumentsContractType.yaml`); sheets `period_closure_income_summary`, `…_payments`, `…_refunds`, `…_sold_refunds`,
  `…_sold_defect_refunds`, `…_fees` «Удержано за услуги Маркета», **`…_fines` «Удержано штрафов»**, `…_crossborder_delivery_compensation`, `…_compensations` «Компенсации от Маркета», `…_netting` «Премия», `…_premium_correction`,
  `…_mutual_liabilities` «Зачет взаимных обязательств» (D `reference_reports_generateClosureDocumentsDetalizationReport.md`). Per shop and month; the only report whose sheet is named «штрафы» (penalties).
  Error: «Contract with type MARKETING was signed with the agency» (D `concepts_error-codes.md:384`).
- `generateGoodsMovementReport`, `generateGoodsTurnoverReport`, `generateGoodsPricesReport`, `generateSalesGeographyReport`, `generateCompetitorsPositionReport`, `generateJewelryFiscalReport`,
  `generateClosureDocumentsReport` (limit 1 000 an hour): not about the seller's money flows for profit; not read in detail.

### B9. Marketing detalization (cash side of advertising) — see E5.

---

## C. Returns

### C1. `getReturns` — `GET /v2/campaigns/{campaignId}/returns`; `getReturn` — `GET /v2/campaigns/{campaignId}/orders/{orderId}/returns/{returnId}`

- **Access levels:** `inventory-and-order-processing`, `inventory-and-order-processing:read-only` (`T paths/v2_campaigns_campaignId_returns.yaml:12-19`; `…_returns_returnId.yaml:12-19`). **Limits:** `getReturns` 5 000 requests an hour
  (`:20-32`; D `reference_returns_getReturns.md:60`), `getReturn` 7 000 an hour (D `reference_returns_getReturn.md:58`); the same with «Медиум». Models: `fbs, dbs, express, fby, laas`. Not deprecated.
- **Query of `getReturns`** (`T paths/v2_campaigns_campaignId_returns.yaml:44-170`): `pageToken` / `limit` (default 50, maximum 100, truncated, `PageLimit100Truncate.yaml`), `orderIds` (≤ 50), `statuses` (`RefundStatusType`),
  `shipmentStatuses` (`ReturnShipmentStatusType`), `type` (`UNREDEEMED` / `RETURN`, «Если не указать, в ответе будут и невыкупы, и возвраты»), `fromDate`, `toDate` («по дате обновления», `ГГГГ-ММ-ДД`;
  `:105-125`). The old `from_date`/`to_date` «устарел … будет отключен 12.10.2026» (`:127-170`; **already past**). **No maximum span and no lower bound is written** (NOT DOCUMENTED).
- **A return** (`T components/schemas/ReturnDTO.yaml`): `id`, `orderId`, `creationDate`, `updateDate` (ISO 8601 with offset), `refundStatus` («актуален только для `returnType=RETURN`»), `shipmentStatus`, `shipmentRecipientType`,
  `logisticPickupPoint`, `pickupTillDate`, **`amount`** (`CurrencyValueDTO` «Сумма возврата», `:72-74`; the old `refundAmount` in kopecks is «устарел и будет отключен 12.10.2026», `:57-71`), **`items[]`**
  (`ReturnItemDTO.yaml`: `shopSku`, `marketSku`, `count`, `decisions[]`, `instances[]`, `tracks[]`), **`returnType`** (`UNREDEEMED` — невыкуп, `RETURN` — возврат, `ReturnType.yaml`), `fastReturn`
  («Быстрый возврат денег за дешевый брак», only for `RETURN`).
  - A decision (`ReturnDecisionDTO.yaml`): `returnItemId`, `count`, `decisionType` (`REFUND_MONEY`, `REFUND_MONEY_INCLUDING_SHIPMENT`, `FAST_REFUND_MONEY`, `PARTIAL_MONEY_REFUND`, `DECLINE_REFUND`, `REPAIR`, `REPLACE`, …),
    **`amount`** («Сумма возврата», `:36-38`), **`partnerCompensationAmount`** («Компенсация за обратную доставку», `:54-56`); the old kopeck fields `refundAmount`, `partnerCompensation` also shut down 2026-10-12.
  - `refundStatus` (`RefundStatusType.yaml:5-52`): `STARTED_BY_USER`, `REFUND_IN_PROGRESS`, `REFUNDED` («деньги возвращены»), `FAILED`, `WAITING_FOR_DECISION` (DBS), `DECISION_MADE` (DBS), `REFUNDED_WITH_BONUSES`,
    `REFUNDED_BY_SHOP`, `COMPLETE_WITHOUT_REFUND`, `CANCELLED`, `REJECTED`, `PREMODERATION_DISPUTE`, `PREMODERATION_DECISION_WAITING`, `PREMODERATION_DECISION_MADE`, `PREMODERATION_SELECT_DELIVERY`, `UNKNOWN`.
    `shipmentStatus` (`ReturnShipmentStatusType.yaml:5-50`): `CREATED`, `RECEIVED`, `IN_TRANSIT`, `READY_FOR_PICKUP`, `PICKED`, `LOST`, `EXPIRED`, `CANCELLED`, `FULFILMENT_RECEIVED`, `PREPARED_FOR_UTILIZATION`,
    `NOT_IN_DEMAND`, `UTILIZED`, `READY_FOR_EXPROPRIATION`, `RECEIVED_FOR_EXPROPRIATION`, `UNKNOWN`. Per-unit logistic status and stock type: `ReturnInstanceDTO.yaml` (`stockType` `FIT` годный, `DEFECT` бракованный …).
- **There is no unit price in a return**; join with the order by `orderId` + `shopSku`. Whether `amount` includes delivery: NOT DOCUMENTED. Return as an unredeemed order vs a return after receipt: «невыкуп» is refused before receipt,
  «возврат» after (D `step-by-step_returns.md:21-22`).
- The money consequences of a return elsewhere: `getOrdersStats` statuses `RETURNED`/`PARTIALLY_RETURNED`, `payments[]` of type `REFUND`, `items[].details[]` `RETURNED`; services sheets `storage_of_returns`, `order_processing_on_warehouse`;
  realization sheets `returned`, `unredeemed`; netting «Возврат»; orders report `REFUND_*`.

### C2. Notifications about returns (register item 41)

The notifications are **not in the description files** (T and N: no `ORDER_RETURN` string); they are only on the page `push-notifications/reference/sendNotification.md` (D `push-notifications_reference_sendNotification.md`, kinds list `:117-119`).

- **`ORDER_RETURN_CREATED`** — «Уведомление о создании нового невыкупа или возврата» (`OrderReturnCreatedNotificationDTO`, D `:285-318`, `:1785`). Body (all required): `notificationType` = `ORDER_RETURN_CREATED`; `campaignId`
  (integer ≥ 1); `orderId` (integer); `returnId` (integer); `returnType` (`UNREDEEMED` / `RETURN`); `items[]` of `{ "offerId" (string, the seller's SKU), "count" (integer) }` («Информация о товаре в невыкупе или возврате»);
  `createdAt` (date-time, ISO 8601, e.g. `2017-11-21T00:00:00.213Z`). Example in D: `{"notificationType":"PING","orderId":0,"returnId":0,"returnType":"UNREDEEMED","campaignId":1,"items":[{"offerId":"example","count":0}],"createdAt":"2025-01-01T00:00:00Z"}`
  (the example prints `PING` in `notificationType` by a documentation slip; the text says `ORDER_RETURN_CREATED`).
- **`ORDER_RETURN_STATUS_UPDATED`** — «Уведомление о смене статуса невыкупа или возврата» (`OrderReturnStatusUpdatedNotificationDTO`, D `:319-345`, `:2157`). Body (all required): `notificationType`; `campaignId`; `orderId`;
  `returnId`; `statuses` (`NotificationUpdatedReturnStatusesDTO`: «Возвращается только тот статус, который был изменен. Для невыкупов приходит только `shipmentStatus`. Параметр `shipmentStatus` не приходит для возвратов с
  опцией «Быстрый возврат денег за дешевый брак»» — fields `refundStatus` (`RefundStatusType`) and `shipmentStatus` (`ReturnShipmentStatusType`), both optional); `updatedAt` (date-time «изменения статуса»).
- **Both say:** «Чтобы получить подробную информацию о невыкупе или возврате — используйте метод GET v2/campaigns/{campaignId}/orders/{orderId}/returns/{returnId}» (`getReturn`). They carry **no money amounts**.
- Answer rules and the type list: R1 §8 and §15 (`200` with `{version,name,time}`, `400` with `{error:{type,message}}`, «Маркет может отправлять несколько уведомлений по одному и тому же событию»).

---

## D. Fee rates (tariffs)

### D1. `getGoodsStats` — `POST /v2/campaigns/{campaignId}/stats/skus` (name «Отчет по товарам»)

- **Access levels:** `offers-and-cards-management`, `offers-and-cards-management:read-only` («Просмотр товаров и карточек») and the two `all-methods` (`T paths/v2_campaigns_campaignId_stats_skus.yaml:11-18`; D `reference_goods-stats_getGoodsStats.md:35-38`) —
  **the products level wyo already asks for.** **Limit** «2 000 товаров в минуту» without subscription, 5 000 with «Медиум» (counted by `resp.result.shopSkus`, `:19-31`; D `:46`). Body `shopSkus[]` (1 to 500). Models `fby, fbs, express, dbs`.
- **Per SKU** (`GoodsStatsGoodsDTO.yaml`): `shopSku`, `marketSku`, `name`, `price` («Цена товара в валюте, которая установлена в кабинете продавца»), `categoryId`, `categoryName`, `weightDimensions`, `warehouses[]`, **`tariffs[]`**
  («Информация о тарифах, по которым нужно заплатить за услуги Маркета. По некоторым услугам могут возвращаться несколько разных стоимостей»; `TariffDTO`: `type`, `amount`, `currency`, `parameters[]`; the old `percent` is «устарел и
  будет отключен 12.10.2026»). `type` (`TariffType.yaml`): `AGENCY_COMMISSION`, `PAYMENT_TRANSFER`, `STORAGE`, `SURPLUS`, `WITHDRAW`, `FEE`, `DELIVERY_TO_CUSTOMER`, `CROSSREGIONAL_DELIVERY`, `CROSSREGIONAL_DELIVERY_RETURN`, `DISPOSAL`,
  `SORTING_CENTER_STORAGE`, `EXPRESS_DELIVERY`, `FF_XDOC_SUPPLY_BOX`, `FF_XDOC_SUPPLY_PALLET`, `SORTING`, `MIDDLE_MILE`, `RETURN_PROCESSING`, `EXPRESS_CANCELLED_BY_PARTNER`, `CROSSBORDER_DELIVERY`, `INTAKE_SORTING_BULKY_CARGO`,
  `INTAKE_SORTING_SMALL_GOODS`. `parameters[]` are `{name,value}` with names `value`, `billingUnit`, `valueType` (`absolute` money / `relative` percent), `priceDependence`, `priceFrom`, `priceTo`, `minValue`, `maxValue`, `dayFrom`, `dayTo`,
  `xdocFrom`, `xdocTo`, `frequency`, `paymentDelayWeeks`, `transitWarehouseType`, `orderCargoType`, `turnoverFrom`, `turnoverTo`, `ratingLowerBound`, `ratingUpperBound`, `fromOrders`, `toOrders`, `shippingPrice`, `totalSurchargeForWeight`
  («Не все параметры возвращаются для каждого тарифа», `TariffParameterDTO.yaml:7-112`).

### D2. `calculateTariffs` — `POST /v2/tariffs/calculate` (name «Калькулятор стоимости услуг»)

- **Access levels:** `finance-and-accounting`, `pricing`, `pricing:read-only` (`T paths/v2_tariffs_calculate.yaml:11-19`; D `reference_tariffs_calculateTariffs.md:36-37`) — **not** the orders or products level. **Limit** 100 requests a minute (`:20-32`; D `:54`).
  Models `fbs, fby, dbs, express`.
- **Needs** (`CalculateTariffsRequest.yaml`, `CalculateTariffsParametersDTO.yaml`, `CalculateTariffsOfferDTO.yaml`): `parameters` with **either** `campaignId` **or** `sellingProgram` («Совместное использование … приведет к ошибке»), `frequency`
  (`DAILY`, `WEEKLY`, `BIWEEKLY`, `MONTHLY`), `paymentDelayWeeks` (0, 1, 2, 4; non-zero only with `WEEKLY`), `currency` (default `RUR`); `offers[]` (1 to 200) each with **`categoryId`** (the leaf category), `price` (rubles), `length`, `width`,
  `height` (cm), `weight` (kg), `quantity` (default 1) — all required except `quantity`.
- **Answer:** per offer `tariffs[]` of `{ type, amount (rubles), currency, parameters[] }`, `type` ∈ `AGENCY_COMMISSION`, `PAYMENT_TRANSFER`, `FEE`, `DELIVERY_TO_CUSTOMER`, `CROSSREGIONAL_DELIVERY`, `EXPRESS_DELIVERY`, `SORTING`, `MIDDLE_MILE`, `ITEM_BOOKING`
  (`CalculatedTariffType.yaml`). «Обратите внимание: калькулятор осуществляет примерные расчеты. Финальная стоимость для каждого заказа зависит от предоставленных услуг. Если у вас оформлена подписка, сниженный тариф применится в расчетах»
  (`T paths/v2_tariffs_calculate.yaml:36-48`).
- **Use — Inference:** only for an estimate shown before an order exists; actual fees come from A2/B1/B6.

---

## E. Advertising spend

Яндекс Маркет's help names the kinds: «буст продаж» (bids, paid at delivery), «буст показов» (paid per thousand shows, CPM), «полки», «баннеры», «пуши», «поп-ап» (H `support_transactions.txt`).

### E1. Boost of sales — `generateBoostConsolidatedReport` — `POST /v2/reports/boost-consolidated/generate` («Отчет по бусту продаж»)

- **Access levels:** `promotion`, `promotion:read-only`, `finance-and-accounting` (`T paths/v2_reports_boost-consolidated_generate.yaml:11-16`; D `…BoostConsolidatedReport.md:43-47`). **Limit** 1 in 2 minutes / 1 a minute (`:17-26`; D `:110`).
  Models `fby, fbs, dbs, express`; «Пока недоступен для продавцов Market Yandex Go» (D `:39`). Query `format`, `sourceType`.
- **Body** (`GenerateBoostConsolidatedRequest.yaml:5-14`): `businessId`, `dateFrom`, `dateTo` (all required; no maximum written). Window: 90 days / 400 days with «Медиум» (D `:92-102`). «Отчет содержит информацию по всем кампаниям, созданным и через API, и в кабинете» (D `:54`).
- **Sheet `business_boost_consolidated`, one row per product over the whole requested period:** `SHOP_SKU`, `OFFER_NAME`, `SHOWS_WITH_FEE`, `SHOWS`, `CLICKS_VENDOR_WITH_FEE`, `CLICKS_VENDOR`, `CLICKS_CPA_WITH_FEE`, `CLICKS_CPA`, `ORDER_ITEMS_WITH_FEE`, `ORDER_ITEMS`,
  `ORDER_ITEMS_DELIVERED_WITH_FEE`, `ORDER_ITEMS_DELIVERED`, `DEDUCTED_BONUSES` («Списано бонусов»), `COST_REVENUE_RATIO`, `REVENUE_SHARE`, `SALES_CAMPAIGN_IDS`, `SALES_CAMPAIGN_NAMES`, **`BILLED_AMOUNT` («Расходы на буст,.*»)**, `AVERAGE_BOOST_COST`,
  `ORDERS_GVM_DELIVERED_WITH_FEE` («Выручка с бустом»), `ORDERS_GVM_DELIVERED`. **No date column** — per day only by requesting one-day periods (**Inference**; 1 request per 2 minutes makes 90 days = 3 hours).
  The «,.*» in a title stands for the currency suffix the XLSX adds.

### E2. Boost of sales, paid per order — in other methods

`getOrdersStats.commissions[type=AUCTION_PROMOTION]` («буст продаж с оплатой за продажи», A2); services-report sheet `boost` («Буст продаж, оплата за продажи»): `ORDER_ID`, `SHOP_SKU`, `OFFER_NAME`, `CATEGORY`, `PRICE`, `COUNT`, `SERVICE_NAME`,
`BET` («Сработавшая ставка, % от цены продажи»), `PREPAID`, `POSTPAID`, `BONUS_PAID`, `NETTING`, `SERVICE_DATE`, `ACT_DATE`, `SERVICE_PRICE`; orders-report column `BOOST`. **This is the per-product, per-order, dated source of boost spend.** Date of the
charge: «дата перехода заказа в статус Доставлен» (H `support_transactions.txt:171-175`).

### E3. Boost of shows — `generateShowsBoostReport` — `POST /v2/reports/shows-boost/generate` («Отчет по бусту показов»)

- **Access levels:** `promotion(:read-only)`, `finance-and-accounting` (`T paths/v2_reports_shows-boost_generate.yaml:11-16`). **Limit** 1 in 2 minutes / 1 a minute. Not for Market Yandex Go (D `…ShowsBoostReport.md:39`). Window 90/400 days.
- **Body** (`GenerateShowsBoostRequest.yaml:5-18`): `businessId`, `dateFrom`, `dateTo`, **`attributionType`** (`CLICKS` по кликам / `SHOWS` по показам; required).
- **Sheets:** `business_shows_boost_consolidated_campaigns` per day and campaign (`DATE`, `SALE_CAMPAIGN_ID`, `SALE_CAMPAIGN_NAME`, `SHOWS`, `CLICKS`, `ORDERED_COUNT`, `ORDERED_AMOUNT`, `COST` «Расчётные расходы, ₽», `CPM`, **`REAL_COST` «Фактические расходы, ₽»**,
  `DEDUCTED_BONUSES`); `business_shows_boost_consolidated_offers` per product over the period (`OFFER_ID` «Ваш SKU», `OFFER_NAME`, `SHOWS`, `CLICKS`, `CART_ADDITION`, `ORDERED_COUNT`, `CPM`, `COST` «Расчётные расходы на буст продаж с оплатой за показы, ₽»,
  `ORDERED_AMOUNT`, `SALES_CAMPAIGN_IDS`, `SALES_CAMPAIGN_NAMES`).

### E4. Shelves and banners — `generateShelfsStatisticsReport` (`POST /v2/reports/shelf-statistics/generate`), `generateBannersStatisticsReport` (`POST /v2/reports/banners-statistics/generate`)

- **Access levels:** `promotion(:read-only)`, `finance-and-accounting` (`T paths/v2_reports_shelf-statistics_generate.yaml:11-20`; `…banners-statistics_generate.yaml:11-16`). **Limit** 1 in 2 minutes / 1 a minute. Window 90/400 days. Banners: not for Market Yandex Go.
- **Body:** shelves `businessId`, `dateFrom`, `dateTo`, `attributionType` (`GenerateShelfsStatisticsRequest.yaml:5-22`); banners `businessId`, `dateFrom`, `dateTo` (`GenerateBannersStatisticsRequest.yaml`).
- **Shelves, sheet `shelfs_statistics_summary`** (per day and campaign): `DATE`, `INCUT_ID` («ID кампании»), `TITLE`, `IMPRESSIONS`, `COVERAGE`, `CLICKS`, `CTR`, `TO_CART`, `ORDERED`, `CONVERSION`, `DRR`, `DEDUCTED_BONUSES`, `ORDERED_AMOUNT`, `CPO`,
  `COST` («Расчётные расходы»), `CPM`, **`REAL_COST` («Фактические расходы (с НДС)»)**; second sheet `shelfs_statistics_by_category`. **Banners, 3 sheets** (`banners_statistics_report_consolidated`, `…_by_service_type`, `…_by_slices`; per day and
  campaign, `CAMPAIGN_TYPE`, `CAMPAIGN_ID`, `SHOWS`, `CLICKS`, `COST`, `REAL_COST`, video watch columns). **They are per campaign, not per product.**

### E5. Money on the marketing account — `generateMarketingDetalizationReport` — `POST /v1/businesses/{businessId}/reports/marketing-detalization/generate` («Отчет по счету маркетинга»)

- **Access levels:** `finance-and-accounting` only (`T paths/v1_businesses_businessId_reports_marketing-detalization_generate.yaml:12-15`). **Limit** 1 in 2 minutes / 1 a minute. `businessId` is in the **path**; **body** `monthOfYear{year,month}` (required;
  `GenerateMarketingDetalizationRequest.yaml:4-9`) — **one calendar month**. All models incl. LaaS.
- **29 sheets** (one per kind of advertising: shelves, boost per shows, product banners, boost per sales `advertiser_operations_cpa_auction_promotion`, banners (booking and auction), pushes, pop-ups, …), each row: `DATE`, `SUM` («Сумма (с НДС), ₽»), `DEDUCTED_BONUSES`,
  `CAMPAIGN_NAME`, `SURFACE`, `OPERATION_TYPE`, `CABINET_TYPE`, `CABINET_NAME`. **Per day and campaign, no product.**
- The help: «показывает фактические затраты на продвижение — начисления и списания»; «Он формируется за выбранный календарный месяц»; «формировать … через некоторое время после окончания месяца и после корректировки начислений — например, 2 числа следующего месяца»;
  «Первого числа каждого месяца Маркет проводит корректировку начислений»; «Плата за часть просмотров в последний день месяца (по московскому времени) может быть списана в начале следующего»; «Отчет формируется для тех, кто оплачивает продвижение со счета
  маркетинга, и доступен только пользователям с ролью **Управляющий Балансом**» (H `support_transactions.txt:301-319`). Whether the role rule applies to an Api-Key: NOT DOCUMENTED.

### E6. Bids (writes; only noted, never used by wyo)

`putBidsForBusiness` (`PUT /v2/businesses/{businessId}/bids`, «Включение буста продаж и установка ставок», scopes `all-methods`, `pricing`, `promotion`), `putBidsForCampaign` (`PUT /v2/campaigns/{campaignId}/bids`) — writes. `getBidsInfoForBusiness`
(`POST /v2/businesses/{businessId}/bids/info`, «Информация об установленных ставках») and `getBidsRecommendations` (`POST …/bids/recommendations`) read the **set bids and recommendations, not the spend** (`T paths/v2_businesses_businessId_bids*.yaml`).
The promotions methods `getPromos`, `getPromoOffers` (`POST /v2/businesses/{businessId}/promos`, `…/promos/offers`; `promotion:read-only` / `pricing:read-only`) are the seller's *price promotions*, not paid advertising.

### E7. What gives «per product, per day»

NOT DOCUMENTED as a single method. Per product: boost for sales per order (E2, dated by delivery) and per product and period (E1); boost for shows per product and period (E3). Shelves, banners, pushes, pop-ups, external advertising: per campaign and day only (E4, E5, services sheets).
A per-product share of campaign-level spend would be wyo's own allocation rule (the owner's decision), not a Яндекс Маркет fact.

---

## F. Other charges, and what is read twice

Kinds of charge that exist (from `OrdersStatsCommissionType`, the 41 sheets of the services report, the orders report's split and the closure-documents sheets): placement fee (`FEE`; sheets `placement`, `sale_commission`); delivery to the buyer
(`delivery`, `crossregional_delivery`, `express_delivery`, `delivery_from_abroad`, `agency_commission_3pl` «Перевозка и ТЭО»); payment acceptance and transfer — i.e. acquiring (`AGENCY`, `PAYMENT_TRANSFER`; sheets `payment_accepting`, `payment_transfer`,
`money_withdraw`, with the transfer tariff «до 28.02.26 — % от платежа покупателя, с 1.03.2026 — % от цены товара или услуги»); sorting and intake (`SORTING`, `INTAKE_SORTING`; `order_processing`, `intake_logistics`); returns logistics (`RETURNED_ORDERS_STORAGE`,
`RETURN_PROCESSING`; `storage_of_returns`, `order_processing_on_warehouse`); warehouse handling and acceptance for FBY (`warehouse_processing`, `goods_acceptance`, `delivery_via_transit_warehouse`, `reception_of_surplus`, `product_marking`, `export_from_warehouse`,
`utilization`); **paid storage** (FBY: `paid_storage_*`; **only in the services report** — not in `getOrdersStats`, where `FULFILLMENT` is «Не возвращается с 1 января 2024 года»); installment (`INSTALLMENT`, «Не возвращается с 24 февраля 2022 года»; `installment_plan`);
loyalty and reviews for points (`LOYALTY_PARTICIPATION_FEE`; `loyalty_and_reviews`); extended service access, subscriptions, personal manager, mailings (not tied to orders); item booking (Market Yandex Go only); reward for selling unclaimed goods
(`ILLIQUID_GOODS_SALE`; `expropriation`); **penalties:** the services report has no «penalty» sheet — the seller-fault surcharges (`LATE_ORDER_EXECUTION_FEE_TARIFF`, `CANCELLATION_ORDER_FEE_TARIFF`, `QUALITY_INDEX_*`) are modifiers inside the
`TOTAL_AMOUNT` of `placement`/`sale_commission` rows; withheld fines appear in `period_closure_income_fines` (B8) and probably as retentions with a claim number in the payments report (`CLAIM_NUMBER`; **Inference**).

**Read twice (double-counting) — Inference from the sheets; the documents do not state an equality, except where quoted:**

| Same money | Where it appears | Note |
| --- | --- | --- |
| each order's fees by kind | `getOrdersStats.commissions[]` = services report order sheets = orders report sheet `services_and_orders_margin` (`SUMMARY_COMMISSION` and the split) = `services_with_decoupling` | read **one** source per fee, never two; the report is dated by day of service and by act, `getOrdersStats` by order |
| boost for sales | `AUCTION_PROMOTION` in `getOrdersStats` = services sheet `boost` = orders-report `BOOST` = `BILLED_AMOUNT` of the boost report = marketing sheet `advertiser_operations_cpa_auction_promotion` = key-indicators `BOOST` | five views of one spend; the marketing report counts cash on the marketing account and bonuses (`DEDUCTED_BONUSES`) separately |
| shelves, banners, boost of shows | services sheets `shelf`, `cpm-boost`, `product-banners`, `banners` = the statistics reports' `REAL_COST` = marketing-account sheets | campaign level; pick one source |
| buyer's money | `getOrdersStats.payments[]` = orders-report buyer-payment groups = payments report «Платеж покупателя» = closure-documents `…_payments` | inflows; not additional to the order's price |
| withheld fees | payments report `netting_report_retentions` («Удержание») = the same fees as the services report, **at payment time, not at service time** (the help: «Маркет удерживает … стоимость оказанных услуг в прошлом периоде») | adding both counts the fee twice |
| returns | `getReturns.amount` = `getOrdersStats` `REFUND` payments = payments report «Возврат» = realization sheet `returned` | one refund seen four ways |
| storage of returns / return processing | services sheets `storage_of_returns`, `order_processing_on_warehouse`; the order's own `SORTING`/`DELIVERY_TO_CUSTOMER` cost already contains the return's cost: «В отчете стоимость этих услуг прибавляется к стоимости обработки и доставки заказа покупателю» (H `support_transactions.txt:182-184`) | sum of sheets can exceed the order's line |
| the subscription and the services not tied to orders | only services sheets (`business_subscription`, `extended_service_access`, `personal_manager`, `paid_storage_*`, advertising by campaign) | not in `getOrdersStats` at all |

**Reading plan implied — Inference:** orders and prices from A1; per-order fees from A2 (or B6 as a cross-check); the services report (B1) **only** for what A2 cannot give (storage, subscriptions, campaign-level advertising, the sheets not in `commissions[]`) and as the monthly control total;
the payments report (B2) only for cash/payout views. Whether the services report's order sheets equal `getOrdersStats.commissions[]` to the kopeck: NOT DOCUMENTED (a check on the first account).

---

## G. Access levels a key needs

Names are the cabinet's («Токены авторизации», R1 §2) and the `authScopes` enum of `getAuthTokenInfo` (`T components/schemas/ApiKeyScopeType.yaml:5-32`).

| Method | Levels that open it (besides the two `all-methods`) | Opened by the levels wyo asks for today (R1 §2; `internal/marketplace/yandex/yandex.go:49-52, 264-279`: «Просмотр информации о заказах» required, «Просмотр товаров и карточек» desired)? |
| --- | --- | --- |
| `getBusinessOrders` | `inventory-and-order-processing(:read-only)`, `finance-and-accounting` | **yes** (orders level) |
| `getOrdersStats` | `inventory-and-order-processing(:read-only)` | **yes** |
| `getReturns`, `getReturn` | `inventory-and-order-processing(:read-only)` | **yes** |
| `getGoodsStats` | `offers-and-cards-management(:read-only)` | **yes** (products level) |
| `getReportInfo` | 12 levels incl. orders, products, pricing, promotion, `finance-and-accounting` | **yes** |
| `generateUnitedOrdersReport` | `finance-and-accounting`, `promotion(:read-only)`, `inventory-and-order-processing(:read-only)` | **yes** (orders level) |
| `generateUnitedReturnsReport` | `finance-and-accounting`, `inventory-and-order-processing(:read-only)` | **yes** |
| `generateUnitedMarketplaceServicesReport` | `finance-and-accounting` | **no** |
| `generateUnitedNettingReport` | `finance-and-accounting` | **no** |
| `generateGoodsRealizationReport` | `finance-and-accounting` | **no** |
| `generateMarketingDetalizationReport` | `finance-and-accounting` | **no** |
| `generateClosureDocumentsDetalizationReport`, `generateShowsSalesReport` | `finance-and-accounting` | **no** |
| `generateKeyIndicatorsReport` | `finance-and-accounting`, `promotion(:read-only)` | **no** |
| `generateBoostConsolidatedReport`, `generateShowsBoostReport`, `generateShelfsStatisticsReport`, `generateBannersStatisticsReport` | `promotion(:read-only)` («Просмотр информации о продвижении товаров»), `finance-and-accounting` | **no** |
| `calculateTariffs` | `finance-and-accounting`, `pricing(:read-only)` | **no** |

- `finance-and-accounting` («Просмотр финансовой информации и отчётности», D `_auto_scopes_summary_pages_finance-and-accounting.md`) has **no `:read-only` twin** (it is itself view-only) and opens, on that page, `calculateTariffs`, `getBusinessOrders`, 18 report generators
  and the reference reads. The one level that opens everything in this document: `all-methods:read-only` («Просмотр всех данных»). **Minimum for the whole of Stage 3, Inference:** the two levels already asked for **plus `finance-and-accounting`** (and `promotion:read-only` only
  if the advertising reports are read without the financial level).
- A key without the level answers `403` «Token does not have any of the scopes to access the API method» (R1 §4). `getAuthTokenInfo` returns `authScopes` in advance. In the code `levels` does not yet know `FINANCE_AND_ACCOUNTING` or `PROMOTION*` (`internal/marketplace/yandex/yandex.go:264-271`).

---

## H. Business versus shop (campaign)

- **Cabinet = business (`businessId`), shop = campaign (`campaignId`)** (R1 §6); an Api-Key sees «Все магазины в кабинете» (R1 §2). Limits count: «для запросов вида `/campaigns/{campaignId}/...` — к магазину (campaignId); для запросов вида `/businesses/{businessId}/...` — к кабинету»
  (parallel requests, D `concepts_limits.md:36-37`).
- **Per business:** `getBusinessOrders` (filter `campaignIds` ≤ 50), `generateUnitedMarketplaceServicesReport`, `generateUnitedNettingReport`, `generateUnitedOrdersReport`, `generateUnitedReturnsReport`, `generateBoostConsolidatedReport`, `generateShowsBoostReport`,
  `generateShelfsStatisticsReport`, `generateBannersStatisticsReport`, `generateMarketingDetalizationReport` (businessId in the path), `generateKeyIndicatorsReport` (`businessId` **or** `campaignId`), `getBidsInfoForBusiness`. The reports take optional `campaignIds`/`inns`/`placementPrograms`
  filters; every row carries `PARTNER_ID` (the shop) — **Inference:** one request covers all shops of the business. The marketing and boost/shelf/banner reports are **not split by shop** (`CABINET_NAME`, campaign names of advertising).
- **Per shop:** `getOrdersStats`, `getReturns`, `getReturn`, `getGoodsStats` (`campaignId` in the path), `generateGoodsRealizationReport` (`campaignId` in the body, one shop, one month), `generateClosureDocumentsDetalizationReport` (`campaignId`).
  `calculateTariffs`: `campaignId` or `sellingProgram`.
- **The header `X-Business-Id`** appears only in the error table («Incorrect X-Business-Id header value», «URL businessId … does not match businessId in X-Business-Id header», D `concepts_error-codes.md:104-106, 349, 504-510`); whether it must or may be sent: NOT DOCUMENTED.
  In N the report request schemas now point their `businessId`/`campaignId` to new components `AuthorizationBusinessId.yaml` / `AuthorizationCampaignId.yaml` marked `x-business-id: true` / `x-campaign-id: true` (same type), see below.

---

## Not documented (each becomes a check on the first real account)

1. **The host that serves the report file** (`getReportInfo.result.file`) and whether the request for the file wants the `Api-Key` header or the signed link is enough. Rule R4: do not send the key to a host that is not `api.partner.market.yandex.ru` until it is known.
2. How long a generated report stays available on Яндекс Маркет's side (the link lives 60 minutes; the document says nothing of the file).
3. How far back orders (`getBusinessOrders`, `getOrdersStats`) and returns (`getReturns`) can be read; the maximum span of `getOrdersStats` `dateFrom…dateTo`/`updateFrom…updateTo` and of `getReturns` `fromDate…toDate`; whether the 30-day cap of `getBusinessOrders` applies to `updateDateFrom/To`.
4. Whether `getOrdersStats` returns test orders (`fake`), and whether the reports do.
5. How often the data of each report and of `commissions[]` becomes final (only: `getOrdersStats` «до 40 минут» for new or changed orders; marketing account adjusted on the 1st of the month; an unsold-goods report appears «в первых числах следующего» month; the services and payments reports: nothing).
6. Whether the services report's order sheets equal `getOrdersStats.commissions[]` and the orders report's `services_and_orders_margin` exactly; whether `subsidies[]` points are already inside `commissions[].actual`; how `placement` differs from `sale_commission`.
7. The strings that arrive in `SERVICE_NAME`, `RECORD_TYPE`, `PAYMENT_TYPE`, `TRANSACTION_TYPE`, `TRANSACTION_SOURCE`, `PAYMENT_STATUS`, `UNIT`; the format of dates, times and decimal numbers inside CSV and JSON cells; the time zone of the date columns.
8. Whether the 90-day (no subscription) and 400-day (Медиум) windows hold for the services, payments, realization and marketing reports (only the error table says «в методах генерации отчетов»; those pages have no note); the per-request period maximum of the boost, shows-boost, shelf, banner, returns reports; a way to read the seller's subscription tier through the API.
9. The services report's act-period fields: the page writes `year`/`month`, the schema `yearFrom/monthFrom/yearTo/monthTo`.
10. `NODATA` (page) against `subStatus = NO_DATA` (schema) in `getReportInfo`.
11. Whether `ReturnDTO.amount` includes delivery; how a return's amount relates to the order's fees refunded.
12. Whether the marketing-account report (role «Управляющий Балансом», paying «со счета маркетинга») is available to an Api-Key, and what it answers for a seller who pays advertising another way.
13. Per product and day advertising spend for shelves, banners, pushes, pop-ups: no method (E7).
14. Where a fine appears besides `period_closure_income_fines`; whether the payments report carries fines (columns `CLAIM_NUMBER`, `TRANSACTION_SOURCE`).
15. Whether `X-Business-Id` is required.
16. Whether the reports include test orders and how they are marked.
17. The exact meaning of `prices.subsidy` against the price the buyer saw, and the VAT treatment of `commissions[].actual` (reports state «Сумма (с НДС)» on the marketing account; `costPerItem` of orders «Включает НДС»; fees: not stated).
18. The sheets/column names may change without notice (D `concepts_best-practices.md:136`) — a parser must read headers by name and tolerate new columns.

## Differences in the newest commit (N `dc4cadb8…` of 2026-12-02 against T `9be9f98e…` of 2026-11-10)

Whole tree: 225 files changed (188 modified, 37 added; `git diff --stat`); `openapi.yaml` adds only the five `/v2/businesses/{businessId}/size-tables…` paths (the size tables the README of `api/yandex` already noted); SHA-256 of N's `openapi.yaml` is
`0348cf057155c865f59df0b80952bb78a7deff32680bb7d639d346c63d9c13e5`. For the **selected methods and every schema they reference** (170 files compared semantically, ignoring the removed internal `x-` fields), **no method became deprecated, no scope, limit, field name or type changed**. What changed:

1. Every path loses the internal keys `x-resource-id`, `x-personal-cleanup-enabled`, `x-analytical-group`, `x-apphost` (not used by wyo).
2. **Every report generate method gains `x-resource-limit-config.subject: business`** (the limit is counted per business): services, payments, realization, boost, shelves, banners, shows-boost, marketing-detalization, orders, returns, key-indicators, closure detalization, shows-sales.
3. The `businessId` / `campaignId` of the report request bodies now reference new component files `AuthorizationBusinessId.yaml` and `AuthorizationCampaignId.yaml` (same `int64`, minimum 1, marked `x-business-id: true` / `x-campaign-id: true`) instead of `BusinessId.yaml` / `CampaignId.yaml`. The `pnpm generate` join step handles file references by name; the new files are components of the same kind.
4. Descriptions of `getBusinessOrders`, `getReturns`, `getReturn`, `getReportInfo` and the generate methods gain «Пошаговые инструкции» links (text only).
5. `OrderSubstatusType`: the value `COURIER_DELIVERY_POSTPAID_FAILED` is removed (already noted by the README of `api/yandex` for 2026-11-20); `OrderPaymentMethodType` (inside `getBusinessOrders`' answer): **new value `CERTIFICATE`** («Оплата сертификатом»). A generated client must accept an unknown enum value.
6. Not changed: `getOrdersStats`, `getGoodsStats`, `calculateTariffs` and all their schemas; `getOrders`/`getOrder` stay deprecated with the same dates.

## Hosts the program would have to call

- **`api.partner.market.yandex.ru`** (`T openapi.yaml:26-27`; `internal/marketplace/yandex/yandex.go:33`) — every method above, including `generate…` and `getReportInfo`. Already on the outbound gate for the Яндекс Маркет adapter.
- **The report file host: NOT DOCUMENTED** (Not documented item 1). Until it is known the gate cannot list it; the check on the first real account is: ask `getReportInfo` for a finished report, read the host of `result.file` once, and add exactly that host (the signed link lives 60 minutes). Nothing in D, N or T names it.
- Notifications are incoming only (R1 §8: the networks `5.45.207.0/25`, `141.8.142.0/25`, `5.255.253.0/25`).
