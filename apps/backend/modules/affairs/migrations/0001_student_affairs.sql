-- +goose Up
-- The school's own rules as one document: what counts how much, and what follows from how many points.
CREATE TABLE conduct_policy (
    unit_id uuid PRIMARY KEY DEFAULT tenancy.current_unit(),
    rules   jsonb NOT NULL CHECK (jsonb_typeof(rules) = 'array'),
    steps   jsonb NOT NULL CHECK (jsonb_typeof(steps) = 'array'),
    version integer NOT NULL DEFAULT 1 CHECK (version > 0)
);

-- A report keeps the rule, points and class as they were on the day.
CREATE TABLE incident (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id     uuid NOT NULL,
    class_group_id uuid NOT NULL,
    class_name     text NOT NULL,
    school_year_id uuid NOT NULL,
    happened_on    date NOT NULL,
    rule_id        uuid NOT NULL,
    rule_title     text NOT NULL CHECK (length(rule_title) BETWEEN 1 AND 200),
    points         smallint NOT NULL CHECK (points BETWEEN 0 AND 100),
    note           text NOT NULL CHECK (length(note) BETWEEN 1 AND 2000),
    recorded_by    uuid NOT NULL,
    submission_key text NOT NULL,
    request_hash   bytea NOT NULL,
    created_at     timestamptz NOT NULL,
    outcome        text CHECK (outcome IN ('confirmed', 'unfounded', 'referred')),
    guidance       text NOT NULL DEFAULT '' CHECK (length(guidance) <= 2000),
    concluded_by   uuid,
    concluded_at   timestamptz,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    CHECK ((outcome IS NULL) = (concluded_by IS NULL) AND (outcome IS NULL) = (concluded_at IS NULL)),
    CHECK (outcome IS DISTINCT FROM 'confirmed' OR guidance <> ''),
    UNIQUE (unit_id, recorded_by, submission_key)
);
CREATE INDEX incident_list ON incident (unit_id, id DESC);
CREATE INDEX incident_student ON incident (unit_id, student_id, id DESC);

CREATE TABLE achievement (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    title          text NOT NULL CHECK (length(title) BETWEEN 1 AND 150),
    organiser      text NOT NULL DEFAULT '' CHECK (length(organiser) <= 150),
    level          text NOT NULL CHECK (level IN ('school', 'subdistrict', 'district', 'province', 'national', 'international')),
    field          text NOT NULL CHECK (field IN ('academic', 'sport', 'art', 'religion', 'other')),
    achieved_on    date NOT NULL,
    recorded_by    uuid NOT NULL,
    submission_key text NOT NULL,
    request_hash   bytea NOT NULL,
    created_at     timestamptz NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, recorded_by, submission_key)
);

CREATE TABLE achievement_pupil (
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    achievement_id uuid NOT NULL,
    student_id     uuid NOT NULL,
    class_name     text NOT NULL,
    PRIMARY KEY (unit_id, achievement_id, student_id),
    FOREIGN KEY (unit_id, achievement_id) REFERENCES achievement (unit_id, id) ON DELETE CASCADE
);
CREATE INDEX achievement_pupil_student ON achievement_pupil (unit_id, student_id);

