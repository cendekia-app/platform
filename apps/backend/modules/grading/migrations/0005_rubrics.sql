-- +goose Up
-- Rubrics (spec 0096). The wording a teacher may change at any time.
CREATE TABLE rubric (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    author_id      uuid NOT NULL,
    title          text NOT NULL CHECK (length(title) BETWEEN 1 AND 80),
    criteria       jsonb NOT NULL CHECK (jsonb_typeof(criteria) = 'array' AND jsonb_array_length(criteria) BETWEEN 1 AND 10),
    retired        boolean NOT NULL DEFAULT false,
    submission_key text NOT NULL,
    submitted      jsonb NOT NULL,  -- what the key was first used for
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, author_id, submission_key)
);

-- The copy of a rubric on one piece of work: a grade book column, an assignment, or an essay question of a sitting.
-- Scores are judged by this copy, so changing the rubric never changes them.
CREATE TABLE rubric_use (
    unit_id  uuid NOT NULL DEFAULT tenancy.current_unit(),
    kind     text NOT NULL CHECK (kind IN ('assessment', 'assignment', 'question')),
    work_id  uuid NOT NULL,
    part_id  uuid NOT NULL,  -- the question of a sitting, otherwise zero
    criteria jsonb NOT NULL CHECK (jsonb_typeof(criteria) = 'array'),
    PRIMARY KEY (unit_id, kind, work_id, part_id)
);

-- The level of one pupil per criterion. The score itself stays with the work; no total is kept here.
CREATE TABLE rubric_mark (
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    kind       text NOT NULL,
    work_id    uuid NOT NULL,
    part_id    uuid NOT NULL,
    student_id uuid NOT NULL,
    levels     smallint[],  -- NULL once the score is cleared
    published  jsonb,       -- what the family reads, as it was when the score was published
    PRIMARY KEY (unit_id, kind, work_id, part_id, student_id),
    FOREIGN KEY (unit_id, kind, work_id, part_id) REFERENCES rubric_use (unit_id, kind, work_id, part_id) ON DELETE CASCADE
);
CREATE INDEX rubric_mark_student ON rubric_mark (unit_id, student_id);

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['rubric', 'rubric_use', 'rubric_mark'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I USING (unit_id = (SELECT tenancy.current_unit())
            OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
        EXECUTE format('CREATE POLICY %I ON %I AS RESTRICTIVE FOR DELETE
            USING (unit_id = (SELECT tenancy.current_unit()))', t || '_delete', t);
    END LOOP;
END
$$;
-- +goose StatementEnd

GRANT SELECT, INSERT ON rubric, rubric_use, rubric_mark TO cendekia_app;
GRANT UPDATE (title, criteria, retired, version) ON rubric TO cendekia_app;
GRANT UPDATE (criteria), DELETE ON rubric_use TO cendekia_app;
GRANT UPDATE (levels, published), DELETE ON rubric_mark TO cendekia_app;

-- A family reads only what was published about its own child.
GRANT SELECT (unit_id, kind, work_id, part_id, student_id, published) ON rubric_mark TO cendekia_family;
CREATE POLICY rubric_mark_family ON rubric_mark FOR SELECT TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()));

-- +goose Down
DROP TABLE rubric_mark, rubric_use, rubric;
