-- name: CreateVideoCreativeSettings :one
INSERT INTO video_creative_settings (
    creative_id, vast_url, mime_types, duration, width, height,
    skip_after, redirect_url, is_vpaid, pixels,
    placement, linearity, start_delay, pod_seq
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
RETURNING *;

-- name: GetVideoCreativeSettings :one
SELECT * FROM video_creative_settings
WHERE creative_id = $1;

-- name: ListAllVideoCreativeSettings :many
SELECT * FROM video_creative_settings;

-- name: UpdateVideoCreativeSettings :one
UPDATE video_creative_settings
SET vast_url = $2,
    mime_types = $3,
    duration = $4,
    width = $5,
    height = $6,
    skip_after = $7,
    redirect_url = $8,
    is_vpaid = $9,
    pixels = $10,
    placement = $11,
    linearity = $12,
    start_delay = $13,
    pod_seq = $14
WHERE creative_id = $1
RETURNING *;

-- name: DeleteVideoCreativeSettings :execrows
DELETE FROM video_creative_settings WHERE creative_id = $1;
