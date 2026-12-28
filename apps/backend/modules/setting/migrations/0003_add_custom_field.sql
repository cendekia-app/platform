-- +goose Up
-- Fields a unit adds to its records (spec 0010 FR-012..FR-015). A key is never reused, so an archived field keeps its row.
CREATE TABLE custom_field (
    id          uuid PRIMARY KEY,
    unit_id     uuid NOT NULL DEFAULT tenancy.current_unit(),
    entity      text NOT NULL CHECK (entity IN ('student', 'guardian', 'staff')),
    key         text NOT NULL CHECK (key ~ '^[a-z][a-z0-9_]{1,39}$'),
    label       text NOT NULL CHECK (length(label) BETWEEN 1 AND 100),
    description text CHECK (length(description) BETWEEN 1 AND 300),
    type        text NOT NULL CHECK (type IN ('text', 'integer', 'date', 'choice', 'boolean')),
    required    boolean NOT NULL DEFAULT false,
    max_length  integer CHECK (max_length BETWEEN 1 AND 500),
    options     jsonb CHECK (options IS NULL OR (jsonb_typeof(options) = 'array' AND jsonb_array_length(options) BETWEEN 1 AND 50)),
    position    integer NOT NULL CHECK (position BETWEEN 0 AND 1000),
    active      boolean NOT NULL DEFAULT true,
    version     integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, entity, key),
    CHECK ((type = 'text') = (max_length IS NOT NULL)),
    CHECK ((type = 'choice') = (options IS NOT NULL))
);
CREATE INDEX custom_field_listing ON custom_field (unit_id, entity, position, id);
ALTER TABLE custom_field ENABLE ROW LEVEL SECURITY;
ALTER TABLE custom_field FORCE ROW LEVEL SECURITY;
CREATE POLICY custom_field_tenant ON custom_field
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE (label, description, required, options, position, active, version) ON custom_field TO cendekia_app;

-- +goose Down
DROP TABLE custom_field;
