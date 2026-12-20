-- +goose Up
-- SELECT FOR SHARE needs UPDATE privileges. Keep those off the reconcile
-- login and expose only the lock for the transaction's current unit.
-- +goose StatementBegin
CREATE FUNCTION ledger_reconcile_lock_period() RETURNS void
    LANGUAGE sql SECURITY DEFINER
    SET search_path = pg_catalog, pg_temp
    AS $$
    SELECT 1 FROM finance.ledger_period WHERE unit_id = tenancy.current_unit() FOR SHARE;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION ledger_reconcile_lock_period() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION ledger_reconcile_lock_period() TO cendekia_reconcile;

-- +goose Down
DROP FUNCTION ledger_reconcile_lock_period();
