-- +goose Up
ALTER TABLE invitation ALTER COLUMN staff_id DROP NOT NULL,
    ADD COLUMN board_foundation uuid,
    ADD CONSTRAINT invitation_target CHECK ((staff_id IS NULL) = (board_foundation IS NOT NULL)
        AND (board_foundation IS NULL OR (purpose='new_account' AND roles=ARRAY['foundation_board'])));
CREATE UNIQUE INDEX pending_board ON invitation(board_foundation,email) WHERE status='pending';
CREATE UNIQUE INDEX pending_relink ON invitation(account_id) WHERE purpose='relink' AND status='pending';

-- Board rows need either the original bearer token or an explicit console operation.
ALTER POLICY invitation_tenant ON invitation TO cendekia_app
    USING (board_foundation IS NULL AND (unit_id = (SELECT tenancy.current_unit())
        OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[])))
    WITH CHECK (board_foundation IS NULL AND unit_id = (SELECT tenancy.current_unit()));
CREATE POLICY invitation_board ON invitation TO cendekia_app
    USING (board_foundation = NULLIF(current_setting('app.foundation_id',true),'')::uuid AND unit_id=tenancy.current_unit())
    WITH CHECK (board_foundation = NULLIF(current_setting('app.foundation_id',true),'')::uuid AND unit_id=tenancy.current_unit());
GRANT SELECT(id,board_foundation,unit_id) ON invitation TO cendekia_console;
CREATE POLICY board_lookup ON invitation FOR SELECT TO cendekia_console
    USING (tenancy.console_scope() AND board_foundation IS NOT NULL);

CREATE TABLE sign_in_reset (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    actor uuid NOT NULL,
    request_key text NOT NULL,
    retry_id uuid NOT NULL,
    account_id uuid NOT NULL REFERENCES account(id),
    invitation_id uuid,
    PRIMARY KEY(unit_id,actor,request_key),
    FOREIGN KEY(unit_id,invitation_id) REFERENCES invitation(unit_id,id)
);
ALTER TABLE sign_in_reset ENABLE ROW LEVEL SECURITY;
ALTER TABLE sign_in_reset FORCE ROW LEVEL SECURITY;
CREATE POLICY reset_tenant ON sign_in_reset
    USING (unit_id=tenancy.current_unit()) WITH CHECK (unit_id=tenancy.current_unit());
GRANT SELECT, INSERT ON sign_in_reset TO cendekia_app;

CREATE TABLE inbox (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    event_id uuid NOT NULL,
    handler text NOT NULL,
    PRIMARY KEY (event_id,handler)
);
ALTER TABLE inbox ENABLE ROW LEVEL SECURITY;
ALTER TABLE inbox FORCE ROW LEVEL SECURITY;
CREATE POLICY inbox_tenant ON inbox TO cendekia_app
    USING (unit_id=tenancy.current_unit()) WITH CHECK (unit_id=tenancy.current_unit());
GRANT SELECT, INSERT ON inbox TO cendekia_app;

CREATE TABLE provider_retry (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid NOT NULL,
    operation text NOT NULL CHECK(operation IN ('ban','unban','revoke','reset','retire')),
    provider_id text NOT NULL,
    account_version integer,
    leased_until timestamptz,
    PRIMARY KEY(unit_id,id)
);
ALTER TABLE provider_retry ENABLE ROW LEVEL SECURITY;
ALTER TABLE provider_retry FORCE ROW LEVEL SECURITY;
CREATE POLICY retry_tenant ON provider_retry TO cendekia_app
    USING (unit_id=tenancy.current_unit()) WITH CHECK (unit_id=tenancy.current_unit());
CREATE POLICY retry_maintenance ON provider_retry TO cendekia_reconcile
    USING (unit_id=tenancy.current_unit() AND operation<>'unban')
    WITH CHECK (unit_id=tenancy.current_unit() AND operation='revoke');
CREATE POLICY retry_lease ON provider_retry FOR UPDATE TO cendekia_reconcile
    USING (unit_id=tenancy.current_unit() AND operation<>'unban')
    WITH CHECK (unit_id=tenancy.current_unit() AND operation<>'unban');
GRANT SELECT, INSERT, UPDATE, DELETE ON provider_retry TO cendekia_app;
GRANT SELECT, INSERT, UPDATE(leased_until), DELETE ON provider_retry TO cendekia_reconcile;
GRANT USAGE ON SCHEMA auth TO cendekia_reconcile;
GRANT SELECT(id,unit_id,status,expires_at,board_foundation,clerk_invitation_id,version), UPDATE(status,version)
    ON invitation TO cendekia_reconcile;
CREATE POLICY expiry ON invitation TO cendekia_reconcile
    USING (unit_id=tenancy.current_unit() AND status IN ('pending','expired'))
    WITH CHECK (unit_id=tenancy.current_unit() AND status='expired');
GRANT SELECT(id,status,clerk_user_id), UPDATE(status) ON account TO cendekia_reconcile;
CREATE POLICY retry_account ON account TO cendekia_reconcile
    USING (id=ANY(auth.scoped_accounts())) WITH CHECK (false);

-- +goose StatementBegin
CREATE FUNCTION maintenance_units() RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = auth, pg_temp SET row_security = off AS $$
SELECT unit_id FROM auth.invitation WHERE status='pending' UNION SELECT unit_id FROM auth.provider_retry
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION maintenance_units() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION maintenance_units() TO cendekia_reconcile;

-- +goose Down
DROP FUNCTION maintenance_units();
DROP POLICY retry_account ON account;
REVOKE SELECT(id,status,clerk_user_id), UPDATE(status) ON account FROM cendekia_reconcile;
DROP POLICY expiry ON invitation;
REVOKE ALL PRIVILEGES (id,unit_id,status,expires_at,board_foundation,clerk_invitation_id,version) ON invitation FROM cendekia_reconcile;
REVOKE USAGE ON SCHEMA auth FROM cendekia_reconcile;
DROP TABLE inbox, provider_retry, sign_in_reset;
DROP POLICY board_lookup ON invitation;
REVOKE SELECT(id,board_foundation,unit_id) ON invitation FROM cendekia_console;
DROP POLICY invitation_board ON invitation;
ALTER POLICY invitation_tenant ON invitation TO PUBLIC
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
DROP INDEX pending_relink, pending_board;
ALTER TABLE invitation ALTER COLUMN staff_id SET NOT NULL, DROP COLUMN board_foundation;
