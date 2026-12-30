-- +goose Up
CREATE TABLE credential (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    staff_id uuid NOT NULL,
    kind text NOT NULL CHECK (kind IN ('superior','health','employment')),
    starts_on date NOT NULL,
    ends_on date CHECK (ends_on >= starts_on),
    superior_id uuid CHECK (superior_id <> staff_id),
    sealed bytea,
    key_version smallint NOT NULL,
    last_four text NOT NULL,
    version integer NOT NULL CHECK (version > 1),
    UNIQUE (unit_id, staff_id, kind, starts_on),
    CHECK ((kind = 'superior' AND superior_id IS NOT NULL AND sealed IS NULL AND key_version = 0 AND last_four = '')
        OR (kind <> 'superior' AND superior_id IS NULL AND sealed IS NOT NULL AND key_version > 0
            AND last_four ~ '^[A-Za-z0-9]{4}$'))
);

ALTER TABLE credential ENABLE ROW LEVEL SECURITY;
ALTER TABLE credential FORCE ROW LEVEL SECURITY;
CREATE POLICY credential_tenant ON credential
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE (ends_on, superior_id, sealed, key_version, last_four, version) ON credential TO cendekia_app;

-- +goose Down
DROP TABLE credential;
