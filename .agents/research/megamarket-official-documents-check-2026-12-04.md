# Мегамаркет: what its official documents say about reading its orders, products, stock, deliveries, advertising and money (read 2026-12-04)

> Research for Stage 6 of the high-level plan (`.agents/plans/Marketplace_connector_plan.md`, «Мегамаркет»). Plans 15 and 16 rely on
> it: `.agents/plans/wyo-megamarket-key-adapter-dbs-and-click-and-collect-orders-products-stock-fake-megamarket.md` and
> `.agents/plans/wyo-megamarket-sales-the-financial-report-loaded-by-the-owner-advertising-and-profit.md`. Cited «MMC» with the
> section's letter and number: «MMC B2» is section B, point 2. A gap is cited by its number in section J, «MMC J4».
>
> Nothing was sent to Мегамаркет's API. «Not documented» means that none of the documents below says it; every such gap is listed in
> section J and becomes a check on the first real cabinet. «Inference» marks a reading of the words that is not Мегамаркет's own text.

## Sources

**1. Мегамаркет's API site, `https://openapi.megamarket.ru/`** (title «Мегамаркет API»), read 2026-12-04. Its site map
(`/sitemap.xml`) lists seven sections, each with a description page (`/<section>/description`) and a page of methods
(`/<section>/openapi`) drawn from one description file under `/files/specs/`:

| Section | Description file | Saved in `docs/marketplaces/` | SHA-256 |
| --- | --- | --- | --- |
| Authorization | `docs_authorization_openapi.yml` | `docs_authorization_openapi.yml` (2026-12-04, by the agent) | `515f899f…5142bd78` |
| Assortment (products, prices, stock) | `docs_assortment_openapi.yaml` | `docs_assortment_openapi.yaml` (2026-12-04, by the maintainer) | `0a9c7da7…0693bfee` |
| DBS | `docs_dbs_openapi.yml` | `Megamarket - Методы API DBS.yaml` (2026-11-04; byte for byte the file of 2026-12-04) | `c309f474…57ff3e88` |
| rDBS | `docs_rdbs_openapi.yaml` | `Megamarket - Методы API rDBS.yaml` (2026-11-04; byte for byte the file of 2026-12-04) | `5c9b6052…5d73f33a` |
| C&C и P&C | `docs_cnc_openapi.yml` | `docs_cnc_openapi.yml` (2026-12-04, by the agent) | `ea1180ed…89ad5bfd` |
| FBO | `docs_fbo_openapi.yml` | `docs_fbo_openapi.yml` (2026-12-04, by the maintainer) | `e5a16e65…c6b4b62d` |
| Report | `docs_report_openapi.yaml` | `docs_report_openapi.yaml` (2026-12-04, by the maintainer) | `e8774d57…9fc91ffd` |

