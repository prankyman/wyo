# Smoke test of Plan 10 — sales, returns, order prices, cost price and the page «Прибыль»

Plan: `.agents/plans/wyo-sales-returns-order-prices-cost-price-and-the-profit-page-with-preliminary-numbers.md`
Date: 2026-12-02. Branch `feat/sales-returns-cost-price-and-the-profit-page`.

Smoke Test PASSED, after five defects it found were fixed in this branch (below) and the run was repeated on the final build.

Servers: started and stopped by this run — the wyo server built with the `wyotest` tag (`scripts/e2e/build.sh`) on 127.0.0.1:8790
with an empty data folder and an owner made by `wyo owner create` from a password file, and the fakes (the fake Wildberries, the fake
Ozon and the fake Яндекс Маркет on :8791, the fake fulfilment centre on :8792). One browser (Chromium of Playwright, driven by a script
of this run), one run at a time. Never a real marketplace.

## What was run

Before the first «Обновить продажи», four accounts were added on made-up keys:

| Account | Marketplace | What its fake held |
| ------- | ----------- | ------------------ |
| «Магазин платьев» | Wildberries | two dresses; three sales and the return of one; an FBS order with «Цена продавца» 1 200 ₽ and «Сумма к оплате покупателем» 990 ₽ |
| «Магазин без статистики» | Wildberries | a token without the category «Статистика» |
| «Кабинет Ozon» | Ozon | a shirt in two delivered FBS postings with their money (1 200 ₽, commission 240 ₽, payout 960 ₽); the buyer's return (`ClientReturn`) of one |
| «Кабинет Маркета» | Яндекс Маркет | socks delivered in two orders (1 500 ₽, fee 150 ₽); the return of one, its money given back (`REFUNDED`) |

The run had three steps, each under two minutes: the pages up to the press of «Обновить продажи»; the wait for the readings (the
Wildberries sales list allows one request a minute); the rest. 106 checks passed in the final run; 20 screenshots at 390 × 844 and
1280 × 800, plus the two of the corrected notes.

## Results

| Step | Result |
| ---- | ------ |
| `GET /api/v1/meta` | `{"fulfilmentCentre":false,"mode":"test","name":"wyo","version":"0.0.0-e2e"}` |
| Signing in | a wrong password is refused and the box empties; the right one opens «Обзор» |
| «Прибыль» with no account | says why it is empty and offers «Маркетплейсы» |
| «Маркетплейсы» | every card has the line «Продажи» («Ещё не прочитано: wyo читает продажи раз в 30 минут» before the first reading); the token without «Статистика» has its note «У ключа нет категории «Статистика», поэтому wyo не показывает продажи и возвраты Wildberries …» |
| «Остатки» «Обновить» | the catalogue holds the four products of the three marketplaces |
| «Обновить продажи» | pressed on the page; a second press within 5 minutes is refused (`429`) and the page says «Обновить можно через 5 мин.» |
| The readings | Wildberries: 3 sold, 1 returned; Ozon: 2 sold, 1 returned; Яндекс Маркет: 2 sold, 1 returned |
| «По маркетплейсам» | a card per marketplace and «Весь бизнес», each «Предварительно»; «Прибыль не посчитана: у 4 проданных товаров нет себестоимости …» with «Показать товары без себестоимости»; «Что учтено» per marketplace |
| The account without «Статистика» on «Прибыль» | «Аккаунт «Магазин без статистики». У ключа нет категории «Статистика» … Кнопка «Заменить ключ» — на карточке аккаунта на странице «Маркетплейсы».»; no «ещё не прочитаны» |
| «По товарам» | a cost price of 300 ₽ typed in a product's details is saved |
| «Себестоимость из файла» | the CSV downloaded has «Артикул;Название;Штрихкоды;Маркетплейсы;Текущая себестоимость, ₽;Себестоимость, ₽;Действует с»; filled and loaded: «Сохранено строк: 3» |
| Profit | after the file every card counts it: Wildberries 650,00 ₽, Ozon 1 420,00 ₽, Яндекс Маркет 1 100,00 ₽ |
| «Продажи и возвраты» | a return row opens its details |
| «Обзор» | the card «Продажи за 30 дней» |
| «Настройки» «Налог» | 6 % saved; the business card shows «Налог» and «Прибыль после налога» |
| «Заказы» | the Wildberries order shows «Цена для покупателя» 990,00 ₽ (the price it was made with); the Яндекс Маркет orders «1 500,00 ₽» and «Вам перечислят 1 350,00 ₽ предварительно посчитано wyo» |
| The phone's strip | «Обзор | Заказы | Прибыль | Остатки | Настройки | Ещё»; «Маркетплейсы» in «Ещё» |
| An unknown page and API address | the interface answers; `404` with `"not_found"` |
| `/showcase` | drawn at both widths |
| After every screen | no console error, no raw text key, no sideways scroll at 390, no request to any address but the wyo server's own |

