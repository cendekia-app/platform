-- +goose Up
CREATE TABLE question (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    author_id      uuid NOT NULL,
    subject_id     uuid NOT NULL,
    grade          text NOT NULL CHECK (length(grade) BETWEEN 1 AND 50),
    topic          text NOT NULL CHECK (length(topic) BETWEEN 1 AND 200),
    indicator      text NOT NULL DEFAULT '' CHECK (length(indicator) <= 300),
    kind           text NOT NULL CHECK (kind IN ('choice', 'multiple', 'statement', 'match', 'short', 'essay')),
    content        jsonb NOT NULL CHECK (jsonb_typeof(content) = 'object'),
    shared         boolean NOT NULL DEFAULT false,
    archived       boolean NOT NULL DEFAULT false,
    submission_key text NOT NULL,
    ordinal        smallint NOT NULL,
    created_at     timestamptz NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, author_id, submission_key, ordinal)
);
CREATE INDEX question_subject ON question (unit_id, subject_id, id DESC);

CREATE TABLE paper (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    author_id      uuid NOT NULL,
    subject_id     uuid NOT NULL,
    grade          text NOT NULL CHECK (length(grade) BETWEEN 1 AND 50),
    title          text NOT NULL CHECK (length(title) BETWEEN 1 AND 100),
    minutes        smallint NOT NULL CHECK (minutes BETWEEN 5 AND 300),
    instructions   text NOT NULL DEFAULT '' CHECK (length(instructions) <= 2000),
    shared         boolean NOT NULL DEFAULT false,
    status         text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'final')),
    submission_key text NOT NULL,
    created_at     timestamptz NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, author_id, submission_key)
);
CREATE INDEX paper_subject ON paper (unit_id, subject_id, id DESC);

-- While the paper is a draft it shows the question from the bank. Final papers keep their own copy.
CREATE TABLE paper_item (
    id          uuid PRIMARY KEY,
    unit_id     uuid NOT NULL DEFAULT tenancy.current_unit(),
    paper_id    uuid NOT NULL,
    question_id uuid NOT NULL,
    position    smallint NOT NULL CHECK (position BETWEEN 1 AND 100),
    points      smallint NOT NULL CHECK (points BETWEEN 1 AND 100),
    frozen      jsonb,
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, paper_id, question_id),
    FOREIGN KEY (unit_id, paper_id) REFERENCES paper (unit_id, id) ON DELETE CASCADE,
    FOREIGN KEY (unit_id, question_id) REFERENCES question (unit_id, id)
);

-- One exam given to one class. Exams on screen will add another way of taking it.
CREATE TABLE sitting (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    paper_id       uuid NOT NULL,
    teaching_id    uuid NOT NULL,
    class_group_id uuid NOT NULL,
    semester_id    uuid NOT NULL,
    held_on        date NOT NULL,
    taken          text NOT NULL DEFAULT 'paper' CHECK (taken = 'paper'),
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    sent_version   integer,
    sent_at        timestamptz,
    CHECK ((sent_version IS NULL) = (sent_at IS NULL)),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, paper_id, teaching_id),
    FOREIGN KEY (unit_id, paper_id) REFERENCES paper (unit_id, id)
);

CREATE TABLE attempt (
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    sitting_id uuid NOT NULL,
    student_id uuid NOT NULL,
    absent     boolean NOT NULL DEFAULT false,
    PRIMARY KEY (unit_id, sitting_id, student_id),
    FOREIGN KEY (unit_id, sitting_id) REFERENCES sitting (unit_id, id)
);

-- The answer is in the letters of the final paper; '-' is a question left blank.
CREATE TABLE response (
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    sitting_id uuid NOT NULL,
    student_id uuid NOT NULL,
    item_id    uuid NOT NULL,
    answer     text NOT NULL DEFAULT '' CHECK (length(answer) <= 20),
    points     smallint NOT NULL CHECK (points BETWEEN 0 AND 2000),
    PRIMARY KEY (unit_id, sitting_id, student_id, item_id),
    FOREIGN KEY (unit_id, sitting_id, student_id) REFERENCES attempt (unit_id, sitting_id, student_id),
    FOREIGN KEY (unit_id, item_id) REFERENCES paper_item (unit_id, id)
);

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['question', 'paper', 'paper_item', 'sitting', 'attempt', 'response'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I USING (unit_id = (SELECT tenancy.current_unit())
            OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
    END LOOP;
END
$$;
-- +goose StatementEnd

GRANT USAGE ON SCHEMA exam TO cendekia_app;
GRANT SELECT, INSERT ON question, paper, paper_item, sitting, attempt, response TO cendekia_app;
GRANT UPDATE (subject_id, grade, topic, indicator, kind, content, shared, archived, version) ON question TO cendekia_app;
GRANT UPDATE (title, minutes, instructions, shared, status, version), DELETE ON paper TO cendekia_app;
GRANT UPDATE (position, points, frozen), DELETE ON paper_item TO cendekia_app;
GRANT UPDATE (version, sent_version, sent_at), DELETE ON sitting TO cendekia_app;
GRANT UPDATE (absent) ON attempt TO cendekia_app;
GRANT UPDATE (answer, points), DELETE ON response TO cendekia_app;

-- +goose Down
DROP TABLE response, attempt, sitting, paper_item, paper, question;
REVOKE USAGE ON SCHEMA exam FROM cendekia_app;
