-- name: GetUserSettings :one
SELECT user_id, timezone
FROM user_settings
WHERE user_id = $1;

-- name: UpsertUserSettings :one
INSERT INTO user_settings (user_id, timezone)
VALUES ($1, $2)
ON CONFLICT (user_id) DO UPDATE SET timezone = EXCLUDED.timezone
RETURNING user_id, timezone;

-- name: ListUserSettings :many
SELECT user_id, timezone
FROM user_settings;
