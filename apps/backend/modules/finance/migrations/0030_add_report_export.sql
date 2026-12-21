-- +goose Up
CREATE TABLE report_export (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    owner_subject text NOT NULL,
    request_key text NOT NULL,
    parameters jsonb NOT NULL,
    status text NOT NULL DEFAULT 'running' CHECK (status IN ('running','succeeded','failed')),
    finished_at timestamptz,
    deleted_at timestamptz,
    delivery bytea,
    evidence_reference text,
    archive bytea,
    UNIQUE(unit_id,owner_subject,request_key),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX report_export_unit_id_idx ON report_export (unit_id);

ALTER TABLE report_export ENABLE ROW LEVEL SECURITY;
ALTER TABLE report_export FORCE ROW LEVEL SECURITY;
CREATE POLICY report_export_tenant ON report_export
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE (status,finished_at,deleted_at,delivery,archive) ON report_export TO cendekia_app;

-- +goose Down
DROP TABLE report_export;