The full checksums are those `sha256sum` prints for the files in `docs/marketplaces/`. Three files answered the agent's download
with `403` (the site's protection against automated requests) and were saved by the maintainer from a browser. The Assortment file of
2026-12-04 differs from the copy of 2026-11-04 (`Megamarket - Методы Assortment API.yaml`) only in the writing methods of prices and
stock (a limit of one request a minute added, new answer schemas); the reading methods are the same.

**2. Мегамаркет's knowledge base for sellers** («База знаний Мегамаркета», `https://partner-wiki.megamarket.ru/`), which answers an
automated request with a check for a browser; the maintainer saved its pages as PDF files on 2026-12-04, into `docs/marketplaces/`:

- section «2. Описание API FBS» (the address of one of its pages:
  `https://partner-wiki.megamarket.ru/merchant-api/2-opisanie-api-fbs/order-confirm-standart`): `order_search - стандарт`,
  `order_get - стандарт`, `order_confirm - стандарт`, `order_packing - стандарт`, `order_shipping - стандарт`, `order_cancel -
  стандарт`, `order_reject - стандарт`, `sticker_print - стандарт` (each «… _ База знаний Мегамаркета.pdf»). The pages were printed
  narrow, so their tables are cut at the right edge; the text before the tables is whole.
- «Отчёт по реализованным товарам», «Отчёт по остаткам на складах», «Отчёт по комиссиям Мегамаркета», «Разделы «Выплаты» и
  «Финансовые отчёты»» (each «… _ база знаний Мегамаркет.pdf»). The column table of the last one is cut at the right edge.
- `Финансовый отчет - Megamarket.pdf` — a picture of a financial report as the knowledge base shows it (a made-up example: «ООО»,
  «Договор оферта с ООО (№ 1234 от 12.01.2017)»); its columns and header block are whole.
- `Выплаты - Megamarket.pdf` — a picture of the cabinet's page «Выплаты» (the menu «Отчётность» and a calendar of payouts).
- `О Мегамаркете _ база знаний Мегамаркет.pdf` (`https://partner-wiki.megamarket.ru/o-megamarkete-1704021.html`, SHA-256
  `7359fc4a…98df5720`) and `Раздел «Управление заказами DBS» _ база знаний Мегамаркет.pdf` (the section «Заказы «Доставка от продавца
  (DBS)»», SHA-256 `862fbd43…143286bc`), saved by the maintainer later on 2026-12-04 (section S).

## S. The schemes Мегамаркет runs today

1. **Only DBS and C&C/P&C.** «Схемы работы — Доставка от продавца (DBS), Выдача из магазина (C&C, P&C)» («О Мегамаркете», © 2016—2026).
   FBS and FBO are not among them. FBS pages and the FBO description file are still published, but no seller can work by them now.
   Trade news of 2025–2026, not Мегамаркет's own text: FBS was switched off from 1 January 2025; FBO was suspended in July 2026 and the
   goods had to be taken out of Мегамаркет's warehouses by 30 August 2026, with no date of a return
   (`https://selsup.ru/blog/megamarket-otklyuchaet-fbo-prodavtsam-nuzhno-vyvezti-tovary-do-30-avgusta-2026-goda/`, published
   21.07.2026, updated 15.09.2026; `https://oborot.ru/news/megamarket-zakryvaet-fbo-sellerov-perevodyat-na-novye-shemy-raboty-i274502.html`).
   Sections D2–D4 and E below describe FBO methods kept only as a record.
2. **DBS in the cabinet** («Раздел «Управление заказами DBS»»): the seller confirms, packs, moves the delivery, hands over and rejects
   orders; «Склад оформления — на каком складе надо подтвердить наличие товаров и скомплектовать их»; «Дата доставки — когда нужно
   вручить его покупателю»; «Цена — стоимость, по которой товар выставлен для продажи», «Цена со скидкой — за сколько покупатель
   приобрёл товар с учётом скидок, акций и бонусов»; «К каждому заказу добавляется лот «Доставка». Его цена рассчитывается из ваших
   настроек в разделе Склады и передача заказов»; the tabs «Новые», «На комплектации», «В пути» («Заказы, готовые к выдаче»), «В
   процессе отмены», «Отменённые», «Все заказы»; an order not handled in time «отменится, а вам начислится комиссия за отмену». A DBS
   order may also go «CDEK до пункта выдачи» (the rDBS file, `deliveryOperator` `CDEK`).

## A. The key and the two environments

1. **One token.** «Для работы с Мегамаркетом по API необходим персональный токен»; it is made in the cabinet: «Иконка профиля →
   Интеграции по API» (Authorization, «Как получить токен»).
2. **Where the token goes.** «Токен указывается в заголовке `X-Merchant-Token` каждого запроса» (Authorization, «Как использовать
   токен»): so do every method of the Assortment, FBO and Report files (`X-Merchant-Token` is a required header parameter of each).
   **The order methods are different:** `order/search` and `order/get` (`/api/market/v1/orderService/order/search`,
   `/api/market/v2/orderService/order/get`) take the token in the body, `data.token`, «Токен из личного кабинета» — required in every
   file that describes them (DBS `orderSearchRequest`, `orderGetRequest`; FBO, the two methods), and the knowledge base's FBS pages say
   the same («1.1 token Авторизационный…», «1.2 token Уникальный ключ для аутентификации продавца»).
3. **A wrong token:** «Если токен указан неверно, в ответе вернется ошибка `401 Unauthorized`»; a right token answered `401`: «обратитесь
   в Службу поддержки» (Authorization). The body of an error is `{ "errors": [{ "code", "message" }] }` (DBS `authorizedError`
   `unauthorized` «Ошибка авторизации», `forbiddenError` `forbidden` «Доступ запрещён», `tooManyRequests` `tooManyRequests`
   «Превышено допустимое количество запросов, попробуйте повторить запрос позже», `internalServerError` `internalError`,
   `requestTimeout`); the FBO file's errors are `{ success: 0, meta, error: { code, message, description } }` (its examples:
   `MCS-201`).
