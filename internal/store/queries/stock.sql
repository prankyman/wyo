-- name: UpsertProduct :execrows
INSERT INTO marketplace_products (account_id, number, card, article, name, size, barcodes, archived, state, read_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (account_id, number) DO UPDATE SET
    card = excluded.card, article = excluded.article, name = excluded.name, size = excluded.size, barcodes = excluded.barcodes,
    archived = excluded.archived, state = excluded.state, read_at = excluded.read_at
WHERE card IS NOT excluded.card OR article IS NOT excluded.article OR name IS NOT excluded.name OR size IS NOT excluded.size
    OR barcodes IS NOT excluded.barcodes OR archived IS NOT excluded.archived OR state IS NOT excluded.state;

-- name: DeleteProduct :exec
DELETE FROM marketplace_products WHERE account_id = ? AND number = ?;

-- name: DeleteStockOfProduct :exec
DELETE FROM marketplace_stock WHERE account_id = ? AND product = ?;

-- name: ListProducts :many
SELECT * FROM marketplace_products WHERE account_id = ? ORDER BY article, size, number;

-- name: ListAllProducts :many
SELECT * FROM marketplace_products ORDER BY account_id, article, size, number;

-- name: UpsertOwnWarehouse :execrows
INSERT INTO marketplace_own_warehouses (account_id, number, name, read_at) VALUES (?, ?, ?, ?)
ON CONFLICT (account_id, number) DO UPDATE SET name = excluded.name, read_at = excluded.read_at
WHERE name IS NOT excluded.name;

-- name: ListOwnWarehouses :many
SELECT * FROM marketplace_own_warehouses ORDER BY account_id, name, number;

-- name: UpsertStock :exec
INSERT INTO marketplace_stock (
    account_id, own, warehouse, product, available, reserved, total, to_buyers, from_buyers, on_the_way, planned, other, read_at
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (account_id, own, warehouse, product) DO UPDATE SET
    available = excluded.available, reserved = excluded.reserved, total = excluded.total, to_buyers = excluded.to_buyers,
    from_buyers = excluded.from_buyers, on_the_way = excluded.on_the_way, planned = excluded.planned, other = excluded.other,
    read_at = excluded.read_at;

-- name: DeleteStockRow :exec
DELETE FROM marketplace_stock WHERE account_id = ? AND own = ? AND warehouse = ? AND product = ?;

-- name: ListStockOfPlace :many
SELECT * FROM marketplace_stock WHERE account_id = ? AND own = ? AND warehouse = ? ORDER BY product;

-- name: ListAllStock :many
SELECT * FROM marketplace_stock ORDER BY account_id, own, warehouse, product;

-- name: PutStockRead :exec
INSERT INTO marketplace_stock_reads (account_id, own, warehouse, read_at, not_given) VALUES (?, ?, ?, ?, ?)
ON CONFLICT (account_id, own, warehouse) DO UPDATE SET read_at = excluded.read_at, not_given = excluded.not_given;

-- name: DeletePlaceStock :exec
DELETE FROM marketplace_stock WHERE account_id = ? AND own = ? AND warehouse = ?;

-- name: ListStockReads :many
SELECT * FROM marketplace_stock_reads ORDER BY account_id, own, warehouse;

-- name: NameEmptyLinesFromProducts :execrows
-- The lines without a name of the orders of one account, or of one order, named from the catalogue of the order's account.
UPDATE order_lines SET name = (
    SELECT p.name FROM marketplace_products p JOIN orders o ON o.id = order_lines.order_id
    WHERE p.account_id = o.account_id AND p.name <> '' AND (p.card = order_lines.product_id OR p.number = order_lines.product_id)
    ORDER BY p.number LIMIT 1
)
WHERE order_lines.name = '' AND order_lines.product_id <> ''
    AND order_lines.order_id IN (
        SELECT o.id FROM orders o
        WHERE (sqlc.narg(account_id) IS NULL OR o.account_id = sqlc.narg(account_id))
            AND (sqlc.narg(order_id) IS NULL OR o.id = sqlc.narg(order_id))
    )
    AND EXISTS (
        SELECT 1 FROM marketplace_products p JOIN orders o ON o.id = order_lines.order_id
        WHERE p.account_id = o.account_id AND p.name <> '' AND (p.card = order_lines.product_id OR p.number = order_lines.product_id)
    );
