-- name: CreateUserToken :one
INSERT INTO user_token (
    "user", tenant, token, platform, created_at
) VALUES (
    $1, $2, $3, $4, now()
)
ON CONFLICT ("user", tenant, token)
DO UPDATE
SET platform = excluded.platform,
    created_at = now()
RETURNING *;

-- name: ListUserTokens :many
SELECT *
FROM user_token
WHERE "user" = $1
  AND tenant = $2
ORDER BY created_at DESC
LIMIT $3;

-- name: DeleteAllUserTokens :exec
DELETE FROM user_token
WHERE "user" = $1
  AND tenant = $2;

-- name: DeleteUserToken :exec
DELETE FROM user_token
WHERE "user" = $1
  AND tenant = $2
  AND token = $3;