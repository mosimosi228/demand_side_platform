-- name: CreateNativeAssetType :one
INSERT INTO native_asset_types (auction_id, code, kind, name)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetNativeAssetType :one
SELECT * FROM native_asset_types
WHERE id = $1;

-- name: ListDefaultNativeAssetTypes :many
SELECT * FROM native_asset_types
WHERE auction_id IS NULL
ORDER BY kind, code;

-- name: ListNativeAssetTypesByAuction :many
SELECT * FROM native_asset_types
WHERE auction_id IS NULL OR auction_id = $1
ORDER BY code, kind;

-- name: UpdateNativeAssetType :one
UPDATE native_asset_types
SET name = $2
WHERE id = $1 AND auction_id IS NOT NULL
RETURNING *;

-- name: DeleteNativeAssetType :execrows
DELETE FROM native_asset_types
WHERE id = $1 AND auction_id IS NOT NULL;
