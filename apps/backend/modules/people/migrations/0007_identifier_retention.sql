-- +goose Up
-- A non-login function owner can inspect revision metadata, never identifier bytes.
-- +goose StatementBegin
DO $$
BEGIN
    CREATE ROLE cendekia_identifier_purge NOLOGIN;
EXCEPTION WHEN duplicate_object OR unique_violation THEN NULL;
END
$$;
-- +goose StatementEnd
-- +goose StatementBegin
DO $$
BEGIN
    EXECUTE format('GRANT cendekia_identifier_purge TO %I WITH SET TRUE', current_user);
END
$$;
-- +goose StatementEnd
GRANT USAGE ON SCHEMA people TO cendekia_reconcile, cendekia_identifier_purge;
GRANT USAGE ON SCHEMA tenancy TO cendekia_identifier_purge;
GRANT SELECT (id, unit_id, entity_kind, entity_id, namespace, version, created_at, key_version)
    ON identifier_candidate TO cendekia_identifier_purge;
GRANT SELECT (unit_id, candidate_id) ON identifier_check TO cendekia_identifier_purge;
GRANT UPDATE (ciphertext, key_version, purged_at) ON identifier_candidate TO cendekia_identifier_purge;

-- Discovery returns only unit IDs. Updates still require the transaction's write unit.
CREATE POLICY retention_discovery ON identifier_candidate FOR SELECT TO cendekia_identifier_purge
    USING (true);
CREATE POLICY retention_write ON identifier_candidate AS RESTRICTIVE FOR UPDATE TO cendekia_identifier_purge
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()) AND key_version IS NULL);

-- +goose StatementBegin
CREATE FUNCTION identifier_retention_units() RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp AS $$
    SELECT DISTINCT unit_id FROM people.identifier_candidate
    WHERE key_version IS NOT NULL AND created_at <= now() - interval '2160 hours'
$$;
-- +goose StatementEnd
-- The new owner needs CREATE on the schema unless the migrating role is a superuser (it is not on Neon).
GRANT CREATE ON SCHEMA people TO cendekia_identifier_purge;
ALTER FUNCTION identifier_retention_units() OWNER TO cendekia_identifier_purge;
REVOKE CREATE ON SCHEMA people FROM cendekia_identifier_purge;
REVOKE ALL ON FUNCTION identifier_retention_units() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION identifier_retention_units() TO cendekia_reconcile;

-- Start the 90 days at supersession. Only a recorded issuer decision ends a pending review.
-- +goose StatementBegin
CREATE FUNCTION purge_identifiers() RETURNS void LANGUAGE sql SECURITY DEFINER
SET search_path = pg_catalog, pg_temp AS $$
    UPDATE people.identifier_candidate AS old
    SET ciphertext = NULL, key_version = NULL, purged_at = now()
    WHERE old.unit_id = (SELECT tenancy.current_unit()) AND old.key_version IS NOT NULL
      AND EXISTS (
          SELECT 1 FROM people.identifier_check AS decision
          WHERE decision.unit_id = old.unit_id AND decision.candidate_id = old.id
      )
      AND EXISTS (
          SELECT 1 FROM people.identifier_candidate AS newer
          WHERE newer.unit_id = old.unit_id AND newer.entity_kind = old.entity_kind
            AND newer.entity_id = old.entity_id AND newer.namespace = old.namespace
            AND newer.version > old.version AND newer.created_at <= now() - interval '2160 hours'
      )
$$;
-- +goose StatementEnd
-- The new owner needs CREATE on the schema unless the migrating role is a superuser (it is not on Neon).
GRANT CREATE ON SCHEMA people TO cendekia_identifier_purge;
ALTER FUNCTION purge_identifiers() OWNER TO cendekia_identifier_purge;
REVOKE CREATE ON SCHEMA people FROM cendekia_identifier_purge;
REVOKE ALL ON FUNCTION purge_identifiers() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION purge_identifiers() TO cendekia_reconcile;

-- +goose Down
DROP FUNCTION purge_identifiers();
DROP FUNCTION identifier_retention_units();
DROP POLICY retention_write ON identifier_candidate;
DROP POLICY retention_discovery ON identifier_candidate;
REVOKE ALL ON identifier_candidate, identifier_check FROM cendekia_identifier_purge;
REVOKE USAGE ON SCHEMA people FROM cendekia_reconcile, cendekia_identifier_purge;
REVOKE USAGE ON SCHEMA tenancy FROM cendekia_identifier_purge;
