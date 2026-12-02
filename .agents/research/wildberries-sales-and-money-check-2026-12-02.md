# Wildberries for Stage 3 "sales and money": which official method gives what (read 2026-12-02)

**Scope.** Stage 3 of wyo reads from Wildberries the seller's sales and returns, Wildberries' commission, logistics and every other
charge deducted from the seller (storage, acceptance, penalties, deductions), and advertising spend; the owner types a cost price per
product and wyo shows profit per product and per marketplace. wyo never writes to Wildberries. This file lists, for each need A-H,
the official method, its host, token category and token types, limits, pagination, period, freshness, sync/async behaviour,
sandbox availability, and the exact field names, each with a citation. Nothing was sent to any Wildberries API: only description
files (OpenAPI yaml) were downloaded and read. A fact that the files do not state is marked **Not documented** and is repeated in the
list "Not documented" at the end. Release notes and knowledge-base pages of `dev.wildberries.ru` answer HTTP 498 (anti-bot) to
scripts, so they were not read; links to them inside the yaml files are quoted as links only.

Conventions. "Limit" is written as Wildberries writes it: period | requests | interval | burst. Types: Персональный (Personal),
Сервисный (Service), Базовый с секретом (Basic with secret), Базовый (Basic). wyo accepts only Personal and Test tokens; the Test token is
absent from every limit table of the methods below (they have no sandbox). Citations: `REP` = `12-reports.yaml`, `AN` = `11-analytics.yaml`,
`GEN` = `01-general.yaml`, `FBS` = `03-orders-fbs.yaml` (all committed copies of 2026-11-17 in `/home/igor/projects/wyo/api/wildberries/`,
line numbers are of those copies), `FIN` = `13-finances.yaml`, `ADV` = `08-promotion.yaml`, `RAT` = `10-rates.yaml` (downloaded 2026-12-02 with the sha256 of section 0; Plan 11
commits `13-finances.yaml` and Plan 12 commits `08-promotion.yaml` into `api/wildberries/` with these sha256, so the line numbers
hold for the committed copies; `10-rates.yaml` is committed by no plan, because no plan reads it).

## 0. Sources

| Cited as | File | Address | Read | sha256 / size / lines |
| --- | --- | --- | --- | --- |
| GEN, REP, AN, FBS (committed) | `api/wildberries/01-general.yaml`, `12-reports.yaml`, `11-analytics.yaml`, `03-orders-fbs.yaml`, `02-items.yaml`, `07-orders-fbw.yaml` | `https://dev.wildberries.ru/api/swagger/yaml/ru/<name>` | copies of 2026-11-17, read 2026-12-02 | already in the repository |
| **FIN** (new) | `13-finances.yaml` | `https://dev.wildberries.ru/api/swagger/yaml/ru/13-finances.yaml` | 2026-12-02 | `2dee339186135e6fb7bbfb64098eff47af86b7d8b8cb5cd53e42ea24cb5bd5f9`, 95 797 bytes, 2 374 lines |
| **ADV** (new) | `08-promotion.yaml` | `https://dev.wildberries.ru/api/swagger/yaml/ru/08-promotion.yaml` | 2026-12-02 | `ab01d94157549f458dc7e62bb7bb76cf001386f0945aa9eaf1fb37119d251367`, 333 237 bytes, 8 351 lines |
| **RAT** (new; the commission and tariff file) | `10-rates.yaml` | `https://dev.wildberries.ru/api/swagger/yaml/ru/10-rates.yaml` | 2026-12-02 | `be39549bb690c3bc216a3dd5fde78f0387bcecd09d9ba12b1f5efd8630535ea8`, 46 478 bytes, 1 014 lines |
| DBS (new, checked only for price fields) | `05-dbs.yaml` | `https://dev.wildberries.ru/api/swagger/yaml/ru/05-dbs.yaml` | 2026-12-02 | `155a79c3408faed328800c0332accee2b7a972ea0abb831d27e063697dbed7b8`, 158 508 bytes, 3 613 lines |
| DBW (new, checked only for price fields) | `04-orders-dbw.yaml` | `.../04-orders-dbw.yaml` | 2026-12-02 | `0eb8e0de2654140ad21dc72bf1a49237245eeffd23c79002c2e130627f06f2ec`, 121 398 bytes, 2 734 lines |
| C&C (new, price fields only) | `06-in-store-pickup.yaml` | `.../06-in-store-pickup.yaml` | 2026-12-02 | `2ae3f2b8474675a77a22e1aa629e9024ccd9b7a71300fff7b39dd57274c9ebd9`, 134 907 bytes, 2 899 lines |
| (new, unused) | `09-communications.yaml` | `.../09-communications.yaml` | 2026-12-02 | `b4cf1b68004cb41f39cd526febc1465fe36c90769dddb7fcf5538ada4329b74f`, 211 045 bytes, 4 699 lines |
| live copies for the comparison, kept for the day only | `{01-general,02-items,03-orders-fbs,07-orders-fbw,11-analytics,12-reports}.yaml` | same address | 2026-12-02 | 12-reports `8af947e163cedb27eacc081d3c4a7186eb22f8415cf7cb8ce8d0e12c611be004` (168 437 bytes, 3 924 lines); 11-analytics `5a99384569dd76d630da3cbf70ea2302d133e252f26ead08d758827f0e3dc139` (301 200 bytes, 7 069 lines); 01-general `b8e3617c129ada202cfacc84945818da09b463778e18337ccd3cddc9826d0517`; 03-orders-fbs `043ae54c0734f116a5764aaaa74f881620fde9308780577660d4b6c9a568ef94`; 02-items `de1bd2b77ecbd1024aa75dea207e35826011c91e12da39b10decc2226c65e405`; 07-orders-fbw `b6f09707095f27b4218dfaf2db9ff61132a4d9ce5d2c371e2511b6305d1c7c7e` |
| secondary, NOT official | buh.ru news page | `https://buh.ru/news/samoe-novoe-v-1s-bukhgalterii-8-izmeneniya-v-api-wildberries.html` | 2026-12-02 | used only for the old-report switch-off pointer (section C.5); unverified |

File names that do **not** exist at `.../yaml/ru/` (HTTP 404, tried 2026-12-02): `10-tariffs`, `10-wb-tariffs`, `10-tarifs`, `10-commissions`,
`14-finances`, `14-documents`, `13-documents`, `14-wbd`, `15-wbd`, `04-orders-dbs`, `05-orders-dbs`, `05-in-store-pickup`, `06-orders-dbw`.
`13-finances` (title «Документы и бухгалтерия») holds finance; **`10-rates`** (title «Тарифы») holds commissions and tariffs; DBS is `05-dbs`.

### 0.1 Changes since the committed copies (2026-11-17), method by method

- `12-reports.yaml` live vs committed: 394 diff lines, all outside the money methods' behaviour. Methods `getV1SupplierOrders` and
  `getV1SupplierSales` (REP 170-404): descriptions, limits, examples **unchanged**; the live file only adds `required:` lists naming all
  fields of `OrdersItem`/`SalesItem` (so every field listed in A is documented as always present). Other diffs: wording of tag
  descriptions, `required` lists elsewhere, example values (item-returns example data), `{{ .baseDomain }}` -> `wb.ru` in example
  urls, field order in the excise report. No limit, path, period or category of paid_storage / acceptance / deductions / measurement /
  item-returns changed (checked by reading the diff).
