-- name: UpsertMoneyDocument :one
INSERT INTO money_documents (account_id, number, from_day, to_day, version, control, total, read_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (account_id, number) DO UPDATE SET from_day = excluded.from_day, to_day = excluded.to_day, version = excluded.version,
    control = excluded.control, total = excluded.total, read_at = excluded.read_at
RETURNING id;

-- name: ListMoneyDocumentsOfAccount :many
SELECT * FROM money_documents WHERE account_id = ? ORDER BY from_day DESC, number;

-- name: ListMoneyDocumentsOfDays :many
SELECT * FROM money_documents WHERE from_day <= sqlc.arg(to_day) AND to_day >= sqlc.arg(from_day) ORDER BY account_id, from_day DESC, number;

-- name: DeleteChargesOfDocument :exec
DELETE FROM charges WHERE document_id = ?;

-- name: RecountDocumentTotals :exec
UPDATE money_documents SET total =
    (SELECT coalesce(sum(payout), 0) FROM sales WHERE sales.document_id = money_documents.id AND kind = 'sale' AND row_kind = ''
         AND waiting = 0 AND test = 0)
  - (SELECT coalesce(sum(amount), 0) FROM charges WHERE charges.document_id = money_documents.id AND role = 'beyond')
WHERE money_documents.account_id = ? AND money_documents.source = 'read';

-- name: DeleteChargesOfDaysButDocument :exec
DELETE FROM charges WHERE account_id = sqlc.arg(account_id) AND document_id != sqlc.arg(document_id)
    AND day >= sqlc.arg(from_day) AND day <= sqlc.arg(to_day);

-- name: DeleteListedSalesOfDocumentsInside :exec
DELETE FROM sales WHERE row_kind != '' AND document_id IN (
    SELECT d.id FROM money_documents AS d WHERE d.account_id = sqlc.arg(account_id) AND d.id != sqlc.arg(document_id)
        AND d.from_day >= sqlc.arg(from_day) AND d.to_day <= sqlc.arg(to_day));

-- name: DeleteDocumentsInside :exec
DELETE FROM money_documents WHERE account_id = sqlc.arg(account_id) AND id != sqlc.arg(document_id) AND from_day >= sqlc.arg(from_day)
    AND to_day <= sqlc.arg(to_day);

-- name: DeleteListedSalesOfDocument :exec
DELETE FROM sales WHERE document_id = ? AND row_kind != '';

-- name: DeleteSaleChargesOfOtherDocuments :exec
DELETE FROM charges WHERE sale_id = ? AND document_id != ? AND role IN ('inside', 'shown');

-- name: InsertCharge :exec
INSERT INTO charges (document_id, account_id, sale_id, role, kind, charge_group, amount, day, order_number, product, card, size, barcode,
                     article, currency, bonus, campaign, campaign_name)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListBeyondChargesOfDays :many
SELECT * FROM charges WHERE role = 'beyond' AND day >= sqlc.arg(from_day) AND day <= sqlc.arg(to_day) ORDER BY account_id, day, id;

-- name: ListChargesOfSales :many
SELECT * FROM charges WHERE sale_id IN (sqlc.slice(sale_ids)) ORDER BY sale_id, id;

-- name: ListSalesOfOrderAndKind :many
SELECT * FROM sales WHERE account_id = ? AND order_number = ? AND kind = ? AND row_kind = '' ORDER BY id;

-- name: GetMoneyDocumentByNumber :one
SELECT * FROM money_documents WHERE account_id = ? AND number = ?;

-- name: SetSaleMoney :exec
UPDATE sales SET revenue = sqlc.narg(revenue), payout = sqlc.narg(payout), payout_worked_out = sqlc.arg(payout_worked_out),
    at = sqlc.arg(at), day = sqlc.arg(day), day_only = sqlc.arg(day_only), units = sqlc.arg(units), final = 1,
    document_id = sqlc.arg(document_id),
    product = CASE WHEN product = '' THEN sqlc.arg(product) ELSE product END,
    card = CASE WHEN card = '' THEN sqlc.arg(card) ELSE card END,
    size = CASE WHEN size = '' THEN sqlc.arg(size) ELSE size END,
    barcode = CASE WHEN barcode = '' THEN sqlc.arg(barcode) ELSE barcode END,
    article = CASE WHEN article = '' THEN sqlc.arg(article) ELSE article END,
    read_at = sqlc.arg(read_at)
WHERE id = sqlc.arg(id);

-- name: SetSaleNumber :exec
UPDATE sales SET number = ? WHERE id = ?;

-- name: RecountWorkedOutPayouts :exec
UPDATE sales SET payout = coalesce(payout_base, revenue)
    - (SELECT coalesce(sum(amount), 0) FROM charges WHERE charges.sale_id = sales.id AND role = 'inside')
WHERE sales.account_id = ? AND final = 1 AND payout_worked_out = 1 AND coalesce(payout_base, revenue) IS NOT NULL;

-- name: UpsertMoneyControl :exec
INSERT INTO money_controls (account_id, from_day, to_day, control, read_at) VALUES (?, ?, ?, ?, ?)
ON CONFLICT (account_id, from_day, to_day) DO UPDATE SET control = excluded.control, read_at = excluded.read_at;

-- name: ListMoneyControlsOfDays :many
SELECT * FROM money_controls WHERE from_day <= sqlc.arg(to_day) AND to_day >= sqlc.arg(from_day) ORDER BY account_id, from_day DESC;

-- name: SumDocumentsOfDays :one
SELECT CAST(coalesce(sum(total), 0) AS INTEGER) AS total, count(*) AS documents FROM money_documents
WHERE account_id = sqlc.arg(account_id) AND from_day >= sqlc.arg(from_day) AND to_day <= sqlc.arg(to_day);

-- name: UpsertMarketplaceName :exec
INSERT INTO marketplace_names (account_id, number, name, description, read_at) VALUES (?, ?, ?, ?, ?)
ON CONFLICT (account_id, number) DO UPDATE SET name = excluded.name, description = excluded.description, read_at = excluded.read_at
WHERE name IS NOT excluded.name OR description IS NOT excluded.description;

-- name: ListMarketplaceNames :many
SELECT * FROM marketplace_names ORDER BY account_id, number;
