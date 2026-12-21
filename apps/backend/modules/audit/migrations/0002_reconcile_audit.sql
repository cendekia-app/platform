-- +goose Up
-- The nightly job appends lifecycle transitions through the same scoped chain.
GRANT USAGE ON SCHEMA audit TO cendekia_reconcile;
GRANT EXECUTE ON FUNCTION append_entry(uuid,text,text,text,inet,text,text,text,uuid,jsonb,text) TO cendekia_reconcile;

-- +goose Down
REVOKE EXECUTE ON FUNCTION append_entry(uuid,text,text,text,inet,text,text,text,uuid,jsonb,text) FROM cendekia_reconcile;
REVOKE USAGE ON SCHEMA audit FROM cendekia_reconcile;