- `11-analytics.yaml` live vs committed: 280 diff lines; wording, `required` lists, schema renames `TableShippingOffice*` -> `TableDispatchOffice*`,
  warehouse names in the order-feed example (`Склад WB РФ`). No change in order-feed or sales-funnel limits/periods. A stock-history
  sentence is rewritten (the "pastPeriod" paragraph is removed from the sales-funnel description).
- `01-general.yaml` live: 26 diff lines, wording and three `deprecated` user-name fields of the user-management method (field switch-off
  «21 декабря», `release-notes?id=619`); the token categories, bit table and limits text are unchanged.
- `03-orders-fbs.yaml` live: 1 005 diff lines; for prices only `required:` lists are added to the price fields. The method
  `GET /api/marketplace/v3/fbs/orders/archive` still exists at live line 1734.

---

## A. Sales and returns per unit - `GET https://statistics-api.wildberries.ru/api/v1/supplier/sales`

| Item | Value (citation) |
| --- | --- |
| Host, method, operationId | `https://statistics-api.wildberries.ru`, `GET /api/v1/supplier/sales`, `getV1SupplierSales` (REP 285-292) |
| Category, token types | `x-category: statistics` (REP 291) = token category «Статистика» (GEN token table: «Статистика \| Основные отчёты»). No `x-token-types`, so every type; the limit table lists Персональный, Сервисный, Базовый с секретом, Базовый (REP 319-324). `x-readonly-method: true` (REP 290) |
| Limit | Персональный / Сервисный / Базовый с секретом: «1 мин \| 1 запрос \| 1 мин \| 1 запрос»; Базовый: «2 ч \| 1 запрос \| 2 ч \| 1 запрос» (REP 321-324). The «4XX counts as 10» sentence is written only for the category «Маркетплейс» (GEN lines ~139-155), not for this method: **Not documented** for «Статистика» |
| Deprecated? | No `deprecated` key and no switch-off sentence in the method (REP 285-404; also none in the live copy) |
| Freshness | «Данные обновляются раз в 30 минут.» (REP 296). «Данные этого отчёта являются предварительными и служат для оперативного мониторинга» (REP 303). «Поля `finishedPrice`, `priceWithDisc`, `forPay` могут временно иметь значение `0`: данные заполняются асинхронно, актуализируются в течение 24 часов» (REP 308) |
| Sync/async | Synchronous JSON array; no task, no download host |
| Sandbox | None (servers: only `statistics-api.wildberries.ru`; GEN `/ping` lists no statistics sandbox; the sandbox hosts are content, discounts-prices, marketplace, feedbacks only, GEN 233-262). A Test token cannot read it |
| Parameters | `dateFrom` (required, RFC3339, date or date-time, Moscow time UTC+3; «Дата и время последнего изменения по продаже/возврату», REP 328-340); `flag` (REP 3053-3060) |
| Pagination / limit of rows | By `lastChangeDate`: «Для одного ответа на запрос с `flag=0` или без `flag` в системе установлено условное ограничение 80000 строк … Во втором и далее запросе в параметре `dateFrom` используйте полное значение поля `lastChangeDate` из последней строки ответа на предыдущий запрос. Если в ответе отдаётся пустой массив `[]`, все продажи и возвраты уже выгружены.» (REP 313). **The file says 80 000 rows, not 100 000.** |
| `flag` | `flag=0` or absent: rows whose `lastChangeDate` is later than `dateFrom`, at most about 80 000. `flag=1`: rows whose order `date` is the date in `dateFrom` («время в `dateFrom` значения не имеет»), the answer holds all sales of that one date (REP 3053-3060) |
| How far back | «Информация о заказе хранится 90 дней с момента оформления.» (REP 300). Longest period per request: not stated as a period; it is a "changed since" cursor, bounded by the 90-day retention |
| Not complete | «В ответах могут отсутствовать заказы, по которым не подтверждена оплата, даже если эти заказы есть в детализациях к отчётам реализации. Например, заказы с отложенными платежами или оплатой в рассрочку» (REP 305-306). «Значения полей `priceWithDisc` и `forPay` рассчитываются по упрощённой логике и могут отличаться от `retail_price_withdisc_rub` и `ppvz_for_pay` соответственно в детализациях к отчётам реализации» (REP 307). «Для точных финансовых расчётов, сверки и отчётности используйте детализации к отчётам реализации» (REP 311) - that is section C |
| Row meaning | «1 строка = 1 заказ = 1 сборочное задание = 1 единица товара. Для определения заказа рекомендуем использовать поле `srid`.» (REP 298) |

Fields of one row (`SalesItem`, REP 2419-2530; the live file marks all as required):

| Field | Type | Wildberries' words (REP line) | Meaning for wyo |
| --- | --- | --- | --- |
| `date` | string | «Дата и время продажи» (2422) | sale time (Moscow if no zone) |
| `lastChangeDate` | string | «Дата и время обновления информации в сервисе» (2425) | cursor for the next request |
| `warehouseName` | string(50) | «Склад отгрузки» (2428) | |
| `warehouseType` | enum | «Склад WB» / «Склад продавца» (2432) | FBO-like vs seller's warehouse |
| `countryName`, `oblastOkrugName`, `regionName` | string | country, district, region (2437-2449) | buyer's place, not needed |
| `supplierArticle` | string(75) | «Артикул продавца» (2451) | seller's article |
| `nmId` | integer | «Артикул WB» (2454) | product key |
| `barcode` | string(30) | «Баркод» (2457) | size key (**no `chrtId` in this row**) |
| `category`, `subject`, `brand`, `techSize` | string | (2460-2474) | |
| `incomeID` | integer | «Номер поставки» (2477) | |
| `isSupply`, `isRealization` | boolean | «Договор поставки» / «Договор реализации» (2480, 2483) | contract kind; what each value means for money: **Not documented** |
| `totalPrice` | number | «Цена без скидок» (2486) | price before any discount |
| `discountPercent` | integer | «Скидка продавца, %» (2489) | seller's discount |
| `spp` | number | «Скидка WB, %» (2492) | Wildberries' discount |
| `paymentSaleAmount` | integer | «Скидка за оплату WB Кошельком, ₽» (2495) | wallet discount |
| `forPay` | number | «К перечислению продавцу. Синхронизация данных занимает до 24 часов, в течение этого времени в поле может отображаться значение `0`» (2498) | payout per unit, simplified logic |
| `finishedPrice` | number | «Фактическая цена с учётом всех скидок (к взиманию с покупателя)» (2501) | price the buyer pays |
| `priceWithDisc` | number | «Цена со скидкой продавца, в том числе со скидкой WB Клуба, от которой рассчитывается сумма к перечислению продавцу `forPay`» (2504) | seller's price |
| `saleID` | string(15) | «`S**********` — продажа / `R**********` — возврат (на склад WB)» (2507-2513) | S = sale, R = return to a Wildberries warehouse |
| `sticker` | string | «ID стикера» (2515) | |
| `gNumber` | string(50) | «ID корзины покупателя» (2518) | buyer's basket |
| `srid` | string | «Уникальный ID заказа … `srid` равен `rid` в ответах методов сборочных заданий» (2521) | joins to FBS orders and to the finance rows |

