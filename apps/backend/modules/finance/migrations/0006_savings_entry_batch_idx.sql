-- +goose Up
-- Speeds up RecordDeposit idempotency body checks (prev_match) by batch_id.
CREATE INDEX savings_entry_batch_idx ON savings_entry (batch_id);

-- +goose Down
DROP INDEX savings_entry_batch_idx;
