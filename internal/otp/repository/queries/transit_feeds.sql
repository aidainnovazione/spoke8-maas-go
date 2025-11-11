-- name: CreateTransitFeed :one
INSERT INTO transit_feeds (
    feedId, 
    snapshotURL, 
    type, 
    region, 
    created_at, 
    updated_at,
    "user",
    tenant
) VALUES (
    $1, $2, $3, $4, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, $5, $6
)
RETURNING id, feedId, snapshotURL, type, region, created_at, updated_at, user, tenant;

-- name: CreateMultiTransitFeeds :many
INSERT INTO transit_feeds (
    feedId,
    snapshotURL,
    type,
    region,
    created_at,
    updated_at,
    "user",
    tenant
)
SELECT
    unnest(sqlc.arg(feed_ids)::text[]),
    unnest(sqlc.arg(snapshot_urls)::text[]),
    unnest(sqlc.arg(types)::text[]),
    unnest(sqlc.arg(regions)::text[]),
    unnest(sqlc.arg(created_ats)::timestamptz[]),
    unnest(sqlc.arg(updated)::timestamptz[]),
    unnest(sqlc.arg(users)::text[]),
    unnest(sqlc.arg(tenants)::text[])
RETURNING id, feedId, snapshotURL, type, region, created_at, updated_at, "user", tenant;

-- name: ListTransitFeeds :many
SELECT id, feedId, snapshotURL, type, region, created_at, updated_at, "user", tenant
FROM transit_feeds
WHERE "user" = $1 AND tenant = $2;

-- name: GetTransitFeedById :one
SELECT id, feedId, snapshotURL, type, region, created_at, updated_at, "user", tenant
FROM transit_feeds
WHERE id = $1 AND "user" = $2 AND tenant = $3;

-- name: UpdateTransitFeed :one
UPDATE transit_feeds
SET feedId = $2,
    snapshotURL = $3,
    type = $4,
    region = $5,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND "user" = $6 AND tenant = $7
RETURNING *;

-- name: DeleteTransitFeed :exec
DELETE FROM transit_feeds
WHERE id = $1 AND "user" = $2 AND tenant = $3;
