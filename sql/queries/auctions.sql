-- name: CreateAuction :one
INSERT INTO auctions (
    title, format, type, status, floor_price, is_fixed_price,
    payment_model, rate_window, rate_limit, categories, is_private, external_id
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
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
  AND (
    sqlc.arg(see_all)::boolean
    OR NOT is_private
    OR EXISTS (
      SELECT 1 FROM auction_users
      WHERE auction_users.auction_id = auctions.id
        AND auction_users.user_id = sqlc.arg(viewer_id)
    )
  )
ORDER BY
  CASE WHEN sqlc.arg(sort_dir)::text = 'asc' THEN created_at END ASC,
  CASE WHEN sqlc.arg(sort_dir)::text <> 'asc' THEN created_at END DESC,
  id DESC
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountAuctions :one
SELECT count(*) FROM auctions
WHERE (sqlc.arg(title)::text = '' OR COALESCE(title, '') ILIKE '%' || sqlc.arg(title) || '%')
  AND (sqlc.arg(status)::text = '' OR status::text = sqlc.arg(status))
  AND (sqlc.arg(format)::text = '' OR format::text = sqlc.arg(format))
  AND (sqlc.arg(deal_type)::text = '' OR type::text = sqlc.arg(deal_type))
  AND (
    sqlc.arg(see_all)::boolean
    OR NOT is_private
    OR EXISTS (
      SELECT 1 FROM auction_users
      WHERE auction_users.auction_id = auctions.id
        AND auction_users.user_id = sqlc.arg(viewer_id)
    )
  );

-- name: ListAttachableAuctions :many
SELECT * FROM auctions
WHERE (
    EXISTS (
      SELECT 1 FROM campaigns_auctions
      WHERE campaigns_auctions.campaign_id = sqlc.arg(campaign_id)
        AND campaigns_auctions.auction_id = auctions.id
    )
    OR (
      format = sqlc.arg(format)
      AND payment_model = sqlc.arg(payment_model)
      AND (
        NOT is_private
        OR (
          sqlc.narg(owner_id)::uuid IS NOT NULL
          AND EXISTS (
            SELECT 1 FROM auction_users
            WHERE auction_users.auction_id = auctions.id
              AND auction_users.user_id = sqlc.narg(owner_id)
          )
        )
      )
    )
  )
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountAttachableAuctions :one
SELECT count(*) FROM auctions
WHERE (
    EXISTS (
      SELECT 1 FROM campaigns_auctions
      WHERE campaigns_auctions.campaign_id = sqlc.arg(campaign_id)
        AND campaigns_auctions.auction_id = auctions.id
    )
    OR (
      format = sqlc.arg(format)
      AND payment_model = sqlc.arg(payment_model)
      AND (
        NOT is_private
        OR (
          sqlc.narg(owner_id)::uuid IS NOT NULL
          AND EXISTS (
            SELECT 1 FROM auction_users
            WHERE auction_users.auction_id = auctions.id
              AND auction_users.user_id = sqlc.narg(owner_id)
          )
        )
      )
    )
  );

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
    is_private = $12,
    external_id = $13,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteAuction :execrows
DELETE FROM auctions WHERE id = $1;

-- name: ListPrivateAuctionIDsByCampaign :many
SELECT auctions.id FROM auctions
INNER JOIN campaigns_auctions ON campaigns_auctions.auction_id = auctions.id
WHERE campaigns_auctions.campaign_id = $1
  AND auctions.is_private;

-- name: ListAuctionStamps :many
SELECT id, created_at FROM auctions
ORDER BY created_at ASC, id ASC;
