---
name: smoke-testing
description: 'Use to smoke-test the built wyo server in a real browser with MCP Playwright: build, start with the fakes, check, report.'
metadata:
    author: local
    version: '1.0.0'
---

# Smoke Testing wyo

This skill is the browser-level check that the built wyo server and the wyo interface actually work end to end, driven through MCP
Playwright. It covers what exists today and is extended in the same plan that adds a screen: a screen without smoke coverage is not
finished.

Read alongside: `.specify/memory/constitution.md` (rules R3 and R4; «Every screen is mobile-first»), `AGENTS.md` («The test flow of every
plan») and the `sveltekit-testing` skill (§5.7 and §9).

## When to Use This Skill

- Before merging a plan that adds or fixes a screen or a call (the Plan Implementation Workflow, step 4, requires it for every feature and
  bug fix; it is skipped for documentation-only and chore work).
- After a significant change of the wyo server, of the wyo interface or of a fake.
- To look at or analyse the interface and its interactions in a real browser.

A smoke test that passed is not repeated without a reason.

## What Exists Today

| Address                    | What it is                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| -------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `/auth/login`              | Signing in: login, password, «Войти»; «Забыли пароль?» says how to set a new one on the server                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| `/`                        | «Обзор»: the strip of steps, then cards of the version, the certificate and the last copy                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `/settings`                | «Настройки»: «Обновления», «Резервные копии», «Вход и безопасность», «Налог», «Часовой пояс» (every zone of the world in a searchable list, «Сохранить»), each folded                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| the line under the top bar | Plan 12: the time and the zone («23:30 · Москва, UTC+3», with «часовой пояс не выбран» and a link to «Настройки» until a zone is saved), on every signed-in page, at every width                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `/account`                 | «Мой профиль»: change the password, «Выйти», «Выйти на всех устройствах»                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `/profit`                  | «Прибыль»: the period, «Обновить продажи» (once in 5 minutes), notes about each account's reading, tabs «По маркетплейсам» (charges by kind, «Не относится к товару», the section «Отчёты маркетплейса» with «Сходится» / «Не сходится на … ₽»), «По товарам» (cost price typed in a row's details, «Себестоимость из файла»), «Продажи и возвраты» («окончательно» / «предварительно» on each sale); from Plan 12 each card's «Реклама» (billed, «не относится к товару», bonuses, for Ozon «по рекламному кабинету Ozon») and the section «Рекламные кампании», the column «Реклама» of «По товарам» and «Реклама этого товара» in a product's details                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `/purchase`                | Plan 14 adds «В пути» with the units counted, «не видно» for a key that does not open the goods on their way, and a row's deliveries with their badges. Plan 13, «Закупка» (on a phone the strip's fifth tab; «Настройки» moved to «Ещё»): state chips with counts («Пора заказать» red when the stock runs out before a delivery ordered today arrives, orange otherwise; «Скоро», «Хватает», «Нет продаж», «Не закупаю»), «Поставщик», a search, the list (a card per row at 390), a row's details with every number and how it was counted, «Настройки закупки», «На моём складе», «Заказано у поставщика» («Заказал», «Пришло», «Удалить»), «Список закупки» (CSV, Excel), «Отметить всё как заказанное», the file of purchase values; «Остатки» → «По складам» has «Один склад у нескольких маркетплейсов» (join, rename, unjoin), «Обзор» the card «Закупка», the bell «Пора заказать …» and «Срок поставки прошёл …», «Настройки» the section «Закупка»; «Прибыль» shows the advertising statistics (shows, clicks, CTR, orders from advertising, ДРР) in «Рекламные кампании» and «Реклама этого товара» |
| `/orders`                  | «Заказы»: a row shows «Цена для покупателя» and «Вам перечислят»; the details too                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| `/marketplaces`            | «Маркетплейсы» (on a phone in «Ещё»): each account's card has the lines «Продажи», «Финансовые отчёты» and «Реклама» and a note for a missing category; an Ozon card also has the section «Ключ рекламного кабинета Ozon» (the second key: its state, Client ID, last four characters, «Заменить», «Удалить ключ»); a Мегамаркет card (Plan 16) says how many financial reports are loaded and holds «Загрузить финансовый отчёт»                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| the bell (top bar)         | Notices from the updater, the certificate and the copies                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `/showcase`                | Every component of the library in each of its states (only in a wyo server built for tests)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `GET /api/v1/meta`         | Public: `{ "name", "version", "mode" }`; every other call of `api/wyo.yaml` needs a session                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| any other `/api/…`         | `404` and `{"error":{"code":"not_found"}}`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| any other page address     | The interface (it decides what to draw)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |

Plan 16 adds to «Прибыль» Мегамаркет's card with «Загрузить финансовый отчёт», the line «Посчитано по … продажам из …» and the table
«Загруженные вами финансовые отчёты» with «Удалить», and to the bell «… продаж старше 21 дня без финансового отчёта».

Each plan that adds a screen adds its rows here and its steps to Phase 2, in the same plan. Plan 2 added sign-in and the three pages;
Plan 3 adds the keys and the order list; Plan 10 «Прибыль», the prices on «Заказы», «Налог» on «Настройки», the card «Продажи за 30
дней» on «Обзор» and the line «Продажи» of an account's card; Plan 11 the money documents on «Прибыль» and the line «Финансовые
отчёты»; Plan 12 the advertising on «Прибыль», the second key of Ozon's advertising cabinet on an Ozon card and the owner's time
zone on «Настройки» with the line under the top bar; Plan 13 «Закупка», one real warehouse on «Остатки», the card «Закупка» on
«Обзор», the purchase notices behind the bell, the section «Закупка» on «Настройки» and the advertising statistics on «Прибыль»; Plan 14
«В пути» on «Закупка» with a product's deliveries, «Едет на этот склад» on «Остатки», the bell's «давно в пути» and the cards' notes of
«Поставки», of Ozon's analytics of stock and of Яндекс Маркет's level of supply requests; Plan 4 «External API», which Plan 8a switched off in every release and hid: the smoke test
of a release-like run (the wyo server started without `--test-fulfilment-centre`) finds none of it, and a run started with the flag
finds it as before (`docs/development.md`, «The connection to a fulfilment centre»).

