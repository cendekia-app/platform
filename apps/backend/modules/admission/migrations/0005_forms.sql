-- +goose Up
-- Forms per kind of school (0059). What a wave asks is fixed when it opens, so it stands on the wave itself; the domain checks it.
ALTER TABLE intake
    ADD COLUMN track text NOT NULL DEFAULT '' CHECK (length(track) <= 60),
    ADD COLUMN form jsonb NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(form) = 'object' AND length(form::text) <= 131072),
    ADD COLUMN later_documents text[] NOT NULL DEFAULT '{}' CHECK (NOT later_documents && documents),
    ADD COLUMN language text NOT NULL DEFAULT 'id' CHECK (language IN ('id', 'en')),
    ADD COLUMN information text NOT NULL DEFAULT '' CHECK (length(information) <= 2000);
GRANT UPDATE (track, form, later_documents, language, information) ON intake TO cendekia_app;
GRANT SELECT (track, form, later_documents, language, information) ON intake TO cendekia_applicant;

-- What a family wrote, one sealed row per part. It belongs to the form sent online, or to the application of a child who
-- registered at the counter. An application made of an online form reads the answers of that form.
CREATE TABLE answer (
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    submission_id  uuid,
    application_id uuid,
    part           text NOT NULL CHECK (part ~ '^[a-z_]{1,30}$'),
    ciphertext     bytea NOT NULL CHECK (length(ciphertext) <= 65536),
    key_version    smallint NOT NULL,
    -- When the guardian agreed to the use of a part about health or income (FR-024).
    agreed_at      timestamptz,
    saved_at       timestamptz NOT NULL,
    CHECK (num_nonnulls(submission_id, application_id) = 1),
    CHECK (part NOT IN ('health', 'support') OR agreed_at IS NOT NULL),
    UNIQUE NULLS NOT DISTINCT (unit_id, submission_id, application_id, part),
    FOREIGN KEY (unit_id, submission_id) REFERENCES submission (unit_id, id),
    FOREIGN KEY (unit_id, application_id) REFERENCES application (unit_id, id)
);
CREATE INDEX answer_application ON answer (unit_id, application_id);
ALTER TABLE answer ENABLE ROW LEVEL SECURITY;
ALTER TABLE answer FORCE ROW LEVEL SECURITY;
CREATE POLICY answer_tenant ON answer TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, DELETE, UPDATE (ciphertext, key_version, agreed_at, saved_at) ON answer TO cendekia_app;

-- A family writes the answers of its own form until the office decides.
GRANT SELECT, INSERT, DELETE, UPDATE (ciphertext, key_version, agreed_at, saved_at) ON answer TO cendekia_applicant;
CREATE POLICY answer_applicant ON answer TO cendekia_applicant
    USING (EXISTS (SELECT FROM admission.submission s WHERE (s.unit_id, s.id) = (answer.unit_id, submission_id) AND s.erased_at IS NULL))
    WITH CHECK (EXISTS (SELECT FROM admission.submission s WHERE (s.unit_id, s.id) = (answer.unit_id, submission_id)
        AND s.state IN ('draft', 'waiting', 'returned')));

-- FR-010: a form is a draft until the family sends it.
ALTER TABLE submission DROP CONSTRAINT submission_state_check,
    ADD CONSTRAINT submission_state_check CHECK (state IN ('draft', 'waiting', 'returned', 'taken', 'refused', 'withdrawn'));
GRANT UPDATE (sent_at) ON submission TO cendekia_applicant;
ALTER POLICY submission_applicant_sends ON submission
    WITH CHECK (state IN ('draft', 'waiting') AND application_id IS NULL AND request_digest = (SELECT admission.applicant_request()));
ALTER POLICY submission_applicant_changes ON submission
    USING (state IN ('draft', 'waiting', 'returned')) WITH CHECK (state IN ('draft', 'waiting', 'returned', 'withdrawn'));
ALTER POLICY submission_document_applicant ON submission_document
    WITH CHECK (EXISTS (SELECT FROM admission.submission s WHERE (s.unit_id, s.id) = (submission_document.unit_id, submission_id)
        AND s.state IN ('draft', 'waiting', 'returned')));

