-- name: GetSetting :one
SELECT key, value, updated_at
FROM settings
WHERE key = ?;

-- name: UpsertSetting :exec
INSERT INTO settings (key, value, updated_at)
VALUES (?, ?, strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
ON CONFLICT (key) DO UPDATE
SET value = excluded.value,
  updated_at = excluded.updated_at
