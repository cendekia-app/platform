-- +goose Up
CREATE TABLE accreditation (
    unit_id    uuid PRIMARY KEY DEFAULT tenancy.current_unit(),
    number     text NOT NULL CHECK (length(number) BETWEEN 1 AND 100),
    valid_until date NOT NULL,
    version    integer NOT NULL CHECK (version > 0),
    set_by     uuid NOT NULL,
    set_at     timestamptz NOT NULL
);

-- Materials are saved and read with their programme, so they are part of its row. A score names one by its ID.
CREATE TABLE programme (
    id        uuid PRIMARY KEY,
    unit_id   uuid NOT NULL DEFAULT tenancy.current_unit(),
    name      text NOT NULL CHECK (length(name) BETWEEN 1 AND 120),
    kind      text NOT NULL CHECK (kind IN ('skill', 'tutoring', 'life_skill', 'paket_a', 'paket_b', 'paket_c')),
    materials jsonb NOT NULL CHECK (jsonb_typeof(materials) = 'array' AND jsonb_array_length(materials) BETWEEN 1 AND 30),
    pass      integer NOT NULL CHECK (pass BETWEEN 0 AND 100),
    share     integer NOT NULL CHECK (share BETWEEN 0 AND 100),
    credits   integer CHECK (credits IS NULL OR credits BETWEEN 1 AND 999 AND kind IN ('paket_a', 'paket_b', 'paket_c')), -- the load in SKK
    archived  boolean NOT NULL DEFAULT false,
    version   integer NOT NULL CHECK (version > 0),
    UNIQUE (unit_id, id)
);
CREATE UNIQUE INDEX programme_name ON programme (unit_id, lower(name)) WHERE NOT archived;

CREATE TABLE cohort (
    id           uuid PRIMARY KEY,
    unit_id      uuid NOT NULL DEFAULT tenancy.current_unit(),
    programme_id uuid NOT NULL,
    name         text NOT NULL CHECK (length(name) BETWEEN 1 AND 120),
    starts_on    date NOT NULL,
    ends_on      date CHECK (ends_on >= starts_on),
    places       integer CHECK (places BETWEEN 1 AND 500),
    version      integer NOT NULL CHECK (version > 0),
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, programme_id) REFERENCES programme (unit_id, id)
);
CREATE UNIQUE INDEX cohort_name ON cohort (unit_id, programme_id, lower(name));

-- left_on is the first day the learner is no longer in the group.
CREATE TABLE learner (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    cohort_id  uuid NOT NULL,
    student_id uuid NOT NULL,
    joined_on  date NOT NULL,
    left_on    date CHECK (left_on >= joined_on),
    reason     text CHECK (length(reason) BETWEEN 1 AND 300),
    version    integer NOT NULL DEFAULT 1 CHECK (version > 0),
    added_by   uuid NOT NULL,
    added_at   timestamptz NOT NULL,
    ended_by   uuid,
    ended_at   timestamptz,
    CHECK (num_nonnulls(left_on, reason, ended_by, ended_at) IN (0, 4)),
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, cohort_id) REFERENCES cohort (unit_id, id)
);
CREATE UNIQUE INDEX learner_now ON learner (unit_id, cohort_id, student_id) WHERE left_on IS NULL;
CREATE INDEX learner_student ON learner (unit_id, student_id);

