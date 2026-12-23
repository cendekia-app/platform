-- +goose Up
CREATE TABLE incident (
    id uuid PRIMARY KEY,
    submission_key text NOT NULL,
    created_by text NOT NULL,
    fingerprint bytea NOT NULL,
    closed_at timestamptz,
    UNIQUE(created_by,submission_key),
    foundation_id uuid NOT NULL,
    unit_ids uuid[] NOT NULL CHECK (cardinality(unit_ids) BETWEEN 1 AND 50),
    detected_at timestamptz NOT NULL,
    severity text NOT NULL CHECK (severity IN ('critical','major','minor')),
    summary text NOT NULL CHECK (length(summary) BETWEEN 10 AND 2000),
    processor_aware_at timestamptz,
    controller_aware_at timestamptz,
    public_notice_required boolean NOT NULL DEFAULT false,
    affected_subject_count integer CHECK (affected_subject_count BETWEEN 0 AND 10000000),
    status text NOT NULL DEFAULT 'open' CHECK (status IN ('open','contained','closed')),
    version integer NOT NULL DEFAULT 1 CHECK (version > 0)
);
CREATE INDEX incident_foundation_listing ON incident (foundation_id, detected_at DESC, id);
CREATE TABLE incident_notice (
    id uuid PRIMARY KEY,
    incident_id uuid NOT NULL REFERENCES incident (id),
    recipient text NOT NULL CHECK (recipient IN ('foundation','data_subjects','authority','public')),
    due_at timestamptz NOT NULL,
    warned_at timestamptz,
    overdue_at timestamptz,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','partial','sent')),
    sent_at timestamptz,
    channel text CHECK (channel IN ('email','letter','statutory_portal','public_notice')),
    evidence_ref uuid,
    UNIQUE (incident_id, recipient),
    CHECK ((status = 'sent') = (sent_at IS NOT NULL)),
    CHECK (status <> 'sent' OR (channel IS NOT NULL AND evidence_ref IS NOT NULL))
);
CREATE INDEX incident_notice_due ON incident_notice (due_at, id) WHERE status <> 'sent';
CREATE TABLE incident_notice_attempt (
    id uuid PRIMARY KEY,
    notice_id uuid NOT NULL REFERENCES incident_notice (id),
    attempted_at timestamptz NOT NULL,
    channel text NOT NULL CHECK (channel IN ('email','letter','statutory_portal','public_notice')),
    exposure_categories text NOT NULL CHECK (length(exposure_categories) BETWEEN 1 AND 2000),
    exposure_timing_and_method text NOT NULL CHECK (length(exposure_timing_and_method) BETWEEN 1 AND 2000),
    mitigation_and_recovery text NOT NULL CHECK (length(mitigation_and_recovery) BETWEEN 1 AND 2000),
    evidence_ref uuid NOT NULL,
    delivery_status text NOT NULL CHECK (delivery_status IN ('partial','failed','complete')),
    recorded_by text NOT NULL,
    recorded_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (notice_id, evidence_ref)
);
CREATE INDEX incident_notice_attempt_timeline ON incident_notice_attempt (notice_id, attempted_at, id);

CREATE TABLE incident_version (
 incident_id uuid NOT NULL REFERENCES incident(id),
 version integer NOT NULL,
 recorded_by text NOT NULL,
 recorded_at timestamptz NOT NULL DEFAULT now(),
 snapshot jsonb NOT NULL,
 PRIMARY KEY(incident_id,version)
);
ALTER TABLE incident ENABLE ROW LEVEL SECURITY;
ALTER TABLE incident FORCE ROW LEVEL SECURITY;
CREATE POLICY incident_console ON incident TO cendekia_console
 USING ((SELECT tenancy.console_scope())) WITH CHECK ((SELECT tenancy.console_scope()));
GRANT SELECT,INSERT ON incident TO cendekia_console;
ALTER TABLE incident_version ENABLE ROW LEVEL SECURITY;
ALTER TABLE incident_version FORCE ROW LEVEL SECURITY;
CREATE POLICY incident_version_console ON incident_version TO cendekia_console
 USING ((SELECT tenancy.console_scope())) WITH CHECK ((SELECT tenancy.console_scope()));
GRANT SELECT,INSERT ON incident_version TO cendekia_console;
ALTER TABLE incident_notice ENABLE ROW LEVEL SECURITY;
ALTER TABLE incident_notice FORCE ROW LEVEL SECURITY;
CREATE POLICY incident_notice_console ON incident_notice TO cendekia_console
 USING ((SELECT tenancy.console_scope())) WITH CHECK ((SELECT tenancy.console_scope()));
GRANT SELECT,INSERT ON incident_notice TO cendekia_console;
ALTER TABLE incident_notice_attempt ENABLE ROW LEVEL SECURITY;
ALTER TABLE incident_notice_attempt FORCE ROW LEVEL SECURITY;
CREATE POLICY incident_notice_attempt_console ON incident_notice_attempt TO cendekia_console
 USING ((SELECT tenancy.console_scope())) WITH CHECK ((SELECT tenancy.console_scope()));
GRANT SELECT,INSERT ON incident_notice_attempt TO cendekia_console;
GRANT UPDATE(severity,summary,processor_aware_at,controller_aware_at,public_notice_required,affected_subject_count,status,version,closed_at) ON incident TO cendekia_console;
GRANT UPDATE(status,channel,sent_at,evidence_ref) ON incident_notice TO cendekia_console;
CREATE POLICY incident_alert ON incident_notice TO cendekia_reconcile USING (status<>'sent') WITH CHECK(status<>'sent');
GRANT SELECT(id,recipient,status,due_at,warned_at,overdue_at),UPDATE(warned_at,overdue_at) ON incident_notice TO cendekia_reconcile;
-- +goose Down
DROP TABLE incident_notice_attempt,incident_notice,incident_version,incident;
