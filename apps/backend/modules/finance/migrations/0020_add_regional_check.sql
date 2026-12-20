-- +goose Up
CREATE TABLE regional_check (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid PRIMARY KEY,
    checked_on date NOT NULL,
    review_by date NOT NULL CHECK (review_by > checked_on),
    region text NOT NULL CHECK (length(trim(region)) BETWEEN 2 AND 100),
    authority text NOT NULL CHECK (length(trim(authority)) BETWEEN 1 AND 200),
    scope text NOT NULL CHECK (scope = 'school_held_voluntary_savings'),
    outcome text NOT NULL CHECK (outcome IN ('no_ban_found','ban_found','unresolved')),
    sources text NOT NULL CHECK (length(trim(sources)) BETWEEN 20 AND 2000),
    evidence_upload_id uuid,
    recorded_by uuid NOT NULL,
    recorded_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    submission_key text NOT NULL,
    UNIQUE (unit_id, submission_key)
);
CREATE INDEX regional_check_history ON regional_check (unit_id, checked_on DESC, id DESC);
CREATE INDEX regional_check_latest ON regional_check (unit_id, recorded_at DESC, id DESC);
CREATE TRIGGER regional_check_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON regional_check
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_entry_change();

ALTER TABLE regional_check ENABLE ROW LEVEL SECURITY;
ALTER TABLE regional_check FORCE ROW LEVEL SECURITY;
CREATE POLICY regional_check_tenant ON regional_check FOR SELECT TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT ON regional_check TO cendekia_app;
GRANT USAGE ON SCHEMA finance TO cendekia_console;
GRANT SELECT, INSERT ON regional_check TO cendekia_console;
CREATE POLICY regional_check_console_read ON regional_check FOR SELECT TO cendekia_console
    USING ((SELECT tenancy.console_scope()));
CREATE POLICY regional_check_console_insert ON regional_check FOR INSERT TO cendekia_console
    WITH CHECK ((SELECT tenancy.console_scope()));
GRANT INSERT ON outbox TO cendekia_console;
CREATE POLICY regional_check_event ON outbox FOR INSERT TO cendekia_console
    WITH CHECK ((SELECT tenancy.console_scope()) AND name = 'finance.regional_check_recorded');

-- +goose StatementBegin
CREATE FUNCTION require_clearance(regency text, posting_day date, today date) RETURNS void
LANGUAGE plpgsql SET search_path = pg_catalog, finance AS $$
BEGIN
    IF NOT EXISTS (
        SELECT FROM (
            SELECT * FROM regional_check WHERE unit_id = tenancy.current_unit()
            ORDER BY recorded_at DESC, id DESC LIMIT 1
        ) latest
        WHERE region = regency AND scope = 'school_held_voluntary_savings'
          AND outcome = 'no_ban_found' AND btrim(authority) <> ''
          AND checked_on <= least(posting_day, today) AND review_by > greatest(posting_day, today)
    ) THEN
        RAISE EXCEPTION 'savings-not-cleared' USING ERRCODE = 'P1801';
    END IF;
END
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION require_clearance(text,date,date) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION require_clearance(text,date,date) TO cendekia_app;

-- +goose Down
DROP FUNCTION require_clearance(text,date,date);
DROP POLICY regional_check_event ON outbox;
REVOKE INSERT ON outbox FROM cendekia_console;
DROP TABLE regional_check;