4. **Environments:** «Рабочая среда `https://api.megamarket.tech`», «Тестовая среда `https://api-test.megamarket.tech`»
   (Authorization). Whether a token of one works in the other, and how a seller gets a test token, is not documented (J1).
5. **What the token opens.** No document lists levels or categories of a token: one token, everything (J2). No method tells the
   token's end date or its owner (J3).
6. **Several shops.** The cabinet's page «Выплаты» shows «Магазины: Animal products supermarket, Зоотовары, +22» under one «Договор с
   Мегамаркетом» (the picture), and the knowledge base says a report of several shops is made only by «пользователь с ролью
   Представитель» («Отчёт по реализованным товарам», «Как выгрузить отчёт по нескольким магазинам»). Whether a token belongs to one shop
   or to the contract is not documented (J4).

## B. Orders

1. **The schemes.** `order/search` filters by `processSchemes[].scheme`: `FBO`, `FBS`, `DBS`, `CC` (DBS `orderSearchRequest`); by
   `serviceSchemes`: `DELIVERY_BY_GOODS`, `DELIVERY_BY_MERCHANT`, `COLLECT_BY_CUSTOMER`; by `fulfillmentMethod`:
   `FULFILLMENT_BY_MERCHANT`, `FULFILLMENT_BY_GOODS`. FBO («Fulfillment by Operator — схема, при которой Мегамаркет хранит товары,
   обрабатывает и доставляет заказы», FBO description) lists `order/search` and `order/get` under «Работа с заказами»; the FBS
   section of the knowledge base has its own pages of the same two methods («order/search - стандарт», «order/get - стандарт»).
2. **`order/search`** — «Используется для выборки Отправлений по критериям» (FBS page). The answer is a list of shipment numbers only
   (`data.shipments: [string]`). «По умолчанию, максимальное количество отправлений в выдаче 100 (если не указывать значение в
   параметре count)»; «По умолчанию, в ответе выдаются все отправления за последние 30 дней (если не указывать период дат dateFrom и
   dateTo)» (FBS page). `dateFrom`, `dateTo` filter by the order's date («по дате создания заказа», FBO file; «Дата без таймзоны
   приводится в UTC», DBS file); `count` and `offset` page; `statuses` filter by `NEW`, `CONFIRMED`, `PACKED`, `PACKING_EXPIRED`,
   `SHIPPED`, `DELIVERED`, `MERCHANT_CANCELED`, `CUSTOMER_CANCELED`; `searchQuery` by a shipment's number searches «без ограничения
   глубины поиска». **There is no filter by the time of the last change** — a changed order is found only by reading it again. How far
   back the dates may reach is not documented (J5); the largest `count` is not documented beyond «не больше 100» (DBS description).