What the row does **not** carry: the commission, the logistics cost, any charge. Not documented: whether `forPay` of an `R` row is
negative; whether a return row repeats the original `srid`; how a partial return is shown.

## B. Orders with prices

### B.1 Statistics orders - `GET https://statistics-api.wildberries.ru/api/v1/supplier/orders` (`getV1SupplierOrders`, REP 170-284)

- Same category «Статистика», same cursor (80 000 rows, `lastChangeDate`), same «хранится 90 дней» (REP 185), «Данные обновляются раз в 30 минут» (REP 181), «предварительными» (REP 191).
- Limit: Персональный / Сервисный / Базовый с секретом «1 мин \| 1 запрос \| 1 мин \| 10 запросов» (burst 10); Базовый «3 ч \| 1 запрос \| 3 ч \| 1 запрос» (REP 199-205).
- «В ответах могут отсутствовать заказы, по которым не подтверждена оплата … Чтобы получить все оформленные заказы, используйте Ленту заказов» (REP 187-188).
- Price fields of `OrdersItem` (REP 2317-2418): `totalPrice` «Цена без скидок», `discountPercent` «Скидка продавца, %», `spp` «Скидка WB, %», `finishedPrice` «Цена с учетом всех скидок, кроме суммы по WB Кошельку», `priceWithDisc` «Цена со скидкой продавца, в том числе со скидкой WB Клуба»; `isCancel` and `cancelDate` («Если заказ не был отменен, то "0001-01-01T00:00:00"»). No `forPay`, no `saleID`.

### B.2 Order feed - `POST https://seller-analytics-api.wildberries.ru/api/analytics/v1/order-feed` (`postV1OrderFeed`, AN 1975-)

- Category `contentanalytics` = «Аналитика». «Данные отчёта обновляются в режиме реального времени.» «Можно получить отчёт максимум за последние 31 день.» Paginated. Limit Персональный «1 мин \| 1 запрос \| 1 мин \| 1 запрос» (AN 2007).
- Row fields incl. `nmId`, `chrtId`, `srid`, `createdAt`, `updatedAt`, `status`, `cancelType`, `sellerPrice` («Цена продавца со скидкой продавца (без учёта скидки WB Клуба и оптовой скидки для B2B-продаж)», AN 6821), `isB2b`.

### B.3 FBS assembly orders (03-orders-fbs.yaml) - price fields

All on `https://marketplace-api.wildberries.ru` (sandbox `marketplace-api-sandbox.wildberries.ru` exists, FBS 573-580), category `marketplace` («Маркетплейс»), limit «1 мин \| 300 запросов \| 200 мс \| 20 запросов», «Один запрос с кодами ответов `4XX` учитывается как 10 запросов» (FBS 681-683).

