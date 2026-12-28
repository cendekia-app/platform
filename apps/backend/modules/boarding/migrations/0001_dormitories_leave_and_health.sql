-- +goose Up
CREATE TABLE dormitory (
    id       uuid PRIMARY KEY,
    unit_id  uuid NOT NULL DEFAULT tenancy.current_unit(),
    name     text NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    gender   text NOT NULL CHECK (gender IN ('male', 'female')),
    staff_id uuid NOT NULL,
    archived boolean NOT NULL DEFAULT false,
    version  integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, id)
);
CREATE UNIQUE INDEX dormitory_name ON dormitory (unit_id, lower(name)) WHERE NOT archived;

-- A room that is taken away stays, because earlier stays name it.
CREATE TABLE room (
    id           uuid PRIMARY KEY,
    unit_id      uuid NOT NULL DEFAULT tenancy.current_unit(),
    dormitory_id uuid NOT NULL,
    name         text NOT NULL CHECK (length(name) BETWEEN 1 AND 60),
    beds         integer NOT NULL CHECK (beds BETWEEN 1 AND 100),
    place        integer NOT NULL CHECK (place >= 0),
    archived     boolean NOT NULL DEFAULT false,
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, dormitory_id) REFERENCES dormitory (unit_id, id)
);
CREATE INDEX room_dormitory ON room (unit_id, dormitory_id);

-- One row for each stay in a bed. An ended row stays, so that the school can see who slept where.
CREATE TABLE resident (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id uuid NOT NULL,
    room_id    uuid NOT NULL,
    since      timestamptz NOT NULL,
    since_by   uuid NOT NULL,
    until      timestamptz,
    until_by   uuid,
    CHECK ((until IS NULL) = (until_by IS NULL)),
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, room_id) REFERENCES room (unit_id, id)
);
CREATE UNIQUE INDEX resident_now ON resident (unit_id, student_id) WHERE until IS NULL;
CREATE INDEX resident_room ON resident (unit_id, room_id) WHERE until IS NULL;

-- A time in which every resident of some dormitories may go home. Guardians read the name and the message.
CREATE TABLE holiday (
    id          uuid PRIMARY KEY,
    unit_id     uuid NOT NULL DEFAULT tenancy.current_unit(),
    name        text NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    message     text NOT NULL DEFAULT '' CHECK (length(message) <= 500),
    dormitories uuid[] NOT NULL CHECK (cardinality(dormitories) BETWEEN 1 AND 200),
    from_at     timestamptz NOT NULL,
    due_at      timestamptz NOT NULL,
    cancelled   boolean NOT NULL DEFAULT false,
    version     integer NOT NULL DEFAULT 1 CHECK (version > 0),
    CHECK (due_at > from_at),
    UNIQUE (unit_id, id)
);
CREATE UNIQUE INDEX holiday_once ON holiday (unit_id, lower(name), due_at) WHERE NOT cancelled;

