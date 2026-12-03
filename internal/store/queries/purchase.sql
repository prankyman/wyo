-- name: ListStockDaysOfAccountDay :many
SELECT * FROM stock_days WHERE account_id = ? AND day = ? ORDER BY product;

-- name: UpsertStockDay :execrows
-- A day's record keeps the largest number any reading of the day found, and named once any reading named the product: a reading
-- that found less, or the same, writes nothing.
INSERT INTO stock_days (account_id, product, day, available, named) VALUES (?, ?, ?, ?, ?)
ON CONFLICT (account_id, product, day) DO UPDATE SET
    available = max(stock_days.available, excluded.available), named = max(stock_days.named, excluded.named)
WHERE excluded.available > stock_days.available OR excluded.named > stock_days.named;

-- name: ListStockDaysSince :many
SELECT * FROM stock_days WHERE day >= ? ORDER BY account_id, product, day;

-- name: FirstStockDay :one
SELECT day FROM stock_days ORDER BY day LIMIT 1;

-- name: DeleteStockDaysBefore :execrows
DELETE FROM stock_days WHERE day < ?;

-- name: InsertRealWarehouse :one
INSERT INTO real_warehouses (name, created_at) VALUES (?, ?) RETURNING id;

-- name: RenameRealWarehouse :execrows
UPDATE real_warehouses SET name = ? WHERE id = ?;

-- name: DeleteRealWarehouse :execrows
DELETE FROM real_warehouses WHERE id = ?;

-- name: InsertRealWarehousePlace :exec
INSERT INTO real_warehouse_places (real_id, account_id, warehouse) VALUES (?, ?, ?);

-- name: DeleteRealWarehousePlaces :exec
DELETE FROM real_warehouse_places WHERE real_id = ?;

-- name: ListRealWarehouses :many
SELECT * FROM real_warehouses ORDER BY name, id;

-- name: ListRealWarehousePlaces :many
SELECT * FROM real_warehouse_places ORDER BY real_id, account_id, warehouse;

-- name: DeleteRealPlacesNotListed :exec
-- A place joined into a real warehouse that the account's warehouses no longer list leaves the real warehouse by itself.
DELETE FROM real_warehouse_places WHERE real_warehouse_places.account_id = sqlc.arg(account_id)
    AND NOT EXISTS (
        SELECT 1 FROM marketplace_warehouses w
        WHERE w.account_id = real_warehouse_places.account_id AND w.number = real_warehouse_places.warehouse
    );

-- name: UpsertPurchaseSettings :exec
INSERT INTO purchase_settings (key_kind, key, lead_days, cover_days, safety_days, pack, supplier, not_bought, source, changed_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (key_kind, key) DO UPDATE SET
    lead_days = excluded.lead_days, cover_days = excluded.cover_days, safety_days = excluded.safety_days, pack = excluded.pack,
    supplier = excluded.supplier, not_bought = excluded.not_bought, source = excluded.source, changed_at = excluded.changed_at;

-- name: ListPurchaseSettings :many
SELECT * FROM purchase_settings ORDER BY key_kind, key;

-- name: UpsertMyStock :exec
INSERT INTO my_stock (key_kind, key, units, set_on, source, changed_at) VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT (key_kind, key) DO UPDATE SET
    units = excluded.units, set_on = excluded.set_on, source = excluded.source, changed_at = excluded.changed_at;

-- name: DeleteMyStock :exec
DELETE FROM my_stock WHERE key_kind = ? AND key = ?;

-- name: ListMyStock :many
SELECT * FROM my_stock ORDER BY key_kind, key;

-- name: InsertSupplierOrder :one
INSERT INTO supplier_orders (key_kind, key, units, expected_on, note, state, created_at) VALUES (?, ?, ?, ?, ?, 'open', ?)
RETURNING *;

-- name: GetSupplierOrder :one
SELECT * FROM supplier_orders WHERE id = ?;

-- name: ListSupplierOrders :many
-- The open entries and the entries that arrived since a moment, newest first within each product.
SELECT * FROM supplier_orders WHERE state = 'open' OR closed_at >= sqlc.arg(arrived_since) ORDER BY key_kind, key, created_at DESC, id DESC;

-- name: MarkSupplierOrderArrived :execrows
UPDATE supplier_orders SET state = 'arrived', closed_at = ? WHERE id = ? AND state = 'open';

-- name: DeleteSupplierOrder :execrows
DELETE FROM supplier_orders WHERE id = ?;

-- name: ListOrderLinesSince :many
-- The lines of the orders created since a moment, test orders left out (a test order is counted in no total), cancelled ones kept
-- so that the speed of sales can say how many were cancelled.
SELECT o.account_id, o.scheme, o.state, o.warehouse_number, o.warehouse_name, o.created_at,
       l.product_id, l.article, l.barcodes, l.size, l.quantity
FROM orders o JOIN order_lines l ON l.order_id = o.id
WHERE o.created_at >= sqlc.arg(since) AND o.test = 0
ORDER BY o.created_at, o.id, l.line;

-- name: DeleteAdvertisingStatsOfSpan :exec
DELETE FROM advertising_stats WHERE account_id = sqlc.arg(account_id) AND part = sqlc.arg(part)
    AND day >= sqlc.arg(from_day) AND day <= sqlc.arg(to_day);

-- name: InsertAdvertisingStat :exec
INSERT INTO advertising_stats (account_id, part, source, campaign, day, day_to, product, card, size, barcode, article, shows, clicks,
                               to_cart, orders, order_sum, currency, read_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListAdvertisingStatsOfDays :many
-- The statistics of a span of days: every row whose day or period lies inside it.
SELECT * FROM advertising_stats WHERE day >= sqlc.arg(from_day) AND day_to <= sqlc.arg(to_day) ORDER BY account_id, day, id;
