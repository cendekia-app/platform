-- +goose Up
-- The reconcile job reads the ledger and appends run rows, one unit scope per transaction (spec 0011).
GRANT USAGE ON SCHEMA finance TO cendekia_reconcile;
GRANT SELECT ON ledger_account, ledger_journal, ledger_posting TO cendekia_reconcile;
GRANT SELECT, INSERT ON ledger_reconciliation TO cendekia_reconcile;

-- ledger_reconcile_units lists the units that have ledger accounts, which the tenancy policy would hide from a job
-- with no scope yet. row_security is off inside it, so if its owner cannot bypass row-level security the call fails
-- loudly instead of returning no units and a night with nothing checked.
-- +goose StatementBegin
CREATE FUNCTION ledger_reconcile_units() RETURNS SETOF uuid
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path = finance, pg_temp
    SET row_security = off
    AS $$ SELECT DISTINCT unit_id FROM finance.ledger_account ORDER BY unit_id $$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION ledger_reconcile_units() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION ledger_reconcile_units() TO cendekia_reconcile;

-- +goose Down
DROP FUNCTION ledger_reconcile_units();
REVOKE SELECT, INSERT ON ledger_reconciliation FROM cendekia_reconcile;
REVOKE SELECT ON ledger_account, ledger_journal, ledger_posting FROM cendekia_reconcile;
REVOKE USAGE ON SCHEMA finance FROM cendekia_reconcile;
