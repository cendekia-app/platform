-- +goose Up
-- Taking the seat (0059/FR-012, FR-020, FR-025): the later part of the form, the statements a guardian agrees to, the day of the letter, and
-- the end of a form that nobody sent.
ALTER TABLE application ADD COLUMN decided_on date;
GRANT UPDATE (decided_on) ON application TO cendekia_app;
GRANT SELECT (decided_on) ON application TO cendekia_applicant;

-- One row per statement of the wave. It is proof, so nobody changes it; it goes only with the details of the child.
CREATE TABLE agreement (
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    application_id uuid NOT NULL,
    statement      smallint NOT NULL CHECK (statement BETWEEN 1 AND 8),
    -- SHA-256 of the title and the text that stood there.
    text_version   bytea NOT NULL CHECK (length(text_version) = 32),
    agreed_by      text NOT NULL CHECK (length(agreed_by) BETWEEN 1 AND 150),
    agreed_at      timestamptz NOT NULL,
    -- Empty when the family agreed online.
    recorded_by    uuid,
    recorded_staff uuid,
    PRIMARY KEY (unit_id, application_id, statement),
    CHECK ((recorded_by IS NULL) = (recorded_staff IS NULL)),
    FOREIGN KEY (unit_id, application_id) REFERENCES application (unit_id, id)
);
ALTER TABLE agreement ENABLE ROW LEVEL SECURITY;
ALTER TABLE agreement FORCE ROW LEVEL SECURITY;
CREATE POLICY agreement_tenant ON agreement TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON agreement TO cendekia_app, cendekia_applicant;
CREATE POLICY agreement_applicant ON agreement FOR SELECT TO cendekia_applicant
    USING (EXISTS (SELECT FROM admission.application a WHERE (a.unit_id, a.id) = (agreement.unit_id, application_id)));
CREATE POLICY agreement_applicant_agrees ON agreement FOR INSERT TO cendekia_applicant
    WITH CHECK (recorded_by IS NULL AND EXISTS (SELECT FROM admission.application a
        WHERE (a.unit_id, a.id) = (agreement.unit_id, application_id) AND a.status = 'accepted'));

-- BR-008: a family writes until the office takes its form in, and again between taking the seat and becoming a pupil. The policies of
-- submission and application leave it only its own rows.
CREATE FUNCTION applicant_writes(unit uuid, submission uuid) RETURNS boolean LANGUAGE sql STABLE PARALLEL SAFE AS $$
    SELECT EXISTS (SELECT FROM admission.submission s
        LEFT JOIN admission.application a ON (a.unit_id, a.id) = (s.unit_id, s.application_id)
        WHERE (s.unit_id, s.id) = (unit, submission) AND s.erased_at IS NULL
          AND (s.state IN ('draft', 'waiting', 'returned') OR a.status = 'accepted'))
$$;
ALTER POLICY answer_applicant ON answer WITH CHECK (admission.applicant_writes(unit_id, submission_id));
ALTER POLICY submission_document_applicant ON submission_document WITH CHECK (admission.applicant_writes(unit_id, submission_id));
CREATE POLICY answer_applicant_removes ON answer AS RESTRICTIVE FOR DELETE TO cendekia_applicant
    USING (admission.applicant_writes(unit_id, submission_id));
CREATE POLICY submission_document_applicant_removes ON submission_document AS RESTRICTIVE FOR DELETE TO cendekia_applicant
    USING (admission.applicant_writes(unit_id, submission_id));

