-- +goose Up
CREATE TABLE partner (
    id              uuid PRIMARY KEY,
    unit_id         uuid NOT NULL DEFAULT tenancy.current_unit(),
    name            text NOT NULL CHECK (length(name) BETWEEN 1 AND 160),
    kind            text NOT NULL CHECK (kind IN ('business', 'industry', 'state_company', 'government', 'other')),
    address         text NOT NULL DEFAULT '' CHECK (length(address) <= 300),
    contact         text NOT NULL DEFAULT '' CHECK (length(contact) <= 160),
    agreement       text NOT NULL DEFAULT '' CHECK (length(agreement) <= 100),
    agreement_until date,
    archived        boolean NOT NULL DEFAULT false,
    version         integer NOT NULL CHECK (version > 0),
    CHECK ((agreement = '') = (agreement_until IS NULL)),
    UNIQUE (unit_id, id)
);
CREATE UNIQUE INDEX partner_name ON partner (unit_id, lower(name)) WHERE NOT archived;

CREATE TABLE vacancy (
    id          uuid PRIMARY KEY,
    unit_id     uuid NOT NULL DEFAULT tenancy.current_unit(),
    partner_id  uuid NOT NULL,
    title       text NOT NULL CHECK (length(title) BETWEEN 1 AND 160),
    description text NOT NULL CHECK (length(description) BETWEEN 1 AND 2000),
    how         text NOT NULL CHECK (length(how) BETWEEN 1 AND 500),
    until       date NOT NULL,
    closed      boolean NOT NULL DEFAULT false,
    version     integer NOT NULL CHECK (version > 0),
    FOREIGN KEY (unit_id, partner_id) REFERENCES partner (unit_id, id)
);
CREATE UNIQUE INDEX vacancy_title ON vacancy (unit_id, partner_id, lower(title), until) WHERE NOT closed;

CREATE TABLE placement (
    id            uuid PRIMARY KEY,
    unit_id       uuid NOT NULL DEFAULT tenancy.current_unit(),
    partner_id    uuid NOT NULL,
    student_id    uuid NOT NULL,
    supervisor_id uuid NOT NULL,
    mentor        text NOT NULL CHECK (length(mentor) BETWEEN 1 AND 120),
    starts_on     date NOT NULL,
    ends_on       date NOT NULL CHECK (ends_on >= starts_on),
    mode          text NOT NULL CHECK (mode IN ('onsite', 'online', 'both')),
    consent       boolean NOT NULL CHECK (consent = (mode <> 'onsite')),
    version       integer NOT NULL CHECK (version > 0),
    placed_by     uuid NOT NULL,
    placed_at     timestamptz NOT NULL,
    cancelled_by  uuid,
    cancelled_at  timestamptz,
    reason        text CHECK (length(reason) BETWEEN 1 AND 300),
    CHECK (num_nonnulls(cancelled_by, cancelled_at, reason) IN (0, 3)),
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, partner_id) REFERENCES partner (unit_id, id)
);
CREATE INDEX placement_student ON placement (unit_id, student_id);
CREATE INDEX placement_supervisor ON placement (unit_id, supervisor_id);
CREATE INDEX placement_ends ON placement (unit_id, ends_on);

-- Only the pupil writes here, through family_write below. The application may only mark an entry as read.
CREATE TABLE journal (
    unit_id      uuid NOT NULL DEFAULT tenancy.current_unit(),
    placement_id uuid NOT NULL,
    day          date NOT NULL,
    status       text NOT NULL CHECK (status IN ('present', 'sick', 'excused')),
    body         text NOT NULL CHECK (length(body) BETWEEN 1 AND 1000),
    version      integer NOT NULL CHECK (version > 0),
    written_at   timestamptz NOT NULL,
    read_by      uuid,
    read_at      timestamptz,
    CHECK (num_nonnulls(read_by, read_at) IN (0, 2)),
    PRIMARY KEY (unit_id, placement_id, day),
    FOREIGN KEY (unit_id, placement_id) REFERENCES placement (unit_id, id)
);