| Method | Price fields (FBS line) |
| --- | --- |
| `GET /api/v3/orders/new` (`getV3OrdersNew`, 573) - schema `OrderNew` (6254-6494) | `salePrice` «Цена продавца в валюте продажи с учётом скидки продавца, без учёта скидки WB Клуба, умноженная на 100» (6292); `price` «Цена в валюте продажи с учётом всех скидок, кроме скидки по WB Кошельку, умноженная на 100» (6415); `finalPrice` «Сумма к оплате покупателем в валюте продажи с учетом всех скидок, умноженная на 100» (6421); `convertedPrice`, `convertedFinalPrice` (same in the seller's currency, 6425-6430); `scanPrice` «всегда будет возвращаться `null`» (6331); `currencyCode`. Each described «Предоставляется в информационных целях» |
| `GET /api/v3/orders` (`getV3Orders`, 651) - schema `Order` (5931-6125) | `price` (6051), `convertedPrice` (6057), `currencyCode`; `scanPrice` «Цена приёмки в копейках. Отображается после фактической приёмки заказа» (5955); **no** `salePrice`, **no** `finalPrice` |
| `GET /api/marketplace/v3/fbs/orders/archive` (`getV3FbsOrdersArchive`, 1686) - schema `v3.ArchiveOrder` (5552) | `priceInfo.price`, `priceInfo.convertedPrice` (5638-5662), `scanPrice` «Цена приёмки заказа в копейках» (5709) |

Money in FBS rows is an integer **multiplied by 100** (kopecks). Period of `GET /api/v3/orders`: «Метод возвращает информацию о сборочных заданиях, созданных не более 3 месяцев назад … Максимум 30 календарных дней одним запросом» (FBS 669-671; `dateFrom`/`dateTo` Unix timestamp UTC, default 30 days back, FBS 698-700).
**Orders older than 3 months** are read with the archive method: «Метод возвращает сборочные задания, созданные более 3 месяцев назад. Часть сборочных заданий попадает в архив позже» (FBS 1697-1699); parameters `year` and `month` of creation (required), `next` (start 0), `limit` (FBS 1712-1740). Archive depth: **Not documented**.

DBS (05-dbs.yaml), DBW (04-orders-dbw.yaml), C&C (06-in-store-pickup.yaml) carry the same kind of price fields (`salePrice`, `price`, `finalPrice`, `convertedPrice`, `convertedFinalPrice`, DBS line 2384-2760; DBW 2334-2605; C&C 1655-1884) and each has its own `.../orders/final-price` method for DBS and C&C. They are FBS-like seller-warehouse schemes; not needed if the finance report (section C) is the source of money.

### B.4 Sales funnel (for history beyond 90 days) - `POST https://seller-analytics-api.wildberries.ru/api/analytics/v3/sales-funnel/products/history` (`postV3SalesFunnelProductsHistory`, AN 262-341)

Category «Аналитика». «Можно получить данные максимум за последнюю неделю» (AN 274) for the history method; the products method «максимум за последние 365 дней» (AN 198). «Данные отчёта обновляются 1 раз в 2 часа.» Limit Персональный «1 мин \| 3 запроса \| 20 сек \| 3 запроса». Money fields in CSV description: `ordersSumRub`, `buyoutsSumRub`, `cancelSumRub` (AN 978). «Окончательные итоги продаж вы можете отслеживать с помощью детализаций к отчётам реализации» (AN 192). Amounts only (no commission, no per-unit price).

## C. The weekly financial (realization) report - `finance-api.wildberries.ru` (FIN)

Host `https://finance-api.wildberries.ru` for all three methods (FIN 130, 199, 280). Category `x-category: finance` = «Финансы» (GEN table: «Финансы \| Баланс, Финансовые отчёты»; bit 13 of the token mask, value 8192, token-check research). All `x-readonly-method: true`. No sandbox. Tag intro: «Для доступа к методам используйте токен для категории Финансы» (FIN 31-33).

| Method | operationId | Token types | Limit | FIN lines |
| --- | --- | --- | --- | --- |
| `POST /api/finance/v1/sales-reports/list` | `postV1SalesReportsList` | `x-token-types: personal, service` (Базовый **refused**: example 403 «base token is not allowed») | «1 мин \| 1 запрос \| 1 мин \| 1 запрос» (one row, no per-type table) | 128-196 |
| `POST /api/finance/v1/sales-reports/detailed/{reportId}` | `postV1SalesReportsDetailedReportId` | `personal, service` | «1 мин \| 1 запрос \| 1 мин \| 1 запрос» | 197-277 |
| `POST /api/finance/v1/sales-reports/detailed` (by period) | `postV1SalesReportsDetailed` | no `x-token-types`; table: Персональный, Сервисный, Базовый с секретом «1 мин \| 1 запрос \| 1 мин \| 1 запрос»; Базовый «24 ч \| 2 запроса \| 12 ч \| 1 запрос» | same | 278-339 |

Common facts:

- Data depth: «Данные доступны с 29 января 2024 года.» (FIN 153, 222, 293). Longest period per request: **Not documented** (no "максимум N дней" anywhere in the file).
- Sync, JSON; a big report is read in parts: «ID строки ответа. Необходим для получения отчёта частями. Начинайте загрузку отчёта с `"rrdid":0`. В последующих запросах передавайте значение `rrdId` из последней строки предыдущего ответа. Повторяйте запрос, пока не получите ответ `204`» (FIN 1138-1141, 1186-1189); `limit` max and default **100 000** rows (FIN 1133-1136, 1181-1184). `204` = «Нет данных».
- Dates: `dateFrom`, `dateTo` required, RFC3339, Moscow time (FIN 966-994, 1156-1180). `period`: `weekly` (default) or `daily`: «Периодичность отчётов: `weekly` — еженедельные, `daily` — ежедневные» (FIN 1004-1012, 1195-1203). Daily reports have very large ids: «Для ежедневных отчётов вместо стандартной десериализации рекомендуем использовать нестандартные библиотеки с поддержкой BigInt» (FIN 234-235): `reportId` must be read as int64.
- Money is returned as **strings** (`retailAmount: '367'`, `forPay: '376.99'`) in the detail rows; counts as integers; percents as numbers (FIN 1213-1706).
- Freshness / when a weekly report appears: **Not documented** (the list has `createDate` «Дата формирования отчёта», FIN 1058; example weekly period `2026-03-16` .. `2026-03-22`, `createDate 2026-03-23`, a Monday after the Sunday end).
- `reportType`: «Тип отчёта: `1` — основной, `2` — по выкупам» (FIN 1064-1070, 1334-1340). Meaning of «по выкупам» and whether both types must be summed: **Not documented**.

### C.1 The list of reports (`SalesReportListRes`, FIN 1010-1126): one row per report

`reportId` «ID отчёта»; `sellerFinanceName`; `dateFrom`, `dateTo` «Дата начала/конца отчётного периода»; `createDate`; `currency`; `reportType`; money totals as strings:
`retailAmountSum` «Продажа» (1071), `forPaySum` «К перечислению за товар» (1075), `avgSalePercent` «Согласованная скидка, %» (1079), `deliveryServiceSum` «Стоимость доставки» (1083), `paidStorageSum` «Стоимость хранения» (1087), `paidAcceptanceSum` «Стоимость операций при приёмке» (1091), `deductionSum` «Прочие удержания/выплаты» (1095), `penaltySum` «Общая сумма штрафов» (1099), `additionalPaymentSum` «Корректировка Вознаграждения Wildberries (ВВ)» (1103), `cashbackAmountSum` «Сумма баллов, удержанных по программе лояльности» (1107), `cashbackDiscountSum` «Компенсация скидки по программе лояльности» (1111), `cashbackCommissionChangeSum` «Стоимость участия в программе лояльности» (1115), `paymentSchedule` «Разовое изменение срока перечисления денежных средств» (1119), `bankPaymentSum` «Итого к оплате» (1123).
Request `limit` max 1000 (default 1000), `offset` (FIN 988-996). This list alone gives the per-report totals of every charge kind.

### C.2 Row fields (`SalesReportsDetailedRes`, FIN 1213-1706) that matter for money

| Meaning | Field (FIN line) and Wildberries' words |
| --- | --- |
| Key to the unit | `srid` «ID заказа» (1702), `orderId` «ID сборочного задания» (1588), `orderUid` «ID корзины заказа — транзакции» (1693), `nmId` (1367), `sku` «Баркод» (1387), `vendorCode` «Артикул продавца», `techSize`, `shkId` «Штрихкод» (1437), `rrdId` «ID строки» (1346), `reportId` |
| Operation type | `docTypeName` «Тип документа» (1391, example `Продажа`); `sellerOperName` «Обоснование для оплаты» (1419, example `Продажа`); `bonusTypeName` «Виды доставок, штрафов и корректировок ВВ» (1544, example «Штраф МП. Невыполненный заказ (отмена клиентом после недовоза)», not in the `required` list). **The list of values of these three fields is Not documented** |
| Dates | `orderDt` «Дата и время заказа» (1423), `saleDt` «Дата и время продажи» (1428), `rrDate` «Дата операции» (1433) |
| Quantity, prices | `quantity` «Количество» (1395), `retailPrice` «Цена розничная» (1399), `retailAmount` «Wildberries реализовал Товар (Пр)» (1403), `retailPriceWithDisc` «Цена розничная с учётом согласованной скидки» (1442), `salePercent` «Согласованный продуктовый дисконт, %» (1407), `productDiscountForReport` «Итоговая согласованная скидка, %» (~1459), `sellerPromo` «Промокод, %», `spp` «Платформенные скидки, %», `sellerPromoDiscount`, `loyaltyDiscount`, `salePricePromocodeDiscountPrc`, `installmentCofinancingAmount` «Скидка по программе софинансирования» |
| **Commission** | `commissionPercent` «Размер кВВ, %» (1411); `kvwBase` «Размер кВВ без НДС, % базовый» (1474); `kvw` «Итоговый кВВ без НДС, %» (1478); `supRatingUp` «Размер снижения кВВ из-за рейтинга, %» (1482); `isKgvpV2` «Размер снижения кВВ из-за акции, %» (1485); `ppvzSalesCommission` «Вознаграждение с продаж до вычета услуг поверенного, без НДС» (1488); `vw` «Вознаграждение Wildberries (ВВ), без НДС» (1516); `vwNds` «НДС с вознаграждения Wildberries» (1520); `additionalPayment` «Корректировка Вознаграждения Wildberries (ВВ)» (1564) |
| **Payout** | `forPay` «К перечислению продавцу за реализованный товар» (1492); `ppvzReward` «Возмещение за выдачу и возврат товаров на ПВЗ» (1496) |
| **Acquiring** | `acquiringFee` «Компенсация платёжных услуг/комиссия за интеграцию платёжных сервисов» (1500); `acquiringPercent` (1504); `paymentProcessing` (1508); `acquiringBank` (1512) |
| **Logistics** | `deliveryAmount` «Количество доставок» (1446); `returnAmount` «Количество возврата» (1450); `deliveryService` «Услуги по доставке товара покупателю» (1454); `rebillLogisticCost` «Возмещение издержек по перемещению и операционной обработке товара» (1568); `rebillLogisticOrg` «Организатор перевозки» (1572); `warehouseLogisticsCoeff` «Коэффициент доставки» (1680); `dlvPrc` «Фиксированный коэффициент склада по поставке»; `srvDbs` «Признак услуги платной доставки» (1550); `deliveryMethod` «Способ продажи и тип товара» (example `FBS, (МГТ)`) |
| **Storage / acceptance / penalties / deductions** | `paidStorage` «Хранение» (1576); `paidAcceptance` «Операции на приёмке» (1584); `penalty` «Общая сумма штрафов» (1560); `deduction` «Удержания» (1580) |
| Loyalty | `cashbackAmount`, `cashbackDiscount`, `cashbackCommissionChange`, `paymentSchedule` |
| Other | `officeName` «Склад» (1415), `ppvzOfficeName`/`ppvzOfficeId` delivery point, `country`, `isB2b`, `b2bCustomerTin`, `kiz` (marking code - contains a code, never to be stored), `trbxId`, `utdUcdNumber`, `utdUcdDate` |

How the cost of one unit is composed in the file's own words: **Not documented** (the file lists fields but gives no formula of the type
«forPay = retailAmount - vw - ...»). Whether a charge field is filled on the row of its own operation (a storage row, a penalty row) or spread over
sale rows: **Not documented**; the examples show `paidStorage: '12647.29'`, `deduction: '6354'` on a row, which suggests operation rows, but that is inference.
Whether `nmId`/`srid` are filled on storage, deduction and penalty rows (needed to charge them to a product): **Not documented**.

