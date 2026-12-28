-- +goose Up
-- Steps of the selection (0059/FR-014 to FR-019): what a wave asks a child to go through, when, and what came of it.
ALTER TABLE intake
    ADD COLUMN untested boolean NOT NULL DEFAULT false,
    ADD COLUMN steps text[] NOT NULL DEFAULT '{}'
        CHECK (steps <@ ARRAY['observation', 'written_test', 'child_interview', 'parent_interview', 'quran', 'health', 'placement']),
    ADD COLUMN step_weights integer[] NOT NULL DEFAULT '{}'
        CHECK (0 <= ALL (step_weights) AND 100 >= ALL (step_weights));
-- A wave made before knows only that its grade is the first one, so it keeps the stricter rule.
ALTER TABLE intake NO FORCE ROW LEVEL SECURITY;
UPDATE intake SET untested = first_grade WHERE first_grade;
ALTER TABLE intake FORCE ROW LEVEL SECURITY;
-- FR-015: only a kindergarten and the first grade of a primary school are kept from tests. A first grade of an SMP or SMA is not.
ALTER TABLE intake
    ALTER COLUMN untested DROP DEFAULT,
    DROP CONSTRAINT intake_check1,
    ADD CONSTRAINT intake_untested CHECK (NOT (untested AND (ranking = 'score' OR 'written_test' = ANY (steps) OR 0 < ANY (step_weights)))),
    ADD CONSTRAINT intake_steps CHECK (cardinality(steps) = cardinality(step_weights) AND (ranking = 'score' OR 0 = ALL (step_weights)));
GRANT UPDATE (untested, steps, step_weights) ON intake TO cendekia_app;
GRANT SELECT (steps) ON intake TO cendekia_applicant;

-- The steps that are over for a child: done, or waived.
ALTER TABLE application ADD COLUMN steps_settled text[] NOT NULL DEFAULT '{}';
GRANT UPDATE (steps_settled) ON application TO cendekia_app;

