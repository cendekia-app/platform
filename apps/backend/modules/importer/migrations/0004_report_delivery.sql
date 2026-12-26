-- +goose Up
CREATE TABLE export (
 id uuid PRIMARY KEY,unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
 subject text NOT NULL,source text NOT NULL,format text NOT NULL CHECK(format IN ('csv','xlsx')),
 csv_delimiter text CHECK(csv_delimiter IN ('comma','semicolon')),filters jsonb NOT NULL DEFAULT '{}',
 status text NOT NULL CHECK(status IN ('queued','running','succeeded','failed','expired')),
 row_count int CHECK(row_count BETWEEN 0 AND 50000),object_key text,error_code text,
 expires_at timestamptz, version int NOT NULL DEFAULT 1,created_at timestamptz NOT NULL DEFAULT now(),updated_at timestamptz NOT NULL DEFAULT now());
CREATE INDEX export_subject_idx ON export(unit_id,subject,created_at DESC);
CREATE INDEX export_expiry ON export(expires_at) WHERE object_key IS NOT NULL;
ALTER TABLE export ENABLE ROW LEVEL SECURITY;
ALTER TABLE export FORCE ROW LEVEL SECURITY;
CREATE POLICY export_tenant ON export USING(unit_id=tenancy.current_unit() OR unit_id=ANY(tenancy.readable_units()))
 WITH CHECK(unit_id=tenancy.current_unit());
GRANT SELECT,INSERT,UPDATE ON export TO cendekia_app;
CREATE POLICY export_due_owner ON export FOR SELECT TO CURRENT_USER USING(true);
-- +goose StatementBegin
CREATE FUNCTION due_export_units() RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER
SET search_path=pg_catalog,pg_temp AS $$
 SELECT DISTINCT unit_id FROM importer.export WHERE object_key IS NOT NULL AND expires_at<=now()
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION due_export_units() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION due_export_units() TO cendekia_relay;
-- +goose Down
DROP FUNCTION due_export_units();
DROP TABLE export;