### C.3 Is the report weekly or daily?
The request chooses: `period` `weekly` (default) or `daily` (FIN 1004-1012). Retrieval of a weekly report by its id gives all rows of that report.

### C.4 The acquiring reports (`/api/finance/v1/acquiring/list`, `/detailed/{reportId}`, `/detailed`, FIN 340-554)
Same host/category; list and by-id are `personal, service` only; «Доступно только для продавцов из России» (FIN 49). Rows: `rrdId`, `reportId`, `acqDate`, `acquiringBank`, `saleDate`, `srid`, `documentType`, `nmId`, `retailAmount`, `acquiringFee` «Размер комиссии за эквайринг, в том числе НДС», `acquiringFeeVat`, `shkId`, `currency` (FIN 1840-1966). Whether it duplicates `acquiringFee` of the realization report: **Not documented**.

### C.5 Where did `/api/v5/supplier/reportDetailByPeriod` go?
- It is **not in any of the description files read** (`12-reports.yaml`, committed or live, `13-finances.yaml`, `10-rates.yaml`, `01-general.yaml`, `08-promotion.yaml`, `02`, `03`, `04`, `05`, `06`, `07`, `09`, `11`); a search of all of them for `reportDetailByPeriod` and `v5/supplier` finds only an internal error name in the new finance file: «GetReportDetailByPeriodNBAndNNB decode error» (FIN 2130, 2134), the handler behind `postV1SalesReportsDetailed`.
- The new methods say «Данные доступны с 29 января 2024 года». The orders/sales methods redirect to them: «вы можете получить их с помощью детализаций к отчётам реализации» (REP 187) and «Для точных финансовых расчётов … используйте детализации к отчётам реализации» (REP 311).
- A switch-off date of the old method is **not stated in the official files**. Unofficial pointer (not relied on): a 1C vendor page says «С 15.07.2026 метод «Отчет о продажах по реализации» прекращает использоваться» and that 1C moved to «Детализация к отчетам реализации за период» (`https://buh.ru/news/samoe-novoe-v-1s-bukhgalterii-8-izmeneniya-v-api-wildberries.html` page, read 2026-12-02; it also says «рекомендуется перейти на Персональный токен, если использовался Базовый»). Verify on the first real account that the old path answers an error.

### C.6 Choice for wyo
`POST /api/finance/v1/sales-reports/detailed` (by period, `period=weekly`) or `.../detailed/{reportId}` after `.../list`: the only methods whose rows carry commission, logistics, storage, acceptance, penalties, deductions, acquiring and payout **per unit (`srid`/`nmId`)**. They need token category «Финансы»; the Personal token accepts all three. The per-minute limit (1 request a minute) and the 100 000-row page make a first full load a loop of one request per minute.

## D. Commission rates and tariffs - `10-rates.yaml` (host `https://common-api.wildberries.ru`)

Category: `x-category: commonapi`; the tag text: «Комиссии можно получить с токеном любой категории» (RAT 29), the same for the other three tags. So **any** token category opens them (a Personal token with only «Статистика» or «Финансы» works); GEN lists `common-api.wildberries.ru` as «Тарифы, Новости, Информация о продавце» (GEN 226-228). Sandbox: none.

| Method | operationId | Limit (RAT) |
| --- | --- | --- |
| `GET /api/v1/tariffs/commission` (RAT 70-136) | `getV1TariffsCommission` | Персональный/Сервисный/Базовый с секретом «1 мин \| 1 запрос \| 1 мин \| 2 запроса»; Базовый «1 ч \| 5 запросов \| 12 мин \| 1 запрос» |
| `GET /api/v1/tariffs/box` (202-239) | `getV1TariffsBox` | «1 мин \| 60 запросов \| 1 сек \| 5 запросов»; Базовый «1 ч \| 1 запрос \| 1 ч \| 1 запрос» |
| `GET /api/v1/tariffs/pallet` (240-277) | `getV1TariffsPallet` | same as box |
| `GET /api/v1/tariffs/return` (278-316) | `getV1TariffsReturn` | same as box |
| `GET /api/tariffs/v1/acceptance/coefficients` (137-201) | `getV1AcceptanceCoefficients` | «Метод [временно отключён]» (RAT 150) - **do not use** |

- Commission: query `locale` (`ru`, `en`, `zh`) only (RAT 412-422). The answer is a list `report[]` of **subjects** (`subjectID`, `subjectName`, with parent category `parentID`/`parentName`), one row per subject, with the percent per scheme (RAT 759-798): `kgvpBooking` «Бронирование»; `kgvpMarketplace` «Маркетплейс (`FBS`)»; `kgvpPickup` «Самовывоз из магазина продавца (`C&C`)»; `kgvpSupplier` «Витрина (`DBS`) и Деливери WB (`DBW`)»; `kgvpSupplierExpress` «Витрина экспресс (`EDBS`)»; `paidStorageKgvp` «Склад WB (`FBW`)». Other shapes by seller country: `FeeChina` (`kgvpChina`), `FeeTurkey`, `FeeUzbekistan`, `FeeUAE` (RAT 799-900). Which shape a Russian seller gets: the first (`oneOf`, the file does not say how a shape is chosen: **Not documented**). The result is "today's" commission; there is **no date parameter**, so the commission valid on a past sale date is not given (**Not documented**).
- Box (`date` required, `YYYY-MM-DD`, RAT 404-411) per warehouse (`warehouseList[]`, RAT 423-496): `boxDeliveryBase`, `boxDeliveryLiter` (logistics first/each extra litre, ₽), `boxDeliveryMarketplaceBase/Liter` (FBS logistics), `boxStorageBase/Liter` (storage per day), coefficients `boxDeliveryCoefExpr`, `boxDeliveryMarketplaceCoefExpr`, `boxStorageCoefExpr` («Уже учтён в тарифах»), `warehouseName`, `geoName`; all strings; `dtNextBox`, `dtTillMax`, `currency`. Pallet (RAT 497-540): `palletDeliveryValueBase/Liter`, `palletStorageValueExpr`, coefficients. Return (RAT 541-710): `deliveryDumpSup*`, `deliveryDumpKgt*`, `deliveryDumpSrg*` (return-to-seller cost). These are **tariff tables per warehouse**, not the amount actually charged for a given order; the amount charged is in the weekly report (C).
- Freshness, and whether a past `date` returns the old tariff: «Методы возвращают коэффициенты тарифов без фиксации на поставку» (RAT 56); history depth: **Not documented**.

