-- +goose Up
-- An edited book or a renewed loan cannot tell us what a librarian first asked for.
-- Leave older rows and imported titles unverified.
ALTER TABLE book ADD COLUMN request_digest bytea CHECK (octet_length(request_digest) = 32);
ALTER TABLE loan ADD COLUMN request_digest bytea CHECK (octet_length(request_digest) = 32);

-- +goose Down
ALTER TABLE loan DROP COLUMN request_digest;
ALTER TABLE book DROP COLUMN request_digest;
