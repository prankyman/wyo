# Wildberries' description files

These eight files are Wildberries' own OpenAPI descriptions of its seller API, downloaded unchanged: five on **2026-11-17**,
`13-finances.yaml` on **2026-12-02**, and `08-promotion.yaml` and `07-orders-fbw.yaml` on **2026-12-03** (the day each was read). They are committed so that the Go code in
`internal/marketplace/wildberries/wbapi/` is generated from a fixed text, and so that a new version of a file shows up as a
difference that is read before it is accepted.

| File                | Address it was downloaded from                                       | Lines  |
| ------------------- | -------------------------------------------------------------------- | ------ |
| `01-general.yaml`   | `https://dev.wildberries.ru/api/swagger/yaml/ru/01-general.yaml`     | 2 347  |
| `02-items.yaml`     | `https://dev.wildberries.ru/api/swagger/yaml/ru/02-items.yaml`       | 10 141 |
| `03-orders-fbs.yaml`| `https://dev.wildberries.ru/api/swagger/yaml/ru/03-orders-fbs.yaml`  | 7 150  |
| `07-orders-fbw.yaml`| `https://dev.wildberries.ru/api/swagger/yaml/ru/07-orders-fbw.yaml`  | 2 675  |
| `08-promotion.yaml` | `https://dev.wildberries.ru/api/swagger/yaml/ru/08-promotion.yaml`   | 8 351  |
| `11-analytics.yaml` | `https://dev.wildberries.ru/api/swagger/yaml/ru/11-analytics.yaml`   | 7 075  |
| `12-reports.yaml`   | `https://dev.wildberries.ru/api/swagger/yaml/ru/12-reports.yaml`     | 3 760  |
| `13-finances.yaml`  | `https://dev.wildberries.ru/api/swagger/yaml/ru/13-finances.yaml`    | 2 374  |

`13-finances.yaml` was read on 2026-12-02 and its sha256 is `2dee339186135e6fb7bbfb64098eff47af86b7d8b8cb5cd53e42ea24cb5bd5f9`
(95 797 bytes): a copy downloaded later whose sha256 differs is a new version of the file, and its difference is read before it is
accepted.

`08-promotion.yaml` (advertising: the campaigns, what each was billed, and their statistics) was read on 2026-12-03 and its sha256
is `ab01d94157549f458dc7e62bb7bb76cf001386f0945aa9eaf1fb37119d251367` (8 351 lines): a copy downloaded later whose sha256 differs
is a new version of the file, and its difference is read before it is accepted. Only three of its methods are generated, all of
which only read.

`07-orders-fbw.yaml` (the seller's deliveries to Wildberries' own warehouses) was read again on 2026-12-03 and its sha256 is
`b6f09707095f27b4218dfaf2db9ff61132a4d9ce5d2c371e2511b6305d1c7c7e` (2 675 lines). Against the copy of 2026-11-17 it only adds
`required` lists and one field, `correctedQuantity` («Количество товара по Акту корректировки, которое не входит в
acceptedQuantity»), which the wyo server does not read. Only three of its methods are generated, all of which only read; its four
methods that write a draft never are.

The English copies are at the same addresses with `/en/` in place of `/ru/`.

## What is generated from them

Only the methods the connector uses are generated (the list is section 2 of
`.agents/research/wildberries-official-description-files-check-2026-11-17.md`), by `oapi-codegen`, with the settings in
`api/codegen/wildberries-*.cfg.yaml`:

| File                 | Go package                                                    |
| -------------------- | ------------------------------------------------------------- |
| `01-general.yaml`    | `internal/marketplace/wildberries/wbapi/general`              |
| `02-items.yaml`      | `internal/marketplace/wildberries/wbapi/items`                |
| `03-orders-fbs.yaml` | `internal/marketplace/wildberries/wbapi/orders`               |
| `07-orders-fbw.yaml` | `internal/marketplace/wildberries/wbapi/supplies`             |
| `08-promotion.yaml`  | `internal/marketplace/wildberries/wbapi/promotion`            |
| `11-analytics.yaml`  | `internal/marketplace/wildberries/wbapi/analytics`            |
| `12-reports.yaml`    | `internal/marketplace/wildberries/wbapi/reports`              |
| `13-finances.yaml`   | `internal/marketplace/wildberries/wbapi/finances`             |

Eight packages, not one, because the files define types with the same names (`Next`, for one), which cannot live in one Go package.

## Updating

Download the file again from the address above, read the difference (`git diff`), run `pnpm generate` and read the difference of
the generated code. A file is never edited by hand.
