-- +goose Up
CREATE TABLE gate_device (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    label text NOT NULL CHECK (length(label) BETWEEN 1 AND 60),
    kind text NOT NULL CHECK (kind IN ('kiosk','machine')),
    cloud_id text NOT NULL CHECK ((kind = 'machine') = (cloud_id <> '')),
    submission_key text NOT NULL CHECK (length(submission_key) BETWEEN 1 AND 64),
    fingerprint bytea NOT NULL CHECK (octet_length(fingerprint) = 32),
    digest bytea NOT NULL UNIQUE CHECK (octet_length(digest) = 32),
    expires_at timestamptz,
    last_contact timestamptz,
    revoked_at timestamptz,
    created_at timestamptz NOT NULL,
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, submission_key)
);
CREATE INDEX gate_device_recent ON gate_device (unit_id, created_at DESC, id);
CREATE TABLE gate_policy (
    unit_id uuid PRIMARY KEY DEFAULT tenancy.current_unit(),
    late_after text NOT NULL CHECK (late_after ~ '^(([01][0-9]|2[0-3]):[0-5][0-9])?$'),
    share_with_family boolean NOT NULL DEFAULT false,
    version integer NOT NULL CHECK (version > 0)
);
CREATE TABLE gate_tap (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    device_id uuid NOT NULL,
    submission_key text NOT NULL CHECK (length(submission_key) BETWEEN 1 AND 64),
    card_id uuid NOT NULL,
    student_id uuid NOT NULL,
    class_id uuid NOT NULL,
    school_day date NOT NULL,
    local_time text NOT NULL CHECK (length(local_time) BETWEEN 9 AND 10),
    late boolean NOT NULL,
    arrived_at timestamptz NOT NULL,
    UNIQUE (unit_id, device_id, submission_key),
    FOREIGN KEY (unit_id, device_id) REFERENCES gate_device (unit_id, id)
);
CREATE INDEX gate_tap_class ON gate_tap (unit_id, school_day, class_id, student_id, arrived_at);
CREATE INDEX gate_tap_child ON gate_tap (unit_id, student_id, school_day DESC, arrived_at);

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['gate_device','gate_policy','gate_tap'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I TO cendekia_app
            USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant',t);
    END LOOP;
END
$$;
-- +goose StatementEnd
GRANT SELECT, INSERT ON gate_device, gate_policy, gate_tap TO cendekia_app;
GRANT UPDATE (digest, expires_at, last_contact, revoked_at, version) ON gate_device TO cendekia_app;
GRANT UPDATE (late_after, share_with_family, version) ON gate_policy TO cendekia_app;

-- Authenticate before accepting any school scope. The role has no access to the tap log.
-- +goose StatementBegin
DO $$
BEGIN
    CREATE ROLE cendekia_gate NOLOGIN;
EXCEPTION WHEN duplicate_object OR unique_violation THEN NULL;
END
$$;
-- +goose StatementEnd
-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_auth_members WHERE roleid = 'cendekia_gate'::regrole AND member = 'cendekia_app'::regrole) THEN
        GRANT cendekia_gate TO cendekia_app WITH INHERIT FALSE, SET TRUE;
    END IF;
END
$$;
-- +goose StatementEnd
GRANT USAGE ON SCHEMA attendance TO cendekia_gate;
GRANT SELECT (id, unit_id, kind, cloud_id, expires_at, created_at, version) ON gate_device TO cendekia_gate;
CREATE POLICY gate_bearer ON gate_device FOR SELECT TO cendekia_gate
    USING (revoked_at IS NULL AND digest = (SELECT decode(NULLIF(current_setting('app.gate_digest', true), ''), 'hex')));

CREATE POLICY gate_family_policy ON gate_policy FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()));
CREATE POLICY gate_family_tap ON gate_tap FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()));
CREATE FUNCTION family_arrival() RETURNS TABLE (school_day date, local_time text, late boolean)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, pg_temp AS $$
    SELECT t.school_day,t.local_time,t.late FROM attendance.gate_tap t
    WHERE t.unit_id = (SELECT tenancy.family_unit()) AND t.student_id = (SELECT tenancy.family_child())
      AND EXISTS (SELECT FROM attendance.gate_policy p WHERE p.unit_id = t.unit_id AND p.share_with_family)
    ORDER BY t.school_day DESC,t.arrived_at,t.id LIMIT 1
$$;
REVOKE ALL ON FUNCTION family_arrival() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION family_arrival() TO cendekia_family;

-- +goose Down
DROP FUNCTION family_arrival();
DROP TABLE gate_tap, gate_policy, gate_device;
