-- +goose Up
-- +goose StatementBegin
CREATE TYPE build_status AS ENUM (
    'COMPLETED',
    'SCHEDULED',
    'RUNNING',
    'PENDING',
    'FAILED',
    'STOPPED'
);

CREATE TABLE builds (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    start_date TIMESTAMPTZ,
    end_date TIMESTAMPTZ,
    status build_status NOT NULL,
    error VARCHAR(200),
    configurations VARCHAR(100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "user" VARCHAR(50) NOT NULL,
    "tenant" VARCHAR(50) NOT NULL
);

CREATE TABLE build_transit_feeds (
    build_id INT NOT NULL REFERENCES builds(id) ON DELETE CASCADE,
    transit_feed_id INT NOT NULL REFERENCES transit_feeds(id) ON DELETE CASCADE,
    PRIMARY KEY (build_id, transit_feed_id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS builds;
DROP TABLE IF EXISTS build_transit_feeds;
DROP TYPE IF EXISTS build_status;
-- +goose StatementEnd