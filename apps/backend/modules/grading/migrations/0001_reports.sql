-- +goose Up
-- One subject of one class in one semester. The row appears with the teacher's first write.
CREATE TABLE gradebook (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    teaching_id    uuid NOT NULL,
    semester_id    uuid NOT NULL,
    class_group_id uuid NOT NULL,
    method         text NOT NULL DEFAULT 'average' CHECK (method IN ('average', 'weighted')),
    passing        smallint NOT NULL DEFAULT 75 CHECK (passing BETWEEN 1 AND 100),
    status         text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'submitted')),
    reason         text NOT NULL DEFAULT '' CHECK (length(reason) <= 300),
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    submitted_by   uuid,
    submitted_at   timestamptz,
    CHECK ((status = 'submitted') = (submitted_at IS NOT NULL)),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, teaching_id, semester_id)
);
CREATE INDEX gradebook_class ON gradebook (unit_id, semester_id, class_group_id);

CREATE TABLE assessment (
    id           uuid PRIMARY KEY,
    unit_id      uuid NOT NULL DEFAULT tenancy.current_unit(),
    gradebook_id uuid NOT NULL,
    title        text NOT NULL CHECK (length(title) BETWEEN 1 AND 60),
    topic        text NOT NULL CHECK (length(topic) BETWEEN 1 AND 200),
    kind         text NOT NULL CHECK (kind IN ('topic', 'semester')),
    weight       smallint NOT NULL CHECK (weight BETWEEN 1 AND 100),
    position     smallint NOT NULL CHECK (position BETWEEN 1 AND 40),
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, gradebook_id) REFERENCES gradebook (unit_id, id)
);
CREATE INDEX assessment_book ON assessment (unit_id, gradebook_id);

-- Both scores stay: the one after remedial work never replaces the first.
CREATE TABLE score (
    unit_id       uuid NOT NULL DEFAULT tenancy.current_unit(),
    assessment_id uuid NOT NULL,
    student_id    uuid NOT NULL,
    score         smallint CHECK (score BETWEEN 0 AND 100),
    remedial      smallint CHECK (remedial BETWEEN 0 AND 100),
    excused       boolean NOT NULL DEFAULT false,
    CHECK (excused = (score IS NULL)),
    CHECK (remedial IS NULL OR score IS NOT NULL),
    PRIMARY KEY (unit_id, assessment_id, student_id),
    FOREIGN KEY (unit_id, assessment_id) REFERENCES assessment (unit_id, id) ON DELETE CASCADE
);

-- The teacher's own words. Without a row the description is composed from the scores.
CREATE TABLE result (
    unit_id      uuid NOT NULL DEFAULT tenancy.current_unit(),
    gradebook_id uuid NOT NULL,
    student_id   uuid NOT NULL,
    description  text NOT NULL CHECK (length(description) BETWEEN 1 AND 4000),
    PRIMARY KEY (unit_id, gradebook_id, student_id),
    FOREIGN KEY (unit_id, gradebook_id) REFERENCES gradebook (unit_id, id)
);

CREATE TABLE class_report (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    class_group_id uuid NOT NULL,
    semester_id    uuid NOT NULL,
    status         text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'submitted', 'published')),
    reason         text NOT NULL DEFAULT '' CHECK (length(reason) <= 300),
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    submitted_by   uuid,
    submitted_at   timestamptz,
    published_by   uuid,
    published_at   timestamptz,
    CHECK ((status = 'draft') = (submitted_at IS NULL)),
    CHECK ((status = 'published') = (published_at IS NOT NULL)),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, class_group_id, semester_id)
);

CREATE TABLE pupil_report (
    unit_id         uuid NOT NULL DEFAULT tenancy.current_unit(),
    class_report_id uuid NOT NULL,
    student_id      uuid NOT NULL,
    sick            smallint CHECK (sick BETWEEN 0 AND 200),
    excused         smallint CHECK (excused BETWEEN 0 AND 200),
    unexcused       smallint CHECK (unexcused BETWEEN 0 AND 200),
    note            text NOT NULL DEFAULT '' CHECK (length(note) <= 1000),
    cocurricular    text NOT NULL DEFAULT '' CHECK (length(cocurricular) <= 1000),
    activities      jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(activities) = 'array' AND jsonb_array_length(activities) <= 6),
    height          smallint CHECK (height BETWEEN 300 AND 2500),  -- tenths of a centimetre
    weight          smallint CHECK (weight BETWEEN 30 AND 2500),   -- tenths of a kilogram
    PRIMARY KEY (unit_id, class_report_id, student_id),
    FOREIGN KEY (unit_id, class_report_id) REFERENCES class_report (unit_id, id)
);

-- What was handed to a family. Append-only: a change issues the next revision.
CREATE TABLE report_card (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id     uuid NOT NULL,
    semester_id    uuid NOT NULL,
    class_group_id uuid NOT NULL,
    revision       smallint NOT NULL CHECK (revision > 0),
    issued_on      date NOT NULL,
    issued_by      uuid NOT NULL,
    issued_at      timestamptz NOT NULL,
    content        jsonb NOT NULL,
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, student_id, semester_id, revision)
);
CREATE INDEX report_card_class ON report_card (unit_id, class_group_id, semester_id);

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['gradebook', 'assessment', 'score', 'result', 'class_report', 'pupil_report', 'report_card'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I USING (unit_id = (SELECT tenancy.current_unit())
            OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
    END LOOP;
END
$$;
-- +goose StatementEnd

GRANT USAGE ON SCHEMA grading TO cendekia_app;
GRANT SELECT, INSERT ON gradebook, assessment, score, result, class_report, pupil_report, report_card TO cendekia_app;
GRANT UPDATE (method, passing, status, reason, version, submitted_by, submitted_at) ON gradebook TO cendekia_app;
GRANT UPDATE (title, topic, kind, weight, position), DELETE ON assessment TO cendekia_app;
GRANT UPDATE (score, remedial, excused), DELETE ON score TO cendekia_app;
GRANT UPDATE (description), DELETE ON result TO cendekia_app;
GRANT UPDATE (status, reason, version, submitted_by, submitted_at, published_by, published_at) ON class_report TO cendekia_app;
GRANT UPDATE (sick, excused, unexcused, note, cocurricular, activities, height, weight) ON pupil_report TO cendekia_app;

-- +goose Down
DROP TABLE report_card, pupil_report, class_report, result, score, assessment, gradebook;
REVOKE USAGE ON SCHEMA grading FROM cendekia_app;
