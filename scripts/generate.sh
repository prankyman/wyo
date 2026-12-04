#!/usr/bin/env bash
# `pnpm generate` makes every generated file; `pnpm generate:check` (--check) makes them in a temporary folder and fails
# when a committed generated file differs from a fresh one.
#
# Generated:
#   internal/httpapi/gen/                              from api/wyo.yaml (oapi-codegen)
#   internal/fulfilment/fcapi/                         from api/fulfilment-centre.yaml (oapi-codegen)
#   internal/marketplace/wildberries/wbapi/<package>/  from api/wildberries/*.yaml (oapi-codegen)
#   internal/marketplace/ozon/ozonapi/                 from api/ozon/seller-api.json (oapi-codegen), through a corrected
#                                                      copy written by tools/specfix into a temporary folder: Ozon's file
#                                                      departs from OpenAPI where the generator refuses it, and the
#                                                      committed file is never edited (api/ozon/README.md)
#   internal/marketplace/ozon/performance/performanceapi/  from api/ozon/performance-api.json (oapi-codegen), Ozon's
#                                                      advertising cabinet, through a corrected copy the same way
#   internal/marketplace/yandex/yandexapi/             from api/yandex/ (oapi-codegen), through one joined copy written by
#                                                      tools/specfix join into a temporary folder: the generator stops on
#                                                      the tree of files as published (api/yandex/README.md)
#   internal/marketplace/megamarket/mmapi/<package>/   from api/megamarket/ (oapi-codegen), one package a file
#   src/lib/api/wyo-api.d.ts                           from api/wyo.yaml (openapi-typescript)
#   internal/store/db/                                 from internal/store/*.sql, migrations/ and queries/ (sqlc)
set -euo pipefail
# shellcheck source=scripts/go/common.sh
source "$(dirname "${BASH_SOURCE[0]}")/go/common.sh"

check=false
case "${1:-}" in
"") ;;
--check) check=true ;;
*)
    echo "usage: scripts/generate.sh [--check]" >&2
    exit 2
    ;;
esac

require_tool oapi-codegen
require_tool sqlc

# The generated files, relative to the root.
GENERATED=(
    internal/httpapi/gen/server.gen.go
    internal/fulfilment/fcapi/fcapi.gen.go
    internal/marketplace/wildberries/wbapi/general/general.gen.go
    internal/marketplace/wildberries/wbapi/items/items.gen.go
    internal/marketplace/wildberries/wbapi/orders/orders.gen.go
    internal/marketplace/wildberries/wbapi/reports/reports.gen.go
    internal/marketplace/wildberries/wbapi/analytics/analytics.gen.go
    internal/marketplace/wildberries/wbapi/finances/finances.gen.go
    internal/marketplace/wildberries/wbapi/promotion/promotion.gen.go
    internal/marketplace/wildberries/wbapi/supplies/supplies.gen.go
    internal/marketplace/ozon/ozonapi/ozonapi.gen.go
    internal/marketplace/ozon/performance/performanceapi/performanceapi.gen.go
    internal/marketplace/yandex/yandexapi/yandexapi.gen.go
    internal/marketplace/megamarket/mmapi/orders/orders.gen.go
    internal/marketplace/megamarket/mmapi/stores/stores.gen.go
    internal/marketplace/megamarket/mmapi/assortment/assortment.gen.go
    internal/marketplace/megamarket/mmapi/report/report.gen.go
    src/lib/api/wyo-api.d.ts
    internal/store/db/accounts.sql.go
    internal/store/db/advertising.sql.go
    internal/store/db/db.go
    internal/store/db/exchange.sql.go
    internal/store/db/journal.sql.go
    internal/store/db/models.go
    internal/store/db/migrations.sql.go
    internal/store/db/money.sql.go
    internal/store/db/notifications.sql.go
    internal/store/db/orders.sql.go
    internal/store/db/people.sql.go
    internal/store/db/purchase.sql.go
    internal/store/db/secrets.sql.go
    internal/store/db/sessions.sql.go
    internal/store/db/settings.sql.go
    internal/store/db/sales.sql.go
    internal/store/db/stock.sql.go
)

