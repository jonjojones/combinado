-- +goose Up
-- Product data lives in its own schema. Access logs are never written to it (decision D9).
CREATE SCHEMA app;

-- +goose Down
DROP SCHEMA app;
