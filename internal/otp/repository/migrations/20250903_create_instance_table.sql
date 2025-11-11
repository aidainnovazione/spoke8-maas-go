-- +goose Up
-- +goose StatementBegin
CREATE TYPE instance_status AS ENUM (
    'RUNNING',
    'OFF',
    'FAILED'
);

CREATE TABLE instance (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    status instance_status NOT NULL,
    error VARCHAR(200),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "user" VARCHAR(50) NOT NULL,
    "tenant" VARCHAR(50) NOT NULL
);

CREATE TABLE instance_build (
    instance_id INT NOT NULL REFERENCES instance(id) ON DELETE CASCADE,
    build_id INT NOT NULL REFERENCES builds(id) ON DELETE CASCADE,
    PRIMARY KEY (instance_id, build_id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS instance;
DROP TABLE IF EXISTS instance_build;
DROP TYPE IF EXISTS instance_status;
-- +goose StatementEnd