-- +goose Up
-- +goose StatementBegin
CREATE TABLE searches (
    id SERIAL PRIMARY KEY,
    origin_location_id TEXT NOT NULL,
    origin_lat DOUBLE PRECISION NOT NULL,
    origin_lon DOUBLE PRECISION NOT NULL,
    origin_display_name TEXT NOT NULL,
    destination_location_id TEXT NOT NULL,
    destination_lat DOUBLE PRECISION NOT NULL,
    destination_lon DOUBLE PRECISION NOT NULL,
    destination_display_name TEXT NOT NULL,
    trip_type TEXT NOT NULL,
    date TIMESTAMP NOT NULL,
    time TIMESTAMP NOT NULL,
    mode TEXT[] NOT NULL,
    searched_at TIMESTAMP NOT NULL DEFAULT now(),
    "user" VARCHAR(100) NOT NULL,
    tenant VARCHAR(100) NOT NULL
)
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS searches;
-- +goose StatementEnd
