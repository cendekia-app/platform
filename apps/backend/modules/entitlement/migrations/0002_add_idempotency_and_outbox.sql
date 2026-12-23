-- +goose Up
-- Console idempotency replay table (7-day retention) and transactional outbox
-- for entitlement.module_activated and entitlement.module_lapsed (spec 0006).
CREATE TABLE idempotency (
    subject      uuid NOT NULL,
    key          text NOT NULL CHECK (key ~ '^[A-Za-z0-9_-]{1,64}$'),
    request_hash bytea NOT NULL CHECK (octet_length(request_hash) = 32),
    response     jsonb NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (subject, key)
);
CREATE INDEX entitlement_idempotency_created_idx ON idempotency (created_at);

CREATE TABLE outbox (
    id           uuid PRIMARY KEY,
    name         text NOT NULL,
    unit_id      uuid NOT NULL,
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

ALTER TABLE idempotency ENABLE ROW LEVEL SECURITY;
ALTER TABLE idempotency FORCE ROW LEVEL SECURITY;
ALTER TABLE outbox ENABLE ROW LEVEL SECURITY;
ALTER TABLE outbox FORCE ROW LEVEL SECURITY;
ALTER TABLE outbox_failure ENABLE ROW LEVEL SECURITY;
ALTER TABLE outbox_failure FORCE ROW LEVEL SECURITY;

CREATE POLICY idempotency_console ON idempotency TO cendekia_console
    USING ((SELECT tenancy.console_scope()))
    WITH CHECK ((SELECT tenancy.console_scope()));

CREATE POLICY outbox_tenant_read ON outbox FOR SELECT TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit()));
CREATE POLICY outbox_tenant_insert ON outbox FOR INSERT TO cendekia_app
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE POLICY outbox_console_insert ON outbox FOR INSERT TO cendekia_console
    WITH CHECK ((SELECT tenancy.console_scope()));
CREATE POLICY outbox_relay ON outbox TO cendekia_relay
    USING (true) WITH CHECK (true);

CREATE POLICY outbox_failure_relay ON outbox_failure TO cendekia_relay
    USING (true) WITH CHECK (true);

GRANT USAGE ON SCHEMA entitlement TO cendekia_relay;
GRANT SELECT, INSERT, DELETE ON idempotency TO cendekia_console;
GRANT SELECT, INSERT ON outbox TO cendekia_app;
GRANT INSERT ON outbox TO cendekia_console;
GRANT SELECT, UPDATE (published_at) ON outbox TO cendekia_relay;
GRANT SELECT, INSERT, UPDATE, DELETE ON outbox_failure TO cendekia_relay;

-- +goose Down
DROP TABLE outbox_failure;
DROP TABLE outbox;
DROP TABLE idempotency;
REVOKE USAGE ON SCHEMA entitlement FROM cendekia_relay;
