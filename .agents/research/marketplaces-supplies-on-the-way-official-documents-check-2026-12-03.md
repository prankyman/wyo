# Goods on their way to the marketplaces' own warehouses: what the official documents of Wildberries, Ozon and Яндекс Маркет say (read 2026-12-03)

> Research for Stage 4 of the high-level plan (`.agents/plans/Marketplace_connector_plan.md`, «Planning — the need to replenish the
> stock»): the units the seller has already sent to a marketplace's own warehouse and the marketplace has not yet put into the stock
> number the wyo server reads, so that the purchase list does not ask the seller to buy them again. The maintainer, 2026-12-03, asked
> whether wyo should read them, only reading and never creating or changing a delivery: «yes». Plan 14
> (`.agents/plans/wyo-goods-on-the-way-to-the-marketplaces-warehouses-read-from-wildberries-ozon-and-yandex-market-for-the-purchase-list.md`)
> relies on it. Cited «SOW» with the part's letter and section: «SOW W§2» is Wildberries, «SOW O§3.1» Ozon, «SOW Y3.1» Яндекс Маркет.
>
> Only the committed official description files were read: `api/wildberries/07-orders-fbw.yaml` (and `01-general.yaml`,
> `11-analytics.yaml`, `12-reports.yaml`), `api/ozon/seller-api.json` (saved 2026-12-02) with Ozon's table of roles in
> `docs/marketplaces/`, and the tree `api/yandex/` (commit `020b6a69…` of 2026-12-02). Nothing was sent to any marketplace. «Not
> documented» means the files read do not say it; every such gap is listed at the end of its part and becomes a check on the first
> real account. «Inference» marks a reading of the words that is not the marketplace's own text.

## In short

- **Wildberries** gives no number of units on their way to its warehouse in any stock method wyo reads (SOW W§6). Its supplies are
  read with three reading calls on `supplies-api.wildberries.ru` (the list, one supply, its goods by barcode), open to a token of
  the category «Поставки» (bit 10), which wyo does not ask for today (SOW W§1, W§3).
- **Ozon** already gives the units on the way in a stock method: `/v1/analytics/stocks`, per SKU and warehouse,
  `transit_stock_count` «Количество единиц товара в поставках в пути» and `requested_stock_count` «Количество единиц товара в
  заявках на поставку» (SOW O§3.1). Its supply orders can be read too (`/v3/supply-order/list` → `/get` → `/v1/supply-order/bundle`),
  but they give no accepted quantity (SOW O§1).
- **Яндекс Маркет** gives none in `getStocks` (SOW Y4); its supply requests are read with `getSupplyRequests` and
  `getSupplyRequestItems`, open to the read-only level `supplies-management:read-only`, which wyo does not ask for today (SOW Y2, Y5).
- **None of the three says at which step an accepted unit enters the stock number wyo reads**, so a unit may be counted twice
  during the acceptance; this is the first check on a real account of each.


## Part W — Wildberries: supplies on their way to its warehouses (read 2026-12-03)

Scope: the units the seller has already sent to a Wildberries warehouse (an FBW supply, «Поставка») and Wildberries has not yet put into
the stock number the wyo server reads, so that Stage 4 (replenishment) does not ask the seller to buy them again. The wyo server only READS.
Sources: Wildberries' own description files committed in `api/wildberries/` (07-orders-fbw.yaml downloaded 2026-11-17; the other files as
dated in `api/wildberries/README.md`). Every fact carries file and line. «Not documented» = the files do not say it; each gap is listed
in section 8 and becomes a check on the first real account. Nothing was sent to any address; no method was called.

Short names (all in `api/wildberries/` unless a path is given; line numbers are of the committed copies):
FBW = `07-orders-fbw.yaml`; GEN = `01-general.yaml`; AN = `11-analytics.yaml`; REP = `12-reports.yaml`; ITEMS = `02-items.yaml`;
TOK = `.agents/research/wildberries-token-check-2026-11-18.md`; STK = `.agents/research/marketplaces-stock-official-documents-check-2026-11-21.md`
(its part W, «STK W§4.1» etc.); CODE = files under `internal/marketplace/wildberries/`.

Do not confuse the two kinds of «supplies» at Wildberries. The FBW supplies of this part are goods the seller sends to a Wildberries
warehouse to be stored there: host `supplies-api.wildberries.ru`, token category «Поставки» (FBW 8-17, 19-20 and the tag texts
28, 41, 55). The FBS supplies of `POST /api/v3/supplies` on `marketplace-api.wildberries.ru` (listed in `docs/wildberries.md` 293-305)
are packs of orders the seller assembles from his own warehouse and hands over; they carry no goods on their way to a Wildberries
warehouse and are not read here.

### 1. The methods that list the supplies and the units in each

Host of all of them: `https://supplies-api.wildberries.ru`. The file has no top-level `servers` block; each path repeats it
(FBW 67-68 options, 142-143 warehouses, 188-189 transit, 233-234 supplies, 350-351 details, 430-431 goods, 521-522 package, 586-587 drafts,
1140-1141 discrepancies); GEN 265 lists the same host, with the label «Поставки». GEN's list of hosts has sandbox twins only for Content
(GEN 232), Prices (241), Marketplace (247) and Feedbacks (259): **no sandbox host for supplies is documented**, so a test token cannot be
used to try these methods (not documented what it would answer).

The read path needs three calls, because the list does not say what is in a supply:

| Step | Method | What it gives |
| --- | --- | --- |
| a | `POST /api/v1/supplies` (`postV1Supplies`, FBW 232-348) | the list of supplies: IDs, status, dates, box type. **No warehouse and no quantity.** |
| b | `GET /api/v1/supplies/{ID}` (`getV1SuppliesId`, FBW 349-428) | one supply: status, warehouse, dates, totals: units added, accepted, ready for sale, on unloading |
| c | `GET /api/v1/supplies/{ID}/goods` (`getV1SuppliesIdGoods`, FBW 429-519) | the units per product (barcode, nmID, article, size) |

#### 1.1 List of supplies: `POST /api/v1/supplies` (FBW 232-348)
- It is a POST only because the filter travels in the body; the file marks it `x-readonly-method: true` (FBW 237) and the text says
  only «Метод возвращает список поставок, по умолчанию — последние 1000 поставок» (FBW 243). Nothing in the text says it creates or
  changes anything (not documented in words beyond the flag; TOK 148-152 notes the flag itself is not explained anywhere).
- Query: `limit` — integer, default 1000, minimum 1, **maximum 1000** (FBW 257-264); `offset` — integer, default 0, «После какого элемента
  выдавать данные» (FBW 265-270). The body is required (FBW 271-272) and has two optional parts (FBW 1658-1677): `dates` — a list of
  `{from, till, type}` («Фильтр по датам») and `statusIDs` — a list of status numbers («Фильтр поставок по статусам»).
- Date filter: `type` is the only required field (FBW 1765-1766) and is one of `factDate` — «дата фактической отгрузки поставки»,
  `createDate` — «дата создания поставки», `supplyDate` — «плановая дата отгрузки поставки», `updatedDate` — «дата изменения
  поставки» (FBW 1752-1764). `from` and `till` are «ISO 8601» dates (FBW 1744-1751); the 400 example says the format must be
  «ISO Date: 2006-01-02», i.e. a plain date without time (FBW 2315-2322); the request example is `from: '2024-03-04'`, `till:
  '2025-03-24'`, `type: factDate` (FBW 277-284).
- Status filter: values 1 to 6 (FBW 1665-1676); a wrong value gives 400 «Выберите значение параметра 'StatusIDs[0]' из списка: '1 2 3 4 5 6'»
  (FBW 2307-2314).
- Answer 200: an array (FBW 286-293), **no total and no cursor**; so paging is by `offset` until a page shorter than `limit` comes.
  Each element (schema `models.Supply`, FBW 1944-2003):

