-- +goose Up
CREATE INDEX job_stalled ON job(created_at) WHERE kind IN ('import_validate','import_commit') AND status IN ('queued','running');
CREATE POLICY job_due_owner ON job FOR SELECT TO CURRENT_USER USING (true);
-- +goose StatementBegin
CREATE FUNCTION stalled_import_units() RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp AS $$
 SELECT DISTINCT unit_id FROM importer.job WHERE kind IN ('import_validate','import_commit') AND status IN ('queued','running')
 AND created_at < now()-interval '15 minutes'
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION stalled_import_units() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION stalled_import_units() TO cendekia_relay;
-- +goose Down
DROP FUNCTION stalled_import_units();
DROP POLICY job_due_owner ON job;
DROP INDEX job_stalled;
