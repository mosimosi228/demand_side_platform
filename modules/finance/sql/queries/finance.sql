-- name: GetAccount :one
SELECT user_id, free_micros
FROM finance_accounts
WHERE user_id = $1;

-- name: AddFree :one
INSERT INTO finance_accounts (user_id, free_micros)
VALUES ($1, $2)
ON CONFLICT (user_id) DO UPDATE
SET free_micros = finance_accounts.free_micros + EXCLUDED.free_micros
RETURNING free_micros;

-- name: SubFree :one
UPDATE finance_accounts
SET free_micros = free_micros - $2
WHERE user_id = $1 AND free_micros >= $2
RETURNING free_micros;

-- name: SumLeases :one
SELECT COALESCE(SUM(micros), 0)::bigint AS leased
FROM finance_leases
WHERE user_id = $1 AND expires_at > $2;

-- name: GetLease :one
SELECT id, node, user_id, micros, heartbeat_at, expires_at
FROM finance_leases
WHERE node = $1 AND user_id = $2;

-- name: InsertLease :one
INSERT INTO finance_leases (id, node, user_id, micros, heartbeat_at, expires_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, micros;

-- name: AddLeaseMicros :one
UPDATE finance_leases
SET micros = micros + $3, heartbeat_at = $4, expires_at = $5
WHERE node = $1 AND user_id = $2
RETURNING micros;

-- name: SubLeaseMicros :one
UPDATE finance_leases
SET micros = micros - $3
WHERE node = $1 AND user_id = $2 AND micros >= $3
RETURNING micros;

-- name: DeleteLease :exec
DELETE FROM finance_leases
WHERE node = $1 AND user_id = $2;

-- name: HeartbeatNode :exec
UPDATE finance_leases
SET heartbeat_at = $2, expires_at = $3
WHERE node = $1 AND expires_at > $2;

-- name: ListNodeLeases :many
SELECT id, node, user_id, micros, heartbeat_at, expires_at
FROM finance_leases
WHERE node = $1 AND expires_at > $2;

-- name: DeleteExpiredLeases :many
DELETE FROM finance_leases
WHERE expires_at <= $1
RETURNING id, node, user_id, micros, heartbeat_at, expires_at;

-- name: GetTransactionByKey :one
SELECT id, user_id, node, kind, amount_micros, window_start, idempotency_key, comment, created_at
FROM finance_transactions
WHERE idempotency_key = $1;

-- name: InsertTransaction :one
INSERT INTO finance_transactions (
    id, user_id, node, kind, amount_micros, window_start, idempotency_key, comment
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
)
RETURNING id;

-- name: InsertTransactionCampaign :exec
INSERT INTO finance_transaction_campaigns (transaction_id, campaign_id, amount_micros)
VALUES ($1, $2, $3);

-- name: ListTransactions :many
SELECT id, user_id, node, kind, amount_micros, window_start, idempotency_key, comment, created_at
FROM finance_transactions
WHERE user_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountTransactions :one
SELECT count(*)::bigint AS total
FROM finance_transactions
WHERE user_id = $1;

-- name: ListTransactionCampaigns :many
SELECT transaction_id, campaign_id, amount_micros
FROM finance_transaction_campaigns
WHERE transaction_id = ANY($1::uuid[]);
