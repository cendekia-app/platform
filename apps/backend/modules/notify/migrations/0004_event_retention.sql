-- +goose Up
-- Existing plaintext links must be reissued. Do not accept an unsealed fallback.
UPDATE email_delivery SET secret_params=NULL, status='failed', error_code='link_expired',
 final_at=now(), next_attempt_at=NULL, version=version+1
 WHERE secret_params IS NOT NULL AND NOT (secret_params ? 'v1');
-- The reconcile login cannot inspect events or delete pending work.
-- +goose StatementBegin
CREATE FUNCTION purge_events(as_of timestamptz) RETURNS void LANGUAGE sql SECURITY DEFINER STRICT
SET search_path = pg_catalog, pg_temp SET row_security = off AS $$
DELETE FROM notify.inbox WHERE unit_id = (SELECT tenancy.current_unit())
 AND processed_at < least(as_of, now()) - interval '4320 hours';
DELETE FROM notify.outbox WHERE unit_id = (SELECT tenancy.current_unit())
 AND published_at < least(as_of, now()) - interval '4320 hours';
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION purge_events(timestamptz) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION purge_events(timestamptz) TO cendekia_reconcile;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION retention_units() RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = notify, pg_temp SET row_security = off AS $$
SELECT unit_id FROM notify.notification UNION SELECT unit_id FROM notify.email_delivery UNION SELECT unit_id FROM notify.email_suppression
UNION SELECT unit_id FROM notify.inbox UNION SELECT unit_id FROM notify.outbox
$$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION purge_events(timestamptz);
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION retention_units() RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = notify, pg_temp SET row_security = off AS $$
SELECT unit_id FROM notify.notification UNION SELECT unit_id FROM notify.email_delivery UNION SELECT unit_id FROM notify.email_suppression
$$;
-- +goose StatementEnd
