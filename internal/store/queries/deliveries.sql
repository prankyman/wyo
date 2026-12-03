-- name: UpsertDelivery :one
INSERT INTO deliveries (
    account_id, number, cabinet, state, counts, warehouse, warehouse_name, planned_day, updated, on_the_way_at, read_at
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (account_id, number) DO UPDATE SET
    cabinet = excluded.cabinet, state = excluded.state, counts = excluded.counts, warehouse = excluded.warehouse,
    warehouse_name = excluded.warehouse_name, planned_day = excluded.planned_day, updated = excluded.updated,
    on_the_way_at = excluded.on_the_way_at, read_at = excluded.read_at
RETURNING id;

-- name: DeleteDelivery :exec
DELETE FROM deliveries WHERE id = ?;

-- name: DeleteDeliveryUnits :exec
DELETE FROM delivery_units WHERE delivery_id = ?;

-- name: InsertDeliveryUnits :exec
INSERT INTO delivery_units (delivery_id, line, product, card, size, barcode, article, planned, remaining)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListDeliveriesOfAccount :many
SELECT * FROM deliveries WHERE account_id = ? ORDER BY number;

-- name: ListAllDeliveries :many
SELECT * FROM deliveries ORDER BY account_id, planned_day, number;

-- name: ListAllDeliveryUnits :many
SELECT delivery_units.* FROM delivery_units JOIN deliveries ON deliveries.id = delivery_units.delivery_id
ORDER BY delivery_units.delivery_id, delivery_units.line;

-- name: ListDeliveryUnitsOfAccount :many
SELECT delivery_units.* FROM delivery_units JOIN deliveries ON deliveries.id = delivery_units.delivery_id
WHERE deliveries.account_id = ?
ORDER BY delivery_units.delivery_id, delivery_units.line;