-- A child leaves only with an approval, except to a health facility with staff, or when the school lets everybody go home.
CREATE TABLE leave (
    id                     uuid PRIMARY KEY,
    unit_id                uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id             uuid NOT NULL,
    holiday_id             uuid,
    kind                   text NOT NULL CHECK (kind IN ('home', 'family', 'errand', 'medical', 'holiday')),
    reason                 text NOT NULL CHECK (length(reason) BETWEEN 1 AND 300),
    begins_on              date NOT NULL,
    due_at                 timestamptz NOT NULL,
    company                text NOT NULL CHECK (company IN ('guardian', 'named', 'staff', 'alone')),
    companion_name         text NOT NULL DEFAULT '' CHECK (length(companion_name) <= 150),
    companion_relationship text NOT NULL DEFAULT '' CHECK (companion_relationship IN ('', 'grandparent', 'sibling', 'relative', 'caregiver', 'driver', 'neighbour', 'other')),
    guardian_id            uuid,
    given_via              text CHECK (given_via IN ('portal', 'in_person', 'phone')),
    state                  text NOT NULL CHECK (state IN ('asked', 'approved', 'refused', 'cancelled', 'outside', 'returned')),
    submission_key         text NOT NULL CHECK (length(submission_key) BETWEEN 1 AND 64),
    asked_by               uuid NOT NULL,
    asked_at               timestamptz NOT NULL,
    decided_by             uuid,
    decided_at             timestamptz,
    note                   text NOT NULL DEFAULT '' CHECK (length(note) <= 300),
    cancelled_by           uuid,
    cancelled_at           timestamptz,
    identity_checked       boolean NOT NULL DEFAULT false,
    went_by                uuid,
    went_at                timestamptz,
    back_by                uuid,
    back_at                timestamptz,
    CHECK ((company = 'named') = (companion_name <> '') AND (company = 'named') = (companion_relationship <> '')),
    CHECK (num_nonnulls(guardian_id, given_via) = CASE company WHEN 'staff' THEN 0 ELSE 2 END),
    CHECK (company <> 'staff' OR (kind = 'medical' AND state IN ('outside', 'returned'))),
    CHECK (num_nonnulls(decided_by, decided_at) IN (0, 2) AND num_nonnulls(cancelled_by, cancelled_at) IN (0, 2)
        AND num_nonnulls(went_by, went_at) IN (0, 2) AND num_nonnulls(back_by, back_at) IN (0, 2)),
    CHECK (state NOT IN ('approved', 'refused') OR decided_at IS NOT NULL),
    CHECK (state <> 'refused' OR note <> ''),
    CHECK ((state = 'cancelled') = (cancelled_at IS NOT NULL)),
    CHECK ((state IN ('outside', 'returned')) = (went_at IS NOT NULL)),
    CHECK ((state = 'returned') = (back_at IS NOT NULL)),
    CHECK ((kind = 'holiday') = (holiday_id IS NOT NULL)),
    CHECK (went_at IS NULL OR company = 'staff' OR decided_at IS NOT NULL OR holiday_id IS NOT NULL),
    CHECK (went_at IS NULL OR company <> 'named' OR identity_checked),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, student_id, submission_key),
    FOREIGN KEY (unit_id, holiday_id) REFERENCES holiday (unit_id, id)
);
-- Who fetches the child for a holiday can be named while another leave still waits.
CREATE UNIQUE INDEX leave_waiting ON leave (unit_id, student_id, (holiday_id IS NOT NULL)) WHERE state IN ('asked', 'approved');
CREATE UNIQUE INDEX leave_outside ON leave (unit_id, student_id) WHERE state = 'outside';
CREATE INDEX leave_recent ON leave (unit_id, asked_at DESC);
CREATE INDEX leave_holiday ON leave (unit_id, holiday_id) WHERE holiday_id IS NOT NULL;

-- Who keeps the health post, and since when.
CREATE TABLE health_keeper (
    id       uuid PRIMARY KEY,
    unit_id  uuid NOT NULL DEFAULT tenancy.current_unit(),
    staff_id uuid NOT NULL,
    since    timestamptz NOT NULL,
    since_by uuid NOT NULL,
    until    timestamptz,
    until_by uuid,
    CHECK ((until IS NULL) = (until_by IS NULL)),
    UNIQUE (unit_id, id)
);
CREATE UNIQUE INDEX health_keeper_now ON health_keeper (unit_id, staff_id) WHERE until IS NULL;

-- Health data of children (UU 27/2022, article 4). A visit is never changed, only voided.
CREATE TABLE health_visit (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id     uuid NOT NULL,
    staff_id       uuid NOT NULL,
    visited_at     timestamptz NOT NULL,
    complaint      text NOT NULL CHECK (length(complaint) BETWEEN 1 AND 500),
    care           text NOT NULL CHECK (length(care) BETWEEN 1 AND 500),
    medicine       text NOT NULL DEFAULT '' CHECK (length(medicine) <= 300),
    outcome        text NOT NULL CHECK (outcome IN ('well', 'rest', 'referred')),
    rest_until     date,
    facility       text NOT NULL DEFAULT '' CHECK (length(facility) <= 150),
    submission_key text NOT NULL CHECK (length(submission_key) BETWEEN 1 AND 64),
    recorded_by    uuid NOT NULL,
    recorded_at    timestamptz NOT NULL,
    voided_at      timestamptz,
    voided_by      uuid,
    void_reason    text CHECK (length(void_reason) BETWEEN 1 AND 300),
    CHECK ((outcome = 'referred') = (facility <> '')),
    CHECK (outcome <> 'rest' OR rest_until IS NOT NULL),
    CHECK (outcome <> 'well' OR rest_until IS NULL),
    CHECK (num_nonnulls(voided_at, voided_by, void_reason) IN (0, 3)),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, student_id, submission_key)
);
CREATE INDEX health_visit_student ON health_visit (unit_id, student_id, visited_at DESC);
CREATE INDEX health_visit_recent ON health_visit (unit_id, visited_at DESC);

