-- +goose Up
-- The worker's relay (kernel/event.Relay) claims unpublished events of every unit and marks them published.
GRANT USAGE ON SCHEMA finance TO cendekia_relay;
GRANT SELECT, UPDATE (published_at) ON outbox TO cendekia_relay;
CREATE POLICY outbox_relay ON outbox TO cendekia_relay USING (true) WITH CHECK (true);

-- +goose Down
DROP POLICY outbox_relay ON outbox;
REVOKE SELECT, UPDATE (published_at) ON outbox FROM cendekia_relay;
REVOKE USAGE ON SCHEMA finance FROM cendekia_relay;
