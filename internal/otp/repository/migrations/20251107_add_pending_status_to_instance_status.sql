-- +goose Up
-- +goose StatementBegin
ALTER TYPE instance_status ADD VALUE IF NOT EXISTS 'PENDING';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- +goose StatementEnd