| Field | Meaning (the file's words) | FBW line |
| --- | --- | --- |
| `supplyID` | «ID поставки. Если `null`, это заказ, тогда используйте значение поля `preorderID`» | 1949-1952 |
| `preorderID` | «ID заказа (незапланированная поставка). Для всех виртуальных поставок будет `0`» | 1953-1955 |
| `phone` | the phone (masked) of the user who created it | 1946-1948 |
| `createDate` | «Дата и время создания поставки» (a string; the examples carry `+03:00`) | 1956-1958, 298 |
| `supplyDate` | «Плановая дата отгрузки поставки», nullable | 1959-1962 |
| `factDate` | «Дата фактической отгрузки поставки», nullable | 1963-1966 |
| `updatedDate` | «Дата изменения поставки», nullable | 1967-1970 |
| `statusID` | status, section 2 | 1971-1987 |
| `boxTypeID` | `0` — «Без коробов (виртуальная поставка)», `1` и `2` — «Короба», `5` — «Монопаллеты», `6` — «Суперсейф» | 1988-1994 |
| `isBoxOnPallet` | «Поштучная палета»; returned only when `boxTypeID` is 2 | 1995-2002 |

  The three examples show: an order with `supplyID: null`, `statusID: 1` (FBW 295-303); a planned supply with `supplyDate` set, `factDate:
  null`, `statusID: 2` (FBW 304-312); a supply with `factDate` set and `statusID: 6` (FBW 313-322).
- «По умолчанию — последние 1000 поставок» (FBW 243): without filters only the latest 1000 are returned. The sort order is **not documented**.

#### 1.2 One supply: `GET /api/v1/supplies/{ID}` (FBW 349-428)
- Path `ID`: «ID поставки или заказа», integer (FBW 374-379); the examples of errors say it must be an int32 («неверный формат id (должен
  быть int32)» FBW 2347-2354; «id выходит за рамки int32» FBW 2371-2378). Query `isPreorderID`, default false: `true` when `ID` is an
  order's number, `false` when it is a supply's number (FBW 380-388). If an order's number is given and a supply already exists for it, the
  answer is 400 «по заказу … найдена поставка …. Используйте поиск по ID поставки» (FBW 407-408, 2363-2370). So the wyo server uses
  `supplyID` when it is not null and `preorderID` with `isPreorderID=true` otherwise.
- Unknown number: 404 «поставка 1234 не найдена» (FBW 417-425, 2379-2385).
- Answer (`models.SupplyDetails`, FBW 1768-1926), the fields that matter:

| Field | Meaning (the file's words) | FBW line |
| --- | --- | --- |
| `statusID` | section 2 | 1774-1790 |
| `boxTypeID`, `virtualTypeID` | box type as in 1.1; `virtualTypeID`, «Отображается только для поставок с "boxTypeID":0»: `0` Перенос остатков, `1` Обезличка, `4` QR-поставка, `5` Допринято, `6` Скан-приёмка | 1791-1807 |
| `createDate`, `supplyDate`, `factDate`, `updatedDate` | as in 1.1 | 1808-1822 |
| `warehouseID`, `warehouseName` | «склад, на который планируется поставка» | 1823-1828 |
| `actualWarehouseID`, `actualWarehouseName` | «склад, на который поставка была привезена»; the ID may be null | 1829-1835 |
| `transitWarehouseID`, `transitWarehouseName` | the transit warehouse; the ID may be null | 1836-1842 |
| `quantity` | «Добавлено в поставку/заказ, шт» | 1867-1869 |
| `acceptedQuantity` | «Принято, шт» (not nullable) | 1874-1877 |
| `readyForSaleQuantity` | «Поступило в продажу, шт» (not nullable) | 1870-1873 |
| `unloadingQuantity` | «Количество товара, находящегося на раскладке, шт» (not nullable) | 1878-1881 |
| `depersonalizedQuantity` | «Количество обезличенного товара, шт», nullable | 1882-1885 |
| `discrepancies` | «Расхождения между заявленным и фактическим количеством»; «Только при "statusID":5» | 1886-1891 |
| `rejectReason` | «Причина, по которой поставка не может быть принята», nullable | 1851-1854 |
| `acceptanceCost`, `paidAcceptanceCoefficient`, `storageCoef`, `deliveryCoef`, `supplierAssignName`, `isBoxOnPallet` | cost, coefficients, short name of the seller, piece-pallet flag | 1843-1866, 1892-1899 |

  The example (status 5, Коледино) shows `quantity: 10`, `acceptedQuantity: 10`, `unloadingQuantity: 10`, `readyForSaleQuantity: 0`
  (FBW 1900-1926): the file does not explain how the three counts relate (section 8).

#### 1.3 Goods of one supply: `GET /api/v1/supplies/{ID}/goods` (FBW 429-519)
- Query: `limit` default **100**, minimum 1, **maximum 1000** (FBW 454-461); `offset` default 0 (FBW 462-467); `isPreorderID` as in 1.2
  (FBW 468-476). Path `ID`: supply or order number (FBW 477-482). Answer: an array of `models.GoodInSupply` (FBW 483-491), **no total**.
- A 400 on this method is declared with content type `text/plain; charset=utf-8` while the schema is JSON (FBW 492-510): the wyo server
  must not assume the error body is JSON.
- Each element (`models.GoodInSupply`, FBW 1678-1741):

| Field | Meaning (the file's words) | FBW line |
| --- | --- | --- |
| `barcode` | «Баркод товара» | 1681-1683 |
| `vendorCode` | «Артикул продавца» | 1684-1686 |
| `nmID` | «Артикул WB» | 1687-1689 |
| `techSize` | «Размер товара, указанный продавцом» | 1703-1705 |
| `color` | colour, nullable | 1706-1709 |
| `quantity` | «Указано в поставке/заказе, шт» | 1714-1716 |
| `supplierBoxAmount` | «Указано в упаковке, шт», nullable | 1710-1713 |
| `acceptedQuantity` | «Принято, шт», nullable | 1721-1724 |
| `readyForSaleQuantity` | «Поступило в продажу, шт», nullable | 1717-1720 |
| `unloadingQuantity` | «Количество товара на раскладке, шт», nullable | 1725-1728 |
| `needKiz`, `tnved` | whether a marking code is needed; the customs code | 1690-1702 |

- **There is no `chrtId` (the size's own number) in the answer.** A product of the wyo server is one size, numbered by `chrtID`, and the
  card's `skus` are its barcodes (CODE `products.go` 63-64, ITEMS 2706-2711 «skus … Баркод товара»); so the answer is matched to a
  product by `barcode` (and `nmID` + `techSize` as a check). Whether one barcode can occur twice in one supply (once per box) is not
  documented; the plan sums the units by barcode.

#### 1.4 Boxes of a supply: `GET /api/v1/supplies/{ID}/package` (FBW 520-584)
`models.Box` (FBW 1628-1648): `packageCode`, `packageId`, `quantity` (total units in the pack), `barcodes[]` of `{barcode, quantity}` (FBW 1649-1657);
example FBW 2355-2362. Same limits as 1.1 (FBW 533-543). The list per product already comes from 1.3, so this method is **not needed** for
counting units on the way; it would only give units per box. Whether 1.3 already gives the units of a supply that has boxes: the text
says only «информацию о товарах в поставке» (FBW 440); not documented whether it differs from the sum of the boxes.

#### 1.5 Differences found at acceptance: `GET /api/supplies/v1/discrepancies/{supplyId}` (FBW 1139-1250)
Only for supplies already accepted: «Для поставок принятых не позднее года назад» (FBW 1162); a supply accepted earlier answers 403
«поставка принята больше года назад» (FBW 1231, 2193-2200). Per box: declared and actual quantity per barcode and `discrepancyType`
(`surplus`, `shortage`, `re-sorting`; FBW 1288-1336, 1164-1180). It helps with units that never arrive (shortage) but not with units on the
way; the plan does not need it for Stage 4. Limit 1 request a minute (FBW 1185-1187); token types personal and service only (FBW 1146-1148).

#### 1.6 Methods for forming a supply (not needed)
`POST /api/v1/acceptance/options` (FBW 66-140), `GET /api/v1/warehouses` (FBW 141-186) and `GET /api/v1/transit-tariffs` (FBW 187-231):
each description starts «Метод [временно отключён](/release-notes?id=570)» (FBW 79, 154, 198). The reason and the date are on the release
note, which the files do not contain (the site answers HTTP 498 to scripts, TOK 227); **not documented** whether and when they come back.
REP 2873-2879 uses the same release note to say that the warehouse ID «на данный момент» can only be `0` and the name `Склад WB РФ`; AN
6019-6026 gives the stock report's example warehouse as `warehouseId: -999999`, «Склад WB РФ». The plan
therefore does not rely on `GET /api/v1/warehouses` for the warehouse's name: the details (1.2) carry `warehouseName`.
`POST /api/v1/acceptance/options`: the body is a list of up to 5000 `{barcode, quantity}` (FBW 99-106, 2038-2049) and the answer says which
warehouses accept which box types for them (FBW 2068-2131); it is flagged `x-readonly-method: true` (FBW 71). The text does not say it
reserves a slot or changes anything (not documented in words) — the plan never calls it, since it is not needed.

### 2. The statuses

One list is given in three places with the same words: the filter (FBW 1665-1676), the list answer (FBW 1971-1987) and the details answer
(FBW 1774-1790). Number, official words, and what the files say about it:

| `statusID` | Official words | What the file says | Meaning for the plan (inference, not a sourced fact) |
| --- | --- | --- | --- |
| 1 | «Не запланировано» | the list calls such an entry «заказ», `supplyID` is `null`, only `preorderID` is set («незапланированная поставка», FBW 1950, 1953-1954; example FBW 295-303); the details call the count «Добавлено в поставку/заказ» (FBW 1869) | goods put into an order that has no date yet; not sent. Do **not** count (a decision for the maintainer: section 8, point 4) |
| 2 | «Запланировано» | has a planned shipping date `supplyDate` and a `supplyID` (example FBW 304-312) | planned, goods not yet handed over; probably not on the way. Whether to count: section 8, point 4 |
| 3 | «Отгрузка разрешена» | no description beyond the words | Wildberries has allowed the seller to bring the goods: the goods are being brought or are about to be. Count as on the way (inference) |
| 4 | «Идёт приёмка» | no description beyond the words | being accepted: partly accepted, partly not. Count only the part not yet accepted (section 8, point 2) |
| 5 | «Принято» | `discrepancies` is returned «Только при "statusID":5» (FBW 1888-1891); the discrepancy method works for supplies accepted within a year (FBW 1162) | accepted: do not count |
| 6 | «Отгружено на воротах» | the example of an answer shows `factDate` set (FBW 313-322), and `factDate` is «Дата фактической отгрузки» (FBW 1963-1966) | «shipped at the gates»: handed over at the warehouse gates, acceptance not finished (inference from the words). Count as on the way |

- **There is no «cancelled» status among the six**: the filter's own error lists only 1 to 6 (FBW 2311). How a cancelled or deleted supply
  looks (404 «не найдена», FBW 2379-2385, or a status, or a list entry that disappears) is **not documented**.
- The list of names that goes with the enum, `x-enum-varnames`, has seven names for six values: `NotPlanned, Planned, AllowUnload,
  Accepting, Accepted, Virtual, UnloadedOnGate` (FBW 1936-1943). The names map to 1-5, and `UnloadedOnGate` is the sixth value only if the
  seventh name `Virtual` is skipped; the file's own text gives 6 = «Отгружено на воротах» in all three places, so the wyo server takes
  the words, not the names. Watch the first real answer for a value not in 1 to 6.
- A virtual supply (`boxTypeID` 0) has `preorderID` 0 (FBW 1954) and a `virtualTypeID` (FBW 1791-1799: «Перенос остатков», «Обезличка»,
  «QR-поставка», «Допринято», «Скан-приёмка»). Whether the goods of a virtual supply are on the way: **not documented**; by the words
  («Перенос остатков» = a transfer of balances) they are not goods travelling to a warehouse. The plan ignores `boxTypeID` 0 until the
  maintainer says otherwise (section 8, point 5).
- **Partly accepted:** status 4 and the three counts (`acceptedQuantity` «Принято», `unloadingQuantity` «на раскладке»,
  `readyForSaleQuantity` «Поступило в продажу», FBW 1870-1881) show that acceptance goes in steps. **The files do not say at which
  step the units enter the stock number the wyo server reads** («Доступно» of the report of Wildberries' own warehouses, AN 6033, which
  is «доступное клиентам для добавления в корзину»): probably at `readyForSaleQuantity`, but not documented. Therefore the units of one
  supply not yet counted as available are `quantity` minus `readyForSaleQuantity` (a candidate formula, to be checked on the first real
  account against the stock report before and after an acceptance; section 8, point 2).

### 3. Limits, token category, read-only flag

Limits «на один профиль продавца» (per seller profile; FBW 246, 363, 443, 534), from the table in each method's description:

| Method | Personal, service, base-with-secret | Base token | FBW lines |
| --- | --- | --- | --- |
| `POST /api/v1/supplies` | 30 a minute, interval 2 s, burst 10 | 2 an hour, interval 30 min, burst 1 | 249-254 |
| `GET /api/v1/supplies/{ID}` | the same | the same | 366-371 |
| `GET /api/v1/supplies/{ID}/goods` | the same | the same | 446-451 |
| `GET /api/v1/supplies/{ID}/package` | the same | the same | 537-542 |
| `GET /api/supplies/v1/discrepancies/{supplyId}` | 1 a minute, interval 1 min, burst 1 (no type split) | not available (token types personal and service only) | 1185-1187, 1146-1148 |
| `POST /api/v1/acceptance/options` | 6 a minute, interval 10 s, burst 6 | 2 an hour, interval 30 min, burst 1 | 85-90 |
| `GET /api/v1/warehouses` | 6 a minute, interval 10 s, burst 6 | 1 every 12 h | 160-165 |
| `GET /api/v1/transit-tariffs` | 6 a minute, interval 10 s, burst 10 | 1 every 12 h | 204-209 |
| `GET/POST …/drafts…` (all six draft methods) | 30 a minute, interval 2 s, burst 10 | not available (personal and service only) | 609-611 and the same table in each |

- «Лимит» of the four read methods is a per-method limit; whether the four share one pool with each other (like the Marketplace category's
  shared pool, GEN 124-133) is **not documented**. The wyo server counts them as one pool of 30 a minute to be safe (inference).
- The rule «Один запрос с кодами ответов 4XX учитывается как 10 запросов» is written for the category «Маркетплейс» only (GEN 124-133, 154);
  for «Поставки» it is **not documented**.
- 429: «Слишком много запросов» (FBW 2566-2606: `title: too many requests`, `detail: limited by <id>`, content type `application/problem+json`;
  every method lists `'429'`). Headers, for every API (GEN 117-171): `X-Ratelimit-Remaining` (on every status except 429), and on 429
  `X-Ratelimit-Retry` (seconds until the next request is accepted), `X-Ratelimit-Limit`, `X-Ratelimit-Reset`. That `supplies-api` sends
  them is **not documented** (GEN says them «для всех методов»; no supplies method lists them in its own responses).
- Cost of one full reading (inference, from the limits): 1 list call per 1000 supplies, then 1 details call and at least 1 goods call per
  open supply. Reading only supplies with `statusIDs` 3, 4 and 6 (section 2) keeps it to a few calls; at 30 a minute, 20 open supplies
  cost 41 calls, about 1.5 minutes.
- **Read-only flag and category.** Every method of this file carries `x-readonly-method` and `x-category: supplies`: `true` for options,
  warehouses, transit, list of supplies, details, goods, package, list of drafts, items of a draft, discrepancies (FBW 71-72, 146-147,
  192-193, 237-238, 354-355, 434-435, 525-526, 589-593, 839-843, 1144-1145); `false` for create draft (FBW 701), delete draft (756),
  add items to a draft (933) and delete items of a draft (1041). The flag is not explained anywhere (TOK 148-152, 223): whether a
  «Только чтение» token (bit 30) opens a method flagged `true` is **not documented**; the wyo server's own instructions ask for «чтение и
  запись» (README step 5), so this does not bite today.
- **Token.** Tag texts say «токен для категории **Поставки**» (FBW 28, 41, 55); GEN's table of categories: «Поставки | Поставки FBW»
  (GEN 177, row «Поставки»); the bit is **10**, value 1024 («Доступ к категории **Поставки**», GEN 177, table «Значения бит»;
  TOK 186-197; CODE `token.go` 50 `{10, "supplies"}`). The six read methods have no `x-token-types` block, so by GEN 177 («Если блока с
  ключом в методе нет, вы можете использовать его с любым типом токена») any token type opens them (FBW 590-592 shows what a block looks
  like: only drafts and discrepancies have one, personal and service). A wrong category answers 403 `scope is not allowed for this
  resource` (FBW 2444-2453, 2556-2565), a wrong type 403 `base token is not allowed` (FBW 2454-2464).
- **Does wyo's current instruction ask for it? No.** `README.md` step 4 asks for six categories (Маркетплейс, Статистика, Контент,
  Аналитика, Финансы, Продвижение; README 257-275) and ends «Остальные категории не отмечайте»; `messages/ru.json` 536 repeats it; CODE
  `token.go` 118 checks the five optional categories (`categoryStatistics, categoryContent, categoryAnalytics, categoryFinance,
  categoryPromotion`) and `MissingCategories` does not hold «supplies». The code already knows bit 10 (`categoryBits`, `token.go` 38-55).
  So the plan must add «Поставки» as a seventh, optional category (instruction text, README, the card's note «без этой категории wyo
  не видит поставки на пути к складу Wildberries» and the replenishment's fallback), and the sellers' existing tokens will lack it until
  they make a new one (a token's categories cannot be changed after creation: not documented in the files read; check on the real account).
- wyo accepts only personal and test tokens (CODE `token.go` 34). The test token's use for these methods: not documented (no sandbox host).

### 4. How far back the list reaches

- List: «по умолчанию — последние 1000 поставок» (FBW 243). **How far back in time is not documented**; the file gives no maximum date range
  for `from`–`till` and says nothing about the oldest supply kept. Paging by `offset` beyond 1000 entries is allowed by the schema (no
  maximum for `offset`, FBW 265-270), so the whole list can be read by pages.
- Details and goods: no age limit is written. Only the discrepancy method has one: supplies «принятых не позднее года назад» (FBW 1162,
  2193-2200).
- The date filter takes plain dates, one of four kinds (FBW 1752-1764, 2315-2322). Whether `from` and `till` are inclusive, whether a
  filter with only `from`, or with several entries in `dates`, is allowed and how several entries combine (and / or) is **not documented**.
- For «units on the way» no date window is needed: filter by `statusIDs` 3, 4, 6 (and perhaps 2), read to the end. Whether a status filter
  without dates returns all (not only the latest 1000 of everything) is **not documented** — the first account checks it by comparing the
  filtered list with the unfiltered one.

### 5. Drafts, and the methods that WRITE

- A draft («черновик») is «пустой черновик поставки», created by `POST /api/supplies/v1/drafts` (FBW 716), then filled with barcodes and
  quantities (FBW 948, 1056). It has `draftId` (a UUID), `skuQuantity` («Количество баркодов»), `itemQuantity` («Количество единиц
  товара») and dates (FBW 1517-1546), and its own list (FBW 588-699) and list of items (FBW 838-931). **The files nowhere say a draft is a
  supply or becomes one**, and no method of this file turns a draft into a supply or a preorder. A draft has no `supplyID`, no
  `preorderID` and no status, and the supplies list (1.1) does not mention drafts: so a draft has no goods on the way. (Inference
  from the schemas; the link between a draft and a supply or a preorder is **not documented**.) The wyo server does not read drafts.
- Methods that WRITE (flag `x-readonly-method: false`; the plan must forbid the wyo server to call any of them, by a test that lists the
  paths it calls):
  - `POST /api/supplies/v1/drafts` — create a draft (FBW 700-751);
  - `DELETE /api/supplies/v1/drafts/{draftId}` — delete a draft (FBW 755-834);
  - `POST /api/supplies/v1/drafts/{draftId}/items` — add goods to a draft (FBW 932-1039);
  - `DELETE /api/supplies/v1/drafts/{draftId}/items` — delete goods from a draft (FBW 1040-1138).
- Not flagged as writing, but a POST: `POST /api/v1/supplies` (the list: body is only a filter, FBW 271-284) and `POST /api/v1/acceptance/options`
  (body is only a list of barcodes and quantities; the answer lists the available warehouses and box types, FBW 99-117, 2068-2131). Both
  carry `x-readonly-method: true` (FBW 237, 71), and the text of neither says it creates, reserves or changes anything. The list is
  needed; the options method is not (and is switched off, 1.6).
- The file contains no method that creates, changes or cancels a supply or an order; only drafts are written (the four above). Methods that
  would create a supply from a draft or change a supply's date are **not documented** in this file.

### 6. Does the stock the wyo server already reads include units on their way TO a Wildberries warehouse?

**No number of units on their way to a Wildberries warehouse is given by any stock method read so far.**
- The report of Wildberries' own warehouses `POST /api/analytics/v1/stocks-report/wb-warehouses` (AN 1443-1500, data refreshed once in
  30 minutes) gives per size and warehouse `quantity` («Количество товара на складе, доступное клиентам для добавления в корзину», AN 6033),
  `inWayToClient` («В пути к клиенту», AN 6036-6040) and `inWayFromClient` («В пути от клиента», AN 6041-6045) (schema AN 5993-6056).
  The wyo server reads exactly these three (CODE `stock.go` 80-135: `Available`, `ToBuyers`, `FromBuyers`; STK W§4.1).
  «В пути к клиенту» is goods going to a **buyer**, «от клиента» goods coming back from a buyer; neither is a supply from the seller.
- The older report `GET /api/v1/warehouse_remains` (REP 688-790; STK W§4) has rows named «В пути до получателей» (to the buyers), «В пути
  возвраты на склад WB» (returns on the way back to a Wildberries warehouse), «Всего находится на складах» (REP 772-776) and the
  warehouses. «В пути возвраты на склад WB» is goods the **buyers** sent back, not the seller's supply. No row is «в пути на склад» for the
  seller's own supply.
- The sales-funnel fields `toClientCount`, `fromClientCount`, `stockCount` (AN 4335-4336, 4527-4532, 5070-5075) are the same three kinds
  (in stock, to the buyer, from the buyer).
- A text search of AN and REP for «поставк» found only the supply number in the realisation report (REP 1426-1430, 2377-2380, 2479-2482,
  2885, 3627: invoices and contracts) and nothing about stock on the way to the seller's warehouse.
- Therefore the units of the seller's supplies that Wildberries has not put into «Доступно» must come from the supplies methods (1.1-1.3)
  and are not double-counted in the stock report **provided** the units enter «Доступно» only when Wildberries puts them in sale
  (section 2, last point; not documented).
- Whether the units of a partly accepted supply that already entered «Доступно» are subtracted from `quantity` of the supply is not
  documented: the details give `quantity` and three counts side by side (FBW 1867-1881) and no rule.

### 7. Other things the plan must know

- **Where the units will be:** the details give the warehouse the supply is planned for (`warehouseID`, `warehouseName`, FBW 1823-1828), the one
  it was brought to (`actualWarehouseID`, FBW 1829-1835) and the transit warehouse, if any (FBW 1836-1842). A supply through a transit warehouse
  (`transitWarehouseID` not null; tariffs in `GET /api/v1/transit-tariffs`, FBW 187-231, switched off) is first taken to the transit warehouse
  and then moved to the destination; whether the goods are «on the way» during the move and which of the two warehouses is meant by the
  stock report's `warehouseId` afterwards: **not documented**. The stock report names the warehouse of each row (CODE `stock.go` 110-135); if
  the replenishment shows stock per warehouse, a supply is joined by `warehouseID`; the plan may also show the units only per product
  (all warehouses together).
- **Box types** (`boxTypeID`): boxes 1 and 2, monopallets 5, super-safe 6, virtual 0 (FBW 1800-1807, 1988-1994); `isBoxOnPallet` only with
  2 (FBW 1892-1899). The goods list is by barcode regardless of the pack (FBW 1678-1741); a supply made of monopallets giving goods per
  barcode: the text does not say it does not.
- **A supply of an order** (`supplyID` null, status 1) is read only with `isPreorderID=true` (FBW 380-388, 468-476); the order's goods are the
  planned ones.
- **Units are in pieces** («шт», FBW 1869, 1873, 1877, 1881, 1716, 1724); the barcode of the goods is the same barcode as the card's
  size `skus` (ITEMS 2706-2711, matching by barcode; the file does not say the two are the same value; confirm on the first account).
- **Empty answers:** none of the read methods declares a 204; `POST /api/v1/supplies` always answers an array (FBW 286-293);
  an empty list is `[]` (not documented; the stock report answers 204 «Нет данных», AN, and the wyo server handles it, CODE `stock.go` 120).
- **The host and the wyo server's rules:** the host `supplies-api.wildberries.ru` is a new one for the wyo server: it is added to the adapter's
  declared hosts, and the fake Wildberries (`cmd/wyofakes`) must answer the three read methods with made-up supplies (rule R4/R3: no real
  call in a test). The generated code for `07-orders-fbw.yaml` does not exist yet (only the listed packages in `api/wildberries/README.md`
  are generated).
- Dates carry the Moscow offset in the examples (`+03:00`, FBW 298, 1904); the type is a plain string (FBW 1956-1958), not `date-time`: the
  wyo server reads them as RFC 3339 and treats a failure as a refusal to show, not as an error that stops the whole reading.

### 8. Not documented (to be checked on the first real account)

1. **The step at which the units of a supply enter «Доступно»** of the stock report (at `acceptedQuantity`, `unloadingQuantity` or
   `readyForSaleQuantity`), and what `acceptedQuantity` > `readyForSaleQuantity` means (units accepted but on «раскладке»). Check: read the
   stock report and the supply's details before and after an acceptance. Until then the candidate formula for the units not yet in
   «Доступно» is `quantity` − `readyForSaleQuantity`, and the plan writes it as such with the check named.
2. **What `quantity` is after a partial acceptance**: whether units that never arrive (shortage, FBW 1175-1180) stay in `quantity`
   forever; whether a supply in status 5 can still have `quantity` > `readyForSaleQuantity` (so the plan counts only statuses 3, 4, 6 and
   the units not yet ready, and caps the age).
3. **The meaning of statuses 3 and 6** beyond the words «Отгрузка разрешена» and «Отгружено на воротах», and of 6 against 5; **whether a
   status can go backwards** (e.g. 6 to 3); **whether a cancelled or deleted supply** has a status, disappears from the list or answers 404
   (FBW 2379-2385); **how long a supply that was never delivered stays at status 2 or 3** (a rule to stop counting stale supplies, such as
   a maximum age, is the maintainer's decision).
4. **Whether to count status 1 and 2**: the files do not say whether the goods of an unplanned order (status 1, FBW 1950-1954) or of a
   planned supply (2) have left the seller. Proposal for the maintainer: count 3, 4 and 6, and show 1 and 2 separately as «запланировано».
5. **Virtual supplies** (`boxTypeID` 0, `virtualTypeID` 0, 1, 4, 5, 6, FBW 1791-1799): whether their units are goods on the way; the plan
   ignores them until checked.
6. **How far back the list reaches** (FBW 243 gives only «последние 1000»), the sort order, whether `offset` goes past 1000, the combination of
   several `dates` entries and `statusIDs`, whether `from` and `till` are inclusive, and whether a status filter alone works on the whole history
   (section 4).
7. **Whether the four read methods share one limit pool**, whether 4XX counts as 10 requests, and whether `supplies-api` sends
   `X-Ratelimit-*` headers (section 3).
8. **Whether a «Только чтение» token opens methods flagged `x-readonly-method: true`**, and whether the category «Поставки» can be added to
   an existing token (TOK 223).
9. **The reason, the date and the end of the «временно отключён» state** of options, warehouses and transit (FBW 79, 154, 198; release note 570,
   not in the files), and whether the list/details/goods methods are affected next.
10. **Barcode against `chrtId`**: whether the barcode in the goods answer is always one of the card size's `skus`; whether a barcode can occur
    twice in one supply; whether goods in the answer can have a barcode that no card of the seller has any more (a card in the trash).
11. **Transit supplies** (`transitWarehouseID`): where the units are while on the way and which warehouse the stock report shows them at
    afterwards.
12. **Drafts**: whether a draft ever becomes a supply or an order; the files give no link.
13. **The empty answer** of the list (`[]` or 204) and the exact error body of a 400 on the goods method (declared `text/plain`, FBW 495).
14. **Whether a test token can read these methods** (no sandbox host for supplies in GEN 232-259).
15. **That the machine reading of `createDate` and the other dates** (strings without a declared format, FBW 1956-1970) always carries the
    offset, as the examples do.

## Part O — Ozon: supplies on their way to its warehouses (read 2026-12-03)

Scope: what the wyo server needs for Stage 4 (replenishment): to count the units a seller has already sent to Ozon's warehouses (FBO) and that
Ozon has not yet put into the stock number the wyo server reads, by reading Ozon's supply orders («заявки на поставку») or by using a stock method
that already gives them. Only reading is in scope: nothing was called at Ozon, no page of `ozon.ru` was fetched, no file of the repository was
changed. «Not documented» means the files read do not say it; each such gap is listed in section 8 and becomes a check on the first real account.

### Sources and how they are cited

| Cite | Source | Read |
| ---- | ------ | ---- |
| **[JSON]** | `api/ozon/seller-api.json` (Ozon's own file, `info.version` 2.1, saved by the maintainer 2026-12-02, SHA-256 `3ef3bedb5cf57c5a89caf52bcf6d08cc62a4074ba28ce89ef3ddc059bcb14ba2`, see `api/ozon/README.md`). A fact is written as method path plus JSON place. Way to find a method: `jq '.paths["/v3/supply-order/list"]' api/ozon/seller-api.json`; a schema: `jq '.components.schemas["v3SupplyOrderListRequest"]'`. Tag texts: `.tags[] \| select(.name=="Process")` («Порядок работы с методами»), `Limits`, `News` (Ozon's dated list of changes). The file has **no** `/v2/supply-order/list` and **no** `/v2/supply-order/get`; the current methods are `/v3/…`. | 2026-12-03 |
| **[ROLES]** | `docs/marketplaces/Ozon - Маппинг ролей и методов Seller API – Ozon for dev.pdf` (24 pages, Ozon's table dated 15 August 2024). No PDF tool exists on this machine; the text was pulled out of the PDF's own text streams with a small Python script (a method path is cut into short pieces at the end of a line inside a table cell; they were put back together by hand). Page numbers are the PDF's own. | 2026-12-03 |
| **[RES]** | `.agents/research/marketplaces-stock-official-documents-check-2026-11-21.md` part O (sections 5.2 and 5.3, and «General limits»); `.agents/research/ozon-official-seller-api-check-2026-11-18.md`; the plan `.agents/plans/wyo-stock-products-and-stock-read-from-the-marketplaces-stock-page-that-only-shows-wildberries-product-names.md`, section C; the code `internal/marketplace/ozon/stock.go`; the generator list `api/codegen/ozon.cfg.yaml`. | 2026-12-03 |

What the wyo server has today [RES, code]: it reads Ozon's own (FBO) warehouses with `/v1/product/info/stocks-by-warehouse/fbo` only (`present` «Общее количество
товара на складе», `reserved` «Количество зарезервированных товаров на складе», one row per SKU and warehouse; `internal/marketplace/ozon/stock.go`,
`OwnStock`). None of the supply-order methods and not `/v1/analytics/stocks` is in the generator's list `include-operation-ids`
(`api/codegen/ozon.cfg.yaml`), so none exists in `internal/marketplace/ozon/ozonapi/` yet.

**Answer in two lines.** (1) Yes: a stock method that Ozon already offers gives units on the way: `/v1/analytics/stocks` has, per SKU and per warehouse
(and cluster), `transit_stock_count` «Количество единиц товара в поставках в пути», `requested_stock_count` «Количество единиц товара в заявках на
поставку» and `inbound_replenishment` «Количество товаров в перемещении». What exactly each of them counts (which supply states) is not documented, so the
exact figures need a check on a real account. (2) The supply orders themselves can be read with three read-only methods (`/v3/supply-order/list` →
`/v3/supply-order/get` → `/v1/supply-order/bundle`), which give the planned quantity per SKU in a supply; the accepted quantity is only in the acts
(`/v1/supply-order/act/product/get`, a beta method).

---

### 1. The methods that list the seller's supply orders and what is in them

All are `post`, JSON, with the headers `Client-Id` and `Api-Key` (`#/components/parameters/Client-Id`, `Api-Key`). Every method of this part only reads
(the ones that write are in section 5).

The path from nothing to «units per SKU in each supply»: `/v3/supply-order/list` (the numbers of the orders) → `/v3/supply-order/get` (each order: its
state, its supplies and each supply's `bundle_id`) → `/v1/supply-order/bundle` (the products of a supply by `bundle_id`). Ozon's own list of the same steps:
tag `Process`, «Схема FBO → Получите информацию о заявках на поставку»: «1. /v3/supply-order/list — получите список заявок на поставку. 2.
/v1/supply-order/status/counter — получите статус заявки и количество поставок в этом статусе. 3. /v3/supply-order/get — получите информацию по заявке. 4.
/v1/supply-order/bundle — получите состав поставки или заявки на поставку.» «Для поставки на фулфилмент Ozon нужна заявка. В ней указано, какие товары и в
каком количестве вы привезёте.»

#### 1.1 List the orders: `POST /v3/supply-order/list` (`SupplyOrderList`, tag `FBO`, summary «Список заявок на поставку на склад Ozon»)
- Description: «Учитываются заявки с поставкой на конкретный склад и через виртуальный распределительный центр (вРЦ). Вы можете отправить не больше 1800 запросов в
  час.» (`post.description`.)
- Request `v3SupplyOrderListRequest` (required: `filter`, `limit`, `sort_by`):
  - `filter` (`SupplyOrderListRequestFilter`, required `states`):
    - `states[]` — the states to return (the eleven states of section 2; **`filter.states` is required**, so one request names the states wanted; whether an empty list means «all» is not documented);
    - `dropoff_warehouse_ids[]` (int64) — «Идентификаторы пунктов отгрузки»;
    - `order_number_search` (string, `minLength 3`) — «Номер заявки на поставку»;
    - `timeslot_from_range` {`from`, `to` (date-time), `timeslot_filter_type`: `BY_LOCAL_TIME` «по локальному времени пункта отгрузки» / `BY_UTC_TIME` «по времени в UTC»} — «Фильтр по таймслоту».
    **There is no filter by the creation date or by the date the state was updated** (those two only sort).
  - `limit` — «Количество значений на странице», integer, `minimum 1`, **`maximum 100`**.
  - `last_id` (string) — «Идентификатор последнего значения на странице. При первом запросе оставьте это поле пустым. Чтобы получить следующие значения, укажите `last_id` из ответа предыдущего запроса.»
  - `sort_by` (required): `ORDER_CREATION` «по дате создания заявки», `ORDER_STATE_UPDATED_AT` «по обновлению статуса заявки», `TIMESLOT_FROM_UTC` «по таймслоту в UTC», `TIMESLOT_FROM_LOCAL` «по таймслоту в локальном времени». `sort_dir`: `ASC` / `DESC`.
- Response `v3SupplyOrderListResponse`: only `order_ids[]` (int64, «Идентификаторы заявок на поставку») and `last_id` (string). **No `has_next`**: how the end of the list is
  recognised (an empty `order_ids`, or a `last_id` that does not change) is not documented.

#### 1.2 One order, with its supplies: `POST /v3/supply-order/get` (`SupplyOrderGet`, tag `FBO`, «Информация о заявке на поставку»)
- Description: the same two sentences as 1.1, **«не больше 1800 запросов в час»**.
- Request `v3SupplyOrderGetRequest` (required `order_ids`): `order_ids[]` (int64), **`maxItems 50`**.
- Response `v3SupplyOrderGetResponse` → `orders[]` (`SupplyOrderGetResponseOrder`):
  - `order_id` (int64) «Идентификатор заявки на поставку»; `order_number` (string) «Номер заявки на поставку»;
  - `state` (`OrderOrderStateEnum`) «Статус заявки на поставку» — the twelve words of section 2;
  - `created_date` «Дата создания заявки на поставку»; `state_updated_date` «Дата обновления статуса заявки на поставку» (both date-time);
  - `data_filling_deadline_utc` «Время в секундах, оставшееся на заполнение данных по поставке. Только для заявок с вРЦ.» (typed date-time although the words say seconds);
  - `dropoff_warehouse` {`warehouse_id`, `name`, `address`} «Информация о пункте отгрузки»;
  - `timeslot` {`timeslot` {`from`, `to`} «Интервал поставки по местному времени», `timezone_info` {`iana_name`, `offset` «Смещение часового пояса от UTC-0 в секундах»}};
  - `order_tags` (`OrderOrderTags`): `is_econom`, `is_pickup`, `is_quant`, `is_super_fbo`, `is_virtual` («`true`, если заявка на поставку виртуальная»), `original_supply_id`, `product_super_fbo`, `seller_warehouse_id`;
  - **`supplies[]`** (`OrderSupply`) «Информация о поставках»: `supply_id` (int64) «Идентификатор поставки»; **`bundle_id`** (string) «Идентификатор состава поставки»;
    **`state`** (`OrderSupplyStateEnum`, the same twelve words as the order's); `is_crossdock` «`true`, если поставка кросс-докинг»; `macrolocal_cluster_id` «Идентификатор кластера размещения»;
    `storage_warehouse` (`SupplyStorageWarehouse`: `warehouse_id` «Идентификатор склада хранения», `name`, `address`, `arrival_date` — deprecated, «Дата прибытия на склад хранения») with the words «Склад хранения для поставок с типом `DIRECT`»;
    `supply_tags` (`SupplySupplyTags`: `freeze_stock_for_marking`, `is_ettn_required`, `is_evsd_required`, `is_jewelry`, `is_marking_possible`, `is_marking_required`, `is_utd`).
- **There is no quantity anywhere in this response**; the quantity is in the bundle (1.3).

#### 1.3 The products of a supply: `POST /v1/supply-order/bundle` (`SupplyOrderBundle`, tag `FBO`, «Состав поставки или заявки на поставку»)
- Description: «Используйте метод, чтобы получить товарный состав поставки или черновика заявки на поставку. Одним вызовом метода можно получить состав одной поставки или
  черновика заявки.» (but the request takes a list of up to 100 bundle ids, see below; what happens with more than one is not documented). No own limit is written.
- Request `v1GetSupplyOrderBundleRequest` (required `bundle_ids`, `limit`): `bundle_ids[]` (string, `minItems 1`, `maxItems 100`) «Идентификаторы товарного состава поставки.
  Можно получить в методе /v3/supply-order/get»; `limit` (int32, `minimum 1`, **`maximum 100`**) «Количество товаров на странице»; `last_id` «Идентификатор последнего значения SKU на странице»;
  `is_asc`; `query` (search by name, article or SKU); `sort_field` (`SKU`, `NAME`, `QUANTITY`, `TOTAL_VOLUME_IN_LITRES`); `item_tags_calculation` {`dropoff_warehouse_id`, `storage_warehouse_ids[]` (≤ 25)} (both required inside it) «Список складов для расчёта товарных тегов».
- Response `v1GetSupplyOrderBundleResponse`: `items[]`, `total_count` «Количество товаров в заявке», **`has_next`** («`true`… сделайте повторный запрос с другим значением `last_id`»), `last_id`.
  Per item: **`sku`** (int64) «Идентификатор товара в системе Ozon — SKU»; **`offer_id`** «Идентификатор товара в системе продавца — артикул»; `contractor_item_code` (same words);
  **`barcode`** «Штрихкод товара»; `product_id`; `name`; **`quantity`** (int32) «Количество товара»; `quant` «Количество товаров в одной упаковке»; `is_quant_editable`;
  `shipment_type` (`BUNDLE_ITEM_SHIPMENT_TYPE_GENERAL` «обычный товар», `…_BOX` «коробка», `…_PALLET` «палета»); `volume_in_litres`, `total_volume_in_litres`; `sfbo_attribute`; `tags[]`; `placement_zone`; `icon_path`.
- **`quantity` is the quantity of the bundle (the quantity the seller put in the supply). There is no «accepted» quantity here.** Whether `quantity` counts pieces or packages when
  `shipment_type` is a box or a pallet (and `quant` is then the pieces in one package): **not documented**.
- The bundle method also takes a **draft's** bundle («…или черновика заявки на поставку»). A draft is not a supply order and does not appear in `/v3/supply-order/list` (see 7).

#### 1.4 Other reading methods that matter
- **`POST /v1/supply-order/details`** (`SupplyOrderAPI_SupplyOrderDetails`, «Получить подробную информацию о заявке на поставку», no description text): request `order_id` (int64) — **one** order per call; the response has the order's `state`, `supplies[]` with `supply_id`, **`supply_state`**, `is_crossdock`, `macrolocal_cluster_id`, `storage_warehouse`, `content.bundle_id`, `overdue_reason`, `cancellation_allowability`, `timeslot`, `vehicle`, `dropoff_warehouse_id`. Everything wyo would need is also in `/v3/supply-order/get`, with fifty orders per call, so this one adds nothing for counting units.
  Its `supply_state` enum has `ACCEPTED_AT_STORAGE_WAREHOUSE` «принята на складе хранения» where the others have `ACCEPTANCE_AT_STORAGE_WAREHOUSE` «приёмка на складе» (see 2).
- **`POST /v1/supply-order/status/counter`** (`SupplyOrderAPI_SupplyOrderStatusCounter`, «Количество заявок по статусам», **no request body**): response `items[]` {`order_state`, `count` «Количество заявок в статусе»}.
  A cheap «is there anything in this state?» question: `order_state` has ten values with the prefix `ORDER_STATE_` (`…_DATA_FILLING`, `…_READY_TO_SUPPLY`, `…_ACCEPTED_AT_SUPPLY_WAREHOUSE`, `…_IN_TRANSIT`, `…_ACCEPTANCE_AT_STORAGE_WAREHOUSE`, `…_REPORTS_CONFIRMATION_AWAITING`, `…_REPORT_REJECTED`, `…_COMPLETED`, `…_REJECTED_AT_SUPPLY_WAREHOUSE`, `…_CANCELLED`) and `ORDER_STATE_UNSPECIFIED`; **`OVERDUE` is not in it**.
- **The acts (beta, added 11 August 2026, News):** `POST /v1/supply-order/act/summary/get` (`SupplyOrderActSummaryGet`; request `order_id`) and `POST /v1/supply-order/act/product/get` (`SupplyOrderActProductGet`; request `supply_id`), tag `SupplyOrderAPI` «Работа с актами FBO»; no description, no limit.
  Per act and product (`supply_acts[].items[]`): `declared_quantity` «Количество заявленного товара в акте», `approved_quantity` «Количество согласованного товара в акте», **`fact_quantity` «Количество принятого товара»**, `sku_info` {`sku`, `offer_id`, `barcode`, `name`, …}. The summary has the same three quantities per act (`summary.declared_quantity`, `approved_quantity`, `fact_quantity`) plus `sku_quantity` «Общее количество товаров» and `unidentified_quantity` «Количество неопознанных излишков», and the act's `act_state` (`AWAITING_APPROVAL_BY_SELLER`, `REJECT_BY_SELLER`, `AGREEMENT_WITH_SELLER`, `ACCEPTED`) and `type` (`ACCEPTANCE` «акт приёмки», `DEFECT` «акт о браке», `SURPLUS` «акт об излишках», `SHORTCOMING` «акт о недостаче»).
  These are the **only** places in the file that give an accepted quantity per product. **Whether an act exists before the supply reaches the final warehouse, and when `fact_quantity` is filled: not documented.**
  The two other act methods, `/v1/supply-order/act/accept` and `…/accept/status`, write (section 5).
- **`POST /v1/supply-order/shipment-plan-compliance/get`** (beta): the seller's shipment-plan fulfilment percentage and restrictions; not units on the way. Not needed.
- Place names for a plan that wants to show them: `/v1/cluster/list` (`SupplyDraftAPI_DraftClusterList`, `cluster_type` required: `CLUSTER_TYPE_OZON` «кластер в России» / `CLUSTER_TYPE_CIS`; answer `clusters[]` {`id`, `macrolocal_cluster_id`, `name`, `type`, `logistic_clusters[].warehouses[]` {`warehouse_id`, `name`, `type`}}) and `/v2/cluster/list` (`DraftClusterList`, no request fields; `result[]` {`macrolocal_cluster_id`, `data.macrolocal_cluster.name`, `data.fulfillments[]` {`warehouse_id`, `name`}}); both read only, no own limit written. `supplies[].macrolocal_cluster_id` of `/v3/supply-order/get` is the key to `macrolocal_cluster_id`.

---

### 2. The states, in Ozon's own words

The same eleven states are written in four places, with small differences (the places are named after each row):

| State (`enum`) | Ozon's words (`description` of `OrderOrderStateEnum`, `OrderSupplyStateEnum`, `SupplyOrderListRequestFilterStateEnum`) |
| --- | --- |
| `UNSPECIFIED` | «не определён» (in the answers only; not a filter value) |
| `DATA_FILLING` | «заполнение данных» |
| `READY_TO_SUPPLY` | «готова к отгрузке» |
| `ACCEPTED_AT_SUPPLY_WAREHOUSE` | «принята на точке отгрузки» |
| `IN_TRANSIT` | «в пути» |
| `ACCEPTANCE_AT_STORAGE_WAREHOUSE` | «приёмка на складе» |
| `REPORTS_CONFIRMATION_AWAITING` | «согласование актов» |
| `REPORT_REJECTED` | «спор» |
| `COMPLETED` | «завершена» |
| `REJECTED_AT_SUPPLY_WAREHOUSE` | «отказано в приёмке» |
| `CANCELLED` | «отменена» |
| `OVERDUE` | «просрочена» |

Differences between the places: `/v1/supply-order/details` `supplies[].supply_state` writes `ACCEPTED_AT_STORAGE_WAREHOUSE` «принята на складе хранения» instead of
`ACCEPTANCE_AT_STORAGE_WAREHOUSE`, and spells «отказано в приемке» for the order's `state`; `/v1/supply-order/status/counter` has no `OVERDUE` and prefixes every value with `ORDER_STATE_`.
The wyo server must read the state as a string it does not trust to be in the list (an unknown value must be kept and shown, never dropped).

**Ozon gives no definition of any state beyond these words, and no statement of which states mean that the goods are or are not in the stock numbers.** Everything in the next table is
the wyo plan's **inference** from the words, to be confirmed on a real account:

| Meaning for the plan | States (inference) |
| --- | --- |
| Not yet sent: the request exists, the seller is still filling it | `DATA_FILLING` |
| On the way, not accepted by Ozon | `READY_TO_SUPPLY`, `ACCEPTED_AT_SUPPLY_WAREHOUSE`, `IN_TRANSIT` |
| Being accepted at the storage warehouse | `ACCEPTANCE_AT_STORAGE_WAREHOUSE`, and probably `REPORTS_CONFIRMATION_AWAITING` / `REPORT_REJECTED` (the acts are being agreed, a dispute) |
| Accepted (in the stock numbers) | `COMPLETED` |
| Will never arrive | `CANCELLED`, `REJECTED_AT_SUPPLY_WAREHOUSE`; and `OVERDUE` («просрочена» — the reason is in `/v1/supply-order/details` `supplies[].overdue_reason`: `ORDER_TIMESLOT_EXPIRED` «поставка не доставлена в указанный таймслот», `ORDER_TIMESLOT_NOT_SELECTED` «таймслот не указан вовремя», `NOT_READY_FOR_PICKUP`, `PICKUP_FAILED`; whether an overdue supply can still be delivered: not documented) |

- **An order has one state and each supply inside it has its own** (`orders[].state` and `orders[].supplies[].state`): the units of a state must be counted by the **supply's** state, with the units of the supply's bundle.
  How the order's state follows its supplies' states: not documented.
- **Whether a partly accepted supply's accepted units already show in the stock the wyo server reads: not documented.** Nothing in the file says when in the life of a supply (at `ACCEPTANCE_AT_STORAGE_WAREHOUSE`,
  at the signed act, at `COMPLETED`) the units go into `present` of `/v1/product/info/stocks-by-warehouse/fbo` or into `available_stock_count` of `/v1/analytics/stocks`. The accepted quantity of a supply is only in the acts (1.4).
  Counting «units of supplies that are not `COMPLETED`» can therefore count a unit twice during the acceptance (once as «on the way», once in the stock); this is the main thing to check.

---

### 3. Does a stock method already give the units on the way?

Yes, in `/v1/analytics/stocks`; partly in `/v2/analytics/stock_on_warehouses`. Not in `/v4/product/info/stocks` and not in `/v1/product/info/stocks-by-warehouse/fbo` (no such field in their schemas).

#### 3.1 `POST /v1/analytics/stocks` (`AnalyticsAPI_AnalyticsStocks`, tag `AnalyticsAPI`; already read in [RES] 5.3)
- Description: «Используйте метод, чтобы получить аналитику по остаткам товаров на складах в реальном времени. Метод соответствует разделу FBO → Управление остатками в личном кабинете.
  В запросе используйте только одно из полей: `cluster_ids` или `macrolocal_cluster_ids`, иначе вернётся ошибка.» News 22 July 2026: «С 17 августа 2026 года метод возвращает информацию об остатках в реальном времени.» (the date has passed on the day read).
  Tag `Process`, «Остатки»: «v1/analytics/stocks — получите отчёт по остаткам на складах Ozon, чтобы планировать поставки товаров.» (So Ozon itself names this method for planning supplies.)
- Request `v1AnalyticsStocksRequest`: **`skus[]` required** («Фильтр по идентификаторам товаров в системе Ozon — SKU», `maximum 100`), and filters `cluster_ids[]` or `macrolocal_cluster_ids[]` (one of the two), `warehouse_ids[]`, `item_tags[]`, `placement_zone[]`, `turnover_grades[]`, `unmarked_stocks_only`. **No `limit`, no cursor**: one answer per request.
- Response `v1AnalyticsStocksResponse` → `items[]`, one per SKU **and warehouse** (and cluster), with these fields (Ozon's words):
  - `transit_stock_count` — «Количество единиц товара в поставках в пути.»
  - `requested_stock_count` — «Количество единиц товара в заявках на поставку.»
  - `inbound_replenishment` — «Количество товаров в перемещении.» (added 11 September 2026, News)
  - `available_stock_count` — «Количество товаров, которые доступны к продаже. Соответствует столбцу «Доступно к продаже».»
  - `valid_stock_count` — «Количество товаров, которые готовятся к продаже. Соответствует столбцу «Готовим к продаже».»
  - `ads` — «Среднесуточное количество проданных единиц товара за последние 28 дней по всем кластерам.»; `ads_cluster` — the same «в кластере».
  - `idc` — «Количество дней, на которое хватит остатка товара с учётом среднесуточных продаж за 28 дней по всем кластерам.»; `idc_cluster` — «в кластере».
  - `days_without_sales`, `days_without_sales_cluster`; `turnover_grade`, `turnover_grade_cluster` (`DEFICIT` «Остатков товара хватит до 28 дней», `POPULAR` 28–56, `ACTUAL` 56–120, `SURPLUS` «более чем на 120 дней», `NO_SALES`, `COLLECTING_DATA` «…собираем данные в течение 60 дней после поставки», `WAITING_FOR_SUPPLY` «ожидаем поставки. На складе нет остатков, доступных к продаже», and the `WAS_…` ones);
  - the others: `outbound_pending_delivery`, `outbound_returns_*`, `return_from_customer_stock_count`, `return_to_seller_stock_count`, `excess_stock_count`, `expiring_stock_count`, `stock_defect_stock_count`, `transit_defect_stock_count`, `stock_not_being_sold`, `other_stock_count`, `waiting_docs_stock_count`, `waiting_docs_to_export_stock_count`;
  - keys: `sku`, `offer_id`, `name`, `warehouse_id`, `warehouse_name`, `cluster_id`, `cluster_name`, `macrolocal_cluster_id`.
- **Not documented:** which supply states `transit_stock_count` and `requested_stock_count` count; whether they are in `available_stock_count`/`valid_stock_count` too (the words say they are separate counters of the same stock page, but sums are not stated); whether `requested_stock_count` includes drafts or only created supplies; whether the figures are of the warehouse where the supply is going or of the whole cluster; whether `inbound_replenishment` («в перемещении») is goods moving between Ozon's warehouses (the older method's words, 3.2, use «в перемещении по складам Ozon» for the same idea) and not seller supplies.
  A SKU with no stock at all and nothing on the way: whether a row exists: not documented (a request is by `skus`, so the wyo server knows which SKUs it asked for).

#### 3.2 `POST /v2/analytics/stock_on_warehouses` (`AnalyticsAPI_AnalyticsGetStockOnWarehousesV2`)
- Description: «В будущем метод будет отключён. Переключитесь на /v1/analytics/stocks. … Метод для получения отчёта по остаткам и товарам в перемещении по складам Ozon. Отличается от отчёта в
  разделе Аналитика → Отчёты → Отчёт по остаткам и товарам в пути на склады Ozon в личном кабинете.» (no date for the switch-off).
- Request `analyticsStockOnWarehouseRequest`: `limit` required (int64, «По умолчанию — 100»; maximum not written), `offset`, `warehouse_type` (`ALL`, `EXPRESS_DARK_STORE`, `NOT_EXPRESS_DARK_STORE`).
- Response `result.rows[]`: `sku`, `item_code` (the seller's article), `item_name`, `warehouse_name`, `free_to_sell_amount` «Количество товара, доступное к продаже на Ozon», **`promised_amount` «Количество товара, указанное в подтверждённых будущих поставках»**, `reserved_amount` «Количество товара, зарезервированное для покупки, возврата и перевозки между складами».
- `promised_amount` is the field that reads most like «units still to come», but «подтверждённых будущих поставках» is not defined (which states are «confirmed»), and the method is announced for removal. Do not build on it. Own limit: none written.

#### 3.3 `POST /v1/analytics/turnover/stocks` (`AnalyticsAPI_StocksTurnover`, tag `AnalyticsAPI`, «Оборачиваемость товара»)
- Description: «Используйте метод, чтобы узнать оборачиваемость товара и количество дней, на которое хватит текущего остатка. Метод соответствует разделу FBO -> Управление остатками в личном кабинете (`https://seller.ozon.ru/app/supply/stocks-management`).
  **Вы можете делать не больше 1 запроса в минуту по одному кабинету `Client-Id`.** Если вы запрашиваете список товаров по `sku`, параметры `limit` и `offset` необязательны.»
- Request `v1AnalyticsTurnoverStocksRequest` (no required field): `sku[]` (int64, no maximum written), `limit` (int32, `minimum 1`, **`maximum 1000`**), `offset`.
- Response `items[]` (one per SKU; **no warehouse or cluster in the row**): `sku`, `offer_id`, `name`; **`current_stock`** (int64) «Остаток товара, шт.»; **`ads`** «Среднесуточное количество проданных единиц товара за последние 60 дней.»;
  **`idc`** «На сколько дней хватит остатка товара с учётом среднесуточных продаж.»; `turnover` «Фактическая оборачиваемость в днях.»; `idc_grade` «Уровень остатка товара» and `turnover_grade` «Уровень оборачиваемости» (`GRADES_NONE` «ожидаются поставки», `GRADES_NOSALES` «нет продаж», `GRADES_GREEN` «зелёный, «хороший»», `GRADES_YELLOW` «жёлтый, «средний»», `GRADES_RED` «красный, «плохой»», `GRADES_CRITICAL` «критический»).
- The two methods do not use the same window: `ads` of `/v1/analytics/stocks` is 28 days, `ads` of `/v1/analytics/turnover/stocks` is 60 days. They also carry a different cabinet address in their descriptions (`/app/fbo-stocks/stocks-management/` and `/app/supply/stocks-management`). Ozon does not say why or which one is the cabinet's «Управление остатками» today.
- **Not documented:** which stock `current_stock` and `idc` are made of (only what lies in Ozon's warehouses, or also the goods on the way); the period the sales are taken for `idc`; how a SKU that was just supplied is treated; how fresh the figures are (the «в реальном времени» sentence is only on `/v1/analytics/stocks`).

---

### 4. Limits and the role, method by method

| Method | Limit written in the file | Role |
| --- | --- | --- |
| `/v3/supply-order/list` | «не больше 1800 запросов в час» (`post.description`); per Client ID or per method: not written | not documented (below) |
| `/v3/supply-order/get` | «не больше 1800 запросов в час»; whether the 1800 is shared with the list: not documented | not documented |
| `/v1/supply-order/bundle`, `/v1/supply-order/details`, `/v1/supply-order/status/counter`, `/v1/supply-order/act/summary/get`, `/v1/supply-order/act/product/get`, `/v1/cluster/list`, `/v2/cluster/list` | none written, so the general one: «Если лимит не указан в описании метода, вы можете сделать не больше 50 запросов в секунду с одного Client ID» (tag `Limits`) | not documented |
| `/v1/analytics/stocks` | none written → 50 a second | not documented |
| `/v1/analytics/turnover/stocks` | **1 request a minute for one `Client-Id`** | not documented |
| `/v2/analytics/stock_on_warehouses`, `/v4/product/info/stocks`, `/v1/product/info/stocks-by-warehouse/fbo` | none written → 50 a second | see below |

- Exceeding a limit: `429 Too Many Requests`; the answers carry `Ratelimit-Remaining` («сколько запросов ещё можно выполнить до ошибки 429») and, with the 429, `Retry-After` («через сколько секунд можно сделать повторный запрос»); tag `Limits`.
- **The role.** Ozon's table of roles [ROLES] is dated 15 August 2024 and does **not** name any of the methods above: not `/v3/supply-order/list`, `/v3/supply-order/get`, `/v1/supply-order/bundle`, `/v1/supply-order/details`, `/v1/supply-order/status/counter`, the act methods, `/v1/analytics/stocks`, `/v1/analytics/turnover/stocks`, `/v1/cluster/list`, `/v2/cluster/list`. What the table does hold (checked by searching the extracted text):
  - `/v1/supply-order/get` and `/v1/supply-order/list` (the old versions, no longer in the file) are in the role **`Admin read only`** («Позволяет оперировать всеми информационными методами Seller API без внесения изменений»), PDF p. 8, and (as «all methods») in `Admin`; in no other role;
  - the role **`Supply order`** («Позволяет получать информацию по поставке FBO», PDF p. 22) holds only `/v1/supplier/available_warehouses`, `/v1/supplier/orders/{orderId}/waybill_acceptance_results`, `/v1/supplier/waybill_acceptance_results/{waybillId}` (`/v1/supplier/available_warehouses` is in the file: «Загруженность складов Ozon»); the same three are in `Returns read-only`;
  - **`Report`** («Позволяет получать отчеты», PDF pp. 20–21) holds `/v1/analytics/data`, `/v1/analytics/item_turnover` (the old turnover method; not in the file), `/v1/analytics/stock_on_warehouses` and `/v2/analytics/stock_on_warehouses`; `Admin read only` holds them too (PDF pp. 2–3);
  - the table names no role for the cargo, draft or supply-writing methods of section 5 (not in the table; the role that writes them: not documented).
  **Inference only** (must be checked with the key's own answer of `/v1/roles`, `roles[].methods[]`): the supply-order and analytics methods are opened by `Admin read only` and `Admin`, and probably by `Report` (for the analytics ones) and a newer supply role the table does not know. A key with the role `Supply order` alone may not open `/v3/supply-order/list`.
  The rule of Plan 5 already in the wyo server («Метод разрешён, если…», `.agents/research/ozon-official-seller-api-check-2026-11-18.md`, section 2) decides by the key's own method list; a method the key lacks becomes a note on the account's card, never a refusal of the key.
- **Do these methods only read?** Yes by their words: `/v3/supply-order/list`, `/v3/supply-order/get`, `/v1/supply-order/bundle`, `/v1/supply-order/details`, `/v1/supply-order/status/counter`, `/v1/analytics/stocks`, `/v1/analytics/turnover/stocks`, `/v2/analytics/stock_on_warehouses`, the two act getters and the cluster lists have no sentence about changing anything, and all are `post` only because Ozon takes the filters in a body. The only «change» is a rise in Ozon's own 429 counters. The file has no flag «read only» on a method; «reads only» is from the summary and the schema, not an explicit statement.

---

### 5. The supply methods that WRITE (the plan must forbid generating every one of them)

Add none of these to `include-operation-ids` in `api/codegen/ozon.cfg.yaml`. Tag in brackets. Listed by what they do (summary), with the `operationId` that the generator would take:

| Group | Method (`operationId`) | What it does (summary) |
| --- | --- | --- |
| Supply order | `/v1/supply-order/cancel` (`SupplyOrderAPI_SupplyOrderCancel`) | «Отменить заявку на поставку» |
| | `/v1/supply-order/cancel/status` (`…SupplyOrderCancelStatus`) | status of the cancel (reads, but only follows a write) |
| | `/v1/supply-order/content/update` (`SupplyOrderAPI_SupplyOrderContentUpdate`) | «Редактирование товарного состава» |
| | `/v1/supply-order/content/update/status`, `/v1/supply-order/content/update/validation` (`SupplyOrderContentUpdateValidation`) | status and check of the edit |
| | `/v1/supply-order/timeslot/update` (`SupplyOrderAPI_UpdateSupplyOrderTimeslot`; «не больше 300 запросов в час») | «Обновить интервал поставки» |
| | `/v1/supply-order/timeslot/status` | status of the timeslot change |
| | `/v1/supply-order/pass/create` (`SupplyOrderAPI_SupplyOrderPassCreate`) | «Указать данные о водителе и автомобиле» |
| | `/v1/supply-order/pass/status` | status of that |
| | `/v1/supply-order/act/accept` (`SupplyOrderActAccept`) | «Согласовать акт» |
| | `/v1/supply-order/act/accept/status` | status of that |
| Draft → supply | `/v1/draft/direct/create`, `/v1/draft/crossdock/create`, `/v1/draft/multi-cluster/create` (`DraftDirectCreate`, `DraftCrossdockCreate`, `DraftMultiClusterCreate`; each «2 раза в минуту; 50 раз в час; 500 раз в день») | create a draft |
| | `/v2/draft/supply/create` (`DraftSupplyCreate`; same three limits) | «Создать заявку на поставку по черновику» |
| | `/v2/draft/supply/create/status`, `/v2/draft/create/info` (`DraftCreateInfo`), `/v2/draft/timeslot/info` (`DraftTimeslotInfo`) | status / info of a draft; they read, but belong to the creating chain |
| Cargoes | `/v1/cargoes/create` (`CargoesAPI_CargoesCreate`), `/v1/cargoes/delete`, `/v2/cargoes/delete`, `/v1/cargoes/delete/status`, `/v2/cargoes/delete/status` | set and delete cargo places («Установка грузомест») |
| | `/v1/cargoes-label/create`, `/v1/cargoes/label/transport-by-order/create`, `/v1/cargoes/label/transport/create` | generate labels |
| | `/v1/cargoes/transport/activate`, `/v1/cargoes/transport/create`, `/v1/cargoes/transport/bind` (+ the three `…/status`) | transport cargo places: switch on, create, bind |
| Own warehouse | `/v1/warehouse/fbo/seller/list` | reads («Получить список складов продавца»); in the creating chain only |

Reading methods of the same families that the wyo server has no reason to call for counting units (they read but are not needed): `/v1/cargoes/get`, `/v2/cargoes/get`, `/v2/cargoes/create/info`, `/v1/cargoes/rules/get`, `/v1/cargoes/supplies/get`, `/v1/cargoes-label/get`, `/v1/supply-order/timeslot/get` (deprecated, off 19 August 2026), `/v2/supply-order/timeslot/list`, `/v1/warehouse/fbo/list`.

The FBP scheme (partner warehouses, `/v1/fbp/…`, tags `DeliveryFBPDraft`, `OrderDirectFBP`, …) is another scheme with its own drafts, orders and archive (`/v1/fbp/order/list`, `/v1/fbp/archive/list`, `/v1/fbp/draft/list`); its methods that write include create, edit, registrate, delete and cancel. It is **not** an Ozon FBO supply and is not read in this part (whether the seller's account uses it is not documented in the file; `/v4/product/info/stocks` `stocks[].type` has the value `fbp` «склад партнёра»).

---

### 6. How far back the list reaches, date limits

- `/v3/supply-order/list`: **no date limit and no «from» date is documented**, and **no filter by creation date**. The only date filter is `filter.timeslot_from_range` (`from`, `to`, local or UTC time of the delivery timeslot). The depth of history (how many months or years of completed orders are returned): **not documented**.
  Practical consequence (from the documented fields): ask for the states that mean «on the way» (section 2) instead of walking the whole history; `sort_by = ORDER_STATE_UPDATED_AT` with `sort_dir = DESC` puts the recently changed orders first. Whether a state filter limits the history is not documented either.
- `/v1/supply-order/status/counter`: a count per state, no date.
- `/v2/draft/timeslot/info`: «Максимальный период — 28 дней, начиная с текущей даты» (`Process`, «Схема FBO», point 4): this is for choosing a timeslot when creating a supply, not for the list.
- `/v3/posting/fbo/list` says «Если период больше года, вернётся ошибка `PERIOD_IS_TOO_LONG`»; that is the FBO postings (sales), not supplies, and is not about the supply-order methods.
- A draft «не отображается в личном кабинете продавца и доступен 30 минут» (`/v1/draft/*/create` description): a draft lives 30 minutes and never appears in the supply list.

---

### 7. Other facts the plan must know

- **Order, supply, bundle: three ids.** One order (`order_id`, `order_number`) holds one or more supplies (`supply_id`); each supply has one `bundle_id` (its products). A supply is what physically travels; a multi-cluster draft produces several supplies, one per cluster, under one order (`orders[].supplies[]` is an array, with `macrolocal_cluster_id` on each); the file does not say it in one sentence, it is inferred from the array and the cluster id.
  `/v2/draft/supply/create/status` returns «идентификаторы заявок на поставку» (plural, `Process`, point 6) — Ozon's own plural.
- **Direct and crossdock.** `supplies[].is_crossdock` «`true`, если поставка кросс-докинг». A direct supply goes to a storage warehouse; a crossdock goes first to a drop-off point (`dropoff_warehouse`, `READY_TO_SUPPLY` → `ACCEPTED_AT_SUPPLY_WAREHOUSE`) and Ozon carries it on.
  `storage_warehouse` is described only «для поставок с типом `DIRECT`», so for a crossdock supply the final storage warehouse may be missing; the cluster (`macrolocal_cluster_id`) is the reliable place. What the cluster of a crossdock supply means when the goods are redistributed later: not documented.
  `/v1/analytics/stocks` gives its figures per warehouse **and** cluster; whether a crossdock supply's `transit_stock_count` is shown on a warehouse or only on a cluster: not documented.
- **Cluster or warehouse.** The newer methods name the destination by `macrolocal_cluster_id` («Идентификатор кластера размещения»; added to `/v3/supply-order/get` and `/v1/supply-order/details` on 2 March 2026 and to `/v1/analytics/stocks` on 10 March 2026, News). The older `cluster_id` of `/v1/analytics/stocks` is the older numbering. One of `cluster_ids` or `macrolocal_cluster_ids` is allowed in a request, never both. Mapping the two ids: `/v1/cluster/list` carries both (`id` and `macrolocal_cluster_id`).
- **Virtual distribution centre (вРЦ).** `order_tags.is_virtual` «`true`, если заявка на поставку виртуальная»; the list and get methods «учитывают заявки с поставкой на конкретный склад и через виртуальный распределительный центр». A virtual order's real supplies come later (`order_tags.original_supply_id` «Идентификатор исходной поставки»); how its units must be counted without counting them twice (the virtual order and its real supplies): **not documented**. `data_filling_deadline_utc` is «только для заявок с вРЦ».
- **A supply that is edited.** `/v1/supply-order/content/update` can change the products of an existing supply; the bundle `quantity` is then the current one. `/v1/supply-order/shipment-plan-compliance/get` speaks of «Количество товаров, которые продавец добавил в поставки после их создания» (`rate_details.max_total_quantity_sum`), so units can be added later.
- **A supply is more than one SKU and often more than one warehouse**: the bundle has `total_count` SKUs; `limit` ≤ 100 per page and `has_next`, so large bundles need more than one call.
- **Super and economy goods**: `sfbo_attribute` (`ITEM_SFBO_ATTRIBUTE_SUPER_FBO` «Super-товар», `…_ANTI_FBO` «неходовой товар»), `order_tags.is_econom`: no effect on counting found.
- **The cabinet's own number.** `/v1/analytics/stocks` and `/v1/analytics/turnover/stocks` both say they correspond to the cabinet section «FBO → Управление остатками»; the seller can compare the wyo server's numbers with that page.
- **Freshness.** Only `/v1/analytics/stocks` states real time. How often a supply's state changes at Ozon and how soon a list shows it: not documented.
- **What changed recently** (`News`): 17 November 2026 `/v3/supply-order/list`, `/v3/supply-order/get` (with `/v2/products/stocks`, `/v1/supply-order/timeslot/update`) «Обновили описание методов» (the text that changed is not shown); 1 December 2026 the `Process` text «Схема FBO» got the supply, cargo-place and transport-cargo schemes; 11 September 2026 the `inbound_*`/`outbound_*` fields of `/v1/analytics/stocks`; 11 August 2026 the act methods (beta); 17 August 2026 the real-time stock; 2 March 2026 `macrolocal_cluster_id` on the supply-order answers.
  These methods have changed several times in a year; the generated client must tolerate new fields and new state words.
- **Where Ozon's own help says the same** was not read (`seller-edu.ozon.ru` refuses automatic fetches and is not a file of the repository).

---

### 8. Not documented — checks on the first real account

1. **What the three counters of `/v1/analytics/stocks` count:** `transit_stock_count`, `requested_stock_count`, `inbound_replenishment`: which supply states, and whether any of them is also inside `available_stock_count` / `valid_stock_count` (the double count risk). Check: make one supply of one SKU at each state in the seller's real account (or take supplies that exist) and compare the counters before and after, per state.
2. **At which state a supply's units enter `present` (`/v1/product/info/stocks-by-warehouse/fbo`) and `available_stock_count`:** at `ACCEPTANCE_AT_STORAGE_WAREHOUSE`, at the signed act, or at `COMPLETED`; and whether a partly accepted supply adds its accepted part at once.
3. Whether `quantity` in `/v1/supply-order/bundle` is in pieces or in packages when `shipment_type` is a box or a pallet (`quant`).
4. Whether `/v1/supply-order/bundle` really takes more than one `bundle_id` in one call (the description says one; the field is a list of up to 100).
5. The meaning of each state beyond its two words, including `READY_TO_SUPPLY` for a crossdock, `REPORTS_CONFIRMATION_AWAITING`, `REPORT_REJECTED` and `OVERDUE` (whether an overdue supply can still be delivered), and how an order's state follows its supplies' states.
6. The depth of history `/v3/supply-order/list` returns, what an empty `filter.states` does, and how the end of the list is recognised (no `has_next`).
7. Whether the limit «1800 запросов в час» is per method or shared by list and get, and per Client ID or per key. Own limit of `/v1/supply-order/bundle`, the act methods and `/v1/analytics/stocks`: none written.
8. **The role of every method of this part** for the key (the 2024 table names none): the key's own `/v1/roles` answer; whether `Supply order` alone opens `/v3/supply-order/list`; which role opens `/v1/analytics/stocks` and `/v1/analytics/turnover/stocks`.
9. How a crossdock supply, a multi-cluster order and a virtual-distribution-centre order (and the real supplies that follow it) appear in the list, in `supplies[]` and in the counters; how to avoid counting a virtual order and its real supplies twice.
10. When the acts exist and when `fact_quantity` is filled (the only «accepted» quantity); whether the beta act methods are open to a read-only key.
11. Which stock `current_stock` and `idc` of `/v1/analytics/turnover/stocks` are made of (with or without the goods on the way), the window of its `ads` (60 days) against the 28 days of `/v1/analytics/stocks`, and which of the two matches the seller's cabinet.
12. Whether `/v1/analytics/stocks` returns a row for a SKU that has no stock and nothing on the way, and whether `skus` over 100 is refused (`maximum 100` is written on the array, not `maxItems`).
13. Freshness of the supply states and of the counters; the exact words of Ozon's error when a key lacks the role (`Api-Key is missing a required role for a method`, tag `Errors`, «Все методы»).
14. Whether `/v2/analytics/stock_on_warehouses`'s `promised_amount` («подтверждённые будущие поставки») would be a usable cross-check, and when the method is switched off (no date is written).

## Part Y — Яндекс Маркет: supplies on their way to its warehouses (read 2026-12-03)

Scope: whether wyo can count the units a seller has already sent to a Яндекс Маркет warehouse (FBY, «заявка на поставку») that Яндекс Маркет has not accepted yet,
either from a stock method or from the supply requests. Source: only the committed official description tree `api/yandex/` (commit `020b6a69c99acba64c4970f1b76ca114190d7516`
of 2026-12-02, `api/yandex/README.md:13`; repository named at `api/yandex/README.md:11`). Paths are cited from `api/yandex/` (`P paths/…`, `S components/schemas/…`,
`PAR components/parameters/…`); wyo's own code is cited from the repository root. Nothing was sent to any marketplace. «Not documented» means the files read do not say it;
every such gap is collected in section 8. **Inference** marks a sentence that is my reading, not Яндекс Маркет's text. The step-by-step page the methods link to
(`step-by-step/supplies.md`, `P paths/v2_campaigns_campaignId_supply-requests.yaml:37-38`) is NOT in the tree and was not read; the three `_auto/method_scopes/…` and
`_auto/method_limits/…` pages the descriptions include are not in the tree either.

### Y1. Short answer

1. **Yes, there are three methods that only read**, all at the shop (campaign) level, FBY and LaaS only: `getSupplyRequests` (the list of requests), `getSupplyRequestItems`
   (the products of one request) and `getSupplyRequestDocuments` (links to documents; not needed).
2. **`getStocks` has no type for goods on their way to the warehouse.** Its seven types are `FIT`, `FREEZE`, `AVAILABLE`, `QUARANTINE`, `UTILIZATION`, `DEFECT`, `EXPIRED`
   (`S WarehouseStockType.yaml:29-36`). Nothing in the tree gives units on the way to a warehouse in any stock method or report description.
3. **The key needs a level wyo does not look for today:** `supplies-management:read-only` (or `all-methods` / `all-methods:read-only`). The levels «Просмотр товаров и карточек»,
   «Обработка заказов и учёт товаров» and «Просмотр финансовой информации и отчётности» do NOT open these methods (Y5).
4. **Limit: 1 000 requests an hour for each of the three methods**, the same without and with the paid «Медиум» subscription (Y5).
5. **No method that creates, changes or cancels a supply request exists in the tree** (Y5).

### Y2. The methods

All three: host `https://api.partner.market.yandex.ru` (`openapi.yaml:26-27`), listed at `openapi.yaml:358-363`; tags `supply-requests`, `fby`, `laas`;
`x-allowed: seller, market-yandex-go`. Path parameter `campaignId` (integer int64, «Идентификатор кампании (магазина)», `PAR CampaignId.yaml:1-8`). There is **no
business-level variant** of any supply method in the tree (`ls api/yandex/paths | grep -i supply` gives only the three files below).

#### Y2.1 `getSupplyRequests` — `POST /v2/campaigns/{campaignId}/supply-requests`
- File `P paths/v2_campaigns_campaignId_supply-requests.yaml`; `operationId: getSupplyRequests` (`:23`); summary «Получение информации о заявках на поставку, вывоз и утилизацию»
  (`:24`); text «По указанным фильтрам возвращает заявки на поставку, вывоз и утилизацию, а также информацию по ним» (`:30-31`).
- **POST only carries the filter**: the method only returns data (summary and text above say «Получение», «возвращает»; the access scope list contains read-only levels, `:6-9`).
  Nothing in the file says it changes anything.
- Query: `pageToken` (also written `page_token`; «Если параметр не указан, возвращается первая страница. Передавайте значение выходного параметра `nextPageToken`»,
  `PAR AliasedPageToken.yaml:2-16`) and `limit` (`PAR PageLimit100.yaml`: integer, **minimum 1, default 50, maximum 100**). The words of the `limit` description are the unexpanded
  template `{{ limit-param-description }}` (`PAR PageLimit100.yaml:3`) — no text.
- Body is **optional** (`requestBody.required: false`, `:48`), schema `S GetSupplyRequestsRequest.yaml`; every field is optional and nullable:
  - `requestIds` — 1 to **100** request ids, unique (`:8-16`);
  - `requestDateFrom`, `requestDateTo` — date-time; «Фильтры по `requestDateFrom` и `requestDateTo` отбирают заявки по targetLocation->requestedDate и
    transitLocation->requestedDate» (`:5-6`, `:17-26`) — i.e. by the requested delivery date to the storage warehouse or to the transit warehouse, not by the date of creation or update;
  - `requestTypes` (min 1, unique; Y3.2), `requestSubtypes` (min 1, unique; Y3.3), `requestStatuses` (min 1, unique; Y3.1) — no maximum number of items written (`:27-50`);
  - `sorting` — `{direction: ASC|DESC, attribute: ID|REQUESTED_DATE|UPDATED_AT|STATUS}`, both required inside it (`S SupplyRequestSortingDTO.yaml:3-10`,
    `S SortOrderType.yaml:2-9`, `S SupplyRequestSortAttributeType.yaml:2-15`).
- Answer `200`: `{status, result: {requests: [...] (0-100 items), paging: {nextPageToken}}}` (`S GetSupplyRequestsResponse.yaml`, `S GetSupplyRequestsDTO.yaml:5-16`,
  `S PackagingForwardScrollingPagerDTO.yaml:5-8`). Other answers described: `400`, `401`, `403`, `420`, `500` (`P …supply-requests.yaml:60-69`) — no `404`.
- One request in the answer (`S SupplyRequestDTO.yaml`; required: `id`, `type`, `subtype`, `status`, `updatedAt`, `counters`, `targetLocation`, `:3-10`):
  - `id` = `{id (int64, «Используется только в API… По нему не получится найти заявки в кабинете продавца»), marketplaceRequestId (string, «Номер заявки на маркетплейсе»),
    warehouseRequestId (string, «Номер заявки на складе»)}` (`S SupplyRequestIdDTO.yaml:5-19`, `S SupplyRequestId.yaml:1-15`);
  - `type` (Y3.2), `subtype` (Y3.3), `status` (Y3.1), `updatedAt` («Дата и время последнего обновления заявки», `:24-27`);
  - `counters` — the totals of the request, all integers ≥ 0 and all optional (`S SupplyRequestCountersDTO.yaml:3-53`): `planCount` «Количество товаров в заявке на поставку»,
    `factCount` «Количество товаров, которые приняты на складе», `undefinedCount` «Количество непринятых товаров», `surplusCount` «Количество лишних товаров»,
    `shortageCount` «Количество товаров с недостатками», `defectCount` «Количество товаров с браком», `acceptableCount` «Количество товаров, которые можно привезти
    дополнительно», `unacceptableCount` «…которые нельзя привезти дополнительно», `actualPalletsCount`, `actualBoxCount` (pallets and boxes accepted);
  - `targetLocation` — the storage warehouse or pickup point: `{requestedDate (date-time, «Дата и время поставки на склад или в ПВЗ»), serviceId (int64, «Идентификатор склада или
    логистического партнера ПВЗ»), name, address {fullAddress, gps}, type: FULFILLMENT | XDOC | PICKUP_POINT}`; `serviceId`, `name`, `address`, `type` required
    (`S SupplyRequestLocationDTO.yaml:3-23`, `S SupplyRequestLocationType.yaml:2-11`: `FULFILLMENT` — «склад хранения», `XDOC` — «транзитный склад», `PICKUP_POINT` — «ПВЗ»);
  - `transitLocation` — the same shape, «Информация о транзитном складе или ПВЗ» (`:45-47`); not returned for a child request of a multi-supply (`S SupplyRequestSubType.yaml:23-26`);
  - `parentLink` and `childrenLinks[]` — `{id: <the id object above>, type: VIRTUAL_DISTRIBUTION | WITHDRAW | UTILIZATION | ADDITIONAL_SUPPLY}`
    (`:31-41`, `S SupplyRequestReferenceDTO.yaml:3-12`, `S SupplyRequestReferenceType.yaml:2-22`);
  - `etrnIdentifier` — an identifier for an electronic transport waybill (`:48-52`); not needed.
- The answer has **no product list**: a request's products come from `getSupplyRequestItems`. The totals in `counters` are enough for a count per request but not per product.

#### Y2.2 `getSupplyRequestItems` — `POST /v2/campaigns/{campaignId}/supply-requests/items`
- File `P paths/v2_campaigns_campaignId_supply-requests_items.yaml`; `operationId: getSupplyRequestItems` (`:41`); summary «Получение товаров в заявке на поставку, вывоз или утилизацию»
  (`:23`); «Возвращает список товаров в заявке и информацию по ним» (`:29`). Reads only (same reading as Y2.1).
- Query: `pageToken` as above and `limit` (`PAR PageLimit500.yaml`: **minimum 1, default 250, maximum 500**, description again the unexpanded template).
- Body **required**: `{requestId}` (int64, ≥ 1; `S GetSupplyRequestItemsRequest.yaml:2-6`) — the API `id` of the request, not the cabinet's number.
- Answer: `{status, result: {items: [...], paging: {nextPageToken}}}` (`S GetSupplyRequestItemsDTO.yaml:5-16`). **The answer's `items` is written with `maxItems: 100`
  (`:11`) while the query allows `limit` up to 500** — the two files disagree on the page size (gap 8.9).
- One product (`S SupplyRequestItemDTO.yaml`; required `offerId`, `name`, `counters`, `:3-7`): `offerId` — **the seller's SKU** (`S ShopSku.yaml`: 1-255 characters, whitespace at the
  ends trimmed), `name`, `price` (optional, `CurrencyValueDTO`), `counters` = `{planCount, factCount, surplusCount, shortageCount, defectCount}` — all optional integers ≥ 0, with the
  same words as in Y2.1 (`S SupplyRequestItemCountersDTO.yaml:3-28`). **No barcode field** and no `undefinedCount` per product.
- Errors described: `400`, `401`, `403`, `404`, `420`, `500` (`:59-70`).
- The product key `offerId` is the same type (`ShopSku`) as `offerId` in `getStocks` rows (`S WarehouseOfferDTO.yaml:7-8`), so a request's product and a stock row meet on the SKU.

#### Y2.3 `getSupplyRequestDocuments` — `POST /v2/campaigns/{campaignId}/supply-requests/documents`
- File `P paths/v2_campaigns_campaignId_supply-requests_documents.yaml`; summary «Получение документов по заявке…» (`:23`); body `{requestId}`; answer a list
  `{type, url, createdAt}` (`S GetSupplyRequestDocumentsDTO.yaml`, `S SupplyRequestDocumentDTO.yaml:3-16`); the types (lists of goods, labels, acts, discrepancy act…) are in
  `S SupplyRequestDocumentType.yaml:2-59`. Not needed for counting; the wyo server should not call it (it returns links to files on a host the tree does not name).

### Y3. Statuses, types, subtypes

#### Y3.1 Status of a request (`S SupplyRequestStatusType.yaml:1-68`), the official words

| Value | Яндекс Маркет's words |
| --- | --- |
| `CREATED` | заявка создана |
| `VALIDATED` | заявка в обработке |
| `PUBLISHED` | заявка отправлена на утверждение |
| `ACCEPTED_BY_WAREHOUSE_SYSTEM` | заявка утверждена |
| `NEED_PREPARATION` | ожидается информация от продавца |
| `REGISTERED_IN_ELECTRONIC_QUEUE` | поставка зарегистрирована в электронной очереди |
| `ARRIVED_TO_SERVICE` | поставка отгружена |
| `ARRIVED_TO_XDOC_SERVICE` | поставка ждет отправки на конечный склад |
| `SHIPPED_TO_SERVICE` | поставка отправлена с транзитного склада на склад хранения |
| `TRANSIT_MOVING` | перемещение товаров на склад вывоза |
| `WAREHOUSE_HANDLING` | вторичная приемка товаров или их сборка для вывоза или утилизации (потоварная приемка) |
| `WAREHOUSE_SIGNED_ACT` | ЭАПП подписан складом |
| `READY_FOR_UTILIZATION` | товары готовы к утилизации |
| `READY_TO_WITHDRAW` | товары готовы к выдаче |
| `CANCELLATION_REQUESTED` | запрошена отмена заявки |
| `CANCELLATION_REJECTED` | заявка не будет отменена |
| `CANCELLED` | заявка отменена |
| `INVALID` | ошибка обработки |
| `FINISHED` | заявка завершена, товары: приняты на складе; переданы на другой склад при перемещении; переданы продавцу при вывозе; утилизированы |

- **The description gives no order of the statuses and no grouping into «not accepted / being accepted / accepted».** Which status a request has while the goods are in the car, at the
  gate or on the acceptance table is **not documented**; the table above is the full list, nothing is added.
- **Inference — a reading wyo may adopt, to be checked on a real cabinet (gap 8.1):**
  - «not accepted yet, may be on the way»: `CREATED`, `VALIDATED`, `PUBLISHED`, `ACCEPTED_BY_WAREHOUSE_SYSTEM`, `NEED_PREPARATION`, `REGISTERED_IN_ELECTRONIC_QUEUE`,
    `ARRIVED_TO_SERVICE` («поставка отгружена»), `ARRIVED_TO_XDOC_SERVICE`, `SHIPPED_TO_SERVICE`;
  - «being accepted»: `WAREHOUSE_HANDLING` is written as «вторичная приемка… (потоварная приемка)» — it may be the unit-by-unit acceptance; `WAREHOUSE_SIGNED_ACT` («ЭАПП подписан складом»)
    suggests the warehouse signed the acceptance act — neither is explained by the text;
  - «accepted»: `FINISHED` («приняты на складе»);
  - «cancelled / dead»: `CANCELLED`, `INVALID`; `CANCELLATION_REQUESTED` and `CANCELLATION_REJECTED` are in between (the request still lives until `CANCELLED`);
  - belonging to withdrawals or utilisations, not to deliveries: `READY_FOR_UTILIZATION`, `READY_TO_WITHDRAW`, `TRANSIT_MOVING` («перемещение товаров на склад вывоза»).
- Whether `FINISHED` is also the final state of a delivery that is only partly accepted (`factCount < planCount`): **not documented** (the status text says only «приняты на складе»;
  `undefinedCount` «непринятых» and the subtype `ADDITIONAL_SUPPLY` «дополнительная поставка непринятых товаров» show that a request can end with unaccepted goods,
  `S SupplyRequestSubType.yaml:18`).

#### Y3.2 Type of a request (`S SupplyRequestType.yaml:2-11`)
`SUPPLY` — «поставка товаров»; `WITHDRAW` — «вывоз товаров»; `UTILIZATION` — «утилизация товаров». **Only `SUPPLY` is a delivery into a Яндекс Маркет warehouse** (Inference from the words;
the subtype `DEFAULT` is described as «поставка товаров на склад хранения **или вывоз с него**», `S SupplyRequestSubType.yaml:6`, so the subtype alone does not tell the direction — filter by `type`).

#### Y3.3 Subtype (`S SupplyRequestSubType.yaml:1-79`), the ones that matter for goods coming IN
- `DEFAULT` — поставка на склад хранения (or withdrawal from it); `XDOC` — поставка через транзитный склад (or withdrawal from it);
  `ADDITIONAL_SUPPLY` — «дополнительная поставка непринятых товаров»;
  `MOVEMENT_SUPPLY` — «входящее перемещение между складами» (a move between Яндекс Маркет warehouses creates two requests, `MOVEMENT_SUPPLY` and `MOVEMENT_WITHDRAW`, `:15-17`, `:41-43` —
  goods moved between warehouses, not goods from the seller);
  `VIRTUAL_DISTRIBUTION_CENTER` — «родительская заявка при поставке товаров на склад хранения или мультипоставке»; `VIRTUAL_DISTRIBUTION_CENTER_CHILD` — «дочерняя заявка…» (`:20-26`);
  `MISGRADING_SUPPLY` — «пересортица в большую сторону»; `INVENTORYING_SUPPLY`, `INVENTORYING_SUPPLY_WAREHOUSE_BASED_PER_SUPPLIER` — inventory counts.
- **Parent and child requests of a multi-supply are both listed** (`parentLink`, `childrenLinks`, `S SupplyRequestDTO.yaml:31-41`). Whether the parent's `counters` repeat the sum of its
  children's, i.e. whether counting both double-counts: **not documented** (gap 8.4).
- Outgoing and disposal subtypes (do not count): `FORCE_PLAN`, `FORCE_PLAN_ANOMALY_PER_SUPPLY`, `PLAN_BY_SUPPLIER`, `ANOMALY_WITHDRAW`, `FIX_LOST_INVENTORYING`, `OPER_LOST_INVENTORYING`,
  `MOVEMENT_WITHDRAW`, `MISGRADING_WITHDRAW`, `MAN_UTIL`, `WITHDRAW_AUTO_UTILIZATION`, `EXTERNAL_WITHDRAW_INT_OZON`, `EXTERNAL_WITHDRAW_INT_WB` (the last two: «вывоз товаров на маркетплейс
  Ozon / Wildberries») (`:27-57`).

#### Y3.4 Does a partly accepted request's accepted part already appear in `getStocks`?
**Not documented.** The tree says only that `factCount` is «Количество товаров, которые приняты на складе» (`S SupplyRequestCountersDTO.yaml:9-13`,
`S SupplyRequestItemCountersDTO.yaml:9-13`) and gives no sentence on when accepted goods become `FIT`/`AVAILABLE` in `getStocks`, nor on which warehouse stock the accepted units go
to (gap 8.2). **Inference (not to be built on without a real check):** `planCount − factCount` for a not-finished delivery request is «still to arrive», and `factCount` should be
in the stock; both unconfirmed.

### Y4. Stock methods: is there «in transit»?

- `getStocks` (`POST /v2/campaigns/{campaignId}/offers/stocks`, `operationId: getStocks`, `P paths/v2_campaigns_campaignId_offers_stocks.yaml:80`, post starts `:54`): «Возвращает данные об
  остатках товаров (для всех моделей) и об оборачиваемости товаров (для модели FBY)» (`:82`). Row: `warehouses[] → {warehouseId, offers[] → {offerId, stocks[] → {type, count},
  turnoverSummary?, updatedAt?}}` (`S GetWarehouseStocksDTO.yaml`, `S WarehouseOffersDTO.yaml:3-23`, `S WarehouseOfferDTO.yaml:3-25`, `S WarehouseStockDTO.yaml:3-13`).
- **Stock types** (`S WarehouseStockType.yaml:1-36`): `AVAILABLE` — «товар, доступный для продажи»; `DEFECT` — «товар с браком»; `EXPIRED` — «товар с истекшим сроком годности»;
  `FIT` — «товар, который доступен для продажи или уже зарезервирован»; `FREEZE` — «товар, который зарезервирован для заказов»; `QUARANTINE` — «товар, временно недоступный для
  продажи (например, товар перемещают из одного помещения склада в другое)»; `UTILIZATION` — «товар, который будет утилизирован». **None says «в пути», «ожидается» or «в поставке».**
  Every type describes goods that are already in the warehouse. This is the answer to «does a stock method already give units on the way»: **no, not in what the tree describes.**
- wyo reads `AVAILABLE`, `FREEZE`, `FIT` and keeps the rest under their own names (`internal/marketplace/yandex/stock.go:18-50`); no change is needed to see that nothing in transit comes from here.
- Turnover (FBY, only with `withTurnover: true`): `turnoverSummary.turnover` ∈ `LOW` (≥ 120 days), `ALMOST_LOW` (100–120), `HIGH` (45–100), `VERY_HIGH` (0–45), `NO_SALES`,
  `FREE_STORE`; `turnoverDays` (number, «Значение в днях»), (`S TurnoverDTO.yaml`, `S TurnoverType.yaml`). The text describes it as «Среднее количество дней, за которое товар
  продается» (`P …offers_stocks.yaml:82`, the footnote «turnover»). **Inference:** this is Яндекс Маркет's own days-of-sale number; how it is computed, over which period, and whether it
  accounts for goods on the way: **not documented** here (the help article it links is not in the tree). Relevant for a cross-check of wyo's own «days the stock lasts».
- Other stock-reading methods (none mentions goods on the way): `getStocksOnPartnerWarehouses` (`POST /v3/businesses/{businessId}/offers/stocks`, for the seller's own warehouses —
  FBS, DBS, Express; tags `P paths/v3_businesses_businessId_offers_stocks.yaml:2-6` have no `fby`); the report `generateStocksOnWarehousesReport`
  (`POST /v2/reports/stocks-on-warehouses/generate`, `P paths/v2_reports_stocks-on-warehouses_generate.yaml`): its columns come from an included file not in the tree (`_auto/reports/stocks/
  stocks_on_warehouses.md`, `:34`) — **the columns are not documented in the tree**, so whether it has a «в пути» column is unknown (gap 8.3). The description says only that for FBY and
  LaaS it returns «об остатках на складах Маркета» for the day before `reportDate` (description text of `P paths/v2_reports_stocks-on-warehouses_generate.yaml:30`, `S GenerateStocksOnWarehousesReportRequest.yaml:35-39`).
- `getFulfillmentWarehouses` (`GET /v2/warehouses`) returns Яндекс Маркет's storage warehouses `{id, name, address}` (`S FulfillmentWarehouseDTO`: `id` «Идентификатор склада»; wyo reads it in
  `internal/marketplace/yandex/stock.go:257-282`). Whether `targetLocation.serviceId` of a supply request equals this `id` and `getStocks`' `warehouseId`: **not documented** (gap 8.5).

### Y5. Limits and access levels

| Method | Limit (`x-resource-limit-config`) | Source |
| --- | --- | --- |
| `getSupplyRequests` | **1 000 per hour**, both without a subscription (`none`) and with «Медиум» (`medium`); `path: resp` | `P paths/v2_campaigns_campaignId_supply-requests.yaml:13-22` |
| `getSupplyRequestItems` | **1 000 per hour**, both tiers; `path: resp` | `P paths/v2_campaigns_campaignId_supply-requests_items.yaml:13-22` |
| `getSupplyRequestDocuments` | **1 000 per hour**, both tiers; `path: resp` | `P paths/v2_campaigns_campaignId_supply-requests_documents.yaml:13-22` |

- `path: resp` with no `subject:` line. The earlier research reads `path: resp` as «counted by request, cost 1» (`.agents/research/marketplaces-stock-official-documents-check-2026-11-21.md:756`)
  and `none`/`medium` as no subscription / subscription «Медиум» (`.agents/research/yandex-market-sales-and-money-check-2026-12-02.md:22`). Where the 1 000 is counted — per shop or
  per cabinet — is **not documented** for these three files: a limit that is per cabinet carries `subject: business` (as the report methods do, e.g.
  `P paths/v2_reports_stocks-on-warehouses_generate.yaml:14`), and these files do not carry it (**Inference:** counted per shop, gap 8.7). For comparison, `getStocks` counts per offer
  returned: **100 000 per minute**, `path: resp.result.warehouses.offers.offerId` (`P …offers_stocks.yaml:70-79`).
- Global rules (from earlier research, not repeated in the tree): not more than four requests at once per shop for `/campaigns/{campaignId}/…` paths; a met limit is answered `420`
  with the headers `X-RateLimit-Resource-Limit`, `X-RateLimit-Resource-Until`, `X-RateLimit-Resource-Remaining`; 2xx and 4xx use the limit up, 5xx do not
  (`.agents/research/marketplaces-stock-official-documents-check-2026-11-21.md:758-767`, `.agents/research/yandex-market-official-partner-api-check-2026-11-19.md:54-62`). The `420`
  answer is described on all three methods (`P …supply-requests.yaml:66-67`).
- **Cost of a full read** (**Inference**): one `getSupplyRequests` page of up to 100 requests plus one `getSupplyRequestItems` call (at least one page) per request that wyo needs per
  product. Filtered to `type: SUPPLY` and the not-finished statuses, this is a small number of calls a day; 1 000 an hour is not a constraint unless every request in history is read.
- **Access levels** (`x-auth-scopes`, the same list on all three, `:6-9` of each file): `all-methods`, `all-methods:read-only`, **`supplies-management:read-only`**. The enum value is
  `SUPPLIES_MANAGEMENT_READ_ONLY` — «получение информации по заявкам на поставку, вывоз и утилизацию (FBY, LaaS)» (`S ApiKeyScopeType.yaml:31-32`, `:48`). There is **no write-level
  twin** for supplies in the enum. The levels wyo asks for today (`offers-and-cards-management(:read-only)`, `inventory-and-order-processing(:read-only)`, `finance-and-accounting`) are
  **not** in this list, so a key with only those answers `403` on these methods. **Read-only suffices** (the level is read-only by name; `all-methods:read-only` is accepted too).
- **What wyo does today with levels** (code, not documentation): the table `levels` (`internal/marketplace/yandex/yandex.go:327-335`) has no entry for `SUPPLIES_MANAGEMENT_READ_ONLY` and
  `ALLMETHODSREADONLY` opens only the orders, products and finance categories; the key check (`internal/marketplace/yandex/check.go:51-67`) tests the four categories orders, products,
  orders-write and finance. A supplies category is therefore new. The cabinet's name of the level: not documented (only the enum's sentence above).
- The cabinet's key: where the seller ticks the level is described in the cabinet, not in the tree (gap 8.8).

### Y6. Which supply methods WRITE

**None in the tree.** The only paths whose name carries `supply-requests` are the three reading ones (`openapi.yaml:358-363`); `grep -il supply api/yandex/paths` finds those three and
`v1_reports_documents_barcodes_generate.yaml`. There is no method that creates, edits, confirms or cancels a supply request or a withdrawal (the statuses `CANCELLATION_REQUESTED` /
`CANCELLATION_REJECTED` exist, but no method sets them). The only related method that accepts a supply request id is **`generateBarcodesReport`** (`POST /v1/reports/documents/barcodes/generate`,
`P paths/v1_reports_documents_barcodes_generate.yaml`, request field `supplyRequestId`, `S GenerateBarcodesReportRequest.yaml:34-41`): it starts the making of a PDF with barcodes, needs
the level `inventory-and-order-processing(:read-only)` (`:6-10`), limit 100 an hour (`none`) / 1 000 (`medium`) per business (`:12-22`). It does not change a request, but it makes a
file on Яндекс Маркет's side; wyo has no need for it. **The plan should list the three supply methods as the only supply methods generated** (the generator's allow-list is
`api/codegen/yandex.cfg.yaml`, `include-operation-ids`, which already says that writing methods are never listed) and name `generateBarcodesReport` as never generated.
The three methods are `POST` because they carry a filter in the body; the request's text says nothing else.

### Y7. How far back, and other things the plan must know

- **How far back the list reaches: not documented.** The only date filter is `requestDateFrom`/`requestDateTo` on the requested delivery date (Y2.1); no maximum length of the interval, no
  limit on how old a request may be, and no default period when both are omitted are written. No sorting default is written either (gap 8.6).
- **FBY and LaaS only.** Tags `fby`, `laas` on all three; the level text says «(FBY, LaaS)» (`S ApiKeyScopeType.yaml:32`). A campaign of another model (`placementType` `FBS`, `DBS`; the
  enum `FBS`, `FBY`, `DBS`, `LAAS` is at `S PlacementType.yaml:3-13`) has no such requests; the answer for such a campaign is **not documented** (probably `400` or `404`; do not call them).
  wyo's own reading of the stock today asks only the shops whose `placementType` is `FBY` and whose API is available (`internal/marketplace/yandex/stock.go:236-239`); a `LAAS` shop is
  skipped there although `getStocks` carries the `laas` tag as well.
- **Several shops (campaigns) in one cabinet:** the methods are per shop, so a cabinet with several FBY shops is read once per shop (`getCampaigns` gives them,
  `internal/marketplace/yandex/check.go:110-130`). Whether the same supply request is visible under more than one shop of a cabinet (so that adding the shops double-counts): **not documented** (gap 8.7).
- **Cross-dock / transit warehouse.** A request through a transit warehouse has subtype `XDOC` and the field `transitLocation` (type `XDOC`) besides `targetLocation` (type `FULFILLMENT`)
  (`S SupplyRequestSubType.yaml:8`, `S SupplyRequestLocationType.yaml:5-7`). Goods are on the way to the **target** location; the final warehouse is `targetLocation`. The statuses
  `ARRIVED_TO_XDOC_SERVICE` («поставка ждет отправки на конечный склад») and `SHIPPED_TO_SERVICE` («…отправлена с транзитного склада на склад хранения») belong to this route. Whether the units are
  already in some stock of the transit warehouse in `getStocks`: **not documented**. A `PICKUP_POINT` target (`S SupplyRequestLocationType.yaml:7`) is a pickup point, not a storage warehouse — such a
  request is not stock for sale.
- **The request's own date** `targetLocation.requestedDate` is the requested date of the delivery to the warehouse (`S SupplyRequestLocationDTO.yaml:9-12`); `updatedAt` is the last change.
  There is no «date accepted» field. A date after which an unaccepted request should be taken as lost (no goods arriving): **not documented** — wyo must choose its own rule
  (e.g. ignore requests whose `requestedDate` is long past while the status is still not final), and say so on screen.
- **Ids.** The API id of a request is used only in the API; the cabinet shows `marketplaceRequestId` and `warehouseRequestId` (`S SupplyRequestId.yaml:8-12`). A screen that names a request
  for the seller should show one of the two cabinet numbers, not `id`.
- **Product key.** Per product only the seller's SKU `offerId` (no barcode, no Яндекс Маркет SKU) (`S SupplyRequestItemDTO.yaml:8-9`). A SKU written with spaces at the ends is trimmed
  (`S ShopSku.yaml:1`, `x-transform: trim`).
- **`planCount` is the plan of the seller's list**; `surplusCount` («лишних»), `shortageCount` («с недостатками»), `defectCount` («с браком») are acceptance differences; how they relate
  to `factCount` (does `factCount` include defects? is `planCount = factCount + undefinedCount + …`?) is **not documented** (gap 8.2).
- **Documented behaviour on a missing request / wrong id:** `getSupplyRequestItems` and `getSupplyRequestDocuments` describe `404` (`P …items.yaml:65-66`).

### Y8. Not documented — to check on the first real cabinet

1. Which status a delivery has at each real stage (the goods sent; at the gate; being accepted; accepted); whether the list in Y3.1 «on the way» is complete; whether `FINISHED` is reached for a partly
   accepted delivery and whether `ADDITIONAL_SUPPLY` is then created.
2. Whether and when `factCount` (accepted) units appear in `getStocks` (`FIT`/`AVAILABLE`) — i.e. whether «units on the way = `planCount − factCount` of the not-finished `SUPPLY` requests» double-counts
   what is already in stock; what `surplusCount`, `shortageCount`, `defectCount`, `undefinedCount` add up to; whether `QUARANTINE` holds goods on acceptance.
3. Whether any stock report (`generateStocksOnWarehousesReport`) has a column for goods on the way: its columns are in a file not in the tree. (Costs a report generation of 1 per 2 minutes per
   business, `P paths/v2_reports_stocks-on-warehouses_generate.yaml:14-22`; read on a real cabinet only.)
4. Whether a multi-supply's parent request repeats its children's counters (double count), and whether the child request carries the same `targetLocation` as the parent.
5. Whether `targetLocation.serviceId` equals `warehouseId` of `getStocks` and `id` of `getFulfillmentWarehouses`.
6. How far back the list reaches; the maximum date interval; the default order and the default period when no body is sent; whether `requestDateFrom/To` with the requested delivery date drops a
   request whose delivery date was moved.
7. Whether the 1 000 an hour is counted per shop or per cabinet; whether one request appears under several shops of one cabinet.
8. Where in the cabinet the seller ticks the level «supplies-management:read-only», and what its cabinet name is; the exact `403` text when the level is missing (wyo's refusal reading looks for
   the words «Token does not have any of the scopes», `internal/marketplace/yandex/refusal.go:64`, `:90-93`).
9. The real page size of `getSupplyRequestItems` (`limit` allows 500, the answer's `items` is `maxItems: 100`, Y2.2); the real text of the `limit` parameter (an unexpanded template).
10. What an FBS / DBS / Express shop answers on these methods (they are FBY and LaaS only); whether a `LAAS` shop's requests are shown by the same methods in the same way.
11. Whether a request in `INVALID` or `CANCELLATION_REQUESTED` ever brings goods back to the seller (a `WITHDRAW` request for them), and whether a cancelled request's items still show a `factCount`.
12. How long after the goods are sent a request appears (the first status) and how often its status changes — how often wyo has to read to be useful; no refresh interval is written.
