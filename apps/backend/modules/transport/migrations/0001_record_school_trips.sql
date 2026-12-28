-- +goose Up
CREATE TABLE shuttle_revision (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    route_id uuid NOT NULL,
    version integer NOT NULL CHECK (version > 0),
    attendant_id uuid NOT NULL,
    actor_id uuid NOT NULL,
    action text NOT NULL,
    request_key text NOT NULL,
    digest bytea NOT NULL,
    snapshot jsonb NOT NULL,
    trip_id uuid,
    marked_id uuid,
    created_at timestamptz NOT NULL,
    PRIMARY KEY (unit_id, route_id, version),
    UNIQUE (unit_id, request_key),
    CHECK (marked_id IS NULL OR trip_id IS NOT NULL)
);
CREATE INDEX shuttle_latest ON shuttle_revision (unit_id, route_id, version DESC);
CREATE INDEX shuttle_family ON shuttle_revision (unit_id, marked_id, trip_id DESC, version DESC)
    WHERE marked_id IS NOT NULL;

ALTER TABLE shuttle_revision ENABLE ROW LEVEL SECURITY;
ALTER TABLE shuttle_revision FORCE ROW LEVEL SECURITY;
CREATE POLICY shuttle_revision_tenant ON shuttle_revision
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT USAGE ON SCHEMA transport TO cendekia_app, cendekia_family;
GRANT SELECT, INSERT ON shuttle_revision TO cendekia_app;

CREATE POLICY shuttle_child ON shuttle_revision FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND marked_id = (SELECT tenancy.family_child()));

-- Project only the latest mark made for the child on each trip, including a correction.
CREATE FUNCTION family_rides() RETURNS TABLE (journey jsonb)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = transport, pg_temp
    AS $$
WITH recent AS (
    SELECT DISTINCT ON (trip_id) snapshot->'trip' AS trip
    FROM transport.shuttle_revision
    WHERE unit_id = (SELECT tenancy.family_unit()) AND marked_id = (SELECT tenancy.family_child())
      AND (SELECT tenancy.family_pupil()) IS NULL
    ORDER BY trip_id DESC, version DESC LIMIT 12
)
SELECT jsonb_strip_nulls(jsonb_build_object('day', trip->'day', 'direction', trip->'direction',
    'aboard', passenger->'aboard', 'alighted', passenger->'alighted', 'absent', passenger->'absent'))
FROM recent CROSS JOIN LATERAL jsonb_array_elements(trip->'roll') AS passenger
WHERE passenger->>'studentId' = (SELECT tenancy.family_child())::text
ORDER BY trip->>'id' DESC
$$;
REVOKE ALL ON FUNCTION family_rides() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION family_rides() TO cendekia_family;

-- +goose Down
DROP FUNCTION family_rides();
DROP TABLE shuttle_revision;
REVOKE USAGE ON SCHEMA transport FROM cendekia_app, cendekia_family;
