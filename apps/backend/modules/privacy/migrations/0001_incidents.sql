-- +goose Up
-- Personal data breaches and their notices (spec 0009 FR-027 to FR-029). They hold counts and categories, never personal
-- data (BR-007), and only console staff reach them.
CREATE TABLE incident (
    id                     uuid PRIMARY KEY,
    foundation_id          uuid NOT NULL,
    unit_ids               uuid[] NOT NULL CHECK (cardinality(unit_ids) BETWEEN 1 AND 50),
    detected_at            timestamptz NOT NULL,
    severity               text NOT NULL CHECK (severity IN ('critical', 'major', 'minor')),
    summary                text NOT NULL CHECK (length(summary) BETWEEN 10 AND 2000),
    processor_aware_at     timestamptz,
    controller_aware_at    timestamptz,
    public_notice_required boolean NOT NULL DEFAULT false,
    affected_subject_count integer CHECK (affected_subject_count BETWEEN 0 AND 10000000),
    status                 text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'contained', 'closed')),
    version                integer NOT NULL DEFAULT 1 CHECK (version > 0)
);
CREATE INDEX incident_foundation_listing ON incident (foundation_id, detected_at DESC, id);
CREATE INDEX incident_listing ON incident (detected_at DESC, id DESC);

CREATE TABLE incident_notice (
    id           uuid PRIMARY KEY,
    incident_id  uuid NOT NULL REFERENCES incident (id),
    recipient    text NOT NULL CHECK (recipient IN ('foundation', 'data_subjects', 'authority', 'public')),
    due_at       timestamptz NOT NULL,
    status       text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'partial', 'sent')),
    sent_at      timestamptz,
    channel      text CHECK (channel IN ('email', 'letter', 'statutory_portal', 'public_notice')),
    evidence_ref uuid,
    UNIQUE (incident_id, recipient),
    CHECK ((status = 'sent') = (sent_at IS NOT NULL)),
    CHECK (status <> 'sent' OR (channel IS NOT NULL AND evidence_ref IS NOT NULL))
);
CREATE INDEX incident_notice_due ON incident_notice (due_at, id) WHERE status <> 'sent';

CREATE TABLE incident_notice_attempt (
    id                         uuid PRIMARY KEY,
    notice_id                  uuid NOT NULL REFERENCES incident_notice (id),
    attempted_at               timestamptz NOT NULL,
    channel                    text NOT NULL CHECK (channel IN ('email', 'letter', 'statutory_portal', 'public_notice')),
    exposure_categories        text NOT NULL CHECK (length(exposure_categories) BETWEEN 1 AND 2000),
    exposure_timing_and_method text NOT NULL CHECK (length(exposure_timing_and_method) BETWEEN 1 AND 2000),
    mitigation_and_recovery    text NOT NULL CHECK (length(mitigation_and_recovery) BETWEEN 1 AND 2000),
    evidence_ref               uuid NOT NULL,
    delivery_status            text NOT NULL CHECK (delivery_status IN ('partial', 'failed', 'complete')),
    recorded_by                uuid NOT NULL,
    recorded_at                timestamptz NOT NULL DEFAULT now(),
    UNIQUE (notice_id, evidence_ref)
);
CREATE INDEX incident_notice_attempt_timeline ON incident_notice_attempt (notice_id, attempted_at, id);

-- +goose StatementBegin
CREATE FUNCTION incident_attempt_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'notice attempts are append-only' USING ERRCODE = 'insufficient_privilege';
END
$$;
-- +goose StatementEnd
CREATE TRIGGER incident_attempt_append_only BEFORE UPDATE OR DELETE ON incident_notice_attempt
    FOR EACH ROW EXECUTE FUNCTION incident_attempt_append_only();
CREATE TRIGGER incident_attempt_no_truncate BEFORE TRUNCATE ON incident_notice_attempt
    FOR EACH STATEMENT EXECUTE FUNCTION incident_attempt_append_only();

-- Answers to console creates, so a retry returns the first one. Kept 7 days.
CREATE TABLE console_idempotency (
    actor        uuid NOT NULL,
    key          text NOT NULL CHECK (key ~ '^[A-Za-z0-9_-]{1,64}$'),
    request_hash bytea NOT NULL CHECK (octet_length(request_hash) = 32),
    incident_id  uuid NOT NULL REFERENCES incident (id),
    created_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (actor, key)
);
CREATE INDEX console_idempotency_created_idx ON console_idempotency (created_at);

ALTER TABLE incident ENABLE ROW LEVEL SECURITY;
ALTER TABLE incident FORCE ROW LEVEL SECURITY;
ALTER TABLE incident_notice ENABLE ROW LEVEL SECURITY;
ALTER TABLE incident_notice FORCE ROW LEVEL SECURITY;
ALTER TABLE incident_notice_attempt ENABLE ROW LEVEL SECURITY;
ALTER TABLE incident_notice_attempt FORCE ROW LEVEL SECURITY;
ALTER TABLE console_idempotency ENABLE ROW LEVEL SECURITY;
ALTER TABLE console_idempotency FORCE ROW LEVEL SECURITY;
CREATE POLICY incident_console ON incident TO cendekia_console
    USING ((SELECT tenancy.console_scope())) WITH CHECK ((SELECT tenancy.console_scope()));
CREATE POLICY incident_notice_console ON incident_notice TO cendekia_console
    USING ((SELECT tenancy.console_scope())) WITH CHECK ((SELECT tenancy.console_scope()));
CREATE POLICY incident_notice_attempt_console ON incident_notice_attempt TO cendekia_console
    USING ((SELECT tenancy.console_scope())) WITH CHECK ((SELECT tenancy.console_scope()));
CREATE POLICY console_idempotency_console ON console_idempotency TO cendekia_console
    USING ((SELECT tenancy.console_scope())) WITH CHECK ((SELECT tenancy.console_scope()));

-- A due time has no update grant: edits never move it (FR-029).
GRANT USAGE ON SCHEMA privacy TO cendekia_console;
GRANT SELECT, INSERT, UPDATE (severity, summary, processor_aware_at, controller_aware_at, public_notice_required,
    affected_subject_count, status, version) ON incident TO cendekia_console;
GRANT SELECT, INSERT, UPDATE (status, sent_at, channel, evidence_ref) ON incident_notice TO cendekia_console;
GRANT SELECT, INSERT ON incident_notice_attempt TO cendekia_console;
GRANT SELECT, INSERT, DELETE ON console_idempotency TO cendekia_console;

-- +goose Down
DROP TABLE console_idempotency, incident_notice_attempt, incident_notice, incident;
DROP FUNCTION incident_attempt_append_only();
REVOKE USAGE ON SCHEMA privacy FROM cendekia_console;
