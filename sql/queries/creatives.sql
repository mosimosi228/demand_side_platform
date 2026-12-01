-- name: CreateCreative :one
INSERT INTO campaigns_creatives (
    campaign_id, status, weight, start_at, end_at, target_url, adomain, name, positions
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: GetCreative :one
SELECT * FROM campaigns_creatives
WHERE id = $1;

-- name: ListCreativesByCampaign :many
SELECT * FROM campaigns_creatives
WHERE campaign_id = $1
ORDER BY created_at DESC, id DESC
LIMIT $2 OFFSET $3;

-- name: ListAllCreatives :many
SELECT * FROM campaigns_creatives
ORDER BY campaign_id, id;

-- name: CountCreativesByCampaign :one
SELECT count(*) FROM campaigns_creatives
WHERE campaign_id = $1;

-- name: UpdateCreative :one
UPDATE campaigns_creatives
SET status = $2,
    weight = $3,
    start_at = $4,
    end_at = $5,
    target_url = $6,
    adomain = $7,
    name = $8,
    positions = $9,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteCreative :execrows
DELETE FROM campaigns_creatives WHERE id = $1;

-- name: ListCtrCreativeIDs :many
SELECT c.id
FROM campaigns_creatives c
JOIN campaigns camp ON camp.id = c.campaign_id
WHERE camp.creative_rotation_type = 'ctr_based'
ORDER BY c.id;

-- name: SetCreativeCTR :execrows
UPDATE campaigns_creatives AS c
SET ctr = v.ctr
FROM (
    SELECT unnest(sqlc.arg(ids)::uuid[]) AS id,
           unnest(sqlc.arg(ctrs)::float8[]) AS ctr
) AS v
WHERE c.id = v.id
  AND EXISTS (
      SELECT 1
      FROM campaigns camp
      WHERE camp.id = c.campaign_id
        AND camp.creative_rotation_type = 'ctr_based'
  )
  AND abs(c.ctr - v.ctr) > 0.000000000001;