3. **`order/get` (v2)** — «Получение информации по отправлению»; the request names the shipments (`data.shipments: [string]`); how
   many may be named in one request is not documented (J6). A shipment carries (DBS `orderGetResponse`, the same names in the FBO
   example): `shipmentId` «Идентификатор отправления в системе ММ», `orderCode` (the seller's), `customerOrderId`, `status` and
   `statusDate`, `creationDate`, `confirmedTimeLimit`, `packingTimeLimit`, `shippingTimeLimit` «Дата и время, до которого должна быть
   произведена отгрузка», `shipmentDateFrom`/`To`, `deliveryDate…`, `shippingPoint` «Идентификатор склада» and `shippingPointInfo`
   (`name`, `locationId` «Идентификатор локации в системе ММ», `address`, `externalId` «в системе Мерчанта»), `fulfillmentMethod`,
   `serviceScheme`, `deliveryMethodId`, `deliveryOperator`, `depositedAmount`, `partnerId`, and **the buyer**: `customerFullName`,
   `customerAddress`, `customer` (`firstName`, `lastName`, `email`, `phone`, `comment`, `dateOfBirth`…), `access` (entrance, floor,
   intercom, comment). Dates carry their offset (`'2024-06-18T21:00:00+03:00'`, FBO example).
4. **A shipment's lots** (`items[]`): `itemIndex`, `status`, `subStatus`, `statusDate`, `price` «Цена лота без учета лояльности»,
   `finalPrice` «Цена лота с учетом лояльности», `discounts[]` («Информация о примененной покупателем лояльности»: `discountType`,
   `discountDescription`, `discountAmount`), `priceAdjustments[]` («скидки рекламного кабинета мерчанта»), `quantity`, `offerId`
   «Идентификатор товара в системе продавца», `goodsId` «в системе ММ», `digitalMark`, `goodsData` (`name`, `categoryName`,
   `isDelivery` «Индикатор, что лот не товар, а услуга доставки», `isDigitalMarkRequired`), `boxes[]`, `events[]` (with
   `cancellationReason`), `isCancellationPending`. **«В поле `quantity` всегда указывается единица. Количество лотов передается по
   факту количеством элементов `items`»** and **«Лот со стоимостью доставки указывается в отдельном `itemIndex`»** (DBS description,
   `order/new`). Prices are integers (`550`, FBO example); their unit — roubles or kopecks — is not written (J7); the examples
   (`1000`, `550`, `15500`) read as roubles (inference).
5. **The statuses** (DBS `orderGetResponse.status`): `NEW` «ожидание подтверждения», `CONFIRMED` «подтверждено продавцом», `PACKED`
   «скомплектовано продавцом», `SHIPPED` «отгружено продавцом», `DELIVERED` «исполнение заказа», `MERCHANT_CANCELED` «отмена продавцом»,
   `CUSTOMER_CANCELED` «отмена покупателем»; `PACKING_EXPIRED` is only in the search's filter, without words (J8). The FBS page of
   `order/search` adds: «некоторые заказы могут быть в статусе "pending" или в "в обработке". Это значит, что заказ обрабатывается
   нашей системой и подтверждать такие заказы не надо». A lot's own `status` has no list of values (J8). No status names a return
   (J9).
6. **Pushed to the seller.** `order/new` and `order/cancel` are requests **from Мегамаркет to the seller's system**: «Запрос
   выполняется от Мегамаркета к Продавцу с информацией о новом заказе»; «URL метода: `/order/new` предоставляется Продавцом
   специалистам Мегамаркета» (DBS file). The seller then answers with `order/confirm`, `order/packing`, `order/shipping` (FBS pages) —
   writing methods.
7. **A test order** is not documented (J10).
8. **«Наша система не является безотказной … ответ с кодом ошибки "500". Рекомендуем … автоматической повторной отправки запроса»**
   (FBS pages of `order/search` and `order/get`).

9. **C&C** (C&C file): the same `order/search` (`/api/market/v1/…`) and `order/get` (`/api/market/v2/…`); a shipment's
   `serviceScheme` «Для Click&Collect всегда = COLLECT_BY_CUSTOMER», `deliveryMethodId` «всегда CLICK_COLLECT»,
   `reserveExpirationDate` «Окончание даты резерва» (required), `shippingPoint` «Идентификатор склада» and `shippingPointInfo`
   (`name`, `locationId` «в системе ММ», `address`, `externalId` «Идентификатор локации в системе Мерчанта»); `order/new` names the
   shop as `outletId` «Идентификатор магазина выдачи по системе продавца». Its statuses: `NEW`, `CONFIRMED`, `PACKED`,
   `PACKING_EXPIRED` «просрочена комплектация», `DELIVERED`, `MERCHANT_CANCELED`, `CUSTOMER_CANCELED` — no `SHIPPED`. **The seller's
   shops:** `store/find` — «Метод возвращает информацию обо всех торговых точках, к которым у вас есть доступ благодаря
   авторизационному токену», paged by `limit` and `offset`, filtered by `isActive`; a shop: `id` (the seller's own, e.g. «STORE-001»),
   `isActive`, `label`, `location` (`timezone`, `geo`, `address`), `serviceScheme`, `properties`; «Лимит запросов составляет 10
   запросов в секунду». `store/get` reads shops by their ids. Whether an order's `externalId` is the shop's `id` is not documented
   (J24).
10. **DBS** (DBS file): `order/get` gives `confirmedTimeLimit`, `packingTimeLimit`, `shippingTimeLimit`, `reserveExpirationDate`
   «Окончание даты резерва», `deliveryDate` «Дата доставки», `deliveryDateFrom`/`To` «Начало/Конец интервала доставки»,
   `deliveryMethodId`, `deliveryOperator`. `order/close` «сообщает о выдаче или отказе от товара Покупателем» and `order/return`
   «Покупательские возвраты» (with `refundedAmount` «объём денежных средств, который продавец вернул покупателю» per lot) are the
   seller's writing calls; in C&C a return is refused when «Лот … не в статусе DELIVERED». How a return then shows in `order/get` is
   not documented (J9).

## C. Products

1. **`card/get`** (`/api/merchantIntegration/assortment/v1/card/get`) — «Получает список загруженных карточек с указанием текущего
   статуса обработки»: `filter` (`offerId[]`, `goodsId[]`, `status`, `categoryId`, creation dates), `sorting`, `searchAfter` «Параметр для
   пагинации. Заполняется значением, полученным в ответе», `limit`; the answer: `totalAmount`, `cardsInfo[]` (`offerId`, `goodsId`,
   `cardCreatedAt`, `status` {`code`, `name`, `description`, `updatedAt`}), `searchAfter`. No filter by the time of a change (J11).
2. **The card's statuses** (Assortment description): `PROCESSING`, `MODERATION`, `ACTIVE` «товар доступен к отображению на витрине»,
   `ERROR`, `CHANGES_REJECTED`, `BLOCKED`.
3. **`card/getAttributes`** — «Получает список загруженных карточек с полным списком атрибутов»: `filter` (`offerId`, `goodsId`),
   `sorting`, `targetFields` (`all`, `masterAttributes` …); the answer's `cards[]`: `offerId`, `goodsId`, `brand`, `name`
   «Наименование товара», `barcodes` «Штрихкод», `manufacturerNo`, … It has no paging parameter; how many products one request may name
   is not documented (J12).
4. **FBO goods:** `fbo/v1/item/list` — «Возвращает список товаров продавца, связанных с карточками Мегамаркета»: `merchantGoodsId`
   «Артикул товара поставщика», `goodsId`, `itemName`, `barcodes`, `facilityId`, `availableForChanges`.

## D. Stock

1. **The seller's warehouses (FBS):** `stock/get` (`/api/merchantIntegration/assortment/v1/stock/get`) — «Получение остатков по номеру
   склада продавца (`locationId`)», paged by `lastId` and `limit`; `stock/getByOfferId` and `stock/getByGoodsId` — the same by
   products, `locationId` required. A row: `offerId`, `goodsId`, `sourceQuantity` «Остаток, который передал продавец»,
   `remainQuantity` «Доступный остаток». **No method lists the seller's warehouses with their `locationId`** (J13); an order names its
   warehouse (`shippingPointInfo.locationId`, MMC B3).
2. **Мегамаркет's warehouses (FBO):** `fbo/v1/stockFilter/get` gives `facilityFilters[]` (`facilityId`, `facilityName`, `address`) and
   `qualityFilters[]`; `fbo/v1/stock/list` — «Возвращает информацию по товарным остаткам на складах FBO», filtered by `facilityIds`,
   `qualities`, `amount`, `searchText`; a row: `itemId`, `itemName`, `goodsId`, `barcodes`, `salesAverage`, and `fact[]` — «Остатки
   товара (в разрезе по каждому виду запаса)»: `quality`, `quantity`, `isBlocked` «Флаг блокировки остатков по товару». **The kinds**
   (`quality`): `GENERAL` «Доступно для продажи», `DEFECT` «Не категорированный брак», `DEFECT_BY_MERCHANT`, `DEFECT_BY_STORAGE`,
   `DEFECT_BY_OSG`, `DEFECT_BY_RETURN`, `DEFECT_BY_KM`. A row names no warehouse; one request per warehouse names it (inference). The
   paging of `stock/list` is that of its request (`limit`, `offset`, in the file).
3. «Обновление остатков по схеме FBO запрещено» (Assortment description) — FBO stock changes only with a delivery.
4. **The cabinet's «Отчёт по остаткам на складах»** (knowledge base) is the same FBO stock as a file: «актуален для продавцов,
   работающих по схеме FBO»; «Данные в отчётах обновляются раз в сутки». The API gives it without a file.

## E. Deliveries to Мегамаркет's warehouses (FBO)

1. **Reading:** `fbo/v1/supply/list` — «Получить список заявок на поставку или вывоз товара» (`limit`, `offset`, `filter`
   {`facilityId`, `direction`}, `sort`); each: `id`, `facilityId`, `direction` (`in` «заявка на поставку товаров на склад», `out` «заявка на
   вывоз товара со склада»), `createdDate`, `totalQuantityDeclared`, `totalAmount`, `stateId` «Статус поставки» (an integer),
   `isPermitCreated`, `arrivalInterval` (`planLocalDateFrom`, `planLocalDateTo`). `fbo/v1/supply/get` — one delivery by
   `consignmentId`, with `operationLog[]` (`stateId`, `stateDate`, `description`). `fbo/v1/supplyItem/list` — its goods:
   `merchantGoodsId`, `name`, `barcodes`, `units[]` (`quality`, `quantityDeclared` «Заявленное (плановое) количество»,
   `quantityFact` «Фактическое количество товара указанного качества»).
2. **The states are not listed.** `operationLog[].stateId`: «перечень всех возможных статусов смотри в Статусы заявки» — a page that is
   not among the documents read (J14). The only state named in words is «Товары скомплектованы для вывоза» (for a removal, FBO
   description). The examples show `stateId` 2 and 3 and `description: null`.
3. **Writing methods** (never to be generated): `supplyOrder/create`, `/update`, `/cancel`, `supplyPass/create`, `v2/supplyFile/upload`,
   `item/update`, and the files' formation (`v2/template/get`, `supplyRegistry/get`, `supplyLabel/get`, `supplyReport/get`,
   `stock/reportGet`, `itemReport/item`, which start the making of a file).

## F. Advertising — the API's report «Отчет по продвижению»

1. **Three calls** (Report file and description): `report/v1/ads/create` (`data.dateFrom`, `data.dateTo`, `YYYY-MM-DD`) → `reportId`;
   `report/v1/status/get` → `NEW`, `PENDING`, `PROCESSING`, `FAILED`, `DONE`; `report/v1/file/get` → the file
   (`application/octet-stream`, «reportId.xslx»). «Отчет можно сохранить как .xlsx или .csv» (description), but the method gives no
   choice of format: the file is Excel (J15).
2. **Limits:** «Срок хранения готового отчета 30 дней»; «Допустимое количество активных запросов (в статусах NEW, PENDING, PROCESSING) …
   — 5»; `429` «Превышен лимит активных отчетов». How far back `dateFrom` may reach is not documented (J16).
3. **The columns** (description, «Состав отчета»): «Название кампании», «Тип объявления», «Название товара», «Название категории»,
   «Поисковый запрос», «Показы», «Клики», «CTR, %», «Добавление в корзину», «Продажи» «Сумма за заказы покупателей, совершенные с помощью
   продвижения», «Продажи (шт)», «ДРР», «CR, %», «CPM», «CPC», «CR Корзина, %», «Расход» (only in a report of a period before 01.08.2024),
   «Оплата бонусами, ₽», «Предоплата, ₽», «Оплата по взаимозачету, ₽» (from 01.08.2024), «Текущий статус объявления», «ID товара из
   объявления», «ID категории», «ID объявления», «ID кампании», «Период от», «Период до». **One row per advertisement and search phrase
   for the whole period** — no day of its own (inference from «за выбранный период»; J17). Which number «ID товара из объявления» is —
   `goodsId` or the seller's `offerId` — is not documented (J18).

## G. Money — the cabinet's reports (no money method in the API)

1. **The API has no money method.** The seven files hold no report of commissions, charges or payouts; the Report file holds only the
   advertising report (MMC F).
2. **«Финансовый отчёт»** (knowledge base «Разделы «Выплаты» и «Финансовые отчёты»» and the picture): «Это документ, где есть вся
   информация о расходах и доходах продавца за каждое отправление. Он формируется на 1-3-ий день после платежа»; downloaded in the
   cabinet as an Excel file («Финансы → Финансовые отчёты», «Около нужного файла нажмите на иконку загрузки»). **Its header block**
   (the picture): the title «Финансовый отчет №001 от 2024-09-11», then «Продавец», «Договор» («Договор оферта с ООО (№ 1234 от
   12.01.2017)»), «Номер п/п», «Дата п/п», «Перечислено» («общей сумме перечисленных за указанную дату средств», knowledge base).
   **Its table:** «Отправление Маркетплейс / id задолженности» — «номер заказа Мегамаркет» or «id задолженности — если … на основании
   претензии»; «Описание (расшифровка)» — filled for a claim («Претензия №1, тикет №SS-1, заказ №1, лот №1, сумма 2394,00 …»);
   «Заказ продавца»; «Классификатор» — «Тип операции»; and under «Итого» the two amounts «Долг компании» — «Сколько Мегамаркет должен
   …» — and «Долг продавца» — «Сумма, которую должен заплатить продавец … маркетплейса»; the last row «Итого». In the picture the totals
   are «Долг компании» 61 495 746,6 and «Долг продавца» 13 279 742,85, and «Перечислено» is 48 216 003,75 — their difference
   (inference: the control total of the document is «Перечислено» = Σ «Долг компании» − Σ «Долг продавца»).
3. **The kinds of «Классификатор»** (the knowledge base's table, cut at the right edge; the names below are whole, their explanations
   are not): «Комиссии» — «за доставку до покупателя», «за логистику», «за логистику возврата», «за обработку возврата», «за обработку
   платежей», «за перенос даты отгрузки, не повлёкший отмену заказа», «за приезд курьера», «за сортировку отправлений», «за отсутствие
   ЭДО», «за товарную категорию», «за отмену до подтверждения», «за отмену после подтверждения», «за перенос даты отгрузки, повлёкший
   отмену заказа», «вознаграждение оператора ПЛ»; «Претензии» — «претензия», «претензия в пользу мерчанта»; «Удержания по FBO» —
   «Услуги складской обработки (ФФ)», «Услуги хранения (ФФ)»; «Иные операции» — «Товары продавцов», «Вознаграждение за предоставление
   поощрения»; «Услуги рекламодателю (ЛКР)»; and, in the picture's background, «технические услуги по продвижению карточки товара».
   The picture's rows write them as «Комиссия за доставку до покупателя», «Комиссия за логистику», «Вознаграждение оператора ПЛ»,
   «Товары продавцов», «Претензии», «Претензия в пользу мерчанта». A row's product is not a column: a row names the shipment, and a
   claim names its lot only in its words (J19).
4. **One report per payment, per contract.** «В разделе Выплаты … можно увидеть данные, а также скачать их в Excel-формате … Скачать
   данные по выплатам можно максимум за 31 день»; «Таким же образом можно выгрузить единый отчёт по всем договорам вашего юридического
   лица»; the payouts' schedule is the seller's («График выплат: Раз в 2 недели», the picture). The financial report names one contract,
   which may hold several shops (MMC A6).
5. **The cabinet's menu** is named two ways: «Финансы → Выплаты», «Финансы → Финансовые отчёты» (the knowledge base's steps) and
   «Отчётность → Выплаты» (the same page's first lines, and the picture of the cabinet's menu «Отчётность»: «Сводка по товарам и
   заказам», «Выплаты», «Отчёт по лёгким возвратам», «Отчёт по остаткам на складах», «Закрывающие документы») (J20).
