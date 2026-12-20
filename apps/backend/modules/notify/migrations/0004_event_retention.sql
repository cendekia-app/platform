-- +goose Up
-- Existing plaintext links must be reissued. Do not accept an unsealed fallback.
UPDATE email_delivery SET secret_params=NULL, status='failed', error_code='link_expired',
 final_at=now(), next_attempt_at=NULL, version=version+1
 WHERE secret_params IS NOT NULL AND NOT (secret_params ? 'v1');
GRANT SELECT, DELETE ON inbox, outbox TO cendekia_reconcile;
CREATE POLICY inbox_purge ON inbox TO cendekia_reconcile USING (unit_id = (SELECT tenancy.current_unit()));
CREATE POLICY outbox_purge ON outbox TO cendekia_reconcile USING (unit_id = (SELECT tenancy.current_unit()));
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION retention_units() RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = notify, pg_temp SET row_security = off AS $$
SELECT unit_id FROM notify.notification UNION SELECT unit_id FROM notify.email_delivery UNION SELECT unit_id FROM notify.email_suppression
UNION SELECT unit_id FROM notify.inbox UNION SELECT unit_id FROM notify.outbox
$$;
-- +goose StatementEnd

-- +goose Down
DROP POLICY inbox_purge ON inbox;
DROP POLICY outbox_purge ON outbox;
REVOKE SELECT, DELETE ON inbox, outbox FROM cendekia_reconcile;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION retention_units() RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = notify, pg_temp SET row_security = off AS $$
SELECT unit_id FROM notify.notification UNION SELECT unit_id FROM notify.email_delivery UNION SELECT unit_id FROM notify.email_suppression
$$;
-- +goose StatementEnd
