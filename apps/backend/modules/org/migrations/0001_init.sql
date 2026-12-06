-- +goose Up
-- foundation (yayasan) → institution (lembaga) → unit (satuan pendidikan: one TK, MI or MTs with its own NPSN).
-- The unit is the tenant. A caller sees the units it may read, and the institutions and foundations above them.
CREATE TABLE foundation (
    id         uuid PRIMARY KEY,
    name       text NOT NULL CHECK (length(name) BETWEEN 1 AND 200),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE institution (
    id            uuid PRIMARY KEY,
    foundation_id uuid NOT NULL REFERENCES foundation (id),
    name          text NOT NULL CHECK (length(name) BETWEEN 1 AND 200),
    created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX institution_foundation_idx ON institution (foundation_id);

-- level matches internal/domain.Levels.
CREATE TABLE unit (
    id             uuid PRIMARY KEY,
    institution_id uuid NOT NULL REFERENCES institution (id),
    name           text NOT NULL CHECK (length(name) BETWEEN 1 AND 200),
    level          text NOT NULL CHECK (level IN ('tk', 'ra', 'sd', 'mi', 'smp', 'mts', 'sma', 'ma', 'smk', 'pesantren')),
    npsn           text UNIQUE CHECK (npsn ~ '^[0-9A-Z]{8}$'),
    created_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX unit_institution_idx ON unit (institution_id);

ALTER TABLE unit ENABLE ROW LEVEL SECURITY;
ALTER TABLE unit FORCE ROW LEVEL SECURITY;
CREATE POLICY unit_tenant ON unit
    USING (id = (SELECT tenancy.current_unit()) OR id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (id = (SELECT tenancy.current_unit()));

ALTER TABLE institution ENABLE ROW LEVEL SECURITY;
ALTER TABLE institution FORCE ROW LEVEL SECURITY;
CREATE POLICY institution_visible ON institution
    USING (EXISTS (SELECT 1 FROM unit u WHERE u.institution_id = institution.id));

ALTER TABLE foundation ENABLE ROW LEVEL SECURITY;
ALTER TABLE foundation FORCE ROW LEVEL SECURITY;
CREATE POLICY foundation_visible ON foundation
    USING (EXISTS (SELECT 1 FROM institution i WHERE i.foundation_id = foundation.id));

GRANT USAGE ON SCHEMA org TO cendekia_app;
GRANT SELECT ON foundation, institution, unit TO cendekia_app;

-- +goose Down
DROP TABLE unit;
DROP TABLE institution;
DROP TABLE foundation;