6. **«Отчёт по реализованным товарам»** (knowledge base): only delivered orders («Отменённых, невыкупленных и возвращённых в нём нет»),
   one month a file, the last 6 months; columns: the order's numbers, statuses, dates, «Наименование товара», «Артикул товара
   продавца», «Витрина продажи товара» (Мегамаркет or Самокат), «Полная стоимость на витрине», «Скидки (промокоды и бонусы)», «Цена
   продажи», «Способ оплаты». **No commission, no charge, no payout** — the same prices the API's orders give (MMC B4).
7. **«Отчёт по комиссиям Мегамаркета»** (knowledge base): the rates of each product on a chosen day («ставка FBO», «ставка за обработку
   платежей», «ставка логистики», «ставка доставки», «сумма комиссий» …) — rates, not what was charged.

## H. Limits

1. **Written limits:** the C&C shop methods — «Лимит запросов составляет 10 запросов в секунду» (C&C file); the writing methods of
   prices and stock — «1 запрос в минуту. Запросы должны отправляться последовательно» (Assortment file of 2026-12-04); the advertising
   report — 5 active requests (MMC F2).
2. **Every reading method wyo would call** — `order/search`, `order/get`, `card/get`, `card/getAttributes`, `stock/get`, the FBO
   readings — **has no written limit** (J21); each answers `429` («Too Many Requests», `tooManyRequests`) in its file. No header of a
   remaining budget or of a wait is documented (J22).

