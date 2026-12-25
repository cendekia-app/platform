-- +goose Up
-- A sitting is on paper, or on screen with its opening hours and the code that starts it (0047).
ALTER TABLE sitting
    ADD COLUMN on_screen boolean NOT NULL DEFAULT false,
    ADD COLUMN opens_at timestamptz,
    ADD COLUMN closes_at timestamptz,
    ADD COLUMN shuffled boolean NOT NULL DEFAULT false,
    ADD COLUMN code text,
    ADD COLUMN guard text NOT NULL DEFAULT 'none' CHECK (guard IN ('none', 'focus', 'locked')),
    ADD CONSTRAINT sitting_screen CHECK (num_nonnulls(opens_at, closes_at, code) = CASE WHEN on_screen THEN 3 ELSE 0 END
        AND (on_screen OR (NOT shuffled AND guard = 'none'))),
    ADD CONSTRAINT sitting_hours CHECK (closes_at > opens_at),
    ADD CONSTRAINT sitting_code CHECK (code ~ '^[A-HJKMNP-Z2-9]{6}$');
GRANT UPDATE (held_on, on_screen, opens_at, closes_at, shuffled, code, guard) ON sitting TO cendekia_app;

-- What a class types to begin. In a guarded exam it changes every five minutes, so a code sent out of the room is soon
-- worth nothing (0048 FR-005).
CREATE FUNCTION code_at(code text, sitting uuid, guard text, at timestamptz) RETURNS text LANGUAGE sql IMMUTABLE
    AS $$
SELECT CASE WHEN guard = 'none' THEN code ELSE (
    SELECT string_agg(substr('ABCDEFGHJKMNPQRSTUVWXYZ23456789', get_byte(h.sum, i) % 31 + 1, 1), '' ORDER BY i)
    FROM (SELECT sha256(convert_to(code || sitting::text || floor(extract(epoch FROM at) / 300)::bigint::text, 'UTF8')) AS sum) AS h,
        generate_series(0, 5) AS i) END
$$;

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
    device      uuid, -- the one screen that counts
    seen_at     timestamptz,
    held_at     timestamptz, -- locked until a teacher lets the pupil go on
    PRIMARY KEY (unit_id, sitting_id, student_id),
    FOREIGN KEY (unit_id, sitting_id) REFERENCES sitting (unit_id, id)
);
CREATE INDEX seat_student ON seat (unit_id, student_id);

-- What happened around the exam, never what was on the screen (0048). A person decides what it means.
CREATE TABLE seat_event (
    unit_id     uuid NOT NULL DEFAULT tenancy.current_unit(),
    id          uuid NOT NULL,
    sitting_id  uuid NOT NULL,
    student_id  uuid NOT NULL,
    kind        text NOT NULL CHECK (kind IN ('left', 'windowed', 'copied', 'pasted', 'inserted', 'screens', 'moved', 'held', 'released')),
    seconds     integer CHECK (seconds BETWEEN 0 AND 36000), -- how long it lasted, once that is known
    happened_at timestamptz NOT NULL,
    PRIMARY KEY (unit_id, id),
    FOREIGN KEY (unit_id, sitting_id, student_id) REFERENCES seat (unit_id, sitting_id, student_id)
);
CREATE INDEX seat_event_seat ON seat_event (unit_id, sitting_id, student_id, happened_at);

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
    FOREACH t IN ARRAY ARRAY['seat', 'screen_answer', 'seat_event'] LOOP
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
GRANT SELECT, INSERT, UPDATE (ends_at, finished_at, mark, held_at) ON seat TO cendekia_app;
GRANT SELECT, INSERT ON seat_event TO cendekia_app;
GRANT SELECT ON screen_answer TO cendekia_app;

-- A seat is open until it is handed in or 15 seconds after its end, by the clock of the database (BR-002).
CREATE FUNCTION seat_open(ends_at timestamptz, finished_at timestamptz) RETURNS boolean LANGUAGE sql STABLE
    AS $$ SELECT finished_at IS NULL AND now() < ends_at + interval '15 seconds' $$;

