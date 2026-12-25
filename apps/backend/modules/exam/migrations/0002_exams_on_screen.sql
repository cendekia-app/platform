-- +goose Up
-- A sitting is on paper, or on screen with its opening hours and the code that starts it (0047).
ALTER TABLE sitting
    ADD COLUMN on_screen boolean NOT NULL DEFAULT false,
    ADD COLUMN opens_at timestamptz,
    ADD COLUMN closes_at timestamptz,
    ADD COLUMN shuffled boolean NOT NULL DEFAULT false,
    ADD COLUMN code text,
    ADD CONSTRAINT sitting_screen CHECK (num_nonnulls(opens_at, closes_at, code) = CASE WHEN on_screen THEN 3 ELSE 0 END
        AND (on_screen OR NOT shuffled)),
    ADD CONSTRAINT sitting_hours CHECK (closes_at > opens_at),
    ADD CONSTRAINT sitting_code CHECK (code ~ '^[A-HJKMNP-Z2-9]{6}$');
GRANT UPDATE (held_on, on_screen, opens_at, closes_at, shuffled, code) ON sitting TO cendekia_app;

-- One pupil taking the exam on screen. The mark is a copy, made when the marks go to the grade book.
CREATE TABLE seat (
    unit_id     uuid NOT NULL DEFAULT tenancy.current_unit(),
    sitting_id  uuid NOT NULL,
    student_id  uuid NOT NULL,
    started_at  timestamptz NOT NULL,
    ends_at     timestamptz NOT NULL CHECK (ends_at > started_at),
    finished_at timestamptz,
    seed        integer NOT NULL,
    away        smallint NOT NULL DEFAULT 0 CHECK (away BETWEEN 0 AND 999),
    mark        smallint CHECK (mark BETWEEN 0 AND 100),
    PRIMARY KEY (unit_id, sitting_id, student_id),
    FOREIGN KEY (unit_id, sitting_id) REFERENCES sitting (unit_id, id)
);
CREATE INDEX seat_student ON seat (unit_id, student_id);

-- What the pupil sent last, in the letters of the final paper; '-' or nothing is a question left blank.
CREATE TABLE screen_answer (
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    sitting_id uuid NOT NULL,
    student_id uuid NOT NULL,
    item_id    uuid NOT NULL,
    answer     text NOT NULL CHECK (length(answer) <= 10000),
    saved_at   timestamptz NOT NULL,
    PRIMARY KEY (unit_id, sitting_id, student_id, item_id),
    FOREIGN KEY (unit_id, sitting_id, student_id) REFERENCES seat (unit_id, sitting_id, student_id),
    FOREIGN KEY (unit_id, item_id) REFERENCES paper_item (unit_id, id)
);

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['seat', 'screen_answer'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I TO cendekia_app USING (unit_id = (SELECT tenancy.current_unit())
            OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
    END LOOP;
END
$$;
-- +goose StatementEnd

-- A teacher moves the end and keeps the mark. What a pupil answered is read only.
GRANT SELECT, INSERT, UPDATE (ends_at, finished_at, mark) ON seat TO cendekia_app;
GRANT SELECT ON screen_answer TO cendekia_app;

-- A seat is open until it is handed in or 15 seconds after its end, by the clock of the database (BR-002).
CREATE FUNCTION seat_open(ends_at timestamptz, finished_at timestamptz) RETURNS boolean LANGUAGE sql STABLE
    AS $$ SELECT finished_at IS NULL AND now() < ends_at + interval '15 seconds' $$;

-- The signed-in pupil uses their own open seat. A guardian has no pupil in the scope and gets nothing.
GRANT USAGE ON SCHEMA exam TO cendekia_family;
GRANT SELECT (unit_id, sitting_id, student_id, ends_at, finished_at, away), UPDATE (finished_at, away) ON seat TO cendekia_family;
GRANT SELECT, INSERT, UPDATE (answer, saved_at) ON screen_answer TO cendekia_family;
CREATE POLICY seat_family ON seat FOR SELECT TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_pupil()));
CREATE POLICY seat_family_use ON seat FOR UPDATE TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_pupil()) AND exam.seat_open(ends_at, finished_at))
    WITH CHECK (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_pupil()));
CREATE POLICY screen_answer_family ON screen_answer FOR SELECT TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_pupil()));
-- +goose StatementBegin
DO $$
DECLARE own text := 'unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_pupil())
    AND EXISTS (SELECT 1 FROM exam.seat s WHERE s.unit_id = screen_answer.unit_id AND s.sitting_id = screen_answer.sitting_id
        AND s.student_id = screen_answer.student_id AND exam.seat_open(s.ends_at, s.finished_at))';