CREATE TABLE visit (
    unit_id      uuid NOT NULL DEFAULT tenancy.current_unit(),
    placement_id uuid NOT NULL,
    day          date NOT NULL,
    way          text NOT NULL CHECK (way IN ('visit', 'call', 'online')),
    note         text NOT NULL CHECK (length(note) BETWEEN 1 AND 1000),
    recorded_by  uuid NOT NULL,
    recorded_at  timestamptz NOT NULL,
    PRIMARY KEY (unit_id, placement_id, day),
    FOREIGN KEY (unit_id, placement_id) REFERENCES placement (unit_id, id)
);

CREATE TABLE assessment (
    unit_id      uuid NOT NULL DEFAULT tenancy.current_unit(),
    placement_id uuid NOT NULL,
    attitude     integer NOT NULL CHECK (attitude BETWEEN 0 AND 100),
    knowledge    integer NOT NULL CHECK (knowledge BETWEEN 0 AND 100),
    skill        integer NOT NULL CHECK (skill BETWEEN 0 AND 100),
    mentor       text NOT NULL CHECK (length(mentor) BETWEEN 1 AND 120),
    assessed_on  date NOT NULL,
    note         text NOT NULL DEFAULT '' CHECK (length(note) <= 1000),
    certificate  text NOT NULL DEFAULT '' CHECK (length(certificate) <= 100),
    version      integer NOT NULL CHECK (version > 0),
    recorded_by  uuid NOT NULL,
    recorded_at  timestamptz NOT NULL,
    PRIMARY KEY (unit_id, placement_id),
    FOREIGN KEY (unit_id, placement_id) REFERENCES placement (unit_id, id)
);

CREATE TABLE test (
    id           uuid PRIMARY KEY,
    unit_id      uuid NOT NULL DEFAULT tenancy.current_unit(),
    scheme       text NOT NULL CHECK (length(scheme) BETWEEN 1 AND 160),
    pattern      text NOT NULL CHECK (pattern IN ('lsp', 'industry')),
    body         text NOT NULL CHECK (length(body) BETWEEN 1 AND 160),
    examiner     text NOT NULL CHECK (length(examiner) BETWEEN 1 AND 120),
    place        text NOT NULL DEFAULT '' CHECK (length(place) <= 160),
    held_on      date NOT NULL,
    version      integer NOT NULL CHECK (version > 0),
    cancelled_by uuid,
    cancelled_at timestamptz,
    reason       text CHECK (length(reason) BETWEEN 1 AND 300),
    CHECK (num_nonnulls(cancelled_by, cancelled_at, reason) IN (0, 3)),
    UNIQUE (unit_id, id)
);
CREATE UNIQUE INDEX test_once ON test (unit_id, lower(scheme), held_on, lower(examiner)) WHERE cancelled_at IS NULL;

CREATE TABLE participant (
    unit_id     uuid NOT NULL DEFAULT tenancy.current_unit(),
    test_id     uuid NOT NULL,
    student_id  uuid NOT NULL,
    outcome     text CHECK (outcome IN ('competent', 'not_yet', 'absent')),
    score       integer CHECK (score BETWEEN 0 AND 100),
    certificate text NOT NULL DEFAULT '' CHECK (length(certificate) <= 100),
    recorded_by uuid,
    recorded_at timestamptz,
    CHECK (num_nonnulls(outcome, recorded_by, recorded_at) IN (0, 3)),
    CHECK (score IS NULL OR (outcome = 'competent' AND score >= 80) OR (outcome = 'not_yet' AND score < 80)),
    CHECK (certificate = '' OR outcome = 'competent'),
    PRIMARY KEY (unit_id, test_id, student_id),
    FOREIGN KEY (unit_id, test_id) REFERENCES test (unit_id, id)
);
CREATE INDEX participant_student ON participant (unit_id, student_id);