## I. What writes — never generated

The writing methods of every file: `order/confirm`, `order/packing`, `order/shipping`, `order/close`, `order/reject`,
`order/cancelResult`, `order/return`, `sticker/print` (rDBS) and the FBS pages' writing calls; `card/save`, `price/update…`,
`stock/update…`, `item/update`; the FBO writing methods of MMC E3; the C&C shop methods `store/import`, `store/edit`,
`store/state/edit`. `ads/create` asks Мегамаркет to make a report file and changes nothing of the seller's (inference); it is the
only way to the advertising report.

## J. Not documented — the checks on the first real cabinet

1. Whether a token works in both environments; how a seller gets a test token.
2. Whether a token can be limited to reading, or to some methods.
3. A token's end date; the seller or shop a token belongs to.
4. Whether one token reads one shop or every shop of the contract.
5. How far back `order/search`'s dates reach; its largest `count`.
6. How many shipments one `order/get` may name.
7. The unit of `price` and `finalPrice` (roubles is the inference of the examples).
8. The values of a lot's own `status` (`PACKING_EXPIRED` has words only in the C&C file, MMC B9).
9. How a return shows in an order, if at all.
10. Test orders.
11. A way to read only the cards changed since a time.
12. How many products one `card/getAttributes` may name.
13. A method that lists the seller's warehouses with their `locationId`; where the cabinet shows that number.
14. The list of the states of an FBO delivery («Статусы заявки») — not needed while FBO is suspended (MMC S1).
15. The format of the advertising report's file (only «.xslx» is shown).
16. How far back the advertising report reaches.
17. Whether a report of one day gives that day's numbers, and whether a past day's numbers change.
18. Which number «ID товара из объявления» is.
19. The financial report's columns beyond the picture: whether a row can name a lot or a product, the sign of a return, the day of a
    row, whether «Товары продавцов» is per shipment or per lot.
20. The cabinet's menu path to «Финансовые отчёты».
21. The request limits of every reading method.
22. A header of the remaining budget or of the wait after `429`.
23. Whether a P&C order differs from a C&C one in the API (the filter knows only `CC`).
24. Whether a C&C order's `shippingPointInfo.externalId` is the shop's `id` of `store/find`.
25. Whether `stock/get` reads a C&C shop's stock by the shop's `locationId`.
26. Whether `order/search`'s `processSchemes` `DBS` includes the orders «CDEK до пункта выдачи» (rDBS).
