-- name: UpsertAdvertisingCampaign :exec
INSERT INTO advertising_campaigns (account_id, number, name, kind, read_at) VALUES (?, ?, ?, ?, ?)
ON CONFLICT (account_id, number) DO UPDATE SET name = excluded.name, kind = excluded.kind, read_at = excluded.read_at;

-- name: ListAdvertisingCampaigns :many
SELECT * FROM advertising_campaigns ORDER BY account_id, number;

-- name: DeleteAdvertisingSpendOfSpan :exec
DELETE FROM advertising_spend WHERE account_id = sqlc.arg(account_id) AND role = sqlc.arg(role) AND part = sqlc.arg(part)
    AND day >= sqlc.arg(from_day) AND day <= sqlc.arg(to_day);

-- name: InsertAdvertisingSpend :exec
INSERT INTO advertising_spend (account_id, role, part, source, campaign, day, order_number, product, card, size, barcode, article, amount,
                               bonus, currency, read_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListAdvertisingSpendOfDays :many
SELECT * FROM advertising_spend WHERE day >= sqlc.arg(from_day) AND day <= sqlc.arg(to_day) ORDER BY account_id, day, id;

-- name: UpsertSecondKey :exec
INSERT INTO account_second_keys (account_id, secret_name, shown, last4, state, last_check_at, last_refusal_code, last_refusal_status,
                                 last_refusal_text, saved_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (account_id) DO UPDATE SET secret_name = excluded.secret_name, shown = excluded.shown, last4 = excluded.last4,
    state = excluded.state, last_check_at = excluded.last_check_at, last_refusal_code = excluded.last_refusal_code,
    last_refusal_status = excluded.last_refusal_status, last_refusal_text = excluded.last_refusal_text, saved_at = excluded.saved_at;

-- name: SetSecondKeyCheck :exec
UPDATE account_second_keys SET state = ?, last_check_at = ?, last_refusal_code = ?, last_refusal_status = ?, last_refusal_text = ?
WHERE account_id = ?;

-- name: GetSecondKey :one
SELECT * FROM account_second_keys WHERE account_id = ?;

-- name: ListSecondKeys :many
SELECT * FROM account_second_keys ORDER BY account_id;

-- name: DeleteSecondKey :exec
DELETE FROM account_second_keys WHERE account_id = ?;
