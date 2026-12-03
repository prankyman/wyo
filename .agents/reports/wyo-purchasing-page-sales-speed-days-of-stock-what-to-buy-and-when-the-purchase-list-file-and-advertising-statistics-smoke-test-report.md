# Plan 13 smoke test — «Закупка», one real warehouse, the bell, «Обзор» and the advertising statistics

Plan: `.agents/plans/wyo-purchasing-page-sales-speed-days-of-stock-what-to-buy-and-when-the-purchase-list-file-and-advertising-statistics.md`.
Skill: `.agents/skills/smoke-testing/SKILL.md`, step 12 (written by this plan). Run on 2026-12-03 on the development machine (4 cores,
15 GB, 9 GB available), one Chromium driven by a `node` script, against `bin/wyo-test` and `bin/wyofakes` built by
`bash scripts/e2e/build.sh` from the plan's working tree.

```
Smoke Test PASSED

Servers: started and stopped (the wyo server in test mode on a new data folder, the fake marketplaces, the fake fulfilment centre)
- Signing in: a wrong password refused, the right one opens «Обзор»: passed
- «Закупка» at 390: one product in each state, the numbers counted from 63 orders and the stock: passed
- «Остатки» at 390: the Wildberries and the Ozon seller's warehouse joined as one real warehouse, counted once: passed
- «Закупка» after the join: the red dress turns red, 38 to buy: passed
- A row's panel at 390 and 1280: «Срок поставки» 21 and «Кратность» 50 change «Купить» to 50 at once: passed
- «На моём складе», «Заказал», «Пришло» with «Прибавить к «На моём складе»»: passed
- «Список закупки» as CSV and Excel; «Отметить всё как заказанное»: passed
- The file of purchase values: loaded, one wrong cell refused with its line: passed
- «Не закупаю»: passed
- «Настройки» → «Закупка», 14 days: passed
- The bell: «Пора заказать 1 товар» (red) and «Срок поставки прошёл у 1 заказа поставщику»: passed
- «Обзор», the card «Закупка»: passed
- «Прибыль», «Рекламные кампании» with the statistics, at 390 and 1280: passed
- After every screen: console clean (one expected line, below), no raw keys, no sideways scroll at 390, no foreign request: passed
- R3, the browser asked only the wyo server; the fakes received only readings; the fake fulfilment centre received nothing: passed
- R4, neither key appears in the page source or in the answer of `GET /api/v1/accounts`: passed
Waiting for the maintainer: none
Cleanup: completed successfully
```

## The made-up shop

- **The fake Wildberries**, one cabinet: four dresses — red (5 units in the seller's warehouse «Склад на Лесной», 5 in Wildberries'
  own «Коледино»), yellow (25), blue (400), green (20). Orders made after the account was added: red 30 over the last 10 days, yellow 30
  over the last 28, blue 3, green none — 63 in all, every one read.
- **The fake Ozon**, one cabinet: the red dress by the same barcode, 8 units in its seller's warehouse «Лесная, 5» — the same physical
  warehouse as «Склад на Лесной».
- The defaults: «Срок поставки» 14, «Запас на» 30, «Страховой запас» 7, period 30 days.

## What was checked, with the numbers