CREATE TABLE health_note (
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id uuid NOT NULL,
    body       text NOT NULL CHECK (length(body) <= 1000),
    version    integer NOT NULL DEFAULT 1 CHECK (version > 0),
    updated_by uuid NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (unit_id, student_id)
);

-- Only the unit of the request: a scope that reads several units, such as the board's, gets nothing.
-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['dormitory', 'room', 'resident', 'holiday', 'leave', 'health_keeper', 'health_visit', 'health_note'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I TO cendekia_app USING (unit_id = (SELECT tenancy.current_unit()))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
    END LOOP;
    -- Health records open only for somebody who keeps the health post at this moment.
    FOREACH t IN ARRAY ARRAY['health_visit', 'health_note'] LOOP
        EXECUTE format($policy$CREATE POLICY %I ON %I AS RESTRICTIVE TO cendekia_app
            USING ((SELECT EXISTS (SELECT 1 FROM boarding.health_keeper k WHERE k.unit_id = tenancy.current_unit() AND k.until IS NULL
                AND k.staff_id = nullif(current_setting('boarding.keeper', true), '')::uuid)))
            WITH CHECK ((SELECT EXISTS (SELECT 1 FROM boarding.health_keeper k WHERE k.unit_id = tenancy.current_unit() AND k.until IS NULL
                AND k.staff_id = nullif(current_setting('boarding.keeper', true), '')::uuid)))$policy$, t || '_keeper', t);
    END LOOP;
END
$$;
-- +goose StatementEnd

GRANT USAGE ON SCHEMA boarding TO cendekia_app, cendekia_family;
GRANT SELECT, INSERT ON dormitory, room, resident, holiday, leave, health_keeper, health_visit, health_note TO cendekia_app;
GRANT UPDATE (name, gender, staff_id, archived, version) ON dormitory TO cendekia_app;
GRANT UPDATE (name, beds, place, archived) ON room TO cendekia_app;
GRANT UPDATE (until, until_by) ON resident, health_keeper TO cendekia_app;
GRANT UPDATE (name, message, dormitories, from_at, due_at, cancelled, version) ON holiday TO cendekia_app;
GRANT UPDATE (state, decided_by, decided_at, note, cancelled_by, cancelled_at, identity_checked, went_by, went_at, back_by, back_at) ON leave TO cendekia_app;
-- Only a holiday moves the days of a leave.
GRANT UPDATE (reason, begins_on, due_at) ON leave TO cendekia_app;
GRANT UPDATE (voided_at, voided_by, void_reason) ON health_visit TO cendekia_app;
GRANT UPDATE (body, version, updated_by, updated_at) ON health_note TO cendekia_app;

-- Staff outside the health post learn that a pupil rests or was referred, and nothing else. The last visit decides.
CREATE POLICY health_visit_condition ON health_visit FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.current_unit()));
CREATE FUNCTION conditions(on_day date) RETURNS TABLE (student_id uuid, outcome text, until date)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = boarding, pg_temp
    AS $$
SELECT last.student_id, last.outcome, last.until
FROM (
    SELECT DISTINCT ON (v.student_id) v.student_id, v.outcome, coalesce(v.rest_until, (v.visited_at AT TIME ZONE 'Asia/Jakarta')::date) AS until
    FROM boarding.health_visit v
    WHERE v.unit_id = (SELECT tenancy.current_unit()) AND v.voided_at IS NULL AND v.visited_at >= on_day - 31
    ORDER BY v.student_id, v.visited_at DESC, v.recorded_at DESC
) last
WHERE last.outcome <> 'well' AND last.until >= on_day
$$;
REVOKE ALL ON FUNCTION conditions(date) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION conditions(date) TO cendekia_app;

-- A family reads the holidays of the child's own dormitory.
CREATE POLICY resident_family ON resident FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()));
CREATE POLICY room_family ON room FOR SELECT TO CURRENT_USER USING (unit_id = (SELECT tenancy.family_unit()));
CREATE POLICY holiday_family ON holiday FOR SELECT TO CURRENT_USER USING (unit_id = (SELECT tenancy.family_unit()));
CREATE FUNCTION family_holidays(after timestamptz) RETURNS TABLE (id uuid, name text, message text, from_at timestamptz, due_at timestamptz)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = boarding, pg_temp
    AS $$
