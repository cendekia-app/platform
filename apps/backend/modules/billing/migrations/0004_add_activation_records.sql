-- +goose Up
CREATE TABLE billing.deployment_evidence (
    id uuid PRIMARY KEY,
    foundation_id uuid NOT NULL,
    environment text NOT NULL CHECK (environment IN ('development','staging','production')),
    version integer NOT NULL CHECK (version > 0),
    scope text NOT NULL CHECK (scope IN ('public','private','undetermined')),
    controller_ref text NOT NULL CHECK (length(controller_ref) BETWEEN 1 AND 200),
    processor_ref text NOT NULL CHECK (length(processor_ref) BETWEEN 1 AND 200),
    commissioning_ref uuid,
    registration_status text NOT NULL CHECK (registration_status IN ('pending','registered','not_applicable')),
    registration_ref text CHECK (length(registration_ref) BETWEEN 1 AND 200),
    registration_responsible text NOT NULL CHECK (length(registration_responsible) BETWEEN 1 AND 200),
    processing_profile jsonb NOT NULL CHECK (jsonb_typeof(processing_profile) = 'object'),
    routes jsonb NOT NULL CHECK (jsonb_typeof(routes) = 'array'),
    dpo_decisions jsonb NOT NULL CHECK (jsonb_typeof(dpo_decisions) = 'object'),
    profile_digest bytea NOT NULL CHECK (octet_length(profile_digest) = 32),
    review_by date NOT NULL,
    decision text NOT NULL CHECK (decision IN ('pending','approved','refused')),
    evidence_ref uuid,
    recorded_by uuid NOT NULL,
    recorded_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (foundation_id, environment, version),
    CHECK ((registration_status = 'pending') = (registration_ref IS NULL)),
    CHECK (decision <> 'approved' OR (scope <> 'undetermined'
        AND registration_status <> 'pending' AND evidence_ref IS NOT NULL))
);
ALTER TABLE billing.deployment_evidence ENABLE ROW LEVEL SECURITY;
ALTER TABLE billing.deployment_evidence FORCE ROW LEVEL SECURITY;
CREATE POLICY deployment_evidence_console ON billing.deployment_evidence
    TO cendekia_console USING (tenancy.console_scope()) WITH CHECK (tenancy.console_scope());
GRANT SELECT, INSERT ON billing.deployment_evidence TO cendekia_console;
CREATE TABLE billing.activation_record (
    id uuid PRIMARY KEY,
    foundation_id uuid NOT NULL,
    unit_id uuid NOT NULL,
    activated_on date NOT NULL,
    students_submitted integer NOT NULL CHECK (students_submitted > 0),
    students_recorded integer NOT NULL CHECK (students_recorded >= 0),
    class_groups_submitted integer NOT NULL CHECK (class_groups_submitted > 0),
    class_groups_recorded integer NOT NULL CHECK (class_groups_recorded >= 0),
    student_completeness integer NOT NULL CHECK (student_completeness BETWEEN 9500 AND 10000),
    class_group_completeness integer NOT NULL CHECK (class_group_completeness BETWEEN 9500 AND 10000),
    regional_check_id uuid NOT NULL,
    deployment_evidence_id uuid NOT NULL,
    signed_document_upload_id uuid NOT NULL,
    override_reason text CHECK (length(override_reason) BETWEEN 20 AND 500),
    supersedes uuid UNIQUE,
    supersede_reason text CHECK (length(supersede_reason) BETWEEN 20 AND 500),
    recorded_by uuid NOT NULL,
    request_key text NOT NULL CHECK (length(request_key) BETWEEN 1 AND 64),
    UNIQUE (recorded_by, request_key),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (foundation_id, unit_id, id),
    FOREIGN KEY (foundation_id, unit_id, supersedes)
        REFERENCES billing.activation_record (foundation_id, unit_id, id),
    FOREIGN KEY (deployment_evidence_id) REFERENCES billing.deployment_evidence (id),
    CHECK (supersedes IS DISTINCT FROM id),
    CHECK ((supersedes IS NULL) = (supersede_reason IS NULL))
);
CREATE UNIQUE INDEX activation_record_root ON billing.activation_record (unit_id) WHERE supersedes IS NULL;
CREATE INDEX activation_record_listing ON billing.activation_record (foundation_id, created_at DESC, id DESC);

CREATE TABLE billing.activation_current (
    unit_id uuid PRIMARY KEY,
    foundation_id uuid NOT NULL,
    record_id uuid NOT NULL,
    FOREIGN KEY (foundation_id, unit_id, record_id)
        REFERENCES billing.activation_record (foundation_id, unit_id, id)
);

-- Both the activation gate and every publisher of a readiness revision take
-- this transaction lock. A competing INSERT cannot revoke an in-flight decision.
-- +goose StatementBegin
CREATE FUNCTION billing.lock_deployment(foundation uuid, environment text)
RETURNS void LANGUAGE sql AS $$
    SELECT pg_advisory_xact_lock(hashtextextended('deployment:' || foundation::text || ':' || environment, 0));
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION billing.lock_deployment(uuid, text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION billing.lock_deployment(uuid, text) TO cendekia_console;

-- +goose StatementBegin
CREATE FUNCTION billing.lock_deployment_insert() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    PERFORM billing.lock_deployment(NEW.foundation_id, NEW.environment);
    RETURN NEW;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER serialize_deployment BEFORE INSERT ON billing.deployment_evidence
    FOR EACH ROW EXECUTE FUNCTION billing.lock_deployment_insert();

CREATE TRIGGER immutable_evidence BEFORE UPDATE OR DELETE OR TRUNCATE ON billing.deployment_evidence
    FOR EACH STATEMENT EXECUTE FUNCTION billing.refuse_credit_change();
CREATE TRIGGER immutable_activation BEFORE UPDATE OR DELETE OR TRUNCATE ON billing.activation_record
    FOR EACH STATEMENT EXECUTE FUNCTION billing.refuse_credit_change();

ALTER TABLE billing.activation_record ENABLE ROW LEVEL SECURITY;
ALTER TABLE billing.activation_record FORCE ROW LEVEL SECURITY;
CREATE POLICY activation_console ON billing.activation_record TO cendekia_console
    USING ((SELECT tenancy.console_scope())) WITH CHECK ((SELECT tenancy.console_scope()));
GRANT SELECT, INSERT ON billing.activation_record TO cendekia_console;

ALTER TABLE billing.activation_current ENABLE ROW LEVEL SECURITY;
ALTER TABLE billing.activation_current FORCE ROW LEVEL SECURITY;
CREATE POLICY current_console ON billing.activation_current TO cendekia_console
    USING ((SELECT tenancy.console_scope())) WITH CHECK ((SELECT tenancy.console_scope()));
GRANT SELECT, INSERT, UPDATE (record_id) ON billing.activation_current TO cendekia_console;

-- +goose Down
-- Roll back the binaries only after the first write. Never detach audit
-- entries or document claims from their immutable evidence.
LOCK TABLE billing.deployment_evidence, billing.activation_record IN ACCESS EXCLUSIVE MODE;
SET LOCAL row_security = off;
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM billing.deployment_evidence) OR EXISTS (SELECT FROM billing.activation_record) THEN
        RAISE EXCEPTION 'billing evidence exists; roll back the application and retain the schema';
    END IF;
END
$$;
-- +goose StatementEnd
DROP TABLE billing.activation_current;
DROP TABLE billing.activation_record;
DROP TABLE billing.deployment_evidence;
DROP FUNCTION billing.lock_deployment_insert();
DROP FUNCTION billing.lock_deployment(uuid, text);
