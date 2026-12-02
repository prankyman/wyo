# Money: the marketplaces' financial reports read once a day — final numbers in place of the preliminary ones, and delivery, storage, acceptance, fines and every other charge, 12 months back

> **Plan 11** of the marketplace connector (product name **wyo**), repository `https://github.com/prankyman/wyo` (`~/projects/wyo`;
> paths without a prefix are from its root). **Part 2 of 3 of Stage 3** of the high-level plan
> `.agents/plans/Marketplace_connector_plan.md` («the marketplaces' commissions, logistics … read in»; «money rows once a day»). Written
> 2026-12-02. It starts after the release of Plan 10
> (`.agents/plans/wyo-sales-returns-order-prices-cost-price-and-the-profit-page-with-preliminary-numbers.md`), whose terms, page
> «Прибыль», profit function and tables it builds on; its section «Today» is checked again on the day it starts. Part 3 is Plan 12
> (`.agents/plans/wyo-advertising-spend-read-from-the-three-marketplaces-with-the-optional-ozon-advertising-key.md`).
>
> Research: **WSM** — `.agents/research/wildberries-sales-and-money-check-2026-12-02.md` (section C, the weekly report); **OSM** —
> `.agents/research/ozon-sales-and-money-check-2026-12-02.md` (sections A2, B, F); **YSM** —
> `.agents/research/yandex-market-sales-and-money-check-2026-12-02.md` (sections B, F, G). A gap is cited by its number in the file's list
> «Not documented».
>
> **Branch** `feat/money-financial-reports-and-every-charge`. One plan = one branch = one squashed commit = one pull request. The commit is
> `feat:` — never `feat!:` and never a `BREAKING CHANGE:` footer: the plan only reads, and nothing a seller had changes. **One database
> migration**, the next free number at the start. Constitution: principle XIV «Sales and money» (Plan 10) widened, **MINOR**.

**Every AI agent implementing this plan follows the `AGENTS.md` principles, global (`~/.agents/AGENTS.md`) and project (`AGENTS.md`),
reads `.specify/memory/constitution.md` and `.agents/backlog.md` first, and uses the repository's testing skills for all test work:
`go-testing` (`.agents/skills/go-testing/SKILL.md`) for Go, `sveltekit-testing` (`.agents/skills/sveltekit-testing/SKILL.md`) for the
interface, `smoke-testing` (`.agents/skills/smoke-testing/SKILL.md`) for the smoke test.** Only the main agent runs `pnpm precommit`,
whole-codebase checks and full test suites; a subagent runs only its own test files and lints only its own changed files; at most
3 subagents at once; every subagent prompt repeats these two rules and the rule "everything is a component and is reused". **An issue
found on the way is fixed in this plan at once** (constitution, «Plan Implementation Workflow», step 2), and the report lists it under
«Found while implementing».

## Terms used below

- The terms of Plan 10 (a sale, a return, revenue, payout, the marketplace's charges, preliminary and final numbers, the cost price,
  profit, money in kopecks).
- **A money document** — what a marketplace gives as its own account of money, read whole: at Wildberries **a weekly realization report**
  («Детализация к отчёту реализации», `period` `weekly`, WSM C); at Ozon **the accruals of one day** (`/v1/finance/accrual/by-day`, OSM A2);
  at Яндекс Маркет **a report «Отчет по стоимости услуг»** for a span of days (`generateUnitedMarketplaceServicesReport`, YSM B1).
- **A charge without a product** — a charge the document does not tie to a product: a subscription, a fine for the shop, a storage charge
  without a product number. It counts in the marketplace's and the business's profit and in no product's.
- **The control total** — a sum the marketplace itself gives for a document or a period, against which wyo checks its own sum of the
  document's rows: Wildberries' «Итого к оплате» of each report, Ozon's balance of a period.

## The maintainer's request and answers — nothing is open

- 2026-11-17, register item 2, and the answers of 2026-12-02 written in Plan 10 («The maintainer's request and answers»): this plan is the
  second of the three («3»); profit is shown before and after tax («with tax»); the past is read back 12 months wherever the marketplace
  keeps it («12 months»).
- 2026-11-29: wyo only reads; no fulfilment centre's charges (register item 44).
- 2026-11-17, still true: no real account — everything is built and tested against the fakes.

## Today (to be checked again on the day the plan starts)

- **After Plan 10:** `sales.read` and `sales.named` are supported; `MoneyRead Capability = "money.read"` is named and unsupported
  (`internal/marketplace/contract.go`); every amount on «Прибыль» is preliminary; the tables `sales` and `sale_charges` hold the quick
  readings; Wildberries' sales reach back 90 days.
- **Wildberries:** the token check reads the category «Финансы» (bit 13, code `finance`) and does not ask for it
  (`internal/marketplace/wildberries/token.go:38-55, 118-121`); `api/wildberries/` holds six files of 2026-11-17 and no `13-finances.yaml`.
- **Ozon:** no finance method is generated; the file is the copy of 2026-12-02 that Plan 10 moved to `api/ozon/seller-api.json`.
- **Яндекс Маркет:** `levels` knows no `FINANCE_AND_ACCOUNTING` (`internal/marketplace/yandex/yandex.go:264-279`); no report is
  generated; `api/yandex/` is the tree of commit `9be9f98e` (2026-11-10).
- **The engine's jobs** after Plan 10: `orders`, `orders.changes`, `warehouses`, `products`, `stock`, `sales`, `key.check` and the journal's
  prune, listed exactly by `internal/testkit/synckit/synckit_test.go`.

## Stage 0 — Premises (before any code; each failure stops the stage and asks the maintainer)

1. `nproc` and `free -g` decide the test flow.
2. **Wildberries' finance file goes in:** `13-finances.yaml` from `https://dev.wildberries.ru/api/swagger/yaml/ru/13-finances.yaml` is
   downloaded on the day and compared with the copy WSM read (sha256 `2dee3391…`, 2 374 lines); a difference in the methods of section B
   stops the stage and asks; the file is committed to `api/wildberries/` with a row of `api/wildberries/README.md`.
3. **Яндекс Маркет's tree moves to the newest commit** (at least `dc4cadb8` of 2026-12-02): the report request bodies there name their
   `businessId` and `campaignId` through two new component files, `AuthorizationBusinessId.yaml` and `AuthorizationCampaignId.yaml` (YSM,
   «Differences in the newest commit», point 3); the rule «join» of `internal/specfix` must make them internal references like every
   other component file, and its tests gain the case. Every difference in a method the wyo server calls is read before it is accepted, as
   `api/yandex/README.md` says.
4. **Ozon's file is compared** with Ozon's copy of the day when the maintainer can save one; the finance methods of section C are beta
   («могут работать нестабильно, а их запросы и ответы могут меняться», OSM, «BetaIntro»), so any change in them stops the stage and asks.
5. **The generators read the methods of sections B to D**, each named by the architecture test: Wildberries, in a new
   `api/codegen/wildberries-finances.cfg.yaml`, `postV1SalesReportsList` and `postV1SalesReportsDetailedReportId`; Ozon
   `GetFinanceAccrualByDay`, `GetFinanceAccrualTypes`, `GetFinanceBalanceV1`; Яндекс Маркет `generateUnitedMarketplaceServicesReport` and
   `getReportInfo`. **No method that writes is generated.**

## A. The contract: `money.read`

1. **`money.read`** lists an account's money documents changed or added since a mark, and for the history those of a window of days, and
   reads one document whole. A document carries the marketplace's own number (Wildberries `reportId`, Ozon the day, Яндекс Маркет the
   `reportId` with its span of days), its period, and its control total where the marketplace gives one. Its rows are of two kinds: **the
   money of a sale or a return** — keyed as Plan 10 keys the record (Wildberries `srid`, which Plan 10 also keeps from the sales list; Ozon
   the posting and the `sku`; Яндекс Маркет the order and the `shopSku`), with revenue, payout and each charge — and **a charge** with its
   kind in the marketplace's own words, its signed amount in kopecks, its day, and the product's and the order's numbers when the document
   gives them.
2. **A final amount replaces the preliminary one:** when a document holds the money of a sale Plan 10 read, the sale's amounts become the
   document's and are marked final; its quick charges are replaced by the document's. A sale the quick reading never saw (a Wildberries sale
   older than 90 days) is written from the document alone, already final.
3. **A document read again replaces its rows whole**, so a corrected report never counts twice.
4. `money.read` goes into `supportedNow`; the contract suite gains its cases for the three adapters: a document of sales and charges, a
   document read twice, a sale made final, a charge without a product, an amount absent from the document kept empty, a refused window.

## B. Wildberries — the weekly realization report

- **The list:** `POST finance-api.wildberries.ru/api/finance/v1/sales-reports/list` (`dateFrom`, `dateTo`, `limit` up to 1000, `offset`),
  one row per report with `reportId`, `dateFrom`, `dateTo`, `createDate`, `reportType` and the report's sums as text, among them
  `bankPaymentSum` «Итого к оплате» (WSM C.1). **The rows:** `POST /api/finance/v1/sales-reports/detailed/{reportId}`, a page of up to
  100 000 rows, «Начинайте загрузку отчёта с `"rrdid":0`. В последующих запросах передавайте значение `rrdId` из последней строки
  предыдущего ответа. Повторяйте запрос, пока не получите ответ `204`» (WSM C). Both: **one request a minute**, a Personal token (the Basic
  one is refused, WSM C), its own limit group; money comes as text («`forPay: '376.99'`») and is read by Plan 10's one kopecks function;
  `reportId` is read as a 64-bit number (WSM C).
- **Once a day:** the list of the last five weeks; a report not read yet, or whose list sums changed since it was read (whether a report
  can change is not documented, WSM gap 2), is read whole. **History:** the reports of the last 12 months (data «доступны с 29 января 2024
  года», WSM C), one list request and the pages of each report, a report at a time within the budget.
- **What each column is, in Wildberries' words, and how wyo counts it** (WSM C.2):

  | Column | Wildberries' words | Counted as |
  | --- | --- | --- |
  | `retailAmount` | «Wildberries реализовал Товар (Пр)» | the sale's revenue |
  | `forPay` | «К перечислению продавцу за реализованный товар» | the sale's payout |
  | `vw`, `vwNds`, `ppvzSalesCommission`, `commissionPercent` | «Вознаграждение Wildberries (ВВ), без НДС», «НДС с вознаграждения», … | shown in the sale's details; inside the payout already, never subtracted again |
  | `acquiringFee` | «Компенсация платёжных услуг/комиссия за интеграцию платёжных сервисов» | shown; inside the payout (the list gives no sum of it, WSM C.1) — an inference the control total checks |
  | `deliveryService` | «Услуги по доставке товара покупателю» | a charge, «Доставка» |
  | `rebillLogisticCost` | «Возмещение издержек по перемещению и операционной обработке товара» | a charge, «Доставка» |
  | `paidStorage` | «Хранение» | a charge, «Хранение» |
  | `paidAcceptance` | «Операции на приёмке» | a charge, «Приёмка» |
  | `penalty` | «Общая сумма штрафов» | a charge, «Штрафы» |
  | `deduction` | «Удержания» | a charge, «Удержания» |
  | `additionalPayment` | «Корректировка Вознаграждения Wildberries (ВВ)» | added as given, with its sign |
  | `cashbackAmount`, `cashbackCommissionChange` | «Сумма баллов, удержанных по программе лояльности», «Стоимость участия в программе лояльности» | charges, «Программа лояльности» |
  | `cashbackDiscount` | «Компенсация скидки по программе лояльности» | added, «Программа лояльности» |

- **The kinds of row:** the values of `docTypeName` are not documented beyond the example `Продажа` (WSM gap 3). A row of `Продажа` with a
  product is a sale's money. **A row of any other `docTypeName` with units** is kept, listed on «Продажи и возвраты» in Wildberries' words
  («Вид строки отчёта Wildberries: …»), and its `forPay` is **not counted until the first real report shows what it means**, because its
  sign and meaning are not documented (WSM gap 4); the charges of the table above are counted on whatever row they stand, because their
  columns name them.
- **The control total:** for each report wyo adds what it counts — the payouts minus the charges plus the additions — and compares the sum
  with `bankPaymentSum`. A difference above one rouble marks the report «Не сходится с итогом Wildberries на 1 234,56 ₽» on «Прибыль», with
  «?»: «wyo сложил строки отчёта Wildberries и получил другую сумму, чем «Итого к оплате» в самом отчёте. Так бывает, когда в отчёте есть
  строки, смысл которых Wildberries не описал, — wyo показывает их в «Продажи и возвраты» и пока не считает. Прибыль за неделю этого отчёта
  может отличаться от настоящей на эту разницу». How the control total is composed is not documented (WSM gap 2), so the mark is a check,
  never a correction.
- **The product of a charge:** by `sku` (the barcode), then by `nmId` with `techSize` (WSM C.2); a row without them is a charge without a
  product (whether storage and fine rows carry them is WSM gap 3).
- **The token:** «Финансы» opens the three methods (WSM H). A token without it is still accepted; the card says «Без категории «Финансы»
  wyo не видит финансовые отчёты Wildberries: прибыль останется предварительной, без доставки, хранения и штрафов — добавьте эту категорию
  токену в кабинете Wildberries». The host `finance-api.wildberries.ru` joins the adapter's declared hosts.

## C. Ozon — the accruals of each day

- **The names:** `/v1/finance/accrual/types` once a day — `accrual_types[]` with `id`, `name`, `description` (OSM A2). The list is not in
  Ozon's file (OSM gap 2): every type is shown by the name and description Ozon gives.
- **The accruals:** `/v1/finance/accrual/by-day` — one calendar day a request («Дата начислений. Самая ранняя — 1 января 2022 года»), pages
  by `last_id` («Срок жизни идентификатора — 15 минут»; «Если укажете `last_id` в запросе, передайте значение `date` из предыдущего
  запроса, иначе вернётся ошибка `400 Bad Request`»; «Если параметр пустой, начислений больше нет») (OSM A2 and «The official file of
  2026-12-02»). Each accrual: `accrued_category` (`POSTING`, `ITEM`, `NON_ITEM`, `CONTAINER_FEES`), `date`, `unit_number`, `total_amount`
  and the parts — for a posting each product's `commission` (`sale_price` «Цена покупателя», `seller_price`, `sale_amount` «Реализовано на
  сумму», `commission` «Итоговая комиссия с учётом скидок и наценки») and `delivery.services[]`; `item_fees`; `non_item_fee`;
  `container_fees`. **Amounts are signed** («Значение может быть отрицательным»), so wyo adds them as given and assumes no sign.
