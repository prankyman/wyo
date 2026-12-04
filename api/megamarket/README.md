# Мегамаркет's description files

Four of Мегамаркет's own description files, committed exactly as Мегамаркет publishes them. `pnpm generate` makes the wyo server's
Мегамаркет client from them, one package per file, because the files share type names
(`internal/marketplace/megamarket/mmapi/<package>/`):

| File | `info.title`, `info.version` | Methods | The package generated from it | The methods it is limited to |
| --- | --- | --- | --- | --- |
| `docs_dbs_openapi.yml` | «Методы API DBS», 1.0 (OpenAPI 3.0.3) | 10 | `mmapi/orders` | `api/codegen/megamarket-orders.cfg.yaml` |
| `docs_cnc_openapi.yml` | «Методы C&C и P&C API», 1.0 (OpenAPI 3.0.1) | 16 | `mmapi/stores` | `api/codegen/megamarket-stores.cfg.yaml` |
| `docs_assortment_openapi.yaml` | «Методы Assortment API», 1.0 (OpenAPI 3.0.0) | 22 | `mmapi/assortment` | `api/codegen/megamarket-assortment.cfg.yaml` |
| `docs_report_openapi.yaml` | «Методы Report API», 1.0.0 (OpenAPI 3.0.1) | 3 | `mmapi/report` | `api/codegen/megamarket-report.cfg.yaml` |

The wyo server reads the orders of two schemes: DBS, where the seller delivers, and C&C, where the buyer collects the order at the
seller's shop. The DBS and C&C files describe the same `order/search` and `order/get`, and the search filters by scheme
(`.agents/research/megamarket-official-documents-check-2026-12-04.md`, section B, items 1 and 9). So the orders of both schemes are
generated once, from the DBS file. The C&C file gives only the list of the seller's shops.

The six methods of the first three files, each one only reads:

| Method | File | What the wyo server reads with it |
| --- | --- | --- |
| `order/search` | DBS | the numbers of the shipments of both schemes in a period; also the token's check |
| `order/get` | DBS | a shipment whole: its scheme, status, lots, place and deadlines |
| `store/find` | C&C | the seller's shops, the ones that work and the switched-off ones |
| `card/get` | Assortment | the product cards: the seller's article, Мегамаркет's number, the status; also the token's check |
| `card/getAttributes` | Assortment | a card's name, brand and barcodes |
| `stock/get` | Assortment | the stock of the products at one place |

The Report file (Plan 16) holds the three methods of Мегамаркет's advertising report, «Отчет по продвижению»
(`.agents/research/megamarket-official-documents-check-2026-12-04.md`, section F). All three are generated, and the wyo server calls
them for the advertising only:

| Method | Operation id | What the wyo server does with it |
| --- | --- | --- |
| `report/v1/ads/create` | `createReportRequest` | asks Мегамаркет to make the report file of the seller's own advertising for a span of days. It is the one method of the four files that asks Мегамаркет to make something; it changes nothing of the seller's (MMC I) |
| `report/v1/status/get` | `getReportStatus` | reads how far the report is: `NEW`, `PENDING`, `PROCESSING`, `FAILED` or `DONE` |
| `report/v1/file/get` | `getReportFile` | reads the finished report, an Excel file |

## Where they came from

- **Addresses:** `https://openapi.megamarket.ru/files/specs/docs_dbs_openapi.yml`, `…/docs_cnc_openapi.yml` and
  `…/docs_assortment_openapi.yaml`. These are the files behind the pages of methods of Мегамаркет's API site
  (`https://openapi.megamarket.ru/`).
- **Saved on 2026-12-04:**
  - The maintainer saved the Assortment file from a browser into `docs/marketplaces/`, because the site refused it to a program (`403`,
    its protection against automated requests).
  - The agent downloaded the C&C file into `docs/marketplaces/`. The DBS file of that day is byte for byte the copy of 2026-11-04 in
    `docs/marketplaces/`.
  - On the day Plan 15 started, also 2026-12-04, a program downloaded all three (`200`), byte for byte the saved copies.
  - The Report file is the maintainer's own saving of 2026-12-04 (`docs/marketplaces/docs_report_openapi.yaml`); the file in this folder
    is byte for byte that copy. It is not downloaded again before Plan 16 starts: its checksum is the one of the research.
- **SHA-256:**

  | File | SHA-256 | Bytes |
  | --- | --- | --- |
  | `docs_dbs_openapi.yml` | `c309f474fb8bb05bd8014a9003751875cc263f1586b8633da2a6dd5d57ff3e88` | 97 146 |
  | `docs_cnc_openapi.yml` | `ea1180ed4e99aeb934bf9286ea9c20e761c54583d5cae265498e852f89ad5bfd` | 175 319 |
  | `docs_assortment_openapi.yaml` | `0a9c7da76d13623bfbfdd1e08c29a56823872c9efb411357092a79e80693bfee` | 152 312 |
  | `docs_report_openapi.yaml` | `e8774d57048d2bda19d55581c5165c91ea163d7151167720c9563f889fc91ffd` | 18 041 |

- **The research that reads them:** `.agents/research/megamarket-official-documents-check-2026-12-04.md` (Мегамаркет's API site, its
  description files and its knowledge base).

None of the four needs a correction: the generator (oapi-codegen v2.8.2) reads each as it is.

## How a later version is taken

1. Download the file of the day from its address. When the site refuses a program, ask the maintainer to save it from a browser.
2. Compare it with the committed file and list every difference.
3. Before accepting it, read every difference in a method the wyo server calls. The four `api/codegen/megamarket-*.cfg.yaml` list
   those methods.
4. Replace the file, write the new checksum, size and day here, run `pnpm generate`, and read the difference of the generated code.

## The methods the wyo server never calls

The wyo server only reads (Plan 15). None of the writing methods below is generated, and tests in `internal/archtest` read the
configurations to prove it:

- **DBS file:** `order/confirm`, `order/packing`, `order/close`, `order/reject`, `order/cancelResult`, `order/return`. Also
  `order/new` and `order/cancel`, which Мегамаркет itself calls on the seller's own system
  (`TestNoWritingMethodOfAnOrderOrAShopIsGeneratedForMegamarket`).
- **C&C file:** the shops' writing methods `store/import`, `store/edit` and `store/state/edit`; `task/info`, which follows a task of
  `store/import`; and the same eight order methods (`TestNoWritingMethodOfAnOrderOrAShopIsGeneratedForMegamarket`).
- **Assortment file:** `card/save`, `price/updateByOfferId` and `price/updateByGoodsId` (both versions), `stock/updateByOfferId` and
  `stock/updateByGoodsId` (both versions) (`TestNoWritingMethodOfStockOrProductsIsGeneratedInThisRepository`).

`TestTheGeneratorsListsOfMegamarketNameExactlyTheSixMethodsThePlanReads` checks that the first three configurations name exactly the
six methods above and no other, and `TestTheGeneratorsListOfMegamarketsReportFileNamesExactlyTheThreeMethodsOfTheAdvertisingReport` that
the fourth names exactly the three of the Report file. `ads/create` is the one method that asks Мегамаркет to make something, a
report file of the seller's own data, and it is listed by name as allowed
(`TestNoMethodOfMegamarketsReportFileThatChangesTheSellersDataIsGenerated`).

`store/get` of the C&C file reads one shop; the wyo server does not need it, so it is not generated.