The fakes (`cmd/wyofakes`): the fake Wildberries, the fake Ozon and the fake Яндекс Маркет on one address, `127.0.0.1:8791` (the fake Ozon under `/api-seller.ozon.ru/`, the fake Яндекс Маркет under `/api.partner.market.yandex.ru/`, which also sends its notifications to the address its control call `/__control/notifications` gives — the account card's address), the fake Ozon advertising cabinet under `/api-performance.ozon.ru/` on the same address (its controls are `/api-performance.ozon.ru/__control/…`, the key of a
control call is the cabinet's Client ID), the fake fulfilment centre on `127.0.0.1:8792`. Both answer
`/__control/health` when up, `/__control/reset` empties their state, `/__control/calls` lists the calls they received (without keys).

## Where the smoke test runs

**Locally, always:** one browser against the built wyo server started in test mode with the fakes, the signed-in people opened one after
another, never side by side (on a limited machine — fewer than 6 cores or 16 GB of memory or less — a smoke run of a few pages holds about
1 GB of browser memory; check `free -g` shows at least 3 GB available before you start). There are no remote machines in this repository.

Write the script so it can run by `node <script>` from the repository's root as well as through MCP Playwright:

```javascript
// node <script> from the repository's root
const { chromium, selectors } = require(require.resolve('@playwright/test', { paths: [process.cwd()] }));
const BASE = process.env.SMOKE_BASE_URL || 'http://127.0.0.1:8790';
const OUT = process.env.SMOKE_OUT || process.argv[2]; // the screenshots' folder
selectors.setTestIdAttribute('data-test');
(async () => {
    const browser = await chromium.launch();
    try {
        // … the checks; read passwords from the environment and never print them
    } finally {
        await browser.close(); // always: a thrown assertion must not leak the browser
    }
})().catch((error) => {
    console.error(error);
    process.exit(1);
}); // a failed check exits non-zero
```

## Credentials

> **Passwords and keys are not written down here, anywhere.** A password, a key or a session cookie never goes into a tool call, a file, a
> commit, a report, a screenshot filename or the chat.

The owner is created for the run in the run's own data folder, before the wyo server starts: `bin/wyo owner create --data <folder>
--login <login> --password-file <file>`, the file made with `umask 077` and deleted at the end. The script reads the login and the
password from the environment variables `SMOKE_OWNER_LOGIN` and `SMOKE_OWNER_PASSWORD`; read them at the moment you need them and fill the field
inside the page. The same holds for a marketplace key: use the made-up key of the fakes (the fake Wildberries accepts any key and keeps a
state per key), typed inside the page, never printed. Where a screenshot would show a key, take a screenshot of the single element being
checked, or none.

Every `data-test` attribute is the way to select an element (`page.locator('[data-test="…"]')`); `page.getByTestId` looks for `data-testid`,
so use `data-test` selectors or set the test-id attribute as in the script above.

## Smoke Testing Workflow

### Phase 1: Build and start

1. `free -g` shows at least 3 GB available? If not, stop and report; do not run a smoke test on a starved machine.
2. Check whether the wyo server already answers: `curl -s http://127.0.0.1:8790/api/v1/meta`. If it does, check that it runs the current
   code (it was started after your last change; the binary `bin/wyo` is newer than your last edit) and use it. Never start a second wyo
   server on another port. Never stop a server that was already running before this session, except to restart it when it runs old code.
3. Otherwise build and start, in background mode, only what you need:

```bash
pnpm build                                   # the interface into internal/webui/dist/, then the wyo server into bin/wyo
go run -tags wyotest ./cmd/wyofakes          # the fakes: both marketplaces on 127.0.0.1:8791, the fulfilment centre on :8792
# then the wyo server in test mode, started as scripts/e2e/ starts it for the browser tests (read it: flags, data folder, port)
```

4. **Wait for the answer, not for a log line:** poll `http://127.0.0.1:8790/api/v1/meta` until it answers `200` (up to 60 seconds), and
   `http://127.0.0.1:8791/__control/health` and `http://127.0.0.1:8792/__control/health` for the fakes. If a poll never answers, read the
   background command's output, report the specific message and stop.
5. Use a data folder of your own for the run (a new temporary folder) and delete it at the end.

### Phase 2: Browser testing with MCP Playwright

The MCP Playwright tools are named `browser_navigate`, `browser_snapshot`, `browser_click`, `browser_type`, `browser_console_messages`,
`browser_network_requests`, `browser_resize`, `browser_take_screenshot`, `browser_close`; the session may prefix them. Use whatever
prefix the session shows. `browser_type` fills the whole text at once by default; pass `slowly: true` to type character by character.

**After EVERY screen, check four things** (a screen is not passed until all four are clean):

1. **Console errors:** `browser_console_messages` with `level: 'error'` — none. Document every message and the page it came from.
2. **Raw text keys:** the snapshot shows no text that looks like a key (`common.`, `app.`, a dotted lowercase word) — every visible text is
   Russian (constitution, principle I).
3. **Sideways scroll at 390 pixels:** at 390 × 844 the page does not scroll sideways (a dense table may scroll inside its own panel).
4. **Requests:** `browser_network_requests` lists no request to any address but the wyo server's own (R3, below).

Test the screens in this order — each step leaves the browser in the state the next needs:

1. **The meta call** (`/api/v1/meta`): navigate directly; expect a `200` JSON answer with `name` `wyo`, a `version` and `mode` `test`.
2. **Signing in** (`/auth/login`): a wrong password is refused with its sentence and the password box empties; the right one opens
   «Обзор». Screenshot of the sign-in page at 390 × 844; run the four checks.
3. **«Обзор», «Настройки», «Мой профиль» and the bell** at 1280 × 800 and at 390 × 844: the strip of steps and the three cards; the three
   folded sections; «Сделать копию сейчас» adds a copy to the list; the bell opens and closes. Change the password on «Мой профиль», sign
   out, sign in with the new one. Screenshot of each page at each width; run the four checks after each.
4. **An unknown page address** (`/does-not-exist`): the interface answers (a reload on any page works). **An unknown API address**
   (`/api/does-not-exist`): `404` with `{"error":{"code":"not_found"}}`.
5. **The showcase page** (`/showcase`) at 1280 × 800 and at 390 × 844: every component is drawn in each of its states; nothing is cut off,
   overlapping or unreachable; every tap target looks at least 44 × 44 pixels; take a screenshot of each width; run the four checks.
6. **R3 — no request leaves for anything but the fake marketplaces.** While you walk the screens above (and every screen later plans
   add), read the list of requests the browser sent (`browser_network_requests`) and the fakes' call lists (`/__control/calls`): the
   browser calls only the wyo server's own address; the wyo server calls only the fake marketplaces, and the fake fulfilment centre
   receives nothing — the connection to it is switched off in every release (Plan 8a), so a run without `--test-fulfilment-centre`
   never reaches it. Any other address — a font, a script, a statistics call — is a failure.
   (The wyo server's own outgoing addresses are checked by its Go tests; this step checks the whole built program.)
7. **R4 — a key shows only its last four characters.** From Plan 3 on, when a screen shows a saved marketplace key, check that the page
   shows at most its last four characters: the snapshot, the page source (`browser_evaluate` on `document.documentElement.outerHTML`,
   searched for the key's first characters, never printed) and the network answers must not contain the rest of the key. Until a screen
   shows a key this step is **not applicable**; write "not applicable: no screen shows a key yet", never "passed".
8. **«Прибыль»** (Plan 10). Before the first «Обновить продажи», make in each fake a sale and a return (the fake Wildberries:
   `/__control/sales` and `/__control/sales/{saleId}/return`; the fake Ozon: a delivered posting with its `finance`, then
   `/__control/returns` of type `ClientReturn`; the fake Яндекс Маркет: `/__control/sales/deliver`, then `/__control/returns/make` and
   `/__control/returns/status` with `REFUNDED` — a return counts only once its money is given back), add one account of each, and
   one Wildberries token without «Статистика». Then: «Маркетплейсы» — the line «Продажи» and the note of the missing category;
   «Остатки» «Обновить» reads the catalogue; «Прибыль» — «Обновить продажи» pressed on the page, a second press within 5 minutes
   refused; the Wildberries sales list allows one request a minute, so wait for the readings in a command of its own. Each
   marketplace's card counts its sale and return; «Прибыль не посчитана» says why; the token without «Статистика» has a note that
   says what it lacks, never «ещё не прочитаны». «По товарам»: a cost price typed in a row's details; «Себестоимость из файла» —
   download the CSV, fill «Себестоимость, ₽», load it; every card's profit appears. «Продажи и возвраты»: a return row opens its
   details. «Настройки» «Налог» 6 % shows «Налог» and «Прибыль после налога» on the business card; «Заказы» shows an order's
   «Цена для покупателя»; the phone strip holds «Прибыль», and «Маркетплейсы» is in «Ещё». Read each fake's `/__control/calls`:
   every call reads (the fake Яндекс Маркет's writing paths end in `/boxes`, `/status`, `/verifyEac`, `/confirm`).
9. **The money documents** (Plan 11). Before the readings, put each fake sale's money into its document: the fake Wildberries
   `/__control/finance/settle` with the sale's `srid` (a weekly report with the sale, its commissions, a delivery and a fine without a
   product); the fake Ozon `/__control/accruals/settle` with the posting's number (the day's accruals); the fake Яндекс Маркет
   `/__control/money/settle` with a delivered order (the report «Отчет по стоимости услуг»). Add one Яндекс Маркет token without the
   level «Просмотр финансовой информации и отчётности». The documents are read once a day: make the wyo server read them at once with
   `POST /__test/money/run` on its own address. Then: «Прибыль» «По маркетплейсам» — the amounts lose «предварительно», each card's
   «Удержано маркетплейсом» splits into kinds, «Не относится к товару» shows the fine, «Отчёты маркетплейса» lists each document with
   its mark (Ozon's days stand as their months with the balance, none listed apart); change a document so it does not agree (the
   fake Wildberries `/__control/finance/{reportId}/bank-payment`), read again, and see «Не сходится на … ₽»; «Продажи и возвраты»
   says «окончательно» on the documented sale; «Маркетплейсы» — the line «Финансовые отчёты» and the note of the missing level. A Яндекс Маркет report link on another host (`/__control/money/report` with
   `foreign_host`) is refused and its host alone is in «Журнал запросов». Every fake's `/__control/calls` holds only readings of the
   money (`/api/finance/v1/sales-reports/…`, `/v1/finance/accrual/…`, `/v1/finance/balance`, `/v2/reports/…`).
10. **Two people at once** (only when more than one person can sign in; Plan 2 has one owner): use a second browser **context** per person, never a
    second browser, and open them one after another.

11. **The advertising and the time zone** (Plan 12). Build with `bash scripts/e2e/build.sh` (`bin/wyo-test`, `bin/wyofakes`); start the
    fakes with `bin/wyofakes --marketplaces 127.0.0.1:8791 --fulfilment 127.0.0.1:8792` and the wyo server as `e2e/support/wyo-server.ts`
    does (`--listen 127.0.0.1:8790 --mode test --data <folder>`, `WYO_MARKETPLACE_URL=http://127.0.0.1:8791`), the owner made first. Make an
    account of each marketplace with a sale and a month of advertising: the fake Wildberries — a product (`/__control/products`), a sale
    with its `nm_id` (`/__control/sales`) and `/__control/advertising/run` {day, name, nm_id} for several days (each charges 400 ₽, 100 ₽
    of it from bonuses, and ties 200,10 ₽ to the card); the fake Ozon — a delivered posting with `finance` and its product, then the cabinet:
    `/api-performance.ozon.ru/__control/setup` {client_secret}, `campaigns` {id, title, adv_object_type, payment_type}, `advertise` {day,
    campaign, kopecks, bonus, clicked, sku} (the cabinet's `products/sku` reads only from yesterday); the fake Яндекс Маркет — a delivered
    order, `/__control/money/settle`, then `/__control/money/advertise` {order_id, campaign_id, campaign_name} (a «boost» row of 30 ₽ and a
    «shelf» row of 200 ₽, 50 ₽ of it with bonuses). Add the accounts, read the catalogue and the sales («Остатки» «Обновить» and «Обновить
    продажи» on the API), settle the Ozon accruals (`/__control/accruals/settle`) and read the money (`POST /__test/money/run`: with three
    accounts it can take over 100 seconds, give the call a long timeout). Then:

- «Маркетплейсы»: an Ozon card without the second key says on its line «Реклама» that the key is needed, and «Прибыль» shows one note
  with a link to the card; a refused second key (a wrong secret) shows Ozon's words on the secret's box, keeps what was typed and saves
  nothing (the secret box is a password box); the right one is saved and shows «Принят», the Client ID and «заканчивается на …» only;
  «Заменить»; «Удалить ключ» asks to confirm and keeps what was read. A Wildberries token without the category «Продвижение» is
  accepted and its card names the category.
- Read the advertising with `POST /__test/advertising/run` (Wildberries allows one statistics request in 20 seconds, so it takes about a
  minute: give the call a long timeout and wait for its 204).
- «Прибыль» «По маркетплейсам»: each card's «Реклама» («из них не относится к товару», «из них оплачено бонусами»), Ozon's «по рекламному
  кабинету Ozon» beside it (Ozon's profit counts the accruals only), the business card holds Wildberries and Яндекс Маркет once;
  «Рекламные кампании» opened lists each campaign with its marketplace, billed, bonuses and the part tied to a product. «По товарам»:
  the column «Реклама»; press a product's row (not only its address) and its details show «Реклама этого товара» and its campaigns.
- The time zone: the line under the top bar before a choice (Moscow, «часовой пояс не выбран»); fix the browser's clock
  (`page.clock.setFixedTime`) at 20:30 UTC so Moscow (23:30) and Владивосток (06:30 of the next day) tell the days apart; choose a zone
  in «Настройки» → «Часовой пояс» → «Сохранить» and see the line follow with no reload, a time in «Журнал запросов» and «7 дней» of
  «Прибыль» (`from`/`to` in the address) follow it, and a day of advertising stay on its day.
- Beside the four checks, the raw-key check for the second key's secret AND the cabinet's tokens (`fake-token-…`, never returned) in the
  page source and in every `/api` answer; and every fake's `/__control/calls` (the cabinet's under `/api-performance.ozon.ru/__control/`)
  holds no writing method on any advertising host (the cabinet's reads that are POSTs — the token, `products/sku`,
  `statistic/orders/generate` — are readings).
  A script for all of it runs from the repository's root with `node` against the servers above; keep the keys in memory (made-up values
  per run), print no password and no key.

12. **«Закупка», one real warehouse and the advertising statistics** (Plan 13). Build and start as in step 11. Make a Wildberries and an
    Ozon account whose seller's warehouses hold the same product by one barcode (the section «Один склад у нескольких маркетплейсов»
    shows only when seller's warehouses of two marketplaces exist; `e2e/specs/stock.spec.ts` makes such a pair), and orders of the last
    30 days (the fake Wildberries' `/__control/feed` with a past `date`, sent after the account is added: the wyo server asks for the
    rows changed since the account was added), so that one product is «Пора заказать», one «Скоро», one «Хватает» and one has no order
    («Нет продаж»); read the stock and the orders. The daily record of stock starts on
    the day of the run, so a day without stock in the past cannot be made by the fakes: the Go tests prove it
    (`TestADayIsWithoutStockOnlyWhenEveryProductOfItWasNamedAndHadNothingAvailable`); the smoke test checks the panel's sentence
    «wyo ведёт историю остатков с …». Then, at 390 × 844 first and at 1280 × 800:
    - «Остатки» → «По складам»: «Один склад у нескольких маркетплейсов» — join the two seller's warehouses under a name; «По товарам»:
      «Доступно всего» counts it once (the largest of its places, not their sum) and names the real warehouse; rename it; unjoin it and
      see the sum again; join again.
    - «Закупка»: each state's chip and its count; a row's details — «Продаж в день» with its division, «Хватит на», «Заказать до»,
      «Купить» with the rounding to «Кратность», the places with «Раньше всего кончится»; type «Срок поставки» and «Кратность» and see
      «Купить» change at once with «21 — для этого товара»; «На моём складе» typed and removed; «Заказал» (units and day filled in), then
      «Пришло» with and without «Прибавить к «На моём складе»»; «Удалить» asks to confirm; «Отметить всё как заказанное» asks to confirm
      and adds an entry to every row with «Купить» above 0; «Список закупки» downloaded as CSV and as Excel and opened (the rows with
      «Купить» above 0, by supplier); the file of purchase values downloaded, filled (a value, an empty cell, a «-»), picked and loaded
      with «Загрузить», a refused row named with its line; a product marked «Не закупаю» leaves the list and is found under its chip.
    - «Настройки» → «Закупка»: the period changed to 14 days changes «Продаж в день».
    - The bell (before «Отметить всё как заказанное», which leaves nothing due): «Пора заказать N товаров» (red when one is red) and, after an entry's day has passed («Заказал» with a past day),
      «Срок поставки прошёл у 1 заказа поставщику»; each opens «Закупка». «Обзор»: the card «Закупка» with its counts, the nearest
      «Заказать до» and the sum.
    - «Прибыль» after `POST /__test/advertising/run`: «Рекламные кампании» shows «Показы», «Клики», «CTR», «Заказы из рекламы», «ДРР»;
      a product's «Реклама этого товара» shows its statistics and «Доля рекламы в выручке»; a number a marketplace does not give says
      «маркетплейс не даёт этих данных». A Яндекс Маркет account's card says what its advertising reads.
    - Every fake's `/__control/calls` holds no writing method, and the fake Яндекс Маркет's report generations
      (`/v2/reports/…/generate`) are at least 2 minutes apart.

13. **«В пути»: the goods on their way to the marketplaces' warehouses** (Plan 14). Build and start as in step 11, with a Wildberries
    account whose token carries «Поставки», an Ozon account and a Яндекс Маркет account with a shop of FBY (its `setup` `campaigns`
    with `placement_type` `FBY`). Make at the fakes (`docs/development.md`, the control calls): a Wildberries delivery on its way
    (`/__control/deliveries`, `status` 3, 10 units), one planned (`status` 2), one on its way whose `supply_date` is 40 days back; an
    Ozon product's `stock/ozon-transit` (`transit` 7, `requested` 9); a Яндекс Маркет supply request `SHIPPED_TO_SERVICE` of 5 units.
    Press «Обновить» on «Остатки». Then, at 390 × 844 first and at 1280 × 800:
    - «Закупка»: «В пути» of the products shows the units counted (10, 7, 5 by product); a row's details list every delivery — the
      marketplace and account, «Поставка № …», the state in the marketplace's words, the warehouse, the day, the units — with the badges
      «Едет — считается в «В пути»», «Запланировано — не считается», «Давно в пути — проверьте в кабинете маркетплейса» and Ozon's row
      «По данным остатков маркетплейса»; «Всего с заказанным» reads «Есть сейчас + В пути + Заказано»; the column's «?» has the example
      «на складе 20 единиц, ещё 50 в пути: wyo считает 70».
    - Accept 6 units of the Wildberries delivery (`/__control/deliveries/{supplyId}/accept`), «Обновить»: «В пути» drops to 4.
    - «Остатки» → «По товарам»: the place of Wildberries' warehouse shows «Едет на этот склад».
    - Ozon's warehouse: «Остатки» shows its «Доступно» (Ozon's `available_stock_count` of `/v1/analytics/stocks`; the fake gives what
      the warehouse holds less the reserve), and «Есть сейчас» of the Ozon product on «Закупка» counts it; through an Ozon key without
      `/v1/analytics/stocks` the place has no «Доступно», and «Есть сейчас» says no marketplace named it.
    - The bell: «1 поставка давно в пути …», which opens «Закупка».
    - A Wildberries token without «Поставки» (a second account): its card's note names «Поставки», and «В пути» of its products says
      «не видно» with the reason in the details, never 0. The same for an Ozon key without `/v1/analytics/stocks`
      (`roles/all-but`) and a Яндекс Маркет key whose `scopes` lack the level of supply requests.
    - Every fake's `/__control/calls` holds no method that creates, changes or cancels a delivery.

14. **Мегамаркет's sales, its financial report loaded by the owner and its advertising** (Plan 16). Build and start as in step 11.
    At the fake Мегамаркет (under `/api.megamarket.tech/` on the fakes' address; its control calls are `/api.megamarket.tech/__control/…`
    with the token as the key): `setup` with a card that has a barcode; three `shipments` with `status` `DELIVERED` — two of one lot
    and one of two lots of different prices — and one made 26 days back (`creationDate`, the lot's `statusDate`); `campaigns` with
    `rows` of a day of advertising. Add the account with the token, read the catalogue and the sales («Остатки» «Обновить», «Обновить
    продажи» on the API), type a cost price; read the advertising with `POST /__test/advertising/run`. The reports' files come only
    from the fake's maker, `/api.megamarket.tech/__control/financial-report` (the answer's `file` in base64), never made by hand.
    Then, at 390 × 844 first and at 1280 × 800:
    - «Прибыль» «По маркетплейсам»: Мегамаркет's card shows the sales and the revenue with «Предварительно», and in the profit's place
      «Прибыль Мегамаркета не посчитана» with the reason, the button «Загрузить финансовый отчёт», «Где взять отчёт» and the closed
      steps «Как получить точную прибыль Мегамаркета»; the business card says which cards hold the button.
    - Load a report covering one shipment: its answer «Отчёт № … от … загружен: …» with «Сходится»; the card shows «Посчитано по 1
      продаже из …: для … ещё нет финансового отчёта» and the profit of the covered sale. Load one covering the rest, with a shipment
      of a shop not in wyo: the answer and «Отчёты маркетплейса» name it («заказ … не найден в wyo …»), its money stands in «Деньги
      за товар без продажи в wyo», and the shipment of two lots is split by their prices («разделено wyo по ценам товаров в заказе»
      in the sale's details). A report whose «Перечислено» differs: «Не сходится на … ₽». A broken file (a PDF, a report without a
      column): refused with its sentence, naming the column or the row and never a value.
    - «Отчёты маркетплейса» → «Загруженные вами финансовые отчёты»: «Удалить» asks to confirm; afterwards the report's sales are
      preliminary again and the coverage line comes back.
    - «Маркетплейсы»: the account card's line «Финансовые отчёты» («ещё не загружено ни одного», then «загружено N, последний — за
      выплату …») and its own button. The bell: «Мегамаркет: 1 продажа старше 21 дня без финансового отчёта …», which opens
      «Прибыль», and is gone once a report covers that sale; «Обзор»'s card «Продажи за 30 дней» says why its profit is not counted.
    - «Рекламные кампании»: Мегамаркет's campaigns with their spend and statistics, beside the money of the report.
    - «Журнал запросов»: «загружен отчёт № … от …», and no value of the file; the raw-key check for the token in the page source and
      in every `/api` answer. The fake Мегамаркет's `/__control/calls` holds only the nine methods of `FAKE_MEGAMARKET_READS`
      (`e2e/support/fake-megamarket.ts`); that a loaded file sends nothing is proved by `TestALoadedMoneyFileCallsNoMarketplace`
      (`internal/sync`), since the fake's list of calls carries no times.

