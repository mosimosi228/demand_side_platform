-- name: CreateNativeCreativeSettings :one
INSERT INTO native_creative_settings (creative_id, native_version, link_url, clicktrackers)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetNativeCreativeSettings :one
SELECT * FROM native_creative_settings
WHERE creative_id = $1;

-- name: ListAllNativeCreativeSettings :many
SELECT * FROM native_creative_settings;

-- name: UpdateNativeCreativeSettings :one
UPDATE native_creative_settings
SET native_version = $2,
    link_url = $3,
    clicktrackers = $4
WHERE creative_id = $1
RETURNING *;

-- name: DeleteNativeCreativeSettings :execrows
DELETE FROM native_creative_settings WHERE creative_id = $1;
