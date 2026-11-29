-- name: InsertJournalEntry :exec
INSERT INTO request_journal (
    at, account_id, marketplace, method, path, status, outcome, error_code, error_text, duration_ms, job
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListJournalEntries :many
SELECT j.*, COALESCE(a.name, '') AS account_name
FROM request_journal j
LEFT JOIN marketplace_accounts a ON a.id = j.account_id
WHERE (sqlc.narg(account_id) IS NULL OR j.account_id = sqlc.narg(account_id))
  AND (sqlc.narg(outcome) IS NULL OR j.outcome = sqlc.narg(outcome))
  AND (sqlc.narg(target) IS NULL OR j.marketplace = sqlc.narg(target))
  -- The rows of the connection to a fulfilment centre, left out while it is switched off: the requests to its place, and the
  -- exchange's own requests to a marketplace (its jobs are named exchange.* and external_api.*).
  AND (sqlc.narg(connection_place) IS NULL OR (
      j.marketplace <> sqlc.narg(connection_place) AND j.job NOT GLOB 'exchange.*' AND j.job NOT GLOB 'external_api.*'))
  AND (sqlc.narg(at_from) IS NULL OR j.at >= sqlc.narg(at_from))
  AND (sqlc.narg(at_before) IS NULL OR j.at < sqlc.narg(at_before))
ORDER BY j.at DESC, j.id DESC
LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);

-- name: CountJournalEntries :one
SELECT count(*) FROM request_journal j
WHERE (sqlc.narg(account_id) IS NULL OR j.account_id = sqlc.narg(account_id))
  AND (sqlc.narg(outcome) IS NULL OR j.outcome = sqlc.narg(outcome))
  AND (sqlc.narg(target) IS NULL OR j.marketplace = sqlc.narg(target))
  -- The rows of the connection to a fulfilment centre, left out while it is switched off: the requests to its place, and the
  -- exchange's own requests to a marketplace (its jobs are named exchange.* and external_api.*).
  AND (sqlc.narg(connection_place) IS NULL OR (
      j.marketplace <> sqlc.narg(connection_place) AND j.job NOT GLOB 'exchange.*' AND j.job NOT GLOB 'external_api.*'))
  AND (sqlc.narg(at_from) IS NULL OR j.at >= sqlc.narg(at_from))
  AND (sqlc.narg(at_before) IS NULL OR j.at < sqlc.narg(at_before));

-- name: DeleteJournalBefore :execrows
DELETE FROM request_journal WHERE at < ?;
