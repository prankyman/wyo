# Ozon's description files

There are two files here: `seller-api.json`, Ozon's Seller API, and `performance-api.json`, Ozon's Performance API (its advertising
cabinet), described at the end of this document.

`seller-api.json` is Ozon's own description of its Seller API (OpenAPI 3.0.0, `info.title` «Документация Ozon Seller API»,
`info.version` 2.1, 500 methods), committed exactly as Ozon publishes it. The wyo server's Ozon client
(`internal/marketplace/ozon/ozonapi/`) is generated from it by `pnpm generate`.

## Where it came from

- **Address:** `https://docs.ozon.ru/api/seller/swagger.json`.
- **Saved on 2026-12-02 by the maintainer from a browser** (10:26), taken in by Plan 10. Ozon refuses the file to the machine the
  research ran on (an answer `307 Temporary Redirect`, then `403` with the header `ozon-antibot: 1`), so it could not be downloaded by
  a program.
- **SHA-256:** `3ef3bedb5cf57c5a89caf52bcf6d08cc62a4074ba28ce89ef3ddc059bcb14ba2`, 4 429 779 bytes.
- **Against the copy of 2026-11-18** (SHA-256 `57f27f1a08d09f75473601183b8ee2d0f2e3336c084ca295d41d4969a0be8b2f`, 497 methods): three
  methods of products' marking are added (`/v1/product/marking/gtin/add`, `…/gtin/delete`, `…/info/list`), none removed, nine
  changed; in the methods the wyo server calls only descriptions changed, and the FBO list's postings gained `is_extra_packed` and
  `is_sealed` (`.agents/research/ozon-sales-and-money-check-2026-12-02.md`, «The official file of 2026-12-02»). The generated client
  changed in exactly those places.
- **The research that reads it:** `.agents/research/ozon-official-seller-api-check-2026-11-18.md`, section 1, and
  `.agents/research/ozon-sales-and-money-check-2026-12-02.md`.

## How a later version is taken

A copy of the same file is kept on GitHub by a third party, not by Ozon, and renewed about daily:
`https://github.com/vispar-tech/ozon-seller-api-schema`, file `schemas/ozon-seller-api-openapi.json`. On 2026-11-18 its copy of that
day (commit `e22c5e9ee2a0`) and the file here, both read as JSON so that spacing and the order of keys do not count, differed only in
9 example values inside 5 methods (the image server `ir.ozone.ru` against `ir-20.ozone.ru`). To take a later version:

1. Download the GitHub copy of the day, or ask the maintainer to save Ozon's own file from a browser.
2. Read both files as JSON and list every difference.
3. Read every difference in a method the wyo server calls (`api/codegen/ozon.cfg.yaml` lists them) before accepting it.
4. Replace `seller-api.json`, write the new checksum and day here, run `pnpm generate`, and read the difference of the generated code.

## The corrections made for the generator

The generator (oapi-codegen v2.8.2) refuses Ozon's file as it is, because the file departs from OpenAPI 3.0 in 21 places. The
maintainer decided on 2026-11-18 that the file stays Ozon's own and the generation corrects a temporary copy: `scripts/generate.sh`
runs `tools/specfix` (the rules are in `internal/specfix`), which writes the corrected copy into a temporary folder; the generator reads
that copy, and the copy is deleted. Only descriptions of fields are corrected, never examples:

| What Ozon's file holds                                 | Places | What the copy holds                                     |
| ------------------------------------------------------ | ------ | ------------------------------------------------------- |
| `info.version` written as the number `2.1`              | 1      | the text `"2.1"`                                        |
| `required: true` on a single field                      | 6      | nothing (OpenAPI wants a list of field names there)      |
| the type `int`                                          | 4      | `integer`                                               |
| the type `bool`                                         | 1      | `boolean`                                               |
| the type `timestamp`                                    | 3      | `string`                                                |
| the type `enum`                                         | 2      | `string`                                                |
| the type `array of strings`                             | 3      | `array` (with items of the type `string` when it has none) |
| the type `file`                                         | 1      | `string` with the format `binary`                       |

The test `TestOzonsFileGetsExactlyTheCorrectionsItsReadmeLists` (`tools/specfix/main_test.go`) lists the 21 places. A new version of
the file that adds or removes one fails it, and a type no rule knows stops `pnpm generate`, so every new departure is read by a person
before a rule is added for it.

## The methods the wyo server never calls

`/v2/posting/fbs/cancel` (`PostingAPI_CancelFbsPosting`) and `/v2/posting/fbs/product/cancel` (`PostingAPI_CancelFbsPostingProduct`)
cancel a posting at Ozon. The wyo server never cancels an order at a marketplace (the constitution, principle XII), so they are never
in the generator's list; a test reads `api/codegen/ozon.cfg.yaml` to keep them out.

## `performance-api.json`: Ozon's advertising cabinet

`performance-api.json` is Ozon's own description of its Performance API (OpenAPI 3.0.0, `info.title` «Документация Ozon Performance
API», `info.version` 2.0, 48 methods), committed exactly as Ozon publishes it. The seven methods the wyo server reads
(`api/codegen/ozon-performance.cfg.yaml`) are generated from it into `internal/marketplace/ozon/performance/performanceapi/` by
`pnpm generate`. The request for a token is described in the file's words only, not as a method, so it is written by hand
(`internal/marketplace/ozon/performance/token.go`, constitution principle VI).

- **Address:** `https://docs.ozon.ru/api/performance/swagger.json`.
- **Saved on 2026-12-02 by the maintainer from a browser**, taken in by Plan 12 (it was `docs/marketplaces/ozon_performance_swagger.json`
  until then).
- **SHA-256:** `fae1d1fbe6882009a54658eb7ea794a64040838008cb300e5ce49a821afda943`, 309 313 bytes.
- **The research that reads it:** `.agents/research/ozon-performance-advertising-check-2026-12-02.md`.
- **How a later version is taken:** the same four steps as for `seller-api.json` above, reading every difference in the seven methods
  the wyo server calls (`api/codegen/ozon-performance.cfg.yaml` lists them).

The generator refuses this file as it is, in 4 places, and the generation corrects a temporary copy the same way as for the Seller
API (`scripts/generate.sh` runs `tools/specfix`). The only departure is `required: true` written on a single field, which is removed
(OpenAPI wants a list of field names there):

| Place                                                                          | What the copy holds |
| ------------------------------------------------------------------------------ | ------------------- |
| `#/components/schemas/extcampaignProductCampaignInListPlacement`                | no `required`       |
| `#/components/schemas/extcampaignProductCampaignPlacement`                      | no `required`       |
| `#/components/schemas/extstatStatisticsRequest/properties/campaigns`            | no `required`       |
| `#/components/schemas/extstatStatisticsVideobannerRequest/properties/campaigns` | no `required`       |

The test `TestOzonsAdvertisingCabinetFileGetsExactlyTheCorrectionsItsReadmeLists` (`tools/specfix/main_test.go`) lists the 4 places,
and fails when a new version adds or removes one.

### The methods the wyo server never calls

No campaign is created, changed or stopped and no bid is set. Of the file's 48 methods, 26 are not `GET`; 13 of those change the
cabinet (create, switch on and off, change the parameters of a campaign, add, remove and bid for products, and the switches of the
pay-per-order promotion), and 2 only compute (`.agents/research/ozon-performance-advertising-check-2026-12-02.md`, section 7). None of
them is in the generator's list, and the architecture test `TestNoAdvertisingMethodThatWritesIsGeneratedInThisRepository`
(`internal/archtest`) reads the generated code and keeps them out.