- **Once a day** the last 14 days are read again, because «Если вы запрашиваете информацию о начислениях за недавнюю дату, состав ответа
  может меняться из-за появления новых начислений» and how long a day keeps changing is not documented (OSM gap 4); a day read again
  replaces its rows whole. **History:** 365 days back, a day a request, within the budget.
- **How the accruals are counted:** a `POSTING` accrual's products are the money of the posting's sale — revenue `sale_amount`, the
  commission and each delivery service a charge in Ozon's words, payout the signed sum of the posting's accruals —, and its `date` becomes
  the sale's day in place of Plan 10's first-seen day; an `ITEM` fee is a charge of its `sku`'s product; `NON_ITEM` and `CONTAINER_FEES` are
  charges without a product. Units sold and returned stay those of Plan 10's postings and returns; the accruals give their money.
- **Ozon's note «Чтобы получить полный список начислений, используйте вместе с методом /v1/finance/accrual/postings»** stands on both
  methods; how the two lists overlap is not documented, and reading both could count an accrual twice. **The cautious choice:** the
  accruals of every day are the one source of money (a sum over days counts each accrual once), and the control total of the next point
  shows whether anything is missing; «After the release» compares a real day with `/v1/finance/accrual/postings`.
- **The control total:** once a day the balance of the last full month and of the current month, `/v1/finance/balance` (`date_from`,
  `date_to`, «Максимальный период между `date_from` и `date_to` — 30 дней»; `total.accrued`, OSM B, «Соответствует разделу Финансы →
  Баланс»), is compared with wyo's sum of the accruals of those days; a difference above one rouble marks the month «Не сходится с балансом
  Ozon на … ₽», with a «?» like Wildberries'.
