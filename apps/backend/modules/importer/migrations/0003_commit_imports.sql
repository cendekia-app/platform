-- +goose Up
ALTER TABLE job ADD COLUMN request_key text, ADD COLUMN request_hash text, ADD COLUMN accepted_version integer;
CREATE UNIQUE INDEX commit_request ON job(unit_id,subject,request_key) WHERE request_key IS NOT NULL;
CREATE TABLE import_key (
 id uuid PRIMARY KEY, unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
 import_id uuid NOT NULL, kind text NOT NULL, key_digest bytea NOT NULL CHECK(octet_length(key_digest)=32),
 source text NOT NULL, recorded boolean NOT NULL, excluded_code text, created_at timestamptz NOT NULL DEFAULT now(),
 FOREIGN KEY(unit_id,import_id) REFERENCES import(unit_id,id));
CREATE INDEX import_key_lookup ON import_key(unit_id,kind,key_digest);
ALTER TABLE import_key ENABLE ROW LEVEL SECURITY;
ALTER TABLE import_key FORCE ROW LEVEL SECURITY;
CREATE POLICY import_key_tenant ON import_key USING (unit_id=tenancy.current_unit() OR unit_id=ANY(tenancy.readable_units()))
 WITH CHECK(unit_id=tenancy.current_unit());
GRANT SELECT, INSERT ON import_key TO cendekia_app;
CREATE TABLE outbox (
    id           uuid PRIMARY KEY,
    name         text NOT NULL,
    unit_id      uuid NOT NULL,
    occurred_at  timestamptz NOT NULL,
    payload      jsonb NOT NULL,
    published_at timestamptz
);
CREATE INDEX outbox_unpublished_idx ON outbox (occurred_at) WHERE published_at IS NULL;
ALTER TABLE outbox ENABLE ROW LEVEL SECURITY;
ALTER TABLE outbox FORCE ROW LEVEL SECURITY;
CREATE POLICY outbox_tenant ON outbox
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
-- The worker's outbox relay reads and marks every unit's events (kernel/event.Relay).
GRANT USAGE ON SCHEMA importer TO cendekia_relay;
GRANT SELECT, UPDATE (published_at) ON outbox TO cendekia_relay;
CREATE POLICY outbox_relay ON outbox TO cendekia_relay USING (true) WITH CHECK (true);
GRANT SELECT, INSERT ON outbox TO cendekia_app;
CREATE TABLE outbox_failure (
    event_id        uuid        NOT NULL,
    handler         text        NOT NULL,
    event_name      text        NOT NULL,
    unit_id         uuid        NOT NULL,
    attempts        integer     NOT NULL CHECK (attempts > 0),
    error_class     text        NOT NULL,
    first_failed_at timestamptz NOT NULL DEFAULT now(),
    last_failed_at  timestamptz NOT NULL DEFAULT now(),
    next_attempt_at timestamptz NOT NULL DEFAULT now(),
    dead_at         timestamptz,
    PRIMARY KEY (event_id, handler)
);
CREATE INDEX outbox_failure_dead_idx ON outbox_failure (dead_at) WHERE dead_at IS NOT NULL;

-- Only the relay reaches this table, across units like the outbox itself; the application role has no grant.
ALTER TABLE outbox_failure ENABLE ROW LEVEL SECURITY;
ALTER TABLE outbox_failure FORCE ROW LEVEL SECURITY;
CREATE POLICY outbox_failure_relay ON outbox_failure TO cendekia_relay USING (true) WITH CHECK (true);
GRANT SELECT, INSERT, UPDATE, DELETE ON outbox_failure TO cendekia_relay;

-- +goose Down
DROP TABLE outbox_failure, outbox, import_key;
DROP INDEX commit_request;
ALTER TABLE job DROP COLUMN request_key, DROP COLUMN request_hash, DROP COLUMN accepted_version;
