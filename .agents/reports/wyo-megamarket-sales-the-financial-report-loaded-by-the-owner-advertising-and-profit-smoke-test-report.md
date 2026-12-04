# Smoke test of Plan 16 — Мегамаркет: sales, the financial report loaded by the owner, advertising and profit

Plan: `.agents/plans/wyo-megamarket-sales-the-financial-report-loaded-by-the-owner-advertising-and-profit.md`.
Run on 2026-12-04 on the development machine `server` (4 cores, 15 GB; 8 GB available). A Node script with Playwright did the run,
using the `smoke-testing` skill's `node <script>` form (step 14); no MCP browser was available in the session. It ran against the test
build of the wyo server and of the fakes (`bin/wyo-test`, `bin/wyofakes`, built by `scripts/e2e/build.sh` after the last change), in a
data folder of the run's own, with an owner made for the run. No token, password or cookie was printed or written down.

The fake Мегамаркет was given two cards (MUG and CUP), three delivered shipments and one day of advertising:

- A, one MUG at 1 000 ₽;
- B, a MUG at 300 ₽ and a CUP at 700 ₽;
- C, one MUG at 1 000 ₽, made 26 days ago;
- the campaign «Осенняя кампания».

The cost prices were 500 ₽ and 200 ₽. The financial reports were made by the fake's maker (`financial-report`), as the browser tests
make theirs.

```
Smoke Test PASSED

Servers: started and stopped (the wyo server on 127.0.0.1:8790, the fake marketplaces on :8791, the fake fulfilment centre on :8792)
- The meta call (name wyo, mode test), an unknown API address (404 not_found): passed
- Signing in; a Мегамаркет account added through the form on «Маркетплейсы» (the token typed in the page): passed
- The catalogue (2 products) and the sales (4 records: A, B's two products, C) read; the advertising read, one report a day: passed
- Before any report:
  - «Обзор»: the sales card says the profit waits for a financial report;
  - the bell: «Мегамаркет: 1 продажа старше 21 дня без финансового отчёта», whose link opens «Прибыль»;
  - «Прибыль»: Мегамаркет's card and the business card say why the profit is not counted, the preliminary numbers are shown, no
    profit; «Где взять отчёт» names «Финансы»; «Как получить точную прибыль Мегамаркета» is there;
  - «Рекламные кампании» lists «Осенняя кампания»;
  passed
- Report № 001 (A): «загружен: 1 заказ», «Сходится», «Посчитано по 1 продаже из 4», profit 300,00 ₽: passed
- Report № 002 (B, C and a shipment of a shop not in wyo):
  - the other shop's shipment 900000002 named under the file;
  - every sale counted, the coverage line gone;
  - profit 1 380,01 ₽; the other shop's goods in «Деньги за товар без продажи в wyo»;
  passed
- Report № 003, whose «Перечислено» differs from its rows: «Не сходится на 1 ₽»: passed
- A PDF named .xlsx refused with its sentence; a report without the column «Долг продавца» refused naming the column and no value
  of the file: passed
- B's MUG in «Продажи и возвраты», details at 390:
  - «Разделено wyo по ценам товаров в заказе»;
  - «Комиссия 30,00 ₽»;
  - «К выплате 270,00 ₽ посчитано wyo»;
  passed
- «Загруженные вами финансовые отчёты»:
  - three reports listed;
  - «Удалить» asks and removes № 003;
  - № 002 removed: its sales wait again («Посчитано по 1 продаже из 4»);
  - № 002 loaded twice is one report;
  passed
- «Маркетплейсы»: the account card says «загружено 2, последний — за выплату …» and has its own «Загрузить финансовый отчёт»: passed
- After the reports, «Обзор» and the bell have no notice of a missing report: passed
- «Журнал запросов»:
  - the loading is listed as «Загрузка финансового отчёта»;
  - its details say «Текст заметки: загружен отчёт № 001 от 03.12.2026», never «Текст ошибки»;
  - neither the list nor the details hold a value of the file;
  passed
- «Обзор», «Прибыль», «Маркетплейсы» and «Журнал запросов» at 390 and 1280: no console error, no raw text key, no sideways scroll at
  390, no request to an address but the wyo server's own. The only console lines left out were the browser's own two lines for the
  two files refused on purpose (422 on …/money/file), as `e2e/fixtures/console.ts` does: passed
- R3: the fake Мегамаркет received 59 calls, every one of the nine methods: the six reading methods, then `report/v1/ads/create`,
  `report/v1/status/get` and `report/v1/file/get`. The fake fulfilment centre received none: passed
- R4: the token, less its last four characters, is in no page's source and no answer of the wyo server's `/api`: passed
Waiting for the maintainer: the checks on the first real Мегамаркет cabinet (register item 64)
Cleanup: completed — both servers stopped, the ports free, the data folder and the password file deleted, no automation browser left
```

55 checks passed in all. The run was repeated, again 55 of 55, after the Mac's first gate found that the three report methods
had a budget of their own (the plan report, «Found while implementing»): the build with the report in the account's one budget is
the one recorded above. Beyond the script's checks, the screenshots show the following:

- At 390 a sale's details open as a sheet from below. The split badge stands beside «Продажа» with its own «?».
- The commission of B is 30,00 ₽: B's 100 ₽ commission split 300 : 700, as the goods money is.

The screenshots were kept in the session's scratch folder only.

## Found while implementing

- **«Журнал запросов» listed every successful loading under «Ошибка».** The code `money_file_loaded` stood in the column whose help says
  it holds the code of a request that failed. The row's details called the line «Текст ошибки», beside the badge «Выполнен». Fixed in
  this plan: a request that succeeded keeps the column empty, and its details call the code and the line «Заметка» and «Текст заметки».
  The two older notes written on a successful reading are covered too (an unknown supply state, a column missing from an advertising
  report). The page's test failed first; the journal's browser test file passes (3 tests).
- **The loading's line wrote its day as 2026-12-03.** It now writes 03.12.2026, as every screen does. The two Go tests of the line
  failed first.
- The smoke script's own mistakes were fixed in the script; none of them was a defect of the wyo server or the interface:
  - it expected «1,00 ₽» where the page writes a whole sum as «1 ₽»;
  - at 390 it looked for the sales link and «Удалить» in the desktop table, which is hidden there; the phone cards carry
    `<list>-card` and `<list>-card-link`;
  - it counted the browser's own console line for a file it refused on purpose;
  - it looked for the journal's line in the list, where only the details show it, and for the panel under a name nothing carries
    (the panel is `journal-details-panel`, its text `journal-details-content`).
