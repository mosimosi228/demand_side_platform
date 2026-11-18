-- name: CreateCampaign :one
INSERT INTO campaigns (
    title, format, status, payment_model, creative_rotation_type, categories
)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetCampaign :one
SELECT * FROM campaigns
WHERE id = $1;

-- name: ListCampaigns :many
SELECT * FROM campaigns
ORDER BY created_at DESC, id DESC
LIMIT $1 OFFSET $2;

-- name: CountCampaigns :one
SELECT count(*) FROM campaigns;

-- name: ListCampaignsByFormat :many
SELECT * FROM campaigns
WHERE format = $1
ORDER BY bit_id ASC;

-- name: UpdateCampaign :one
UPDATE campaigns
SET title = $2,
    format = $3,
    status = $4,
    payment_model = $5,
    creative_rotation_type = $6,
    categories = $7,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteCampaign :execrows
DELETE FROM campaigns WHERE id = $1;
