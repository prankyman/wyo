# Мегамаркет in the marketplace connector, part 2 of 2: its sales and prices read from its orders, its financial report loaded by the owner from the cabinet — every charge, the payout and final numbers —, its advertising report read through the API, and a profit that says plainly what the owner must load to make it true

> **Plan 16** of the marketplace connector (product name **wyo**), repository `https://github.com/prankyman/wyo` (`~/projects/wyo`; paths
> without a prefix are from its root). **Part 2 of 2 of Stage 6** of the high-level plan `.agents/plans/Marketplace_connector_plan.md`.
> Written 2026-12-04; **corrected the same day**: Мегамаркет runs only DBS and C&C/P&C, not FBS or FBO (MMC S1), so its sales are read
> from those orders. It starts after the release of Plan 15
> (`.agents/plans/wyo-megamarket-key-adapter-dbs-and-click-and-collect-orders-products-stock-fake-megamarket.md`), whose adapter,
> fake and orders it builds on. Its section «Today» is checked again on the day it starts.
>
> Research: **MMC** — `.agents/research/megamarket-official-documents-check-2026-12-04.md` (a gap is cited by its number in MMC
> section J).
>
> **Branch** `feat/megamarket-sales-money-advertising`. One plan = one branch = one squashed commit = one pull request. The commit is
> `feat:` — never `feat!:` and never a `BREAKING CHANGE:` footer: the plan only reads and adds a file the owner may load; nothing a
> seller had changes. **One database migration**, the next free number at the start. Constitution: principle XIV widened, **MINOR**.

**Every AI agent implementing this plan follows the `AGENTS.md` principles, global (`~/.agents/AGENTS.md`) and project (`AGENTS.md`),
reads `.specify/memory/constitution.md` and `.agents/backlog.md` first, and uses the repository's testing skills for all test work:
`go-testing` (`.agents/skills/go-testing/SKILL.md`) for Go, `sveltekit-testing` (`.agents/skills/sveltekit-testing/SKILL.md`) for the
interface, `smoke-testing` (`.agents/skills/smoke-testing/SKILL.md`) for the smoke test.** Only the main agent runs `pnpm precommit`,
whole-codebase checks and full test suites; a subagent runs only its own test files and lints only its own changed files; at most
3 subagents at once; every subagent prompt repeats these two rules and the rule "everything is a component and is reused". **An issue
found on the way is fixed in this plan at once** (constitution, «Plan Implementation Workflow», step 2), and the report lists it under
«Found while implementing».

## Terms used below

- The terms of Plan 15 (a token, a shipment, a lot, DBS, C&C, a shop, a contract) and of Plans 10–13 (a sale, revenue, payout, a charge, a
  money document, a control total, preliminary and final, billed and attributed advertising spend, the advertising statistics).
- **The financial report** («Финансовый отчёт») — Мегамаркет's Excel file of one payment to the seller under one contract: every
  shipment's money and every charge, «formed on the 1st–3rd day after the payment» (MMC G2). The owner downloads it from the cabinet and
  loads it into wyo; **Мегамаркет's API gives no money at all** (MMC G1).
- **«Долг компании»** — what Мегамаркет owes the seller in a row; **«Долг продавца»** — what the seller owes Мегамаркет for its
  services; **«Перечислено»** — the money paid (MMC G2).