-- FR-023 and FR-025: the agreements go with the details, and a draft goes 30 days after its wave closed.
GRANT SELECT (unit_id, application_id), DELETE ON agreement TO cendekia_admission_erase;
CREATE POLICY erase_write ON agreement TO cendekia_admission_erase USING (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT (state) ON submission TO cendekia_admission_erase;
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
    ), agreements AS (
        DELETE FROM admission.agreement g USING gone WHERE (g.unit_id, g.application_id) = (gone.unit_id, gone.id)
    ), results AS (
        DELETE FROM admission.step_result r USING gone WHERE (r.unit_id, r.application_id) = (gone.unit_id, gone.id)
    )
    UPDATE admission.application_event e SET reason = ''
    FROM gone WHERE (e.unit_id, e.application_id) = (gone.unit_id, gone.id)
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION erasable_units() RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp AS $$
    SELECT a.unit_id FROM admission.application a
    JOIN admission.intake i ON (i.unit_id, i.id) = (a.unit_id, a.intake_id)
    WHERE a.erased_at IS NULL AND a.status <> 'enrolled' AND i.closed_at <= now() - interval '180 days'
    UNION
    SELECT s.unit_id FROM admission.submission s
    JOIN admission.intake i ON (i.unit_id, i.id) = (s.unit_id, s.intake_id)
    WHERE s.erased_at IS NULL AND i.closed_at <= now() - CASE s.state WHEN 'draft' THEN interval '30 days' ELSE interval '180 days' END
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION erasable_submissions() RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp AS $$
    SELECT s.id FROM admission.submission s
    JOIN admission.intake i ON (i.unit_id, i.id) = (s.unit_id, s.intake_id)
    WHERE s.unit_id = (SELECT tenancy.current_unit()) AND s.erased_at IS NULL AND i.closed_at <= now() - CASE s.state WHEN 'draft' THEN interval '30 days' ELSE interval '180 days' END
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
    ), seats AS (
        DELETE FROM admission.session_seat t USING gone WHERE (t.unit_id, t.application_id) = (gone.unit_id, gone.id)
    ), results AS (
        DELETE FROM admission.step_result r USING gone WHERE (r.unit_id, r.application_id) = (gone.unit_id, gone.id)
    )
    UPDATE admission.application_event e SET reason = ''
    FROM gone WHERE (e.unit_id, e.application_id) = (gone.unit_id, gone.id)
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION erasable_units() RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp AS $$
    SELECT a.unit_id FROM admission.application a
    JOIN admission.intake i ON (i.unit_id, i.id) = (a.unit_id, a.intake_id)
    WHERE a.erased_at IS NULL AND a.status <> 'enrolled' AND i.closed_at <= now() - interval '180 days'
    UNION
    SELECT s.unit_id FROM admission.submission s
    JOIN admission.intake i ON (i.unit_id, i.id) = (s.unit_id, s.intake_id)
    WHERE s.erased_at IS NULL AND i.closed_at <= now() - interval '180 days'
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION erasable_submissions() RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp AS $$
    SELECT s.id FROM admission.submission s
    JOIN admission.intake i ON (i.unit_id, i.id) = (s.unit_id, s.intake_id)
    WHERE s.unit_id = (SELECT tenancy.current_unit()) AND s.erased_at IS NULL AND i.closed_at <= now() - interval '180 days'
$$;
-- +goose StatementEnd
REVOKE SELECT (state) ON submission FROM cendekia_admission_erase;
DROP POLICY submission_document_applicant_removes ON submission_document;
DROP POLICY answer_applicant_removes ON answer;
ALTER POLICY submission_document_applicant ON submission_document
    WITH CHECK (EXISTS (SELECT FROM admission.submission s WHERE (s.unit_id, s.id) = (submission_document.unit_id, submission_id)
        AND s.state IN ('draft', 'waiting', 'returned')));
ALTER POLICY answer_applicant ON answer
    WITH CHECK (EXISTS (SELECT FROM admission.submission s WHERE (s.unit_id, s.id) = (answer.unit_id, submission_id)
        AND s.state IN ('draft', 'waiting', 'returned')));
DROP FUNCTION applicant_writes(uuid, uuid);
DROP TABLE agreement;
REVOKE SELECT (decided_on) ON application FROM cendekia_applicant;
ALTER TABLE application DROP COLUMN decided_on;
