-- name: CreateNativeCreativeAsset :one
INSERT INTO native_creative_assets (
    creative_id, asset_type_id, kind, position, required,
    text_value, number_value, image_url, image_width, image_height, mime_type, vast_url
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING *;

-- name: GetNativeCreativeAsset :one
SELECT * FROM native_creative_assets
WHERE id = $1;

-- name: ListNativeCreativeAssets :many
SELECT * FROM native_creative_assets
WHERE creative_id = $1
ORDER BY position, id;

-- name: ListAllNativeCreativeAssets :many
SELECT a.id, a.creative_id, a.asset_type_id, a.kind, a.position, a.required,
       a.text_value, a.number_value, a.image_url, a.image_width, a.image_height,
       a.mime_type, a.vast_url, t.code AS asset_code
FROM native_creative_assets a
JOIN native_asset_types t ON t.id = a.asset_type_id
ORDER BY a.creative_id, a.position, a.id;

-- name: UpdateNativeCreativeAsset :one
UPDATE native_creative_assets
SET position = $2,
    required = $3,
    text_value = $4,
    number_value = $5,
    image_url = $6,
    image_width = $7,
    image_height = $8,
    mime_type = $9,
    vast_url = $10,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteNativeCreativeAsset :execrows
DELETE FROM native_creative_assets WHERE id = $1;