-- begins counts minutes from midnight. version is that of the attendance: 0 before anybody recorded it.
CREATE TABLE session (
    id           uuid PRIMARY KEY,
    unit_id      uuid NOT NULL DEFAULT tenancy.current_unit(),
    cohort_id    uuid NOT NULL,
    day          date NOT NULL,
    begins       integer NOT NULL CHECK (begins BETWEEN 0 AND 1439),
    minutes      integer NOT NULL CHECK (minutes BETWEEN 10 AND 600 AND begins + minutes <= 1440),
    mode         text NOT NULL CHECK (mode IN ('face_to_face', 'tutorial', 'independent')),
    tutor_id     uuid NOT NULL,
    topic        text NOT NULL DEFAULT '' CHECK (length(topic) <= 200),
    place        text NOT NULL DEFAULT '' CHECK (length(place) <= 120),
    version      integer NOT NULL DEFAULT 0 CHECK (version >= 0),
    planned_by   uuid NOT NULL,
    planned_at   timestamptz NOT NULL,
    recorded_by  uuid,
    recorded_at  timestamptz,
    cancelled_by uuid,
    cancelled_at timestamptz,
    reason       text CHECK (length(reason) BETWEEN 1 AND 300),
    CHECK (num_nonnulls(recorded_by, recorded_at) = CASE WHEN version > 0 THEN 2 ELSE 0 END),
    CHECK (num_nonnulls(cancelled_by, cancelled_at, reason) IN (0, 3)),
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, cohort_id) REFERENCES cohort (unit_id, id)
);
CREATE INDEX session_cohort ON session (unit_id, cohort_id, day, begins);
CREATE INDEX session_tutor ON session (unit_id, tutor_id, day) WHERE cancelled_at IS NULL;

CREATE TABLE attendance (
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    session_id uuid NOT NULL,
    learner_id uuid NOT NULL,
    status     text NOT NULL CHECK (status IN ('present', 'excused', 'absent')),
    PRIMARY KEY (unit_id, session_id, learner_id),
    FOREIGN KEY (unit_id, session_id) REFERENCES session (unit_id, id),
    FOREIGN KEY (unit_id, learner_id) REFERENCES learner (unit_id, id)
);
CREATE INDEX attendance_learner ON attendance (unit_id, learner_id);

CREATE TABLE score (
    unit_id     uuid NOT NULL DEFAULT tenancy.current_unit(),
    learner_id  uuid NOT NULL,
    material_id uuid NOT NULL,
    score       integer NOT NULL CHECK (score BETWEEN 0 AND 100),
    scored_by   uuid NOT NULL,
    scored_at   timestamptz NOT NULL,
    PRIMARY KEY (unit_id, learner_id, material_id),
    FOREIGN KEY (unit_id, learner_id) REFERENCES learner (unit_id, id)
);

-- content is what the certificate said on the day of issue. The application has no right to change it.
CREATE TABLE certificate (
    id           uuid PRIMARY KEY,
    unit_id      uuid NOT NULL DEFAULT tenancy.current_unit(),
    learner_id   uuid NOT NULL,
    number       text NOT NULL CHECK (length(number) BETWEEN 1 AND 100),
    kind         text NOT NULL CHECK (kind IN ('competency', 'completion')),
    issued_on    date NOT NULL,
    content      jsonb NOT NULL CHECK (jsonb_typeof(content) = 'object'),
    issued_by    uuid NOT NULL,
    issued_at    timestamptz NOT NULL,
    cancelled_by uuid,
    cancelled_at timestamptz,
    reason       text CHECK (length(reason) BETWEEN 1 AND 300),
    CHECK (num_nonnulls(cancelled_by, cancelled_at, reason) IN (0, 3)),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, number),
    FOREIGN KEY (unit_id, learner_id) REFERENCES learner (unit_id, id)
);
CREATE UNIQUE INDEX certificate_now ON certificate (unit_id, learner_id) WHERE cancelled_at IS NULL;

-- Only the unit of the request: a scope that reads several units, such as the board's, gets nothing.
-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['accreditation', 'programme', 'cohort', 'learner', 'session', 'attendance', 'score', 'certificate'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I TO cendekia_app USING (unit_id = (SELECT tenancy.current_unit()))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
        -- The functions below run as the owner, and see one unit too.
        CONTINUE WHEN t IN ('accreditation', 'learner');
        EXECUTE format('CREATE POLICY %I ON %I FOR SELECT TO CURRENT_USER USING (unit_id = (SELECT tenancy.family_unit()))', t || '_family', t);
    END LOOP;
END
$$;
-- +goose StatementEnd
CREATE POLICY learner_family ON learner FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()));

