-- +goose Up
-- +goose StatementBegin
CREATE TABLE user_token (
    token TEXT NOT NULL,
    platform TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT now(),
    "user" VARCHAR(50) NOT NULL,
    tenant VARCHAR(50) NOT NULL,
    PRIMARY KEY ("user", tenant, token)
)
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS user_token;
-- +goose StatementEnd