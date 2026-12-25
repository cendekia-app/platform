-- +goose Up
-- Who may take a child home besides the verified guardians (0060). Name, relationship and days, nothing else.
CREATE TABLE collector_permit (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id     uuid NOT NULL,
    guardian_id    uuid NOT NULL,
    name           text NOT NULL CHECK (length(name) BETWEEN 1 AND 150),
    relationship   text NOT NULL CHECK (relationship IN ('grandparent', 'sibling', 'relative', 'caregiver', 'driver', 'neighbour', 'other')),
    first_day      date NOT NULL,
    last_day       date NOT NULL CHECK (last_day BETWEEN first_day AND first_day + 365),
    given_via      text NOT NULL CHECK (given_via IN ('portal', 'in_person', 'phone')),
    submission_key text NOT NULL CHECK (length(submission_key) BETWEEN 1 AND 64),
    created_by     uuid NOT NULL,
    created_at     timestamptz NOT NULL,
    withdrawn_by   uuid,
    withdrawn_at   timestamptz,
    CHECK ((withdrawn_by IS NULL) = (withdrawn_at IS NULL)),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, student_id, submission_key)
);
CREATE INDEX collector_permit_days ON collector_permit (unit_id, student_id, last_day);

-- What happened at the gate. A row is never changed, only voided; a pickup keeps its own copy of the name.
CREATE TABLE gate_record (
    id               uuid PRIMARY KEY,
    unit_id          uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id       uuid NOT NULL,
    class_group_id   uuid NOT NULL,
    day              date NOT NULL,
    kind             text NOT NULL CHECK (kind IN ('arrival', 'pickup')),
    recorded_at      timestamptz NOT NULL,
    recorded_by      uuid NOT NULL,
    staff_id         uuid,
    guardian_id      uuid,
    permit_id        uuid,
    collector_name   text CHECK (length(collector_name) BETWEEN 1 AND 200),
    relationship     text,
    identity_checked boolean NOT NULL DEFAULT false,
    submission_key   text CHECK (length(submission_key) BETWEEN 1 AND 64),
    voided_at        timestamptz,
    voided_by        uuid,
    void_reason      text CHECK (length(void_reason) BETWEEN 1 AND 300),
    CHECK (num_nonnulls(guardian_id, permit_id) = CASE kind WHEN 'pickup' THEN 1 ELSE 0 END),
    CHECK ((kind = 'pickup') = (collector_name IS NOT NULL) AND (kind = 'pickup') = (relationship IS NOT NULL)),
    CHECK (permit_id IS NULL OR identity_checked),
    CHECK (num_nonnulls(voided_at, voided_by, void_reason) IN (0, 3)),
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, permit_id) REFERENCES collector_permit (unit_id, id)
);
CREATE UNIQUE INDEX gate_record_once ON gate_record (unit_id, student_id, day, kind) WHERE voided_at IS NULL;

CREATE TABLE class_day (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    class_group_id uuid NOT NULL,
    day            date NOT NULL,
    activity       text NOT NULL CHECK (length(activity) <= 2000),
    sent_at        timestamptz,
    updated_at     timestamptz NOT NULL,
    updated_by     uuid NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    CHECK (sent_at IS NULL OR activity <> ''),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, class_group_id, day)
);

-- One row for each child in the class that day, also without a note: it decides whose guardians read the day.
CREATE TABLE child_note (
    unit_id      uuid NOT NULL DEFAULT tenancy.current_unit(),
    class_day_id uuid NOT NULL,
    student_id   uuid NOT NULL,
    note         text NOT NULL DEFAULT '' CHECK (length(note) <= 1000),
    meal         text CHECK (meal IN ('all', 'some', 'none')),
    mood         text CHECK (mood IN ('happy', 'calm', 'upset')),
    PRIMARY KEY (unit_id, class_day_id, student_id),
    FOREIGN KEY (unit_id, class_day_id) REFERENCES class_day (unit_id, id)
);
CREATE INDEX child_note_student ON child_note (unit_id, student_id);