**R3:** the fake fulfilment centre received 0 calls. **R4:** no page and no answer of `GET /api/v1/accounts` held more of any of the
four keys than its last four characters.

**The fakes' call lists hold no writing method.** Every call the wyo server made reads:

- Wildberries: `GET` seller-info, orders/new, warehouses, ping, supplier/orders, supplier/sales; `POST` content cards/list,
  orders/status, stocks/{warehouse} (reads the seller's stock), analytics stocks-report.
- Ozon: `POST` product/info/stocks-by-warehouse/fbo, product/info/warehouse/stocks, returns/list, roles, seller/info,
  warehouse/ozon/list, warehouse/list, posting/fbo/list, product/info/list, product/list, posting/fbs/list,
  posting/fbs/unfulfilled/list.
- Яндекс Маркет: `GET` campaigns, campaigns/{id}/returns, warehouses; `POST` businesses/{id}/orders, auth/token,
  offer-mappings, businesses/{id}/warehouses, offers/stocks (two), stats/orders. None ends in a writing path.

## Found while implementing

The defects this run found, each fixed in this branch:

1. **The fake Wildberries' orders feed gave an FBS order its own default prices** (855 ₽ and 900 ₽), not the order's: an order made
   with 990 ₽ showed «Цена для покупателя 855,00 ₽» on «Заказы». The feed row of an assembly order now carries the order's prices;
   test `TestTheFeedRowOfAnAssemblyOrderCarriesTheOrdersOwnPrices` (`internal/fakes/wildberries/statistics_test.go`).
2. **«По товарам» ran past its box at 1280 × 800** when a row said «Не посчитана / Нет себестоимости — укажите её»: the table needed
   1 022 px in 1 000 px, so the column «Прибыль после налога» was cut off. The table no longer has a column «Артикул» of its own: the
   article is in the product's cell, as on «Остатки», and the table needs no more than its box at 1280. The product's cell is now the
   row's link: `DataList` makes a custom first column the row's link in the table (it did not draw a link for one), with its test.
3. **«Прибыль» told an account whose token lacks «Статистика» to press «Обновить продажи»** («Продажи аккаунта … ещё не прочитаны …»),
   which never reads anything for that key. The page now says, in the account card's own words, what the key lacks and where
   «Заменить ключ» is. The card's sentence is one function, `missingCategoryText` (`src/lib/marketplaces/refusals.ts`), and the
   categories of sales a key lacks are one function, `salesCategoriesLacked` (`src/lib/marketplaces/sales-state.ts`), used by the
   card's line «Продажи» and by the page.
4. **The history note ended «… до: декабрь 2026 г..»** with a doubled full stop. It now says the month as the account card does,
   through the shared `historyMonthOf`: «прочитаны месяцы до декабря 2026 года.»
5. **The run's own first script checked the phone strip before the page drew it**, and waited for table rows on a phone, which shows
   cards; those were the script's mistakes, not the program's, and the script was corrected.

## Observation (not a defect, for the maintainer)

On «Кабинет Ozon» the payout (1 920 ₽) was larger than the revenue (1 200 ₽): the return was made at the fake without its payout
amount, so the return took its revenue back but stayed out of the payout, the cost and the profit, and the card said so in its grey
note «Не вошло в выплату, себестоимость и прибыль: 1 запись, по которой маркетплейс ещё не прислал сумму выплаты». wyo takes a
return's payout from `price_without_commission` (`returnSale` in `internal/marketplace/ozon/sales.go`), a field of the returns list in
Ozon's description (`api/ozon/seller-api.json`); the engine's tests make their Ozon return the same way as this run, with price and
commission only (`internal/sync/ozon_helpers_test.go`).

## Waiting for the maintainer

Nothing a human must do for this plan's smoke test: no real marketplace account was used, as R3 requires.
