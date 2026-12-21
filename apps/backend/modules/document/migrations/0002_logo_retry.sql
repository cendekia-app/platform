-- +goose Up
ALTER TABLE document.upload ADD COLUMN retry_digest bytea;
CREATE UNIQUE INDEX upload_retry ON document.upload(unit_id, created_by, purpose, retry_digest);

-- +goose Down
ALTER TABLE document.upload DROP COLUMN retry_digest;