-- Only the unit of the request: a scope that reads several units, such as the board's, gets nothing.
-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['partner', 'vacancy', 'placement', 'journal', 'visit', 'assessment', 'test', 'participant'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I TO cendekia_app USING (unit_id = (SELECT tenancy.current_unit()))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
        -- The functions below run as the owner, and see one unit too.
        CONTINUE WHEN t IN ('placement', 'participant', 'journal');
        EXECUTE format('CREATE POLICY %I ON %I FOR SELECT TO CURRENT_USER USING (unit_id = (SELECT tenancy.family_unit()))', t || '_family', t);
    END LOOP;
END
$$;
-- +goose StatementEnd
CREATE POLICY placement_family ON placement FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()));
CREATE POLICY participant_family ON participant FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()));
-- The placement policy above limits the subquery to the child of the request.
CREATE POLICY journal_family ON journal FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND placement_id IN (SELECT p.id FROM placement p));
CREATE POLICY journal_pupil_adds ON journal FOR INSERT TO CURRENT_USER
    WITH CHECK (unit_id = (SELECT tenancy.family_unit()) AND (SELECT tenancy.family_pupil()) IS NOT NULL AND placement_id IN (SELECT p.id FROM placement p) AND read_at IS NULL);
CREATE POLICY journal_pupil_changes ON journal FOR UPDATE TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND (SELECT tenancy.family_pupil()) IS NOT NULL AND placement_id IN (SELECT p.id FROM placement p) AND read_at IS NULL)
    WITH CHECK (unit_id = (SELECT tenancy.family_unit()) AND read_at IS NULL);

GRANT USAGE ON SCHEMA vocational TO cendekia_app, cendekia_family;
GRANT SELECT ON journal TO cendekia_app;
GRANT UPDATE (read_by, read_at) ON journal TO cendekia_app;
GRANT SELECT, INSERT ON partner, vacancy, placement, visit, assessment, test, participant TO cendekia_app;
GRANT UPDATE (name, kind, address, contact, agreement, agreement_until, archived, version) ON partner TO cendekia_app;
GRANT UPDATE (title, description, how, until, closed, version) ON vacancy TO cendekia_app;
GRANT UPDATE (supervisor_id, mentor, ends_on, mode, consent, version, cancelled_by, cancelled_at, reason) ON placement TO cendekia_app;
GRANT UPDATE (way, note, recorded_by, recorded_at) ON visit TO cendekia_app;
GRANT UPDATE (attitude, knowledge, skill, mentor, assessed_on, note, certificate, version, recorded_by, recorded_at) ON assessment TO cendekia_app;
GRANT UPDATE (scheme, pattern, body, examiner, place, held_on, version, cancelled_by, cancelled_at, reason) ON test TO cendekia_app;
GRANT UPDATE (outcome, score, certificate, recorded_by, recorded_at), DELETE ON participant TO cendekia_app;

-- A guardian or a pupil gets answers about the child of the request, never the tables: nobody else at the partner, no
-- agreement and nothing that was cancelled.
CREATE FUNCTION family_placements() RETURNS TABLE (id uuid, supervisor_id uuid, mentor text, starts_on date, ends_on date, mode text, partner text, kind text, address text, contact text,
    attitude integer, knowledge integer, skill integer, assessed_by text, assessed_on date, note text, certificate text, assessment_version integer)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = vocational, pg_temp
    AS $$
SELECT p.id, p.supervisor_id, p.mentor, p.starts_on, p.ends_on, p.mode, w.name, w.kind, w.address, w.contact,
    a.attitude, a.knowledge, a.skill, a.mentor, a.assessed_on, a.note, a.certificate, a.version
FROM vocational.placement p JOIN vocational.partner w ON (w.unit_id, w.id) = (p.unit_id, p.partner_id)
    LEFT JOIN vocational.assessment a ON (a.unit_id, a.placement_id) = (p.unit_id, p.id)
WHERE p.unit_id = (SELECT tenancy.family_unit()) AND p.student_id = (SELECT tenancy.family_child()) AND p.cancelled_at IS NULL
ORDER BY p.starts_on DESC, p.id
$$;

CREATE FUNCTION family_journal() RETURNS TABLE (placement_id uuid, day date, status text, body text, version integer, read boolean)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = vocational, pg_temp
    AS $$
SELECT j.placement_id, j.day, j.status, j.body, j.version, j.read_at IS NOT NULL
FROM vocational.placement p JOIN vocational.journal j ON (j.unit_id, j.placement_id) = (p.unit_id, p.id)
WHERE p.unit_id = (SELECT tenancy.family_unit()) AND p.student_id = (SELECT tenancy.family_child())
ORDER BY j.day DESC
$$;

