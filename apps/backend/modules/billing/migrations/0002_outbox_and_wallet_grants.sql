-- +goose Up
-- Transactional outbox for billing events (billing.credit_topped_up, billing.credit_low)
-- and column grants needed for wallet alert updates and clock-controlled timestamps.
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
CREATE POLICY outbox_tenant ON outbox TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE POLICY outbox_console ON outbox TO cendekia_console
    USING ((SELECT tenancy.console_scope()))
    WITH CHECK ((SELECT tenancy.console_scope()));
CREATE POLICY outbox_relay ON outbox TO cendekia_relay
    USING (true) WITH CHECK (true);

GRANT USAGE ON SCHEMA billing TO cendekia_relay;
GRANT SELECT, INSERT ON outbox TO cendekia_app, cendekia_console;
GRANT SELECT, UPDATE (published_at) ON outbox TO cendekia_relay;

-- Allow console to bump credit_wallet.version on If-Match alert updates (balance/reserved remain trigger-only, BR-002).
GRANT UPDATE (version) ON credit_wallet TO cendekia_console;

-- Allow tenant spending paths to flip low_alerted once per crossing (FR-020; balance/reserved remain trigger-only, BR-002).
CREATE POLICY wallet_alert ON credit_wallet FOR UPDATE TO cendekia_app
    USING (foundation_id = (SELECT tenancy.current_foundation()))
    WITH CHECK (foundation_id = (SELECT tenancy.current_foundation()));
GRANT UPDATE (low_alerted) ON credit_wallet TO cendekia_app;

-- Allow tenant top-up request creation to pass requested_at from the injected clock.
GRANT INSERT (requested_at) ON topup_request TO cendekia_app;

-- +goose Down
REVOKE INSERT (requested_at) ON topup_request FROM cendekia_app;
REVOKE UPDATE (low_alerted) ON credit_wallet FROM cendekia_app;
DROP POLICY wallet_alert ON credit_wallet;
REVOKE UPDATE (version) ON credit_wallet FROM cendekia_console;
REVOKE SELECT, UPDATE (published_at) ON outbox FROM cendekia_relay;
REVOKE SELECT, INSERT ON outbox FROM cendekia_app, cendekia_console;
REVOKE USAGE ON SCHEMA billing FROM cendekia_relay;
DROP TABLE outbox;
