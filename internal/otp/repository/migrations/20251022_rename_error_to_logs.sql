-- +goose Up
-- +goose StatementBegin
ALTER TABLE builds
    RENAME COLUMN error TO logs;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE builds
    RENAME COLUMN logs TO error;
-- +goose StatementEnd
