-- +goose Up
ALTER TABLE export ADD COLUMN request_key text, ADD COLUMN request_hash bytea,
 ADD UNIQUE (unit_id,subject,request_key), ADD UNIQUE(unit_id,id);
ALTER TABLE job ALTER COLUMN import_id DROP NOT NULL, ADD COLUMN export_id uuid UNIQUE,
 ADD FOREIGN KEY (unit_id,export_id) REFERENCES export(unit_id,id),
 ADD CONSTRAINT job_kind_target CHECK ((kind='export' AND export_id IS NOT NULL AND import_id IS NULL)
 OR (kind<>'export' AND export_id IS NULL AND import_id IS NOT NULL));

-- An interrupted export is recovered like an interrupted import.
DROP INDEX job_stalled;
CREATE INDEX job_stalled ON job(created_at) WHERE status IN ('queued','running');
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION stalled_import_units() RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp AS $$
 SELECT DISTINCT unit_id FROM importer.job WHERE status IN ('queued','running') AND created_at < now()-interval '15 minutes'
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION stalled_import_units() RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp AS $$
 SELECT DISTINCT unit_id FROM importer.job WHERE kind IN ('import_validate','import_commit') AND status IN ('queued','running')
 AND created_at < now()-interval '15 minutes'
$$;
-- +goose StatementEnd
DROP INDEX job_stalled;
CREATE INDEX job_stalled ON job(created_at) WHERE kind IN ('import_validate','import_commit') AND status IN ('queued','running');
DELETE FROM job WHERE kind='export';
ALTER TABLE job DROP CONSTRAINT job_kind_target,DROP COLUMN export_id,ALTER COLUMN import_id SET NOT NULL;
ALTER TABLE export DROP COLUMN request_key,DROP COLUMN request_hash,DROP CONSTRAINT export_unit_id_id_key;