BEGIN
    EXECUTE format('CREATE POLICY screen_answer_family_add ON screen_answer FOR INSERT TO cendekia_family WITH CHECK (%s)', own);
    EXECUTE format('CREATE POLICY screen_answer_family_change ON screen_answer FOR UPDATE TO cendekia_family USING (%s)', own);
END
$$;
-- +goose StatementEnd

-- Papers hold the key, so a pupil gets answers from these functions instead of access to the tables. They run as the
-- owner, who sees one unit through the policies below. The update policies only let the owner lock a row.
CREATE POLICY sitting_family ON sitting FOR SELECT TO CURRENT_USER USING (unit_id = (SELECT tenancy.family_unit()) AND on_screen);
CREATE POLICY paper_family ON paper FOR SELECT TO CURRENT_USER USING (unit_id = (SELECT tenancy.family_unit()) AND status = 'final');
CREATE POLICY paper_item_family ON paper_item FOR SELECT TO CURRENT_USER USING (unit_id = (SELECT tenancy.family_unit()));
CREATE POLICY sitting_family_lock ON sitting FOR UPDATE TO CURRENT_USER USING (unit_id = (SELECT tenancy.family_unit())) WITH CHECK (false);
CREATE POLICY paper_family_lock ON paper FOR UPDATE TO CURRENT_USER USING (unit_id = (SELECT tenancy.family_unit())) WITH CHECK (false);
CREATE POLICY seat_owner ON seat FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_pupil()));
CREATE POLICY seat_owner_add ON seat FOR INSERT TO CURRENT_USER
    WITH CHECK (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_pupil()));

-- The exams of the pupil's class of today and those they took, without a question and without the code.
CREATE FUNCTION family_exams() RETURNS TABLE (sitting_id uuid, teaching_id uuid, title text, minutes smallint, instructions text,
        questions integer, opens_at timestamptz, closes_at timestamptz, shuffled boolean, seed integer, state text, seconds_left integer,
        ends_at timestamptz, finished_at timestamptz, mark smallint)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = exam, pg_temp
    AS $$
SELECT s.id, s.teaching_id, p.title, p.minutes, p.instructions,
    (SELECT count(*)::int FROM exam.paper_item i WHERE i.unit_id = p.unit_id AND i.paper_id = p.id),
    s.opens_at, s.closes_at, s.shuffled, coalesce(t.seed, 0),
    CASE WHEN t.student_id IS NOT NULL THEN CASE WHEN t.finished_at IS NULL AND now() < t.ends_at THEN 'running' ELSE 'finished' END
        WHEN now() < s.opens_at THEN 'upcoming' WHEN now() < s.closes_at THEN 'open' ELSE 'closed' END,
    greatest(0, ceil(extract(epoch FROM t.ends_at - now())))::int, t.ends_at, t.finished_at, t.mark
FROM exam.sitting s
JOIN exam.paper p ON (p.unit_id, p.id) = (s.unit_id, s.paper_id) AND p.status = 'final'
LEFT JOIN exam.seat t ON (t.unit_id, t.sitting_id) = (s.unit_id, s.id) AND t.student_id = (SELECT tenancy.family_pupil())
WHERE s.unit_id = (SELECT tenancy.family_unit()) AND s.on_screen AND (SELECT tenancy.family_pupil()) IS NOT NULL
    AND (t.student_id IS NOT NULL OR s.class_group_id = (SELECT tenancy.family_class()))
    AND greatest(s.closes_at, t.ends_at) > now() - interval '30 days'
ORDER BY s.opens_at, s.id
$$;

-- Starts the time of the pupil, once. Answers 'started', 'running' for a seat that exists, 'code', 'closed' or 'missing'.
-- +goose StatementBegin
CREATE FUNCTION family_start(sitting uuid, typed text) RETURNS text
    LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = exam, pg_temp
    AS $$
DECLARE
    unit uuid := tenancy.family_unit();
    pupil uuid := tenancy.family_pupil();
    s record;
    minutes integer;
