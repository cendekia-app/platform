-- +goose Up
CREATE TABLE halaqah (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    name       text NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    staff_id   uuid NOT NULL,
    archived   boolean NOT NULL DEFAULT false,
    version    integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, id)
);
CREATE UNIQUE INDEX halaqah_name ON halaqah (unit_id, lower(name)) WHERE NOT archived;

-- A pupil is in one circle at a time. An ended row stays, so that the school can see who heard whom.
CREATE TABLE membership (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    halaqah_id uuid NOT NULL,
    student_id uuid NOT NULL,
    joined_at  timestamptz NOT NULL,
    joined_by  uuid NOT NULL,
    left_at    timestamptz,
    left_by    uuid,
    CHECK ((left_at IS NULL) = (left_by IS NULL)),
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, halaqah_id) REFERENCES halaqah (unit_id, id)
);
CREATE UNIQUE INDEX membership_now ON membership (unit_id, student_id) WHERE left_at IS NULL;
CREATE INDEX membership_halaqah ON membership (unit_id, halaqah_id) WHERE left_at IS NULL;

-- Verses are numbered from 1 to 6236 through the whole Quran. A row is never changed, only voided.
CREATE TABLE deposit (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id     uuid NOT NULL,
    halaqah_id     uuid NOT NULL,
    staff_id       uuid,
    heard_on       date NOT NULL,
    kind           text NOT NULL CHECK (kind IN ('new', 'revision', 'earlier')),
    fluency        text NOT NULL CHECK (fluency IN ('fluent', 'hesitant', 'repeat')),
    first_verse    integer NOT NULL CHECK (first_verse BETWEEN 1 AND 6236),
    last_verse     integer NOT NULL CHECK (last_verse BETWEEN first_verse AND 6236),
    note           text NOT NULL DEFAULT '' CHECK (length(note) <= 300),
    submission_key text NOT NULL CHECK (length(submission_key) BETWEEN 1 AND 64),
    recorded_by    uuid NOT NULL,
    recorded_at    timestamptz NOT NULL,
    voided_at      timestamptz,
    voided_by      uuid,
    void_reason    text CHECK (length(void_reason) BETWEEN 1 AND 300),
    CHECK (num_nonnulls(voided_at, voided_by, void_reason) IN (0, 3)),
    CHECK (kind <> 'earlier' OR fluency <> 'repeat'),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, student_id, submission_key),
    FOREIGN KEY (unit_id, halaqah_id) REFERENCES halaqah (unit_id, id)
);
CREATE INDEX deposit_student ON deposit (unit_id, student_id, heard_on DESC, recorded_at DESC);

CREATE TABLE juz_exam (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id     uuid NOT NULL,
    halaqah_id     uuid NOT NULL,
    staff_id       uuid,
    held_on        date NOT NULL,
    first_juz      integer NOT NULL CHECK (first_juz BETWEEN 1 AND 30),
    last_juz       integer NOT NULL CHECK (last_juz BETWEEN first_juz AND 30),
    mark           integer NOT NULL CHECK (mark BETWEEN 0 AND 100),
    passed         boolean NOT NULL,
    note           text NOT NULL DEFAULT '' CHECK (length(note) <= 300),
    submission_key text NOT NULL CHECK (length(submission_key) BETWEEN 1 AND 64),
    recorded_by    uuid NOT NULL,
    recorded_at    timestamptz NOT NULL,
    voided_at      timestamptz,
    voided_by      uuid,
    void_reason    text CHECK (length(void_reason) BETWEEN 1 AND 300),
    CHECK (num_nonnulls(voided_at, voided_by, void_reason) IN (0, 3)),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, student_id, submission_key),
    FOREIGN KEY (unit_id, halaqah_id) REFERENCES halaqah (unit_id, id)
);
CREATE INDEX juz_exam_student ON juz_exam (unit_id, student_id, held_on DESC);

CREATE TABLE goal (
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id uuid NOT NULL,
    juz        integer NOT NULL CHECK (juz BETWEEN 1 AND 30),
    due_on     date NOT NULL,
    set_by     uuid NOT NULL,
    set_at     timestamptz NOT NULL,
    PRIMARY KEY (unit_id, student_id)
);

-- Only the unit of the request: a scope that reads several units, such as the board's, gets nothing.
-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['halaqah', 'membership', 'deposit', 'juz_exam', 'goal'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I TO cendekia_app USING (unit_id = (SELECT tenancy.current_unit()))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
    END LOOP;
END
$$;
-- +goose StatementEnd

GRANT USAGE ON SCHEMA tahfizh TO cendekia_app, cendekia_family;
GRANT SELECT, INSERT ON halaqah, membership, deposit, juz_exam, goal TO cendekia_app;
GRANT UPDATE (name, staff_id, archived, version) ON halaqah TO cendekia_app;
GRANT UPDATE (left_at, left_by) ON membership TO cendekia_app;
GRANT UPDATE (voided_at, voided_by, void_reason) ON deposit, juz_exam TO cendekia_app;
GRANT UPDATE (juz, due_on, set_by, set_at), DELETE ON goal TO cendekia_app;

-- A family gets answers about its own child, never the tables: voided records and reasons stay with the school.
CREATE POLICY deposit_family ON deposit FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()));
CREATE POLICY juz_exam_family ON juz_exam FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()));
CREATE POLICY goal_family ON goal FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()));

CREATE FUNCTION family_deposits() RETURNS TABLE (id uuid, heard_on date, kind text, fluency text, first_verse integer, last_verse integer, note text, recorded_at timestamptz)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = tahfizh, pg_temp
    AS $$
SELECT d.id, d.heard_on, d.kind, d.fluency, d.first_verse, d.last_verse, d.note, d.recorded_at
FROM tahfizh.deposit d
WHERE d.unit_id = (SELECT tenancy.family_unit()) AND d.student_id = (SELECT tenancy.family_child()) AND d.voided_at IS NULL
ORDER BY d.heard_on DESC, d.recorded_at DESC, d.id
$$;

CREATE FUNCTION family_exams() RETURNS TABLE (id uuid, held_on date, first_juz integer, last_juz integer, mark integer, passed boolean, note text)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = tahfizh, pg_temp
    AS $$
SELECT e.id, e.held_on, e.first_juz, e.last_juz, e.mark, e.passed, e.note
FROM tahfizh.juz_exam e
WHERE e.unit_id = (SELECT tenancy.family_unit()) AND e.student_id = (SELECT tenancy.family_child()) AND e.voided_at IS NULL
ORDER BY e.held_on DESC, e.recorded_at DESC, e.id
$$;

CREATE FUNCTION family_goal() RETURNS TABLE (juz integer, due_on date)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = tahfizh, pg_temp
    AS $$
SELECT g.juz, g.due_on FROM tahfizh.goal g
WHERE g.unit_id = (SELECT tenancy.family_unit()) AND g.student_id = (SELECT tenancy.family_child())
$$;
REVOKE ALL ON FUNCTION family_deposits(), family_exams(), family_goal() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION family_deposits(), family_exams(), family_goal() TO cendekia_family;

-- +goose Down
DROP FUNCTION family_deposits(), family_exams(), family_goal();
DROP TABLE goal, juz_exam, deposit, membership, halaqah;
REVOKE USAGE ON SCHEMA tahfizh FROM cendekia_app, cendekia_family;
