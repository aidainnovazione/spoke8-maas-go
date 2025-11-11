-- name: RegisterItinerary :one
INSERT INTO itineraries (
    start,
    "end",
    duration,
    number_of_transfers,
    legs,
    created_at,
    updated_at,
    "user",
    tenant,
    id_dsrm,
    id_trip
) VALUES (
    $1, $2, $3, $4, $5, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, $6, $7, $8, $9
)
RETURNING *;


-- name: GetItinerary :one
SELECT
    id,
    start,
    "end",
    duration,
    number_of_transfers,
    legs,
    created_at,
    updated_at,
    "user",
    tenant,
    id_dsrm,
    id_trip
FROM itineraries
WHERE id = $1 AND "user" = $2 AND tenant = $3;


-- name: ListActiveItineraries :many
SELECT
    id,
    start,
    "end",
    duration,
    number_of_transfers,
    legs,
    created_at,
    updated_at,
    "user",
    tenant,
    id_dsrm,
    id_trip
FROM itineraries
WHERE "user" = $1 AND tenant = $2
AND "end" + ($5 * INTERVAL '1 minute') >= CURRENT_TIMESTAMP
ORDER BY created_at DESC
LIMIT $3 OFFSET $4;

-- name: ListHistoryItineraries :many
SELECT
    id,
    start,
    "end",
    duration,
    number_of_transfers,
    legs,
    created_at,
    updated_at,
    "user",
    tenant,
    id_dsrm,
    id_trip
FROM itineraries
WHERE "user" = $1
  AND tenant = $2
  AND "end" >= $3
  AND "end" < (
  CASE
    WHEN EXTRACT(MONTH FROM now()) = EXTRACT(MONTH FROM $3)
     AND EXTRACT(YEAR FROM now()) = EXTRACT(YEAR FROM $3)
    THEN now()
    ELSE date_trunc('month', $3) + interval '1 month'
  END
)
ORDER BY created_at DESC
LIMIT $4 OFFSET $5;

-- name: UpdateItinerary :one
UPDATE itineraries
SET
    start = $2,
    "end" = $3,
    duration = $4,
    number_of_transfers = $5,
    legs = $6,
    updated_at = CURRENT_TIMESTAMP,
    id_dsrm = $9,
    id_trip = $10
WHERE id = $1 AND "user" = $7 AND tenant = $8
RETURNING *;

-- name: DeleteItinerary :one
DELETE FROM itineraries
WHERE id = $1 AND "user" = $2 AND tenant = $3
RETURNING *;

-- name: GetItineraryByDSRM :one
SELECT * FROM itineraries
WHERE id_dsrm = $1 AND id_trip = $2;
