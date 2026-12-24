-- +goose Up
-- What the unit teaches. A subject a class used is archived, never deleted.
CREATE TABLE subject (
    id          uuid PRIMARY KEY,
    unit_id     uuid NOT NULL DEFAULT tenancy.current_unit(),
    code        text NOT NULL CHECK (code ~ '^[A-Z0-9-]{2,12}$'),
    name        text NOT NULL CHECK (length(name) BETWEEN 2 AND 100 AND name = btrim(name)),
    category    text NOT NULL CHECK (category IN ('general', 'religion', 'elective', 'local')),
    reporting   text NOT NULL CHECK (reporting IN ('score', 'narrative')),
    position    smallint NOT NULL CHECK (position BETWEEN 1 AND 200),
    archived_at timestamptz,
    version     integer NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, code)
);

-- The version of a class's list of subjects and teachers.
CREATE TABLE class_plan (
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    class_group_id uuid NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    PRIMARY KEY (unit_id, class_group_id)
);

-- Who teaches a subject to a class. The row outlives a removal, because the scores hang on it.
CREATE TABLE teaching (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    school_year_id uuid NOT NULL,
    class_group_id uuid NOT NULL,
    subject_id     uuid NOT NULL,
    staff_id       uuid NOT NULL,
    active         boolean NOT NULL DEFAULT true,
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, class_group_id, subject_id),
    FOREIGN KEY (unit_id, subject_id) REFERENCES subject (unit_id, id)
);
CREATE INDEX teaching_staff ON teaching (unit_id, school_year_id, staff_id) WHERE active;

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['subject', 'class_plan', 'teaching'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I USING (unit_id = (SELECT tenancy.current_unit())
            OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
    END LOOP;
END
$$;
-- +goose StatementEnd

GRANT USAGE ON SCHEMA academic TO cendekia_app;
GRANT SELECT, INSERT ON subject, class_plan, teaching TO cendekia_app;
GRANT UPDATE (name, category, reporting, position, archived_at, version) ON subject TO cendekia_app;
GRANT UPDATE (version) ON class_plan TO cendekia_app;
GRANT UPDATE (staff_id, active) ON teaching TO cendekia_app;

-- +goose Down
DROP TABLE teaching, class_plan, subject;
REVOKE USAGE ON SCHEMA academic FROM cendekia_app;
