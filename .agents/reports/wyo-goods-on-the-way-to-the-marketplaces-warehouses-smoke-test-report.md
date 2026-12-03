# Plan 14 smoke test — «В пути»: the goods on their way to the marketplaces' warehouses

Plan: `.agents/plans/wyo-goods-on-the-way-to-the-marketplaces-warehouses-read-from-wildberries-ozon-and-yandex-market-for-the-purchase-list.md`.
Skill: `.agents/skills/smoke-testing/SKILL.md`, step 13 (written by this plan). Run on 2026-12-03 on the development machine (4 cores,
15 GB, 9 GB available), one Chromium driven by two `node` scripts, against `bin/wyo-test` and `bin/wyofakes` built by
`bash scripts/e2e/build.sh` from the plan's working tree, on a new data folder.

```
Smoke Test PASSED

Servers: started and stopped (the wyo server in test mode on a new data folder, the fake marketplaces)
- Six accounts added: Wildberries with and without «Поставки», Ozon with and without /v1/analytics/stocks, Яндекс Маркет with and
  without the level of supply requests: passed
- «Закупка» at 390 and 1280: «В пути» 10 (Wildberries), 7 (Ozon), 5 (Яндекс Маркет); «не видно» for the three keys that hide it: passed
- A row's panel at 390 and 1280: the deliveries with their badges, «Всего с заказанным» 20 + 10 + 0 = 30: passed
- Ozon's row «По данным остатков маркетплейса», «Есть сейчас» counts Ozon's «Доступно к продаже»: passed (after the fix, below)
- A key without the category: the account and the category named, «не видно» without «посчитано wyo»: passed (after the fix, below)
- «Остатки» → «По товарам» at 390 and 1280: «Едет на этот склад», Ozon's «Доступно»: passed
- The bell: «1 поставка давно в пути …», whose line opens «Закупка»: passed
- The column's «?»: «на складе 20 единиц, ещё 50 в пути: wyo считает 70»: passed
- «Маркетплейсы»: the notes of «Поставки» (Wildberries, Яндекс Маркет) and of the analytics (Ozon): passed
- The deliveries moved at the fakes, the wyo server started again on the same data, «Обновить»: «В пути» 4, 0 and 0: passed
- After every screen: console clean, no key in the page, nothing wider than the screen, no request outside the wyo server: passed
- R3: the fakes' call logs hold only readings — no PUT, PATCH or DELETE, no method that makes or changes a delivery: passed
Waiting for the maintainer: none
Cleanup: completed successfully
```

## The made-up shops

- **The fake Wildberries**, two tokens of one seller. «WB с поставками» (every category with «Поставки»): «Платье смоук», 20 units at
  Wildberries' «Коледино»; three deliveries of it to Коледино — 10 units on their way since yesterday (status 3), 40 planned in a week
  (status 2), 5 on their way since 40 days ago (status 3). «WB без поставок» (every category but «Поставки»): «Юбка смоук», 8 units.
- **The fake Ozon**, two cabinets. «Ozon с аналитикой»: «SMOKE-SHIRT», 20 units at Ozon's «Хоругвино», 7 on their way and 9 in supply
  requests in the analytics of stock. «Ozon без аналитики» (every method but `/v1/analytics/stocks`): «SMOKE-TIE», 20 units there.
- **The fake Яндекс Маркет**, two cabinets with a shop of FBY. «ЯМ с заявками»: «SMOKE-CAP», 3 units at «Яндекс Маркет Тарасовка», a
  supply request of 5 units `SHIPPED_TO_SERVICE`. «ЯМ без заявок» (levels without the supply requests): «SMOKE-HAT», 3 units.

## What was checked, 88 checks in two parts

**Part A, 76 checks** (`smoke-a`): the six accounts; «Обновить» on «Остатки», then the wyo server's own answer of «Закупка» until the
three readings were counted; for each product «В пути», the planned units, the deliveries long on their way, the hidden accounts and
«Есть сейчас». On the screens, at 390 × 844 first and at 1280 × 800: the list of «Закупка» (the phone card of the skirt says «не
видно»); the dress's panel — «Едет — считается в «В пути»», «Запланировано — не считается», «Давно в пути — проверьте в кабинете
маркетплейса», «Поставка № 90000000», «Отгрузка разрешена», «Коледино», «Всего с заказанным» 20 + 10 + 0 = 30; the shirt's panel —
«По данным остатков маркетплейса», «7 в пути, 9 в заявках на поставку»; the skirt's panel — «WB без поставок», «Без категории
«Поставки»», and «не видно» without «посчитано wyo»; «Остатки» → «По товарам» — «Едет на этот склад», the shirt's Ozon place «Доступно
20»; the bell's line and its link to «Закупка»; the «?» of the column «В пути» in the phone's legend; the cards of «Маркетплейсы»
(`account-note-missing-supplies` twice, `account-note-missing-stock_transit` once).

