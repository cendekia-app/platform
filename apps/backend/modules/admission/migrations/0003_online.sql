-- +goose Up
-- Families apply online (0039). A submission is what a family sends; it becomes an application only when the office
-- takes it in, so it holds no number and no seat.
CREATE TABLE portal (
    unit_id   uuid PRIMARY KEY DEFAULT tenancy.current_unit(),
    address   text NOT NULL UNIQUE CHECK (address ~ '^[a-z0-9][a-z0-9-]{1,38}[a-z0-9]$'),
    unit_name text NOT NULL CHECK (length(unit_name) BETWEEN 1 AND 200),
    published boolean NOT NULL DEFAULT false
);

CREATE TABLE submission (
    id                uuid PRIMARY KEY,
    unit_id           uuid NOT NULL DEFAULT tenancy.current_unit(),
    intake_id         uuid NOT NULL,
    state             text NOT NULL DEFAULT 'waiting' CHECK (state IN ('waiting', 'returned', 'taken', 'refused', 'withdrawn')),
    -- SHA-256 of the code the family keeps, and of the request that made the submission. Neither can be read back.
    code_digest       bytea UNIQUE CHECK (length(code_digest) = 32),
    request_digest    bytea UNIQUE CHECK (length(request_digest) = 32),
    child_name        text,
    name_key          text,
    gender            text CHECK (gender IN ('male', 'female')),
    birth_date        date,
    birth_place       text,
    nisn              text,
    previous_school   text,
    guardian_name     text,
    relationship      text CHECK (relationship IN ('father', 'mother', 'guardian', 'other')),
    phone_ciphertext  bytea,
    phone_key_version smallint,
    consent_at        timestamptz NOT NULL,
    sent_at           timestamptz NOT NULL,
    reason            text NOT NULL DEFAULT '' CHECK (length(reason) <= 200),
    application_id    uuid,
    version           integer NOT NULL DEFAULT 1 CHECK (version > 0),
    erased_at         timestamptz,
    CHECK (erased_at IS NOT NULL OR (code_digest IS NOT NULL AND request_digest IS NOT NULL AND child_name IS NOT NULL
        AND name_key IS NOT NULL AND gender IS NOT NULL AND birth_date IS NOT NULL AND guardian_name IS NOT NULL
        AND relationship IS NOT NULL AND phone_ciphertext IS NOT NULL AND phone_key_version IS NOT NULL)),
    CHECK ((state = 'taken') = (application_id IS NOT NULL)),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, application_id),
    FOREIGN KEY (unit_id, intake_id) REFERENCES intake (unit_id, id),
    FOREIGN KEY (unit_id, application_id) REFERENCES application (unit_id, id)
);
CREATE INDEX submission_queue ON submission (unit_id, intake_id, state, sent_at);

-- One photo per document. Its file has a fixed name made of the unit, the document and the submission, so a new photo
-- replaces the old one and erasing needs no list of files.
CREATE TABLE submission_document (
    unit_id       uuid NOT NULL DEFAULT tenancy.current_unit(),
    submission_id uuid NOT NULL,
    document      text NOT NULL CHECK (document ~ '^[a-z_]{1,20}$'),
    size_bytes    integer NOT NULL CHECK (size_bytes BETWEEN 1 AND 2097152),
    added_at      timestamptz NOT NULL,
    PRIMARY KEY (unit_id, submission_id, document),
    FOREIGN KEY (unit_id, submission_id) REFERENCES submission (unit_id, id)
);