- **The key:** Ozon's method list of the key (`/v1/roles`) decides each reading. Ozon's table of roles does not name these methods (OSM H,
  gap 7); Ozon says «Бета-методы доступны по API-ключам в зависимости от вашей роли» (OSM, «BetaIntro»). A key without them is still
  accepted; the card says «Ключ Ozon не открывает начисления (/v1/finance/accrual/by-day): прибыль останется предварительной, без доставки
  и других услуг Ozon. Ozon открывает методы по ролям ключа — создайте ключ с ролью, которая даёт этот метод, например «Admin read only»
  («Позволяет оперировать всеми информационными методами Seller API без внесения изменений»)».

## D. Яндекс Маркет — the report «Отчет по стоимости услуг»

- **The report:** `generateUnitedMarketplaceServicesReport` (`POST /v2/reports/united-marketplace-services/generate`) for the business, by
  the date of the service (`dateFrom`, `dateTo`, «Максимальный период — 3 месяца»), `format` `JSON` («ZIP-архив с JSON-файлами на каждый
  лист отчета»), then `getReportInfo` (100 requests a minute) until `status` is `DONE` or `FAILED` (`subStatus` `NO_DATA`, `TOO_LARGE`),
  then the file from the link in `file`, which «актуальна 60 минут» (YSM B0, B1). **One report generated in 2 minutes, one at a time**
  without the subscription «Медиум» (YSM B0.6), so the readings of the cabinet's reports wait for each other.
