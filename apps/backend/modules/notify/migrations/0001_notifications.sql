-- +goose Up
GRANT USAGE ON SCHEMA notify TO cendekia_app, cendekia_relay, cendekia_reconcile;
CREATE TABLE notification (
 id uuid PRIMARY KEY, unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
 recipient_staff_id uuid NOT NULL, template text NOT NULL, template_version int NOT NULL DEFAULT 1,
 title text NOT NULL CHECK(length(title)<=120), body text NOT NULL CHECK(length(body)<=500),
 link_path text CHECK(length(link_path)<=200), source_key text NOT NULL CHECK(length(source_key)<=120),
 read_at timestamptz, created_at timestamptz NOT NULL, version int NOT NULL DEFAULT 1,
 UNIQUE(unit_id,recipient_staff_id,source_key)
);
CREATE INDEX notification_page ON notification(unit_id,recipient_staff_id,created_at DESC,id DESC);
CREATE INDEX notification_unread ON notification(unit_id,recipient_staff_id) WHERE read_at IS NULL;
CREATE TABLE email_delivery (
 id uuid PRIMARY KEY, unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
 recipient_staff_id uuid, address text, address_hash bytea NOT NULL,
 template text NOT NULL, template_version int NOT NULL DEFAULT 1, params jsonb NOT NULL, secret_params jsonb,
 source_key text NOT NULL, status text NOT NULL CHECK(status IN ('queued','rate_limited','sent','delivered','bounced','complained','failed','suppressed','coalesced','no_address')),
 attempts int NOT NULL DEFAULT 0 CHECK(attempts BETWEEN 0 AND 6), next_attempt_at timestamptz,
 provider_message_id text UNIQUE, error_code text, coalesced_into uuid, retry_of uuid,
 queued_at timestamptz NOT NULL, sent_at timestamptz, final_at timestamptz, version int NOT NULL DEFAULT 1,
 retry_actor uuid, retry_key text, UNIQUE(unit_id,retry_actor,retry_key),
 UNIQUE(unit_id,id), FOREIGN KEY(unit_id,coalesced_into) REFERENCES email_delivery(unit_id,id) ON DELETE SET NULL (coalesced_into),
 FOREIGN KEY(unit_id,retry_of) REFERENCES email_delivery(unit_id,id) ON DELETE SET NULL (retry_of)
);
CREATE UNIQUE INDEX delivery_source ON email_delivery(unit_id,address_hash,source_key) WHERE retry_key IS NULL;
CREATE INDEX delivery_page ON email_delivery(unit_id,queued_at DESC,id DESC);
CREATE INDEX delivery_rate ON email_delivery(unit_id,address_hash,queued_at);
CREATE INDEX delivery_due ON email_delivery(next_attempt_at) WHERE status IN ('queued','rate_limited');
CREATE TABLE email_suppression (
 unit_id uuid NOT NULL DEFAULT tenancy.current_unit(), address_hash bytea NOT NULL,
 reason text NOT NULL CHECK(reason IN ('hard_bounce','complaint','soft_bounce')),
 until timestamptz, created_at timestamptz NOT NULL, PRIMARY KEY(unit_id,address_hash)
);
CREATE TABLE inbox (
 unit_id uuid NOT NULL DEFAULT tenancy.current_unit(), event_id uuid NOT NULL,
 handler text NOT NULL, processed_at timestamptz NOT NULL DEFAULT now(), outcome text NOT NULL DEFAULT 'handled',
 PRIMARY KEY(event_id,handler)
);
CREATE TABLE outbox (
 id uuid PRIMARY KEY, name text NOT NULL, unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
 occurred_at timestamptz NOT NULL, payload jsonb NOT NULL, published_at timestamptz
);
CREATE INDEX outbox_unpublished_idx ON outbox(occurred_at) WHERE published_at IS NULL;
ALTER TABLE notification ENABLE ROW LEVEL SECURITY;
ALTER TABLE notification FORCE ROW LEVEL SECURITY;
CREATE POLICY notification_tenant ON notification TO cendekia_app
 USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
 WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
ALTER TABLE email_delivery ENABLE ROW LEVEL SECURITY;
ALTER TABLE email_delivery FORCE ROW LEVEL SECURITY;
CREATE POLICY email_delivery_tenant ON email_delivery TO cendekia_app
 USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
 WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
ALTER TABLE email_suppression ENABLE ROW LEVEL SECURITY;
ALTER TABLE email_suppression FORCE ROW LEVEL SECURITY;
CREATE POLICY email_suppression_tenant ON email_suppression TO cendekia_app
 USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
 WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
ALTER TABLE inbox ENABLE ROW LEVEL SECURITY;
ALTER TABLE inbox FORCE ROW LEVEL SECURITY;
CREATE POLICY inbox_tenant ON inbox TO cendekia_app
 USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
 WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
ALTER TABLE outbox ENABLE ROW LEVEL SECURITY;
ALTER TABLE outbox FORCE ROW LEVEL SECURITY;
CREATE POLICY outbox_tenant ON outbox TO cendekia_app
 USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
 WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT,INSERT,UPDATE,DELETE ON notification,email_delivery,email_suppression TO cendekia_app;
GRANT SELECT,INSERT,UPDATE(outcome) ON inbox TO cendekia_app;
GRANT SELECT,INSERT ON outbox TO cendekia_app;
GRANT SELECT,UPDATE(published_at) ON outbox TO cendekia_relay;
CREATE POLICY outbox_relay ON outbox TO cendekia_relay USING (true) WITH CHECK (true);
-- +goose Down
DROP TABLE outbox, inbox, email_suppression, email_delivery, notification;
