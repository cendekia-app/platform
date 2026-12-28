-- +goose Up
-- Who writes plans, and since when.
CREATE TABLE support_teacher (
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
CREATE UNIQUE INDEX support_teacher_now ON support_teacher (unit_id, staff_id) WHERE until IS NULL;

-- Data on a child's disability and needs (UU 27/2022, article 4). Goals and accommodations are saved and shared with the plan
-- as a whole, so they are part of its row.
CREATE TABLE plan (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id     uuid NOT NULL,
    state          text NOT NULL CHECK (state IN ('draft', 'shared', 'agreed', 'ended')),
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    assessed_on    date NOT NULL,
    strengths      text NOT NULL CHECK (length(strengths) <= 1000),
    barriers       text NOT NULL CHECK (length(barriers) <= 1000),
    needs          text NOT NULL CHECK (length(needs) <= 1000),
    begins_on      date NOT NULL,
    review_on      date NOT NULL,
    goals          jsonb NOT NULL CHECK (jsonb_typeof(goals) = 'array' AND jsonb_array_length(goals) <= 10),
    accommodations jsonb NOT NULL CHECK (jsonb_typeof(accommodations) = 'array' AND jsonb_array_length(accommodations) <= 20),
    answer_note    text NOT NULL DEFAULT '' CHECK (length(answer_note) <= 500),
    written_by     uuid NOT NULL,
    written_at     timestamptz NOT NULL,
    shared_by      uuid,
    shared_at      timestamptz,
    guardian_id    uuid,
    given_via      text CHECK (given_via IN ('portal', 'in_person', 'phone')),
    agreed_by      uuid,
    agreed_at      timestamptz,
    ended_by       uuid,
    ended_at       timestamptz,
    end_reason     text CHECK (length(end_reason) BETWEEN 1 AND 300),
    CHECK (review_on > begins_on AND review_on <= begins_on + 366),
    CHECK (num_nonnulls(shared_by, shared_at) IN (0, 2)),
    CHECK (state NOT IN ('shared', 'agreed') OR (shared_at IS NOT NULL AND jsonb_array_length(goals) > 0 AND jsonb_array_length(accommodations) > 0)),
    CHECK (num_nonnulls(guardian_id, given_via, agreed_by, agreed_at) IN (0, 4)),
    CHECK (state <> 'agreed' OR agreed_at IS NOT NULL),
    CHECK (state NOT IN ('draft', 'shared') OR agreed_at IS NULL),
    CHECK (num_nonnulls(ended_by, ended_at, end_reason) = CASE state WHEN 'ended' THEN 3 ELSE 0 END),
    UNIQUE (unit_id, id)
);
CREATE UNIQUE INDEX plan_in_the_making ON plan (unit_id, student_id) WHERE state IN ('draft', 'shared');
CREATE UNIQUE INDEX plan_in_use ON plan (unit_id, student_id) WHERE state = 'agreed';
CREATE INDEX plan_student ON plan (unit_id, student_id, written_at DESC);

CREATE TABLE progress (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    plan_id        uuid NOT NULL,
    goal_id        uuid NOT NULL,
    staff_id       uuid NOT NULL,
    level          text NOT NULL CHECK (level IN ('not_yet', 'partly', 'reached')),
    note           text NOT NULL DEFAULT '' CHECK (length(note) <= 500),
    submission_key text NOT NULL CHECK (length(submission_key) BETWEEN 1 AND 64),
    recorded_by    uuid NOT NULL,
    recorded_at    timestamptz NOT NULL,
    voided_by      uuid,
    voided_at      timestamptz,
    void_reason    text CHECK (length(void_reason) BETWEEN 1 AND 300),
    CHECK (num_nonnulls(voided_by, voided_at, void_reason) IN (0, 3)),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, plan_id, submission_key),
    FOREIGN KEY (unit_id, plan_id) REFERENCES plan (unit_id, id)
);
CREATE INDEX progress_plan ON progress (unit_id, plan_id, recorded_at DESC);

-- Only the unit of the request: a scope that reads several units, such as the board's, gets nothing.
-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['support_teacher', 'plan', 'progress'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I TO cendekia_app USING (unit_id = (SELECT tenancy.current_unit()))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
    END LOOP;
    -- Plans open only for somebody who is a special support teacher at this moment.
    FOREACH t IN ARRAY ARRAY['plan', 'progress'] LOOP
        EXECUTE format($policy$CREATE POLICY %I ON %I AS RESTRICTIVE TO cendekia_app
            USING ((SELECT EXISTS (SELECT 1 FROM inclusive.support_teacher s WHERE s.unit_id = tenancy.current_unit() AND s.until IS NULL
                AND s.staff_id = nullif(current_setting('inclusive.teacher', true), '')::uuid)))
            WITH CHECK ((SELECT EXISTS (SELECT 1 FROM inclusive.support_teacher s WHERE s.unit_id = tenancy.current_unit() AND s.until IS NULL
                AND s.staff_id = nullif(current_setting('inclusive.teacher', true), '')::uuid)))$policy$, t || '_teacher', t);
    END LOOP;
END
$$;
-- +goose StatementEnd

GRANT USAGE ON SCHEMA inclusive TO cendekia_app, cendekia_family;
GRANT SELECT, INSERT ON support_teacher, plan, progress TO cendekia_app;
GRANT UPDATE (until, until_by) ON support_teacher TO cendekia_app;
GRANT UPDATE (state, version, assessed_on, strengths, barriers, needs, begins_on, review_on, goals, accommodations, answer_note, written_by, written_at,
    shared_by, shared_at, guardian_id, given_via, agreed_by, agreed_at, ended_by, ended_at, end_reason) ON plan TO cendekia_app;
GRANT UPDATE (voided_by, voided_at, void_reason) ON progress TO cendekia_app;

-- The child's teachers and the principal learn what to do in class, and nothing of the assessment or the goals.
CREATE POLICY plan_accommodations ON plan FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.current_unit()));
CREATE FUNCTION accommodations(students uuid[], on_day date) RETURNS TABLE (student_id uuid, accommodations jsonb, review_on date)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = inclusive, pg_temp
    AS $$
