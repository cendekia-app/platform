-- +goose Up
-- Return only the scopes with pending work. The worker still claims each delivery under RLS.
-- +goose StatementBegin
CREATE FUNCTION due_units() RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = notify, pg_temp SET row_security = off AS $$
SELECT DISTINCT unit_id FROM notify.email_delivery WHERE status IN ('queued','rate_limited') AND next_attempt_at <= now()
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION due_units() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION due_units() TO cendekia_relay;
-- +goose StatementBegin
CREATE FUNCTION retention_units() RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = notify, pg_temp SET row_security = off AS $$
SELECT unit_id FROM notify.notification UNION SELECT unit_id FROM notify.email_delivery UNION SELECT unit_id FROM notify.email_suppression
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION retention_units() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION retention_units() TO cendekia_reconcile;
GRANT SELECT, DELETE ON notification, email_delivery, email_suppression TO cendekia_reconcile;
GRANT UPDATE(address, secret_params) ON email_delivery TO cendekia_reconcile;
CREATE POLICY notification_purge ON notification TO cendekia_reconcile USING (unit_id = (SELECT tenancy.current_unit()));
CREATE POLICY delivery_purge ON email_delivery TO cendekia_reconcile USING (unit_id = (SELECT tenancy.current_unit()));
CREATE POLICY suppression_purge ON email_suppression TO cendekia_reconcile USING (unit_id = (SELECT tenancy.current_unit()));
-- +goose Down
DROP POLICY notification_purge ON notification;
DROP POLICY delivery_purge ON email_delivery;
DROP POLICY suppression_purge ON email_suppression;
REVOKE UPDATE(address, secret_params) ON email_delivery FROM cendekia_reconcile;
REVOKE SELECT, DELETE ON notification, email_delivery, email_suppression FROM cendekia_reconcile;
DROP FUNCTION retention_units();
DROP FUNCTION due_units();
