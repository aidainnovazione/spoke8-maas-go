-- name: CreateInstance :one
INSERT INTO instance (
    name,
    status,
    created_at,
    updated_at,
    "user",
    "tenant"
) VALUES (
    $1, $2,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP,
    $3, $4
)
RETURNING id, name, status, created_at, updated_at, "user", "tenant";

-- name: GetInstance :one
SELECT id, name, status, error, created_at, updated_at, "user", "tenant"
FROM instance
WHERE id = $1
  AND "user" = $2
  AND "tenant" = $3;

-- name: ListInstances :many
SELECT id, name, status, error, created_at, updated_at, "user", "tenant"
FROM instance
WHERE "user" = $1
  AND "tenant" = $2
ORDER BY created_at DESC;

-- name: UpdateInstanceStatus :one
UPDATE instance
SET status = $2,
    error = $3,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
  AND "user" = $4
  AND "tenant" = $5
RETURNING *;

-- name: DeleteInstance :exec
DELETE FROM instance
WHERE id = $1
  AND "user" = $2
  AND "tenant" = $3;

-- name: LinkInstanceToBuild :exec
INSERT INTO instance_build (instance_id, build_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: GetBuildForInstance :one
SELECT b.*
FROM builds b
JOIN instance_build ib ON b.id = ib.build_id
WHERE ib.instance_id = $1;

-- name: DeleteInstanceBuild :exec
DELETE FROM instance_build
WHERE instance_id = $1;