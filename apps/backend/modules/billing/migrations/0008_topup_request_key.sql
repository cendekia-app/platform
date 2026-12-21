-- +goose Up
-- A retried request carries the same key, so a lost response never queues a second transfer.
ALTER TABLE topup_request ADD COLUMN request_key text CHECK (length(request_key) BETWEEN 1 AND 64);
CREATE UNIQUE INDEX topup_request_key ON topup_request (unit_id, requested_by, request_key);
GRANT INSERT (request_key) ON topup_request TO cendekia_app;

-- An adjustment's source reference is derived from its key.
CREATE UNIQUE INDEX credit_entry_adjustment ON credit_entry (source_ref) WHERE kind = 'adjustment' AND source = 'console.adjustment';

-- +goose Down
DROP INDEX credit_entry_adjustment;
DROP INDEX topup_request_key;
ALTER TABLE topup_request DROP COLUMN request_key;