- **«Классификатор»** — the report's word for a row's kind: «Товары продавцов» (the goods' money), «Комиссия за логистику», «Претензии»
  and the rest (MMC G3).
- **The advertising report** («Отчет по продвижению») — Мегамаркет's report of its advertising campaigns, the only report its API gives
  (MMC F).

## The maintainer's request and answers (2026-12-04) — nothing is open

- Told that Мегамаркет's API has no money report, he chose a rule for the two cases: **«it seems the better way would be to use (a), if
  the seller did not upload the report for sold products, and (b), if the seller did upload it. It must be clear to the seller what to do
  to get as true data as possible in order to get accurate analysis.»** — (a): sales, revenue and advertising shown, and profit «не
  посчитана» with the reason; (b): profit counted from the report the owner loaded. The report that holds the charges and the payout is
  the financial report: he saved the knowledge base's page about it and a picture of one (MMC G2).
- He also saved «Отчёт по реализованным товарам» and «Отчёт по остаткам на складах» («Don't know which you can use … but up to you»):
  neither is used — the first holds only prices, which the API's orders already give, and the second the stock in Мегамаркет's own
  warehouses (FBO), which Мегамаркет no longer runs (MMC G6, D4, S1).
- Asked «Is it expensive to add Excel reader?» — answered: a small reader of an Excel file's first sheet with Go's standard library,
  about 200 lines with its tests, no new library; the wyo server needs it for the advertising report, which Мегамаркет gives only as
  Excel (MMC F1).
- Told that Мегамаркет runs only DBS and C&C/P&C, he approved rewriting both plans for them: **«Yes»**.
- «2 plans» — this is the second. 2026-11-29: «WYO now only reads and analyzes». 2026-11-17: no real account — the fakes only.

## Today (to be checked again on the day the plan starts)

- **After Plan 15:** the Мегамаркет adapter reads DBS and C&C shipments, shops, products and stock; its fake answers six methods; the
  connector knows the schemes `dbs` and `pickup`.
- **Money documents** come only from `money.read` (Plan 11, `internal/marketplace/money.go`): an adapter lists and reads them; the store
  keeps them whole, a document read again replaces its rows, a final amount replaces the preliminary one, a control total marks.
- **Files:** the wyo interface reads the owner's own files in the browser (`src/lib/files/spreadsheet-read.ts`, `FilePicker`); the wyo
  server reads no Excel file; its calls take at most 1 MB (`internal/httpapi/respond.go`, `maxBody`).
- **Reports a marketplace makes on request:** the Яндекс Маркет adapter asks for one, looks at it after a wait until it is done, and
  fetches its file (`reportOf`, `internal/marketplace/yandex/moneyreport.go`).
- **Advertising** (Plan 12, `AdvertisingOf`): windows, history, recent days, whether the money document holds the billed spend.

## Stage 0 — Premises (before any code; each failure stops the stage and asks the maintainer)

1. `nproc` and `free -g` decide the test flow.
2. **Plan 15 is merged and released.**
3. **The Report file** (`docs_report_openapi.yaml`, MMC «Sources») is committed to `api/megamarket/` by the rule of its README, compared on
   the day with the copy of 2026-12-04, and `mmapi/report` is generated with the operation ids of `ads/create`, `status/get`, `file/get`
   only. A difference in them stops the stage and asks.
4. **The database of the release before is written first** (`-snapshot=` the last migration's number) before the migration is added.
5. **The financial report's columns.** If the maintainer has a real financial report by then (any seller's, amounts and names blanked),
   its columns are compared with section C's; a difference stops the stage and asks. Otherwise section C stands on the knowledge base and
   its picture (MMC G2, G3), and the first real file is a check of «After the release».

## A. The contract

1. **`money.file` — a money document the owner loads from a file the marketplace's cabinet gives** (a new part, named and supported
   here). The adapter alone knows its file: `ReadMoneyFile(file []byte) (MoneyDocument, error)` turns the bytes into a document of the
   shape `money.read` gives (Plan 11: its number, its days, its control total, the money of each sale and return, its charges), or a
   refusal with a code and its parameters — «это не финансовый отчёт Мегамаркета», «нет столбца «Долг продавца»», «в строке 214 сумма
   записана не в рублях и копейках» (a row by its number, never its value). **The wyo server stores and counts a loaded document exactly as
   a read one**: loaded again, it replaces its rows whole; its amounts replace the preliminary ones and are final; a charge counts once;
   its control total marks it and never corrects it. A marketplace may claim both parts.
2. **The one Excel reader of the wyo server** — `internal/adapterkit`, `Sheet`: the rows of an .xlsx file's first sheet as text, one row at
   a time, with Go's standard library (an .xlsx is a ZIP of XML files): shared strings, inline strings, numbers as written in the file
   (so «5864.15» is read by `adapterkit.Kopecks` without a floating-point step), dates as the file's day numbers converted by the
   workbook's own date system. **Limits**, as the Яндекс Маркет report reader keeps them: a file of at most 30 MB, at most 512 MB unpacked
   all together and 64 MB of shared strings, at most 200 000 rows; anything beyond is a refusal before more is read. The advertising
   report (section D) and the financial report (section C) both go through it.
3. **The one loop of a report a marketplace makes on request** moves from the Яндекс Маркет adapter into `internal/adapterkit`
   (`Report`: ask, look after a wait until done, failed or too many looks, fetch the file through the same caller); Яндекс Маркет's money
   and statistics reports and Мегамаркет's advertising report use it. Яндекс Маркет's tests stay as they are and must pass unchanged.
4. The contract suite gains `money.file`'s cases: a file read whole, a file loaded twice, a sale made final, a charge without a product,
   a row of a shipment no account read, a control total that agrees and one that does not, each refusal.

## B. Sales and prices from Мегамаркет's orders

- **`sales.read`** — a lot `DELIVERED` is a sale (MMC B5): `order/search` with `statuses` `DELIVERED` and `processSchemes` `DBS`, `CC`,
  every 30 minutes over the shipments created in the last 30 days, then `order/get` for those whose sale is not stored yet; the
  **history** — 12 months, one calendar month of creation dates a window; a window Мегамаркет refuses ends the history there, in its own
  words (MMC J5), and leaves the account working.
- **A record** is a shipment with one product (`shipmentId` and `offerId`): its units the delivered lots, its moment the lot's
  `statusDate` (the shipment's when the lot has none), its order the shipment and its scheme the shipment's (`dbs` or `pickup`, Plan
  15).
- **The lot «Доставка»** of a DBS shipment (`isDelivery`; its price «рассчитывается из ваших настроек в разделе Склады и передача
  заказов», MMC S2) is never a product and never a product's revenue: the order shows it as «Доставка, оплаченная покупателем». Whether
  its money reaches the seller in the financial report is not documented (MMC J19), so profit takes it only from a loaded report.
- **The money of a record, each only as given (MMC B4):** «Выручка» — the sum of the lots' `price` «Цена лота без учета лояльности»,
  the seller's price; «Покупатель заплатил» — the sum of `finalPrice` «с учетом лояльности»; the difference is Мегамаркет's loyalty,
  listed in its words from `discounts[]` (`discountDescription`, `discountAmount`), and the seller's own discounts from
  `priceAdjustments[]` in theirs. Prices are read as roubles (MMC J7, the inference of the examples). **No payout and no charge**: the
  API gives none (MMC G1). The record is preliminary until a financial report covers it.
- **Returns** are not given by the API: the seller registers a buyer's return with a writing call of its own (`order/return`, MMC B10),
  and how it shows afterwards is not documented (MMC J9). A return appears only from a loaded financial report (section C); until then
  the screen says «Мегамаркет не сообщает о возвратах через API — возврат появится, когда его покажет финансовый отчёт».
- **Prices on «Заказы»** (Plan 10's columns): «Цена для покупателя» — `finalPrice` per unit; «Ваша цена» — `price` per unit.
- **A cancelled lot** is no sale; **test orders** do not exist at Мегамаркет (MMC J10).

## C. The financial report, loaded by the owner

- **Where:** «Прибыль» → «По маркетплейсам», the card of Мегамаркет, and the account's card on «Маркетплейсы»: the button «Загрузить
  финансовый отчёт» (`FilePicker`, .xlsx only — the knowledge base gives the report only as Excel, MMC G2). Several files may be chosen at
  once; each is sent alone to `POST /api/v1/accounts/{id}/money/file` (JSON: the file's name and its bytes in base64; this one route takes
  up to 40 MB, every other call keeps 1 MB) and answered alone: «Отчёт № 001 от 11.09.2024 загружен: 6 786 заказов, перечислено
  48 216 003,75 ₽ — сходится» or its refusal.
- **How the adapter reads it** (MMC G2, the picture): the title «Финансовый отчет №<number> от <YYYY-MM-DD>»; the header block's
  «Продавец», «Договор», «Номер п/п», «Дата п/п», «Перечислено» (found by their words in the first column, wherever their rows stand);
  the table found by its header row of the six names «Отправление Маркетплейс / id задолженности», «Описание (расшифровка)», «Заказ
  продавца», «Классификатор», «Долг компании», «Долг продавца»; the rows until «Итого». A name missing is a refusal naming it; an
  amount that is not exact roubles and kopecks refuses the whole file, naming the row (a document wrong in one row is never taken for
  its payment). **The document's number** is the contract with the report's number and date, so the same report loaded into any
  Мегамаркет account replaces itself; **its day** is «Дата п/п»; **its control total** is «Перечислено», compared with Σ «Долг компании» −
  Σ «Долг продавца» — «Сходится» or «Не сходится на … ₽» (the inference of MMC G2, its picture adds up so).
- **Which account a row belongs to:** the account whose shipments hold the row's «Отправление Маркетплейс». A row of a shipment no
  account read (a shop whose token is not in wyo — one contract may hold many shops, MMC A6) and a row without a shipment (a claim, «id
  задолженности») belong to the account the file was loaded into, and count in its marketplace's profit only, never in a product's;
  the first are listed «заказ 804211150 не найден в wyo — возможно, он из магазина, токен которого не добавлен».
- **What each row is** — Мегамаркет's words always shown beside wyo's kind (`ChargeGroup`, Plan 11); «inference» marks a kind wyo read
  from the words alone, since the knowledge base's explanations are cut (MMC G3):

    | «Классификатор» | What wyo does |
    | --- | --- |
    | «Товары продавцов» | the goods' money of the shipment: «Долг компании» is what Мегамаркет pays for them; a «Долг продавца» in such a row is money taken back — a return of the shipment (inference, MMC J19) |
    | «Комиссия за товарную категорию», «…за обработку платежей» | commission |
    | «Комиссия за доставку до покупателя», «…за логистику», «…за логистику возврата», «…за обработку возврата», «…за приезд курьера», «…за сортировку отправлений» | delivery |
    | «…за отмену до подтверждения», «…за отмену после подтверждения», «…за перенос даты отгрузки…» (both), «…за отсутствие ЭДО» | fines (inference) |
    | «Вознаграждение оператора ПЛ», «Вознаграждение за предоставление поощрения» | loyalty (inference: «ПЛ» read as «программа лояльности») |
    | «Услуги хранения (ФФ)» | storage (a report of the FBO months; FBO is suspended, MMC S1) |
    | «Услуги складской обработки (ФФ)» | acceptance (inference; FBO months) |
    | «Претензия», «Претензии» | deductions; «Претензия в пользу мерчанта» — deductions paid to the seller (a negative charge) |
    | «Услуги рекламодателю (ЛКР)», «…технические услуги по продвижению карточки товара…» | advertising (inference for the second) |
    | any other word | other, in Мегамаркет's words, and a journal note of the word once — «Долг продавца» is documented as what the seller owes for Мегамаркет's services (MMC G2), so the money counts; it is never left out of a document whose control total includes it |

- **The money of a shipment's sale** (`MoneySale`, by order): the payout is «Долг компании» of its «Товары продавцов» less the shipment's
  charges of the rows above, marked «посчитано wyo: деньги за товар минус удержания Мегамаркета по этому заказу», because the report gives
  no payout per shipment; the charges are inside the payout, shown and never subtracted again (Plan 11). **A shipment of several
  products:** the report names no product (MMC J19), so its goods' money and charges are split between its lines in proportion to their
  `price`, by the largest remainder in whole kopecks, and marked «разделено wyo по ценам товаров в заказе». A charge of a shipment
  without a sale (a cancellation's fine) counts on «Дата п/п», beyond the payouts.
- **Coverage** — which sales a loaded report covers: a sale is covered when a loaded report holds its shipment's «Товары
  продавцов». The card says how many sales of the period are not covered and from which day.

## D. Advertising — the API's report

- **`advertising.read`** — for each day, `ads/create` with `dateFrom` = `dateTo` = that day, then `status/get` until `DONE` (or `FAILED`,
  a refusal in Мегамаркет's words), then `file/get`, through the one loop of section A.3; **at most one report of an account at a time**,
  well under Мегамаркет's five (MMC F2). One day a report, because a row has no day of its own (MMC F3, J17). The **recent 7 days** are read
  again once a day (whether a past day changes is MMC J17); the **history** is 12 months, a day at a time, once; a refusal for age ends the
  history in Мегамаркет's words (MMC J16).
- **A row** (MMC F3): the campaign («ID кампании», «Название кампании»), the advertisement («ID объявления», «Тип объявления»), the product
  («ID товара из объявления» — matched to the catalogue's `goodsId`, else to its `offerId`, because which one it is is not documented,
  MMC J18; one matched to neither is «не относится к товару»), «Поисковый запрос»; the spend: «Расход» in a report of a day before
  1 August 2024, else «Оплата бонусами, ₽» + «Предоплата, ₽» + «Оплата по взаимозачету, ₽», the bonuses shown as such (Plan 12); the
  statistics: «Показы», «Клики», «Добавление в корзину», «Продажи (шт)», «Продажи» (Plan 13: kept as given, never money). CTR, ДРР and CR
  are counted by wyo on the screen, as for the others, never read from the file. A column missing keeps its number empty and names the
  column in the journal, never its value.
- **Counted once** (Plan 12): the **billed** spend counts from the financial report's advertising rows (`InMoneyDocument`, the kinds of
  section C); the report's spend is the **attributed** spend of each product — in that product's profit only — and is shown beside the
  billed one as «по рекламному кабинету». A period without a loaded financial report has no billed spend; its card says so with the reason
  of section E.

## E. Profit — and what the owner must do

- **The one profit function** (`internal/profit`, `Count`) counts Мегамаркет like the others; only its inputs differ:
    - **(a) a sale no loaded report covers:** revenue and «Покупатель заплатил» are shown, marked «предварительно»; profit is not counted,
      and **in its place** (Plan 10's `ProfitNotCounted`, one component everywhere) stands: «Прибыль Мегамаркета не посчитана: Мегамаркет
      не передаёт через API, сколько он удержал — комиссию, логистику, хранение, штрафы — и сколько заплатит вам. Это есть только в
      финансовом отчёте из кабинета Мегамаркета. Загрузите финансовые отчёты за этот период — прибыль появится сразу», with the button
      «Загрузить финансовый отчёт» and the link «Где взять отчёт».
    - **(b) a covered sale:** its payout and charges are the report's, final; profit counts with the cost price, as for every marketplace.
    - **A period of both:** the covered sales' profit is shown with «Посчитано по 340 продажам из 352: для 12 продаж с 20 ноября ещё нет
      финансового отчёта». A number is never worked out for the uncovered ones.
- **«Как получить точную прибыль Мегамаркета»** (`FactList`, on the card, closed on arrival): «1. Укажите себестоимость каждого товара.
  2. После каждой выплаты Мегамаркета скачайте финансовый отчёт в кабинете и загрузите его сюда: Мегамаркет платит по графику (например,
  раз в две недели) и делает отчёт через 1–3 дня после выплаты, поэтому последние продажи всегда ждут следующего отчёта. 3. Рекламу wyo
  читает сам. Без отчёта wyo знает выручку и цены, но не знает удержаний и выплаты».
- **«Где взять отчёт»** — step by step, from Мегамаркет's own text (MMC G2): «В кабинете Мегамаркета откройте «Финансы» → «Финансовые
  отчёты» (в некоторых кабинетах этот раздел называется «Отчётность»). Около нужного отчёта нажмите значок загрузки — скачается
  Excel-файл. Загрузите его в wyo как есть, ничего в нём не меняя. Один отчёт — одна выплата. Если у вас несколько магазинов по одному
  договору, отчёт общий: wyo сам разнесёт заказы по аккаунтам, а заказы магазинов, токенов которых нет в wyo, покажет отдельно». The two
  names of the menu are both written because the knowledge base itself uses both (MMC J20).
- **The bell:** «Мегамаркет: 12 продаж старше 21 дня без финансового отчёта — загрузите отчёт» (`info`), when a sale delivered more than
  21 days ago is not covered: two weeks of the schedule seen in the cabinet, the report's three days and a few more (wyo's choice, named in
  the notice's «?»).
- **«Финансовые отчёты Мегамаркета»** — Plan 11's `MoneyDocumentList` lists the loaded reports: the number and date, the contract, the
  payment's day, «Перечислено», the mark «Сходится» / «Не сходится на … ₽», when loaded, and «Удалить» (a report loaded by mistake — of
  another contract — is removed with its rows, and its sales become preliminary again; a confirmation asks first).
- **«Обзор»:** Мегамаркет's part of the profit card follows the same rules, shorter, with its reason.

## F. How often, and the budget

| What | How often | Source |
| --- | --- | --- |
| Delivered shipments (sales) | every 30 minutes, the last 30 days of creation | Plan 10's quick reading |
| The history of sales | once, 12 months, a month a window | Plan 10 |
| Advertising reports | once a day for the recent 7 days; the history once, a day at a time | Plan 12 |
| The financial report | when the owner loads it | — |

All through Plan 15's one budget of the account (one request a second, one in flight). `TestADayOfMegamarketAdvertisingAsksOneReportAtATime`
(`internal/sync`) drives a made-up day of the history against the fake.

## G. The fake Мегамаркет, widened

- It answers `ads/create`, `status/get` and `file/get`: a report moves `NEW` → `PROCESSING` → `DONE` on the injected clock, a sixth active
  report answers `429` «Превышен лимит активных отчетов», a report older than 30 days answers its «Файл не найден или был удален …» (MMC F2);
  the file is an .xlsx the fake writes with the columns of MMC F3 from the campaigns a control call gives (`/__control/campaigns`), one
  row per advertisement and phrase.
- **A financial report maker for tests** (`internal/fakes/megamarket`, `FinancialReport`): an .xlsx in the layout of MMC G2 from given
  shipments, charges and claims — the source of every test file, so no test file is hand-made.

## H. The owner's view and the instructions

- **«Прибыль»:** section E. **«Заказы»:** the prices of section B. **«Реклама»** (Plan 12/13's views): Мегамаркет's campaigns, spend and
  statistics. **«Маркетплейсы»:** the account's card gains «Финансовые отчёты: загружено 4, последний — за выплату 26.11.2024» with the
  button of section C.
- **`README.md`**, section «Прибыль»: a part «Мегамаркет» — why its profit needs the owner's file, what the file is, where it is, how
  to load it, what wyo does with a shop whose token is missing, what «Сходится» means, with a worked example of one shipment: «Товары
  продавцов» 1 000 ₽, «Комиссия за товарную категорию» 120 ₽, «Комиссия за логистику» 80 ₽ → выплата 800 ₽, себестоимость 500 ₽ →
  прибыль 300 ₽ до налога. «Подключение Мегамаркета» adds the advertising. `docs/megamarket.md` gains each method, the file's layout and
  the table of section C.
- **The constitution (MINOR):** principle XIV gains: a money document may be loaded by the owner from a file the marketplace's cabinet
  gives (`money.file`), read by its adapter alone and stored and counted as a read one; a marketplace whose API gives no payout shows
  profit «не посчитана» with the reason and the file to load, until a loaded document covers the sale; the money of an order of several
  products that a document gives for the order is split by wyo by the lines' prices, and says so; the wyo server reads an Excel file only
  through `adapterkit.Sheet`. The tests named.

## I. Rules R3, R4 and R5, proven here

- **R3:** the made-up day reaches only the fakes; a loaded file sends nothing anywhere (`TestALoadedMoneyFileCallsNoMarketplace`).
- **R4:** the canary test covers the advertising readings; the file's contents never reach a log line or the journal — the journal
  writes only «загружен отчёт № … » with its number.
- **R5:** the day test of section F; a sixth active report never asked.
- **Nothing is written to Мегамаркет:** `TestNoWritingMethodOfMoneyIsGeneratedInThisRepository` and
  `TestNoAdvertisingMethodThatWritesIsGeneratedInThisRepository` gain the Report file; `ads/create` is the one method that asks Мегамаркет
  to make something — a report file of the seller's own data — and is listed by name as allowed, with this reason (MMC I).

## J. Data, code, tests

**Data — one migration, `<next>_money_from_a_file`:** the money documents gain their source (`read` or `file`), the time loaded and the
contract's words; a sale's money gains the mark «split by wyo by price»; a money charge may name a shipment no account read. The upgrade
test runs from the snapshot of Plan 15's release; the snapshot writer writes a loaded document.

**The wyo server's own API** (`api/wyo.yaml`): `POST /api/v1/accounts/{id}/money/file`, `DELETE /api/v1/accounts/{id}/money/documents/{number}`;
`GET /api/v1/profit` gains each account's coverage (sales covered and not, the oldest day not covered).

**Code:** `internal/marketplace` (`money.file`), `internal/adapterkit` (`Sheet`, `Report`), `internal/marketplace/yandex` (uses `Report`),
`internal/marketplace/megamarket` (`sales.go`, `moneyfile.go`, `advertising.go`), `mmapi/report`, `internal/fakes/megamarket`,
`internal/sync`, `internal/store`, `internal/profit` (coverage), `internal/httpapi` (the one larger body of the file route).

**Components created:** `MoneyFileUpload` (the button, the chosen files, each file's answer under it — used on «Прибыль» and on the
account's card) and `ProfitCoverage` (the line «Посчитано по N продажам из M …» with its link — names no marketplace). **Components
reused:** `FilePicker`, `ProfitNotCounted`, `MoneyDocumentList`, `FactList`, `ModalWindow` with `WindowButtons` (the confirmation of
«Удалить»), `NoteBox`, the bell's notice, Plan 12 and 13's advertising views; in Go the one caller, budget, journal, contract suite,
profit function, `adapterkit.Kopecks` and the store's one way of replacing a document.

**Tests** (written first, failing first):

- **Go:** `Sheet` — a file of shared and inline strings, numbers and dates of both date systems, every limit refused before more is read,
  a file that is not an .xlsx; `Report` — done, failed, too many looks (and Яндекс Маркет's tests unchanged); the Мегамаркет sales against
  the fake (a delivered shipment of several lots, a delivery lot, a cancelled lot, the loyalty in its words, a refused month); the
  financial report — every classifier of section C, an unknown one, a return, a shipment of two products split by price, a row of a
  shipment no account read, a claim, a control total that agrees and one that does not, a missing column, an amount not in kopecks, the
  same report loaded twice and into a second account, a removed report; the advertising — a day's report, the spend before and after
  1 August 2024, a product matched by `goodsId` and by `offerId`, a `FAILED` report, one report at a time; the contract suite's cases;
  `TestAMegamarketSaleIsPreliminaryAndWithoutProfitUntilAReportCoversIt` and
  `TestAPeriodCountsTheProfitOfTheCoveredSalesAndSaysHowManyAreNot` (`internal/profit`); the tests of section I; the upgrade test.
- **Interface unit tests:** `MoneyFileUpload` and `ProfitCoverage` in every state; the texts of section E; `readme-policy`.
- **Browser tests:** «Прибыль» with Мегамаркет before a report (the reason and the button), a report loaded (profit counted, «Сходится»),
  a report of another contract removed, a period of both; the account's card's line; the bell's notice; swept at 390 × 844 and wider.

## Stages, smoke test, gate

1. Stage 0. 2. The migration. 3. `Sheet` and `Report` (Яндекс Маркет moved onto `Report`). 4. `money.file` in the contract, the store and the
   contract suite. 5. Sales and prices. 6. The financial report. 7. Advertising. 8. Profit and coverage. 9. The API. 10. The screens, the
   bell, the card. 11. The tests of section I. 12. The README, `docs/`, the help texts, the constitution. 13. `go test ./internal/archtest`,
   the smoke test, then the gate.

- A progress checklist naming each stage's work is printed after every stage.
- **Smoke test** (the `smoke-testing` skill; the built wyo server with the fake): a Мегамаркет account with delivered shipments — «Прибыль»
  says why profit is not counted; a financial report made by `FinancialReport` loaded — profit counted, «Сходится»; a report of shipments
  of a shop not in wyo; a report removed; advertising read; every changed screen at 390 × 844 first, then at a computer's width; the
  console, the raw-key check and the outside-request check after every screen.
- **Gate:** as Plan 15's: focused runs, `pnpm remote:gate` once for the committed HEAD, gitleaks, the check of rule R1, squash, push, the pull
  request, the merge on `success`, the release watched, the report with «Found while implementing», the register updated (item 4: Stage 6's
  Мегамаркет complete).

## After the release — the checks with the first real Мегамаркет cabinet (a new register item)

The first real financial report: its columns and header block against section C, whether a row can name a lot, how a return shows,
whether «Товары продавцов» is per shipment or per lot, the control total (MMC J19); the cabinet's menu (J20); the unit of the prices (J7);
the advertising report: its format and columns, a day's report, whether a past day changes, which number «ID товара из объявления» is,
how far back it reaches (J15–J18); whether a report of a big seller fits the limits of section A.2.

## Not in this plan (each goes to the register at the merge, with its reason)

- **«Выплаты» as a file** (at most 31 days) and **«Отчёт по реализованным товарам»**: the first shows the same money as the financial
  reports without a document's control total, the second only prices the API gives (MMC G4, G6) — register item 50 gains them.
- **«Отчёт по комиссиям Мегамаркета»** — rates, not charges (MMC G7): register item 49 (the rate lists) gains it.
- **DBS and C&C** — the next feature (register item 19).
- **A new register item, «The checks of Plan 16 on the first real Мегамаркет cabinet»,** holds «After the release».

## Rules for every AI agent implementing this plan

1. Follow `~/.agents/AGENTS.md` and `AGENTS.md`; read the constitution and the register before the first edit.
2. Use `go-testing`, `sveltekit-testing` and `smoke-testing`; tests first, failing first; never change what a test checks to make it pass —
   Яндекс Маркет's report tests pass unchanged after the loop moves.
3. `pnpm` and the scripts of `package.json` only; no command over 2 minutes except a run in GitHub Actions; heavy checks only by the main
   agent; at most 3 subagents, each told these rules.
4. ONE new migration; no applied migration edited; no key, no buyer datum and no file's content in a log, a journal row or an error.
5. Everything is a component and is reused: one Excel reader, one loop of a report, one profit function, Plan 10–13's components. Every
   subagent prompt repeats this rule.
6. Nothing marketplace-specific outside `internal/marketplace/megamarket`, its fake and the message keys `marketplace.megamarket.*`; no
   fulfilment product named anywhere (rule R1) — the check before every push.
7. **Nothing is written to Мегамаркет, ever**; `ads/create` only asks for a report of the seller's own data.
8. No test, no development run and no pipeline run calls the real Мегамаркет. A fact about Мегамаркет is written only from its official
   documents (MMC); a gap is marked "not documented", gets the cautious choice, and goes to «After the release».
9. An issue found on the way is fixed in this plan at once, or goes to the register with its reason; the report lists every finding.
10. Every visible text is a key of `messages/ru.json`, written by the help-text rules; Мегамаркет's words are shown as it gives them; no
    sentence in Go. Name the program every time. Code is written mobile-first (390 × 844 first).
11. One branch, one commit, no `!` and no `BREAKING CHANGE:` without the maintainer's yes; a progress checklist after each stage; the final
    report starts with Done / Not Done.

## Estimate (inference, not a sourced fact)

One new contract part, an Excel reader and a moved report loop, three generated methods, one file reader of a known layout, two
components. The financial report's reading and its split by shipment and account are the largest work; the screens are mostly texts.
