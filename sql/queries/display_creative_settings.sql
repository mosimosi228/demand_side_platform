-- name: CreateDisplayCreativeSettings :one
INSERT INTO display_creative_settings (
    creative_id, width, height, image_url, mime_type, alt_text,
    iframe_url, redirect_url, pixels
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: GetDisplayCreativeSettings :one
SELECT * FROM display_creative_settings
WHERE creative_id = $1;

-- name: ListAllDisplayCreativeSettings :many
SELECT * FROM display_creative_settings;

-- name: UpdateDisplayCreativeSettings :one
UPDATE display_creative_settings
SET width = $2,
    height = $3,
    image_url = $4,
    mime_type = $5,
    alt_text = $6,
    iframe_url = $7,
    redirect_url = $8,
    pixels = $9
WHERE creative_id = $1
RETURNING *;

-- name: DeleteDisplayCreativeSettings :execrows
DELETE FROM display_creative_settings WHERE creative_id = $1;
