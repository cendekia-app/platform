-- +goose Up
-- Policy changes (spec 0010 FR-001..FR-011, BR-001): never edited beyond their decision, never deleted.
CREATE TABLE policy_change (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    key            text NOT NULL CHECK (length(key) BETWEEN 1 AND 80),
    value          jsonb NOT NULL CHECK (jsonb_typeof(value) = 'object'),
    previous_value jsonb CHECK (previous_value IS NULL OR jsonb_typeof(previous_value) = 'object'),
    effective_from date NOT NULL,
    status         text NOT NULL CHECK (status IN ('proposed', 'approved', 'rejected', 'withdrawn', 'superseded')),
    reason         text NOT NULL CHECK (length(reason) BETWEEN 3 AND 500),
    proposed_by    text NOT NULL CHECK (length(proposed_by) BETWEEN 1 AND 100),
    created_at     timestamptz NOT NULL DEFAULT now(),
    decided_by     text CHECK (length(decided_by) BETWEEN 1 AND 100),
    decided_at     timestamptz,
    decision_note  text CHECK (length(decision_note) BETWEEN 3 AND 500),
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    CHECK ((decided_by IS NULL) = (decided_at IS NULL))
);
CREATE UNIQUE INDEX policy_one_proposed ON policy_change (unit_id, key) WHERE status = 'proposed';
CREATE UNIQUE INDEX policy_one_effective ON policy_change (unit_id, key, effective_from DESC) WHERE status = 'approved';
CREATE INDEX policy_change_listing ON policy_change (unit_id, created_at DESC, id);

CREATE TABLE idempotency (
    unit_id      uuid NOT NULL DEFAULT tenancy.current_unit(),
    key          text NOT NULL,
    request_hash bytea NOT NULL,
    response     jsonb NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (unit_id, key)
);

CREATE TABLE outbox (
    id           uuid PRIMARY KEY,
    unit_id      uuid NOT NULL DEFAULT tenancy.current_unit(),
    name         text NOT NULL,
    occurred_at  timestamptz NOT NULL,
    payload      jsonb NOT NULL,
    published_at timestamptz
);
CREATE INDEX outbox_unpublished_idx ON outbox (occurred_at) WHERE published_at IS NULL;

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

ALTER TABLE policy_change ENABLE ROW LEVEL SECURITY;
ALTER TABLE policy_change FORCE ROW LEVEL SECURITY;
CREATE POLICY policy_change_tenant ON policy_change
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
ALTER TABLE idempotency ENABLE ROW LEVEL SECURITY;
ALTER TABLE idempotency FORCE ROW LEVEL SECURITY;
CREATE POLICY idempotency_tenant ON idempotency
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
ALTER TABLE outbox ENABLE ROW LEVEL SECURITY;
ALTER TABLE outbox FORCE ROW LEVEL SECURITY;
CREATE POLICY outbox_tenant ON outbox
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE POLICY outbox_relay ON outbox TO cendekia_relay USING (true) WITH CHECK (true);
ALTER TABLE outbox_failure ENABLE ROW LEVEL SECURITY;
ALTER TABLE outbox_failure FORCE ROW LEVEL SECURITY;
CREATE POLICY outbox_failure_relay ON outbox_failure TO cendekia_relay USING (true) WITH CHECK (true);

GRANT SELECT, INSERT ON policy_change, idempotency, outbox TO cendekia_app;
GRANT UPDATE (request_hash, response, created_at) ON idempotency TO cendekia_app;
GRANT UPDATE (status, decided_by, decided_at, decision_note, version) ON policy_change TO cendekia_app;
GRANT USAGE ON SCHEMA setting TO cendekia_relay;
GRANT SELECT, UPDATE (published_at) ON outbox TO cendekia_relay;
GRANT SELECT, INSERT, UPDATE, DELETE ON outbox_failure TO cendekia_relay;

-- +goose Down
DROP TABLE outbox_failure;
DROP TABLE outbox;
DROP TABLE idempotency;
DROP TABLE policy_change;
REVOKE USAGE ON SCHEMA setting FROM cendekia_relay;