CREATE TABLE club (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    name           text NOT NULL CHECK (length(name) BETWEEN 1 AND 60),
    coach_id       uuid NOT NULL,
    weekday        smallint NOT NULL CHECK (weekday BETWEEN 1 AND 7),
    starts_at      text NOT NULL CHECK (starts_at ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'),
    ends_at        text NOT NULL CHECK (ends_at ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$' AND ends_at > starts_at),
    place          text NOT NULL DEFAULT '' CHECK (length(place) <= 100),
    archived       boolean NOT NULL DEFAULT false,
    recorded_by    uuid NOT NULL,
    submission_key text NOT NULL,
    request_hash   bytea NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, recorded_by, submission_key)
);

CREATE TABLE club_member (
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    club_id    uuid NOT NULL,
    student_id uuid NOT NULL,
    PRIMARY KEY (unit_id, club_id, student_id),
    FOREIGN KEY (unit_id, club_id) REFERENCES club (unit_id, id)
);

CREATE TABLE club_meeting (
    unit_id     uuid NOT NULL DEFAULT tenancy.current_unit(),
    club_id     uuid NOT NULL,
    held_on     date NOT NULL,
    activity    text NOT NULL DEFAULT '' CHECK (length(activity) <= 300),
    recorded_by uuid NOT NULL,
    PRIMARY KEY (unit_id, club_id, held_on),
    FOREIGN KEY (unit_id, club_id) REFERENCES club (unit_id, id)
);

CREATE TABLE club_attendance (
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    club_id    uuid NOT NULL,
    held_on    date NOT NULL,
    student_id uuid NOT NULL,
    state      text NOT NULL CHECK (state IN ('present', 'excused', 'absent')),
    PRIMARY KEY (unit_id, club_id, held_on, student_id),
    FOREIGN KEY (unit_id, club_id, held_on) REFERENCES club_meeting (unit_id, club_id, held_on) ON DELETE CASCADE
);

CREATE TABLE counselling_note (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id     uuid NOT NULL,
    counsellor_id  uuid NOT NULL,
    held_on        date NOT NULL,
    field          text NOT NULL CHECK (field IN ('personal', 'social', 'learning', 'career')),
    note           text NOT NULL CHECK (length(note) BETWEEN 1 AND 10000),
    follow_up      text NOT NULL DEFAULT '' CHECK (length(follow_up) <= 2000),
    follow_up_on   date CHECK (follow_up_on >= held_on),
    submission_key text NOT NULL,
    request_hash   bytea NOT NULL,
    created_at     timestamptz NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, counsellor_id, submission_key)
);
CREATE INDEX counselling_note_student ON counselling_note (unit_id, student_id, held_on DESC, id DESC);

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['conduct_policy', 'incident', 'achievement', 'achievement_pupil', 'club', 'club_member', 'club_meeting', 'club_attendance'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I USING (unit_id = (SELECT tenancy.current_unit())
            OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
    END LOOP;
END
$$;
-- +goose StatementEnd

-- Counselling notes: the unit itself only, so no foundation scope reads them, and only in a transaction in which affairs
-- checked that the caller is a counsellor.
ALTER TABLE counselling_note ENABLE ROW LEVEL SECURITY;
ALTER TABLE counselling_note FORCE ROW LEVEL SECURITY;
CREATE POLICY counselling_note_tenant ON counselling_note
    USING (unit_id = (SELECT tenancy.current_unit())) WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE POLICY counselling_note_counsellor ON counselling_note AS RESTRICTIVE
    USING ((SELECT current_setting('affairs.counsellor', true)) = 'on')
    WITH CHECK ((SELECT current_setting('affairs.counsellor', true)) = 'on');

GRANT USAGE ON SCHEMA affairs TO cendekia_app;
GRANT SELECT, INSERT ON conduct_policy, incident, achievement, achievement_pupil, club, club_member, club_meeting, club_attendance, counselling_note TO cendekia_app;
GRANT UPDATE (rules, steps, version) ON conduct_policy TO cendekia_app;
GRANT UPDATE (student_id, class_group_id, class_name, school_year_id, happened_on, rule_id, rule_title, points, note, outcome, guidance, concluded_by, concluded_at, version) ON incident TO cendekia_app;
GRANT UPDATE (title, organiser, level, field, achieved_on, version), DELETE ON achievement TO cendekia_app;
GRANT DELETE ON achievement_pupil, club_member, club_meeting, club_attendance TO cendekia_app;
GRANT UPDATE (name, coach_id, weekday, starts_at, ends_at, place, archived, version) ON club TO cendekia_app;
GRANT UPDATE (activity, recorded_by) ON club_meeting TO cendekia_app;
GRANT UPDATE (held_on, field, note, follow_up, follow_up_on, version) ON counselling_note TO cendekia_app;
