-- +goose Up
CREATE TABLE meal_request (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    serving_id uuid NOT NULL,
    version integer NOT NULL CHECK (version>0),
    request_key bytea,
    digest bytea,
    retry_until timestamptz NOT NULL,
    UNIQUE (unit_id,request_key),
    UNIQUE (unit_id,serving_id,version)
);
CREATE INDEX meal_request_retry ON meal_request(unit_id,retry_until) WHERE request_key IS NOT NULL;

ALTER TABLE meal_request ENABLE ROW LEVEL SECURITY;
ALTER TABLE meal_request FORCE ROW LEVEL SECURITY;
CREATE POLICY meal_request_tenant ON meal_request
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE(request_key,digest) ON meal_request TO cendekia_app;

-- +goose Down
DROP TABLE meal_request;
