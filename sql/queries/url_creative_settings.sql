-- name: CreateURLCreativeSettings :one
INSERT INTO url_creative_settings (creative_id, redirect_url, tab_behavior)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetURLCreativeSettings :one
SELECT * FROM url_creative_settings
WHERE creative_id = $1;

-- name: ListAllURLCreativeSettings :many
SELECT * FROM url_creative_settings;

-- name: UpdateURLCreativeSettings :one
UPDATE url_creative_settings
SET redirect_url = $2,
    tab_behavior = $3
WHERE creative_id = $1
RETURNING *;

-- name: DeleteURLCreativeSettings :execrows
DELETE FROM url_creative_settings WHERE creative_id = $1;
