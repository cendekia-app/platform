-- +goose Up
-- Finance activation requires regional clearance, even before the first ledger
-- account. Export cleanup must also reach units after their entitlement lapses.
-- +goose StatementBegin
CREATE FUNCTION report_sweep_units() RETURNS SETOF uuid
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path = finance, pg_temp
    SET row_security = off
    AS $$
        SELECT unit_id FROM finance.ledger_account
        UNION
        SELECT unit_id FROM finance.regional_check WHERE outcome = 'no_ban_found'
        UNION
        SELECT unit_id FROM finance.report_export WHERE delivery IS NOT NULL OR status = 'running'
        ORDER BY unit_id
    $$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION report_sweep_units() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION report_sweep_units() TO cendekia_relay;

-- +goose Down
DROP FUNCTION report_sweep_units();