1. **States before the join** (the list's own answer and the page): red «Пора заказать», orange — 18 units at 1 a day last 18 days,
   not fewer than the 14 of delivery; «Купить» 51 − 18 = 33. Yellow «Скоро», «Заказать до» 07.12.2026 (25 − 21 = 4 days), 26 to buy.
   Blue «Хватает», green «Нет продаж». The chips «Пора заказать · 1», «Скоро · 1», «Хватает · 1», «Нет продаж · 1»; «Закупка» is a tab
   of the phone strip.
2. **One real warehouse**: «Остатки» → «Один склад у нескольких маркетплейсов» → «Склад на Лесной, 5» with both places ticked. The red
   dress's line on «По товарам»: «Один склад «Склад на Лесной, 5»: доступно 8» — the larger of 5 and 8, not 13. The panel says
   «Маркетплейсы называют разные числа: wyo берёт наибольшее, 8».
3. **After the join**: red 5 + 8 → 8 at the joined warehouse + 5 at «Коледино» = 13 units, fewer than 14 days of delivery: the badge
   turns red (`urgent`), «Купить» 51 − 13 = 38.
4. **The panel**: «Срок поставки» 21 and «Кратность» 50 saved; «Купить» 58 − 13 = 45, rounded up to 50; the section shows «21 — для
   этого товара». «На моём складе» 5; «Заказал» 20; «Пришло» with «Прибавить к «На моём складе»» — «На моём складе» became 25.
5. **The files**: `wyo-purchase-list-2026-12-03.csv` holds the header and the 2 products with «Купить» above 0 (red and yellow);
   `wyo-purchase-list-2026-12-03.xlsx` is a real Excel file. The file of purchase values: downloaded as CSV, the yellow dress's
   «Кратность» 10, the blue dress's «Поставщик» typed, the green dress's «Срок поставки» `abc`; loaded with «Загрузить». The yellow
   dress's «Купить» went 26 → 30; the green row was refused: «Строка 5 (штрихкод 4600000093004): в одной из ячеек не целое число. …».
6. **«Отметить всё как заказанное»** asked to confirm; afterwards no product had anything to buy.
7. **«Не закупаю»** on the green dress: it left «Все» and stood under «Не закупаю».
8. **«Настройки» → «Закупка»**, period 14 days: the red dress's sales changed from 30 units over 30 days to 30 over 14 (2,1 a day).
9. **The bell**: an entry of the yellow dress expected 3 days ago gave «Срок поставки прошёл у 1 заказа поставщику…». «Пора заказать»
   was not due at that moment (step 6 had covered every product), so the red dress's entries were deleted afterwards: it became due
   and red, and the bell showed «Пора заказать 1 товар: …» with the red mark at the top (`purchase.due`, tone `stop`).
10. **«Обзор»**: the card «Закупка» — «Пора заказать 0», «Скоро 0», «Заказать до 16 дек. 2026 г.», «Сумма к закупке 0,00 ₽ посчитано
    wyo», «Срок поставки прошёл 1», «Сумма посчитана без 1 товара без себестоимости…».
11. **«Прибыль»** after two days of the fake Wildberries' advertising and `POST /__test/advertising/run`: «Рекламные кампании» shows per
    campaign «Показы» 300, «Клики» 15, «CTR» 5,0 %, «Заказы из рекламы» 1, «Сумма заказов из рекламы» 1 299,00 ₽, «ДРР» 30,8 %
    (400 ₽ written off ÷ 1 299 ₽). The two rows «Осенняя распродажа» are two campaigns: each control call of the fake starts one.
12. **At 1280 × 800**: «Закупка» with the panel open, «Остатки», «Обзор», «Прибыль», «Настройки» with «Закупка» open.

## The four checks

- **Console**: one line on the sign-in page, `Failed to load resource: the server responded with a status of 401 (Unauthorized)` — the
  browser's own line for the refused wrong password (401: «not signed in»), which the test asked for. No other line.
- **Raw keys**: none on any screen.
- **Sideways scroll at 390**: none.
- **Requests**: the browser called only `http://127.0.0.1:8790`. The fakes' call lists hold only reading calls; the two `POST`s
  (`/v1/roles`, `/v1/seller/info`) are Ozon's reading methods. The fake fulfilment centre received no call.

## Not covered by this run, and where it is proved

- The panel's sentence «wyo ведёт историю остатков с …» and a past day without stock: the fakes cannot make a past day; the Go tests
  prove the day record (`TestADayIsWithoutStockOnlyWhenEveryProductOfItWasNamedAndHadNothingAvailable`).
- Renaming and unjoining the real warehouse: `e2e/specs/stock.spec.ts` and `TestARealWarehouseIsJoinedCountedOnceRenamedAndUnjoined`.
- «Пришло» without adding, «Удалить», «На моём складе» removed: `e2e/specs/purchase.spec.ts` and
  `TestTheOwnersNumbersOfAProductAreSavedAndCountedAtOnce`.
- A product's «Реклама этого товара» statistics, «маркетплейс не даёт этих данных» and the Яндекс Маркет card: the component tests of
  «Прибыль» and `src/lib/components/marketplaces/AccountCard.svelte.test.ts`; the Яндекс Маркет report spacing:
  `TestADayOfYandexMarketStatisticsAndItsMoneyReportAsksOneGenerationEveryTwoMinutes`.

## Found while implementing

No defect of the program. The first runs failed on errors of the smoke script itself (made-up keys in the wrong shape, two cabinets of
one marketplace — the section of joined warehouses needs two marketplaces —, the phone's cards looked for as table rows, a folded
section read while closed, «Загрузить» not pressed); each was fixed in the script and the whole run repeated on a new data folder. The
smoke skill's step 12 was corrected to say how the made-up shop must be built.

The screenshots (24, at 390 and 1280) were looked at during the run and are not kept in the repository.