-- The aspects are those of Permendikdasmen 10/2025, article 5. There is no score, level or rank on purpose.
CREATE TABLE observation (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id     uuid NOT NULL,
    observed_on    date NOT NULL,
    aspects        text[] NOT NULL CHECK (cardinality(aspects) BETWEEN 1 AND 6
        AND aspects <@ ARRAY['religion', 'pancasila', 'motor', 'cognitive', 'language', 'social']),
    body           text NOT NULL CHECK (length(body) BETWEEN 1 AND 2000),
    author_id      uuid NOT NULL,
    submission_key text NOT NULL CHECK (length(submission_key) BETWEEN 1 AND 64),
    created_at     timestamptz NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    discarded_at   timestamptz,
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, author_id, submission_key)
);
CREATE INDEX observation_student ON observation (unit_id, student_id, observed_on) WHERE discarded_at IS NULL;

-- Only the unit of the request: a scope that reads several units, such as the board's, gets nothing.
-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['collector_permit', 'gate_record', 'class_day', 'child_note', 'observation'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I TO cendekia_app USING (unit_id = (SELECT tenancy.current_unit()))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
    END LOOP;
END
$$;
-- +goose StatementEnd

GRANT USAGE ON SCHEMA preschool TO cendekia_app, cendekia_family;
GRANT SELECT, INSERT ON collector_permit, gate_record, class_day, child_note, observation TO cendekia_app;
GRANT UPDATE (withdrawn_by, withdrawn_at) ON collector_permit TO cendekia_app;
GRANT UPDATE (voided_at, voided_by, void_reason) ON gate_record TO cendekia_app;
GRANT UPDATE (activity, sent_at, updated_at, updated_by, version) ON class_day TO cendekia_app;
GRANT UPDATE (note, meal, mood) ON child_note TO cendekia_app;
GRANT UPDATE (observed_on, aspects, body, version, discarded_at) ON observation TO cendekia_app;

-- A guardian reads every permit of the child and may stop each of them, but gives one only in their own name.
CREATE POLICY collector_permit_family ON collector_permit TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child())
        AND (SELECT tenancy.family_pupil()) IS NULL)
    WITH CHECK (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child())
        AND (SELECT tenancy.family_pupil()) IS NULL);
CREATE POLICY collector_permit_family_gives ON collector_permit AS RESTRICTIVE FOR INSERT TO cendekia_family
    WITH CHECK (guardian_id = (SELECT tenancy.family_guardian()) AND given_via = 'portal');
GRANT SELECT, INSERT, UPDATE (withdrawn_by, withdrawn_at) ON collector_permit TO cendekia_family;

-- Records and notes of a class name other children, so a guardian gets answers instead of access to the tables.
CREATE POLICY gate_record_family ON gate_record FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()));
CREATE POLICY child_note_family ON child_note FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()));
CREATE POLICY class_day_family ON class_day FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND sent_at IS NOT NULL);

CREATE FUNCTION family_gate(since date) RETURNS TABLE (day date, kind text, recorded_at timestamptz, collector_name text, relationship text)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = preschool, pg_temp
    AS $$
SELECT g.day, g.kind, g.recorded_at, coalesce(g.collector_name, ''), coalesce(g.relationship, '')
FROM preschool.gate_record g
WHERE g.unit_id = (SELECT tenancy.family_unit()) AND g.student_id = (SELECT tenancy.family_child())
    AND (SELECT tenancy.family_pupil()) IS NULL AND g.day >= since AND g.voided_at IS NULL
ORDER BY g.recorded_at DESC
$$;

CREATE FUNCTION family_diary(since date) RETURNS TABLE (day date, activity text, note text, meal text, mood text, updated_at timestamptz)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = preschool, pg_temp
    AS $$
SELECT c.day, c.activity, n.note, coalesce(n.meal, ''), coalesce(n.mood, ''), c.updated_at
FROM preschool.child_note n JOIN preschool.class_day c ON (c.unit_id, c.id) = (n.unit_id, n.class_day_id)
WHERE n.unit_id = (SELECT tenancy.family_unit()) AND n.student_id = (SELECT tenancy.family_child())
    AND (SELECT tenancy.family_pupil()) IS NULL AND c.day >= since AND c.sent_at IS NOT NULL
ORDER BY c.day DESC, c.updated_at DESC
$$;
REVOKE ALL ON FUNCTION family_gate(date), family_diary(date) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION family_gate(date), family_diary(date) TO cendekia_family;

-- +goose Down
DROP FUNCTION family_gate(date), family_diary(date);
DROP TABLE observation, child_note, class_day, gate_record, collector_permit;
REVOKE USAGE ON SCHEMA preschool FROM cendekia_app, cendekia_family;
