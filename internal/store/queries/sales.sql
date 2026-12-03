-- name: GetSaleByNumber :one
SELECT * FROM sales WHERE account_id = ? AND number = ?;

-- name: InsertSale :one
INSERT INTO sales (account_id, number, kind, order_number, product, card, size, barcode, article, name, units, at, day, revenue,
                   payout, payout_worked_out, buyer_price, currency, status, final, waiting, test, read_at, document_id, row_kind,
                   day_only)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id;

-- name: UpdateSale :exec
UPDATE sales SET kind = ?, order_number = ?, product = ?, card = ?, size = ?, barcode = ?, article = ?, name = ?, units = ?, at = ?,
    day = ?, revenue = ?, payout = ?, payout_worked_out = ?, buyer_price = ?, currency = ?, status = ?, waiting = ?, test = ?,
    read_at = ?, day_only = ?
WHERE id = ?;

-- name: DeleteSaleCharges :exec
DELETE FROM sale_charges WHERE sale_id = ?;

-- name: InsertSaleCharge :exec
INSERT INTO sale_charges (sale_id, line, kind, amount, counted, charge_group) VALUES (?, ?, ?, ?, ?, ?);

-- name: ListSaleChargesOf :many
SELECT * FROM sale_charges WHERE sale_id IN (sqlc.slice(sale_ids)) ORDER BY sale_id, line;

-- name: ListSalesOfDays :many
SELECT * FROM sales WHERE day BETWEEN sqlc.arg(from_day) AND sqlc.arg(to_day) ORDER BY at DESC, id DESC;

-- name: ListCountedSalesOfDays :many
SELECT * FROM sales WHERE day BETWEEN sqlc.arg(from_day) AND sqlc.arg(to_day) AND test = 0 AND waiting = 0 ORDER BY at, id;

-- name: ListFinalSalesOfOrder :many
SELECT * FROM sales WHERE account_id = ? AND order_number = ? AND kind = ? AND final = 1 AND row_kind = '' ORDER BY id;

-- name: ListSalesOfOrder :many
SELECT * FROM sales WHERE account_id = ? AND order_number = ? ORDER BY at, id;

-- name: CountSalesOfAccount :one
SELECT count(*) FROM sales WHERE account_id = ?;

-- name: ListCostPrices :many
SELECT * FROM cost_prices ORDER BY key_kind, key, starts_on;

-- name: UpsertCostPrice :execrows
INSERT INTO cost_prices (key_kind, key, starts_on, price, source, changed_at) VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT (key_kind, key, starts_on) DO UPDATE SET price = excluded.price, source = excluded.source, changed_at = excluded.changed_at
WHERE price IS NOT excluded.price;

-- name: DeleteCostPricesOfKey :exec
DELETE FROM cost_prices WHERE key_kind = ? AND key = ?;

-- name: ListSaleMoments :many
SELECT id, at, day FROM sales WHERE day_only = 0 ORDER BY id;

-- name: SetSaleDay :exec
UPDATE sales SET day = ? WHERE id = ?;

-- name: SetChargeDaysOfSales :exec
UPDATE charges SET day = (SELECT s.day FROM sales AS s WHERE s.id = charges.sale_id) WHERE sale_id IS NOT NULL;
