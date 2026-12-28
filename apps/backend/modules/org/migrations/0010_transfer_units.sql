-- +goose Up
-- A single-unit operator cannot read sibling units under row-level security, so a transfer had no destination to
-- choose. This returns only the ID and name of the other units in the scoped unit's foundation.
-- transfer_destination stays until the revision that calls it is gone.
-- +goose StatementBegin
CREATE FUNCTION transfer_units() RETURNS TABLE (id uuid, name text) LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp SET row_security = off AS $$
 SELECT u.id, u.name FROM org.unit u
 WHERE u.id IN (SELECT org.relay_foundation_peers())
 ORDER BY u.name, u.id
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION transfer_units() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION transfer_units() TO cendekia_app;

-- +goose Down
DROP FUNCTION transfer_units();
