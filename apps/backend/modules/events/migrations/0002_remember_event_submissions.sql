-- +goose Up
CREATE TABLE submission (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    programme_id uuid NOT NULL,
    version integer NOT NULL CHECK (version>0),
    request_key bytea,
    digest bytea,
    retry_until timestamptz NOT NULL,
    UNIQUE (unit_id,request_key),
    UNIQUE (unit_id,programme_id,version)
);
CREATE INDEX submission_retry ON submission(unit_id,retry_until) WHERE request_key IS NOT NULL;

ALTER TABLE submission ENABLE ROW LEVEL SECURITY;
ALTER TABLE submission FORCE ROW LEVEL SECURITY;
CREATE POLICY submission_tenant ON submission
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE(request_key,digest) ON submission TO cendekia_app;

-- +goose Down
DROP TABLE submission;
