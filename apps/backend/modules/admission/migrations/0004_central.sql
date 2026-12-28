-- +goose Up
-- Central admissions of a foundation (0057). A wave may be for the foundation's own pupils only. It then stands on no
-- public page, and a pupil comes in from the school they attend now.
ALTER TABLE intake ADD COLUMN audience text NOT NULL DEFAULT 'everyone' CHECK (audience IN ('everyone', 'foundation'));
GRANT UPDATE (audience) ON intake TO cendekia_app;
GRANT SELECT (audience) ON intake TO cendekia_applicant;
DROP POLICY intake_applicant ON intake;
CREATE POLICY intake_applicant ON intake FOR SELECT TO cendekia_applicant
    USING (status = 'open' AND audience = 'everyone' AND EXISTS (SELECT FROM admission.portal p WHERE p.unit_id = intake.unit_id AND p.address = (SELECT admission.applicant_page()))
        OR EXISTS (SELECT FROM admission.submission s WHERE (s.unit_id, s.intake_id) = (intake.unit_id, intake.id)));

-- The school that sent the pupil. The name is a copy, because the receiving office cannot read the other school.
ALTER TABLE submission ADD COLUMN from_unit_id uuid, ADD COLUMN from_unit_name text CHECK (length(from_unit_name) BETWEEN 1 AND 200),
    ADD CHECK ((from_unit_id IS NULL) = (from_unit_name IS NULL)), ADD CHECK (from_unit_id <> unit_id);

-- What the school of origin keeps: which pupil went where. The details of the child are not copied here.
CREATE TABLE onward (
    id            uuid PRIMARY KEY,
    unit_id       uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id    uuid NOT NULL,
    school_id     uuid NOT NULL CHECK (school_id <> unit_id),
    intake_id     uuid NOT NULL,
    submission_id uuid NOT NULL,
    -- A pupil who withdrew may be sent again.
    attempt       integer NOT NULL CHECK (attempt > 0),
    -- Either the guardian sent the child or somebody of the office did.
    guardian_id   uuid,
    sent_by       uuid,
    request_key   text NOT NULL CHECK (length(request_key) BETWEEN 1 AND 64),
    sent_at       timestamptz NOT NULL,
    CHECK ((guardian_id IS NULL) <> (sent_by IS NULL)),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, submission_id),
    UNIQUE (unit_id, student_id, intake_id, attempt)
);
CREATE INDEX onward_recent ON onward (unit_id, sent_at DESC);

-- The page of a foundation, kept by its office.
CREATE TABLE central_page (
    unit_id   uuid PRIMARY KEY DEFAULT tenancy.current_unit(),
    address   text NOT NULL UNIQUE CHECK (address ~ '^[a-z0-9][a-z0-9-]{1,38}[a-z0-9]$'),
    name      text NOT NULL CHECK (length(name) BETWEEN 1 AND 200),
    published boolean NOT NULL DEFAULT false
);

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['onward', 'central_page'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I TO cendekia_app USING (unit_id = (SELECT tenancy.current_unit())
            OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
    END LOOP;
END
$$;
-- +goose StatementEnd
GRANT SELECT, INSERT ON onward TO cendekia_app;
GRANT SELECT, INSERT, UPDATE (address, name, published) ON central_page TO cendekia_app;

-- A guardian reads where their child went and sends that child, as themself.
GRANT USAGE ON SCHEMA admission TO cendekia_family;
GRANT SELECT, INSERT ON onward TO cendekia_family;
CREATE POLICY onward_family ON onward TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()))
    WITH CHECK (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child())
        AND guardian_id = (SELECT tenancy.family_guardian()) AND sent_by IS NULL);

GRANT SELECT ON central_page TO cendekia_applicant;
CREATE POLICY central_page_applicant ON central_page FOR SELECT TO cendekia_applicant
    USING (published AND address = (SELECT admission.applicant_page()));

-- +goose Down
DROP TABLE central_page, onward;
REVOKE USAGE ON SCHEMA admission FROM cendekia_family;
ALTER TABLE submission DROP COLUMN from_unit_name, DROP COLUMN from_unit_id;
DROP POLICY intake_applicant ON intake;
CREATE POLICY intake_applicant ON intake FOR SELECT TO cendekia_applicant
    USING (status = 'open' AND EXISTS (SELECT FROM admission.portal p WHERE p.unit_id = intake.unit_id AND p.address = (SELECT admission.applicant_page()))
        OR EXISTS (SELECT FROM admission.submission s WHERE (s.unit_id, s.intake_id) = (intake.unit_id, intake.id)));
ALTER TABLE intake DROP COLUMN audience;
