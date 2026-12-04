-- The money documents the owner loads from a file (Plan 16, migration 0016).

-- name: InsertLoadedMoneyDocument :one
INSERT INTO money_documents (account_id, number, from_day, to_day, version, control, total, read_at, source, contract, title, issued)
VALUES (?, ?, ?, ?, '', ?, ?, ?, 'file', ?, ?, ?)
RETURNING id;

-- name: ListLoadedDocumentsOfNumber :many
SELECT d.* FROM money_documents AS d JOIN marketplace_accounts AS a ON a.id = d.account_id
WHERE a.marketplace = sqlc.arg(marketplace) AND d.number = sqlc.arg(number) AND d.source = 'file';

-- name: ListAccountsOfMarketplace :many
SELECT id FROM marketplace_accounts WHERE marketplace = ? ORDER BY id;

-- name: ListSalesOfOrderInMarketplace :many
SELECT s.* FROM sales AS s JOIN marketplace_accounts AS a ON a.id = s.account_id
WHERE a.marketplace = sqlc.arg(marketplace) AND s.order_number = sqlc.arg(order_number) AND s.kind = sqlc.arg(kind) AND s.row_kind = ''
    AND s.from_document = 0
ORDER BY s.account_id, s.id;

-- name: GetAccountOfOrderInMarketplace :one
SELECT o.account_id FROM orders AS o JOIN marketplace_accounts AS a ON a.id = o.account_id
WHERE a.marketplace = sqlc.arg(marketplace) AND o.number = sqlc.arg(number)
ORDER BY o.account_id LIMIT 1;

-- name: SetSaleMoneyOfOrder :exec
UPDATE sales SET final = 1, document_id = sqlc.arg(document_id), payout_base = sqlc.narg(payout_base), payout_worked_out = 1,
    split = sqlc.arg(split), read_at = sqlc.arg(read_at)
WHERE id = sqlc.arg(id);

-- name: InsertDocumentSale :one
INSERT INTO sales (account_id, number, kind, order_number, product, card, size, barcode, article, name, units, at, day, revenue,
                   payout, payout_worked_out, buyer_price, currency, status, final, waiting, test, read_at, document_id, row_kind,
                   day_only, split, from_document)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, NULL, ?, '', 1, 0, 0, ?, ?, '', 1, ?, 1)
RETURNING id;

-- name: CopyShownSaleCharges :exec
INSERT INTO charges (document_id, account_id, sale_id, role, kind, charge_group, amount, day, order_number, product, card, size, barcode,
                     article, currency)
SELECT sqlc.arg(document_id), s.account_id, s.id, 'shown', c.kind, c.charge_group, c.amount, s.day, s.order_number, s.product, s.card,
       s.size, s.barcode, s.article, s.currency
FROM sale_charges AS c JOIN sales AS s ON s.id = c.sale_id
WHERE c.sale_id = sqlc.arg(sale_id) AND c.counted = 0
ORDER BY c.line;

-- name: InsertUnmatchedCharge :exec
INSERT INTO charges (document_id, account_id, sale_id, role, kind, charge_group, amount, day, order_number, product, card, size, barcode,
                     article, currency, bonus, campaign, campaign_name, unmatched)
VALUES (?, ?, NULL, 'beyond', ?, ?, ?, ?, ?, '', '', '', '', '', ?, 0, '', '', ?);

-- name: DeleteSalesFromDocument :exec
DELETE FROM sales WHERE document_id = ? AND from_document = 1;

-- name: ResetSalesOfDocument :exec
UPDATE sales SET final = 0, document_id = NULL, payout = NULL, payout_worked_out = 0, payout_base = NULL, split = 0
WHERE document_id = ?;

-- name: DeleteMoneyDocument :exec
DELETE FROM money_documents WHERE id = ?;

-- name: ListUnmatchedOrdersOfDocument :many
SELECT DISTINCT order_number, unmatched FROM charges WHERE document_id = ? AND unmatched != '' AND order_number != ''
ORDER BY order_number;

-- name: CountLoadedMoneyFilesOfAccount :one
SELECT count(*) AS loaded, CAST(coalesce(max(to_day), '') AS TEXT) AS last_paid
FROM money_documents WHERE account_id = ? AND source = 'file';

-- name: ListUncoveredSalesBefore :many
SELECT a.marketplace, count(*) AS sales, CAST(min(s.day) AS TEXT) AS since
FROM sales AS s JOIN marketplace_accounts AS a ON a.id = s.account_id
WHERE s.kind = 'sale' AND s.final = 0 AND s.test = 0 AND s.waiting = 0 AND s.day < sqlc.arg(before)
GROUP BY a.marketplace ORDER BY a.marketplace;