-- The signed-in pupil uses their own open seat. A guardian has no pupil in the scope and gets nothing.
GRANT USAGE ON SCHEMA exam TO cendekia_family;
GRANT SELECT (unit_id, sitting_id, student_id, ends_at, finished_at, device, held_at), UPDATE (finished_at) ON seat TO cendekia_family;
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
        AND s.student_id = screen_answer.student_id AND s.held_at IS NULL AND exam.seat_open(s.ends_at, s.finished_at))';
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
CREATE POLICY seat_owner_change ON seat FOR UPDATE TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_pupil()));
CREATE POLICY seat_event_owner ON seat_event TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_pupil()));

-- The exams of the pupil's class of today and those they took, without a question and without the code.
CREATE FUNCTION family_exams() RETURNS TABLE (sitting_id uuid, teaching_id uuid, title text, minutes smallint, instructions text,
        questions integer, opens_at timestamptz, closes_at timestamptz, shuffled boolean, seed integer, state text, seconds_left integer,
        ends_at timestamptz, finished_at timestamptz, mark smallint, guard text, held boolean)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = exam, pg_temp
    AS $$
SELECT s.id, s.teaching_id, p.title, p.minutes, p.instructions,
    (SELECT count(*)::int FROM exam.paper_item i WHERE i.unit_id = p.unit_id AND i.paper_id = p.id),
    s.opens_at, s.closes_at, s.shuffled, coalesce(t.seed, 0),
    CASE WHEN t.student_id IS NOT NULL THEN CASE WHEN t.finished_at IS NULL AND now() < t.ends_at THEN 'running' ELSE 'finished' END
        WHEN now() < s.opens_at THEN 'upcoming' WHEN now() < s.closes_at THEN 'open' ELSE 'closed' END,
    greatest(0, ceil(extract(epoch FROM t.ends_at - now())))::int, t.ends_at, t.finished_at, t.mark, s.guard, t.held_at IS NOT NULL
FROM exam.sitting s
JOIN exam.paper p ON (p.unit_id, p.id) = (s.unit_id, s.paper_id) AND p.status = 'final'
LEFT JOIN exam.seat t ON (t.unit_id, t.sitting_id) = (s.unit_id, s.id) AND t.student_id = (SELECT tenancy.family_pupil())
WHERE s.unit_id = (SELECT tenancy.family_unit()) AND s.on_screen AND (SELECT tenancy.family_pupil()) IS NOT NULL
    AND (t.student_id IS NOT NULL OR s.class_group_id = (SELECT tenancy.family_class()))
    AND greatest(s.closes_at, t.ends_at) > now() - interval '30 days'
ORDER BY s.opens_at, s.id
$$;

-- Starts the time of the pupil, once, and ties the exam to one device. Answers 'started', 'running' for a seat that exists,
-- 'held', 'code', 'closed' or 'missing'. Going on elsewhere closes the first device, and waits for a teacher when guarded.
-- +goose StatementBegin
CREATE FUNCTION family_start(sitting uuid, typed text, by_device uuid) RETURNS text
    LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = exam, pg_temp
    AS $$
DECLARE
    unit uuid := tenancy.family_unit();
    pupil uuid := tenancy.family_pupil();
    s record;
    minutes integer;
    t record;
