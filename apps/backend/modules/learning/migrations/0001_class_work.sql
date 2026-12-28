-- +goose Up
CREATE TABLE plan (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    author_id      uuid NOT NULL,
    subject_id     uuid NOT NULL,
    grade          text NOT NULL CHECK (length(grade) BETWEEN 1 AND 50),
    title          text NOT NULL CHECK (length(title) BETWEEN 1 AND 150),
    meetings       smallint NOT NULL CHECK (meetings BETWEEN 1 AND 40),
    goals          text NOT NULL DEFAULT '' CHECK (length(goals) <= 4000),
    steps          text NOT NULL DEFAULT '' CHECK (length(steps) <= 10000),
    assessment     text NOT NULL DEFAULT '' CHECK (length(assessment) <= 4000),
    materials      jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(materials) = 'array'),
    shared         boolean NOT NULL DEFAULT false,
    archived       boolean NOT NULL DEFAULT false,
    submission_key text NOT NULL,
    created_at     timestamptz NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, author_id, submission_key)
);
CREATE INDEX plan_subject ON plan (unit_id, subject_id, id DESC);

-- A day on which a class is taught a subject by a plan. The timetable itself stays in academic.
CREATE TABLE meeting (
    unit_id     uuid NOT NULL DEFAULT tenancy.current_unit(),
    teaching_id uuid NOT NULL,
    held_on     date NOT NULL,
    plan_id     uuid NOT NULL,
    PRIMARY KEY (unit_id, teaching_id, held_on),
    FOREIGN KEY (unit_id, plan_id) REFERENCES plan (unit_id, id)
);
CREATE INDEX meeting_day ON meeting (unit_id, held_on);
CREATE INDEX meeting_plan ON meeting (unit_id, plan_id);

-- Work given to one class. The same work for two classes is two rows with one submission key.
CREATE TABLE assignment (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    teaching_id    uuid NOT NULL,
    class_group_id uuid NOT NULL,
    semester_id    uuid NOT NULL,
    title          text NOT NULL CHECK (length(title) BETWEEN 1 AND 60),
    topic          text NOT NULL CHECK (length(topic) BETWEEN 1 AND 200),
    instructions   text NOT NULL DEFAULT '' CHECK (length(instructions) <= 4000),
    given_on       date NOT NULL,
    due_on         date NOT NULL CHECK (due_on >= given_on),
    scored         boolean NOT NULL,
    recorded       boolean NOT NULL DEFAULT false,
    submission_key text NOT NULL,
    created_at     timestamptz NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    sent_version   integer,
    sent_at        timestamptz,
    CHECK ((sent_version IS NULL) = (sent_at IS NULL)),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, teaching_id, submission_key)
);
CREATE INDEX assignment_semester ON assignment (unit_id, semester_id, id DESC);

CREATE TABLE submission (
    unit_id       uuid NOT NULL DEFAULT tenancy.current_unit(),
    assignment_id uuid NOT NULL,
    student_id    uuid NOT NULL,
    state         text NOT NULL CHECK (state IN ('handed_in', 'late', 'missing', 'excused')),
    score         smallint CHECK (score BETWEEN 0 AND 100),
    CHECK (state <> 'excused' OR score IS NULL),
    PRIMARY KEY (unit_id, assignment_id, student_id),
    FOREIGN KEY (unit_id, assignment_id) REFERENCES assignment (unit_id, id)
);

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['plan', 'meeting', 'assignment', 'submission'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I USING (unit_id = (SELECT tenancy.current_unit())
            OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
    END LOOP;
END
$$;
-- +goose StatementEnd

GRANT USAGE ON SCHEMA learning TO cendekia_app;
GRANT SELECT, INSERT ON plan, meeting, assignment, submission TO cendekia_app;
GRANT UPDATE (subject_id, grade, title, meetings, goals, steps, assessment, materials, shared, archived, version) ON plan TO cendekia_app;
GRANT UPDATE (plan_id), DELETE ON meeting TO cendekia_app;
GRANT UPDATE (title, topic, instructions, given_on, due_on, scored, recorded, version, sent_version, sent_at), DELETE ON assignment TO cendekia_app;
GRANT UPDATE (state, score), DELETE ON submission TO cendekia_app;

-- +goose Down
DROP TABLE submission, assignment, meeting, plan;
REVOKE USAGE ON SCHEMA learning FROM cendekia_app;
