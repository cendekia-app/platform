-- +goose Up
CREATE TABLE gate_record (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid NOT NULL,
    version integer NOT NULL CHECK (version IN (1,2)),
    entry_day date NOT NULL,
    actor_id uuid NOT NULL,
    action text NOT NULL,
    request_key bytea,
    digest bytea,
    retry_until timestamptz NOT NULL,
    snapshot jsonb NOT NULL,
    authority_id uuid,
    visitor_name text,
    expires_at timestamptz NOT NULL,
    PRIMARY KEY (unit_id,id,version),
    UNIQUE (unit_id,request_key),
    CHECK (visitor_name IS NULL OR version=1)
);
CREATE INDEX gate_day ON gate_record (unit_id,entry_day);
CREATE INDEX gate_retry ON gate_record (retry_until) WHERE request_key IS NOT NULL;
CREATE INDEX gate_expiry ON gate_record (expires_at) WHERE visitor_name IS NOT NULL;

ALTER TABLE gate_record ENABLE ROW LEVEL SECURITY;
ALTER TABLE gate_record FORCE ROW LEVEL SECURITY;
CREATE POLICY gate_record_tenant ON gate_record
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT USAGE ON SCHEMA security TO cendekia_app,cendekia_relay;
GRANT SELECT, INSERT, UPDATE(visitor_name, request_key, digest) ON gate_record TO cendekia_app;

-- The worker discovers due units only. Erasure runs with normal tenant checks.
CREATE POLICY gate_due_owner ON gate_record FOR SELECT TO CURRENT_USER USING (true);
-- +goose StatementBegin
CREATE FUNCTION due_gate_units() RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER
  SET search_path = pg_catalog, pg_temp AS $$
    SELECT DISTINCT unit_id FROM security.gate_record WHERE (visitor_name IS NOT NULL AND expires_at<=now()) OR (request_key IS NOT NULL AND retry_until<=now())
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION due_gate_units() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION due_gate_units() TO cendekia_relay;

-- +goose Down
DROP FUNCTION due_gate_units();
DROP TABLE gate_record;
REVOKE USAGE ON SCHEMA security FROM cendekia_app,cendekia_relay;
