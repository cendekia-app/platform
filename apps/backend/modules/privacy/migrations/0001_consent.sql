-- +goose Up
CREATE TABLE notice (
    id uuid PRIMARY KEY,
    foundation_id uuid NOT NULL,
    version integer NOT NULL CHECK (version > 0),
    effective_from date NOT NULL,
    title text NOT NULL CHECK (length(title) BETWEEN 3 AND 200),
    body text NOT NULL CHECK (length(body) BETWEEN 100 AND 50000),
    submission_key text NOT NULL,
    UNIQUE (foundation_id, submission_key),
    published_by text NOT NULL CHECK (length(published_by) BETWEEN 1 AND 100),
    published_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (foundation_id, version)
);
CREATE INDEX privacy_notice_effective_idx ON notice (foundation_id, effective_from DESC, version DESC);
CREATE TABLE consent_purpose (
    id uuid PRIMARY KEY,
    foundation_id uuid NOT NULL,
    submission_key text NOT NULL,
    UNIQUE (foundation_id, submission_key),
    code text NOT NULL CHECK (code ~ '^[a-z][a-z0-9_]{2,40}$'),
    title text NOT NULL CHECK (length(title) BETWEEN 3 AND 120),
    description text NOT NULL CHECK (length(description) BETWEEN 10 AND 1000),
    active boolean NOT NULL DEFAULT true,
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (foundation_id, code)
);
CREATE TABLE consent_decision (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id uuid NOT NULL,
    guardian_id uuid NOT NULL,
    authority_id uuid NOT NULL,
    purpose_id uuid NOT NULL REFERENCES consent_purpose (id),
    controller_ref uuid NOT NULL,
    processor_ref uuid NOT NULL,
    decision text NOT NULL CHECK (decision IN ('given','refused','withdrawn')),
    notice_id uuid NOT NULL REFERENCES notice (id),
    evidence text NOT NULL CHECK (evidence IN ('signed_form','witnessed_in_person')),
    upload_id uuid,
    decided_on date NOT NULL,
    submission_key text NOT NULL,
    UNIQUE (unit_id, recorded_by, submission_key),
    recorded_by text NOT NULL CHECK (length(recorded_by) BETWEEN 1 AND 100),
    recorded_at timestamptz NOT NULL DEFAULT now(),
    CHECK (evidence <> 'signed_form' OR upload_id IS NOT NULL)
);
CREATE INDEX consent_decision_latest_idx
    ON consent_decision (unit_id, student_id, guardian_id, purpose_id, decided_on DESC, recorded_at DESC, id);

GRANT USAGE ON SCHEMA privacy TO cendekia_app, cendekia_console;
ALTER TABLE notice ENABLE ROW LEVEL SECURITY;
ALTER TABLE notice FORCE ROW LEVEL SECURITY;
ALTER TABLE consent_purpose ENABLE ROW LEVEL SECURITY;
ALTER TABLE consent_purpose FORCE ROW LEVEL SECURITY;
ALTER TABLE consent_decision ENABLE ROW LEVEL SECURITY;
ALTER TABLE consent_decision FORCE ROW LEVEL SECURITY;
CREATE POLICY notice_read ON notice FOR SELECT TO cendekia_app
    USING (foundation_id = (SELECT tenancy.current_foundation()));
CREATE POLICY purpose_read ON consent_purpose FOR SELECT TO cendekia_app
    USING (foundation_id = (SELECT tenancy.current_foundation()));
CREATE POLICY notice_console ON notice TO cendekia_console
    USING ((SELECT tenancy.console_scope())) WITH CHECK ((SELECT tenancy.console_scope()));
CREATE POLICY purpose_console ON consent_purpose TO cendekia_console
    USING ((SELECT tenancy.console_scope())) WITH CHECK ((SELECT tenancy.console_scope()));
CREATE POLICY decision_scope ON consent_decision TO cendekia_app
    USING (unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit())
        AND EXISTS (SELECT FROM consent_purpose p WHERE p.id = purpose_id)
        AND EXISTS (SELECT FROM notice n WHERE n.id = notice_id));
GRANT SELECT ON notice, consent_purpose TO cendekia_app;
GRANT SELECT, INSERT ON consent_decision TO cendekia_app;
GRANT SELECT, INSERT ON notice, consent_purpose TO cendekia_console;
GRANT UPDATE (active, version) ON consent_purpose TO cendekia_console;

-- +goose Down
DROP TABLE consent_decision, consent_purpose, notice;
