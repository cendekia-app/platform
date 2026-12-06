-- +goose Up
-- unit_id comes from the transaction's scope (db.InTenantBatch), so a query never passes it and can never pass the
-- wrong one. Without a writing scope the default is NULL and the NOT NULL constraint refuses the row.
ALTER TABLE savings_account ALTER COLUMN unit_id SET DEFAULT tenancy.current_unit();
ALTER TABLE savings_entry ALTER COLUMN unit_id SET DEFAULT tenancy.current_unit();
ALTER TABLE idempotency ALTER COLUMN unit_id SET DEFAULT tenancy.current_unit();
ALTER TABLE outbox ALTER COLUMN unit_id SET DEFAULT tenancy.current_unit();

-- +goose Down
ALTER TABLE outbox ALTER COLUMN unit_id DROP DEFAULT;
ALTER TABLE idempotency ALTER COLUMN unit_id DROP DEFAULT;
ALTER TABLE savings_entry ALTER COLUMN unit_id DROP DEFAULT;
ALTER TABLE savings_account ALTER COLUMN unit_id DROP DEFAULT;
