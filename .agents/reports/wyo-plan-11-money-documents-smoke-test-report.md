# Smoke test of Plan 11 (money documents) — report

Date: 2026-12-02. Worktree `/home/igor/projects/wyo-plan11`, branch `feat/money-financial-reports-and-every-charge`.
Plan: `.agents/plans/wyo-money-the-marketplaces-financial-reports-final-numbers-delivery-storage-fines-and-every-other-charge.md`.
Skill followed: `.agents/skills/smoke-testing/SKILL.md`, step 9.

## Smoke Test PASSED, with 1 defect and 3 observations (nothing fixed)

Servers: started by this run and stopped (the wyo server `bin/wyo-test` on 127.0.0.1:8790 in test mode with `WYO_MARKETPLACE_URL`
set and nothing else from the user's environment; `bin/wyofakes` on 127.0.0.1:8791 (the three fake marketplaces) and 127.0.0.1:8792
(the fake fulfilment centre, started only so its call list could be read). Ports were free before and are free after.
Browser: one Chromium driven by a Node script (`@playwright/test`), 390 x 844 first, then 1280 x 800, for every page.
The machine's clock zone is EST (UTC-5) while the fakes' documents use Moscow days; see observation 1.

## What was set up

- Wildberries: one account, one sale (srid from `/__control/sales`), settled with `/__control/finance/settle`.
- Ozon: one account, two delivered postings, both settled with `/__control/accruals/settle`.
- Яндекс Маркет: account A (full level, order 880001 delivered and settled with `/__control/money/settle`); account B (key
  without «Просмотр финансовой информации и отчётности», order 880002 delivered and settled); account C (full level, order 880003
  settled, report link on host `files.example.com`, set before its first reading).
- Order of work: documents settled, `POST /__test/money/run` (3 min), «Обновить продажи» pressed on «Прибыль», catalogue read
  (`POST /api/v1/stock/refresh`, so Ozon's item fee finds its product), then the Wildberries total and Ozon balance moved and
  `/__test/money/run` again (4 min), then account C added and `/__test/money/run` a third time (4 min). Wildberries' one-request-a-minute
  limit makes each reading take minutes; each was run in the background and waited for by its end (HTTP 204).
- Passwords and keys: derived from a private password file, never printed or written to a report.

## Claims

| #   | Claim                                                                                                                                                                             | Result                         | Evidence                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| --- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1   | One account of each marketplace with a week of sales, plus a Яндекс Маркет key without the financial level                                                                        | PASSED                         | 5 accounts; the card of «Кабинет без финансов» carries the note «Без доступа «Просмотр финансовой информации и отчётности» …» on «Маркетплейсы» and on «Прибыль»                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| 2   | Documents settled, read, then «Обновить продажи»                                                                                                                                  | PASSED                         | `/__test/money/run` answered 204; the press showed «Чтение продаж началось…»; a second press: the button is disabled with «Обновить можно через N мин.»                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| 3   | «По маркетплейсам»: amounts «Окончательно»; «Удержано маркетплейсом» splits into kinds; «Не относится к товару»; «Отчёты маркетплейса» closed on arrival with a mark per document | PASSED                         | Wildberries and Ozon cards «Окончательно»; kinds opened: Wildberries «Вознаграждение Wildberries (ВВ), без НДС 100», «НДС с вознаграждения…», «Компенсация платёжных услуг», «Услуги по доставке товара покупателю 80», «Штрафы 150»; Ozon «Комиссия Ozon», «Доставка отправления», «Размещение товара 30», «Подписка 200»; Яндекс «Размещение…», «Доставка покупателю», «Подписки 990»; «Не относится к товару»: Wildberries 150 ₽ (the fine), Ozon 200 ₽, Яндекс 990 ₽; the section's `open` attribute is absent on arrival; marks «Сходится», «Итога маркетплейса нет», «Прочитаны не все дни» |
| 4   | A document that does not agree: «Не сходится на … ₽»                                                                                                                              | PASSED                         | Wildberries report 307400001: total moved to 500 ₽, wyo 570 ₽: «Не сходится на 70 ₽ — Сумма wyo больше итога маркетплейса»; Ozon balance +10 ₽: «Не сходится на 10 ₽ — Сумма wyo меньше итога маркетплейса»                                                                                                                                                                                                                                                                                                                                                                                       |
| 5   | «По товарам»: a charge beyond the payout in a product's details; «Продажи и возвраты»: «Окончательно»                                                                             | PASSED                         | Ozon product «Рубашка», details: «Удержания сверх выплаты — Прочее 30,00 ₽» (the item fees of the shirt only; the 200 ₽ of no product are on the card); the Ozon, Wildberries and Яндекс A sales show «Окончательно», account B's sale «Предварительно»                                                                                                                                                                                                                                                                                                                                           |
| 6   | «Маркетплейсы»: line «Финансовые отчёты» on each card; the note of the missing level                                                                                              | PASSED                         | «Читаются раз в сутки, последний раз …» on Wildberries, Ozon and Яндекс A; «Читаются не полностью: что именно скрыто, написано ниже» plus the note on B                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| 7   | Report link on another host refused; «Журнал запросов» shows one refused row naming only the host                                                                                 | PASSED                         | exactly one row with outcome `refused`, code `host_not_declared`, text «refused before sending: the host files.example.com is not one the marketplace's adapter declares», path shown as `{label file}`; no row anywhere holds `signature`, `http` or the host in its path (SQL over the whole journal: 0 rows); the fake saw 0 file fetches for account C and, for account A, 7 fetches, none with a key                                                                                                                                                                                         |
| 8   | Every page at 390 first and 1280, a screenshot, and the four checks after every screen                                                                                            | PASSED (with the defect below) | pages: «Прибыль» (default period, a wider period, three tabs, a product's details, the documents section opened), «Маркетплейсы», «Журнал запросов»; per screen: 0 console errors, 0 sideways pixels at 390, 0 requests outside the wyo server, no key beginning on the page; raw text keys: only the defect below                                                                                                                                                                                                                                                                                |
| 9   | R4: a saved key shows only its last four characters                                                                                                                               | PASSED                         | `keyLast4` has 4 characters in `/api/v1/accounts`; the beginnings of all five keys (and the Wildberries token's payload and signature) were searched in 30 answers of the wyo server and in the page source of 5 pages: found nowhere                                                                                                                                                                                                                                                                                                                                                             |
| 10  | R3: the fakes' call lists hold only readings                                                                                                                                      | PASSED                         | 233 calls over the five keys: only GET and POST; 138 calls in the money area, all among the seven allowed paths, none off the list; no path ends in `/boxes`, `/status` (other than the code-verdict reading), `/verifyEac`, `/confirm`; the fake fulfilment centre received 0 calls                                                                                                                                                                                                                                                                                                              |

## Defect

1. **«Журнал запросов», column «Задача»: raw task codes on a Russian screen.** Open `/journal` at 390 x 844 or 1280 x 800 after any
   money reading. The column shows `money.read` (Plan 11's own job) in the row of every money-document request. The page
   (`src/routes/(app)/journal/+page.svelte`, `jobText`) shows the Russian name when `messages/ru.json` has `journal.job.<job>` and
   otherwise the code itself; the file has no `journal.job.money.read`. The same gap exists for `sales.read`, `products.read` and
   `stock.read` (earlier plans): of the 7 jobs in this run's journal only `key.check`, `orders.changes` and `warehouses.read` have a
   name. Breaks constitution principle I (every visible text is Russian).

## Observations (not judged defects; for the maintainer to decide)

1. **Period against the Moscow day.** The presets of «Прибыль» are counted in the browser's local day; documents and sales carry
   Moscow days. In this run the machine was 7 hours behind Moscow (local 2026-12-02, Moscow 2026-12-03): the default period
   «7 дней» (ending 2026-12-02) left out Яндекс A's sale of day 2026-12-03 and the Wildberries delivery 80 ₽ and fine 150 ₽ rows of
   that day, so the Wildberries card showed no «Удержания сверх выплаты» and the business showed 4 sold instead of 5. With the period
   typed to end on 2026-12-03 everything appeared. A seller whose browser is behind Moscow may see this for some hours a day.
2. **Raw status codes in «Продажи и возвраты», column «Статус»:** `S` (Wildberries), `delivered` (Ozon), `DELIVERED` (Яндекс Маркет)
   are shown as the marketplaces write them (Plan 10 area; not new in Plan 11).
3. **«Отчёты маркетплейса» lists every empty day of Ozon as its own document** (`0,00 ₽`, «Итога маркетплейса нет»), 6 rows for a 7-day
   period, and Яндекс Маркет shows overlapping report ranges (`2026-09-05..2026-12-03`, `2026-10-25..2026-12-03`); long on a phone.
   Also: «wyo читает прошлые финансовые отчёты … осталось прочитать 352 документа» stays for Ozon after the run (the history read
   is slow by design).

## Found while implementing

What the main agent did with each finding, in the plan's commit:

1. **The defect, raw job names in «Журнал запросов» — fixed.** `messages/ru.json` names the five readings that had no name:
   `products.read` «Каталог товаров», `stock.read` «Остатки», `sales.read` «Продажи», `sales.named` «Продажи из уведомлений» (it was
   not in this run's journal, the same gap) and `money.read` «Финансовые отчёты». The class is closed by a test:
   `TestEveryReadingTheJournalNamesHasItsWordsInRussian` (`internal/archtest/jobs_test.go`) finds every capability the Go code turns
   into a job name and fails when `journal.job.<name>` is missing; it failed on exactly these five before the names were added.
2. **Observation 3, every Ozon day listed apart — fixed.** The plan lists Ozon in «Отчёты маркетплейса» as «Ozon's months with the
   balance». `MoneyDocumentList` now counts a document whose days lie inside a listed month in that month's row («Прочитано дней») and
   lists only documents outside every month; Wildberries' and Яндекс Маркет's reports have no months and are listed as before. The
   section's «?» and the «?» of «Прочитано дней» say so. The overlapping spans of Яндекс Маркет's reports and «осталось прочитать 352
   документа» are as designed: each report read is listed (a later span replaces the older span's charges of its days), and the
   history is read a few documents at a time.
3. **Observation 1, the period counted in the browser's day — not changed: register item 52.** Plan 10 chose the browser's today on
   purpose (`src/routes/(app)/profit/+page.svelte`: «The browser's today: the day a new cost price starts on, and the periods the
   picker counts»); counting the presets in Moscow's day changes that decision, so the maintainer decides.
4. **Observation 2, the marketplaces' own status words in «Продажи и возвраты» — as designed (Plan 10).** The column's «?» says they
   are the marketplace's own words, shown as received, untranslated.

## Not produced / waiting for the maintainer

- Nothing human-only. Not walked, because the brief did not ask: «Заказы», «Остатки», «Обзор», «Настройки», sign-in, the showcase,
  cost-price entry and file loading (Plan 10's steps).
- Screenshots: `/tmp/claude-1000/-home-igor-projects-wyo/14db91c4-993b-4d80-a325-7cfcd09d1972/scratchpad/smoke-plan11/shots/`
  (`plan11-<390|1280>-<screen>.png`), not in the repository as the brief says.
- Added on 2026-12-03, while Plan 13 was implemented: these screenshots were not kept — the clean-up at the end of Plan 11 deleted
  the scratchpad folder that held them.

## Cleanup

The wyo server, the fakes and every helper stopped (ports 8790, 8791, 8792 free); the browser closed by the script, no
`ms-playwright` process alive; the data folder, password file, scripts and logs deleted.
