-- +goose Up
CREATE TABLE official_appointment (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit() REFERENCES unit (id),
    position text NOT NULL CHECK (position IN ('principal','treasurer')),
    name text NOT NULL CHECK (length(name) BETWEEN 1 AND 200),
    staff_id uuid,
    identifier_kind text CHECK (identifier_kind IN ('nip','nuptk','niy')),
    identifier text,
    CHECK ((identifier_kind IS NULL) = (identifier IS NULL)),
    effective_from date NOT NULL,
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','cancelled')),
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX appointment_start_idx ON official_appointment (unit_id, position, effective_from) WHERE status = 'active';
CREATE INDEX appointment_history_idx ON official_appointment (unit_id, position, effective_from DESC, id);

ALTER TABLE official_appointment ENABLE ROW LEVEL SECURITY;
ALTER TABLE official_appointment FORCE ROW LEVEL SECURITY;
CREATE POLICY official_appointment_tenant ON official_appointment
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE ON official_appointment TO cendekia_app;

-- +goose Down
DROP TABLE official_appointment;
