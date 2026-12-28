-- +goose Up
-- A paused bill run can take a fresh preview for the pupils it has not billed yet, which changes how many chunks remain
-- (spec 0019, FR-008).
GRANT UPDATE (preview_id, total_chunks) ON fee_bill_run TO cendekia_app;

-- +goose Down
REVOKE UPDATE (preview_id, total_chunks) ON fee_bill_run FROM cendekia_app;