GRANT USAGE ON SCHEMA course TO cendekia_app, cendekia_family;
GRANT SELECT, INSERT ON accreditation, programme, cohort, learner, session, attendance, score, certificate TO cendekia_app;
GRANT UPDATE (number, valid_until, version, set_by, set_at) ON accreditation TO cendekia_app;
GRANT UPDATE (name, kind, materials, pass, share, credits, archived, version) ON programme TO cendekia_app;
GRANT UPDATE (name, starts_on, ends_on, places, version) ON cohort TO cendekia_app;
GRANT UPDATE (left_on, reason, version, ended_by, ended_at) ON learner TO cendekia_app;
GRANT UPDATE (version, recorded_by, recorded_at, cancelled_by, cancelled_at, reason) ON session TO cendekia_app;
GRANT UPDATE (status) ON attendance TO cendekia_app;
GRANT UPDATE (score, scored_by, scored_at), DELETE ON score TO cendekia_app;
GRANT UPDATE (cancelled_by, cancelled_at, reason) ON certificate TO cendekia_app;

-- A guardian or a learner gets answers about the child of the request, never the tables: nobody else in the group, no
-- cancelled certificate and no reason somebody left.
CREATE FUNCTION family_courses() RETURNS TABLE (id uuid, joined_on date, left_on date, cohort_id uuid, cohort text, starts_on date, ends_on date,
    programme text, kind text, materials jsonb, pass integer, share integer, credits integer)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = course, pg_temp
    AS $$
SELECT l.id, l.joined_on, l.left_on, c.id, c.name, c.starts_on, c.ends_on, p.name, p.kind, p.materials, p.pass, p.share, p.credits
FROM course.learner l JOIN course.cohort c ON (c.unit_id, c.id) = (l.unit_id, l.cohort_id) JOIN course.programme p ON (p.unit_id, p.id) = (c.unit_id, c.programme_id)
WHERE l.unit_id = (SELECT tenancy.family_unit()) AND l.student_id = (SELECT tenancy.family_child())
ORDER BY l.joined_on DESC, l.id
$$;

CREATE FUNCTION family_sessions() RETURNS TABLE (learner_id uuid, id uuid, day date, begins integer, minutes integer, mode text, topic text, place text, version integer, status text)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = course, pg_temp
    AS $$
SELECT l.id, s.id, s.day, s.begins, s.minutes, s.mode, s.topic, s.place, s.version, coalesce(a.status, '')
FROM course.learner l JOIN course.session s ON (s.unit_id, s.cohort_id) = (l.unit_id, l.cohort_id) AND s.day >= l.joined_on AND (l.left_on IS NULL OR s.day < l.left_on)
    LEFT JOIN course.attendance a ON (a.unit_id, a.session_id, a.learner_id) = (l.unit_id, s.id, l.id)
WHERE l.unit_id = (SELECT tenancy.family_unit()) AND l.student_id = (SELECT tenancy.family_child()) AND s.cancelled_at IS NULL
ORDER BY s.day, s.begins, s.id
$$;

CREATE FUNCTION family_scores() RETURNS TABLE (learner_id uuid, material_id uuid, score integer)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = course, pg_temp
    AS $$
SELECT l.id, x.material_id, x.score
FROM course.learner l JOIN course.score x ON (x.unit_id, x.learner_id) = (l.unit_id, l.id)
WHERE l.unit_id = (SELECT tenancy.family_unit()) AND l.student_id = (SELECT tenancy.family_child())
$$;

CREATE FUNCTION family_certificates() RETURNS TABLE (id uuid, learner_id uuid, number text, kind text, issued_on date, content jsonb)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = course, pg_temp
    AS $$
SELECT x.id, l.id, x.number, x.kind, x.issued_on, x.content
FROM course.learner l JOIN course.certificate x ON (x.unit_id, x.learner_id) = (l.unit_id, l.id)
WHERE l.unit_id = (SELECT tenancy.family_unit()) AND l.student_id = (SELECT tenancy.family_child()) AND x.cancelled_at IS NULL
$$;
REVOKE ALL ON FUNCTION family_courses(), family_sessions(), family_scores(), family_certificates() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION family_courses(), family_sessions(), family_scores(), family_certificates() TO cendekia_family;

-- +goose Down
DROP FUNCTION family_courses(), family_sessions(), family_scores(), family_certificates();
DROP TABLE certificate, score, attendance, session, learner, cohort, programme, accreditation;
REVOKE USAGE ON SCHEMA course FROM cendekia_app, cendekia_family;
