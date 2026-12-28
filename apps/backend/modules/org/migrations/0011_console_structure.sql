-- +goose Up
-- Console staff change the organisation tree (spec 0004 FR-001 to FR-007, FR-027). A unit's level is not updatable
-- (BR-004), so the grant leaves it out.
ALTER TABLE foundation ADD COLUMN version integer NOT NULL DEFAULT 1 CHECK (version > 0);
ALTER TABLE institution ADD COLUMN version integer NOT NULL DEFAULT 1 CHECK (version > 0);
GRANT UPDATE (name, version) ON foundation, institution TO cendekia_console;
GRANT UPDATE (institution_id, name, npsn, nsm, version) ON unit TO cendekia_console;

CREATE POLICY outbox_console_insert ON outbox FOR INSERT TO cendekia_console
    WITH CHECK ((SELECT tenancy.console_scope()));
GRANT INSERT ON outbox TO cendekia_console;

-- Every official number a unit has held, with the register check behind it.
CREATE TABLE unit_identifier_history (
    id                 uuid PRIMARY KEY,
    unit_id            uuid NOT NULL DEFAULT tenancy.current_unit() REFERENCES unit (id),
    namespace          text NOT NULL CHECK (namespace IN ('npsn', 'nsm')),
    previous_value     text,
    current_value      text,
    reviewed_unit_type text NOT NULL CHECK (length(reviewed_unit_type) BETWEEN 1 AND 40),
    checked_on         date NOT NULL,
    actor              uuid NOT NULL,
    evidence_ref       uuid NOT NULL,
    recorded_at        timestamptz NOT NULL DEFAULT now(),
    CHECK (previous_value IS DISTINCT FROM current_value),
    CHECK (namespace <> 'npsn' OR ((previous_value IS NULL OR previous_value ~ '^[0-9A-Z]{8}$')
        AND (current_value IS NULL OR current_value ~ '^[0-9A-Z]{8}$'))),
    CHECK (namespace <> 'nsm' OR ((previous_value IS NULL OR previous_value ~ '^[0-9]{12}$')
        AND (current_value IS NULL OR current_value ~ '^[0-9]{12}$')))
);
CREATE INDEX unit_identifier_history_lookup
    ON unit_identifier_history (unit_id, namespace, recorded_at DESC, id DESC);
ALTER TABLE unit_identifier_history ENABLE ROW LEVEL SECURITY;
ALTER TABLE unit_identifier_history FORCE ROW LEVEL SECURITY;
CREATE POLICY unit_identifier_history_console ON unit_identifier_history TO cendekia_console
    USING ((SELECT tenancy.console_scope())) WITH CHECK ((SELECT tenancy.console_scope()));
GRANT SELECT, INSERT ON unit_identifier_history TO cendekia_console;

-- +goose StatementBegin
CREATE FUNCTION unit_identifier_history_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'unit identifier history is append-only' USING ERRCODE = 'insufficient_privilege';
END
$$;
-- +goose StatementEnd
CREATE TRIGGER unit_identifier_history_append_only BEFORE UPDATE OR DELETE ON unit_identifier_history
    FOR EACH ROW EXECUTE FUNCTION unit_identifier_history_append_only();
CREATE TRIGGER unit_identifier_history_no_truncate BEFORE TRUNCATE ON unit_identifier_history
    FOR EACH STATEMENT EXECUTE FUNCTION unit_identifier_history_append_only();

-- Answers to console creates, so a retry returns the first one. Kept 7 days.
CREATE TABLE console_idempotency (
    actor        uuid NOT NULL,
    key          text NOT NULL CHECK (key ~ '^[A-Za-z0-9_-]{1,64}$'),
    request_hash bytea NOT NULL CHECK (octet_length(request_hash) = 32),
    response     jsonb NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (actor, key)
);
CREATE INDEX console_idempotency_created_idx ON console_idempotency (created_at);
ALTER TABLE console_idempotency ENABLE ROW LEVEL SECURITY;
ALTER TABLE console_idempotency FORCE ROW LEVEL SECURITY;
CREATE POLICY console_idempotency_console ON console_idempotency TO cendekia_console
    USING ((SELECT tenancy.console_scope())) WITH CHECK ((SELECT tenancy.console_scope()));
GRANT SELECT, INSERT, DELETE ON console_idempotency TO cendekia_console;

-- +goose Down
DROP TABLE console_idempotency;
DROP TABLE unit_identifier_history;
DROP FUNCTION unit_identifier_history_append_only();
REVOKE INSERT ON outbox FROM cendekia_console;
DROP POLICY outbox_console_insert ON outbox;
REVOKE UPDATE (institution_id, name, npsn, nsm, version) ON unit FROM cendekia_console;
REVOKE UPDATE (name, version) ON foundation, institution FROM cendekia_console;
ALTER TABLE institution DROP COLUMN version;
ALTER TABLE foundation DROP COLUMN version;
