-- +goose Up
ALTER TABLE official_appointment
 ADD COLUMN identifier_evidence_ref uuid,
 ADD COLUMN request_digest bytea,
 ADD COLUMN submission_digest bytea,
 ADD CONSTRAINT official_evidence CHECK (identifier_kind NOT IN ('nip','nuptk') OR identifier_evidence_ref IS NOT NULL) NOT VALID;
CREATE UNIQUE INDEX appointment_submission ON official_appointment(unit_id,submission_digest);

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
GRANT USAGE ON SCHEMA org TO cendekia_relay;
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
DROP TABLE outbox_failure;
DROP TABLE outbox;
DROP INDEX appointment_submission;
ALTER TABLE official_appointment DROP COLUMN submission_digest, DROP COLUMN request_digest, DROP COLUMN identifier_evidence_ref;