- **Once a day:** one report for the last 40 days; it replaces every row of those days. How late a service is booked is not documented
  (YSM gap 5), so 40 days cover a month's acts and their corrections. **History:** 12 months as reports of 3 months each. Without
  «Медиум» Яндекс Маркет refuses data older than 90 days («Without subscription, you cannot request data older than 90 days», YSM B0.6):
  the history then ends at 90 days, and the card says «Яндекс Маркет отдаёт данные старше 90 дней только с подпиской «Медиум», поэтому
  прибыль за более ранние месяцы wyo показать не может».
- **The sheets** (41, YSM B1), read by their column names, never by position, and tolerant of new columns, because «структура и содержание
  отчетов могут меняться без предварительного уведомления» (YSM B0.5): each row's amount is its «Стоимость услуги» (`TOTAL_AMOUNT` where the
  sheet has it, else `SERVICE_PRICE`); a row with `ORDER_ID` and `SHOP_SKU` is the charge of that order's sale and replaces Plan 10's
  `commissions[]` for the order; a row with `SHOP_SKU` and no order (the storage sheets `paid_storage_*`) is a charge of that product; any
  other row (subscriptions, personal manager, mailings, advertising campaigns) is a charge without a product. Each charge keeps its sheet's
  title in Яндекс Маркет's words («Размещение товаров и услуг», «Доставка покупателю», «Платное хранение», …). The surcharges for the
  seller's faults (`LATE_ORDER_EXECUTION_FEE_TARIFF`, `CANCELLATION_ORDER_FEE_TARIFF`, `QUALITY_INDEX_AMOUNT` «Отмены по вине продавца,
  отгрузка или доставка не вовремя») are inside the row's amount and are shown in its details as «Надбавки за нарушения», never subtracted
  again.
