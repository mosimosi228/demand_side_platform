-- name: CreateCampaign :one
INSERT INTO campaigns (
    title, format, status, payment_model, creative_rotation_type, categories, owner_id, cpm
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: ListCampaignIDs :many
SELECT id FROM campaigns
WHERE sqlc.narg(owner_id)::uuid IS NULL OR owner_id = sqlc.narg(owner_id);

-- name: GetCampaign :one
SELECT * FROM campaigns
WHERE id = $1;

-- name: GetCampaignByOwner :one
SELECT * FROM campaigns
WHERE id = $1
  AND owner_id = $2;

-- name: ListCampaigns :many
SELECT * FROM campaigns
WHERE (sqlc.narg(owner_id)::uuid IS NULL OR owner_id = sqlc.narg(owner_id))
  AND (sqlc.arg(title)::text = '' OR COALESCE(title, '') ILIKE '%' || sqlc.arg(title) || '%')
  AND (sqlc.arg(status)::text = '' OR status::text = sqlc.arg(status))
  AND (sqlc.arg(format)::text = '' OR format::text = sqlc.arg(format))
  AND (
    sqlc.narg(auction_id)::uuid IS NULL
    OR EXISTS (
      SELECT 1 FROM campaigns_auctions
      WHERE campaigns_auctions.campaign_id = campaigns.id
        AND campaigns_auctions.auction_id = sqlc.narg(auction_id)
    )
  )
ORDER BY
  CASE WHEN sqlc.arg(sort_dir)::text = 'asc' THEN created_at END ASC,
  CASE WHEN sqlc.arg(sort_dir)::text <> 'asc' THEN created_at END DESC,
  id DESC
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountCampaigns :one
SELECT count(*) FROM campaigns
WHERE (sqlc.narg(owner_id)::uuid IS NULL OR owner_id = sqlc.narg(owner_id))
  AND (sqlc.arg(title)::text = '' OR COALESCE(title, '') ILIKE '%' || sqlc.arg(title) || '%')
  AND (sqlc.arg(status)::text = '' OR status::text = sqlc.arg(status))
  AND (sqlc.arg(format)::text = '' OR format::text = sqlc.arg(format))
  AND (
    sqlc.narg(auction_id)::uuid IS NULL
    OR EXISTS (
      SELECT 1 FROM campaigns_auctions
      WHERE campaigns_auctions.campaign_id = campaigns.id
        AND campaigns_auctions.auction_id = sqlc.narg(auction_id)
    )
  );

-- name: ListCampaignsByFormat :many
SELECT * FROM campaigns
WHERE format = $1
ORDER BY bit_id ASC;

-- name: ListAllCampaigns :many
SELECT * FROM campaigns
ORDER BY bit_id ASC;

-- name: UpdateCampaign :one
UPDATE campaigns
SET title = $2,
    format = $3,
    status = $4,
    payment_model = $5,
    creative_rotation_type = $6,
    categories = $7,
    cpm = $9,
    updated_at = NOW()
WHERE id = $1
  AND owner_id = $8
RETURNING *;

-- name: UpdateCampaignAny :one
UPDATE campaigns
SET title = $2,
    format = $3,
    status = $4,
    payment_model = $5,
    creative_rotation_type = $6,
    categories = $7,
    owner_id = $8,
    cpm = $9,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteCampaign :execrows
DELETE FROM campaigns
WHERE id = $1
  AND (sqlc.narg(owner_id)::uuid IS NULL OR owner_id = sqlc.narg(owner_id));

-- name: ListOwnerCampaignStamps :many
SELECT id, created_at FROM campaigns
WHERE owner_id = $1
ORDER BY created_at ASC, id ASC;
