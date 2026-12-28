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

-- The books pupils learn to read from, in the school's order. One that is no longer used stays for the records about it.
CREATE TABLE book (
    id       uuid PRIMARY KEY,
    unit_id  uuid NOT NULL DEFAULT tenancy.current_unit(),
    name     text NOT NULL CHECK (length(name) BETWEEN 1 AND 60),
    pages    integer NOT NULL CHECK (pages BETWEEN 1 AND 700),
    place    integer NOT NULL CHECK (place > 0),
    archived boolean NOT NULL DEFAULT false,
    UNIQUE (unit_id, id)
);

-- What a teacher heard: verses, numbered from 1 to 6236 through the whole Quran, or pages of a book the pupil read.
-- A row is never changed, only voided.
CREATE TABLE deposit (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id     uuid NOT NULL,
    halaqah_id     uuid NOT NULL,
    staff_id       uuid,
    heard_on       date NOT NULL,
    kind           text NOT NULL CHECK (kind IN ('new', 'revision', 'earlier', 'reading')),
    fluency        text NOT NULL CHECK (fluency IN ('fluent', 'hesitant', 'repeat')),
    first_verse    integer CHECK (first_verse BETWEEN 1 AND 6236),
    last_verse     integer CHECK (last_verse BETWEEN first_verse AND 6236),
    book_id        uuid,
    first_page     integer CHECK (first_page > 0),
    last_page      integer CHECK (last_page >= first_page),
    note           text NOT NULL DEFAULT '' CHECK (length(note) <= 300),
    submission_key text NOT NULL CHECK (length(submission_key) BETWEEN 1 AND 64),
    recorded_by    uuid NOT NULL,
    recorded_at    timestamptz NOT NULL,
    voided_at      timestamptz,
    voided_by      uuid,
    void_reason    text CHECK (length(void_reason) BETWEEN 1 AND 300),
    CHECK (num_nonnulls(voided_at, voided_by, void_reason) IN (0, 3)),
    CHECK (kind <> 'earlier' OR fluency <> 'repeat'),
    CHECK (num_nonnulls(first_verse, last_verse) = 2 AND num_nonnulls(book_id, first_page, last_page) = 0
        OR kind = 'reading' AND num_nonnulls(first_verse, last_verse) = 0 AND num_nonnulls(book_id, first_page, last_page) = 3),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, student_id, submission_key),
    FOREIGN KEY (unit_id, halaqah_id) REFERENCES halaqah (unit_id, id),
    FOREIGN KEY (unit_id, book_id) REFERENCES book (unit_id, id)
);
CREATE INDEX deposit_student ON deposit (unit_id, student_id, heard_on DESC, recorded_at DESC);

-- A test of whole juz, or of a book before the pupil goes on to the next one.
CREATE TABLE exam (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id     uuid NOT NULL,
    halaqah_id     uuid NOT NULL,
    staff_id       uuid,
    held_on        date NOT NULL,
    book_id        uuid,
    first_juz      integer CHECK (first_juz BETWEEN 1 AND 30),
    last_juz       integer CHECK (last_juz BETWEEN first_juz AND 30),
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
    CHECK (num_nonnulls(first_juz, last_juz) = CASE WHEN book_id IS NULL THEN 2 ELSE 0 END),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, student_id, submission_key),
    FOREIGN KEY (unit_id, halaqah_id) REFERENCES halaqah (unit_id, id),
    FOREIGN KEY (unit_id, book_id) REFERENCES book (unit_id, id)
);
CREATE INDEX exam_student ON exam (unit_id, student_id, held_on DESC);

-- What a pupil should know by a day: verses by heart, a page of a book, or both.
CREATE TABLE goal (
    unit_id     uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id  uuid NOT NULL,
    first_verse integer CHECK (first_verse BETWEEN 1 AND 6236),
    last_verse  integer CHECK (last_verse BETWEEN first_verse AND 6236),
    book_id     uuid,
    page        integer CHECK (page > 0),
    due_on      date NOT NULL,
    set_by      uuid NOT NULL,
    set_at      timestamptz NOT NULL,
    PRIMARY KEY (unit_id, student_id),
    CHECK ((first_verse IS NULL) = (last_verse IS NULL) AND (book_id IS NULL) = (page IS NULL)),
    CHECK (first_verse IS NOT NULL OR book_id IS NOT NULL),
    FOREIGN KEY (unit_id, book_id) REFERENCES book (unit_id, id)
);

