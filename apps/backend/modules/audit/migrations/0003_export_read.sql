-- +goose Up
ALTER TABLE read_entry ADD COLUMN export_details jsonb CHECK (export_details IS NULL OR purpose='export');
-- +goose Down
ALTER TABLE read_entry DROP COLUMN export_details;
