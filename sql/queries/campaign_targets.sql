-- name: CreateCampaignTarget :one
INSERT INTO campaign_targets (campaign_id, dimension, target_flag, is_exclude)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetCampaignTarget :one
SELECT * FROM campaign_targets
WHERE campaign_id = $1 AND dimension = $2 AND target_flag = $3;

-- name: ListCampaignTargetsByCampaign :many
SELECT * FROM campaign_targets
WHERE campaign_id = $1
ORDER BY dimension, target_flag;

-- name: ListCampaignTargets :many
SELECT ct.campaign_id, ct.dimension, ct.target_flag, ct.is_exclude, ct.created_at,
       c.bit_id, c.format
FROM campaign_targets ct
JOIN campaigns c ON c.id = ct.campaign_id
ORDER BY c.format, ct.dimension, ct.target_flag, c.bit_id;

-- name: DeleteCampaignTarget :execrows
DELETE FROM campaign_targets
WHERE campaign_id = $1 AND dimension = $2 AND target_flag = $3;
