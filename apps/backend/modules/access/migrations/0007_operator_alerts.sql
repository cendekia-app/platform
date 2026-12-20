-- +goose Up
GRANT USAGE ON SCHEMA access TO cendekia_relay;
CREATE TABLE outbox (
    id uuid PRIMARY KEY,
    name text NOT NULL,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    occurred_at timestamptz NOT NULL,
    payload jsonb NOT NULL,
    published_at timestamptz
);
CREATE INDEX outbox_unpublished_idx ON outbox (occurred_at) WHERE published_at IS NULL;
ALTER TABLE outbox ENABLE ROW LEVEL SECURITY;
ALTER TABLE outbox FORCE ROW LEVEL SECURITY;
CREATE POLICY outbox_tenant ON outbox TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON outbox TO cendekia_app;
CREATE POLICY outbox_relay ON outbox TO cendekia_relay USING (true) WITH CHECK (true);
GRANT SELECT, UPDATE (published_at) ON outbox TO cendekia_relay;

-- +goose Down
DROP TABLE outbox;
REVOKE USAGE ON SCHEMA access FROM cendekia_relay;
