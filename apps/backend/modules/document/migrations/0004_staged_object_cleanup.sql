-- +goose Up
CREATE TABLE document.staged_object (
    id uuid PRIMARY KEY,
    upload_id uuid NOT NULL REFERENCES document.upload(id),
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    purpose text NOT NULL CHECK (purpose IN ('unit_logo','importer' || '.import','privacy' || '.consent_form','finance' || '.regional_check','billing' || '.activation_evidence')),
    object_key text NOT NULL,
    content_sha256 bytea NOT NULL CHECK (octet_length(content_sha256) = 32),
    state text NOT NULL DEFAULT 'staging' CHECK (state IN ('staging', 'committed', 'deleted', 'superseded')),
    created_at timestamptz NOT NULL DEFAULT now(),
    committed_at timestamptz,
    resolved_at timestamptz,
    CHECK (object_key = 'units/' || unit_id::text || '/' || purpose || '/' || upload_id::text),
    CHECK ((state = 'committed') = (committed_at IS NOT NULL)),
    CHECK ((state IN ('deleted', 'superseded')) = (resolved_at IS NOT NULL))
);
CREATE INDEX staged_object_cleanup ON document.staged_object(created_at, id) WHERE state = 'staging';
CREATE INDEX staged_object_key ON document.staged_object(object_key, state);
CREATE INDEX staged_object_upload ON document.staged_object(upload_id);

ALTER TABLE document.staged_object ENABLE ROW LEVEL SECURITY;
ALTER TABLE document.staged_object FORCE ROW LEVEL SECURITY;

CREATE POLICY staged_object_unit ON document.staged_object TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit()) AND purpose NOT IN ('finance' || '.regional_check','billing' || '.activation_evidence'))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()) AND purpose NOT IN ('finance' || '.regional_check','billing' || '.activation_evidence'));
CREATE POLICY staged_object_console ON document.staged_object TO cendekia_console
    USING ((SELECT tenancy.console_scope()) AND purpose IN ('finance' || '.regional_check','billing' || '.activation_evidence'))
    WITH CHECK ((SELECT tenancy.console_scope()) AND purpose IN ('finance' || '.regional_check','billing' || '.activation_evidence'));
CREATE POLICY staged_object_commit ON document.staged_object AS RESTRICTIVE FOR UPDATE TO cendekia_app, cendekia_console
    USING (state = 'staging') WITH CHECK (state = 'committed');

CREATE POLICY staged_object_cleanup_read ON document.staged_object FOR SELECT TO cendekia_reconcile
    USING (state IN ('staging', 'committed', 'deleted', 'superseded'));
CREATE POLICY staged_object_cleanup_write ON document.staged_object FOR UPDATE TO cendekia_reconcile
    USING (state = 'staging') WITH CHECK (state IN ('deleted', 'superseded'));

CREATE POLICY upload_staged_read ON document.upload FOR SELECT TO cendekia_reconcile
    USING (EXISTS (SELECT FROM document.staged_object s WHERE s.upload_id = document.upload.id));

GRANT SELECT, INSERT, UPDATE (state, committed_at) ON document.staged_object TO cendekia_app, cendekia_console;
GRANT SELECT (id, upload_id, unit_id, object_key, state, created_at), UPDATE (state, resolved_at) ON document.staged_object TO cendekia_reconcile;

-- +goose Down
LOCK TABLE document.staged_object IN ACCESS EXCLUSIVE MODE;
SET LOCAL row_security = off;
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM document.staged_object) THEN
        RAISE EXCEPTION 'retain staged object cleanup records and roll back the application only';
    END IF;
END
$$;
-- +goose StatementEnd
DROP POLICY upload_staged_read ON document.upload;
DROP TABLE document.staged_object;