-- Only the unit of the request: a scope that reads several units, such as the board's, gets nothing.
-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['halaqah', 'membership', 'book', 'deposit', 'exam', 'goal'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I TO cendekia_app USING (unit_id = (SELECT tenancy.current_unit()))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
    END LOOP;
END
$$;
-- +goose StatementEnd

GRANT USAGE ON SCHEMA tahfizh TO cendekia_app, cendekia_family;
GRANT SELECT, INSERT ON halaqah, membership, book, deposit, exam, goal TO cendekia_app;
GRANT UPDATE (name, staff_id, archived, version) ON halaqah TO cendekia_app;
GRANT UPDATE (left_at, left_by) ON membership TO cendekia_app;
GRANT UPDATE (name, pages, place, archived) ON book TO cendekia_app;
GRANT UPDATE (voided_at, voided_by, void_reason) ON deposit, exam TO cendekia_app;
GRANT UPDATE (first_verse, last_verse, book_id, page, due_on, set_by, set_at), DELETE ON goal TO cendekia_app;

-- A family gets answers about its own child, never the tables: voided records and reasons stay with the school.
CREATE POLICY deposit_family ON deposit FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()));
CREATE POLICY exam_family ON exam FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()));
CREATE POLICY goal_family ON goal FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()));
CREATE POLICY book_family ON book FOR SELECT TO CURRENT_USER USING (unit_id = (SELECT tenancy.family_unit()));

CREATE FUNCTION family_books() RETURNS TABLE (id uuid, name text, pages integer, archived boolean)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = tahfizh, pg_temp
    AS $$
SELECT b.id, b.name, b.pages, b.archived FROM tahfizh.book b
WHERE b.unit_id = (SELECT tenancy.family_unit()) AND (SELECT tenancy.family_child()) IS NOT NULL
ORDER BY b.place, b.id
$$;

CREATE FUNCTION family_deposits() RETURNS TABLE (id uuid, heard_on date, kind text, fluency text, first_verse integer, last_verse integer, book_id uuid, first_page integer, last_page integer, note text, recorded_at timestamptz)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = tahfizh, pg_temp
    AS $$
SELECT d.id, d.heard_on, d.kind, d.fluency, d.first_verse, d.last_verse, d.book_id, d.first_page, d.last_page, d.note, d.recorded_at
FROM tahfizh.deposit d
WHERE d.unit_id = (SELECT tenancy.family_unit()) AND d.student_id = (SELECT tenancy.family_child()) AND d.voided_at IS NULL
ORDER BY d.heard_on DESC, d.recorded_at DESC, d.id DESC
$$;

CREATE FUNCTION family_exams() RETURNS TABLE (id uuid, held_on date, book_id uuid, first_juz integer, last_juz integer, mark integer, passed boolean, note text, recorded_at timestamptz)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = tahfizh, pg_temp
    AS $$
SELECT e.id, e.held_on, e.book_id, e.first_juz, e.last_juz, e.mark, e.passed, e.note, e.recorded_at
FROM tahfizh.exam e
WHERE e.unit_id = (SELECT tenancy.family_unit()) AND e.student_id = (SELECT tenancy.family_child()) AND e.voided_at IS NULL
ORDER BY e.held_on DESC, e.recorded_at DESC, e.id DESC
$$;

CREATE FUNCTION family_goal() RETURNS TABLE (first_verse integer, last_verse integer, book_id uuid, page integer, due_on date)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = tahfizh, pg_temp
    AS $$
SELECT g.first_verse, g.last_verse, g.book_id, g.page, g.due_on FROM tahfizh.goal g
WHERE g.unit_id = (SELECT tenancy.family_unit()) AND g.student_id = (SELECT tenancy.family_child())
$$;
REVOKE ALL ON FUNCTION family_books(), family_deposits(), family_exams(), family_goal() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION family_books(), family_deposits(), family_exams(), family_goal() TO cendekia_family;

-- +goose Down
DROP FUNCTION family_books(), family_deposits(), family_exams(), family_goal();
DROP TABLE goal, exam, deposit, book, membership, halaqah;
REVOKE USAGE ON SCHEMA tahfizh FROM cendekia_app, cendekia_family;
