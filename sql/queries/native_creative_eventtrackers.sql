-- name: CreateNativeCreativeEventtracker :one
INSERT INTO native_creative_eventtrackers (creative_id, event, method, url)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetNativeCreativeEventtracker :one
SELECT * FROM native_creative_eventtrackers
WHERE id = $1;

-- name: ListNativeCreativeEventtrackers :many
SELECT * FROM native_creative_eventtrackers
WHERE creative_id = $1
ORDER BY event, method, url;

-- name: ListAllNativeCreativeEventtrackers :many
SELECT * FROM native_creative_eventtrackers
ORDER BY creative_id, event, method, url;

-- name: DeleteNativeCreativeEventtracker :execrows
DELETE FROM native_creative_eventtrackers WHERE id = $1;
