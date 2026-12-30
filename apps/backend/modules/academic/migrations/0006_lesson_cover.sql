-- +goose Up
ALTER TABLE lesson ADD COLUMN room text NOT NULL DEFAULT '' CHECK (length(room)<=100 AND room=btrim(room));
CREATE UNIQUE INDEX lesson_room_slot ON lesson (unit_id,school_year_id,weekday,number,lower(room)) WHERE room <> '';
GRANT SELECT (room) ON lesson TO cendekia_family;

CREATE TABLE lesson_cover (
    school_year_id uuid NOT NULL,
    class_group_id uuid NOT NULL,
    teaching_id uuid NOT NULL,
    group_id uuid,
    staff_id uuid NOT NULL,
    lesson_day date NOT NULL,
    first_hour smallint NOT NULL CHECK (first_hour BETWEEN 1 AND 16),
    last_hour smallint NOT NULL CHECK (last_hour BETWEEN first_hour AND 16),
    status text NOT NULL CHECK (status IN ('regular','vacant','substitute','swap')),
    replacement_id uuid,
    swap_id uuid,
    task text NOT NULL CHECK (length(task)<=300),
    version integer NOT NULL DEFAULT 1 CHECK (version>0),
    CHECK ((status IN ('substitute','swap')) = (replacement_id IS NOT NULL)),
    CHECK ((status = 'swap') = (swap_id IS NOT NULL)),
    CHECK (staff_id <> replacement_id),
    UNIQUE NULLS NOT DISTINCT (unit_id,teaching_id,group_id,lesson_day,first_hour),
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX lesson_cover_day ON lesson_cover (unit_id,school_year_id,lesson_day);

ALTER TABLE lesson_cover ENABLE ROW LEVEL SECURITY;
ALTER TABLE lesson_cover FORCE ROW LEVEL SECURITY;
CREATE POLICY lesson_cover_tenant ON lesson_cover
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON lesson_cover TO cendekia_app;
GRANT UPDATE (staff_id,last_hour,status,replacement_id,swap_id,task,version) ON lesson_cover TO cendekia_app;
GRANT SELECT (unit_id,teaching_id,group_id,lesson_day,first_hour,last_hour,status) ON lesson_cover TO cendekia_family;
CREATE POLICY lesson_cover_family ON lesson_cover FOR SELECT TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND class_group_id = (SELECT tenancy.family_class())
        AND (group_id IS NULL OR group_id IN (SELECT m.group_id FROM group_member m
            WHERE m.unit_id = tenancy.family_unit() AND m.student_id = tenancy.family_child())));

-- +goose Down
DROP TABLE lesson_cover;
ALTER TABLE lesson DROP COLUMN room;
