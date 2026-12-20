-- +goose Up
CREATE TABLE agreement (
    id            uuid PRIMARY KEY,
    foundation_id uuid NOT NULL,
    reference     text NOT NULL CHECK (length(reference) BETWEEN 1 AND 100),
    plan_code     text NOT NULL CHECK (plan_code ~ '^[a-z0-9_]{2,40}$'), -- billing Plan.code (0032), checked through Plans.Plan
    student_quota integer NOT NULL CHECK (student_quota BETWEEN 1 AND 1000000),
    starts_on     date NOT NULL,
    ends_on       date NOT NULL CHECK (ends_on >= starts_on),
    note          text CHECK (length(note) <= 500),
    version       integer NOT NULL DEFAULT 1 CHECK (version >= 1),
    created_by    text NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX agreement_foundation_idx ON agreement (foundation_id, starts_on);

CREATE TABLE activation (
    id                 uuid PRIMARY KEY,
    agreement_id       uuid NOT NULL REFERENCES agreement (id),
    unit_id            uuid NOT NULL,
    module             text NOT NULL CHECK (module ~ '^[a-z][a-z0-9]{1,30}$'),
    starts_on          date NOT NULL,
    ends_on            date NOT NULL CHECK (ends_on >= starts_on),
    version            integer NOT NULL DEFAULT 1 CHECK (version >= 1),
    activated_event_at timestamptz,
    lapsed_event_at    timestamptz,
    created_by         text NOT NULL,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX activation_unit_module_idx ON activation (unit_id, module, starts_on);
CREATE INDEX activation_agreement_idx ON activation (agreement_id);

-- Append-only record of every quota check (FR-013).
CREATE TABLE quota_check (
    id            uuid PRIMARY KEY,
    unit_id       uuid NOT NULL DEFAULT tenancy.current_unit(),
    agreement_id  uuid NOT NULL REFERENCES agreement (id),
    active_count  integer NOT NULL CHECK (active_count >= 0),
    adding        integer NOT NULL CHECK (adding BETWEEN 1 AND 10000),
    allowed       boolean NOT NULL,
    checked_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX quota_check_agreement_idx ON quota_check (agreement_id, checked_at DESC, id);
CREATE INDEX quota_check_unit_idx ON quota_check (unit_id, checked_at DESC);

ALTER TABLE agreement ENABLE ROW LEVEL SECURITY;
ALTER TABLE agreement FORCE ROW LEVEL SECURITY;
ALTER TABLE activation ENABLE ROW LEVEL SECURITY;
ALTER TABLE activation FORCE ROW LEVEL SECURITY;
ALTER TABLE quota_check ENABLE ROW LEVEL SECURITY;
ALTER TABLE quota_check FORCE ROW LEVEL SECURITY;

GRANT USAGE ON SCHEMA entitlement TO cendekia_app, cendekia_console;
GRANT SELECT ON agreement, activation TO cendekia_app;
GRANT SELECT, INSERT, UPDATE ON agreement, activation TO cendekia_console;
GRANT SELECT, INSERT ON quota_check TO cendekia_app;
GRANT SELECT ON quota_check TO cendekia_console;

CREATE POLICY activation_tenant_read ON activation FOR SELECT TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]));
CREATE POLICY agreement_tenant_read ON agreement FOR SELECT TO cendekia_app
    USING (EXISTS (SELECT 1 FROM activation a WHERE a.agreement_id = agreement.id));
CREATE POLICY quota_check_tenant ON quota_check TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));

CREATE POLICY activation_console ON activation TO cendekia_console
    USING ((SELECT tenancy.console_scope())) WITH CHECK ((SELECT tenancy.console_scope()));
CREATE POLICY agreement_console ON agreement TO cendekia_console
    USING ((SELECT tenancy.console_scope())) WITH CHECK ((SELECT tenancy.console_scope()));
CREATE POLICY quota_check_console ON quota_check FOR SELECT TO cendekia_console
    USING ((SELECT tenancy.console_scope()));

-- +goose Down
DROP TABLE quota_check, activation, agreement;
REVOKE USAGE ON SCHEMA entitlement FROM cendekia_app, cendekia_console;
