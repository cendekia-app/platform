-- +goose Up
ALTER TABLE membership ADD COLUMN ends_on date;

CREATE TABLE support_grant (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid PRIMARY KEY,
    kind text NOT NULL CHECK (kind IN ('support','onboarding')),
    access text NOT NULL CHECK (access IN ('read','write')),
    reason text NOT NULL CHECK (length(trim(reason)) BETWEEN 5 AND 500),
    starts_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    granted_by uuid NOT NULL,
    revoked_at timestamptz,
    revoked_by uuid,
    expiry_recorded boolean NOT NULL DEFAULT false,
    CHECK ((revoked_at IS NULL) = (revoked_by IS NULL)),
    CHECK (expires_at > starts_at AND
        ((kind='support' AND expires_at <= starts_at + interval '72 hours') OR
         (kind='onboarding' AND access='write' AND expires_at <= starts_at + interval '336 hours')))
);
CREATE INDEX support_by_unit ON support_grant(unit_id,expires_at);
ALTER TABLE support_grant ENABLE ROW LEVEL SECURITY;
ALTER TABLE support_grant FORCE ROW LEVEL SECURITY;
CREATE POLICY support_tenant ON support_grant TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE POLICY support_read ON support_grant FOR SELECT TO cendekia_app
    USING (unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]));
GRANT SELECT, INSERT, UPDATE ON support_grant TO cendekia_app;

CREATE TABLE creation (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    actor uuid NOT NULL,
    operation text NOT NULL,
    key text NOT NULL,
    request jsonb NOT NULL,
    response jsonb NOT NULL,
    PRIMARY KEY (unit_id,actor,operation,key)
);
ALTER TABLE creation ENABLE ROW LEVEL SECURITY;
ALTER TABLE creation FORCE ROW LEVEL SECURITY;
CREATE POLICY creation_tenant ON creation TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON creation TO cendekia_app;

CREATE TABLE board_grant (
    foundation_id uuid NOT NULL,
    account_id uuid NOT NULL,
    created_at timestamptz NOT NULL,
    revoked_at timestamptz,
    PRIMARY KEY (foundation_id,account_id)
);
ALTER TABLE board_grant ENABLE ROW LEVEL SECURITY;
ALTER TABLE board_grant FORCE ROW LEVEL SECURITY;
CREATE POLICY board_foundation ON board_grant TO cendekia_app
    USING (foundation_id = NULLIF(current_setting('app.foundation_id',true),'')::uuid)
    WITH CHECK (foundation_id = NULLIF(current_setting('app.foundation_id',true),'')::uuid);
GRANT SELECT, INSERT, UPDATE (created_at, revoked_at) ON board_grant TO cendekia_app;

-- +goose Down
DROP TABLE board_grant, creation, support_grant;
ALTER TABLE membership DROP COLUMN ends_on;