- **The report's file is fetched through the one gate:** its host is not documented (YSM gap 1). The adapter declares no file host; the
  download goes through `internal/outbound` like every call and carries no key, because the link is signed («новая подписанная ссылка», YSM
  B0.4). A link on `api.partner.market.yandex.ru` passes; a link on any other host is refused before anything leaves, the journal row names
  the host (never the link's query), and the card says «wyo не скачал отчёт Яндекс Маркета о стоимости услуг: Яндекс Маркет отдал его с
  адреса, которого нет в списке разрешённых адресов wyo. Подробности в «Журнал запросов»». «After the release» adds the real host to the
  adapter's hosts in a small follow-up. The fake Яндекс Маркет serves its files from its own address.
- **The key's level:** «Просмотр финансовой информации и отчётности» (`finance-and-accounting`, which has no read-only twin, YSM G).
  `levels` gains it, and the two `all-methods` levels open it too. A key without it is still accepted; the card says «Без доступа «Просмотр
  финансовой информации и отчётности» wyo не видит расходы Яндекс Маркета на хранение, подписки и рекламные кампании: прибыль останется
  предварительной — добавьте этот доступ ключу в кабинете Яндекс Маркета».
- **The control total:** none is documented for this report; the card shows each report's span and the time it was read.

## E. How often, and the budget

| What | How often | Source of the period |
| --- | --- | --- |
| The money documents of the three marketplaces | once a day | the high-level plan («money rows once a day») |
| Wildberries' reports of the last five weeks, Ozon's last 14 days, Яндекс Маркет's last 40 days | read again each day | this plan (WSM gap 2, OSM gap 4, YSM gap 5) |
| History of 12 months (Яндекс Маркет 90 days without «Медиум») | once per account, a document at a time within the budget | the maintainer's answer to question 5 |

Every timer is spread by a few random seconds (rule R5). The engine gains one job, **`money`**; `internal/testkit/synckit/synckit_test.go`
gains it. The hour tests are widened: Wildberries' with the finance group at one request a minute beside the orders and sales; Ozon's
with a history of accrual days running beside the postings; Яндекс Маркет's with a report every 2 minutes and `getReportInfo` within 100 a
minute. «Обновить» on «Прибыль» still reads the sales only: the documents are read once a day, and «Прибыль» says when each was read.

## F. The owner's view and the instructions

- **«По маркетплейсам»:** each card's «Удержано маркетплейсом» splits into the kinds — «Комиссия», «Доставка», «Хранение», «Приёмка»,
  «Штрафы», «Программа лояльности», «Удержания», «Прочее» — each opening the marketplace's own words; «Не относится к товару» shows the
  charges without a product; «Что учтено» (`FactList`) is rewritten for final numbers. A new section «Отчёты маркетплейса»
  (`MoneyDocumentList`, closed on arrival) lists the documents read — Wildberries' reports with their weeks, «Итого к оплате» and wyo's sum;
  Ozon's months with the balance; Яндекс Маркет's reports with their spans — each with its time read and its mark «Сходится» or «Не
  сходится на … ₽».
- **The marks:** an amount from a document loses «предварительно»; a period whose every sale is final says so above the cards; a period with
  both says «Часть сумм предварительная: маркетплейс ещё не прислал финансовый отчёт за последние дни».
- **«По товарам»:** the product's charges (delivery, storage, fines tied to it) join its row; the «?» of «Прибыль» says that charges without
  a product count only in the marketplace's profit: «Например, подписку Яндекс Маркета нельзя отнести ни к одному товару, поэтому она
  уменьшает прибыль маркетплейса, но не прибыль товаров. Сумма прибыли всех товаров поэтому больше прибыли маркетплейса».
- **«Продажи и возвраты»:** Wildberries' sales older than 90 days appear from the reports; each sale says «окончательно» or
  «предварительно»; the report rows of an unknown kind (section B) are listed in Wildberries' words.
- **«Маркетплейсы»:** the account's card gains a line «Финансовые отчёты» with the notes of sections B to D.
- **`README.md`**, section «Прибыль»: what a money document is at each marketplace; why final numbers come later (a week at Wildberries, a
  day at Ozon, the services' dates at Яндекс Маркет); every kind of charge in the marketplace's words with a worked example; the control
  total and what «Не сходится» means; what each key needs (Wildberries «Финансы»; Ozon the accrual methods in the key's list; Яндекс Маркет
  «Просмотр финансовой информации и отчётности»); the 90-day limit without «Медиум». Sections «Подключение …» are corrected. `docs/`
  gains each method with its period and limit.
- **The constitution (MINOR):** principle XIV gains: a final amount from a money document replaces the preliminary one; a document read
  again replaces its rows whole; a charge counts once, from one source — never from two documents that show the same money (WSM F, OSM F,
  YSM F); a charge without a product counts in the marketplace's profit only; a control total marks and never corrects; a file of a
  marketplace is fetched through the one gate without the key.

## G. Rules R3, R4 and R5, proven here

- **R3:** the made-up day reaches only the fakes; `TestAReportFileOnAHostOutsideTheListIsRefusedAndItsHostJournaled` (`internal/outbound`
  with the Яндекс Маркет adapter); `TestNoMoneyDocumentIsWrittenToAnyMarketplace`; the architecture test that no writing method of these
  files is generated.
- **R4:** the canary test covers the new readings and the report file's download (no key sent with it).
- **R5:** section E's hour tests.

## H. Data, code, tests

**Data — one migration, `<next>_money_documents`:** `money_documents` (the account, the marketplace's number of the document, its period,
the control total and wyo's sum, when read); `charges` (the document, the kind in the marketplace's words and wyo's kind, the signed amount
in kopecks, the day, the product's and the order's numbers when given); `sales` gains the document that made it final; the Ozon accrual
types in `marketplace_names` (the account, the type's number, its name and description); the marks and history windows in `sync_marks`. The
upgrade test runs from the snapshot of Plan 10's release, written first if missing.

**The wyo server's own API** (`api/wyo.yaml`): `GET /api/v1/profit` and `GET /api/v1/profit/products` gain the kinds, the final marks and
the charges without a product; `GET /api/v1/money/documents` (the period's documents per account). A line of
`internal/httpapi/gen/server.gen.go` that the secret scan takes for a key is allowed in `.gitleaks.toml` by its exact value.

**Code:** `internal/marketplace` (`money.read`), each adapter its readings (Wildberries `finance-api`, Ozon the accruals and the balance,
Яндекс Маркет the report and its file), `internal/money` (new: the job, the replacement rules and the control totals; names no
marketplace), `internal/profit` (the kinds and the charges without a product), the fakes (a weekly report with its pages and its «Итого к
оплате», a day of accruals with `last_id`, a services report generated and served as a ZIP of JSON files from the fake's own address, with
control calls that add a charge and change a document).

**Components created:** `MoneyDocumentList` (the documents read, with their marks), `ChargeBreakdown` (one sale's or one card's charges by
kind, opening the marketplace's words), `ControlTotalMark` (Сходится / Не сходится на … with its «?»). **Components reused:** Plan 10's
`ProfitTotals`, `ProfitProductTable`, `SalesTable`, `MoneyAmount`, `PeriodPicker`; `FactList`, `StatusBadge`, `HelpTooltip`, `NoteBox`,
`CollapsibleSection`, `RowDetailsPanel`, `DataList`, `Pagination`, `EmptyState`, `AccountCard`; in Go the one caller, budget, journal,
contract suite, the one kopecks function, the one profit function, the one gate.

**Tests** (written first, failing first):

- **Go, each adapter against its fake:** every page of each document; the report list's sums changed and the report read again; a row of
  an unknown `docTypeName` kept and not counted; each column of section B's table counted as the table says; the control total that agrees
  and one that does not; Ozon's `last_id` with its `date`, a day read again, the balance compared; Яндекс Маркет's report from generation to
  the file, `FAILED` and `NO_DATA`, a sheet with a new column, the 90-day refusal ending the history, the file on a host outside the list;
  each missing category, method or level giving its note; the contract suite's cases.
- **Go, money:** a final amount replacing a preliminary one; a document read twice counted once; a charge without a product counted in the
  marketplace's profit only; the profit function's table test widened by the kinds.
- **The tests of section G; the hour tests; the upgrade test.** `internal/exchange/ozon_alone_test.go` gains the three Ozon methods. Every
  new Go file keeps at least 84 % of its statements tested: the error paths (a refused report, a broken ZIP, a page that never ends, a stale
  `last_id`) are planned as test cases from the start.
- **Interface unit tests:** each new component once in every state; the page only for what it adds; no `as const` list in a test (the Mac
  gate's `svelte-check` fails it); the policy tests and `readme-policy`.
- **Browser tests:** «По маркетплейсам» with the kinds and «Отчёты маркетплейса»; a report that does not agree; a period half final; a
  product's storage charge; a Wildberries sale older than 90 days; a Яндекс Маркет key without the financial level and its note; every new
  state swept at 390 × 844 and the wider widths.

## Stages, smoke test, gate

1. Stage 0, the premises. 2. The migration. 3. `money.read` and the contract suite. 4. The generated readings and the fakes' routes. 5. The
   Wildberries, Ozon and Яндекс Маркет readings. 6. The replacement rules and the control totals. 7. The profit function's kinds. 8. The wyo
   server's own API. 9. The page and the cards. 10. The tests of section G and the hour tests. 11. The README, `docs/`, the help texts, the
   constitution. 12. The smoke test, then the gate.

- A progress checklist naming each stage's work is printed after every stage.
- **Smoke test** (the `smoke-testing` skill; locally, the built wyo server with the fakes): one account of each marketplace with a week of
  sales; the documents read; «Прибыль» final with the kinds; a fake report changed so it does not agree, and the mark; a Яндекс Маркет
  report link on another host refused and journaled; every page at a computer's width and at 390 × 844 with screenshots; the console, the
  raw-key check and the outside-request check after every screen; the fakes' call logs hold no writing method.
- **Gate:** focused runs first; `pnpm remote:gate` on the Mac mini once for the committed HEAD; a failure fixed with focused runs and the
  gate again; the smoke test; **before the push** `gitleaks detect --redact --config .gitleaks.toml --log-opts origin/main..HEAD`; the check
  of rule R1; squash; push; the pull request; the merge when the run's own conclusion is `success`; the release watched; `main` pulled; the
  report with «Found while implementing»; the register updated.

## After the release — the checks with the first real accounts (register item 47)

Only reading calls: how often a Wildberries report appears and whether it changes, the values of `docTypeName`, `sellerOperName` and
`bonusTypeName`, which rows carry `nmId` and `srid`, the signs of a return's columns, whether `acquiringFee` is inside `forPay`, and how
`bankPaymentSum` is composed (WSM gaps 2–4, 11); which role opens Ozon's accrual and balance methods (OSM gap 7), the list of accrual types
(gap 2), how long a day's accruals change (gap 4), whether `/v1/finance/accrual/postings` holds accruals the days lack, and whether the
balance agrees with the days; the host of Яндекс Маркет's report files (YSM gap 1) — added to the adapter's hosts at once —, how long a
report is kept (gap 2), how late a service is booked (gap 5), the strings of `SERVICE_NAME` and the number format in the JSON files (gap 7);
the real limit headers against the budget.

## Not in this plan (each goes to the register at the merge, with its reason)

- **Advertising** grouped as its own kind, per campaign and per product, and Wildberries' advertising spend, which no money document
  holds (WSM F): Plan 12. Until then an advertising charge of Ozon's accruals or of Яндекс Маркет's sheets counts in «Прочее» under its own
  name.
- **The marketplaces' other money documents:** Ozon's realization reports (`/v2/finance/realization` ends on 17 January 2027; the new ones
  are XLSX files whose columns are not documented, OSM B) and Wildberries' separate storage, acceptance and deduction reports — the same
  money the documents read here hold, so reading them too would count it twice (WSM F, OSM F); Яндекс Маркет's payments report (when money
  was paid, not what was earned, YSM B2) and its realization report (no charges, YSM B3).
- **A new register item 47, «The checks of Plan 11 on the first real accounts»,** holds «After the release».

## Rules for every AI agent implementing this plan

1. Follow `~/.agents/AGENTS.md` and `AGENTS.md`; read the constitution and the register before the first edit.
2. Use `go-testing`, `sveltekit-testing` and `smoke-testing`; tests first, failing first; never change what a test checks to make it pass;
   the two tests that list the engine's jobs and Ozon's calls exactly gain the new names in the same change.
3. `pnpm` and the scripts of `package.json` only; no command over 2 minutes except a run in GitHub Actions; heavy checks only by the main
   agent; at most 3 subagents, each told these rules.
4. ONE new migration; no applied migration edited; no key and no buyer datum in a log, a journal row, an answer or an error.
5. Everything is a component and is reused: one caller, one budget, one journal, one gate, one contract suite, one kopecks function, one
   profit function, Plan 10's components; search before writing. Every subagent prompt repeats this rule.
6. Nothing marketplace-specific outside `internal/marketplace/<code>`, its fake and the message keys `marketplace.<code>.*`; no fulfilment
   product named anywhere (rule R1) — the check before every push.
7. Nothing is written to a marketplace, ever.
8. No test, no development run and no pipeline run calls a real marketplace. A fact about a marketplace is written only from its official
   documents (WSM, OSM, YSM); a gap is marked "not sourced", gets the cautious choice, and goes to «After the release». The marketplaces'
   description files are never edited.
9. An issue found on the way is fixed in this plan at once, or goes to the register with its reason; the report lists every finding.
10. Every visible text is a key of `messages/ru.json`, written by the help-text rules; a marketplace's words are shown as it gives them; no
    sentence in Go. Name the program every time. Code is written mobile-first (390 × 844 first).
11. One branch, one commit, no `!` and no `BREAKING CHANGE:` without the maintainer's yes; a progress checklist after each stage; the final
    report starts with Done / Not Done.

## Estimate (inference, not a sourced fact)

One contract part in three adapters, seven generated methods, one new Wildberries file and a newer Яндекс Маркет tree, two tables, one
page section and three components. The three documents' readings with their fakes, and the replacement rules' tests, are the largest work.
