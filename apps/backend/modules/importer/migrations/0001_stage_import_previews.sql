-- +goose Up
GRANT USAGE ON SCHEMA importer TO cendekia_app;

CREATE TABLE import (id uuid PRIMARY KEY, unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
  request_key text NOT NULL, request_hash text NOT NULL, job_id uuid NOT NULL,
  file_name text NOT NULL CHECK (length(file_name) BETWEEN 1 AND 200), object_key text,   -- NULL once deleted
  kind text NOT NULL CHECK (kind IN ('workbook','staff','class_groups','students','guardians')),
  source text NOT NULL CHECK (source IN ('client_submission','correction')), semester_id uuid,
  origin text NOT NULL CHECK (origin IN ('school_workbook','dapodik','emis')),
  source_unit_namespace text NOT NULL CHECK (source_unit_namespace IN ('npsn','nsm','local_unit')),
  source_unit_identifier text NOT NULL,
  extracted_on date NOT NULL, template_revision text NOT NULL,
  status text NOT NULL CHECK (status IN ('validating','ready','has_errors','committing','committed','cancelled','expired','failed')),
  counts jsonb NOT NULL DEFAULT '{}', issues jsonb NOT NULL DEFAULT '[]', warnings_count int NOT NULL DEFAULT 0,
  preview_digest text CHECK (preview_digest ~ '^[0-9a-f]{64}$'), created_by text NOT NULL,
  committed_at timestamptz, purged_at timestamptz, expires_at timestamptz NOT NULL,
  version int NOT NULL DEFAULT 1, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), UNIQUE(unit_id,id), UNIQUE(unit_id,created_by,request_key));
CREATE UNIQUE INDEX import_one_committing ON import (unit_id) WHERE status = 'committing';
CREATE INDEX import_unit_idx ON import (unit_id);
ALTER TABLE import ENABLE ROW LEVEL SECURITY;
ALTER TABLE import FORCE ROW LEVEL SECURITY;
CREATE POLICY import_tenant ON import
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE ON import TO cendekia_app;

CREATE TABLE import_row (id uuid PRIMARY KEY, unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
  import_id uuid NOT NULL, sheet text NOT NULL, row_number int NOT NULL CHECK (row_number BETWEEN 2 AND 5001),
  parse_issues jsonb NOT NULL DEFAULT '[]', cells jsonb NOT NULL,            -- normalized values by column
  display jsonb NOT NULL,          -- masked summary for the preview
  action text CHECK (action IN ('create','update','unchanged','reject')), changed_fields text[],
  issues jsonb NOT NULL DEFAULT '[]', excluded boolean NOT NULL DEFAULT false, record_id uuid,
  FOREIGN KEY (unit_id,import_id) REFERENCES import(unit_id,id), UNIQUE (import_id, sheet, row_number));
CREATE INDEX import_row_unit_idx ON import_row (unit_id);
ALTER TABLE import_row ENABLE ROW LEVEL SECURITY;
ALTER TABLE import_row FORCE ROW LEVEL SECURITY;
CREATE POLICY import_row_tenant ON import_row
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
-- DELETE does not consult WITH CHECK. Foundation readers cannot purge rows.
CREATE POLICY import_row_delete ON import_row AS RESTRICTIVE FOR DELETE
    USING (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE, DELETE ON import_row TO cendekia_app;

CREATE TABLE job (id uuid PRIMARY KEY, unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
  kind text NOT NULL CHECK (kind IN ('import_validate','import_commit','export')),
  status text NOT NULL CHECK (status IN ('queued','running','succeeded','failed')),
  progress smallint NOT NULL DEFAULT 0 CHECK (progress BETWEEN 0 AND 100), import_id uuid NOT NULL,
  subject text NOT NULL, error_code text,
  created_at timestamptz NOT NULL DEFAULT now(), finished_at timestamptz,
  FOREIGN KEY (unit_id,import_id) REFERENCES import(unit_id,id));
CREATE INDEX job_unit_idx ON job (unit_id);
ALTER TABLE job ENABLE ROW LEVEL SECURITY;
ALTER TABLE job FORCE ROW LEVEL SECURITY;
CREATE POLICY job_tenant ON job
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE ON job TO cendekia_app;

-- +goose Down
DROP TABLE job, import_row, import;
REVOKE USAGE ON SCHEMA importer FROM cendekia_app;
