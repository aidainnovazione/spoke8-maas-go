-- +goose Up
-- +goose StatementBegin
CREATE TABLE itineraries (
    id SERIAL PRIMARY KEY,
    start TIMESTAMPTZ  NOT NULL,
    "end" TIMESTAMPTZ  NOT NULL,
    duration INT NOT NULL,
    number_of_transfers INT NOT NULL,
    legs JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "user" VARCHAR(100) NOT NULL,
    tenant VARCHAR(100) NOT NULL,
    id_dsrm VARCHAR(100) NOT NULL,
    id_trip VARCHAR(100) NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS itineraries;
-- +goose StatementEnd