**Part B, 12 checks** (`smoke-b`): at the fakes, 6 of the 10 units of the Wildberries delivery accepted
(`/__control/deliveries/{supplyId}/accept`), the Яндекс Маркет request accepted whole (`supplies/accept`), Ozon's units on the way set
to 0 with 9 still planned; the wyo server stopped and started again on the same data folder, so that «Обновить» may run again at once
(its 5 minutes start afresh with the wyo server); then «В пути» of the dress 4 with the delivery still listed and counted, «Всего с
заказанным» 20 + 4 + 0 = 24, the planned and the long deliveries still shown, the shirt 0 with 9 planned, the cap 0.

**The fakes' call logs** after both parts: the readings of the goods on their way were Wildberries' `POST /api/v1/supplies` (the list,
asked by `POST` as Wildberries defines it), `GET /api/v1/supplies/{id}` and `GET /api/v1/supplies/{id}/goods` (3 each: the three
deliveries read whole once; the second reading read none whole), Ozon's `POST /v1/analytics/stocks` (2), Яндекс Маркет's
`POST /v2/campaigns/{id}/supply-requests` (2) and `/supply-requests/items` (1: the request accepted whole is not asked again). No
`PUT`, `PATCH` or `DELETE` was received.

## Found while implementing

1. **Ozon's own warehouses counted nothing in «Есть сейчас».** The shirt with 20 units at Ozon's «Хоругвино» showed «Есть сейчас 0»:
   Ozon's stock method of its own warehouses (`/v1/product/info/stocks-by-warehouse/fbo`) gives no free number, so «Доступно» stayed
   empty and «Закупка» counted none of those units — every product a seller keeps only at Ozon's warehouses would come out «Пора
   заказать» too early. The analytics of stock that this plan reads gives `available_stock_count` («Количество товаров, которые
   доступны к продаже. Соответствует столбцу «Доступно к продаже».», research
   `.agents/research/marketplaces-supplies-on-the-way-official-documents-check-2026-12-03.md`, section 3.1). **Fixed in this plan:** the
   Ozon adapter puts it into «Доступно» of the warehouse's row (`internal/marketplace/ozon/ontheway.go`), the adapter's test was made to
   expect it first and failed first; the card's note of the missing analytics, `docs/ozon.md`, `docs/purchase.md` and the README's
   table of numbers say so. A key without the analytics keeps «Доступно» empty, and «Есть сейчас» says no marketplace named it. Whether
   Ozon's number matches the cabinet's column during an acceptance is checked on a real account (register item 56).
2. **«не видно … (посчитано wyo)».** The panel marked «не видно» as a number wyo counted. Fixed: the mark is left off when «В пути»
   only says «не видно»; the component test was made to expect it first and failed first.
3. **The table of «Закупка» at 1280 scrolls sideways**: 1 075 px of table in a frame of 1 000 px, so «Раньше всего кончится» is reached
   by scrolling the table, not the page (nothing is wider than the screen). It is Plan 13's table with the same eleven columns; this
   plan adds no column. Noted, not changed.
4. The full-page screenshots show the top bar and the phone strip in the middle of the page: the screenshot stitches a fixed bar into
   a long page. The screen itself is right.
5. The script's first runs failed on its own mistakes, not the wyo server's: the sign-in address (`/auth/login`), the token's type
   (`acc` 3 is the Personal token; 1, «Базовый», is refused by design), the fake Wildberries' seller (a token must name the seller its
   profile answers, else «profile_mismatch»), and a step at 1280 where only the phone's cards were looked for.

## Cleanup

The wyo server and the fakes were stopped by their process numbers; the data folder, the owner's password file, the made-up keys'
file and the screenshots were deleted from the session's scratch folder.
