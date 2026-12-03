# «Закупка» for developers

This file describes how the wyo server counts the page «Закупка» (Plan 13,
`.agents/plans/wyo-purchasing-page-sales-speed-days-of-stock-what-to-buy-and-when-the-purchase-list-file-and-advertising-statistics.md`):
the tables it keeps, the two counting functions, the list, the owner's numbers and their file, and the API — and «В пути», the goods on
their way to the marketplaces' own warehouses (Plan 14,
`.agents/plans/wyo-goods-on-the-way-to-the-marketplaces-warehouses-read-from-wildberries-ozon-and-yandex-market-for-the-purchase-list.md`). The rules that bind it are
the constitution's principle XV (`.specify/memory/constitution.md`). What the owner reads is in `README.md`, section «Закупка».

wyo orders nothing from a supplier and writes nothing to a marketplace: every number here is counted by the wyo server from what it
read (the orders, the stock) and from the owner's numbers, and is never sent anywhere.

## Where the code is

| Place                                               | What it does                                                                                                  |
| --------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| `internal/purchase/count.go`                        | the period, the one speed function `Speed`, the one purchase function `Count`, the states                     |
| `internal/purchase/list.go`                         | the list of matched products with their numbers, places, filters, the card of «Обзор» and the bell's notices  |
| `internal/purchase/read.go`                         | reads everything the list needs from the database in one go                                                   |
| `internal/purchase/ontheway.go`                     | «В пути» of each product: its deliveries, the units counted, planned, long on their way, the hidden accounts  |
| `internal/stock/ontheway.go`                        | the one rule of a delivery's units on the way (`OnTheWay`), and the units added to a place (`WithDeliveries`) |
| `internal/sync/supplies.go`                         | the job `supplies`: reads every account's deliveries and keeps them                                           |
| `internal/store/deliveries.go`                      | the deliveries kept, a reading merged into them                                                               |
| `internal/purchase/days.go`                         | the daily record of stock: written by the stock job, pruned at night to 61 days                               |
| `internal/purchase/owner.go`                        | the owner's numbers: settings, «На моём складе», «Заказано у поставщика», «Пришло»                            |
| `internal/purchase/file.go`                         | the file of purchase values                                                                                   |
| `internal/purchase/service.go`                      | the service the API and the bell use                                                                          |
| `internal/stock/views.go` (`Available`)             | a product's units at the marketplaces, a real warehouse and a group of warehouses counted once                |
| `internal/httpapi/purchase.go`                      | the API of «Закупка» and of the real warehouses                                                               |
| `internal/store/migrations/0013_purchase.sql`       | the tables below                                                                                              |
| `src/routes/(app)/purchase/`                        | the page                                                                                                      |
| `src/lib/components/purchase/`                      | its components                                                                                                |
| `src/lib/components/files/ProductValuesFile.svelte` | one component for a file of per-product values: the cost prices and the purchase values                       |

## The tables (migration 0013)

| Table                   | One row is                                                                                                                      |
| ----------------------- | ------------------------------------------------------------------------------------------------------------------------------- |
| `stock_days`            | one marketplace product of an account on one day: the largest «Доступно» any reading of the day found, and whether one named it |
| `real_warehouses`       | one physical warehouse of the seller that several marketplaces list, with the owner's name for it                               |
| `real_warehouse_places` | one seller's warehouse of an account joined into a real warehouse; a place is in at most one                                    |
| `purchase_settings`     | the purchase settings of a product, kept against one of its keys; `NULL` is «по умолчанию»                                      |
| `my_stock`              | «На моём складе» of a product against one of its keys, with the owner's day it was typed                                        |
| `supplier_orders`       | one entry of «Заказано у поставщика»: units, the day expected, a note, `open` until «Пришло» makes it `arrived`                 |

A product's key is the cost prices' key (`internal/sales`, `Key`): each barcode, or the article of a product without barcodes. Settings
and «На моём складе» are written against **every** key of the product, so a marketplace product that later joins the product by one
of its barcodes has them at once; when the keys disagree, the row changed last wins. An entry of «Заказано у поставщика» is written
against the **first** key, and a product finds the entries of any of its keys.

## The daily record of stock

