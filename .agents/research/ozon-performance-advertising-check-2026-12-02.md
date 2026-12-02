# Ozon Performance API for wyo Stage 3 advertising: what Ozon's official page says (read 2026-12-02)

Scope: reading advertising spend only (Stage 3 of the high-level plan; the Seller API side is in
`.agents/research/ozon-sales-and-money-check-2026-12-02.md`, section I). wyo never creates, changes or stops a campaign and never sets a bid, so the write methods of the
page are not described here.

Conventions. «p.N» is the PDF page number (1 to 135). Russian text in «...» is quoted exactly as printed in the PDF. **Inference** marks
a reading that is not a quotation. **Not documented** means the PDF does not say it.

How the PDF was read. The PDF was printed by Chrome (Skia/PDF) and holds its text as glyph codes with a ToUnicode table per font. It was
decoded with a small standard-library script, kept for the day only like its output. No page could be
looked at as a picture (no renderer installed; the Read tool's PDF mode needs `pdftoppm`), so the text was checked against the third-party
copy instead. One limit of the decoding: in the code samples Chrome did not put the characters `:` and `.` into the text (the gaps
show as `¤` in the output). Where this matters it is stated: e.g. p.2 shows `Host¤ https¤//api-performance¤ozon¤ru`, which reads
`Host: https://api-performance.ozon.ru` (**Inference**, confirmed by p.26 and by the third-party copy).

## Sources

| What | Value |
|---|---|
| Official page (printed PDF) | `/home/igor/projects/wyo/docs/marketplaces/Ozon - Документация Ozon Performance API Dec 02 2026.pdf` |
| sha256 | `0d98b717641a748453df02911f0b99cfabf1d7307a479dcd237eaefadb3783ba` (re-computed 2026-12-02, matches) |
| Pages | 135 (PDF header: title «Документация Ozon Performance API», created by Chrome 158 / Skia, creation date 2026-12-02 15:28:10 UTC) |
| Address it was printed from | Not carried by the PDF (no footer or header address). Links inside it point to `https://docs.ozon.ru/...`, to the key page `https://seller.ozon.ru/app/settings/api-keys?currentTab=performanceApi` (p.1) and to three report-example ZIP files on `https://cdn.ozone.ru/s3/ozon-disk-api/techdoc/performance/api/report-examples/` (p.60). **Inference:** the page is `https://docs.ozon.ru/api/performance/` (the third-party copy's `x-source` names `https://docs.ozon.ru/api/performance/swagger.json`). |
| Version shown | «API (2.0)» (p.1) |
| Newest dated entry in the change list | «5 октября 2026» (p.4) |
| Official description file (saved 2026-12-02) | `docs/marketplaces/ozon_performance_swagger.json`, saved by the maintainer from his browser (the address `https://docs.ozon.ru/api/performance/swagger.json`); sha256 `fae1d1fbe6882009a54658eb7ea794a64040838008cb300e5ce49a821afda943`, 309 313 bytes; OpenAPI 3.0.0, `info.title` «Документация Ozon Performance API», `info.version` 2.0; read in section «The official file of 2026-12-02 against the PDF» |
| Third-party copy (NOT official) | `https://raw.githubusercontent.com/MissiaL/ozon-api/main/references/ozon-performance-openapi.json`, a copy kept for the day (319 140 bytes; its own `x-source`: `https://docs.ozon.ru/api/performance/swagger.json`, checked 2026-10-18, original sha256 `c0a023d3b3b221eba166aede9837754e573ab788303b6ae38841955db8e3b1c0`; the keeper enriched it, so it is not byte-identical to Ozon's file) and `index-performance.md` beside it |

## 1. Host and addresses

- Host: `api-performance.ozon.ru` (p.2: token request line `Host¤ https¤//api-performance¤ozon¤ru`; every example request on p.47 to p.134 has
  `Host: api-performance.ozon.ru:4…`, cut off at the page edge, **Inference:** `:443` — the third-party copy has the server
  `https://api-performance.ozon.ru:443`). Scheme https.
- Old host switched off: «С 15 января 2025 года хост performance.ozon.ru перестаёт работать. Перейдите на новый хост api-performance.ozon.ru.»
  (change-list entry «26 сентября 2024», p.25 to p.26).
- Every method path starts `/api/client/...` (one exception: the retired `POST /external/api/dynamic_budget`, p.16, not used).
- Addresses a spend reading would call (all on the one host):

| Step | Method and path | Page |
|---|---|---|
| token | `POST /api/client/token` | p.2 |
| campaign list | `GET /api/client/campaign` | p.47 |
| spend per campaign per day | `GET /api/client/statistics/expense` and `GET /api/client/statistics/expense/json` | p.78 to p.79 |
| daily figures per campaign | `GET /api/client/statistics/daily` and `.../daily/json` | p.80 |
| spend per product (SKU) per day, pay-per-click | `POST /api/client/statistics/products/sku` | p.90 to p.92 |
| campaign totals, pay-per-click | `GET /api/client/statistics/campaign/product` and `.../product/json` | p.76 to p.77 |
| banners totals | `GET /api/client/statistics/campaign/media` and `.../media/json` | p.74 to p.75 |
| asynchronous report create | `POST /api/client/statistics` (and `/json`), `.../statistics/video`, `.../statistic/products/generate`, `.../statistic/orders/generate`, `GET .../statistics/all_sku_promo/{orders,products}/generate` | p.59 to p.61, p.62, p.82 to p.88 |
| report status | `GET /api/client/statistics/{UUID}` | p.67 |
| report download | `GET /api/client/statistics/report` with the query parameter `UUID` | p.73 |

- Another host for the file: **Not documented.** The status answer's field `link` is described as «Относительная ссылка на отчёт в формате CSV.»
  (p.68, a relative link). p.73: «При успешном запросе ссылка на скачивание отчёта в формате CSV или ZIP появится в поле link при использовании
  метода «Статус отчета».» and the download is itself a method of the same host, `GET /api/client/statistics/report` (p.73), whose answer
  carries the report as `text/csv` (p.73, example header «text/csv; charset=UTF-8»). **Inference:** the download stays on `api-performance.ozon.ru`.
  The only other host in the PDF is `cdn.ozone.ru`, used for three static example ZIP files (p.60), not for reports.
- Redirect: **Not documented** (no 3xx anywhere in the PDF).

## 2. Credentials and the token

Getting the key (p.1, section «Введение»):
- «Чтобы использовать API отчётов по рекламным кампаниям Ozon, получите client_id и client_secret в вашем личном кабинете:»
  - «В личном кабинете перейдите на страницу Настройки → API-ключи.»
  - «При необходимости создайте сервисный аккаунт: нажмите Создать новый аккаунт.»
  - «Нажмите на название сервисного аккаунта.»
  - «Нажмите Добавить новый ключ.»
- The page's link on «Настройки → API-ключи» is `https://seller.ozon.ru/app/settings/api-keys?currentTab=performanceApi` (link annotation, p.1).
- The key belongs to a «сервисный аккаунт» (service account). Change-list entry «28 июня 2022», p.45: «Теперь получить client_id и client_secret
  можно в личном кабинете продавца. Добавили инструкцию в документацию.»
- Example client_id (p.2): `XYZ@advertising.performance.ozon.ru`.
- **Not documented:** who may create a service account or key (roles), whether a key expires, how many service accounts or keys may exist,
  whether a key can be limited to reading. The key-based path has no access levels in the PDF.

Token step (p.2, «Авторизация через API-ключ»):
- Request: `POST /api/client/token HTTP/1.1`, `Host: https://api-performance.ozon.ru`, `Content-Type: application/json`,
  `Accept: application/json`, body fields `client_id`, `client_secret`, `grant_type` with the example value `client_credentials`.
- Answer: «Сервис авторизации вернёт токен с указанием периода его действия в секундах:» with fields `access_token` (a JWT-looking string),
  `expires_in` = `1800`, `token_type` = `Bearer`. So the example token lives 1800 s = 30 minutes. Whether 1800 is fixed: **Not documented**
  (the PDF shows it only as an example value).
- Use: «Выполните запросы с помощью авторизационного токена. Если срок действия токена истёк, получите новый.» (p.1). The way the token is
  sent is printed for the OAuth case: `Authorization: Bearer ACCESS_TOKEN` (p.2); every example request on the method pages shows
  `Authorization: Bearer eyJhbGciO…`.
- Error for a wrong or expired token (status, body): **Not documented.**

OAuth alternative (p.2): «Доступно только продавцам из России.» «Чтобы получить OAuth-токен для доступа к Performance API, создайте частное
или публичное приложение и выдайте ему доступ к вашему личному кабинету.» «Используйте OAuth-токен с методами Performance API согласно уровням
доступа, которые вы назначили приложению.» Links to `https://docs.ozon.ru/api/applications/` (private and public application sections); those
documents are not in this PDF, so the names of the access levels (and whether a read-only level exists) are **Not documented** here.
Added «6 апреля 2026» (p.8).

## 3. Limits

p.3, section «Лимиты на запросы»:
- «Общий лимит на количество запросов в сутки — 100 000.» (the page does not say per what: per account, per organisation or per client_id —
  **Not documented**).
- Campaign work limits (create, copy, budget change, adding products, bid change; p.3) concern write methods, not reading. They were added
  «4 сентября 2026» («Введём лимиты 14 сентября 2026 года.», p.5) and updated «5 октября 2026» (p.4).
- Statistics exports (p.3 to p.4): «Лимиты на выгрузки статистики проверяются в начале формирования отчёта. Лимиты действуют для отчётов из
  раздела Статистика. Одна рекламная кампания = одна выгрузка. Если в запросе несколько кампаний, это считается как несколько выгрузок.
  Лимит на количество выгрузок в сутки рассчитывается по формуле: количество активных кампаний × 240 — но не больше значения из таблицы ниже.»

| Limit (p.4) | Value |
|---|---|
| «Лимит на количество дней в выгрузке.» | 62 |
| «Лимит на количество кампаний в отчёте.» | 10 |
| «Лимит на количество одновременных выгрузок с аккаунта.» | 1 |
| «Лимит на количество выгрузок за 24 часа с аккаунта.» | 2000 |
| «Лимиты на количество одновременных выгрузок по организации.» | 5 |
| «Лимит на количество выгрузок за 24 часа в рамках организации.» | 2000 |

  (raised to 2000 on «5 марта 2024», p.32.)
- «Не расходует лимиты Performance API.» is printed under exactly two methods: `GET /api/client/statistics/campaign/product` (p.76) and
  `POST /api/client/statistics/products/sku` (p.91). Not printed under `expense`, `daily`, `campaign/media`, or the asynchronous generators.
  Whether those synchronous methods count against the 100 000 a day or against the exports limits: **Not documented.**
- Answer when a limit is hit (status, headers, wait time, retry hint): **Not documented.** No 429 appears in the PDF.
- **Inference:** one account may run only 1 export at the same time, so exports must be asked one after the other; with 10 campaigns in one
  request the request counts as 10 exports.

## 4. Methods that give spend

Time zone and date format. p.59: «Даты в отчётах рекламного кабинета группируются по московскому времени.» Query dates `dateFrom`/`dateTo` are
«в формате ГГГГ-ММ-ДД. Например: 2019-02-10.» and `from`/`to` are «в формате RFC3339» (p.75, p.77). Status timestamps are UTC (p.68:
«часовой пояс UTC»). Units: reports say «расход в рублях» (p.75, p.77, p.81); `expense` of `products/sku` is «Расход в рублях.» (p.92); campaign
budgets are «одна миллионная доля рубля, округляется до копеек. Например, значение 1 000 000 в параметре равно 1 рублю.» (p.51). VAT: the PDF
says nothing (**Not documented**; the third-party copy's sample CSV header says «с НДС», see section «Where the third-party copy differs»).
How far back data can be asked: **Not documented** except the 62 days per export (p.4, p.60) and the entries below. When a day's figures
are final: **Not documented.**

### 4.1 `GET /api/client/statistics/expense` — spend per campaign per day, with bonus and subscriber-account split (p.78 to p.80)
- Title: «Статистика по расходу кампаний».
- Query: `campaignIds` (array of uint64, optional; «Если поле пустое, в ответе будет статистика по всем кампаниям в указанном промежутке времени.»),
  `dateFrom`, `dateTo` (YYYY-MM-DD, optional). «Если в запросе не указаны значения полей dateFrom и dateTo, то в ответе будет статистика за
  последние 7 дней.»
- «Формат отчёта — CSV.» «Чтобы запросить отчёт в формате JSON, добавьте в адрес метода /json и отправьте запрос по адресу
  /api/client/statistics/expense/json.»
- «Отчёт содержит: идентификатор кампании, дата, название, расход, расход с абонентского счёта, расход бонусов.» (p.79)
- Answer schema shown: 200 «Статистика по расходу кампаний», one string field `contentType` «Формат отчёта.» (p.80). **Inference:** the method
  answers with the report itself (no UUID step); the column names of the JSON are **Not documented**.
- Which campaign types it covers: **Not documented.** Limit cost: **Not documented** (no «Не расходует лимиты» note).

### 4.2 `GET /api/client/statistics/daily` — figures per campaign per day (p.80 to p.81)
- Same query as 4.1 (default «за последние 7 дней»), CSV or `/api/client/statistics/daily/json`.
- «Отчёт содержит: идентификатор кампании, название кампании, дата, показы, клики, расход в рублях, заказы в штуках, заказы в рублях.»

### 4.3 `POST /api/client/statistics/products/sku` — spend per SKU per day, pay-per-click (p.90 to p.92)
- Title: «Получить статистику по товарам в оплате за клик». Added «8 июня 2026» (p.5): «Добавили метод для получения статистики по товарам
  для кампании с оплатой за клик.» «Не расходует лимиты Performance API.» (p.91)
- JSON body: `campaignIds` (array of uint64, «Список идентификаторов кампаний.»), `dateFrom` (YYYY-MM-DD, «Дата начала периода статистики,
  не раньше предыдущего дня.»), `dateTo` (YYYY-MM-DD, «Дата окончания периода статистики.»).
- 200 answer, `rows` (array, «Статистика по товарам.»), each row (p.91 to p.92): `avgCpc` «Средняя стоимость клика в рублях.»; `campaignId`
  «Идентификатор кампании.»; `clicks` «Количество кликов.»; `ctr` «Отношение числа кликов к числу показов — CTR.»; `date` «Дата, за которую
  посчитана статистика.»; `dateAdded` «Дата добавления кампании.» (date-time); `drr` «Доля рекламных расходов — ДРР.»; `expense` «Расход в рублях.»
  (string); `modelOrders` «Количество заказов модели.»; `modelSales` «Стоимость заказов модели в рублях.»; `orders` «Количество заказов.»;
  `price` «Цена товара в рублях.»; `sales` «Стоимость заказов в рублях.»; `sku` «Идентификатор товара в системе Ozon — SKU.»; `toCart`
  «Количество добавлений товара в корзину.»; `views` «Количество показов.»
- **Inference:** this is spend per campaign + SKU + date, JSON, synchronous. The caveat «не раньше предыдущего дня» (can mean the start date
  may not be earlier than yesterday, i.e. only yesterday and today can be asked) is ambiguous: see «Not documented».
- Campaign types: the title says pay-per-click («оплата за клик»); nothing said about other types.

### 4.4 `GET /api/client/statistics/campaign/product` — pay-per-click campaign totals (p.76 to p.78)
- Title «Статистика по кампании / Оплата за клик»; «Не расходует лимиты Performance API.» (p.76). Query `campaignIds`, `from`, `to`, `dateFrom`, `dateTo`
  (all optional). If all four date fields are filled, `dateFrom`/`dateTo` win (p.76). CSV or `/json`.
- «Отчёт содержит: идентификатор кампании, название кампании, тип объекта, статус кампании, недельный бюджет в рублях, бюджет в рублях, расход в
  рублях, показы, клики, количество добавлений товара в корзину, отношение числа кликов к числу показов (CTR), средняя цена клика в рублях,
  заказы в штуках, заказы в рублях, доля рекламных расходов (ДРР), тип продвижения, места размещения для спецразмещения.» (p.77)
- Per campaign over the period; no date column listed (**Inference**).

### 4.5 `GET /api/client/statistics/campaign/media` — banner campaign totals (p.74 to p.76)
- Same query as 4.4. «Отчёт содержит: идентификатор кампании, название кампании, формат кампании, статус кампании, дневной бюджет в рублях,
  бюджет в рублях, расход в рублях, показы, клики, средняя цена 1000 показов в рублях, … (CTR), средняя цена клика в рублях, заказы в штуках,
  заказы после просмотра в штуках, сумма заказов после просмотра, доля рекламных расходов (ДРР), сумма заказов, тип оплаты, тип бюджета.» (p.74 to p.75)

### 4.6 Asynchronous generators (flow in section 5)
- `POST /api/client/statistics` — «Статистика по кампании» (p.59 to p.61): body `campaigns` (required, array of uint64), `from`/`to` (RFC 3339) or
  `dateFrom`/`dateTo` (YYYY-MM-DD; «Если заполнены все четыре поля, в ответе будет статистика по временному промежутку из полей dateFrom и dateTo»),
  `groupBy` (default `NO_GROUP_BY`; `DATE` by day, `START_OF_WEEK`, `START_OF_MONTH`). «Максимальный период, за который можно получить отчёт — 62
  дня.» The columns are **not listed** in the PDF; the page links three ZIP examples (banners and native banners, video banners, pay-per-click)
  on `cdn.ozone.ru` (p.60, not downloaded). Description updated «6 августа 2026» (p.5).
- `POST /api/client/statistics/video` — «Статистика по показам видеобаннера» (p.62 to p.64). «Отчёт содержит: … заказы; расход.» (p.62), dates
  `dateFrom`/`dateTo` (YYYY-MM-DD), `groupBy` as above.
- `POST /api/client/statistics/attribution` — «Отчёт по заказам» (orders on banners; p.64 to p.66): columns have no spend field (name, campaign
  id, period, SKU, product names, number of orders, revenue in roubles, model orders, model revenue, attribution type).
- Pay-per-order («Оплата за заказ», CPO), selected products: `POST /api/client/statistic/products/generate` (p.84 to p.85, body `from`, `to`
  RFC 3339): «Отчёт содержит: период отчёта; SKU; артикул; наименование; категорию; продвижение; цену товара, ₽; ставку, %; ставку, ₽; количество
  заказов; сумму заказов, ₽; расход, ₽; продажи («Оплата за клик»), ₽; расход («Оплата за клик»), ₽; заказы («Оплата за клик»), шт; в корзину;
  ДРР, %; последнее изменение.» — spend per SKU for the period, no date column listed. `POST /api/client/statistic/orders/generate` (p.82 to
  p.83): «период отчёта; дату; ID заказа; номер заказа; SKU; SKU продвигаемого товара; артикул; наименование; источник заказа; количество;
  стоимость, ₽; ставку, %; ставку, ₽; расход, ₽.» — spend per order, with date and SKU.
- Pay-per-order, all products («все товары», since «19 марта 2026», p.8): `GET /api/client/statistics/all_sku_promo/products/generate` (p.87 to
  p.88, query `timeBounds.from`, `timeBounds.to`, RFC 3339): «Отчёт содержит: дату; статус продвижения: включено или выключено; расход, ₽; продажи
  из поиска, ₽; продажи из рекомендаций, ₽; количество заказов из поиска; количество заказов из рекомендаций.» — spend per date, no SKU column
  listed (**Inference:** total of all products). `GET /api/client/statistics/all_sku_promo/orders/generate` (p.85 to p.87): «период отчёта; дату;
  идентификатор заказа; номер заказа; SKU; SKU продвигаемого товара; артикул; название товара; количество; стоимость, ₽; стоимость продажи, ₽;
  ставку, %; ставку, ₽; расход, ₽.»
- Search phrases `POST /api/client/statistics/phrases` (p.89 to p.90): «Метод находится на стадии тестирования.» pay-per-click, placement
  `PLACEMENT_TOP_PROMOTION` only; start date «не может быть раньше 1 февраля 2025 года»; columns not listed.
- Which campaign type is which (names): `advObjectType` `SKU` = «Оплата за клик», `BANNER` = «Баннерная рекламная кампания», `SEARCH_PROMO` = «Оплата
  за заказ», `VIDEO_BANNER` = «Видеобаннер» (p.47, p.50); `paymentType` `CPC` «за клики», `CPM` «за показы», `CPO` «за заказы» (p.49); names in the
  change list: «Трафареты и вывод в топ» became «Оплата за клик» (entry «1 сентября 2025», p.15); «Продвижение в поиске» became «Оплата за заказ» (entry
  «24 июля 2025», p.19 to p.20); `PLACEMENT_OVERTOP` = «поиск и главная (Спецразмещение)» (p.52). Spend methods for «Спецразмещение», «Вывод в топ»
  (`PLACEMENT_TOP_PROMOTION` = «поиск») and the pay-per-click placements go through the pay-per-click methods; the PDF does not state this
  in one sentence (**Inference**).

### 4.7 Spend per level, summary
- Per campaign per day: 4.1 (`expense`), 4.2 (`daily`).
- Per SKU per day: 4.3 (pay-per-click only). Pay-per-order per SKU: for the period (4.6 products/generate) or per order (orders/generate).
- Per campaign for the whole period only: 4.4, 4.5.

## 5. The asynchronous report flow (p.59 to p.61, p.67 to p.68, p.73)

p.59: «Для получения отчёта кампании: Отправьте запрос на генерацию отчёта. Получите сгенерированный отчёт по UUID запроса.» p.60: «Performance API
асинхронный. Поэтому в результате запроса будет не сам отчёт, а уникальный идентификатор отправленного запроса, с помощью которого можно
проверить статус формирования отчёта и скачать отчёт. Формат отчёта — CSV.»
1. Create: the `POST`/`GET` generator of section 4.6. Answer 200: `UUID` «Уникальный идентификатор отправленного запроса.» and `vendor` (boolean,
   «true, если запрашивается отчёт с аналитикой внешнего трафика.»; absent in the all-SKU generators, p.87 to p.88). JSON form: add `/json` to the
   path (e.g. `/api/client/statistics/json`, p.60).
2. Status: `GET /api/client/statistics/{UUID}` (p.67 to p.68). Answer: `UUID`; `state` default `NOT_STARTED`, values `NOT_STARTED` «запрос ожидает
   выполнения», `IN_PROGRESS` «запрос выполняется в данный момент», `ERROR` «выполнение запроса завершилось ошибкой», `OK` «запрос успешно
   выполнен»; `createdAt` («часовой пояс UTC»); `updatedAt` («часовой пояс UTC»); `request` («Структура исходного запроса.»); `error` («Краткое
   описание возникшей ошибки.», present on error); `link` («Относительная ссылка на отчёт в формате CSV.», present on success); `kind` (`STATS`,
   `SEARCH_PHRASES`, `ATTRIBUTION`, `VIDEO`). Polling interval, expected duration: **Not documented**. The external-traffic status method
   (`/api/client/vendors/statistics/{UUID}`, p.132 to p.134) has two more states, `TIMEOUT` and `CANCEL`; the normal status method shows four.
3. Download: `GET /api/client/statistics/report?UUID=...` (p.73): «Формат отчёта в заголовке ответа указан в поле content-type. Формат зависит от
   того, сколько кампаний в поле campaigns исходного запроса: CSV — если в списке одна кампания. ZIP-архив — если в списке несколько кампаний.
   Каждый файл соответствует одной кампании из списка. Имя файла вида <идентификатор кампании>.csv.» Response headers shown: `content-type`
   (example «text/csv; charset=UTF-8») and `x-o3-trace-id`. 404 «Некорректный UUID» (p.74).
4. Listings: `GET /api/client/statistics/list` (p.69 to p.70, «отчётов, которые сгенерированы через интерфейс рекламного кабинета») and
   `GET /api/client/statistics/externallist` (p.71 to p.72, «которые сгенерированы через API сервисными аккаунтами»); query `page`, `pageSize`;
   answer `items` and `total`. `externallist` was added «11 октября 2024» (p.25).
- File format: CSV (one campaign) or ZIP of CSV files (several campaigns); JSON through the `/json` path variant. XLSX: not mentioned.
- How long a ready report is kept: **Not documented.** Columns of the `POST /statistics` CSV: **Not documented** in the PDF (only the example ZIPs).
- «Изменили структуру заголовков и тела ответа.» for `GET /api/client/statistics/report` on «4 апреля 2025» (p.22): the header/body layout of the
  report answer changed then.

## 6. Campaign list: `GET /api/client/campaign` (p.47 to p.53)
- Query (p.47 to p.48): `campaignIds` (array of uint64; «Если поле пустое, информация будет отдана по всем кампаниям.»), `advObjectType`
  (`SKU`, `BANNER`, `SEARCH_PROMO`, `VIDEO_BANNER`), `state` (default `CAMPAIGN_STATE_UNKNOWN`; values `RUNNING`, `PLANNED`, `STOPPED`, `INACTIVE`,
  `ARCHIVED`, `MODERATION_DRAFT`, `MODERATION_IN_PROGRESS`, `MODERATION_FAILED`, `FINISHED`), `page` («Номер страницы. Пагинация начинается с
  единицы.»), `pageSize` («Размер страницы.»). `page`/`pageSize` added «10 июня 2025» (p.20). Default and maximum `pageSize`: **Not documented.**
- Answer 200: the schema shows one field, `list` (array, «Список кампаний.»), no total and no `page` echo (p.48). Each item (p.48 to p.53): `id`
  (campaign id, string uint64), `paymentType` (`CPC`, `CPM`, `CPO`), `title`, `state`, `advObjectType`, `fromDate`, `toDate`, `autostopStatus`
  (`AUTOSTOP_STATUS_NONE`, `_ENABLED`, `_DISABLED`, `_STOPPED`; «баллы» = points), `isAutocreated`, `budget`, `dailyBudget`, `weeklyBudget` (all
  millionths of a rouble), `placement` (`PLACEMENT_PDP`, `_SEARCH_AND_CATEGORY`, `_TOP_PROMOTION`, `_OVERTOP`, `_TAKEOVER`, `_TILE_MAIN`),
  `productAutopilotStrategy`, `autopilot`, `createdAt`, `updatedAt` (RFC 3339), `productCampaignMode`.
- `GET /api/client/campaign/{campaignId}/objects` (p.53 to p.54): «Метод для получения списка продвигаемых объектов в кампаниях «Оплата за клик»,
  «Баннеры» и «Видеобаннеры». Чтобы получить товары в кампании «Оплата за заказ», используйте POST /campaign/search_promo/v2/products.» Answer
  `list[].id`: «SKU — для рекламы товаров в спонсорских полках и в каталоге; числовой идентификатор — для баннерных кампаний.»

## 7. Bonuses and subscriber account
- `expense` (4.1) reports three spend columns: «расход, расход с абонентского счёта, расход бонусов» (p.79): spend paid from the subscriber account
  and spend paid by bonuses are separate columns. How «расход» relates to the other two (total or remainder): **Not documented**. «Агентский
  счёт» (agency account): the word does not occur in the PDF.
- `GET /api/client/products_with_bonuses` (p.58 to p.59, added «18 ноября 2025», p.10): «Возвращает список SKU товаров, на которые начислены
  бонусы. За клик на товар в первую очередь тратятся начисленные на него бонусы. Если бонусы кончились, тратится общий бюджет кампании.» Answer
  `skus` (array of uint64).
- Auto-created campaigns and «баллы» (points): `autostopStatus` (p.50): «AUTOSTOP_STATUS_ENABLED — кампания создана автоматически и остановится,
  когда кончатся баллы.»
- `products/sku` (4.3) has only a single `expense` column; no bonus split there (p.92).

## 8. Deprecation, beta, switch-off, dated changes
- Change list (section «Обновления») runs from p.4 to p.46: 76 dated entries, newest «5 октября 2026» (p.4), oldest «27 сентября 2021» (p.46).
- Entries touching reading spend: «5 октября 2026» limits on campaigns updated (p.4); «4 сентября 2026» campaign limits added, in force from
  14 сентября 2026 (p.5); «6 августа 2026» `POST /api/client/statistics` description updated (p.5); «8 июня 2026» `GET .../statistics/campaign/product`
  description updated and `POST .../statistics/products/sku` added (p.5); «20 января 2026» «Изменили содержание отчётов в описании методов.» for
  `statistics/video`, `attribution`, `campaign/media`, `expense`, `daily`, `campaign/product`, `statistic/orders/generate`,
  `statistic/products/generate`, `POST /api/client/statistics` (p.9); «18 ноября 2025» `products_with_bonuses` added (p.10); «31 октября 2025»
  `statistic/products/generate` description updated (p.11); «29 октября 2025» `campaign/product` description updated (p.11); «4 апреля 2025»
  `statistics/report` headers and body structure changed (p.21 to p.22); «1 апреля 2025» `campaign/product` description updated (p.22); «28 ноября 2024»
  «Добавили недельный бюджет в отчёт» for `campaign/product` (p.24); «11 октября 2024» `externallist` added (p.25); «21 декабря 2023» «Добавили в
  описание методов информацию о JSON-формате отчётов.» (p.37); «5 марта 2024» export limits raised to 2000 (p.32).
- Host switch-off: `performance.ozon.ru` stopped working on 15 января 2025 (p.26).
- Beta: `POST /api/client/statistics/phrases` «Метод находится на стадии тестирования.» (p.89).
- «Deprecated» marks seen on methods unrelated to reading spend: `POST /api/client/search_promo/bids/recommendation` (p.118), the dynamic-budget method
  (entry «19 августа 2025»: «Метод устаревает и будет отключён 1 сентября 2025 года.», p.16).
- «Брендовая полка перестала работать» (entry «1 июля 2024», p.30): brand shelf methods are gone.
- No deprecation of any method in sections 1 to 7 is shown.

## 9. Errors (the methods of sections 2 to 6)
- Every method has a tab «default Ошибка запроса» (p.47 and on) but the PDF shows no body, status code or field for it (collapsed in the print).
- Documented codes: only `404` «Некорректный UUID» on `GET /api/client/statistics/report` (p.74; change-list «11 августа 2022»: «Добавили описание
  ошибки некорректного UUID в ответ метода», p.41), and the 200 answers. The status method reports an error inside a 200 answer: `state` = `ERROR`
  plus the string field `error` (p.67 to p.68).
- **Not documented:** 400, 401 (wrong key or expired token), 403, 429 (limits), 5xx, and any error body shape.

## 10. Does Performance spend also appear in Seller API finance charges?
**Not documented.** The PDF never mentions the Seller API, finance transactions, «начисления» or balance. The words «Seller» and «транзакц» do
not occur in it. Neither a statement that the spend appears there nor one that it does not.

## The official file of 2026-12-02 against the PDF

Read 2026-12-02 as JSON (`python3`, standard library), each point checked against the PDF:

- **The same document.** `servers` is `https://api-performance.ozon.ru:443` (the PDF's cut-off `:4…`); 47 paths and 48 methods, the same
  paths as the PDF's method lines; the tags `Intro`, `Token`, `OAuth-token`, `Limits`, `News`, `Campaign`, `Statistics`, `Ad`, `Product`,
  `Search-Promo`, `Vendor`; the newest change entry of `News` is «5 октября 2026», as on p.4. 98 schemas.
- **Two requests are described only in text, not as methods:** `POST /api/client/token` exists only inside the section `Token` (the request
  and the answer as a code sample, with the example `client_id` «XYZ@advertising.performance.ozon.ru», a shortened example `client_secret`
  and a shortened example token), so a generator makes no method for it; the JSON forms («Чтобы запросить отчёт в формате JSON, добавьте в
  адрес метода `/json`») are not paths either — `/api/client/statistics/expense/json` and `/api/client/statistics/daily/json` are absent.
- **The methods of the spend readings and their names in the file:** `GET /api/client/campaign` `ListCampaigns`; `GET
  /api/client/statistics/expense` `GetCampaignExpense` (parameters `campaignIds`, `dateFrom`, `dateTo`); `POST
  /api/client/statistics/products/sku` `SearchPromoProductsSKUStatistics2`; `POST /api/client/statistic/orders/generate`
  `SearchPromoOrdersReportSubmitRequest`; `GET /api/client/statistics/all_sku_promo/orders/generate` `GenerateAllSkuPromoOrdersReport`
  (parameters `timeBounds.from`, `timeBounds.to`); `GET /api/client/statistics/{UUID}` `StatisticsCheck`; `GET /api/client/statistics/report`
  `DownloadStatistics` (answers `200` `text/csv` «Строки отчёта.», `404` and `default`). `daily`, `campaign/product`, `campaign/media`,
  `statistic/products/generate` and `all_sku_promo/products/generate` are there too.
- **What it settles:** the body of an error — every method's `default` answer and the download's `404` is `rpcStatus`, an object with one
  text field `error` «Описание ошибки.» (example `{"error": "text"}`); gap 1 keeps only the statuses. `link` of the status answer is
  «Относительная ссылка на отчёт в формате CSV. Поле присутствует, если запрос выполнен успешно.»
- **What it does not settle:** the answer of `GetCampaignExpense` is given as `application/json` with the schema `extstatStatisticsReport`,
  one field `contentType` «Формат отчёта.», while its description says «Формат отчёта — CSV»; no column of the CSV is named (gap 6 stays).
- **Methods that are not `GET`:** 26 of the 48. Of them 13 change the cabinet (their titles: «Создать кампанию с оплатой за клики»,
  «Активировать кампанию», «Выключить кампанию», «Параметры кампании» (`PATCH`), «Добавить товары в кампанию», «Обновить ставки товаров»
  (`PUT`), «Удалить товары из кампании», «Установить ставку на товар», «Включить продвижение товара в оплате за заказ», «Отключить
  продвижение товара в оплате за заказ», «Удалить товар из продвижения в оплате за заказ», the two of the promotion «Морковск»); 2 only
  compute («Рассчитать минимальный бюджет кампании», «Минимальная ставка для товаров по SKU»); the other 11 ask for a
  report or a list with `POST` («Статистика по кампании», «Получить отчёт по заказам в оплате за заказ — выбранные товары», «Получить
  статистику по товарам в оплате за клик», «Список товаров в продвижении в оплате за заказ», …). **Inference** from the titles, since the
  file marks no method as reading or writing.

## Where the third-party copy differs

The third-party file lists the same 47 paths as the PDF (checked by comparing the method lines of the PDF with the file's `paths`; no path
only in one of them), the same 76 dated change-list entries with the same newest entry «5 октября 2026», and the same limits table, token
description, `expense`, `daily`, `campaign/product`, `products/sku` and report texts (compared against the extracted text). Differences:
- The copy contains things the PDF shows cut off or collapsed:
  - the full server `https://api-performance.ozon.ru:443` (PDF: `:4…`);
  - the colons and dots of the code samples (the PDF text loses them);
  - the error schema: default answer `{"error": "text"}` (object with one string field `error`, «Описание ошибки.») and for the report download `404`
    the example `{"error": "report not found"}` (the PDF shows «Некорректный UUID» only);
  - the full sample CSV of `GET /api/client/statistics/report`, whose header names the spend column «Расход, Р, с НДС» and the first line
    «Кампания по продвижению товаров № 13883040, период 03.01.2025-03.01.2025»; the PDF's sample is cut after «sku; Название товара; Цена» (p.73).
    This is the only place in either file that mentions VAT, and it is a sample of one report type (pay-per-click campaign), not a rule.
- The PDF holds nothing the copy lacks that matters here; its change list stops at the same date as the copy (taken 2026-10-18), so the page showed
  no new change entry between 2026-10-18 and 2026-12-02 (**Inference**).
- The copy's `GET /api/client/campaign` answer schema has only `list`, like the PDF.
- The copy is a different kind of object (OpenAPI file enriched by its keeper with tags and `x-ozon-section`); nothing in it overrides the PDF.

## Not documented — checks on the first real account

1. Token errors: HTTP status (the body is `rpcStatus` `{"error": …}`, «The official file of 2026-12-02») for a wrong `client_secret`, a wrong `grant_type`, an expired token, a missing `Authorization` header.
2. Whether `expires_in` is always 1800, and whether a refresh before expiry returns a new token or the old one.
3. Who may create a service account and a key (which cabinet roles), the maximum number of service accounts/keys, whether a key expires, and
   whether any key can be limited to reading (the PDF names access levels only for OAuth applications, and not which).
4. The answer when a limit is met (status, headers such as `Retry-After`, wait time) for the 100 000 a day, the export count, the 1 simultaneous
   export per account.
5. Whether the 100 000 a day is per client_id, per organisation, or per account, and whether the synchronous reads (`expense`, `daily`,
   `campaign/media`, `campaign/product`, `products/sku`, campaign list) count toward it.
6. Whether `expense`, `daily`, `campaign/media`, `campaign/product` count as «выгрузки» (the 10-campaign, 62-day, 1-at-a-time limits), whether they
   answer with the report itself (the schema shows one string field `contentType`), and their JSON column names.
7. What `products/sku` «Дата начала периода статистики, не раньше предыдущего дня.» means in practice: whether older days than yesterday are
   refused, and with what status; how many days back `expense` and `daily` answer.
8. VAT: whether `расход` (all methods) includes VAT; the unit of `расход` in `expense` (roubles?), decimal separator in CSV, string numbers in JSON.
9. Which campaign types `expense` and `daily` cover (pay-per-click, pay-per-order, banners, video banners, all-products pay-per-order) and the
   campaign id of the all-products pay-per-order promotion (the PDF gives it no id).
10. How `расход`, `расход с абонентского счёта` and `расход бонусов` add up; whether a bonus-only day shows `расход` > 0.
11. Time zone of the date column in the CSV/JSON of each method (the PDF says only that dates are grouped by Moscow time, p.59), and the time of
    day at which the previous day's figures stop changing.
12. How long a ready report stays available; the exact `link` value (path form, whether it repeats `/api/client/statistics/report?UUID=`); whether any
    redirect or file host other than `api-performance.ozon.ru` occurs.
13. The CSV columns of `POST /api/client/statistics` for each campaign type (the three example ZIPs on `cdn.ozone.ru` are linked but were not fetched).
14. Default and maximum `pageSize` of `GET /api/client/campaign`; whether `ARCHIVED` and `FINISHED` campaigns come when `state` is not set (default
    value is `CAMPAIGN_STATE_UNKNOWN`); whether paging is needed for a typical seller.
15. Whether the pay-per-order spend is also charged in the Seller API finance transactions (to avoid counting twice) — nothing in this PDF says.
16. Spend per SKU per day for pay-per-order campaigns: whether `statistic/orders/generate` (spend per order, with date and SKU) is the only way,
    and whether the all-products promotion has any per-SKU spend.

## Chosen methods for reading spend (proposal from the PDF; wyo never calls a write method)

| Method | Gives what | Per campaign / day / product (SKU) | Limit cost (as documented) |
|---|---|---|---|
| `POST /api/client/token` | access token, `expires_in` 1800 | - | Not documented |
| `GET /api/client/campaign` | campaign ids, titles, `state`, `paymentType`, `advObjectType`, `placement` | per campaign | Not documented |
| `GET /api/client/statistics/expense/json` | spend, spend from the subscriber account, spend by bonuses | per campaign per day; no product | Not documented (no «Не расходует лимиты» note); counts toward the 100 000 a day, if it does, Not documented |
| `GET /api/client/statistics/daily/json` | impressions, clicks, spend in roubles, orders | per campaign per day | Not documented |
| `POST /api/client/statistics/products/sku` | per SKU: `expense`, clicks, views, orders, sales, `drr` | per campaign + SKU + day; pay-per-click only | «Не расходует лимиты Performance API.» |
| `GET /api/client/statistics/campaign/product/json` | campaign totals, spend in roubles | per campaign for the period; pay-per-click | «Не расходует лимиты Performance API.» |
| `POST /api/client/statistic/products/generate` then status then download | spend per SKU for the period (pay-per-order, selected products) | per SKU for the period | counts as exports (1 per campaign; 1 at a time per account; 62 days max) — **Inference** |
| `GET /api/client/statistics/all_sku_promo/products/generate` then status then download | spend per date (pay-per-order, all products) | per day; no SKU column listed | counts as exports — **Inference** |
| `GET /api/client/statistics/campaign/media/json`, `POST /api/client/statistics/video` | banner / video banner spend | per campaign | Not documented / as exports |
