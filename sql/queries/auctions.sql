-- name: CreateAuction :one
INSERT INTO auctions (
    title, format, type, status, floor_price, is_fixed_price,
    payment_model, rate_window, rate_limit, categories
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;

-- name: GetAuction :one
SELECT * FROM auctions
WHERE id = $1;

-- name: ListAuctions :many
SELECT * FROM auctions
WHERE (sqlc.arg(title)::text = '' OR COALESCE(title, '') ILIKE '%' || sqlc.arg(title) || '%')
  AND (sqlc.arg(status)::text = '' OR status::text = sqlc.arg(status))
  AND (sqlc.arg(format)::text = '' OR format::text = sqlc.arg(format))
  AND (sqlc.arg(deal_type)::text = '' OR type::text = sqlc.arg(deal_type))
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountAuctions :one
SELECT count(*) FROM auctions
WHERE (sqlc.arg(title)::text = '' OR COALESCE(title, '') ILIKE '%' || sqlc.arg(title) || '%')
  AND (sqlc.arg(status)::text = '' OR status::text = sqlc.arg(status))
  AND (sqlc.arg(format)::text = '' OR format::text = sqlc.arg(format))
  AND (sqlc.arg(deal_type)::text = '' OR type::text = sqlc.arg(deal_type));

-- name: UpdateAuction :one
UPDATE auctions
SET title = $2,
    format = $3,
    type = $4,
    status = $5,
    floor_price = $6,
    is_fixed_price = $7,
    payment_model = $8,
    rate_window = $9,
    rate_limit = $10,
    categories = $11,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteAuction :execrows
DELETE FROM auctions WHERE id = $1;