The stock job (`internal/sync/stock.go`) writes, in the same transaction as the stock it read, one row per marketplace product of the
account for today in the owner's time zone: the product's units «Доступно» at the account (`stock.UnitsOfProducts`, a real warehouse
and a group counted once) and `named` = 1. A second reading of the same day keeps the larger number. The night job `stock.days.prune`
(03:00–04:00 in the server's time) deletes the rows older than 61 days.

**A day without stock** of a matched product is a day on which every one of its marketplace products has a row with `named` = 1 and
0 available. A day with no row, or a product the day's readings did not name, is **not known, and counts as a day with stock**: a
missing record never raises a speed.

## The counting (`internal/purchase/count.go`)

Every number is a whole number; a division rounds as written below; there is no floating-point number anywhere.

- **The period** (`PeriodOf`): the setting `purchase.window` (7, 14, 30 or 60 days, 30 by default) of whole days ending yesterday,
  because today is not over.
- **The speed** (`Speed`): the units of the product's order lines by the day the order was made, less the lines of cancelled orders,
  on the days with stock. Test orders never reach it. «Продаж в день» = units ÷ days with stock; the two are kept apart and the
  interface shows the division. No day with stock, or no unit: the speed is empty and `why` says `noStock` or `noSales`.
- **Есть сейчас** = «Доступно» at the marketplaces + «На моём складе». **Всего с заказанным** = Есть сейчас + В пути + Заказано (the
  open entries).
- **Хватит на** = ⌊Есть сейчас × days ÷ units⌋, never below 0.
- **Заказать до** = today + ⌊(Всего с заказанным × days − (Срок поставки + Страховой запас) × units) ÷ units⌋ days, never before
  today, at most 100 years ahead.
- **Купить** = ⌈⌈(units × (Срок поставки + Запас на + Страховой запас) − Всего с заказанным × days) ÷ days⌉ ÷ Кратность⌉ × Кратность,
  or 0 when the need is not above 0.
- **The states:** `notBought` when the product is «Не закупаю» (the owner's word, else archived at every marketplace); `noSales` when
  the speed is empty; `due` («Пора заказать») when Заказать до is today; `soon` («Скоро») when it is within 7 days; `enough`
  («Хватает») otherwise. A `due` product is **urgent** (red) when Всего с заказанным × days < Срок поставки × units — the stock runs
  out before a delivery ordered today arrives (the maintainer, 2026-12-03) — and orange otherwise.

**The worked example** (`TestHowManyToBuyCoversDeliveryCoverAndReserveLessThePositionRoundedUpToThePack`): 4 units a day; 30 at the
marketplaces, 10 in «На моём складе», 20 ordered — 60 in all, enough for 15 days. Срок поставки 14 + Страховой запас 7 = 21 > 15:
«Пора заказать», and since 15 ≥ 14 it is orange. Купить 4 × (14 + 30 + 7) − 60 = 144; with Кратность 50, 150.

## The places

The same speed function counts each place's speed from the order lines shipped from it. A line is tied to a place by its warehouse's
number at the account (an FBO line to the marketplace's own warehouse, an FBS line to the seller's), else by the one place of that kind
with the line's warehouse name; a line tied to no place counts in the product's total only, and the panel says how many units were
such. A real warehouse's places count as one place with the id `r:<id>` and the largest «Доступно» of its places. «Раньше всего
кончится» names the place with the fewest days of «Хватит на».

## The list, the card and the bell (`internal/purchase/list.go`)

`List` counts every matched product of the catalogue; the order is: `due` (urgent first), `soon`, `enough`, `noSales`, `notBought`,
then by «Заказать до», the article and the id. `Select` filters by state, supplier and a text; without a state it shows every state but
`notBought`. `OverviewOf` counts the card of «Обзор»: the products `due` (and how many are urgent) and `soon`, the nearest «Заказать
до», the sum of «Купить» at today's cost prices and the number of products without one, and the entries past their expected day.
`NoticesOf` gives the bell's three notices: `purchase.due` (orange, red when one is urgent), `purchase.late` (information) and
`purchase.long` (information: the deliveries long on their way, each counted once however many products it carries).

## «В пути» (Plan 14)

**What is read.** Each marketplace's adapter gives its goods on the way one of two ways (`internal/marketplace/contract.go`,
`Description.OnTheWayInStock`):

- **Wildberries** and **Яндекс Маркет** give **deliveries** (`supplies.read`, `marketplace.SuppliesReader`): each with its number, its
  number as the cabinet shows it, its state in the marketplace's words, the stage the adapter read from it, the warehouse, the planned
  day, a mark that changes with it, and its units per product (planned, not yet accepted). A reading is told the marks it knows, so a
  delivery whose mark did not move is given `Unchanged` and its units are not read again.
- **Ozon** gives the units **in its stock**: `transit_stock_count` and `requested_stock_count` of `/v1/analytics/stocks` land in the own
  warehouse's stock row as `on_the_way` and `planned` (migration 0014); Ozon has no delivery to list. The same answer's
  `available_stock_count` («Доступно к продаже») is the row's «Доступно»: the stock method of Ozon's own warehouses gives none, and
  without it «Есть сейчас» would count none of the units lying there (found by Plan 14's smoke test).

**The job.** `supplies` runs every 30 minutes with the stock (`internal/sync/engine.go`, `stockPeriod`), and «Обновить» on «Остатки»
runs it after the stock. A state the adapter does not know is kept in its words, counts nothing, and writes a journal row with the
error code `unknown_state` under the job `supplies.read`. A key that lacks the category (`Description.OnTheWayCategory`: Wildberries
«supplies», Ozon «stock_transit», Яндекс Маркет «supplies») reads nothing, and the card's note names it.

**The stages** (`deliveries.counts`): `on_the_way` — the goods left the seller and are not all accepted; `planned` — not sent yet;
`nothing` — accepted, cancelled, a parent of a multi-supply, or a state not known. A reading may say `kept`: a delivery whose state
says nothing new (a cancellation asked for) keeps the stage it had.

**The one rule** (`internal/stock/ontheway.go`, `OnTheWay`): a delivery `on_the_way` counts its units not yet accepted until 30 days
(`LongDays`) past its day — its planned day, else the day a reading first found it on its way, in the owner's time zone; after that it
counts nothing and is **long on its way**. A `planned` delivery counts nothing and its units are shown as planned. Ozon's in-stock
units on the way count; its planned ones are shown.

**The purchase list** (`internal/purchase/ontheway.go`): `Position.OnTheWay` is the sum of the units counted; `OnTheWay.Planned` the
units planned; `OnTheWay.Long` the deliveries long on their way; `OnTheWay.Deliveries` every delivery listed in the panel, matched to
the product as an order line is (`sales.Catalogue.Find`); `OnTheWay.Hidden` the accounts of the product whose key lacks the category:
the interface writes «не видно» there, never 0.

**«Остатки».** `stock.WithDeliveries` adds the units of the deliveries on their way to the own warehouse's row of the product
(`StockNumbers.onTheWay`), so a place shows «Едет на этот склад».

**The tables (migration 0014).**

| Table / column                             | One row is                                                                                      |
| ------------------------------------------ | ----------------------------------------------------------------------------------------------- |
| `deliveries`                               | one delivery of an account: number, cabinet's number, state, stage, warehouse, day, mark, times |
| `delivery_units`                           | one product's units of a delivery: the product's numbers, planned, not yet accepted             |
| `marketplace_stock.on_the_way`, `.planned` | Ozon's in-stock units on the way and in supply requests of a place; `NULL` where not given      |

## The file of purchase values (`internal/purchase/file.go`)

The browser reads the file and sends its rows (`POST /api/v1/purchase/file`); the wyo server finds each row's product as a cost-price
row does (its barcodes, else its article). An empty cell leaves the value as it is, `-` clears it back to the default («На моём складе»
is removed); only what changed is written, so the same file loaded again changes nothing. A refused row is answered with its line and
a code: `costPrice.row.notFound`, `costPrice.row.twoProducts`, `purchase.row.notNumber`, `purchase.row.outOfRange`,
`purchase.row.notYesNo` («Не закупаю» takes «да», «нет», 1 or 0).

| Column            | Values                |
| ----------------- | --------------------- |
| «Срок поставки»   | 0 to 365 days         |
| «Запас на»        | 1 to 365 days         |
| «Страховой запас» | 0 to 365 days         |
| «Кратность»       | 1 to 100 000 units    |
| «Поставщик»       | up to 200 characters  |
| «На моём складе»  | 0 to 10 000 000 units |
| «Не закупаю»      | «да», «нет», 1, 0     |

## The API (`api/wyo.yaml`; the owner only)

| Method and path                                    | What it does                                                                                     |
| -------------------------------------------------- | ------------------------------------------------------------------------------------------------ |
| `GET /api/v1/purchase`                             | the list: `state`, `supplier`, `q`, `page`; without `page` every row (the file «Список закупки») |
| `GET /api/v1/purchase/products/{id}`               | a product's panel: its numbers, places, settings, «На моём складе», entries, its deliveries      |
| `PUT /api/v1/purchase/products/{id}/settings`      | a product's settings; a `null` value is «по умолчанию»                                           |
| `PUT /api/v1/purchase/products/{id}/my-stock`      | «На моём складе»; `null` removes it                                                              |
| `POST /api/v1/purchase/products/{id}/orders`       | «Заказал»: one entry                                                                             |
| `POST /api/v1/purchase/orders`                     | «Отметить всё как заказанное»: one entry per product, all or nothing                             |
| `POST /api/v1/purchase/orders/{id}/arrived`        | «Пришло», with `addToMine` to add its units to «На моём складе»                                  |
| `DELETE /api/v1/purchase/orders/{id}`              | «Удалить» an entry                                                                               |
| `POST /api/v1/purchase/file`                       | the file of purchase values                                                                      |
| `GET /api/v1/overview/purchase`                    | the card of «Обзор»                                                                              |
| `GET`, `POST /api/v1/stock/real-warehouses`        | the real warehouses; a new one (a name, at least two places)                                     |
| `PUT`, `DELETE /api/v1/stock/real-warehouses/{id}` | «Изменить» and «Разъединить»; a place already in another real warehouse is refused `exists`      |

A product's `{id}` is the matched product's id of «Остатки» (`b:<barcode>` or `a:<article>`). A product with neither a barcode nor
an article has no key: its owner's numbers are refused `purchase_no_keys`.

## The tests

The constitution's principle XV names them. Run one package at a time: `pnpm go:test ./internal/purchase`.
