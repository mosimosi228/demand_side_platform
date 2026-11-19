-- name: CreateSource :one
INSERT INTO sources (source_id, name)
VALUES ($1, $2)
ON CONFLICT (source_id) DO UPDATE
    SET source_id = sources.source_id
RETURNING *;

-- name: SetSourceStatus :one
UPDATE sources
SET status     = $2,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: GetSourceBySourceID :one
SELECT * FROM sources
WHERE source_id = $1;

-- name: ListSources :many
SELECT * FROM sources
ORDER BY name, source_id;
