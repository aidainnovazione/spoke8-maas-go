-- +goose Up
-- +goose StatementBegin
ALTER TABLE builds
ALTER COLUMN error TYPE TEXT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE builds
ALTER COLUMN error TYPE VARCHAR(200);
-- +goose StatementEnd
