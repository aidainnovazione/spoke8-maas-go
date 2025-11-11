-- +goose Up
-- +goose StatementBegin
CREATE TABLE transit_feeds (
    id SERIAL PRIMARY KEY,
    feedId VARCHAR(50) NOT NULL,
    snapshotURL TEXT NOT NULL,
    type VARCHAR(50) NOT NULL,
    region VARCHAR(50) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "user" VARCHAR(50) NOT NULL,
    tenant VARCHAR(50) NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS transit_feeds;
-- +goose StatementEnd