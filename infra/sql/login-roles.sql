-- Login roles for a deployed environment. Run once per environment, as the Neon owner (cendekia_owner), after the
-- first `/job migrate` has created the group roles:
--
--   psql "$OWNER_DATABASE_URL" -v ON_ERROR_STOP=1 \
--     -v api_password="$(openssl rand -hex 24)" -v console_password="$(openssl rand -hex 24)" \
--     -f infra/sql/login-roles.sql
--
-- Create these roles with SQL, never in the Neon console, API or OpenTofu: those make a role a member of
-- neon_superuser, which bypasses row-level security, and the api would then see every unit's rows. Roles made with SQL
-- start with no privileges, as in tests/testpg. The api checks its role at startup (kernel/db/role.go) and the
-- console pool checks its own (kernel/db/pool.go).
\set ON_ERROR_STOP on

-- The api and the migrate-free jobs: member of cendekia_app, owns nothing.
CREATE ROLE cendekia_api LOGIN PASSWORD :'api_password' IN ROLE cendekia_app;

-- The console pool (CONSOLE_DATABASE_URL): member of cendekia_console only, never of cendekia_app.
CREATE ROLE cendekia_console_login LOGIN PASSWORD :'console_password' IN ROLE cendekia_console;