BEGIN
    IF pupil IS NULL THEN
        RETURN 'missing';
    END IF;
    PERFORM 1 FROM exam.seat t WHERE t.unit_id = unit AND t.sitting_id = sitting AND t.student_id = pupil;
    IF FOUND THEN
        RETURN 'running';
    END IF;
    -- The hours and the questions stay as they are while the pupil sits down: sitting first, as a teacher's writes do.
    SELECT x.paper_id, x.opens_at, x.closes_at, x.code INTO s FROM exam.sitting x
        WHERE x.unit_id = unit AND x.id = sitting AND x.on_screen AND x.class_group_id = tenancy.family_class() FOR SHARE;
    IF NOT FOUND THEN
        RETURN 'missing';
    END IF;
    SELECT p.minutes INTO minutes FROM exam.paper p WHERE p.unit_id = unit AND p.id = s.paper_id AND p.status = 'final' FOR SHARE;
    IF NOT FOUND THEN
        RETURN 'missing';
    END IF;
    IF now() < s.opens_at OR now() >= s.closes_at THEN
        RETURN 'closed';
    END IF;
    IF s.code IS DISTINCT FROM upper(replace(typed, ' ', '')) THEN
        RETURN 'code';
    END IF;
    INSERT INTO exam.seat (unit_id, sitting_id, student_id, started_at, ends_at, seed)
        VALUES (unit, sitting, pupil, now(), least(now() + make_interval(mins => minutes), s.closes_at), floor(random() * 2147483647)::int)
        ON CONFLICT DO NOTHING;
    RETURN CASE WHEN FOUND THEN 'started' ELSE 'running' END;
END
$$;
-- +goose StatementEnd

-- The questions as they are printed, for a pupil with an open seat: never the key, the guide, the indicator or a pair.
CREATE FUNCTION family_questions(sitting uuid, only_item uuid) RETURNS TABLE (item_id uuid, points smallint, kind text, passage text,
        body text, options text[], matches text[], answer text)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = exam, pg_temp
    AS $$
SELECT i.id, i.points, i.frozen->>'kind', coalesce(i.frozen->'content'->>'passage', ''), i.frozen->'content'->>'text',
    ARRAY(SELECT o.line->>'text' FROM jsonb_array_elements(i.frozen->'content'->'options') WITH ORDINALITY AS o(line, n) ORDER BY o.n),
    ARRAY(SELECT o->>'match' FROM jsonb_array_elements(i.frozen->'content'->'options') AS o
        WHERE i.frozen->>'kind' = 'match' ORDER BY (o->>'match') COLLATE "C"),
    coalesce(a.answer, '')
FROM exam.seat t
JOIN exam.sitting s ON (s.unit_id, s.id) = (t.unit_id, t.sitting_id)
JOIN exam.paper_item i ON (i.unit_id, i.paper_id) = (s.unit_id, s.paper_id)
LEFT JOIN exam.screen_answer a ON (a.unit_id, a.sitting_id, a.student_id, a.item_id) = (t.unit_id, t.sitting_id, t.student_id, i.id)
WHERE t.unit_id = (SELECT tenancy.family_unit()) AND t.student_id = (SELECT tenancy.family_pupil()) AND t.sitting_id = sitting
    AND exam.seat_open(t.ends_at, t.finished_at) AND (only_item IS NULL OR i.id = only_item) AND i.frozen IS NOT NULL
ORDER BY i.position
$$;
CREATE POLICY screen_answer_owner ON screen_answer FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_pupil()));

REVOKE ALL ON FUNCTION seat_open(timestamptz, timestamptz), family_exams(), family_start(uuid, text), family_questions(uuid, uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION seat_open(timestamptz, timestamptz) TO cendekia_app, cendekia_family;
GRANT EXECUTE ON FUNCTION family_exams(), family_start(uuid, text), family_questions(uuid, uuid) TO cendekia_family;

-- +goose Down
DROP FUNCTION family_exams(), family_start(uuid, text), family_questions(uuid, uuid);
DROP TABLE screen_answer, seat;
DROP FUNCTION seat_open(timestamptz, timestamptz);
DROP POLICY sitting_family ON sitting;
DROP POLICY sitting_family_lock ON sitting;
DROP POLICY paper_family ON paper;
DROP POLICY paper_family_lock ON paper;
DROP POLICY paper_item_family ON paper_item;
REVOKE USAGE ON SCHEMA exam FROM cendekia_family;
ALTER TABLE sitting DROP COLUMN on_screen, DROP COLUMN opens_at, DROP COLUMN closes_at, DROP COLUMN shuffled, DROP COLUMN code;
REVOKE UPDATE (held_on) ON sitting FROM cendekia_app;