-- One session of a step. taken counts its places, so that the last one is never given twice (NFR-002).
CREATE TABLE session (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    intake_id      uuid NOT NULL,
    step           text NOT NULL,
    day            date NOT NULL,
    starts_at      text NOT NULL CHECK (starts_at ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'),
    ends_at        text NOT NULL CHECK (ends_at ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$' AND ends_at > starts_at),
    place          text NOT NULL CHECK (length(place) BETWEEN 1 AND 120),
    room           integer NOT NULL CHECK (room BETWEEN 1 AND 1000),
    taken          integer NOT NULL DEFAULT 0,
    family_picks   boolean NOT NULL DEFAULT false,
    examiner_staff uuid,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    request_by     uuid NOT NULL,
    request_key    text NOT NULL CHECK (length(request_key) BETWEEN 1 AND 64),
    fingerprint    text NOT NULL CHECK (length(fingerprint) = 64),
    CONSTRAINT session_room_left CHECK (taken BETWEEN 0 AND room),
    UNIQUE (unit_id, id, step),
    UNIQUE (unit_id, request_by, request_key),
    FOREIGN KEY (unit_id, intake_id) REFERENCES intake (unit_id, id)
);
CREATE INDEX session_intake ON session (unit_id, intake_id, day);
CREATE INDEX session_examiner ON session (unit_id, examiner_staff, day);

-- BR-007: a child sits in one session per step.
CREATE TABLE session_seat (
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    application_id uuid NOT NULL,
    step           text NOT NULL,
    session_id     uuid NOT NULL,
    PRIMARY KEY (unit_id, application_id, step),
    FOREIGN KEY (unit_id, application_id) REFERENCES application (unit_id, id),
    FOREIGN KEY (unit_id, session_id, step) REFERENCES session (unit_id, id, step)
);
CREATE INDEX session_seat_session ON session_seat (unit_id, session_id);

-- What was recorded. A wrong result is voided and written again, never changed.
CREATE TABLE step_result (
    id               uuid PRIMARY KEY,
    unit_id          uuid NOT NULL DEFAULT tenancy.current_unit(),
    application_id   uuid NOT NULL,
    step             text NOT NULL,
    outcome          text NOT NULL CHECK (outcome IN ('done', 'absent', 'waived')),
    mark             integer CHECK (mark BETWEEN 0 AND 10000),
    verdict          text NOT NULL DEFAULT '' CHECK (verdict IN ('', 'fits', 'talk', 'unfit')),
    note_ciphertext  bytea CHECK (length(note_ciphertext) <= 8192),
    note_key_version smallint,
    recorded_by      uuid NOT NULL,
    recorded_staff   uuid NOT NULL,
    recorded_at      timestamptz NOT NULL,
    voided_by        uuid,
    voided_staff     uuid,
    voided_at        timestamptz,
    CHECK ((note_ciphertext IS NULL) = (note_key_version IS NULL)),
    CHECK (outcome = 'done' OR (mark IS NULL AND verdict = '')),
    CHECK (outcome <> 'waived' OR note_ciphertext IS NOT NULL),
    CHECK (num_nonnulls(voided_by, voided_staff, voided_at) IN (0, 3)),
    FOREIGN KEY (unit_id, application_id) REFERENCES application (unit_id, id)
);
CREATE UNIQUE INDEX step_result_live ON step_result (unit_id, application_id, step) WHERE voided_at IS NULL;

-- +goose StatementBegin
DO $$
DECLARE tab text;
BEGIN
    FOREACH tab IN ARRAY ARRAY['session', 'session_seat', 'step_result'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', tab);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', tab);
        EXECUTE format('CREATE POLICY %I ON %I TO cendekia_app USING (unit_id = (SELECT tenancy.current_unit())
            OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', tab || '_tenant', tab);
    END LOOP;
END $$;
-- +goose StatementEnd
GRANT SELECT, INSERT, DELETE, UPDATE (day, starts_at, ends_at, place, room, taken, family_picks, examiner_staff, version) ON session TO cendekia_app;
GRANT SELECT, INSERT, DELETE ON session_seat TO cendekia_app;
GRANT SELECT, INSERT, UPDATE (voided_by, voided_staff, voided_at) ON step_result TO cendekia_app;

-- A family sees its own places and the sessions it may choose. It has no grant on results (NFR-003) or on who holds a session.
GRANT SELECT (intake_id, number, steps_settled) ON application TO cendekia_applicant;
GRANT SELECT (id, unit_id, intake_id, step, day, starts_at, ends_at, place, room, taken, family_picks) ON session TO cendekia_applicant;
GRANT SELECT ON session_seat TO cendekia_applicant;
CREATE POLICY session_seat_applicant ON session_seat FOR SELECT TO cendekia_applicant
    USING (EXISTS (SELECT FROM admission.application a WHERE (a.unit_id, a.id) = (session_seat.unit_id, application_id)));
CREATE POLICY session_applicant ON session FOR SELECT TO cendekia_applicant
    USING (EXISTS (SELECT FROM admission.application a WHERE (a.unit_id, a.intake_id) = (session.unit_id, session.intake_id))
        AND (family_picks OR EXISTS (SELECT FROM admission.session_seat t WHERE (t.unit_id, t.session_id) = (session.unit_id, session.id))));

-- FR-023: the places and the results go with the details.
GRANT SELECT (unit_id, application_id), DELETE ON session_seat, step_result TO cendekia_admission_erase;
CREATE POLICY erase_write ON session_seat TO cendekia_admission_erase USING (unit_id = (SELECT tenancy.current_unit()));
CREATE POLICY erase_write ON step_result TO cendekia_admission_erase USING (unit_id = (SELECT tenancy.current_unit()));
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION erase_applications() RETURNS void LANGUAGE sql SECURITY DEFINER
SET search_path = pg_catalog, pg_temp AS $$
    WITH gone AS (
        UPDATE admission.application a
        SET child_name = NULL, name_key = NULL, gender = NULL, birth_date = NULL, birth_place = NULL, nisn = NULL,
            previous_school = NULL, guardian_name = NULL, relationship = NULL, phone_ciphertext = NULL,
            phone_key_version = NULL, score = NULL, fingerprint = repeat('0', 64), erased_at = now()
        FROM admission.intake i
        WHERE (i.unit_id, i.id) = (a.unit_id, a.intake_id) AND a.unit_id = (SELECT tenancy.current_unit())
          AND a.erased_at IS NULL AND a.status <> 'enrolled' AND i.closed_at <= now() - interval '180 days'
        RETURNING a.unit_id, a.id
    ), answers AS (
        DELETE FROM admission.answer w USING gone WHERE (w.unit_id, w.application_id) = (gone.unit_id, gone.id)
    ), seats AS (
        DELETE FROM admission.session_seat t USING gone WHERE (t.unit_id, t.application_id) = (gone.unit_id, gone.id)
    ), results AS (
        DELETE FROM admission.step_result r USING gone WHERE (r.unit_id, r.application_id) = (gone.unit_id, gone.id)
    )
    UPDATE admission.application_event e SET reason = ''
    FROM gone WHERE (e.unit_id, e.application_id) = (gone.unit_id, gone.id)
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION erase_applications() RETURNS void LANGUAGE sql SECURITY DEFINER
SET search_path = pg_catalog, pg_temp AS $$
    WITH gone AS (
        UPDATE admission.application a
        SET child_name = NULL, name_key = NULL, gender = NULL, birth_date = NULL, birth_place = NULL, nisn = NULL,
            previous_school = NULL, guardian_name = NULL, relationship = NULL, phone_ciphertext = NULL,
            phone_key_version = NULL, score = NULL, fingerprint = repeat('0', 64), erased_at = now()
        FROM admission.intake i
        WHERE (i.unit_id, i.id) = (a.unit_id, a.intake_id) AND a.unit_id = (SELECT tenancy.current_unit())
          AND a.erased_at IS NULL AND a.status <> 'enrolled' AND i.closed_at <= now() - interval '180 days'
        RETURNING a.unit_id, a.id
    ), answers AS (
        DELETE FROM admission.answer w USING gone WHERE (w.unit_id, w.application_id) = (gone.unit_id, gone.id)
    )
    UPDATE admission.application_event e SET reason = ''
    FROM gone WHERE (e.unit_id, e.application_id) = (gone.unit_id, gone.id)
$$;
-- +goose StatementEnd
DROP TABLE step_result;
DROP POLICY session_applicant ON session;
DROP TABLE session_seat;
DROP TABLE session;
REVOKE SELECT (intake_id, number, steps_settled) ON application FROM cendekia_applicant;
ALTER TABLE application DROP COLUMN steps_settled;
ALTER TABLE intake DROP CONSTRAINT intake_steps, DROP CONSTRAINT intake_untested;
-- A first grade that ranks by score is legal above, so the old rule holds for new rows only.
ALTER TABLE intake ADD CONSTRAINT intake_check1 CHECK (NOT (first_grade AND ranking = 'score')) NOT VALID;
ALTER TABLE intake DROP COLUMN step_weights, DROP COLUMN steps, DROP COLUMN untested;
