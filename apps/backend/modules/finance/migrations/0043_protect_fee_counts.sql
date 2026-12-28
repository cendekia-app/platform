-- +goose Up
-- A count covers the cash offered, even if the desk takes more while the count is in progress.
ALTER TABLE fee_handover
    ADD COLUMN through_posting_id uuid,
    ADD COLUMN reviewed_by uuid[] NOT NULL DEFAULT '{}',
    ADD FOREIGN KEY (custody_account_id, through_posting_id) REFERENCES ledger_posting(account_id, id);
CREATE INDEX fee_handover_boundary ON fee_handover (custody_account_id, through_posting_id);
GRANT UPDATE (reviewed_by) ON fee_handover TO cendekia_app;

-- +goose Down
DROP INDEX fee_handover_boundary;
ALTER TABLE fee_handover DROP COLUMN reviewed_by, DROP COLUMN through_posting_id;
