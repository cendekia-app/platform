-- +goose Up
-- The version of a school year's lesson hours.
CREATE TABLE school_week (
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    school_year_id uuid NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    PRIMARY KEY (unit_id, school_year_id)
);

-- What fills a school day, in order. A lesson has a number, which the timetable uses; a break has a name.
CREATE TABLE lesson_hour (
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    school_year_id uuid NOT NULL,
    weekday        smallint NOT NULL CHECK (weekday BETWEEN 1 AND 7),
    position       smallint NOT NULL CHECK (position BETWEEN 1 AND 24),
    number         smallint CHECK (number BETWEEN 1 AND 16),
    label          text CHECK (length(label) BETWEEN 2 AND 40 AND label = btrim(label)),
    starts_at      time(0) NOT NULL,
    ends_at        time(0) NOT NULL,
    PRIMARY KEY (unit_id, school_year_id, weekday, position),
    UNIQUE (unit_id, school_year_id, weekday, number),
    CHECK (ends_at > starts_at),
    CHECK ((number IS NULL) <> (label IS NULL)),
    FOREIGN KEY (unit_id, school_year_id) REFERENCES school_week (unit_id, school_year_id)
);

-- The version of a class's timetable. A day before changed_on is not judged by it.
CREATE TABLE timetable (
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    class_group_id uuid NOT NULL,
    changed_on     date NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    PRIMARY KEY (unit_id, class_group_id)
);

-- One lesson hour of a class. The teacher is the one of the teaching row.
CREATE TABLE lesson (
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    class_group_id uuid NOT NULL,
    weekday        smallint NOT NULL,
    number         smallint NOT NULL,
    school_year_id uuid NOT NULL,
    teaching_id    uuid NOT NULL,
    PRIMARY KEY (unit_id, class_group_id, weekday, number),
    FOREIGN KEY (unit_id, class_group_id) REFERENCES timetable (unit_id, class_group_id),
    FOREIGN KEY (unit_id, teaching_id) REFERENCES teaching (unit_id, id),
    FOREIGN KEY (unit_id, school_year_id, weekday, number) REFERENCES lesson_hour (unit_id, school_year_id, weekday, number)
        DEFERRABLE INITIALLY DEFERRED
);
CREATE INDEX lesson_year ON lesson (unit_id, school_year_id, weekday, number);
CREATE INDEX lesson_teaching ON lesson (unit_id, teaching_id);

-- What a teacher wrote about a lesson they gave. It keeps who taught, whatever happens to the timetable.
CREATE TABLE journal_entry (
    id          uuid PRIMARY KEY,
    unit_id     uuid NOT NULL DEFAULT tenancy.current_unit(),
    teaching_id uuid NOT NULL,
    staff_id    uuid NOT NULL,
    taught_on   date NOT NULL,
    first_hour  smallint NOT NULL CHECK (first_hour BETWEEN 1 AND 16),
    last_hour   smallint NOT NULL CHECK (last_hour BETWEEN 1 AND 16),
    outcome     text NOT NULL CHECK (outcome IN ('taught', 'assignment', 'cancelled')),
    topic       text NOT NULL CHECK (length(topic) BETWEEN 3 AND 300),
    note        text NOT NULL DEFAULT '' CHECK (length(note) <= 1000),
    version     integer NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id, teaching_id, taught_on, first_hour),
    CHECK (last_hour >= first_hour),
    FOREIGN KEY (unit_id, teaching_id) REFERENCES teaching (unit_id, id)
);
CREATE INDEX journal_entry_day ON journal_entry (unit_id, taught_on);

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['school_week', 'lesson_hour', 'timetable', 'lesson', 'journal_entry'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I USING (unit_id = (SELECT tenancy.current_unit())
            OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
    END LOOP;
END
$$;
-- +goose StatementEnd

GRANT SELECT, INSERT ON school_week, lesson_hour, timetable, lesson, journal_entry TO cendekia_app;
GRANT DELETE ON lesson_hour, lesson TO cendekia_app;
GRANT UPDATE (version) ON school_week TO cendekia_app;
GRANT UPDATE (version, changed_on) ON timetable TO cendekia_app;
GRANT UPDATE (last_hour, outcome, topic, note, version, updated_at) ON journal_entry TO cendekia_app;

-- +goose Down
DROP TABLE journal_entry, lesson, timetable, lesson_hour, school_week;
