-- +goose Up
GRANT SELECT ON ledger_reconciliation TO cendekia_console;
CREATE POLICY reconciliation_console ON ledger_reconciliation FOR SELECT TO cendekia_console
    USING ((SELECT tenancy.console_scope()));

-- +goose Down
DROP POLICY reconciliation_console ON ledger_reconciliation;
REVOKE SELECT ON ledger_reconciliation FROM cendekia_console;
