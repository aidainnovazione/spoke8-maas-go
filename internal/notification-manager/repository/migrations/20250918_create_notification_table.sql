-- +goose Up
-- +goose StatementBegin
CREATE TABLE notification (
    id BIGSERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    body TEXT NOT NULL,
    data JSONB,
    is_read BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT now(),
    "user" VARCHAR(50) NOT NULL,
    tenant VARCHAR(50) NOT NULL
)
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS notification;
-- +goose StatementEnd