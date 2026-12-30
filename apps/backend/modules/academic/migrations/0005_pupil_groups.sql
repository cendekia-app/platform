-- +goose Up
-- The version of a class's divisions into pupil groups.
CREATE TABLE class_grouping (
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    class_group_id uuid NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    PRIMARY KEY (unit_id, class_group_id)
);

-- One group of a division, such as one religion or language level. Groups of a division can share an hour. A removed
-- group stays for its journals.
CREATE TABLE pupil_group (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    class_group_id uuid NOT NULL,
    division_id    uuid NOT NULL,
    division       text NOT NULL CHECK (length(division) BETWEEN 2 AND 40 AND division = btrim(division)),
    name           text NOT NULL CHECK (length(name) BETWEEN 1 AND 40 AND name = btrim(name)),
    teaching_id    uuid NOT NULL,
    staff_id       uuid NOT NULL,
    active         boolean NOT NULL DEFAULT true,
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, id, division_id),
    FOREIGN KEY (unit_id, teaching_id) REFERENCES teaching (unit_id, id)
);
CREATE INDEX pupil_group_class ON pupil_group (unit_id, class_group_id);

-- A pupil is in at most one group of a division.
CREATE TABLE group_member (
    unit_id     uuid NOT NULL DEFAULT tenancy.current_unit(),
    division_id uuid NOT NULL,
    student_id  uuid NOT NULL,
    group_id    uuid NOT NULL,
    PRIMARY KEY (unit_id, division_id, student_id),
    FOREIGN KEY (unit_id, group_id, division_id) REFERENCES pupil_group (unit_id, id, division_id)
);
CREATE INDEX group_member_student ON group_member (unit_id, student_id);

-- Who taught how much from a day on: the timetable of a school year as the last change of that day left it.
CREATE TABLE load_snapshot (
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    school_year_id uuid NOT NULL,
    from_day       date NOT NULL,
    parts          jsonb NOT NULL,
    PRIMARY KEY (unit_id, school_year_id, from_day)
);

-- A lesson without a group is for the whole class, as every lesson before this was.
ALTER TABLE lesson ADD COLUMN group_id uuid,
    DROP CONSTRAINT lesson_pkey,
    ADD CONSTRAINT lesson_slot UNIQUE NULLS NOT DISTINCT (unit_id, class_group_id, weekday, number, group_id),
    ADD FOREIGN KEY (unit_id, group_id) REFERENCES pupil_group (unit_id, id);
ALTER TABLE journal_entry ADD COLUMN group_id uuid,
    DROP CONSTRAINT journal_entry_unit_id_teaching_id_taught_on_first_hour_key,
    ADD CONSTRAINT journal_entry_lesson UNIQUE NULLS NOT DISTINCT (unit_id, teaching_id, group_id, taught_on, first_hour),
    ADD FOREIGN KEY (unit_id, group_id) REFERENCES pupil_group (unit_id, id);

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['class_grouping', 'pupil_group', 'group_member', 'load_snapshot'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I USING (unit_id = (SELECT tenancy.current_unit())
            OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
    END LOOP;
END
$$;
-- +goose StatementEnd

GRANT SELECT, INSERT ON class_grouping, pupil_group, group_member, load_snapshot TO cendekia_app;
GRANT DELETE ON group_member TO cendekia_app;
GRANT UPDATE (version) ON class_grouping TO cendekia_app;
GRANT UPDATE (division, name, staff_id, active) ON pupil_group TO cendekia_app;
GRANT UPDATE (parts) ON load_snapshot TO cendekia_app;

-- A family reads the week of the child's class today: lessons of the whole class and of the child's own groups.
GRANT USAGE ON SCHEMA academic TO cendekia_family;
GRANT SELECT (unit_id, school_year_id, weekday, number, starts_at, ends_at) ON lesson_hour TO cendekia_family;
GRANT SELECT (unit_id, class_group_id, school_year_id, weekday, number, teaching_id, group_id) ON lesson TO cendekia_family;
GRANT SELECT (unit_id, id, class_group_id, subject_id) ON teaching TO cendekia_family;
GRANT SELECT (unit_id, id, name) ON subject TO cendekia_family;
GRANT SELECT (unit_id, id, class_group_id, name) ON pupil_group TO cendekia_family;
GRANT SELECT (unit_id, student_id, group_id) ON group_member TO cendekia_family;
CREATE POLICY group_member_family ON group_member FOR SELECT TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()));
CREATE POLICY pupil_group_family ON pupil_group FOR SELECT TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND class_group_id = (SELECT tenancy.family_class()));
CREATE POLICY lesson_family ON lesson FOR SELECT TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND class_group_id = (SELECT tenancy.family_class())
        AND (group_id IS NULL OR group_id IN (SELECT m.group_id FROM academic.group_member m
            WHERE m.unit_id = tenancy.family_unit() AND m.student_id = tenancy.family_child())));
CREATE POLICY lesson_hour_family ON lesson_hour FOR SELECT TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()));
CREATE POLICY teaching_family ON teaching FOR SELECT TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND class_group_id = (SELECT tenancy.family_class()));
CREATE POLICY subject_family ON subject FOR SELECT TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()));

-- +goose Down
DROP POLICY subject_family ON subject;
DROP POLICY teaching_family ON teaching;
DROP POLICY lesson_hour_family ON lesson_hour;
DROP POLICY lesson_family ON lesson;
REVOKE ALL ON lesson_hour, lesson, teaching, subject FROM cendekia_family;
REVOKE USAGE ON SCHEMA academic FROM cendekia_family;
ALTER TABLE journal_entry DROP COLUMN group_id,
    ADD UNIQUE (unit_id, teaching_id, taught_on, first_hour);
ALTER TABLE lesson DROP COLUMN group_id,
    ADD PRIMARY KEY (unit_id, class_group_id, weekday, number);
DROP TABLE load_snapshot, group_member, pupil_group, class_grouping;
