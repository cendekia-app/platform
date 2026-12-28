-- +goose Up
GRANT USAGE ON SCHEMA document TO cendekia_reconcile;
GRANT SELECT(id, unit_id, expires_at, status), UPDATE(status) ON document.upload TO cendekia_reconcile;
CREATE POLICY upload_cleanup_read ON document.upload FOR SELECT TO cendekia_reconcile
    USING (status IN ('pending', 'expired') AND expires_at <= statement_timestamp() - interval '24 hours');
CREATE POLICY upload_cleanup_write ON document.upload FOR UPDATE TO cendekia_reconcile
    USING (status='pending' AND expires_at <= statement_timestamp() - interval '24 hours')
    WITH CHECK (status='expired');

-- +goose Down
DROP POLICY upload_cleanup_write ON document.upload;
DROP POLICY upload_cleanup_read ON document.upload;
REVOKE SELECT(id, unit_id, expires_at, status), UPDATE(status) ON document.upload FROM cendekia_reconcile;
REVOKE USAGE ON SCHEMA document FROM cendekia_reconcile;