-- 0039/BR-002: when the family applied. Empty means at the counter, when the row was made.
ALTER TABLE application ADD COLUMN applied_at timestamptz;
-- 0039/FR-009: no staff member stands beside a change that the family made.
ALTER TABLE application_event ALTER COLUMN actor_id DROP NOT NULL, ALTER COLUMN actor_staff DROP NOT NULL,
    ADD CHECK ((actor_id IS NULL) = (actor_staff IS NULL));

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['portal', 'submission', 'submission_document'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I TO cendekia_app USING (unit_id = (SELECT tenancy.current_unit())
            OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
    END LOOP;
END
$$;
-- +goose StatementEnd
GRANT SELECT, INSERT, UPDATE (address, unit_name, published) ON portal TO cendekia_app;
GRANT SELECT, UPDATE (state, code_digest, reason, application_id, version) ON submission TO cendekia_app;
GRANT SELECT ON submission_document TO cendekia_app;

-- An anonymous request (0039/NFR-001). The api becomes this role for one transaction and names the address of a page,
-- the digest of a code, or both. The role starts without privileges and gets only what stands here.
-- +goose StatementBegin
DO $$
BEGIN
    CREATE ROLE cendekia_applicant NOLOGIN;
EXCEPTION WHEN duplicate_object OR unique_violation THEN NULL;
END
$$;
-- +goose StatementEnd
-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_auth_members WHERE roleid = 'cendekia_applicant'::regrole AND member = 'cendekia_app'::regrole) THEN
        GRANT cendekia_applicant TO cendekia_app WITH INHERIT FALSE, SET TRUE;
    END IF;
END
$$;
-- +goose StatementEnd
CREATE FUNCTION applicant_page() RETURNS text LANGUAGE sql STABLE PARALLEL SAFE
    AS $$ SELECT NULLIF(current_setting('app.applicant_page', true), '') $$;
CREATE FUNCTION applicant_code() RETURNS bytea LANGUAGE sql STABLE PARALLEL SAFE
    AS $$ SELECT decode(NULLIF(current_setting('app.applicant_code', true), ''), 'hex') $$;
CREATE FUNCTION applicant_request() RETURNS bytea LANGUAGE sql STABLE PARALLEL SAFE
    AS $$ SELECT decode(NULLIF(current_setting('app.applicant_request', true), ''), 'hex') $$;

GRANT USAGE ON SCHEMA admission TO cendekia_applicant;
GRANT SELECT ON portal TO cendekia_applicant;
GRANT SELECT (id, unit_id, name, school_year_id, school_year_name, grade_level_name, opens_on, ends_on, seats, documents,
    status) ON intake TO cendekia_applicant;
GRANT SELECT, INSERT ON submission TO cendekia_applicant;
GRANT UPDATE (state, code_digest, child_name, name_key, gender, birth_date, birth_place, nisn, previous_school,
    guardian_name, relationship, phone_ciphertext, phone_key_version, reason, version) ON submission TO cendekia_applicant;
GRANT SELECT, INSERT, DELETE, UPDATE (size_bytes, added_at) ON submission_document TO cendekia_applicant;
GRANT SELECT (id, unit_id, status, offer_until, reserve_place, version) ON application TO cendekia_applicant;

-- The submission of a code, or of a request that is sent again. This policy reads no other table, so the ones below can
-- build on it.
CREATE POLICY submission_applicant ON submission TO cendekia_applicant
    USING (code_digest = (SELECT admission.applicant_code()) OR request_digest = (SELECT admission.applicant_request()))
    WITH CHECK (code_digest = (SELECT admission.applicant_code()));
CREATE POLICY submission_applicant_sends ON submission AS RESTRICTIVE FOR INSERT TO cendekia_applicant
    WITH CHECK (state = 'waiting' AND application_id IS NULL AND request_digest = (SELECT admission.applicant_request()));
-- Only the office takes in, returns or refuses, and what it decided stays.
CREATE POLICY submission_applicant_changes ON submission AS RESTRICTIVE FOR UPDATE TO cendekia_applicant
    USING (state IN ('waiting', 'returned'))
WITH CHECK (state IN ('waiting', 'withdrawn')
    OR (state = 'returned' AND request_digest = (SELECT admission.applicant_request())));

-- The original request may replace only its code on a returned form. Compare old and new rows here
-- because a policy's WITH CHECK sees only the new row.
-- +goose StatementBegin
CREATE FUNCTION keep_returned_form() RETURNS trigger LANGUAGE plpgsql SET search_path = '' AS $$
BEGIN
    IF current_user = 'cendekia_applicant'
        AND (OLD.state <> 'returned' OR NEW.reason IS DISTINCT FROM OLD.reason
            OR (admission.applicant_request() IS NOT NULL
                AND to_jsonb(NEW) - 'code_digest' IS DISTINCT FROM to_jsonb(OLD) - 'code_digest')) THEN
        RAISE EXCEPTION 'only the office can return a form' USING ERRCODE = '42501';
    END IF;
    RETURN NEW;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER keep_returned_form BEFORE UPDATE ON submission
    FOR EACH ROW WHEN (NEW.state = 'returned') EXECUTE FUNCTION keep_returned_form();

CREATE POLICY submission_document_applicant ON submission_document TO cendekia_applicant
    USING (EXISTS (SELECT FROM admission.submission s WHERE (s.unit_id, s.id) = (submission_document.unit_id, submission_id) AND s.erased_at IS NULL))
    WITH CHECK (EXISTS (SELECT FROM admission.submission s WHERE (s.unit_id, s.id) = (submission_document.unit_id, submission_id)
        AND s.state IN ('waiting', 'returned')));
CREATE POLICY portal_applicant ON portal FOR SELECT TO cendekia_applicant
    USING (published AND address = (SELECT admission.applicant_page())
        OR EXISTS (SELECT FROM admission.submission s WHERE s.unit_id = portal.unit_id));
-- The policy of 0001 names no role, so it also answers this one: with no unit set it matches nothing.
CREATE POLICY intake_applicant ON intake FOR SELECT TO cendekia_applicant
    USING (status = 'open' AND EXISTS (SELECT FROM admission.portal p WHERE p.unit_id = intake.unit_id AND p.address = (SELECT admission.applicant_page()))
        OR EXISTS (SELECT FROM admission.submission s WHERE (s.unit_id, s.intake_id) = (intake.unit_id, intake.id)));
CREATE POLICY application_applicant ON application FOR SELECT TO cendekia_applicant
    USING (EXISTS (SELECT FROM admission.submission s WHERE (s.unit_id, s.application_id) = (application.unit_id, application.id)));
GRANT USAGE ON SCHEMA tenancy TO cendekia_applicant;

-- 0039/FR-011. A closed wave loses its submissions with its applications, whatever became of them. The files go first,
-- by the fixed names of the submissions that erasable_submissions() lists.
GRANT SELECT (id, unit_id, intake_id, erased_at), UPDATE (code_digest, request_digest, child_name, name_key, gender, birth_date,
    birth_place, nisn, previous_school, guardian_name, relationship, phone_ciphertext, phone_key_version, reason, erased_at)
    ON submission TO cendekia_admission_erase;
GRANT SELECT (unit_id, submission_id), DELETE ON submission_document TO cendekia_admission_erase;
CREATE POLICY erase_discovery ON submission FOR SELECT TO cendekia_admission_erase USING (true);
CREATE POLICY erase_write ON submission FOR UPDATE TO cendekia_admission_erase
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()) AND erased_at IS NOT NULL);
CREATE POLICY erase_write ON submission_document TO cendekia_admission_erase
    USING (unit_id = (SELECT tenancy.current_unit()));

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
CREATE FUNCTION erasable_submissions() RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp AS $$
    SELECT s.id FROM admission.submission s
    JOIN admission.intake i ON (i.unit_id, i.id) = (s.unit_id, s.intake_id)
    WHERE s.unit_id = (SELECT tenancy.current_unit()) AND s.erased_at IS NULL AND i.closed_at <= now() - interval '180 days'
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION erase_submissions(gone uuid[]) RETURNS void LANGUAGE sql SECURITY DEFINER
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
-- The new owner needs CREATE on the schema unless the migrating role is a superuser (it is not on Neon).
GRANT CREATE ON SCHEMA admission TO cendekia_admission_erase;
ALTER FUNCTION erasable_submissions() OWNER TO cendekia_admission_erase;
ALTER FUNCTION erase_submissions(uuid[]) OWNER TO cendekia_admission_erase;
REVOKE CREATE ON SCHEMA admission FROM cendekia_admission_erase;
REVOKE ALL ON FUNCTION erasable_submissions(), erase_submissions(uuid[]) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION erasable_submissions(), erase_submissions(uuid[]) TO cendekia_reconcile;

