-- +goose Up
CREATE TABLE repair_revision (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    target_id uuid NOT NULL,
    version integer NOT NULL CHECK (version > 0),
    action text NOT NULL,
    account_id uuid NOT NULL,
    staff_id uuid NOT NULL,
    request_key text NOT NULL,
    digest bytea NOT NULL,
    reporter_id uuid NOT NULL,
    worker_id uuid,
    priority smallint NOT NULL CHECK (priority BETWEEN 0 AND 3),
    due date,
    snapshot jsonb NOT NULL,
    photo bytea CHECK (octet_length(photo) BETWEEN 1 AND 524288),
    created_at timestamptz NOT NULL,
    PRIMARY KEY (unit_id, target_id, version),
    UNIQUE (unit_id, request_key),
    CHECK ((worker_id IS NULL) = (due IS NULL)),
    CHECK (priority <> 3 OR photo IS NOT NULL)
);
CREATE INDEX repair_revision_latest ON repair_revision (unit_id, target_id, version DESC);

ALTER TABLE repair_revision ENABLE ROW LEVEL SECURITY;
ALTER TABLE repair_revision FORCE ROW LEVEL SECURITY;
CREATE POLICY repair_revision_tenant ON repair_revision
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON repair_revision TO cendekia_app;

-- +goose Down
DROP TABLE repair_revision;
