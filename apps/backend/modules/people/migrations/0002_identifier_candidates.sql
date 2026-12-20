-- +goose Up
CREATE TABLE identifier_candidate (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    entity_kind text NOT NULL CHECK (entity_kind IN ('student','guardian','staff')),
    entity_id uuid NOT NULL,
    namespace text NOT NULL CHECK (namespace IN ('nisn','nik','origin_npsn','nip','nuptk')),
    version integer NOT NULL CHECK (version > 0),
    ciphertext bytea,
    key_version smallint CHECK (key_version > 0),
    recorded_by uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    purged_at timestamptz,
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, entity_kind, entity_id, namespace, version),
    CHECK ((entity_kind = 'student' AND namespace IN ('nisn','nik','origin_npsn'))
        OR (entity_kind = 'guardian' AND namespace = 'nik')
        OR (entity_kind = 'staff' AND namespace IN ('nik','nip','nuptk'))),
    CHECK ((ciphertext IS NULL) = (key_version IS NULL)),
    CHECK (purged_at IS NULL OR ciphertext IS NULL)
);

ALTER TABLE identifier_candidate ENABLE ROW LEVEL SECURITY;
ALTER TABLE identifier_candidate FORCE ROW LEVEL SECURITY;
CREATE POLICY identifier_candidate_tenant ON identifier_candidate
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON identifier_candidate TO cendekia_app;

-- +goose Down
DROP TABLE identifier_candidate;
