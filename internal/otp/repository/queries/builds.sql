-- name: CreateBuild :one
INSERT INTO builds (
    name,
    status,
    logs,
    configurations,
    created_at,
    updated_at,
    "user",
    "tenant"
) VALUES (
    $1, $2, $3, $4,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP,
    $5, $6
)
RETURNING id, name, status, logs, configurations, created_at, updated_at, "user", "tenant";

-- name: ListBuilds :many
SELECT id, name, start_date, end_date, status, logs, created_at, updated_at, "user", "tenant"
FROM builds
WHERE "user" = $1
  AND "tenant" = $2
ORDER BY created_at DESC;

-- name: GetBuildById :one
SELECT id, name, start_date, end_date, status, logs, created_at, updated_at, "user", "tenant"
FROM builds
WHERE id = $1
  AND "user" = $2
  AND "tenant" = $3;

-- name: UpdateBuild :one
UPDATE builds
SET
    name = $4,
    status = $5,
    logs = $6,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
  AND "user" = $2
  AND "tenant" = $3
RETURNING id, name, status, logs, created_at, updated_at, "user", "tenant";

-- name: UpdateBuildStatus :exec
UPDATE builds
SET
    status = $4::build_status,
    logs = $5,
    start_date = CASE 
      WHEN $4::build_status = 'RUNNING' THEN CURRENT_TIMESTAMP
      ELSE start_date
    END,
    end_date = CASE 
      WHEN $4::build_status IN ('COMPLETED', 'FAILED') THEN CURRENT_TIMESTAMP
      ELSE end_date
    END,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
  AND "user" = $2
  AND "tenant" = $3;

-- name: DeleteBuild :exec
DELETE FROM builds
WHERE id = $1
  AND "user" = $2
  AND "tenant" = $3;

-- name: LinkBuildToFeed :exec
INSERT INTO build_transit_feeds (build_id, transit_feed_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: GetFeedsForBuild :many
SELECT tf.*
FROM transit_feeds tf
JOIN build_transit_feeds btf ON tf.id = btf.transit_feed_id
WHERE btf.build_id = $1;

-- name: DeleteBuildFeeds :exec
DELETE FROM build_transit_feeds
WHERE build_id = $1;
