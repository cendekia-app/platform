-- +goose Up
-- The relay can enumerate sibling IDs only. The source is the scoped unit,
-- never a foundation ID supplied by an event payload.
-- +goose StatementBegin
CREATE FUNCTION relay_foundation_peers() RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp SET row_security = off AS $$
 SELECT peer.id FROM org.unit src
 JOIN org.institution origin ON origin.id=src.institution_id
 JOIN org.institution sibling ON sibling.foundation_id=origin.foundation_id
 JOIN org.unit peer ON peer.institution_id=sibling.id
 WHERE src.id=(SELECT tenancy.current_unit()) AND peer.id<>src.id
 ORDER BY peer.id
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION relay_foundation_peers() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION relay_foundation_peers() TO cendekia_relay;

-- +goose Down
DROP FUNCTION relay_foundation_peers();