# generate_into <folder>: writes every generated file below <folder>, at the same relative paths.
generate_into() {
    local out="$1" file
    for file in "${GENERATED[@]}"; do
        mkdir -p "$out/$(dirname "$file")"
    done

    # oapi-codegen writes the path of `output:` relative to where it runs, and wants to find go.mod above that place.
    if [ "$out" != "$root" ]; then
        cp "$root/go.mod" "$out/go.mod"
    fi

    # The corrected copy of Ozon's file lives only for this run, in a temporary folder of its own.
    local copies
    copies="$(mktemp -d)"
    go run ./tools/specfix "$root/api/ozon/seller-api.json" "$copies/seller-api.json" >/dev/null
    go run ./tools/specfix "$root/api/ozon/performance-api.json" "$copies/performance-api.json" >/dev/null
    # So does the joined copy of Яндекс Маркет's tree (the rule «join» of internal/specfix).
    go run ./tools/specfix join "$root/api/yandex/openapi.yaml" "$copies/yandex.yaml" >/dev/null

    (
        cd "$out"
        oapi-codegen -config "$root/api/codegen/wyo.cfg.yaml" "$root/api/wyo.yaml"
        oapi-codegen -config "$root/api/codegen/fulfilment-centre.cfg.yaml" "$root/api/fulfilment-centre.yaml"
        oapi-codegen -config "$root/api/codegen/wildberries-general.cfg.yaml" "$root/api/wildberries/01-general.yaml"
        oapi-codegen -config "$root/api/codegen/wildberries-items.cfg.yaml" "$root/api/wildberries/02-items.yaml"
        oapi-codegen -config "$root/api/codegen/wildberries-orders.cfg.yaml" "$root/api/wildberries/03-orders-fbs.yaml"
        oapi-codegen -config "$root/api/codegen/wildberries-reports.cfg.yaml" "$root/api/wildberries/12-reports.yaml"
        oapi-codegen -config "$root/api/codegen/wildberries-analytics.cfg.yaml" "$root/api/wildberries/11-analytics.yaml"
        oapi-codegen -config "$root/api/codegen/wildberries-finances.cfg.yaml" "$root/api/wildberries/13-finances.yaml"
        oapi-codegen -config "$root/api/codegen/wildberries-promotion.cfg.yaml" "$root/api/wildberries/08-promotion.yaml"
        oapi-codegen -config "$root/api/codegen/wildberries-supplies.cfg.yaml" "$root/api/wildberries/07-orders-fbw.yaml"
        oapi-codegen -config "$root/api/codegen/ozon.cfg.yaml" "$copies/seller-api.json"
        oapi-codegen -config "$root/api/codegen/ozon-performance.cfg.yaml" "$copies/performance-api.json"
        oapi-codegen -config "$root/api/codegen/yandex.cfg.yaml" "$copies/yandex.yaml"
        oapi-codegen -config "$root/api/codegen/megamarket-orders.cfg.yaml" "$root/api/megamarket/docs_dbs_openapi.yml"
        oapi-codegen -config "$root/api/codegen/megamarket-stores.cfg.yaml" "$root/api/megamarket/docs_cnc_openapi.yml"
        oapi-codegen -config "$root/api/codegen/megamarket-assortment.cfg.yaml" "$root/api/megamarket/docs_assortment_openapi.yaml"
        oapi-codegen -config "$root/api/codegen/megamarket-report.cfg.yaml" "$root/api/megamarket/docs_report_openapi.yaml"
    )
    rm -rf "$copies"

    # sqlc resolves every path of its configuration against the folder the configuration is in, so when the output goes
    # elsewhere the inputs go with it.
    if [ "$out" != "$root" ]; then
        mkdir -p "$out/internal/store"
        cp "$root/sqlc.yaml" "$out/sqlc.yaml"
        cp -R "$root/internal/store/schema_migrations.sql" "$root/internal/store/migrations" "$root/internal/store/queries" "$out/internal/store/"
    fi
    (cd "$out" && sqlc generate)

    if [ -f "$root/node_modules/.bin/openapi-typescript" ]; then
        pnpm exec openapi-typescript "$root/api/wyo.yaml" -o "$out/src/lib/api/wyo-api.d.ts"
    else
        echo "openapi-typescript is not installed (run: pnpm install); the interface's types were not generated" >&2
        return 1
    fi
}

if [ "$check" = false ]; then
    generate_into "$root"
    echo "generated ${#GENERATED[@]} files"
    exit 0
fi

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
generate_into "$tmp"

status=0
for file in "${GENERATED[@]}"; do
    if [ ! -f "$root/$file" ]; then
        echo "missing (run: pnpm generate): $file" >&2
        status=1
    elif ! diff -q "$root/$file" "$tmp/$file" >/dev/null; then
        echo "out of date (run: pnpm generate): $file" >&2
        diff -u "$root/$file" "$tmp/$file" | head -20 >&2 || true
        status=1
    fi
done

# A file in the generated folder that a fresh run does not make (a query file was deleted) is out of date too.
for extra in "$root"/internal/store/db/*.go; do
    if [ ! -f "$tmp/internal/store/db/$(basename "$extra")" ]; then
        echo "no longer generated (delete it): ${extra#"$root"/}" >&2
        status=1
    fi
done

if [ "$status" -eq 0 ]; then
    echo "generated files are up to date"
fi
exit "$status"