## E. Advertising spend - `ADV` (host `https://advert-api.wildberries.ru`)

Category `x-category: advert` = «Продвижение» (GEN table: «Кампании, Создание кампаний, Управление кампаниями, Поисковые кластеры, Финансы, Медиа, Статистика»; token bit 6 = 64). Tag text: «Для доступа к методам используйте токен для категории **Продвижение**» (ADV 33). No sandbox. «Данные синхронизируются с базой раз в 3 минуты. Статусы кампаний обновляются раз в минуту, ставки кампаний — раз в 30 секунд.» (ADV 20). All spend methods are `x-readonly-method: true`; `getV3Adverts` (ADV 261-365) has **no** `x-readonly-method` key (**Not documented** whether a read-only token passes it).

**Which method gives spend per product (nmId) and per day:**

1. **`GET /api/advert/v4/fullstats`** (`getV4Fullstats`, ADV 4662-4754) - «Плоская статистика кампаний». «Максимальный период в запросе — 31 день. Для кампаний в статусах `7`, `9` и `11`.» Query: `advertIds` (required, 1-50 ids), `beginDate`, `endDate` (`YYYY-MM-DD`). Limit Персональный/Сервисный/Базовый с секретом «1 мин \| 3 запроса \| 20 сек \| 1 запрос»; Базовый «1 ч \| 1 запрос» (period ADV 4674, limit 4684-4687). Row `V4FullStatsRow` (ADV 5006-5107): `advertId`, `nmId` «Артикул WB», `date` (day), `placement` (`search` / `recommendation`; the description says `recommendations`: a mismatch in the file), `conversionType` (`direct`, `multicard`, `associated`), `currency`, `views`, `clicks` (only `direct`), `ctr`, `cpc`, **`sum` «Затраты в базовых единицах валюты профиля продавца. Только для `"conversionType":"direct"`»** (ADV 5073-5077), `atbs`, `orders`, `cr`, `shks`, `sumPrice` «Сумма заказов», `canceled`, `avgPos`. So: spend per campaign **per product per day per placement** = sum of `sum` over rows. The rows with `multicard`/`associated` carry zero spend (example ADV 7806-7870).
2. **`GET /adv/v3/fullstats`** (`getV3Fullstats`, ADV 3619-4045), «Статистика кампаний»: same 31 days, same statuses 7/9/11 (ADV 3630-3633), `ids` up to 50, same limit (ADV 3642-3645); nested answer: per campaign `sum`, `days[]` (`date`, `sum`), `days[].apps[]` (platform) and `days[].apps[].nms[]` with `nmId`, `name`, `sum` (ADV 7013-7127). Same information, nested; v3 is not marked deprecated; v4 is the "flat" newer one.
3. **`GET /adv/v1/upd`** (`getV1Upd`, ADV 1755-1880; tag «Финансы»): «Метод формирует список фактических затрат на рекламные кампании за заданный период.» Query `from`, `to` (required; «Минимальный интервал 1 день, максимальный 31», ADV 1794). Limit «1 сек \| 1 запрос \| 1 сек \| 5 запросов»; Базовый «1 ч \| 1 запрос». Row: `updNum`, `updTime` «Время списания», `updSum` «Выставленная сумма» (**integer**), `advertId`, `campName`, `advertType`, `paymentType` (`Баланс`, `Бонусы`, `Счёт`, `Кэшбэк`), `advertStatus`. This is the **actual charge per campaign** (what was billed, and from which source: balance, bonuses, account, cashback), **not per product**. Use it to reconcile the sum of fullstats against what was really deducted (bonuses and cashback are paid by Wildberries, not the seller: the file does not say whether the owner counts them as a cost; **Not documented**).
4. `GET /adv/v1/payments` (`getV1Payments`, ADV 1881-2001): history of top-ups of the WB Продвижение account (`id`, `date`, `sum`, `type` 0 Счёт / 1 Баланс / 3 Картой, `statusId`, `cardStatus`, `currency`), 31-day period, same limit. **This is money put in, not spend; do not use for profit.**
5. Campaign list: `GET /adv/v1/promotion/count` (`getV1PromotionCount`, ADV 172-260; limit «1 сек \| 5 запросов \| 200 мс \| 5 запросов») returns campaign ids grouped by `type` (8 «устаревший тип», 9) and `status`, each with `changeTime`; `GET /api/advert/v3/adverts` (`getV3Adverts`, ADV 261-365; limit same 5/s; `limit` max 50, cursor `next` until it returns `""`; `statuses` 4/7/9/11; `advertIds`; `paymentType` cpm/cpc) returns campaign info. `GET /api/advert/v2/adverts` is `deprecated: true`: «Метод будет отключен [10 января]» (ADV 373, 378; **year not stated**; link `release-notes?id=597`) - do not use it.
6. WB Media campaigns (banners): host `https://advert-media-api.wildberries.ru`, `POST /adv/v1/stats` (`postV1Stats`, ADV 4046-4133), array of up to 100 requests; the rows carry `expenses` «Стоимость размещения баннера», `price` «Стоимость размещения», per banner (`item_id`), not per `nmId` (ADV 6684-6700). Whether wyo needs it: owner's decision.
7. `GET /adv/v1/balance` (ADV 1487): balance of the advertising account, not spend.

Period depth ("how far back"): **Not documented** for fullstats and upd. Freshness: the file's general «раз в 3 минуты» (ADV 20); no statement for the day's totals.
Refreshing the totals: `fullstats` totals of a past day may be corrected later: **Not documented**.
Currency: «базовых единицах валюты профиля продавца» (rubles for a Russian seller); `currency` is returned in v4 and in payments.

## F. Other charges that reduce profit (all on `https://seller-analytics-api.wildberries.ru`, category «Аналитика», `contentanalytics`; REP)

All `x-readonly-method: true`, no sandbox, limit tables for Персональный / Сервисный / Базовый с секретом identical, Базовый stricter.

