-- name: CreateNotification :one
INSERT INTO notification (
    "user", tenant, title, body, data, is_read, created_at
) VALUES (
    $1, $2, $3, $4, $5, $6, now()
)
RETURNING *;

-- name: GetNotification :one
SELECT
    *
FROM notification
WHERE id = $1
  AND "user" = $2
  AND tenant = $3;

-- name: ListNotifications :many
SELECT *
FROM notification
WHERE "user" = $1
  AND tenant = $2
ORDER BY created_at DESC
LIMIT $3 OFFSET $4;

-- name: MarkNotificationRead :exec
UPDATE notification
SET is_read = true
WHERE id = $1 
  AND "user" = $2
  AND tenant = $3;

-- name: DeleteNotification :exec
DELETE FROM notification
WHERE id = $1
  AND "user" = $2
  AND tenant = $3;