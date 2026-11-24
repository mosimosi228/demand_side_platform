-- name: CreateCampaignLimit :one
INSERT INTO campaign_limits (campaign_id, limit_type, limit_value)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetCampaignLimit :one
SELECT * FROM campaign_limits
WHERE id = $1;

-- name: ListCampaignLimits :many
SELECT * FROM campaign_limits
WHERE campaign_id = $1
ORDER BY limit_type;

-- name: ListAllCampaignLimits :many
SELECT * FROM campaign_limits
ORDER BY campaign_id, limit_type;

-- name: UpdateCampaignLimit :one
UPDATE campaign_limits
SET limit_value = $2,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteCampaignLimit :execrows
DELETE FROM campaign_limits WHERE id = $1;