-- FR-023: the answers go with the details. Those of a child who became a pupil stay with the application.
GRANT SELECT (unit_id, submission_id, application_id), DELETE ON answer TO cendekia_admission_erase;
GRANT SELECT (application_id) ON submission TO cendekia_admission_erase;
CREATE POLICY erase_write ON answer TO cendekia_admission_erase USING (unit_id = (SELECT tenancy.current_unit()));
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
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION erase_submissions(gone uuid[]) RETURNS void LANGUAGE sql SECURITY DEFINER
SET search_path = pg_catalog, pg_temp AS $$
    DELETE FROM admission.submission_document d
    WHERE d.unit_id = (SELECT tenancy.current_unit()) AND d.submission_id = ANY (gone)
      AND d.submission_id IN (SELECT admission.erasable_submissions());
    DELETE FROM admission.answer w
    WHERE w.unit_id = (SELECT tenancy.current_unit()) AND w.submission_id = ANY (gone)
      AND w.submission_id IN (SELECT admission.erasable_submissions())
      AND NOT EXISTS (SELECT FROM admission.submission s JOIN admission.application a ON (a.unit_id, a.id) = (s.unit_id, s.application_id)
          WHERE (s.unit_id, s.id) = (w.unit_id, w.submission_id) AND a.status = 'enrolled');
    UPDATE admission.submission s
    SET code_digest = NULL, request_digest = NULL, child_name = NULL, name_key = NULL, gender = NULL, birth_date = NULL,
        birth_place = NULL, nisn = NULL, previous_school = NULL, guardian_name = NULL, relationship = NULL,
        phone_ciphertext = NULL, phone_key_version = NULL, reason = '', erased_at = now()
    WHERE s.unit_id = (SELECT tenancy.current_unit()) AND s.id = ANY (gone)
      AND s.id IN (SELECT admission.erasable_submissions());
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
    )
    UPDATE admission.application_event e SET reason = ''
    FROM gone WHERE (e.unit_id, e.application_id) = (gone.unit_id, gone.id)
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION erase_submissions(gone uuid[]) RETURNS void LANGUAGE sql SECURITY DEFINER
SET search_path = pg_catalog, pg_temp AS $$
    DELETE FROM admission.submission_document d
    WHERE d.unit_id = (SELECT tenancy.current_unit()) AND d.submission_id = ANY (gone)
      AND d.submission_id IN (SELECT admission.erasable_submissions());
    UPDATE admission.submission s
    SET code_digest = NULL, request_digest = NULL, child_name = NULL, name_key = NULL, gender = NULL, birth_date = NULL,
        birth_place = NULL, nisn = NULL, previous_school = NULL, guardian_name = NULL, relationship = NULL,
        phone_ciphertext = NULL, phone_key_version = NULL, reason = '', erased_at = now()
    WHERE s.unit_id = (SELECT tenancy.current_unit()) AND s.id = ANY (gone)
      AND s.id IN (SELECT admission.erasable_submissions());
$$;
-- +goose StatementEnd
DROP TABLE answer;
REVOKE SELECT (application_id) ON submission FROM cendekia_admission_erase;
REVOKE UPDATE (sent_at) ON submission FROM cendekia_applicant;
UPDATE submission SET state = 'returned' WHERE state = 'draft';
ALTER TABLE submission DROP CONSTRAINT submission_state_check,
    ADD CONSTRAINT submission_state_check CHECK (state IN ('waiting', 'returned', 'taken', 'refused', 'withdrawn'));
ALTER POLICY submission_applicant_sends ON submission
    WITH CHECK (state = 'waiting' AND application_id IS NULL AND request_digest = (SELECT admission.applicant_request()));
ALTER POLICY submission_applicant_changes ON submission
    USING (state IN ('waiting', 'returned'))
    WITH CHECK (state IN ('waiting', 'withdrawn')
        OR (state = 'returned' AND request_digest = (SELECT admission.applicant_request())));
ALTER POLICY submission_document_applicant ON submission_document
    WITH CHECK (EXISTS (SELECT FROM admission.submission s WHERE (s.unit_id, s.id) = (submission_document.unit_id, submission_id)
        AND s.state IN ('waiting', 'returned')));
ALTER TABLE intake DROP COLUMN information, DROP COLUMN language, DROP COLUMN later_documents, DROP COLUMN form, DROP COLUMN track;
