-- +goose Up
ALTER TABLE job ADD COLUMN accepted_preview jsonb;
-- +goose Down
ALTER TABLE job DROP COLUMN accepted_preview;