SELECT f.id, f.name, f.message, f.from_at, f.due_at
FROM boarding.holiday f
WHERE f.unit_id = (SELECT tenancy.family_unit()) AND NOT f.cancelled AND f.due_at > after
    AND EXISTS (SELECT 1 FROM boarding.resident s JOIN boarding.room r ON (r.unit_id, r.id) = (s.unit_id, s.room_id)
        WHERE s.unit_id = f.unit_id AND s.student_id = (SELECT tenancy.family_child()) AND s.until IS NULL AND r.dormitory_id = ANY (f.dormitories))
ORDER BY f.from_at, f.id
$$;
REVOKE ALL ON FUNCTION family_holidays(timestamptz) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION family_holidays(timestamptz) TO cendekia_family;

-- A guardian reads every leave of the child, asks in their own name, and may stop one that nobody used yet.
CREATE POLICY leave_family_reads ON leave FOR SELECT TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child())
        AND (SELECT tenancy.family_pupil()) IS NULL);
CREATE POLICY leave_family_asks ON leave FOR INSERT TO cendekia_family
    WITH CHECK (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child())
        AND (SELECT tenancy.family_pupil()) IS NULL AND guardian_id = (SELECT tenancy.family_guardian())
        AND given_via = 'portal' AND state = 'asked' AND company <> 'staff' AND NOT identity_checked
        AND (holiday_id IS NULL OR EXISTS (SELECT 1 FROM boarding.family_holidays(asked_at) f WHERE f.id = holiday_id)));
CREATE POLICY leave_family_cancels ON leave FOR UPDATE TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child())
        AND (SELECT tenancy.family_pupil()) IS NULL AND state IN ('asked', 'approved'))
    WITH CHECK (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()) AND state = 'cancelled');
GRANT SELECT ON leave TO cendekia_family;
GRANT INSERT (id, unit_id, student_id, holiday_id, kind, reason, begins_on, due_at, company, companion_name, companion_relationship,
    guardian_id, given_via, state, submission_key, asked_by, asked_at, identity_checked, went_by, went_at) ON leave TO cendekia_family;
GRANT UPDATE (state, cancelled_by, cancelled_at) ON leave TO cendekia_family;

-- The room and the health post hold more than a family may read, so it gets answers instead of access to the tables.
CREATE POLICY dormitory_family ON dormitory FOR SELECT TO CURRENT_USER USING (unit_id = (SELECT tenancy.family_unit()));
CREATE POLICY health_visit_family ON health_visit FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()));

CREATE FUNCTION family_bed() RETURNS TABLE (dormitory text, room text)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = boarding, pg_temp
    AS $$
SELECT h.name, r.name
FROM boarding.resident s
    JOIN boarding.room r ON (r.unit_id, r.id) = (s.unit_id, s.room_id)
    JOIN boarding.dormitory h ON (h.unit_id, h.id) = (r.unit_id, r.dormitory_id)
WHERE s.unit_id = (SELECT tenancy.family_unit()) AND s.student_id = (SELECT tenancy.family_child()) AND s.until IS NULL
$$;

CREATE FUNCTION family_health(since timestamptz) RETURNS TABLE (id uuid, visited_at timestamptz, complaint text, care text, medicine text, outcome text, rest_until date, facility text)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = boarding, pg_temp
    AS $$
SELECT v.id, v.visited_at, v.complaint, v.care, v.medicine, v.outcome, v.rest_until, v.facility
FROM boarding.health_visit v
WHERE v.unit_id = (SELECT tenancy.family_unit()) AND v.student_id = (SELECT tenancy.family_child())
    AND (SELECT tenancy.family_pupil()) IS NULL AND v.visited_at >= since AND v.voided_at IS NULL
ORDER BY v.visited_at DESC, v.recorded_at DESC, v.id
$$;
REVOKE ALL ON FUNCTION family_bed(), family_health(timestamptz) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION family_bed(), family_health(timestamptz) TO cendekia_family;

-- +goose Down
DROP POLICY leave_family_asks ON leave;
DROP FUNCTION family_health(timestamptz), family_bed(), family_holidays(timestamptz), conditions(date);
DROP TABLE health_note, health_visit, health_keeper, leave, holiday, resident, room, dormitory;
REVOKE USAGE ON SCHEMA boarding FROM cendekia_app, cendekia_family;