BEGIN
    IF pupil IS NULL THEN
        RETURN 'missing';
    END IF;
    SELECT e.device, e.held_at, exam.seat_open(e.ends_at, e.finished_at) AS open, x.guard INTO t
        FROM exam.seat e JOIN exam.sitting x ON (x.unit_id, x.id) = (e.unit_id, e.sitting_id)
        WHERE e.unit_id = unit AND e.sitting_id = sitting AND e.student_id = pupil FOR UPDATE OF e;
    IF FOUND THEN
        IF t.open AND t.device IS DISTINCT FROM by_device THEN
            IF t.device IS NOT NULL THEN
                INSERT INTO exam.seat_event (unit_id, id, sitting_id, student_id, kind, happened_at)
                    VALUES (unit, gen_random_uuid(), sitting, pupil, 'moved', now());
                IF t.guard <> 'none' THEN
                    t.held_at := coalesce(t.held_at, now());
                END IF;
            END IF;
            UPDATE exam.seat e SET device = by_device, held_at = t.held_at, seen_at = now()
                WHERE e.unit_id = unit AND e.sitting_id = sitting AND e.student_id = pupil;
        END IF;
        RETURN CASE WHEN t.open AND t.held_at IS NOT NULL THEN 'held' ELSE 'running' END;
    END IF;
    -- The hours and the questions stay as they are while the pupil sits down: sitting first, as a teacher's writes do.
    SELECT x.paper_id, x.opens_at, x.closes_at, x.code, x.guard INTO s FROM exam.sitting x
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
    -- The code of the five minutes before still counts: somebody is just typing it.
    IF upper(replace(typed, ' ', '')) NOT IN (exam.code_at(s.code, sitting, s.guard, now()), exam.code_at(s.code, sitting, s.guard, now() - interval '5 minutes')) THEN
        RETURN 'code';
    END IF;
    INSERT INTO exam.seat (unit_id, sitting_id, student_id, started_at, ends_at, seed, device, seen_at)
        VALUES (unit, sitting, pupil, now(), least(now() + make_interval(mins => minutes), s.closes_at), floor(random() * 2147483647)::int, by_device, now())
        ON CONFLICT DO NOTHING;
    RETURN CASE WHEN FOUND THEN 'started' ELSE 'running' END;
END
$$;
-- +goose StatementEnd

-- Says that the pupil is there, keeps what happened since, and locks a guarded exam at the third time the pupil left it.
-- Answers 'working', 'held', 'moved' to another device, 'over' or 'missing', and how often they left since the last release.
-- An event sent again only learns how long it lasted.
-- +goose StatementBegin
CREATE FUNCTION family_presence(sitting uuid, by_device uuid, happened jsonb, OUT standing text, OUT leaves integer)
    LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = exam, pg_temp
    AS $$
DECLARE
    unit uuid := tenancy.family_unit();
    pupil uuid := tenancy.family_pupil();
    t record;
BEGIN
    leaves := 0;
    SELECT e.device, e.held_at, exam.seat_open(e.ends_at, e.finished_at) AS open, x.guard INTO t
        FROM exam.seat e JOIN exam.sitting x ON (x.unit_id, x.id) = (e.unit_id, e.sitting_id)
        WHERE e.unit_id = unit AND e.sitting_id = sitting AND e.student_id = pupil FOR UPDATE OF e;
    IF NOT FOUND THEN
        standing := 'missing';
        RETURN;
    ELSIF NOT t.open THEN
        standing := 'over';
        RETURN;
    ELSIF t.device IS DISTINCT FROM by_device THEN
        standing := 'moved';
        RETURN;
    END IF;
    -- 500 events say enough about one pupil.
    IF (SELECT count(*) FROM exam.seat_event v WHERE v.unit_id = unit AND v.sitting_id = sitting AND v.student_id = pupil) < 500 THEN
        INSERT INTO exam.seat_event AS v (unit_id, id, sitting_id, student_id, kind, seconds, happened_at)
            SELECT unit, x.id, sitting, pupil, x.kind, x.seconds, now() - make_interval(secs => x.ago)
            FROM jsonb_to_recordset(happened) AS x(id uuid, kind text, seconds integer, ago integer)
            ON CONFLICT (unit_id, id) DO UPDATE SET seconds = excluded.seconds
                WHERE v.sitting_id = excluded.sitting_id AND v.student_id = excluded.student_id;
    END IF;
    SELECT count(*) INTO leaves FROM exam.seat_event v
        WHERE v.unit_id = unit AND v.sitting_id = sitting AND v.student_id = pupil AND v.kind IN ('left', 'windowed')
            AND v.happened_at > coalesce((SELECT max(r.happened_at) FROM exam.seat_event r WHERE r.unit_id = unit AND r.sitting_id = sitting
                AND r.student_id = pupil AND r.kind = 'released'), '-infinity');
    IF t.guard <> 'none' AND t.held_at IS NULL AND leaves > 2 THEN
        t.held_at := now();
        INSERT INTO exam.seat_event (unit_id, id, sitting_id, student_id, kind, happened_at) VALUES (unit, gen_random_uuid(), sitting, pupil, 'held', clock_timestamp());
    END IF;
    UPDATE exam.seat e SET seen_at = now(), held_at = t.held_at,
        away = (SELECT least(count(*), 999) FROM exam.seat_event v WHERE v.unit_id = unit AND v.sitting_id = sitting AND v.student_id = pupil AND v.kind IN ('left', 'windowed'))
        WHERE e.unit_id = unit AND e.sitting_id = sitting AND e.student_id = pupil;
    standing := CASE WHEN t.held_at IS NULL THEN 'working' ELSE 'held' END;
