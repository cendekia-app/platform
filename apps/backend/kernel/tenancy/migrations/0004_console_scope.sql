-- +goose Up
-- Console scope: true only inside db.InConsoleBatch on a console connection.
CREATE FUNCTION console_scope() RETURNS boolean
    LANGUAGE sql STABLE PARALLEL SAFE
    AS $$ SELECT COALESCE(current_setting('app.console', true), '') = 'on' $$;

-- Console operations run as a member of this group role, without BYPASSRLS or
-- membership in cendekia_app, so tenant policies stay closed and console
-- policies apply.
-- +goose StatementBegin
DO $$
BEGIN
    CREATE ROLE cendekia_console NOLOGIN;
EXCEPTION WHEN duplicate_object THEN NULL;
END
$$;
-- +goose StatementEnd
GRANT USAGE ON SCHEMA tenancy TO cendekia_console;

-- +goose Down
REVOKE USAGE ON SCHEMA tenancy FROM cendekia_console;
DROP FUNCTION console_scope();
