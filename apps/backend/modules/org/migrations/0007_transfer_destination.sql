-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION transfer_destination(candidate uuid) RETURNS boolean LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp SET row_security = off AS $$
 SELECT candidate IN (SELECT org.relay_foundation_peers())
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION transfer_destination(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION transfer_destination(uuid) TO cendekia_app;
-- +goose Down
DROP FUNCTION transfer_destination(uuid);
