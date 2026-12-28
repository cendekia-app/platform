-- +goose Up
ALTER TABLE profit ADD COLUMN version integer NOT NULL DEFAULT 1;
GRANT UPDATE (version) ON profit TO cendekia_app;

-- +goose Down
ALTER TABLE profit DROP COLUMN version;
