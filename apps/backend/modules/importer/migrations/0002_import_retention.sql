-- +goose Up
-- The first job is immutable even when exclusions start a new validation.
ALTER TABLE import ADD COLUMN first_job_id uuid;
CREATE INDEX import_expiry ON import (expires_at) WHERE purged_at IS NULL;

-- The migration owner can discover due units through this fixed query.
-- Only the relay login can call it. All cleanup still uses the unit policy.
CREATE POLICY import_due_owner ON import FOR SELECT TO CURRENT_USER USING (true);
-- +goose StatementBegin
CREATE FUNCTION due_import_units() RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp AS $$
 SELECT DISTINCT unit_id FROM importer.import WHERE purged_at IS NULL AND
 (status IN ('failed','cancelled','expired','committed') OR
 (status IN ('validating','ready','has_errors','committing') AND expires_at<=now()))
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION due_import_units() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION due_import_units() TO cendekia_relay;

-- +goose Down
DROP FUNCTION due_import_units();
DROP POLICY import_due_owner ON import;
DROP INDEX import_expiry;
ALTER TABLE import DROP COLUMN first_job_id;