CREATE FUNCTION family_visits() RETURNS TABLE (placement_id uuid, day date, way text, note text)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = vocational, pg_temp
    AS $$
SELECT v.placement_id, v.day, v.way, v.note
FROM vocational.placement p JOIN vocational.visit v ON (v.unit_id, v.placement_id) = (p.unit_id, p.id)
WHERE p.unit_id = (SELECT tenancy.family_unit()) AND p.student_id = (SELECT tenancy.family_child())
ORDER BY v.day DESC
$$;

CREATE FUNCTION family_tests() RETURNS TABLE (id uuid, scheme text, pattern text, body text, place text, held_on date, outcome text, score integer, certificate text)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = vocational, pg_temp
    AS $$
SELECT t.id, t.scheme, t.pattern, t.body, t.place, t.held_on, coalesce(s.outcome, ''), s.score, s.certificate
FROM vocational.participant s JOIN vocational.test t ON (t.unit_id, t.id) = (s.unit_id, s.test_id)
WHERE s.unit_id = (SELECT tenancy.family_unit()) AND s.student_id = (SELECT tenancy.family_child()) AND t.cancelled_at IS NULL
ORDER BY t.held_on DESC, t.id
$$;

CREATE FUNCTION family_vacancies(on_day date) RETURNS TABLE (id uuid, title text, description text, how text, until date, partner text, address text)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = vocational, pg_temp
    AS $$
SELECT v.id, v.title, v.description, v.how, v.until, w.name, w.address
FROM vocational.vacancy v JOIN vocational.partner w ON (w.unit_id, w.id) = (v.unit_id, v.partner_id)
WHERE v.unit_id = (SELECT tenancy.family_unit()) AND NOT v.closed AND v.until >= on_day AND NOT w.archived
ORDER BY v.until, v.id
$$;

-- Stores version next of a day and reports whether it did. A guardian, another pupil's placement, a day outside the
-- placement or the last week, and an entry that was read are refused here too.
-- +goose StatementBegin
CREATE FUNCTION family_write(placement uuid, on_day date, new_status text, new_body text, next integer, at timestamptz) RETURNS boolean
    LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = vocational, pg_temp
    AS $$
DECLARE today date := (at AT TIME ZONE 'Asia/Jakarta')::date;
BEGIN
    IF tenancy.family_pupil() IS NULL OR on_day > today OR on_day < today - 7 THEN
        RETURN false;
    END IF;
    PERFORM 1 FROM vocational.placement p WHERE p.id = placement AND p.student_id = tenancy.family_pupil() AND p.cancelled_at IS NULL
        AND on_day BETWEEN p.starts_on AND p.ends_on AND NOT EXISTS (SELECT 1 FROM vocational.assessment a WHERE (a.unit_id, a.placement_id) = (p.unit_id, p.id));
    IF NOT FOUND THEN
        RETURN false;
    END IF;
    IF next = 1 THEN
        INSERT INTO vocational.journal(unit_id, placement_id, day, status, body, version, written_at)
        VALUES (tenancy.family_unit(), placement, on_day, new_status, new_body, 1, at) ON CONFLICT DO NOTHING;
    ELSE
        UPDATE vocational.journal j SET status = new_status, body = new_body, version = next, written_at = at
        WHERE j.unit_id = tenancy.family_unit() AND j.placement_id = placement AND j.day = on_day AND j.version = next - 1 AND j.read_at IS NULL;
    END IF;
    RETURN FOUND;
END
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION family_placements(), family_journal(), family_visits(), family_tests(), family_vacancies(date), family_write(uuid, date, text, text, integer, timestamptz) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION family_placements(), family_journal(), family_visits(), family_tests(), family_vacancies(date), family_write(uuid, date, text, text, integer, timestamptz) TO cendekia_family;

-- +goose Down
DROP FUNCTION family_write(uuid, date, text, text, integer, timestamptz), family_vacancies(date), family_tests(), family_visits(), family_journal(), family_placements();
DROP TABLE participant, test, assessment, visit, journal, placement, vacancy, partner;
REVOKE USAGE ON SCHEMA vocational FROM cendekia_app, cendekia_family;
