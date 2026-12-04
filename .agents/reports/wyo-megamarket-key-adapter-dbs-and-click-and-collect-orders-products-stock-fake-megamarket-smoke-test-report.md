# Smoke test of Plan 15 — Мегамаркет: the token, DBS and C&C orders, products, stock, the fake Мегамаркет

Plan: `.agents/plans/wyo-megamarket-key-adapter-dbs-and-click-and-collect-orders-products-stock-fake-megamarket.md`.
Run on 2026-12-04 on the development machine `server` (4 cores, 15 GB; 8 GB available). A Node script with Playwright did the run,
using the `smoke-testing` skill's `node <script>` form; no MCP browser was available in the session. It ran against the test build of
the wyo server and of the fakes (`bin/wyo-test`, `bin/wyofakes`, built by `scripts/e2e/build.sh` after the last change), in a data
folder of the run's own, with an owner made for the run. No token, password or cookie was printed or written down.

```
Smoke Test PASSED

Servers: started and stopped (the wyo server on 127.0.0.1:8790, the fake marketplaces on :8791, the fake fulfilment centre on :8792)
- The meta call (name wyo, mode test), an unknown API address (404 not_found), an unknown page address: passed
- Signing in: a wrong password refused, the right one opens «Обзор»; «Обзор» at 390 and 1280: passed
- «Маркетплейсы»: a Мегамаркет account added through the form (the token typed in the page). Its card shows:
  - the token as «заканчивается на …» and nothing more;
  - the shop that works, and the switched-off one marked «Выключен в кабинете»;
  - the note of the two schemes and the note of the warehouses learned from orders;
  - the note that sales, financial reports and advertising are not read;
  - «Реклама» «Не читается: почему, написано ниже»;
  passed
- A token the fake Мегамаркет does not know: refused with «Мегамаркет не принял токен…» on the token box; no account added: passed
- «Заказы», read with «Обновить» pressed on the page:
  - three shipments: a DBS one «Новый», a DBS one through CDEK «На сборке», a C&C one «На сборке»; each is of its scheme;
  - the DELIVERY_BY_GOODS shipment is absent;
  - the filter «Схема» = «Выдача из магазина (C&C)» shows one order;
  - the CDEK order's details show its two lines MUG and PLATE;
  - 1280 draws the table; 390 draws three cards;
  passed
- The states moved at the fake (the DBS order SHIPPED, the C&C one DELIVERED) and read again: «В доставке», «Получен покупателем»: passed
- «Маркетплейсы» after the orders, at 390 and 1280:
  - «Склады, которые wyo узнал из заказов» lists «Север» (номер 77) and «Магазин на Ленина» (номер 91, «Место магазина…»);
  - the switched-off shop waits for its first order to get stock;
  passed
- «Остатки» → «По складам» after «Обновить» pressed on the page, at 390 and 1280:
  - «Север» has «Доступно» 7;
  - «Магазин на Ленина» says «Мегамаркет не отдаёт остатки этого магазина» with the time of the refusal, never 0;
  - the warehouse's products show «Карточка заблокирована» on PLATE only;
  - «По товарам» at both widths;
  passed
- «Журнал запросов», «Закупка», «Прибыль» at 390 and 1280: passed
- After every screen: no console error, no raw text key, no sideways scroll at 390, no request to an address but the wyo server's
  own: passed
- R3: the fake Мегамаркет received 19 calls, every one of the six reading methods (order/search, order/get, store/find, card/get,
  card/getAttributes, stock/get); the fake fulfilment centre received none: passed
- R4: the token, less its last four characters, is in no page's source and no answer of the wyo server's `/api`: passed
Waiting for the maintainer: the checks on the first real Мегамаркет cabinet (the register's item for Plan 15's checks)
Cleanup: completed — both servers stopped, the ports free, the data folder and the password file deleted, no automation browser left
```

134 checks passed in all. Beyond the script's checks, the screenshots show the following:

- At 390 the account's card holds its three notes below «Склады, которые wyo узнал из заказов», with no sideways scroll.
- The shop's card on «Остатки» shows «Отказ получен» with the time, where a warehouse shows «Товаров с числом».

The screenshots were kept in the session's scratch folder only.

## Found while implementing

- **Adding a Мегамаркет account takes about 5 seconds.** The trace of the browser test measured 5 013 ms for `POST /api/v1/accounts`.
  The cause is the key check: it makes four requests (one card, one order, the shops that work, the switched-off shops), and the
  cautious limit of one request a second spaces them out. The form shows its busy button meanwhile. The browser test
  `e2e/specs/megamarket.spec.ts` had expected the answer within an assertion's default 5 seconds; it now waits up to 15 seconds for
  that one answer, with the measured cause written beside it. That test was new in this plan and had never passed.
- **On «Остатки» a product's blocked badge appears twice in the page**: once in the table (drawn from 768 pixels up) and once in the
  phone card (drawn below 768). Each width shows only one of them. The browser test now looks for the badge inside the table only.
- The smoke script's own mistakes were fixed in the script, and none of them was a defect of the wyo server or the interface:
  - it counted before the page had finished loading;
  - it pressed the add-account opener, but the form stays open after a saved account (`after="stay"`);
  - it looked for table rows at phone width;
  - in one run, an earlier wyo server was still holding the port.
