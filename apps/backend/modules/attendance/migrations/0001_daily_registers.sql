-- +goose Up
CREATE TABLE register_revision (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    register_id uuid NOT NULL,
    class_group_id uuid NOT NULL,
    school_day date NOT NULL,
    semester_id uuid NOT NULL,
    revision integer NOT NULL CHECK (revision > 0),
    actor_id uuid NOT NULL,
    request_key text NOT NULL CHECK (length(request_key) BETWEEN 1 AND 64),
    fingerprint text NOT NULL CHECK (length(fingerprint) = 64),
    basis text NOT NULL CHECK (length(basis) = 64),
    marks jsonb NOT NULL CHECK (jsonb_typeof(marks) = 'array' AND jsonb_array_length(marks) BETWEEN 1 AND 200),
    reason text NOT NULL CHECK ((revision = 1 AND reason = '') OR
        (revision > 1 AND reason IN ('entry_error','guardian_confirmation','reviewed_evidence'))),
    correct_through date NOT NULL CHECK (correct_through >= school_day),
    created_at timestamptz NOT NULL,
    UNIQUE (unit_id, class_group_id, school_day, revision),
    UNIQUE (unit_id, register_id, revision),
    UNIQUE (unit_id, actor_id, request_key)
);
ALTER TABLE register_revision ENABLE ROW LEVEL SECURITY;
ALTER TABLE register_revision FORCE ROW LEVEL SECURITY;
CREATE POLICY register_revision_tenant ON register_revision
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT USAGE ON SCHEMA attendance TO cendekia_app;
GRANT SELECT, INSERT ON register_revision TO cendekia_app;

-- +goose Down
DROP TABLE register_revision;
REVOKE USAGE ON SCHEMA attendance FROM cendekia_app;