| Charge | Method (REP line) | Period / depth | Limit (Personal) | Mode |
| --- | --- | --- | --- | --- |
| Paid storage | `GET /api/v1/paid_storage` create (1482), `.../tasks/{task_id}/status` (1575), `.../download` (1649) | «Можно получить отчёт максимум за 8 дней» (1497); depth **Not documented** | create «1 мин \| 1 запрос \| 1 мин \| 5 запросов»; status «5 сек \| 1 запрос \| 5 сек \| 5 запросов»; download «1 мин \| 1 запрос \| 1 мин \| 1 запрос» | **async**: `taskId` -> status `new`/`processing`/`done`/`purged`/`canceled` (REP 2962-2975) -> download from the **same host**; «Готовый отчёт хранится 2 часа, после чего его нельзя будет получить» (REP 119). Rows: `date`, `warehouse`, `warehousePrice` (₽), `calcType`, `nmId`, `chrtId`, `barcode`, `volume`, `barcodesCount`, `palletCount`, `loyaltyDiscount`, `tariffFixDate` (REP 1690-1715). Per product per day. |
| Acceptance | `GET /api/v1/acceptance_report` (1231), status (1300), download (1374) | «Можно получить отчёт максимум за 31 день» (1246) | create «1 мин \| 1 запрос \| 1 мин \| 1 запрос» | **async**, same host, stored 2 hours. Rows: `nmID`, `incomeId`, `giCreateDate`, `shkCreateDate`, `count`, `total` «Суммарная стоимость приёмки, ₽ с копейками» (REP 1411-1445), `subjectName` |
| Deductions (substitution, wrong contents) | `GET /api/analytics/v1/deductions` (1001) | `dateFrom` (default: first receipt), `dateTo` required; no maximum stated; `limit` max 1000, `offset`; sort by `nmId`/`dtBonus`/`bonusSumm` | «1 мин \| 1 запрос \| 1 мин \| 1 запрос»; Базовый «1 ч \| 4 запроса» | sync. Fields `dtBonus`, `nmId`, `bonusSumm` «Сумма удержания», `bonusType` «Причина удержания», old/new sku (REP 3528-3600) |
| Under-stated package size penalty | `GET /api/analytics/v1/measurement-penalties` (817) | `dateTo` required, `dateFrom` optional; `limit`/`offset` | same 1/min; Базовый «6 ч \| 1 запрос» | sync. `penaltyAmount` «Сумма штрафа», `reversalAmount` «Сумма сторно», `dtBonus`, `isValid` (REP 2715-2745) |
| Warehouse measurements | `GET /api/analytics/v1/warehouse-measurements` (909) | same | same | sync; measurements, not money |
| Self-purchases | `GET /api/v1/analytics/antifraud-details` (1114) | «Отчёт формируется каждую неделю по средам, до 7:00 по московскому времени … Удержание за самовыкуп — 30% от стоимости товаров. Минимальная сумма всех удержаний — 100 000 ₽ …» «Данные доступны с августа 2023» | «10 мин \| 1 запрос \| 10 мин \| 10 запросов» | sync, `date` param |
| Marking penalties | `GET /api/v1/analytics/goods-labeling` (1167) | «Можно получить данные максимум за 31 день. Данные доступны с марта 2024» | «1 мин \| 1 запрос \| 1 мин \| 10 запросов» | sync; fields `sum`, `nmID`, `dateFrom`, `dateTo` (REP 3500-3520) |
| Returns of goods to the seller | `GET /api/analytics/v1/item-returns` (2088) | `dateFrom`, `dateTo` required (`YYYY-MM-DD`), `status` `archive`/`active`; `limit` max 1000, `offset`; no maximum period stated | «1 мин \| 1 запрос \| 1 мин \| 10 запросов» | sync; rows hold `sku`, `nmId`, `brand`, `orderId`, `orderDt`, `completedDt`, `readyToReturnDt`, `dstOfficeId`, `kiz`... **no money fields** (REP 2202-2260): it says that goods came back to the seller, not what it cost |

**Already inside the weekly financial report (C), so reading them separately double-counts:** the report's rows and its list carry `paidStorage` / `paidStorageSum` (storage), `paidAcceptance` / `paidAcceptanceSum` (acceptance), `penalty` / `penaltySum` (fines), `deduction` / `deductionSum` «Прочие удержания/выплаты» (deductions), `deliveryService` / `deliveryServiceSum` (delivery), `acquiringFee`, `additionalPayment` (FIN 1083-1103, 1560-1584). The files do **not** state that the separate analytics reports are the same data as those columns (**Not documented**); but the kinds coincide, so summing both is a double count. The separate reports are only needed for a finer view (a day, a product, a reason) or before the weekly report exists. **Not in the weekly report (no field in FIN): advertising spend** (section E); the Wildberries-Club/loyalty items are inside (`cashback*`).

## G. Returns

- **Sales rows with prefix `R`**: `GET /api/v1/supplier/sales`, `saleID` «`R**********` — возврат (на склад WB)» (REP 2507-2513): one row per returned unit, 90-day window, preliminary (section A). Whether `forPay`/`finishedPrice` are negative: **Not documented**.
- **Finance rows** (C): `docTypeName` (example `Продажа`), `sellerOperName`, `quantity`, `returnAmount` «Количество возврата», `deliveryAmount`; the values for a return are **Not documented** (the file lists no «Возврат» value; only the example `Продажа`).
- **`item-returns`** (F): goods returned to the seller from a Wildberries warehouse (the seller picks them up at a pick-up point); no amounts.
- **Order cancellations before purchase**: `isCancel`, `cancelDate` in the statistics orders (REP 2399-2405); FBS statuses (FBS).
- **Returns by buyers** (separate category «Возвраты», host `returns-api.wildberries.ru`, GEN 270; bit 11) - not read here.
- Return logistics tariff: `GET /api/v1/tariffs/return` (D).

## H. Token categories

From GEN, section «Категории токенов» (GEN line 177, the description of the «Авторизация» tag; the table lists only the categories, the bit table is below it):

| Need | Method(s) | `x-category` | Russian name in GEN | Bit in `s` | Personal token can include it |
| --- | --- | --- | --- | --- | --- |
| A, B.1 sales, orders | `/api/v1/supplier/sales`, `/orders` | `statistics` | «Статистика» («Основные отчёты») | 5 (32) | yes |
| B.3 orders FBS | `/api/v3/orders*`, archive | `marketplace` | «Маркетплейс» | 4 (16) | yes (already needed by Stage 1) |
| B.2, B.4, F | order feed, sales funnel, storage, acceptance, deductions, penalties, item-returns | `contentanalytics` | «Аналитика» | 2 (4) | yes |
| C | `/api/finance/v1/sales-reports/*` | `finance` | «Финансы» («Баланс», «Финансовые отчёты») | 13 (8192) | yes (list and by-id: only Personal or Service; Basic refused) |
| D | commission, tariffs | `commonapi` | any category | - | yes (no extra category) |
| E | campaigns, fullstats, upd, payments | `advert` | «Продвижение» | 6 (64) | yes |
| read-only | all methods above are `x-readonly-method: true` except `getV3Adverts` (no flag) | | bit 30 (1 073 741 824) = «Токен только на чтение» | | A token with «Только чтение» is documented only by the table of bits; that a read-only token passes every `true` method is the earlier inference (token-check research, **not documented**) |

