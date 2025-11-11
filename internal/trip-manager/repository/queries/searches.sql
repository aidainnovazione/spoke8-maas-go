-- name: CreateSearch :one
INSERT INTO searches (
  origin_location_id, origin_lat, origin_lon, origin_display_name,
  destination_location_id, destination_lat, destination_lon, destination_display_name,
  trip_type, date, time, mode, searched_at, "user", tenant
) VALUES (
  $1, $2, $3, $4,
  $5, $6, $7, $8,
  $9, $10, $11, $12, now(), $13, $14
)
RETURNING *;

-- name: LastSearches :many
SELECT *
FROM searches
WHERE "user" = $1
 AND tenant = $2
ORDER BY searched_at DESC
LIMIT $3 OFFSET $4;
