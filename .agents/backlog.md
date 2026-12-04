# The maintainer's requests and open decisions — the register every plan reads

This file exists because a request the maintainer makes while testing one plan must not be lost when it belongs to a later one. Rules
(also in `AGENTS.md`, "The register"):

- **Before writing any plan**, read this file. Every open item whose area the plan touches goes into the plan — or the plan says, in its own
  "Not in this plan" section, why it stays open and names the item here.
- **When the maintainer asks for something that is not built in the current plan**, add it here in the same session, with the date and his
  words, before the session ends.
- **An item is closed only** when the plan that built it is merged, or when the maintainer says it is dropped. Closing moves it to "Closed"
  with the plan and commit that closed it. Never delete an entry.

## Open

### 64. The checks of Plan 16 on the first real Мегамаркет cabinet (2026-12-04)

Plan 16 (`.agents/plans/wyo-megamarket-sales-the-financial-report-loaded-by-the-owner-advertising-and-profit.md`) is built against the
fake Мегамаркет and against financial reports made by the fake's maker (`internal/fakes/megamarket/financial.go`): no real report was at
hand when it started (its Stage 0, premise 5). The checks only read, so they are safe on a working cabinet (the plan's «After the
release»; the research's list J, `.agents/research/megamarket-official-documents-check-2026-12-04.md`):

- the first real financial report: its columns and header block against the plan's section C, whether a row can name a lot, how a
  return shows, whether «Товары продавцов» is per shipment or per lot, whether «Перечислено» is Σ «Долг компании» − Σ «Долг продавца»
  (J19);
- the cabinet's menu: «Финансы» or «Отчётность» (J20);
- the unit of the prices of `order/get` (J7);
- the advertising report: its format and columns, a report of one day, whether a past day changes, which number «ID товара из
  объявления» is, how far back a report reaches and what Мегамаркет answers to a day too old (J15–J18; the adapter reads a `422` of
  `ads/create` as «too old», a cautious choice);
- how far back `order/search` reaches for the history of sales (J5);
- whether a big seller's financial report fits the limits of `adapterkit.Sheet` (30 MB, 200 000 rows).

The checks start after Plan 16's release.

### 63. Мегамаркет's test environment (2026-12-04)

Left out of Plan 15 (`.agents/plans/wyo-megamarket-key-adapter-dbs-and-click-and-collect-orders-products-stock-fake-megamarket.md`, «Not in this plan»): Мегамаркет has a test environment (`api-test.megamarket.tech`), but its documents do
not say how a seller gets a token for it (`.agents/research/megamarket-official-documents-check-2026-12-04.md`, J1). The wyo server
calls only the working environment, and refuses a token of the test environment the same way the working environment refuses any
unknown token. Not asked; open until a plan uses it or the maintainer drops it.

### 62. Мегамаркет's notifications of new and cancelled orders (2026-12-04)

Left out of Plan 15 («Not in this plan»): Мегамаркет sends `order/new` and `order/cancel` to the seller's own system, and that system
must then confirm, pack and hand the order over by writing calls (research, B6). wyo writes nothing, so the address of those
notifications stays the seller's system's; wyo reads the orders every 30 minutes instead. Not asked; open until a plan takes them or
the maintainer drops it.

### 61. Мегамаркет's FBS and FBO (2026-12-04)

Left out of Plan 15 («Not in this plan»): Мегамаркет no longer runs the schemes FBS and FBO; its page «О Мегамаркете» names only DBS and
C&C/P&C (research, S1). The wyo server reads only DBS and C&C, and the account's card says that an order of another scheme does not
appear. If Мегамаркет starts them again, a plan adds them. Open until then or until the maintainer drops it.

### 60. The checks of Plan 15 on the first real Мегамаркет cabinet (2026-12-04)

Plan 15 (`.agents/plans/wyo-megamarket-key-adapter-dbs-and-click-and-collect-orders-products-stock-fake-megamarket.md`) is built against the fake Мегамаркет only. Its six methods only read, so the checks are safe on a working cabinet (the
plan's «After the release»; the research's list J):

- whether one token reads one shop or the whole contract (J4);
- whether `processSchemes` filters DBS and C&C, and how far back `order/search` reaches (J5);
- whether DBS includes the orders delivered through CDEK (J26);
- how many shipments one `order/get` takes (J6);
- the unit of the prices (J7);
- a lot's statuses (J8);
- how a return shows (J9);
- how many articles `card/getAttributes` takes (J12);
- where the cabinet shows a warehouse's `locationId` (J13);
- whether a P&C order differs from a C&C one (J23);
- whether an order's `externalId` is its shop's `id` (J24);
- whether `stock/get` reads a shop's place (J25);
- the real limits and a header that says how long to wait (J21, J22);
- whether a token that only reads exists (J2).

Found while building Plan 15, to check on the same cabinet:

- An answer `408` (the request took too long) is not repeated at once. The one caller repeats only 5xx answers, so the next reading
  asks again.
- Adding an account takes about 5 seconds. The key check makes four requests one second apart: a card, an order, the shops that work
  and the switched-off ones. The check reads the shops whole, because the account's shops become what the check gives.
- Spaces and line breaks at the two ends of a token are removed; one inside the token refuses it.
- The adapter reads the answers of `order/search` and `order/get` from their bodies, whatever their Content-Type says: the generated
  client leaves the answer unread when the Content-Type does not name JSON, and the documents do not say what Мегамаркет sends.
- On the first reading the orders and the stock may run in either order, so a warehouse learned from an order gets its stock at the
  next reading of the stock.

The checks start after Plan 15's release.

### 59. Ozon's supply orders and Wildberries' differences found at acceptance (2026-12-03)

Left out of Plan 14 (`.agents/plans/wyo-goods-on-the-way-to-the-marketplaces-warehouses-read-from-wildberries-ozon-and-yandex-market-for-the-purchase-list.md`,
«Not in this plan»): «В пути» needs neither. Ozon's supply orders (`/v3/supply-order/list`, `/get`, `/v1/supply-order/bundle`) give no
accepted quantity — only the acts of a beta method do — and a virtual order and its real supplies may be counted twice, so Ozon's own
counters in its analytics of stock are read instead; Wildberries' differences found at acceptance
(`/api/supplies/v1/discrepancies/{supplyId}`, one request a minute) describe a delivery already accepted. Creating, changing or
cancelling a delivery stays dropped with Stage 5 (item 3). Not asked; open until a plan shows them or the maintainer drops it.

### 58. The marketplaces' own days of stock beside wyo's (2026-12-03)

Left out of Plan 13 (`.agents/plans/wyo-purchasing-page-sales-speed-days-of-stock-what-to-buy-and-when-the-purchase-list-file-and-advertising-statistics.md`,
«Not in this plan»): Ozon counts its own days of stock (`idc` of `/v1/analytics/stocks` and `/v1/analytics/turnover/stocks`) and Яндекс
Маркет its `turnoverDays`; wyo counts its own from the orders and the daily record of stock. Not asked; a later plan may show the
marketplaces' numbers beside wyo's on «Закупка» for comparison. Open until a plan shows them or the maintainer drops it.

### 57. A forecast of sales with seasons or a trend (2026-12-03)

Left out of Plan 13 («Not in this plan»): «Продаж в день» is the average of the chosen period (7, 14, 30 or 60 days), and the «?» of the
period says how a short period follows a change faster. A forecast that knows seasons or a rising or falling trend was not asked. Open
until a plan builds one or the maintainer drops it.

### 56. The checks of Plan 14 on the first real accounts (2026-12-03)

Plan 14 (`.agents/plans/wyo-goods-on-the-way-to-the-marketplaces-warehouses-read-from-wildberries-ozon-and-yandex-market-for-the-purchase-list.md`) is
written, not built; it will be built against the fakes only. Its readings are reading calls, so the checks are safe on a working shop
(the plan's «After the release»), on a real delivery of each marketplace followed through its states: at which state a delivery's units
enter «Доступно» (the double count during an acceptance); Wildberries — statuses 3 and 6, a cancelled delivery, how far back the list
reaches, a read-only token, the limit pool; Ozon — what `transit_stock_count` and `requested_stock_count` count, the role that opens
`/v1/analytics/stocks`; Яндекс Маркет — the real state at each stage, a multi-supply's counters, whether `serviceId` is the warehouse's
number, the level's name in the cabinet, the limit per shop or per cabinet
(`.agents/research/marketplaces-supplies-on-the-way-official-documents-check-2026-12-03.md`, the lists «Not documented»). The checks
start after Plan 14's release.

**2026-12-03 — Plan 14 built against the fakes and merged** (pull request #25). Found while building it, to check on the same real
accounts: Wildberries — a delivery's `nmID` and `techSize` are not compared with the catalogue's (the plan names no remedy for a
mismatch), and a delivery that answers 404 between the list and its details is left out of that reading; Ozon — the rows of the
analytics and of the stock are matched by `warehouse_id` (not stated by the documents), and a key that does not open the stock of
Ozon's warehouses (`stock_fbo`) reads no goods on the way either; Яндекс Маркет — a state the list is not asked for never reaches wyo,
so an unknown state shows only if Яндекс Маркет ignores the filter, a request to an `XDOC` target and a `SUPPLY` of another subtype
are counted, and a request seen under two shops of one cabinet would be given twice. Open until the checks are made.

### 55. The checks of Plan 13 on the first real accounts (2026-12-03)

Plan 13 (`.agents/plans/wyo-purchasing-page-sales-speed-days-of-stock-what-to-buy-and-when-the-purchase-list-file-and-advertising-statistics.md`) is
written, not built; it will be built against the fakes only (the plan's «After the release»): whether Wildberries leaves a sold-out size
out of its stock answer or answers 0 (item 45; it decides whether a day without stock is ever seen for Wildberries); whether the warehouse
names of Wildberries' FBO orders match those of its stock report (the speed of each place); how much the numbers of one real warehouse
differ between the marketplaces; Яндекс Маркет's three statistics reports — their columns, a one-day window, the limit, whether
`finance-and-accounting` opens them; whether Wildberries' `fullstats` orders and Ozon's `orders` agree with the orders wyo read. The checks
start after Plan 13's release.

### 54. Wildberries' banner campaigns (WB Медиа) (2026-12-03)

Left out of Plan 12 (`.agents/plans/wyo-advertising-spend-read-from-the-three-marketplaces-with-the-optional-ozon-advertising-key.md`, «Not in this plan»): the banner campaigns of Wildberries are a separate service
(`advert-media-api.wildberries.ru`, `POST /adv/v1/stats`), whose cost is given per banner, not per product
(`.agents/research/wildberries-sales-and-money-check-2026-12-02.md`, section E, point 6); whether that cost is already in the list of
advertising charges Plan 12 reads (`/adv/v1/upd`) is not documented, so reading it could take the same money off profit twice. The
maintainer, 2026-12-03, asked whether to read them: «Leave them out, keep in register for next plans». Open until a later plan reads them,
after the first real account shows whether `upd` holds them (item 48).

### 50. The marketplaces' other money documents (2026-12-02)

Left out of Plan 11 (its «Not in this plan»): Ozon's realization reports (`/v2/finance/realization` ends on 17 January 2027; the new
ones are XLSX files whose columns are not documented), Wildberries' separate storage, acceptance and deduction reports — the same money
the documents Plan 11 reads hold, so reading them too would count it twice — and Яндекс Маркет's payments report (when money was paid,
not what was earned) and its realization report (no charges). Open until the maintainer asks for one of them, or a marketplace ends a
document Plan 11 reads.

**2026-12-04 — Plan 16 left out two of Мегамаркет's** (its «Not in this plan»): «Выплаты» as a file (at most 31 days a file) shows the
same money as the financial reports, without a document's control total; «Отчёт по реализованным товарам» holds only the prices the
API's orders already give (research, G4 and G6). The financial report is the one money document of Мегамаркет wyo takes.

### 49. The marketplaces' rate lists (2026-12-02)

Left out of Plan 10 (`.agents/plans/wyo-sales-returns-order-prices-cost-price-and-the-profit-page-with-preliminary-numbers.md`,
«Not in this plan»): Wildberries' `10-rates.yaml`, Ozon's `commissions` of a product, Яндекс Маркет's `getGoodsStats` and
`calculateTariffs` are not read. Profit counts what a marketplace actually charged, and
the rates only estimate it; the final charges come with the financial reports (Plan 11). Open until the maintainer asks for an estimate
before a sale.

**2026-12-04 — Plan 16 adds Мегамаркет's «Отчёт по комиссиям Мегамаркета»** (its «Not in this plan»): the rates of each product on a
chosen day, not what was charged (research, G7). Not read, for the same reason.

### 48. The checks of Plan 12 on the first real accounts (2026-12-02)

Plan 12 (`.agents/plans/wyo-advertising-spend-read-from-the-three-marketplaces-with-the-optional-ozon-advertising-key.md`) is built against
the fakes only; its readings are reading calls, so the checks are safe on a working shop (the plan's «After the release»): Wildberries — the
unit of `updSum`, what the payment types `Бонусы` and `Кэшбэк` are, whether a past day's `fullstats` changes, how far back `upd` and
`fullstats` answer, whether the sum of `fullstats` agrees with `upd`; Ozon's advertising cabinet — the token's refusals and `expires_in`,
who may create its key, the answer at a limit and whose the 100 000 requests a day are, whether `expense` counts as an export and its CSV
header, what «не раньше предыдущего дня» refuses, VAT in «расход», how its three spend columns add up, when a day is final, the report's
`link`, **whether the cabinet's spend is in Ozon's accruals** (if not, a follow-up counts it) and which SKU carries pay-per-order spend;
Яндекс Маркет — whether `SERVICE_PRICE` of an advertising sheet includes `BONUS_PAID`
(`.agents/research/ozon-performance-advertising-check-2026-12-02.md`, «Not documented»;
`.agents/research/wildberries-sales-and-money-check-2026-12-02.md`, section E). Plan 12 is merged (pull request #23, 2026-12-03) and
released as 0.0.18 the same day; the checks can start.

**2026-12-03 — what Plan 12 chose where no document says** (each marked in a code comment; `.agents/reports/wyo-advertising-spend-and-the-ozon-advertising-key-plan-12-report.md`,
«Choices no document sources»), to be checked on the same accounts. Wildberries: `updSum` read as whole roubles; a charge without `updTime` put on its
window's last day, and a charge's day is the Moscow day of `updTime`; a zero `updSum` skipped and a negative one refused; any `400` of
`upd` or `fullstats` taken as the refusal for age, which ends the history; a window of one day asked as two days; every campaign in the
statuses 7, 9 and 11 asked in `fullstats`. Ozon's advertising cabinet: a new token asked when a tenth of its life is left, and a call
refused with any `4xx` but `404` and `429` asks one new token and is repeated once; pages of 100 read until an empty page; the columns
of the `expense` file read by their place, those of the pay-per-order reports by their names; a report looked at every 5 seconds, at
most 5 minutes; both limits counted for every account together (requests 885 ms apart, 100 at once; exports 43.5 s apart, 10 at once),
with `expense` and both pay-per-order reports counted as exports; no refusal for age recognised; none of Ozon's accrual kinds regrouped
as advertising. Яндекс Маркет: `BONUS_PAID` taken as a part of `SERVICE_PRICE` (`docs/yandex.md`, item 19 of its last section). And,
if a marketplace ties more spend of a period to products than it billed, «из неё не относится к товару» shows a negative amount: whether
that happens (Wildberries' `fullstats` against `upd`) is the same check.

### 47. The checks of Plan 11 on the first real accounts (2026-12-02)

Plan 11 (`.agents/plans/wyo-money-the-marketplaces-financial-reports-final-numbers-delivery-storage-fines-and-every-other-charge.md`) is
built against the fakes only; the checks are reading calls (the plan's «After the release»): how often a Wildberries weekly report appears
and whether it changes, the values of `docTypeName`, `sellerOperName` and `bonusTypeName`, which rows carry `nmId` and `srid`, the signs of
a return's columns, whether `acquiringFee` is inside `forPay`, how `bankPaymentSum` is composed; which Ozon role opens the accrual and
balance methods, the list of accrual types, how long a day's accruals change, whether `/v1/finance/accrual/postings` holds accruals the days
lack, whether the balance agrees with the days; the host of Яндекс Маркет's report files (added to the adapter's hosts at once), how long a
report is kept, how late a service is booked, the strings of `SERVICE_NAME` and the number format in the JSON files; the real limit headers
against the budget.

**2026-12-02 — Plan 11 built** (pull request #22) against the fakes only; the checks stay open. Decisions of the build to check on the
same accounts: a Wildberries row of a kind other than «Продажа» is listed in Wildberries' words and counted nowhere, its charge columns
counted; a «Продажа» row without `srid` is a sale of its own; `bankPaymentSum` is the control total; a list page shorter than asked ends
the list; the file of a Яндекс Маркет report is fetched at most once a second (its limit is not documented); the money job waits up to
3 minutes in place for a budget.

### 46. The checks of Plan 10 on the first real accounts (2026-12-02)

Plan 10 (`.agents/plans/wyo-sales-returns-order-prices-cost-price-and-the-profit-page-with-preliminary-numbers.md`) is built against the
fakes only; the checks are reading calls (the plan's «After the release»): the signs of a Wildberries return row's amounts and how long
`forPay` stays 0; whether Ozon's `financial_data` amounts are per unit or per line and when they are final, which role opens
`/v1/returns/list` and `/v4/posting/fbs/list`, how far back the returns list reads; how far back and how wide a window Яндекс Маркет's
`getOrdersStats` and `getReturns` accept, whether `getOrdersStats` returns test orders, whether `BUYER`, `CASHBACK` and `MARKETPLACE` make
the seller's price; the real limit headers against the budget.

**2026-12-02 — Plan 10 built** (pull request #21) against the fakes only; the checks stay open. Three decisions of the build to check
too: Wildberries' sales list is read one page a reading (its limit is one request a minute; a backlog of more than one page is read over
the next readings); Ozon's amounts are taken as those of one unit and multiplied by the units (gap 9 above); Яндекс Маркет's charges of
an order are shared among its lines by their revenue, because the stats give them per order.

### 45. The checks of Plan 9 on the first real accounts (2026-11-29)

Plan 9 is built against the fakes only; its readings are reading calls, so the checks are safe on a working shop (the plan's
«After the release»): whether Wildberries' stock of a seller's warehouse leaves out a size without a record or answers 0 (STK W§7
gap 5); which token types reach `wb-warehouses` and whether «Контент» alone opens it (its `x-category` is `contentanalytics`);
whether the cursor of the cards list is inclusive; which Ozon role opens each new method (STK O§8 gap 1), whether a product never
stocked has a row (gap 10) and how the end of `/v3/product/list` is shown (gap 9); which of Яндекс Маркет's seven kinds an FBS
warehouse returns (STK Y§7 gap 4), whether `getPagedWarehouses` lists a cabinet's warehouses without a group too, and which
warehouse's number `getStocks` carries for a group; the real limit headers against the budget.

### 44. The connection to a fulfilment centre switched off and hidden (2026-11-29)

The maintainer, 2026-11-29: «there is no need to deal with the fulfillment center any longer. This feature will be, most probably -
closed completely, but for now - just disabled and hidden from the user. In other words, this software (WYO) will be everything as
planned in the grand plan, but not the connector to [the fulfilment software], as it is no longer needed.» Then: «WYO now only reads
and analyzes and based on that does the ordering of new stock»; «WYO no longer will work with them. FOs work with marketplaces
directly. WYO -is only a window into the the marketplaces, a dashboard, an analytics tool, helping to see the sales picture, and
necessity to replenish the stock.» The description loses «can work with external fulfilment centres»; stock is only read and shown
(«Yes»); Stage 5, supplies through a fulfilment centre, is dropped («Yes»); the items about a fulfilment centre stay open, marked on
hold («Yes, keep them open and mark them»).

Plan 8a (`.agents/plans/wyo-plan-8a-fulfilment-centre-connection-switched-off-and-hidden-from-the-owner.md`) switches the connection
off and hides it: «Внешний API», the exchange of Plans 4, 6, 6a and 8 and the hand-overs disappear from every screen and text, and the
wyo server calls no fulfilment centre. Its code and tests stay. Still open after Plan 8a: whether the code is removed completely — the
maintainer's decision («most probably - closed completely»).

**Built by Plan 8a** (branch `feat/fulfilment-centre-connection-switched-off`; report
`.agents/reports/wyo-plan-8a-fulfilment-centre-connection-switched-off-report.md`): the connection is switched off in every release
(`internal/fulfilment/fcswitch`; a test build switches it on only with `--test-fulfilment-centre`) and hidden from every screen and
text; the journal and an account's missing key levels leave out what only the connection needs; README section 12 is removed. This
item stays open for the one decision left: the complete removal of the connection's code.

### 43. Pallets and the waybill of a collected Яндекс Маркет shipment (2026-11-20)

**On hold since 2026-11-29:** the connection to a fulfilment centre is switched off and hidden (item 44); the maintainer, that day:
«keep them open and mark them». Taken up again only if he switches the connection back on.

Left out of Plan 8 (`.agents/plans/wyo-yandex-market-fbs-and-express-exchange-with-a-fulfilment-centre-codes-labels-daily-shipment-courier-code.md`,
«Not in this plan»): `setShipmentPalletsCount`, `downloadShipmentPalletLabels` and `…/transportation-waybill`. The neutral
fulfilment-centre API carries no pallets and takes no `.xls` file (the waybill of a `WITHDRAW` shipment is one), so the owner sets the
pallets and downloads the waybill in the Яндекс Маркет cabinet; the hand-over's page and the README say so. Later, if asked, once the
neutral API carries them.

### 42. The checks of Plan 8 on the first real Яндекс Маркет cabinet and the first real fulfilment centre (2026-11-20)

**On hold since 2026-11-29:** the connection to a fulfilment centre is switched off and hidden (item 44); the maintainer, that day:
«keep them open and mark them». Taken up again only if he switches the connection back on.

Plan 8 is built against the fake Яндекс Маркет and the fake fulfilment centre only (the plan's «After the release»). Test orders made
in the cabinet first (they change nothing for the shop, YMC §9): the box layout with codes and its verdict (whether a code is ever left
`NOT_ON_VALIDATION`); a label printed from the file at the fulfilment centre's size, and which barcode its scanner reads (then the scan
text can be sent with the label); «Готов к отгрузке»; whether a test order enters a day's shipment. Then a real FBS order: when the
shipment appears and its cutoff, the date form `searchShipments` takes (`ДД-ММ-ГГГГ` as the description's text says, or the schema's),
whether `getShipment` lists the orders Яндекс Маркет is taking out (the wyo server reads them as gone and waits for the words «excluded
from shipment»), the real words and codes of the shipment's refusals, the confirmation and the act of each kind of shipment. A real
Express order: the courier's code as it really comes, how long the answer takes, an Express order without `eacType`; whether Яндекс
Маркет moves an unready order out of a shipment by itself (YMC §14, point 3). `docs/yandex.md`, «Что не подтверждено…», points 12 to 16,
lists them. What they find becomes the next plan's premises.

### 41. Яндекс Маркет's notifications about returns, cancellation requests, reviews and chats (2026-11-19)

Left out of Plan 7 (`.agents/plans/wyo-yandex-market-key-reading-orders-notifications-safety-read-test-orders-fake-yandex-market.md`,
«Not in this plan»): the wyo server answers them `200` and reads nothing of them. Returns belong to a later stage (sales and
returns, item 2); cancellation requests are DBS's (item 19); reviews and chats were not asked for.

**2026-12-02 — the returns taken into Plan 10**
(`.agents/plans/wyo-sales-returns-order-prices-cost-price-and-the-profit-page-with-preliminary-numbers.md`, section D):
`ORDER_RETURN_CREATED` and `ORDER_RETURN_STATUS_UPDATED` are stored and the return they name is read at once. Cancellation requests (item
19), reviews and chats stay open here.

**2026-12-02 — the returns built by Plan 10** (pull request #21): both notifications are stored before they are answered and the return
is read at once by `getReturn`. Cancellation requests, reviews and chats stay open (Plan 10, «Not in this plan»).

### 40. The checks of Plan 7 on the first real Яндекс Маркет cabinet (2026-11-19)

Plan 7 is built against the fake Яндекс Маркет only (no real cabinet yet). Only reading calls are made, and test orders made in
the cabinet, so the check is safe on a working shop (the plan's «After the release»): which of Яндекс Маркет's numbers ties an
order to its warehouse (`delivery.warehouseId`, a text, against the warehouses' numbers; the research
`.agents/research/yandex-market-official-partner-api-check-2026-11-19.md`, «YMC», §14 point 1 — until then an order whose shop has
two warehouses of its scheme shows «Склад не определён» with the order's own `delivery.warehouseId` beside it); the time zone of
the shipment's day and time (read as Moscow time; a day without a time is its end); whether Яндекс Маркет accepts the wyo server's
Let's Encrypt certificate for notifications (YMC §14 point 2) and calls only from its three networks; whether it sends to the address
as entered or adds `/notification` (YMC §15; both are answered); the `PING` and the order notifications as they really come;
whether `orderIds` alone returns a test order (both kinds are asked); the real limit headers and the budget's agreement with them;
how a shop with its API off answers. What they find becomes Plan 8's premises.

2026-11-29: «что wyo покажет для кабинета с группами складов» is built by Plan 9 (the maintainer: «include»): `getPagedWarehouses`
beside `getPartnerWarehouses`, the stock of a group's warehouse by `getStocks`; what a real cabinet returns is its check after the
release.

### 39. The final tests on the Mac mini, none in GitHub Actions (2026-11-19)

The maintainer, 2026-11-19: «настроишь такую-же систему для wyo - гонять финальные тесты сначала на mac mini m4 (and/or webserver? split
70|30%? think if the webserver is needed in this case), а на GH - отключи их все, ибо он страшно медленный». The model is the maintainer's
other repository: the whole checks and suites run on the Mac mini M4 before the push, and its pipeline only builds and releases. A pull
request's run in GitHub Actions took 16 to 28 minutes. His answers the same day: the installer's test stays in GitHub Actions; the Mac
only, the Go tests on macOS too; the release knows by a mark the agent chose (the commit status `remote-gate`). The token may not set it
(HTTP 403), and the maintainer, the same day: «сделай так же, без отметки» — GitHub does not check the Mac's run; only a commit it passed
is pushed.

Built by the branch `chore/final-tests-on-the-mac-mini` (plan
`.agents/plans/wyo-final-tests-on-the-mac-mini-github-actions-only-builds-and-releases.md`): `pnpm remote:gate`, `pnpm remote:setup`;
GitHub's gate only scans for secrets. A GitHub ruleset that would refuse a merge without the gate was not
created: the token may not (HTTP 403); the maintainer can add it, or give the token the «Administration» permission.

### 38. What the final review of Plan 6 left (2026-11-19)

**On hold since 2026-11-29:** the connection to a fulfilment centre is switched off and hidden (item 44); the maintainer, that day:
«keep them open and mark them». Taken up again only if he switches the connection back on.

Plan 6a (`.agents/plans/wyo-plan-6a-ozon-exchange-review-fixes-endless-retries-shipment-recheck-split-original-docs.md`) fixed what the
final review of Plan 6 found and left nine items here. The maintainer, 2026-11-19: «Fix all issues you left hanging now!» — the branch
`fix/ozon-exchange-open-items-of-review` (one commit, pull request #12) fixed seven of them:

- Fixed: **parts matched to parcels by position** when Ozon's answer to the packing report lacks `additional_data` — each part is read
  by its own number and matched by its products; by position only among parcels of the same contents; a part matched to no parcel is
  the problem `pack_parts_unknown` and no label is asked for (`internal/exchange/pack.go`, `assign`, `partsWithLines`).
- Fixed: **a stop of the wyo server between a write to Ozon and its record** — the report's sending (`pack_sent_at`, migration 0006)
  and the next reading are saved before the report leaves.
- Fixed: **marking codes of a product that is not in the posting** — a refusal of the adapter's own, `codes_product_not_in_posting`,
  naming the product (`internal/marketplace/ozon/codes.go`).
- Fixed: **the 5 MB limit applied after Ozon's whole API answer was read** — the documents' answers and the label files are read
  through one function that stops at the limit (`internal/marketplace/ozon/files.go`).
- Fixed: **the outbound gate allowing `*.ozone.ru` for every adapter** — the caller refuses, before anything leaves, a request to a host
  its own adapter does not list (`internal/sync/caller.go`).
- Fixed (found in Plan 6a): **a lost answer of a report that split the posting** — the original shown split after a report the wyo
  server sent is the problem `pack_parts_unknown`, never a cancellation; the reading of states leaves such an order to the packing's
  own reading until the packing is confirmed.
- Fixed (found in Plan 6a): **a Wildberries supply that lost an order before closing** — tested both ways (taken back, then closed; not
  taken back, never closed, the problem names the order: `TestAWildberriesSupplyThatLostAnOrderBeforeClosingGetsItBackOrIsNeverClosed`).
- Fixed (found in Plan 6a): **the original of the wyo server's own split shows as cancelled on the page «Заказы»** — the maintainer,
  2026-11-19, took the recommendation: «Отменён» stays, and the list shows under it the line «Разделён на части» with the parts'
  numbers (`src/lib/components/orders/OrderStateCell.svelte`); the details' line has the same name. The branch
  `fix/orders-list-shows-parts-of-a-split-order`.

Still open:

- **Documents `error` / `cancelled` wait and are asked again every 5 minutes**; how Ozon wants them «запрошены повторно» is not sourced
  (item 34).

### 37. What the smoke test of Plan 6 found and Plan 6 left (2026-11-18)

Found by the smoke test of Plan 6 on the built wyo server with the fakes; none of them is Plan 6's own work, so they wait for a decision:

- **Every page has an empty `document.title`**, and SvelteKit's page announcer reads «untitled page». To decide: a title for every page (a key
  of `messages/ru.json` each).
- **The exchange history in an order's details lays its rows out unevenly** at 390 px and at a computer's width: the date and the text sit
  on one line in some rows and on two in others, and there is no gap between the heading and the first row.
- **The overview's card of step 2 says «Этой возможности в программе пока нет»** although keys and accounts exist.
- **The phone's menu strip cuts long labels** — item 21.
- **The order of an Ozon order's exchange states with the fake fulfilment centre** is «упакован» before «этикетка передана»
  (the plan, section D point 7, lists the label first): the fake closes the parcels at the same moment it finishes the packing, so its
  event `order.packed` comes before the labels; a real fulfilment centre is expected to close the parcels after the labels are attached.
  To be checked in the first real run (item 34). On hold since 2026-11-29 with the connection to a fulfilment centre (item 44).

### 36. Splitting a posting before packing at Ozon (2026-11-18)

**On hold since 2026-11-29:** the connection to a fulfilment centre is switched off and hidden (item 44); the maintainer, that day:
«keep them open and mark them». Taken up again only if he switches the connection back on.

Left out of Plan 6 (`.agents/plans/wyo-ozon-fbs-exchange-with-a-fulfilment-centre-codes-packing-labels-shipment.md`, «Not in this
plan»): `/v1/posting/fbs/split` and `/v4/posting/fbs/ship/package`. The packing report splits the posting by the fulfilment centre's
parcels; the other two methods are taken up only if the check on a real account (item 34) shows the report cannot split.

### 35. Where Plan 6's code does less than its plan says (2026-11-18)

**On hold since 2026-11-29:** the connection to a fulfilment centre is switched off and hidden (item 44); the maintainer, that day:
«keep them open and mark them». Taken up again only if he switches the connection back on.

Found while implementing Plan 6; each is built in the cautious way and waits for a decision or a check on a real account:

- **A shipment Ozon already had, found and reused by the wyo server, is cancelled at Ozon when the fulfilment centre withdraws its
  hand-over request before the approval** (`internal/handover/control.go`, `empty`). The plan says only a shipment the wyo server made
  is cancelled. The fix is for the adapter contract's `MakeBatch` to say «found» or «made» and for the hand-over to keep it
  (`marketplace_supplies`).
- **The country of origin is not asked for before packing** (the research, §6, §7): a need that never empties would block an order for
  good. Ozon's own refusal of the packing report names it, and it is shown as a problem in Ozon's words.
- **The hand-over's documents are asked again every 20 seconds during the first 10 minutes after the request, then every 5 minutes**
  (the plan: every 10 seconds for 5 minutes); labels and the packing are read at the beat of the exchange's 20-second job (the plan:
  labels every 10 seconds). Nothing in Ozon's documents fixes either number.
- **When the answer of the packing report is lost after the report was made, the parts' numbers are unknown** and the order gets the
  problem `pack_parts_unknown`: the owner reads them in the Ozon cabinet.
- **The deadline of an Ozon posting is passed on only while the order is open**; the fulfilment centre refusing a new deadline is logged
  and not shown.

### 34. The checks of Plan 6 on the first real Ozon account and the first real fulfilment centre (2026-11-18)

**On hold since 2026-11-29:** the connection to a fulfilment centre is switched off and hidden (item 44); the maintainer, that day:
«keep them open and mark them». Taken up again only if he switches the connection back on.

Plan 6 is built against the fake Ozon and the fake fulfilment centre only (Ozon has no sandbox). The plan's «After the release»: a real
posting packed in one parcel and in two (the numbers of the parts and how the original posting shows); the words of
`exemplar/status`' `error_codes`; whether codes can be changed after packing; a label printed from the file the wyo server attached (its
size, the host of its link, whether the link works without the key, which barcode the fulfilment centre's scanner reads — then the scan
text can be sent with the label); when Ozon lets a shipment be made, and a second shipment on the same day; the body of
`act/get-pdf` and `act/get-barcode`; which role opens the shipment methods (the key check asks for all 17 writing methods and calls
`Posting FBS` the level to add); what automatic assembly does to a posting the fulfilment centre still packs
(`.agents/research/ozon-official-seller-api-check-2026-11-18.md`, §10, points 5 to 9). What they find becomes the next plan's premises.

### 32. Ozon's notifications to a public address (2026-11-18)

Left out of Plan 5: Ozon's «пуш-уведомления». Ozon itself says the notice of a new order may come late and the lists must be read
regularly (`#tag/push_types` of `api/ozon/seller-api.json`); wyo reads the lists. To be taken up if the reading proves too slow.
Plan 7 (2026-11-19) built the shared part `notifications.receive` and the address `/hooks/marketplace/<text>`; an Ozon adapter that
claims it needs only its own reading of the body and its networks.

### 30. The checks of Plan 5 on the first real Ozon account (2026-11-18)

Plan 5 is built against the fake Ozon only; Ozon has no sandbox. Only reading calls are made, so the checks are safe on a working shop
(`.agents/research/ozon-official-seller-api-check-2026-11-18.md`, section 10, points 1, 2, 4, 5): the format of `/v1/roles`' list of
methods and which role opens each method Plan 5 calls; the HTTP status of each key error; what `since` and `to` of the FBO list
compare (then the FBO window may become a mark); whether the unprocessed list holds a posting the buyer cancelled before packing; how a
split made in the cabinet shows (the parts' numbers, the original's status); the real limit headers and the budget's agreement with
them. What they find becomes Plan 6's premises.

### 27. Several fulfilment centres at once (2026-11-18)

**On hold since 2026-11-29:** the connection to a fulfilment centre is switched off and hidden (item 44); the maintainer, that day:
«keep them open and mark them». Taken up again only if he switches the connection back on.

Left out of Plan 4 (`.agents/plans/wyo-external-api-wildberries-fbs-exchange-with-a-fulfilment-centre-orders-stickers-codes-hand-over.md`,
«Not in this plan»): «Внешний API» holds one fulfilment centre, because the high-level plan names one setting. To be taken up if a
seller works with two.

### 25. What the owner still does in the Wildberries cabinet (2026-11-18)

**On hold since 2026-11-29:** the connection to a fulfilment centre is switched off and hidden (item 44); the maintainer, that day:
«keep them open and mark them». Taken up again only if he switches the connection back on.

Widened by Plan 8 (2026-11-20) to Яндекс Маркет: moving or cancelling an order the fulfilment centre did not pack in time (the wyo
server never moves or cancels; a day's shipment that holds such an order is a problem it names), removing goods from an order, the
shipment schedule and its kind, confirmation codes for Express, pallets and the waybill (item 43), the identifiers of item 24. The
README, section 12, names each.

Widened by Plan 6 (2026-11-18) to Ozon: cancelling a posting, removing products from it, the identifiers of item 24, a multi-box
product's boxes, automatic assembly, entrusted acceptance with cargo places, the warehouse's drop-off settings, passes. The README
(section 11) names each.

Left out of Plan 4: cancelling an order at Wildberries from wyo (the wyo server never cancels: a cancellation by the seller is fined —
an architecture test forbids the call), moving an order back from a closed supply, orders Wildberries wants shipped again, passes to
Wildberries' warehouses, days off. The README (section 11) names each; to be taken up only on the maintainer's request.

### 24. Identifiers other than marking codes (2026-11-18)

**On hold since 2026-11-29:** the connection to a fulfilment centre is switched off and hidden (item 44); the maintainer, that day:
«keep them open and mark them». Taken up again only if he switches the connection back on.

Widened by Plan 8 (2026-11-20) to Яндекс Маркет: a jewellery item's number (УИН), an import registration number (РНПТ) and a customs
declaration (ГТД), and a product split over several boxes (`partialCount`). The order gets a problem that names the identifier; the
owner enters it in the Яндекс Маркет cabinet.

Widened by Plan 6 (2026-11-18): Ozon may also require a customs declaration number, a batch registration number, a jewellery number, an IMEI,
a weight, and the number of boxes of a product sent in several. The order gets a problem that names the identifier; the owner enters it
in the Ozon cabinet.

Left out of Plan 4: a jewellery item's number (УИН), a phone's IMEI, the goods' GTIN, an expiry date and a customs declaration, which
Wildberries may require for an order. The order gets a problem that names the identifier and says it must be entered in the
Wildberries cabinet. A later plan sends them, once the neutral fulfilment-centre API carries them.

### 23. The checks of Plan 4 on the first real Wildberries account and the first real fulfilment centre (2026-11-18)

**On hold since 2026-11-29:** the connection to a fulfilment centre is switched off and hidden (item 44); the maintainer, that day:
«keep them open and mark them». Taken up again only if he switches the connection back on.

Plan 4 is built against the two fakes only. To check (the plan's «After the release»): a real order printed at 58 × 40 mm from the
sticker the wyo server attached, and the text its code gives to a scanner (then the scan text can be sent with the label); whether a
sticker changes when its order moves between two open supplies (the cautious choice: the labels are read again after the move and
compared); whether a second sending of codes replaces the first (the cautious choice: the earlier ones are removed first); how long a
verdict stays unfinished; which supplies Wildberries refuses without a transport box; the shipping points' list and the closing of a
supply on a real account (the sandbox has neither, so a test token is not capable of the hand-over's parts); the time between a
hand-over's request and its documents; notifications received at a real address behind a real certificate. Register item 5's points 1
to 6 and 8 are the same checks. What they find becomes the next plan's premises.

### 19. Orders the seller delivers to the buyer itself; tokens «Базовый» and «Сервисный» (2026-11-18)

**2026-12-04 — the next feature after the two Мегамаркет plans (Plans 15 and 16).** The maintainer: «Make sure the next feature in
backlog is to add DBS && CC to all marketplaces». One plan reads the orders the seller delivers to the buyer itself (DBS, Ozon's
rFBS) and the orders the buyer collects from the seller's own shop (C&C), in whichever of these schemes each marketplace has, for
Wildberries, Ozon and Яндекс Маркет. The reason given below no longer holds: since 2026-11-29 wyo only reads and passes no order
on, so it needs no buyer's address, and every adapter still drops the buyer's data at its edge. **Corrected the same day:** Мегамаркет
runs only DBS and C&C/P&C, not FBS or FBO (`.agents/research/megamarket-official-documents-check-2026-12-04.md`, section S), so Plan 15
reads Мегамаркет's DBS and C&C orders itself and adds the connector's two schemes `dbs` and `pickup` (the maintainer, asked whether to
rewrite the plans so: «Yes»). This item then reads the same two schemes for the other three marketplaces, reusing them.

**2026-12-04 — the two schemes exist** (Plan 15, pull request #26): the connector has `dbs` and `pickup`, both of them counted with
the seller's own warehouses (`Base()` is `fbs`), with their names and «?» on «Заказы», their filter and their states. The other
marketplaces' adapters reuse them.

Widened by Plan 7 (2026-11-19): Яндекс Маркет's DBS orders (and its cancellation requests, which only DBS has) are never read, a
warehouse of DBS only is stored with the mark «доставляет продавец»; LaaS orders are not asked for either.

Widened by Plan 5 (2026-11-18): Ozon's rFBS warehouses (`is_rfbs`) are stored with the mark «доставляет продавец» and their orders are
never read, for the same reason; the account's card counts them.

Left out of Plan 3: Wildberries' seller-warehouse schemes where the seller delivers to the buyer need the buyer's address, which wyo does
not store (rule R4 and the plan's «no buyer data»). A token of the type «Базовый» is refused, because its limits are too low for this work
(the orders feed once in three hours), and «Сервисный» is refused, because it belongs to a cloud service of Wildberries' catalogue. To be
taken up if sellers ask.

### 18. The checks of Plan 3 on the first real Wildberries account (2026-11-18)

Plan 3 is built against the fake Wildberries only (the maintainer, 2026-11-17: «Right now you'll have to do all work pretty much blindly»).
With a test token first (the sandbox), then with a Personal token (Plan 3, section I): that the token's fields are as Wildberries'
description says; the two hosts' `/ping`; the real limit headers and the budget's agreement with them; whether a new cabinet answers 403
until seller-warehouse sales are switched on, and in which words (the wyo server guesses the code `seller_warehouse_off`); whether a token
with the access level «только чтение» reads the orders (the methods carry Wildberries' mark `x-readonly-method`, which its documents do
not explain; until then the instructions ask for «чтение и запись»); whether «В доставке» is the right state for an FBO order the feed
does not mark cancelled (the feed has no status words — a choice of Plan 3, not a sourced fact); how soon a feed row follows its order;
and item 5's points 1 and 3. What they find becomes Plan 4's premises.

### 17. A help «?» button carries the same name as the button it explains (2026-11-18)

Found by the smoke test of Plan 2: `ButtonWithHelp` gives its «?» button the accessible name of the button beside it (for example both
are «Сделать копию сейчас»), so a screen reader hears two buttons with one name, and a browser test that looks a button up by its name
finds two. It is the library's convention as copied from the maintainer's other repository, so Plan 2 did not change it. To decide: a
name of its own for every «?» (for example «Что делает «Сделать копию сейчас»»), changed in `ButtonWithHelp` once, with its test.

### 16. The maintainer's checks of Plan 2 on a real server (2026-11-18)

Plan 2 (`.agents/plans/wyo-program-go-server-embedded-interface-database-owner-sign-in-installer-https-updates-signed-release.md`, «After
the release») is proven on GitHub's clean Ubuntu machines only, with a test certificate authority. The maintainer, 2026-11-17: «If the GH
Actions passes fine for you - not a problem!» — and checks a real server himself afterwards: a server of 1 core and 1 GB with Debian 12
or 13 (the pipeline has only Ubuntu) and a real domain; the installer from the README; a real Let's Encrypt certificate; the memory after
a day; an update from this release to the next one; a copy restored on a second server. What the checks find becomes the next plan's
premises.

### 15. Systems without systemd or OpenSSL 3, a Docker image, Windows (2026-11-18)

Left out of Plan 2: the installer refuses such a system and says why. To be taken up if sellers ask.

### 14. A second sign-in step and a list of allowed addresses (2026-11-18)

Left out of Plan 2: a code from a phone as a second step of signing in, and a list of addresses the wyo interface may be opened from.
Later, if asked.

### 13. A server without a domain name (2026-11-18)

Left out of Plan 2: a certificate for a bare address. The maintainer's request names a domain («asks the domain name»).

### 12. E-mail from wyo (2026-11-18)

Left out of Plan 2: a forgotten password by mail and notices by mail. A seller's server has no mail set up; a forgotten password is set
again on the server (`sudo wyo owner reset-password`) and notices live behind the bell.

### 11. An offline page and installing the wyo interface as an application on a phone (2026-11-18)

Left out of Plan 2: not asked for.

### 10. Postgres (2026-11-18)

The high-level plan: "not offered in the first stages". The database is SQLite in one file (`.specify/memory/constitution.md`,
principle VIII). To be taken up when a seller's data outgrows it.

### 9. A policy test for rule R7 (free and open) (2026-11-17)

Found by Plan 1 while writing the constitution: every other rule R1 to R6 names the test that enforces it, but rule R7 (Apache-2.0, no paid
edition, no licence key) has only the file `LICENSE`. "A rule is not finished until a policy test enforces it" (constitution, principle IV).
To build: a policy test that reads `package.json`, `go.mod`'s module files and any other manifest and fails when one names a licence other
than Apache-2.0, or when a source file asks for, checks or sells a licence key. It belongs to the first plan that adds a manifest beyond the
ones Plan 1 creates, or to Plan 2 (the release), whichever comes first. The maintainer decides when. Plan 2 (2026-11-18) added no
manifest and no feature switch, and its text does not name this test, so the item stays open.

### 8. The components the library does not hold yet (2026-11-17)

The maintainer, 2026-11-17: «I want you to reuse as much functionality as possible from [the other project] as well, as some things probably
are already implemented [there].» and «When I work with you here in this project, I want the same feel as if I work in [the other project].»
Plan 1 copies the components every screen needs (`docs/library-layout.md` lists them). **Copied by the plan that first needs one, with its
test, never rewritten:**

- `FilePicker`, `CodeNameSelect`, `FileFormatButtons`, `StepsCard`, `RowButtonForm`, `ReasonDialog`;
- ~~the searchable picker `Combobox` (the only user of the package `bits-ui`)~~ — copied by Plan 12 (pull request #23) on 2026-12-03,
  for the list of every time zone of the world on «Настройки» (`docs/library-layout.md`);
- ~~the list component `DataList` with `ColumnHeading` and `ColumnLegend`, `TickAllBox`, `DateRangeFields`~~ — copied by Plan 3 on
  2026-11-18 (`docs/library-layout.md`);
- ~~the shell parts (the header, the menu), the sign-in parts and the notification bell — Plan 2~~ — copied by Plan 2 on 2026-11-18
  (`docs/library-layout.md`); the rest of this list stays open.
- ~~`FilePicker` and `FileFormatButtons`~~ — copied by Plan 10 on 2026-12-02 (pull request #21, `docs/library-layout.md`), for the
  cost price loaded from a file; the rest of the list stays open.

### 7. More people who sign in (2026-11-17)

The first version has one owner who signs in. The high-level plan (`.agents/plans/Marketplace_connector_plan.md`, «What it is built of»)
describes "more people added by the owner". The maintainer, 2026-11-17: «What more people? … Is this a sought-after functionality?» Left out
until sellers ask for it. To decide when asked: who the people are, what each may see and do, and how an owner adds and removes them.

### 6. The trade-mark check of the name wyo (2026-11-17)

The maintainer, 2026-11-17: «Let's forget about the trademark, so far.» A web search on 2026-11-17 found no software product named «WYO».
Set aside; to be taken up if the maintainer asks, before the first public announcement.

### 5. The checks of the first real Wildberries account or test token (2026-11-17)

**Points 2, 4, 5, 6, 8 and 9 are on hold since 2026-11-29:** they concern the exchange with a fulfilment centre, switched off (item
44). Points 1, 3 and 7 still concern the reading of orders.

Nine facts that no official description file settles (`.agents/research/wildberries-official-description-files-check-2026-11-17.md`,
section 7). The maintainer holds no Wildberries key yet («Right now you'll have to do all work pretty much blindly»); every plan is built
against the fake Wildberries, and these are checked on the first real account or on Wildberries' test token, which works against its sandbox
with generated data:

1. Does `GET /api/v3/orders/new` still list an order the buyer cancelled within the first hour?
2. Does `PUT …/meta/sgtin` replace the codes sent before or add to them?
3. Which `wbStatus` a buyer's cancellation shows after the order is on assembly.
4. Which text the order sticker's code gives to a scanner (the field `barcode` of the sticker's answer is the likely one).
5. Whether a sticker stays valid when its order is moved between two open supplies.
6. Which supplies are refused with `FulfillmentSupplyBoxesRequired` when they have no transport boxes.
7. Which of the two limits a test token really meets in the sandbox: 150 requests a minute or 1 request a second.
8. How long the verdict `pending` of a marking code lasts in practice.
9. Whether the sandbox closes a supply without shipping parameters (the shipping methods exist only on the production host).

What a check finds becomes the next plan's premises; a fact is written only from the official documents or from the check, with the date.

### 4. Stage 6 — Мегамаркет; Авито and Лемана ПРО on demand (2026-11-17)

`.agents/plans/Marketplace_connector_plan.md`, «The marketplaces, in order» and «Stages 1–6». Мегамаркет after its documents are read
for the FBS steps (`docs/marketplaces/` holds its API descriptions). Авито and Лемана ПРО last, and only on demand: no ready client
exists, and Лемана ПРО issues keys only after an application; the advice given to the maintainer is to leave both out of the first
stages. A plan of its own, written when Stage 5 is released.

**2026-12-04 — Мегамаркет written as two plans** (the maintainer: «2 plans»; Stage 5 was dropped on 2026-11-29, so they did not wait
for it), not started: **Plan 15**,
`.agents/plans/wyo-megamarket-key-adapter-dbs-and-click-and-collect-orders-products-stock-fake-megamarket.md` — the token, DBS and
C&C orders (corrected the same day: Мегамаркет runs neither FBS nor FBO any more), shops, products, stock, the fake Мегамаркет; **Plan
16**,
`.agents/plans/wyo-megamarket-sales-the-financial-report-loaded-by-the-owner-advertising-and-profit.md` — sales from the orders, the
financial report the owner loads from the cabinet (Мегамаркет's API gives no money), the advertising report, profit. Research:
`.agents/research/megamarket-official-documents-check-2026-12-04.md`. Plan 16 starts after Plan 15's release. Авито and Лемана ПРО stay
on demand; this item closes for Мегамаркет when Plan 16 is merged.

**2026-12-04 — Plan 15 built against the fakes and merged** (pull request #26): Мегамаркет accounts with their DBS and C&C orders, the
seller's shops, products and stock. Its checks on a real cabinet are item 60; what it left out is items 61 to 63. Plan 16 is next.

**2026-12-04 — Plan 16 built against the fakes and merged** (pull request #27): Мегамаркет's sales read from its delivered orders, the
financial report the owner loads from the cabinet (the contract's part `money.file`), its advertising report, and profit counted only
for the sales a loaded report covers. Stage 6 is complete for Мегамаркет. Its checks on a real cabinet are item 64; what it left out went
to items 49 and 50. Авито and Лемана ПРО stay on demand, so this item stays open for them.

## Closed

### 2. Stages 3 and 4 — sales and money; planning (2026-11-17)

**2026-12-02 — Stage 3 written as three plans** (the maintainer: «3»): Plan 10
`.agents/plans/wyo-sales-returns-order-prices-cost-price-and-the-profit-page-with-preliminary-numbers.md`; Plan 11
`.agents/plans/wyo-money-the-marketplaces-financial-reports-final-numbers-delivery-storage-fines-and-every-other-charge.md`; Plan 12
`.agents/plans/wyo-advertising-spend-read-from-the-three-marketplaces-with-the-optional-ozon-advertising-key.md`. His answers that day, in
his words: the cost price typed once for a product matched by barcode, then article, counting on every marketplace, each price from its day
— «yes»; typed and loaded from a file — «both»; profit before and after tax — «with tax»; the past read 12 months back — «12 months»; the
prices of each order — «Yes»; one page «Прибыль» with three tabs, on the phone's strip, and a card on «Обзор» — «Agree»; Ozon's advertising
— «Second key, optional, with explanation how to get it and what it is for». Stage 3 closes here when Plan 12 is merged; Stage 4 stays open.

**2026-12-02 — Plan 10 merged** (pull request #21): sales, returns, the prices of orders, the cost price and «Прибыль» with preliminary
numbers. Left to Plan 11, as Plan 10's «Not in this plan» says: the financial reports — the final amounts, Wildberries' and Ozon's
delivery, storage, fines and every other charge, Wildberries' sales older than 90 days; left to Plan 12: advertising spend and the second
Ozon key; the rate lists are item 49.

**2026-12-02 — Plan 11 merged** (pull request #22): the money documents of the three marketplaces — final amounts, delivery, storage,
fines and every other charge, control totals, 12 months of history, Wildberries' sales older than 90 days. Left to Plan 12: advertising
spend and the second Ozon key; the marketplaces' other money documents are item 50; the checks on real accounts are item 47.

**2026-12-03 — Plan 12 merged** (pull request #23): advertising spend of the three marketplaces, counted once — Wildberries' list of
advertising charges with each campaign's spend per product, Ozon's optional key of its advertising cabinet shown beside the accruals,
Яндекс Маркет's advertising sheets regrouped as «Реклама» — with «Рекламные кампании» and the column «Реклама» on «Прибыль»; the
owner's time zone (item 52); one seller's accounts sharing the seller's budget (item 51). **Stage 3 is complete**; Stage 4 stays open.
Left out: advertising statistics (item 53) and Wildberries' banner campaigns (item 54); the checks on real accounts are item 48.

**2026-12-03 — Stage 4 written as two plans** (the maintainer: «2 plans»), not started: Plan 13
`.agents/plans/wyo-purchasing-page-sales-speed-days-of-stock-what-to-buy-and-when-the-purchase-list-file-and-advertising-statistics.md` — the
speed of sales, the days of stock, what to buy and by which day, the purchase list as a file, the page «Закупка», one real warehouse
counted once, the owner's own numbers, the advertising statistics (item 53) and the leftovers of Plan 12; Plan 14
`.agents/plans/wyo-goods-on-the-way-to-the-marketplaces-warehouses-read-from-wildberries-ozon-and-yandex-market-for-the-purchase-list.md` — the goods
on their way to the marketplaces' own warehouses, read from the three marketplaces. His answers that day, in his words: the speed from
the units ordered, cancelled ones left out — «yes»; 30 days by default with 7, 14, 30 or 60, the days without stock left out — «yes»; one
physical warehouse of several marketplaces counted once — «yes»; the goods on the way read, only read — «yes»; the owner's numbers typed
or loaded — «yes, and don't forget to explain it to the user»; the settings of a product — «You tell me»; «Пора заказать», the bell and
«Обзор» — «Yes»; the days of every warehouse — «Yes»; the page's name — «Закупка»; «2 plans. Make sure you pick up whatever leftovers
after the plan 12». Research: `.agents/research/marketplaces-supplies-on-the-way-official-documents-check-2026-12-03.md`. The checks on
real accounts are items 55 and 56. Stage 4 closes when Plan 14 is merged.

**2026-12-03 — Plan 13 merged** (pull request #24): the page «Закупка» — the speed of sales over the days with stock (a daily
record of stock kept 61 days), the days the stock lasts, the day to order by and the units to buy rounded up to the pack, with every
number explained; the owner's numbers (purchase settings, «На моём складе», «Заказано у поставщика») typed or loaded from a file;
«Список закупки» as CSV or Excel; one physical warehouse of several marketplaces counted once on «Остатки»; the card on «Обзор» and
the bell; the advertising statistics (item 53, closed). «В пути» stays «—» until Plan 14. Left out: a forecast with seasons (item
57), the marketplaces' own days of stock (item 58); the checks on real accounts are item 55. Stage 4 closes when Plan 14 is merged.

**2026-11-29:** «the fulfilment centre's charges where its API gives them» is dropped with the connection (item 44); Stage 4's planning
— what to buy and when — is the replenishment the maintainer named that day («helping to see the sales picture, and necessity to
replenish the stock»).

Stage 3: sales and returns, the marketplaces' commissions, logistics and advertising spend read in; the cost price typed per product; profit
per product and per marketplace; the fulfilment centre's charges where its API gives them. Stage 4: how many days each product's stock will
last at the present speed of sales, what to buy and when, a purchase list as a file. A plan of its own for each, written when the stage
before it is released. Left out on purpose (other products do them, each adds a risky write to a marketplace): automatic price changes,
advertising bid management, automatic answers to reviews, competitor tracking.

**Closed 2026-12-03 by Plan 14** (pull request #25): the goods on their way to the marketplaces' own warehouses — Wildberries'
deliveries, Ozon's analytics of stock, Яндекс Маркет's supply requests — read every 30 minutes with the stock and by «Обновить», only
read; «В пути» on «Закупка» counts the units not yet accepted by one rule, shows the planned ones and the deliveries long on their way
(30 days past their day; the bell says how many), lists every delivery in a product's details, and says «не видно» with the reason where
a key does not open them; «Остатки» shows «Едет на этот склад». **Stage 4 is complete.** The checks on real accounts are items 55 and
56; left out: a forecast with seasons (item 57), the marketplaces' own days of stock (item 58).

### 53. Advertising statistics: shows, clicks, orders from advertising (2026-12-03)

Left out of Plan 12 (`.agents/plans/wyo-advertising-spend-read-from-the-three-marketplaces-with-the-optional-ozon-advertising-key.md`, «Not in this plan»): the readings of advertising spend also bring each campaign's shows, clicks and orders
from advertising (Wildberries' `fullstats`, Ozon's `products/sku`), and the share of advertising in revenue could be counted from them;
nothing of it is kept or shown. The maintainer, 2026-12-03: «Leave them out, keep in register for next plans». Open until a later plan
shows them.

**2026-12-03 — taken into Plan 13** (`.agents/plans/wyo-purchasing-page-sales-speed-days-of-stock-what-to-buy-and-when-the-purchase-list-file-and-advertising-statistics.md`,
section I; the maintainer, asked whether it goes into Plan 13: «include»): the shows, clicks, additions to the cart and orders of
Wildberries' `fullstats` and Ozon's `products/sku` are kept, Яндекс Маркет's three statistics reports are read, and «Прибыль» shows them
with CTR, ДРР and the share of advertising in revenue. Closes at Plan 13's merge.

**Closed 2026-12-03 by Plan 13** (pull request #24): the readings of advertising keep each campaign's shows, clicks, additions to
the cart, orders and their sum as the marketplaces give them (Wildberries' `fullstats`, Ozon's `products/sku`, Яндекс Маркет's three
statistics reports, one generation in 2 minutes); «Прибыль» shows them in «Рекламные кампании» and «Реклама этого товара» with CTR,
ДРР and the share of advertising in revenue counted by wyo, and «маркетплейс не даёт этих данных» where a marketplace gives none; a
card of several sizes is counted whole and says so.

### 52. «Прибыль» counts its periods in the browser's day; the documents and sales carry Moscow's days (2026-12-02)

Found by the smoke test of Plan 11 (`.agents/reports/wyo-plan-11-money-documents-smoke-test-report.md`, observation 1): the presets of
«Прибыль» («7 дней», «Этот месяц» …) and the day a new cost price starts on are counted in the browser's day
(`src/routes/(app)/profit/+page.svelte`, «The browser's today», Plan 10; `src/lib/profit/period.ts`), while the sales, the money
documents and their days are the marketplaces' Moscow days. A browser west of Moscow (Kaliningrad, one hour a day) leaves out the
sales of Moscow's today; one east of Moscow (Новосибирск, from local midnight to Moscow's midnight) moves «7 дней» one day forward,
so the first of the seven Moscow days drops out and the last has no sales yet. In the run the machine was 7 hours behind Moscow and
«7 дней» showed 4 sold instead of 5. Open decision for the maintainer: keep the browser's day (Plan 10's choice), or count the
presets and the cost price's first day in Moscow's day.

**2026-12-03 — decided, built by Plan 12** (`.agents/plans/wyo-advertising-spend-read-from-the-three-marketplaces-with-the-optional-ozon-advertising-key.md`, section J). The maintainer: «Actually, make the wyo user enter the time zone. If
they don't - Moscow time zone is assumed (they must know). Show the time zone somewhere in the top header (inconspicuously, light color,
probably under the logo, don't make the the header height larger, or, better, put it right under the header, aligned left, just 5-10px
underneath, must contrast the background, but, again be light, 30% transparent (or similar approach) ).»; «Yes, time and time zone
appears.»; «Настройки is fine»; «Every date and time». Closes when Plan 12 is merged.

**Closed 2026-12-03 by Plan 12** (pull request #23): the owner chooses the time zone on «Настройки», section «Часовой пояс»;
Moscow's is counted until one is chosen, and the line under the top bar says so. Every date and time shown and every period of
«Прибыль» follow it; a sale's day is its moment's day in the zone, rewritten when the zone changes; an amount a marketplace names only
for a whole day keeps its day.

### 51. Two accounts of one seller spend the seller's limits twice (2026-12-02)

Found while Plan 11 was built
(`.agents/plans/wyo-money-the-marketplaces-financial-reports-final-numbers-delivery-storage-fines-and-every-other-charge.md`): the
marketplaces count their limits per seller — Wildberries per seller profile («на профиль продавца»), Яндекс Маркет per cabinet for
every `/businesses/{businessId}/…` method and for every report («к кабинету»; `x-resource-limit-config.subject: business`,
`.agents/research/yandex-market-sales-and-money-check-2026-12-02.md`, lines 177 and 492) — while the wyo server counts each budget
per account (`internal/sync/budget.go`, `BudgetKey`), and `Create` in `internal/accounts/accounts.go` adds a second account with a key
of a seller already added. Two such accounts send twice what the seller may; the marketplace answers 429, which the caller waits out
or comes back from later, so nothing is lost, but rule R5 is not kept for them. Open decision for the maintainer: either a second
account of a seller already added is refused («Этот продавец уже добавлен»), or the accounts of one seller share one budget.

**2026-12-03 — decided, built by Plan 12** (`.agents/plans/wyo-advertising-spend-read-from-the-three-marketplaces-with-the-optional-ozon-advertising-key.md`, section K). The maintainer: «If you add another shop - (why not?), just split the
requests between them. More shops, less requests per shop. Is that not clear?» A second account of a seller stays accepted; the accounts
of one seller share the seller's budget. Closes when Plan 12 is merged.

**Closed 2026-12-03 by Plan 12** (pull request #23): every budget of the caller is the seller's — the marketplace's code and the
seller profile the key was found to belong to — so the accounts of one seller share it and each reads more slowly the more share it;
a key whose seller is not known yet keeps its account's own budget (`TestTwoAccountsOfOneSellerShareTheSellersBudget`).

### 31. Ozon's FBO orders older than 30 days (2026-11-18)

Left out of Plan 5: the FBO list is read for the last 30 days at each reading, because what its `since` compares is not sourced; an
older FBO order keeps the last state read. Revisited after the check of `since` on a real account (item 30). Plan 5 also did not build the sentence in an
older FBO order's details that says its state is no longer read (plan section B): the adapter's window is its own, and the wyo
interface has no way yet to know it; to be built with that revisit.

**2026-12-02 — taken into Plan 10**
(`.agents/plans/wyo-sales-returns-order-prices-cost-price-and-the-profit-page-with-preliminary-numbers.md`, section C): once a day the FBO
postings of the last 90 days are read again with their money, so whatever `since` compares, a posting delivered or cancelled after its 30th
day gets its state; an FBO order older than 90 days whose state is not final says in its details that Ozon no longer reports it. Closes at
Plan 10's merge.

**Closed 2026-12-02 by Plan 10** (pull request #21): the FBO postings of the last 90 days are read again once a day with their money; an FBO
order older than 90 days whose state is not final says in its details that Ozon no longer reports it.

### 20. Wildberries' product cards, prices of orders, old orders (2026-11-18)

Taken into Plan 9 (2026-11-21, the maintainer: «Yes, include the names»; the plan rewritten on 2026-11-29 keeps it, item 29): a
Wildberries order line gets its product's name from the
product cards (the contract part `products.read`). Prices of orders and orders older than 90 days stay open here.

**2026-12-02 — the rest taken into Plan 10**
(`.agents/plans/wyo-sales-returns-order-prices-cost-price-and-the-profit-page-with-preliminary-numbers.md`, section E): each order line
shows «Цена для покупателя» and «Ваша цена», and the order «Вам перечислят» once sold (the maintainer, question 6: «Yes»). Orders older than
90 days: «Заказы» stays at 90 days and older sales show only on «Прибыль» (the maintainer, question 5: «12 months»). Closes at Plan 10's
merge.

**2026-11-29 — names built by Plan 9** (pull request #20): a Wildberries order line without a name is named from the catalogue by
its card after each reading of it. Prices of orders and orders older than 90 days stay open (Stage 3, not asked).

Widened by Plan 7 (2026-11-19): Яндекс Маркет's product cards and prices; an order's lines show the article, the name and the
barcodes (read by `getOfferMappings` when the key has the level «Просмотр товаров и карточек»).

Widened by Plan 5 (2026-11-18): Ozon's product cards and prices; an Ozon order's lines show the name and the barcodes, the cards are the
contract part `products.read` of a later stage.

Left out of Plan 3 (`.agents/plans/wyo-wildberries-keys-adapter-synchronisation-engine-order-list-request-journal.md`, «Not in this
plan»): the order list shows the product's kind, brand and size the orders feed gives — photographs and full names need reading the
product cards (the contract part `products.read`, a later stage); the prices of orders are read with the money (Stage 3 of the
high-level plan); orders older than 90 days and Wildberries' archive are not read, because the feed keeps 90 days and history before the
installation was not asked for.

**Closed 2026-12-02 by Plan 10** (pull request #21): each order line shows «Цена для покупателя» and «Ваша цена», each order — in the list
and in its details — «Вам перечислят» once sold; older sales show on «Прибыль».

### 29. Stock (2026-11-18)

Register item 1's second half, left out of Plan 5: what lies in each marketplace's warehouses and the fulfilment centre's free stock
sent to every marketplace. A plan of its own after Яндекс Маркет, with the stock part of the neutral fulfilment-centre API first.

**2026-11-21 — written as three plans, not started** (the maintainer: «Go ahead and create a plan», «2 plans», then «3 plans»).
His answers: with a fulfilment centre, its number as it comes («The fulfillment center's number if there is FO plugged in. if not -
then it is wyo that takes care of it … this software may not have the FO plugged in and function purely stand-alone so the business
logic must take it into consideration»); three modes, mixed per marketplace («WYO only reads data from Marketplaces while the WMS for
the same seller is integrated with marketplaces but not with WYO; WYO reads and writes the products because it itself takes care of
product counts …; and WYO reads and writes the product counts but writes only via integrated WMS», and the fulfilment centre's system
may write Ozon's and Яндекс Маркет's stock itself «even if the integration from WYO to WMS is off»); a switch, nothing written by
default («Let's make a switch»); the choice «Остатки этого склада» per seller's warehouse — «Yes»; the warning «Остатки этого склада
меняет кто-то ещё» — «Yes»; own warehouses as a list — «A list»; the first count typed, from a file and from a marketplace — «All
three»; a product the fulfilment centre does not know — «Writing 0». Research:
`.agents/research/marketplaces-stock-official-documents-check-2026-11-21.md`. The plans, in order, each after the release of the one
before:

- Plan 9 `.agents/plans/wyo-stock-part-1-of-3-products-and-stock-read-from-the-marketplaces-and-the-fulfilment-centre-stock-page-wildberries-product-names.md`
  — products and stock read from the three marketplaces and the fulfilment centre, the one matching rule, the page «Остатки» that only
  shows, Wildberries names in order lines (item 20);
- Plan 10 `.agents/plans/wyo-stock-part-2-of-3-the-choice-per-warehouse-and-sending-the-fulfilment-centres-free-stock-to-the-marketplaces.md`
  — the choice per warehouse, the fulfilment centre's numbers written as they come, 0 for a product it does not know, the warning;
- Plan 11 `.agents/plans/wyo-stock-part-3-of-3-own-warehouses-and-own-count-without-a-fulfilment-centre-lowered-by-orders-written-to-the-marketplaces.md`
  — «Мои склады», wyo's own count lowered by orders and raised by cancellations, every change recorded, written to the chosen warehouses.

**2026-11-29 — rewritten as one plan** (item 44; the maintainer: wyo only reads and shows stock and never writes a number to a
marketplace — «Yes»). Plans 10 and 11 above are dropped and their files deleted; the answers about writing (the modes, «Let's make a
switch», own warehouses, the first count, «Writing 0») no longer apply. Plan 9 is now
`.agents/plans/wyo-stock-products-and-stock-read-from-the-marketplaces-stock-page-that-only-shows-wildberries-product-names.md` —
products and stock read from the three marketplaces, the page «Остатки» that only shows, Wildberries names in order lines (item 20); no
fulfilment centre and no matching. It starts after Plan 8a is released.

**2026-11-29 — widened at Plan 9's start** (the maintainer, answering three of its «Not in this plan» items): one product in every
place — «across marketplaces, matched by barcode, then article»; Яндекс Маркет cabinets with groups of warehouses — «include»; the
phone's strip — item 21.

This item and item 1's stock half close at Plan 9's merge.

**Closed 2026-12-02 by Plan 9** (pull request #20): products and stock read from the three marketplaces and shown on
«Остатки», only read; one product across marketplaces matched by barcode, then article; Яндекс Маркет groups of warehouses;
Wildberries product names in order lines. The checks on the first real accounts are item 45.

### 1. Stage 2 — Ozon and Яндекс Маркет; stock (2026-11-17)

**2026-11-29:** the exchange with a fulfilment centre built for Ozon and Яндекс Маркет (Plans 6, 6a, 8) is switched off with the
connection (item 44); the stock half is only read and shown (item 29, Plan 9).

Keys, the order list and the same exchange with a fulfilment centre for Ozon and Яндекс Маркет. Stock: what lies in each marketplace's
warehouses, and the fulfilment centre's free stock sent to every marketplace that sells from it, so a sale on one lowers what the others
offer. Needs the stock part of the neutral fulfilment-centre API, which Plan 1 does not write. A plan of its own, written when Stage 1
(Plans 2, 3 and 4) is released.

**2026-11-19 — Plan 7 implemented** (branch `feat/yandex-market-accounts-orders`): the Яндекс Маркет key, its shops and
warehouses, FBS, Express and FBY orders read by changes and by notifications with a safety read, test orders marked and counted
nowhere, the fake Яндекс Маркет. Plan 8 (the writing calls and the exchange) is next, after the maintainer's fulfilment software
adds what its plan names.

**2026-11-19 — Яндекс Маркет written as two plans** (the maintainer: «write the plan for Яндекс Маркет», «2»), not started:
Plan 7 (`.agents/plans/wyo-yandex-market-key-reading-orders-notifications-safety-read-test-orders-fake-yandex-market.md`) — the key,
reading orders, notifications with a safety read every 15 minutes, test orders marked and counted nowhere, the fake Яндекс Маркет; it
starts after the fixes of item 38 are merged. Plan 8
(`.agents/plans/wyo-yandex-market-fbs-and-express-exchange-with-a-fulfilment-centre-codes-labels-daily-shipment-courier-code.md`) — the
FBS and Express exchange; it starts after Plan 7 and after the release of the maintainer's fulfilment software that adds the label
size of each warehouse, orders a courier collects after a code check, and the test mark to its seller API (its plan is kept in the
maintainer's other repository). Research: `.agents/research/yandex-market-official-partner-api-check-2026-11-19.md`. Stock stays open
here after both.

**Closed 2026-12-02 by Plan 9** (pull request #20): the stock half is built (item 29); the keys and orders of Ozon and
Яндекс Маркет were built by Plans 5 and 7, their exchange by Plans 6, 6a and 8, switched off by Plan 8a (item 44).

### 21. The phone's menu strip cuts long labels (2026-11-18)

Found by the smoke test of Plan 3: at 390 × 844 the strip at the bottom holds five items and «Ещё», so «Маркетплейсы» and «Журнал
запросов» are drawn cut («Маркетп…», «Журнал з…»). It is the library's rule as copied from the maintainer's other repository (five
items, a label cut to its width), so Plan 3 did not change it. To decide: a short label of its own for the strip (a key such as
`nav.journal.short`), fewer items in the strip, or two lines of small letters.

**2026-11-29 — taken into Plan 9** (the maintainer: «put «Остатки» on the strip in place of «Журнал запросов»», which moves the
journal to «Ещё»). Whether «Маркетплейсы» is still cut is measured by Plan 9's smoke test and asked at once. Built by Plan 9
(pull request #20): the strip holds «Обзор», «Заказы», «Площадки», «Остатки», «Настройки»; «Журнал запросов» is in «Ещё».

**2026-12-02 — «Маркетплейсы» was still cut:** Plan 9's smoke test measured it at 71 px in a label of 57 px at 390 × 844. The
maintainer chose a short label for the strip: «Use "Площадки"». The strip writes «Площадки» (`phoneLabelKey`, the text
`nav.marketplacesPhone`); the left column, the «Ещё» sheet, the page's heading and the help texts keep «Маркетплейсы». A browser
test of the strip fails when any of its labels is cut.

**Closed 2026-12-02 by Plan 9** (pull request #20): no label of the strip is cut.

### 3. Stage 5 — supplies to marketplace warehouses through the fulfilment centre (2026-11-17)

Dropped by the maintainer on 2026-11-29 (item 44): asked whether Stage 5 is dropped completely — «Yes»; «Is WYO supposed to do any
supplies? … What supplies? What for?». The text it had, kept as it was:

A supply request sent, the packed boxes' contents received, the marketplace's box file and labels produced. Needs the supply parts of the
neutral fulfilment-centre API (`docs/fulfilment-centre-api.md`), which Plan 1 does not write. A plan of its own, written when Stage 4 is
released.

### 26. Packing without a fulfilment centre (2026-11-18)

Dropped by the maintainer on 2026-11-29 (item 44): «WYO now only reads and analyzes» — wyo never packs an order, prints a marketplace's
sticker or confirms an order itself. The text it had, kept as it was:

Left out of Plan 4: printing the marketplace's stickers from wyo itself for a seller who packs alone. The high-level plan
(`.agents/plans/Marketplace_connector_plan.md`, «Not in this plan») leaves it out; to be taken up if sellers ask.

### 33. The fulfilment-centre client ignores the neutral API's `Retry-After` (2026-11-18)

Found by Plan 5 (`.agents/plans/wyo-ozon-key-reading-adapter-orders-with-several-products-fake-ozon.md`) when every adapter came to
name its own limit headers: the neutral API answers `429 rate_limited` with `Retry-After` (`api/fulfilment-centre.yaml`), but the
fulfilment-centre client's limit group names no header, so after a 429 the caller waits one second, doubling, as it always did. Plan 5
kept that behaviour unchanged. To decide: name `Retry-After` in the group of `internal/fulfilment/endpoint.go`, with its test.

Closed by Plan 7 (`.agents/plans/wyo-yandex-market-key-reading-orders-notifications-safety-read-test-orders-fake-yandex-market.md`,
section A.1), 2026-11-19, at its merge: the fulfilment centre's limit group names `Retry-After`, read by the one reading of a wait
header (`waitOf`, `internal/sync/budget.go`; `TestATooManyRequestsAnswerIsWaitedOutAsLongAsItsRetryAfterSays`,
`internal/fulfilment`).

### 22. A fulfilment centre that names transport boxes (2026-11-18)

Found while implementing Plan 4: the fake fulfilment centre never names a number of transport boxes in a hand-over (`transport_boxes`
is empty), so the step «Добавление коробов» is proven through the hand-over's runner with a recorded hand-over, not through the fake's
own `handover.requested`. Likewise the fake Wildberries cannot refuse putting an order into a supply, or closing a supply for missing
shipping, on command: the exchange's tests wrap it with scripted refusals in Wildberries' own error shape
(`internal/exchange/rig_test.go`, `refuse`). To decide: a control that names boxes and a fault kind «refuse with this code», in the
plan that next touches the fakes.

Half done by Plan 5 (2026-11-18): the fake kit has the fault kind `refuse` (a given status and body, a given number of times,
`internal/fakes/fakekit/faults.go`), used by the fake Ozon's and the Ozon adapter's tests; the boxes named by the fake fulfilment centre
and the end of the exchange tests' own scripted refusals are Plan 6's.

Closed by Plan 6 (`.agents/plans/wyo-ozon-fbs-exchange-with-a-fulfilment-centre-codes-packing-labels-shipment.md`, section F), 2026-11-18, at its
merge: the fake fulfilment centre names transport boxes in `handover.requested` on command, and the exchange's tests use the kit's fault
«refuse with this answer» in place of their scripted refusals.

### 28. The new orders are rewritten every minute while «Внешний API» is filled (2026-11-18)

Found by Plan 4's budget test: with the exchange on, the engine reads the new orders every minute and writes every order that is still
new at the marketplace again, and every reading of the states writes every open order again. Correct, but slow with many open orders
(about 1.5 ms a query under the race detector), so the test of a whole hour runs with 50 orders and the test of 500 orders runs for its
six busiest minutes. To decide: write an order only when something of it changed.

Closed by Plan 5 (`.agents/plans/wyo-ozon-key-reading-adapter-orders-with-several-products-fake-ozon.md`, section C), 2026-11-18: a
reading compares what it read with the stored order (its state, its deadline, its lines) and writes nothing when they are equal
(`TestAReadingThatChangedNothingWritesNothingButItsRecordOfTheReading`, `internal/sync`).
