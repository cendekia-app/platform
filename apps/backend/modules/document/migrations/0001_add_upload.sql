-- +goose Up
GRANT USAGE ON SCHEMA document TO cendekia_app, cendekia_console;
CREATE TABLE document.upload (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    purpose text NOT NULL CHECK (purpose IN ('unit_logo','importer' || '.import','privacy' || '.consent_form','finance' || '.regional_check','billing' || '.activation_evidence')),
    declared_type text NOT NULL,
    declared_size integer NOT NULL CHECK (declared_size BETWEEN 1 AND 10485760),
    object_key text NOT NULL UNIQUE,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','claimed','expired')),
    created_by uuid NOT NULL,
    expires_at timestamptz NOT NULL,
    claimed_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((status='claimed') = (claimed_at IS NOT NULL))
);
CREATE INDEX upload_expiry ON document.upload(status,expires_at);
ALTER TABLE document.upload ENABLE ROW LEVEL SECURITY;
ALTER TABLE document.upload FORCE ROW LEVEL SECURITY;
CREATE POLICY upload_unit ON document.upload TO cendekia_app
    USING (unit_id=(SELECT tenancy.current_unit()) AND purpose NOT IN ('finance' || '.regional_check','billing' || '.activation_evidence'));
CREATE POLICY upload_console ON document.upload TO cendekia_console
    USING ((SELECT tenancy.console_scope()) AND purpose IN ('finance' || '.regional_check','billing' || '.activation_evidence'));
CREATE POLICY upload_pending ON document.upload AS RESTRICTIVE FOR UPDATE TO cendekia_app, cendekia_console
    USING (status='pending') WITH CHECK (status IN ('claimed','expired'));
GRANT SELECT, INSERT, UPDATE (status, claimed_at, object_key) ON document.upload TO cendekia_app, cendekia_console;

-- +goose Down
LOCK TABLE document.upload IN ACCESS EXCLUSIVE MODE;
SET LOCAL row_security = off;
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM document.upload) THEN
        RAISE EXCEPTION 'retain document uploads and roll back the application only';
    END IF;
END
$$;
-- +goose StatementEnd
DROP TABLE document.upload;
