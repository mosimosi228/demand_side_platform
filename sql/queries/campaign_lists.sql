-- name: ListCampaignLists :many
SELECT campaigns.bit_id, campaign_lists.kind, campaign_lists.type, campaign_lists.value
FROM campaign_lists
JOIN campaigns ON campaigns.id = campaign_lists.campaign_id
ORDER BY campaigns.bit_id, campaign_lists.kind, campaign_lists.type, campaign_lists.value;

-- name: ListCampaignListsByCampaign :many
SELECT campaign_id, kind, type, value
FROM campaign_lists
WHERE campaign_id = $1
ORDER BY kind, type, value;

-- name: CreateCampaignList :one
INSERT INTO campaign_lists (campaign_id, kind, type, value)
VALUES ($1, $2, $3, $4)
RETURNING campaign_id, kind, type, value;

-- name: DeleteCampaignList :execrows
DELETE FROM campaign_lists
WHERE campaign_id = $1 AND kind = $2 AND type = $3 AND value = $4;

-- name: DeleteCampaignListsByTypeValue :exec
DELETE FROM campaign_lists
WHERE type = $1 AND value = $2;
