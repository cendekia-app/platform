-- +goose Up
CREATE TABLE account (
    id uuid PRIMARY KEY,
    clerk_user_id text NOT NULL UNIQUE CHECK (length(clerk_user_id) BETWEEN 1 AND 100),
    kind text NOT NULL CHECK (kind IN ('staff', 'board', 'console')),
    staff_id uuid CHECK ((kind = 'staff') = (staff_id IS NOT NULL)),
    foundation_id uuid CHECK ((kind = 'console') = (foundation_id IS NULL)),
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'deactivated')),
    deactivated_at timestamptz CHECK ((status = 'deactivated') = (deactivated_at IS NOT NULL)),
    version integer NOT NULL DEFAULT 1 CHECK (version >= 1),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX account_staff ON account (staff_id) WHERE staff_id IS NOT NULL;
CREATE INDEX account_foundation ON account (foundation_id);

CREATE FUNCTION current_clerk_user() RETURNS text LANGUAGE sql STABLE PARALLEL SAFE
    AS $$ SELECT NULLIF(current_setting('auth.clerk_user', true), '') $$;
CREATE FUNCTION scoped_accounts() RETURNS uuid[] LANGUAGE sql STABLE PARALLEL SAFE
    AS $$ SELECT string_to_array(current_setting('auth.account_ids', true), ',')::uuid[] $$;

ALTER TABLE account ENABLE ROW LEVEL SECURITY;
ALTER TABLE account FORCE ROW LEVEL SECURITY;
CREATE POLICY account_by_clerk_user ON account FOR SELECT TO cendekia_app
    USING (clerk_user_id = (SELECT auth.current_clerk_user()));
CREATE POLICY account_self ON account FOR SELECT TO cendekia_app
    USING (id = (SELECT tenancy.current_subject())::uuid);
CREATE POLICY account_in_scope ON account FOR SELECT TO cendekia_app
    USING (id = ANY ((SELECT auth.scoped_accounts())::uuid[]));
CREATE POLICY account_update ON account FOR UPDATE TO cendekia_app
    USING (id = ANY ((SELECT auth.scoped_accounts())::uuid[]))
    WITH CHECK (id = ANY ((SELECT auth.scoped_accounts())::uuid[]));
CREATE POLICY account_insert ON account FOR INSERT TO cendekia_app
    WITH CHECK (clerk_user_id = (SELECT auth.current_clerk_user()));
CREATE POLICY account_console ON account TO cendekia_console
    USING ((SELECT tenancy.console_scope()) AND kind IN ('board', 'console'))
    WITH CHECK ((SELECT tenancy.console_scope()) AND kind IN ('board', 'console'));

GRANT USAGE ON SCHEMA auth TO cendekia_app, cendekia_console;
GRANT SELECT, INSERT, UPDATE ON account TO cendekia_app;
GRANT SELECT, INSERT ON account TO cendekia_console;

-- +goose Down
DROP TABLE account;
DROP FUNCTION scoped_accounts();
DROP FUNCTION current_clerk_user();