- «При создании базового и персонального токена вы можете выбрать категории методов, к которым у вас будет доступ» (GEN line 177); the Personal token's settings: «Настройки токена вы выбираете самостоятельно».
- Methods that refuse a type the project accepts: **none** for Personal. Methods that refuse the **Basic** type: `sales-reports/list`, `sales-reports/detailed/{reportId}`, `acquiring/list`, `acquiring/detailed/{reportId}` (FIN `x-token-types: personal, service`; the example 403 «base token is not allowed for this path», FIN 2363-2373), and `GET /api/advert/v0/positions` (ADV 4761).
- **Test token**: «Тестовый токен работает только с песочницей» (GEN line 177). Sandbox hosts (GEN 233-262): content, discounts-prices, marketplace, feedbacks. **None** of the methods in A, C, D, E, F has a sandbox, and the Test token is absent from their limit tables; so a Test token cannot exercise Stage 3 reads (only the FBS orders on `marketplace-api-sandbox`, B.3, have a sandbox).
- `/ping` per host exists to test the category: `statistics-api`, `seller-analytics-api`, `advert-api`, `finance-api`, `common-api` are all in the `/ping` host list (GEN 224-280).
- Limits/headers: GEN «Лимиты запросов» (GEN lines 117-175): `X-Ratelimit-Remaining`, on 429 `X-Ratelimit-Retry`, `X-Ratelimit-Limit`, `X-Ratelimit-Reset`; «Один запрос с кодами ответов `4XX` учитывается как 10 запросов» is stated for «Маркетплейс» only.

## Choice per need

| Need | Method chosen | Category |
| --- | --- | --- |
| A sales/returns per unit, quick | `GET statistics-api /api/v1/supplier/sales` (90 days, preliminary) | Статистика |
| B orders with price | statistics `/orders` (90 days) and FBS orders (3 months + archive) | Статистика, Маркетплейс |
| C commission, logistics, storage, acceptance, fines, deductions, acquiring, payout | `POST finance-api /api/finance/v1/sales-reports/detailed` (weekly) / `list` + `detailed/{reportId}` | Финансы |
| D expected commission % and tariffs | `GET common-api /api/v1/tariffs/commission`, `/box`, `/pallet`, `/return` | any |
| E advertising spend per product per day | `GET advert-api /api/advert/v4/fullstats` (field `sum`); reconcile with `/adv/v1/upd` | Продвижение |
| F other charges | already in C; separate reports only for detail | Аналитика |
| G returns | `R` rows in `/sales`; finance rows; `item-returns` (no money) | Статистика / Финансы / Аналитика |

## Not documented (each is a check on the first real account)

1. Longest period of one request of `sales-reports/list`, `.../detailed`, `.../detailed/{reportId}`; whether `dateFrom`/`dateTo` select reports by report period, by `createDate` or by operation date.
2. How often and on which weekday a weekly realization report appears; whether it can change after it appears (a "preliminary" state); meaning of `reportType` 2 «по выкупам» and whether the two types are summed.
3. The values of `docTypeName`, `sellerOperName` and `bonusTypeName` (sale, return, logistics, storage, penalty, deduction, acceptance, correction...) and which row kinds carry `nmId`/`srid`; whether charges (storage, acceptance, deduction, fine) sit on their own rows or on sale rows.
4. The sign of money fields on return rows (`R` rows of `/sales`; finance return rows).
5. Whether the «4XX counts as 10 requests» rule also holds for «Статистика», «Финансы», «Продвижение», «Аналитика»; the real answers of 429 for each host.
6. Whether a «Только чтение» Personal token passes the `x-readonly-method: true` methods (all above) and `getV3Adverts` (no flag).
7. How far back `advert` statistics (`fullstats` v3/v4), `/adv/v1/upd`, paid-storage and the tariff `date` can be asked; whether past days' advertising totals change later.
8. Whether `sum` of fullstats (rows `direct` only) equals the charges of `/adv/v1/upd` and what the seller really paid when `paymentType` is `Бонусы` or `Кэшбэк`.
9. Whether `sum` is per day exactly (the `date` field of `V4FullStatsRow`) and in which time zone; `placement` value `recommendation` vs `recommendations`.
10. The end of life of `/api/advert/v2/adverts` («10 января»: year not stated); the switch-off date of the old `reportDetailByPeriod` (not in the official files); when `getV1AcceptanceCoefficients` returns.
11. Whether the separate analytics reports (paid storage, acceptance, deductions, penalties) equal the columns `paidStorage`, `paidAcceptance`, `deduction`, `penalty` of the weekly report; whether the acquiring report duplicates `acquiringFee`.
12. Commission valid on a past date (the method has no date); which of the five commission shapes a Russian seller receives; whether a `subjectID` of a product card (02-items `/content/v2/get/cards/list`) is always found in the commission list.
13. The `forPay`/`priceWithDisc`/`finishedPrice` of a sales row between order and the 24-hour fill (they may be `0`); the effect of rounding for currency-converted orders.
14. Whether `isSupply`/`isRealization` change the money (contract of supply vs realization).
15. Depth of the FBS archive; whether `isCancel` rows of `/orders` and `R` rows of `/sales` agree with finance rows.
16. Release notes (`release-notes?id=570`, `597`, `605`, `610`, `619`, `585`, `489`): unread (anti-bot, HTTP 498).
17. Data freshness of the finance report, of the tariffs, and of `v1/upd` («раз в 3 минуты» is the only general statement).
18. Whether the Personal token on a seller from a country other than Russia gets the other commission shapes (China, Turkey, Uzbekistan, UAE) - outside the first release.

## Files the repository would need to commit (api/wildberries/)

| Name | URL | Why |
| --- | --- | --- |
| `13-finances.yaml` | `https://dev.wildberries.ru/api/swagger/yaml/ru/13-finances.yaml` | the weekly realization report (commission, logistics, storage, acceptance, penalties, deductions, acquiring, payout), the balance |
| `08-promotion.yaml` | `https://dev.wildberries.ru/api/swagger/yaml/ru/08-promotion.yaml` | advertising spend per campaign, product and day; campaign lists |
| `10-rates.yaml` | `https://dev.wildberries.ru/api/swagger/yaml/ru/10-rates.yaml` | commission by subject and scheme, warehouse tariffs |
| `12-reports.yaml`, `11-analytics.yaml` | already committed; re-download (live copies differ only in `required` lists and wording for the methods used) | a refreshed copy makes every field of `SalesItem`/`OrdersItem` required; not essential |
| `03-orders-fbs.yaml` | already committed; live copy differs (price `required` lists, shipping-points, statuses) | refresh when Stage 3 reads FBS prices |
| (optional) `05-dbs.yaml`, `04-orders-dbw.yaml`, `06-in-store-pickup.yaml` | `.../yaml/ru/05-dbs.yaml`, `04-orders-dbw.yaml`, `06-in-store-pickup.yaml` | only if the finance report is not the money source for DBS/DBW/C&C orders; not needed for Stage 3 as planned |

The README of `api/wildberries/` says "six files"; it would need the three new rows and their sha256.
