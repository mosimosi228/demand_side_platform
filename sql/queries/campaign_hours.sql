-- name: UpsertCampaignHours :exec
INSERT INTO campaign_hours (campaign_id, hours)
VALUES ($1, $2)
ON CONFLICT (campaign_id) DO UPDATE SET hours = EXCLUDED.hours;

-- name: GetCampaignHours :one
SELECT campaign_id, hours
FROM campaign_hours
WHERE campaign_id = $1;

-- name: ListCampaignHours :many
SELECT campaign_id, hours
FROM campaign_hours;

-- name: ListCampaignHoursByOwner :many
SELECT h.campaign_id, h.hours
FROM campaign_hours h
         JOIN campaigns c ON c.id = h.campaign_id
WHERE c.owner_id = $1;