A check that only a human can do (a printed sticker on paper, a phone camera, a real marketplace account) is reported as **waiting for the
maintainer**, never as passed.

**Responsive testing:** every page is checked at 1280 × 800 and at 390 × 844. The 390 × 844 phone is the
primary layout (constitution, «Every screen is mobile-first»); the widths 640, 768, 1024 and 1280 are measured by the browser tests'
screen sweep, not by hand.

```javascript
await browser_resize({ width: 1280, height: 800 });
await browser_take_screenshot({ filename: 'start-desktop.png' });
await browser_resize({ width: 390, height: 844 });
await browser_take_screenshot({ filename: 'start-phone.png' });
```

### Phase 3: Automated testing

The automated gate is not part of the smoke test; the main agent runs it as `AGENTS.md` («The test flow of every plan») requires. A smoke
test reports the status of those runs only if they were run, never runs them itself, and never starts a heavy check.

### Phase 4: Cleanup

**Stop only what you started in Phase 1:** the wyo server, the fakes, any helper. Find a process by its port and stop it by its process id
(the bash tool's command id is not the process id):

```bash
ss -ltnp 'sport = :8790'      # then: kill <PID>   (8791 and 8792 for the fakes)
```

Verify the ports are free, delete the temporary data folder and any temporary file.

**Close the browser — mandatory, even when the run failed or you were interrupted.** A Playwright browser holds an exclusive lock on its
profile; a browser left running blocks every other session from starting one:

```javascript
await browser_close();
```

Then verify no automation browser survived, and stop it if one did:

```bash
ps -eo pid,args | grep '[m]s-playwright' | grep -E 'chrom'     # only PIDs from this list may be stopped
```

**Never stop the user's own browser.** An automation browser has `ms-playwright` in its command line; the user's has not.

## Checklist for Smoke Testing

Before reporting the smoke test as complete:

- [ ] The machine had at least 3 GB of memory available; the wyo server and the fakes answered before the first step
- [ ] The meta call, signing in, «Обзор», «Настройки», «Мой профиль», the bell, an unknown page address, an unknown API address and the
      showcase page checked
- [ ] Every page seen at 390 × 844 first and at 1280 × 800, a screenshot of each
- [ ] After every screen: no console error, no raw key, no sideways scroll at 390, no request to a foreign address
- [ ] R3 checked: no request left for anything but the fake marketplaces; the fake fulfilment centre received nothing
- [ ] R4 checked, or written as "not applicable" with the reason
- [ ] No password, key or cookie appears in a tool call, a file, a screenshot name or the report
- [ ] The wyo server, the fakes and the helpers you started are stopped; the browser is closed; no automation browser survived
- [ ] The report is written to `.agents/reports/` (below); defects are listed, none fixed

## Error Handling

**If the wyo server does not start:** check that nothing else listens on `8790` (`ss -ltnp 'sport = :8790'`), that `pnpm build` ended
without an error, and read the background command's output. Report the specific message; do not test against a half-up program.

**If `/api/v1/meta` answers but a page does not load:** the interface was not built into `internal/webui/dist/` before the wyo server was
built (`pnpm build` does both, in this order). Report it.

**If a fake does not answer `/__control/health`:** start `go run -tags wyotest ./cmd/wyofakes` again and check the ports `8791` and `8792`.

**If the browser fails to navigate:** verify the server is running and the address is right; report the specific error.

**If console errors are found:** document every message and the page it came from; check whether it is critical or a warning; report all of
them before going on.

**If cleanup fails:** stop the leftover process by hand, close the browser, confirm with `ps` that nothing survived, and report it.

## Reporting Format

Write the report to `.agents/reports/<plan-name>-smoke-test-report.md`, where `<plan-name>` is the file name of the plan being verified.
Put the screenshots next to it, named `<plan-name>-<viewport>-<screen>.png`. The report never contains a password, a key or a session
cookie. **A smoke test finds and reports; it does not fix.** A defect is listed with its page, its viewport and its console output.

**Successful smoke test:**

```
Smoke Test PASSED

Servers: reused / started and stopped (the wyo server, the fake Wildberries, the fake fulfilment centre)
- Meta call: passed
- Start page at 1280 and 390: passed
- Unknown page address and unknown API address: passed
- Showcase page at 1280 and 390: passed
- After every screen: console clean, no raw keys, no sideways scroll, no foreign request: passed
- R3, no request left for anything but the fake marketplaces, the fake fulfilment centre received nothing: passed
- R4, a key shows only its last four characters: not applicable, no screen shows a key yet
Waiting for the maintainer: <the human-only checks, or "none">
Cleanup: completed successfully
```

**Failed smoke test:**

```
Smoke Test FAILED

Failure Point: [specific step and screen that failed]
Error Message: [actual error message]
Details: [URL, viewport, console output]

Steps Tested Before Failure:
- Meta call: passed
- Start page: failed [details]

Cleanup: [status]
```

## Common Issues and Solutions

**Port already in use:** first check whether it is simply the server that was already running before this session — if so, use it, do not
stop it. Otherwise find the unrelated process with `ss -ltnp` and report it; do not stop a process you did not start.

**The showcase page answers "not found":** the wyo server was built without the `wyotest` tag; it is the released build's correct answer.
Start the test-mode server instead.

**A page shows old data after a change:** the wyo server in memory is older than your change; restart the one you started.

**A browser test passed but the smoke test fails:** the browser tests run in their own data folders and ports; the smoke test runs the whole
built program once. Report the difference; do not change a test to hide it.

## Integration with Other Skills

- **sveltekit-testing** (`.agents/skills/sveltekit-testing/SKILL.md`) — for the unit, component and browser tests the smoke run complements.
- **go-testing** (`.agents/skills/go-testing/SKILL.md`) — for the Go tests that check the wyo server's own outgoing addresses and the key
  canary.

## Notes

- Keep smoke test results (the reports) for historical comparison.
- Update this skill in the same plan that adds a screen, a `data-test` id or a language.
- A smoke test that finds nothing wrong proves only what it looked at: say what it looked at.