SELECT p.student_id, p.accommodations, p.review_on
FROM inclusive.plan p
WHERE p.unit_id = (SELECT tenancy.current_unit()) AND p.student_id = ANY (students) AND p.state = 'agreed' AND p.begins_on <= on_day
$$;
REVOKE ALL ON FUNCTION accommodations(uuid[], date) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION accommodations(uuid[], date) TO cendekia_app;

-- A guardian gets answers instead of access to the tables: never a draft, who wrote it or a voided note.
CREATE POLICY plan_family ON plan TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()) AND (SELECT tenancy.family_pupil()) IS NULL)
    WITH CHECK (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()) AND (SELECT tenancy.family_pupil()) IS NULL);
CREATE POLICY progress_family ON progress FOR SELECT TO CURRENT_USER USING (unit_id = (SELECT tenancy.family_unit()));

CREATE FUNCTION family_plans(since timestamptz) RETURNS TABLE (id uuid, state text, version integer, assessed_on date, strengths text, barriers text, needs text,
    begins_on date, review_on date, goals jsonb, accommodations jsonb, shared_at timestamptz, agreed_at timestamptz, ended_at timestamptz, end_reason text)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = inclusive, pg_temp
    AS $$
SELECT p.id, p.state, p.version, p.assessed_on, p.strengths, p.barriers, p.needs, p.begins_on, p.review_on, p.goals, p.accommodations,
    p.shared_at, p.agreed_at, p.ended_at, coalesce(p.end_reason, '')
FROM inclusive.plan p
WHERE p.unit_id = (SELECT tenancy.family_unit()) AND p.student_id = (SELECT tenancy.family_child()) AND (SELECT tenancy.family_pupil()) IS NULL
    AND (p.state IN ('shared', 'agreed') OR (p.state = 'ended' AND p.agreed_at IS NOT NULL AND p.ended_at >= since))
ORDER BY p.shared_at DESC, p.id
$$;

CREATE FUNCTION family_progress(plans uuid[]) RETURNS TABLE (id uuid, plan_id uuid, goal_id uuid, level text, note text, recorded_at timestamptz)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = inclusive, pg_temp
    AS $$
SELECT g.id, g.plan_id, g.goal_id, g.level, g.note, g.recorded_at
FROM inclusive.progress g JOIN inclusive.plan p ON (p.unit_id, p.id) = (g.unit_id, g.plan_id)
WHERE p.unit_id = (SELECT tenancy.family_unit()) AND p.student_id = (SELECT tenancy.family_child()) AND (SELECT tenancy.family_pupil()) IS NULL
    AND p.id = ANY (plans) AND p.agreed_at IS NOT NULL AND g.voided_at IS NULL
ORDER BY g.recorded_at DESC, g.id
$$;

-- Answers a shared plan once and reports whether it did. An agreement ends the plan before it.
-- +goose StatementBegin
CREATE FUNCTION family_answer(plan uuid, agreed boolean, note text, account uuid, at timestamptz) RETURNS boolean
    LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = inclusive, pg_temp
    AS $$
DECLARE child uuid := tenancy.family_child();
BEGIN
    PERFORM 1 FROM inclusive.plan p WHERE p.id = $1 AND p.unit_id = tenancy.family_unit() AND p.student_id = child
        AND tenancy.family_pupil() IS NULL AND p.state = 'shared' FOR UPDATE;
    IF NOT FOUND THEN
        RETURN false;
    END IF;
    IF agreed THEN
        UPDATE inclusive.plan p SET state = 'ended', version = p.version + 1, ended_by = account, ended_at = at, end_reason = 'Diganti rencana baru'
        WHERE p.unit_id = tenancy.family_unit() AND p.student_id = child AND p.state = 'agreed';
        UPDATE inclusive.plan p SET state = 'agreed', version = p.version + 1, answer_note = '', guardian_id = tenancy.family_guardian(), given_via = 'portal',
            agreed_by = account, agreed_at = at WHERE p.id = $1;
    ELSE
        UPDATE inclusive.plan p SET state = 'draft', version = p.version + 1, answer_note = note WHERE p.id = $1;
    END IF;
    RETURN true;
END
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION family_plans(timestamptz), family_progress(uuid[]), family_answer(uuid, boolean, text, uuid, timestamptz) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION family_plans(timestamptz), family_progress(uuid[]), family_answer(uuid, boolean, text, uuid, timestamptz) TO cendekia_family;

-- +goose Down
DROP FUNCTION family_answer(uuid, boolean, text, uuid, timestamptz), family_progress(uuid[]), family_plans(timestamptz), accommodations(uuid[], date);
DROP TABLE progress, plan, support_teacher;
REVOKE USAGE ON SCHEMA inclusive FROM cendekia_app, cendekia_family;