END
$$;
-- +goose StatementEnd

-- The questions as they are printed, for a pupil with an open seat, on the device that counts. Every field is named here, so
-- the key, the guide, the indicator and the pairs never leave.
CREATE FUNCTION family_questions(sitting uuid, only_item uuid, by_device uuid) RETURNS TABLE (item_id uuid, points smallint, kind text,
        content jsonb, matches text[], answer text)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = exam, pg_temp
    AS $$
SELECT i.id, i.points, i.frozen->>'kind',
    jsonb_build_object('passage', i.frozen->'content'->'passage', 'passagePicture', i.frozen->'content'->'passagePicture',
        'text', i.frozen->'content'->'text', 'picture', i.frozen->'content'->'picture', 'audio', i.frozen->'content'->'audio',
        'options', (SELECT jsonb_agg(jsonb_build_object('text', o.line->'text', 'picture', o.line->'picture') ORDER BY o.n)
            FROM jsonb_array_elements(i.frozen->'content'->'options') WITH ORDINALITY AS o(line, n))),
    ARRAY(SELECT o->>'match' FROM jsonb_array_elements(i.frozen->'content'->'options') AS o
        WHERE i.frozen->>'kind' = 'match' ORDER BY (o->>'match') COLLATE "C"),
    coalesce(a.answer, '')
FROM exam.seat t
JOIN exam.sitting s ON (s.unit_id, s.id) = (t.unit_id, t.sitting_id)
JOIN exam.paper_item i ON (i.unit_id, i.paper_id) = (s.unit_id, s.paper_id)
LEFT JOIN exam.screen_answer a ON (a.unit_id, a.sitting_id, a.student_id, a.item_id) = (t.unit_id, t.sitting_id, t.student_id, i.id)
WHERE t.unit_id = (SELECT tenancy.family_unit()) AND t.student_id = (SELECT tenancy.family_pupil()) AND t.sitting_id = sitting
    AND exam.seat_open(t.ends_at, t.finished_at) AND t.held_at IS NULL AND t.device = by_device AND (only_item IS NULL OR i.id = only_item) AND i.frozen IS NOT NULL
ORDER BY i.position
$$;
CREATE POLICY screen_answer_owner ON screen_answer FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_pupil()));

REVOKE ALL ON FUNCTION seat_open(timestamptz, timestamptz), code_at(text, uuid, text, timestamptz), family_presence(uuid, uuid, jsonb), family_exams(), family_start(uuid, text, uuid), family_questions(uuid, uuid, uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION seat_open(timestamptz, timestamptz) TO cendekia_app, cendekia_family;
GRANT EXECUTE ON FUNCTION code_at(text, uuid, text, timestamptz) TO cendekia_app;
GRANT EXECUTE ON FUNCTION family_exams(), family_presence(uuid, uuid, jsonb), family_start(uuid, text, uuid), family_questions(uuid, uuid, uuid) TO cendekia_family;

-- +goose Down
DROP FUNCTION family_exams(), family_presence(uuid, uuid, jsonb), code_at(text, uuid, text, timestamptz), family_start(uuid, text, uuid), family_questions(uuid, uuid, uuid);
DROP TABLE screen_answer, seat_event, seat;
DROP FUNCTION seat_open(timestamptz, timestamptz);
DROP POLICY sitting_family ON sitting;
DROP POLICY sitting_family_lock ON sitting;
DROP POLICY paper_family ON paper;
DROP POLICY paper_family_lock ON paper;
DROP POLICY paper_item_family ON paper_item;
REVOKE USAGE ON SCHEMA exam FROM cendekia_family;
ALTER TABLE sitting DROP COLUMN on_screen, DROP COLUMN opens_at, DROP COLUMN closes_at, DROP COLUMN shuffled, DROP COLUMN code, DROP COLUMN guard;
REVOKE UPDATE (held_on) ON sitting FROM cendekia_app;