-- +goose Down
DROP FUNCTION erase_submissions(uuid[]);
DROP FUNCTION erasable_submissions();
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION erasable_units() RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp AS $$
    SELECT DISTINCT a.unit_id FROM admission.application a
    JOIN admission.intake i ON (i.unit_id, i.id) = (a.unit_id, a.intake_id)
    WHERE a.erased_at IS NULL AND a.status <> 'enrolled' AND i.closed_at <= now() - interval '180 days'
$$;
-- +goose StatementEnd
DROP POLICY application_applicant ON application;
DROP POLICY intake_applicant ON intake;
REVOKE ALL ON intake, application FROM cendekia_applicant;
DROP TABLE submission_document;
DROP POLICY portal_applicant ON portal;
DROP TABLE submission, portal;
DROP FUNCTION keep_returned_form();
DROP FUNCTION applicant_request();
DROP FUNCTION applicant_code();
DROP FUNCTION applicant_page();
ALTER TABLE application_event ALTER COLUMN actor_id SET NOT NULL, ALTER COLUMN actor_staff SET NOT NULL;
ALTER TABLE application DROP COLUMN applied_at;
REVOKE USAGE ON SCHEMA admission FROM cendekia_applicant;
REVOKE USAGE ON SCHEMA tenancy FROM cendekia_applicant;
